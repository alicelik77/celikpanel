package membership

// The visitor's address. A licence is bound to the address its server calls from, and the
// limits count by it, so it must never be something the visitor chose.
//
// The service listens on the loopback only. Behind the web server of the same machine every
// request comes from 127.0.0.1, and the web server puts the address it saw itself at the
// END of X-Forwarded-For, after whatever the visitor sent. So exactly one value is read: the
// last one, and only from a loopback peer.

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// PeerAddress is the TCP peer, never a header.
func PeerAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ForwardedAddress is the address the web server of this machine saw, "" when it cannot be
// told (the request is then answered 503, never counted or bound to a guess).
//
// A request without the header did not pass the web server: a check made on the machine
// itself. It keeps its loopback address, which no licence is ever bound to.
func ForwardedAddress(r *http.Request) string {
	peer := PeerAddress(r)
	from, err := netip.ParseAddr(peer)
	if err != nil || !from.Unmap().IsLoopback() {
		return "" // not the web server of this machine
	}
	return lastForwarded(r, peer)
}

// SocketAddress is ForwardedAddress for a service that listens on a socket file: who may
// open that file is this machine's own web server or the program in front.
func SocketAddress(r *http.Request) string { return lastForwarded(r, "127.0.0.1") }

func lastForwarded(r *http.Request, without string) string {
	lines, ok := r.Header["X-Forwarded-For"]
	if !ok {
		return without
	}
	list := strings.Split(strings.Join(lines, ","), ",")
	seen, err := netip.ParseAddr(strings.Trim(list[len(list)-1], " \t"))
	if err != nil || seen.Zone() != "" {
		return ""
	}
	return seen.Unmap().String()
}

// limitAddress is the name an address has in the request limits. One subscriber is usually
// given a whole IPv6 /64; counted by the full address, one machine would have 2^64 counters.
func limitAddress(address string) string {
	if network := limitNetwork(address, 64); network != "" {
		return network
	}
	return address
}

// limitNetwork is the IPv6 network of that many bits an address is in, "" for any other address.
func limitNetwork(address string, bits int) string {
	ip, err := netip.ParseAddr(address)
	if err != nil || ip.Is4() {
		return ""
	}
	return netip.PrefixFrom(ip.WithZone(""), bits).Masked().String()
}
