// Package session implements the inbound SMTP subset used by the local lab.
package session

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/mail"
	"slices"
	"strings"
	"time"
)

const (
	commandLimit   = 512
	dataLineLimit  = 1000
	messageLimit   = 1 << 20
	recipientLimit = 100
)

type Envelope struct {
	From string   `json:"from"`
	To   []string `json:"to"`
}

// Delivery preserves the SMTP envelope, the raw DATA bytes and local trace
// separately. Received is a complete header line, including its final CRLF.
type Delivery struct {
	Envelope Envelope
	Raw      []byte
	Received string
}

// Store returns nil only after the delivery is committed.
type Store interface {
	Save(context.Context, Delivery) error
}

type Server struct {
	allowed    map[string]bool
	store      Store
	timeout    time.Duration
	tlsConfig  *tls.Config
	requireTLS bool
}

func New(recipients []string, store Store, timeout time.Duration) (*Server, error) {
	if len(recipients) == 0 || store == nil || timeout <= 0 {
		return nil, errors.New("SMTP requires local recipients, a store and a positive timeout")
	}
	s := &Server{allowed: make(map[string]bool), store: store, timeout: timeout}
	for _, recipient := range recipients {
		key, ok := mailbox(recipient)
		if !ok {
			return nil, errors.New("invalid configured local recipient")
		}
		s.allowed[key] = true
	}
	return s, nil
}

// NewWithSTARTTLS configures the local receiver to offer STARTTLS and,
// if requested, to reject plaintext mail transactions.
func NewWithSTARTTLS(recipients []string, store Store, timeout time.Duration, config *tls.Config, required bool) (*Server, error) {
	if config == nil || len(config.Certificates) == 0 {
		return nil, errors.New("STARTTLS requires a server certificate")
	}
	server, err := New(recipients, store, timeout)
	if err != nil {
		return nil, err
	}
	server.tlsConfig = config.Clone()
	if server.tlsConfig.MinVersion < tls.VersionTLS12 {
		server.tlsConfig.MinVersion = tls.VersionTLS12
	}
	server.requireTLS = required
	return server, nil
}

// Handle runs a session on a connection owned by the transport.
func (s *Server) Handle(ctx context.Context, conn net.Conn) {
	p := peer{conn: conn, reader: bufio.NewReaderSize(conn, dataLineLimit+1), timeout: s.timeout}
	if p.reply("220 mail.lab.test SMTP ready") != nil {
		return
	}
	var identity, protocol string
	var haveSender, encrypted bool
	var env Envelope
	reset := func() {
		haveSender = false
		env = Envelope{}
	}
	for ctx.Err() == nil {
		line, err := p.readLine(commandLimit, time.Time{})
		if err != nil {
			if errors.Is(err, errFraming) || errors.Is(err, errLongLine) {
				_ = p.reply("500 Invalid command framing or length")
			}
			return
		}
		command, arg, hasArg := strings.Cut(string(line[:len(line)-2]), " ")
		reply := "500 Command unrecognized"
		switch strings.ToUpper(command) {
		case "EHLO", "HELO":
			if !validIdentity(arg) {
				reply = "501 Expected a client domain or address literal"
				break
			}
			identity = arg
			protocol = "SMTP"
			if strings.EqualFold(command, "EHLO") {
				protocol = "ESMTP"
			}
			reset()
			reply = "250 mail.lab.test"
			if protocol == "ESMTP" && s.tlsConfig != nil && !encrypted {
				reply = "250-mail.lab.test\r\n250 STARTTLS"
			}
		case "STARTTLS":
			switch {
			case hasArg:
				reply = "501 STARTTLS takes no arguments"
			case s.tlsConfig == nil:
				reply = "502 STARTTLS unavailable"
			case encrypted || identity == "" || haveSender:
				reply = "503 Bad sequence of commands"
			default:
				if p.reader.Buffered() != 0 {
					_ = p.reply("554 STARTTLS must be the last plaintext command")
					return
				}
				if p.reply("220 Ready to start TLS") != nil {
					return
				}
				if err := conn.SetDeadline(time.Now().Add(s.timeout)); err != nil {
					return
				}
				secured := tls.Server(conn, s.tlsConfig)
				if err := secured.HandshakeContext(ctx); err != nil {
					return
				}
				defer secured.Close()
				if err := secured.SetDeadline(time.Time{}); err != nil {
					return
				}
				p.conn = secured
				p.reader.Reset(secured)
				encrypted = true
				identity, protocol = "", ""
				reset()
				continue
			}
		case "MAIL":
			if s.requireTLS && !encrypted {
				reply = "530 Must issue STARTTLS first"
				break
			}
			if identity == "" || haveSender {
				reply = "503 Bad sequence of commands"
				break
			}
			sender, ok := parsePath(arg, "FROM:", true)
			if !ok {
				reply = "501 Expected MAIL FROM:<address>"
				break
			}
			env.From = sender
			haveSender = true
			reply = "250 Sender accepted"
		case "RCPT":
			if !haveSender {
				reply = "503 Need MAIL FROM first"
				break
			}
			recipient, ok := parsePath(arg, "TO:", false)
			switch {
			case !ok:
				reply = "501 Expected RCPT TO:<address>"
			case !s.allowed[recipient]:
				reply = "550 Recipient unavailable"
			case slices.Contains(env.To, recipient):
				reply = "250 Recipient accepted"
			case len(env.To) == recipientLimit:
				reply = "452 Too many recipients"
			default:
				env.To = append(env.To, recipient)
				reply = "250 Recipient accepted"
			}
		case "DATA":
			if hasArg {
				reply = "501 DATA takes no arguments"
				break
			}
			if len(env.To) == 0 {
				reply = "503 Need an accepted recipient first"
				break
			}
			if p.reply("354 End data with <CRLF>.<CRLF>") != nil {
				return
			}
			raw, err := p.readData()
			if err != nil {
				switch {
				case errors.Is(err, errLongLine), errors.Is(err, errBigMessage):
					_ = p.reply("552 Message size limit exceeded")
				case errors.Is(err, errFraming):
					_ = p.reply("554 Invalid message data framing")
				}
				return
			}
			traceProtocol := protocol
			if encrypted {
				traceProtocol = "ESMTPS"
			}
			receipt := Delivery{
				Envelope: env, Raw: raw,
				Received: receivedHeader(identity, traceProtocol, conn.RemoteAddr(), time.Now()),
			}
			if err := s.store.Save(ctx, receipt); err != nil {
				reply = "451 Unable to store message"
			} else {
				reply = "250 Message accepted"
			}
			reset()
		case "RSET", "QUIT":
			if hasArg {
				reply = "501 Unexpected argument"
				break
			}
			if strings.EqualFold(command, "QUIT") {
				_ = p.reply("221 Closing connection")
				return
			}
			reset()
			reply = "250 OK"
		case "NOOP":
			reply = "250 OK"
		}
		if p.reply(reply) != nil {
			return
		}
	}
}

// identity has already passed validIdentity. The socket supplies the source IP.
func receivedHeader(identity, protocol string, remote net.Addr, now time.Time) string {
	source := identity
	if tcp, ok := remote.(*net.TCPAddr); ok {
		literal := tcp.IP.String()
		if tcp.IP.To4() == nil {
			literal = "IPv6:" + literal
		}
		source += " ([" + literal + "])"
	}
	return fmt.Sprintf("Received: from %s by mail.lab.test with %s;\r\n %s\r\n",
		source, protocol, now.UTC().Format(time.RFC1123Z))
}

func parsePath(arg, prefix string, allowEmpty bool) (string, bool) {
	if len(arg) < len(prefix)+2 || !strings.EqualFold(arg[:len(prefix)], prefix) {
		return "", false
	}
	path := arg[len(prefix):]
	if path[0] != '<' || path[len(path)-1] != '>' {
		return "", false
	}
	value := path[1 : len(path)-1]
	if value == "" && allowEmpty {
		return "", true
	}
	return mailbox(value)
}

// The lab accepts simple ASCII mailbox paths and compares the local part
// literally while normalizing case in the domain.
func mailbox(value string) (string, bool) {
	if value == "" || len(value) > 254 || strings.ContainsAny(value, "<>\"") {
		return "", false
	}
	for _, c := range value {
		if c <= ' ' || c >= 127 {
			return "", false
		}
	}
	address, err := mail.ParseAddress(value)
	at := strings.LastIndexByte(value, '@')
	if err != nil || address.Name != "" || address.Address != value || at < 1 || at > 64 || !validDomain(value[at+1:]) {
		return "", false
	}
	return value[:at+1] + strings.ToLower(value[at+1:]), true
}

func validIdentity(arg string) bool {
	if literal, ok := strings.CutPrefix(arg, "["); ok && strings.HasSuffix(literal, "]") {
		literal = strings.TrimSuffix(literal, "]")
		if len(literal) >= 5 && strings.EqualFold(literal[:5], "IPv6:") {
			ip := net.ParseIP(literal[5:])
			return ip != nil && strings.Contains(literal[5:], ":")
		}
		ip := net.ParseIP(literal)
		return ip != nil && !strings.Contains(literal, ":")
	}
	return validDomain(arg)
}

func validDomain(domain string) bool {
	if domain == "" || len(domain) > 253 {
		return false
	}
	for label := range strings.SplitSeq(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

type peer struct {
	conn    net.Conn
	reader  *bufio.Reader
	timeout time.Duration
}

var (
	errFraming    = errors.New("invalid SMTP line")
	errLongLine   = errors.New("SMTP line exceeds limit")
	errBigMessage = errors.New("SMTP message exceeds limit")
)

func (p peer) readLine(limit int, cutoff time.Time) ([]byte, error) {
	deadline := time.Now().Add(p.timeout)
	if !cutoff.IsZero() && cutoff.Before(deadline) {
		deadline = cutoff
	}
	if err := p.conn.SetReadDeadline(deadline); err != nil {
		return nil, err
	}
	line, err := p.reader.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) || len(line) > limit {
		return nil, errLongLine
	}
	if err != nil {
		return nil, err
	}
	if !bytes.HasSuffix(line, []byte("\r\n")) {
		return nil, errFraming
	}
	for _, b := range line[:len(line)-2] {
		if b == '\r' || b == 0 || b >= 128 {
			return nil, errFraming
		}
	}
	return line, nil
}

func (p peer) readData() ([]byte, error) {
	var raw []byte
	cutoff := time.Now().Add(3 * p.timeout)
	for {
		line, err := p.readLine(dataLineLimit+1, cutoff)
		if err != nil {
			return nil, err
		}
		if bytes.Equal(line, []byte(".\r\n")) {
			return raw, nil
		}
		if line[0] == '.' {
			line = line[1:]
		}
		if len(line) > dataLineLimit {
			return nil, errLongLine
		}
		if len(raw)+len(line) > messageLimit {
			return nil, errBigMessage
		}
		raw = append(raw, line...)
	}
}

func (p peer) reply(text string) error {
	if err := p.conn.SetWriteDeadline(time.Now().Add(p.timeout)); err != nil {
		return err
	}
	wire := text + "\r\n"
	n, err := io.WriteString(p.conn, wire)
	if err == nil && n != len(wire) {
		return io.ErrShortWrite
	}
	return err
}
