package integration

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func TestLoopback(t *testing.T) {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	address := listener.Addr().String()
	dialer := net.Dialer{Timeout: 3 * time.Second}

	t.Run("canceled before dialing", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		conn, err := dialer.DialContext(ctx, "tcp4", address)
		if conn != nil {
			conn.Close()
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("want cancellation, got %v", err)
		}
	})

	t.Run("fresh connection", func(t *testing.T) {
		client, err := dialer.DialContext(t.Context(), "tcp4", address)
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		if err := listener.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		peer, err := listener.AcceptTCP()
		if err != nil {
			t.Fatal(err)
		}
		defer peer.Close()
		if peer.RemoteAddr().String() != client.LocalAddr().String() {
			t.Fatal("accepted a different client")
		}
	})
}
