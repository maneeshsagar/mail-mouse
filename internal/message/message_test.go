package message

import (
	"bytes"
	"fmt"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestComposeRoundTrip(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	body := []byte("One line\r\n\r\n.another line\r\n")
	from := mail.Address{Name: "Équipe du lab", Address: "alice@a.test"}
	to := []mail.Address{{Name: "ボブ", Address: "bob@b.test"}, {Name: "Group", Address: "team@b.test"}}
	raw, meta, err := New(from, to, "Café", body, now)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "\r\nbcc:") ||
		bytes.Contains(raw, []byte("Équipe")) || !bytes.Contains(raw, []byte("=?utf-8?")) {
		t.Fatalf("expected encoded headers without a Bcc field, got %q", raw)
	}
	parsed, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.From != from || len(parsed.To) != 2 || parsed.To[0] != to[0] || parsed.To[1] != to[1] ||
		parsed.Subject != "Café" || parsed.MessageID != meta.MessageID || !parsed.Date.Equal(now) || !bytes.Equal(parsed.Body, body) {
		t.Fatalf("unexpected parsed message %+v", parsed)
	}
	_, another, err := New(from, to, "Café", body, now)
	if err != nil || another.MessageID == meta.MessageID {
		t.Fatalf("expected a new Message-ID, got %q (%v)", another.MessageID, err)
	}
}

func TestParseFoldedHeadersAndPreserveBody(t *testing.T) {
	raw := []byte("Date: Thu, 01 Jan 2026 12:00:00 +0000\r\n" +
		"From: Alice <alice@a.test>\r\nSubject: first\r\n second\r\n" +
		"To: bob@b.test,\r\n alice@a.test\r\n\r\nSubject: body text\r\n\r\nNext\r\n")
	before := bytes.Clone(raw)
	parsed, err := Parse(raw)
	if err != nil || parsed.Subject != "first second" || len(parsed.To) != 2 ||
		string(parsed.Body) != "Subject: body text\r\n\r\nNext\r\n" || !bytes.Equal(raw, before) {
		t.Fatalf("folded message = %+v (%v)", parsed, err)
	}
}

func TestMissingAndInvalidHeaders(t *testing.T) {
	date := "Date: Thu, 01 Jan 2026 12:00:00 +0000\r\n"
	from := "From: alice@a.test\r\n"
	for _, raw := range []string{
		date + "\r\n", from + "\r\n", date + from, date + from + from + "\r\n",
		date + from + "Subject: bare\nLF\r\n\r\n",
		date + from + "Message-ID: unbracketed\r\n\r\n",
		date + from + "To: not-an-address\r\n\r\n",
	} {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("accepted invalid message %q", raw)
		}
	}
	if _, err := Parse([]byte(date + from + "\r\n")); err != nil {
		t.Errorf("optional fields should be optional: %v", err)
	}
}

func TestComposeRejectsHeaderInjection(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Metadata)
	}{
		{"subject", func(m *Metadata) { m.Subject = "Hi\r\nBcc: hidden@b.test" }},
		{"from address", func(m *Metadata) { m.From.Address = "alice@a.test\nBcc: hidden@b.test" }},
		{"from name", func(m *Metadata) { m.From.Name = "Alice\r\nCc: outside@b.test" }},
		{"to address", func(m *Metadata) { m.To[0].Address = "bob@b.test\r\nCc: outside@b.test" }},
		{"to name", func(m *Metadata) { m.To[0].Name = "Bob\x00" }},
		{"ID", func(m *Metadata) { m.MessageID = "<example@a.test>\r\nBcc: hidden@b.test" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta := Metadata{
				Date: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC), MessageID: "<example@a.test>",
				From: mail.Address{Address: "alice@a.test"}, To: []mail.Address{{Address: "bob@b.test"}},
			}
			tc.edit(&meta)
			if raw, err := Compose(meta, nil); err == nil || raw != nil {
				t.Fatalf("accepted invalid header: %q (%v)", raw, err)
			}
		})
	}
}

func ExampleCompose() {
	meta := Metadata{
		Date: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC), MessageID: "<example@a.test>",
		From: mail.Address{Address: "alice@a.test"},
		To:   []mail.Address{{Address: "team@b.test"}}, Subject: "Lab demo",
	}
	raw, err := Compose(meta, []byte("Hello, Bob.\r\n"))
	if err != nil {
		panic(err)
	}
	parsed, err := Parse(raw)
	if err != nil {
		panic(err)
	}
	fmt.Println("Envelope recipient: bob@b.test")
	fmt.Println("Visible To:", parsed.To[0].Address)
	fmt.Println("Body:", strings.TrimSpace(string(parsed.Body)))
	// Output:
	// Envelope recipient: bob@b.test
	// Visible To: team@b.test
	// Body: Hello, Bob.
}
