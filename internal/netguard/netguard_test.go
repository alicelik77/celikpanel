package netguard

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
)

// The one address rule, both families and the IPv4-carrying IPv6 forms.
func TestAddressRule(t *testing.T) {
	internal := []string{
		// IPv4: loopback, private, shared, link-local and metadata, unspecified,
		// multicast, reserved, documentation, benchmarking, protocol assignments.
		"127.0.0.1", "127.5.6.7", "10.0.0.1", "10.255.255.255", "172.16.0.1", "172.31.255.255",
		"192.168.0.1", "100.64.0.1", "100.127.255.254", "100.100.100.200", "169.254.169.254",
		"169.254.0.23", "0.0.0.0", "0.1.2.3", "224.0.0.1", "239.255.255.250", "240.0.0.1",
		"255.255.255.255", "192.0.0.1", "192.0.2.10", "198.51.100.10", "203.0.113.10",
		"198.18.0.1", "198.19.255.255", "192.88.99.1",
		// IPv6: loopback, unspecified, unique-local (AWS metadata), link-local,
		// multicast, site-local, discard, documentation, protocol assignments.
		"::1", "::", "fc00::1", "fd12:3456::1", "fd00:ec2::254", "fe80::1", "fe80::1%eth0",
		"ff02::1", "ff0e::1", "fec0::1", "100::1", "2001:db8::1", "3fff::1", "2001::1",
		"2001:10::1", "5f00::1", "64:ff9b:1::1",
		// IPv4-mapped, IPv4-compatible, IPv4-translated, NAT64 and 6to4 forms of
		// inside addresses.
		"::ffff:127.0.0.1", "::ffff:7f00:1", "::ffff:169.254.169.254", "::ffff:10.0.0.1",
		"::127.0.0.1", "::ffff:0:127.0.0.1", "::ffff:0:a00:1", "64:ff9b::127.0.0.1",
		"64:ff9b::10.0.0.1", "64:ff9b::a9fe:a9fe", "2002:7f00:1::1", "2002:a00:1::",
		"2002:c0a8:101::1",
	}
	public := []string{
		"203.0.114.10", "198.51.101.7", "8.8.8.8", "1.1.1.1", "100.128.0.1", "172.32.0.1",
		"192.169.0.1", "2001:db9::10", "2606:4700::1111", "2a00:1450:4001::1",
		"::ffff:203.0.114.10", "64:ff9b::203.0.114.10", "::ffff:0:203.0.114.10", "2002:cb00:720a::1",
	}
	for _, value := range internal {
		addr := netip.MustParseAddr(value)
		if !IsInternal(addr) || Judge(addr, nil) != Internal {
			t.Errorf("%s: not judged internal", value)
		}
	}
	for _, value := range public {
		addr := netip.MustParseAddr(value)
		if IsInternal(addr) || Judge(addr, nil) != Public {
			t.Errorf("%s: not judged public", value)
		}
	}
}

func TestThisServersOwnAddresses(t *testing.T) {
	own := OwnAddresses(func() ([]net.Addr, error) {
		return []net.Addr{
			&net.IPNet{IP: net.ParseIP("198.51.101.7"), Mask: net.CIDRMask(24, 32)},
			&net.IPAddr{IP: net.ParseIP("203.0.114.99")}, // not an interface network: ignored
		}, nil
	}, "2001:db9::7", " ", "not-an-address", "::ffff:203.0.114.50")
	want := map[netip.Addr]bool{
		netip.MustParseAddr("198.51.101.7"): true, netip.MustParseAddr("2001:db9::7"): true,
		netip.MustParseAddr("203.0.114.50"): true,
	}
	if len(own) != len(want) {
		t.Fatalf("own addresses %v", own)
	}
	for _, addr := range own {
		if !want[addr] {
			t.Fatalf("unexpected own address %s in %v", addr, own)
		}
	}
	for value, verdict := range map[string]Verdict{
		"198.51.101.7":        ThisServer,
		"::ffff:198.51.101.7": ThisServer,
		"2001:db9::7":         ThisServer,
		"203.0.114.50":        ThisServer,
		"203.0.114.51":        Public,
		"127.0.0.1":           Internal,
	} {
		if got := Judge(netip.MustParseAddr(value), own); got != verdict {
			t.Errorf("%s: %s, want %s", value, got, verdict)
		}
	}
}

func fakeLookup(records map[string][]string) func(context.Context, string) ([]net.IPAddr, error) {
	return func(_ context.Context, host string) ([]net.IPAddr, error) {
		values, ok := records[host]
		if !ok {
			return nil, errors.New("no such host")
		}
		var out []net.IPAddr
		for _, value := range values {
			out = append(out, net.IPAddr{IP: net.ParseIP(value)})
		}
		return out, nil
	}
}

// The check on the text, before any connection.
func TestCheckHost(t *testing.T) {
	lookup := fakeLookup(map[string][]string{
		"s3.example.com":       {"203.0.114.10"},
		"dual.example.com":     {"203.0.114.10", "2001:db9::10"},
		"internal.example.com": {"10.0.0.5"},
		"mixed.example.com":    {"203.0.114.10", "127.0.0.1"},
		"meta.example.com":     {"169.254.169.254"},
		"mapped.example.com":   {"::ffff:192.168.1.1"},
		"self.example.com":     {"198.51.101.7"},
		"empty.example.com":    {},
	})
	own := []netip.Addr{netip.MustParseAddr("198.51.101.7")}
	for host, want := range map[string]Verdict{
		"s3.example.com":       Public,
		"S3.Example.COM.":      Public,
		"dual.example.com":     Public,
		"203.0.114.10":         Public,
		"[2001:db9::10]":       Public,
		"internal.example.com": Internal,
		"mixed.example.com":    Internal,
		"meta.example.com":     Internal,
		"mapped.example.com":   Internal,
		"127.0.0.1":            Internal,
		"[::1]":                Internal,
		"::ffff:127.0.0.1":     Internal,
		"fe80::1%eth0":         Internal,
		"localhost":            Internal,
		"backup.localhost":     Internal,
		"127.1":                Internal,
		"2130706433":           Internal,
		"0x7f.0x0.0x0.0x1":     Internal,
		"bucket.10.0.0.1":      Internal,
		"":                     Internal,
		"198.51.101.7":         ThisServer,
		"self.example.com":     ThisServer,
		"missing.example.com":  Unresolved,
		"empty.example.com":    Unresolved,
	} {
		if got := CheckHost(context.Background(), host, lookup, own); got != want {
			t.Errorf("%q: %s, want %s", host, got, want)
		}
	}
}

// The dial control judges the address really dialled; a nil guard allows all.
func TestGuardControl(t *testing.T) {
	guard := NewGuard([]netip.Addr{netip.MustParseAddr("198.51.101.7")})
	for address, want := range map[string]Verdict{
		"203.0.114.10:443":         Public,
		"[2001:db9::10]:22":        Public,
		"127.0.0.1:9000":           Internal,
		"[::1]:22":                 Internal,
		"[::ffff:127.0.0.1]:22":    Internal,
		"[64:ff9b::a00:1]:443":     Internal,
		"169.254.169.254:80":       Internal,
		"[fe80::1%eth0]:22":        Internal,
		"198.51.101.7:1923":        ThisServer,
		"[::ffff:198.51.101.7]:22": ThisServer,
		"not-an-address":           Internal,
		"name.example:22":          Internal,
	} {
		err := guard.Control("tcp", address, nil)
		refused := Refused(err)
		switch {
		case want == Public && err != nil:
			t.Errorf("%s: refused: %v", address, err)
		case want != Public && (refused == nil || refused.Verdict != want):
			t.Errorf("%s: %v, want a refusal %s", address, err, want)
		}
	}
	var none *Guard
	if err := none.Control("tcp", "127.0.0.1:22", nil); err != nil {
		t.Fatalf("nil guard refused: %v", err)
	}
	if none.Dialer(0, 0).Control != nil || guard.Dialer(0, 0).Control == nil {
		t.Fatal("the dialer's control is not the guard's")
	}
	// The refusal names no address.
	if text := (&RefusedError{Verdict: Internal}).Error(); text == "" || containsDigit(text) {
		t.Fatalf("refusal text %q", text)
	}
}

func containsDigit(s string) bool {
	for _, r := range s {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

// A refusal comes before the connection: nothing reaches a listener.
func TestGuardRefusesBeforeConnecting(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	accepted := make(chan struct{}, 4)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			accepted <- struct{}{}
			conn.Close()
		}
	}()
	guard := NewGuard(nil)
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	for _, address := range []string{ln.Addr().String(), net.JoinHostPort("localhost", port)} {
		conn, err := guard.Dialer(0, 0).DialContext(context.Background(), "tcp", address)
		if err == nil {
			conn.Close()
			t.Fatalf("%s: dial allowed", address)
		}
		if Refused(err) == nil {
			t.Fatalf("%s: not the guard's refusal: %v", address, err)
		}
	}
	// The same listener is reached without a guard: the refusal was the guard's.
	var none *Guard
	conn, err := none.Dialer(0, 0).DialContext(context.Background(), "tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	<-accepted
	select {
	case <-accepted:
		t.Fatal("a refused dial reached the listener")
	default:
	}
}
