package server

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/maneeshsagar/mail-mouse/internal/smtp/session"
)

// MaxLineBytes includes the terminating CRLF.
const MaxLineBytes = 512

// ServeTransport runs the Day 2 line exercise and takes ownership of listener.
// Cancellation closes the listener and interrupts active reads and writes.
func ServeTransport(ctx context.Context, listener *net.TCPListener, maxConnections int, timeout time.Duration) error {
	if timeout <= 0 {
		listener.Close()
		return fmt.Errorf("timeout must be positive")
	}
	return serve(ctx, listener, maxConnections, func(_ context.Context, conn net.Conn) {
		exchangeLines(conn, timeout)
	})
}

// ServeSMTP runs SMTP sessions with the same connection cap and shutdown
// behavior as the Day 2 transport exercise.
func ServeSMTP(ctx context.Context, listener *net.TCPListener, maxConnections int, smtp *session.Server) error {
	return serve(ctx, listener, maxConnections, smtp.Handle)
}

func serve(ctx context.Context, listener *net.TCPListener, maxConnections int, handle func(context.Context, net.Conn)) error {
	defer listener.Close()
	if maxConnections < 1 {
		return fmt.Errorf("connection limit must be positive")
	}
	ctx, cancel := context.WithCancel(ctx)
	stopListener := context.AfterFunc(ctx, func() { listener.Close() })
	slots := make(chan struct{}, maxConnections)
	var sessions sync.WaitGroup
	defer func() {
		cancel()
		stopListener()
		sessions.Wait()
	}()

	for ctx.Err() == nil {
		conn, err := listener.AcceptTCP()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept TCP connection: %w", err)
		}
		select {
		case slots <- struct{}{}:
			sessions.Go(func() {
				defer func() { <-slots }()
				defer conn.Close()
				stopConn := context.AfterFunc(ctx, func() { conn.Close() })
				defer stopConn()
				handle(ctx, conn)
			})
		default:
			conn.Close()
		}
	}
	return nil
}

func exchangeLines(conn net.Conn, timeout time.Duration) {
	if err := writeLine(conn, timeout, "OpenMail Lab TCP exercise\r\n"); err != nil {
		return
	}
	reader := bufio.NewReaderSize(conn, MaxLineBytes)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
			return
		}
		line, err := reader.ReadSlice('\n')
		if err != nil || !bytes.HasSuffix(line, []byte("\r\n")) {
			return
		}
		if bytes.ContainsRune(line[:len(line)-2], '\r') {
			return
		}
		if err := writeLine(conn, timeout, "OK\r\n"); err != nil {
			return
		}
	}
}

func writeLine(conn net.Conn, timeout time.Duration, line string) error {
	if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	n, err := io.WriteString(conn, line)
	if err == nil && n != len(line) {
		return io.ErrShortWrite
	}
	return err
}
