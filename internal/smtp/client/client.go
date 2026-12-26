// Package client implements a single SMTP transaction for the lab.
package client

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/mail"
	"strings"
	"time"
)

const (
	lineLimit      = 512
	replyLines     = 64
	messageLimit   = 1 << 20
	recipientLimit = 100
)

var (
	ErrNoRecipientsAccepted = errors.New("SMTP peer accepted no recipients")
	ErrSTARTTLSUnavailable  = errors.New("SMTP peer did not advertise STARTTLS")
)

type ReplyError struct {
	Stage string
	Code  int
}

func (e *ReplyError) Error() string   { return fmt.Sprintf("SMTP %s returned %d", e.Stage, e.Code) }
func (e *ReplyError) Temporary() bool { return e.Code/100 == 4 }
func (e *ReplyError) Permanent() bool { return e.Code/100 == 5 }

// RecipientResult records the reply to RCPT TO. Acceptance at this stage
// still requires a successful final DATA reply.
type RecipientResult struct {
	Address string
	Code    int
}

func (r RecipientResult) Accepted() bool  { return r.Code == 250 || r.Code == 251 || r.Code == 252 }
func (r RecipientResult) Temporary() bool { return r.Code/100 == 4 }
func (r RecipientResult) Permanent() bool { return r.Code/100 == 5 }

type Result struct {
	Recipients []RecipientResult
	DataCode   int
	Uncertain  bool
	TLSVersion uint16
}

// Send owns and closes conn. It reads one greeting and attempts one transaction.
// Pass a canonical CRLF-terminated 7-bit message and simple envelope addresses.
// An empty from is the null reverse path. A final 250 remains valid if QUIT fails.
func Send(ctx context.Context, conn net.Conn, timeout time.Duration, from string, recipients []string, message string) (Result, error) {
	return send(ctx, conn, timeout, from, recipients, message, nil, false)
}

// SendWithSTARTTLS verifies the server certificate when STARTTLS is offered.
// Required mode aborts if the extension is absent. Both modes abort a failed upgrade.
func SendWithSTARTTLS(ctx context.Context, conn net.Conn, timeout time.Duration, from string, recipients []string, message string, config *tls.Config, required bool) (Result, error) {
	if config == nil || config.InsecureSkipVerify || config.ServerName == "" {
		conn.Close()
		return Result{}, errors.New("STARTTLS requires a verified server identity")
	}
	config = config.Clone()
	if config.MinVersion < tls.VersionTLS12 {
		config.MinVersion = tls.VersionTLS12
	}
	return send(ctx, conn, timeout, from, recipients, message, config, required)
}

func send(ctx context.Context, conn net.Conn, timeout time.Duration, from string, recipients []string, message string, config *tls.Config, required bool) (Result, error) {
	defer conn.Close()
	var result Result
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if timeout <= 0 || len(recipients) < 1 || len(recipients) > recipientLimit {
		return result, errors.New("invalid timeout or recipient count")
	}
	if from != "" && !validMailbox(from) {
		return result, errors.New("invalid envelope sender")
	}
	for _, recipient := range recipients {
		if !validMailbox(recipient) {
			return result, errors.New("invalid envelope recipient")
		}
	}
	body, err := encodeData(message)
	if err != nil {
		return result, err
	}

	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	s := session{conn: conn, reader: bufio.NewReaderSize(conn, lineLimit), timeout: timeout}
	result, err = s.send(ctx, from, recipients, body, config, required)
	if err != nil && ctx.Err() != nil {
		err = errors.Join(err, ctx.Err())
	}
	return result, err
}

func validMailbox(value string) bool {
	if len(value) == 0 || len(value) > 254 || strings.ContainsAny(value, "<>") {
		return false
	}
	for _, char := range value {
		if char <= ' ' || char >= 127 {
			return false
		}
	}
	address, err := mail.ParseAddress(value)
	return err == nil && address.Name == "" && address.Address == value
}

func encodeData(message string) (string, error) {
	if len(message) > messageLimit {
		return "", errors.New("message exceeds 1 MiB")
	}
	var wire strings.Builder
	for message != "" {
		line, rest, ok := strings.Cut(message, "\r\n")
		if !ok || len(line) > 998 || strings.ContainsAny(line, "\r\n") {
			return "", errors.New("message requires CRLF lines of at most 998 content bytes")
		}
		for i := 0; i < len(line); i++ {
			if line[i] == 0 || line[i] >= 128 {
				return "", errors.New("message requires 7-bit data without NUL")
			}
		}
		if strings.HasPrefix(line, ".") {
			wire.WriteByte('.')
		}
		wire.WriteString(line)
		wire.WriteString("\r\n")
		message = rest
	}
	return wire.String(), nil
}

type session struct {
	conn    net.Conn
	reader  *bufio.Reader
	timeout time.Duration
}

func (s *session) send(ctx context.Context, from string, recipients []string, body string, config *tls.Config, required bool) (Result, error) {
	var result Result
	if err := s.expect("greeting", "", 220); err != nil {
		return result, err
	}
	hello, err := s.exchangeReply("EHLO", "EHLO client.test")
	if err != nil {
		return result, err
	}
	switch hello.code {
	case 250:
	case 500, 502, 504:
		if required {
			return result, ErrSTARTTLSUnavailable
		}
		if err := s.expect("HELO", "HELO client.test", 250); err != nil {
			return result, err
		}
	default:
		return result, &ReplyError{Stage: "EHLO", Code: hello.code}
	}
	if config != nil && hello.hasSTARTTLS() {
		secured, err := s.startTLS(ctx, config)
		if err != nil {
			return result, err
		}
		defer secured.Close()
		result.TLSVersion = secured.ConnectionState().Version
		if err := s.expect("EHLO after STARTTLS", "EHLO client.test", 250); err != nil {
			return result, err
		}
	} else if required {
		return result, ErrSTARTTLSUnavailable
	}
	if err := s.expect("MAIL FROM", "MAIL FROM:<"+from+">", 250); err != nil {
		return result, err
	}
	accepted := false
	for _, address := range recipients {
		code, err := s.exchange("RCPT TO", "RCPT TO:<"+address+">")
		if err != nil {
			return result, err
		}
		recipient := RecipientResult{Address: address, Code: code}
		result.Recipients = append(result.Recipients, recipient)
		if code == 421 || (!recipient.Accepted() && !recipient.Temporary() && !recipient.Permanent()) {
			return result, &ReplyError{Stage: "RCPT TO", Code: code}
		}
		accepted = accepted || recipient.Accepted()
	}
	if !accepted {
		return result, errors.Join(ErrNoRecipientsAccepted, s.expect("QUIT", "QUIT", 221))
	}
	if err := s.expect("DATA", "DATA", 354); err != nil {
		return result, err
	}
	if err := s.write(body); err != nil {
		return result, fmt.Errorf("SMTP write body: %w", err)
	}
	result.Uncertain = true
	if err := s.write(".\r\n"); err != nil {
		return result, fmt.Errorf("SMTP write terminator: %w", err)
	}
	result.DataCode, err = s.exchange("final DATA", "")
	if err != nil {
		return result, err
	}
	code := result.DataCode
	result.Uncertain = code != 250 && code/100 != 4 && code/100 != 5
	if code != 250 {
		return result, &ReplyError{Stage: "final DATA", Code: code}
	}
	return result, s.expect("QUIT", "QUIT", 221)
}

func (s *session) startTLS(ctx context.Context, config *tls.Config) (*tls.Conn, error) {
	if err := s.expect("STARTTLS", "STARTTLS", 220); err != nil {
		return nil, err
	}
	if s.reader.Buffered() != 0 {
		return nil, errors.New("unexpected buffered bytes after STARTTLS reply")
	}
	if err := s.conn.SetDeadline(time.Now().Add(s.timeout)); err != nil {
		return nil, err
	}
	secured := tls.Client(s.conn, config)
	if err := secured.HandshakeContext(ctx); err != nil {
		return nil, fmt.Errorf("SMTP STARTTLS handshake: %w", err)
	}
	if err := secured.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	s.conn = secured
	s.reader = bufio.NewReaderSize(secured, lineLimit)
	return secured, nil
}

func (s session) write(wire string) error {
	if err := s.conn.SetWriteDeadline(time.Now().Add(s.timeout)); err != nil {
		return err
	}
	n, err := io.WriteString(s.conn, wire)
	if err == nil && n != len(wire) {
		return io.ErrShortWrite
	}
	return err
}

func (s session) expect(stage, command string, expected int) error {
	code, err := s.exchange(stage, command)
	if err != nil {
		return err
	}
	if code != expected {
		return &ReplyError{Stage: stage, Code: code}
	}
	return nil
}

func (s session) exchange(stage, command string) (int, error) {
	reply, err := s.exchangeReply(stage, command)
	return reply.code, err
}

func (s session) exchangeReply(stage, command string) (smtpReply, error) {
	if command != "" {
		if err := s.write(command + "\r\n"); err != nil {
			return smtpReply{}, fmt.Errorf("SMTP %s write: %w", stage, err)
		}
	}
	if err := s.conn.SetReadDeadline(time.Now().Add(s.timeout)); err != nil {
		return smtpReply{}, fmt.Errorf("SMTP %s deadline: %w", stage, err)
	}
	reply, err := readReply(s.reader)
	if err != nil {
		return smtpReply{}, fmt.Errorf("SMTP %s reply: %w", stage, err)
	}
	return reply, nil
}

type smtpReply struct {
	code int
	text []string
}

func (r smtpReply) hasSTARTTLS() bool {
	if r.code != 250 || len(r.text) < 2 {
		return false
	}
	for _, extension := range r.text[1:] {
		if strings.EqualFold(strings.TrimSpace(extension), "STARTTLS") {
			return true
		}
	}
	return false
}

func readReply(reader *bufio.Reader) (smtpReply, error) {
	var reply smtpReply
	for i := 0; i < replyLines; i++ {
		wire, err := reader.ReadSlice('\n')
		if err != nil {
			return smtpReply{}, err
		}
		if len(wire) < 5 || len(wire) > lineLimit || wire[len(wire)-2] != '\r' {
			return smtpReply{}, errors.New("invalid SMTP reply framing")
		}
		line := wire[:len(wire)-2]
		a, b, c := line[0], line[1], line[2]
		if a < '2' || a > '5' || b < '0' || b > '5' || c < '0' || c > '9' {
			return smtpReply{}, errors.New("invalid SMTP reply code")
		}
		next := int(a-'0')*100 + int(b-'0')*10 + int(c-'0')
		if i != 0 && next != reply.code {
			return smtpReply{}, errors.New("SMTP multiline reply code changed")
		}
		reply.code = next
		if len(line) == 3 {
			return reply, nil
		}
		if line[3] != ' ' && line[3] != '-' {
			return smtpReply{}, errors.New("invalid SMTP reply separator")
		}
		for _, char := range line[4:] {
			if char != '\t' && (char < ' ' || char > '~') {
				return smtpReply{}, errors.New("invalid SMTP reply text")
			}
		}
		reply.text = append(reply.text, string(line[4:]))
		if line[3] == ' ' {
			return reply, nil
		}
	}
	return smtpReply{}, errors.New("too many SMTP reply lines")
}
