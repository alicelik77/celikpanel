package sitesandbox

import (
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/panellisten"
)

// The reach table (R4a, 2 Dec 2026): what a site's ACCOUNT may reach on this
// server itself, and no handshake on a port that is not its own.
//
// One native nftables table, inet celikpanel_reach, keyed on the uid of the
// socket (meta skuid), in its own file ReachFile beside the SMTP block. It is
// a sibling of the mail table (egress.go), never part of it nor of the
// firewall's own table: both tables sit on the output hook and a packet must
// pass both. Because it is keyed on the account, it covers every process a
// site's account runs: its programs, tasks, PHP (the shared service too), SSH
// sessions and the tools the Agent runs as that account.
//
//   - At this server's own addresses (fib daddr type local: loopback, ::1 and
//     the public addresses) a site's account may reach only DNS (exactly at
//     the resolvers /etc/resolv.conf names; UDP only where the product's
//     DNS engine listens there), the web server, the
//     database engines' ports, the mail sign-in ports, its own
//     recorded ports and what the server's owner allows (of the ports
//     closed to websites, only Redis, Memcached and SSH, each to one site by
//     an exact entry: rounds 5c and 5d). Everything else
//     there is refused; other servers are not touched by this table, except
//     the cloud provider's metadata address (refused) and broadcast and
//     multicast destinations (refused unless the port is the account's own or
//     the owner's; a closed port only by the owner's exact entry on one of
//     those three: round 5d).
//   - The chain runs at priority -150: after connection tracking (-200),
//     before the output NAT (-100), so a destination is judged as the site
//     sent it, not as a later DNAT rewrote it (fix round, review A-S2).
//   - The port guard: every SYN-ACK goes through the chain synack_guard. A
//     socket of a site's account never completes a handshake (its SYN-ACK is
//     dropped) from a port that is not one of its own recorded ports or one
//     the owner let that account listen on (owner_listen). The lab
//     established that the SYN-ACK carries the listener's uid on both
//     supported systems (facts probe Q1). A SYN-ACK WITHOUT a socket (a SYN
//     cookie: the kernel attaches none, so no uid matches) towards this
//     server's own addresses from a port at or above the unprivileged start
//     is dropped too: a site cannot pass the guard by forcing cookies on its
//     own listener (fix round, review A-B1). Ports below that start are
//     exempt: an account that is not root cannot bind them.
//   - At most ReachSignInLimit simultaneous connections per site account to
//     the mail sign-in ports here (facts probe Q2: the declared counter
//     form).
//   - The table remembers for 24 hours which site account was refused which
//     port here (reach_seen) and which one's handshake was dropped
//     (guard_seen): the panel names the site to the administrator. Their
//     content is the kernel's; nothing depends on it.
//
// The base file holds CelikPanel's part only. The server owner's own file
// ReachOwnerFile (created once, never rewritten) is loaded as a second step,
// so a broken owner's file never leaves the server without the base table.
// The boot unit ReachUnit loads both; the table's own guard (ReachGuardTimer,
// fix round decision D-2) loads them again within 30 seconds after "nft
// flush ruleset" while ReachUnit is enabled. The SMTP guard (egress.go) has
// no part in it. The table is not a start condition of any site unit. It
// works without CelikPanel (D-022).

const (
	// ReachFile is CelikPanel's part of the table (D-031 header).
	ReachFile = EgressDir + "/reach.nft"
	// ReachTable names the nftables table.
	ReachTable = "celikpanel_reach"
	// ReachUnit loads the table at boot, before the network is up.
	ReachUnit = "celikpanel-reach.service"
	// The table's own guard (fix round, decision D-2): ReachGuardTimer runs
	// ReachGuardUnit, which runs ReachGuardScript; its last finding is kept
	// in ReachGuardStateFile (one journal line per change).
	ReachGuardScript    = EgressDir + "/reach-guard.sh"
	ReachGuardUnit      = "celikpanel-reach-guard.service"
	ReachGuardTimer     = "celikpanel-reach-guard.timer"
	ReachGuardStateFile = "/run/celikpanel-reach-guard.state"
	// ReachLockFile is the lock the unit's nft steps and the Agent's write
	// and load share (fix round, review L-M2); flock is util-linux's, part
	// of every supported system's base installation.
	ReachLockFile = "/run/celikpanel-reach.lock"
	ReachFlock    = "/usr/bin/flock"
	// Third fix round (N-M4): how long each step of ReachUnit waits for the
	// lock (seconds), how long its start may take in all, and how long the
	// guard's unit may take (longer: its restart of ReachUnit must return).
	ReachLockWait          = "60"
	ReachUnitStartTimeout  = "150s"
	ReachGuardStartTimeout = "180s"
	// ReachGuardRetrySeconds (fourth fix round): the guard tries a file whose
	// load failed again this long after its last try (a changed file at
	// once). Fifth fix round (M-7): after each of its first
	// ReachGuardQuickTries failed tries the same file is tried again
	// ReachGuardQuickRetrySeconds later, then every ReachGuardRetrySeconds.
	ReachGuardRetrySeconds      = 600
	ReachGuardQuickRetrySeconds = 60
	ReachGuardQuickTries        = 5
	// ReachOwnerDir and ReachOwnerFile are the server owner's own additions.
	ReachOwnerDir  = "/etc/celikpanel-reach"
	ReachOwnerFile = ReachOwnerDir + "/allow.nft"
	// The table's named objects.
	ReachSiteSet      = "site_uids"
	ReachOwnSet       = "own_ports"
	ReachServerTCPSet = "server_tcp"
	// ReachDNSv4Set and ReachDNSv6Set: where a site may ask DNS, over UDP
	// and TCP: exactly the resolvers /etc/resolv.conf names (review A-S5 b;
	// second boundary review S-2: no loopback range unless named).
	ReachDNSv4Set = "dns_v4"
	ReachDNSv6Set = "dns_v6"
	// ReachDNSUDPv4Set and ReachDNSUDPv6Set: a named resolver that is this
	// server's own address where the product's DNS engine (BIND, PowerDNS)
	// listens on 53: UDP only, a zone transfer needs TCP (S-2).
	ReachDNSUDPv4Set = "dns_udp_v4"
	ReachDNSUDPv6Set = "dns_udp_v6"
	// The server owner's sets: declared by the base file, filled only by the
	// owner's file. owner_allow: an account may REACH a port here; of the
	// closed ports only ReachOwnerOpenablePorts (round 5b; round 5c, S-A3;
	// round 5d, S2); owner_listen: an account may LISTEN on a port (the
	// guard lets its handshakes through; review A-S3), never on a
	// never-openable one (round 5d, M6); owner_any: every
	// site may reach a port here, never a closed one; owner_metadata: an
	// account may reach the cloud provider's metadata address.
	ReachOwnerAllowSet    = "owner_allow"
	ReachOwnerListenSet   = "owner_listen"
	ReachOwnerAnySet      = "owner_any"
	ReachOwnerMetadataSet = "owner_metadata"
	// The sign-in cap's dynamic set (the name is the first build's).
	ReachMailSet = "mail_conns"
	// What the table refused in the last 24 hours (review L-B2 a): the
	// account and the port it tried here, and the account and the port its
	// dropped handshake came from. The kernel fills them; nothing depends on
	// their content.
	ReachSeenSet      = "reach_seen"
	ReachGuardSeenSet = "guard_seen"
	// ReachSeenUIDsSet (fifth fix round, S-5): every site account refused in
	// the last 24 hours, by its uid alone, updated before the two detail sets
	// at every place they are: one account cannot fill it (ReachSeenUIDsSize
	// is above any number of accounts), so a site whose refusals found the
	// detail sets full is still named.
	ReachSeenUIDsSet  = "seen_uids"
	ReachSeenUIDsSize = 65536
	// ReachGuardChain is the port guard's own chain: every SYN-ACK goes
	// through it (review A-B1).
	ReachGuardChain = "synack_guard"
	// Named counters (each declared in the table: facts probe Q2).
	ReachGuardCounter    = "port_guard_dropped"
	ReachNoSocketCounter = "synack_nosocket_dropped"
	ReachMailCounter     = "mail_guess_refused"
	ReachRefusedCounter  = "reach_refused"
	// ReachSignInLimit is the most simultaneous mail sign-in connections one
	// site account may hold to this server.
	ReachSignInLimit = 4
	// ReachChainPriority: after conntrack (-200), before the output NAT
	// (-100): a destination is judged before a DNAT rewrites it.
	ReachChainPriority = -150
	// ReachSeenSize and ReachSeenTimeout bound the two "seen" sets.
	ReachSeenSize    = 4096
	ReachSeenTimeout = "24h"
	// The cloud providers' instance metadata address over IPv6: refused to
	// site accounts unless the owner names the account in owner_metadata
	// (ReachMetadataV4 below holds the IPv4 ones).
	ReachMetadataV6 = "fd00:ec2::254"
	// ReachDefaultUnprivilegedStart is the kernel's default of
	// net.ipv4.ip_unprivileged_port_start.
	ReachDefaultUnprivilegedStart = 1024
)

// ReachServerTCP are the ports of this server's own services every site's
// account may reach over TCP: the web server 80/443 (a site calls itself by
// its public name), the mail sign-in ports. DNS has its own rules (only to
// the resolvers); the database engines' actual ports are added from the
// records. Not in it: FTP 21 and SSH 22 (fourth fix round, N4: a site's code
// writes its own files directly, never through FTP or SSH to its own
// server), 25, the panel's ports, the database tools' local server,
// OpenDKIM, postfwd, Rspamd, Redis, Memcached, rndc, other sites' ports and
// anything else.
var ReachServerTCP = []int{80, 110, 143, 443, 465, 587, 993, 995}

// ReachClosedPorts are this server's own services' ports that the table
// refuses to every site on purpose (docs/SITE-SANDBOX.md §11.1 lists them;
// second boundary review, B-1). It is the ONE source three places share:
// the rules (the chain's first part refuses them whatever the state or
// direction, and server_tcp never holds one, whatever the records say), the
// documents' list (a test reads §11.1) and the panel's lines about what a
// site was refused (their kind "closed"). The panel's configured port joins
// them at render (ReachInput.PanelPorts). Fifth fix round (M-9): every port
// internal/panellisten names is closed here, reachable (server_tcp), or on
// the test's short "refused by default, on purpose" list with its reason
// (TestReachClosedListAndPanelListen): a new port there fails that test until
// someone decides. CelikPanel's own listeners and the managed services' local
// control and API listeners are closed.
var ReachClosedPorts = []int{
	21,    // FTP: a site's code writes its files directly (fourth fix round, N4)
	22,    // SSH: likewise
	25,    // mail handed over without signing in (SMTP)
	953,   // the DNS server's control channel (rndc)
	1923,  // the panel (the default port of new installations)
	1924,  // the database tools' door
	1925,  // the database tool's door (slice S2b)
	2083,  // the panel (the default port of installations older than alpha.114)
	2084,  // the panel's recovery view (fifth fix round, M-9)
	6379,  // Redis (no password)
	8081,  // the PowerDNS API (fifth fix round, M-9)
	8306,  // the database tools' local server
	8891,  // the mail signing service (OpenDKIM)
	8953,  // the DNS resolver's control channel (fifth fix round, M-9)
	10024, // the content filter's hand-over inside the mail system (round 5c, M-e)
	10025, // the mail server's way back in after the content filter: no sign-in (round 5c, M-e)
	10040, // the outgoing mail limits (postfwd)
	11211, // Memcached (no password)
	11332, // the spam filter (Rspamd)
	11333, // the spam filter (Rspamd)
	11334, // the spam filter's console (Rspamd)
}

// ReachClosed: port is one of ReachClosedPorts, or one of panelPorts (the
// panel's configured ports, where the caller knows them).
func ReachClosed(port int, panelPorts ...int) bool {
	for _, p := range append(append([]int{}, ReachClosedPorts...), panelPorts...) {
		if p == port {
			return true
		}
	}
	return false
}

// ReachOwnerOpenablePorts (round 5c, S-A3; round 5d, S2) are the ONLY ports
// of ReachClosedPorts that the server owner's exact entry (owner_allow: one
// account, one port) opens to that one site: the caches Redis 6379 and
// Memcached 11211 (every site let in can read and change what the others
// keep there) and SSH 22 (it asks for a sign-in of its own). Every other
// closed port - and the panel's configured ports - is opened to a site by
// nothing in the owner's file: services there trust a caller on this server
// (the mail signing service signs for every hosted domain, the panel counts
// loopback as an administrator's address, the mail server takes mail handed
// over without a sign-in), and FTP 21 is passive-only (an entry would open
// its sign-in, never its data ports: round 5d, S2). owner_any opens no closed
// port at all; owner_listen gives nothing on a never-openable one (round 5d,
// M6). TestReachOwnerOpenableClasses classes every closed port: a new one
// fails it until someone decides.
var ReachOwnerOpenablePorts = []int{22, 6379, 11211}

// ReachNeverOpenable (round 5c, S-A3): port is closed to websites
// (ReachClosed with the panel's configured ports) and nothing in the owner's
// file opens it to a site: a panel port always, a fixed closed port unless it
// is one of ReachOwnerOpenablePorts. A port that is not closed is not.
func ReachNeverOpenable(port int, panelPorts ...int) bool {
	for _, p := range panelPorts {
		if p == port {
			return true
		}
	}
	if !ReachClosed(port) {
		return false
	}
	for _, p := range ReachOwnerOpenablePorts {
		if p == port {
			return false
		}
	}
	return true
}

// ReachNeverOpenablePorts are the ports of ReachNeverOpenable, sorted: what
// the chain's owner_allow accept leaves out (S-A3).
func ReachNeverOpenablePorts(panelPorts ...int) []int {
	out := []int{}
	for _, p := range ReachAllClosedPorts(panelPorts...) {
		if ReachNeverOpenable(p, panelPorts...) {
			out = append(out, p)
		}
	}
	return out
}

// ReachOwnerOpenableFor are the closed ports the owner's exact entry opens
// (closed, not ReachNeverOpenable with the panel's configured ports), sorted:
// what the broadcast and multicast accept for an exact entry names (round
// 5d, M5).
func ReachOwnerOpenableFor(panelPorts ...int) []int {
	out := []int{}
	for _, p := range ReachAllClosedPorts(panelPorts...) {
		if !ReachNeverOpenable(p, panelPorts...) {
			out = append(out, p)
		}
	}
	return out
}

// ReachAllClosedPorts are ReachClosedPorts and the panel's configured ports,
// sorted, in every place of the range: what the chain's owner_any accept
// leaves out (round 5c, S-A1).
func ReachAllClosedPorts(panelPorts ...int) []int {
	return sortedPorts(append(append([]int{}, ReachClosedPorts...), panelPorts...))
}

// ReachOwnPortWritten: port may be written into own_ports for a site (fifth
// fix round, S-3). A record that names a closed port (ReachClosed with the
// panel's configured ports) - one made before the 20 November rule, or the
// panel's port moved onto a stopped site's port - does not give the site
// that port: neither the destination accept nor the port guard's return nor
// the answers' accept. The one exception is the database tools' door 1924
// for a site recorded on it from before: internal/panellisten keeps such a
// site on purpose (the door does not bind while it is recorded), and the
// own-destination accept comes before the closed list (S-4), so its own code
// reaches its own program. The site is named to the administrator by the
// panel's line for a Node.js site on a server's port, and a start of a
// program on such a port is refused with the port-taken words.
func ReachOwnPortWritten(port int, panelPorts ...int) bool {
	// The database tool's door (1925, slice S2b) keeps a site recorded on it
	// from before by the same rule as 1924.
	if port == panellisten.DBToolsPort || port == panellisten.DBManagerPort {
		for _, p := range panelPorts {
			if p == port {
				return false
			}
		}
		return true
	}
	return !ReachClosed(port, panelPorts...)
}

// ReachMetadataV4 are the cloud providers' instance metadata addresses over
// IPv4 (second boundary review, M-7): the whole link-local range (AWS, GCP,
// OpenStack and others at 169.254.169.254, and every other link-local
// service), Alibaba Cloud's 100.100.100.200 and Azure's 168.63.129.16. They
// are refused to site accounts unless the owner names the account in
// owner_metadata - AFTER the DNS accept, so a provider's resolver at such
// an address that /etc/resolv.conf names keeps answering on 53.
var ReachMetadataV4 = []string{"169.254.0.0/16", "100.100.100.200", "168.63.129.16"}

// ReachSignInPorts are the sign-in ports the per-account cap counts: the
// mail sign-in ports (FTP's 21 left with the fourth fix round, N4: it is
// closed).
var ReachSignInPorts = []int{110, 143, 465, 587, 993, 995}

// ReachSite is one site account: its uid and its programs' recorded ports.
type ReachSite struct {
	UID   int
	Ports []int
}

// ReachInput is what the base file is rendered from.
type ReachInput struct {
	Sites         []ReachSite
	DatabasePorts []int
	// Resolvers are the name servers /etc/resolv.conf names when rendering
	// (with none named, the system's resolver library asks 127.0.0.1 and
	// ::1, so the reader gives those): a site may ask DNS only at these.
	Resolvers []string
	// DNSUDPOnly are the Resolvers that are this server's own address and
	// where the product's DNS engine listens on 53: UDP only (S-2).
	DNSUDPOnly []string
	// UnprivilegedPortStart is net.ipv4.ip_unprivileged_port_start as read
	// when rendering (UnprivilegedPortKnown); unknown: the kernel's default.
	UnprivilegedPortStart int
	UnprivilegedPortKnown bool
	// SynCookiesAlways: net.ipv4.tcp_syncookies is 2 when rendering (the
	// kernel answers EVERY connection with a cookie). The table is then
	// rendered without the socketless SYN-ACK drop, which would refuse every
	// local TCP client of every service on a port at or above the
	// unprivileged start (second boundary review, S-1).
	SynCookiesAlways bool
	// PanelPorts are the panel's configured listen ports when rendering
	// (fourth fix round, N4): closed to sites like ReachClosedPorts.
	PanelPorts []int
	// LocalPortStart is the first port of net.ipv4.ip_local_port_range when
	// rendering (LocalPortKnown); unknown: the kernel's default. A closed
	// port at or above it may be a client's ephemeral port, so it is left out
	// of the chain's stateless first part (it stays closed by the ordinary
	// rules).
	LocalPortStart int
	LocalPortKnown bool
}

// ReachDefaultLocalPortStart is the kernel's default first port of
// net.ipv4.ip_local_port_range.
const ReachDefaultLocalPortStart = 32768

// LocalStart is the first ephemeral port: the value read when rendering,
// else the kernel's default.
func (in ReachInput) LocalStart() int {
	if !in.LocalPortKnown || in.LocalPortStart < 1 || in.LocalPortStart > 65535 {
		return ReachDefaultLocalPortStart
	}
	return in.LocalPortStart
}

// ReachMinUID is the lowest uid a site account has (serviceAppLookupAccount
// refuses system accounts below it); a lower uid is never put in the table.
const ReachMinUID = 1000

func validReachPort(p int) bool { return p >= 1 && p <= 65535 }

// Normalized is the input sorted and without repeats or impossible values,
// so the same records always render the same text.
func (in ReachInput) Normalized() ReachInput {
	byUID := map[int]map[int]bool{}
	for _, s := range in.Sites {
		if s.UID < ReachMinUID {
			continue
		}
		ports := byUID[s.UID]
		if ports == nil {
			ports = map[int]bool{}
			byUID[s.UID] = ports
		}
		for _, p := range s.Ports {
			if validReachPort(p) {
				ports[p] = true
			}
		}
	}
	out := ReachInput{}
	uids := make([]int, 0, len(byUID))
	for uid := range byUID {
		uids = append(uids, uid)
	}
	sort.Ints(uids)
	for _, uid := range uids {
		ports := make([]int, 0, len(byUID[uid]))
		for p := range byUID[uid] {
			ports = append(ports, p)
		}
		sort.Ints(ports)
		out.Sites = append(out.Sites, ReachSite{UID: uid, Ports: ports})
	}
	out.DatabasePorts = sortedPorts(in.DatabasePorts)
	out.Resolvers = normalizedResolvers(in.Resolvers)
	out.DNSUDPOnly = normalizedResolvers(in.DNSUDPOnly)
	out.UnprivilegedPortStart, out.UnprivilegedPortKnown = in.UnprivilegedStart(), true
	out.SynCookiesAlways = in.SynCookiesAlways
	out.PanelPorts = sortedPorts(in.PanelPorts)
	out.LocalPortStart, out.LocalPortKnown = in.LocalStart(), true
	return out
}

// UnprivilegedStart is the first port an account that is not root may bind:
// the value read when rendering, else the kernel's default.
func (in ReachInput) UnprivilegedStart() int {
	if !in.UnprivilegedPortKnown || in.UnprivilegedPortStart < 0 || in.UnprivilegedPortStart > 65535 {
		return ReachDefaultUnprivilegedStart
	}
	return in.UnprivilegedPortStart
}

// normalizedResolvers keeps the resolver addresses a set can hold, sorted,
// without repeats (second boundary review S-2: loopback ones too, exactly
// as named; no range is added).
func normalizedResolvers(addrs []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, a := range addrs {
		ip := net.ParseIP(strings.TrimSpace(a))
		if ip == nil || ip.IsUnspecified() {
			continue
		}
		if v4 := ip.To4(); v4 != nil {
			ip = v4
		}
		s := ip.String()
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// reachDNSElements are the DNS sets' elements: UDP and TCP to every named
// resolver, except those this server's DNS engine holds, which are UDP
// only (S-2). A set may stay empty (its "add element" line is left out).
func reachDNSElements(resolvers, udpOnly []string) (v4, v6, udp4, udp6 []string) {
	only := map[string]bool{}
	for _, a := range normalizedResolvers(udpOnly) {
		only[a] = true
	}
	for _, a := range normalizedResolvers(resolvers) {
		six := strings.Contains(a, ":")
		switch {
		case only[a] && six:
			udp6 = append(udp6, a)
		case only[a]:
			udp4 = append(udp4, a)
		case six:
			v6 = append(v6, a)
		default:
			v4 = append(v4, a)
		}
	}
	return v4, v6, udp4, udp6
}

func sortedPorts(ports []int) []int {
	seen := map[int]bool{}
	out := []int{}
	for _, p := range ports {
		if validReachPort(p) && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Ints(out)
	return out
}

func joinInts(values []int) string {
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.Itoa(v)
	}
	return strings.Join(parts, ", ")
}

// ReachServerTCPPorts is the server-wide TCP list with the database ports,
// never a port of ReachClosedPorts nor a panel port (a record that names one
// as a database port does not open it).
func ReachServerTCPPorts(databasePorts []int, panelPorts ...int) []int {
	panel := map[int]bool{}
	for _, p := range panelPorts {
		panel[p] = true
	}
	out := []int{}
	for _, p := range sortedPorts(append(append([]int{}, ReachServerTCP...), databasePorts...)) {
		if !ReachClosed(p) && !panel[p] {
			out = append(out, p)
		}
	}
	return out
}

// ReachClosedStateless are the ports of the chain's first part (fourth fix
// round, N1/N2): a site's packet to one of them is refused whatever its
// state or direction. Taken from ReachClosedPorts and the panel's configured
// ports (N4), each only when it lies BELOW the local ephemeral range: a port
// in that range may be a local client's source port, and a site's program
// answering that client sends to it. Such a port stays closed by the
// ordinary rules (nothing accepts it), only not before state and direction.
// With the kernel's default range (from 32768) every port of
// ReachClosedPorts is below it.
func ReachClosedStateless(in ReachInput) []int {
	start := in.LocalStart()
	out := []int{}
	for _, p := range sortedPorts(append(append([]int{}, ReachClosedPorts...), in.PanelPorts...)) {
		if p < start {
			out = append(out, p)
		}
	}
	return out
}

// ReachFixedClosedInRange (fifth fix round, S-2) are the ports of the fixed
// closed list (ReachClosedPorts, never the panel's chosen port) at or above
// start, the first port of the local port range: they leave the stateless
// part (ReachClosedStateless), so they are closed to websites in ordinary
// states only. Empty with the kernel's default range.
func ReachFixedClosedInRange(start int) []int {
	out := []int{}
	for _, p := range sortedPorts(append([]int{}, ReachClosedPorts...)) {
		if p >= start {
			out = append(out, p)
		}
	}
	return out
}

// ReachHighestFixedClosed is the highest port of the fixed closed list: a
// local port range that starts above it keeps every one of them in the
// stateless part.
func ReachHighestFixedClosed() int {
	highest := 0
	for _, p := range ReachClosedPorts {
		if p > highest {
			highest = p
		}
	}
	return highest
}

// ReachOutputRules are the rules of the table's output chain, in order. The
// order decides (the verdict model in the tests walks exactly these lines).
// A packet without a socket (meta skuid matches nothing) passes every rule
// that names the account; only the guard's last rule judges such a packet.
//
// Fourth fix round (N1, N2): the part for "a site's packet toward this
// server" judges a packet by WHERE IT GOES, never by who conntrack thinks
// began the flow (with nf_conntrack_tcp_loose at 1, a flow whose entry was
// lost is picked up from whichever side sends next, so a healthy client's
// packets can be "reply"). In this order:
//  0. the site's own ports as destination (fifth fix round, S-4; own_ports
//     never holds a closed port but the kept 1924, S-3), then the owner's
//     exact entries (owner_allow: one account, one port; round 5b) toward
//     any port but a never-openable one (round 5c, S-A3: of the closed list
//     the owner can open only Redis, Memcached and SSH to ONE site; round
//     5d, S2: FTP left that class);
//  1. the closed list, whatever the state or direction (closed: the ports of
//     ReachClosedStateless; no healthy packet of a site goes to one of them:
//     clients use ephemeral source ports, every one below that range);
//  2. related (error messages);
//  3. the other destination accepts, whatever the state or direction;
//  4. a site's program answering local clients (reply direction, from its
//     own or its owner_listen port);
//  5. only where the packet is not validly tracked: TCP, not a bare SYN,
//     from its own or its owner_listen port (a tracked flow from its own
//     port is judged by 3 like any other: N2);
//  6. record (a reply-direction answer by its source port, anything else by
//     its destination port), then reject.
//
// Parts 4 and 5 pass only toward a destination port at or above localStart,
// the first port of the server's local port range (fifth fix round, S-1): a
// local client of a site's program always has such an ephemeral port
// (outside clients are accepted before the closed list). A flow a site
// opened FROM one of its own ports while the table was gone, toward another
// site's program or an owner's service below that start, is then cut in
// every state, even when conntrack picked it up from the other side's packet.
// A local client that binds a port below the start and talks to a site's
// program is refused.
//
// Round 5c: the owner_any accept (3) leaves out EVERY closed port, the fixed
// list and the panel's ports, wherever they lie in the port range (S-A1: a
// closed port at or above the local range's start is not in the stateless
// part 1, so a range in owner_any reached it before); the owner_allow accept
// (0) leaves out every never-openable closed port (S-A3).
//
// Round 5d: broadcast and multicast toward a closed port are refused and
// recorded whatever the owner's sets hold, except the owner's exact entry on
// an openable one (M5); the owner_listen accepts of parts 4 and 5 (and the
// port guard's owner_listen return) leave out every never-openable port, so
// such an entry gives nothing (M6).
func ReachOutputRules(in ReachInput) []string {
	in = in.Normalized()
	closed, localStart := ReachClosedStateless(in), in.LocalStart()
	toClient := ` dport >= ` + strconv.Itoa(localStart)
	allClosed := joinInts(ReachAllClosedPorts(in.PanelPorts...))
	never := joinInts(ReachNeverOpenablePorts(in.PanelPorts...))
	notClosed := ` th dport != { ` + allClosed + ` }`
	notNever := ` th dport != { ` + never + ` }`
	notNeverSource := ` th sport != { ` + never + ` }`
	// M5: a site's broadcast or multicast toward a closed port.
	bcastClosed := `fib daddr type { broadcast, multicast } meta l4proto { tcp, udp } th dport { ` + allClosed + ` } meta skuid @` + ReachSiteSet
	// Fifth fix round (M-2): a TCP refusal answers with a reset, as the
	// sign-in cap does - a refused connect still reads "refused", and an
	// established flow (one opened while the table was gone) ends at once
	// instead of hanging until the client sends or a time-out; the general
	// reject refuses the rest.
	refused := ` counter name "` + ReachRefusedCounter + `" reject`
	// S-5: the account alone, before each detail update (rules of their own).
	seenUID := ` update @` + ReachSeenUIDsSet + ` { meta skuid }`
	closedRules := []string{}
	if len(closed) > 0 {
		ports := `meta l4proto { tcp, udp } th dport { ` + joinInts(closed) + ` } meta skuid @` + ReachSiteSet
		closedRules = []string{
			ports + seenUID,
			ports + ` update @` + ReachSeenSet + ` { meta skuid . th dport }`,
			`meta l4proto tcp tcp dport { ` + joinInts(closed) + ` } meta skuid @` + ReachSiteSet + refused + ` with tcp reset`,
			ports + refused,
		}
	}
	rules := []string{
		// The port guard: EVERY SYN-ACK, with a socket or without one (a SYN
		// cookie), goes through its own chain first (review A-B1).
		`tcp flags & (syn | ack) == syn | ack jump ` + ReachGuardChain,
		// Not a site's account (root, the web server, the panel, the
		// database engines, ...): this table has nothing to say.
		`meta skuid != @` + ReachSiteSet + ` accept`,
		// DNS, exactly at the resolvers /etc/resolv.conf names (UDP only at
		// those the product's DNS engine holds: second boundary review S-2),
		// before the metadata refusal: several clouds answer DNS at such an
		// address (M-7).
		`meta l4proto { tcp, udp } th dport 53 ip daddr @` + ReachDNSv4Set + ` accept`,
		`meta l4proto { tcp, udp } th dport 53 ip6 daddr @` + ReachDNSv6Set + ` accept`,
		`meta l4proto udp udp dport 53 ip daddr @` + ReachDNSUDPv4Set + ` accept`,
		`meta l4proto udp udp dport 53 ip6 daddr @` + ReachDNSUDPv6Set + ` accept`,
		// The cloud providers' metadata addresses are not "another server"
		// for a site (review A-S5 d; M-7): refused unless the owner named the
		// account.
		`ip daddr { ` + strings.Join(ReachMetadataV4, ", ") + ` } meta skuid != @` + ReachOwnerMetadataSet + ` reject`,
		`ip6 daddr ` + ReachMetadataV6 + ` meta skuid != @` + ReachOwnerMetadataSet + ` reject`,
		// Broadcast and multicast: refused unless the port is the account's
		// own or the owner's; "th" only after the protocol is known to be
		// TCP or UDP (second boundary review, M-1: otherwise ICMP's or
		// SCTP's bytes are read as a port), and a site's other protocols
		// there are refused as before.
		`fib daddr type { broadcast, multicast } meta skuid @` + ReachSiteSet + ` meta l4proto != { tcp, udp } reject`,
		// Round 5d (M5): toward a closed port only the owner's exact entry on
		// an openable one passes (as its unicast packet does); every other
		// packet toward a closed port is recorded and refused, whatever
		// owner_allow or owner_any hold (the rule below exempts their ports).
		// No TCP reset form: the kernel never connects TCP to such an address.
		`fib daddr type { broadcast, multicast } meta l4proto { tcp, udp } th dport { ` + joinInts(ReachOwnerOpenableFor(in.PanelPorts...)) + ` } meta skuid . th dport @` + ReachOwnerAllowSet + ` accept`,
		bcastClosed + seenUID,
		bcastClosed + ` update @` + ReachSeenSet + ` { meta skuid . th dport }`,
		bcastClosed + refused,
		`fib daddr type { broadcast, multicast } meta l4proto { tcp, udp } meta skuid . th dport != @` + ReachOwnSet + ` meta skuid . th dport != @` + ReachOwnerAllowSet + ` th dport != @` + ReachOwnerAnySet + ` reject`,
		// Other servers: untouched. An IPv6 anycast address of this server
		// (the subnet-router anycast of a prefix it holds) is this server
		// too (second boundary review, M-10).
		`fib daddr type != { local, anycast } accept`,
	}
	// The site's own ports first, whatever the state or direction (fifth fix
	// round, S-4): own_ports never holds a closed port (ReachOwnPortWritten,
	// S-3) except 1924 for a site recorded on it from before, whose own code
	// must reach its own program.
	rules = append(rules, `meta l4proto { tcp, udp } meta skuid . th dport @`+ReachOwnSet+` accept`)
	// Then the owner's exact entries (round 5b), whatever the state or
	// direction: an owner_allow entry names ONE account and ONE port. Of the
	// closed list it opens only ReachOwnerOpenablePorts (Redis, Memcached,
	// SSH) to that one site; never a port of ReachNeverOpenable, the panel's
	// ports and FTP included (round 5c, S-A3; round 5d, S2). owner_any (ports or ranges for
	// every site) stays after the closed list and opens no closed port (S-A1).
	rules = append(rules, `meta l4proto { tcp, udp }`+notNever+` meta skuid . th dport @`+ReachOwnerAllowSet+` accept`)
	// 1. The closed list, whatever the state or direction (fourth fix round,
	// N1/N2): recorded (a rule of its own: a full set never keeps the
	// refusal from happening), then refused.
	rules = append(rules, closedRules...)
	return append(rules,
		// 2. A flow's past is no reason (second boundary review, S-3): only
		// error messages pass for it. A flow opened while the table was gone
		// (a flush, a reload of the server's firewall) is judged by the rules
		// below like any other, so nothing stays open after a reload.
		`ct state related accept`,
		// 3. Where the packet goes, whatever the state or direction (N1: a
		// client's packet is judged by its destination, never by who
		// conntrack thinks began; the site's own ports and owner_allow came
		// before the closed list): the sign-in cap (NEW connections only;
		// before owner_any, so an owner's range does not switch it off by
		// accident; owner_allow for one account, accepted earlier, does),
		// owner_any - never toward a closed port, wherever it lies in the
		// port range (round 5c, S-A1) -, this server's services.
		`ct state new meta l4proto tcp tcp dport { `+joinInts(ReachSignInPorts)+` } add @`+ReachMailSet+` { meta skuid ct count over `+strconv.Itoa(ReachSignInLimit)+` } counter name "`+ReachMailCounter+`" reject with tcp reset`,
		`meta l4proto { tcp, udp }`+notClosed+` th dport @`+ReachOwnerAnySet+` accept`,
		`meta l4proto tcp tcp dport @`+ReachServerTCPSet+` accept`,
		// 4. The site's program is the SERVER of the flow (its packets go in
		// the reply direction): they pass from its own port or one the owner
		// let it listen on, toward a local client's ephemeral port (S-1);
		// never from a never-openable port, whatever owner_listen holds
		// (round 5d, M6).
		`ct direction reply meta l4proto { tcp, udp } th`+toClient+` meta skuid . th sport @`+ReachOwnSet+` accept`,
		`ct direction reply meta l4proto { tcp, udp } th`+toClient+notNeverSource+` meta skuid . th sport @`+ReachOwnerListenSet+` accept`,
		// 5. Only where the packet is not validly tracked (a host whose owner
		// turned connection tracking off on loopback; an entry conntrack
		// refuses): the replies of a site's own listener (TCP, never a bare
		// SYN, so a program cannot use its own port as the source of a new
		// connection), toward a local client's ephemeral port (S-1). A
		// tracked flow from its own port is judged by 3 (N2).
		`ct state { invalid, untracked } tcp flags & (syn | ack) != syn tcp`+toClient+` meta skuid . tcp sport @`+ReachOwnSet+` accept`,
		`ct state { invalid, untracked } tcp flags & (syn | ack) != syn tcp`+toClient+notNeverSource+` meta skuid . tcp sport @`+ReachOwnerListenSet+` accept`,
		// 6. What is refused is remembered (rules of their own: a full set
		// never keeps the refusal from happening): an answer in the reply
		// direction by the port it answered on (guard_seen), anything else by
		// the port it tried (reach_seen).
		// TCP answered with a reset (M-2), the rest refused.
		`ct direction reply meta l4proto { tcp, udp } meta skuid @`+ReachSiteSet+seenUID,
		`ct direction reply meta l4proto { tcp, udp } meta skuid @`+ReachSiteSet+` update @`+ReachGuardSeenSet+` { meta skuid . th sport }`,
		`ct direction reply meta l4proto tcp meta skuid @`+ReachSiteSet+refused+` with tcp reset`,
		`ct direction reply meta skuid @`+ReachSiteSet+refused,
		`meta l4proto { tcp, udp } meta skuid @`+ReachSiteSet+seenUID,
		`meta l4proto { tcp, udp } meta skuid @`+ReachSiteSet+` update @`+ReachSeenSet+` { meta skuid . th dport }`,
		`meta l4proto tcp meta skuid @`+ReachSiteSet+refused+` with tcp reset`,
		`meta skuid @`+ReachSiteSet+refused,
	)
}

// ReachGuardRules are the rules of the port guard's chain, in order, for
// the first port an account that is not root may bind. synCookiesAlways
// leaves the socketless drop out (S-1). An owner_listen entry on a
// never-openable port (the panel's configured ports included) lets no
// handshake through (round 5d, M6).
func ReachGuardRules(unprivilegedStart int, synCookiesAlways bool, panelPorts ...int) []string {
	rules := []string{
		// A socket of an account that is not a site's: not the guard's.
		`meta skuid != @` + ReachSiteSet + ` return`,
		`meta skuid . tcp sport @` + ReachOwnSet + ` return`,
		`tcp sport != { ` + joinInts(ReachNeverOpenablePorts(panelPorts...)) + ` } meta skuid . tcp sport @` + ReachOwnerListenSet + ` return`,
		`meta skuid @` + ReachSiteSet + ` update @` + ReachSeenUIDsSet + ` { meta skuid }`,
		`meta skuid @` + ReachSiteSet + ` update @` + ReachGuardSeenSet + ` { meta skuid . tcp sport }`,
		`meta skuid @` + ReachSiteSet + ` counter name "` + ReachGuardCounter + `" drop`,
	}
	if synCookiesAlways {
		return rules
	}
	// What is left has no socket (a SYN cookie): towards this server's own
	// addresses, from a port an unprivileged account can bind, it is
	// dropped (review A-B1). A cookie carries no socket, so this hits every
	// service on such a port while it answers with cookies, not only a
	// site's: under a connection flood on that port, local TCP clients of
	// that service are refused too, for as long as the flood lasts (S-1;
	// with tcp_syncookies=2 it would be always, so the rule is left out).
	return append(rules, `tcp sport `+strconv.Itoa(unprivilegedStart)+`-65535 fib daddr type { local, anycast } counter name "`+ReachNoSocketCounter+`" drop`)
}

// ReachRuleset is the text of ReachFile without CelikPanel's header. Loading
// it is one nft transaction (nft -f is atomic, facts probe Q2e): the table,
// its sets, counters and chains are declared (an existing one is kept with
// its elements, counts and the owner's sets), CelikPanel's own sets and the
// two chains are flushed and filled again. So there is no moment without the
// table or its entries while it is loaded again, and the owner's sets
// (owner_allow, owner_listen, owner_any, owner_metadata), the sign-in cap's
// live entries and the two "seen" sets are never touched by it.
func ReachRuleset(in ReachInput) string {
	in = in.Normalized()
	t := "inet " + ReachTable
	pairSet := func(name string) string {
		return "\tset " + name + " {\n\t\ttypeof meta skuid . th dport\n\t}\n"
	}
	seenSet := func(name string) string {
		return "\tset " + name + " {\n\t\ttypeof meta skuid . th dport\n\t\tsize " + strconv.Itoa(ReachSeenSize) + "\n\t\tflags dynamic,timeout\n\t\ttimeout " + ReachSeenTimeout + "\n\t}\n"
	}
	guardWords := `A program of a site never
# completes a TCP connection on a port that is not its own.`
	if in.SynCookiesAlways {
		guardWords = `net.ipv4.tcp_syncookies was 2 when
# this was written: a site's program on a free port that is not its own can then receive what
# a program of this server sends first there; set it to 1 and CelikPanel writes this file again.`
	}
	var b strings.Builder
	b.WriteString(`# CelikPanel: what websites may reach on this server itself (docs/SITE-SANDBOX.md, "The reach table").
# A site's account (its uid) may reach at this server's own addresses only DNS (53, only at
# the resolvers /etc/resolv.conf names), the web server (80, 443), the database engines,
# the mail sign-in ports (110, 143, 465, 587, 993, 995; at most ` + strconv.Itoa(ReachSignInLimit) + ` at a time), its
# own programs' ports and what you allow in ` + ReachOwnerFile + `. ` + guardWords + ` Other servers are not affected by
# this table, except the cloud metadata address and broadcast/multicast (refused to sites).
# CelikPanel writes this file again when sites or their ports change; your own additions
# belong in ` + ReachOwnerFile + `, which CelikPanel never rewrites.
# Loaded at boot by ` + ReachUnit + ` and again after "nft flush ruleset" by ` + ReachGuardTimer + `.
# It works without CelikPanel. See it: nft list table ` + t + `
# Load it again: systemctl restart ` + ReachUnit + `
# Remove it: systemctl disable --now ` + ReachGuardTimer + `; systemctl disable ` + ReachUnit + `; nft delete table ` + t + `
#
# CelikPanel erisim tablosu: sitelerin hesaplari bu sunucuda yalniz DNS, web sunucusu,
# veritabanlari, posta girisi, kendi portlari ve sahibin izin verdigi yerlere ulasir.
table ` + t + ` {
	set ` + ReachSiteSet + ` {
		typeof meta skuid
	}
`)
	b.WriteString(pairSet(ReachOwnSet))
	b.WriteString(pairSet(ReachOwnerAllowSet))
	b.WriteString(pairSet(ReachOwnerListenSet))
	b.WriteString(`	set ` + ReachOwnerAnySet + ` {
		type inet_service
		flags interval
	}
	set ` + ReachOwnerMetadataSet + ` {
		typeof meta skuid
	}
	set ` + ReachServerTCPSet + ` {
		type inet_service
	}
	set ` + ReachDNSv4Set + ` {
		type ipv4_addr
		flags interval
	}
	set ` + ReachDNSv6Set + ` {
		type ipv6_addr
		flags interval
	}
	set ` + ReachDNSUDPv4Set + ` {
		type ipv4_addr
		flags interval
	}
	set ` + ReachDNSUDPv6Set + ` {
		type ipv6_addr
		flags interval
	}
	set ` + ReachMailSet + ` {
		typeof meta skuid
		flags dynamic
	}
`)
	b.WriteString(seenSet(ReachSeenSet))
	b.WriteString(seenSet(ReachGuardSeenSet))
	b.WriteString("\tset " + ReachSeenUIDsSet + " {\n\t\ttypeof meta skuid\n\t\tsize " + strconv.Itoa(ReachSeenUIDsSize) + "\n\t\tflags dynamic,timeout\n\t\ttimeout " + ReachSeenTimeout + "\n\t}\n")
	for _, counter := range []string{ReachGuardCounter, ReachNoSocketCounter, ReachMailCounter, ReachRefusedCounter} {
		b.WriteString("\tcounter " + counter + " {\n\t}\n")
	}
	b.WriteString(`	chain output {
		type filter hook output priority ` + strconv.Itoa(ReachChainPriority) + `; policy accept;
	}
	chain ` + ReachGuardChain + ` {
	}
}
flush chain ` + t + ` output
flush chain ` + t + ` ` + ReachGuardChain + `
flush set ` + t + ` ` + ReachSiteSet + `
flush set ` + t + ` ` + ReachOwnSet + `
flush set ` + t + ` ` + ReachServerTCPSet + `
flush set ` + t + ` ` + ReachDNSv4Set + `
flush set ` + t + ` ` + ReachDNSv6Set + `
flush set ` + t + ` ` + ReachDNSUDPv4Set + `
flush set ` + t + ` ` + ReachDNSUDPv6Set + `
`)
	b.WriteString(ReachElementLines(in))
	b.WriteString(`add element ` + t + ` ` + ReachServerTCPSet + ` { ` + joinInts(ReachServerTCPPorts(in.DatabasePorts, in.PanelPorts...)) + ` }
`)
	v4, v6, udp4, udp6 := reachDNSElements(in.Resolvers, in.DNSUDPOnly)
	for _, set := range []struct {
		name     string
		elements []string
	}{{ReachDNSv4Set, v4}, {ReachDNSv6Set, v6}, {ReachDNSUDPv4Set, udp4}, {ReachDNSUDPv6Set, udp6}} {
		// An empty set gets no line: nft refuses "{ }".
		if len(set.elements) > 0 {
			b.WriteString(`add element ` + t + ` ` + set.name + ` { ` + strings.Join(set.elements, ", ") + " }\n")
		}
	}
	b.WriteString(`table ` + t + ` {
	chain output {
`)
	for _, rule := range ReachOutputRules(in) {
		b.WriteString("\t\t" + rule + "\n")
	}
	b.WriteString("\t}\n\tchain " + ReachGuardChain + " {\n")
	for _, rule := range ReachGuardRules(in.UnprivilegedStart(), in.SynCookiesAlways, in.PanelPorts...) {
		b.WriteString("\t\t" + rule + "\n")
	}
	b.WriteString("\t}\n}\n")
	return b.String()
}

// ReachElementLines are the "add element" lines of the sites' accounts and
// their own ports ("" when there is none). Adding an element that is there
// already is no error, so the same lines add one site's entries to the
// loaded table without loading the file again.
func ReachElementLines(in ReachInput) string {
	in = in.Normalized()
	t := "inet " + ReachTable
	uids := []int{}
	own := []string{}
	for _, s := range in.Sites {
		uids = append(uids, s.UID)
		for _, p := range s.Ports {
			// Fifth fix round (S-3): never a closed port (1924 kept).
			if ReachOwnPortWritten(p, in.PanelPorts...) {
				own = append(own, strconv.Itoa(s.UID)+" . "+strconv.Itoa(p))
			}
		}
	}
	var b strings.Builder
	if len(uids) > 0 {
		b.WriteString(`add element ` + t + ` ` + ReachSiteSet + ` { ` + joinInts(uids) + " }\n")
	}
	if len(own) > 0 {
		b.WriteString(`add element ` + t + ` ` + ReachOwnSet + ` { ` + strings.Join(own, ", ") + " }\n")
	}
	return b.String()
}

// ReachUnitText is the boot unit: the base file first, then the owner's
// file as a step of its own whose failure is ignored (the "-" prefix), so a
// broken owner's file never leaves the server without the base table; the
// journal keeps nft's words. Ordered like the distribution's
// nftables.service: before the network is up; and after that service
// (ordering only, never a requirement: review L-M7), so its "flush ruleset"
// at boot never empties this table after it was loaded.
//
// Third fix round (N-M4): a oneshot has no start timeout of its own and
// flock waits for ever, so a lock held by a step that never ends kept the
// unit "activating" and the guard's restart waiting with it. Each step now
// waits for the lock at most ReachLockWait seconds and the unit's start at
// most ReachUnitStartTimeout; the guard's own unit waits longer than that
// (ReachGuardStartTimeout), so its restart always returns and it ends with
// success.
func ReachUnitText() string {
	return `# CelikPanel: loads what websites may reach on this server (docs/SITE-SANDBOX.md, "The reach table").
# It works without CelikPanel. Removing it: systemctl disable --now ` + ReachGuardTimer + `,
# systemctl disable ` + ReachUnit + ` and nft delete table inet ` + ReachTable + `
[Unit]
Description=CelikPanel: what websites may reach on this server
DefaultDependencies=no
Wants=network-pre.target
After=nftables.service
Before=network-pre.target shutdown.target
Conflicts=shutdown.target
ConditionPathExists=` + ReachFile + `

[Service]
Type=oneshot
RemainAfterExit=yes
TimeoutStartSec=` + ReachUnitStartTimeout + `
ExecStart=` + ReachFlock + ` -w ` + ReachLockWait + ` ` + ReachLockFile + ` ` + NFT + ` -f ` + ReachFile + `
ExecStart=-` + ReachFlock + ` -w ` + ReachLockWait + ` ` + ReachLockFile + ` /bin/sh -c 'if [ -e ` + ReachOwnerFile + ` ]; then exec ` + NFT + ` -f ` + ReachOwnerFile + `; fi'

[Install]
WantedBy=sysinit.target
`
}

// ReachGuardTimerSchedule is the reach guard's timer lines: the ONE place
// they are kept (the SMTP guard's own timer has the same lines today; the
// lab measurement of how soon a flushed table must come back may change
// these alone).
const ReachGuardTimerSchedule = `OnBootSec=20s
OnUnitActiveSec=30s
AccuracySec=5s
`

// ReachGuardScriptText is the reach table's own guard (fix round, decision
// D-2; reviews L-S3, L-M6): a fixed shell text run by ReachGuardUnit from
// ReachGuardTimer, without CelikPanel. When ReachUnit is enabled, its file
// is there and the table is not loaded (only nft's "No such file or
// directory" counts as not loaded, or a listing without the table's rule;
// any other nft error: nothing is done and it is said once), it restarts
// ReachUnit, which loads CelikPanel's file and the owner's under the shared
// lock. A server without nft at its path is a line of its own and nothing is
// restarted (third fix round, N-M1: bash's "No such file or directory" for
// a missing program must not read as "the table is gone"). CelikPanel's
// file missing is not an "off" (N-M5): its line says the file is written
// again at CelikPanel's next step, and nothing is restarted meanwhile. It does nothing in every "off" state (the unit disabled, masked or
// its file removed). It always exits 0: a load that fails is ReachUnit's
// failed state, which the panel's state read sees, never a failed guard.
// Its journal line is written once per change of what it found (the last
// finding is kept in ReachGuardStateFile), not at every run. A file whose
// load failed is not restarted at every run (third fix round, N-M4: its
// checksum is kept with the "failed" finding), so the unit's failure lines do
// not repeat every 30 seconds; since the fourth fix round the time is kept
// too, and the same file is tried again ReachGuardRetrySeconds after its last
// try (a passing reason - the lock busy at a firewall reload - must not leave
// the table unloaded until a person acts), a changed file at once, and a
// clock that went back at once. Fifth fix round (M-7): the state also keeps
// how many tries of that file failed, and the first ReachGuardQuickTries
// are followed by a try ReachGuardQuickRetrySeconds later (a shorter window
// for the residual the table leaves open while it is gone); a state an
// earlier script kept (no count) is tried at once. A failure of the same file
// again is no new journal line. An earlier script reads the new state as
// "not failed" or as long past and tries once. The SMTP
// guard (egress.go) is not touched by this table.
func ReachGuardScriptText() string {
	return `# CelikPanel: keeps what websites may reach on this server loaded (docs/SITE-SANDBOX.md, "The reach table").
# Run by ` + ReachGuardUnit + ` every 30 seconds; it works without CelikPanel.
# When ` + ReachUnit + ` is enabled, its file is there and the table is gone (for example after
# "nft flush ruleset"), it restarts that unit, which loads CelikPanel's file and yours again.
# While that unit is disabled or its unit file removed (the table turned off) it does nothing;
# while CelikPanel's file is missing it waits for CelikPanel to write it again.
# It always ends with success: a load that fails shows as ` + ReachUnit + ` failed,
# and the same file is tried again a minute later, after five such tries every ten minutes
# (a changed file at once).
# It writes a journal line when what it finds changes, not at every run.
set -u
nft=` + NFT + `
state=` + ReachGuardStateFile + `
note() {
	last=$(cat "$state" 2>/dev/null || true)
	[ "$last" = "$1" ] && return 0
	printf '%s\n' "$1" > "$state" 2>/dev/null || true
	[ -z "$2" ] || echo "celikpanel-reach-guard: $2"
	return 0
}
if ! systemctl is-enabled --quiet ` + ReachUnit + `; then
	case "$(systemctl is-enabled ` + ReachUnit + ` 2>/dev/null)" in
		masked*) note masked "` + ReachUnit + ` is masked on this server: the table is turned off, nothing is loaded; systemctl unmask ` + ReachUnit + ` undoes the mask" ;;
		*) note off "` + ReachUnit + ` is not enabled or its unit file is not there: the table is turned off, nothing is loaded" ;;
	esac
	exit 0
fi
if ! [ -f ` + ReachFile + ` ]; then
	note missing "` + ReachFile + ` is missing, so nothing is loaded again until CelikPanel writes it again at its next step (deleting it does not turn the table off; disabling ` + ReachUnit + ` does)"
	exit 0
fi
if ! [ -x "$nft" ]; then
	note no_nft "nft is not at $nft on this server, so the reach table can be neither read nor loaded and nothing was done; install the nftables package"
	exit 0
fi
if listed=$("$nft" list chain inet ` + ReachTable + ` output 2>&1); then
	case "$listed" in
		*'@` + ReachSiteSet + `'*)
			note loaded ""
			exit 0
			;;
	esac
else
	case "$listed" in
		*'No such file or directory'*) ;;
		*)
			note unreadable "nft could not read the reach table, so nothing was done: $(printf '%s\n' "$listed" | head -n 1)"
			exit 0
			;;
	esac
fi
sum=$(cksum < ` + ReachFile + ` 2>/dev/null || true)
now=$(date +%s 2>/dev/null || true)
case "$now" in ''|*[!0-9]*) now= ;; esac
last=$(cat "$state" 2>/dev/null || true)
tries=0
case "$last" in
	"failed $sum "*)
		# The same file failed: the time of its last try and how many tries failed are kept.
		# Tried again ` + strconv.Itoa(ReachGuardQuickRetrySeconds) + ` seconds after each of its first ` + strconv.Itoa(ReachGuardQuickTries) + ` failed tries, then
		# ` + strconv.Itoa(ReachGuardRetrySeconds) + ` seconds after the last; a clock that went back, at once; no clock, when the file
		# changes; a state an earlier script kept (no count), at once.
		kept=${last#"failed $sum "}
		case "$kept" in
			*' '*)
				at=${kept% *}
				tries=${kept##* }
				case "$at" in *[!0-9]*) at= ;; esac
				case "$tries" in ''|*[!0-9]*) tries=0 ;; esac
				wait=` + strconv.Itoa(ReachGuardRetrySeconds) + `
				[ "$tries" -gt ` + strconv.Itoa(ReachGuardQuickTries) + ` ] || wait=` + strconv.Itoa(ReachGuardQuickRetrySeconds) + `
				if [ -z "$now" ] || { [ -n "$at" ] && [ "$now" -ge "$at" ] && [ $((now - at)) -lt "$wait" ]; }; then
					exit 0
				fi
				;;
		esac
		;;
esac
if systemctl restart ` + ReachUnit + `; then
	note reloaded "the reach table was gone; ` + ReachUnit + ` loaded it again"
else
	case "$last" in
		"failed $sum "*)
			# The same file again: no new journal line.
			printf '%s\n' "failed $sum $now $((tries + 1))" > "$state" 2>/dev/null || true
			;;
		*)
			note "failed $sum $now 1" "the reach table is gone and ` + ReachUnit + ` could not load it (systemctl status ` + ReachUnit + ` says why); it is tried again in a minute, after five such tries every ten minutes, at once when ` + ReachFile + ` changes, or run: systemctl restart ` + ReachUnit + `"
			;;
	esac
fi
exit 0
`
}

// ReachGuardServiceText is the reach guard's oneshot unit. Its own lines go
// to the journal at "notice"; systemd's start and finish lines every 30
// seconds (info) do not.
func ReachGuardServiceText() string {
	return `# CelikPanel: loads what websites may reach on this server again after "nft flush ruleset" (docs/SITE-SANDBOX.md, "The reach table").
# It works without CelikPanel. Turning it off: systemctl disable --now ` + ReachGuardTimer + `
[Unit]
Description=CelikPanel: keeps what websites may reach on this server loaded
After=network-pre.target

[Service]
Type=oneshot
TimeoutStartSec=` + ReachGuardStartTimeout + `
ExecStart=/bin/sh ` + ReachGuardScript + `
SyslogLevel=notice
LogLevelMax=notice
NoNewPrivileges=yes
ProtectHome=yes
PrivateTmp=yes
`
}

// ReachGuardTimerText runs the reach guard at boot and every 30 seconds.
func ReachGuardTimerText() string {
	return `# CelikPanel: loads what websites may reach on this server again after "nft flush ruleset" (docs/SITE-SANDBOX.md, "The reach table").
[Unit]
Description=CelikPanel: keeps what websites may reach on this server loaded

[Timer]
` + ReachGuardTimerSchedule + `
[Install]
WantedBy=timers.target
`
}

// ReachOwnerTemplate is the owner's file as CelikPanel creates it once. It
// never writes it again: it is the server owner's file (D-022).
func ReachOwnerTemplate() string {
	t := "inet " + ReachTable
	return `# Your own additions to what websites may reach on this server (docs/SITE-SANDBOX.md, "The reach table").
# CelikPanel created this file once and never changes it. It is loaded after CelikPanel's
# table (` + ReachFile + `), at boot and by: nft -f ` + ReachOwnerFile + `
# If this file has a mistake, CelikPanel's table stays loaded without your additions, and
# the panel's Problems list names this file with nft's message.
#
# The flush lines make this file the whole list: after the command above, an entry you
# deleted here is gone.
flush set ` + t + ` ` + ReachOwnerAllowSet + `
flush set ` + t + ` ` + ReachOwnerListenSet + `
flush set ` + t + ` ` + ReachOwnerAnySet + `
flush set ` + t + ` ` + ReachOwnerMetadataSet + `
#
# A port here means TCP and UDP alike. Entries for one website name its account's number (uid);
# if that website is deleted and a new account later gets the same number, the entry applies
# to the new website: remove an entry when you delete its website.
#
# Example: every website on this server may reach a service of your own on port 9200:
# add element ` + t + ` ` + ReachOwnerAnySet + ` { 9200 }
#
# Example: only the website whose account has uid 1012 (getent passwd 1012 shows which) may
# reach port 9200 here (one port per entry, no ranges):
# add element ` + t + ` ` + ReachOwnerAllowSet + ` { 1012 . 9200 }
# Of the ports CelikPanel keeps closed to websites, an owner_allow entry opens only these three, to
# that one website: Redis 6379 and Memcached 11211 (every website let in can read and change what
# the others keep there: let in only websites of one customer you trust), and SSH 22 (tools that
# ban by address ignore sign-in attempts that come from this server itself). Every other port
# CelikPanel keeps closed to websites (the panel's, the mail system's, the DNS server's, the
# database tools', and FTP's: a website's code writes its own files directly) cannot be opened
# here, by owner_allow or by owner_any: a service of your own that a website must reach belongs
# on another port.
#
# An owner_any range opens every port inside it to every website, the programs of other websites
# included (they listen on ports 3001-3999 and 21000-34999), and the ports CelikPanel refuses to
# websites by default (1953 and 8053: a second DNS server answers zone copies to local callers by
# its package's default; 4190; 51820): keep ranges clear of those.
#
# Example: a program of that website may answer others on port 9300 (a port CelikPanel did not
# give it); an owner_listen entry gives nothing on a port that cannot be opened here:
# add element ` + t + ` ` + ReachOwnerListenSet + ` { 1012 . 9300 }
#
# Example: that website may reach the cloud providers' metadata addresses (169.254.0.0/16,
# 100.100.100.200, 168.63.129.16 and fd00:ec2::254; a resolver /etc/resolv.conf names there
# answers DNS without this):
# add element ` + t + ` ` + ReachOwnerMetadataSet + ` { 1012 }
#
# A website may hold at most ` + strconv.Itoa(ReachSignInLimit) + ` connections at a time to this server's mail sign-in ports
# (110, 143, 465, 587, 993, 995); an owner_any entry does not lift that. To lift it for
# one website, give its account the port in owner_allow (example: { 1012 . 993 }).
#
# Sizin eklemeleriniz (docs/SITE-SANDBOX.tr.md, "Erisim tablosu"): CelikPanel bu dosyayi bir kez
# yazdi, bir daha degistirmez. CelikPanel'in tablosundan (` + ReachFile + `) sonra,
# acilista ve su komutla yuklenir: nft -f ` + ReachOwnerFile + `
# Bu dosyada bir hata varsa CelikPanel'in tablosu eklemeleriniz olmadan yuklu kalir ve panelin
# "Su anki sorunlar" listesi bu dosyayi nft'nin iletisiyle adlandirir. flush satirlari bu dosyayi
# listenin tamami yapar: yukaridaki komuttan sonra burada sildiginiz bir kayit gider.
# Port TCP ve UDP icin gecerlidir. Tek bir sitenin kaydi hesabinin numarasini (uid) adlandirir;
# site silinip ayni uid sonra baska bir hesaba verilirse kayit yeni siteye gecer: siteyi silince
# kaydini da silin.
# Ornek (tum siteler 9200'deki kendi hizmetinize): add element ` + t + ` ` + ReachOwnerAnySet + ` { 9200 }
# Ornek (yalniz uid 1012, kayit basina tek port, aralik yok; getent passwd 1012 hangisi oldugunu
# gosterir): add element ` + t + ` ` + ReachOwnerAllowSet + ` { 1012 . 9200 }
# Sitelere kapali portlardan owner_allow kaydi o tek siteye yalniz su ucunu acar: Redis 6379 ve
# Memcached 11211 (iceri alinan her site digerlerinin orada tuttugunu okuyup degistirebilir:
# yalniz guvendiginiz tek bir musterinin sitelerini alin) ve SSH 22 (adrese gore engelleyen
# araclar bu sunucunun kendisinden gelen oturum acma denemelerini yok sayar). Oteki kapali
# portlari (panelin, posta sisteminin, DNS sunucusunun, veritabani araclarinin ve FTP'nin: bir
# sitenin kodu kendi dosyalarini dogrudan yazar) ne owner_allow ne owner_any acar: bir sitenin
# ulasmasi gereken kendi hizmetiniz baska bir portta calismalidir.
# Bir owner_any araligi icindeki her portu tum sitelere acar; baska sitelerin programlarinin
# portlari (3001-3999 ve 21000-34999) ve CelikPanel'in sitelere varsayilan olarak kapattigi
# portlar (1953 ve 8053: ikinci bir DNS sunucusu, paketinin varsayilaniyla yerel isteklere bolge
# kopyasi verir; 4190; 51820) dahil: araliklari bunlardan uzak tutun.
# Ornek (uid 1012'nin bir programi, CelikPanel'in ona vermedigi 9300'de baskalarina yanit verebilir;
# owner_listen kaydi burada acilamayan bir portta hicbir sey vermez):
# add element ` + t + ` ` + ReachOwnerListenSet + ` { 1012 . 9300 }
# Ornek (uid 1012 bulut saglayicilarinin metadata adreslerine ulasabilir: 169.254.0.0/16,
# 100.100.100.200, 168.63.129.16 ve fd00:ec2::254; /etc/resolv.conf'un orada adlandirdigi bir
# cozumleyici bu kayit olmadan DNS yanitlar): add element ` + t + ` ` + ReachOwnerMetadataSet + ` { 1012 }
# Bir site bu sunucunun posta giris portlarina (110, 143, 465, 587, 993, 995) ayni anda en cok
# ` + strconv.Itoa(ReachSignInLimit) + ` baglanti tutabilir; owner_any kaydi bunu kaldirmaz. Tek bir site icin kaldirmak icin
# hesabina o portu owner_allow'da verin (ornek: { 1012 . 993 }).
`
}

var reachPairToken = regexp.MustCompile(`\b([0-9]+)\s*\.\s*([0-9]+)(?:\s*-\s*([0-9]+))?\b`)
var reachPortToken = regexp.MustCompile(`\b([0-9]+)(?:\s*-\s*([0-9]+))?\b`)

// ReachPair is one owner entry of a site account: a port or a range.
type ReachPair struct {
	UID  int
	From int
	To   int
}

func setElementsText(output string) (string, bool) {
	start := strings.Index(output, "elements = {")
	if start < 0 {
		return "", false
	}
	rest := output[start+len("elements = {"):]
	end := strings.Index(rest, "}")
	if end < 0 {
		return "", false
	}
	return rest[:end], true
}

// ParseReachPairs reads `nft list set inet celikpanel_reach owner_allow` (or
// own_ports): uid . port elements, a range shown as "uid . from-to".
func ParseReachPairs(output string) []ReachPair {
	text, ok := setElementsText(output)
	if !ok {
		return []ReachPair{}
	}
	out := []ReachPair{}
	for _, m := range reachPairToken.FindAllStringSubmatch(text, -1) {
		uid, _ := strconv.Atoi(m[1])
		from, _ := strconv.Atoi(m[2])
		to := from
		if m[3] != "" {
			to, _ = strconv.Atoi(m[3])
		}
		out = append(out, ReachPair{UID: uid, From: from, To: to})
	}
	return out
}

// ParseReachPorts reads `nft list set inet celikpanel_reach owner_any`:
// ports or ranges, as [from, to] pairs.
func ParseReachPorts(output string) [][2]int {
	text, ok := setElementsText(output)
	if !ok {
		return [][2]int{}
	}
	out := [][2]int{}
	for _, m := range reachPortToken.FindAllStringSubmatch(text, -1) {
		from, _ := strconv.Atoi(m[1])
		to := from
		if m[2] != "" {
			to, _ = strconv.Atoi(m[2])
		}
		out = append(out, [2]int{from, to})
	}
	return out
}

// ParseReachUIDs reads `nft list set inet celikpanel_reach seen_uids`: the
// accounts' numbers (each element is "uid timeout 1d expires 2h1m"; a
// duration's digits are joined to their unit, so they never read as a
// number).
func ParseReachUIDs(output string) []int {
	out := []int{}
	for _, r := range ParseReachPorts(output) {
		out = append(out, r[0])
	}
	return out
}

// NFTFirstLine is the first line of nft's words that says what is wrong
// (nft prints the file and line first, then the error), cut to a length a
// screen can show.
func NFTFirstLine(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if len(line) > 300 {
			line = line[:300]
		}
		return line
	}
	return ""
}
