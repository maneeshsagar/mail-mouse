package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maneeshsagar/mail-mouse/internal/message"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
)

func TestComposeDeliverySeparatesEnvelopeAndHeaders(t *testing.T) {
	dir, port := startLocalMTA(t, "bob@b.test")
	var out bytes.Buffer
	if err := run(t.Context(), []string{"-compose", "-addr", "127.0.0.1:" + port}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	entry := readSpool(t, dir, 1)[0]
	payload, err := os.ReadFile(filepath.Join(dir, entry))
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
	parsed, err := message.Parse([]byte(record.Raw))
	if err != nil {
		t.Fatal(err)
	}
	if record.Envelope.From != "alice@a.test" || len(record.Envelope.To) != 1 || record.Envelope.To[0] != "bob@b.test" ||
		len(parsed.To) != 1 || parsed.To[0].Address != "team@lab.test" || parsed.From.Name != "Équipe du lab" ||
		string(parsed.Body) != ".hello\r\n" {
		t.Fatalf("unexpected envelope and message: %+v %+v", record.Envelope, parsed)
	}
	if !strings.Contains(out.String(), "DATA 250: SMTP peer accepted "+parsed.MessageID) {
		t.Fatalf("acceptance does not name saved message: %s", out.String())
	}
	if !strings.HasPrefix(record.Received, "Received: from client.test ([127.0.0.1]) by mail.lab.test with ESMTP;\r\n ") ||
		strings.Contains(record.Raw, record.Received) ||
		strings.Contains(strings.ToLower(record.Raw), "\r\nbcc:") {
		t.Fatalf("unexpected raw message or trace: %q, %q", record.Raw, record.Received)
	}
	t.Logf("verified envelope RCPT TO=%s, header To=%s, Message-ID=%s, separate Received trace",
		record.Envelope.To[0], parsed.To[0].Address, parsed.MessageID)
}
