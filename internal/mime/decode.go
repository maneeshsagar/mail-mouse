package mime

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	stdmime "mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"strings"
)

// Decode accepts a UTF-8 plain body, a plain/HTML alternative, or mixed
// containing one such body followed by Base64 attachments.
func Decode(raw []byte) (Content, error) {
	if len(raw) > MaxWireBytes {
		return Content{}, errors.New("MIME message exceeds SMTP size limit")
	}
	for i, b := range raw {
		if b >= 128 || b == 0 || b == '\r' && (i+1 == len(raw) || raw[i+1] != '\n') ||
			b == '\n' && (i == 0 || raw[i-1] != '\r') {
			return Content{}, errors.New("MIME message requires 7-bit CRLF wire data")
		}
	}
	if !bytes.Contains(raw, []byte("\r\n\r\n")) {
		return Content{}, errors.New("MIME message requires a blank line after its headers")
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return Content{}, err
	}
	if versions := msg.Header["Mime-Version"]; len(versions) != 1 || versions[0] != "1.0" {
		return Content{}, errors.New("expected MIME-Version: 1.0")
	}
	root, err := parseHeaders(textproto.MIMEHeader(msg.Header))
	if err != nil {
		return Content{}, err
	}
	if root.mediaType != "multipart/mixed" {
		return decodeBody(root, msg.Body)
	}

	mixed, err := root.multipart(msg.Body)
	if err != nil {
		return Content{}, err
	}
	main, headers, err := nextPart(mixed)
	if err != nil {
		return Content{}, fmt.Errorf("read mixed body: %w", err)
	}
	result, err := decodeBody(headers, main)
	if err != nil {
		return Content{}, err
	}
	total := 0
	for {
		p, h, err := nextPart(mixed)
		if err == io.EOF {
			return result, nil
		}
		if err != nil {
			return Content{}, err
		}
		if len(result.Attachments) == maxAttachments {
			return Content{}, errors.New("too many attachments")
		}
		if h.mediaType != "application/octet-stream" || h.encoding != "base64" {
			return Content{}, errors.New("expected a Base64 binary attachment")
		}
		disposition, params, err := stdmime.ParseMediaType(h.disposition)
		if err != nil || disposition != "attachment" {
			return Content{}, errors.New("expected an attachment disposition")
		}
		name := params["filename"]
		if err := validateFilename(name); err != nil {
			return Content{}, err
		}
		data, err := readBounded(base64.NewDecoder(base64.StdEncoding.Strict(), p),
			min(maxAttachmentBytes, maxAttachmentTotal-total))
		if err != nil {
			return Content{}, fmt.Errorf("decode attachment: %w", err)
		}
		total += len(data)
		result.Attachments = append(result.Attachments, Attachment{Filename: name, Data: data})
	}
}

type entityHeaders struct {
	mediaType   string
	params      map[string]string
	encoding    string
	disposition string
}

func parseHeaders(header textproto.MIMEHeader) (entityHeaders, error) {
	for _, key := range []string{"Content-Type", "Content-Transfer-Encoding", "Content-Disposition"} {
		if len(header.Values(key)) > 1 {
			return entityHeaders{}, errors.New("duplicate MIME part header")
		}
	}
	mediaType, params, err := stdmime.ParseMediaType(header.Get("Content-Type"))
	if err != nil {
		return entityHeaders{}, fmt.Errorf("parse MIME Content-Type: %w", err)
	}
	return entityHeaders{
		mediaType: mediaType, params: params,
		encoding:    strings.ToLower(strings.TrimSpace(header.Get("Content-Transfer-Encoding"))),
		disposition: header.Get("Content-Disposition"),
	}, nil
}

func (h entityHeaders) multipart(body io.Reader) (*multipart.Reader, error) {
	if h.encoding != "" && h.encoding != "7bit" || h.disposition != "" {
		return nil, errors.New("unsupported multipart headers")
	}
	boundary := h.params["boundary"]
	if err := multipart.NewWriter(io.Discard).SetBoundary(boundary); err != nil {
		return nil, fmt.Errorf("invalid MIME boundary: %w", err)
	}
	return multipart.NewReader(body, boundary), nil
}

func nextPart(r *multipart.Reader) (*multipart.Part, entityHeaders, error) {
	part, err := r.NextRawPart()
	if err != nil {
		return nil, entityHeaders{}, err
	}
	header, err := parseHeaders(part.Header)
	return part, header, err
}

func decodeBody(h entityHeaders, body io.Reader) (Content, error) {
	switch h.mediaType {
	case "text/plain":
		text, err := decodeText(h, body)
		return Content{Plain: text}, err
	case "multipart/alternative":
		alternative, err := h.multipart(body)
		if err != nil {
			return Content{}, err
		}
		var result Content
		for i, kind := range []string{"text/plain", "text/html"} {
			p, headers, err := nextPart(alternative)
			if err != nil || headers.mediaType != kind {
				return Content{}, fmt.Errorf("expected %s in MIME alternative", kind)
			}
			text, err := decodeText(headers, p)
			if err != nil {
				return Content{}, err
			}
			if i == 0 {
				result.Plain = text
			} else {
				result.HTML = text
			}
		}
		if _, err := alternative.NextRawPart(); err != io.EOF {
			return Content{}, errors.New("expected closing MIME alternative boundary")
		}
		return result, nil
	default:
		return Content{}, errors.New("unsupported MIME body structure")
	}
}

func decodeText(h entityHeaders, r io.Reader) (string, error) {
	charset := strings.ToLower(h.params["charset"])
	if charset != "" && charset != "utf-8" && charset != "us-ascii" || h.disposition != "" {
		return "", errors.New("unsupported MIME text headers")
	}
	switch h.encoding {
	case "", "7bit":
	case "quoted-printable":
		r = quotedprintable.NewReader(r)
	case "base64":
		r = base64.NewDecoder(base64.StdEncoding.Strict(), r)
	default:
		return "", errors.New("unsupported MIME transfer encoding")
	}
	raw, err := readBounded(r, maxTextBytes)
	if err != nil {
		return "", err
	}
	if charset != "utf-8" {
		for _, b := range raw {
			if b >= 128 {
				return "", errors.New("non-ASCII data in ASCII MIME text")
			}
		}
	}
	value := string(raw)
	return value, validateText(value)
}

func readBounded(r io.Reader, limit int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, errors.New("decoded MIME part exceeds lab size limit")
	}
	return data, nil
}
