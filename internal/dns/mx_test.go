package dns

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	mx func(context.Context, string) ([]*net.MX, error)
	ip func(context.Context, string, string) ([]netip.Addr, error)
}

func (f fixture) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	if f.mx == nil {
		panic("unexpected MX lookup")
	}
	return f.mx(ctx, name)
}

func (f fixture) LookupNetIP(ctx context.Context, network, name string) ([]netip.Addr, error) {
	if f.ip == nil {
		panic("unexpected address lookup")
	}
	return f.ip(ctx, network, name)
}

func TestPreferenceAndTies(t *testing.T) {
	records := []*net.MX{{Host: "backup.test.", Pref: 20}, {Host: "First.test.", Pref: 10}, {Host: "other.test.", Pref: 10}}
	lookup := fixture{mx: func(_ context.Context, name string) ([]*net.MX, error) {
		if name != "b.test." {
			t.Errorf("lookup name = %q", name)
		}
		return records, nil
	}}
	shuffles := 0
	routes, err := resolveMX(t.Context(), lookup, "B.TEST", time.Second, func(n int, swap func(int, int)) {
		shuffles++
		if n != 2 {
			t.Fatalf("shuffle group has size %d, want 2", n)
		}
		swap(0, 1)
	})
	want := []Route{
		{Host: "other.test.", Preference: 10},
		{Host: "first.test.", Preference: 10},
		{Host: "backup.test.", Preference: 20},
	}
	if err != nil || !reflect.DeepEqual(routes, want) || shuffles != 1 {
		t.Fatalf("routes = %+v, err = %v, shuffles = %d", routes, err, shuffles)
	}
	if records[0].Host != "backup.test." || records[1].Host != "First.test." {
		t.Fatalf("resolver-owned records were modified: %+v", records)
	}
}

func TestNullAndMalformedMX(t *testing.T) {
	for _, tc := range []struct {
		name    string
		records []*net.MX
		want    error
	}{
		{"null", []*net.MX{{Host: "."}}, ErrNullMX},
		{"null mixed with regular", []*net.MX{{Host: "."}, {Host: "mx.test.", Pref: 10}}, ErrInvalidMX},
		{"root with nonzero preference", []*net.MX{{Host: ".", Pref: 10}}, ErrInvalidMX},
		{"missing record", []*net.MX{nil}, ErrInvalidMX},
		{"literal IP", []*net.MX{{Host: "127.0.0.1."}}, ErrInvalidMX},
		{"malformed host", []*net.MX{{Host: "bad..test."}}, ErrInvalidMX},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookup := fixture{mx: func(context.Context, string) ([]*net.MX, error) {
				return tc.records, nil
			}}
			routes, err := ResolveMX(t.Context(), lookup, "b.test.", time.Second)
			if !errors.Is(err, tc.want) || len(routes) != 0 {
				t.Fatalf("routes = %+v, err = %v, want %v", routes, err, tc.want)
			}
		})
	}
}

func TestImplicitMX(t *testing.T) {
	v4 := netip.MustParseAddr("192.0.2.1")
	v6 := netip.MustParseAddr("2001:db8::1")
	missing := &net.DNSError{IsNotFound: true}
	transient := &net.DNSError{IsTemporary: true, Err: "temporary failure"}
	for _, tc := range []struct {
		name      string
		mxErr     error
		addresses []netip.Addr
		ipErr     error
		want      error
	}{
		{name: "IPv4", addresses: []netip.Addr{v4}},
		{name: "IPv6 with Go not-found MX result", mxErr: missing, addresses: []netip.Addr{v6}},
		{name: "dual stack", mxErr: missing, addresses: []netip.Addr{v6, v4}},
		{name: "NXDOMAIN", mxErr: missing, ipErr: missing, want: ErrNoAddress},
		{name: "no address records", want: ErrNoAddress},
		{name: "invalid address records", addresses: []netip.Addr{{}, netip.IPv4Unspecified()}, want: ErrNoAddress},
		{name: "temporary address failure", mxErr: missing, ipErr: transient, want: transient},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mxDeadline time.Time
			lookup := fixture{
				mx: func(ctx context.Context, _ string) ([]*net.MX, error) {
					mxDeadline, _ = ctx.Deadline()
					return nil, tc.mxErr
				},
				ip: func(ctx context.Context, network, name string) ([]netip.Addr, error) {
					if network != "ip" || name != "b.test." {
						t.Errorf("fallback lookup of %q %q", network, name)
					}
					if deadline, ok := ctx.Deadline(); !ok || deadline != mxDeadline {
						t.Error("fallback must share the MX lookup deadline")
					}
					return tc.addresses, tc.ipErr
				},
			}
			routes, err := ResolveMX(t.Context(), lookup, "b.test", time.Second)
			if tc.want != nil {
				if !errors.Is(err, tc.want) || len(routes) != 0 {
					t.Fatalf("routes = %+v, err = %v, want %v", routes, err, tc.want)
				}
				return
			}
			want := []Route{{Host: "b.test.", Implicit: true, Addresses: tc.addresses}}
			if err != nil || !reflect.DeepEqual(routes, want) {
				t.Fatalf("routes = %+v, err = %v, want %+v", routes, err, want)
			}
		})
	}
}

func TestMXErrorsDoNotFallBack(t *testing.T) {
	for _, err := range []*net.DNSError{
		{IsTemporary: true, Err: "server failure"},
		{IsTimeout: true, Err: "timeout"},
		{IsTemporary: true, IsNotFound: true, Err: "server failure"},
		{Err: "malformed DNS reply"},
	} {
		lookup := fixture{mx: func(context.Context, string) ([]*net.MX, error) { return nil, err }}
		routes, got := ResolveMX(t.Context(), lookup, "b.test", time.Second)
		if !errors.Is(got, err) || len(routes) != 0 {
			t.Errorf("routes = %+v, err = %v, want %v", routes, got, err)
		}
	}
}

func TestInvalidDomains(t *testing.T) {
	for _, domain := range []string{"", ".", "a..test", "-a.test", "a-.test", "a.test..", "a_test", "a.test\n", "127.0.0.1", "bob@b.test", "é.test", strings.Repeat("a", 64) + ".test"} {
		if _, err := ResolveMX(t.Context(), fixture{}, domain, time.Second); !errors.Is(err, ErrInvalidDomain) {
			t.Errorf("domain %q error = %v", domain, err)
		}
	}
}

func TestTimeoutAndCancellation(t *testing.T) {
	lookup := fixture{mx: func(ctx context.Context, _ string) ([]*net.MX, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	guard, stop := context.WithTimeout(t.Context(), 3*time.Second)
	defer stop()
	_, err := ResolveMX(guard, lookup, "b.test", 20*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) || guard.Err() != nil {
		t.Fatalf("resolver timeout = %v, parent = %v", err, guard.Err())
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := ResolveMX(ctx, fixture{}, "b.test", time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation error = %v", err)
	}
}

func ExampleResolveMX() {
	lookup := fixture{
		mx: func(_ context.Context, name string) ([]*net.MX, error) {
			switch name {
			case "b.test.":
				return []*net.MX{{Host: "backup.b.test.", Pref: 20}, {Host: "mx.b.test.", Pref: 10}}, nil
			case "no-mail.test.":
				return []*net.MX{{Host: "."}}, nil
			default:
				return nil, &net.DNSError{IsNotFound: true}
			}
		},
		ip: func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("192.0.2.10")}, nil
		},
	}
	for _, domain := range []string{"b.test", "no-mail.test", "implicit.test"} {
		routes, err := ResolveMX(context.Background(), lookup, domain, time.Second)
		fmt.Println(domain)
		if err != nil {
			fmt.Println(err)
		}
		for _, route := range routes {
			fmt.Printf("%d %s\n", route.Preference, route.Host)
			if route.Implicit {
				fmt.Println("implicit address", route.Addresses[0])
			}
		}
	}

	// Output:
	// b.test
	// 10 mx.b.test.
	// 20 backup.b.test.
	// no-mail.test
	// domain advertises that it accepts no mail
	// implicit.test
	// 0 implicit.test.
	// implicit address 192.0.2.10
}
