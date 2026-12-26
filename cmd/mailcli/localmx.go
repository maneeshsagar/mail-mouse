package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/maneeshsagar/mail-mouse/internal/dns"
)

//go:embed testdata/a-to-b.txt
var aToB string

//go:embed testdata/b-to-a.txt
var bToA string

type localMX struct{}

func (localMX) LookupMX(_ context.Context, domain string) ([]*net.MX, error) {
	switch domain {
	case "a.test.":
		return []*net.MX{{Host: "mx.a.test.", Pref: 10}}, nil
	case "b.test.":
		return []*net.MX{{Host: "mx.b.test.", Pref: 10}}, nil
	default:
		return nil, errors.New("recipient domain has no local MX route")
	}
}

func (localMX) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return nil, errors.New("address lookup is disabled for stub MX")
}

type localRoute struct {
	domain    string
	host      string
	target    netip.AddrPort
	from      string
	message   string
	messageID string
}

func resolveLocalMX(ctx context.Context, recipient string, aPort, bPort uint16, timeout time.Duration) (localRoute, error) {
	local, domain, ok := strings.Cut(recipient, "@")
	if !ok || local == "" || domain == "" {
		return localRoute{}, errors.New("expected an SMTP recipient address")
	}
	routes, err := dns.ResolveMX(ctx, localMX{}, domain, timeout)
	if err != nil {
		return localRoute{}, err
	}
	route := localRoute{domain: strings.ToLower(domain), host: routes[0].Host}
	loopback := netip.AddrFrom4([4]byte{127, 0, 0, 1})
	switch route.host {
	case "mx.a.test.":
		route.target = netip.AddrPortFrom(loopback, aPort)
		route.from, route.message, route.messageID = "bob@b.test", bToA, "<day06-b-to-a@b.test>"
	case "mx.b.test.":
		route.target = netip.AddrPortFrom(loopback, bPort)
		route.from, route.message, route.messageID = "alice@a.test", aToB, "<day06-a-to-b@a.test>"
	default:
		return localRoute{}, fmt.Errorf("no loopback endpoint for MX host %s", route.host)
	}
	return route, nil
}
