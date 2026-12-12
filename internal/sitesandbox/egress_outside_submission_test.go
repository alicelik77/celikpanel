package sitesandbox

import (
	"strconv"
	"strings"
	"testing"
)

// The owner's decision of 2 December 2026 (docs/SITE-SANDBOX.md section 3):
// for everything in a site's protection, port 25 is refused on every
// address; ports 465 and 587 at this server's own addresses are refused
// unless the submission exception is written; ports 465 and 587 at every
// other server are allowed.

// wantEgressClosed and wantEgressOpen are the two texts of EgressFile, pinned
// exactly (without CelikPanel's header line).
const wantEgressClosed = `# CelikPanel site sandbox: SMTP egress block (docs/SITE-SANDBOX.md).
# Members of @smtp_blocked are the cgroups of sandboxed programs (celiksvc-*,
# celiksvcinst-*, celikrt-*, celikrtbuild-*, celikapp-*, celikappinst-*, celikgit-*), of
# sites' own PHP services (celikphp-*) and the panel's steps for a site (celiktool-*), of
# sites' scheduled tasks (celikcron-*), and of the database tool's instances where they
# have a network (celikpanel-dbmanager@*).
# They cannot connect to port 25 on any address, 127.0.0.1 included, nor to ports 465
# and 587 at this server's own addresses (traffic to a local address leaves through "lo"),
# so sites cannot send mail through this server: CelikPanel opens those to them only while
# they are its own submission services that take a mailbox's name and password, and when it
# last checked they were not. They can reach ports 465 and 587 of every other server, where
# they sign in with an account of their own at that mail provider. Another program of yours
# on 465 or 587 here needs nothing: sites stay refused there.
# Nothing outside reaches a port they opened on another address than loopback. Each unit
# adds its own cgroup before it starts and removes it after it stops (a task's cgroup stays
# while processes it left run in it); celikpanel-egress-guard.timer loads this file again
# and re-adds running units every 30 seconds.
# It works without CelikPanel. Removing it: nft delete table inet celikpanel_egress
#
# CelikPanel site korumasi: korumadaki programlar 25 numarali porta hicbir adrese
# (127.0.0.1 dahil) baglanamaz; 465 ve 587'ye bu sunucunun kendi adreslerinde baglanamaz,
# baska her sunucuda (o posta saglayicisindaki kendi hesaplariyla) baglanabilir.
table inet celikpanel_egress {
	set smtp_blocked {
		typeof socket cgroupv2 level 2
	}
	counter smtp_rejects {
	}
	chain output {
		type filter hook output priority filter; policy accept;
	}
	chain input {
		type filter hook input priority filter; policy accept;
	}
}
flush chain inet celikpanel_egress output
flush chain inet celikpanel_egress input
table inet celikpanel_egress {
	chain output {
		meta l4proto tcp tcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
		oifname "lo" meta l4proto tcp tcp dport { 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
	}
	chain input {
		iifname != "lo" tcp flags & (fin | syn | rst | ack) == syn socket cgroupv2 level 2 @smtp_blocked drop
	}
}
`

const wantEgressOpen = `# CelikPanel site sandbox: SMTP egress block (docs/SITE-SANDBOX.md).
# Members of @smtp_blocked are the cgroups of sandboxed programs (celiksvc-*,
# celiksvcinst-*, celikrt-*, celikrtbuild-*, celikapp-*, celikappinst-*, celikgit-*), of
# sites' own PHP services (celikphp-*) and the panel's steps for a site (celiktool-*), of
# sites' scheduled tasks (celikcron-*), and of the database tool's instances where they
# have a network (celikpanel-dbmanager@*).
# They cannot connect to port 25 on any address, 127.0.0.1 included. They can reach
# ports 465 and 587 of every other server, where they sign in with an account of their own
# at that mail provider, and at this server's own addresses (traffic to a local address
# leaves through "lo") its own submission services, which take only a mailbox's name and
# password. CelikPanel decided this when it last checked those services (at the panel's
# start and after its mail sending step); it stays so until the panel's next start, and for good
# without the panel. If you put another program on 465 or 587 here, delete the line
# 'oifname "lo" tcp dport { 465, 587 } accept' below and run: nft -f /usr/lib/celikpanel-sandbox/egress.nft
# Nothing outside reaches a port they opened on another address than loopback. Each unit
# adds its own cgroup before it starts and removes it after it stops (a task's cgroup stays
# while processes it left run in it); celikpanel-egress-guard.timer loads this file again
# and re-adds running units every 30 seconds.
# It works without CelikPanel. Removing it: nft delete table inet celikpanel_egress
#
# CelikPanel site korumasi: korumadaki programlar 25 numarali porta hicbir adrese
# (127.0.0.1 dahil) baglanamaz; 465 ve 587'ye baska her sunucuda (o posta saglayicisindaki
# kendi hesaplariyla) ve bu sunucunun kendi posta hizmetine (posta kutusu parolasiyla)
# baglanabilir.
table inet celikpanel_egress {
	set smtp_blocked {
		typeof socket cgroupv2 level 2
	}
	counter smtp_rejects {
	}
	chain output {
		type filter hook output priority filter; policy accept;
	}
	chain input {
		type filter hook input priority filter; policy accept;
	}
}
flush chain inet celikpanel_egress output
flush chain inet celikpanel_egress input
table inet celikpanel_egress {
	chain output {
		meta l4proto tcp tcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
		oifname "lo" tcp dport { 465, 587 } accept
		oifname "lo" meta l4proto tcp tcp dport { 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name "smtp_rejects" reject with tcp reset
	}
	chain input {
		iifname != "lo" tcp flags & (fin | syn | rst | ack) == syn socket cgroupv2 level 2 @smtp_blocked drop
	}
}
`

func TestEgressRulesPinned(t *testing.T) {
	if got := EgressRulesetWith(false); got != wantEgressClosed {
		t.Errorf("the text without the exception changed:\n%s", got)
	}
	if got := EgressRulesetWith(true); got != wantEgressOpen {
		t.Errorf("the text with the exception changed:\n%s", got)
	}
	// The two forms' rules differ by the one line an owner deletes by hand.
	if a, b := outputRuleLines(t, wantEgressOpen), outputRuleLines(t, wantEgressClosed); len(a) != len(b)+1 || a[0] != b[0] || a[1] != "\t\t"+EgressSubmissionAccept() || a[2] != b[1] {
		t.Fatalf("the forms do not differ by the accept line alone:\n%q\n%q", a, b)
	}
}

// egressRule is one output rule as far as this table reads it. Any token it
// does not know fails the test, so a rule that matches on something else
// (an address, a mark) is never misread.
type egressRule struct {
	loOnly  bool  // oifname "lo": traffic to this server's own addresses
	ports   []int // tcp dport
	members bool  // socket cgroupv2 level 2 @smtp_blocked
	counted bool  // counter name "smtp_rejects"
	verdict string
}

func parseEgressRule(t *testing.T, line string) egressRule {
	t.Helper()
	f := strings.Fields(strings.NewReplacer("{", " { ", "}", " } ", ",", " ").Replace(line))
	var r egressRule
	expect := func(i int, words ...string) int {
		for j, w := range words {
			if i+j >= len(f) || f[i+j] != w {
				t.Fatalf("rule %q: expected %q at word %d", line, strings.Join(words, " "), i)
			}
		}
		return i + len(words)
	}
	for i := 0; i < len(f); {
		if r.verdict != "" {
			t.Fatalf("rule %q: words after its verdict", line)
		}
		switch f[i] {
		case "oifname":
			i = expect(i, "oifname", `"lo"`)
			r.loOnly = true
		case "meta":
			i = expect(i, "meta", "l4proto", "tcp")
		case "tcp":
			i = expect(i, "tcp", "dport")
			if i < len(f) && f[i] == "{" {
				for i++; i < len(f) && f[i] != "}"; i++ {
					p, err := strconv.Atoi(f[i])
					if err != nil {
						t.Fatalf("rule %q: port %q", line, f[i])
					}
					r.ports = append(r.ports, p)
				}
				i = expect(i, "}")
			} else {
				if i >= len(f) {
					t.Fatalf("rule %q: no port", line)
				}
				p, err := strconv.Atoi(f[i])
				if err != nil {
					t.Fatalf("rule %q: port %q", line, f[i])
				}
				r.ports = append(r.ports, p)
				i++
			}
		case "socket":
			i = expect(i, "socket", "cgroupv2", "level", "2", "@"+EgressSet)
			r.members = true
		case "counter":
			i = expect(i, "counter", "name", `"`+EgressCounter+`"`)
			r.counted = true
		case "reject":
			i = expect(i, "reject", "with", "tcp", "reset")
			r.verdict = "refuse"
		case "accept":
			i++
			r.verdict = "accept"
		default:
			t.Fatalf("rule %q: a word this table does not read: %q", line, f[i])
		}
	}
	if r.verdict == "" || len(r.ports) == 0 {
		t.Fatalf("rule %q: no verdict or no port", line)
	}
	return r
}

// egressDecision is what the output chain does with one TCP connection: the
// first rule that matches decides; none matching is the chain's policy,
// accept.
func egressDecision(rules []egressRule, port int, viaLo, member bool) (string, bool) {
	for _, r := range rules {
		if r.loOnly && !viaLo {
			continue
		}
		if r.members && !member {
			continue
		}
		for _, p := range r.ports {
			if p == port {
				return r.verdict, r.counted
			}
		}
	}
	return "accept", false
}

type egressDestination struct {
	name  string
	viaLo bool // the kernel sends traffic to an address configured on one of its interfaces through lo
}

// The destination kinds by what the rule can know: whether the traffic
// leaves through "lo". The kernel sends traffic to an address configured on
// one of this server's interfaces through lo; traffic to this server's
// public address that is NOT on an interface (a cloud address the provider
// maps one-to-one onto a private one) leaves like traffic to any other
// server, so the rule treats it as another server (docs/SITE-SANDBOX.md
// section 3).
const (
	destConfigured     = "an address configured on this server"
	destNotOnInterface = "this server's address that is not on an interface"
	destOther          = "another server"
)

var egressDestinations = map[string][]egressDestination{
	destConfigured: {
		{"127.0.0.1", true}, {"::1", true},
		{"a public IPv4 address configured on an interface", true}, {"a public IPv6 address configured on an interface", true},
	},
	// These rows pin the MODEL's label (viaLo false: what the rule can know
	// about such an address), not the kernel's routing; this test does not
	// show that the kernel really sends such traffic out of a non-lo
	// interface. The lab's item for a host whose public address is mapped
	// one-to-one by the provider is what proves the real case.
	destNotOnInterface: {
		{"this server's public IPv4 address mapped one-to-one by the provider, not on an interface", false},
		{"this server's public IPv6 address not on an interface", false},
	},
	destOther: {
		{"another server's IPv4 address", false}, {"another server's IPv6 address", false},
	},
}

// TestEgressMailDecisionTable: (port, destination kind, exception) -> what a
// site's program or task meets, derived from the rendered rules in their
// order. Port 2525 and other ports were never covered by the block. This
// server's address that is not on an interface is treated as another server:
// 465 and 587 there are reached as from the internet, with or without the
// exception; port 25 stays refused.
func TestEgressMailDecisionTable(t *testing.T) {
	cases := []struct {
		port      int
		dest      string
		exception bool
		want      string
	}{
		{25, destConfigured, false, "refuse"}, {25, destConfigured, true, "refuse"},
		// destNotOnInterface rows: the model's label, not kernel routing (see
		// egressDestinations); the lab's item for such a host proves it.
		{25, destNotOnInterface, false, "refuse"}, {25, destNotOnInterface, true, "refuse"},
		{25, destOther, false, "refuse"}, {25, destOther, true, "refuse"},
		{465, destConfigured, false, "refuse"}, {465, destConfigured, true, "accept"},
		{465, destNotOnInterface, false, "accept"}, {465, destNotOnInterface, true, "accept"},
		{465, destOther, false, "accept"}, {465, destOther, true, "accept"},
		{587, destConfigured, false, "refuse"}, {587, destConfigured, true, "accept"},
		{587, destNotOnInterface, false, "accept"}, {587, destNotOnInterface, true, "accept"},
		{587, destOther, false, "accept"}, {587, destOther, true, "accept"},
		{2525, destConfigured, false, "accept"}, {2525, destOther, false, "accept"}, {2525, destConfigured, true, "accept"}, {2525, destOther, true, "accept"},
		{443, destConfigured, false, "accept"}, {443, destOther, false, "accept"}, {443, destConfigured, true, "accept"}, {443, destOther, true, "accept"},
	}
	rules := map[bool][]egressRule{}
	for _, exception := range []bool{false, true} {
		for _, line := range outputRuleLines(t, EgressRulesetWith(exception)) {
			rules[exception] = append(rules[exception], parseEgressRule(t, line))
		}
	}
	for _, c := range cases {
		dests := egressDestinations[c.dest]
		if len(dests) == 0 {
			t.Fatalf("no destinations of kind %q", c.dest)
		}
		for _, d := range dests {
			got, counted := egressDecision(rules[c.exception], c.port, d.viaLo, true)
			if got != c.want {
				t.Errorf("port %d to %s, exception %v: %s, want %s", c.port, d.name, c.exception, got, c.want)
			}
			if counted != (got == "refuse") {
				t.Errorf("port %d to %s, exception %v: counted %v for %s (the counter counts what is refused)", c.port, d.name, c.exception, counted, got)
			}
			// A process outside the protection (not in the set) meets nothing.
			if other, _ := egressDecision(rules[c.exception], c.port, d.viaLo, false); other != "accept" {
				t.Errorf("port %d to %s: a program outside the protection is %s", c.port, d.name, other)
			}
		}
	}
	// The earlier release refused 465 and 587 at every other server (what a
	// return to it brings back once it writes its own file).
	for exception, text := range map[bool]string{false: alpha155ClosedRules, true: alpha155OpenRules} {
		var earlier []egressRule
		for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
			earlier = append(earlier, parseEgressRule(t, line))
		}
		for _, port := range []int{465, 587} {
			if got, _ := egressDecision(earlier, port, false, true); got != "refuse" {
				t.Fatalf("alpha.155 (exception %v) to another server's %d: %s", exception, port, got)
			}
		}
	}
}

// TestEgressRulesNameNoOutsideAddress: the rule matches no address that
// CelikPanel would have to keep current - only the interface traffic to this
// server's own addresses leaves through - and never touches the firewall's
// table.
func TestEgressRulesNameNoOutsideAddress(t *testing.T) {
	for _, exception := range []bool{false, true} {
		for _, line := range outputRuleLines(t, EgressRulesetWith(exception)) {
			for _, word := range []string{"daddr", "saddr", "ip ", "ip6 ", "@", "celikpanel_fw"} {
				if word == "@" {
					if strings.Count(line, "@") > 1 || (strings.Contains(line, "@") && !strings.Contains(line, "@"+EgressSet)) {
						t.Errorf("rule %q names a set other than %s", line, EgressSet)
					}
					continue
				}
				if strings.Contains(line, word) {
					t.Errorf("rule %q matches %q", line, word)
				}
			}
		}
	}
}
