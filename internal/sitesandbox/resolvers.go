package sitesandbox

import (
	"net/netip"
	"strings"
)

// The name servers this host's programs ask, and whether one of them lies
// inside DeniedAddresses (11 Dec 2026). IPAddressDeny= has no port: where
// /etc/resolv.conf names a resolver inside the refused addresses (some clouds
// answer DNS at a link-local address) and a site's program asks it directly,
// the address block would stop that program's name lookups. The site reach
// table already keeps DNS to a named resolver working (docs/SITE-SANDBOX.md
// §11.1, rule 3); on such a host the block is not rendered
// (Caps.AddressBlockEnforced) and the note resolver_in_block names the
// address; it is not a gap and closes nothing.
//
// Sunucunun ad sunucuları ve biri engellenen adreslerin içindeyse: o sunucuda
// adres engeli yazılmaz; adres bir notla adıyla söylenir, hiçbir işlem kapanmaz.

// ResolvConf is the file the resolver library reads.
const ResolvConf = "/etc/resolv.conf"

// ContainerFile is the file systemd itself writes when it runs inside a
// container (its content names the container manager).
const ContainerFile = "/run/systemd/container"

// ParseResolvConf reads the "nameserver" lines of /etc/resolv.conf (the one
// reader of the tree's site rules: the reach table reads with it too).
func ParseResolvConf(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "nameserver" {
			out = append(out, fields[1])
		}
	}
	return out
}

// HostResolvers are the name servers ResolvConf names. None named or no
// readable file: 127.0.0.1 and ::1, where the resolver library then asks (the
// reach table's rule, for the same reason).
func HostResolvers(read func(string) ([]byte, error)) []string {
	var out []string
	if raw, err := read(ResolvConf); err == nil {
		out = ParseResolvConf(string(raw))
	}
	if len(out) == 0 {
		out = []string{"127.0.0.1", "::1"}
	}
	return out
}

// ResolverLibraryMax is how many name servers the resolver library asks:
// the first three valid "nameserver" lines (glibc's MAXNS); lines after them
// are read by nothing a program runs.
const ResolverLibraryMax = 3

// ResolverInDenied is the first of the resolvers a program asks (the first
// ResolverLibraryMax valid addresses, fix round 2) that lies inside
// DeniedAddresses ("" when none); any one of those inside is enough. An IPv6
// address may carry its interface ("fe80::1%eth0"); a value that is not an
// address is not a resolver the library asks and does not count. The list
// itself (ParseResolvConf, which the reach table reads whole) is not cut:
// the limit lives here, in the condition.
func ResolverInDenied(resolvers []string) string {
	asked := 0
	for _, r := range resolvers {
		addr, err := netip.ParseAddr(r)
		if err != nil {
			continue
		}
		if asked++; asked > ResolverLibraryMax {
			break
		}
		plain := addr.WithZone("").Unmap()
		for _, denied := range DeniedAddresses {
			prefix, err := netip.ParsePrefix(denied)
			if err == nil && prefix.Contains(plain) {
				return addr.WithZone("").String()
			}
		}
	}
	return ""
}

// containerName is what ContainerFile says, bounded to a plain word.
func containerName(raw []byte) string {
	name := strings.TrimSpace(string(raw))
	if len(name) > 32 {
		name = name[:32]
	}
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, name)
	if clean == "" {
		return "container"
	}
	return clean
}
