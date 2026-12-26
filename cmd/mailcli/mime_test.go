package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	mimemail "github.com/maneeshsagar/mail-mouse/internal/mime"
)

func TestMIMEAttachmentThroughSMTP(t *testing.T) {
	dir, port := startLocalMTA(t, "bob@b.test")
	var out bytes.Buffer
	if err := run(t.Context(), []string{"-mime", "-addr", "127.0.0.1:" + port}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, readSpool(t, dir, 1)[0])
	wire, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var record struct {
		Raw string
	}
	if err := json.Unmarshal(wire, &record); err != nil {
		t.Fatal(err)
	}
	got, err := mimemail.Decode([]byte(record.Raw))
	if err != nil || !reflect.DeepEqual(got, sampleMIME()) {
		t.Fatalf("stored MIME differs from original: %+v, %v", got, err)
	}
	if !strings.Contains(out.String(), "DATA 250: SMTP peer accepted") {
		t.Fatalf("missing SMTP acceptance: %q", out.String())
	}
	out.Reset()
	if err := run(t.Context(), []string{"-inspect-mime", path}, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "HTML alternative:") || !strings.Contains(out.String(), "Attachment: sample.bin (5 bytes)") {
		t.Fatalf("unexpected MIME inspection output: %q", out.String())
	}
	t.Logf("SMTP round trip recovered all text and binary bytes; MIME summary:\n%s", out.String())
}
