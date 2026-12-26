package integration

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	tlslab "github.com/maneeshsagar/mail-mouse/internal/security/tls"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/client"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/server"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
)

type tlsStoreFunc func(context.Context, session.Delivery) error

func (f tlsStoreFunc) Save(ctx context.Context, delivery session.Delivery) error {
	return f(ctx, delivery)
}

func startTLSTestServer(t *testing.T, config *tls.Config, required bool) (string, <-chan session.Delivery) {
	t.Helper()
	received := make(chan session.Delivery, 4)
	store := tlsStoreFunc(func(_ context.Context, delivery session.Delivery) error {
		received <- delivery
		return nil
	})
	var smtp *session.Server
	var err error
	if config == nil {
		smtp, err = session.New([]string{"bob@b.test"}, store, time.Second)
	} else {
		smtp, err = session.NewWithSTARTTLS([]string{"bob@b.test"}, store, time.Second, config, required)
	}
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- server.ServeSMTP(ctx, listener, 4, smtp) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-stopped:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("SMTP server did not shut down")
		}
	})
	return listener.Addr().String(), received
}

func testTLSMaterial(t *testing.T) (*tls.Config, *tls.Config) {
	t.Helper()
	material, err := tlslab.Generate(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	pair, err := tls.X509KeyPair(material.Cert, material.Key)
	if err != nil {
		t.Fatal(err)
	}
	config, err := tlslab.ClientConfig(material.CA, tlslab.ServerName)
	if err != nil {
		t.Fatal(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{pair}}, config
}

func dialTLSExercise(t *testing.T, address string) net.Conn {
	t.Helper()
	conn, err := net.DialTimeout("tcp4", address, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestSTARTTLSPolicies(t *testing.T) {
	serverConfig, trusted := testTLSMaterial(t)
	_, untrusted := testTLSMaterial(t)
	wrongName := trusted.Clone()
	wrongName.ServerName = "elsewhere.test"
	tlsAddr, tlsDeliveries := startTLSTestServer(t, serverConfig, true)
	plainAddr, plainDeliveries := startTLSTestServer(t, nil, false)
	send := func(t *testing.T, address string, cfg *tls.Config, required bool) (client.Result, error) {
		t.Helper()
		return client.SendWithSTARTTLS(t.Context(), dialTLSExercise(t, address), time.Second,
			"alice@a.test", []string{"bob@b.test"}, "Subject: STARTTLS\r\n\r\nhello\r\n", cfg, required)
	}

	result, err := send(t, tlsAddr, trusted, true)
	if err != nil || result.DataCode != 250 || result.TLSVersion < tls.VersionTLS12 {
		t.Fatalf("trusted STARTTLS: %+v, %v", result, err)
	}
	if trace := (<-tlsDeliveries).Received; !strings.Contains(trace, "with ESMTPS;") {
		t.Fatalf("stored trace lacks TLS marker: %q", trace)
	}
	t.Logf("trusted STARTTLS negotiated %s and saved over ESMTPS", tls.VersionName(result.TLSVersion))

	for _, tc := range []struct {
		name     string
		config   *tls.Config
		required bool
	}{
		{"unknown CA required", untrusted, true},
		{"unknown CA opportunistic", untrusted, false},
		{"wrong hostname", wrongName, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := send(t, tlsAddr, tc.config, tc.required)
			var unknown x509.UnknownAuthorityError
			var hostname x509.HostnameError
			if result.DataCode != 0 || result.Uncertain || !(errors.As(err, &unknown) || errors.As(err, &hostname)) {
				t.Fatalf("wanted certificate failure before DATA, got %+v, %v", result, err)
			}
		})
	}
	result, err = send(t, plainAddr, trusted, true)
	if !errors.Is(err, client.ErrSTARTTLSUnavailable) || result.DataCode != 0 {
		t.Fatalf("missing STARTTLS: %+v, %v", result, err)
	}
	assertNoDeliveries(t, plainDeliveries)
	result, err = send(t, plainAddr, trusted, false)
	if err != nil || result.DataCode != 250 || result.TLSVersion != 0 {
		t.Fatalf("opportunistic without STARTTLS: %+v, %v", result, err)
	}
	<-plainDeliveries
	assertNoDeliveries(t, tlsDeliveries)
}

func TestSTARTTLSResetsSMTPStateAndRejectsAUTH(t *testing.T) {
	serverConfig, trusted := testTLSMaterial(t)
	address, deliveries := startTLSTestServer(t, serverConfig, true)
	conn := dialTLSExercise(t, address)
	reader := bufio.NewReader(conn)
	checkTLSReply(t, conn, reader, "", "220 mail.lab.test SMTP ready")
	checkTLSReply(t, conn, reader, "EHLO before.test", "250-mail.lab.test", "250 STARTTLS")
	checkTLSReply(t, conn, reader, "AUTH PLAIN", "500 Command unrecognized")
	checkTLSReply(t, conn, reader, "MAIL FROM:<alice@a.test>", "530 Must issue STARTTLS first")
	checkTLSReply(t, conn, reader, "STARTTLS", "220 Ready to start TLS")
	secured := tls.Client(conn, trusted)
	if err := secured.HandshakeContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	reader.Reset(secured)
	checkTLSReply(t, secured, reader, "MAIL FROM:<alice@a.test>", "503 Bad sequence of commands")
	checkTLSReply(t, secured, reader, "EHLO after.test", "250 mail.lab.test")
	checkTLSReply(t, secured, reader, "STARTTLS", "503 Bad sequence of commands")
	checkTLSReply(t, secured, reader, "AUTH PLAIN", "500 Command unrecognized")
	checkTLSReply(t, secured, reader, "QUIT", "221 Closing connection")
	assertNoDeliveries(t, deliveries)
}

func TestInterruptedSTARTTLSHandshake(t *testing.T) {
	serverConfig, trusted := testTLSMaterial(t)
	address, deliveries := startTLSTestServer(t, serverConfig, true)
	conn := dialTLSExercise(t, address)
	reader := bufio.NewReader(conn)
	checkTLSReply(t, conn, reader, "", "220 mail.lab.test SMTP ready")
	checkTLSReply(t, conn, reader, "EHLO before.test", "250-mail.lab.test", "250 STARTTLS")
	checkTLSReply(t, conn, reader, "STARTTLS", "220 Ready to start TLS")
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	result, err := client.SendWithSTARTTLS(t.Context(), dialTLSExercise(t, address), time.Second,
		"alice@a.test", []string{"bob@b.test"}, "next\r\n", trusted, true)
	if err != nil || result.DataCode != 250 {
		t.Fatalf("fresh connection after interrupted handshake: %+v, %v", result, err)
	}
	<-deliveries
	assertNoDeliveries(t, deliveries)
}

func assertNoDeliveries(t *testing.T, deliveries <-chan session.Delivery) {
	t.Helper()
	select {
	case <-deliveries:
		t.Fatal("unexpected stored message")
	default:
	}
}

func checkTLSReply(t *testing.T, conn net.Conn, reader *bufio.Reader, command string, want ...string) {
	t.Helper()
	if command != "" {
		if _, err := fmt.Fprintf(conn, "%s\r\n", command); err != nil {
			t.Fatal(err)
		}
	}
	for _, expected := range want {
		got, err := reader.ReadString('\n')
		if err != nil || got != expected+"\r\n" {
			t.Fatalf("reply after %q = %q (%v), want %q", command, got, err, expected)
		}
	}
}

func TestClientAbortsWhenPeerInterruptsUpgrade(t *testing.T) {
	_, trusted := testTLSMaterial(t)
	conn, peer := net.Pipe()
	defer peer.Close()
	done := make(chan error, 1)
	go func() {
		defer peer.Close()
		_ = peer.SetDeadline(time.Now().Add(time.Second))
		reader := bufio.NewReader(peer)
		for _, step := range []struct{ command, reply string }{
			{"", "220 script.test\r\n"},
			{"EHLO client.test\r\n", "250-script.test\r\n250 STARTTLS\r\n"},
			{"STARTTLS\r\n", "220 Ready\r\n"},
		} {
			if step.command != "" {
				line, err := reader.ReadString('\n')
				if err != nil || line != step.command {
					done <- fmt.Errorf("got %q (%v), want %q", line, err, step.command)
					return
				}
			}
			if _, err := io.WriteString(peer, step.reply); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	result, err := client.SendWithSTARTTLS(t.Context(), conn, time.Second,
		"alice@a.test", []string{"bob@b.test"}, "interrupted\r\n", trusted, true)
	if scriptErr := <-done; scriptErr != nil {
		t.Fatal(scriptErr)
	}
	if err == nil || result.DataCode != 0 || result.Uncertain {
		t.Fatalf("wanted interrupted upgrade before DATA, got %+v, %v", result, err)
	}
}
