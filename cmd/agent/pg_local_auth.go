package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/dbremote"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The PostgreSQL cluster CelikPanel makes on Arch checks every local sign-in
// (6 Dec 2026; the constitution's sections 1, 2 and 3; D-022, D-024, D-025).
//
// On the pacman family CelikPanel runs initdb itself (service_prepare.go) and
// tells it the methods: peer on the local socket, scram-sha-256 on the host
// lines, as Debian and Ubuntu's packaging gives a cluster. A file whose rules
// are exactly initdb's unconfigured ones, whoever made it, is given the same
// methods by the side doors step (side_doors.go): once, under the
// configuration editor's lock, with the editor's write (line check, the local
// postgres account kept, backup, atomic replace with owner and mode,
// PostgreSQL asked, reload, the old file put back on any refusal). CelikPanel's
// own remote-access block is set aside only while its checksum verifies.
// Only the method words change. Before it the running PostgreSQL is asked who
// would be refused afterwards, and the Panel opens CelikPanel's own account
// on its PostgreSQL records; either stops the change, with the reason.
//
// The Agent keeps a small record of the change (pg-local-auth.json in its
// private state): the file's digest before and after, the backup's name, the
// time, and its last failure. With it a file CelikPanel changed that is
// initdb's again is the server owner's undo and is left to him; a replaced
// file PostgreSQL has not read yet is finished; a failure survives a restart;
// an activity line the Panel missed is written once, later.
//
// What the page says comes from the running PostgreSQL (the file it reads,
// pg_hba_file_rules); when it does not answer and the file holds rules only
// it can judge, the page says that it could not check. Other families:
// nothing runs.
//
// Arch'ta CelikPanel'in yaptığı PostgreSQL kümesi her yerel girişi denetler:
// initdb yöntemleri alır; kuralları tam initdb'nin yöntemsiz yazdığı gibi
// olan dosya bir kez aynı yöntemleri alır; CelikPanel değişikliğini kaydeder,
// sahibin geri alışına dokunmaz; sayfa durumu çalışan PostgreSQL'den okur.

const archPGDataDir = "/var/lib/postgres/data"

// archPGHBAPath is the file the step reads and changes (a variable for tests).
var archPGHBAPath = archPGDataDir + "/pg_hba.conf"

// pgLocalAuthRecordPath is the Agent's record of the change (a variable for
// tests).
var pgLocalAuthRecordPath = filepath.Join(hostingpath.ServiceMutationStateRoot(), "pg-local-auth.json")

// archPGInitdbCommand is the command that makes the cluster on Arch.
func archPGInitdbCommand(dataDir string) []string {
	return []string{
		"runuser", "-u", "postgres", "--",
		"initdb", "--locale=C.UTF-8", "--encoding=UTF8",
		"--auth-local=peer", "--auth-host=scram-sha-256",
		"-D", dataDir,
	}
}

// archPGInitdbRules are the rules initdb writes into pg_hba.conf when it is
// given no method, in their order: PostgreSQL's pg_hba.conf.sample (the same
// six rule lines in 16, 17 and 18) with initdb's setup_config() replacing
// @authmethodlocal@ and @authmethodhost@ by "trust". On a host where "::1"
// cannot be resolved initdb comments out the two ::1 lines; that form is
// recognised too.
var archPGInitdbRules = [][]string{
	{"local", "all", "all", "trust"},
	{"host", "all", "all", "127.0.0.1/32", "trust"},
	{"host", "all", "all", "::1/128", "trust"},
	{"local", "replication", "all", "trust"},
	{"host", "replication", "all", "127.0.0.1/32", "trust"},
	{"host", "replication", "all", "::1/128", "trust"},
}

// pgHBAManagedBlock returns the physical lines (1-based, inclusive) of
// CelikPanel's remote-access block (internal/dbremote) when it verifies
// against its checksum; 0, 0, true when there is none; ok false when one is
// there and does not verify (edited, doubled, a marker without its pair).
func pgHBAManagedBlock(content string) (first, last int, ok bool) {
	if _, err := dbremote.CurrentHBALines(content); err != nil {
		return 0, 0, false
	}
	for i, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, dbremote.HBABeginMarker):
			first = i + 1
		case strings.HasPrefix(trimmed, dbremote.HBAEndMarker):
			last = i + 1
		}
	}
	return first, last, true
}

// pgHBARules returns the rule lines of a file outside CelikPanel's verified
// block as plain fields, and false when a rule is not one plain line of
// unquoted single values (initdb never writes a quoted value, a list or a
// continued line) or the block does not verify.
func pgHBARules(content string) ([]hbaLogicalLine, [][]string, bool) {
	first, last, ok := pgHBAManagedBlock(content)
	if !ok {
		return nil, nil, false
	}
	var lines []hbaLogicalLine
	var rules [][]string
	for _, line := range parseHBA(content) {
		if len(line.fields) == 0 {
			continue
		}
		if first > 0 && line.number >= first && line.number <= last {
			continue
		}
		if strings.Contains(line.text, "\n") {
			return nil, nil, false
		}
		rule := make([]string, 0, len(line.fields))
		for _, field := range line.fields {
			item, ok := field.single()
			if !ok || item.quoted {
				return nil, nil, false
			}
			rule = append(rule, item.text)
		}
		lines = append(lines, line)
		rules = append(rules, rule)
	}
	return lines, rules, true
}

// pgHBAIsInitdbTrust reports whether the file's rules, CelikPanel's verified
// remote-access block set aside, are exactly the ones initdb writes with no
// method given (archPGInitdbRules, or the same without the two ::1 lines).
func pgHBAIsInitdbTrust(content string) bool {
	_, rules, ok := pgHBARules(content)
	if !ok {
		return false
	}
	withoutIPv6 := [][]string{}
	for _, rule := range archPGInitdbRules {
		if !containsString(rule, "::1/128") {
			withoutIPv6 = append(withoutIPv6, rule)
		}
	}
	return pgHBARulesEqual(rules, archPGInitdbRules) || pgHBARulesEqual(rules, withoutIPv6)
}

func pgHBARulesEqual(a, b [][]string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.Join(a[i], " ") != strings.Join(b[i], " ") {
			return false
		}
	}
	return true
}

// pgHBAInitdbRewrite gives every local rule "peer" and every host rule
// hostMethod in a file pgHBAIsInitdbTrust recognises. Only the method word of
// each of initdb's rule lines changes; every other byte, CelikPanel's
// remote-access block included, stays as it was.
func pgHBAInitdbRewrite(content, hostMethod string) (string, bool) {
	if !pgHBAIsInitdbTrust(content) {
		return "", false
	}
	lines, rules, _ := pgHBARules(content)
	physical := strings.Split(content, "\n")
	for i, line := range lines {
		text := physical[line.number-1]
		code := text
		if hash := strings.IndexByte(code, '#'); hash >= 0 {
			code = code[:hash]
		}
		at := strings.LastIndex(code, "trust")
		if at < 0 {
			return "", false
		}
		method := hostMethod
		if rules[i][0] == "local" {
			method = "peer"
		}
		physical[line.number-1] = text[:at] + method + text[at+len("trust"):]
	}
	return strings.Join(physical, "\n"), true
}

// pgHBAMayLetLocalIn is the text's own answer when PostgreSQL cannot be
// asked: true when the file holds a rule whose effect only PostgreSQL can
// judge for sure (a "trust" anywhere in a rule, an include, a quoted first
// field). A file without any is said to need nothing.
func pgHBAMayLetLocalIn(content string) bool {
	for _, line := range parseHBA(content) {
		if len(line.fields) == 0 {
			continue
		}
		if first, ok := line.fields[0].single(); !ok || first.quoted || strings.HasPrefix(first.text, "include") {
			return true
		}
		for _, field := range line.fields {
			for _, item := range field.items {
				if item.text == "trust" {
					return true
				}
			}
		}
	}
	return false
}

// pgHBARule is one rule as the running PostgreSQL reads it
// (pg_hba_file_rules): its type, method, address and mask as PostgreSQL
// gives them, whether it is for every database and every user, its line and
// the file it is in.
type pgHBARule struct {
	kind, method, address, netmask string
	everyone                       bool
	line                           int
	file                           string
}

// pgHBALocalTrust returns the first "trust" rule PostgreSQL reads that the
// local socket or this server's own addresses can reach: a local rule; a host
// rule for all, samehost or samenet; an address range that meets 127.0.0.0/8,
// ::1 or one of own; a host name that resolves to one of those or cannot be
// resolved. A trust rule that an earlier rule of the same kind for every
// database and user always matches first is never reached and is passed over.
func pgHBALocalTrust(rules []pgHBARule, own []net.IP, resolve func(string) ([]net.IP, error)) (pgHBARule, bool) {
	for i, rule := range rules {
		if rule.method != "trust" || !pgHBARuleReachesLocal(rule, own, resolve) {
			continue
		}
		shadowed := false
		for _, earlier := range rules[:i] {
			sameKind := earlier.kind == rule.kind || (earlier.kind == "host" && strings.HasPrefix(rule.kind, "host"))
			if earlier.everyone && sameKind && (rule.kind == "local" || (earlier.address == rule.address && earlier.netmask == rule.netmask)) {
				shadowed = true
				break
			}
		}
		if !shadowed {
			return rule, true
		}
	}
	return pgHBARule{}, false
}

var pgLoopbackNets = []*net.IPNet{
	{IP: net.IPv4(127, 0, 0, 0).To4(), Mask: net.CIDRMask(8, 32)},
	{IP: net.IPv6loopback, Mask: net.CIDRMask(128, 128)},
}

func pgHBARuleReachesLocal(rule pgHBARule, own []net.IP, resolve func(string) ([]net.IP, error)) bool {
	if rule.kind == "local" {
		return true
	}
	if !strings.HasPrefix(rule.kind, "host") {
		return false
	}
	switch rule.address {
	case "all", "samehost", "samenet":
		return true
	}
	local := func(ip net.IP) bool {
		for _, network := range pgLoopbackNets {
			if network.Contains(ip) {
				return true
			}
		}
		for _, mine := range own {
			if mine.Equal(ip) {
				return true
			}
		}
		return false
	}
	if ip := net.ParseIP(rule.address); ip != nil {
		mask := net.ParseIP(rule.netmask)
		if mask == nil {
			return local(ip)
		}
		if v4 := mask.To4(); v4 != nil && ip.To4() != nil {
			mask, ip = v4, ip.To4()
		}
		network := &net.IPNet{IP: ip.Mask(net.IPMask(mask)), Mask: net.IPMask(mask)}
		for _, loop := range pgLoopbackNets {
			if network.Contains(loop.IP) || loop.Contains(network.IP) {
				return true
			}
		}
		for _, mine := range own {
			if network.Contains(mine) {
				return true
			}
		}
		return false
	}
	// A host name, or a ".suffix" PostgreSQL matches against the client's
	// name: a name that resolves to this server, or that cannot be resolved,
	// reaches it; a suffix is taken as reaching it.
	if strings.HasPrefix(rule.address, ".") || resolve == nil {
		return true
	}
	ips, err := resolve(rule.address)
	if err != nil || len(ips) == 0 {
		return true
	}
	for _, ip := range ips {
		if local(ip) {
			return true
		}
	}
	return false
}

// archPGLocalAuthOps is what the step touches (swapped by tests).
type archPGLocalAuthOps struct {
	family func() string
	path   string
	read   func(path string) ([]byte, dnsSnapshotMetadata, error)
	// query runs statements as the postgres account over the local socket.
	query func(statement string) (string, error)
	// accounts are the names in /etc/passwd.
	accounts func() (map[string]bool, error)
	// write is the configuration editor's validated write of pg_hba.conf; it
	// returns the backup's path.
	write func(pre dnsFileSnapshot, content []byte) (string, error)
	// reload asks PostgreSQL to read its configuration again (no restart).
	reload func() error
	// own lists this server's addresses; resolve resolves a host name.
	own     func() []net.IP
	resolve func(name string) ([]net.IP, error)
	now     func() time.Time
	// settle is the pause between two looks at whether PostgreSQL read the
	// replaced file.
	settle time.Duration
}

func hostArchPGLocalAuthOps(reload func(string) error) archPGLocalAuthOps {
	return archPGLocalAuthOps{
		family: detectPkgFamily,
		path:   archPGHBAPath,
		read:   readDNSFileForSnapshot,
		query:  func(statement string) (string, error) { return dbConfigPostgreSQLQuery(statement) },
		accounts: func() (map[string]bool, error) {
			lines, err := readPasswdLines()
			if err != nil {
				return nil, err
			}
			names := map[string]bool{}
			for _, line := range lines {
				names[line.name] = true
			}
			return names, nil
		},
		write: func(pre dnsFileSnapshot, content []byte) (string, error) {
			if reload == nil {
				return "", errors.New("no PostgreSQL reload is available")
			}
			// The unit dbConfigTargetFor names for /var/lib/postgres/data.
			result, err := applyDatabaseConfigUpdate(dbConfigTarget{kind: dbConfigHBA, unit: "postgresql"}, pre, content, reload)
			return result.Backup, err
		},
		reload: func() error {
			if reload == nil {
				return errors.New("no PostgreSQL reload is available")
			}
			return reload("postgresql")
		},
		own: func() []net.IP {
			addrs, err := net.InterfaceAddrs()
			if err != nil {
				return nil
			}
			var ips []net.IP
			for _, addr := range addrs {
				if network, ok := addr.(*net.IPNet); ok {
					ips = append(ips, network.IP)
				}
			}
			return ips
		},
		resolve: func(name string) ([]net.IP, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			addrs, err := net.DefaultResolver.LookupIPAddr(ctx, name)
			ips := make([]net.IP, 0, len(addrs))
			for _, addr := range addrs {
				ips = append(ips, addr.IP)
			}
			return ips, err
		},
		now:    time.Now,
		settle: time.Second,
	}
}

// --- the Agent's record of the change ---------------------------------------

// pgLocalAuthRecord is CelikPanel's record of its change of the file. Phase
// "converting" is written before the replace (Before, After: the digests of
// the file before and of the file the step writes), "done" once PostgreSQL
// has read it (Backup, At). Failure is the last attempt that changed nothing.
type pgLocalAuthRecord struct {
	Version    int                 `json:"version"`
	Path       string              `json:"path,omitempty"`
	Phase      string              `json:"phase,omitempty"`
	Before     string              `json:"before,omitempty"`
	After      string              `json:"after,omitempty"`
	HostMethod string              `json:"host_method,omitempty"`
	Backup     string              `json:"backup,omitempty"`
	At         string              `json:"at,omitempty"`
	Failure    *pgLocalAuthFailure `json:"failure,omitempty"`
}

type pgLocalAuthFailure struct {
	// Digest is the file it was about.
	Digest string   `json:"digest"`
	Code   string   `json:"code"`
	Names  []string `json:"names,omitempty"`
	More   int      `json:"more,omitempty"`
	Detail string   `json:"detail,omitempty"`
	// At: when this same failure was first seen.
	At string `json:"at"`
}

const (
	pgLocalAuthConverting = "converting"
	pgLocalAuthDone       = "done"
)

var pgLocalAuthRecordMu sync.Mutex

func loadPGLocalAuthRecord() (pgLocalAuthRecord, error) {
	pgLocalAuthRecordMu.Lock()
	defer pgLocalAuthRecordMu.Unlock()
	data, err := os.ReadFile(pgLocalAuthRecordPath)
	if errors.Is(err, os.ErrNotExist) {
		return pgLocalAuthRecord{Version: 1}, nil
	}
	if err != nil {
		return pgLocalAuthRecord{}, err
	}
	var record pgLocalAuthRecord
	if len(data) > 16*1024 || json.Unmarshal(data, &record) != nil || record.Version != 1 {
		return pgLocalAuthRecord{}, fmt.Errorf("%s is not CelikPanel's record", pgLocalAuthRecordPath)
	}
	return record, nil
}

func savePGLocalAuthRecord(record pgLocalAuthRecord) error {
	pgLocalAuthRecordMu.Lock()
	defer pgLocalAuthRecordMu.Unlock()
	record.Version = 1
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(pgLocalAuthRecordPath), 0o700); err != nil {
		return err
	}
	return writePrivateFileAtomic(pgLocalAuthRecordPath, data, ".pg-local-auth-*")
}

// pgLocalAuthChange is the record's change for the activity record (nil when
// CelikPanel has not changed the file).
func pgLocalAuthChange(record pgLocalAuthRecord) *transport.PostgreSQLLocalAuth {
	if record.Phase != pgLocalAuthDone {
		return nil
	}
	return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged, Path: record.Path,
		HostMethod: record.HostMethod, Backup: record.Backup, At: record.At}
}

// readPGLocalAuthChange is the record's change, for the side doors read.
func readPGLocalAuthChange() *transport.PostgreSQLLocalAuth {
	if detectPkgFamily() != "pacman" {
		return nil
	}
	record, err := loadPGLocalAuthRecord()
	if err != nil {
		return nil
	}
	return pgLocalAuthChange(record)
}

func pgLocalAuthFailed(f *pgLocalAuthFailure, path string) *transport.PostgreSQLLocalAuth {
	return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: path, Code: f.Code,
		Names: f.Names, More: f.More, Detail: f.Detail, At: f.At, Retry: transport.PostgreSQLLocalAuthPassing(f.Code)}
}

// --- what the running PostgreSQL says ----------------------------------------

// archPGRulesStatement asks which file the server reads and every rule of it
// it accepts, in the order it reads them (PostgreSQL 16 and later name the
// file of each rule).
const archPGRulesStatement = "SELECT 'file=' || current_setting('hba_file');\n" +
	"SELECT 'rule=' || type || chr(31) || auth_method || chr(31) || COALESCE(address, '') || chr(31) || COALESCE(netmask, '') || chr(31) || " +
	"CASE WHEN database = ARRAY['all']::text[] AND user_name = ARRAY['all']::text[] THEN 'all' ELSE 'some' END || chr(31) || " +
	"line_number || chr(31) || COALESCE(file_name, '') FROM pg_hba_file_rules WHERE error IS NULL ORDER BY rule_number;"

type archPGServerView struct {
	file  string
	rules []pgHBARule
}

func askArchPGRules(ops archPGLocalAuthOps) (archPGServerView, bool) {
	out, err := ops.query(archPGRulesStatement)
	if err != nil {
		return archPGServerView{}, false
	}
	var view archPGServerView
	for _, raw := range strings.Split(out, "\n") {
		raw = strings.TrimRight(raw, "\r")
		if file, ok := strings.CutPrefix(raw, "file="); ok {
			view.file = file
			continue
		}
		body, ok := strings.CutPrefix(raw, "rule=")
		if !ok {
			continue
		}
		parts := strings.SplitN(body, "\x1f", 7)
		if len(parts) != 7 {
			continue
		}
		line, _ := strconv.Atoi(parts[5])
		view.rules = append(view.rules, pgHBARule{kind: parts[0], method: parts[1], address: parts[2], netmask: parts[3],
			everyone: parts[4] == "all", line: line, file: parts[6]})
	}
	return view, view.file != ""
}

// pgOwnerTrust is the "owner" state for the first unchecked local rule the
// running PostgreSQL reads, or nil.
func pgOwnerTrust(ops archPGLocalAuthOps, view archPGServerView) *transport.PostgreSQLLocalAuth {
	var own []net.IP
	if ops.own != nil {
		own = ops.own()
	}
	rule, found := pgHBALocalTrust(view.rules, own, ops.resolve)
	if !found {
		return nil
	}
	file := rule.file
	if file == "" {
		file = view.file
	}
	return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner, Path: file, Line: rule.line}
}

// readArchPGLocalAuth says, read only, how local sign-ins are treated.
func readArchPGLocalAuth(ops archPGLocalAuthOps) *transport.PostgreSQLLocalAuth {
	if ops.family() != "pacman" {
		return nil
	}
	data, _, err := ops.read(ops.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		// A link, a second name or an unreadable file: the safe reader
		// refuses it, and CelikPanel changes nothing.
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: ops.path, Code: transport.PostgreSQLLocalAuthCodeUnreadable}
	}
	content, digest := string(data), digestDNSBytes(data)
	record, recordErr := loadPGLocalAuthRecord()
	view, answered := askArchPGRules(ops)
	if answered && view.file != ops.path {
		// The running PostgreSQL reads another file: that file is judged.
		return pgOwnerTrust(ops, view)
	}
	if recordErr != nil {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: ops.path, Code: transport.PostgreSQLLocalAuthCodeRecord}
	}
	ours := record.Path == ops.path
	failure := record.Failure
	if failure != nil && failure.Digest != digest {
		failure = nil
	}
	if pgHBAIsInitdbTrust(content) {
		switch {
		case ours && record.Phase == pgLocalAuthDone:
			return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwnerRestored, Path: ops.path}
		case failure != nil:
			return pgLocalAuthFailed(failure, ops.path)
		}
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: ops.path, Retry: true}
	}
	if ours && record.Phase == pgLocalAuthConverting && digest == record.After {
		// Replaced, and PostgreSQL's reading of it is not confirmed yet.
		if failure != nil {
			return pgLocalAuthFailed(failure, ops.path)
		}
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: ops.path, Retry: true}
	}
	if answered {
		return pgOwnerTrust(ops, view)
	}
	if pgHBAMayLetLocalIn(content) {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: ops.path, Code: transport.PostgreSQLLocalAuthCodePGDown}
	}
	return nil
}

// --- the step ----------------------------------------------------------------

// archPGLocalAuthPass says how the step runs: auto when nobody pressed
// anything (after a start, the hourly round); accounts is the Panel's word on
// CelikPanel's own account.
type archPGLocalAuthPass struct {
	auto     bool
	accounts *transport.PGLocalAccounts
}

// closeArchPGLocalAuth is the step: the caller holds the configuration
// editor's lock, so the file read is the file replaced.
func closeArchPGLocalAuth(ops archPGLocalAuthOps, pass archPGLocalAuthPass) *transport.PostgreSQLLocalAuth {
	if ops.family() != "pacman" {
		return nil
	}
	data, metadata, err := ops.read(ops.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: ops.path, Code: transport.PostgreSQLLocalAuthCodeUnreadable}
	}
	record, err := loadPGLocalAuthRecord()
	if err != nil {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: ops.path, Code: transport.PostgreSQLLocalAuthCodeRecord}
	}
	content, digest := string(data), digestDNSBytes(data)
	ours := record.Path == ops.path

	fail := func(fileDigest, code string, names []string, detail string) *transport.PostgreSQLLocalAuth {
		shown, more := pgLocalAuthNames(names)
		next := &pgLocalAuthFailure{Digest: fileDigest, Code: code, Names: shown, More: more, Detail: pgLocalAuthRedact(detail), At: pgLocalAuthTime(ops)}
		if old := record.Failure; old != nil && old.Digest == next.Digest && old.Code == next.Code && old.Detail == next.Detail &&
			strings.Join(old.Names, ",") == strings.Join(next.Names, ",") && old.More == next.More {
			next.At = old.At
		}
		record.Failure = next
		if err := savePGLocalAuthRecord(record); err != nil {
			log.Printf("postgresql local sign-ins: the record of a failure could not be written: %v", err)
		}
		return pgLocalAuthFailed(next, ops.path)
	}

	// CelikPanel's replaced file that PostgreSQL may not have read yet (the
	// Agent stopped between the write and the reload): finished now.
	if ours && record.Phase == pgLocalAuthConverting && digest == record.After {
		return finishArchPGLocalAuth(ops, &record, fail)
	}
	if !pgHBAIsInitdbTrust(content) {
		if ours && record.Phase == pgLocalAuthConverting {
			// The file is neither what the step began from nor what it wrote:
			// the server owner's. The unfinished step is forgotten.
			record.Phase, record.Before, record.After = "", "", ""
			if err := savePGLocalAuthRecord(record); err != nil {
				log.Printf("postgresql local sign-ins: the record could not be written: %v", err)
			}
		}
		return nil
	}
	if ours && record.Phase == pgLocalAuthDone {
		// CelikPanel changed it once; the server's owner put the earlier rules
		// back. It stays his.
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwnerRestored, Path: ops.path}
	}
	if f := record.Failure; pass.auto && f != nil && f.Digest == digest && !transport.PostgreSQLLocalAuthPassing(f.Code) {
		// A failure that does not pass by itself is not tried again without a
		// press: Try again stands next to it.
		return pgLocalAuthFailed(f, ops.path)
	}
	method, code, names, detail := archPGLocalAuthPreflight(ops)
	switch {
	case code == pgLocalAuthOtherFile:
		// The running PostgreSQL reads another file: this one is not changed;
		// the page judges the file it reads.
		return nil
	case code != "":
		return fail(digest, code, names, detail)
	}
	if pass.accounts == nil || !pass.accounts.Ready {
		why := "the Panel did not say that its own account is open on this PostgreSQL"
		if pass.accounts != nil && pass.accounts.Detail != "" {
			why = pass.accounts.Detail
		}
		return fail(digest, transport.PostgreSQLLocalAuthCodePanelAccount, nil, why)
	}
	next, _ := pgHBAInitdbRewrite(content, method)
	record = pgLocalAuthRecord{Path: ops.path, Phase: pgLocalAuthConverting, Before: digest, After: digestDNSBytes([]byte(next)),
		HostMethod: method, At: pgLocalAuthTime(ops)}
	if err := savePGLocalAuthRecord(record); err != nil {
		return fail(digest, transport.PostgreSQLLocalAuthCodeWrite, nil, "CelikPanel's record of the change could not be written, so nothing was changed: "+err.Error())
	}
	pre := dnsFileSnapshot{
		Path: ops.path, Exists: true, Mode: uint32(metadata.Mode.Perm()),
		OwnerKnown: metadata.OwnerKnown, UID: metadata.UID, GID: metadata.GID,
		SHA256: digest, Data: data,
	}
	started := ops.now()
	backup, err := ops.write(pre, []byte(next))
	if err != nil {
		// The editor put the earlier file back, unless it says it could not:
		// what is on disk decides what the record says.
		now := digest
		if again, _, readErr := ops.read(ops.path); readErr == nil {
			now = digestDNSBytes(again)
		}
		if now != record.After {
			record.Phase, record.Before, record.After = "", "", ""
		}
		return fail(now, transport.PostgreSQLLocalAuthCodeWrite, nil, strings.Join(strings.Fields(err.Error()), " "))
	}
	record.Backup = filepath.Base(backup)
	if !archPGLoadedSince(ops, started) {
		if err := savePGLocalAuthRecord(record); err != nil {
			log.Printf("postgresql local sign-ins: the record could not be written: %v", err)
		}
		return fail(record.After, transport.PostgreSQLLocalAuthCodeNotLoaded, nil, "the file was replaced and reloaded, but PostgreSQL did not confirm that it read it")
	}
	return archPGLocalAuthDone(ops, &record)
}

// finishArchPGLocalAuth confirms PostgreSQL read CelikPanel's replaced file,
// with one reload when it has not since the change began.
func finishArchPGLocalAuth(ops archPGLocalAuthOps, record *pgLocalAuthRecord, fail func(string, string, []string, string) *transport.PostgreSQLLocalAuth) *transport.PostgreSQLLocalAuth {
	began, err := time.Parse(time.RFC3339, record.At)
	if err != nil {
		began = time.Time{}
	}
	if began.IsZero() || !archPGLoadedSince(ops, began) {
		started := ops.now()
		if err := ops.reload(); err != nil {
			return fail(record.After, transport.PostgreSQLLocalAuthCodeNotLoaded, nil, "PostgreSQL could not be asked to read the replaced file: "+err.Error())
		}
		if !archPGLoadedSince(ops, started) {
			return fail(record.After, transport.PostgreSQLLocalAuthCodeNotLoaded, nil, "PostgreSQL did not confirm that it read the replaced file")
		}
	}
	return archPGLocalAuthDone(ops, record)
}

func archPGLocalAuthDone(ops archPGLocalAuthOps, record *pgLocalAuthRecord) *transport.PostgreSQLLocalAuth {
	record.Phase, record.At, record.Failure = pgLocalAuthDone, pgLocalAuthTime(ops), nil
	if err := savePGLocalAuthRecord(*record); err != nil {
		log.Printf("postgresql local sign-ins: the change is made but its record could not be written: %v", err)
	}
	return pgLocalAuthChange(*record)
}

// archPGLoadedSince asks PostgreSQL, a few times, whether it read its
// configuration at or after since (pg_conf_load_time; whole seconds).
func archPGLoadedSince(ops archPGLocalAuthOps, since time.Time) bool {
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 && ops.settle > 0 {
			time.Sleep(ops.settle)
		}
		out, err := ops.query("SELECT 'loaded=' || floor(extract(epoch from pg_conf_load_time()))::bigint;")
		if err != nil {
			continue
		}
		for _, raw := range strings.Split(out, "\n") {
			if value, ok := strings.CutPrefix(strings.TrimSpace(raw), "loaded="); ok {
				if loaded, err := strconv.ParseInt(value, 10, 64); err == nil && loaded >= since.Unix() {
					return true
				}
			}
		}
	}
	return false
}

func pgLocalAuthTime(ops archPGLocalAuthOps) string {
	return ops.now().UTC().Format(time.RFC3339)
}

// archPGLocalAuthStatement asks, in one session as postgres, which file the
// server reads, how new passwords are kept, how many roles that can sign in
// keep a password that is not SCRAM (a count: no stored password is ever read
// out), the roles that can sign in without a password other than the engine's
// own administrator account (the bootstrap superuser, oid 10), and the roles
// signed in over the socket now (replication sessions included).
const archPGLocalAuthStatement = "SELECT 'file=' || current_setting('hba_file');\n" +
	"SELECT 'enc=' || current_setting('password_encryption');\n" +
	"SELECT 'md5=' || count(*) FROM pg_authid WHERE rolcanlogin AND rolpassword IS NOT NULL AND rolpassword NOT LIKE 'SCRAM-SHA-256$%';\n" +
	"SELECT 'nopassword=' || rolname FROM pg_authid WHERE rolcanlogin AND rolpassword IS NULL AND oid <> 10 ORDER BY rolname;\n" +
	"SELECT 'socket=' || usename FROM pg_stat_activity WHERE backend_type IN ('client backend', 'walsender') AND client_addr IS NULL AND pid <> pg_backend_pid() AND usename IS NOT NULL GROUP BY usename;"

// pgLocalAuthOtherFile: the running PostgreSQL reads another file.
const pgLocalAuthOtherFile = "other_file"

// archPGLocalAuthPreflight decides the host method and whether anything
// stops the change: the server must answer about this very file, no role
// that can sign in may lack a password, and no one signed in over the socket
// now may be one the local check would refuse.
func archPGLocalAuthPreflight(ops archPGLocalAuthOps) (method, code string, names []string, detail string) {
	out, err := ops.query(archPGLocalAuthStatement)
	if err != nil {
		return "", transport.PostgreSQLLocalAuthCodePGDown, nil, "PostgreSQL did not answer, so CelikPanel could not check who signs in; nothing was changed"
	}
	values := map[string][]string{}
	for _, raw := range strings.Split(out, "\n") {
		if name, value, ok := strings.Cut(strings.TrimSpace(raw), "="); ok {
			values[name] = append(values[name], value)
		}
	}
	if file := firstOf(values["file"]); file != ops.path {
		return "", pgLocalAuthOtherFile, nil, ""
	}
	md5 := firstOf(values["md5"])
	if md5 == "" {
		return "", transport.PostgreSQLLocalAuthCodePGAnswer, nil, "PostgreSQL did not say how its passwords are kept; nothing was changed"
	}
	method = "scram-sha-256"
	if md5 != "0" || firstOf(values["enc"]) == "md5" {
		method = "md5"
	}
	if roles := values["nopassword"]; len(roles) > 0 {
		return "", transport.PostgreSQLLocalAuthCodeNoPassword, roles, "database users that can sign in have no password; nothing was changed"
	}
	if sessions := values["socket"]; len(sessions) > 0 {
		accounts, err := ops.accounts()
		if err != nil {
			return "", transport.PostgreSQLLocalAuthCodeAccounts, nil, "the server's accounts could not be read; nothing was changed: " + err.Error()
		}
		var refused []string
		for _, name := range sessions {
			if !accounts[name] {
				refused = append(refused, name)
			}
		}
		if len(refused) > 0 {
			return "", transport.PostgreSQLLocalAuthCodeSockets, refused, "signed in now over the local socket under a name no system account has; nothing was changed"
		}
	}
	return method, "", nil, ""
}

func firstOf(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// pgLocalAuthNames returns at most three role names, sorted and bounded, and
// how many more there are.
func pgLocalAuthNames(names []string) ([]string, int) {
	if len(names) == 0 {
		return nil, 0
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	more := 0
	if len(sorted) > 3 {
		more = len(sorted) - 3
		sorted = sorted[:3]
	}
	for i, name := range sorted {
		sorted[i] = boundedText(name, 64)
	}
	return sorted, more
}

var pgLocalAuthPasswordText = regexp.MustCompile(`(?i)(password\s*)('[^']*'|"[^"]*"|=\s*\S+)`)

// pgLocalAuthRedact bounds a detail and hides anything written after the
// word password (a reload failure can carry a journal line).
func pgLocalAuthRedact(detail string) string {
	return boundedText(pgLocalAuthPasswordText.ReplaceAllString(detail, "${1}…"), 300)
}
