package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	mimemail "github.com/maneeshsagar/mail-mouse/internal/mime"
)

func inspectMIMESpool(path string, out io.Writer) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	// JSON may escape an ASCII byte as six characters. Leave room for the
	// envelope and receiver trace while bounding the entire record read.
	const maxRecordBytes = 7 * mimemail.MaxWireBytes
	if !info.Mode().IsRegular() || info.Size() > maxRecordBytes {
		return errors.New("expected a bounded regular spool file")
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	wire, err := io.ReadAll(io.LimitReader(file, maxRecordBytes+1))
	if err != nil {
		return err
	}
	if len(wire) > maxRecordBytes {
		return errors.New("spool record exceeds lab limit")
	}
	var record struct {
		Raw string
	}
	if err := json.Unmarshal(wire, &record); err != nil {
		return fmt.Errorf("read spool record: %w", err)
	}
	content, err := mimemail.Decode([]byte(record.Raw))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Plain text: %d bytes\n", len(content.Plain))
	if content.HTML != "" {
		fmt.Fprintf(out, "HTML alternative: %d bytes\n", len(content.HTML))
	}
	for _, attachment := range content.Attachments {
		fmt.Fprintf(out, "Attachment: %s (%d bytes)\n", attachment.Filename, len(attachment.Data))
	}
	return nil
}
