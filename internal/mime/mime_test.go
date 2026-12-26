package mime

import (
	"bytes"
	"encoding/base64"
	"fmt"
	stdmime "mime"
	"net/mail"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/maneeshsagar/mail-mouse/internal/message"
)

func wireMessage(t *testing.T, entity Entity) []byte {
	t.Helper()
	meta := message.Metadata{
		Date: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC), MessageID: "<mime@a.test>",
		From: mail.Address{Address: "alice@a.test"}, To: []mail.Address{{Address: "bob@b.test"}},
		MIME: &message.MIMEHeaders{ContentType: entity.ContentType, TransferEncoding: entity.TransferEncoding},
	}
	raw, err := message.Compose(meta, entity.Body)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestRoundTrip(t *testing.T) {
	for _, tc := range []Content{
		{},
		{Plain: "Café\r\nlast line without a line break"},
		{Plain: "Café\r\n" + strings.Repeat("x", 150), HTML: "<p>Équipe</p>\r\n"},
		{
			Plain: "Café\r\n",
			HTML:  "<p>Équipe</p>",
			Attachments: []Attachment{
				{Filename: "data.bin", Data: bytes.Repeat([]byte{0, 0xff, 0x0d, 0x0a}, 70)},
				{Filename: "empty.bin", Data: []byte{}},
			},
		},
	} {
		entity, err := Encode(tc)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(wireMessage(t, entity))
		if err != nil || !reflect.DeepEqual(got, tc) {
			t.Fatalf("decode differed from source: got %+v, err %v", got, err)
		}
	}
}

func TestBase64WireLineWidth(t *testing.T) {
	data := bytes.Repeat([]byte{0, 1, 2, 0xff}, 75)
	encoded := encodeBase64(data)
	lines := bytes.Split(encoded, []byte("\r\n"))
	if len(lines) < 2 {
		t.Fatal("attachment was not wrapped")
	}
	for _, line := range lines {
		if len(line) > 76 {
			t.Errorf("encoded line has %d characters", len(line))
		}
	}
	decoded, err := base64.StdEncoding.DecodeString(string(encoded))
	if err != nil || !bytes.Equal(data, decoded) {
		t.Fatalf("binary bytes did not round-trip: %v", err)
	}
}

func TestMalformedBoundaries(t *testing.T) {
	entity, err := Encode(Content{Plain: "hi", HTML: "<p>hi</p>", Attachments: []Attachment{{Filename: "data.bin", Data: []byte("hi")}}})
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := stdmime.ParseMediaType(entity.ContentType)
	if err != nil {
		t.Fatal(err)
	}
	boundary := params["boundary"]
	closing := []byte("--" + boundary + "--\r\n")
	if !bytes.HasSuffix(entity.Body, closing) {
		t.Fatal("fixture was not correctly terminated")
	}
	for _, broken := range []Entity{
		{ContentType: "multipart/mixed", Body: entity.Body},
		{ContentType: "multipart/mixed; boundary=wrong", Body: entity.Body},
		{ContentType: entity.ContentType, Body: bytes.TrimSuffix(entity.Body, closing)},
		{ContentType: entity.ContentType, Body: bytes.Replace(entity.Body, closing, []byte("--"+boundary+"-\r\n"), 1)},
	} {
		if _, err := Decode(wireMessage(t, broken)); err == nil {
			t.Errorf("accepted malformed boundary for %q", broken.ContentType)
		}
	}
}

func TestUnsafeFilenameAndAttachmentLimits(t *testing.T) {
	for _, name := range []string{"../escape.bin", "..\\escape.bin", "/absolute.bin", "C:drive.bin", ".hidden", "a\r\nBcc.bin", "evil.", " x.bin"} {
		if _, err := Encode(Content{Attachments: []Attachment{{Filename: name, Data: []byte("hi")}}}); err == nil {
			t.Errorf("accepted unsafe filename %q", name)
		}
	}
	if _, err := Encode(Content{Attachments: []Attachment{{Filename: "large.bin", Data: make([]byte, maxAttachmentBytes+1)}}}); err == nil {
		t.Error("accepted oversized attachment during encoding")
	}
	plain, err := encodeText("text/plain", "sample")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		encoded []byte
	}{
		{"../escape.bin", []byte("aGk=")},
		{"..\\escape.bin", []byte("aGk=")},
		{"large.bin", encodeBase64(make([]byte, maxAttachmentBytes+1))},
		{"bad.bin", []byte("a!==")},
	} {
		mixed, err := encodeMultipart("multipart/mixed", []part{
			{entity: plain},
			{entity: Entity{ContentType: "application/octet-stream", TransferEncoding: "base64", Body: tc.encoded},
				disposition: stdmime.FormatMediaType("attachment", map[string]string{"filename": tc.name})},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Decode(wireMessage(t, mixed)); err == nil {
			t.Errorf("accepted malformed attachment %q", tc.name)
		}
	}

	parts := []part{{entity: plain}}
	for i := range 3 {
		parts = append(parts, part{
			entity:      Entity{ContentType: "application/octet-stream", TransferEncoding: "base64", Body: encodeBase64(make([]byte, 175<<10))},
			disposition: fmt.Sprintf("attachment; filename=sample%d.bin", i),
		})
	}
	mixed, err := encodeMultipart("multipart/mixed", parts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(wireMessage(t, mixed)); err == nil {
		t.Fatal("accepted attachments above the aggregate decoded limit")
	}
	if _, err := Decode(make([]byte, MaxWireBytes+1)); err == nil {
		t.Fatal("accepted oversized MIME wire message")
	}
}
