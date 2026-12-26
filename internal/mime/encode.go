// Package mime encodes and decodes the lab's MIME subset.
// HTML is returned as data. Attachment filenames are labels.
package mime

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	stdmime "mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"strings"
	"unicode/utf8"
)

const (
	MaxWireBytes       = 1 << 20
	maxTextBytes       = 64 << 10
	maxAttachmentBytes = 256 << 10
	maxAttachmentTotal = 512 << 10
	maxAttachments     = 4
)

type Attachment struct {
	Filename string
	Data     []byte
}

type Content struct {
	Plain       string
	HTML        string
	Attachments []Attachment
}

type Entity struct {
	ContentType      string
	TransferEncoding string
	Body             []byte
}

func Encode(content Content) (Entity, error) {
	plain, err := encodeText("text/plain", content.Plain)
	if err != nil {
		return Entity{}, err
	}
	body := plain
	if content.HTML != "" {
		html, err := encodeText("text/html", content.HTML)
		if err != nil {
			return Entity{}, err
		}
		body, err = encodeMultipart("multipart/alternative", []part{{entity: plain}, {entity: html}})
		if err != nil {
			return Entity{}, err
		}
	}
	if len(content.Attachments) == 0 {
		return body, nil
	}
	if len(content.Attachments) > maxAttachments {
		return Entity{}, errors.New("too many attachments")
	}
	parts := []part{{entity: body}}
	total := 0
	for _, attachment := range content.Attachments {
		if err := validateFilename(attachment.Filename); err != nil {
			return Entity{}, err
		}
		if len(attachment.Data) > maxAttachmentBytes || len(attachment.Data) > maxAttachmentTotal-total {
			return Entity{}, errors.New("attachment size exceeds lab limit")
		}
		total += len(attachment.Data)
		parts = append(parts, part{
			entity: Entity{
				ContentType: "application/octet-stream", TransferEncoding: "base64",
				Body: encodeBase64(attachment.Data),
			},
			disposition: stdmime.FormatMediaType("attachment", map[string]string{"filename": attachment.Filename}),
		})
	}
	return encodeMultipart("multipart/mixed", parts)
}

func encodeText(mediaType, value string) (Entity, error) {
	if err := validateText(value); err != nil {
		return Entity{}, err
	}
	var out bytes.Buffer
	writer := quotedprintable.NewWriter(&out)
	if _, err := writer.Write([]byte(value)); err != nil {
		return Entity{}, err
	}
	if err := writer.Close(); err != nil {
		return Entity{}, err
	}
	// A complete SMTP DATA line is required if this entity is sent at the
	// message root. Encode a final soft break to retain the decoded bytes.
	if out.Len() != 0 && !bytes.HasSuffix(out.Bytes(), []byte("\r\n")) {
		out.WriteString("=\r\n")
	}
	return Entity{ContentType: mediaType + "; charset=utf-8", TransferEncoding: "quoted-printable", Body: out.Bytes()}, nil
}

func validateText(value string) error {
	if len(value) > maxTextBytes || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return errors.New("text part must be bounded UTF-8 without NUL")
	}
	for i := range len(value) {
		switch value[i] {
		case '\r':
			if i+1 == len(value) || value[i+1] != '\n' {
				return errors.New("text part requires CRLF line endings")
			}
		case '\n':
			if i == 0 || value[i-1] != '\r' {
				return errors.New("text part requires CRLF line endings")
			}
		}
	}
	return nil
}

func encodeBase64(data []byte) []byte {
	const lineWidth = 76
	encoded := base64.StdEncoding.EncodeToString(data)
	var wrapped bytes.Buffer
	for len(encoded) > lineWidth {
		wrapped.WriteString(encoded[:lineWidth])
		wrapped.WriteString("\r\n")
		encoded = encoded[lineWidth:]
	}
	wrapped.WriteString(encoded)
	return wrapped.Bytes()
}

type part struct {
	entity      Entity
	disposition string
}

func encodeMultipart(mediaType string, parts []part) (Entity, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, p := range parts {
		header := textproto.MIMEHeader{"Content-Type": {p.entity.ContentType}}
		if p.entity.TransferEncoding != "" {
			header.Set("Content-Transfer-Encoding", p.entity.TransferEncoding)
		}
		if p.disposition != "" {
			header.Set("Content-Disposition", p.disposition)
		}
		dst, err := writer.CreatePart(header)
		if err != nil {
			return Entity{}, err
		}
		if _, err := dst.Write(p.entity.Body); err != nil {
			return Entity{}, err
		}
	}
	if err := writer.Close(); err != nil {
		return Entity{}, err
	}
	if body.Len() > MaxWireBytes {
		return Entity{}, fmt.Errorf("encoded %s exceeds the SMTP size limit", mediaType)
	}
	return Entity{
		ContentType: stdmime.FormatMediaType(mediaType, map[string]string{"boundary": writer.Boundary()}),
		Body:        body.Bytes(),
	}, nil
}

// Allow only a short ASCII filename component and reject paths outright.
func validateFilename(name string) error {
	if len(name) == 0 || len(name) > 100 || name[0] == '.' || strings.TrimSpace(name) != name || strings.HasSuffix(name, ".") {
		return errors.New("unsafe attachment filename")
	}
	for i := range len(name) {
		b := name[i]
		if !(b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' ||
			b == '.' || b == '-' || b == '_' || b == ' ') {
			return errors.New("unsafe attachment filename")
		}
	}
	return nil
}
