package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The PostgreSQL cluster CelikPanel makes on Arch checks every local sign-in
// (security, 6 Dec 2026; the constitution's sections 1, 2 and 3; D-022,
// D-024, D-025).
//
// On the pacman family CelikPanel runs initdb itself (service_prepare.go).
// initdb is now told the methods: peer on the local socket and scram-sha-256
// on the loopback lines, which is what Debian and Ubuntu's packaging gives a
// cluster. A cluster an earlier release made has initdb's default instead.
// The side doors step (side_doors.go), run by the Panel once after each start,
// changes that file, once, and only while it is exactly what initdb wrote
// with no method given: every rule "trust", nothing added, removed or moved
// (comments and blank lines aside). Then the local lines get peer and the
// host lines scram-sha-256 (md5 where a role that can sign in keeps an older
// password form: md5 still checks the password and uses SCRAM for every role
// whose password is SCRAM), and nothing else of the file changes. The write
// is the configuration editor's own (applyDatabaseConfigUpdate: line check,
// the local postgres account kept, backup, atomic replace with owner and
// mode, PostgreSQL asked, reload, the old file put back on any refusal).
// Before it, the running PostgreSQL is asked whether anyone signed in now
// would be refused afterwards; if so nothing is changed and the reason is
// said. A file that is anything else is the owner's and is never written:
// when it still lets the local socket or the loopback address in with
// "trust", the PostgreSQL page says so and points to the configuration
// editor. Other families: nothing runs.
//
// Arch'ta CelikPanel'in yaptığı PostgreSQL kümesi her yerel girişi denetler:
// initdb artık yöntemleri alır; önceki sürümün yaptığı küme, dosyası tam
// initdb'nin yöntemsiz yazdığı gibiyse bir kez değiştirilir (yerel satırlar
// peer, host satırları scram-sha-256 ya da gerektiğinde md5). Başka her dosya
// sahibinindir ve yazılmaz; yerel girişe hâlâ "trust" diyorsa sayfa söyler.

const archPGDataDir = "/var/lib/postgres/data"

// archPGHBAPath is the file the step reads and changes (a variable for tests).
var archPGHBAPath = archPGDataDir + "/pg_hba.conf"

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

// pgHBARules returns the rule lines of a file as plain fields, and false when
// a rule is not one plain line of unquoted single values (initdb never writes
// a quoted value, a list or a continued line).
func pgHBARules(content string) ([]hbaLogicalLine, [][]string, bool) {
	var lines []hbaLogicalLine
	var rules [][]string
	for _, line := range parseHBA(content) {
		if len(line.fields) == 0 {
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

// pgHBAIsInitdbTrust reports whether the file's rules are exactly the ones
// initdb writes with no method given (archPGInitdbRules, or the same without
// the two ::1 lines).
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
// each rule line changes; every other byte stays as it was.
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

// pgHBATrustReachesLocal returns the line of the first "trust" rule that the
// local socket or the loopback address can match: a local rule, or a host
// rule whose address is all, samehost, samenet, localhost or a range that
// holds 127.0.0.1 or ::1. Lines in an included file are not read.
func pgHBATrustReachesLocal(content string) (int, bool) {
	for _, line := range parseHBA(content) {
		fields := line.fields
		if len(fields) < 4 {
			continue
		}
		first, ok := fields[0].single()
		if !ok || first.quoted {
			continue
		}
		method := 3
		if first.text != "local" {
			if !hbaConnectionTypes[first.text] || len(fields) < 5 {
				continue
			}
			reaches, maskField := hbaAddressReachesLoopback(fields)
			if !reaches {
				continue
			}
			method = 4
			if maskField {
				method = 5
			}
		}
		if len(fields) <= method {
			continue
		}
		if item, ok := fields[method].single(); ok && item.text == "trust" {
			return line.number, true
		}
	}
	return 0, false
}

var pgLoopbackAddresses = []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}

// hbaAddressReachesLoopback: whether a host rule's address can match the
// loopback address, and whether a separate mask field follows it.
func hbaAddressReachesLoopback(fields []hbaField) (reaches, maskField bool) {
	address, ok := fields[3].single()
	if !ok {
		return false, false
	}
	text := address.text
	if !address.quoted && (text == "all" || text == "samehost" || text == "samenet") {
		return true, false
	}
	if strings.Contains(text, "/") {
		_, network, err := net.ParseCIDR(text)
		if err != nil {
			return false, false
		}
		for _, ip := range pgLoopbackAddresses {
			if network.Contains(ip) {
				return true, false
			}
		}
		return false, false
	}
	if ip := net.ParseIP(text); ip != nil {
		if len(fields) < 6 {
			return false, true
		}
		maskItem, ok := fields[4].single()
		mask := net.ParseIP(maskItem.text)
		if !ok || mask == nil {
			return false, true
		}
		if v4 := mask.To4(); v4 != nil && ip.To4() != nil {
			mask = v4
		}
		network := net.IPNet{IP: ip.Mask(net.IPMask(mask)), Mask: net.IPMask(mask)}
		for _, loopback := range pgLoopbackAddresses {
			if network.Contains(loopback) {
				return true, true
			}
		}
		return false, true
	}
	return strings.EqualFold(text, "localhost"), false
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
	// write is the configuration editor's validated write of pg_hba.conf.
	write func(pre dnsFileSnapshot, content []byte) error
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
		write: func(pre dnsFileSnapshot, content []byte) error {
			if reload == nil {
				return errors.New("no PostgreSQL reload is available")
			}
			// The unit dbConfigTargetFor names for /var/lib/postgres/data.
			_, err := applyDatabaseConfigUpdate(dbConfigTarget{kind: dbConfigHBA, unit: "postgresql"}, pre, content, reload)
			return err
		},
	}
}

// archPGLocalAuthLast is the step's last failure in this Agent's life, for
// the file it was about: the page says "could not" rather than "not yet".
var archPGLocalAuthLast struct {
	sync.Mutex
	digest, detail string
}

func archPGLocalAuthRemember(data []byte, detail string) {
	archPGLocalAuthLast.Lock()
	defer archPGLocalAuthLast.Unlock()
	archPGLocalAuthLast.digest, archPGLocalAuthLast.detail = "", ""
	if detail != "" {
		archPGLocalAuthLast.digest, archPGLocalAuthLast.detail = digestDNSBytes(data), detail
	}
}

// readArchPGLocalAuth says, read only, how the file treats local sign-ins.
func readArchPGLocalAuth(ops archPGLocalAuthOps) *transport.PostgreSQLLocalAuth {
	if ops.family() != "pacman" {
		return nil
	}
	data, _, err := ops.read(ops.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: ops.path,
			Detail: "the file could not be read: " + boundedText(err.Error(), 200)}
	}
	content := string(data)
	if pgHBAIsInitdbTrust(content) {
		archPGLocalAuthLast.Lock()
		digest, detail := archPGLocalAuthLast.digest, archPGLocalAuthLast.detail
		archPGLocalAuthLast.Unlock()
		if digest != "" && digest == digestDNSBytes(data) {
			return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: ops.path, Detail: detail}
		}
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthPending, Path: ops.path}
	}
	if line, ok := pgHBATrustReachesLocal(content); ok {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner, Path: ops.path, Line: line}
	}
	return nil
}

// closeArchPGLocalAuth is the step: the caller holds the configuration
// editor's lock, so the file read is the file replaced.
func closeArchPGLocalAuth(ops archPGLocalAuthOps) *transport.PostgreSQLLocalAuth {
	if ops.family() != "pacman" {
		return nil
	}
	data, metadata, err := ops.read(ops.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: ops.path,
			Detail: "the file could not be read: " + boundedText(err.Error(), 200)}
	}
	content := string(data)
	if !pgHBAIsInitdbTrust(content) {
		if line, ok := pgHBATrustReachesLocal(content); ok {
			return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthOwner, Path: ops.path, Line: line}
		}
		return nil
	}
	fail := func(detail string) *transport.PostgreSQLLocalAuth {
		archPGLocalAuthRemember(data, detail)
		return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthFailed, Path: ops.path, Detail: detail}
	}
	method, refusal := archPGLocalAuthPreflight(ops)
	if refusal != "" {
		return fail(refusal)
	}
	next, _ := pgHBAInitdbRewrite(content, method)
	pre := dnsFileSnapshot{
		Path: ops.path, Exists: true, Mode: uint32(metadata.Mode.Perm()),
		OwnerKnown: metadata.OwnerKnown, UID: metadata.UID, GID: metadata.GID,
		SHA256: digestDNSBytes(data), Data: data,
	}
	if err := ops.write(pre, []byte(next)); err != nil {
		return fail(boundedText(strings.Join(strings.Fields(err.Error()), " "), 300))
	}
	archPGLocalAuthRemember(nil, "")
	return &transport.PostgreSQLLocalAuth{State: transport.PostgreSQLLocalAuthChanged, Path: ops.path, HostMethod: method}
}

// archPGLocalAuthStatement asks, in one session as postgres, which file the
// server reads, how many roles that can sign in keep a password that is not
// SCRAM (a count: no stored password is ever read out), the roles signed in
// over the socket now, and the roles signed in over TCP now that have no
// password at all.
const archPGLocalAuthStatement = "SELECT 'file=' || current_setting('hba_file');\n" +
	"SELECT 'md5=' || count(*) FROM pg_authid WHERE rolcanlogin AND rolpassword IS NOT NULL AND rolpassword NOT LIKE 'SCRAM-SHA-256$%';\n" +
	"SELECT 'socket=' || usename FROM pg_stat_activity WHERE backend_type = 'client backend' AND client_addr IS NULL AND pid <> pg_backend_pid() AND usename IS NOT NULL GROUP BY usename;\n" +
	"SELECT 'nopassword=' || a.rolname FROM pg_stat_activity s JOIN pg_authid a ON a.oid = s.usesysid WHERE s.backend_type = 'client backend' AND s.client_addr IS NOT NULL AND a.rolpassword IS NULL GROUP BY a.rolname;"

// archPGLocalAuthPreflight decides the host method and whether anything
// stops the change: the server must answer about this very file, and no one
// signed in now may be one the new rules would refuse.
func archPGLocalAuthPreflight(ops archPGLocalAuthOps) (method, refusal string) {
	out, err := ops.query(archPGLocalAuthStatement)
	if err != nil {
		return "", "PostgreSQL did not answer, so CelikPanel could not check who signs in before changing the file; nothing was changed. Start PostgreSQL, then Try again"
	}
	values := map[string][]string{}
	for _, raw := range strings.Split(out, "\n") {
		if name, value, ok := strings.Cut(strings.TrimSpace(raw), "="); ok {
			values[name] = append(values[name], value)
		}
	}
	if file := firstOf(values["file"]); file != ops.path {
		return "", fmt.Sprintf("the running PostgreSQL reads its access rules from %q, not from %s; nothing was changed", boundedText(file, 200), ops.path)
	}
	md5 := firstOf(values["md5"])
	if md5 == "" {
		return "", "PostgreSQL did not say how its passwords are kept; nothing was changed"
	}
	method = "scram-sha-256"
	if md5 != "0" {
		method = "md5"
	}
	if names := values["socket"]; len(names) > 0 {
		accounts, err := ops.accounts()
		if err != nil {
			return "", "the server's accounts could not be read, so CelikPanel could not check who signs in over the local socket; nothing was changed"
		}
		var refused []string
		for _, name := range names {
			if !accounts[name] {
				refused = append(refused, name)
			}
		}
		if len(refused) > 0 {
			return "", "signed in now over the local socket as " + pgLocalAuthNames(refused) +
				", which no system account of this server is named after, so the local check would refuse it; nothing was changed. Connect it to localhost with its password, then Try again"
		}
	}
	if names := values["nopassword"]; len(names) > 0 {
		return "", "signed in now over the loopback address as " + pgLocalAuthNames(names) +
			", which has no password, so the password check would refuse it; nothing was changed. Give it a password, then Try again"
	}
	return method, ""
}

func firstOf(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// pgLocalAuthNames lists at most three role names.
func pgLocalAuthNames(names []string) string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	if len(sorted) > 3 {
		sorted = append(sorted[:3], fmt.Sprintf("%d more", len(names)-3))
	}
	return boundedText(strings.Join(sorted, ", "), 200)
}
