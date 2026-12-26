package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/maneeshsagar/mail-mouse/internal/smtp/client"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/server"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
	"github.com/maneeshsagar/mail-mouse/internal/storage"
)

func TestLocalMXExchange(t *testing.T) {
	a, aPort := startLocalMTA(t, "alice@a.test")
	b, bPort := startLocalMTA(t, "bob@b.test")
	send := func(to string) (string, error) {
		t.Helper()
		args := []string{"-mx", "-to", to, "-mx-a-port", aPort, "-mx-b-port", bPort}
		var out bytes.Buffer
		err := run(t.Context(), args, &out, io.Discard)
		return strings.TrimSpace(out.String()), err
	}

	for _, tc := range []struct {
		to, from, port, dir, raw, id, domain string
	}{
		{"bob@b.test", "alice@a.test", bPort, b, aToB, "<day06-a-to-b@a.test>", "b.test"},
		{"alice@a.test", "bob@b.test", aPort, a, bToA, "<day06-b-to-a@b.test>", "a.test"},
	} {
		t.Run(tc.domain, func(t *testing.T) {
			for attempt := 1; attempt <= 2; attempt++ {
				out, err := send(tc.to)
				wantRoute := fmt.Sprintf("MX %s -> mx.%s. (127.0.0.1:%s)", tc.domain, tc.domain, tc.port)
				want := wantRoute + "\nRCPT TO " + tc.to + ": 250\nDATA 250: SMTP peer accepted " + tc.id
				if err != nil || out != want {
					t.Fatalf("output = %q, err = %v, want %q", out, err, want)
				}
				entries := readSpool(t, tc.dir, attempt)
				for _, filename := range entries {
					rawFile, err := os.ReadFile(filepath.Join(tc.dir, filename))
					if err != nil {
						t.Fatal(err)
					}
					var saved struct {
						Envelope session.Envelope
						Raw      string
					}
					if err := json.Unmarshal(rawFile, &saved); err != nil {
						t.Fatal(err)
					}
					wantEnvelope := session.Envelope{From: tc.from, To: []string{tc.to}}
					if !reflect.DeepEqual(saved.Envelope, wantEnvelope) || saved.Raw != tc.raw ||
						!strings.Contains(saved.Raw, "\r\nMessage-ID: "+tc.id+"\r\n") {
						t.Fatalf("message %s did not preserve its envelope, ID and exact bytes", filename)
					}
				}
				t.Logf("%s; verified %s in %d distinct spool record(s)", wantRoute, tc.id, attempt)
			}
		})
	}
	out, err := send("unknown@b.test")
	if !errors.Is(err, client.ErrNoRecipientsAccepted) || !strings.Contains(out, "RCPT TO unknown@b.test: 550") || strings.Contains(out, "DATA") {
		t.Fatalf("unknown recipient output = %q, err = %v", out, err)
	}
	t.Log(out)
	readSpool(t, a, 2)
	readSpool(t, b, 2)
}

func TestLocalMXUnknownDomain(t *testing.T) {
	var out bytes.Buffer
	err := run(t.Context(), []string{"-mx", "-to", "someone@outside.test"}, &out, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "no local MX route") || out.Len() != 0 {
		t.Fatalf("want failure before selecting a route, got %q and %v", out.String(), err)
	}
}

func startLocalMTA(t *testing.T, recipient string) (string, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "spool")
	store, err := storage.OpenSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	smtp, err := session.New([]string{recipient}, store, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	port := fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- server.ServeSMTP(ctx, listener, 4, smtp) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("SMTP server did not shut down")
		}
	})
	return dir, port
}

func readSpool(t *testing.T, dir string, count int) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != count {
		t.Fatalf("expected %d committed records, got %v (%v)", count, entries, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), "message-") || filepath.Ext(entry.Name()) != ".json" {
			t.Fatalf("unexpected spool entry %s", entry.Name())
		}
		names = append(names, entry.Name())
	}
	return names
}
