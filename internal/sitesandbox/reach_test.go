package sitesandbox

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/panellisten"
)

// reachFixture is a server with two sites: uid 1012 (a Node.js site on
// 3001) and uid 1013 (a service app with its second port, 21000 and 21001),
// MariaDB on 3306 and two PostgreSQL clusters (5432, 5433). Its
// /etc/resolv.conf names Ubuntu's stub (loopback), the server's own public
// address 192.0.2.10, ::1, another server and two cloud resolvers at
// metadata-range addresses (169.254.169.253, 168.63.129.16) and a resolver
// at one of its own IPv6 addresses, 2001:db8::53; the server is a BIND
// secondary listening on 127.0.0.1, ::1 and 192.0.2.10 (so the named
// 192.0.2.10 and ::1 are UDP only: second boundary review S-2);
// ip_unprivileged_port_start 1024; the panel is configured on 8443; the
// local ephemeral range starts at the kernel's default 32768.
func reachFixture() ReachInput {
	return ReachInput{
		PanelPorts: []int{8443}, LocalPortStart: 32768, LocalPortKnown: true,
		Sites:                 []ReachSite{{UID: 1013, Ports: []int{21001, 21000, 21000}}, {UID: 1012, Ports: []int{3001}}, {UID: 999, Ports: []int{4000}}},
		DatabasePorts:         []int{5433, 3306, 5432, 3306},
		Resolvers:             []string{"127.0.0.53", "192.0.2.10", "203.0.113.53", "::1", "fe80::1%eth0", "not an address", "169.254.169.253", "168.63.129.16", "2001:db8::53"},
		DNSUDPOnly:            []string{"192.0.2.10", "::1"},
		UnprivilegedPortStart: 1024, UnprivilegedPortKnown: true,
	}
}

// TestReachRulesetPinned pins the whole rendered file for the fixture
// (testdata/reach-fixture.nft). Without the pin a changed rule, order or
// declaration would pass unseen.
func TestReachRulesetPinned(t *testing.T) {
	got := ReachRuleset(reachFixture())
	want, err := os.ReadFile(filepath.Join("testdata", "reach-fixture.nft"))
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may hold the file with CRLF; the pin is the text.
	if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Fatalf("the rendered reach table differs from testdata/reach-fixture.nft:\n%s", got)
	}
}

// TestReachRulesetLabCorrections pins what the facts probe corrected in the
// design's sketch: every named counter declared in the table, no exception
// for the FTP passive range in the guard, and the reject forms it loaded.
func TestReachRulesetLabCorrections(t *testing.T) {
	text := ReachRuleset(reachFixture())
	for _, counter := range []string{ReachGuardCounter, ReachNoSocketCounter, ReachMailCounter, ReachRefusedCounter} {
		if !strings.Contains(text, "\tcounter "+counter+" {\n\t}\n") {
			t.Fatalf("counter %s is not declared in the table", counter)
		}
	}
	for _, m := range regexp.MustCompile(`counter name "([a-z_]+)"`).FindAllStringSubmatch(text, -1) {
		if !strings.Contains(text, "\tcounter "+m[1]+" {") {
			t.Fatalf("rule names the undeclared counter %s", m[1])
		}
	}
	if strings.Contains(text, "40000") || strings.Contains(text, "40049") {
		t.Fatal("the FTP passive range must not be excepted: vsftpd's passive listener is not the site's uid (facts probe Q6)")
	}
	for _, refused := range []string{" 53,"} {
		if strings.Contains(serverTCPLine(text), refused) {
			t.Fatalf("server_tcp holds %q", refused)
		}
	}
	// The owner's sets, the sign-in cap's and the two "seen" sets are
	// declared but never flushed nor filled by the base file.
	for _, set := range []string{ReachOwnerAllowSet, ReachOwnerListenSet, ReachOwnerAnySet, ReachOwnerMetadataSet, ReachMailSet, ReachSeenSet, ReachGuardSeenSet, ReachSeenUIDsSet} {
		if !strings.Contains(text, "\tset "+set+" {\n") {
			t.Fatalf("the base file does not declare %s", set)
		}
		if strings.Contains(text, "flush set inet "+ReachTable+" "+set+"\n") || strings.Contains(text, "add element inet "+ReachTable+" "+set) {
			t.Fatalf("the base file flushes or fills %s", set)
		}
	}
	if strings.Contains(text, "include") {
		t.Fatal("the owner's file is loaded as a second step, never included by the base file")
	}
	// The refusal is never in the same rule as the set update (a full set
	// breaks the rule it is in).
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "update @") && (strings.Contains(line, " drop") || strings.Contains(line, " reject")) {
			t.Fatalf("a refusal depends on a set update: %s", line)
		}
	}
}

// TestReachClosedPortsOneSource (second boundary review, B-1): the fixed
// refused list is ONE Go list the rules, the documents and the panel's
// lines share. The rendered rules never allow one of its ports (not even
// when a record names it as a database port: server_tcp leaves it out),
// over TCP or UDP, at loopback or the public address; §11.1 of both
// documents names every one of them.
func TestReachClosedPortsOneSource(t *testing.T) {
	in := reachFixture()
	in.DatabasePorts = append(in.DatabasePorts, ReachClosedPorts...)
	rules, sets := reachRendered(t, ReachRuleset(in))
	for _, port := range ReachClosedPorts {
		if sets.serverTCP[port] {
			t.Fatalf("server_tcp holds the closed port %d", port)
		}
		for _, proto := range []string{"tcp", "udp"} {
			for _, daddr := range []string{"127.0.0.1", "::1", "192.0.2.10"} {
				if got := reachVerdict(t, rules, sets, conn(1012, proto, daddr, port)); got != "reject" {
					t.Fatalf("%s %s:%d: %s", proto, daddr, port, got)
				}
			}
		}
	}
	for _, doc := range []string{"SITE-SANDBOX.md", "SITE-SANDBOX.tr.md"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "docs", doc))
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		start, end := strings.Index(text, "\n### 11.1 "), strings.Index(text, "\n### 11.2 ")
		if start < 0 || end < start {
			t.Fatalf("%s: §11.1 not found", doc)
		}
		section := text[start:end]
		for _, port := range ReachClosedPorts {
			if !regexp.MustCompile(`[^0-9.]` + strconv.Itoa(port) + `[^0-9]`).MatchString(section) {
				t.Errorf("%s §11.1 does not name the closed port %d", doc, port)
			}
		}
	}
}

// reachRefusedByDefault are the ports internal/panellisten names that the
// reach table refuses by default without closing them (fifth fix round,
// M-9): the server's owner may open one to a site in the owner's file. Each
// with its reason.
var reachRefusedByDefault = map[int]string{
	1953:  "a DNS server's second port (PowerDNS behind a resolver): a site asks DNS only at the resolvers /etc/resolv.conf names",
	4190:  "the mail filters' sign-in (ManageSieve): it asks for a password, and the server's owner may open it to a site that needs it",
	8053:  "a DNS server's second port: as 1953",
	51820: "the VPN's tunnel (UDP, WireGuard): reached from outside, never by a site's code here",
}

// reachClosedClass (round 5c, S-A3) classes every port of the fixed closed
// list: "owner" - the server owner's exact entry (owner_allow: one account,
// one port) opens it to that one site; "never" - nothing in the owner's file
// opens it to a site. Each with its reason. A new closed port fails
// TestReachOwnerOpenableClasses until it is classed here.
var reachClosedClass = map[int][2]string{
	// Round 5d (S2): vsftpd is passive-only and nothing accepts a site's
	// packet to its passive ports, so an entry would open the sign-in alone.
	21:    {"never", "FTP: passive-only; an entry would open the sign-in but never the data ports (40000-40049)"},
	22:    {"owner", "SSH: it asks for a sign-in of its own"},
	25:    {"never", "the mail server takes mail handed over here without a sign-in and signs it"},
	953:   {"never", "the DNS server's control channel"},
	1923:  {"never", "the panel: loopback is always on its administrator address list"},
	1924:  {"never", "the database tools' door"},
	1925:  {"never", "the database tool's door (slice S2b)"},
	2083:  {"never", "the panel (older installations): as 1923"},
	2084:  {"never", "the panel's recovery view: shares the rate-limit key with the owner's recovery tunnel"},
	6379:  {"owner", "Redis: a cache; every site let in can read and change what the others keep there"},
	8081:  {"never", "the PowerDNS API"},
	8306:  {"never", "the database tools' local server"},
	8891:  {"never", "OpenDKIM: loopback is an internal host, a site let in gets signatures for every hosted domain"},
	8953:  {"never", "the DNS resolver's control channel"},
	10024: {"never", "the content filter's hand-over inside the mail system"},
	10025: {"never", "the mail server's unauthenticated way back in after the content filter"},
	10040: {"never", "the outgoing mail limits' policy queries"},
	11211: {"owner", "Memcached: as Redis"},
	11332: {"never", "the spam filter"},
	11333: {"never", "the spam filter"},
	11334: {"never", "the spam filter's controller"},
}

// TestReachOwnerOpenableClasses (round 5c, S-A3 and M-e): every closed port is
// in exactly one class, the code's one source (ReachOwnerOpenablePorts,
// ReachNeverOpenable) agrees with the classes, the panel's configured ports
// are never openable, and the rendered chain leaves out exactly those: the
// owner_any accept every closed port (S-A1), the owner_allow accept every
// never-openable one (S-A3).
func TestReachOwnerOpenableClasses(t *testing.T) {
	closed := map[int]bool{}
	for _, p := range ReachClosedPorts {
		closed[p] = true
		class, ok := reachClosedClass[p]
		if !ok {
			t.Errorf("the closed port %d is not classed: decide whether the owner's exact entry may open it", p)
			continue
		}
		if class[1] == "" || ReachNeverOpenable(p) != (class[0] == "never") {
			t.Errorf("closed port %d: class %q, ReachNeverOpenable %v", p, class[0], ReachNeverOpenable(p))
		}
	}
	for p := range reachClosedClass {
		if !closed[p] {
			t.Errorf("port %d is classed but not on the closed list", p)
		}
	}
	for _, p := range ReachOwnerOpenablePorts {
		if !closed[p] || reachClosedClass[p][0] != "owner" {
			t.Errorf("ReachOwnerOpenablePorts holds %d, which is not a closed port of the class owner", p)
		}
	}
	if !ReachNeverOpenable(40000, 40000) || !ReachNeverOpenable(6379, 6379) || ReachNeverOpenable(9200) || ReachNeverOpenable(9200, 8443) || ReachNeverOpenable(6379, 8443) {
		t.Error("the panel's ports are never openable; a port that is not closed is not")
	}
	never := "21, 25, 953, 1923, 1924, 1925, 2083, 2084, 8081, 8306, 8443, 8891, 8953, 10024, 10025, 10040, 11332, 11333, 11334"
	all := "21, 22, 25, 953, 1923, 1924, 1925, 2083, 2084, 6379, 8081, 8306, 8443, 8891, 8953, 10024, 10025, 10040, 11211, 11332, 11333, 11334"
	if got := joinInts(ReachNeverOpenablePorts(8443)); got != never {
		t.Errorf("never openable: %s", got)
	}
	// Round 5d (S2): exactly three closed ports are openable.
	if got := joinInts(ReachOwnerOpenableFor(8443)); got != "22, 6379, 11211" || joinInts(ReachOwnerOpenableFor(6379)) != "22, 11211" {
		t.Errorf("openable: %s", got)
	}
	text := ReachRuleset(reachFixture())
	for _, rule := range []string{
		"meta l4proto { tcp, udp } th dport != { " + never + " } meta skuid . th dport @owner_allow accept",
		"meta l4proto { tcp, udp } th dport != { " + all + " } th dport @owner_any accept",
		// Round 5d (M5): broadcast and multicast toward a closed port.
		"fib daddr type { broadcast, multicast } meta l4proto { tcp, udp } th dport { 22, 6379, 11211 } meta skuid . th dport @owner_allow accept",
		"fib daddr type { broadcast, multicast } meta l4proto { tcp, udp } th dport { " + all + " } meta skuid @site_uids counter name \"reach_refused\" reject",
		// Round 5d (M6): owner_listen gives nothing on a never-openable port.
		"ct direction reply meta l4proto { tcp, udp } th dport >= 32768 th sport != { " + never + " } meta skuid . th sport @owner_listen accept",
		"ct state { invalid, untracked } tcp flags & (syn | ack) != syn tcp dport >= 32768 th sport != { " + never + " } meta skuid . tcp sport @owner_listen accept",
		"tcp sport != { " + never + " } meta skuid . tcp sport @owner_listen return",
	} {
		if !strings.Contains(text, "\t\t"+rule+"\n") {
			t.Errorf("the chain does not hold: %s", rule)
		}
	}
}

// reachReachableByRecords are the ports internal/panellisten names that a
// site reaches when the panel's records name them as a local database
// engine's port (server_tcp).
var reachReachableByRecords = map[int]string{
	3306: "MariaDB/MySQL",
	5432: "PostgreSQL",
}

// TestReachClosedListAndPanelListen (fifth fix round, M-9): every port
// internal/panellisten names is closed, reachable through server_tcp when a
// record names it, or refused by default on purpose with its reason - a port
// added to panellisten fails here until someone decides. The three lists do
// not overlap, and every port they name is still named by panellisten.
func TestReachClosedListAndPanelListen(t *testing.T) {
	named := map[int]bool{}
	for _, port := range panellisten.NamedPorts() {
		named[port] = true
		closed := ReachClosed(port)
		_, byDefault := reachRefusedByDefault[port]
		_, byRecords := reachReachableByRecords[port]
		decided := 0
		for _, yes := range []bool{closed, byDefault, byRecords} {
			if yes {
				decided++
			}
		}
		if decided != 1 {
			t.Errorf("port %d (panellisten) is closed %v, refused by default %v, reachable %v: decide exactly one", port, closed, byDefault, byRecords)
		}
		if byRecords {
			if got := ReachServerTCPPorts([]int{port}); !containsPort(got, port) {
				t.Errorf("port %d: a record naming it does not put it in server_tcp: %v", port, got)
			}
		}
	}
	for _, list := range []map[int]string{reachRefusedByDefault, reachReachableByRecords} {
		for port, reason := range list {
			if !named[port] || reason == "" {
				t.Errorf("port %d is on a list without panellisten naming it, or without a reason", port)
			}
		}
	}
	// The refused-by-default ports: no healthy rule accepts them.
	rules, sets := reachModel(t)
	for port := range reachRefusedByDefault {
		if got := reachVerdict(t, rules, sets, conn(reachSite, "tcp", "127.0.0.1", port)); got != "reject" {
			t.Errorf("port %d refused by default: %s", port, got)
		}
	}
}

func containsPort(ports []int, port int) bool {
	for _, p := range ports {
		if p == port {
			return true
		}
	}
	return false
}

// TestReachClosedStatelessFollowsLocalRange (fourth fix round, N4): the
// panel's configured port joins the closed list; a closed port is put in the
// chain's stateless first part only while it lies below the local ephemeral
// range (a local client's source port can be one in that range, and a
// site's program answering it sends there), and stays closed by the
// ordinary rules otherwise. server_tcp never holds a panel port.
func TestReachClosedStatelessFollowsLocalRange(t *testing.T) {
	in := reachFixture()
	in.PanelPorts = []int{8443, 40000}
	in.DatabasePorts = append(in.DatabasePorts, 8443, 40000)
	if got := joinInts(ReachClosedStateless(in)); got != "21, 22, 25, 953, 1923, 1924, 1925, 2083, 2084, 6379, 8081, 8306, 8443, 8891, 8953, 10024, 10025, 10040, 11211, 11332, 11333, 11334" {
		t.Fatalf("default range: %s", got)
	}
	rules, sets := reachRendered(t, ReachRuleset(in))
	if sets.serverTCP[8443] || sets.serverTCP[40000] {
		t.Fatalf("server_tcp holds a panel port: %v", sets.serverTCP)
	}
	for _, port := range []int{8443, 40000} {
		if got := reachVerdict(t, rules, sets, conn(reachSite, "tcp", "127.0.0.1", port)); got != "reject" {
			t.Fatalf("a site to the panel's port %d: %s", port, got)
		}
	}
	// An owner who widened the range down to 1024: only the closed ports
	// below it stay in the first part; a site's program answering a local
	// client whose source port is 6379 is not cut, and a site's client to
	// Redis is still refused.
	in.LocalPortStart = 1024
	if got := joinInts(ReachClosedStateless(in)); got != "21, 22, 25, 953" {
		t.Fatalf("range from 1024: %s", got)
	}
	rules, sets = reachRendered(t, ReachRuleset(in))
	answer := reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 3001, dport: 6379, daddr: "127.0.0.1", ct: "established", dir: "reply"}
	if got := reachVerdict(t, rules, sets, answer); got != "accept" {
		t.Fatalf("its program answering a client from port 6379: %s", got)
	}
	if got := reachVerdict(t, rules, sets, conn(reachSite, "tcp", "127.0.0.1", 6379)); got != "reject" {
		t.Fatalf("a site to Redis: %s", got)
	}
}

// TestReachClosedOwnPorts (fifth fix round, S-3 and S-4): a site's record
// that names a closed port (one recorded before the 20 November rule, or the
// panel's port moved onto a stopped site's port) does not put it in own_ports
// - except 1924 for a site recorded on it from before (internal/panellisten
// keeps such a site on purpose) - so neither the destination accept nor the
// port guard's return nor the answers' accept holds there. A site kept on
// 1924 reaches its own program in every view: the own-destination accept
// comes before the closed list (S-4).
func TestReachClosedOwnPorts(t *testing.T) {
	const kept, stale = 1014, 1015
	in := reachFixture()
	in.Sites = append(in.Sites, ReachSite{UID: kept, Ports: []int{1924}}, ReachSite{UID: stale, Ports: []int{6379, 8443, 3002}})
	text := ReachRuleset(in)
	if !strings.Contains(text, "add element inet celikpanel_reach own_ports { 1012 . 3001, 1013 . 21000, 1013 . 21001, 1014 . 1924, 1015 . 3002 }\n") {
		t.Errorf("own_ports holds a closed port or lacks a kept one:\n%s", text)
	}
	if got := ReachElementLines(ReachInput{Sites: []ReachSite{{UID: stale, Ports: []int{6379, 8443}}}, PanelPorts: []int{8443}}); got != "add element inet celikpanel_reach site_uids { 1015 }\n" {
		t.Errorf("a start's lines for closed ports: %q", got)
	}
	for port, want := range map[int]bool{1924: true, 3001: true, 6379: false, 8443: false, 2083: false, 22: false} {
		if got := ReachOwnPortWritten(port, 8443); got != want {
			t.Errorf("ReachOwnPortWritten(%d): %v", port, got)
		}
	}
	rules, _ := reachRendered(t, text)
	const lo = "127.0.0.1"
	for _, f := range []reachFlow{
		{name: "a site kept on 1924 reaches its own program", uid: kept, proto: "tcp", sport: 50000, dport: 1924, daddr: lo, want: reachEvery("accept")},
		{name: "a site kept on 1924 reaches its own program over UDP", uid: kept, proto: "udp", sport: 50000, dport: 1924, daddr: "::1", want: reachEvery("accept")},
		{name: "its program on 1924 answers a local client", uid: kept, proto: "tcp", sport: 1924, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "accept", "accept", "accept"}},
		{name: "another site to the kept 1924", uid: reachSite, proto: "tcp", sport: 50000, dport: 1924, daddr: lo, want: reachEvery("reject seen")},
		{name: "a site recorded on 6379 to Redis", uid: stale, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, want: reachEvery("reject seen")},
		{name: "a site recorded on 6379: its answers there", uid: stale, proto: "tcp", sport: 6379, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		{name: "a site recorded on the panel's port: its answers there", uid: stale, proto: "tcp", sport: 8443, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		{name: "a site recorded on 6379 keeps its other own port", uid: stale, proto: "tcp", sport: 50000, dport: 3002, daddr: lo, want: reachEvery("accept")},
	} {
		for view := range reachViews {
			_, sets := reachRendered(t, text)
			if got := reachFlowOutcome(t, rules, sets, f, view); got != f.want[view] {
				t.Errorf("%s (%s, %s): %s, want %s", f.name, f.proto, reachViews[view].name, got, f.want[view])
			}
		}
	}
	_, sets := reachRendered(t, text)
	synAck := reachPacket{socket: true, uid: stale, proto: "tcp", synAck: true, sport: 6379, dport: 51000, daddr: lo, ct: "established", dir: "reply"}
	if got := reachVerdict(t, rules, sets, synAck); got != "drop" || !sets.guardSeen[[2]int{stale, 6379}] {
		t.Errorf("a SYN-ACK of a site recorded on 6379: %s, guard_seen %v", got, sets.guardSeen)
	}
	synAck.uid, synAck.sport = kept, 1924
	if got := reachVerdict(t, rules, sets, synAck); got != "accept" {
		t.Errorf("a SYN-ACK of a site kept on 1924: %s", got)
	}
}

func serverTCPLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "add element inet "+ReachTable+" "+ReachServerTCPSet) {
			return line
		}
	}
	return ""
}

func TestReachRulesetEmpty(t *testing.T) {
	text := ReachRuleset(ReachInput{})
	if strings.Contains(text, "add element inet "+ReachTable+" "+ReachSiteSet) || strings.Contains(text, "add element inet "+ReachTable+" "+ReachOwnSet) {
		t.Fatalf("an empty server renders element lines nft refuses:\n%s", text)
	}
	if !strings.Contains(text, "add element inet celikpanel_reach server_tcp { 80, 110, 143, 443, 465, 587, 993, 995 }\n") {
		t.Fatalf("server list without database ports:\n%s", serverTCPLine(text))
	}
	// No resolver given: no DNS element at all (an empty set gets no line;
	// the Agent's reader gives 127.0.0.1 and ::1 when resolv.conf names none).
	if strings.Contains(text, "add element inet celikpanel_reach dns_") || strings.Contains(text, "127.0.0.0/8") {
		t.Fatalf("DNS sets without resolvers:\n%s", text)
	}
	// The unprivileged start not read: the kernel's default.
	if !strings.Contains(text, "tcp sport 1024-65535 fib daddr type { local, anycast }") {
		t.Fatalf("the default unprivileged start:\n%s", text)
	}
}

// TestReachUnprivilegedStartFollowsTheHost: an owner who lowered
// net.ipv4.ip_unprivileged_port_start moves the guard's exemption with it.
func TestReachUnprivilegedStartFollowsTheHost(t *testing.T) {
	for start, want := range map[int]string{0: "tcp sport 0-65535 ", 80: "tcp sport 80-65535 ", 1024: "tcp sport 1024-65535 "} {
		text := ReachRuleset(ReachInput{UnprivilegedPortStart: start, UnprivilegedPortKnown: true})
		if !strings.Contains(text, want) {
			t.Errorf("start %d: %s", start, text)
		}
	}
}

// TestReachSynCookiesAlways (second boundary review S-1): with
// net.ipv4.tcp_syncookies at 2 every connection is answered by a cookie, so
// the socketless drop would refuse every local TCP client of every service
// on an unprivileged port (the databases, the mail filters, the panel). The
// table is then rendered without that one rule; every other rule stands, and
// the header says what is not covered. At 1 (or unknown) it is there.
func TestReachSynCookiesAlways(t *testing.T) {
	with := reachFixture()
	without := reachFixture()
	without.SynCookiesAlways = true
	withText, withoutText := ReachRuleset(with), ReachRuleset(without)
	dropRule := `tcp sport 1024-65535 fib daddr type { local, anycast } counter name "synack_nosocket_dropped" drop`
	if !strings.Contains(withText, "\t\t"+dropRule+"\n") {
		t.Fatalf("tcp_syncookies 1: the socketless drop is missing")
	}
	if strings.Contains(withoutText, dropRule) {
		t.Fatalf("tcp_syncookies 2: the socketless drop is still rendered")
	}
	if !strings.Contains(withoutText, "net.ipv4.tcp_syncookies was 2") || strings.Contains(withoutText, "never\n# completes a TCP connection") {
		t.Fatalf("tcp_syncookies 2: the header does not say what is not covered:\n%s", withoutText[:900])
	}
	// Every rule but that one is the same, in the same order.
	rulesOf := func(text string) []string {
		out := []string{}
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "\t\t") && !strings.HasPrefix(line, "\t\ttype") && !strings.HasPrefix(line, "\t\ttypeof") && !strings.HasPrefix(line, "\t\tflags") && !strings.HasPrefix(line, "\t\tsize") && !strings.HasPrefix(line, "\t\ttimeout") {
				out = append(out, strings.TrimSpace(line))
			}
		}
		return out
	}
	a, b := rulesOf(withText), rulesOf(withoutText)
	if len(a) != len(b)+1 || a[len(a)-1] != dropRule || strings.Join(a[:len(a)-1], "\n") != strings.Join(b, "\n") {
		t.Fatalf("tcp_syncookies 2 changed more than the one rule:\n%s\n---\n%s", strings.Join(a, "\n"), strings.Join(b, "\n"))
	}
	// The verdicts: a cookie a local client gets is dropped at 1 and passes
	// at 2; a site's own socket on another account's port is dropped at both.
	cookie := reachPacket{socket: false, proto: "tcp", synAck: true, sport: 3306, dport: 51000, daddr: "127.0.0.1", ct: "established", dir: "reply"}
	squat := reachPacket{socket: true, uid: reachSite, proto: "tcp", synAck: true, sport: 21000, dport: 51000, daddr: "127.0.0.1", ct: "established", dir: "reply"}
	for _, c := range []struct {
		name   string
		in     ReachInput
		cookie string
	}{{"tcp_syncookies 1", with, "drop"}, {"tcp_syncookies 2", without, "policy"}} {
		rules, sets := reachRendered(t, ReachRuleset(c.in))
		if got := reachVerdict(t, rules, sets, cookie); got != c.cookie {
			t.Errorf("%s: a cookie from the database's port to a local client: %s, want %s", c.name, got, c.cookie)
		}
		if got := reachVerdict(t, rules, sets, squat); got != "drop" {
			t.Errorf("%s: a site's socket on another site's port: %s, want drop", c.name, got)
		}
	}
}

func TestReachElementLines(t *testing.T) {
	got := ReachElementLines(ReachInput{Sites: []ReachSite{{UID: 1013, Ports: []int{21001, 21000}}}})
	want := "add element inet celikpanel_reach site_uids { 1013 }\nadd element inet celikpanel_reach own_ports { 1013 . 21000, 1013 . 21001 }\n"
	if got != want {
		t.Fatalf("element lines:\n%s", got)
	}
	if ReachElementLines(ReachInput{Sites: []ReachSite{{UID: 12, Ports: []int{80}}}}) != "" {
		t.Fatal("a system account below 1000 must never enter the table")
	}
}

// --- The verdict model -----------------------------------------------------

// reachPacket is one packet in the output hook.
type reachPacket struct {
	socket bool // the packet has a socket (meta skuid matches); false: a SYN cookie, a kernel packet
	uid    int
	proto  string // "tcp", "udp" or "icmp"
	synAck bool   // SYN and ACK set
	syn    bool   // a bare SYN (a new connection)
	sport  int
	dport  int
	daddr  string // the destination as the site sent it
	// natDaddr is the destination after the output NAT (a DNAT of a
	// published container port, an owner's redirect); "" = unchanged.
	natDaddr string
	ct       string // conntrack state: new, established, related, invalid, untracked
	// dir is the packet's direction in its flow (ct direction): "original"
	// (the socket's account is the flow's client) or "reply" (it is the
	// server). An untracked or invalid packet has none, whatever dir says.
	dir    string
	signIn int // connections this uid holds to the sign-in ports now
}

// reachAnycast is the subnet-router anycast address of the fixture
// server's IPv6 prefix 2001:db8::/64 (fib daddr type anycast; review M-10).
const reachAnycast = "2001:db8::"

// reachLocal are this fixture server's own addresses (fib daddr type local).
var reachLocal = []string{"127.0.0.0/8", "::1/128", "192.0.2.10/32", "192.0.2.11/32", "2001:db8::10/128", "2001:db8::53/128"}

// reachAddrType is what "fib daddr type" answers for an address.
func reachAddrType(addr string) string {
	ip := net.ParseIP(addr)
	// Round 5d (M5): loopback's broadcast address is in the kernel's local
	// table as "broadcast", not "local".
	if addr == "127.255.255.255" {
		return "broadcast"
	}
	for _, cidr := range reachLocal {
		if _, n, _ := net.ParseCIDR(cidr); n.Contains(ip) {
			return "local"
		}
	}
	switch {
	case ip.Equal(net.ParseIP(reachAnycast)):
		return "anycast"
	case ip.IsMulticast():
		return "multicast"
	case addr == "255.255.255.255" || addr == "192.0.2.255":
		return "broadcast"
	}
	return "unicast"
}

type reachSets struct {
	sites, ownerMetadata         map[int]bool
	own, ownerAllow, ownerListen map[[2]int]bool
	ownerAny, serverTCP          map[int]bool
	dnsV4, dnsV6, dnsUDPv4       []string
	dnsUDPv6                     []string
	reachSeen, guardSeen         map[[2]int]bool
	// refusedWith["reset"]: the refusal answered TCP with a reset (M-2).
	refusedWith map[string]bool
	// seenUIDs: the accounts seen_uids got (S-5).
	seenUIDs map[int]bool
}

type reachRules struct {
	priority int
	output   []string
	guard    []string
}

var reachElementLine = regexp.MustCompile(`^add element inet celikpanel_reach ([a-z_0-9]+) \{ (.*) \}$`)

// reachRendered reads the chains' rules, the output chain's priority and the
// sets' elements back from the rendered text: the verdicts below are derived
// from it, not from the Go lists that made it.
func reachRendered(t *testing.T, text string) (reachRules, reachSets) {
	t.Helper()
	sets := reachSets{sites: map[int]bool{}, ownerMetadata: map[int]bool{}, own: map[[2]int]bool{}, ownerAllow: map[[2]int]bool{}, ownerListen: map[[2]int]bool{},
		ownerAny: map[int]bool{}, serverTCP: map[int]bool{}, reachSeen: map[[2]int]bool{}, guardSeen: map[[2]int]bool{}, refusedWith: map[string]bool{}, seenUIDs: map[int]bool{}}
	var rules reachRules
	m := regexp.MustCompile(`type filter hook output priority (-?[0-9]+); policy accept;`).FindStringSubmatch(text)
	if m == nil {
		t.Fatal("the output chain's declaration is not found")
	}
	rules.priority, _ = strconv.Atoi(m[1])
	// The rules are in the second "table" block (after the header, the
	// declarations and the element lines).
	blocks := strings.Split(text, "\ntable inet "+ReachTable+" {\n")
	if len(blocks) != 3 {
		t.Fatalf("expected the declarations and one block of rules, got %d blocks", len(blocks))
	}
	var current *[]string
	for _, line := range strings.Split(blocks[2], "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "chain output {":
			current = &rules.output
		case line == "chain "+ReachGuardChain+" {":
			current = &rules.guard
		case line == "}" || line == "":
		default:
			if current == nil {
				t.Fatalf("a rule outside a chain: %s", line)
			}
			*current = append(*current, line)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		m := reachElementLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		for _, el := range strings.Split(m[2], ", ") {
			if a, b, ok := strings.Cut(el, " . "); ok {
				uid, _ := strconv.Atoi(a)
				port, _ := strconv.Atoi(b)
				if m[1] == ReachOwnSet {
					sets.own[[2]int{uid, port}] = true
				}
				continue
			}
			switch m[1] {
			case ReachDNSv4Set:
				sets.dnsV4 = append(sets.dnsV4, el)
				continue
			case ReachDNSv6Set:
				sets.dnsV6 = append(sets.dnsV6, el)
				continue
			case ReachDNSUDPv4Set:
				sets.dnsUDPv4 = append(sets.dnsUDPv4, el)
				continue
			case ReachDNSUDPv6Set:
				sets.dnsUDPv6 = append(sets.dnsUDPv6, el)
				continue
			}
			n, _ := strconv.Atoi(el)
			switch m[1] {
			case ReachSiteSet:
				sets.sites[n] = true
			case ReachServerTCPSet:
				sets.serverTCP[n] = true
			}
		}
	}
	return rules, sets
}

func inAddrSet(elements []string, addr string) bool {
	ip := net.ParseIP(addr)
	for _, el := range elements {
		if !strings.Contains(el, "/") {
			if net.ParseIP(el).Equal(ip) {
				return true
			}
			continue
		}
		if _, n, err := net.ParseCIDR(el); err == nil && n.Contains(ip) {
			return true
		}
	}
	return false
}

var reachGuardStartRule = regexp.MustCompile(`^tcp sport ([0-9]+)-65535 fib daddr type \{ local, anycast \} counter name "synack_nosocket_dropped" drop$`)

// reachClosedRule is the chain's first part (fourth fix round, N1/N2): a
// site's packet whose DESTINATION port is on the closed list is recorded and
// refused whatever its state or direction. The ports are read from the rule.
// Fifth fix round (M-2): a TCP refusal there answers with a reset (its own
// rule, TCP only), the general reject refuses the rest.
var reachClosedRule = regexp.MustCompile(`^meta l4proto (\{ tcp, udp \} th|tcp tcp) dport \{ ([0-9, ]+) \} meta skuid @site_uids (update @reach_seen \{ meta skuid \. th dport \}|update @seen_uids \{ meta skuid \}|counter name "reach_refused" reject( with tcp reset)?)$`)

// reachToClientRule is parts 4 and 5 (fifth fix round, S-1): a site's
// program answering from its own or its owner_listen port, toward a
// destination port at or above the local port range's start (read from the
// rule): in the reply direction (TCP and UDP), or not validly tracked (TCP,
// not a bare SYN). Round 5d (M6): a rule may leave out source ports it names
// (the owner_listen accepts leave out every never-openable port).
var reachToClientRule = regexp.MustCompile(`^(ct direction reply meta l4proto \{ tcp, udp \} th|ct state \{ invalid, untracked \} tcp flags & \(syn \| ack\) != syn tcp) dport >= ([0-9]+)( th sport != \{ ([0-9, ]+) \})? meta skuid \. (th|tcp) sport @(own_ports|owner_listen) accept$`)

// reachGuardListenRule is the port guard's owner_listen return; round 5d (M6):
// it leaves out the source ports it names (every never-openable port).
var reachGuardListenRule = regexp.MustCompile(`^(tcp sport != \{ ([0-9, ]+) \} )?meta skuid \. tcp sport @owner_listen return$`)

// reachBcastOpenableRule and reachBcastClosedRule (round 5d, M5): broadcast
// and multicast toward a closed port - accepted only for the owner's exact
// entry on an openable one, then recorded and refused whatever the owner's
// sets hold. The ports are read from the rule.
var (
	reachBcastOpenableRule = regexp.MustCompile(`^fib daddr type \{ broadcast, multicast \} meta l4proto \{ tcp, udp \} th dport \{ ([0-9, ]+) \} meta skuid \. th dport @owner_allow accept$`)
	reachBcastClosedRule   = regexp.MustCompile(`^fib daddr type \{ broadcast, multicast \} meta l4proto \{ tcp, udp \} th dport \{ ([0-9, ]+) \} meta skuid @site_uids (update @seen_uids \{ meta skuid \}|update @reach_seen \{ meta skuid \. th dport \}|counter name "reach_refused" reject)$`)
)

// reachOwnerAnyRule and reachOwnerAllowRule (round 5c, S-A1 and S-A3): the
// owner's accepts, each leaving out the ports it names (read from the rule):
// owner_any every closed port, owner_allow every never-openable one.
var (
	reachOwnerAnyRule   = regexp.MustCompile(`^meta l4proto \{ tcp, udp \} th dport != \{ ([0-9, ]+) \} th dport @owner_any accept$`)
	reachOwnerAllowRule = regexp.MustCompile(`^meta l4proto \{ tcp, udp \} th dport != \{ ([0-9, ]+) \} meta skuid \. th dport @owner_allow accept$`)
)

// reachListHas: the rule's port list ("21, 22, 25") names port.
func reachListHas(list string, port int) bool {
	for _, field := range strings.Split(list, ", ") {
		if n, err := strconv.Atoi(field); err == nil && n == port {
			return true
		}
	}
	return false
}

// reachVerdict walks the rendered rules in order: "accept", "drop",
// "reject" or "policy" (the chain's policy accept). A rule this walker does
// not know fails the test, so a new rule must be given its meaning here. A
// match that needs the socket (meta skuid) fails without one, as in the
// kernel; "th" matches TCP and UDP only.
func reachVerdict(t *testing.T, rules reachRules, sets reachSets, p reachPacket) string {
	t.Helper()
	signIn := map[int]bool{}
	for _, port := range ReachSignInPorts {
		signIn[port] = true
	}
	// The destination as the chain sees it: before the output NAT (-100)
	// it is what the site sent; after it, what the NAT made of it.
	daddr := p.daddr
	if rules.priority >= -100 && p.natDaddr != "" {
		daddr = p.natDaddr
	}
	dtype := reachAddrType(daddr)
	isTCP, isUDP := p.proto == "tcp", p.proto == "udp"
	th := isTCP || isUDP
	sk := p.socket
	v4 := net.ParseIP(daddr).To4() != nil
	notBareSyn := isTCP && !p.syn
	// Conntrack as nft sees it (fourth fix round, review m4): a NEW packet is
	// always the flow's first, so its direction is original; an invalid or
	// untracked packet has no conntrack entry, so "ct direction" matches
	// neither "reply" nor anything else (nft's expression breaks), while
	// "ct state" still names invalid or untracked. A cell that claims
	// otherwise is a cell nft can never see.
	if p.ct == "new" && p.dir == "reply" {
		t.Fatalf("a NEW packet in the reply direction: conntrack never makes one (%+v)", p)
	}
	if (p.ct == "invalid" || p.ct == "untracked") && p.dir != "" {
		t.Fatalf("an %s packet has no direction (%+v)", p.ct, p)
	}
	tracked := p.ct == "new" || p.ct == "established" || p.ct == "related"
	notValid := p.ct == "invalid" || p.ct == "untracked"
	reply := tracked && p.dir == "reply"
	// guard walks the port guard's chain: "" when it returns.
	guard := func() string {
		for _, rule := range rules.guard {
			var match bool
			var verdict string
			switch {
			case rule == `meta skuid != @site_uids return`:
				match, verdict = sk && !sets.sites[p.uid], ""
			case rule == `meta skuid . tcp sport @own_ports return`:
				match, verdict = sk && isTCP && sets.own[[2]int{p.uid, p.sport}], ""
			case reachGuardListenRule.MatchString(rule):
				m := reachGuardListenRule.FindStringSubmatch(rule)
				match, verdict = sk && isTCP && !reachListHas(m[2], p.sport) && sets.ownerListen[[2]int{p.uid, p.sport}], ""
			case rule == `meta skuid @site_uids update @seen_uids { meta skuid }`:
				if sk && sets.sites[p.uid] {
					sets.seenUIDs[p.uid] = true
				}
				continue
			case rule == `meta skuid @site_uids update @guard_seen { meta skuid . tcp sport }`:
				if sk && sets.sites[p.uid] && isTCP {
					sets.guardSeen[[2]int{p.uid, p.sport}] = true
				}
				continue
			case rule == `meta skuid @site_uids counter name "port_guard_dropped" drop`:
				match, verdict = sk && sets.sites[p.uid], "drop"
			case reachGuardStartRule.MatchString(rule):
				start, _ := strconv.Atoi(reachGuardStartRule.FindStringSubmatch(rule)[1])
				match, verdict = isTCP && p.sport >= start && (dtype == "local" || dtype == "anycast"), "drop"
			default:
				t.Fatalf("a guard rule the verdict walker does not know: %s", rule)
			}
			if match {
				return verdict
			}
		}
		return ""
	}
	for _, rule := range rules.output {
		var match bool
		var verdict string
		if m := reachClosedRule.FindStringSubmatch(rule); m != nil {
			closed := false
			for _, field := range strings.Split(m[2], ", ") {
				if n, err := strconv.Atoi(field); err == nil && n == p.dport {
					closed = true
				}
			}
			proto := th
			if m[1] == "tcp tcp" {
				proto = isTCP
			}
			if (m[1] == "tcp tcp") != (m[4] != "") {
				t.Fatalf("a closed-list rule whose protocol and reject do not belong together: %s", rule)
			}
			hit := proto && sk && sets.sites[p.uid] && closed
			if strings.HasPrefix(m[3], "update @seen_uids") {
				if hit {
					sets.seenUIDs[p.uid] = true
				}
				continue
			}
			if strings.HasPrefix(m[3], "update") {
				if hit {
					sets.reachSeen[[2]int{p.uid, p.dport}] = true
				}
				continue
			}
			if hit {
				if m[4] != "" {
					sets.refusedWith["reset"] = true
				}
				return "reject"
			}
			continue
		}
		if m := reachOwnerAnyRule.FindStringSubmatch(rule); m != nil {
			if th && !reachListHas(m[1], p.dport) && sets.ownerAny[p.dport] {
				return "accept"
			}
			continue
		}
		if m := reachOwnerAllowRule.FindStringSubmatch(rule); m != nil {
			if sk && th && !reachListHas(m[1], p.dport) && sets.ownerAllow[[2]int{p.uid, p.dport}] {
				return "accept"
			}
			continue
		}
		if m := reachToClientRule.FindStringSubmatch(rule); m != nil {
			start, _ := strconv.Atoi(m[2])
			listen := sets.own
			if m[6] == "owner_listen" {
				listen = sets.ownerListen
			}
			if (m[5] == "tcp") != strings.HasPrefix(m[1], "ct state") {
				t.Fatalf("a part-4/5 rule with the wrong port form: %s", rule)
			}
			state := reply && th
			if strings.HasPrefix(m[1], "ct state") {
				state = notValid && notBareSyn
			}
			if state && p.dport >= start && !reachListHas(m[4], p.sport) && sk && listen[[2]int{p.uid, p.sport}] {
				return "accept"
			}
			continue
		}
		if m := reachBcastOpenableRule.FindStringSubmatch(rule); m != nil {
			if (dtype == "broadcast" || dtype == "multicast") && th && reachListHas(m[1], p.dport) && sk && sets.ownerAllow[[2]int{p.uid, p.dport}] {
				return "accept"
			}
			continue
		}
		if m := reachBcastClosedRule.FindStringSubmatch(rule); m != nil {
			hit := (dtype == "broadcast" || dtype == "multicast") && th && reachListHas(m[1], p.dport) && sk && sets.sites[p.uid]
			switch {
			case !hit:
			case strings.HasPrefix(m[2], "update @seen_uids"):
				sets.seenUIDs[p.uid] = true
			case strings.HasPrefix(m[2], "update"):
				sets.reachSeen[[2]int{p.uid, p.dport}] = true
			default:
				return "reject"
			}
			continue
		}
		switch rule {
		case `tcp flags & (syn | ack) == syn | ack jump synack_guard`:
			if isTCP && p.synAck {
				if v := guard(); v != "" {
					return v
				}
			}
			continue
		case `meta skuid != @site_uids accept`:
			match, verdict = sk && !sets.sites[p.uid], "accept"
		case `ip daddr { 169.254.0.0/16, 100.100.100.200, 168.63.129.16 } meta skuid != @owner_metadata reject`:
			match, verdict = v4 && inAddrSet([]string{"169.254.0.0/16", "100.100.100.200", "168.63.129.16"}, daddr) && sk && !sets.ownerMetadata[p.uid], "reject"
		case `ip6 daddr fd00:ec2::254 meta skuid != @owner_metadata reject`:
			match, verdict = net.ParseIP(daddr).Equal(net.ParseIP("fd00:ec2::254")) && sk && !sets.ownerMetadata[p.uid], "reject"
		case `fib daddr type { broadcast, multicast } meta skuid @site_uids meta l4proto != { tcp, udp } reject`:
			match, verdict = (dtype == "broadcast" || dtype == "multicast") && sk && sets.sites[p.uid] && !th, "reject"
		case `fib daddr type { broadcast, multicast } meta l4proto { tcp, udp } meta skuid . th dport != @own_ports meta skuid . th dport != @owner_allow th dport != @owner_any reject`:
			match, verdict = (dtype == "broadcast" || dtype == "multicast") && sk && th && !sets.own[[2]int{p.uid, p.dport}] && !sets.ownerAllow[[2]int{p.uid, p.dport}] && !sets.ownerAny[p.dport], "reject"
		case `fib daddr type != { local, anycast } accept`:
			match, verdict = dtype != "local" && dtype != "anycast", "accept"
		case `ct state related accept`:
			match, verdict = p.ct == "related", "accept"
		case `ct direction reply meta l4proto { tcp, udp } meta skuid @site_uids update @seen_uids { meta skuid }`:
			if reply && th && sk && sets.sites[p.uid] {
				sets.seenUIDs[p.uid] = true
			}
			continue
		case `meta l4proto { tcp, udp } meta skuid @site_uids update @seen_uids { meta skuid }`:
			if th && sk && sets.sites[p.uid] {
				sets.seenUIDs[p.uid] = true
			}
			continue
		case `ct direction reply meta l4proto { tcp, udp } meta skuid @site_uids update @guard_seen { meta skuid . th sport }`:
			if reply && th && sk && sets.sites[p.uid] {
				sets.guardSeen[[2]int{p.uid, p.sport}] = true
			}
			continue
		case `ct direction reply meta l4proto tcp meta skuid @site_uids counter name "reach_refused" reject with tcp reset`:
			match, verdict = reply && isTCP && sk && sets.sites[p.uid], "reset"
		case `ct direction reply meta skuid @site_uids counter name "reach_refused" reject`:
			match, verdict = reply && sk && sets.sites[p.uid], "reject"
		case `meta l4proto { tcp, udp } meta skuid . th dport @own_ports accept`:
			match, verdict = sk && th && sets.own[[2]int{p.uid, p.dport}], "accept"
		case `ct state new meta l4proto tcp tcp dport { 110, 143, 465, 587, 993, 995 } add @mail_conns { meta skuid ct count over 4 } counter name "mail_guess_refused" reject with tcp reset`:
			match, verdict = p.ct == "new" && isTCP && signIn[p.dport] && sk && p.signIn >= 4, "reset"
		case `meta l4proto { tcp, udp } th dport 53 ip daddr @dns_v4 accept`:
			match, verdict = th && p.dport == 53 && v4 && inAddrSet(sets.dnsV4, daddr), "accept"
		case `meta l4proto { tcp, udp } th dport 53 ip6 daddr @dns_v6 accept`:
			match, verdict = th && p.dport == 53 && !v4 && inAddrSet(sets.dnsV6, daddr), "accept"
		case `meta l4proto udp udp dport 53 ip daddr @dns_udp_v4 accept`:
			match, verdict = isUDP && p.dport == 53 && v4 && inAddrSet(sets.dnsUDPv4, daddr), "accept"
		case `meta l4proto udp udp dport 53 ip6 daddr @dns_udp_v6 accept`:
			match, verdict = isUDP && p.dport == 53 && !v4 && inAddrSet(sets.dnsUDPv6, daddr), "accept"
		case `meta l4proto tcp tcp dport @server_tcp accept`:
			match, verdict = isTCP && sets.serverTCP[p.dport], "accept"
		case `meta l4proto { tcp, udp } meta skuid @site_uids update @reach_seen { meta skuid . th dport }`:
			if sk && sets.sites[p.uid] && th {
				sets.reachSeen[[2]int{p.uid, p.dport}] = true
			}
			continue
		case `meta l4proto tcp meta skuid @site_uids counter name "reach_refused" reject with tcp reset`:
			match, verdict = isTCP && sk && sets.sites[p.uid], "reset"
		case `meta skuid @site_uids counter name "reach_refused" reject`:
			match, verdict = sk && sets.sites[p.uid], "reject"
		default:
			t.Fatalf("a rule the verdict walker does not know: %s", rule)
		}
		if match {
			// A TCP reset is a refusal like any other; what it answers with
			// is kept apart (fifth fix round, M-2: reachResetCells).
			if verdict == "reset" {
				sets.refusedWith["reset"] = true
				return "reject"
			}
			return verdict
		}
	}
	return "policy"
}

const (
	reachSite    = 1012 // a Node.js site on 3001
	reachOther   = 1013 // a service app on 21000 and 21001
	reachNotSite = 33   // www-data
)

func reachModel(t *testing.T) (reachRules, reachSets) {
	return reachModelOf(t, reachFixture())
}

// reachModelOf renders in and loads reachModel's owner's file into its sets.
func reachModelOf(t *testing.T, in ReachInput) (reachRules, reachSets) {
	rules, sets := reachRendered(t, ReachRuleset(in))
	// The owner's file, as loaded.
	sets.ownerAllow[[2]int{reachSite, 9200}] = true
	sets.ownerAllow[[2]int{reachSite, 993}] = true
	sets.ownerListen[[2]int{reachSite, 9400}] = true
	sets.ownerAny[9300] = true
	sets.ownerAny[110] = true
	sets.ownerMetadata[reachOther] = true
	// Round 5b, as round 5c keeps it: the owner's exact entry for ONE account
	// opens the caches CelikPanel keeps closed to websites (Redis, Memcached)
	// to that site.
	sets.ownerAllow[[2]int{reachOther, 6379}] = true
	sets.ownerAllow[[2]int{reachOther, 11211}] = true
	return rules, sets
}

// reachModelOwnerAny is reachModel with an owner_any range that holds a
// closed port (6000-6999 holds Redis's 6379) and a closed port named alone
// (Memcached's 11211): round 5b, a range or a port in owner_any never opens
// a closed port. Its own model, because owner_any needs no socket: in
// reachModel it would change the kernel packet's cell.
func reachModelOwnerAny(t *testing.T) (reachRules, reachSets) {
	rules, sets := reachModel(t)
	for port := 6000; port <= 6999; port++ {
		sets.ownerAny[port] = true
	}
	sets.ownerAny[11211] = true
	return rules, sets
}

// reachOwnerAnyFlowCells are judged with reachModelOwnerAny: every site
// without an exact entry is refused and recorded in every view; the site
// with the entry still passes.
func reachOwnerAnyFlowCells() []reachFlow {
	const lo, lo6, pub = "127.0.0.1", "::1", "192.0.2.10"
	return []reachFlow{
		{name: "owner_any's range 6000-6999 does not open Redis to a site without the entry", uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: pub, want: reachEvery("reject seen")},
		{name: "owner_any's 11211 does not open Memcached to a site without the entry", uid: reachSite, proto: "tcp", sport: 50000, dport: 11211, daddr: lo6, want: reachEvery("reject seen")},
		{name: "owner_any's 11211 does not open Memcached over UDP", uid: reachSite, proto: "udp", sport: 50000, dport: 11211, daddr: lo, want: reachEvery("reject seen")},
		{name: "owner_any's range does not open Redis from a site's own port", uid: reachSite, proto: "tcp", sport: 3001, dport: 6379, daddr: lo, want: reachEvery("reject seen")},
		{name: "the site with the exact entry still reaches Redis", uid: reachOther, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, want: reachEvery("accept")},
		{name: "a port of owner_any's range that is not closed opens to every site", uid: reachSite, proto: "tcp", sport: 50000, dport: 6400, daddr: lo, want: reachEvery("accept")},
		// Round 5d (M5): broadcast and multicast toward a closed port are
		// refused and recorded whatever owner_any holds.
		{name: "owner_any's range does not open Redis toward loopback's broadcast address", uid: reachSite, proto: "udp", sport: 50000, dport: 6379, daddr: "127.255.255.255", want: reachEvery("reject seen")},
		{name: "owner_any's range does not open Redis toward a multicast group", uid: reachSite, proto: "udp", sport: 50000, dport: 6379, daddr: "239.1.1.1", want: reachEvery("reject seen")},
		{name: "owner_any's 11211 does not open Memcached toward an IPv6 multicast group", uid: reachSite, proto: "udp", sport: 50000, dport: 11211, daddr: "ff02::1", want: reachEvery("reject seen")},
		{name: "a port of owner_any's range that is not closed: multicast passes as before", uid: reachSite, proto: "udp", sport: 50000, dport: 6400, daddr: "239.1.1.1", want: reachEvery("accept")},
	}
}

// reachLowAnswer is what the table makes of a site's packet toward a port
// that is refused without being in the chain's stateless part (a closed port
// at or above the local port range's start, a port nobody allowed): refused
// and recorded by the port it tried, except where conntrack saw the other side
// begin - then recorded by its source port (guard_seen).
var reachLowAnswer = [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}

// reachModelLowRange (round 5c, S-A1): the owner lowered the local port range
// to start at 1024, so no closed port from 1024 up is in the chain's stateless
// part; owner_any holds the range 6000-6999 (Redis's 6379 inside), the tools'
// local server 8306 and the mail server's way back in 10025.
func reachModelLowRange(t *testing.T) (reachRules, reachSets) {
	in := reachFixture()
	in.LocalPortStart = 1024
	rules, sets := reachModelOf(t, in)
	for port := 6000; port <= 6999; port++ {
		sets.ownerAny[port] = true
	}
	sets.ownerAny[8306], sets.ownerAny[10025] = true, true
	// Round 5c (S-A3): an exact entry for a never-openable port opens nothing
	// in this range either.
	sets.ownerAllow[[2]int{reachOther, 8891}] = true
	return rules, sets
}

func reachLowRangeFlowCells() []reachFlow {
	const lo, pub = "127.0.0.1", "192.0.2.10"
	return []reachFlow{
		{name: "lowered range: owner_any's 6000-6999 does not open Redis to a site without the entry", uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: pub, want: reachLowAnswer},
		{name: "lowered range: owner_any's 6000-6999 does not open Redis over UDP", uid: reachSite, proto: "udp", sport: 50000, dport: 6379, daddr: lo, want: reachLowAnswer},
		{name: "lowered range: owner_any's 8306 does not open the tools' local server", uid: reachSite, proto: "tcp", sport: 50000, dport: 8306, daddr: lo, want: reachLowAnswer},
		{name: "lowered range: owner_any's 10025 does not open the mail server's way back in", uid: reachSite, proto: "tcp", sport: 50000, dport: 10025, daddr: lo, want: reachLowAnswer},
		{name: "lowered range: an exact entry for OpenDKIM opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 8891, daddr: lo, want: reachLowAnswer},
		{name: "lowered range: the site with the exact entry still reaches Redis", uid: reachOther, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, want: reachEvery("accept")},
		{name: "lowered range: a port of owner_any's range that is not closed opens to every site", uid: reachSite, proto: "tcp", sport: 50000, dport: 6400, daddr: lo, want: reachEvery("accept")},
		// Round 5d (M5): broadcast toward a closed port inside owner_any's
		// range, and toward a never-openable port with an exact entry.
		{name: "lowered range: owner_any's 6000-6999 does not open Redis toward loopback's broadcast address", uid: reachSite, proto: "udp", sport: 50000, dport: 6379, daddr: "127.255.255.255", want: reachEvery("reject seen")},
		{name: "lowered range: an exact entry for OpenDKIM opens nothing toward a multicast group", uid: reachOther, proto: "udp", sport: 50000, dport: 8891, daddr: "239.1.1.1", want: reachEvery("reject seen")},
		// Its program answering a local client whose ephemeral port is 6379
		// (inside the lowered range and owner_any's range) is judged like any
		// answer of its program: the same outcome as the matrix's "server on
		// its own port answers a local client".
		{name: "lowered range: its program answers a local client on port 6379", uid: reachSite, proto: "tcp", sport: 3001, dport: 6379, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "accept", "accept", "accept"}},
	}
}

// reachModelPanelInRange (round 5c, S-A1, S-A3): the panel is configured on
// 40000 (inside the kernel's default local port range, so out of the chain's
// stateless part) and owner_any holds 30000-50000; the other site has an
// exact entry for 40000.
func reachModelPanelInRange(t *testing.T) (reachRules, reachSets) {
	in := reachFixture()
	in.PanelPorts = []int{8443, 40000}
	rules, sets := reachModelOf(t, in)
	for port := 30000; port <= 50000; port++ {
		sets.ownerAny[port] = true
	}
	sets.ownerAllow[[2]int{reachOther, 40000}] = true
	return rules, sets
}

func reachPanelInRangeFlowCells() []reachFlow {
	const lo, pub = "127.0.0.1", "192.0.2.10"
	return []reachFlow{
		{name: "the panel's port 40000 inside owner_any's 30000-50000 stays closed", uid: reachSite, proto: "tcp", sport: 50000, dport: 40000, daddr: lo, want: reachLowAnswer},
		{name: "the panel's port 40000 at the public address stays closed", uid: reachSite, proto: "tcp", sport: 50000, dport: 40000, daddr: pub, want: reachLowAnswer},
		{name: "an exact entry for the panel's port 40000 opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 40000, daddr: lo, want: reachLowAnswer},
		{name: "a port of that range that is not closed opens to every site", uid: reachSite, proto: "tcp", sport: 50000, dport: 39000, daddr: lo, want: reachEvery("accept")},
	}
}

// TestReachOwnerAnyNeverOpensClosed (round 5b; round 5c, S-A1: in every place
// of the port range, with the local port range lowered and the panel's port
// inside it).
func TestReachOwnerAnyNeverOpensClosed(t *testing.T) {
	for _, c := range []struct {
		model func(*testing.T) (reachRules, reachSets)
		cells []reachFlow
	}{{reachModelOwnerAny, reachOwnerAnyFlowCells()}, {reachModelLowRange, reachLowRangeFlowCells()}, {reachModelPanelInRange, reachPanelInRangeFlowCells()}} {
		rules, sets := c.model(t)
		for _, f := range c.cells {
			for view := range reachViews {
				if got := reachFlowOutcome(t, rules, sets, f, view); got != f.want[view] {
					t.Errorf("%s (%s, %s): %s, want %s", f.name, f.proto, reachViews[view].name, got, f.want[view])
				}
			}
		}
	}
}

// reachModelExact (round 5c, S-A3) is reachModel with the other site's exact
// entries for the never-openable ports OpenDKIM 8891, 25, the tools' local
// server 8306, the panel 1923, the panel's configured port 8443, the mail
// server's way back in 10025 and FTP 21 (never openable since round 5d, S2),
// and for SSH 22 (openable, like Redis and Memcached in reachModel). Its own
// model: in reachModel the entry for 21 would change the sign-in cap's FTP
// cell. Round 5d (M6): the other site also holds owner_listen entries for
// OpenDKIM 8891, the panel 1923 and the panel's configured port 8443.
func reachModelExact(t *testing.T) (reachRules, reachSets) {
	rules, sets := reachModel(t)
	for _, port := range []int{8891, 25, 8306, 1923, 8443, 10025, 21, 22} {
		sets.ownerAllow[[2]int{reachOther, port}] = true
	}
	for _, port := range []int{8891, 1923, 8443} {
		sets.ownerListen[[2]int{reachOther, port}] = true
	}
	return rules, sets
}

// reachSquatter is what the table makes of the answers of a site's program
// on a port that is not its own: refused in every view, recorded by the
// port it answered on where conntrack saw the other side begin.
var reachSquatter = [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}

// reachOwnerAllowFlowCells are judged with reachModelExact: the owner's exact
// entry opens exactly the three ports of ReachOwnerOpenablePorts and any port
// that is not closed, and nothing else on the closed list.
func reachOwnerAllowFlowCells() []reachFlow {
	const lo, lo6, pub = "127.0.0.1", "::1", "192.0.2.10"
	return []reachFlow{
		// Round 5d (M5): toward a broadcast or multicast address an exact
		// entry for a never-openable port opens nothing either; one for an
		// openable port is judged as the unicast cell.
		{name: "an exact entry for OpenDKIM 8891 opens nothing toward loopback's broadcast address", uid: reachOther, proto: "udp", sport: 50000, dport: 8891, daddr: "127.255.255.255", want: reachEvery("reject seen")},
		{name: "an exact entry for OpenDKIM 8891 opens nothing toward a multicast group", uid: reachOther, proto: "udp", sport: 50000, dport: 8891, daddr: "239.1.1.1", want: reachEvery("reject seen")},
		{name: "an exact entry for Redis 6379 toward loopback's broadcast address: as the unicast cell", uid: reachOther, proto: "udp", sport: 50000, dport: 6379, daddr: "127.255.255.255", want: reachEvery("accept")},
		{name: "an exact entry for Redis 6379 toward a multicast group: as the unicast cell", uid: reachOther, proto: "udp", sport: 50000, dport: 6379, daddr: "239.1.1.1", want: reachEvery("accept")},
		{name: "without an entry, Redis toward loopback's broadcast address is refused", uid: reachSite, proto: "udp", sport: 50000, dport: 6379, daddr: "127.255.255.255", want: reachEvery("reject seen")},
		// Round 5d (M6): an owner_listen entry for a never-openable port gives
		// nothing: the program's answers there are refused as a squatter's.
		{name: "an owner_listen entry for OpenDKIM 8891 gives nothing: its answers to a local client", uid: reachOther, proto: "tcp", sport: 8891, dport: 51000, daddr: lo, server: true, want: reachSquatter},
		{name: "an owner_listen entry for OpenDKIM 8891 gives nothing over UDP", uid: reachOther, proto: "udp", sport: 8891, dport: 51000, daddr: lo, server: true, want: reachSquatter},
		{name: "an owner_listen entry for the panel 1923 gives nothing", uid: reachOther, proto: "tcp", sport: 1923, dport: 51000, daddr: lo6, server: true, want: reachSquatter},
		{name: "an owner_listen entry for the panel's configured port gives nothing", uid: reachOther, proto: "tcp", sport: 8443, dport: 51000, daddr: lo, server: true, want: reachSquatter},
		{name: "an owner_listen entry for a port that is not closed (9400) still answers local clients", uid: reachSite, proto: "tcp", sport: 9400, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "accept", "accept", "accept"}},
		{name: "an exact entry for OpenDKIM 8891 opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 8891, daddr: lo, want: reachEvery("reject seen")},
		{name: "an exact entry for OpenDKIM 8891 opens nothing over UDP", uid: reachOther, proto: "udp", sport: 50000, dport: 8891, daddr: lo, want: reachEvery("reject seen")},
		{name: "an exact entry for 25 opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 25, daddr: pub, want: reachEvery("reject seen")},
		{name: "an exact entry for the tools' local server 8306 opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 8306, daddr: lo6, want: reachEvery("reject seen")},
		{name: "an exact entry for the panel 1923 opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 1923, daddr: lo, want: reachEvery("reject seen")},
		{name: "an exact entry for the panel's configured port opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 8443, daddr: lo, want: reachEvery("reject seen")},
		{name: "an exact entry for the mail server's way back in 10025 opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 10025, daddr: lo, want: reachEvery("reject seen")},
		{name: "an exact entry for OpenDKIM opens nothing from the site's own port either", uid: reachOther, proto: "tcp", sport: 21000, dport: 8891, daddr: lo, want: reachEvery("reject seen")},
		// Round 5d (S2): FTP is passive-only and nothing accepts a site's
		// packet to its data ports: 21 left the openable class.
		{name: "an exact entry for FTP 21 opens nothing", uid: reachOther, proto: "tcp", sport: 50000, dport: 21, daddr: lo, want: reachEvery("reject seen")},
		{name: "an exact entry for FTP 21 opens nothing at the public address", uid: reachOther, proto: "tcp", sport: 50000, dport: 21, daddr: pub, want: reachEvery("reject seen")},
		{name: "an exact entry opens SSH 22", uid: reachOther, proto: "tcp", sport: 50000, dport: 22, daddr: pub, want: reachEvery("accept")},
		{name: "an exact entry opens Redis 6379", uid: reachOther, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, want: reachEvery("accept")},
		{name: "an exact entry opens Memcached 11211 over UDP", uid: reachOther, proto: "udp", sport: 50000, dport: 11211, daddr: lo, want: reachEvery("accept")},
		{name: "an exact entry for a port that is not closed (9200) opens it as before", uid: reachSite, proto: "tcp", sport: 50000, dport: 9200, daddr: lo, want: reachEvery("accept")},
		{name: "the other site without an entry for 21 is refused there", uid: reachSite, proto: "tcp", sport: 50000, dport: 21, daddr: lo, want: reachEvery("reject seen")},
	}
}

// TestReachOwnerAllowOpensOnlyThree (round 5c, S-A3; round 5d, S2, M5, M6).
func TestReachOwnerAllowOpensOnlyThree(t *testing.T) {
	rules, sets := reachModelExact(t)
	for _, f := range reachOwnerAllowFlowCells() {
		for view := range reachViews {
			if got := reachFlowOutcome(t, rules, sets, f, view); got != f.want[view] {
				t.Errorf("%s (%s, %s): %s, want %s", f.name, f.proto, reachViews[view].name, got, f.want[view])
			}
		}
	}
}

// reachOwnerListenGuardCells (round 5d, M6) are judged with reachModelExact:
// the port guard lets no handshake through from a never-openable port the
// owner's file names in owner_listen.
func reachOwnerListenGuardCells() []reachCell {
	synAck := func(uid, sport int, daddr string) reachPacket {
		return reachPacket{socket: true, uid: uid, proto: "tcp", synAck: true, sport: sport, dport: 51000, daddr: daddr, ct: "established", dir: "reply"}
	}
	return []reachCell{
		{"owner_listen on OpenDKIM's port while it restarts", synAck(reachOther, 8891, "127.0.0.1"), "drop"},
		{"owner_listen on OpenDKIM's port, a client elsewhere", synAck(reachOther, 8891, "198.51.100.7"), "drop"},
		{"owner_listen on the panel's port 1923", synAck(reachOther, 1923, "::1"), "drop"},
		{"owner_listen on the panel's configured port", synAck(reachOther, 8443, "127.0.0.1"), "drop"},
		{"owner_listen on a port that is not closed", synAck(reachSite, 9400, "127.0.0.1"), "accept"},
	}
}

// TestReachOwnerListenGivesNothingOnNever (round 5d, M6).
func TestReachOwnerListenGivesNothingOnNever(t *testing.T) {
	rules, sets := reachModelExact(t)
	for _, c := range reachOwnerListenGuardCells() {
		if got := reachVerdict(t, rules, sets, c.p); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// conn is the first packet of a new connection from a site's socket.
func conn(uid int, proto string, daddr string, dport int) reachPacket {
	return reachPacket{socket: true, uid: uid, proto: proto, syn: proto == "tcp", sport: 40000 + dport%1000, dport: dport, daddr: daddr, ct: "new", dir: "original"}
}

// reachCell is one packet and the verdict the rendered rules must give it.
type reachCell struct {
	name string
	p    reachPacket
	want string
}

// TestReachVerdicts: (uid in/out of the set × destination local/remote ×
// port class × own/other/owner-allowed × TCP/UDP) → accept or refuse, from
// the rendered rules' order.
func TestReachVerdicts(t *testing.T) {
	rules, sets := reachModel(t)
	for _, c := range reachVerdictCells() {
		if got := reachVerdict(t, rules, sets, c.p); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func reachVerdictCells() []reachCell {
	const lo, lo6, pub, pub2, far = "127.0.0.1", "::1", "192.0.2.10", "192.0.2.11", "198.51.100.7"
	return []reachCell{
		{"site to its own port", conn(reachSite, "tcp", lo, 3001), "accept"},
		{"site to its own port over UDP (th: TCP and UDP)", conn(reachSite, "udp", lo, 3001), "accept"},
		{"site to another site's port", conn(reachSite, "tcp", lo, 21000), "reject"},
		{"other site to its own second port", conn(reachOther, "tcp", pub, 21001), "accept"},
		{"site to the web server", conn(reachSite, "tcp", pub, 443), "accept"},
		{"site to port 80 over ::1", conn(reachSite, "tcp", lo6, 80), "accept"},
		// DNS exactly at the named resolvers (second boundary review S-2).
		{"site to DNS over UDP at 127.0.0.1, which resolv.conf does not name", conn(reachSite, "udp", lo, 53), "reject"},
		{"site to the BIND secondary over TCP at 127.0.0.1 (a catalogue zone transfer)", conn(reachSite, "tcp", lo, 53), "reject"},
		{"site to Ubuntu's stub 127.0.0.53", conn(reachSite, "udp", "127.0.0.53", 53), "accept"},
		{"site to Ubuntu's stub 127.0.0.53 over TCP", conn(reachSite, "tcp", "127.0.0.53", 53), "accept"},
		{"site to DNS over TCP at ::1, where the engine listens", conn(reachSite, "tcp", lo6, 53), "reject"},
		{"site to DNS over UDP at ::1, where the engine listens", conn(reachSite, "udp", lo6, 53), "accept"},
		{"site to the named own address over TCP, where the engine listens", conn(reachSite, "tcp", pub, 53), "reject"},
		{"site to the named own address over UDP", conn(reachSite, "udp", pub, 53), "accept"},
		{"site to DNS at the server's other public address (zone transfer)", conn(reachSite, "tcp", pub2, 53), "reject"},
		{"site to DNS over UDP at the other public address", conn(reachSite, "udp", pub2, 53), "reject"},
		{"site to its IPv6 public address's DNS (not a resolver)", conn(reachSite, "tcp", "2001:db8::10", 53), "reject"},
		{"site to a resolver at this server's own IPv6 address that resolv.conf names, over TCP", conn(reachSite, "tcp", "2001:db8::53", 53), "accept"},
		{"site to MariaDB", conn(reachSite, "tcp", lo, 3306), "accept"},
		{"site to the second PostgreSQL cluster", conn(reachSite, "tcp", lo, 5433), "accept"},
		// FTP and SSH to its own server are closed (fourth fix round, N4).
		{"site to FTP 21", conn(reachSite, "tcp", lo, 21), "reject"},
		{"site to SSH 22", conn(reachSite, "tcp", pub, 22), "reject"},
		{"site to the panel's configured port", conn(reachSite, "tcp", pub, 8443), "reject"},
		{"site to the panel's earlier default port", conn(reachSite, "tcp", lo, 2083), "reject"},
		{"site to submission 587", conn(reachSite, "tcp", pub, 587), "accept"},
		{"site to IMAPS 993", conn(reachSite, "tcp", lo, 993), "accept"},
		{"site to port 25 here", conn(reachSite, "tcp", lo, 25), "reject"},
		{"site to Redis", conn(reachSite, "tcp", lo, 6379), "reject"},
		{"site to Memcached", conn(reachSite, "tcp", lo6, 11211), "reject"},
		{"site to Memcached over UDP", conn(reachSite, "udp", lo, 11211), "reject"},
		{"site to the panel", conn(reachSite, "tcp", lo, 1923), "reject"},
		{"site to the tools' door", conn(reachSite, "tcp", pub, 1924), "reject"},
		{"site to the tools' local server", conn(reachSite, "tcp", lo, 8306), "reject"},
		{"site to OpenDKIM", conn(reachSite, "tcp", lo, 8891), "reject"},
		{"site to postfwd", conn(reachSite, "tcp", lo, 10040), "reject"},
		{"site to the spam filter's console", conn(reachSite, "tcp", lo, 11334), "reject"},
		{"site to rndc", conn(reachSite, "tcp", lo, 953), "reject"},
		{"site to NTP here over UDP", conn(reachSite, "udp", lo, 123), "reject"},
		{"a ping here", reachPacket{socket: true, uid: reachSite, proto: "icmp", daddr: lo, ct: "new"}, "reject"},
		// "th" only after the protocol guard (second boundary review, M-1): an
		// ICMP or SCTP packet whose bytes at the port offsets read as the
		// site's own port, an owner_any port or 53 is never accepted for it.
		{"ICMP whose bytes read as its own port", reachPacket{socket: true, uid: reachSite, proto: "icmp", sport: 3001, dport: 3001, daddr: lo, ct: "new", dir: "original"}, "reject"},
		{"SCTP to an owner_any port", reachPacket{socket: true, uid: reachOther, proto: "sctp", sport: 9300, dport: 9300, daddr: lo, ct: "new", dir: "original"}, "reject"},
		{"ICMP to a broadcast address", reachPacket{socket: true, uid: reachSite, proto: "icmp", dport: 3001, daddr: "255.255.255.255", ct: "new", dir: "original"}, "reject"},
		{"not a site: ICMP to a multicast group", reachPacket{socket: true, uid: reachNotSite, proto: "icmp", daddr: "ff02::1", ct: "new", dir: "original"}, "accept"},
		{"the kernel's own multicast report (no socket)", reachPacket{proto: "igmp", daddr: "224.0.0.22", ct: "untracked"}, "accept"},
		{"site to its owner-allowed port", conn(reachSite, "tcp", lo, 9200), "accept"},
		{"site to its owner-allowed port over UDP", conn(reachSite, "udp", lo, 9200), "accept"},
		{"other site to that owner-allowed port", conn(reachOther, "tcp", lo, 9200), "reject"},
		{"owner_listen does not let the account reach the port", conn(reachSite, "tcp", lo, 9400), "reject"},
		{"any site to an owner_any port", conn(reachOther, "tcp", lo, 9300), "accept"},
		{"any site to an owner_any port over UDP", conn(reachOther, "udp", lo, 9300), "accept"},
		{"site to Redis on another server", conn(reachSite, "tcp", far, 6379), "accept"},
		{"site to port 25 on another server (this table)", conn(reachSite, "tcp", far, 25), "accept"},
		{"site to UDP elsewhere", conn(reachSite, "udp", far, 123), "accept"},
		// This server's IPv6 anycast address is this server (review M-10).
		{"site to Redis at this server's anycast address", conn(reachSite, "tcp", reachAnycast, 6379), "reject"},
		{"site to its own port at the anycast address", conn(reachSite, "udp", reachAnycast, 3001), "accept"},
		// The cloud metadata address (review A-S5 d).
		{"site to the metadata address", conn(reachSite, "tcp", "169.254.169.254", 80), "reject"},
		{"site to the IPv6 metadata address", conn(reachSite, "tcp", "fd00:ec2::254", 80), "reject"},
		{"the owner named the other site for metadata", conn(reachOther, "tcp", "169.254.169.254", 80), "accept"},
		{"not a site: root to the metadata address", conn(0, "tcp", "169.254.169.254", 80), "accept"},
		// Other providers' metadata addresses (second boundary review, M-7).
		{"site to another link-local address", conn(reachSite, "tcp", "169.254.10.20", 80), "reject"},
		{"site to Alibaba Cloud's metadata address", conn(reachSite, "tcp", "100.100.100.200", 80), "reject"},
		{"site to Azure's wireserver", conn(reachSite, "tcp", "168.63.129.16", 80), "reject"},
		{"site to a cloud resolver at a link-local address resolv.conf names", conn(reachSite, "udp", "169.254.169.253", 53), "accept"},
		{"site to Azure's DNS at 168.63.129.16, named in resolv.conf", conn(reachSite, "tcp", "168.63.129.16", 53), "accept"},
		{"site to that address's metadata port, named for DNS only", conn(reachSite, "tcp", "168.63.129.16", 80), "reject"},
		// Broadcast and multicast.
		{"site to a broadcast address", conn(reachSite, "udp", "255.255.255.255", 9999), "reject"},
		{"site to the subnet broadcast", conn(reachSite, "udp", "192.0.2.255", 137), "reject"},
		{"site to a multicast group", conn(reachSite, "udp", "239.1.1.1", 5000), "reject"},
		{"site to IPv6 multicast", conn(reachSite, "udp", "ff02::fb", 5353), "reject"},
		{"site to multicast on its own port", conn(reachSite, "udp", "239.1.1.1", 3001), "accept"},
		{"site to multicast on an owner_any port", conn(reachOther, "udp", "239.1.1.1", 9300), "accept"},
		{"not a site to multicast", conn(reachNotSite, "udp", "239.1.1.1", 5000), "accept"},
		// Conntrack states (review A-S4).
		// A flow's past is no reason (second boundary review, S-3): an
		// established packet of the site as client is judged by its port.
		{"an established flow to the tools' local server, opened while the table was gone", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 50000, dport: 8306, daddr: lo, ct: "established", dir: "original"}, "reject"},
		{"an established flow to MariaDB", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 50000, dport: 3306, daddr: lo, ct: "established", dir: "original"}, "accept"},
		{"a related packet here", reachPacket{socket: true, uid: reachSite, proto: "icmp", daddr: lo, ct: "related"}, "accept"},
		{"an invalid packet to Redis", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, ct: "invalid"}, "reject"},
		{"an untracked packet to Redis", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, ct: "untracked"}, "reject"},
		{"untracked loopback: own listener's reply", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 3001, dport: 51000, daddr: lo, ct: "untracked"}, "accept"},
		{"untracked loopback: owner_listen listener's reply", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 9400, dport: 51000, daddr: lo, ct: "untracked"}, "accept"},
		{"untracked: a new connection FROM its own port to Redis", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 3001, dport: 6379, daddr: lo, ct: "untracked"}, "reject"},
		{"tracked: a new connection from its own port to Redis", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 3001, dport: 6379, daddr: lo, ct: "new", dir: "original"}, "reject"},
		{"untracked: UDP from its own port to Memcached", reachPacket{socket: true, uid: reachSite, proto: "udp", sport: 3001, dport: 11211, daddr: lo, ct: "untracked"}, "reject"},
		// Before the output NAT (review A-S2).
		{"site to a container port published on the public address (DNAT to a container)", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 41000, dport: 8080, daddr: pub, natDaddr: "172.17.0.2", ct: "new", dir: "original"}, "reject"},
		{"site to the owner's redirect of an outside address to Redis here", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 41000, dport: 6379, daddr: far, natDaddr: lo, ct: "new", dir: "original"}, "accept"},
		// Not a site, no socket.
		{"not a site: www-data to a site's port", conn(reachNotSite, "tcp", lo, 3001), "accept"},
		{"not a site: root to Redis", conn(0, "tcp", lo, 6379), "accept"},
		{"no socket (a kernel packet)", reachPacket{proto: "tcp", dport: 6379, daddr: lo, ct: "new"}, "policy"},
		// The sign-in cap (FTP too, review A-S5 c), before owner_any.
		{"fifth mail connection of one site", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 41000, dport: 587, daddr: lo, ct: "new", dir: "original", signIn: 4}, "reject"},
		{"fifth FTP connection of one site", reachPacket{socket: true, uid: reachOther, proto: "tcp", syn: true, sport: 41000, dport: 21, daddr: lo, ct: "new", dir: "original", signIn: 4}, "reject"},
		{"fifth POP3 connection: owner_any 110 does not lift the cap", reachPacket{socket: true, uid: reachOther, proto: "tcp", syn: true, sport: 41000, dport: 110, daddr: lo, ct: "new", dir: "original", signIn: 4}, "reject"},
		{"fifth IMAPS connection: owner_allow for the account lifts it", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 41000, dport: 993, daddr: lo, ct: "new", dir: "original", signIn: 4}, "accept"},
		{"fourth mail connection", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 41000, dport: 995, daddr: lo, ct: "new", dir: "original", signIn: 3}, "accept"},
		{"another site's first mail connection meanwhile", conn(reachOther, "tcp", lo, 587), "accept"},
	}
}

// TestReachPortGuard: a SYN-ACK of a site account's socket completes the
// handshake only from its own port or one the owner let it listen on; a
// SYN-ACK without a socket (a SYN cookie) to this server's own addresses
// from an unprivileged port is dropped too (review A-B1).
func TestReachPortGuard(t *testing.T) {
	rules, sets := reachModel(t)
	for _, c := range reachGuardCells() {
		if got := reachVerdict(t, rules, sets, c.p); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func reachGuardCells() []reachCell {
	synAck := func(uid, sport int, daddr string) reachPacket {
		return reachPacket{socket: true, uid: uid, proto: "tcp", synAck: true, sport: sport, dport: 51000, daddr: daddr, ct: "established", dir: "reply"}
	}
	cookie := func(sport int, daddr string) reachPacket {
		return reachPacket{socket: false, proto: "tcp", synAck: true, sport: sport, dport: 51000, daddr: daddr, ct: "established", dir: "reply"}
	}
	return []reachCell{
		{"own port, to the web server here", synAck(reachSite, 3001, "127.0.0.1"), "accept"},
		{"own port, to a visitor elsewhere", synAck(reachSite, 3001, "198.51.100.7"), "accept"},
		{"another site's port (squatted)", synAck(reachSite, 21000, "127.0.0.1"), "drop"},
		{"OpenDKIM's port while it restarts", synAck(reachSite, 8891, "127.0.0.1"), "drop"},
		{"the FTP passive range", synAck(reachSite, 40023, "127.0.0.1"), "drop"},
		{"another site's port, a visitor elsewhere", synAck(reachOther, 3001, "198.51.100.7"), "drop"},
		{"owner_listen port", synAck(reachSite, 9400, "127.0.0.1"), "accept"},
		{"owner_allow only reaches, it does not listen", synAck(reachSite, 9200, "127.0.0.1"), "drop"},
		{"owner_listen for another account only", synAck(reachOther, 9400, "127.0.0.1"), "drop"},
		{"an account outside the set", synAck(1500, 8891, "127.0.0.1"), "accept"},
		{"vsftpd's passive listener (nobody)", synAck(65534, 40023, "198.51.100.7"), "accept"},
		{"nginx (not a site) on 443", synAck(reachNotSite, 443, "127.0.0.1"), "accept"},
		// SYN cookies: no socket, no uid.
		{"a cookie from another site's port to a local client (listen(fd, 0))", cookie(21000, "127.0.0.1"), "drop"},
		{"a cookie from OpenDKIM's port over ::1", cookie(8891, "::1"), "drop"},
		{"a cookie beside a loopback-only service, on 127.0.0.2", cookie(10040, "127.0.0.2"), "drop"},
		{"a cookie to the server's own public address", cookie(3001, "192.0.2.10"), "drop"},
		{"a cookie to the server's anycast address (review M-10)", cookie(21000, reachAnycast), "drop"},
		{"a cookie from a port below the unprivileged start (nginx under a flood)", cookie(443, "127.0.0.1"), "policy"},
		{"a cookie to an outside client (stays: TLS and the service's login protect there)", cookie(1923, "198.51.100.7"), "accept"},
	}
}

// reachResetCells (fifth fix round, M-2): a TCP refusal of the closed list's
// part and of the last part answers with a reset - a refused connect still
// reads "refused", an established flow ends at once instead of hanging until
// a time-out - and every other refusal with the general reject. want is the
// verdict, with " reset" when the refusal was a TCP reset.
func reachResetCells() []reachCell {
	const lo = "127.0.0.1"
	return []reachCell{
		{"a new TCP connection to Redis (the closed list)", conn(reachSite, "tcp", lo, 6379), "reject reset"},
		{"an established flow to the tools' local server (the closed list)", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 50000, dport: 8306, daddr: lo, ct: "established", dir: "original"}, "reject reset"},
		{"an untracked TCP packet to Redis (the closed list)", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, ct: "untracked"}, "reject reset"},
		{"UDP to Memcached (the closed list)", conn(reachSite, "udp", lo, 11211), "reject"},
		{"a new TCP connection to a port nobody allowed (the last part)", conn(reachSite, "tcp", lo, 9999), "reject reset"},
		{"an established flow to another site's port (the last part)", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 50000, dport: 21000, daddr: lo, ct: "established", dir: "original"}, "reject reset"},
		{"a squatter's TCP answer in the reply direction (the last part)", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 9999, dport: 51000, daddr: lo, ct: "established", dir: "reply"}, "reject reset"},
		{"a squatter's UDP answer in the reply direction", reachPacket{socket: true, uid: reachSite, proto: "udp", sport: 21000, dport: 51000, daddr: lo, ct: "established", dir: "reply"}, "reject"},
		{"UDP to NTP here (the last part)", conn(reachSite, "udp", lo, 123), "reject"},
		{"a ping here", reachPacket{socket: true, uid: reachSite, proto: "icmp", daddr: lo, ct: "new"}, "reject"},
		{"the fifth mail connection (the sign-in cap)", reachPacket{socket: true, uid: reachSite, proto: "tcp", syn: true, sport: 41000, dport: 587, daddr: lo, ct: "new", dir: "original", signIn: 4}, "reject reset"},
		{"a client to MariaDB", conn(reachSite, "tcp", lo, 3306), "accept"},
	}
}

// reachHow is a cell's verdict with " reset" when the refusal was a reset.
func reachHow(t *testing.T, rules reachRules, sets reachSets, p reachPacket) string {
	t.Helper()
	sets.refusedWith = map[string]bool{}
	got := reachVerdict(t, rules, sets, p)
	if sets.refusedWith["reset"] {
		got += " reset"
	}
	return got
}

// TestReachRefusalsResetTCP (fifth fix round, M-2).
func TestReachRefusalsResetTCP(t *testing.T) {
	rules, sets := reachModel(t)
	for _, c := range reachResetCells() {
		if got := reachHow(t, rules, sets, c.p); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// TestReachSeenSets: a refused pair and a dropped handshake are remembered
// with the account (review L-B2 a); an accepted packet is not.
func TestReachSeenSets(t *testing.T) {
	rules, _ := reachModel(t)
	if msg := reachSeenSetsWrong(t, rules); msg != "" {
		t.Fatal(msg)
	}
}

// reachSeenSetsWrong walks TestReachSeenSets' packets: "" when both sets
// hold exactly what they must.
func reachSeenSetsWrong(t *testing.T, rules reachRules) string {
	_, sets := reachModel(t)
	reachVerdict(t, rules, sets, conn(reachSite, "tcp", "127.0.0.1", 6379))
	reachVerdict(t, rules, sets, conn(reachSite, "tcp", "127.0.0.1", 25))
	reachVerdict(t, rules, sets, conn(reachSite, "tcp", "127.0.0.1", 443))
	reachVerdict(t, rules, sets, reachPacket{socket: true, uid: reachOther, proto: "tcp", synAck: true, sport: 3002, dport: 51000, daddr: "127.0.0.1", ct: "established", dir: "reply"})
	// An answer in a flow accepted before the load, on a port not its own
	// (S-3): remembered as an answer on that port, never as a port it tried.
	reachVerdict(t, rules, sets, reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 9999, dport: 51000, daddr: "127.0.0.1", ct: "established", dir: "reply"})
	if !sets.reachSeen[[2]int{reachSite, 6379}] || !sets.reachSeen[[2]int{reachSite, 25}] || sets.reachSeen[[2]int{reachSite, 443}] || len(sets.reachSeen) != 2 {
		return fmt.Sprintf("reach_seen: %v", sets.reachSeen)
	}
	if !sets.guardSeen[[2]int{reachOther, 3002}] || !sets.guardSeen[[2]int{reachSite, 9999}] || len(sets.guardSeen) != 2 {
		return fmt.Sprintf("guard_seen: %v", sets.guardSeen)
	}
	return ""
}

// reachSeenUIDCells (fifth fix round, S-5): each place a refusal is
// recorded also records the account alone in seen_uids, before its detail
// update - so a site whose pairs a full detail set no longer takes is still
// known to have been refused. An accepted packet records nothing.
func reachSeenUIDCells() []reachCell {
	const lo = "127.0.0.1"
	return []reachCell{
		{"the closed list (Redis)", conn(reachSite, "tcp", lo, 6379), "seen"},
		{"the guard (a SYN-ACK from a port not its own)", reachPacket{socket: true, uid: reachOther, proto: "tcp", synAck: true, sport: 3002, dport: 51000, daddr: lo, ct: "established", dir: "reply"}, "seen"},
		{"part 6, an answer in the reply direction", reachPacket{socket: true, uid: reachSite, proto: "tcp", sport: 9999, dport: 51000, daddr: lo, ct: "established", dir: "reply"}, "seen"},
		{"part 6, anything else", conn(reachSite, "tcp", lo, 9999), "seen"},
		// Round 5d (M5).
		{"broadcast toward a closed port (Redis at loopback's broadcast address)", conn(reachSite, "udp", "127.255.255.255", 6379), "seen"},
		{"an accepted client to the web server", conn(reachSite, "tcp", lo, 443), "unseen"},
	}
}

// reachSeenUIDsWrong is the number of reachSeenUIDCells that fail, each on
// fresh sets.
func reachSeenUIDsWrong(t *testing.T, rules reachRules) int {
	n := 0
	for _, c := range reachSeenUIDCells() {
		_, sets := reachModel(t)
		reachVerdict(t, rules, sets, c.p)
		got := "unseen"
		if sets.seenUIDs[c.p.uid] {
			got = "seen"
		}
		if len(sets.seenUIDs) > 1 {
			got = "more"
		}
		if got != c.want {
			n++
		}
	}
	return n
}

// TestReachFixedClosedInRange (fifth fix round, S-2): the ports the line
// reach_local_range_low names are exactly the fixed closed ports that leave
// the stateless part at that range's start - never the panel's chosen port.
func TestReachFixedClosedInRange(t *testing.T) {
	if got := ReachFixedClosedInRange(ReachDefaultLocalPortStart); len(got) != 0 {
		t.Fatalf("the kernel's default range: %v", got)
	}
	if ReachHighestFixedClosed() != 11334 || len(ReachFixedClosedInRange(ReachHighestFixedClosed()+1)) != 0 || fmt.Sprint(ReachFixedClosedInRange(ReachHighestFixedClosed())) != "[11334]" {
		t.Fatalf("highest %d", ReachHighestFixedClosed())
	}
	for _, start := range []int{1024, 2084, 8000, 11334, 11335, 32768} {
		in := reachFixture()
		in.PanelPorts, in.LocalPortStart, in.LocalPortKnown = []int{40000}, start, true
		stateless := map[int]bool{}
		for _, p := range ReachClosedStateless(in) {
			stateless[p] = true
		}
		got := ReachFixedClosedInRange(start)
		left := []int{}
		for _, p := range ReachClosedPorts {
			if !stateless[p] {
				left = append(left, p)
			}
		}
		sort.Ints(left)
		if fmt.Sprint(got) != fmt.Sprint(left) {
			t.Fatalf("start %d: line %v, out of the stateless part %v", start, got, left)
		}
	}
}

// TestReachSeenUIDs (fifth fix round, S-5).
func TestReachSeenUIDs(t *testing.T) {
	rules, _ := reachModel(t)
	for _, c := range reachSeenUIDCells() {
		_, sets := reachModel(t)
		reachVerdict(t, rules, sets, c.p)
		if sets.seenUIDs[c.p.uid] != (c.want == "seen") || len(sets.seenUIDs) > 1 {
			t.Errorf("%s: seen_uids %v, want %s", c.name, sets.seenUIDs, c.want)
		}
	}
}

// TestReachEveryRuleIsPinned (fourth fix round, m4): each rule of both
// chains, taken out, makes at least one cell of the verdict tables fail -
// its verdict or what it records. A rule no cell needs is a rule nobody
// checked (the second round's reply refusal was one).
func TestReachEveryRuleIsPinned(t *testing.T) {
	full, _ := reachModel(t)
	failures := func(rules reachRules) int {
		n := 0
		if reachSeenSetsWrong(t, rules) != "" {
			n++
		}
		n += reachSeenUIDsWrong(t, rules)
		for _, cells := range [][]reachCell{reachVerdictCells(), reachGuardCells()} {
			for _, c := range cells {
				_, sets := reachModel(t)
				if reachVerdict(t, rules, sets, c.p) != c.want {
					n++
				}
			}
		}
		for _, f := range reachFlowCells() {
			for view := range reachViews {
				_, sets := reachModel(t)
				if reachFlowOutcome(t, rules, sets, f, view) != f.want[view] {
					n++
				}
			}
		}
		for _, f := range reachOwnerAnyFlowCells() {
			for view := range reachViews {
				_, sets := reachModelOwnerAny(t)
				if reachFlowOutcome(t, rules, sets, f, view) != f.want[view] {
					n++
				}
			}
		}
		// Round 5c (S-A3); round 5d (S2, M5, M6).
		for _, f := range reachOwnerAllowFlowCells() {
			for view := range reachViews {
				_, sets := reachModelExact(t)
				if reachFlowOutcome(t, rules, sets, f, view) != f.want[view] {
					n++
				}
			}
		}
		for _, c := range reachOwnerListenGuardCells() {
			_, sets := reachModelExact(t)
			if reachVerdict(t, rules, sets, c.p) != c.want {
				n++
			}
		}
		for _, c := range reachResetCells() {
			_, sets := reachModel(t)
			if reachHow(t, rules, sets, c.p) != c.want {
				n++
			}
		}
		return n
	}
	if n := failures(full); n != 0 {
		t.Fatalf("the full chains fail %d cells", n)
	}
	for _, chain := range []string{"output", ReachGuardChain} {
		rules := full.output
		if chain != "output" {
			rules = full.guard
		}
		for i, rule := range rules {
			cut := full
			without := append(append([]string{}, rules[:i]...), rules[i+1:]...)
			if chain == "output" {
				cut.output = without
			} else {
				cut.guard = without
			}
			if failures(cut) == 0 {
				t.Errorf("chain %s: taking out %q fails no cell", chain, rule)
			}
		}
	}
}

// reachViews are the ways conntrack can see one packet of a flow (fourth fix
// round, review N1/m4). With nf_conntrack_tcp_loose at 1 (the default) a flow
// whose entry was lost (every table flushed, an idle flow past its timeout)
// is picked up again from whichever side sends next: the site's packet is
// then in the original direction (its side "began") or in the reply
// direction (the other side did). Without an entry it is invalid or
// untracked and has no direction.
var reachViews = [5]struct{ name, ct, dir string }{
	{"new, the site's packet first", "new", "original"},
	{"established, the site's side began", "established", "original"},
	{"established, the other side began", "established", "reply"},
	{"invalid", "invalid", ""},
	{"untracked", "untracked", ""},
}

// reachFlow is one flow of a site's account toward this server (or out),
// seen from ONE of its packets: the site's socket's port is sport, the other
// end's dport. server: the site's socket is the flow's server (its packets
// are never a bare SYN). want is the outcome per view: "accept", or a
// refusal with what is recorded ("reject seen": reach_seen gets uid . dport;
// "reject guard": guard_seen gets uid . sport). An accept records nothing.
type reachFlow struct {
	name         string
	uid          int
	proto        string
	sport, dport int
	daddr        string
	server       bool
	signIn       int
	want         [5]string
}

func reachEvery(outcome string) [5]string {
	return [5]string{outcome, outcome, outcome, outcome, outcome}
}

// reachFlowCells are the flows the table must judge right in every view:
// the review's table 1(a) of healthy flows, both roles, and the hostile ones.
func reachFlowCells() []reachFlow {
	const lo, lo6, pub, far = "127.0.0.1", "::1", "192.0.2.10", "198.51.100.7"
	return []reachFlow{
		// The site as CLIENT: judged by where it goes, never by who began
		// (N1: a healthy flow conntrack picked up from the server's packet).
		{name: "client to its own program's port", uid: reachSite, proto: "tcp", sport: 50000, dport: 3001, daddr: lo, want: reachEvery("accept")},
		{name: "client to its own program's port over UDP", uid: reachSite, proto: "udp", sport: 50000, dport: 3001, daddr: lo, want: reachEvery("accept")},
		{name: "client to nginx 443 at the public address", uid: reachSite, proto: "tcp", sport: 50000, dport: 443, daddr: pub, want: reachEvery("accept")},
		{name: "client to nginx 80 over ::1", uid: reachSite, proto: "tcp", sport: 50000, dport: 80, daddr: lo6, want: reachEvery("accept")},
		{name: "client to MariaDB (N1: picked up server-first)", uid: reachSite, proto: "tcp", sport: 50000, dport: 3306, daddr: lo, want: reachEvery("accept")},
		{name: "client to PostgreSQL's second cluster over ::1", uid: reachSite, proto: "tcp", sport: 50000, dport: 5433, daddr: lo6, want: reachEvery("accept")},
		{name: "client to the resolver over UDP", uid: reachSite, proto: "udp", sport: 50000, dport: 53, daddr: "127.0.0.53", want: reachEvery("accept")},
		{name: "client to the resolver over TCP", uid: reachSite, proto: "tcp", sport: 50000, dport: 53, daddr: "127.0.0.53", want: reachEvery("accept")},
		{name: "client to a mail sign-in port, its fourth connection", uid: reachSite, proto: "tcp", sport: 50000, dport: 587, daddr: lo, signIn: 3, want: reachEvery("accept")},
		// Six held (made before the load): a new one is the cap's refusal (no
		// record), the established ones pass.
		{name: "client to a mail sign-in port while it holds six", uid: reachSite, proto: "tcp", sport: 50000, dport: 587, daddr: lo, signIn: 6,
			want: [5]string{"reject", "accept", "accept", "accept", "accept"}},
		{name: "client to its owner_allow port", uid: reachSite, proto: "tcp", sport: 50000, dport: 9200, daddr: lo, want: reachEvery("accept")},
		{name: "client to an owner_any port over UDP", uid: reachOther, proto: "udp", sport: 50000, dport: 9300, daddr: lo, want: reachEvery("accept")},
		{name: "client to another server", uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: far, want: reachEvery("accept")},
		// The site as SERVER: its own port and its owner_listen port answer
		// local clients; picked up from the site's own packet first (after
		// the entry was lost) the flow is cut once and the client connects
		// again: the ACCEPTED COST of N2's cure.
		{name: "server on its own port answers a local client", uid: reachSite, proto: "tcp", sport: 3001, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "accept", "accept", "accept"}},
		{name: "server on its own port answers a local client over UDP", uid: reachSite, proto: "udp", sport: 3001, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "accept", "reject seen", "reject seen"}},
		{name: "server on its owner_listen port answers a local client", uid: reachSite, proto: "tcp", sport: 9400, dport: 51000, daddr: lo6, server: true,
			want: [5]string{"reject seen", "reject seen", "accept", "accept", "accept"}},
		{name: "server on its own port answers an outside client", uid: reachSite, proto: "tcp", sport: 3001, dport: 51000, daddr: far, server: true, want: reachEvery("accept")},
		// Not a site: this table has nothing to say.
		{name: "MariaDB (not a site) answers a site's client", uid: 27, proto: "tcp", sport: 3306, dport: 50000, daddr: lo, server: true, want: reachEvery("accept")},
		{name: "nginx (not a site) reaches a site's program", uid: reachNotSite, proto: "tcp", sport: 50000, dport: 3001, daddr: lo, want: reachEvery("accept")},
		// The closed list first, whatever the state or direction (N2).
		{name: "client to Redis", uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, want: reachEvery("reject seen")},
		{name: "own-source-port flow to Redis (N2)", uid: reachSite, proto: "tcp", sport: 3001, dport: 6379, daddr: lo, want: reachEvery("reject seen")},
		{name: "owner_listen-source-port flow to OpenDKIM", uid: reachSite, proto: "tcp", sport: 9400, dport: 8891, daddr: lo, want: reachEvery("reject seen")},
		{name: "own-source-port flow to Memcached over UDP", uid: reachSite, proto: "udp", sport: 3001, dport: 11211, daddr: lo, want: reachEvery("reject seen")},
		// FTP and SSH to its own server, and the panel's configured port (N4).
		{name: "client to FTP 21 here", uid: reachSite, proto: "tcp", sport: 50000, dport: 21, daddr: lo, want: reachEvery("reject seen")},
		{name: "client to SSH 22 at the public address", uid: reachSite, proto: "tcp", sport: 50000, dport: 22, daddr: pub, want: reachEvery("reject seen")},
		{name: "own-source-port flow to the panel's configured port", uid: reachSite, proto: "tcp", sport: 3001, dport: 8443, daddr: lo6, want: reachEvery("reject seen")},
		// Round 5b: the owner's exact entry (owner_allow, one account, one
		// port) is accepted right after the own-destination accept, before
		// the closed list: it opens Redis or Memcached to that ONE site.
		// Every other site is refused and recorded as before, and the site
		// let in is still refused on the other closed ports. (owner_any
		// never opens a closed port: reachOwnerAnyFlowCells.)
		{name: "owner_allow opens Redis to one site", uid: reachOther, proto: "tcp", sport: 50000, dport: 6379, daddr: lo, want: reachEvery("accept")},
		{name: "owner_allow opens Memcached to one site", uid: reachOther, proto: "tcp", sport: 50000, dport: 11211, daddr: lo6, want: reachEvery("accept")},
		{name: "owner_allow opens Memcached to one site over UDP", uid: reachOther, proto: "udp", sport: 50000, dport: 11211, daddr: lo, want: reachEvery("accept")},
		{name: "another site without the entry: Redis at the public address", uid: reachSite, proto: "tcp", sport: 50000, dport: 6379, daddr: pub, want: reachEvery("reject seen")},
		{name: "another site without the entry: Memcached", uid: reachSite, proto: "tcp", sport: 50000, dport: 11211, daddr: lo6, want: reachEvery("reject seen")},
		{name: "another site without the entry: Memcached over UDP", uid: reachSite, proto: "udp", sport: 50000, dport: 11211, daddr: lo, want: reachEvery("reject seen")},
		{name: "the site let in on 6379 is still refused on the tools' local server", uid: reachOther, proto: "tcp", sport: 50000, dport: 8306, daddr: lo, want: reachEvery("reject seen")},
		// The sign-in cap after owner_allow (as before round 5b): an exact
		// entry for a sign-in port lets that site's connections there pass
		// before the cap, so they are not counted.
		{name: "client to its owner_allow sign-in port 993 while it holds six", uid: reachSite, proto: "tcp", sport: 50000, dport: 993, daddr: lo, signIn: 6, want: reachEvery("accept")},
		// Not on the closed list: a flow from its own port is judged by where
		// it goes. Parts 4 and 5 (a site's program answering a local client)
		// pass only toward a destination port at or above the local port
		// range's start (fifth fix round, S-1): a local client of a site's
		// program always has an ephemeral port there, so a flow the site
		// opened from its own port while the table was gone, picked up from
		// the other side or not validly tracked, is cut whatever its state.
		// What stays open toward a destination INSIDE that range is SAID
		// (§11.6).
		{name: "own-source-port flow to another site's program port", uid: reachSite, proto: "tcp", sport: 3001, dport: 21000, daddr: lo,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		{name: "own-source-port flow to another site's program port over UDP", uid: reachSite, proto: "udp", sport: 3001, dport: 21000, daddr: lo,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		{name: "own-source-port flow to a service of the owner on 9999", uid: reachSite, proto: "tcp", sport: 3001, dport: 9999, daddr: lo,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		{name: "owner_listen-source-port flow to a service of the owner on 9999", uid: reachSite, proto: "tcp", sport: 9400, dport: 9999, daddr: lo6,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		// The range's first port is a client's port like any other (>=, not >).
		{name: "server on its own port answers a local client on the range's first port", uid: reachSite, proto: "tcp", sport: 3001, dport: 32768, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "accept", "accept", "accept"}},
		// A port nobody allowed: what is recorded follows the packet's
		// direction (a client's packet seen as "reply" is recorded by its
		// source port; the Agent shows such a pair only while the account
		// listens there, so no false "answered on" line follows).
		{name: "client to a port nobody allowed", uid: reachSite, proto: "tcp", sport: 50000, dport: 9999, daddr: lo,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		{name: "a squatter's answers on a port not its own", uid: reachSite, proto: "tcp", sport: 9999, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
		{name: "a squatter's answers on another site's port over UDP", uid: reachSite, proto: "udp", sport: 21000, dport: 51000, daddr: lo, server: true,
			want: [5]string{"reject seen", "reject seen", "reject guard", "reject seen", "reject seen"}},
	}
}

// reachFlowOutcome walks one flow's packet in one view and says what came of
// it, with what the "seen" sets got.
func reachFlowOutcome(t *testing.T, rules reachRules, sets reachSets, f reachFlow, view int) string {
	t.Helper()
	v := reachViews[view]
	sets.reachSeen, sets.guardSeen = map[[2]int]bool{}, map[[2]int]bool{}
	p := reachPacket{socket: true, uid: f.uid, proto: f.proto, sport: f.sport, dport: f.dport, daddr: f.daddr, ct: v.ct, dir: v.dir, signIn: f.signIn,
		syn: f.proto == "tcp" && !f.server && v.ct == "new"}
	got := reachVerdict(t, rules, sets, p)
	switch {
	case len(sets.reachSeen) == 1 && sets.reachSeen[[2]int{f.uid, f.dport}] && len(sets.guardSeen) == 0:
		got += " seen"
	case len(sets.guardSeen) == 1 && sets.guardSeen[[2]int{f.uid, f.sport}] && len(sets.reachSeen) == 0:
		got += " guard"
	case len(sets.reachSeen) > 0 || len(sets.guardSeen) > 0:
		got += " (recorded " + strconv.Itoa(len(sets.reachSeen)) + " seen, " + strconv.Itoa(len(sets.guardSeen)) + " guard)"
	}
	return got
}

// TestReachFlowMatrix (fourth fix round, N1/N2, m4): every flow in every
// view, the site as client and as server.
func TestReachFlowMatrix(t *testing.T) {
	rules, sets := reachModel(t)
	for _, f := range reachFlowCells() {
		for view := range reachViews {
			if got := reachFlowOutcome(t, rules, sets, f, view); got != f.want[view] {
				t.Errorf("%s (%s, %s): %s, want %s", f.name, f.proto, reachViews[view].name, got, f.want[view])
			}
		}
	}
}

func TestReachUnitText(t *testing.T) {
	text := ReachUnitText()
	for _, want := range []string{
		"DefaultDependencies=no\n", "After=nftables.service\n", "Before=network-pre.target shutdown.target\n", "Type=oneshot\n", "RemainAfterExit=yes\n",
		// Both steps under the lock the Agent's write and load take too
		// (review L-M2), each waiting for it at most 60 seconds and the start
		// at most 150 (third fix round, N-M4).
		"TimeoutStartSec=150s\n",
		"ExecStart=/usr/bin/flock -w 60 /run/celikpanel-reach.lock /usr/sbin/nft -f /usr/lib/celikpanel-sandbox/reach.nft\n",
		"ExecStart=-/usr/bin/flock -w 60 /run/celikpanel-reach.lock /bin/sh -c 'if [ -e /etc/celikpanel-reach/allow.nft ]; then exec /usr/sbin/nft -f /etc/celikpanel-reach/allow.nft; fi'\n",
		"WantedBy=sysinit.target\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("unit lacks %q:\n%s", want, text)
		}
	}
	// The base step comes first and is not ignorable; only the owner's step is.
	if strings.Index(text, "ExecStart="+ReachFlock) > strings.Index(text, "ExecStart=-") {
		t.Fatal("the owner's file is loaded before the base table")
	}
	for _, unitName := range []string{"celiksvc", "celikapp", "celikrt", "Requires=", "RequiredBy=", "Wants=nftables", "BindsTo="} {
		if strings.Contains(text, unitName) {
			t.Fatalf("the reach unit must not be a start condition of a site unit nor require nftables.service (%s)", unitName)
		}
	}
}

func TestReachOwnerTemplate(t *testing.T) {
	text := ReachOwnerTemplate()
	for _, set := range []string{ReachOwnerAllowSet, ReachOwnerListenSet, ReachOwnerAnySet, ReachOwnerMetadataSet} {
		if !strings.Contains(text, "\nflush set inet celikpanel_reach "+set+"\n") {
			t.Fatalf("the owner's file does not start %s afresh", set)
		}
		if !strings.Contains(text, "# add element inet celikpanel_reach "+set+" {") {
			t.Fatalf("the owner's file has no example for %s", set)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "add ") {
			t.Fatalf("the template allows something by itself: %s", line)
		}
	}
	// Round 5c (S-A3, M-f; the hand-back's owner_any ranges): of the closed
	// ports the exact entry opens only those of ReachOwnerOpenablePorts,
	// nothing opens the others, what letting a site in means (in both
	// languages), and that an owner_any range opens other websites' program
	// ports inside it.
	// Round 5d: three ports (S2: FTP cannot be opened), SSH's clause corrected
	// (M4), the ports refused by default a range must stay clear of (M3),
	// owner_listen on a port that cannot be opened (M6), and the Turkish
	// summary saying everything the English says (M4).
	for _, words := range []string{"TCP and UDP", "same number", "owner_any entry does not lift",
		"an owner_allow entry opens only these three, to\n# that one website: Redis 6379 and Memcached 11211",
		"let in only websites of one customer you trust",
		"SSH 22 (tools that\n# ban by address ignore sign-in attempts that come from this server itself)",
		"and FTP's: a website's code writes its own files directly",
		"cannot be opened\n# here, by owner_allow or by owner_any", "a service of your own that a website must reach belongs\n# on another port",
		"An owner_any range opens every port inside it to every website", "3001-3999 and 21000-34999",
		"(1953 and 8053: a second DNS server answers zone copies to local callers by\n# its package's default; 4190; 51820)",
		"an owner_listen entry gives nothing on a port that cannot be opened here",
		"yalniz su ucunu acar: Redis 6379 ve\n# Memcached 11211", "yalniz guvendiginiz tek bir musterinin sitelerini alin",
		"ve SSH 22 (adrese gore engelleyen\n# araclar bu sunucunun kendisinden gelen oturum acma denemelerini yok sayar)",
		"ve FTP'nin: bir\n# sitenin kodu kendi dosyalarini dogrudan yazar", "ne owner_allow ne owner_any acar: bir sitenin\n# ulasmasi gereken kendi hizmetiniz baska bir portta calismalidir",
		"(3001-3999 ve 21000-34999)", "(1953 ve 8053: ikinci bir DNS sunucusu, paketinin varsayilaniyla yerel isteklere bolge\n# kopyasi verir; 4190; 51820)",
		"owner_listen kaydi burada acilamayan bir portta hicbir sey vermez",
		"eklemeleriniz olmadan yuklu kalir", "flush satirlari", "owner_any kaydi bunu kaldirmaz", "metadata adreslerine"} {
		if !strings.Contains(text, words) {
			t.Fatalf("the template does not say %q", words)
		}
	}
	for _, gone := range []string{"even where CelikPanel keeps the port", "never opens such a port", "owner_any asla acmaz",
		"FTP 21 and SSH 22", "FTP 21 ve SSH 22", "are not seen by tools that ban by address"} {
		if strings.Contains(text, gone) {
			t.Fatalf("the template still says %q", gone)
		}
	}
	// The file is ASCII (nft reads it; the Turkish summary is written without
	// Turkish letters on purpose).
	for i := 0; i < len(text); i++ {
		if text[i] > 127 {
			t.Fatalf("the template is not ASCII at %d: %q", i, text[max(0, i-20):i+1])
		}
	}
}

func TestParseReachSets(t *testing.T) {
	allow := ParseReachPairs("table inet celikpanel_reach {\n\tset owner_allow {\n\t\ttypeof meta skuid . th dport\n\t\telements = { 1012 . 9200, 1013 . 9300 }\n\t}\n}\n")
	if len(allow) != 2 || allow[0] != (ReachPair{UID: 1012, From: 9200, To: 9200}) || allow[1].UID != 1013 {
		t.Fatalf("owner_allow: %+v", allow)
	}
	any := ParseReachPorts("set owner_any {\n\ttype inet_service\n\tflags interval\n\telements = { 9200, 9300-9310 }\n}")
	if len(any) != 2 || any[1] != [2]int{9300, 9310} {
		t.Fatalf("owner_any: %+v", any)
	}
	if got := ParseReachPairs("set owner_allow {\n}"); len(got) != 0 {
		t.Fatalf("an empty set: %+v", got)
	}
	// A "seen" set as nft lists it: each element with its timeout and
	// what is left of it.
	seen := ParseReachPairs("set reach_seen {\n\t\ttypeof meta skuid . th dport\n\t\tsize 4096\n\t\tflags dynamic,timeout\n\t\ttimeout 1d\n\t\telements = { 1012 . 6379 timeout 1d expires 23h59m58s120ms, 1012 . 25 timeout 1d expires 2h1m,\n\t\t\t     1013 . 11211 timeout 1d expires 10s }\n\t}\n")
	if len(seen) != 3 || seen[0] != (ReachPair{UID: 1012, From: 6379, To: 6379}) || seen[1].From != 25 || seen[2] != (ReachPair{UID: 1013, From: 11211, To: 11211}) {
		t.Fatalf("reach_seen: %+v", seen)
	}
	// seen_uids (fifth fix round, S-5): accounts alone.
	uids := ParseReachUIDs("set seen_uids {\n\t\ttypeof meta skuid\n\t\tsize 65536\n\t\tflags dynamic,timeout\n\t\ttimeout 1d\n\t\telements = { 1012 timeout 1d expires 23h59m58s120ms, 1013 timeout 1d expires 10s }\n\t}\n")
	if len(uids) != 2 || uids[0] != 1012 || uids[1] != 1013 {
		t.Fatalf("seen_uids: %+v", uids)
	}
	if got := ParseReachUIDs("set seen_uids {\n\t\ttypeof meta skuid\n\t}\n"); len(got) != 0 {
		t.Fatalf("an empty seen_uids: %+v", got)
	}
	if got := NFTFirstLine("\n/etc/celikpanel-reach/allow.nft:3:12-15: Error: syntax error, unexpected inet\nadd elemnt inet\n"); got != "/etc/celikpanel-reach/allow.nft:3:12-15: Error: syntax error, unexpected inet" {
		t.Fatalf("first line: %q", got)
	}
}
