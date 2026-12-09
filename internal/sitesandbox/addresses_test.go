package sitesandbox

import (
	"net/netip"
	"testing"
)

// TestNetipNamedIPv4MatchesItsPredicates holds each prefix written for
// nftables to the netip predicate it stands for: its first and last address
// are named by it, the addresses just outside are not.
func TestNetipNamedIPv4MatchesItsPredicates(t *testing.T) {
	named := func(addr netip.Addr) bool {
		return addr.IsUnspecified() || addr.IsLoopback() || addr.IsPrivate() ||
			addr.IsLinkLocalUnicast() || addr.IsMulticast()
	}
	for _, prefix := range netipNamedIPv4 {
		first := prefix.Masked().Addr()
		last := lastAddr(prefix)
		if !named(first) || !named(last) {
			t.Errorf("%s: its ends are not named by netip", prefix)
		}
		if before := first.Prev(); before.IsValid() && named(before) && !inAny(before, netipNamedIPv4) {
			t.Errorf("%s: the address before it is named by netip but not listed", prefix)
		}
		if after := last.Next(); after.IsValid() && after.Is4() && named(after) && !inAny(after, netipNamedIPv4) {
			t.Errorf("%s: the address after it is named by netip but not listed", prefix)
		}
	}
}

// TestNotPublicIPv4 is the one list: it holds the metadata addresses, the
// private, shared and reserved ranges, and no range twice or inside another.
func TestNotPublicIPv4(t *testing.T) {
	list := NotPublicIPv4()
	for _, value := range []string{"169.254.169.254", "100.100.100.200", "10.8.0.2", "172.31.255.255",
		"192.168.1.1", "127.0.0.1", "0.0.0.0", "100.64.0.1", "224.0.0.1", "255.255.255.255", "198.19.0.1", "192.0.0.8"} {
		if !inAny(netip.MustParseAddr(value), list) {
			t.Errorf("%s is not in the list", value)
		}
	}
	for _, value := range []string{"1.1.1.1", "8.8.8.8", "93.184.216.34", "100.128.0.1", "172.32.0.1"} {
		if inAny(netip.MustParseAddr(value), list) {
			t.Errorf("%s is a public address but is in the list", value)
		}
	}
	for i, a := range list {
		if !a.Addr().Is4() || a != a.Masked() {
			t.Errorf("%s is not a masked IPv4 prefix", a)
		}
		for j, b := range list {
			if i != j && a.Overlaps(b) {
				t.Errorf("%s and %s overlap", a, b)
			}
		}
	}
}

func inAny(addr netip.Addr, list []netip.Prefix) bool {
	for _, prefix := range list {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func lastAddr(prefix netip.Prefix) netip.Addr {
	raw := prefix.Masked().Addr().As4()
	host := 32 - prefix.Bits()
	value := uint32(raw[0])<<24 | uint32(raw[1])<<16 | uint32(raw[2])<<8 | uint32(raw[3])
	if host > 0 {
		value |= (uint32(1) << host) - 1
	}
	return netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)})
}
