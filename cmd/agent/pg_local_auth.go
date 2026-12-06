package main

import (
	"context"
	"crypto/hmac"
	"crypto/md5" //nolint:gosec // PostgreSQL's md5 verifier is compared with, never made for use.
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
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
// are exactly initdb's unconfigured ones, whoever made it, is converted by
// the side doors step (side_doors.go): once, under the configuration
// editor's lock, with the editor's write (line check, the local postgres
// account kept, backup, atomic replace with owner and mode, PostgreSQL asked,
// reload, the old file put back on any refusal). CelikPanel's own
// remote-access block is set aside only while its checksum verifies and
// every line in it has the shape CelikPanel writes. The converted file asks
// every database user for its password on the local socket as on the host
// lines (third fix round): the cluster's own administrator role (oid 10)
// alone signs in by its system account (peer), on a line put in before
// initdb's "local all all"; local replication is peer; every other method
// word becomes the host method. A program that holds its user's password
// keeps working over the socket. Before it the running PostgreSQL is asked
// who would be asked for a password afterwards; a program seen signed in
// over the socket stops every automatic try for good (only the
// administrator's press converts then); the Panel opens CelikPanel's own
// account on its PostgreSQL records and sends the credentials of the others,
// which are checked against PostgreSQL's stored verifiers. Each stops the
// change, with its reason. A cluster whose administrator role is not named
// postgres is not changed by CelikPanel at all: its local rules are the
// server's administrator's (fifth review).
//
// The Agent keeps a small record of the change (pg-local-auth.json in its
// private state): the file's digest before and after, the backup's name, the
// time, its last failure and the roles seen signed in over the socket. With
// it a file CelikPanel changed that is initdb's again is the server owner's
// undo and is left to him; a replaced file PostgreSQL has not read yet is
// finished; a failure survives a restart; an activity line the Panel missed
// is written once, later.
//
// What the page says comes from the running PostgreSQL (the file it reads,
// pg_hba_file_rules); when it does not answer and the file holds rules only
// it can judge, the page says that it could not check. Other families:
// nothing runs.
//
// Arch'ta CelikPanel'in yaptığı PostgreSQL kümesi her yerel girişi denetler:
// initdb yöntemleri alır; kuralları tam initdb'nin yöntemsiz yazdığı gibi
// olan dosya bir kez değişir: yerel sokette de her kullanıcı parolasını
// verir, yalnız kümenin yöneticisi sistem hesabıyla girer; CelikPanel
// değişikliğini kaydeder, sahibin geri alışına dokunmaz; sayfa durumu çalışan
// PostgreSQL'den okur.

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
// against its checksum and every line in it is one dbremote.HBALines writes;
// 0, 0, true when there is none; ok false when one is there and does not
// verify (edited, doubled, a marker without its pair, a line of another
// shape).
func pgHBAManagedBlock(content string) (first, last int, ok bool) {
	inner, err := dbremote.CurrentHBALines(content)
	if err != nil {
		return 0, 0, false
	}
	for _, line := range inner {
		if !pgHBAManagedLine(line) {
			return 0, 0, false
		}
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

var pgHBAManagedLineShape = regexp.MustCompile(`^hostssl ("(?:[^"\\]|\\.)*") ("(?:[^"\\]|\\.)*") (\S+) scram-sha-256$`)

// pgHBAManagedLine: the line is exactly as dbremote.HBALines renders one
// rule (TLS only, one quoted database, one quoted user, one address range,
// scram-sha-256).
func pgHBAManagedLine(line string) bool {
	line = strings.TrimSuffix(line, "\r")
	match := pgHBAManagedLineShape.FindStringSubmatch(line)
	if match == nil {
		return false
	}
	database, err := strconv.Unquote(match[1])
	if err != nil {
		return false
	}
	user, err := strconv.Unquote(match[2])
	if err != nil {
		return false
	}
	prefix, err := netip.ParsePrefix(match[3])
	if err != nil {
		return false
	}
	return fmt.Sprintf("hostssl %q %q %s scram-sha-256", database, user, prefix.String()) == line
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

// pgHBADigestWithoutBlock is the digest of content with CelikPanel's
// remote-access block taken out as that block's own writer takes it out; ""
// when the block does not verify.
func pgHBADigestWithoutBlock(content string) string {
	without, err := dbremote.SpliceHBA(content, nil)
	if err != nil {
		return ""
	}
	return digestDNSBytes([]byte(without))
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

// pgHBAInitdbRewrite converts a file pgHBAIsInitdbTrust recognises (third
// fix round): before initdb's "local all all" line a line is put in that
// lets the cluster's administrator role (admin, the role with oid 10) in by
// "peer"; that line and every host line get hostMethod; the local
// replication line gets "peer". On initdb's lines only the method word
// changes; every other byte, CelikPanel's remote-access block included,
// stays as it was. The new line is initdb's line with the user column and
// the method replaced (the columns kept in line, no comment, the line's own
// ending). ok is false when the file is not initdb's or admin cannot be
// written as a pg_hba.conf user name.
func pgHBAInitdbRewrite(content, hostMethod, admin string) (string, bool) {
	if !pgHBAIsInitdbTrust(content) {
		return "", false
	}
	user, ok := pgHBAUserToken(admin)
	if !ok {
		return "", false
	}
	lines, rules, _ := pgHBARules(content)
	byNumber := map[int]int{}
	for i, line := range lines {
		byNumber[line.number] = i
	}
	physical := strings.Split(content, "\n")
	out := make([]string, 0, len(physical)+1)
	for n, text := range physical {
		i, isRule := byNumber[n+1]
		if !isRule {
			out = append(out, text)
			continue
		}
		code := text
		if hash := strings.IndexByte(code, '#'); hash >= 0 {
			code = code[:hash]
		}
		at := strings.LastIndex(code, "trust")
		if at < 0 {
			return "", false
		}
		rule := rules[i]
		method := hostMethod
		if rule[0] == "local" && rule[1] == "replication" {
			method = "peer"
		}
		if rule[0] == "local" && rule[1] == "all" {
			adminLine, ok := pgHBAAdminLine(code[:at], user, strings.HasSuffix(text, "\r"))
			if !ok {
				return "", false
			}
			out = append(out, adminLine)
		}
		out = append(out, text[:at]+method+text[at+len("trust"):])
	}
	return strings.Join(out, "\n"), true
}

// pgHBAAdminLine makes the administrator's line from the part of initdb's
// "local all all" line before its method: the third column ("all") becomes
// user, the gap before the method shrinks or grows so that the method stays
// in its column where it can, and the method is "peer".
func pgHBAAdminLine(beforeMethod, user string, cr bool) (string, bool) {
	// Find the third field: two runs of non-blank text before it.
	at, fields := 0, 0
	for fields < 3 {
		for at < len(beforeMethod) && (beforeMethod[at] == ' ' || beforeMethod[at] == '\t') {
			at++
		}
		if at >= len(beforeMethod) {
			return "", false
		}
		fields++
		if fields == 3 {
			break
		}
		for at < len(beforeMethod) && beforeMethod[at] != ' ' && beforeMethod[at] != '\t' {
			at++
		}
	}
	end := at
	for end < len(beforeMethod) && beforeMethod[end] != ' ' && beforeMethod[end] != '\t' {
		end++
	}
	if beforeMethod[at:end] != "all" {
		return "", false
	}
	gap := beforeMethod[end:]
	if gap == "" || strings.Contains(gap, "\t") {
		gap = " "
	} else if width := len(gap) - (len(user) - len("all")); width >= 1 {
		gap = strings.Repeat(" ", width)
	} else {
		gap = " "
	}
	line := beforeMethod[:at] + user + gap + "peer"
	if cr {
		line += "\r"
	}
	return line, true
}

var pgHBAPlainUser = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_$.-]{0,62}$`)

// pgHBAUserToken writes a role name as a pg_hba.conf user name: as it is when
// it is a plain name that is no keyword, in double quotes when it holds
// other characters (a name with a double quote or a control character is
// not written).
func pgHBAUserToken(name string) (string, bool) {
	switch {
	case name == "" || len(name) > 63:
		return "", false
	case pgHBAPlainUser.MatchString(name) && !containsString([]string{"all", "sameuser", "samerole", "samegroup", "replication"}, name):
		return name, true
	}
	for _, r := range name {
		if r == '"' || r < 0x20 || r == 0x7f {
			return "", false
		}
	}
	return `"` + name + `"`, true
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
// gives them, its line and the file it is in, and for whom it is. PostgreSQL
// matches a replication connection only by the keyword "replication" in the
// database column, never by "all", and any other connection never by
// "replication" (check_db in hba.c): allNormal, the rule is for every user
// and every database ("all"); allReplication, for every user's replication
// connections; normal and replication, it can be met by those connections
// at all.
type pgHBARule struct {
	kind, method, address, netmask string
	allNormal, allReplication      bool
	normal, replication            bool
	line                           int
	file                           string
}

// pgHBALocalTrust returns the first "trust" rule PostgreSQL reads that the
// local socket or this server's own addresses can reach: a local rule; a host
// rule for all, samehost or samenet; an address range that meets 127.0.0.0/8,
// ::1 or one of own; a host name that resolves to one of those or cannot be
// resolved. A trust rule is passed over only when, for every kind of
// connection it can meet (replication or not), an earlier rule of the same
// type and address for every user and every such connection matches first.
func pgHBALocalTrust(rules []pgHBARule, own []net.IP, resolve func(string) ([]net.IP, error)) (pgHBARule, bool) {
	for i, rule := range rules {
		if rule.method != "trust" || !pgHBARuleReachesLocal(rule, own, resolve) {
			continue
		}
		normalFirst, replicationFirst := !rule.normal, !rule.replication
		for _, earlier := range rules[:i] {
			sameKind := earlier.kind == rule.kind || (earlier.kind == "host" && strings.HasPrefix(rule.kind, "host"))
			if !sameKind || (rule.kind != "local" && (earlier.address != rule.address || earlier.netmask != rule.netmask)) {
				continue
			}
			normalFirst = normalFirst || earlier.allNormal
			replicationFirst = replicationFirst || earlier.allReplication
		}
		if !normalFirst || !replicationFirst {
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
// has read it (Backup, At). Failure is the last attempt that did not finish.
// Sockets are the roles other than the administrator role seen signed in over
// the local socket (names only, sorted, at most pgLocalAuthSocketsKept), from
// SocketsAt on: while there are any, no automatic try converts the file
// (third fix round); the change that is made forgets them. Admin is the
// administrator role's name the change gave the peer line. AfterRules is the
// digest of the written file without CelikPanel's remote-access block, so the
// page still says the change while that block comes, changes or goes.
type pgLocalAuthRecord struct {
	Version    int                 `json:"version"`
	Path       string              `json:"path,omitempty"`
	Phase      string              `json:"phase,omitempty"`
	Before     string              `json:"before,omitempty"`
	After      string              `json:"after,omitempty"`
	AfterRules string              `json:"after_rules,omitempty"`
	HostMethod string              `json:"host_method,omitempty"`
	Admin      string              `json:"admin,omitempty"`
	Backup     string              `json:"backup,omitempty"`
	At         string              `json:"at,omitempty"`
	Failure    *pgLocalAuthFailure `json:"failure,omitempty"`
	Sockets    []string            `json:"sockets,omitempty"`
	SocketsAt  string              `json:"sockets_at,omitempty"`
}

// pgLocalAuthSocketsKept bounds the role names the record keeps.
const pgLocalAuthSocketsKept = 32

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
		HostMethod: record.HostMethod, Backup: record.Backup, At: record.At, Admin: record.Admin}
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

// pgLocalAuthShown is the failure the page shows for the file with digest:
// the last failure when it is about this file; otherwise, while roles were
// seen signed in over the socket, that (third fix round: a seen program is
// never forgotten by an edit of the file's comments).
func pgLocalAuthShown(record pgLocalAuthRecord, digest string) *pgLocalAuthFailure {
	if f := record.Failure; f != nil && f.Digest == digest {
		return f
	}
	if len(record.Sockets) == 0 {
		return nil
	}
	shown, more := pgLocalAuthNames(record.Sockets)
	return &pgLocalAuthFailure{Digest: digest, Code: transport.PostgreSQLLocalAuthCodeSockets, Names: shown, More: more,
		Detail: pgLocalAuthSocketsDetail, At: record.SocketsAt}
}

// pgLocalAuthSocketsDetail is the activity record's words for the roles seen
// over the socket.
const pgLocalAuthSocketsDetail = "programs were seen signed in over the local socket as these database users; after the change they need their password there too, so CelikPanel makes the change only when the administrator presses the button; nothing was changed"

// pgLocalAuthRemember adds the roles seen over the socket now to the record.
func pgLocalAuthRemember(record *pgLocalAuthRecord, roles []string, at string) {
	if len(roles) == 0 {
		return
	}
	seen := map[string]bool{}
	for _, name := range append(append([]string(nil), record.Sockets...), roles...) {
		seen[boundedText(name, 64)] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) > pgLocalAuthSocketsKept {
		names = names[:pgLocalAuthSocketsKept]
	}
	if record.SocketsAt == "" {
		record.SocketsAt = at
	}
	record.Sockets = names
}

// pgLocalAuthSeen keeps, for the life of the Agent's process and by record
// path, the roles seen over the socket (fifth review, N1): a record that
// could not be saved does not make a later try forget them.
var pgLocalAuthSeen = map[string]pgLocalAuthRecord{}

// pgLocalAuthKeepSeen stores record's roles (nil: only reads) and returns
// what is kept.
func pgLocalAuthKeepSeen(record *pgLocalAuthRecord) pgLocalAuthRecord {
	pgLocalAuthRecordMu.Lock()
	defer pgLocalAuthRecordMu.Unlock()
	if record != nil {
		pgLocalAuthSeen[pgLocalAuthRecordPath] = pgLocalAuthRecord{Sockets: record.Sockets, SocketsAt: record.SocketsAt}
	}
	return pgLocalAuthSeen[pgLocalAuthRecordPath]
}

// pgLocalAuthAdminRoleDetail is the activity record's words for a cluster
// whose administrator role is not named postgres.
const pgLocalAuthAdminRoleDetail = "PostgreSQL's administrator role is not named postgres, so CelikPanel does not change this cluster's local sign-in rules by itself; the server's administrator sets them in Access rules on the PostgreSQL page; nothing was changed"

// --- what the running PostgreSQL says ----------------------------------------

// archPGRulesStatement asks which file the server reads, every rule of it it
// accepts, in the order it reads them (PostgreSQL 16 and later name the file
// of each rule), with for whom each is (see pgHBARule: four flags, "n" every
// user and database, "r" every user's replication, "N" some database other
// than replication, "R" replication), and the first line it refuses.
const archPGRulesStatement = "SELECT 'file=' || current_setting('hba_file');\n" +
	"SELECT 'rule=' || type || chr(31) || auth_method || chr(31) || COALESCE(address, '') || chr(31) || COALESCE(netmask, '') || chr(31) || " +
	"CASE WHEN 'all' = ANY(database) AND 'all' = ANY(user_name) THEN 'n' ELSE '-' END || " +
	"CASE WHEN 'replication' = ANY(database) AND 'all' = ANY(user_name) THEN 'r' ELSE '-' END || " +
	"CASE WHEN database <> ARRAY['replication']::text[] THEN 'N' ELSE '-' END || " +
	"CASE WHEN 'replication' = ANY(database) THEN 'R' ELSE '-' END || chr(31) || " +
	"line_number || chr(31) || COALESCE(file_name, '') FROM pg_hba_file_rules WHERE error IS NULL ORDER BY rule_number;\n" +
	"SELECT 'refused=' || COALESCE(line_number, 0) || chr(31) || COALESCE(file_name, '') FROM pg_hba_file_rules WHERE error IS NOT NULL ORDER BY line_number LIMIT 1;"

type archPGServerView struct {
	file  string
	rules []pgHBARule
	// refusedLine, refusedFile: the first line PostgreSQL refuses (0: none).
	refusedLine int
	refusedFile string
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
		if refused, ok := strings.CutPrefix(raw, "refused="); ok {
			line, file, _ := strings.Cut(refused, "\x1f")
			view.refusedLine, _ = strconv.Atoi(line)
			if view.refusedLine <= 0 {
				view.refusedLine = 1
			}
			view.refusedFile = file
			continue
		}
		body, ok := strings.CutPrefix(raw, "rule=")
		if !ok {
			continue
		}
		parts := strings.SplitN(body, "\x1f", 7)
		if len(parts) != 7 || len(parts[4]) != 4 {
			continue
		}
		line, _ := strconv.Atoi(parts[5])
		flags := parts[4]
		view.rules = append(view.rules, pgHBARule{kind: parts[0], method: parts[1], address: parts[2], netmask: parts[3],
			allNormal: flags[0] == 'n', allReplication: flags[1] == 'r', normal: flags[2] == 'N', replication: flags[3] == 'R',
			line: line, file: parts[6]})
	}
	return view, view.file != ""
}

// pgRefusedLine is the "could not check" state for a line the running
// PostgreSQL refuses (it then keeps enforcing the rules it read before), or
// nil.
func pgRefusedLine(view archPGServerView) *transport.PostgreSQLLocalAuth {
	if view.refusedLine == 0 {
		return nil
	}
	file := view.refusedFile
	if file == "" {
		file = view.file
	}
	return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: file, Line: view.refusedLine, Code: transport.PostgreSQLLocalAuthCodeRefused}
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
		if refused := pgRefusedLine(view); refused != nil {
			return refused
		}
		return pgOwnerTrust(ops, view)
	}
	if recordErr != nil {
		// The record names its own path: moving it aside is how work
		// resumes (the page's words say so).
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: pgLocalAuthRecordPath, Code: transport.PostgreSQLLocalAuthCodeRecord}
	}
	ours := record.Path == ops.path
	// Sixth review, L1: the roles this process saw over the socket are named
	// too while their record is not on disk, so the page shows the button.
	seen := pgLocalAuthKeepSeen(nil)
	pgLocalAuthRemember(&record, seen.Sockets, seen.SocketsAt)
	failure := pgLocalAuthShown(record, digest)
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
		// Replaced, and PostgreSQL's reading of it is not confirmed yet: only
		// a failure about this very file is shown (fourth review, L1: never
		// the programs remembered from before the replace, which would say
		// the file is as it was); otherwise the hourly round finishes it.
		if f := record.Failure; f != nil && f.Digest == record.After {
			return pgLocalAuthFailed(f, ops.path)
		}
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: ops.path, Retry: true}
	}
	if answered {
		// A line PostgreSQL refuses: it keeps the rules it read before, which
		// no reading of the file can tell (review 3, L2).
		if refused := pgRefusedLine(view); refused != nil {
			return refused
		}
		if owner := pgOwnerTrust(ops, view); owner != nil {
			return owner
		}
	} else if pgHBAMayLetLocalIn(content) {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: ops.path, Code: transport.PostgreSQLLocalAuthCodePGDown}
	}
	if ours && record.Phase == pgLocalAuthDone && record.Admin != "" &&
		(digest == record.After || (record.AfterRules != "" && pgHBADigestWithoutBlock(content) == record.AfterRules)) {
		// Fourth review, M1: CelikPanel's file, as it wrote it, CelikPanel's
		// own remote-access block apart (lab, D2). The page says since when
		// and what local sign-ins need now (the side doors read leaves this to
		// the activity record).
		return pgLocalAuthChange(record)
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
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: pgLocalAuthRecordPath, Code: transport.PostgreSQLLocalAuthCodeRecord}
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
		if code == transport.PostgreSQLLocalAuthCodeSockets && record.SocketsAt != "" {
			// The page says since when programs were seen (fourth review, L4).
			next.At = record.SocketsAt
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
	// Roles this process saw over the socket, also when their record could
	// not be saved (fifth review, N1).
	seen := pgLocalAuthKeepSeen(nil)
	onDisk := strings.Join(record.Sockets, "\x00")
	pgLocalAuthRemember(&record, seen.Sockets, seen.SocketsAt)
	shown := pgLocalAuthShown(record, digest)
	adminRole := shown != nil && shown.Code == transport.PostgreSQLLocalAuthCodeAdminRole
	if pass.auto && shown != nil && !transport.PostgreSQLLocalAuthPassing(shown.Code) && !adminRole {
		// A failure that does not pass by itself is not tried again without a
		// press: the button stands next to it. Programs seen signed in over
		// the socket are such a failure for good (third fix round): a later
		// moment in which they are not connected proves nothing. Roles known
		// only to this process are saved again (sixth review, L1).
		if shown.Code == transport.PostgreSQLLocalAuthCodeSockets && strings.Join(record.Sockets, "\x00") != onDisk {
			return fail(digest, shown.Code, record.Sockets, pgLocalAuthSocketsDetail)
		}
		return pgLocalAuthFailed(shown, ops.path)
	}
	check := archPGLocalAuthPreflight(ops)
	if check.code == pgLocalAuthOtherFile {
		// The running PostgreSQL reads another file: this one is not changed;
		// the page judges the file it reads.
		return nil
	}
	if adminRole && check.admin == "" {
		// PostgreSQL did not name its administrator role now: what it said
		// before stands.
		return pgLocalAuthFailed(shown, ops.path)
	}
	// Roles seen over the socket are remembered whatever else stops the
	// change, so no later automatic try forgets them.
	known := strings.Join(record.Sockets, "\x00")
	pgLocalAuthRemember(&record, check.sockets, pgLocalAuthTime(ops))
	grew := strings.Join(record.Sockets, "\x00") != known
	pgLocalAuthKeepSeen(&record)
	switch {
	case check.admin != "" && check.admin != "postgres":
		// Fifth review, L1: decided before anything is written or an account
		// opened. The configuration editor keeps the local postgres role's
		// way in, and the administrator line would name another role, so
		// CelikPanel leaves this cluster's local rules to the server's
		// administrator (Access rules). Not a passing failure; a start reads
		// it again, and the same answer keeps its first time (one activity
		// line).
		return fail(digest, transport.PostgreSQLLocalAuthCodeAdminRole, []string{check.admin}, pgLocalAuthAdminRoleDetail)
	case check.code != "":
		return fail(digest, check.code, check.names, check.detail)
	case len(record.Sockets) > 0 && (pass.auto || grew || shown == nil || shown.Code != transport.PostgreSQLLocalAuthCodeSockets):
		// The administrator's press makes the change while such programs are
		// signed in only once the page has named every one of them (the
		// button then says that it makes the change now): a press that meets
		// a name the page has not shown names it and changes nothing
		// (fourth review, L4).
		return fail(digest, transport.PostgreSQLLocalAuthCodeSockets, record.Sockets, pgLocalAuthSocketsDetail)
	}
	if pass.accounts == nil {
		// The Panel opens CelikPanel's own account and sends the records'
		// credentials only when the change is about to run (third fix round):
		// it asks again with them. Nothing is recorded; the hourly round tries
		// again if that second call does not come.
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: ops.path, Retry: true, NeedsAccounts: true}
	}
	verdict, err := archPGRecordsJudge(ops, pass.accounts.Records, check.admin)
	if err != nil {
		return fail(digest, transport.PostgreSQLLocalAuthCodePGDown, nil, "PostgreSQL did not answer about the users of CelikPanel's database server records; nothing was changed")
	}
	switch {
	case verdict.unopened || (!pass.accounts.Ready && len(pass.accounts.Records) == 0):
		why := "CelikPanel could not open its own account on this PostgreSQL"
		if pass.accounts.Detail != "" {
			why = pass.accounts.Detail
		}
		return fail(digest, transport.PostgreSQLLocalAuthCodePanelAccount, nil, why)
	case len(verdict.socket) > 0:
		return fail(digest, transport.PostgreSQLLocalAuthCodeRecordSocket, verdict.socket,
			"these database server records sign in as PostgreSQL's administrator over the local socket, which after the change only its own system account may; nothing was changed")
	case len(verdict.refused) > 0:
		return fail(digest, transport.PostgreSQLLocalAuthCodeRecordPassword, verdict.refused,
			"the password CelikPanel holds for these database server records is not the one PostgreSQL holds for their user; nothing was changed")
	}
	next, ok := pgHBAInitdbRewrite(content, check.method, check.admin)
	if !ok {
		return fail(digest, transport.PostgreSQLLocalAuthCodeWrite, nil, "the access rules could not be rewritten; nothing was changed")
	}
	record = pgLocalAuthRecord{Path: ops.path, Phase: pgLocalAuthConverting, Before: digest, After: digestDNSBytes([]byte(next)),
		AfterRules: pgHBADigestWithoutBlock(next), HostMethod: check.method, Admin: check.admin, At: pgLocalAuthTime(ops), Sockets: record.Sockets, SocketsAt: record.SocketsAt}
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
		// what is on disk decides what the record and the page say. CelikPanel's
		// file left in place is "replaced, not confirmed read" (not_loaded:
		// the next try asks PostgreSQL to read it), never "as it was".
		again, _, readErr := ops.read(ops.path)
		if readErr != nil {
			// What is on disk is not known (fourth review, L6): "could not
			// check", never "as it was". The record of the change stays, so the
			// next try or read judges the file again.
			log.Printf("postgresql local sign-ins: the write failed (%s) and the file could not be read back: %s", pgLocalAuthRedact(err.Error()), pgLocalAuthRedact(readErr.Error()))
			return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthUnknown, Path: ops.path, Code: transport.PostgreSQLLocalAuthCodeUnreadable}
		}
		now := digestDNSBytes(again)
		reason := strings.Join(strings.Fields(err.Error()), " ")
		if now == record.After {
			return fail(now, transport.PostgreSQLLocalAuthCodeNotLoaded, nil, "the file was replaced and the earlier one could not be put back: "+reason)
		}
		record.Phase, record.Before, record.After = "", "", ""
		return fail(now, transport.PostgreSQLLocalAuthCodeWrite, nil, reason)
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
	record.Sockets, record.SocketsAt = nil, ""
	pgLocalAuthKeepSeen(record)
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
// server reads, how new passwords are kept, the name of the cluster's
// administrator role (the bootstrap superuser, oid 10), how many roles that
// can sign in keep a password that is not SCRAM (a count: no stored password
// is ever read out), the roles other than the administrator that can sign in
// without a password or with one that has expired, and the roles signed in
// over the socket now (replication sessions included).
const archPGLocalAuthStatement = "SELECT 'file=' || current_setting('hba_file');\n" +
	"SELECT 'enc=' || current_setting('password_encryption');\n" +
	"SELECT 'admin=' || rolname FROM pg_authid WHERE oid = 10;\n" +
	"SELECT 'md5=' || count(*) FROM pg_authid WHERE rolcanlogin AND rolpassword IS NOT NULL AND rolpassword NOT LIKE 'SCRAM-SHA-256$%';\n" +
	"SELECT 'nopassword=' || rolname FROM pg_authid WHERE rolcanlogin AND (rolpassword IS NULL OR rolvaliduntil < now()) AND oid <> 10 ORDER BY rolname;\n" +
	"SELECT 'socket=' || usename FROM pg_stat_activity WHERE backend_type IN ('client backend', 'walsender') AND client_addr IS NULL AND pid <> pg_backend_pid() AND usename IS NOT NULL GROUP BY usename;"

// pgLocalAuthOtherFile: the running PostgreSQL reads another file.
const pgLocalAuthOtherFile = "other_file"

// archPGLocalAuthCheck is what the pre-check found: the host method, the
// administrator role's name, what stops the change (code, names, detail)
// and the roles other than the administrator role signed in over the socket
// now.
type archPGLocalAuthCheck struct {
	method, admin  string
	code, detail   string
	names, sockets []string
}

// archPGLocalAuthPreflight decides the host method and whether anything
// stops the change: the server must answer about this very file and name its
// administrator role, and no other role that can sign in may lack a password
// (or hold one that has expired). It also lists the roles signed in over the
// socket now whose role is not the administrator role: after the change
// those are asked for their password there, as peer checks only the
// administrator role (a session of the administrator role is taken to come
// from its own system account, which is the Agent's way in; PostgreSQL does
// not say which system account a socket client runs as).
func archPGLocalAuthPreflight(ops archPGLocalAuthOps) archPGLocalAuthCheck {
	out, err := ops.query(archPGLocalAuthStatement)
	if err != nil {
		return archPGLocalAuthCheck{code: transport.PostgreSQLLocalAuthCodePGDown, detail: "PostgreSQL did not answer, so CelikPanel could not check who signs in; nothing was changed"}
	}
	values := map[string][]string{}
	for _, raw := range strings.Split(out, "\n") {
		if name, value, ok := strings.Cut(strings.TrimSpace(raw), "="); ok {
			values[name] = append(values[name], value)
		}
	}
	if file := firstOf(values["file"]); file != ops.path {
		return archPGLocalAuthCheck{code: pgLocalAuthOtherFile}
	}
	check := archPGLocalAuthCheck{admin: firstOf(values["admin"])}
	md5 := firstOf(values["md5"])
	if md5 == "" || check.admin == "" {
		check.code, check.detail = transport.PostgreSQLLocalAuthCodePGAnswer, "PostgreSQL did not say how its passwords are kept or which role is its administrator; nothing was changed"
		return check
	}
	check.method = "scram-sha-256"
	if md5 != "0" || firstOf(values["enc"]) == "md5" {
		check.method = "md5"
	}
	for _, name := range values["socket"] {
		if name != check.admin {
			check.sockets = append(check.sockets, name)
		}
	}
	if roles := values["nopassword"]; len(roles) > 0 {
		check.code, check.names = transport.PostgreSQLLocalAuthCodeNoPassword, roles
		check.detail = "database users that can sign in have no password, or one that has expired; nothing was changed"
	}
	return check
}

// archPGRecordsStatement asks for the port the cluster listens on and, for
// each role (hex-encoded, so no name needs quoting), whether it can sign in
// with a password and, of its stored verifier, only its kind, the iteration
// count and salt of a SCRAM verifier (which PostgreSQL sends to anyone who
// begins a sign-in) and the SHA-256 of the whole verifier. The verifier
// never leaves PostgreSQL, and no password is ever sent into a statement.
func archPGRecordsStatement(roles []string) string {
	values := make([]string, 0, len(roles))
	for i, role := range roles {
		values = append(values, fmt.Sprintf("(%d, convert_from(decode('%s', 'hex'), 'UTF8'))", i, hex.EncodeToString([]byte(role))))
	}
	return "SELECT 'port=' || current_setting('port');\n" +
		"SELECT 'rec=' || v.i || chr(31) || CASE WHEN a.oid IS NULL THEN 'missing' WHEN NOT a.rolcanlogin THEN 'nologin' " +
		"WHEN a.rolpassword IS NULL THEN 'nopassword' WHEN a.rolvaliduntil < now() THEN 'expired' ELSE 'ok' END || chr(31) || " +
		"CASE WHEN a.rolpassword LIKE 'SCRAM-SHA-256$%' THEN 'scram' WHEN a.rolpassword LIKE 'md5%' THEN 'md5' ELSE 'other' END || chr(31) || " +
		"COALESCE(split_part(a.rolpassword, '$', 2), '') || chr(31) || COALESCE(encode(sha256(convert_to(a.rolpassword, 'UTF8')), 'hex'), '') " +
		"FROM (VALUES " + strings.Join(values, ", ") + ") AS v(i, name) LEFT JOIN pg_authid a ON a.rolname = v.name ORDER BY v.i;"
}

// pgRecordsVerdict is what the check of the Panel's records on this
// cluster's port found: a record without an account (unopened), records that
// sign in as the administrator role over the local socket (socket), and
// records whose credential PostgreSQL would refuse (refused); each named as
// the account block labels it, "account (port)".
type pgRecordsVerdict struct {
	unopened        bool
	socket, refused []string
}

// archPGRecordsJudge checks the Panel's local PostgreSQL server records on
// this cluster's port (a record of another cluster never stops this one;
// fourth review, L5). A record's credential is refused once every sign-in
// checks a password (review 3, M3) when the role is missing, cannot sign in,
// has no password or an expired one, or the password CelikPanel holds is not
// the one PostgreSQL's verifier was made from (SCRAM-SHA-256 or md5, checked
// here, without a sign-in). A record that names no host reaches PostgreSQL
// over the local socket, where after the change only the administrator's
// own system account signs in as the administrator role (fourth review, L2).
// The password is used only for the comparison; it is never written
// anywhere.
func archPGRecordsJudge(ops archPGLocalAuthOps, records []transport.PGLocalRecord, admin string) (pgRecordsVerdict, error) {
	var verdict pgRecordsVerdict
	if len(records) == 0 {
		return verdict, nil
	}
	index := map[string]int{}
	var roles []string
	for _, record := range records {
		if _, seen := index[record.Role]; !seen && record.Role != "" && !record.Unopened {
			index[record.Role] = len(roles)
			roles = append(roles, record.Role)
		}
	}
	type verifier struct{ state, kind, iterSalt, digest string }
	found := map[int]verifier{}
	statement := "SELECT 'port=' || current_setting('port');"
	if len(roles) > 0 {
		statement = archPGRecordsStatement(roles)
	}
	out, err := ops.query(statement)
	if err != nil {
		return verdict, err
	}
	port := 0
	for _, raw := range strings.Split(out, "\n") {
		raw = strings.TrimSpace(raw)
		if value, ok := strings.CutPrefix(raw, "port="); ok {
			port, _ = strconv.Atoi(value)
			continue
		}
		body, ok := strings.CutPrefix(raw, "rec=")
		if !ok {
			continue
		}
		parts := strings.Split(body, "\x1f")
		if len(parts) != 5 {
			continue
		}
		i, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		found[i] = verifier{state: parts[1], kind: parts[2], iterSalt: parts[3], digest: parts[4]}
	}
	if port == 0 {
		return verdict, errors.New("PostgreSQL did not say its port")
	}
	seen := map[string]bool{}
	for _, record := range records {
		recordPort := record.Port
		if recordPort == 0 {
			recordPort = 5432
		}
		if recordPort != port {
			// A record of another cluster on this machine: not this file's.
			continue
		}
		if record.Unopened || record.Role == "" {
			verdict.unopened = true
			continue
		}
		// The record's host tells records of the same role and port apart
		// (lab, D3), so each is judged and named; one over the socket names
		// none.
		where := strconv.Itoa(recordPort)
		if host := boundedText(record.Host, 64); host != "" && !record.Socket {
			where = net.JoinHostPort(host, where)
		}
		name := boundedText(record.Role, 64) + " (" + where + ")"
		if seen[name] {
			continue
		}
		if record.Socket && record.Role == admin {
			seen[name] = true
			verdict.socket = append(verdict.socket, name)
			continue
		}
		ok := false
		if i, known := index[record.Role]; known {
			v := found[i]
			ok = v.state == "ok" && pgVerifierMatches(v.kind, v.iterSalt, v.digest, record.Role, record.Password)
		}
		if !ok {
			seen[name] = true
			verdict.refused = append(verdict.refused, name)
		}
	}
	return verdict, nil
}

// pgVerifierMatches: the verifier PostgreSQL would make from password for
// role has the SHA-256 digest (hex) PostgreSQL gave. SCRAM-SHA-256: the
// stored and server keys from PBKDF2-HMAC-SHA-256 over the verifier's own
// iteration count and salt (RFC 5802, RFC 7677); the password is used as
// given (PostgreSQL's SASLprep leaves a password of printable ASCII as it is;
// another password whose prepared form differs is named as not matching,
// the safe side). md5: "md5" and MD5 of the password followed by the role's
// name.
func pgVerifierMatches(kind, iterSalt, digest, role, password string) bool {
	var expected string
	switch kind {
	case "scram":
		iterText, saltText, ok := strings.Cut(iterSalt, ":")
		if !ok {
			return false
		}
		iterations, err := strconv.Atoi(iterText)
		if err != nil || iterations < 1 || iterations > pgVerifierMaxIterations {
			return false
		}
		salt, err := base64.StdEncoding.DecodeString(saltText)
		if err != nil || len(salt) == 0 {
			return false
		}
		storedKey, serverKey, err := pgSCRAMKeys(password, salt, iterations)
		if err != nil {
			return false
		}
		expected = "SCRAM-SHA-256$" + iterSalt + "$" + base64.StdEncoding.EncodeToString(storedKey) + ":" + base64.StdEncoding.EncodeToString(serverKey)
	case "md5":
		sum := md5.Sum([]byte(password + role)) //nolint:gosec
		expected = "md5" + hex.EncodeToString(sum[:])
	default:
		return false
	}
	got := sha256.Sum256([]byte(expected))
	return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(got[:])), []byte(strings.ToLower(digest))) == 1
}

// pgVerifierMaxIterations bounds the work one comparison may take.
const pgVerifierMaxIterations = 1_000_000

// pgSCRAMKeys are SCRAM-SHA-256's StoredKey and ServerKey for password.
func pgSCRAMKeys(password string, salt []byte, iterations int) (storedKey, serverKey []byte, err error) {
	salted, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if err != nil {
		return nil, nil, err
	}
	keyed := func(text string) []byte {
		mac := hmac.New(sha256.New, salted)
		mac.Write([]byte(text))
		return mac.Sum(nil)
	}
	clientKey := keyed("Client Key")
	stored := sha256.Sum256(clientKey)
	return stored[:], keyed("Server Key"), nil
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

var pgLocalAuthPasswordText = regexp.MustCompile(`(?i)((?:passw(?:or)?d|secrets?)\s*)('[^']*'|"[^"]*"|[=:]\s*\S+)`)

// pgLocalAuthRedact bounds a detail and hides anything written after the
// words password, passwd or secret (a reload failure can carry a journal
// line, and pg_hba.conf options such as ldapbindpasswd= and radiussecrets=).
func pgLocalAuthRedact(detail string) string {
	return boundedText(pgLocalAuthPasswordText.ReplaceAllString(detail, "${1}…"), 300)
}
