// Package dns discovers candidate mail exchangers for the lab.
package dns

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"
)

// Lookup is implemented by *net.Resolver. Implementations must honor context
// cancellation. The lab exercises this interface with local fixtures.
type Lookup interface {
	LookupMX(context.Context, string) ([]*net.MX, error)
	LookupNetIP(context.Context, string, string) ([]netip.Addr, error)
}

var _ Lookup = (*net.Resolver)(nil)

var (
	ErrInvalidDomain = errors.New("invalid mail domain")
	ErrNullMX        = errors.New("domain advertises that it accepts no mail")
	ErrInvalidMX     = errors.New("invalid MX record set")
	ErrNoAddress     = errors.New("domain does not exist or has no A or AAAA address")
)

// Route represents a candidate host, with an absolute DNS name. Addresses
// are filled for an implicit MX. Explicit MX hosts are resolved at delivery.
type Route struct {
	Host       string
	Preference uint16
	Implicit   bool
	Addresses  []netip.Addr
}

// ResolveMX orders candidate hosts by preference and randomizes equal
// preferences. A single timeout covers MX and any implicit address lookup.
func ResolveMX(ctx context.Context, lookup Lookup, domain string, timeout time.Duration) ([]Route, error) {
	return resolveMX(ctx, lookup, domain, timeout, rand.Shuffle)
}

func resolveMX(ctx context.Context, lookup Lookup, domain string, timeout time.Duration, shuffle func(int, func(int, int))) ([]Route, error) {
	name, ok := absoluteDomain(domain)
	if !ok {
		return nil, ErrInvalidDomain
	}
	if lookup == nil || timeout <= 0 {
		return nil, errors.New("MX discovery requires a resolver and a positive timeout")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	records, err := lookup.LookupMX(ctx, name)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("look up MX: %w", ctxErr)
	}
	if err != nil && (len(records) != 0 || !notFound(err)) {
		return nil, fmt.Errorf("look up MX: %w", err)
	}
	if len(records) == 0 {
		// net.Resolver reports both no MX and NXDOMAIN as IsNotFound.
		// Only a usable address result can create an implicit route.
		return implicitMX(ctx, lookup, name)
	}
	if len(records) == 1 && records[0] != nil && records[0].Host == "." && records[0].Pref == 0 {
		return nil, ErrNullMX
	}
	routes := make([]Route, 0, len(records))
	for _, record := range records {
		if record == nil {
			return nil, ErrInvalidMX
		}
		host, ok := absoluteDomain(record.Host)
		if !ok {
			return nil, ErrInvalidMX
		}
		routes = append(routes, Route{Host: host, Preference: record.Pref})
	}
	slices.SortStableFunc(routes, func(a, b Route) int {
		return int(a.Preference) - int(b.Preference)
	})
	for start := 0; start < len(routes); {
		end := start + 1
		for end < len(routes) && routes[end].Preference == routes[start].Preference {
			end++
		}
		if end-start > 1 {
			group := routes[start:end]
			shuffle(len(group), func(i, j int) { group[i], group[j] = group[j], group[i] })
		}
		start = end
	}
	return routes, nil
}

func implicitMX(ctx context.Context, lookup Lookup, name string) ([]Route, error) {
	addresses, err := lookup.LookupNetIP(ctx, "ip", name)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("look up implicit MX addresses: %w", ctxErr)
	}
	if err != nil {
		if notFound(err) {
			return nil, ErrNoAddress
		}
		return nil, fmt.Errorf("look up implicit MX addresses: %w", err)
	}
	valid := make([]netip.Addr, 0, len(addresses))
	for _, address := range addresses {
		if address.IsValid() && address.Zone() == "" && !address.IsUnspecified() {
			valid = append(valid, address)
		}
	}
	if len(valid) == 0 {
		return nil, ErrNoAddress
	}
	return []Route{{Host: name, Implicit: true, Addresses: valid}}, nil
}

func notFound(err error) bool {
	var dnsErr *net.DNSError
	return errors.As(err, &dnsErr) && dnsErr.IsNotFound && !dnsErr.IsTemporary && !dnsErr.IsTimeout
}

func absoluteDomain(value string) (string, bool) {
	name := strings.TrimSuffix(value, ".")
	if len(name) == 0 || len(name) > 253 {
		return "", false
	}
	hasLetter := false
	for label := range strings.SplitSeq(name, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", false
		}
		for i := range len(label) {
			c := label[i]
			switch {
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
				hasLetter = true
			case c >= '0' && c <= '9', c == '-':
			default:
				return "", false
			}
		}
	}
	return strings.ToLower(name) + ".", hasLetter
}
