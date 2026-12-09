package sitesandbox

import (
	"net/netip"
	"sort"
)

// NotPublicPrefixes are the address ranges, besides those Go's netip names
// (loopback, private, link-local, multicast, unspecified), that are not a
// public address of another machine. The proxy site's check
// (cmd/panel/proxy_target.go, proxyTargetInternalPrefixes) refuses them, and
// the VPN's forward filter drops packets to their IPv4 part (NotPublicIPv4).
// Moved here from the proxy check (8 December 2026) so that both read one
// list.
//
// Başka bir makinenin kamusal adresi olmayan aralıklar (netip'in adlandırdıkları
// dışında); vekil site denetimi ve VPN'in yönlendirme süzgeci bu tek listeyi okur.
var NotPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),      // "this network"; 0.0.0.0 reaches this host
	netip.MustParsePrefix("100.64.0.0/10"),  // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),   // IETF protocol assignments
	netip.MustParsePrefix("198.18.0.0/15"),  // benchmarking
	netip.MustParsePrefix("240.0.0.0/4"),    // reserved, incl. 255.255.255.255
	netip.MustParsePrefix("::/96"),          // IPv4-compatible IPv6 (incl. ::1, ::)
	netip.MustParsePrefix("fec0::/10"),      // old site-local
	netip.MustParsePrefix("64:ff9b:1::/48"), // local-use NAT64
}

// netipNamedIPv4 are the IPv4 ranges netip's predicates name, in the prefix
// form nftables needs: IsUnspecified, IsLoopback, IsPrivate,
// IsLinkLocalUnicast and IsMulticast (IsLinkLocalMulticast lies inside the
// last). The package's test holds each one to its predicate.
var netipNamedIPv4 = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/32"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("224.0.0.0/4"),
}

// NotPublicIPv4 is the one IPv4 list of ranges that are not a public address
// of another machine: netip's named ranges, the IPv4 entries of
// DeniedAddresses and of NotPublicPrefixes, sorted, with every range that lies
// inside another left out (nftables refuses overlapping elements in a set).
// The VPN's forward filter (cmd/agent/vpn_forward_filter.go) renders it; the
// proxy site's check judges by the same ranges (cmd/panel test
// TestProxyCheckAndVPNFilterReadOneList).
//
// Başka bir makinenin kamusal adresi olmayan IPv4 aralıklarının tek listesi.
func NotPublicIPv4() []netip.Prefix {
	var all []netip.Prefix
	all = append(all, netipNamedIPv4...)
	for _, value := range DeniedAddresses {
		if prefix, err := netip.ParsePrefix(value); err == nil && prefix.Addr().Is4() {
			all = append(all, prefix.Masked())
		}
	}
	for _, prefix := range NotPublicPrefixes {
		if prefix.Addr().Is4() {
			all = append(all, prefix.Masked())
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if c := all[i].Addr().Compare(all[j].Addr()); c != 0 {
			return c < 0
		}
		return all[i].Bits() < all[j].Bits()
	})
	var out []netip.Prefix
	for _, prefix := range all {
		inside := false
		for _, kept := range out {
			if kept.Bits() <= prefix.Bits() && kept.Contains(prefix.Addr()) {
				inside = true
				break
			}
		}
		if !inside {
			out = append(out, prefix)
		}
	}
	return out
}
