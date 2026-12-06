package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/dbremote"
	"github.com/alicelik/celikpanel/internal/transport"
)

// testdata/pg_hba holds PostgreSQL's own pg_hba.conf.sample, fetched from
// github.com/postgres/postgres on 5 Dec 2026 (src/backend/libpq/
// pg_hba.conf.sample on REL_16_STABLE, REL_17_STABLE and REL_18_STABLE;
// 16 and 17 are the same file, sha256 773da945...a451; 18 differs only in the
// METHOD comment that adds "oauth", sha256 e3abfe29...c168). initdbPGHBA
// makes from it what initdb's setup_config() (src/bin/initdb/initdb.c on the
// same branches) writes into the new cluster's pg_hba.conf.

// initdbComment stands for the comment initdb puts in when a method is
// "trust" (its text plays no part in what the step does).
const initdbComment = "# initdb's comment\n"

var pgHBASamples = []string{"pg_hba.conf.sample-16-17", "pg_hba.conf.sample-18"}

// initdbPGHBA replays setup_config(): the nolocal marker removed, the ::1
// lines commented out where "::1" does not resolve, the methods put in, and
// initdb's comment where either method is trust.
func initdbPGHBA(t *testing.T, sample, local, host string, ipv6 bool) string {
	t.Helper()
	comment := ""
	if local == "trust" || host == "trust" {
		comment = initdbComment
	}
	return initdbPGHBAWithComment(t, sample, local, host, ipv6, comment)
}

func initdbPGHBAWithComment(t *testing.T, sample, local, host string, ipv6 bool, comment string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "pg_hba", sample))
	if err != nil {
		t.Fatal(err)
	}
	content := strings.ReplaceAll(string(data), "@remove-line-for-nolocal@", "")
	if !ipv6 {
		content = strings.ReplaceAll(content, "host    all             all             ::1", "#host    all             all             ::1")
		content = strings.ReplaceAll(content, "host    replication     all             ::1", "#host    replication     all             ::1")
	}
	content = strings.ReplaceAll(content, "@authmethodhost@", host)
	content = strings.ReplaceAll(content, "@authmethodlocal@", local)
	return strings.ReplaceAll(content, "@authcomment@", comment)
}

// fakeHBAFlags are archPGRulesStatement's four flags for a plain rule:
// "n" every user and database, "r" every user's replication, "N" a database
// other than replication, "R" replication.
func fakeHBAFlags(database, user string) string {
	flags := []byte("----")
	if database == "all" && user == "all" {
		flags[0] = 'n'
	}
	if database == "replication" && user == "all" {
		flags[1] = 'r'
	}
	if database != "replication" {
		flags[2] = 'N'
	}
	if database == "replication" {
		flags[3] = 'R'
	}
	return string(flags)
}

// fakeHBARules is what pg_hba_file_rules gives for plain one-line rules: the
// type, method, address and mask (a CIDR split as PostgreSQL splits it),
// for whom the rule is (fakeHBAFlags), the line and the file.
func fakeHBARules(content, file string) []string {
	var rules []string
	for i, raw := range strings.Split(content, "\n") {
		if hash := strings.IndexByte(raw, '#'); hash >= 0 {
			raw = raw[:hash]
		}
		f := strings.Fields(raw)
		if len(f) < 4 || strings.HasPrefix(f[0], "include") {
			continue
		}
		address, netmask, method := "", "", ""
		if f[0] == "local" {
			method = f[3]
		} else {
			if len(f) < 5 {
				continue
			}
			address, method = f[3], f[4]
			if ip, network, err := net.ParseCIDR(f[3]); err == nil {
				address, netmask = ip.String(), net.IP(network.Mask).String()
			} else if net.ParseIP(f[3]) != nil && len(f) >= 6 && net.ParseIP(f[4]) != nil {
				netmask, method = f[4], f[5]
			}
		}
		rules = append(rules, "rule="+strings.Join([]string{f[0], method, address, netmask, fakeHBAFlags(f[1], f[2]), fmt.Sprint(i + 1), file}, "\x1f"))
	}
	return rules
}

// parsedFakeHBARules is fakeHBARules as askArchPGRules reads it.
func parsedFakeHBARules(t *testing.T, content string) []pgHBARule {
	t.Helper()
	view, ok := askArchPGRules(archPGLocalAuthOps{query: func(string) (string, error) {
		return "file=" + fakePGHBAPath + "\n" + strings.Join(fakeHBARules(content, fakePGHBAPath), "\n") + "\n", nil
	}})
	if !ok {
		t.Fatal("the fake rules were not read")
	}
	return view.rules
}

// fakePGRole is a role of the fake PostgreSQL for the records' check: its
// state as archPGRecordsStatement says it and its stored verifier.
type fakePGRole struct {
	state, verifier string
}

// fakePGLocalAuth stands for the host: the file, the running PostgreSQL, the
// configuration editor's write and the reload.
type fakePGLocalAuth struct {
	family  string
	content string
	readErr error

	// the running PostgreSQL
	down       bool
	hbaFile    string
	md5, enc   string
	admin      string
	nopassword []string
	socket     []string
	extraRules []string
	// refused is the first line PostgreSQL refuses (0: none).
	refused    int
	loaded     int64
	neverLoads bool
	// roles answer the records' check; port is the cluster's.
	roles      map[string]fakePGRole
	port       int
	recordsErr error

	writeErr    error
	writeLeaves bool
	reloadErr   error
	now         time.Time

	reads, writes, reloads int
	queries                []string
	written                string
	pre                    dnsFileSnapshot
}

const fakePGHBAPath = "/var/lib/postgres/data/pg_hba.conf"

// useTempPGLocalAuthRecord points the Agent's record of the change at a
// fresh file.
func useTempPGLocalAuthRecord(t *testing.T) string {
	t.Helper()
	old := pgLocalAuthRecordPath
	pgLocalAuthRecordPath = filepath.Join(t.TempDir(), "state", "pg-local-auth.json")
	t.Cleanup(func() { pgLocalAuthRecordPath = old })
	return pgLocalAuthRecordPath
}

func newFakePGLocalAuth(t *testing.T, content string) *fakePGLocalAuth {
	t.Helper()
	useTempPGLocalAuthRecord(t)
	return &fakePGLocalAuth{
		family:  "pacman",
		content: content,
		hbaFile: fakePGHBAPath,
		md5:     "0",
		enc:     "scram-sha-256",
		admin:   "postgres",
		port:    5432,
		roles:   map[string]fakePGRole{},
		now:     time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC),
	}
}

var fakeRecordRole = regexp.MustCompile(`\((\d+), convert_from\(decode\('([0-9a-f]*)', 'hex'\), 'UTF8'\)\)`)

func (f *fakePGLocalAuth) answer(statement string) (string, error) {
	if f.down {
		return "", errors.New("psql: could not connect to server")
	}
	var out []string
	switch {
	case strings.Contains(statement, "pg_conf_load_time"):
		out = append(out, fmt.Sprintf("loaded=%d", f.loaded))
	case strings.Contains(statement, "'rec='"):
		// The records' check: only the verifier's kind, the SCRAM iteration
		// count and salt, and the SHA-256 of the whole verifier.
		if f.recordsErr != nil {
			return "", f.recordsErr
		}
		out = append(out, fmt.Sprintf("port=%d", f.port))
		for _, match := range fakeRecordRole.FindAllStringSubmatch(statement, -1) {
			name, _ := hex.DecodeString(match[2])
			role, ok := f.roles[string(name)]
			state, kind, iterSalt, digest := "missing", "other", "", ""
			if ok {
				state = role.state
				if role.verifier != "" {
					sum := sha256.Sum256([]byte(role.verifier))
					digest = hex.EncodeToString(sum[:])
					switch {
					case strings.HasPrefix(role.verifier, "SCRAM-SHA-256$"):
						kind = "scram"
						iterSalt = strings.Split(role.verifier, "$")[1]
					case strings.HasPrefix(role.verifier, "md5"):
						kind = "md5"
					}
				}
			}
			out = append(out, "rec="+strings.Join([]string{match[1], state, kind, iterSalt, digest}, "\x1f"))
		}
	case strings.HasPrefix(statement, "SELECT 'port='"):
		// Only records without an account: the port alone.
		if f.recordsErr != nil {
			return "", f.recordsErr
		}
		out = append(out, fmt.Sprintf("port=%d", f.port))
	case strings.Contains(statement, "pg_authid"):
		out = append(out, "file="+f.hbaFile, "enc="+f.enc)
		if f.admin != "" {
			out = append(out, "admin="+f.admin)
		}
		if f.md5 != "" {
			out = append(out, "md5="+f.md5)
		}
		for _, name := range f.nopassword {
			out = append(out, "nopassword="+name)
		}
		for _, name := range f.socket {
			out = append(out, "socket="+name)
		}
	case strings.Contains(statement, "pg_hba_file_rules"):
		out = append(out, "file="+f.hbaFile)
		if f.hbaFile == fakePGHBAPath {
			out = append(out, fakeHBARules(f.content, fakePGHBAPath)...)
		}
		out = append(out, f.extraRules...)
		if f.refused > 0 {
			out = append(out, fmt.Sprintf("refused=%d\x1f%s", f.refused, f.hbaFile))
		}
	}
	return strings.Join(out, "\n") + "\n", nil
}

func (f *fakePGLocalAuth) ops() archPGLocalAuthOps {
	return archPGLocalAuthOps{
		family: func() string { return f.family },
		path:   fakePGHBAPath,
		read: func(path string) ([]byte, dnsSnapshotMetadata, error) {
			f.reads++
			if f.readErr != nil {
				return nil, dnsSnapshotMetadata{}, f.readErr
			}
			return []byte(f.content), dnsSnapshotMetadata{Mode: 0o600, UID: 970, GID: 970, OwnerKnown: true}, nil
		},
		query: func(statement string) (string, error) {
			f.queries = append(f.queries, statement)
			return f.answer(statement)
		},
		write: func(pre dnsFileSnapshot, content []byte) (string, error) {
			f.writes++
			f.pre = pre
			if f.writeErr != nil {
				if f.writeLeaves {
					f.content = string(content)
				}
				return "", f.writeErr
			}
			f.content, f.written = string(content), string(content)
			if !f.neverLoads {
				f.loaded = f.now.Unix()
			}
			return fakePGHBAPath + ".celikpanel-backup-20261206T030000Z", nil
		},
		reload: func() error {
			f.reloads++
			if f.reloadErr != nil {
				return f.reloadErr
			}
			if !f.neverLoads {
				f.loaded = f.now.Unix()
			}
			return nil
		},
		own: func() []net.IP { return []net.IP{net.ParseIP("203.0.113.5")} },
		resolve: func(name string) ([]net.IP, error) {
			switch name {
			case "localhost":
				return []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}, nil
			case "db.example.com":
				return []net.IP{net.ParseIP("198.51.100.7")}, nil
			case "me.example.com":
				return []net.IP{net.ParseIP("203.0.113.5")}, nil
			}
			return nil, errors.New("no such host")
		},
		now: func() time.Time { return f.now },
	}
}

var (
	pgAccountsReady = archPGLocalAuthPass{accounts: &transport.PGLocalAccounts{Ready: true}}
	pgAutoReady     = archPGLocalAuthPass{auto: true, accounts: &transport.PGLocalAccounts{Ready: true}}
)

func (f *fakePGLocalAuth) asked(part string) int {
	n := 0
	for _, statement := range f.queries {
		if strings.Contains(statement, part) {
			n++
		}
	}
	return n
}

func readPGLocalAuthRecordForTest(t *testing.T) pgLocalAuthRecord {
	t.Helper()
	record, err := loadPGLocalAuthRecord()
	if err != nil {
		t.Fatal(err)
	}
	return record
}

// --- a new cluster ------------------------------------------------------------

func TestArchPGInitdbCommandTellsInitdbTheMethods(t *testing.T) {
	want := []string{
		"runuser", "-u", "postgres", "--",
		"initdb", "--locale=C.UTF-8", "--encoding=UTF8",
		"--auth-local=peer", "--auth-host=scram-sha-256",
		"-D", "/var/lib/postgres/data",
	}
	if got := archPGInitdbCommand(archPGDataDir); !reflect.DeepEqual(got, want) {
		t.Fatalf("initdb command = %q, want %q", got, want)
	}
	// What initdb writes with those methods is neither the file the step
	// changes nor one whose rules let a local sign-in in unchecked.
	for _, sample := range pgHBASamples {
		for _, ipv6 := range []bool{true, false} {
			content := initdbPGHBA(t, sample, "peer", "scram-sha-256", ipv6)
			if pgHBAIsInitdbTrust(content) {
				t.Fatalf("%s ipv6=%v: the file initdb writes with the methods was taken for the unconfigured one", sample, ipv6)
			}
			fake := newFakePGLocalAuth(t, content)
			if page := readArchPGLocalAuth(fake.ops()); page != nil {
				t.Fatalf("%s ipv6=%v: page = %+v, want nothing", sample, ipv6, page)
			}
		}
	}
}

// The Arch preparation runs that command and no other initdb.
func TestArchPGPrepareRunsTheInitdbCommandThatNamesTheMethods(t *testing.T) {
	data, err := os.ReadFile("service_prepare.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	start := strings.Index(source, "func prepareArchPostgreSQLContext(")
	if start < 0 {
		t.Fatal("prepareArchPostgreSQLContext is not in service_prepare.go")
	}
	body := source[start:]
	if end := strings.Index(body, "\n}\n"); end >= 0 {
		body = body[:end]
	}
	if !strings.Contains(body, "archPGInitdbCommand(dataDir)") {
		t.Fatalf("prepareArchPostgreSQLContext does not run archPGInitdbCommand:\n%s", body)
	}
	if strings.Contains(body, `"initdb"`) {
		t.Fatalf("prepareArchPostgreSQLContext still names initdb itself:\n%s", body)
	}
}

// MariaDB on Arch: mariadb-install-db is told to leave out the sample
// database and the sample accounts (MariaDB's scripts/mariadb_test_db.sql,
// read on 10.11, 11.4 and 11.8).
func TestArchMariaDBInstallDBLeavesOutTheTestDatabaseAndTheAccountsWithoutAName(t *testing.T) {
	want := []string{"mariadb-install-db", "--user=mysql", "--basedir=/usr", "--datadir=/var/lib/mysql", "--skip-test-db"}
	if got := archMariaDBInstallDBCommand("/var/lib/mysql"); !reflect.DeepEqual(got, want) {
		t.Fatalf("mariadb-install-db command = %q, want %q", got, want)
	}
	data, err := os.ReadFile("service_prepare.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	start := strings.Index(source, "func prepareArchMariaDBContext(")
	if start < 0 {
		t.Fatal("prepareArchMariaDBContext is not in service_prepare.go")
	}
	body := source[start:]
	if end := strings.Index(body, "\n}\n"); end >= 0 {
		body = body[:end]
	}
	if !strings.Contains(body, "archMariaDBInstallDBCommand(dataDir)") || strings.Contains(body, `"mariadb-install-db"`) {
		t.Fatalf("prepareArchMariaDBContext does not run archMariaDBInstallDBCommand:\n%s", body)
	}
}

// --- the recogniser -----------------------------------------------------------

func TestPGHBAIsInitdbTrustRecognisesWhatInitdbWritesFor16To18(t *testing.T) {
	for _, sample := range pgHBASamples {
		for _, ipv6 := range []bool{true, false} {
			content := initdbPGHBA(t, sample, "trust", "trust", ipv6)
			if !pgHBAIsInitdbTrust(content) {
				t.Fatalf("%s ipv6=%v: initdb's unconfigured file was not recognised", sample, ipv6)
			}
			// A change to comments or blank lines only leaves the rules as
			// initdb wrote them.
			comments := strings.Replace(content, "# IPv4 local connections:\n", "# IPv4 local connections (the owner's note)\n\n", 1) + "# end\n"
			if !pgHBAIsInitdbTrust(comments) {
				t.Fatalf("%s ipv6=%v: a comments-only change was not recognised", sample, ipv6)
			}
		}
	}
}

func TestPGHBAIsInitdbTrustRefusesAnyOtherRules(t *testing.T) {
	base := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	ipv4Line := "host    all             all             127.0.0.1/32            trust\n"
	replLine := "local   replication     all                                     trust\n"
	if !strings.Contains(base, ipv4Line) || !strings.Contains(base, replLine) {
		t.Fatal("the sample does not hold the expected rule lines")
	}
	cases := map[string]string{
		"one method edited":   strings.Replace(base, ipv4Line, "host    all             all             127.0.0.1/32            md5\n", 1),
		"one extra rule":      base + "host    all             all             10.0.0.0/8              scram-sha-256\n",
		"one extra trust":     base + "host    shop            shop            127.0.0.1/32            trust\n",
		"a rule removed":      strings.Replace(base, replLine, "", 1),
		"one ::1 line only":   strings.Replace(base, "host    replication     all             ::1/128                 trust\n", "", 1),
		"reordered":           strings.Replace(strings.Replace(base, ipv4Line, "", 1), replLine, replLine+ipv4Line, 1),
		"an address widened":  strings.Replace(base, "127.0.0.1/32", "127.0.0.1/8", 1),
		"a quoted keyword":    strings.Replace(base, "local   all             all ", "local   \"all\"           all ", 1),
		"a list":              strings.Replace(base, "local   all             all ", "local   all             all,postgres ", 1),
		"an include":          base + "include_if_exists extra.conf\n",
		"a continued line":    strings.Replace(base, ipv4Line, "host    all             all             \\\n127.0.0.1/32 trust\n", 1),
		"the configured file": initdbPGHBA(t, "pg_hba.conf.sample-18", "peer", "scram-sha-256", true),
		"empty":               "",
		"comments only":       "# nothing here\n",
	}
	for name, content := range cases {
		if pgHBAIsInitdbTrust(content) {
			t.Errorf("%s: recognised as initdb's unconfigured file", name)
		}
		if _, ok := pgHBAInitdbRewrite(content, "scram-sha-256", "postgres"); ok {
			t.Errorf("%s: the rewrite accepted it", name)
		}
	}
}

// convertedPGHBA is what the conversion writes from initdbPGHBA(sample,
// "trust", "trust", ipv6) (third fix round): initdb's comment stays; before
// initdb's "local all all" line the administrator's line by peer, in the
// same columns; that line and the host lines get method; the local
// replication line gets peer. The ::1 lines initdb commented out are
// comments and keep their word.
// sampleAdminLine is the administrator's line made from the sample's local
// line: the user column, then the method in the sample's column 65 where the
// name leaves room.
func sampleAdminLine(user string) string {
	return "local   all             " + user + strings.Repeat(" ", max(1, 40-len(user))) + "peer\n"
}

func convertedPGHBA(t *testing.T, sample, method string, ipv6 bool) string {
	t.Helper()
	want := initdbPGHBAWithComment(t, sample, "peer", method, ipv6, initdbComment)
	localAll := "local   all             all                                     peer\n"
	if strings.Count(want, localAll) != 1 {
		t.Fatalf("%s: initdb's local line is not there once", sample)
	}
	want = strings.Replace(want, localAll,
		sampleAdminLine("postgres")+"local   all             all                                     "+method+"\n", 1)
	if !ipv6 {
		for _, rule := range []string{"#host    all             all             ::1/128                 ", "#host    replication     all             ::1/128                 "} {
			want = strings.Replace(want, rule+method+"\n", rule+"trust\n", 1)
		}
	}
	return want
}

// CelikPanel's own remote-access block is set aside only while its checksum
// verifies; the rewrite touches only rule lines outside it. A block edited by
// hand, or a block beside an owner's rule, makes the file the owner's.
func TestPGHBAManagedRemoteAccessBlock(t *testing.T) {
	initdb := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	blockLine := `hostssl "shop" "shop" 198.51.100.0/24 scram-sha-256`
	withBlock, err := dbremote.SpliceHBA(initdb, []string{blockLine})
	if err != nil {
		t.Fatal(err)
	}

	// Intact: recognised, and only initdb's method words change.
	if !pgHBAIsInitdbTrust(withBlock) {
		t.Fatal("initdb's rules with CelikPanel's intact block were not recognised")
	}
	got, ok := pgHBAInitdbRewrite(withBlock, "scram-sha-256", "postgres")
	if !ok {
		t.Fatal("not rewritten")
	}
	want, err := dbremote.SpliceHBA(convertedPGHBA(t, "pg_hba.conf.sample-18", "scram-sha-256", true), []string{blockLine})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("rewrite =\n%s\nwant\n%s", got, want)
	}
	if lines, err := dbremote.CurrentHBALines(got); err != nil || len(lines) != 1 || lines[0] != blockLine {
		t.Fatalf("the block after the rewrite = %q (%v), want it as it was and verifying", lines, err)
	}
	fake := newFakePGLocalAuth(t, withBlock)
	if change := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); change == nil || change.State != transport.PostgreSQLLocalAuthChanged || fake.written != want {
		t.Fatalf("step = %+v, written =\n%s", change, fake.written)
	}
	// Lab, D2: the page keeps saying the change while CelikPanel's block
	// changes or goes (and comes back); an owner's line ends it.
	for _, lines := range [][]string{nil, {blockLine, `hostssl "app" "app" 192.0.2.1/32 scram-sha-256`}, {blockLine}} {
		if fake.content, err = dbremote.SpliceHBA(fake.content, lines); err != nil {
			t.Fatal(err)
		}
		if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthChanged {
			t.Fatalf("block %q: page = %+v, want the change", lines, page)
		}
	}
	if fake.content += "host all all 10.0.0.0/8 md5\n"; readArchPGLocalAuth(fake.ops()) != nil {
		t.Fatal("an owner's line beside the block: the change is still said")
	}

	// Edited by hand: the checksum no longer verifies, the file is the owner's.
	edited := strings.Replace(withBlock, "198.51.100.0/24", "0.0.0.0/0", 1)
	ownerLine := withBlock + "host    all             all             10.0.0.0/8              trust\n"
	for name, content := range map[string]string{"edited block": edited, "block and an owner's line": ownerLine} {
		if pgHBAIsInitdbTrust(content) {
			t.Errorf("%s: recognised as initdb's", name)
		}
		if _, ok := pgHBAInitdbRewrite(content, "scram-sha-256", "postgres"); ok {
			t.Errorf("%s: rewritten", name)
		}
		fake := newFakePGLocalAuth(t, content)
		if change := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); change != nil || fake.writes != 0 {
			t.Errorf("%s: step = %+v, writes %d", name, change, fake.writes)
		}
		// The page says what PostgreSQL reads: initdb's first local line.
		if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Line == 0 {
			t.Errorf("%s: page = %+v, want owner", name, page)
		}
	}

	// Third fix round (review 3, L6): a block that verifies but holds a line
	// of another shape than CelikPanel writes is not set aside: the file is
	// the owner's, and the page names the trust line PostgreSQL reads.
	for name, line := range map[string]string{
		"a local trust":         `local "all" "all" trust`,
		"hostssl with trust":    `hostssl "shop" "shop" 198.51.100.0/24 trust`,
		"host without TLS":      `host "shop" "shop" 198.51.100.0/24 scram-sha-256`,
		"two databases":         `hostssl "shop","x" "shop" 198.51.100.0/24 scram-sha-256`,
		"an address not a CIDR": `hostssl "shop" "shop" example.com scram-sha-256`,
		"unquoted names":        `hostssl shop shop 198.51.100.0/24 scram-sha-256`,
	} {
		odd, err := dbremote.SpliceHBA(initdb, []string{line})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, _, ok := pgHBAManagedBlock(odd); ok {
			t.Errorf("%s: the block was set aside", name)
		}
		if pgHBAIsInitdbTrust(odd) {
			t.Errorf("%s: recognised as initdb's", name)
		}
		fake := newFakePGLocalAuth(t, odd)
		if change := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); change != nil || fake.writes != 0 {
			t.Errorf("%s: step = %+v, writes %d", name, change, fake.writes)
		}
	}
	for _, line := range []string{blockLine, `hostssl "my db" "app\"x" 2001:db8::/32 scram-sha-256`} {
		if !pgHBAManagedLine(line) {
			t.Errorf("CelikPanel's own line %q was refused", line)
		}
	}
}

// --- the rewrite --------------------------------------------------------------

func TestPGHBAInitdbRewriteChangesOnlyTheMethods(t *testing.T) {
	for _, sample := range pgHBASamples {
		for _, ipv6 := range []bool{true, false} {
			for _, method := range []string{"scram-sha-256", "md5"} {
				before := initdbPGHBA(t, sample, "trust", "trust", ipv6)
				got, ok := pgHBAInitdbRewrite(before, method, "postgres")
				if !ok {
					t.Fatalf("%s ipv6=%v %s: not rewritten", sample, ipv6, method)
				}
				// Third fix round: the administrator's line by peer before
				// initdb's "local all all", which gets the host method like
				// the host lines; local replication by peer. Every other byte,
				// initdb's comment included, stays.
				want := convertedPGHBA(t, sample, method, ipv6)
				if got != want {
					t.Fatalf("%s ipv6=%v %s: rewrite =\n%s\nwant\n%s", sample, ipv6, method, got, want)
				}
				if strings.Count(got, "\n") != strings.Count(before, "\n")+1 {
					t.Fatalf("%s ipv6=%v %s: not exactly one line added", sample, ipv6, method)
				}
				if pgHBAIsInitdbTrust(got) {
					t.Fatalf("%s ipv6=%v %s: the rewritten file is still recognised", sample, ipv6, method)
				}
				rules := parsedFakeHBARules(t, got)
				if rule, found := pgHBALocalTrust(rules, nil, nil); found {
					t.Fatalf("%s ipv6=%v %s: line %d still lets a local sign-in in", sample, ipv6, method, rule.line)
				}
				// The configuration editor's own checks accept the change.
				if refusal := validateHBACandidate(before, got); refusal != nil {
					t.Fatalf("%s ipv6=%v %s: the editor refuses the rewrite: %v", sample, ipv6, method, refusal)
				}
				if refusal := hbaLockoutRefusal(before, got); refusal != nil {
					t.Fatalf("%s ipv6=%v %s: the rewrite takes the local administrator access away: %v", sample, ipv6, method, refusal)
				}
			}
		}
	}

	// Line endings, spacing and a comment after a rule are kept byte for byte.
	odd := "# mine\r\n" +
		"local all all trust # trust me\r\n" +
		"host\tall\tall\t127.0.0.1/32\ttrust  \r\n" +
		"host all all ::1/128 trust\r\n" +
		"local replication all trust\r\n" +
		"host replication all 127.0.0.1/32 trust\r\n" +
		"host replication all ::1/128 trust"
	want := "# mine\r\n" +
		"local all postgres peer\r\n" +
		"local all all scram-sha-256 # trust me\r\n" +
		"host\tall\tall\t127.0.0.1/32\tscram-sha-256  \r\n" +
		"host all all ::1/128 scram-sha-256\r\n" +
		"local replication all peer\r\n" +
		"host replication all 127.0.0.1/32 scram-sha-256\r\n" +
		"host replication all ::1/128 scram-sha-256"
	if got, ok := pgHBAInitdbRewrite(odd, "scram-sha-256", "postgres"); !ok || got != want {
		t.Fatalf("rewrite = %q (%v), want %q", got, ok, want)
	}

	// The administrator role's name is read, not assumed: a plain name as it
	// is (the columns kept where they can be), another in double quotes, a
	// keyword quoted; a name pg_hba.conf cannot hold is not written.
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	for admin, line := range map[string]string{
		"pgadmin":               sampleAdminLine("pgadmin"),
		"a":                     sampleAdminLine("a"),
		"pg admin":              sampleAdminLine(`"pg admin"`),
		"all":                   sampleAdminLine(`"all"`),
		"replication":           sampleAdminLine(`"replication"`),
		strings.Repeat("r", 40): "local   all             " + strings.Repeat("r", 40) + " peer\n",
	} {
		got, ok := pgHBAInitdbRewrite(before, "scram-sha-256", admin)
		if !ok || !strings.Contains(got, line+"local   all             all                                     scram-sha-256\n") {
			t.Errorf("admin %q: rewrite ok=%v, want the line %q before initdb's", admin, ok, line)
		}
	}
	for _, admin := range []string{"", "a\"b", "a\nb", strings.Repeat("x", 64)} {
		if _, ok := pgHBAInitdbRewrite(before, "scram-sha-256", admin); ok {
			t.Errorf("admin %q: rewritten", admin)
		}
	}
}

// Decision 1 of the third fix round, the converted file as a whole for the
// PostgreSQL 18 sample: the rule lines before and after, for the IPv4 and
// IPv6 form and the IPv4-only form, with and without CelikPanel's
// remote-access block (whose lines stay byte for byte).
func TestPGHBAInitdbRewriteTheConvertedRules(t *testing.T) {
	const blockLine = `hostssl "shop" "shop" 198.51.100.0/24 scram-sha-256`
	rulesOf := func(content string) string {
		var out []string
		for _, line := range strings.Split(content, "\n") {
			if trimmed := strings.TrimSpace(line); trimmed != "" && !strings.HasPrefix(trimmed, "# ") && trimmed != "#" && !strings.HasPrefix(trimmed, "# TYPE") {
				if strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "#host") && !strings.HasPrefix(trimmed, dbremote.HBABeginMarker) && !strings.HasPrefix(trimmed, dbremote.HBAEndMarker) {
					continue
				}
				out = append(out, line)
			}
		}
		return strings.Join(out, "\n")
	}
	both := sampleAdminLine("postgres") +
		"local   all             all                                     scram-sha-256\n" +
		"host    all             all             127.0.0.1/32            scram-sha-256\n" +
		"host    all             all             ::1/128                 scram-sha-256\n" +
		"local   replication     all                                     peer\n" +
		"host    replication     all             127.0.0.1/32            scram-sha-256\n" +
		"host    replication     all             ::1/128                 scram-sha-256"
	ipv4 := sampleAdminLine("postgres") +
		"local   all             all                                     scram-sha-256\n" +
		"host    all             all             127.0.0.1/32            scram-sha-256\n" +
		"#host    all             all             ::1/128                 trust\n" +
		"local   replication     all                                     peer\n" +
		"host    replication     all             127.0.0.1/32            scram-sha-256\n" +
		"#host    replication     all             ::1/128                 trust"
	for name, tc := range map[string]struct {
		ipv6, block bool
		want        string
	}{
		"IPv4 and IPv6":            {true, false, both},
		"IPv4 only":                {false, false, ipv4},
		"IPv4 and IPv6 with block": {true, true, both},
		"IPv4 only with block":     {false, true, ipv4},
	} {
		before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", tc.ipv6)
		if tc.block {
			var err error
			if before, err = dbremote.SpliceHBA(before, []string{blockLine}); err != nil {
				t.Fatal(err)
			}
		}
		got, ok := pgHBAInitdbRewrite(before, "scram-sha-256", "postgres")
		if !ok {
			t.Fatalf("%s: not rewritten", name)
		}
		rules := rulesOf(got)
		t.Logf("%s, before:\n%s\nafter:\n%s", name, rulesOf(before), rules)
		if !strings.HasPrefix(rules, tc.want) {
			t.Fatalf("%s: rules =\n%s\nwant first\n%s", name, rules, tc.want)
		}
		if tc.block {
			lines, err := dbremote.CurrentHBALines(got)
			if err != nil || len(lines) != 1 || lines[0] != blockLine || !strings.HasSuffix(got, before[strings.Index(before, dbremote.HBABeginMarker):]) {
				t.Fatalf("%s: the block after the rewrite = %q (%v)", name, lines, err)
			}
		} else if rules != tc.want {
			t.Fatalf("%s: rules =\n%s\nwant\n%s", name, rules, tc.want)
		}
	}
}

// --- what the running PostgreSQL reads ------------------------------------------

func TestPGHBALocalTrustJudgesTheRulesPostgreSQLReads(t *testing.T) {
	cases := []struct {
		name    string
		content string
		line    int
	}{
		{"a local trust after a narrower rule", "local all postgres peer\nlocal shop shop trust\n", 2},
		{"hostssl over 127.0.0.0/8", "host all all 127.0.0.1/32 scram-sha-256\nhostssl all all 127.0.0.0/8 trust\n", 2},
		{"127.0.0.2, another loopback address", "host all all 127.0.0.2/32 trust\n", 1},
		{"::1", "host all all ::1/128 trust\n", 1},
		{"every IPv6 address", "host all all ::/0 trust\n", 1},
		{"every IPv4 address", "host all all 0.0.0.0/0 trust\n", 1},
		{"samehost", "host all all samehost trust\n", 1},
		{"samenet", "host all all samenet trust\n", 1},
		{"all", "host all all all trust\n", 1},
		{"localhost by name", "host all all localhost trust\n", 1},
		{"a mask over loopback", "host all all 127.0.0.1 255.0.0.0 trust\n", 1},
		{"the server's own address", "host all all 203.0.113.5/32 trust\n", 1},
		{"a range holding the server's own address", "host all all 203.0.113.0/24 trust\n", 1},
		{"a name that resolves to the server", "host all all me.example.com trust\n", 1},
		{"a name that does not resolve", "host all all nowhere.invalid trust\n", 1},
		{"a domain suffix", "host all all .example.com trust\n", 1},
		{"after comments", "# comment\n\nlocal all all trust # owner\n", 3},
		{"another network", "host all all 10.0.0.0/8 trust\n", 0},
		{"a password method", "host all all 127.0.0.1 255.255.255.255 md5\n", 0},
		{"another /24", "host all all 192.168.1.1 255.255.255.0 trust\n", 0},
		{"a name elsewhere", "host all all db.example.com trust\n", 0},
		{"checked first by an earlier local rule", "local all all peer\nlocal all all trust\n", 0},
		{"checked first by an earlier host rule", "host all all 127.0.0.1/32 scram-sha-256\nhost all all 127.0.0.1/32 trust\n", 0},
		{"an earlier rule for one database only", "local shop all peer\nlocal all all trust\n", 2},
		// Third fix round (review 3, M2): "all" does not cover replication
		// connections, and "replication" covers nothing else.
		{"local replication trust after local all all", "local all all peer\nlocal replication all trust\n", 2},
		{"host replication trust after host all all", "host all all 127.0.0.1/32 scram-sha-256\nhost replication all 127.0.0.1/32 trust\n", 2},
		{"local all trust after local replication", "local replication all peer\nlocal all all trust\n", 2},
		{"replication checked first by an earlier replication rule", "local replication all peer\nlocal replication all trust\n", 0},
		{"replication checked first, host", "host replication all 127.0.0.1/32 md5\nhost replication all 127.0.0.1/32 trust\n", 0},
		{"replication for one user only first", "local replication app peer\nlocal replication all trust\n", 2},
		{"the converted file", "local all postgres peer\nlocal all all scram-sha-256\nhost all all 127.0.0.1/32 scram-sha-256\nlocal replication all peer\nhost replication all 127.0.0.1/32 scram-sha-256\n", 0},
		{"configured", "local all all peer\nhost all all 127.0.0.1/32 scram-sha-256\n", 0},
		{"reject", "local all all reject\n", 0},
		{"empty", "", 0},
	}
	for _, tc := range cases {
		fake := newFakePGLocalAuth(t, tc.content)
		page := readArchPGLocalAuth(fake.ops())
		if tc.line == 0 {
			if page != nil {
				t.Errorf("%s: page = %+v, want nothing", tc.name, page)
			}
			continue
		}
		if page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Line != tc.line || page.Path != fakePGHBAPath {
			t.Errorf("%s: page = %+v, want owner at line %d", tc.name, page, tc.line)
		}
	}

	// A rule from an included file is named by its own file and line.
	fake := newFakePGLocalAuth(t, "local all all peer\ninclude_if_exists extra.conf\n")
	fake.extraRules = []string{"rule=host\x1ftrust\x1f127.0.0.1\x1f255.255.255.255\x1f--N-\x1f4\x1f/var/lib/postgres/data/extra.conf"}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Path != "/var/lib/postgres/data/extra.conf" || page.Line != 4 {
		t.Fatalf("include: page = %+v", page)
	}

	// The running PostgreSQL reads another file: that file is judged, and the
	// step does not touch the one it does not read.
	fake = newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.hbaFile = "/srv/pg/pg_hba.conf"
	fake.extraRules = []string{"rule=local\x1ftrust\x1f\x1f\x1fn-N-\x1f7\x1f/srv/pg/pg_hba.conf"}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Path != "/srv/pg/pg_hba.conf" || page.Line != 7 {
		t.Fatalf("another file: page = %+v", page)
	}
	if change := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); change != nil || fake.writes != 0 {
		t.Fatalf("another file: step = %+v, writes %d", change, fake.writes)
	}
}

// Third fix round (review 3, L2): a line the running PostgreSQL refuses keeps
// its older rules in force; the page says it could not check, with the file
// and the line, never silence, and the step changes nothing it cannot judge.
func TestReadArchPGLocalAuthSaysALineIsRefused(t *testing.T) {
	fake := newFakePGLocalAuth(t, "local all all peer\nhost all all 127.0.0.1/32 scram-sha-256\nhost all all 127.0.0.1/33 md5\n")
	fake.refused = 3
	page := readArchPGLocalAuth(fake.ops())
	if page == nil || page.State != transport.PostgreSQLLocalAuthUnknown || page.Code != transport.PostgreSQLLocalAuthCodeRefused || page.Line != 3 || page.Path != fakePGHBAPath {
		t.Fatalf("page = %+v, want could not check, refused line 3", page)
	}
	// The same where the server reads another file.
	fake.hbaFile = "/srv/pg/pg_hba.conf"
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.Code != transport.PostgreSQLLocalAuthCodeRefused || page.Path != "/srv/pg/pg_hba.conf" {
		t.Fatalf("another file: page = %+v", page)
	}
	if !strings.Contains(archPGRulesStatement, "WHERE error IS NOT NULL") || !strings.Contains(archPGRulesStatement, "WHERE error IS NULL") {
		t.Fatalf("the statement does not ask for refused lines apart:\n%s", archPGRulesStatement)
	}
}

// Lab (6 Dec 2026) and sixth review, M1: the one remedy the page gives for a
// file left to the server's administrator (dbconf.localAuth.fix, read from the
// page's English words), followed as worded, is a file the Access rules
// editor's check of the local postgres way in accepts and that lets nothing
// in unchecked: initdb's rules put back, the same with a renamed
// administrator role, an owner's file. The earlier words, a password method
// on initdb's local line alone or the renamed role alone by peer, are refused.
func TestPGLocalAuthRemedyIsAcceptedByTheEditor(t *testing.T) {
	words, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "i18n", "screens", "dbConfig", "en.ts"))
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`'dbconf\.localAuth\.fix': '[^']*“(local all \{admins\} peer)” first, give every “trust” line a password method`).FindSubmatch(words)
	if match == nil {
		t.Fatal("the remedy is not in the page's words as this test follows it")
	}
	trust := regexp.MustCompile(`\btrust\b`)
	initdb := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	noResolve := func(string) ([]net.IP, error) { return nil, errors.New("no such host") }
	for name, tc := range map[string]struct{ file, admins string }{
		"initdb's rules put back":    {initdb, "postgres"},
		"a renamed administrator":    {initdb, "pgadmin,postgres"},
		"an owner's file with trust": {initdb + "host    shop            shop            10.0.0.0/8              scram-sha-256\n", "postgres"},
	} {
		for _, method := range []string{"scram-sha-256", "md5"} {
			followed := strings.ReplaceAll(string(match[1]), "{admins}", tc.admins) + "\n" + trust.ReplaceAllString(tc.file, method)
			if refusal := hbaLockoutRefusal(tc.file, followed); refusal != nil {
				t.Errorf("%s, %s: the editor refuses the remedy: %+v", name, method, refusal)
			}
			if rule, found := pgHBALocalTrust(parsedFakeHBARules(t, followed), nil, noResolve); found {
				t.Errorf("%s, %s: line %d still lets sign-ins in unchecked", name, method, rule.line)
			}
		}
	}
	for name, followed := range map[string]string{
		"a password method on the local line": regexp.MustCompile(`(?m)^(local\s+all\s+all\s+)trust`).ReplaceAllString(initdb, "${1}scram-sha-256"),
		"the renamed role alone by peer":      "local all pgadmin peer\n" + trust.ReplaceAllString(initdb, "scram-sha-256"),
	} {
		if followed == initdb || hbaLockoutRefusal(initdb, followed) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// Fifth review, L1: a cluster whose administrator role is not named postgres
// (or has a name the file cannot hold) is left to the server's administrator
// with a reason of its own, decided before anything is written or an account
// is opened: no button, no retry, the same first time at every start (one
// activity line); a start after the role is named postgres again goes on.
func TestCloseArchPGLocalAuthLeavesAClusterWhoseAdministratorIsNotPostgres(t *testing.T) {
	for _, admin := range []string{"pgadmin", "pg\"admin"} {
		fake := newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
		fake.admin = admin
		for _, pass := range []archPGLocalAuthPass{{auto: true}, pgAccountsReady} {
			got := closeArchPGLocalAuth(fake.ops(), pass)
			if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Code != transport.PostgreSQLLocalAuthCodeAdminRole || got.Retry || got.NeedsAccounts ||
				!reflect.DeepEqual(got.Names, []string{admin}) || got.At != "2026-12-06T03:00:00Z" || fake.writes != 0 || fake.asked("'rec='") != 0 {
				t.Fatalf("%q %+v: step = %+v, writes %d", admin, pass, got, fake.writes)
			}
		}
		if record := readPGLocalAuthRecordForTest(t); record.Phase != "" || record.Failure == nil || record.Failure.Code != transport.PostgreSQLLocalAuthCodeAdminRole {
			t.Fatalf("%q: record = %+v", admin, record)
		}
		if page := readArchPGLocalAuth(fake.ops()); page == nil || page.Code != transport.PostgreSQLLocalAuthCodeAdminRole || page.Retry {
			t.Fatalf("%q: page = %+v, want admin_role without a retry", admin, page)
		}
		// A later start, PostgreSQL stopped: the same answer, its first time.
		fake.now, fake.down = fake.now.Add(time.Hour), true
		if got := closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{auto: true}); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeAdminRole || got.At != "2026-12-06T03:00:00Z" {
			t.Fatalf("%q: a later start = %+v", admin, got)
		}
		fake.down = false
		if got := closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{auto: true}); got == nil || got.At != "2026-12-06T03:00:00Z" {
			t.Fatalf("%q: a later start = %+v", admin, got)
		}
		// The role is named postgres again: the next start goes on.
		fake.admin = "postgres"
		if got := closeArchPGLocalAuth(fake.ops(), pgAutoReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged || fake.writes != 1 {
			t.Fatalf("%q: after the rename = %+v", admin, got)
		}
	}
}

// PostgreSQL stopped: never silence where only it can judge the file; a file
// without any rule it would need to judge says nothing.
func TestReadArchPGLocalAuthSaysItCouldNotCheckWhenPostgreSQLIsStopped(t *testing.T) {
	fake := newFakePGLocalAuth(t, "local all all peer\nhost all all 127.0.0.1/32 trust\n")
	fake.down = true
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthUnknown || page.Code != transport.PostgreSQLLocalAuthCodePGDown {
		t.Fatalf("page = %+v, want could not check (pg_down)", page)
	}
	fake.content = "local all all peer\ninclude extra.conf\n"
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthUnknown {
		t.Fatalf("include: page = %+v, want could not check", page)
	}
	fake.content = "local all all peer\nhost all all 127.0.0.1/32 scram-sha-256\n"
	if page := readArchPGLocalAuth(fake.ops()); page != nil {
		t.Fatalf("configured: page = %+v, want nothing", page)
	}
	// initdb's file is pending whatever PostgreSQL does.
	fake.content = initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthPending || !page.Retry {
		t.Fatalf("initdb's: page = %+v, want pending", page)
	}
}

// --- the step -----------------------------------------------------------------

func TestCloseArchPGLocalAuthChangesTheUnconfiguredFileOnce(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-16-17", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)

	if got := readArchPGLocalAuth(fake.ops()); got == nil || got.State != transport.PostgreSQLLocalAuthPending || got.Path != fakePGHBAPath || !got.Retry {
		t.Fatalf("before the step the page reads %+v, want pending", got)
	}
	got := closeArchPGLocalAuth(fake.ops(), pgAutoReady)
	if got == nil || got.State != transport.PostgreSQLLocalAuthChanged || got.HostMethod != "scram-sha-256" || got.Path != fakePGHBAPath ||
		got.Backup != "pg_hba.conf.celikpanel-backup-20261206T030000Z" || got.At != "2026-12-06T03:00:00Z" {
		t.Fatalf("step = %+v, want changed with scram-sha-256, the backup and the time", got)
	}
	if fake.writes != 1 {
		t.Fatalf("writes = %d, want 1", fake.writes)
	}
	want := convertedPGHBA(t, "pg_hba.conf.sample-16-17", "scram-sha-256", true)
	if fake.written != want {
		t.Fatalf("written =\n%s\nwant\n%s", fake.written, want)
	}
	// The write replaces the very file that was read, with its owner and mode.
	pre := fake.pre
	if pre.Path != fakePGHBAPath || !pre.Exists || pre.Mode != 0o600 || !pre.OwnerKnown || pre.UID != 970 || pre.GID != 970 ||
		string(pre.Data) != before || pre.SHA256 != digestDNSBytes([]byte(before)) {
		t.Fatalf("the write's preimage = %+v", pre)
	}
	// The Agent's record: the digests before and after, the backup, the time.
	record := readPGLocalAuthRecordForTest(t)
	if record.Phase != pgLocalAuthDone || record.Path != fakePGHBAPath || record.Before != digestDNSBytes([]byte(before)) ||
		record.After != digestDNSBytes([]byte(want)) || record.Backup != got.Backup || record.At != got.At || record.Failure != nil {
		t.Fatalf("record = %+v", record)
	}
	if change := pgLocalAuthChange(record); !reflect.DeepEqual(change, got) {
		t.Fatalf("the record's change = %+v, want the step's %+v", change, got)
	}
	if info, err := os.Stat(pgLocalAuthRecordPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the record's mode: %v %v", info, err)
	}

	// Once: the changed file is no longer the unconfigured one, so a second
	// run neither asks nor writes.
	queries := len(fake.queries)
	if again := closeArchPGLocalAuth(fake.ops(), pgAutoReady); again != nil {
		t.Fatalf("second run = %+v, want nothing", again)
	}
	if fake.writes != 1 || len(fake.queries) != queries {
		t.Fatalf("second run wrote %d times and asked %d times", fake.writes-1, len(fake.queries)-queries)
	}
	// Fourth review, M1: afterwards the page says since when and who the
	// administrator is; the record keeps the name the peer line got.
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthChanged || page.At != got.At ||
		page.Admin != "postgres" || got.Admin != "postgres" || record.Admin != "postgres" || page.Retry {
		t.Fatalf("after the step the page reads %+v (step %+v), want the change with its time and administrator", page, got)
	}
	// Lab, D2: CelikPanel's own remote-access block added later does not end it.
	plain := fake.content
	if fake.content, _ = dbremote.SpliceHBA(plain, []string{`hostssl "shop" "shop" 192.0.2.1/32 scram-sha-256`}); readArchPGLocalAuth(fake.ops()) == nil {
		t.Fatal("with CelikPanel's remote-access block the page says nothing")
	}
	// An edit of the file (the owner's) ends that line: nothing to say.
	fake.content = plain + "# the owner's comment\n"
	if page := readArchPGLocalAuth(fake.ops()); page != nil {
		t.Fatalf("after the owner's edit the page reads %+v, want nothing", page)
	}
}

func TestCloseArchPGLocalAuthLeavesOtherFamiliesAlone(t *testing.T) {
	for _, family := range []string{"apt", "dnf", "zypper", "apk", ""} {
		fake := newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
		fake.family = family
		if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got != nil {
			t.Fatalf("%q: step = %+v", family, got)
		}
		if got := readArchPGLocalAuth(fake.ops()); got != nil {
			t.Fatalf("%q: page = %+v", family, got)
		}
		if fake.reads != 0 || fake.writes != 0 || len(fake.queries) != 0 {
			t.Fatalf("%q: read %d, wrote %d, asked %d times", family, fake.reads, fake.writes, len(fake.queries))
		}
	}
}

func TestCloseArchPGLocalAuthNeverWritesTheOwnersFile(t *testing.T) {
	initdb := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	owner := initdb + "host    shop            shop            10.0.0.0/8              scram-sha-256\n"
	fake := newFakePGLocalAuth(t, owner)
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got != nil {
		t.Fatalf("step = %+v, want nothing", got)
	}
	wantLine := strings.Count(initdb[:strings.Index(initdb, "local   all")], "\n") + 1
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Line != wantLine || page.Retry {
		t.Fatalf("page = %+v, want owner at line %d", page, wantLine)
	}
	if fake.writes != 0 || fake.asked("pg_authid") != 0 {
		t.Fatalf("the owner's file was written %d times, the pre-check asked %d times", fake.writes, fake.asked("pg_authid"))
	}

	// An owner's file without trust on the socket or loopback: nothing to say.
	fake.content = "local all all peer\nhost all all 127.0.0.1/32 scram-sha-256\nhost all all 10.0.0.0/8 trust\n"
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got != nil {
		t.Fatalf("step = %+v, want nothing", got)
	}
	if page := readArchPGLocalAuth(fake.ops()); page != nil {
		t.Fatalf("page = %+v, want nothing", page)
	}
	if fake.writes != 0 {
		t.Fatalf("the owner's file was written")
	}

	// No file: no PostgreSQL made by CelikPanel here.
	fake.readErr = os.ErrNotExist
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got != nil {
		t.Fatalf("missing file: step = %+v", got)
	}
	if page := readArchPGLocalAuth(fake.ops()); page != nil {
		t.Fatalf("missing file: page = %+v", page)
	}
}

// A role that can sign in with a password kept in the older md5 form would
// be refused by scram-sha-256; md5 still checks every password. New passwords
// kept as md5 choose md5 too.
func TestCloseArchPGLocalAuthChoosesMd5WhileARoleKeepsAnOlderPassword(t *testing.T) {
	for name, set := range map[string]func(*fakePGLocalAuth){
		"a role keeps an md5 password": func(f *fakePGLocalAuth) { f.md5 = "2" },
		"new passwords are kept md5":   func(f *fakePGLocalAuth) { f.enc = "md5" },
	} {
		before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", false)
		fake := newFakePGLocalAuth(t, before)
		set(fake)
		got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady)
		if got == nil || got.State != transport.PostgreSQLLocalAuthChanged || got.HostMethod != "md5" {
			t.Fatalf("%s: step = %+v, want changed with md5", name, got)
		}
		want := convertedPGHBA(t, "pg_hba.conf.sample-18", "md5", false)
		if fake.written != want {
			t.Fatalf("%s: written =\n%s\nwant\n%s", name, fake.written, want)
		}
	}
}

func TestCloseArchPGLocalAuthChangesNothingWhenSomeoneWouldBeRefused(t *testing.T) {
	cases := []struct {
		name    string
		set     func(*fakePGLocalAuth)
		code    string
		names   []string
		more    int
		passing bool
	}{
		{name: "PostgreSQL does not answer", set: func(f *fakePGLocalAuth) { f.down = true }, code: transport.PostgreSQLLocalAuthCodePGDown, passing: true},
		{name: "no count", set: func(f *fakePGLocalAuth) { f.md5 = "" }, code: transport.PostgreSQLLocalAuthCodePGAnswer, passing: true},
		{name: "no administrator named", set: func(f *fakePGLocalAuth) { f.admin = "" }, code: transport.PostgreSQLLocalAuthCodePGAnswer, passing: true},
		// Third fix round: programs seen over the socket are not a failure
		// that passes by itself.
		{name: "a socket session of another role", set: func(f *fakePGLocalAuth) { f.socket = []string{"postgres", "shop"} }, code: transport.PostgreSQLLocalAuthCodeSockets, names: []string{"shop"}},
		{name: "login roles without a password", set: func(f *fakePGLocalAuth) { f.nopassword = []string{"zed", "app", "shop", "reports"} },
			code: transport.PostgreSQLLocalAuthCodeNoPassword, names: []string{"app", "reports", "shop"}, more: 1},
	}
	for _, tc := range cases {
		before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
		fake := newFakePGLocalAuth(t, before)
		tc.set(fake)
		got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady)
		if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Code != tc.code || !reflect.DeepEqual(got.Names, tc.names) ||
			got.More != tc.more || got.Retry != tc.passing || !strings.Contains(got.Detail, "nothing was changed") {
			t.Fatalf("%s: step = %+v, want failed %s %v+%d", tc.name, got, tc.code, tc.names, tc.more)
		}
		if fake.writes != 0 {
			t.Fatalf("%s: the file was written", tc.name)
		}
		// The page says the same, for this file, from the Agent's record.
		page := readArchPGLocalAuth(fake.ops())
		if page == nil || page.State != transport.PostgreSQLLocalAuthFailed || page.Code != got.Code || !reflect.DeepEqual(page.Names, got.Names) || page.Retry != tc.passing {
			t.Fatalf("%s: page = %+v, want the step's failure", tc.name, page)
		}
		// A file changed since (by the owner) is judged afresh; roles seen over
		// the socket are not forgotten by it.
		fake.content = before + "# the owner looked\n"
		page = readArchPGLocalAuth(fake.ops())
		if tc.code == transport.PostgreSQLLocalAuthCodeSockets {
			if page == nil || page.Code != transport.PostgreSQLLocalAuthCodeSockets || page.Retry || !reflect.DeepEqual(page.Names, tc.names) {
				t.Fatalf("%s: page after an edit = %+v, want the roles still named", tc.name, page)
			}
		} else if page == nil || page.State != transport.PostgreSQLLocalAuthPending {
			t.Fatalf("%s: page after an edit = %+v, want pending", tc.name, page)
		}
	}

	// A session is compared with the cluster's administrator role, the one
	// peer lets in after the change: a role merely named like a system account
	// (root, http) is asked for its password then, so it is named; a session
	// of the administrator role is not.
	fake := newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.socket = []string{"postgres", "root", "http"}
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeSockets || !reflect.DeepEqual(got.Names, []string{"http", "root"}) {
		t.Fatalf("roles named like system accounts: step = %+v, want them named", got)
	}
	// Another administrator role: the cluster is left to the server's
	// administrator (fifth review, L1); the role seen is still remembered.
	fake = newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.admin, fake.socket = "pgadmin", []string{"pgadmin", "postgres"}
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeAdminRole ||
		!reflect.DeepEqual(readPGLocalAuthRecordForTest(t).Sockets, []string{"postgres"}) {
		t.Fatalf("another administrator role: step = %+v, want admin_role with postgres remembered", got)
	}
	fake = newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.socket = []string{"postgres"}
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("socket postgres: step = %+v, want changed", got)
	}
}

// Third fix round, decision 2 (review 3, H1): a program seen signed in over
// the socket is remembered by role name, across restarts; no automatic try
// converts the cluster later, even while the program is not connected; the
// administrator's press converts it once the page has named them, even with
// such sessions open.
func TestCloseArchPGLocalAuthNeverConvertsBehindASeenProgram(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)
	fake.socket = []string{"shopuser"}
	first := closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{auto: true})
	if first == nil || first.Code != transport.PostgreSQLLocalAuthCodeSockets || first.Retry || !reflect.DeepEqual(first.Names, []string{"shopuser"}) {
		t.Fatalf("start step = %+v, want socket_sessions without a retry", first)
	}
	if record := readPGLocalAuthRecordForTest(t); !reflect.DeepEqual(record.Sockets, []string{"shopuser"}) || record.SocketsAt != "2026-12-06T03:00:00Z" {
		t.Fatalf("record = %+v, want the role remembered", record)
	}
	// The program disconnects; a restart; the hourly round and later starts
	// try with the accounts ready: nothing is asked, nothing is written.
	fake.socket = nil
	for hour := 1; hour <= 3; hour++ {
		restarted := *fake
		restarted.queries = nil
		restarted.now = fake.now.Add(time.Duration(hour) * time.Hour)
		got := closeArchPGLocalAuth(restarted.ops(), pgAutoReady)
		if got == nil || got.Code != transport.PostgreSQLLocalAuthCodeSockets || got.Retry || got.At != first.At || restarted.writes != 0 || len(restarted.queries) != 0 {
			t.Fatalf("hour %d: step = %+v, writes %d, asked %d times", hour, got, restarted.writes, len(restarted.queries))
		}
		if page := readArchPGLocalAuth(restarted.ops()); page == nil || page.Code != transport.PostgreSQLLocalAuthCodeSockets || page.Retry {
			t.Fatalf("hour %d: page = %+v, want no retry", hour, page)
		}
	}
	// The record is gone only with the change: an owner's comment edit keeps
	// the roles named.
	fake.content = before + "# a comment\n"
	if got := closeArchPGLocalAuth(fake.ops(), pgAutoReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeSockets || fake.writes != 0 {
		t.Fatalf("after a comment edit: step = %+v", got)
	}
	// Fourth review, L4: a press that meets a role the page has not named
	// names it, with the day the first was seen, and changes nothing.
	fake.socket = []string{"shopuser", "reports"}
	got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady)
	if got == nil || got.Code != transport.PostgreSQLLocalAuthCodeSockets || !reflect.DeepEqual(got.Names, []string{"reports", "shopuser"}) ||
		got.At != first.At || fake.writes != 0 {
		t.Fatalf("press meeting a new role: step = %+v, writes %d", got, fake.writes)
	}
	// The next press, with both connected: the change is made.
	got = closeArchPGLocalAuth(fake.ops(), pgAccountsReady)
	if got == nil || got.State != transport.PostgreSQLLocalAuthChanged || fake.writes != 1 {
		t.Fatalf("pressed: step = %+v, writes %d", got, fake.writes)
	}
	if record := readPGLocalAuthRecordForTest(t); len(record.Sockets) != 0 || record.Phase != pgLocalAuthDone {
		t.Fatalf("record after the change = %+v", record)
	}

	// A press before the page named any role (another failure was shown):
	// the roles are named first, nothing is changed.
	fake = newFakePGLocalAuth(t, before)
	fake.nopassword = []string{"app"}
	closeArchPGLocalAuth(fake.ops(), pgAccountsReady)
	fake.nopassword, fake.socket = nil, []string{"shopuser"}
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeSockets || fake.writes != 0 {
		t.Fatalf("first press after another failure: step = %+v", got)
	}
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("second press: step = %+v", got)
	}

	// Fifth review, N1: the record of the roles is not on disk (its save
	// failed); a later automatic try in the same process still does not
	// convert behind them.
	fake = newFakePGLocalAuth(t, before)
	fake.socket = []string{"shopuser"}
	closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{auto: true})
	if err := os.Remove(pgLocalAuthRecordPath); err != nil {
		t.Fatal(err)
	}
	fake.socket = nil
	// Sixth review, L1: the page names them too, with the button.
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.Code != transport.PostgreSQLLocalAuthCodeSockets || page.Retry ||
		!reflect.DeepEqual(page.Names, []string{"shopuser"}) || page.At != "2026-12-06T03:00:00Z" {
		t.Fatalf("record not saved: page = %+v, want the roles named", page)
	}
	if got := closeArchPGLocalAuth(fake.ops(), pgAutoReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeSockets || fake.writes != 0 {
		t.Fatalf("record not saved: step = %+v, writes %d", got, fake.writes)
	}
	// The automatic try saves them again.
	if record := readPGLocalAuthRecordForTest(t); !reflect.DeepEqual(record.Sockets, []string{"shopuser"}) || record.Failure == nil {
		t.Fatalf("record not saved: record after the automatic try = %+v", record)
	}

	// The passing code list no longer holds socket_sessions.
	if transport.PostgreSQLLocalAuthPassing(transport.PostgreSQLLocalAuthCodeSockets) {
		t.Fatal("socket_sessions passes by itself")
	}
}

// The pre-check also reads the roles that can sign in with no password (the
// engine's own administrator account, oid 10, apart) and replication
// sessions; it never selects a stored password for output.
func TestArchPGLocalAuthStatementAsksForRolesWithoutAPasswordAndReplication(t *testing.T) {
	// Third fix round: a role whose password has expired counts like one
	// without a password; the administrator role is read by its oid.
	if !strings.Contains(archPGLocalAuthStatement, "'nopassword=' || rolname FROM pg_authid WHERE rolcanlogin AND (rolpassword IS NULL OR rolvaliduntil < now()) AND oid <> 10") {
		t.Fatalf("the statement does not list login roles without a password:\n%s", archPGLocalAuthStatement)
	}
	if !strings.Contains(archPGLocalAuthStatement, "'admin=' || rolname FROM pg_authid WHERE oid = 10") {
		t.Fatalf("the statement does not read the administrator role:\n%s", archPGLocalAuthStatement)
	}
	if !strings.Contains(archPGLocalAuthStatement, "backend_type IN ('client backend', 'walsender')") {
		t.Fatalf("the statement does not count replication sessions:\n%s", archPGLocalAuthStatement)
	}
	if !strings.Contains(archPGLocalAuthStatement, "current_setting('password_encryption')") {
		t.Fatalf("the statement does not ask how new passwords are kept:\n%s", archPGLocalAuthStatement)
	}
	for _, statement := range strings.Split(archPGLocalAuthStatement, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		selected, _, ok := strings.Cut(statement, " FROM ")
		if !ok {
			selected = statement
		}
		if strings.Contains(selected, "rolpassword") || strings.Contains(selected, "passwd") {
			t.Fatalf("a password column is selected for output: %q", statement)
		}
	}
}

// CelikPanel's own account is opened by the Panel only when the change is
// about to run (third fix round, decisions 3 and 9): without its word the
// step answers NeedsAccounts, records nothing and is tried again by the
// hourly round; nothing asks for it where nothing would change. A word that
// the account could not be opened stops the change with its reason.
func TestCloseArchPGLocalAuthWaitsForThePanelsOwnAccount(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)
	for _, auto := range []bool{true, false} {
		got := closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{auto: auto})
		if got == nil || got.State != transport.PostgreSQLLocalAuthPending || !got.NeedsAccounts || !got.Retry || fake.writes != 0 {
			t.Fatalf("auto=%v, no word: step = %+v, want pending with NeedsAccounts", auto, got)
		}
		if record := readPGLocalAuthRecordForTest(t); record.Failure != nil || record.Phase != "" {
			t.Fatalf("auto=%v, no word: record = %+v, want nothing recorded", auto, record)
		}
		if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthPending || !page.Retry || page.NeedsAccounts {
			t.Fatalf("auto=%v, no word: page = %+v, want pending, tried again", auto, page)
		}
	}
	// Where nothing would change, the Panel is never asked for its account.
	for name, content := range map[string]string{
		"the owner's file":  before + "host    shop            shop            10.0.0.0/8              scram-sha-256\n",
		"already converted": convertedPGHBA(t, "pg_hba.conf.sample-18", "scram-sha-256", true),
	} {
		other := newFakePGLocalAuth(t, content)
		if got := closeArchPGLocalAuth(other.ops(), archPGLocalAuthPass{auto: true}); got != nil && got.NeedsAccounts {
			t.Fatalf("%s: step = %+v asks for the Panel's account", name, got)
		}
	}
	for name, pass := range map[string]archPGLocalAuthPass{
		"not ready": {accounts: &transport.PGLocalAccounts{Detail: "CelikPanel could not open its own account on this server's PostgreSQL: refused"}},
	} {
		got := closeArchPGLocalAuth(fake.ops(), pass)
		if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Code != transport.PostgreSQLLocalAuthCodePanelAccount || got.Retry {
			t.Fatalf("%s: step = %+v, want failed panel_account", name, got)
		}
		if got.Detail != pass.accounts.Detail {
			t.Fatalf("%s: detail = %q", name, got.Detail)
		}
		if fake.writes != 0 || fake.content != before {
			t.Fatalf("%s: the file was written", name)
		}
	}
	// The automatic round does not try a failure that needs someone again.
	queries := len(fake.queries)
	if got := closeArchPGLocalAuth(fake.ops(), pgAutoReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodePanelAccount || len(fake.queries) != queries {
		t.Fatalf("automatic round: %+v, asked %d times", got, len(fake.queries)-queries)
	}
	// Try again with the account open: changed.
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("try again = %+v, want changed", got)
	}
	if record := readPGLocalAuthRecordForTest(t); record.Failure != nil {
		t.Fatalf("the failure was not forgotten: %+v", record.Failure)
	}
}

// A file CelikPanel changed that is initdb's again is the server owner's
// undo: never changed again, no button.
func TestCloseArchPGLocalAuthLeavesTheOwnersUndo(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)
	if got := closeArchPGLocalAuth(fake.ops(), pgAutoReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("step = %+v", got)
	}
	fake.content = before
	for _, pass := range []archPGLocalAuthPass{pgAutoReady, pgAccountsReady} {
		got := closeArchPGLocalAuth(fake.ops(), pass)
		if got == nil || got.State != transport.PostgreSQLLocalAuthOwnerRestored || got.Retry {
			t.Fatalf("auto=%v: step = %+v, want owner_restored", pass.auto, got)
		}
	}
	if fake.writes != 1 {
		t.Fatalf("the owner's undo was written: %d writes", fake.writes)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwnerRestored || page.Retry {
		t.Fatalf("page = %+v, want owner_restored", page)
	}
	// The change stays in the record for the activity record.
	if change := pgLocalAuthChange(readPGLocalAuthRecordForTest(t)); change == nil || change.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("the record's change = %+v", change)
	}
}

// A replaced file PostgreSQL has not confirmed reading is seen and finished;
// a failure survives a restart of the Agent alone.
func TestCloseArchPGLocalAuthFinishesAReplacedFileAndKeepsAFailureAcrossARestart(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)
	fake.neverLoads = true
	got := closeArchPGLocalAuth(fake.ops(), pgAutoReady)
	if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Code != transport.PostgreSQLLocalAuthCodeNotLoaded || !got.Retry {
		t.Fatalf("step = %+v, want failed not_loaded, tried again by itself", got)
	}
	record := readPGLocalAuthRecordForTest(t)
	if record.Phase != pgLocalAuthConverting || record.After != digestDNSBytes([]byte(fake.content)) || record.Backup == "" {
		t.Fatalf("record = %+v", record)
	}

	// A restart: a new process reads the same record.
	restarted := *fake
	restarted.queries = nil
	if page := readArchPGLocalAuth(restarted.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthFailed || page.Code != transport.PostgreSQLLocalAuthCodeNotLoaded || page.At != got.At {
		t.Fatalf("after a restart the page reads %+v, want the failure", page)
	}
	restarted.neverLoads = false
	restarted.now = fake.now.Add(time.Hour)
	done := closeArchPGLocalAuth(restarted.ops(), pgAutoReady)
	if done == nil || done.State != transport.PostgreSQLLocalAuthChanged || done.At != "2026-12-06T04:00:00Z" {
		t.Fatalf("finish = %+v, want changed", done)
	}
	if restarted.writes != 1 || restarted.reloads != 1 {
		t.Fatalf("finish wrote %d times, reloaded %d times; want the one write and one reload", restarted.writes, restarted.reloads)
	}
	if page := readArchPGLocalAuth(restarted.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthChanged || page.At != done.At {
		t.Fatalf("page = %+v, want the change", page)
	}

	// Fourth review, L1: the Agent stopped after the replace of a press
	// made over remembered programs (the record keeps their names and no
	// failure): the page never says the file is as it was; it is pending,
	// and the hourly round finishes it.
	fake = newFakePGLocalAuth(t, before)
	fake.neverLoads = true
	after := convertedPGHBA(t, "pg_hba.conf.sample-18", "scram-sha-256", true)
	fake.content = after
	if err := savePGLocalAuthRecord(pgLocalAuthRecord{Path: fakePGHBAPath, Phase: pgLocalAuthConverting, Before: digestDNSBytes([]byte(before)),
		After: digestDNSBytes([]byte(after)), HostMethod: "scram-sha-256", Admin: "postgres", At: "2026-12-06T03:00:00Z",
		Sockets: []string{"shopuser"}, SocketsAt: "2026-12-05T10:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthPending || !page.Retry {
		t.Fatalf("replaced over remembered programs: page = %+v, want pending with a retry", page)
	}
	fake.neverLoads = false
	if got := closeArchPGLocalAuth(fake.ops(), pgAutoReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged || fake.writes != 0 || fake.reloads != 1 {
		t.Fatalf("hourly round: %+v, writes %d, reloads %d; want it finished", got, fake.writes, fake.reloads)
	}

	// A non-passing failure survives a restart and is not tried by the
	// automatic round.
	fake = newFakePGLocalAuth(t, before)
	fake.nopassword = []string{"app"}
	first := closeArchPGLocalAuth(fake.ops(), pgAutoReady)
	fake.now = fake.now.Add(time.Hour)
	again := *fake
	again.queries = nil
	if got := closeArchPGLocalAuth(again.ops(), pgAutoReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeNoPassword || got.At != first.At || len(again.queries) != 0 {
		t.Fatalf("after a restart: %+v, asked %d times", got, len(again.queries))
	}
	// Pressed, the same failure keeps its first time.
	if got := closeArchPGLocalAuth(again.ops(), pgAccountsReady); got == nil || got.At != first.At {
		t.Fatalf("pressed: %+v, want the first time %s", got, first.At)
	}
}

func TestCloseArchPGLocalAuthAFailedWriteLeavesTheFileAndIsShown(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-16-17", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)
	fake.writeErr = errors.New("the service could not reload with the new configuration file;\n the previous file is back in place and loaded")
	got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady)
	if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Code != transport.PostgreSQLLocalAuthCodeWrite || got.Retry ||
		got.Detail != "the service could not reload with the new configuration file; the previous file is back in place and loaded" {
		t.Fatalf("step = %+v, want the write's failure on one line", got)
	}
	if record := readPGLocalAuthRecordForTest(t); record.Phase != "" {
		t.Fatalf("the earlier file is back, yet the record says %+v", record)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthFailed || page.Code != got.Code {
		t.Fatalf("page = %+v, want the failure", page)
	}
	// Try again succeeds: the failure is forgotten.
	fake.writeErr = nil
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("try again = %+v, want changed", got)
	}

	// The editor could not put the earlier file back: CelikPanel's file is
	// there, so the state is "replaced, not confirmed read" (third fix round,
	// review 3, L1: never "as it was"), tried again by itself; the record
	// keeps the change, and the next run finishes it.
	fake = newFakePGLocalAuth(t, before)
	fake.writeErr, fake.writeLeaves = errors.New("the previous file could not be put back"), true
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeNotLoaded || !got.Retry ||
		!strings.Contains(got.Detail, "the file was replaced and the earlier one could not be put back") {
		t.Fatalf("left: step = %+v", got)
	}
	if record := readPGLocalAuthRecordForTest(t); record.Phase != pgLocalAuthConverting {
		t.Fatalf("left: record = %+v, want converting", record)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthFailed || page.Code != transport.PostgreSQLLocalAuthCodeNotLoaded {
		t.Fatalf("left: page = %+v", page)
	}
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged || fake.writes != 1 {
		t.Fatalf("left: next run = %+v after %d writes", got, fake.writes)
	}

	// A file that cannot be read is said, never written.
	fake.readErr = errors.New("permission denied")
	writes := fake.writes
	for _, page := range []*transport.PostgreSQLLocalAuth{closeArchPGLocalAuth(fake.ops(), pgAccountsReady), readArchPGLocalAuth(fake.ops())} {
		if page == nil || page.State != transport.PostgreSQLLocalAuthUnknown || page.Code != transport.PostgreSQLLocalAuthCodeUnreadable {
			t.Fatalf("unreadable: %+v", page)
		}
	}
	if fake.writes != writes {
		t.Fatal("an unreadable file was written")
	}

	// Fourth review, L6: the write failed and the file cannot be read back:
	// "could not check", never "as it was"; the record of the change stays.
	fake = newFakePGLocalAuth(t, before)
	fake.writeErr = errors.New("the service could not reload with the new configuration file")
	ops := fake.ops()
	write := ops.write
	ops.write = func(pre dnsFileSnapshot, content []byte) (string, error) {
		backup, err := write(pre, content)
		fake.readErr = errors.New("permission denied")
		return backup, err
	}
	if got := closeArchPGLocalAuth(ops, pgAccountsReady); got == nil || got.State != transport.PostgreSQLLocalAuthUnknown ||
		got.Code != transport.PostgreSQLLocalAuthCodeUnreadable || got.Path != fakePGHBAPath {
		t.Fatalf("not read back: step = %+v, want could not check", got)
	}
	if record := readPGLocalAuthRecordForTest(t); record.Phase != pgLocalAuthConverting || record.Failure != nil {
		t.Fatalf("not read back: record = %+v, want the change kept and no failure", record)
	}
}

// A record that is not CelikPanel's is said, and nothing is changed.
func TestCloseArchPGLocalAuthStopsOnAnUnreadableRecord(t *testing.T) {
	fake := newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	if err := os.MkdirAll(filepath.Dir(pgLocalAuthRecordPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pgLocalAuthRecordPath, []byte(`{"version":9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, got := range []*transport.PostgreSQLLocalAuth{closeArchPGLocalAuth(fake.ops(), pgAccountsReady), readArchPGLocalAuth(fake.ops())} {
		// Third fix round: the state names the record itself, which the
		// page's words say to move aside so that work resumes.
		if got == nil || got.State != transport.PostgreSQLLocalAuthUnknown || got.Code != transport.PostgreSQLLocalAuthCodeRecord || got.Path != pgLocalAuthRecordPath {
			t.Fatalf("state = %+v, want could not check (record) naming the record", got)
		}
	}
	if fake.writes != 0 {
		t.Fatal("written without a record")
	}
}

// What is kept and shown never holds a password.
func TestPGLocalAuthRecordHoldsNoPassword(t *testing.T) {
	if got := pgLocalAuthRedact(`reload failed: password 'hunter2' for "app"`); strings.Contains(got, "hunter2") {
		t.Fatalf("redacted = %q", got)
	}
	if got := pgLocalAuthRedact("ALTER ROLE app PASSWORD=abc123"); strings.Contains(got, "abc123") {
		t.Fatalf("redacted = %q", got)
	}
	if got := pgLocalAuthRedact(strings.Repeat("x", 500)); len(got) > 310 {
		t.Fatalf("not bounded: %d", len(got))
	}
	// Third fix round (review 3, L6): pg_hba.conf's own option names too.
	for _, line := range []string{
		`line 9: host all all 0.0.0.0/0 ldap ldapbindpasswd=hunter2 ldapserver=x`,
		`radiussecrets="hunter2" radiusservers=x`,
		`radiussecret=hunter2`,
		`passwd 'hunter2'`,
		`Secret: hunter2`,
	} {
		if got := pgLocalAuthRedact(line); strings.Contains(got, "hunter2") {
			t.Errorf("redacted %q = %q", line, got)
		}
	}
	fake := newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.writeErr = errors.New("reload failed: password 'hunter2'")
	closeArchPGLocalAuth(fake.ops(), pgAccountsReady)
	data, err := os.ReadFile(pgLocalAuthRecordPath)
	if err != nil {
		t.Fatal(err)
	}
	var record pgLocalAuthRecord
	if json.Unmarshal(data, &record) != nil || strings.Contains(string(data), "hunter2") {
		t.Fatalf("record = %s", data)
	}
}

// The verifiers below were made apart from this code, with Python's hashlib
// (pbkdf2_hmac, hmac, md5) following RFC 5802/7677 and PostgreSQL's md5 form.
const (
	pgTestSCRAMVerifier = "SCRAM-SHA-256$4096:c2FsdHNhbHRzYWx0c2FsdA==$Y2eRFXLWrUnuM8NBTPPoG0Na9Jo+iWz9y0qDnDeJljg=:i9OU/WREaWC16d96s1DBISzhBItqQjA4x+ra3A4ZmKc="
	pgTestSCRAMPassword = "correct horse"
	pgTestMD5Shop       = "md5aeb5f95a724a595a28f5b7de2e2b0f69" // password "s3cret", role "shopuser"
	pgTestMD5Postgres   = "md53175bce1d3201d16594cebf9d7eb3f9d" // password "postgres", role "postgres"
)

func pgTestDigest(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return hex.EncodeToString(sum[:])
}

// Third fix round, decision 5 (review 3, M3): a password is compared with
// PostgreSQL's stored verifier without a sign-in: SCRAM-SHA-256 and md5.
func TestPGVerifierMatchesPostgreSQLsStoredVerifiers(t *testing.T) {
	iterSalt := "4096:c2FsdHNhbHRzYWx0c2FsdA=="
	scram := pgTestDigest(pgTestSCRAMVerifier)
	if !pgVerifierMatches("scram", iterSalt, scram, "anyone", pgTestSCRAMPassword) {
		t.Fatal("the right password does not match its SCRAM verifier")
	}
	if !pgVerifierMatches("scram", iterSalt, strings.ToUpper(scram), "anyone", pgTestSCRAMPassword) {
		t.Fatal("an upper-case digest does not match")
	}
	for name, ok := range map[string]bool{
		"another password":    pgVerifierMatches("scram", iterSalt, scram, "anyone", "correct horsf"),
		"an empty password":   pgVerifierMatches("scram", iterSalt, scram, "anyone", ""),
		"another salt":        pgVerifierMatches("scram", "4096:c2FsdA==", scram, "anyone", pgTestSCRAMPassword),
		"another count":       pgVerifierMatches("scram", "4097:c2FsdHNhbHRzYWx0c2FsdA==", scram, "anyone", pgTestSCRAMPassword),
		"no salt":             pgVerifierMatches("scram", "4096:", scram, "anyone", pgTestSCRAMPassword),
		"a count too large":   pgVerifierMatches("scram", "2000000:c2FsdHNhbHRzYWx0c2FsdA==", scram, "anyone", pgTestSCRAMPassword),
		"a count of zero":     pgVerifierMatches("scram", "0:c2FsdHNhbHRzYWx0c2FsdA==", scram, "anyone", pgTestSCRAMPassword),
		"no separator":        pgVerifierMatches("scram", "4096", scram, "anyone", pgTestSCRAMPassword),
		"another kind":        pgVerifierMatches("other", iterSalt, scram, "anyone", pgTestSCRAMPassword),
		"md5, wrong role":     pgVerifierMatches("md5", "", pgTestDigest(pgTestMD5Shop), "other", "s3cret"),
		"md5, wrong password": pgVerifierMatches("md5", "", pgTestDigest(pgTestMD5Shop), "shopuser", "s3cred"),
		"md5 against SCRAM":   pgVerifierMatches("md5", "", scram, "anyone", pgTestSCRAMPassword),
		"an empty digest":     pgVerifierMatches("scram", iterSalt, "", "anyone", pgTestSCRAMPassword),
	} {
		if ok {
			t.Errorf("%s: matched", name)
		}
	}
	if !pgVerifierMatches("md5", "", pgTestDigest(pgTestMD5Shop), "shopuser", "s3cret") || !pgVerifierMatches("md5", "", pgTestDigest(pgTestMD5Postgres), "postgres", "postgres") {
		t.Fatal("the right password does not match its md5 verifier")
	}
}

// Third fix round, decision 5 (review 3, M3): before the change every local
// PostgreSQL record in use must be able to sign in afterwards; one that
// would be refused stops the change, named by its record name, with no
// credential in any statement, state or record.
func TestCloseArchPGLocalAuthChecksEveryLocalRecordsPassword(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	records := func(shopPassword string) []transport.PGLocalRecord {
		return []transport.PGLocalRecord{
			{Name: "PostgreSQL", Role: "celikpanel", Password: pgTestSCRAMPassword, Port: 5432},
			{Name: "Shop's server", Role: "shopuser", Password: shopPassword},
			{Name: "Reports (typed by the administrator)", Role: "postgres", Password: "postgres", Port: 5432},
		}
	}
	roles := func() map[string]fakePGRole {
		return map[string]fakePGRole{
			"celikpanel": {state: "ok", verifier: pgTestSCRAMVerifier},
			"shopuser":   {state: "ok", verifier: pgTestMD5Shop},
			"postgres":   {state: "ok", verifier: pgTestMD5Postgres},
		}
	}
	newFake := func() *fakePGLocalAuth {
		fake := newFakePGLocalAuth(t, before)
		fake.roles = roles()
		return fake
	}
	pass := func(list []transport.PGLocalRecord) archPGLocalAuthPass {
		return archPGLocalAuthPass{accounts: &transport.PGLocalAccounts{Ready: true, Records: list}}
	}
	secretFree := func(t *testing.T, fake *fakePGLocalAuth, state *transport.PostgreSQLLocalAuth) {
		t.Helper()
		data, _ := os.ReadFile(pgLocalAuthRecordPath)
		text := strings.Join(fake.queries, "\n") + string(data) + fmt.Sprintf("%+v", state)
		for _, secret := range []string{pgTestSCRAMPassword, "s3cret", "wrong-one"} {
			if strings.Contains(text, secret) {
				t.Fatalf("a password reached a statement, the record or the state: %q", secret)
			}
		}
	}

	fake := newFake()
	got := closeArchPGLocalAuth(fake.ops(), pass(records("s3cret")))
	if got == nil || got.State != transport.PostgreSQLLocalAuthChanged || fake.writes != 1 {
		t.Fatalf("every record signs in: step = %+v", got)
	}
	secretFree(t, fake, got)

	for name, tc := range map[string]struct {
		set   func(*fakePGLocalAuth)
		list  []transport.PGLocalRecord
		names []string
	}{
		// Fourth review, L4: named as the account block labels its rows.
		"another password":    {list: records("wrong-one"), names: []string{"shopuser (5432)"}},
		"the role is gone":    {set: func(f *fakePGLocalAuth) { delete(f.roles, "shopuser") }, list: records("s3cret"), names: []string{"shopuser (5432)"}},
		"no password":         {set: func(f *fakePGLocalAuth) { f.roles["shopuser"] = fakePGRole{state: "nopassword"} }, list: records("s3cret"), names: []string{"shopuser (5432)"}},
		"an expired password": {set: func(f *fakePGLocalAuth) { f.roles["shopuser"] = fakePGRole{state: "expired", verifier: pgTestMD5Shop} }, list: records("s3cret"), names: []string{"shopuser (5432)"}},
		"cannot sign in": {set: func(f *fakePGLocalAuth) {
			f.roles["postgres"] = fakePGRole{state: "nologin", verifier: pgTestMD5Postgres}
		}, list: records("s3cret"), names: []string{"postgres (5432)"}},
		"an empty password": {list: records(""), names: []string{"shopuser (5432)"}},
	} {
		fake := newFake()
		if tc.set != nil {
			tc.set(fake)
		}
		got := closeArchPGLocalAuth(fake.ops(), pass(tc.list))
		if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Code != transport.PostgreSQLLocalAuthCodeRecordPassword || got.Retry ||
			!reflect.DeepEqual(got.Names, tc.names) || fake.writes != 0 || !strings.Contains(got.Detail, "nothing was changed") {
			t.Fatalf("%s: step = %+v, writes %d", name, got, fake.writes)
		}
		secretFree(t, fake, got)
		// Not tried again by itself; the press after the fix makes the change.
		if again := closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{auto: true, accounts: pass(records("s3cret")).accounts}); again == nil || again.Code != transport.PostgreSQLLocalAuthCodeRecordPassword || fake.writes != 0 {
			t.Fatalf("%s: automatic round = %+v", name, again)
		}
		fake.roles = roles()
		if fixed := closeArchPGLocalAuth(fake.ops(), pass(records("s3cret"))); fixed == nil || fixed.State != transport.PostgreSQLLocalAuthChanged {
			t.Fatalf("%s: after the fix = %+v", name, fixed)
		}
	}

	// A record of another cluster on this machine is not this file's, nor is
	// one without an account there (fourth review, L5).
	fake = newFake()
	list := append(records("s3cret"), transport.PGLocalRecord{Name: "PostgreSQL 16", Role: "celikpanel", Password: "wrong-one", Port: 5433},
		transport.PGLocalRecord{Name: "Old", Port: 5433, Unopened: true})
	if got := closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{accounts: &transport.PGLocalAccounts{Detail: "could not open", Records: list}}); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("another port: step = %+v", got)
	}
	// One on this port without an account stops it, with the Panel's reason.
	for name, extra := range map[string][]transport.PGLocalRecord{
		"with others":   {{Name: "New", Port: 5432, Unopened: true}},
		"only that one": nil,
	} {
		fake = newFake()
		list := append(append([]transport.PGLocalRecord(nil), records("s3cret")...), extra...)
		if extra == nil {
			list = []transport.PGLocalRecord{{Name: "New", Unopened: true}}
		}
		got := closeArchPGLocalAuth(fake.ops(), archPGLocalAuthPass{accounts: &transport.PGLocalAccounts{Detail: "a system account holds the name", Records: list}})
		if got == nil || got.Code != transport.PostgreSQLLocalAuthCodePanelAccount || got.Detail != "a system account holds the name" || fake.writes != 0 {
			t.Fatalf("%s: unopened here: step = %+v", name, got)
		}
	}
	// Fourth review, L2: a record that names no host reaches PostgreSQL over
	// the local socket; as the administrator role it would be refused after
	// the change, so it stops it, named as the block labels it, even with
	// the right password. Another role there gives its password and passes.
	fake = newFake()
	list = append(records("s3cret"), transport.PGLocalRecord{Name: "Socket admin", Role: "postgres", Password: "postgres", Port: 5432, Socket: true})
	if got := closeArchPGLocalAuth(fake.ops(), pass(list)); got == nil || got.State != transport.PostgreSQLLocalAuthFailed ||
		got.Code != transport.PostgreSQLLocalAuthCodeRecordSocket || got.Retry || !reflect.DeepEqual(got.Names, []string{"postgres (5432)"}) || fake.writes != 0 {
		t.Fatalf("administrator over the socket: step = %+v", got)
	}
	// Lab, D3: two records of the same role and port, one naming a host with
	// a password PostgreSQL does not hold, one over the socket: each is
	// judged, named apart by its host, the socket's reason first.
	fake = newFake()
	two := []transport.PGLocalRecord{{Name: "By address", Role: "postgres", Password: "wrong-one", Host: "127.0.0.1", Port: 5432},
		{Name: "Over the socket", Role: "postgres", Password: "postgres", Port: 5432, Socket: true}}
	if got := closeArchPGLocalAuth(fake.ops(), pass(two)); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeRecordSocket || !reflect.DeepEqual(got.Names, []string{"postgres (5432)"}) {
		t.Fatalf("two records of one role: step = %+v, want the socket's reason", got)
	}
	if got := closeArchPGLocalAuth(fake.ops(), pass(two[:1])); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeRecordPassword ||
		!reflect.DeepEqual(got.Names, []string{"postgres (127.0.0.1:5432)"}) || fake.writes != 0 {
		t.Fatalf("the record by address: step = %+v", got)
	}
	if verdict, _ := archPGRecordsJudge(fake.ops(), append(two, transport.PGLocalRecord{Role: "postgres", Password: "x", Host: "::1"}), "postgres"); !reflect.DeepEqual(verdict.refused, []string{"postgres (127.0.0.1:5432)", "postgres ([::1]:5432)"}) {
		t.Fatalf("refused = %v", verdict.refused)
	}
	fake = newFake()
	list = append(records("s3cret"), transport.PGLocalRecord{Name: "Shop over the socket", Role: "shopuser", Password: "s3cret", Socket: true})
	if got := closeArchPGLocalAuth(fake.ops(), pass(list)); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("another role over the socket: step = %+v", got)
	}
	// PostgreSQL does not answer the check: nothing changes, tried again by
	// itself.
	fake = newFake()
	fake.recordsErr = errors.New("psql: connection lost")
	if got := closeArchPGLocalAuth(fake.ops(), pass(records("s3cret"))); got == nil || got.Code != transport.PostgreSQLLocalAuthCodePGDown || !got.Retry || fake.writes != 0 {
		t.Fatalf("no answer: step = %+v", got)
	}
	// The statement names each role hex-encoded and reads only the
	// verifier's kind, the SCRAM salt and count, and a digest.
	statement := archPGRecordsStatement([]string{"shop'user"})
	if strings.Contains(statement, "shop'user") || !strings.Contains(statement, hex.EncodeToString([]byte("shop'user"))) {
		t.Fatalf("the role is not hex-encoded:\n%s", statement)
	}
	selected, _, _ := strings.Cut(strings.Split(statement, ";\n")[1], " FROM (VALUES")
	if strings.Contains(selected, "|| a.rolpassword") || strings.Contains(selected, "chr(31) || a.rolpassword") || !strings.Contains(selected, "sha256(convert_to(a.rolpassword") {
		t.Fatalf("the stored verifier may be selected for output:\n%s", selected)
	}
}
