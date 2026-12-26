// Package message composes and inspects the lab's RFC 5322 message subset.
// SMTP envelope addresses are provided separately by the caller.
package message

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxWireBytes = 1 << 20

type MIMEHeaders struct {
	ContentType      string
	TransferEncoding string
}

type Metadata struct {
	Date      time.Time
	MessageID string
	From      mail.Address
	To        []mail.Address
	Subject   string
	MIME      *MIMEHeaders
}

type Parsed struct {
	Metadata
	Body []byte
}

// New composes a 7-bit message with a new identifier and the supplied date.
// Blind recipients belong in the SMTP envelope, outside Metadata.
func New(from mail.Address, to []mail.Address, subject string, body []byte, now time.Time) ([]byte, Metadata, error) {
	meta, err := NewMetadata(from, to, subject, now)
	if err != nil {
		return nil, Metadata{}, err
	}
	raw, err := Compose(meta, body)
	return raw, meta, err
}

// NewMetadata creates originator fields for a plain or MIME message.
func NewMetadata(from mail.Address, to []mail.Address, subject string, now time.Time) (Metadata, error) {
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return Metadata{}, fmt.Errorf("generate message identifier: %w", err)
	}
	return Metadata{
		Date: now, MessageID: "<" + hex.EncodeToString(id) + "@mail.lab.test>",
		From: from, To: to, Subject: subject,
	}, nil
}

// Compose writes message headers and the caller's canonical CRLF body.
func Compose(meta Metadata, body []byte) ([]byte, error) {
	if meta.Date.IsZero() || meta.Date.Year() < 1900 || meta.Date.Year() > 9999 || !validID(meta.MessageID) {
		return nil, errors.New("message requires a valid Date and Message-ID")
	}
	if !validMailbox(meta.From.Address) || !safeHeaderValue(meta.From.Name) {
		return nil, errors.New("invalid From header address")
	}
	if !safeHeaderValue(meta.Subject) {
		return nil, errors.New("invalid Subject header")
	}
	if len(meta.To) > 100 || len(body) > maxWireBytes {
		return nil, errors.New("message exceeds lab size limits")
	}

	var headers strings.Builder
	fmt.Fprintf(&headers, "Date: %s\r\nMessage-ID: %s\r\nFrom: %s\r\n",
		meta.Date.UTC().Format(time.RFC1123Z), meta.MessageID, meta.From.String())
	if len(meta.To) != 0 {
		encoded := make([]string, 0, len(meta.To))
		for _, to := range meta.To {
			if !validMailbox(to.Address) || !safeHeaderValue(to.Name) {
				return nil, errors.New("invalid To header address")
			}
			encoded = append(encoded, to.String())
		}
		fmt.Fprintf(&headers, "To: %s\r\n", strings.Join(encoded, ",\r\n "))
	}
	fmt.Fprintf(&headers, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", meta.Subject))
	if meta.MIME != nil {
		if !safeHeaderValue(meta.MIME.ContentType) {
			return nil, errors.New("invalid MIME Content-Type")
		}
		mediaType, params, err := mime.ParseMediaType(meta.MIME.ContentType)
		if err != nil {
			return nil, errors.New("invalid MIME Content-Type")
		}
		fmt.Fprintf(&headers, "MIME-Version: 1.0\r\nContent-Type: %s\r\n", mime.FormatMediaType(mediaType, params))
		switch meta.MIME.TransferEncoding {
		case "":
		case "quoted-printable", "base64", "7bit":
			fmt.Fprintf(&headers, "Content-Transfer-Encoding: %s\r\n", meta.MIME.TransferEncoding)
		default:
			return nil, errors.New("invalid MIME transfer encoding")
		}
	}
	headers.WriteString("\r\n")
	if headers.Len()+len(body) > maxWireBytes {
		return nil, errors.New("message exceeds lab size limits")
	}
	raw := append([]byte(headers.String()), body...)
	if err := validateWire(raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// Parse returns metadata and a view of the original body bytes. It doesn't
// rewrite the raw message. Date and a single From author are required.
func Parse(raw []byte) (Parsed, error) {
	if err := validateWire(raw); err != nil {
		return Parsed{}, err
	}
	_, body, ok := bytes.Cut(raw, []byte("\r\n\r\n"))
	if !ok {
		return Parsed{}, errors.New("message requires a blank line after its headers")
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return Parsed{}, fmt.Errorf("read message headers: %w", err)
	}
	for _, name := range []string{"Date", "From", "To", "Subject", "Message-Id"} {
		if len(msg.Header[name]) > 1 {
			return Parsed{}, fmt.Errorf("duplicate %s header", name)
		}
	}
	date, err := msg.Header.Date()
	if err != nil {
		return Parsed{}, errors.New("message requires a valid Date header")
	}
	dec := &mime.WordDecoder{}
	addresses := mail.AddressParser{WordDecoder: dec}
	from, err := addresses.Parse(msg.Header.Get("From"))
	if err != nil || !validMailbox(from.Address) {
		return Parsed{}, errors.New("message requires one valid From address")
	}
	var to []mail.Address
	if header := msg.Header.Get("To"); header != "" {
		parsed, err := addresses.ParseList(header)
		if err != nil {
			return Parsed{}, errors.New("invalid To header")
		}
		for _, addr := range parsed {
			if !validMailbox(addr.Address) {
				return Parsed{}, errors.New("invalid To header address")
			}
			to = append(to, *addr)
		}
	}
	subject, err := dec.DecodeHeader(msg.Header.Get("Subject"))
	if err != nil {
		return Parsed{}, errors.New("invalid Subject encoding")
	}
	id := msg.Header.Get("Message-ID")
	if id != "" && !validID(id) {
		return Parsed{}, errors.New("invalid Message-ID header")
	}
	return Parsed{Metadata: Metadata{
		Date: date, MessageID: id, From: *from, To: to, Subject: subject,
	}, Body: body}, nil
}

func safeHeaderValue(s string) bool {
	if len(s) > 998 || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func validMailbox(s string) bool {
	if len(s) > 254 || !strings.Contains(s, "@") || strings.ContainsAny(s, "<>\"()[]") {
		return false
	}
	for i := range len(s) {
		if s[i] <= ' ' || s[i] >= 127 {
			return false
		}
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Name == "" && addr.Address == s
}

func validID(s string) bool {
	return strings.HasPrefix(s, "<") && strings.HasSuffix(s, ">") && validMailbox(s[1:len(s)-1])
}

func validateWire(raw []byte) error {
	if len(raw) > maxWireBytes {
		return errors.New("message exceeds 1 MiB")
	}
	for len(raw) != 0 {
		line, rest, ok := bytes.Cut(raw, []byte("\r\n"))
		if !ok || len(line) > 998 {
			return errors.New("message requires CRLF lines of at most 998 content bytes")
		}
		for _, b := range line {
			if b != '\t' && (b < ' ' || b > '~') {
				return errors.New("message requires printable 7-bit text or tabs")
			}
		}
		raw = rest
	}
	return nil
}
