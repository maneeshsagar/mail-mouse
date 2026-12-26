package main

import (
	"context"
	"flag"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tlslab "github.com/maneeshsagar/mail-mouse/internal/security/tls"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/server"
	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
	"github.com/maneeshsagar/mail-mouse/internal/storage"
)

func main() {
	spoolDir := flag.String("spool", "data", "private local message spool directory")
	port := flag.Int("port", 2525, "IPv4 loopback SMTP port (0 chooses a free port)")
	recipient := flag.String("recipient", "bob@b.test", "sole local SMTP recipient")
	certPath := flag.String("tls-cert", "", "local server certificate PEM for STARTTLS")
	keyPath := flag.String("tls-key", "", "local server private key PEM for STARTTLS")
	requireTLS := flag.Bool("require-tls", false, "reject SMTP transactions before STARTTLS")
	flag.Parse()
	if *port < 0 || *port > 65535 || flag.NArg() != 0 {
		slog.Error("expected a port in the range 0 to 65535")
		os.Exit(1)
	}
	tlsEnabled := *certPath != "" && *keyPath != ""
	if (*certPath != "" || *keyPath != "" || *requireTLS) && !tlsEnabled {
		slog.Error("STARTTLS needs both -tls-cert and -tls-key")
		os.Exit(1)
	}
	spool, err := storage.OpenSpool(*spoolDir)
	if err != nil {
		slog.Error("open local spool", "error", err)
		os.Exit(1)
	}
	var smtp *session.Server
	if tlsEnabled {
		config, loadErr := tlslab.LoadServerConfig(*certPath, *keyPath)
		if loadErr != nil {
			slog.Error("load local STARTTLS configuration", "error", loadErr)
			os.Exit(1)
		}
		smtp, err = session.NewWithSTARTTLS([]string{*recipient}, spool, 10*time.Second, config, *requireTLS)
	} else {
		smtp, err = session.New([]string{*recipient}, spool, 10*time.Second)
	}
	if err != nil {
		slog.Error("configure SMTP", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: *port})
	if err != nil {
		slog.Error("listen on IPv4 loopback", "port", *port, "error", err)
		os.Exit(1)
	}
	slog.Info("SMTP listening", "address", listener.Addr(), "starttls", tlsEnabled, "tls_required", *requireTLS)
	if err := server.ServeSMTP(ctx, listener, 16, smtp); err != nil {
		slog.Error("SMTP listener failed", "error", err)
		os.Exit(1)
	}
}
