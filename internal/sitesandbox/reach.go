package sitesandbox

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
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
//     the public addresses) a site's account may reach only DNS, the web
//     server, the database engines' ports, the mail sign-in ports, FTP's 21,
//     its own recorded ports and what the server's owner allows. Everything
//     else there is refused; other servers are not touched by this table.
//   - The port guard: a socket of a site's account never completes a
//     handshake (its SYN-ACK is dropped) from a port that is not one of its
//     own recorded ports or one the owner allowed that account. The lab
//     established that the SYN-ACK carries the listener's uid on both
//     supported systems (facts probe Q1).
//   - At most ReachMailLimit simultaneous connections per site account to the
//     mail sign-in ports here (facts probe Q2: the declared counter form).
//
// The base file holds CelikPanel's part only. The server owner's own file
// ReachOwnerFile (created once, never rewritten) is loaded as a second step,
// so a broken owner's file never leaves the server without the base table.
// The boot unit ReachUnit loads both; the SMTP guard timer loads them again
// within 30 seconds after "nft flush ruleset". The table is not a start
// condition of any site unit. It works without CelikPanel (D-022).

const (
	// ReachFile is CelikPanel's part of the table (D-031 header).
	ReachFile = EgressDir + "/reach.nft"
	// ReachTable names the nftables table.
	ReachTable = "celikpanel_reach"
	// ReachUnit loads the table at boot, before the network is up.
	ReachUnit = "celikpanel-reach.service"
	// ReachOwnerDir and ReachOwnerFile are the server owner's own additions.
	ReachOwnerDir  = "/etc/celikpanel-reach"
	ReachOwnerFile = ReachOwnerDir + "/allow.nft"
	// The table's named objects.
	ReachSiteSet        = "site_uids"
	ReachOwnSet         = "own_ports"
	ReachOwnerAllowSet  = "owner_allow"
	ReachOwnerAnySet    = "owner_any"
	ReachServerTCPSet   = "server_tcp"
	ReachServerUDPSet   = "server_udp"
	ReachMailSet        = "mail_conns"
	ReachGuardCounter   = "port_guard_dropped"
	ReachMailCounter    = "mail_guess_refused"
	ReachRefusedCounter = "reach_refused"
	// ReachMailLimit is the most simultaneous mail sign-in connections one
	// site account may hold to this server.
	ReachMailLimit = 4
)

// ReachServerTCP are the ports of this server's own services every site's
// account may reach over TCP: FTP 21, DNS 53, the web server 80/443 (a site
// calls itself by its public name), the mail sign-in ports. The database
// engines' actual ports are added from the records. Not in it: 25, the
// panel's ports, the database tools' local server, OpenDKIM, postfwd,
// Rspamd, Redis, Memcached, rndc, other sites' ports and anything else.
var ReachServerTCP = []int{21, 53, 80, 110, 143, 443, 465, 587, 993, 995}

// ReachServerUDP: DNS only (Ubuntu's local stub 127.0.0.53 included).
var ReachServerUDP = []int{53}

// ReachMailPorts are the mail sign-in ports the per-account cap counts.
var ReachMailPorts = []int{110, 143, 465, 587, 993, 995}

// ReachSite is one site account: its uid and its programs' recorded ports.
type ReachSite struct {
	UID   int
	Ports []int
}

// ReachInput is what the base file is rendered from.
type ReachInput struct {
	Sites         []ReachSite
	DatabasePorts []int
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
	return out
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

// ReachServerTCPPorts is the server-wide TCP list with the database ports.
func ReachServerTCPPorts(databasePorts []int) []int {
	return sortedPorts(append(append([]int{}, ReachServerTCP...), databasePorts...))
}

// ReachOutputRules are the rules of the table's output chain, in order. The
// order decides (ReachVerdict in the tests walks exactly these lines).
func ReachOutputRules() []string {
	return []string{
		// Not a site's account (root, the web server, the panel, the
		// database engines, ...): this table has nothing to say.
		`meta skuid != @` + ReachSiteSet + ` accept`,
		// The port guard: a SYN-ACK of a site account's socket from a port
		// that is not its own nor one the owner allowed it is dropped, so
		// nothing ever reaches a program that took another's port.
		`tcp flags & (syn | ack) == syn | ack meta skuid . tcp sport != @` + ReachOwnSet + ` meta skuid . tcp sport != @` + ReachOwnerAllowSet + ` counter name "` + ReachGuardCounter + `" drop`,
		// Other servers: untouched.
		`fib daddr type != local accept`,
		// Replies and connections already made.
		`ct state != new accept`,
		`meta skuid . th dport @` + ReachOwnSet + ` accept`,
		`meta skuid . th dport @` + ReachOwnerAllowSet + ` accept`,
		`th dport @` + ReachOwnerAnySet + ` accept`,
		`meta l4proto tcp tcp dport { ` + joinInts(ReachMailPorts) + ` } add @` + ReachMailSet + ` { meta skuid ct count over ` + strconv.Itoa(ReachMailLimit) + ` } counter name "` + ReachMailCounter + `" reject with tcp reset`,
		`meta l4proto tcp tcp dport @` + ReachServerTCPSet + ` accept`,
		`meta l4proto udp udp dport @` + ReachServerUDPSet + ` accept`,
		`meta skuid @` + ReachSiteSet + ` counter name "` + ReachRefusedCounter + `" reject`,
	}
}

// ReachRuleset is the text of ReachFile without CelikPanel's header. Loading
// it is one nft transaction (nft -f is atomic, facts probe Q2e): the table,
// its sets, counters and chain are declared (an existing one is kept with its
// elements, counts and the owner's sets), CelikPanel's own sets and the chain
// are flushed and filled again. So there is no moment without the table or
// its entries while it is loaded again, and the owner's sets (owner_allow,
// owner_any) and the mail cap's live entries are never touched by it.
func ReachRuleset(in ReachInput) string {
	in = in.Normalized()
	t := "inet " + ReachTable
	var b strings.Builder
	b.WriteString(`# CelikPanel: what websites may reach on this server itself (docs/SITE-SANDBOX.md, "The reach table").
# A site's account (its uid) may reach at this server's own addresses only DNS (53), the web
# server (80, 443), the database engines, the mail sign-in ports (110, 143, 465, 587, 993, 995;
# at most ` + strconv.Itoa(ReachMailLimit) + ` at a time), FTP (21), its own programs' ports and what you allow in
# ` + ReachOwnerFile + `. A program of a site never completes a connection on a port that is
# not its own. Other servers are not affected by this table.
# CelikPanel writes this file again when sites or their ports change; your own additions
# belong in ` + ReachOwnerFile + `, which CelikPanel never rewrites.
# Loaded at boot by ` + ReachUnit + `. It works without CelikPanel.
# See it: nft list table ` + t + `
# Load it again: systemctl restart ` + ReachUnit + `
# Remove it: systemctl disable ` + ReachUnit + ` && nft delete table ` + t + `
#
# CelikPanel erisim tablosu: sitelerin hesaplari bu sunucuda yalniz DNS, web sunucusu,
# veritabanlari, posta girisi, FTP, kendi portlari ve sahibin izin verdigi yerlere ulasir.
table ` + t + ` {
	set ` + ReachSiteSet + ` {
		typeof meta skuid
	}
	set ` + ReachOwnSet + ` {
		typeof meta skuid . th dport
	}
	set ` + ReachOwnerAllowSet + ` {
		typeof meta skuid . th dport
	}
	set ` + ReachOwnerAnySet + ` {
		type inet_service
		flags interval
	}
	set ` + ReachServerTCPSet + ` {
		type inet_service
	}
	set ` + ReachServerUDPSet + ` {
		type inet_service
	}
	set ` + ReachMailSet + ` {
		typeof meta skuid
		flags dynamic
	}
	counter ` + ReachGuardCounter + ` {
	}
	counter ` + ReachMailCounter + ` {
	}
	counter ` + ReachRefusedCounter + ` {
	}
	chain output {
		type filter hook output priority filter; policy accept;
	}
}
flush chain ` + t + ` output
flush set ` + t + ` ` + ReachSiteSet + `
flush set ` + t + ` ` + ReachOwnSet + `
flush set ` + t + ` ` + ReachServerTCPSet + `
flush set ` + t + ` ` + ReachServerUDPSet + `
`)
	b.WriteString(ReachElementLines(in))
	b.WriteString(`add element ` + t + ` ` + ReachServerTCPSet + ` { ` + joinInts(ReachServerTCPPorts(in.DatabasePorts)) + ` }
add element ` + t + ` ` + ReachServerUDPSet + ` { ` + joinInts(ReachServerUDP) + ` }
table ` + t + ` {
	chain output {
`)
	for _, rule := range ReachOutputRules() {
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
			own = append(own, strconv.Itoa(s.UID)+" . "+strconv.Itoa(p))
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
// nftables.service: before the network is up.
func ReachUnitText() string {
	return `# CelikPanel: loads what websites may reach on this server (docs/SITE-SANDBOX.md, "The reach table").
# It works without CelikPanel. Removing it: systemctl disable ` + ReachUnit + `
# and nft delete table inet ` + ReachTable + `
[Unit]
Description=CelikPanel: what websites may reach on this server
DefaultDependencies=no
Wants=network-pre.target
Before=network-pre.target shutdown.target
Conflicts=shutdown.target
ConditionPathExists=` + ReachFile + `

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=` + NFT + ` -f ` + ReachFile + `
ExecStart=-/bin/sh -c 'if [ -e ` + ReachOwnerFile + ` ]; then exec ` + NFT + ` -f ` + ReachOwnerFile + `; fi'

[Install]
WantedBy=sysinit.target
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
# The two flush lines make this file the whole list: after the command above, an entry you
# deleted here is gone.
flush set ` + t + ` ` + ReachOwnerAllowSet + `
flush set ` + t + ` ` + ReachOwnerAnySet + `
#
# Example: every website on this server may reach a service of your own on port 9200:
# add element ` + t + ` ` + ReachOwnerAnySet + ` { 9200 }
#
# Example: only the website whose account has uid 1012 (getent passwd 1012 shows which) may
# reach port 9200 here, or listen on it for others (one port per entry, no ranges):
# add element ` + t + ` ` + ReachOwnerAllowSet + ` { 1012 . 9200 }
#
# Sizin eklemeleriniz: CelikPanel bu dosyayi bir kez yazdi, bir daha degistirmez.
# Ornek (tum siteler 9200'e): add element ` + t + ` ` + ReachOwnerAnySet + ` { 9200 }
# Ornek (yalniz uid 1012): add element ` + t + ` ` + ReachOwnerAllowSet + ` { 1012 . 9200 }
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
