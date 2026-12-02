package sitesandbox

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// reachFixture is a server with two sites: uid 1012 (a Node.js site on
// 3001) and uid 1013 (a service app with its second port, 21000 and 21001),
// MariaDB on 3306 and two PostgreSQL clusters (5432, 5433).
func reachFixture() ReachInput {
	return ReachInput{
		Sites:         []ReachSite{{UID: 1013, Ports: []int{21001, 21000, 21000}}, {UID: 1012, Ports: []int{3001}}, {UID: 999, Ports: []int{4000}}},
		DatabasePorts: []int{5433, 3306, 5432, 3306},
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
	for _, counter := range []string{ReachGuardCounter, ReachMailCounter, ReachRefusedCounter} {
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
	for _, refused := range []string{"6379", "11211", "8306", "8891", "10040", "11334", "1923", "1924", " 25,", "{ 25", "953"} {
		if strings.Contains(serverTCPLine(text), refused) {
			t.Fatalf("server_tcp holds %q", refused)
		}
	}
	// The owner's sets are declared but never flushed nor filled by the base file.
	for _, set := range []string{ReachOwnerAllowSet, ReachOwnerAnySet, ReachMailSet} {
		if strings.Contains(text, "flush set inet "+ReachTable+" "+set+"\n") || strings.Contains(text, "add element inet "+ReachTable+" "+set) {
			t.Fatalf("the base file flushes or fills %s", set)
		}
	}
	if strings.Contains(text, "include") {
		t.Fatal("the owner's file is loaded as a second step, never included by the base file")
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
	if !strings.Contains(text, "add element inet celikpanel_reach server_tcp { 21, 53, 80, 110, 143, 443, 465, 587, 993, 995 }\n") {
		t.Fatalf("server list without database ports:\n%s", serverTCPLine(text))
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

// reachPacket is one packet in the output hook.
type reachPacket struct {
	socket   bool // the packet has a socket (meta skuid matches)
	uid      int
	tcp      bool
	synAck   bool
	sport    int
	dport    int
	local    bool // fib daddr type local
	ctNew    bool
	mailOpen int // connections this uid holds to the mail ports now
}

type reachSets struct {
	sites      map[int]bool
	own        map[[2]int]bool
	ownerAllow map[[2]int]bool
	ownerAny   map[int]bool
	serverTCP  map[int]bool
	serverUDP  map[int]bool
}

var reachElementLine = regexp.MustCompile(`^add element inet celikpanel_reach ([a-z_]+) \{ (.*) \}$`)

// reachRendered reads the chain's rules and the sets' elements back from
// the rendered text: the verdicts below are derived from it, not from the
// Go lists that made it.
func reachRendered(t *testing.T, text string) ([]string, reachSets) {
	t.Helper()
	sets := reachSets{sites: map[int]bool{}, own: map[[2]int]bool{}, ownerAllow: map[[2]int]bool{}, ownerAny: map[int]bool{}, serverTCP: map[int]bool{}, serverUDP: map[int]bool{}}
	var rules []string
	parts := strings.Split(text, "\tchain output {\n")
	if len(parts) != 3 {
		t.Fatalf("expected the declaration and the rules of one output chain, got %d parts", len(parts))
	}
	for _, line := range strings.Split(parts[2], "\n") {
		line = strings.TrimSpace(line)
		if line == "}" || line == "" {
			continue
		}
		rules = append(rules, line)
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
			n, _ := strconv.Atoi(el)
			switch m[1] {
			case ReachSiteSet:
				sets.sites[n] = true
			case ReachServerTCPSet:
				sets.serverTCP[n] = true
			case ReachServerUDPSet:
				sets.serverUDP[n] = true
			}
		}
	}
	return rules, sets
}

// reachVerdict walks the rendered rules in order: "accept", "drop",
// "reject" or "policy" (the chain's policy accept). A rule this walker does
// not know fails the test, so a new rule must be given its meaning here.
func reachVerdict(t *testing.T, rules []string, sets reachSets, p reachPacket) string {
	t.Helper()
	mailPorts := map[int]bool{110: true, 143: true, 465: true, 587: true, 993: true, 995: true}
	for _, rule := range rules {
		var match bool
		var verdict string
		switch rule {
		case `meta skuid != @site_uids accept`:
			match, verdict = p.socket && !sets.sites[p.uid], "accept"
		case `tcp flags & (syn | ack) == syn | ack meta skuid . tcp sport != @own_ports meta skuid . tcp sport != @owner_allow counter name "port_guard_dropped" drop`:
			match, verdict = p.tcp && p.synAck && p.socket && !sets.own[[2]int{p.uid, p.sport}] && !sets.ownerAllow[[2]int{p.uid, p.sport}], "drop"
		case `fib daddr type != local accept`:
			match, verdict = !p.local, "accept"
		case `ct state != new accept`:
			match, verdict = !p.ctNew, "accept"
		case `meta skuid . th dport @own_ports accept`:
			match, verdict = p.socket && sets.own[[2]int{p.uid, p.dport}], "accept"
		case `meta skuid . th dport @owner_allow accept`:
			match, verdict = p.socket && sets.ownerAllow[[2]int{p.uid, p.dport}], "accept"
		case `th dport @owner_any accept`:
			match, verdict = sets.ownerAny[p.dport], "accept"
		case `meta l4proto tcp tcp dport { 110, 143, 465, 587, 993, 995 } add @mail_conns { meta skuid ct count over 4 } counter name "mail_guess_refused" reject with tcp reset`:
			match, verdict = p.tcp && mailPorts[p.dport] && p.socket && p.mailOpen >= 4, "reject"
		case `meta l4proto tcp tcp dport @server_tcp accept`:
			match, verdict = p.tcp && sets.serverTCP[p.dport], "accept"
		case `meta l4proto udp udp dport @server_udp accept`:
			match, verdict = !p.tcp && sets.serverUDP[p.dport], "accept"
		case `meta skuid @site_uids counter name "reach_refused" reject`:
			match, verdict = p.socket && sets.sites[p.uid], "reject"
		default:
			t.Fatalf("a rule the verdict walker does not know: %s", rule)
		}
		if match {
			return verdict
		}
	}
	return "policy"
}

// TestReachVerdicts: (uid in/out of the set × destination local/remote ×
// port class × own/other/owner-allowed × TCP/UDP) → accept or refuse, from
// the rendered rules' order.
func TestReachVerdicts(t *testing.T) {
	rules, sets := reachRendered(t, ReachRuleset(reachFixture()))
	sets.ownerAllow[[2]int{1012, 9200}] = true
	sets.ownerAny[9300] = true
	const site, other, outside = 1012, 1013, 33 // 33: www-data, not a site
	conn := func(uid, dport int, local, tcp bool) reachPacket {
		return reachPacket{socket: true, uid: uid, tcp: tcp, sport: 40000 + dport%1000, dport: dport, local: local, ctNew: true}
	}
	cases := []struct {
		name string
		p    reachPacket
		want string
	}{
		{"site to its own port", conn(site, 3001, true, true), "accept"},
		{"site to another site's port", conn(site, 21000, true, true), "reject"},
		{"other site to its own second port", conn(other, 21001, true, true), "accept"},
		{"site to the web server", conn(site, 443, true, true), "accept"},
		{"site to port 80", conn(site, 80, true, true), "accept"},
		{"site to DNS over UDP", conn(site, 53, true, false), "accept"},
		{"site to DNS over TCP", conn(site, 53, true, true), "accept"},
		{"site to MariaDB", conn(site, 3306, true, true), "accept"},
		{"site to the second PostgreSQL cluster", conn(site, 5433, true, true), "accept"},
		{"site to FTP 21", conn(site, 21, true, true), "accept"},
		{"site to submission 587", conn(site, 587, true, true), "accept"},
		{"site to IMAPS 993", conn(site, 993, true, true), "accept"},
		{"site to port 25 here", conn(site, 25, true, true), "reject"},
		{"site to Redis", conn(site, 6379, true, true), "reject"},
		{"site to Memcached", conn(site, 11211, true, true), "reject"},
		{"site to Memcached over UDP", conn(site, 11211, true, false), "reject"},
		{"site to the panel", conn(site, 1923, true, true), "reject"},
		{"site to the tools' door", conn(site, 1924, true, true), "reject"},
		{"site to the tools' local server", conn(site, 8306, true, true), "reject"},
		{"site to OpenDKIM", conn(site, 8891, true, true), "reject"},
		{"site to postfwd", conn(site, 10040, true, true), "reject"},
		{"site to the spam filter's console", conn(site, 11334, true, true), "reject"},
		{"site to rndc", conn(site, 953, true, true), "reject"},
		{"site to UDP 53 is the only UDP", conn(site, 123, true, false), "reject"},
		{"site to its owner-allowed port", conn(site, 9200, true, true), "accept"},
		{"other site to that owner-allowed port", conn(other, 9200, true, true), "reject"},
		{"any site to an owner_any port", conn(other, 9300, true, true), "accept"},
		{"site to Redis on another server", conn(site, 6379, false, true), "accept"},
		{"site to port 25 on another server (this table)", conn(site, 25, false, true), "accept"},
		{"site to UDP elsewhere", conn(site, 123, false, false), "accept"},
		{"a reply in an existing connection here", reachPacket{socket: true, uid: site, tcp: true, sport: 50000, dport: 8306, local: true}, "accept"},
		{"not a site: www-data to a site's port", conn(outside, 3001, true, true), "accept"},
		{"not a site: root to Redis", conn(0, 6379, true, true), "accept"},
		{"no socket (a kernel packet)", reachPacket{tcp: true, dport: 6379, local: true, ctNew: true}, "policy"},
		{"fifth mail connection of one site", reachPacket{socket: true, uid: site, tcp: true, sport: 41000, dport: 587, local: true, ctNew: true, mailOpen: 4}, "reject"},
		{"fourth mail connection", reachPacket{socket: true, uid: site, tcp: true, sport: 41000, dport: 993, local: true, ctNew: true, mailOpen: 3}, "accept"},
		{"another site's first mail connection meanwhile", reachPacket{socket: true, uid: other, tcp: true, sport: 41000, dport: 587, local: true, ctNew: true}, "accept"},
	}
	for _, c := range cases {
		if got := reachVerdict(t, rules, sets, c.p); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// TestReachPortGuard: a SYN-ACK of a site account's socket completes the
// handshake only from its own port or one the owner allowed it.
func TestReachPortGuard(t *testing.T) {
	rules, sets := reachRendered(t, ReachRuleset(reachFixture()))
	sets.ownerAllow[[2]int{1012, 9200}] = true
	synAck := func(uid, sport int, local bool) reachPacket {
		return reachPacket{socket: true, uid: uid, tcp: true, synAck: true, sport: sport, dport: 51000, local: local}
	}
	cases := []struct {
		name string
		p    reachPacket
		want string
	}{
		{"own port, to the web server here", synAck(1012, 3001, true), "accept"},
		{"own port, to a visitor elsewhere", synAck(1012, 3001, false), "accept"},
		{"another site's port (squatted)", synAck(1012, 21000, true), "drop"},
		{"OpenDKIM's port while it restarts", synAck(1012, 8891, true), "drop"},
		{"the FTP passive range", synAck(1012, 40023, true), "drop"},
		{"another site's port, a visitor elsewhere", synAck(1013, 3001, false), "drop"},
		{"owner-allowed port", synAck(1012, 9200, true), "accept"},
		{"owner-allowed for another account only", synAck(1013, 9200, true), "drop"},
		{"an account outside the set", synAck(1500, 8891, true), "accept"},
		{"vsftpd's passive listener (nobody)", synAck(65534, 40023, false), "accept"},
	}
	for _, c := range cases {
		if got := reachVerdict(t, rules, sets, c.p); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestReachUnitText(t *testing.T) {
	text := ReachUnitText()
	for _, want := range []string{
		"DefaultDependencies=no\n", "Before=network-pre.target shutdown.target\n", "Type=oneshot\n", "RemainAfterExit=yes\n",
		"ExecStart=/usr/sbin/nft -f /usr/lib/celikpanel-sandbox/reach.nft\n",
		"ExecStart=-/bin/sh -c 'if [ -e /etc/celikpanel-reach/allow.nft ]; then exec /usr/sbin/nft -f /etc/celikpanel-reach/allow.nft; fi'\n",
		"WantedBy=sysinit.target\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("unit lacks %q:\n%s", want, text)
		}
	}
	// The base step comes first and is not ignorable; only the owner's step is.
	if strings.Index(text, "ExecStart="+NFT) > strings.Index(text, "ExecStart=-") {
		t.Fatal("the owner's file is loaded before the base table")
	}
	for _, unitName := range []string{"celiksvc", "celikapp", "celikrt", "Requires=", "RequiredBy="} {
		if strings.Contains(text, unitName) {
			t.Fatalf("the reach unit must not be a start condition of a site unit (%s)", unitName)
		}
	}
}

func TestReachOwnerTemplate(t *testing.T) {
	text := ReachOwnerTemplate()
	if !strings.Contains(text, "flush set inet celikpanel_reach owner_allow\nflush set inet celikpanel_reach owner_any\n") {
		t.Fatal("the owner's file does not start its list afresh")
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "add ") {
			t.Fatalf("the template allows something by itself: %s", line)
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
	if got := NFTFirstLine("\n/etc/celikpanel-reach/allow.nft:3:12-15: Error: syntax error, unexpected inet\nadd elemnt inet\n"); got != "/etc/celikpanel-reach/allow.nft:3:12-15: Error: syntax error, unexpected inet" {
		t.Fatalf("first line: %q", got)
	}
}
