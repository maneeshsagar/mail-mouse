package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"net"
	"net/mail"
	"net/netip"
	"os"
	"os/signal"
	"time"

	"github.com/maneeshsagar/mail-mouse/internal/message"
	mimemail "github.com/maneeshsagar/mail-mouse/internal/mime"
	tlslab "github.com/maneeshsagar/mail-mouse/internal/security/tls"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/client"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("mailcli", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	address := flags.String("addr", "127.0.0.1:2525", "literal loopback address of the SMTP peer")
	useMX := flags.Bool("mx", false, "route the Day 6 fixture through local stub MX records")
	inspectMIME := flags.String("inspect-mime", "", "decode and summarize a local MIME spool JSON record")
	withMIME := flags.Bool("mime", false, "send the Day 8 MIME sample with a binary attachment")
	compose := flags.Bool("compose", false, "generate a new formatted message with a distinct visible To header")
	recipient := flags.String("to", "bob@b.test", "SMTP envelope recipient")
	aPort := flags.Uint("mx-a-port", 2527, "loopback SMTP port for a.test")
	bPort := flags.Uint("mx-b-port", 2528, "loopback SMTP port for b.test")
	tlsMode := flags.String("tls", "off", "STARTTLS policy: off, opportunistic, or required")
	caPath := flags.String("tls-ca", "", "local CA certificate PEM")
	tlsName := flags.String("tls-name", tlslab.ServerName, "expected TLS certificate name")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if *compose && *withMIME {
		return fmt.Errorf("choose -compose or -mime")
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional argument")
	}
	if *inspectMIME != "" {
		mixedOptions := false
		flags.Visit(func(f *flag.Flag) { mixedOptions = mixedOptions || f.Name != "inspect-mime" })
		if mixedOptions {
			return fmt.Errorf("use -inspect-mime separately from sending options")
		}
		return inspectMIMESpool(*inspectMIME, out)
	}
	var tlsConfig *tls.Config
	switch *tlsMode {
	case "off":
		if *caPath != "" {
			return fmt.Errorf("use -tls opportunistic or -tls required with -tls-ca")
		}
	case "opportunistic", "required":
		if *caPath == "" {
			return fmt.Errorf("STARTTLS requires -tls-ca")
		}
		var err error
		tlsConfig, err = tlslab.LoadClientConfig(*caPath, *tlsName)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("use -tls off, opportunistic, or required")
	}
	const timeout = 5 * time.Second
	from := "alice@a.test"
	wireMessage := "From: alice@a.test\r\nTo: bob@b.test\r\nSubject: OpenMail Lab\r\n\r\n.hello\r\n"
	var fixtureID string
	var target netip.AddrPort
	if *useMX {
		explicitAddr := false
		flags.Visit(func(f *flag.Flag) { explicitAddr = explicitAddr || f.Name == "addr" })
		if explicitAddr {
			return fmt.Errorf("use either -mx or -addr")
		}
		if *aPort == 0 || *aPort > 65535 || *bPort == 0 || *bPort > 65535 || *aPort == *bPort {
			return fmt.Errorf("local MX ports must be distinct and between 1 and 65535")
		}
		route, err := resolveLocalMX(ctx, *recipient, uint16(*aPort), uint16(*bPort), timeout)
		if err != nil {
			return err
		}
		from, wireMessage, fixtureID, target = route.from, route.message, route.messageID, route.target
		fmt.Fprintf(out, "MX %s -> %s (%s)\n", route.domain, route.host, target)
	} else {
		var err error
		target, err = netip.ParseAddrPort(*address)
		if err != nil || !target.Addr().IsLoopback() || target.Port() == 0 {
			return fmt.Errorf("use -addr with a literal loopback IP and nonzero port")
		}
	}
	if *compose {
		raw, metadata, err := message.New(
			mail.Address{Name: "Équipe du lab", Address: from},
			[]mail.Address{{Name: "OpenMail Lab", Address: "team@lab.test"}},
			"Bonjour from OpenMail Lab", []byte(".hello\r\n"), time.Now(),
		)
		if err != nil {
			return err
		}
		wireMessage, fixtureID = string(raw), metadata.MessageID
	}
	if *withMIME {
		content := sampleMIME()
		entity, err := mimemail.Encode(content)
		if err != nil {
			return err
		}
		meta, err := message.NewMetadata(mail.Address{Address: from},
			[]mail.Address{{Address: *recipient}}, "OpenMail Lab MIME demo", time.Now())
		if err != nil {
			return err
		}
		meta.MIME = &message.MIMEHeaders{ContentType: entity.ContentType, TransferEncoding: entity.TransferEncoding}
		raw, err := message.Compose(meta, entity.Body)
		if err != nil {
			return err
		}
		wireMessage, fixtureID = string(raw), meta.MessageID
	}
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", target.String())
	if err != nil {
		return err
	}
	var result client.Result
	if tlsConfig != nil {
		result, err = client.SendWithSTARTTLS(ctx, conn, timeout, from, []string{*recipient}, wireMessage, tlsConfig, *tlsMode == "required")
		if result.TLSVersion != 0 {
			fmt.Fprintf(out, "STARTTLS negotiated %s\n", tls.VersionName(result.TLSVersion))
		} else if err == nil {
			fmt.Fprintln(out, "STARTTLS unavailable; used plaintext SMTP")
		}
	} else {
		result, err = client.Send(ctx, conn, timeout, from, []string{*recipient}, wireMessage)
	}
	for _, recipient := range result.Recipients {
		fmt.Fprintf(out, "RCPT TO %s: %d\n", recipient.Address, recipient.Code)
	}
	switch {
	case result.Uncertain:
		fmt.Fprintln(out, "Message acceptance is unknown")
	case result.DataCode == 250:
		if fixtureID == "" {
			fmt.Fprintln(out, "SMTP peer accepted the message")
		} else {
			fmt.Fprintf(out, "DATA 250: SMTP peer accepted %s\n", fixtureID)
		}
	}
	return err
}

func sampleMIME() mimemail.Content {
	return mimemail.Content{
		Plain:       "Bonjour from OpenMail Lab.\r\n",
		HTML:        "<p>Bonjour from <strong>OpenMail Lab</strong>.</p>\r\n",
		Attachments: []mimemail.Attachment{{Filename: "sample.bin", Data: []byte{0x00, 0x01, 0x0d, 0x0a, 0xff}}},
	}
}
