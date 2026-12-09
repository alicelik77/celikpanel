// Package netguard holds the one rule for an address that an account other
// than the administrator may make CelikPanel's own processes reach: a public
// address of another machine. Loopback, private, shared, link-local (cloud
// metadata among them), unspecified, multicast, reserved and documentation
// ranges, IPv6 unique-local and link-local addresses, and this server's own
// addresses are refused. IPv4-mapped, IPv4-compatible and IPv4-translated
// forms (::ffff:a.b.c.d, ::ffff:0:a.b.c.d, 64:ff9b::/96, 2002::/16) are
// judged by the IPv4 address they carry.
//
// The rule is used by a proxy site's upstream (cmd/panel/proxy_target.go,
// 2 November 2026) and by the remote backup destinations of resellers and
// customers (Guard: judged on the address really dialled, so a name that
// points inside, or starts to later, is refused before any connection).
//
// Bir yöneticinin dışındaki hesabın CelikPanel süreçlerine ulaştırabileceği
// adres için tek kural: başka bir makinenin kamusal adresi. Yerel, özel ağ,
// bağlantı-yerel (bulut üst verisi dahil), ayrılmış aralıklar ve bu sunucunun
// kendi adresleri reddedilir; IPv4 taşıyan IPv6 biçimleri taşıdıkları IPv4
// adresine göre değerlendirilir.
package netguard

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"syscall"
	"time"
)

// Verdict is what the rule says of an address or a host.
type Verdict int

const (
	// Public: a public address of another machine.
	Public Verdict = iota
	// Internal: on this server's loopback, a private, shared, link-local or
	// reserved range, or a name that points there.
	Internal
	// ThisServer: one of this server's own addresses, or a name that points
	// to one.
	ThisServer
	// Unresolved: a name that could not be looked up now. Not a refusal by
	// itself; the dial judges whatever it resolves to later.
	Unresolved
)

func (v Verdict) String() string {
	switch v {
	case Public:
		return "public"
	case Internal:
		return "internal"
	case ThisServer:
		return "this_server"
	case Unresolved:
		return "unresolved"
	}
	return "unknown"
}

// Address ranges refused besides those netip names (loopback, private,
// link-local, multicast, unspecified).
var internalPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this network"; 0.0.0.0 reaches this host
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT (shared); holds 100.100.100.200 metadata
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // documentation (TEST-NET-1)
	netip.MustParsePrefix("192.88.99.0/24"),  // former 6to4 relay anycast
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // documentation (TEST-NET-2)
	netip.MustParsePrefix("203.0.113.0/24"),  // documentation (TEST-NET-3)
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved, incl. 255.255.255.255
	netip.MustParsePrefix("::/96"),           // IPv4-compatible IPv6 (incl. ::1, ::)
	netip.MustParsePrefix("64:ff9b:1::/48"),  // local-use NAT64
	netip.MustParsePrefix("100::/64"),        // discard-only
	netip.MustParsePrefix("2001::/23"),       // IETF protocol assignments (Teredo, ORCHID...)
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("3fff::/20"),       // documentation
	netip.MustParsePrefix("5f00::/16"),       // segment routing identifiers
	netip.MustParsePrefix("fec0::/10"),       // old site-local
}

// IPv6 forms that carry an IPv4 address: judged by that address.
var (
	nat64      = netip.MustParsePrefix("64:ff9b::/96")    // well-known NAT64 prefix, last 32 bits
	translated = netip.MustParsePrefix("::ffff:0:0:0/96") // IPv4-translated (SIIT), last 32 bits
	sixToFour  = netip.MustParsePrefix("2002::/16")       // 6to4, bits 16-47
)

// IsInternal reports an address that is not a public address of another
// machine (this server's own public addresses are judged by Judge).
// IPv4-mapped (::ffff:a.b.c.d), IPv4-translated (::ffff:0:a.b.c.d), NAT64
// (64:ff9b::/96) and 6to4 (2002::/16) forms are judged by the IPv4 address
// they carry.
func IsInternal(addr netip.Addr) bool {
	addr = addr.WithZone("").Unmap()
	if addr.Is6() {
		raw := addr.As16()
		switch {
		case nat64.Contains(addr), translated.Contains(addr):
			return IsInternal(netip.AddrFrom4([4]byte{raw[12], raw[13], raw[14], raw[15]}))
		case sixToFour.Contains(addr):
			return IsInternal(netip.AddrFrom4([4]byte{raw[2], raw[3], raw[4], raw[5]}))
		}
	}
	if !addr.IsValid() || addr.IsLoopback() || addr.IsPrivate() || addr.IsUnspecified() ||
		addr.IsLinkLocalUnicast() || addr.IsMulticast() || addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() {
		return true
	}
	for _, prefix := range internalPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// Judge says whether addr may be reached: Internal, ThisServer (one of own)
// or Public.
func Judge(addr netip.Addr, own []netip.Addr) Verdict {
	if IsInternal(addr) {
		return Internal
	}
	plain := addr.WithZone("").Unmap()
	for _, mine := range own {
		if mine.WithZone("").Unmap() == plain {
			return ThisServer
		}
	}
	return Public
}

// OwnAddresses are this server's addresses: every interface address that
// interfaces reports, and the extra values (detected public addresses behind
// NAT, the address server setup recorded) that parse as addresses.
func OwnAddresses(interfaces func() ([]net.Addr, error), extra ...string) []netip.Addr {
	var own []netip.Addr
	add := func(value string) {
		if addr, err := netip.ParseAddr(strings.TrimSpace(value)); err == nil {
			own = append(own, addr.WithZone("").Unmap())
		}
	}
	if interfaces != nil {
		if list, err := interfaces(); err == nil {
			for _, item := range list {
				if network, ok := item.(*net.IPNet); ok {
					add(network.IP.String())
				}
			}
		}
	}
	for _, value := range extra {
		add(value)
	}
	return own
}

// LookupTimeout bounds one name lookup of CheckHost.
const LookupTimeout = 5 * time.Second

// CheckHost judges a host as written, before any connection: a literal
// address (with or without brackets) directly; "localhost" and names under
// it as Internal; a name whose last label is a number (another spelling of
// an address that system resolvers accept, such as 127.1 or 2130706433) as
// Internal; any other name by every address it resolves to now. A name that
// cannot be looked up is Unresolved: the dial judges it if it resolves later.
func CheckHost(ctx context.Context, host string, lookup func(context.Context, string) ([]net.IPAddr, error), own []netip.Addr) Verdict {
	host = strings.TrimSpace(host)
	if len(host) >= 2 && host[0] == '[' && host[len(host)-1] == ']' {
		host = host[1 : len(host)-1]
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "" {
		return Internal
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.Zone() != "" {
			return Internal
		}
		return Judge(addr, own)
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return Internal
	}
	labels := strings.Split(host, ".")
	if last := labels[len(labels)-1]; strings.Trim(last, "0123456789") == "" || strings.HasPrefix(last, "0x") {
		return Internal
	}
	if lookup == nil {
		return Unresolved
	}
	lookupCtx, cancel := context.WithTimeout(ctx, LookupTimeout)
	resolved, err := lookup(lookupCtx, host)
	cancel()
	if err != nil || len(resolved) == 0 {
		return Unresolved
	}
	verdict := Public
	for _, ip := range resolved {
		addr, ok := netip.AddrFromSlice(ip.IP)
		if !ok {
			return Internal
		}
		// Any address may be the one dialled: one inside refuses the name.
		switch Judge(addr, own) {
		case Internal:
			return Internal
		case ThisServer:
			verdict = ThisServer
		}
	}
	return verdict
}

// RefusedError is the error of a dial the Guard refused. It names no
// address: the refusal is the same whatever listens there, and it comes
// before any connection.
type RefusedError struct {
	Verdict Verdict
}

func (e *RefusedError) Error() string {
	if e.Verdict == ThisServer {
		return "netguard: refused, the address is this server's own"
	}
	return "netguard: refused, the address is not a public address of another machine"
}

// Refused returns the guard's refusal inside err, or nil.
func Refused(err error) *RefusedError {
	var refused *RefusedError
	if errors.As(err, &refused) {
		return refused
	}
	return nil
}

// Guard lets a dial reach only a public address of another machine. A nil
// *Guard allows every address (the administrator's own choice).
type Guard struct {
	own []netip.Addr
}

// NewGuard returns a guard that also refuses this server's own addresses.
func NewGuard(own []netip.Addr) *Guard {
	return &Guard{own: append([]netip.Addr(nil), own...)}
}

// Own returns this server's addresses the guard refuses.
func (g *Guard) Own() []netip.Addr {
	if g == nil {
		return nil
	}
	return append([]netip.Addr(nil), g.own...)
}

// Allows reports whether addr may be dialled. A nil guard allows everything.
func (g *Guard) Allows(addr netip.Addr) error {
	if g == nil {
		return nil
	}
	if verdict := Judge(addr, g.own); verdict != Public {
		return &RefusedError{Verdict: verdict}
	}
	return nil
}

// Control is a net.Dialer.Control function: it runs after the name was
// resolved and before the connection is made, with the address really
// dialled, and refuses it unless the rule says Public. An address it cannot
// read is refused too.
func (g *Guard) Control(_, address string, _ syscall.RawConn) error {
	if g == nil {
		return nil
	}
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		host, _, splitErr := net.SplitHostPort(address)
		if splitErr != nil {
			return &RefusedError{Verdict: Internal}
		}
		addr, parseErr := netip.ParseAddr(host)
		if parseErr != nil {
			return &RefusedError{Verdict: Internal}
		}
		return g.Allows(addr)
	}
	return g.Allows(addrPort.Addr())
}

// Dialer returns a dialer whose every connection the guard judges. With a
// nil guard it is a plain dialer.
func (g *Guard) Dialer(timeout, keepAlive time.Duration) *net.Dialer {
	d := &net.Dialer{Timeout: timeout, KeepAlive: keepAlive}
	if g != nil {
		d.Control = g.Control
	}
	return d
}
