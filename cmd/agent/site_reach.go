package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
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
// taken away by loading the whole file again (also one transaction), and
// never while a listener of that account holds that port: a running program
// never loses its entry, whatever order the steps run in.
//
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
type reachModel struct {
	// Installed: the step put the table on this server (until then a start
	// path only records its entry: there is no table to add it to).
	Installed     bool             `json:"installed"`
	Sites         []reachModelSite `json:"sites"`
	DatabasePorts []int            `json:"database_ports"`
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
	in.Resolvers, in.UnprivilegedPortStart, in.UnprivilegedPortKnown = reachHostFacts()
	return in
}

// reachHostFacts are what the render reads from this host (a test seam):
// the name servers /etc/resolv.conf names (a site asks DNS here only at
// loopback and at these; review A-S5 b) and the first port an account that
// is not root may bind (the port guard's exemption below it follows the
// host; review A-B1). A value that cannot be read is the kernel's default.
var reachHostFacts = func() ([]string, int, bool) {
	resolvers := []string{}
	if raw, err := os.ReadFile("/etc/resolv.conf"); err == nil {
		resolvers = parseResolvConf(string(raw))
	}
	start, known := 0, false
	if raw, err := os.ReadFile("/proc/sys/net/ipv4/ip_unprivileged_port_start"); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil {
			start, known = n, true
		}
	}
	return resolvers, start, known
}

// parseResolvConf reads the "nameserver" lines of /etc/resolv.conf.
func parseResolvConf(text string) []string {
	out := []string{}
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "nameserver" {
			out = append(out, fields[1])
		}
	}
	return out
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
		return reachModel{}, fmt.Errorf("the Agent's record of the reach table (%s) could not be read: %v", reachModelPath, err)
	}
	return m, nil
}

func saveReachModel(m reachModel) error {
	sort.Slice(m.Sites, func(i, j int) bool { return m.Sites[i].Account < m.Sites[j].Account })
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

// reachLoaded reads whether the table with its rules is loaded (read-only).
var reachLoaded = func() bool {
	out, err := reachNFT("", "list", "chain", "inet", sitesandbox.ReachTable, "output")
	return err == nil && strings.Contains(string(out), "@"+sitesandbox.ReachSiteSet)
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
// content) is never touched.
func reachEnsureOwnerFile() error {
	if err := os.MkdirAll(reachOwnerDir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(reachOwnerFilePath(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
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

// reachEnsureUnit writes the boot unit and enables it when it was written
// (an owner's later "systemctl disable" is the owner's choice: kept).
func reachEnsureUnit() error {
	path := ""
	f, err := reachUnitFile("")
	if err != nil {
		return err
	}
	path = f.Path
	f.RecordedSHA256 = readSandboxLedger()[path].RenderSHA256
	result, err := services.ApplyManagedSiteFile(f, nil, nil)
	if err != nil {
		return fmt.Errorf("%s: %v", path, err)
	}
	switch result.Outcome {
	case transport.SiteFileOutcomeWritten, transport.SiteFileOutcomeRecreated, transport.SiteFileOutcomeTaken:
		if err := setSandboxLedgerEntry(path, f.Kind, result.RenderSHA256); err != nil {
			log.Printf("site reach: record the unit: %v", err)
		}
		if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out)))
		}
		if out, err := appUnitSystemctl(systemctlArgs("enable", sitesandbox.ReachUnit)...); err != nil {
			return fmt.Errorf("systemctl enable %s: %v: %s", sitesandbox.ReachUnit, err, strings.TrimSpace(string(out)))
		}
	case transport.SiteFileOutcomeUnchanged, transport.SiteFileOutcomeKept:
	default:
		return fmt.Errorf("%s could not be written (%s %s): %s", path, result.Outcome, result.Reason, result.Detail)
	}
	return nil
}

// reachTurnedOff: the table was put in place and the server's owner turned
// its boot unit off since (systemctl disable): CelikPanel does not load it.
func reachTurnedOff(model reachModel) bool {
	if !model.Installed {
		return false
	}
	out, _ := appUnitSystemctl(systemctlArgs("is-enabled", sitesandbox.ReachUnit)...)
	state := strings.TrimSpace(string(out))
	return state == "disabled" || state == "masked"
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
		return fmt.Errorf("the site's account %q (uid %d) cannot be put in the reach table", account.Name, account.UID)
	}
	reachMu.Lock()
	defer reachMu.Unlock()
	model, err := loadReachModel()
	if err != nil {
		return err
	}
	site := model.site(account.Name)
	if site == nil {
		model.Sites = append(model.Sites, reachModelSite{Account: account.Name, UID: account.UID})
		site = &model.Sites[len(model.Sites)-1]
	}
	if site.UID != account.UID {
		// The account was made again with another uid: the record follows.
		site.UID, site.Ports = account.UID, nil
	}
	site.Ports = uniqueSortedPorts(append(site.Ports, ports...))
	if site.AddedAt == nil {
		site.AddedAt = map[string]string{}
	}
	for _, p := range uniqueSortedPorts(ports) {
		site.AddedAt[strconv.Itoa(p)] = reachClock().UTC().Format(time.RFC3339)
	}
	if err := saveReachModel(model); err != nil {
		return fmt.Errorf("the reach table's record could not be written: %v", err)
	}
	if !model.Installed || !reachSupported() {
		return nil
	}
	if reachTurnedOff(model) {
		reachWriteWhileOff(model)
		return nil
	}
	delta := sitesandbox.ReachElementLines(sitesandbox.ReachInput{Sites: []sitesandbox.ReachSite{{UID: account.UID, Ports: ports}}})
	addLoaded := func(string) error {
		// Not loaded (flushed, or the boot unit did not run): the file has
		// the entry and is what the guard, the boot unit or the step loads.
		if delta == "" || !reachLoaded() {
			return nil
		}
		if out, err := reachNFT(delta, "-f", "-"); err != nil {
			return fmt.Errorf("nft could not add the port to the loaded table: %s", sitesandbox.NFTFirstLine(string(out)))
		}
		return nil
	}
	err = reachWriteFile(model, addLoaded)
	var kept errReachFileKept
	if errors.As(err, &kept) && reachFileHolds(kept.path, account.UID, ports) {
		// The owner's version of the file already holds every entry: it
		// stays as it is, the loaded table gets them now.
		return addLoaded("")
	}
	return err
}

// reachWriteWhileOff keeps the file current while the server's owner has
// turned the table off, without loading it: the table they turn on again
// (systemctl enable --now) then holds every port given meanwhile, so no
// program is refused for an entry that was not written. A failure only goes
// to the journal: nothing is limited while the table is off.
func reachWriteWhileOff(model reachModel) {
	if err := reachWriteFile(model, nil); err != nil {
		log.Printf("site reach: the table is turned off; its file was not brought up to date: %v", err)
	}
}

// reachFileHolds: the file names every "uid . port" entry (the owner's kept
// version of CelikPanel's file).
func reachFileHolds(path string, uid int, ports []int) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	text := string(raw)
	if len(ports) == 0 {
		return strings.Contains(text, strconv.Itoa(uid))
	}
	for _, p := range ports {
		if !strings.Contains(text, strconv.Itoa(uid)+" . "+strconv.Itoa(p)) {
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
	reachMu.Lock()
	defer reachMu.Unlock()
	model, err := loadReachModel()
	if err != nil {
		return err
	}
	model.DatabasePorts = uniqueSortedPorts(append(model.DatabasePorts, ports...))
	if err := saveReachModel(model); err != nil {
		return fmt.Errorf("the reach table's record could not be written: %v", err)
	}
	if !model.Installed || !reachSupported() {
		return nil
	}
	if reachTurnedOff(model) {
		reachWriteWhileOff(model)
		return nil
	}
	valid := uniqueSortedPorts(ports)
	if len(valid) == 0 {
		return nil
	}
	parts := make([]string, len(valid))
	for i, p := range valid {
		parts[i] = strconv.Itoa(p)
	}
	delta := "add element inet " + sitesandbox.ReachTable + " " + sitesandbox.ReachServerTCPSet + " { " + strings.Join(parts, ", ") + " }\n"
	return reachWriteFile(model, func(string) error {
		if !reachLoaded() {
			return nil
		}
		if out, err := reachNFT(delta, "-f", "-"); err != nil {
			return fmt.Errorf("nft could not open the database port to sites: %s", sitesandbox.NFTFirstLine(string(out)))
		}
		return nil
	})
}

// reachSiteAccount puts a new site's account in the table, or takes a
// deleted one out with its ports (site_rpc.go's CreateSite and DeleteSite).
func reachSiteAccount(username string, remove bool) error {
	if remove {
		return reachForgetPorts(username, true)
	}
	account, err := reachLookupName(username)
	if err != nil {
		return err
	}
	if account.UID < sitesandbox.ReachMinUID {
		return nil
	}
	return reachEnsurePorts(account)
}

// reachLookupName reads an account's uid (a test seam).
var reachLookupName = func(name string) (reachAccount, error) {
	u, err := user.Lookup(name)
	if err != nil {
		return reachAccount{}, fmt.Errorf("the account %s could not be read: %v", name, err)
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
// set). A port a listener of that account still holds keeps its entry until
// the next step. Failing leaves a wider entry, never a narrower one. (A
// seam like reachEnsurePorts.)
var reachForgetPorts = reachForgetPortsOnHost

func reachForgetPortsOnHost(accountName string, all bool, ports ...int) error {
	reachMu.Lock()
	defer reachMu.Unlock()
	model, err := loadReachModel()
	if err != nil {
		return err
	}
	site := model.site(accountName)
	if site == nil {
		return nil
	}
	listeners := reachListeners()
	drop := map[int]bool{}
	for _, p := range ports {
		drop[p] = true
	}
	kept := []int{}
	for _, p := range site.Ports {
		if (all || drop[p]) && !listeners[[2]int{site.UID, p}] {
			continue
		}
		kept = append(kept, p)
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
	if !model.Installed || !reachSupported() || reachTurnedOff(model) {
		return nil
	}
	return reachWriteFile(model, func(path string) error {
		if !reachLoaded() {
			return nil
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
// is installed or install is asked, writes and loads it. Entries of the
// record a listener of that account still holds are kept (a program that
// runs never loses its port by a step that read the records a moment before
// its port was recorded).
func syncReach(req *transport.ReachSyncRequest) transport.ReachState {
	state := transport.ReachState{CheckedAt: reachNow(), FilePath: reachFilePath(), OwnerFile: reachOwnerFilePath()}
	if !reachSupported() {
		state.State = transport.ReachUnsupported
		return state
	}
	reachMu.Lock()
	defer reachMu.Unlock()
	previous, err := loadReachModel()
	if err != nil {
		state.State, state.LoadError = transport.ReachNotInstalled, err.Error()
		return state
	}
	listeners := reachListeners()
	model := reachModel{Installed: previous.Installed}
	seen := map[string]bool{}
	for _, site := range req.Sites {
		account, err := reachLookupSite(site)
		if err != nil {
			if len(site.Ports) > 0 {
				state.Unresolved = append(state.Unresolved, site.Domain)
			}
			log.Printf("site reach: %s: %v; its ports have no entry", site.Domain, err)
			continue
		}
		if seen[account.Name] {
			s := model.site(account.Name)
			s.Ports = uniqueSortedPorts(append(s.Ports, site.Ports...))
			continue
		}
		seen[account.Name] = true
		model.Sites = append(model.Sites, reachModelSite{Account: account.Name, UID: account.UID, Ports: uniqueSortedPorts(site.Ports)})
	}
	// What a listener of the same account holds stays, and so does what a
	// start path added a short while ago (its record may follow its start).
	now := reachClock()
	for _, old := range previous.Sites {
		for _, p := range old.Ports {
			if !listeners[[2]int{old.UID, p}] && !old.recent(p, now) {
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
	if !model.Installed && !req.Install {
		if err := saveReachModel(model); err != nil {
			state.LoadError = err.Error()
		}
		state.State = transport.ReachNotInstalled
		return state
	}
	if reachTurnedOff(model) {
		_ = saveReachModel(model)
		reachWriteWhileOff(model)
		state.State = transport.ReachTurnedOff
		return state
	}
	if err := saveReachModel(model); err != nil {
		state.State, state.LoadError = transport.ReachNotInstalled, "the reach table's record could not be written: "+err.Error()
		return state
	}
	err = reachWriteFile(model, reachLoadBase)
	var kept errReachFileKept
	switch {
	case errors.As(err, &kept):
		// The owner's version of the file decides; it is loaded as it is.
		state.FileKept, state.PendingPath = true, kept.pending
		err = reachLoadBase(reachFilePath())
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
	if !model.Installed {
		model.Installed = true
		if err := saveReachModel(model); err != nil {
			log.Printf("site reach: record that the table is in place: %v", err)
		}
	}
	if err := reachEnsureOwnerFile(); err != nil {
		log.Printf("site reach: the owner's file %s could not be created: %v", reachOwnerFilePath(), err)
	}
	if err := reachEnsureUnit(); err != nil {
		state.State, state.LoadError = transport.ReachNotInstalled, sitesandbox.NFTFirstLine(err.Error())
		return state
	}
	state.OwnerError = reachLoadOwner()
	state.State = transport.ReachInPlace
	readReachOwnerEntries(&state, model)
	return state
}

// readReachState reads the table's state without changing anything.
func readReachState() transport.ReachState {
	state := transport.ReachState{CheckedAt: reachNow(), FilePath: reachFilePath(), OwnerFile: reachOwnerFilePath()}
	if !reachSupported() {
		state.State = transport.ReachUnsupported
		return state
	}
	model, err := loadReachModel()
	if err != nil {
		state.State, state.LoadError = transport.ReachNotInstalled, err.Error()
		return state
	}
	if !model.Installed {
		state.State = transport.ReachNotInstalled
		return state
	}
	path := reachFilePath()
	if result, _, _ := services.InspectManagedSiteFile(reachNativeFile(model, readSandboxLedger()[path].RenderSHA256)); result.State == transport.SiteFileOwnerEdited || result.State == transport.SiteFileForeign || result.State == transport.SiteFileUnknownOrigin {
		state.FileKept = true
		state.PendingPath = result.PendingPath
	}
	switch {
	case reachTurnedOff(model):
		state.State = transport.ReachTurnedOff
	case reachLoaded():
		state.State = transport.ReachInPlace
	default:
		state.State = transport.ReachMissing
		if out, err := reachNFT("", "--check", "-f", path); err != nil {
			state.State, state.LoadError = transport.ReachNotLoadable, sitesandbox.NFTFirstLine(string(out))
		}
		return state
	}
	if _, err := os.Stat(reachOwnerFilePath()); err == nil && state.State == transport.ReachInPlace {
		if out, err := reachNFT("", "--check", "-f", reachOwnerFilePath()); err != nil {
			state.OwnerError = sitesandbox.NFTFirstLine(string(out))
		}
	}
	readReachOwnerEntries(&state, model)
	return state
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

// ReadReachV1 reads the reach table's state; it changes nothing.
func (a *Agent) ReadReachV1(_ *transport.ReachReadRequest, resp *transport.ReachResponse) error {
	*resp = transport.ReachResponse{}
	state := readReachState()
	resp.State = &state
	return nil
}
