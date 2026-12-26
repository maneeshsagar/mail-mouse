package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
)

func TestSpoolPersistsEnvelopeAndRawMessage(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "spool")
	spool, err := OpenSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	env := session.Envelope{From: "alice@a.test", To: []string{"bob@b.test"}}
	raw := "Subject: sample\r\n\r\n.hello\r\n"
	const received = "Received: from client.test by mail.lab.test with SMTP;\r\n Thu, 01 Jan 2026 12:00:00 +0000\r\n"
	for range 2 {
		if err := spool.Save(t.Context(), session.Delivery{Envelope: env, Raw: []byte(raw), Received: received}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := OpenSpool(dir); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatalf("entries = %v, err = %v", entries, err)
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || filepath.Ext(entry.Name()) != ".json" || info.Mode().Perm() != 0600 {
			t.Fatalf("unexpected spool entry %v (%v)", entry, err)
		}
		payload, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var record struct {
			Envelope session.Envelope
			Raw      string
			Received string
		}
		if err := json.Unmarshal(payload, &record); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(record.Envelope, env) || record.Raw != raw || record.Received != received {
			t.Fatalf("stored record = %+v", record)
		}
	}
}

func TestMissingSpoolFailsSave(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "spool")
	spool, err := OpenSpool(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, filepath.Join(parent, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := spool.Save(t.Context(), session.Delivery{Raw: []byte("test")}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected file system failure, got %v", err)
	}
}
