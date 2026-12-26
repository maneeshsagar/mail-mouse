package server

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"
)

const testDeadline = 3 * time.Second

func startTransport(t *testing.T, cap int, timeout time.Duration) (string, func()) {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	var serveErr error
	go func() {
		defer close(done)
		serveErr = ServeTransport(ctx, listener, cap, timeout)
	}()
	stop := func() {
		t.Helper()
		cancel()
		select {
		case <-done:
			if serveErr != nil {
				t.Error(serveErr)
			}
		case <-time.After(testDeadline):
			t.Error("server did not shut down")
		}
	}
	t.Cleanup(stop)
	return listener.Addr().String(), stop
}

func dialTransport(t *testing.T, addr string) (*net.TCPConn, *bufio.Reader) {
	t.Helper()
	conn, err := net.DialTimeout("tcp4", addr, testDeadline)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(testDeadline)); err != nil {
		t.Fatal(err)
	}
	return conn.(*net.TCPConn), bufio.NewReader(conn)
}

func wantLine(t *testing.T, reader *bufio.Reader, want string) {
	t.Helper()
	got, err := reader.ReadString('\n')
	if err != nil || got != want {
		t.Fatalf("read %q, %v; want %q", got, err, want)
	}
}

func writeInput(t *testing.T, conn net.Conn, input string) {
	t.Helper()
	if _, err := io.WriteString(conn, input); err != nil {
		t.Fatal(err)
	}
}

func wantClosed(t *testing.T, reader *bufio.Reader) {
	t.Helper()
	b, err := reader.ReadByte()
	if !errors.Is(err, io.EOF) && !errors.Is(err, syscall.ECONNRESET) {
		t.Fatalf("read byte %q, %v; want connection closed", b, err)
	}
}

func TestTransportConcurrentClientsAndShutdown(t *testing.T) {
	addr, stop := startTransport(t, 2, testDeadline)
	first, firstReader := dialTransport(t, addr)
	wantLine(t, firstReader, "OpenMail Lab TCP exercise\r\n")
	writeInput(t, first, "first\r")

	second, secondReader := dialTransport(t, addr)
	wantLine(t, secondReader, "OpenMail Lab TCP exercise\r\n")
	writeInput(t, second, strings.Repeat("x", MaxLineBytes-2)+"\r\n")
	wantLine(t, secondReader, "OK\r\n")

	_, extraReader := dialTransport(t, addr)
	wantClosed(t, extraReader)

	writeInput(t, first, "\nnext\r\n")
	wantLine(t, firstReader, "OK\r\n")
	wantLine(t, firstReader, "OK\r\n")
	stop()
	wantClosed(t, firstReader)
	wantClosed(t, secondReader)
	conn, err := net.DialTimeout("tcp4", addr, testDeadline)
	if err == nil {
		conn.Close()
		t.Fatal("listener still accepts connections after shutdown")
	}
}

func TestTransportClosesInvalidOrIdleSessions(t *testing.T) {
	for _, tc := range []struct {
		name      string
		input     string
		halfClose bool
	}{
		{name: "bare LF", input: "bad\n"},
		{name: "bare CR in payload", input: "bad\rline\r\n"},
		{name: "oversized", input: strings.Repeat("x", MaxLineBytes-1) + "\r\n"},
		{name: "full buffer without terminator", input: strings.Repeat("x", MaxLineBytes)},
		{name: "EOF mid-line", input: "partial\r", halfClose: true},
		{name: "idle"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			addr, _ := startTransport(t, 1, 500*time.Millisecond)
			conn, reader := dialTransport(t, addr)
			wantLine(t, reader, "OpenMail Lab TCP exercise\r\n")
			if tc.input != "" {
				writeInput(t, conn, tc.input)
			}
			if tc.halfClose {
				if err := conn.CloseWrite(); err != nil {
					t.Fatal(err)
				}
			}
			wantClosed(t, reader)
		})
	}
}

func TestWriteDeadlineWithUnreadPeer(t *testing.T) {
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	done := make(chan error, 1)
	go func() {
		done <- writeLine(conn, 20*time.Millisecond, "OK\r\n")
	}()
	select {
	case err := <-done:
		var netErr net.Error
		if !errors.As(err, &netErr) || !netErr.Timeout() {
			t.Fatalf("write error = %v, want timeout", err)
		}
	case <-time.After(testDeadline):
		t.Fatal("write did not terminate")
	}
}

func TestFragmentedCRLF(t *testing.T) {
	conn, peer := net.Pipe()
	defer peer.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer conn.Close()
		exchangeLines(conn, testDeadline)
	}()
	defer func() {
		peer.Close()
		<-done
	}()
	if err := peer.SetDeadline(time.Now().Add(testDeadline)); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(peer)
	wantLine(t, reader, "OpenMail Lab TCP exercise\r\n")
	// A pipe write completes only after the other end reads it.
	writeInput(t, peer, "split\r")
	writeInput(t, peer, "\n")
	wantLine(t, reader, "OK\r\n")
}
