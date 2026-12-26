package integration

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maneeshsagar/mail-mouse/internal/smtp/client"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/server"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
	"github.com/maneeshsagar/mail-mouse/internal/storage"
)

func TestSMTPCommitsBeforeAcknowledging(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "spool")
	spool, err := storage.OpenSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	smtp, err := session.New([]string{"bob@b.test"}, spool, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- server.ServeSMTP(ctx, listener, 2, smtp) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("SMTP server did not shut down")
		}
	}()

	send := func() (client.Result, error) {
		t.Helper()
		conn, err := net.DialTimeout("tcp4", listener.Addr().String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		return client.Send(ctx, conn, time.Second, "alice@a.test", []string{"bob@b.test"}, "Subject: lab\r\n\r\n.hello\r\n")
	}
	result, err := send()
	if err != nil || result.DataCode != 250 {
		t.Fatalf("submission result = %+v, err = %v", result, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected one committed message after final 250, got %v (%v)", entries, err)
	}

	if err := os.Rename(dir, filepath.Join(parent, "moved")); err != nil {
		t.Fatal(err)
	}
	result, err = send()
	var rejection *client.ReplyError
	if result.DataCode != 451 || !errors.As(err, &rejection) || !rejection.Temporary() {
		t.Fatalf("expected temporary storage failure, got %+v (%v)", result, err)
	}
}
