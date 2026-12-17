package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The reach table on this server (R4a, 2 Dec 2026; the pure render is
// internal/sitesandbox/reach.go, docs/SITE-SANDBOX.md "The reach table").
//
// What is where:
//   - reachModelPath (the Agent's own record, JSON): every site account the
//     table holds, with its uid and its programs' ports, and the database
//     ports. It is the intent: it is written FIRST, so a step cut after it
//     renders the entry the next time.
//   - sitesandbox.ReachFile: CelikPanel's native file, rendered from the
//     record (D-031: written only while it is CelikPanel's unchanged text; a
//     file the owner changed is kept and used as it is).
//   - sitesandbox.ReachOwnerFile: the server owner's file, created once with
//     comments, never written again.
//   - sitesandbox.ReachUnit: the boot unit (enabled when it is written).
//   - sitesandbox.ReachGuardTimer: the table's own guard (decision D-2),
//     which restarts the boot unit within 30 seconds when the table is gone
//     while the unit is enabled; the SMTP guard has no part in it.
//
// Loading: the base file by itself first (nft -f, one transaction), then the
// owner's file as a second step; a failure of the second step keeps the base
// table and is reported with nft's first line. While a write is in flight the
// earlier loaded table stays in force: nothing is flushed outside one nft
// transaction.
//
// One site's entries: a program's own port is added BEFORE its program
// starts (reachEnsurePorts, from each start path): the record, then the file
// (checked with nft -c before it replaces the earlier one), then the loaded
// table by "add element" lines in one transaction (adding what is there
// already is no error) - the whole table is not loaded again. Entries are
// taken away by loading the whole file again (also one transaction).
//
// Fix round (the two reviews):
//   - The panel's records decide who owns a port (A-B2): giving port P to
//     an account takes every other account's P out in the same write; a
//     port no record names is kept only within reachRecentKeep of the start
//     path that added it, whatever listens there; a port another account's
//     listener holds is refused (A-S6) and skipped by the allocators.
//   - "Loaded" and "turned off for the next boot" are two facts (L-B1):
//     whenever the table is loaded, every start path and sync adds its
//     entries to it, whatever the record or the unit say.
//   - The boot unit's nft steps and the Agent's write-and-load share one
//     lock, reachLockPath (L-M2).
//
// Interruption points, with the lock held for each write-and-load:
// Interruption points (what is on disk, what is loaded, what follows):
//  1. before the record is written: nothing changed; the start fails or the
//     step runs again at the next Panel start.
//  2. after the record, before the file: the record has the entry, the file
//     and the table do not; the program has not started (its start failed
//     with the reason); the next add, removal or the step renders it.
//  3. after the file, before the load: the file has it, the table does not;
//     the next boot, the guard's reload after a flush, or the next step
//     loads it. A program start that got here failed and is started again.
//  4. after the base load, before the owner's file: the base is in force
//     without the owner's latest change (the earlier owner's entries stay
//     loaded: the base file never touches the owner's sets).

var (
	// reachModelPath is the Agent's record of the table's entries.
	reachModelPath = filepath.Join(hostingpath.ServiceMutationStateRoot(), "sandbox", "reach-model.json")
	// reachOwnerDir is swapped by tests.
	reachOwnerDir = sitesandbox.ReachOwnerDir
	reachMu       sync.Mutex
)

// reachModel is the Agent's record.
//
// Fix round fields (an earlier build of this branch's record, which exists
// only in labs, has none of them: they read as absent - false, nil - with no
// migration; its "installed" record then counts as an installation whose
// unit CelikPanel has not enabled yet, which the next step finishes):
// enabled_once (review L-S1) and last_refused (review L-S7); and
// guard_enabled_once (decision D-2): a record of an earlier build of this
// branch reads it as absent, so the next step puts the guard in place and
// starts its timer once - unless the owner turned the table off.
type reachModel struct {
	// Installed: the step put the table on this server (until then a start
	// path only records its entry and adds it to a table that is loaded).
	Installed bool `json:"installed"`
	// EnabledOnce: CelikPanel enabled the boot unit once (written only after
	// "systemctl enable" succeeded). Before that a disabled or missing unit
	// is an unfinished installation the next step finishes; after it, it is
	// the server owner's "off" (review L-S1, L-S2).
	EnabledOnce bool `json:"enabled_once,omitempty"`
	// EnablePending (third fix round, N-S4): this build is about to write the
	// boot unit and enable it for the first time; written BEFORE the unit
	// file, cleared with EnabledOnce. Only with it is a written but disabled
	// unit an unfinished installation (review L-S1); without it (a lost
	// record, an earlier build's) a unit CelikPanel wrote that systemd says
	// is disabled or masked is the server owner's "off".
	EnablePending bool `json:"enable_pending,omitempty"`
	// GuardEnabledOnce: CelikPanel put the table's own guard in place and
	// enabled and started its timer once (decision D-2; written only after
	// that succeeded). After it, a guard file the owner removed is not made
	// again and a timer the owner disabled is not enabled again, except by
	// the administrator's "Turn on again".
	GuardEnabledOnce bool             `json:"guard_enabled_once,omitempty"`
	Sites            []reachModelSite `json:"sites"`
	DatabasePorts    []int            `json:"database_ports"`
	// LastRefused is an earlier build's one slot for a refused start (review
	// L-S7): read only, merged into Refused when the record is read, never
	// written again (third fix round, N-M3).
	LastRefused *transport.ReachRefusedStart `json:"last_refused,omitempty"`
	// Refused (N-M3): ONE note per site account of a program start refused
	// because its entry could not be written; it goes when a later write for
	// that site succeeds, when a sync finds its ports held (a port_held note:
	// when the program is found running with its entry, or nobody else holds
	// the port any more), and with the site.
	Refused []transport.ReachRefusedStart `json:"refused,omitempty"`
	// Unresolved and KeptSetsMissing (third fix round, N-S1): what the last
	// sync found, kept so the read returns them between syncs; a sync that
	// finds them cured writes them empty.
	Unresolved      []string `json:"unresolved,omitempty"`
	KeptSetsMissing string   `json:"kept_sets_missing,omitempty"`
	// Unproven (N-S2): members without their programs' ports, kept likewise.
	Unproven []transport.ReachUnproven `json:"unproven,omitempty"`
	// DNSEngineHeld (fourth fix round, m1): the named resolvers last seen
	// held by the product's DNS engine. They stay UDP only while
	// /etc/resolv.conf still names them and they are still this server's
	// own, so an engine restarting at the moment of a render does not open
	// TCP 53 (a zone transfer) at its address until the next read. An earlier
	// build's record reads it as absent: the next sync fills it.
	DNSEngineHeld []string `json:"dns_engine_held,omitempty"`
	// DNSEngineSeenAt (fifth fix round, M-6): when the DNS engine was last
	// seen holding each kept address (RFC 3339, by address). An address not
	// seen held for reachDNSEngineForget is dropped; one without a time (an
	// earlier build's record, a rebuilt one) gets the time of the next sync.
	DNSEngineSeenAt map[string]string `json:"dns_engine_seen_at,omitempty"`
}

// reachDNSEngineForget (fifth fix round, M-6) is how long an address the DNS
// engine was last seen holding stays UDP only without being seen again.
const reachDNSEngineForget = 24 * time.Hour

// dnsKeptNow are the kept DNS engine addresses still within
// reachDNSEngineForget of the last time the engine was seen holding them.
func (m reachModel) dnsKeptNow(now time.Time) []string {
	out := []string{}
	for _, addr := range m.DNSEngineHeld {
		at, err := time.Parse(time.RFC3339, m.DNSEngineSeenAt[addr])
		if err == nil && now.Sub(at) >= reachDNSEngineForget {
			continue
		}
		out = append(out, addr)
	}
	return out
}

// reachDNSSeenTimes (M-6) are the times kept with held: now for an address
// the engine holds now, or whose earlier time is missing, unreadable or
// ahead of now; the earlier time otherwise.
func reachDNSSeenTimes(held, holdingNow []string, previous map[string]string, now time.Time) map[string]string {
	current := map[string]bool{}
	for _, addr := range reachDNSKeep(reachFacts{DNSUDPOnly: holdingNow}, nil) {
		current[addr] = true
	}
	out := map[string]string{}
	for _, addr := range held {
		at, err := time.Parse(time.RFC3339, previous[addr])
		if current[addr] || err != nil || at.After(now) {
			out[addr] = now.UTC().Format(time.RFC3339)
			continue
		}
		out[addr] = previous[addr]
	}
	return out
}

type reachModelSite struct {
	Account string `json:"account"`
	UID     int    `json:"uid"`
	Ports   []int  `json:"ports"`
	// AddedAt: when a start path added each port (RFC 3339, by port). A step
	// keeps such an entry for reachRecentKeep even when no record names it
	// yet and its program does not listen yet.
	AddedAt map[string]string `json:"added_at,omitempty"`
}

// reachRecentKeep is how long a step keeps a port a start path added that
// no record names yet (a program whose port is recorded after it starts).
const reachRecentKeep = 15 * time.Minute

// reachClock is the time the record is written with (a test seam).
var reachClock = time.Now

// recent: port was added by a start path within reachRecentKeep.
func (s reachModelSite) recent(port int, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, s.AddedAt[strconv.Itoa(port)])
	return err == nil && now.Sub(at) < reachRecentKeep && now.Sub(at) > -reachRecentKeep
}

func (m reachModel) input() sitesandbox.ReachInput {
	in := sitesandbox.ReachInput{DatabasePorts: m.DatabasePorts}
	for _, s := range m.Sites {
		in.Sites = append(in.Sites, sitesandbox.ReachSite{UID: s.UID, Ports: s.Ports})
	}
	f := reachHostFacts()
	in.Resolvers, in.DNSUDPOnly, in.UnprivilegedPortStart, in.UnprivilegedPortKnown = f.Resolvers, reachDNSKeep(f, m.dnsKeptNow(reachClock())), f.UnprivilegedStart, f.UnprivilegedKnown
	in.SynCookiesAlways = f.SynCookiesAlways
	in.PanelPorts, in.LocalPortStart, in.LocalPortKnown = f.PanelPorts, f.LocalPortStart, f.LocalPortKnown
	return in
}

// reachFacts are what the render reads from this host.
type reachFacts struct {
	// Resolvers: the name servers /etc/resolv.conf names (a site asks DNS
	// only at these; review A-S5 b, second boundary review S-2). None named
	// or no file: 127.0.0.1 and ::1, where the resolver library then asks.
	Resolvers []string
	// DNSUDPOnly: the Resolvers that are this server's own address and on
	// which the product's DNS engine listens on 53 (UDP only, S-2).
	DNSUDPOnly []string
	// UnprivilegedStart: the first port an account that is not root may
	// bind (the port guard's exemption below it follows the host; review
	// A-B1); unknown: the kernel's default.
	UnprivilegedStart int
	UnprivilegedKnown bool
	// SynCookiesAlways: net.ipv4.tcp_syncookies is 2 (second boundary
	// review S-1): the table is rendered without the socketless drop and
	// Problems says so. Unknown or any other value: false.
	SynCookiesAlways bool
	// Own: this server's own addresses (its interfaces'; loopback counts
	// by itself), for the kept DNS engine addresses (fourth fix round, m1).
	Own []net.IP
	// PanelPorts (fourth fix round, N4): the panel's configured port, as
	// panel.env (or the unit, or the default) says: closed to sites.
	PanelPorts []int
	// LocalPortStart: the first port of net.ipv4.ip_local_port_range (a
	// closed port at or above it is left out of the chain's stateless first
	// part); unknown: the kernel's default.
	LocalPortStart int
	LocalPortKnown bool
}

// reachHostFacts reads them (a test seam). A value that cannot be read is
// the default said beside it.
var reachHostFacts = func() reachFacts {
	f := reachFacts{}
	// The one resolver reader (11 Dec 2026: moved into sitesandbox, where
	// the address block's condition reads it too; same file, same default).
	f.Resolvers = sitesandbox.HostResolvers(os.ReadFile)
	f.Own = reachOwnAddrs()
	f.DNSUDPOnly = reachDNSEngineHeld(f.Resolvers, reachDNSEngineListeners(), f.Own)
	if raw, err := os.ReadFile("/proc/sys/net/ipv4/ip_unprivileged_port_start"); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil {
			f.UnprivilegedStart, f.UnprivilegedKnown = n, true
		}
	}
	// Read as a file (no new launch).
	if raw, err := os.ReadFile("/proc/sys/net/ipv4/tcp_syncookies"); err == nil {
		f.SynCookiesAlways = strings.TrimSpace(string(raw)) == "2"
	}
	f.PanelPorts = []int{agentPanelPort()}
	// Read as a file, like the two above (no new launch): "32768\t60999".
	if raw, err := os.ReadFile("/proc/sys/net/ipv4/ip_local_port_range"); err == nil {
		f.LocalPortStart, f.LocalPortKnown = parseLocalPortRange(string(raw))
	}
	return f
}

// parseLocalPortRange reads the first port of ip_local_port_range's text.
func parseLocalPortRange(text string) (int, bool) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil || n < 1 || n > 65535 {
		return 0, false
	}
	return n, true
}

// reachDNSEngineAccounts are the accounts the product's DNS engines run as
// on the supported systems: BIND ("bind"; "named" elsewhere) and PowerDNS
// ("pdns").
var reachDNSEngineAccounts = []string{"bind", "named", "pdns"}

// reachDNSEngineListeners are the local addresses on which an account of
// reachDNSEngineAccounts holds a TCP listener on port 53 now (read-only,
// /proc/net/tcp and tcp6).
func reachDNSEngineListeners() []net.IP {
	uids := map[int]bool{}
	for _, name := range reachDNSEngineAccounts {
		if u, err := user.Lookup(name); err == nil {
			if id, err := strconv.Atoi(u.Uid); err == nil {
				uids[id] = true
			}
		}
	}
	out := []net.IP{}
	if len(uids) == 0 {
		return out
	}
	for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			ip, port, uid, ok := parseProcNetLocal(line)
			if ok && port == 53 && uids[uid] {
				out = append(out, ip)
			}
		}
	}
	return out
}

// parseProcNetLocal reads one listening line of /proc/net/tcp{,6}: its
// local address, port and uid. The address is the kernel's hex: IPv4 one
// little-endian word, IPv6 four of them.
func parseProcNetLocal(line string) (net.IP, int, int, bool) {
	fields := strings.Fields(line)
	if len(fields) < 8 || fields[3] != "0A" {
		return nil, 0, 0, false
	}
	addrHex, portHex, ok := strings.Cut(fields[1], ":")
	if !ok || (len(addrHex) != 8 && len(addrHex) != 32) {
		return nil, 0, 0, false
	}
	port, err := strconv.ParseInt(portHex, 16, 32)
	if err != nil {
		return nil, 0, 0, false
	}
	uid, err := strconv.Atoi(fields[7])
	if err != nil {
		return nil, 0, 0, false
	}
	ip := make(net.IP, len(addrHex)/2)
	for word := 0; word < len(addrHex)/8; word++ {
		v, err := strconv.ParseUint(addrHex[word*8:word*8+8], 16, 32)
		if err != nil {
			return nil, 0, 0, false
		}
		ip[word*4], ip[word*4+1], ip[word*4+2], ip[word*4+3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
	}
	return ip, int(port), uid, true
}

// reachOwnAddrs are this server's own addresses (its interfaces').
var reachOwnAddrs = func() []net.IP {
	out := []net.IP{}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return out
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			out = append(out, n.IP)
		}
	}
	return out
}

// reachDNSEngineHeld (second boundary review S-2) are the named resolvers
// that are this server's own address (loopback or an interface's) AND on
// which the product's DNS engine listens on 53 - on that address, or on
// every address (0.0.0.0 for IPv4; :: for both): a site may ask them over
// UDP only, so it cannot ask the engine for a zone transfer (TCP).
func reachDNSEngineHeld(resolvers []string, engine, own []net.IP) []string {
	out := []string{}
	for _, r := range resolvers {
		ip := net.ParseIP(strings.TrimSpace(r))
		if ip == nil {
			continue
		}
		mine := ip.IsLoopback()
		for _, o := range own {
			mine = mine || o.Equal(ip)
		}
		if !mine {
			continue
		}
		for _, e := range engine {
			wildcard := e.IsUnspecified() && (e.To4() == nil || ip.To4() != nil)
			if e.Equal(ip) || wildcard {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// reachDNSKeep (fourth fix round, m1) is what renders UDP only: the named
// resolvers the DNS engine holds now, and those it held when last seen
// (kept) while /etc/resolv.conf still names them and they are still this
// server's own (loopback, or an address of its interfaces). Sorted, each
// once.
func reachDNSKeep(f reachFacts, kept []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(addr string) {
		ip := net.ParseIP(strings.TrimSpace(addr))
		if ip == nil {
			return
		}
		if v4 := ip.To4(); v4 != nil {
			ip = v4
		}
		if s := ip.String(); !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, a := range f.DNSUDPOnly {
		add(a)
	}
	for _, k := range kept {
		ip := net.ParseIP(strings.TrimSpace(k))
		if ip == nil {
			continue
		}
		named := false
		for _, r := range f.Resolvers {
			if rip := net.ParseIP(strings.TrimSpace(r)); rip != nil && rip.Equal(ip) {
				named = true
			}
		}
		mine := ip.IsLoopback()
		for _, o := range f.Own {
			mine = mine || o.Equal(ip)
		}
		if named && mine {
			add(k)
		}
	}
	sort.Strings(out)
	return out
}

// refusedOf is the account's refused-start note, nil when none (N-M3).
func (m *reachModel) refusedOf(account string) *transport.ReachRefusedStart {
	for i := range m.Refused {
		if m.Refused[i].Account == account {
			return &m.Refused[i]
		}
	}
	return nil
}

// setRefused keeps note as its account's one note (an identical earlier
// note keeps its time).
func (m *reachModel) setRefused(note transport.ReachRefusedStart) {
	if old := m.refusedOf(note.Account); old != nil {
		if old.Cause == note.Cause && old.UID == note.UID && fmt.Sprint(old.Ports) == fmt.Sprint(note.Ports) && !old.Stopped {
			note.At = old.At
		}
		*old = note
		return
	}
	m.Refused = append(m.Refused, note)
}

// clearRefused takes the account's note away; true when there was one.
func (m *reachModel) clearRefused(account string) bool {
	kept := m.Refused[:0]
	found := false
	for _, note := range m.Refused {
		if note.Account == account {
			found = true
			continue
		}
		kept = append(kept, note)
	}
	m.Refused = kept
	if len(m.Refused) == 0 {
		m.Refused = nil
	}
	return found
}

// latestRefused is the most recent note (the state's LastRefused, for a
// panel that reads one slot).
func (m reachModel) latestRefused() *transport.ReachRefusedStart {
	var latest *transport.ReachRefusedStart
	for i := range m.Refused {
		if latest == nil || m.Refused[i].At >= latest.At {
			note := m.Refused[i]
			latest = &note
		}
	}
	return latest
}

func (m *reachModel) site(account string) *reachModelSite {
	for i := range m.Sites {
		if m.Sites[i].Account == account {
			return &m.Sites[i]
		}
	}
	return nil
}

// loadReachModel reads the record: no file is an empty record; a file that
// cannot be read is an error, never an empty record (an empty record would
// render a table without every other site's ports).
func loadReachModel() (reachModel, error) {
	m := reachModel{}
	raw, err := os.ReadFile(reachModelPath)
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err == nil {
		err = json.Unmarshal(raw, &m)
	}
	if err != nil {
		return reachModel{}, errReachModelUnreadable{fmt.Errorf("the Agent's record of the reach table (%s) could not be read: %v", reachModelPath, err)}
	}
	// N-M3: an earlier build's one slot becomes its account's note.
	if m.LastRefused != nil {
		if m.refusedOf(m.LastRefused.Account) == nil {
			m.Refused = append(m.Refused, *m.LastRefused)
		}
		m.LastRefused = nil
	}
	return m, nil
}

// errReachModelUnreadable: the record is there but cannot be read.
type errReachModelUnreadable struct{ err error }

func (e errReachModelUnreadable) Error() string { return e.err.Error() }
func (e errReachModelUnreadable) Unwrap() error { return e.err }

// reachModelKeptCopy is where an unreadable record is moved (one copy: a
// later unreadable record replaces it).
func reachModelKeptCopy() string { return reachModelPath + ".unreadable" }

// loadReachModelForWrite is loadReachModel for a step that writes the record
// (third fix round, N-S5): the record is the Agent's own derived state, so an
// unreadable one is moved aside (one kept copy beside it, a journal line
// naming it) and rebuilt in the same call from this server's facts
// (reachRebuildModel); the sync then rebuilds it from the panel's records as
// always. No program start is refused because of it. Called with the lock
// held.
func loadReachModelForWrite() (reachModel, error) {
	m, err := loadReachModel()
	if err == nil {
		return m, nil
	}
	kept := reachModelKeptCopy()
	if moveErr := os.Rename(reachModelPath, kept); moveErr != nil {
		log.Printf("site reach: %v; it could not be moved aside to %s (%v); it is rebuilt and written over", err, kept, moveErr)
	} else {
		log.Printf("site reach: %v; it was moved aside to %s and is rebuilt from this server's file and units (the 15-minute keeps are kept for 15 minutes from now; the last refused start is not known any more)", err, kept)
	}
	m = reachRebuildModel()
	if saveErr := saveReachModel(m); saveErr != nil {
		log.Printf("site reach: the rebuilt record could not be written: %v", saveErr)
	}
	return m, nil
}

// reachRebuildModel derives the record again from this server (N-S5), read
// only: CelikPanel's file holds every site account (site_uids), every
// program's port (own_ports) and the database ports (server_tcp beyond the
// fixed list); an account's name is read by its uid (an account that no
// longer exists is left out: its site is gone). Every port read back is kept
// as if added now (the 15-minute keep), so nothing is narrowed before the
// sync rebuilds the record from the panel's records. "Installed": CelikPanel
// wrote the file (its ledger entry); "enabled once": the unit was written
// and the owner's "off" is read from the server (N-S4); the guard: its timer
// was written. What cannot be derived again: the start paths' real add
// times (replaced by now: wider, never narrower) and the last refused start
// (its line comes back with the next refusal).
func reachRebuildModel() reachModel {
	m := reachModel{}
	path := reachFilePath()
	els, err := reachFileElements(path)
	if err != nil {
		return m
	}
	ledger := readSandboxLedger()
	m.Installed = ledger[path].RenderSHA256 != ""
	m.EnabledOnce = m.Installed && reachUnitLedgered()
	if guard, err := reachGuardFiles(); err == nil {
		m.GuardEnabledOnce = ledger[guard[len(guard)-1].Path].RenderSHA256 != ""
	}
	now := reachClock().UTC().Format(time.RFC3339)
	byUID := map[int]int{}
	for el := range els[sitesandbox.ReachSiteSet] {
		uid, err := strconv.Atoi(el)
		if err != nil || uid < sitesandbox.ReachMinUID {
			continue
		}
		name, err := reachLookupUID(uid)
		if err != nil || name == "" {
			continue
		}
		byUID[uid] = len(m.Sites)
		m.Sites = append(m.Sites, reachModelSite{Account: name, UID: uid, AddedAt: map[string]string{}})
	}
	for el := range els[sitesandbox.ReachOwnSet] {
		u, p, ok := strings.Cut(el, " . ")
		uid, errU := strconv.Atoi(strings.TrimSpace(u))
		port, errP := strconv.Atoi(strings.TrimSpace(p))
		i, known := byUID[uid]
		if !ok || errU != nil || errP != nil || !known {
			continue
		}
		m.Sites[i].Ports = append(m.Sites[i].Ports, port)
		m.Sites[i].AddedAt[strconv.Itoa(port)] = now
	}
	fixed := map[int]bool{}
	for _, p := range sitesandbox.ReachServerTCP {
		fixed[p] = true
	}
	for el := range els[sitesandbox.ReachServerTCPSet] {
		// An earlier file's 21 (fourth fix round, N4: closed now) is no
		// database port either.
		if p, err := strconv.Atoi(el); err == nil && !fixed[p] && !sitesandbox.ReachClosed(p) {
			m.DatabasePorts = append(m.DatabasePorts, p)
		}
	}
	for i := range m.Sites {
		m.Sites[i].Ports = uniqueSortedPorts(m.Sites[i].Ports)
	}
	m.DatabasePorts = uniqueSortedPorts(m.DatabasePorts)
	// Fourth fix round (m1): the file's UDP-only resolvers are what was
	// last seen held by the DNS engine (each render filters them again by
	// resolv.conf and this server's addresses).
	held := []string{}
	for _, set := range []string{sitesandbox.ReachDNSUDPv4Set, sitesandbox.ReachDNSUDPv6Set} {
		for el := range els[set] {
			held = append(held, el)
		}
	}
	m.DNSEngineHeld = reachDNSKeep(reachFacts{DNSUDPOnly: held}, nil)
	return m
}

// reachLookupUID reads an account's name by its uid (a test seam).
var reachLookupUID = func(uid int) (string, error) {
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil {
		return "", err
	}
	return u.Username, nil
}

func saveReachModel(m reachModel) error {
	m.LastRefused = nil // N-M3: never written again (Refused holds the notes)
	sort.Slice(m.Sites, func(i, j int) bool { return m.Sites[i].Account < m.Sites[j].Account })
	sort.Slice(m.Refused, func(i, j int) bool { return m.Refused[i].Account < m.Refused[j].Account })
	for i := range m.Sites {
		m.Sites[i].Ports = uniqueSortedPorts(m.Sites[i].Ports)
	}
	m.DatabasePorts = uniqueSortedPorts(m.DatabasePorts)
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return writePrivateFile(reachModelPath, raw)
}

func uniqueSortedPorts(ports []int) []int {
	seen := map[int]bool{}
	out := []int{}
	for _, p := range ports {
		if p > 0 && p <= 65535 && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Ints(out)
	return out
}

func reachFilePath() string {
	return filepath.Join(sandboxEgressDir, filepath.Base(sitesandbox.ReachFile))
}

func reachOwnerFilePath() string {
	return filepath.Join(reachOwnerDir, filepath.Base(sitesandbox.ReachOwnerFile))
}

func reachNativeFile(model reachModel, recorded string) services.ManagedSiteFile {
	return services.ManagedSiteFile{
		Kind: "sandbox_reach", Path: reachFilePath(), HeaderPrefix: services.ManagedHeaderPrefixHash,
		Body: sitesandbox.ReachRuleset(model.input()), Trigger: transport.SiteFileTriggerCreate, RecordedSHA256: recorded,
	}
}

func reachUnitFile(recorded string) (services.ManagedSiteFile, error) {
	dir, err := sandboxUnitDir()
	if err != nil {
		return services.ManagedSiteFile{}, err
	}
	return services.ManagedSiteFile{
		Kind: "sandbox_reach_unit", Path: filepath.Join(dir, sitesandbox.ReachUnit), HeaderPrefix: services.ManagedHeaderPrefixHash,
		Body: sitesandbox.ReachUnitText(), Trigger: transport.SiteFileTriggerCreate, RecordedSHA256: recorded,
	}, nil
}

// reachNFT runs nft with stdin as its input (a test seam). The launch names
// nft literally, with an empty environment and a one-minute deadline
// (internal/hostcmd's privileged launch list names it).
var reachNFT = func(stdin string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/sbin/nft", args...)
	cmd.Env = []string{}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	return cmd.CombinedOutput()
}

// reachSupported: this server has the nft program.
var reachSupported = func() bool { return sandboxRunner.Exists(sitesandbox.NFT) }

// reachNoTable: nft's answer when the table (or one of its objects) is not
// in the kernel ("No such file or directory", both supported versions).
func reachNoTable(output string) bool {
	return strings.Contains(output, "No such file or directory")
}

// reachLoaded reads whether the table with its rules is loaded (read-only).
// Only nft's "no such table" answer is "not loaded"; any other error is a
// failure with its reason (review L-M1).
var reachLoaded = func() (bool, error) {
	out, err := reachNFT("", "list", "chain", "inet", sitesandbox.ReachTable, "output")
	if err != nil {
		if reachNoTable(string(out)) {
			return false, nil
		}
		return false, fmt.Errorf("nft could not read the reach table: %s", reachFirstLine(out, err))
	}
	return strings.Contains(string(out), "@"+sitesandbox.ReachSiteSet), nil
}

func reachFirstLine(out []byte, err error) string {
	if line := sitesandbox.NFTFirstLine(string(out)); line != "" {
		return line
	}
	return err.Error()
}

// reachApplyLoaded applies element lines to the LOADED table in one nft
// transaction (adding what is there already is no error). The add is
// attempted whatever any record says (review L-B1, L-S6): a table that is
// not in the kernel answers "no such table", which is no failure - the
// file holds the entries for the next load; any other answer is a failure
// with nft's reason (review L-M1).
func reachApplyLoaded(delta string) error {
	if delta == "" {
		return nil
	}
	out, err := reachNFT(delta, "-f", "-")
	if err == nil {
		return nil
	}
	if reachNoTable(string(out)) {
		return nil
	}
	return fmt.Errorf("nft could not change the loaded reach table: %s", reachFirstLine(out, err))
}

// reachApplyOnce is the activation of a write that adds element lines: it
// runs once. When it fails the file is put back and its activation is called
// again to put the earlier state back; for element lines that second call
// must do nothing (nft -f is atomic: the refused lines changed nothing), or
// it would add the entries the write was refused for.
func reachApplyOnce(delta string) func(string) error {
	done := false
	return func(string) error {
		if done {
			return nil
		}
		done = true
		return reachApplyLoaded(delta)
	}
}

// reachLockPath is the lock the boot unit's two nft steps and the Agent's
// write-and-load share (review L-M2), so the unit never loads a file the
// Agent replaced a moment later over the entry the Agent just added.
var reachLockPath = sitesandbox.ReachLockFile

// reachLock takes the Agent's own lock and the shared file lock; the
// returned function releases both. A lock file that cannot be opened is
// said in the journal and the work goes on (the Agent's own lock holds).
func reachLock() func() {
	reachMu.Lock()
	release := reachFileLock(reachLockPath)
	return func() {
		release()
		reachMu.Unlock()
	}
}

// reachListeners are the (uid, port) pairs of the TCP sockets that listen on
// this server now, from /proc/net/tcp and tcp6 (a test seam).
var reachListeners = func() map[[2]int]bool {
	out := map[[2]int]bool{}
	for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			uid, port, ok := parseProcNetListener(scanner.Text())
			if ok {
				out[[2]int{uid, port}] = true
			}
		}
		f.Close()
	}
	return out
}

// parseProcNetListener reads one line of /proc/net/tcp{,6}: a listening
// socket's uid and local port.
func parseProcNetListener(line string) (int, int, bool) {
	fields := strings.Fields(line)
	if len(fields) < 8 || fields[3] != "0A" {
		return 0, 0, false
	}
	_, portHex, ok := strings.Cut(fields[1], ":")
	if !ok {
		return 0, 0, false
	}
	port, err := strconv.ParseInt(portHex, 16, 32)
	if err != nil {
		return 0, 0, false
	}
	uid, err := strconv.Atoi(fields[7])
	if err != nil {
		return 0, 0, false
	}
	return uid, int(port), true
}

// reachEngineAccounts are the system accounts the database engines run as:
// what they listen on is a database port even where no record names it yet.
var reachEngineAccounts = []string{"mysql", "postgres"}

func reachEnginePorts(listeners map[[2]int]bool) []int {
	uids := map[int]bool{}
	for _, name := range reachEngineAccounts {
		if u, err := user.Lookup(name); err == nil {
			if id, err := strconv.Atoi(u.Uid); err == nil {
				uids[id] = true
			}
		}
	}
	out := []int{}
	for pair := range listeners {
		if uids[pair[0]] {
			out = append(out, pair[1])
		}
	}
	return out
}

// errReachFileKept: the server's owner changed CelikPanel's file.
type errReachFileKept struct{ path, pending string }

func (e errReachFileKept) Error() string {
	return fmt.Sprintf("%s was changed on this server and CelikPanel does not overwrite it; CelikPanel's text is in %s. The server owner puts it in place (cp %s %s) or adds the entry to the file, then presses Try again", e.path, e.pending, e.pending, e.path)
}

// reachWriteFile writes CelikPanel's file from the record. load, when set,
// runs after the file is in place; if it fails the earlier file is put back
// (the loaded table is then the earlier one too: nft -f is atomic).
func reachWriteFile(model reachModel, load func(path string) error) error {
	if err := os.MkdirAll(sandboxEgressDir, 0o755); err != nil {
		return fmt.Errorf("the sandbox folder %s: %v", sandboxEgressDir, err)
	}
	path := reachFilePath()
	f := reachNativeFile(model, readSandboxLedger()[path].RenderSHA256)
	check := func() error {
		if out, err := reachNFT("", "--check", "-f", path); err != nil {
			return fmt.Errorf("nft refused %s: %s", path, sitesandbox.NFTFirstLine(string(out)))
		}
		return nil
	}
	activate := func() error {
		if load == nil {
			return nil
		}
		return load(path)
	}
	result, err := services.ApplyManagedSiteFile(f, check, activate)
	if err != nil {
		return fmt.Errorf("%s: %v", path, err)
	}
	switch result.Outcome {
	case transport.SiteFileOutcomeWritten, transport.SiteFileOutcomeRecreated, transport.SiteFileOutcomeTaken:
		if err := setSandboxLedgerEntry(path, f.Kind, result.RenderSHA256); err != nil {
			log.Printf("site reach: record the file: %v", err)
		}
		reachTightenMode(path)
		return nil
	case transport.SiteFileOutcomeUnchanged:
		reachTightenMode(path)
		if readSandboxLedger()[path].RenderSHA256 != result.RenderSHA256 {
			if err := setSandboxLedgerEntry(path, f.Kind, result.RenderSHA256); err != nil {
				log.Printf("site reach: record the file: %v", err)
			}
		}
		// The same text: what is loaded may still lack it (the table was
		// flushed and not loaded again yet).
		return activate()
	case transport.SiteFileOutcomeKept:
		return errReachFileKept{path: path, pending: result.PendingPath}
	default:
		detail := strings.TrimSpace(result.Reason + " " + result.Detail)
		return fmt.Errorf("%s could not be written (%s): %s", path, result.Outcome, detail)
	}
}

// reachTightenMode keeps CelikPanel's own file readable by root alone (it
// names every site's account and ports; a file an earlier build of this
// branch wrote was 0644). A file the owner changed is never touched here.
func reachTightenMode(path string) {
	if info, err := os.Stat(path); err == nil && info.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(path, 0o600); err != nil {
			log.Printf("site reach: %s: %v", path, err)
		}
	}
}

// reachLoadBase loads CelikPanel's file (one transaction).
func reachLoadBase(path string) error {
	if out, err := reachNFT("", "-f", path); err != nil {
		return fmt.Errorf("nft could not load %s: %s", path, sitesandbox.NFTFirstLine(string(out)))
	}
	return nil
}

// reachLoadOwner loads the owner's file as the second step; "" when it is
// absent or loaded, else nft's first line.
func reachLoadOwner() string {
	path := reachOwnerFilePath()
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	if out, err := reachNFT("", "-f", path); err != nil {
		line := sitesandbox.NFTFirstLine(string(out))
		if line == "" {
			line = err.Error()
		}
		return line
	}
	return ""
}

// reachEnsureOwnerFile creates the owner's file once; an existing one (any
// content, any mode) is never touched. Round 5c (M-b): it is created
// readable by root alone, so a customer cannot read which accounts hold
// entries.
func reachEnsureOwnerFile() error {
	if err := os.MkdirAll(reachOwnerDir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(reachOwnerFilePath(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := f.WriteString(sitesandbox.ReachOwnerTemplate()); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// reachEnsureUnit writes the boot unit (a new text of a later release too)
// and, until CelikPanel enabled it once, enables it; model.EnabledOnce is
// set only after "systemctl enable" succeeded (review L-S1). It is called
// only when the owner has not turned the table off (reachOffReason).
//
// The table's own guard (decision D-2) is written beside it - its fixed
// script, its oneshot unit and its timer, D-031 managed files like the unit
// (a file the owner changed is kept and used as it is) - and its timer is
// enabled and started once (model.GuardEnabledOnce, set only after that
// succeeded). After that a guard file the owner removed is not made again
// and a timer the owner disabled stays disabled; the administrator's "Turn
// on again" clears both marks.
func reachEnsureUnit(model *reachModel) error {
	f, err := reachUnitFile("")
	if err != nil {
		return err
	}
	if !model.EnabledOnce && !model.EnablePending {
		// Third fix round (N-S4): said before the unit is written, so a step
		// cut between the write and the enable is not read as the owner's "off".
		model.EnablePending = true
		if err := saveReachModel(*model); err != nil {
			return fmt.Errorf("the reach table's record could not be written: %v", err)
		}
	}
	guard, err := reachGuardFiles()
	if err != nil {
		return err
	}
	reload := false
	files := []services.ManagedSiteFile{f}
	for _, g := range guard {
		if model.GuardEnabledOnce {
			if _, err := os.Lstat(g.Path); errors.Is(err, os.ErrNotExist) {
				log.Printf("site reach: %s was removed on this server after CelikPanel put the guard in place; it is not made again (Turn on again does)", g.Path)
				continue
			}
		}
		files = append(files, g.managed(""))
	}
	for _, file := range files {
		path := file.Path
		file.RecordedSHA256 = readSandboxLedger()[path].RenderSHA256
		result, err := services.ApplyManagedSiteFile(file, nil, nil)
		if err != nil {
			return fmt.Errorf("%s: %v", path, err)
		}
		switch result.Outcome {
		case transport.SiteFileOutcomeWritten, transport.SiteFileOutcomeRecreated, transport.SiteFileOutcomeTaken:
			if err := setSandboxLedgerEntry(path, file.Kind, result.RenderSHA256); err != nil {
				log.Printf("site reach: record %s: %v", path, err)
			}
			reload = reload || strings.HasSuffix(path, ".service") || strings.HasSuffix(path, ".timer")
		case transport.SiteFileOutcomeUnchanged:
			if readSandboxLedger()[path].RenderSHA256 != result.RenderSHA256 {
				if err := setSandboxLedgerEntry(path, file.Kind, result.RenderSHA256); err != nil {
					log.Printf("site reach: record %s: %v", path, err)
				}
			}
		case transport.SiteFileOutcomeKept:
			log.Printf("site reach: %s was changed on this server and is kept (%s); CelikPanel's text is in %s", path, result.State, result.PendingPath)
		default:
			return fmt.Errorf("%s could not be written (%s %s): %s", path, result.Outcome, result.Reason, result.Detail)
		}
	}
	if reload {
		if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out)))
		}
	}
	if !model.EnabledOnce {
		if out, err := appUnitSystemctl(systemctlArgs("enable", sitesandbox.ReachUnit)...); err != nil {
			return fmt.Errorf("systemctl enable %s: %v: %s", sitesandbox.ReachUnit, err, strings.TrimSpace(string(out)))
		}
		model.EnabledOnce = true
	}
	model.EnablePending = false
	if !model.GuardEnabledOnce {
		if out, err := appUnitSystemctl(systemctlArgs("enable", "--now", sitesandbox.ReachGuardTimer)...); err != nil {
			return fmt.Errorf("systemctl enable --now %s: %v: %s", sitesandbox.ReachGuardTimer, err, strings.TrimSpace(string(out)))
		}
		model.GuardEnabledOnce = true
	}
	return nil
}

// reachGuardFiles are the table's own guard (decision D-2): its fixed
// script beside CelikPanel's file, its oneshot unit and its timer.
func reachGuardFiles() ([]sandboxNativeFile, error) {
	dir, err := sandboxUnitDir()
	if err != nil {
		return nil, err
	}
	return []sandboxNativeFile{
		{Kind: "sandbox_reach_guard", Path: filepath.Join(sandboxEgressDir, filepath.Base(sitesandbox.ReachGuardScript)), Body: sitesandbox.ReachGuardScriptText()},
		{Kind: "sandbox_reach_guard_unit", Path: filepath.Join(dir, sitesandbox.ReachGuardUnit), Body: sitesandbox.ReachGuardServiceText()},
		{Kind: "sandbox_reach_guard_timer", Path: filepath.Join(dir, sitesandbox.ReachGuardTimer), Body: sitesandbox.ReachGuardTimerText()},
	}, nil
}

// reachUnitPresent: the boot unit's file is on this server (a test reads
// the test folder through reachUnitFile).
func reachUnitPresent() bool {
	f, err := reachUnitFile("")
	if err != nil {
		return false
	}
	_, err = os.Lstat(f.Path)
	return err == nil
}

// reachUnitLedgered: the native-file ledger says CelikPanel wrote the boot
// unit's file on this server (third fix round, N-S4). The ledger is not the
// reach record: it survives the record's loss.
func reachUnitLedgered() bool {
	f, err := reachUnitFile("")
	if err != nil {
		return false
	}
	return readSandboxLedger()[f.Path].RenderSHA256 != ""
}

// reachOffReason is how the server's owner turned the table off for the
// next boot: "" when not. Only after CelikPanel enabled the unit once
// (review L-S1): before that a disabled or missing unit is an unfinished
// installation. After it, a unit file that is gone is the owner's "off"
// too (review L-S2): nothing is recreated without the administrator's press.
//
// Third fix round (N-S4): the server's facts decide as well, whatever the
// record says or lacks (a lost record, an earlier build's): when the boot
// unit's ledger entry says CelikPanel wrote its file, a file that is gone,
// or one systemd says is disabled or masked, is the owner's "off" - unless
// this build's own record says its first enable is still pending.
func reachOffReason(model reachModel) string {
	recorded := model.Installed && model.EnabledOnce
	ours := !model.EnablePending && reachUnitLedgered()
	if !recorded && !ours {
		return ""
	}
	off := ""
	if !reachUnitPresent() {
		off = transport.ReachOffUnitRemoved
	} else {
		out, _ := appUnitSystemctl(systemctlArgs("is-enabled", sitesandbox.ReachUnit)...)
		switch strings.TrimSpace(string(out)) {
		case "disabled", "masked", "masked-runtime":
			off = transport.ReachOffDisabled
		}
	}
	// N-M6: off with the unit or the guard's timer masked is a state of its
	// own: Turn on again cannot enable a masked unit.
	if off != "" && len(reachMaskedUnits()) > 0 {
		off = transport.ReachOffMasked
	}
	return off
}

// reachGuardTimerOff is systemd's word for the guard's timer when it is not
// enabled on this server ("disabled", "masked", "not-found"...), "" when it
// is (third fix round, N-M8). Any other answer (systemd could not say) is ""
// too: the line then keeps its usual words.
func reachGuardTimerOff() string {
	out, _ := appUnitSystemctl(systemctlArgs("is-enabled", sitesandbox.ReachGuardTimer)...)
	switch word := strings.TrimSpace(string(out)); word {
	case "disabled", "masked", "masked-runtime", "not-found", "linked", "linked-runtime", "indirect":
		return word
	default:
		return ""
	}
}

// reachMaskedUnits names the reach table's units systemd says are masked on
// this server (third fix round, N-M6): the boot unit and the guard's timer.
func reachMaskedUnits() []string {
	var masked []string
	for _, unit := range []string{sitesandbox.ReachUnit, sitesandbox.ReachGuardTimer} {
		out, _ := appUnitSystemctl(systemctlArgs("is-enabled", unit)...)
		switch strings.TrimSpace(string(out)) {
		case "masked", "masked-runtime":
			masked = append(masked, unit)
		}
	}
	return masked
}

// reachAccount is a site's account as a start path knows it.
type reachAccount struct {
	Name string
	UID  int
}

// reachEnsurePorts puts a site account's ports in the table BEFORE its
// program starts. An error is the program's start failing with that reason:
// never a program that starts and silently cannot be reached. A server
// without nft, or where the table is not installed yet, only records it.
// (A seam: the Agent's other tests replace it, TestMain.)
var reachEnsurePorts = reachEnsurePortsOnHost

func reachEnsurePortsOnHost(account reachAccount, ports ...int) error {
	if account.UID < sitesandbox.ReachMinUID || account.Name == "" {
		err := fmt.Errorf("the site's account %q (uid %d) cannot be put in the reach table", account.Name, account.UID)
		log.Printf("site reach: %v", err)
		return errReachEntryRefused{detail: err}
	}
	ports = uniqueSortedPorts(ports)
	unlock := reachLock()
	defer unlock()
	model, err := loadReachModelForWrite()
	if err != nil {
		log.Printf("site reach: %s: the program's entry was not written: %v", account.Name, err)
		return errReachEntryRefused{detail: err}
	}
	refuse := func(cause string, err error) error {
		reachNoteRefused(&model, account, ports, cause, err)
		if cause == transport.ReachCausePortHeld {
			// Words a customer may read: the holder's kind, never a name.
			return err
		}
		log.Printf("site reach: %s: the program's entry was not written (%s): %v", account.Name, cause, err)
		return errReachEntryRefused{detail: err}
	}
	// Fifth fix round (S-3): a closed port (a service of this server's, or
	// the panel's configured port) is never a program's own, whatever its
	// record says - the port-taken words with the holder "a system service"
	// (1924 kept for a site recorded on it from before).
	panel := agentPanelPort()
	for _, p := range ports {
		if !sitesandbox.ReachOwnPortWritten(p, panel) {
			return refuse(transport.ReachCausePortHeld, errReachPortHeld{port: p, holder: transport.ReachHolderService})
		}
	}
	// A port another account's program listens on is not given (review
	// A-S6): who acts is the site's owner (another port) or the
	// administrator (free it).
	if reachSupported() {
		listeners := reachListeners()
		for _, p := range ports {
			for pair := range listeners {
				if pair[1] == p && pair[0] != account.UID {
					return refuse(transport.ReachCausePortHeld, errReachPortHeld{port: p, holder: reachHolderKind(pair[0], model)})
				}
			}
		}
	}
	// Fourth fix round (N-M11, with the sync's M-4 rule): a port the
	// Agent's record gives to another site's account stays that account's -
	// the earlier record keeps a port two records name (the sync gives it to
	// the account its previous record gave it to, else the lowest site id).
	// A start never takes it, so the two do not flip back and forth: it is
	// refused with the port-taken words. (The same uid under an earlier name
	// is this account.)
	for _, p := range ports {
		for _, other := range model.Sites {
			if other.Account != account.Name && other.UID != account.UID && containsReachPort(other.Ports, p) {
				return refuse(transport.ReachCausePortHeld, errReachPortHeld{port: p, holder: transport.ReachHolderSite})
			}
		}
	}
	site := model.site(account.Name)
	if site == nil {
		model.Sites = append(model.Sites, reachModelSite{Account: account.Name, UID: account.UID})
		site = &model.Sites[len(model.Sites)-1]
	}
	if site.UID != account.UID {
		// The account was made again with another uid: the record follows.
		site.UID, site.Ports, site.AddedAt = account.UID, nil, nil
	}
	site.Ports = uniqueSortedPorts(append(site.Ports, ports...))
	if site.AddedAt == nil {
		site.AddedAt = map[string]string{}
	}
	for _, p := range ports {
		site.AddedAt[strconv.Itoa(p)] = reachClock().UTC().Format(time.RFC3339)
	}
	// One port, one account in a write (review A-B2 point 2): every other
	// account's entry for these ports leaves in the same transaction. Since
	// N-M11 the record names no other site's account for them (refused
	// above); what is left is an entry of the same uid under an earlier name.
	delta := sitesandbox.ReachElementLines(sitesandbox.ReachInput{Sites: []sitesandbox.ReachSite{{UID: account.UID, Ports: ports}}, PanelPorts: []int{panel}})
	delta += reachTakeFromOthers(&model, account.Name, ports)
	if err := saveReachModel(model); err != nil {
		return refuse(transport.ReachCauseRecord, fmt.Errorf("the reach table's record could not be written: %v", err))
	}
	if !reachSupported() {
		return nil
	}
	apply := reachApplyOnce(delta)
	switch {
	case !model.Installed:
		// Not installed by the step yet: a table that is loaded anyway (a
		// step cut between its load and its record) gets the entry
		// (review L-B1, L-S6).
		err = apply("")
	case reachOffReason(model) != "":
		// Turned off for the next boot: the file keeps up; a table that is
		// still loaded gets the entry (review L-B1).
		reachWriteWhileOff(model)
		err = apply("")
	default:
		err = reachWriteFile(model, apply)
		var kept errReachFileKept
		if errors.As(err, &kept) {
			switch {
			case len(ports) == 0:
				// Membership only narrows a site: the loaded table gets it
				// whatever the owner's version of the file says (A-S1).
				err = apply("")
			case reachFileHolds(kept.path, account.UID, ports):
				// The owner's version already holds every entry.
				err = apply("")
			default:
				return refuse(transport.ReachCauseKeptFile, err)
			}
		}
	}
	if err != nil {
		cause := transport.ReachCauseSet
		if !strings.Contains(err.Error(), "nft could not change the loaded reach table") {
			cause = transport.ReachCauseRecord
		}
		return refuse(cause, err)
	}
	if model.clearRefused(account.Name) {
		if err := saveReachModel(model); err != nil {
			log.Printf("site reach: clear the last refused start: %v", err)
		}
	}
	return nil
}

// errReachEntryRefused is what the caller of a refused start reads (review
// L-M9): its words may reach a customer (the hosting screen shows the
// Agent's error to whoever pressed Start; a service app's step shows its
// message), so they are one fixed sentence - no path, no table name, no
// command. The Agent's own words are in the record's last refused start
// (the administrator's line in Problems) and in the journal.
type errReachEntryRefused struct{ detail error }

func (e errReachEntryRefused) Error() string { return reachEntryRefusedSentence }
func (e errReachEntryRefused) Unwrap() error { return e.detail }

const reachEntryRefusedSentence = "CelikPanel could not give this program its port on this server, so it was not started; the server's administrator has been shown why in Monitoring"

// errReachPortHeld: another account's program listens on the port, or
// another site's account holds it in the record (fourth fix round, N-M11).
// holder is the holder's KIND as a code (transport.ReachHolder*), never
// another customer's name.
type errReachPortHeld struct {
	port   int
	holder string
}

func (e errReachPortHeld) Error() string {
	return fmt.Sprintf("port %d is in use by %s on this server, so it was not given to this program; the site's owner chooses another port, or the administrator frees that one", e.port, reachHolderWords[e.holder])
}

// reachHolderWords are the journal's (and an earlier panel's) words for a
// holder kind.
var reachHolderWords = map[string]string{
	transport.ReachHolderRoot:    "the system administrator's account (root)",
	transport.ReachHolderService: "a system service",
	transport.ReachHolderSite:    "another website's program",
	transport.ReachHolderAccount: "another account's program",
}

// reachHolderKind names the KIND of account that holds a port, never
// another customer's name (the words may reach a customer).
func reachHolderKind(uid int, model reachModel) string {
	switch {
	case uid == 0:
		return transport.ReachHolderRoot
	case uid < sitesandbox.ReachMinUID:
		return transport.ReachHolderService
	}
	for _, s := range model.Sites {
		if s.UID == uid {
			return transport.ReachHolderSite
		}
	}
	return transport.ReachHolderAccount
}

// reachRefusalResult is what a refused Node.js start answers the Panel
// (fourth fix round, N-M7): the reason code, the held port and its holder's
// kind as codes the panel's texts translate; Detail keeps the English words
// for an earlier panel and the journal.
func reachRefusalResult(err error) *transport.NodeSandboxResult {
	result := &transport.NodeSandboxResult{Reason: "reach_entry", Detail: err.Error()}
	var held errReachPortHeld
	if errors.As(err, &held) {
		result.Port, result.Holder = held.port, held.holder
	}
	return result
}

// containsReachPort: port is one of ports.
func containsReachPort(ports []int, port int) bool {
	for _, p := range ports {
		if p == port {
			return true
		}
	}
	return false
}

// reachTakeFromOthers takes ports out of every other account's entries in
// the record and returns the element lines that take them out of the
// loaded table in the same transaction ("add" before "delete": deleting an
// element that is not loaded would refuse the whole transaction).
func reachTakeFromOthers(model *reachModel, account string, ports []int) string {
	give := map[int]bool{}
	for _, p := range ports {
		give[p] = true
	}
	t := "inet " + sitesandbox.ReachTable + " " + sitesandbox.ReachOwnSet
	ownUID := -1
	if own := model.site(account); own != nil {
		ownUID = own.UID
	}
	var b strings.Builder
	for i := range model.Sites {
		s := &model.Sites[i]
		if s.Account == account {
			continue
		}
		kept := []int{}
		for _, p := range s.Ports {
			if give[p] && s.UID == ownUID {
				// The same uid under an earlier name (N-M11): its element is
				// the one just added; it leaves the record only.
				delete(s.AddedAt, strconv.Itoa(p))
				continue
			}
			if give[p] && s.UID >= sitesandbox.ReachMinUID {
				el := strconv.Itoa(s.UID) + " . " + strconv.Itoa(p)
				b.WriteString("add element " + t + " { " + el + " }\ndelete element " + t + " { " + el + " }\n")
				delete(s.AddedAt, strconv.Itoa(p))
				continue
			}
			kept = append(kept, p)
		}
		s.Ports = kept
	}
	return b.String()
}

// reachNoteRefused keeps the refused start as the site's one note in the
// record (review L-S7; third fix round N-M3: one per site); the panel shows
// it to the administrator until a later write for that site succeeds.
func reachNoteRefused(model *reachModel, account reachAccount, ports []int, cause string, err error) {
	model.setRefused(transport.ReachRefusedStart{Account: account.Name, UID: account.UID, Ports: ports, Cause: cause,
		Detail: sitesandbox.NFTFirstLine(err.Error()), At: reachClock().UTC().Format(time.RFC3339)})
	if err := saveReachModel(*model); err != nil {
		log.Printf("site reach: keep the refused start: %v", err)
	}
}

// reachMarkStopped: the program whose entry failed was to stay stopped,
// and its unit was written anyway (review L-S5).
func reachMarkStopped(account string) {
	unlock := reachLock()
	defer unlock()
	model, err := loadReachModelForWrite()
	note := model.refusedOf(account)
	if err != nil || note == nil {
		return
	}
	note.Stopped = true
	if err := saveReachModel(model); err != nil {
		log.Printf("site reach: keep the refused start: %v", err)
	}
}

// reachEnsureRunAsStopped is reachEnsureRunAs for a unit that is written to
// stay stopped (KeepStopped, NoStart; the security emergency's put-back):
// the entry is attempted, its failure is kept for the administrator's line
// and never refuses the write (review L-S5).
func reachEnsureRunAsStopped(name string, ports ...int) {
	if err := reachEnsureRunAs(name, ports...); err != nil {
		log.Printf("site reach: %s: the entry of a program that stays stopped was not written: %v", name, err)
		reachMarkStopped(name)
	}
}

// reachWriteWhileOff keeps the file current while the server's owner has
// turned the table off, without loading it: the table they turn on again
// then holds every port given meanwhile, so no program is refused for an
// entry that was not written. A failure only goes to the journal.
func reachWriteWhileOff(model reachModel) {
	if err := reachWriteFile(model, nil); err != nil {
		log.Printf("site reach: the table is turned off; its file was not brought up to date: %v", err)
	}
}

var reachElementLineRE = regexp.MustCompile(`^\s*add element inet ` + sitesandbox.ReachTable + ` ([a-z_0-9]+) \{ ([^}]*) \}\s*$`)

// reachFileElements reads the "add element" lines of a reach file exactly
// (review L-M3): set name -> its elements as written ("1012", "1012 . 3001",
// "5432"). Elements written another way (inside a set's declaration) are
// not read: a file the owner rewrote so is then said not to hold them, and
// the start is refused with that reason rather than guessed.
func reachFileElements(path string) (map[string]map[string]bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		m := reachElementLineRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if out[m[1]] == nil {
			out[m[1]] = map[string]bool{}
		}
		for _, el := range strings.Split(m[2], ",") {
			out[m[1]][strings.Join(strings.Fields(el), " ")] = true
		}
	}
	return out, nil
}

// reachFileHolds: the file names the account in site_uids and every
// "uid . port" entry in own_ports, exactly (the owner's kept version).
func reachFileHolds(path string, uid int, ports []int) bool {
	els, err := reachFileElements(path)
	if err != nil || !els[sitesandbox.ReachSiteSet][strconv.Itoa(uid)] {
		return false
	}
	panel := agentPanelPort()
	for _, p := range ports {
		// A closed port is never written (fifth fix round, S-3).
		if sitesandbox.ReachOwnPortWritten(p, panel) && !els[sitesandbox.ReachOwnSet][strconv.Itoa(uid)+" . "+strconv.Itoa(p)] {
			return false
		}
	}
	return true
}

// reachAddDatabasePorts opens a database engine's new port to sites BEFORE
// the engine listens there (a PostgreSQL cluster made or moved,
// pg_clusters.go); an error stops that change with its reason. The earlier
// port stays in the list until the next step (harmless: nothing else of a
// site's can listen there). A seam like reachEnsurePorts.
var reachAddDatabasePorts = reachAddDatabasePortsOnHost

func reachAddDatabasePortsOnHost(ports ...int) error {
	unlock := reachLock()
	defer unlock()
	model, err := loadReachModelForWrite()
	if err != nil {
		return err
	}
	model.DatabasePorts = uniqueSortedPorts(append(model.DatabasePorts, ports...))
	if err := saveReachModel(model); err != nil {
		return fmt.Errorf("the reach table's record could not be written: %v", err)
	}
	valid := uniqueSortedPorts(ports)
	if !reachSupported() || len(valid) == 0 {
		return nil
	}
	parts := make([]string, len(valid))
	for i, p := range valid {
		parts[i] = strconv.Itoa(p)
	}
	delta := "add element inet " + sitesandbox.ReachTable + " " + sitesandbox.ReachServerTCPSet + " { " + strings.Join(parts, ", ") + " }\n"
	apply := reachApplyOnce(delta)
	switch {
	case !model.Installed:
		return apply("")
	case reachOffReason(model) != "":
		reachWriteWhileOff(model)
		return apply("")
	}
	err = reachWriteFile(model, apply)
	var kept errReachFileKept
	if errors.As(err, &kept) {
		// The owner's version of the file: it must hold the port already
		// (review L-M4), else the change stops with the reason.
		els, readErr := reachFileElements(kept.path)
		for _, p := range valid {
			if readErr != nil || !els[sitesandbox.ReachServerTCPSet][strconv.Itoa(p)] {
				return err
			}
		}
		return apply("")
	}
	return err
}

// reachSiteAccount puts a new site's account in the table, or takes a
// deleted one out with its ports (site_rpc.go's CreateSite, right after the
// account is made, its rollback, and DeleteSite).
//
// Second fix round (M-8): an add that fails while the table is on (put in
// place and not turned off by the server's owner; or when the record cannot
// be read to tell) is an error, and CreateSite refuses the site: its code
// would otherwise run unlimited. When the table is off or not installed the
// site is made as before (the record, or the next step, holds the entry).
func reachSiteAccount(username string, remove bool) error {
	if remove {
		return reachForgetPorts(username, true)
	}
	account, err := reachLookupName(username)
	if err == nil {
		if account.UID < sitesandbox.ReachMinUID {
			return nil
		}
		err = reachEnsurePorts(account)
	}
	if err == nil {
		return nil
	}
	if !reachSupported() {
		log.Printf("site reach: %s: this server has no nft; nothing limits websites' reach here: %v", username, err)
		return nil
	}
	if model, loadErr := loadReachModel(); loadErr == nil && (!model.Installed || reachOffReason(model) != "") {
		log.Printf("site reach: %s: the reach table is not on; the site is made and its account gets its entry with the table: %v", username, err)
		return nil
	}
	return err
}

// reachLookupName reads an account's uid (a test seam). An account that does
// not exist keeps os/user's UnknownUserError (syncReach reads it).
var reachLookupName = reachLookupNameOnHost

func reachLookupNameOnHost(name string) (reachAccount, error) {
	u, err := user.Lookup(name)
	if err != nil {
		return reachAccount{}, fmt.Errorf("the account %s could not be read: %w", name, err)
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return reachAccount{}, fmt.Errorf("the account %s has no numeric uid", name)
	}
	return reachAccount{Name: name, UID: uid}, nil
}

// reachEnsureRunAs is reachEnsurePorts for a program that runs as the named
// account (a Node.js site's unit, sandboxed or not): an account that is not
// a site's (the shared web account, uid below 1000) is not in the table and
// needs no entry.
func reachEnsureRunAs(name string, ports ...int) error {
	if name == "" {
		return nil
	}
	account, err := reachLookupName(name)
	if err != nil {
		return err
	}
	if account.UID < sitesandbox.ReachMinUID {
		return nil
	}
	return reachEnsurePorts(account, ports...)
}

// reachForgetPorts takes ports of a site account out after its program is
// gone (all of them, and the account itself, when ports is empty and all is
// set). A port a listener of that account still holds keeps its entry only
// within reachRecentKeep of the start path that added it (review A-B2: a
// listener alone never keeps a freed port). Failing leaves a wider entry,
// never a narrower one. (A seam like reachEnsurePorts.)
var reachForgetPorts = reachForgetPortsOnHost

func reachForgetPortsOnHost(accountName string, all bool, ports ...int) error {
	unlock := reachLock()
	defer unlock()
	model, err := loadReachModelForWrite()
	if err != nil {
		return err
	}
	site := model.site(accountName)
	if site == nil {
		return nil
	}
	listeners := reachListeners()
	now := reachClock()
	drop := map[int]bool{}
	for _, p := range ports {
		drop[p] = true
	}
	kept := []int{}
	for _, p := range site.Ports {
		if (all || drop[p]) && !(listeners[[2]int{site.UID, p}] && site.recent(p, now)) {
			delete(site.AddedAt, strconv.Itoa(p))
			continue
		}
		kept = append(kept, p)
	}
	if all {
		// N-M3: the site's refused-start note goes with it.
		model.clearRefused(accountName)
	}
	if all && len(kept) == 0 {
		sites := model.Sites[:0]
		for _, s := range model.Sites {
			if s.Account != accountName {
				sites = append(sites, s)
			}
		}
		model.Sites = sites
	} else {
		site.Ports = kept
	}
	if err := saveReachModel(model); err != nil {
		return err
	}
	if !model.Installed || !reachSupported() {
		return nil
	}
	if reachOffReason(model) != "" {
		// Removing follows the records as before: the file keeps up, the
		// table the owner keeps loaded is not loaded again.
		reachWriteWhileOff(model)
		return nil
	}
	return reachWriteFile(model, func(path string) error {
		loaded, err := reachLoaded()
		if err != nil || !loaded {
			return err
		}
		return reachLoadBase(path)
	})
}

// reachLookupSite resolves a site's account from the Panel's record (a test
// seam): the same proof as a site's programs (name from the domain, home
// exactly the site's).
var reachLookupSite = func(site transport.ReachSiteRecord) (reachAccount, error) {
	account, err := serviceAppLookupAccount(transport.ServiceAppTarget{SubscriptionID: site.SubscriptionID, DomainID: site.DomainID, Domain: site.Domain})
	if err != nil {
		return reachAccount{}, err
	}
	return reachAccount{Name: account.Name, UID: account.UID}, nil
}

var reachNow = func() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// syncReach rebuilds the record from the Panel's records and, when the table
// is installed or install is asked, writes and loads it.
//   - Membership rests on the account lookup alone (review A-S1: it only
//     narrows what a site may do); its programs' ports need the full proof
//     (the account's home is the site's). Every site that fails either is
//     named (Unresolved), with ports or without.
//   - A port no record names is kept only when a start path added it within
//     reachRecentKeep AND no other site's record names it (review A-B2):
//     its program's record may follow its start; a listener alone keeps
//     nothing.
func syncReach(req *transport.ReachSyncRequest) transport.ReachState {
	state := transport.ReachState{CheckedAt: reachNow(), FilePath: reachFilePath(), OwnerFile: reachOwnerFilePath()}
	if !reachSupported() {
		state.State = transport.ReachUnsupported
		return state
	}
	unlock := reachLock()
	defer unlock()
	// Taken inside the lock (review L-M5): a later answer is a later state.
	state.CheckedAt = reachNow()
	state.SynCookiesAlways = reachHostFacts().SynCookiesAlways
	previous, err := loadReachModelForWrite()
	if err != nil {
		state.State, state.LoadError = transport.ReachNotInstalled, err.Error()
		return state
	}
	listeners := reachListeners()
	model := reachModel{Installed: previous.Installed, EnabledOnce: previous.EnabledOnce, EnablePending: previous.EnablePending, GuardEnabledOnce: previous.GuardEnabledOnce, Refused: previous.Refused}
	// Fourth fix round (m1): the DNS engine's addresses as last seen, kept
	// while they are still named and still this server's.
	// Fifth fix round (M-6): dropped once the engine has not been seen
	// holding one for 24 hours (the time kept with it).
	dnsFacts, dnsNow := reachHostFacts(), reachClock()
	model.DNSEngineHeld = reachDNSKeep(dnsFacts, previous.dnsKeptNow(dnsNow))
	model.DNSEngineSeenAt = reachDNSSeenTimes(model.DNSEngineHeld, dnsFacts.DNSUDPOnly, previous.DNSEngineSeenAt, dnsNow)
	unresolved := map[string]bool{}
	unproven := []transport.ReachUnproven{}
	for _, site := range req.Sites {
		member, err := reachLookupName(services.SiteUsername(strings.ToLower(strings.TrimSpace(site.Domain))))
		// 17 December 2026: a domain the records give no account (DNS only,
		// or being deleted) whose account does not exist has nothing to
		// limit and is no line; an account found for it is a member below,
		// as any site's (nothing is taken out of the table for the mark).
		var unknown user.UnknownUserError
		if site.NoAccountExpected && errors.As(err, &unknown) {
			continue
		}
		if err != nil || member.UID < sitesandbox.ReachMinUID {
			if err == nil {
				err = fmt.Errorf("its account %s is a system account", member.Name)
			}
			unresolved[site.Domain] = true
			log.Printf("site reach: %s: %v; it is not in the table", site.Domain, err)
			continue
		}
		ports := uniqueSortedPorts(site.Ports)
		if proven, err := reachLookupSite(site); err != nil || proven.UID != member.UID {
			if err == nil {
				err = fmt.Errorf("its account %s does not belong to it", member.Name)
			}
			// Third fix round (N-S2): the second kind - a member (limited)
			// without its programs' ports, apart from "not a member".
			detail, _, _ := strings.Cut(err.Error(), "\n")
			unproven = append(unproven, transport.ReachUnproven{Domain: site.Domain, Account: member.Name, Detail: detail})
			log.Printf("site reach: %s: %v; it is limited, its programs' ports have no entry", site.Domain, err)
			ports = nil
		}
		if s := model.site(member.Name); s != nil {
			s.Ports = uniqueSortedPorts(append(s.Ports, ports...))
			continue
		}
		model.Sites = append(model.Sites, reachModelSite{Account: member.Name, UID: member.UID, Ports: ports})
	}
	for domain := range unresolved {
		state.Unresolved = append(state.Unresolved, domain)
	}
	sort.Strings(state.Unresolved)
	sort.Slice(unproven, func(i, j int) bool { return unproven[i].Domain < unproven[j].Domain })
	if len(unproven) > 0 {
		state.Unproven = unproven
	}
	// N-S1: kept for the read (every save below writes it).
	model.Unresolved, model.Unproven = state.Unresolved, state.Unproven
	reachOnePortOneAccount(&model, previous)
	reachClosedRecords(&model, previous, reachHostFacts().PanelPorts)
	named := map[int]string{}
	for _, s := range model.Sites {
		for _, p := range s.Ports {
			named[p] = s.Account
		}
	}
	// What a start path added a short while ago stays while no other site's
	// record names that port (its own record may follow its start).
	now := reachClock()
	for _, old := range previous.Sites {
		for _, p := range old.Ports {
			if !old.recent(p, now) {
				continue
			}
			if holder, ok := named[p]; ok && holder != old.Account {
				continue
			}
			s := model.site(old.Account)
			if s == nil {
				model.Sites = append(model.Sites, reachModelSite{Account: old.Account, UID: old.UID})
				s = &model.Sites[len(model.Sites)-1]
			}
			if s.UID != old.UID {
				continue
			}
			s.Ports = uniqueSortedPorts(append(s.Ports, p))
			if at := old.AddedAt[strconv.Itoa(p)]; at != "" && old.recent(p, now) {
				if s.AddedAt == nil {
					s.AddedAt = map[string]string{}
				}
				s.AddedAt[strconv.Itoa(p)] = at
			}
		}
	}
	model.DatabasePorts = uniqueSortedPorts(append(append([]int{}, req.DatabasePorts...), reachEnginePorts(listeners)...))
	// N-M3: a note goes with its site.
	for _, note := range append([]transport.ReachRefusedStart{}, model.Refused...) {
		if s := model.site(note.Account); s == nil || s.UID != note.UID {
			model.clearRefused(note.Account)
		}
	}
	state.Refused, state.LastRefused = model.Refused, model.latestRefused()
	// Every element of the records: what a loaded table gets in any state.
	elements := sitesandbox.ReachElementLines(model.input())
	loaded, loadedErr := reachLoaded()
	off := reachOffReason(model)
	if req.TurnOn {
		if masked := reachMaskedUnits(); len(masked) > 0 {
			// N-M6: a masked unit or timer cannot be enabled; the press
			// changes nothing and says so (the owner unmasks first). With the
			// unit on and only the timer masked, nothing is off to turn on.
			if off != "" || !model.Installed {
				off = transport.ReachOffMasked
			}
		} else {
			// The administrator's press is the owner's will: the unit and the
			// guard are written and enabled again, the owner's file made if it
			// is gone.
			off, model.EnabledOnce, model.GuardEnabledOnce = "", false, false
		}
	}
	if off == transport.ReachOffMasked {
		state.Masked = reachMaskedUnits()
	}
	if !model.Installed && !req.Install && !req.TurnOn {
		if err := saveReachModel(model); err != nil {
			state.LoadError = err.Error()
		}
		// A table loaded although the record does not say so (a step cut
		// between its load and its record) gets the entries (review L-S6).
		// Fix round 9 (lab D5): the answer says it is loaded.
		if loaded {
			state.Loaded = true
			if err := reachApplyLoaded(elements); err != nil {
				state.LoadError = err.Error()
			}
			// N-M9: the per-site lines whenever the table is loaded.
			readReachPerSite(&state, model, reachHostFacts())
		}
		state.State = transport.ReachNotInstalled
		return state
	}
	if off != "" {
		// Turned off for the next boot. Loaded or not is another fact
		// (review L-B1): a loaded table keeps getting the entries. Read from
		// the server when the record lacked it (N-S4): the record says so
		// from now on, so nothing is enabled or loaded by a later step.
		model.Installed, model.EnabledOnce, model.EnablePending = true, true, false
		_ = saveReachModel(model)
		reachWriteWhileOff(model)
		state.OffReason, state.State = off, transport.ReachTurnedOff
		if loadedErr != nil {
			state.LoadError = loadedErr.Error()
		}
		if loaded {
			state.State = transport.ReachOffLoaded
			if err := reachApplyLoaded(elements); err != nil {
				state.LoadError = err.Error()
			}
			// N-M9: as the read does for a loaded table turned off.
			readReachPerSite(&state, model, reachHostFacts())
		}
		return state
	}
	if err := saveReachModel(model); err != nil {
		state.State, state.LoadError = transport.ReachNotInstalled, "the reach table's record could not be written: "+err.Error()
		// Fix round 9 (lab D5): nothing was loaded by this sync; a table that
		// is loaded is said as loaded, and its per-site lines stay.
		if loaded {
			state.Loaded = true
			readReachPerSite(&state, model, reachHostFacts())
		}
		return state
	}
	err = reachWriteFile(model, reachLoadBase)
	var kept errReachFileKept
	if errors.As(err, &kept) {
		// The owner's version of the file decides its rules; it is loaded
		// as it is, then the sets CelikPanel keeps current get the records'
		// elements (review A-S1). If its text lacks those sets, that is a
		// line of its own.
		state.FileKept, state.PendingPath = true, kept.pending
		err = reachLoadBase(reachFilePath())
		if err == nil && elements != "" {
			if out, addErr := reachNFT(elements, "-f", "-"); addErr != nil {
				state.KeptSetsMissing = reachFirstLine(out, addErr)
			}
		}
	}
	if err != nil {
		state.LoadError = sitesandbox.NFTFirstLine(err.Error())
		if model.Installed {
			state.State = transport.ReachNotLoadable
		} else {
			state.State = transport.ReachNotInstalled
		}
		return state
	}
	firstInstall := !model.Installed
	model.Installed = true
	// N-S1: kept for the read; empty when this sync found it cured.
	model.KeptSetsMissing = state.KeptSetsMissing
	if err := saveReachModel(model); err != nil {
		log.Printf("site reach: record that the table is in place: %v", err)
	}
	// The owner's file is created at the first installation (and by the
	// press); one the owner removed later is not made again (review L-S2).
	if firstInstall || req.TurnOn {
		if err := reachEnsureOwnerFile(); err != nil {
			log.Printf("site reach: the owner's file %s could not be created: %v", reachOwnerFilePath(), err)
		}
	}
	unitErr := reachEnsureUnit(&model)
	if err := saveReachModel(model); err != nil {
		log.Printf("site reach: record that the unit is enabled: %v", err)
	}
	if unitErr != nil {
		state.State, state.LoadError = transport.ReachNotInstalled, sitesandbox.NFTFirstLine(unitErr.Error())
		return state
	}
	state.OwnerError = reachLoadOwner()
	state.State = transport.ReachInPlace
	if state.KeptSetsMissing == "" && reachRefusedNowHeld(&model, listeners) {
		if err := saveReachModel(model); err != nil {
			log.Printf("site reach: clear the refused starts: %v", err)
		}
		state.Refused, state.LastRefused = model.Refused, model.latestRefused()
	}
	readReachPerSite(&state, model, reachHostFacts())
	return state
}

// reachOnePortOneAccount (second boundary review M-4): the Panel's records
// may name one port for two sites' accounts; the sync then gives it to ONE
// account, as a start path does. The earlier record keeps it: the account
// the Agent's previous record gave it to (its program may be running on
// it), else the site first in the Panel's records (they come in the order
// the sites were made). The other account's entry is left out, and the
// existing port-taken line names it (the last refused start, cause
// port_held: the site's page, another port or the holder freed).
func reachOnePortOneAccount(model *reachModel, previous reachModel) {
	before := map[int]string{}
	for _, s := range previous.Sites {
		for _, p := range s.Ports {
			before[p] = s.Account
		}
	}
	holder := map[int]string{}
	for _, s := range model.Sites {
		for _, p := range s.Ports {
			if current, ok := holder[p]; !ok || (before[p] == s.Account && before[p] != current) {
				holder[p] = s.Account
			}
		}
	}
	losers := map[string]bool{}
	defer func() {
		// N-M3: the rule's own note of a site that lost nothing this time.
		for _, note := range append([]transport.ReachRefusedStart{}, model.Refused...) {
			if note.Records && !losers[note.Account] {
				model.clearRefused(note.Account)
			}
		}
	}()
	for i := range model.Sites {
		s := &model.Sites[i]
		kept, lost := []int{}, []int{}
		for _, p := range s.Ports {
			if holder[p] == s.Account {
				kept = append(kept, p)
			} else {
				lost = append(lost, p)
			}
		}
		if len(lost) == 0 {
			continue
		}
		losers[s.Account] = true
		s.Ports = kept
		for _, p := range lost {
			log.Printf("site reach: port %d is named for %s and for %s; %s keeps it, %s gets no entry for it", p, holder[p], s.Account, holder[p], s.Account)
		}
		// N-M3: every site that loses a port gets its own note.
		model.setRefused(transport.ReachRefusedStart{Account: s.Account, UID: s.UID, Ports: lost, Cause: transport.ReachCausePortHeld, Records: true,
			Detail: errReachPortHeld{port: lost[0], holder: transport.ReachHolderSite}.Error(), At: reachClock().UTC().Format(time.RFC3339)})
	}
}

// reachClosedRecords (fifth fix round, S-3): a record that names a closed
// port gets no entry for it (sitesandbox.ReachOwnPortWritten). A Node.js
// site's port is named by the panel's own line for a Node.js site on a
// server's port; a program's port in the range of the service apps and
// programs is closed only when it is the panel's configured port, and no
// other line names that site, so it gets the port-taken note with the holder
// "a system service" (a note of the records, Records: it leaves when the
// record no longer names the port; reachOnePortOneAccount's own note of the
// same site is kept).
func reachClosedRecords(model *reachModel, previous reachModel, panelPorts []int) {
	for _, s := range model.Sites {
		closed := []int{}
		for _, p := range s.Ports {
			if !sitesandbox.ReachOwnPortWritten(p, panelPorts...) && p >= sitesandbox.PortMin && p <= sitesandbox.PortMax {
				closed = append(closed, p)
			}
		}
		if len(closed) == 0 {
			continue
		}
		// Round 5c (M-g): "(the panel's port)" only for a panel port.
		what := ""
		for _, p := range panelPorts {
			if p == closed[0] {
				what = " (the panel's port)"
			}
		}
		log.Printf("site reach: %s: its record names port %d, which is closed to every site%s; it gets no entry for it", s.Account, closed[0], what)
		if note := model.refusedOf(s.Account); note != nil && note.Records {
			continue
		}
		note := transport.ReachRefusedStart{Account: s.Account, UID: s.UID, Ports: closed, Cause: transport.ReachCausePortHeld, Records: true,
			Detail: errReachPortHeld{port: closed[0], holder: transport.ReachHolderService}.Error(), At: reachClock().UTC().Format(time.RFC3339)}
		// The same note as the last sync's keeps its time.
		if old := previous.refusedOf(s.Account); old != nil && old.Records && old.UID == note.UID && old.Detail == note.Detail && fmt.Sprint(old.Ports) == fmt.Sprint(note.Ports) {
			note.At = old.At
		}
		model.setRefused(note)
	}
}

// reachRefusedNowHeld clears, after a load, every note (review L-S7; one per
// site since N-M3) whose ports the table just loaded holds for its site: the
// records (or the start's own recent entry) named them and the file loaded,
// its elements too when the owner's version is kept, so the program's next
// start finds its entry. A port_held note of a program that runs (not one
// that was to stay stopped) stays until its program is found running with
// its entry - its own account listens on every noted port; the one-port
// rule's own note leaves when that rule gives the site its ports again
// (reachOnePortOneAccount). A start path clears its site's note when its
// write succeeds.
func reachRefusedNowHeld(model *reachModel, listeners map[[2]int]bool) bool {
	cleared := false
	panel := reachHostFacts().PanelPorts
	for _, note := range append([]transport.ReachRefusedStart{}, model.Refused...) {
		site := model.site(note.Account)
		if site == nil || site.UID != note.UID {
			continue
		}
		have := map[int]bool{}
		for _, p := range site.Ports {
			// A closed port the record names is not held for it (fifth fix
			// round, S-3: it gets no entry).
			have[p] = sitesandbox.ReachOwnPortWritten(p, panel...)
		}
		held := true
		for _, p := range note.Ports {
			held = held && have[p]
		}
		if !held {
			continue
		}
		if note.Cause == transport.ReachCausePortHeld && !note.Stopped {
			running := true
			for _, p := range note.Ports {
				running = running && listeners[[2]int{note.UID, p}]
			}
			if !running {
				continue
			}
		}
		cleared = model.clearRefused(note.Account) || cleared
	}
	return cleared
}

// readReachState reads the table's state without changing anything.
func readReachState() transport.ReachState {
	state := transport.ReachState{CheckedAt: reachNow(), FilePath: reachFilePath(), OwnerFile: reachOwnerFilePath()}
	if !reachSupported() {
		state.State = transport.ReachUnsupported
		return state
	}
	// The read waits for a write in flight and is stamped inside the lock
	// (review L-M5); it changes nothing.
	unlock := reachLock()
	defer unlock()
	state.CheckedAt = reachNow()
	model, err := loadReachModel()
	if err != nil {
		// Third fix round (N-S5): the record is derived state; the read
		// derives it in memory (it moves nothing: the next write does).
		log.Printf("site reach: %v; read from this server's file and units instead", err)
		model = reachRebuildModel()
	}
	state.Refused, state.LastRefused = model.Refused, model.latestRefused()
	// Third fix round (N-S1): what the last sync found stays said until a
	// sync finds it cured (the Panel keeps only the latest answer).
	state.Unresolved, state.Unproven = model.Unresolved, model.Unproven
	// Third fix round (N-S4): the owner's "off" is read from the server too
	// when the record lacks the installation.
	off := reachOffReason(model)
	if !model.Installed && off == "" {
		state.State = transport.ReachNotInstalled
		// Third fix round (N-M9): the per-site lines whenever the table is
		// loaded, whatever the record says.
		if loaded, err := reachLoaded(); err == nil && loaded {
			// Fix round 9 (lab D5): the answer says it is loaded.
			state.Loaded = true
			readReachPerSite(&state, model, reachHostFacts())
		}
		return state
	}
	path := reachFilePath()
	facts := reachHostFacts()
	state.SynCookiesAlways = facts.SynCookiesAlways
	result, diff, _ := services.InspectManagedSiteFile(reachNativeFile(model, readSandboxLedger()[path].RenderSHA256))
	switch result.State {
	case transport.SiteFileOwnerEdited, transport.SiteFileForeign, transport.SiteFileUnknownOrigin:
		state.FileKept = true
		state.PendingPath = result.PendingPath
		// N-S1: only while the owner's version is the file.
		state.KeptSetsMissing = model.KeptSetsMissing
	case transport.SiteFileManagedUnchanged:
		// CelikPanel's own text, but not what renders now (second boundary
		// review M-6, S-1): tcp_syncookies, ip_unprivileged_port_start or
		// the resolvers changed since it was written. The Panel asks for the
		// sync, which writes and loads it again; this read changes nothing.
		state.RenderStale = diff != ""
	case transport.SiteFileAbsent, transport.SiteFileMissingState:
		// Third fix round (N-M5): deleting CelikPanel's file is not a way to
		// turn the table off; the Panel asks for the sync, which writes it
		// again (and loads it when the table is gone).
		state.RenderStale = off == ""
	}
	loaded, loadedErr := reachLoaded()
	state.OffReason = off
	if off == transport.ReachOffMasked {
		state.Masked = reachMaskedUnits()
	}
	switch {
	case off != "" && loaded:
		state.State = transport.ReachOffLoaded
	case off != "":
		state.State = transport.ReachTurnedOff
		return state
	case loadedErr != nil:
		state.State, state.LoadError = transport.ReachNotLoadable, loadedErr.Error()
		return state
	case loaded:
		state.State = transport.ReachInPlace
	default:
		state.State = transport.ReachMissing
		if out, err := reachNFT("", "--check", "-f", path); err != nil {
			state.State, state.LoadError = transport.ReachNotLoadable, sitesandbox.NFTFirstLine(string(out))
		}
		// Third fix round (N-M8): the line promises the guard's reload only
		// while its timer is enabled.
		if state.State == transport.ReachMissing {
			state.GuardOff = reachGuardTimerOff()
		}
		return state
	}
	if _, err := os.Stat(reachOwnerFilePath()); err == nil && state.State == transport.ReachInPlace {
		if out, err := reachNFT("", "--check", "-f", reachOwnerFilePath()); err != nil {
			state.OwnerError = sitesandbox.NFTFirstLine(string(out))
		}
	}
	readReachPerSite(&state, model, facts)
	return state
}

// readReachPerSite reads the per-site lines of a loaded table: the owner's
// entries, what it refused, the host lines (read only). Third fix round
// (N-M9): every read and sync that finds the table loaded reads them,
// whatever the record or the unit say.
func readReachPerSite(state *transport.ReachState, model reachModel, facts reachFacts) {
	readReachOwnerEntries(state, model)
	readReachSeen(state, model, facts)
	readReachHostLines(state, model, facts)
}

// readReachHostLines reads what the administrator's host lines need (second
// boundary review S-5, S-6), read only: the unprivileged start as read now,
// and per site account the TCP ports it listens on that are not its own
// (its record's ports, or the owner's owner_listen entries for it).
func readReachHostLines(state *transport.ReachState, model reachModel, facts reachFacts) {
	state.UnprivilegedStart, state.UnprivilegedKnown = facts.UnprivilegedStart, facts.UnprivilegedKnown
	// Fifth fix round (S-2): the first port of the local port range, as the
	// kernel's file says (the panel compares it with the fixed closed list).
	if facts.LocalPortKnown {
		state.LocalPortStart, state.LocalPortKnown = facts.LocalPortStart, true
	}
	listen := []sitesandbox.ReachPair{}
	if out, err := reachNFT("", "list", "set", "inet", sitesandbox.ReachTable, sitesandbox.ReachOwnerListenSet); err == nil {
		listen = sitesandbox.ParseReachPairs(string(out))
	}
	listeners := reachListeners()
	for _, s := range model.Sites {
		own := map[int]bool{}
		for _, p := range s.Ports {
			own[p] = true
		}
		wide := []int{}
		for pair := range listeners {
			if pair[0] != s.UID || own[pair[1]] {
				continue
			}
			allowed := false
			for _, l := range listen {
				allowed = allowed || (l.UID == s.UID && pair[1] >= l.From && pair[1] <= l.To)
			}
			if !allowed {
				wide = append(wide, pair[1])
			}
		}
		if len(wide) == 0 {
			continue
		}
		wide = uniqueSortedPorts(wide)
		shown := wide
		if len(shown) > transport.ReachWideShown {
			shown = shown[:transport.ReachWideShown]
		}
		state.Wide = append(state.Wide, transport.ReachWide{Account: s.Account, UID: s.UID, Count: len(wide), Ports: shown})
	}
	sort.Slice(state.Wide, func(i, j int) bool { return state.Wide[i].Account < state.Wide[j].Account })
}

// readReachOwnerEntries reads the owner's entries as loaded.
func readReachOwnerEntries(state *transport.ReachState, model reachModel) {
	names := map[int]string{}
	for _, s := range model.Sites {
		names[s.UID] = s.Account
	}
	if out, err := reachNFT("", "list", "set", "inet", sitesandbox.ReachTable, sitesandbox.ReachOwnerAllowSet); err == nil {
		byUID := map[int][]int{}
		for _, pair := range sitesandbox.ParseReachPairs(string(out)) {
			for p := pair.From; p <= pair.To && p-pair.From < 1024; p++ {
				byUID[pair.UID] = append(byUID[pair.UID], p)
			}
		}
		uids := make([]int, 0, len(byUID))
		for uid := range byUID {
			uids = append(uids, uid)
		}
		sort.Ints(uids)
		for _, uid := range uids {
			state.OwnerAllow = append(state.OwnerAllow, transport.ReachOwnerEntry{Account: names[uid], UID: uid, Ports: uniqueSortedPorts(byUID[uid])})
		}
	}
	if out, err := reachNFT("", "list", "set", "inet", sitesandbox.ReachTable, sitesandbox.ReachOwnerAnySet); err == nil {
		for _, r := range sitesandbox.ParseReachPorts(string(out)) {
			if r[0] == r[1] {
				state.OwnerAny = append(state.OwnerAny, strconv.Itoa(r[0]))
			} else {
				state.OwnerAny = append(state.OwnerAny, strconv.Itoa(r[0])+"-"+strconv.Itoa(r[1]))
			}
		}
	}
}

// readReachSeen reads what the loaded table refused each site account in
// the last 24 hours (review L-B2 (b)): the destination ports in reach_seen
// and the dropped answers' source ports in guard_seen, per account of a
// site. A pair the site may use now - its own port, an owner_allow or
// owner_any entry (refused; round 5c, S-A2: never a closed port for
// owner_any, never a never-openable one for owner_allow, as in the chain),
// an owner_listen entry (dropped) - is left out,
// and so is a dropped answer's port at or above the local port range's
// start that the account does not listen on now (fourth fix round; M-4 of
// the fifth): the line leaves when the owner allows it, when the
// program no longer listens there, or 24 hours after the last refusal.
// Read only (nft lists, /proc/net/tcp).
func readReachSeen(state *transport.ReachState, model reachModel, facts reachFacts) {
	list := func(set string) string {
		out, err := reachNFT("", "list", "set", "inet", sitesandbox.ReachTable, set)
		if err != nil {
			return ""
		}
		return string(out)
	}
	within := func(pairs []sitesandbox.ReachPair, uid, port int) bool {
		for _, pair := range pairs {
			if pair.UID == uid && port >= pair.From && port <= pair.To {
				return true
			}
		}
		return false
	}
	names, own := map[int]string{}, map[[2]int]bool{}
	for _, s := range model.Sites {
		names[s.UID] = s.Account
		for _, p := range s.Ports {
			// A closed port its record names is not its own in the table
			// (fifth fix round, S-3): what it was refused there shows.
			own[[2]int{s.UID, p}] = sitesandbox.ReachOwnPortWritten(p, facts.PanelPorts...)
		}
	}
	allow := sitesandbox.ParseReachPairs(list(sitesandbox.ReachOwnerAllowSet))
	listen := sitesandbox.ParseReachPairs(list(sitesandbox.ReachOwnerListenSet))
	anyPorts := sitesandbox.ParseReachPorts(list(sitesandbox.ReachOwnerAnySet))
	byUID := map[int]*transport.ReachSeen{}
	seen := func(uid int) *transport.ReachSeen {
		if byUID[uid] == nil {
			byUID[uid] = &transport.ReachSeen{Account: names[uid], UID: uid}
		}
		return byUID[uid]
	}
	// Fifth fix round (S-5): an account with any pair in either detail set,
	// shown or not, has its ports listed; one in seen_uids without any pair
	// was refused while the detail sets were full.
	inDetail := map[int]bool{}
	seenPairs := sitesandbox.ParseReachPairs(list(sitesandbox.ReachSeenSet))
	for _, pair := range seenPairs {
		uid, port := pair.UID, pair.From
		inDetail[uid] = true
		// Round 5c (S-A2): with the chain's own predicates - an exact entry
		// does not hide a refusal on a port nothing in the owner's file opens
		// (sitesandbox.ReachNeverOpenable), and owner_any hides none on a
		// closed port (sitesandbox.ReachClosed): the table refused those.
		if names[uid] == "" || own[[2]int{uid, port}] || (within(allow, uid, port) && !sitesandbox.ReachNeverOpenable(port, facts.PanelPorts...)) {
			continue
		}
		open := false
		for _, r := range anyPorts {
			open = open || (port >= r[0] && port <= r[1] && !sitesandbox.ReachClosed(port, facts.PanelPorts...))
		}
		if !open {
			seen(uid).Refused = append(seen(uid).Refused, port)
		}
	}
	var listeners map[[2]int]bool
	// Fourth fix round (N1/N3): a guard_seen pair is shown as "answered on a
	// port that is not its own" only while that account holds a listener on
	// that port now. The pair records the source port of a refused packet in
	// the reply direction; a client's packet of a flow conntrack picked up
	// from the server's side is such a packet too, and its source port is
	// the client's ephemeral port, where nothing of the site listens.
	guardPairs := sitesandbox.ParseReachPairs(list(sitesandbox.ReachGuardSeenSet))
	if len(guardPairs) > 0 {
		listeners = reachListeners()
	}
	// Fifth fix round (M-4): a pair whose port is BELOW the first port of the
	// local port range is shown without a listener too - no client's
	// ephemeral port is there, so it is a real answer from a port that is
	// not the site's (a squatter that closed its listener before the read,
	// or a UDP answer).
	localStart := sitesandbox.ReachInput{LocalPortStart: facts.LocalPortStart, LocalPortKnown: facts.LocalPortKnown}.LocalStart()
	for _, pair := range guardPairs {
		uid, port := pair.UID, pair.From
		inDetail[uid] = true
		// Round 5d (M6): an owner_listen entry on a port nothing in the
		// owner's file opens gives nothing, so it hides no dropped answer.
		if names[uid] == "" || own[[2]int{uid, port}] || (within(listen, uid, port) && !sitesandbox.ReachNeverOpenable(port, facts.PanelPorts...)) || (port >= localStart && !listeners[[2]int{uid, port}]) {
			continue
		}
		seen(uid).Dropped = append(seen(uid).Dropped, port)
	}
	for _, uid := range sitesandbox.ParseReachUIDs(list(sitesandbox.ReachSeenUIDsSet)) {
		if names[uid] != "" && !inDetail[uid] {
			seen(uid).Unlisted = true
		}
	}
	state.SeenFull = reachSeenFull(names, map[string][]sitesandbox.ReachPair{
		sitesandbox.ReachSeenSet:      seenPairs,
		sitesandbox.ReachGuardSeenSet: guardPairs,
	})
	uids := make([]int, 0, len(byUID))
	for uid := range byUID {
		uids = append(uids, uid)
	}
	sort.Ints(uids)
	if len(uids) > 0 && listeners == nil {
		listeners = reachListeners()
	}
	for _, uid := range uids {
		s := byUID[uid]
		s.Refused, s.Dropped = uniqueSortedPorts(s.Refused), uniqueSortedPorts(s.Dropped)
		for _, way := range []struct {
			name  string
			ports []int
		}{{transport.ReachSeenRefused, s.Refused}, {transport.ReachSeenDropped, s.Dropped}} {
			for _, port := range way.ports {
				kind, holder := reachPortKind(model, listeners, uid, port, facts.PanelPorts)
				s.Ports = append(s.Ports, transport.ReachSeenPort{Port: port, Way: way.name, Kind: kind, Holder: holder})
			}
		}
		state.Seen = append(state.Seen, *s)
	}
}

// reachSeenFull (fifth fix round, S-5): the fuller detail set when it holds
// 90 % or more of its size, with the site account holding most of it (the
// lower number on a tie); nil otherwise. Only numbers the kernel listed and
// names from the Agent's record of the panel's sites.
func reachSeenFull(names map[int]string, sets map[string][]sitesandbox.ReachPair) *transport.ReachSeenFull {
	var full *transport.ReachSeenFull
	for _, set := range []string{sitesandbox.ReachSeenSet, sitesandbox.ReachGuardSeenSet} {
		pairs := sets[set]
		if len(pairs)*10 < sitesandbox.ReachSeenSize*9 || (full != nil && len(pairs) <= full.Total) {
			continue
		}
		count := map[int]int{}
		for _, pair := range pairs {
			count[pair.UID]++
		}
		top := -1
		for uid, n := range count {
			if top < 0 || n > count[top] || (n == count[top] && uid < top) {
				top = uid
			}
		}
		full = &transport.ReachSeenFull{Set: set, Account: names[top], UID: top, Count: count[top], Total: len(pairs), Size: sitesandbox.ReachSeenSize}
	}
	return full
}

// reachPortKind names what a port a site's account was refused (or answered
// on) is, from the panel's records (the Agent's record of them) and the
// listeners of this server now - never from the site (second boundary
// review, B-1). The site's own listeners do not count: it is about whom
// else the port belongs to.
func reachPortKind(model reachModel, listeners map[[2]int]bool, uid, port int, panelPorts []int) (string, string) {
	// Fourth fix round (N4): the panel's configured port is closed too.
	// Round 5c (S-A3): the class from the one source - a port nothing in the
	// owner's file opens is a kind of its own.
	if sitesandbox.ReachNeverOpenable(port, panelPorts...) {
		return transport.ReachPortClosedNever, ""
	}
	if sitesandbox.ReachClosed(port, panelPorts...) {
		return transport.ReachPortClosed, ""
	}
	accounts := map[int]string{}
	for _, s := range model.Sites {
		accounts[s.UID] = s.Account
		if s.UID == uid {
			continue
		}
		for _, p := range s.Ports {
			if p == port {
				return transport.ReachPortSite, s.Account
			}
		}
	}
	kind, holder := transport.ReachPortNothing, ""
	for pair := range listeners {
		if pair[1] != port || pair[0] == uid {
			continue
		}
		switch {
		case pair[0] < sitesandbox.ReachMinUID:
			// root or a system account: a service of this server, the
			// strongest answer whatever else listens there.
			return transport.ReachPortService, ""
		case accounts[pair[0]] != "":
			kind, holder = transport.ReachPortSite, accounts[pair[0]]
		case kind == transport.ReachPortNothing:
			kind = transport.ReachPortAccount
		}
	}
	return kind, holder
}

const reachMutationTarget = "reach"

// SyncReachV1 writes and loads the reach table from the Panel's records in
// its own job (the step after each Panel start, and Try again).
func (a *Agent) SyncReachV1(req *transport.ReachSyncRequest, resp *transport.ReachResponse) error {
	*resp = transport.ReachResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	_, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepSyncReach, reachMutationTarget, "", "sync"),
	)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	defer finishStep()
	state := syncReach(req)
	resp.State = &state
	return nil
}

// readReachHeld lists the ports a new program must not be given (review
// A-B2 point 3, A-S6): every port a TCP listener of any account holds now
// and every port the Agent's record gives to a site. Read-only.
func readReachHeld() transport.ReachHeldPorts {
	held := transport.ReachHeldPorts{Listening: []int{}, Recorded: []int{}}
	for pair := range reachListeners() {
		held.Listening = append(held.Listening, pair[1])
	}
	held.Listening = uniqueSortedPorts(held.Listening)
	model, err := loadReachModel()
	if err != nil {
		// Third fix round (N-S5): derived in memory, read only.
		model = reachRebuildModel()
	}
	for _, s := range model.Sites {
		held.Recorded = append(held.Recorded, s.Ports...)
	}
	held.Recorded = uniqueSortedPorts(held.Recorded)
	return held
}

// reachRecordedPortNames (fifth fix round, S-3 b) are the ports the reach
// record gives to a site's program, for the panel-port choice's refusal;
// read only. A record that cannot be read gives none (the panel checked the
// sites' own records before asking).
func reachRecordedPortNames() map[int]string {
	out := map[int]string{}
	model, err := loadReachModel()
	if err != nil {
		return out
	}
	for _, s := range model.Sites {
		for _, p := range s.Ports {
			out[p] = "a website's program"
		}
	}
	return out
}

// ReachHeldPortsV1 answers readReachHeld; it changes nothing.
func (a *Agent) ReachHeldPortsV1(_ *transport.ReachHeldRequest, resp *transport.ReachHeldPorts) error {
	*resp = readReachHeld()
	return nil
}

// ReadReachV1 reads the reach table's state; it changes nothing.
func (a *Agent) ReadReachV1(_ *transport.ReachReadRequest, resp *transport.ReachResponse) error {
	*resp = transport.ReachResponse{}
	state := readReachState()
	resp.State = &state
	return nil
}
