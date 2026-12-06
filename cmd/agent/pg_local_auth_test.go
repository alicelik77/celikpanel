package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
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

// fakeHBARules is what pg_hba_file_rules gives for plain one-line rules: the
// type, method, address and mask (a CIDR split as PostgreSQL splits it),
// whether the rule is for every database and user, the line and the file.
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
		everyone := "some"
		if f[1] == "all" && f[2] == "all" {
			everyone = "all"
		}
		rules = append(rules, "rule="+strings.Join([]string{f[0], method, address, netmask, everyone, fmt.Sprint(i + 1), file}, "\x1f"))
	}
	return rules
}

// fakePGLocalAuth stands for the host: the file, the running PostgreSQL, the
// configuration editor's write and the reload.
type fakePGLocalAuth struct {
	family  string
	content string
	readErr error

	// the running PostgreSQL
	down        bool
	hbaFile     string
	md5, enc    string
	nopassword  []string
	socket      []string
	extraRules  []string
	loaded      int64
	neverLoads  bool
	accounts    map[string]bool
	accountsErr error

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
		family:   "pacman",
		content:  content,
		hbaFile:  fakePGHBAPath,
		md5:      "0",
		enc:      "scram-sha-256",
		accounts: map[string]bool{"root": true, "postgres": true},
		now:      time.Date(2026, 12, 6, 3, 0, 0, 0, time.UTC),
	}
}

func (f *fakePGLocalAuth) answer(statement string) (string, error) {
	if f.down {
		return "", errors.New("psql: could not connect to server")
	}
	var out []string
	switch {
	case strings.Contains(statement, "pg_conf_load_time"):
		out = append(out, fmt.Sprintf("loaded=%d", f.loaded))
	case strings.Contains(statement, "pg_authid"):
		out = append(out, "file="+f.hbaFile, "enc="+f.enc)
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
		accounts: func() (map[string]bool, error) { return f.accounts, f.accountsErr },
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
		if _, ok := pgHBAInitdbRewrite(content, "scram-sha-256"); ok {
			t.Errorf("%s: the rewrite accepted it", name)
		}
	}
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
	got, ok := pgHBAInitdbRewrite(withBlock, "scram-sha-256")
	if !ok {
		t.Fatal("not rewritten")
	}
	want, err := dbremote.SpliceHBA(initdbPGHBAWithComment(t, "pg_hba.conf.sample-18", "peer", "scram-sha-256", true, initdbComment), []string{blockLine})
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

	// Edited by hand: the checksum no longer verifies, the file is the owner's.
	edited := strings.Replace(withBlock, "198.51.100.0/24", "0.0.0.0/0", 1)
	ownerLine := withBlock + "host    all             all             10.0.0.0/8              trust\n"
	for name, content := range map[string]string{"edited block": edited, "block and an owner's line": ownerLine} {
		if pgHBAIsInitdbTrust(content) {
			t.Errorf("%s: recognised as initdb's", name)
		}
		if _, ok := pgHBAInitdbRewrite(content, "scram-sha-256"); ok {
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
}

// --- the rewrite --------------------------------------------------------------

func TestPGHBAInitdbRewriteChangesOnlyTheMethods(t *testing.T) {
	for _, sample := range pgHBASamples {
		for _, ipv6 := range []bool{true, false} {
			for _, method := range []string{"scram-sha-256", "md5"} {
				before := initdbPGHBA(t, sample, "trust", "trust", ipv6)
				got, ok := pgHBAInitdbRewrite(before, method)
				if !ok {
					t.Fatalf("%s ipv6=%v %s: not rewritten", sample, ipv6, method)
				}
				// Exactly what initdb would have written with the methods,
				// except that initdb's comment stays: no byte but a method word
				// changes.
				want := initdbPGHBAWithComment(t, sample, "peer", method, ipv6, initdbComment)
				if !ipv6 {
					// The ::1 lines initdb commented out are comments: they
					// keep their word.
					for _, rule := range []string{"#host    all             all             ::1/128                 ", "#host    replication     all             ::1/128                 "} {
						want = strings.Replace(want, rule+method+"\n", rule+"trust\n", 1)
					}
				}
				if got != want {
					t.Fatalf("%s ipv6=%v %s: rewrite =\n%s\nwant\n%s", sample, ipv6, method, got, want)
				}
				if pgHBAIsInitdbTrust(got) {
					t.Fatalf("%s ipv6=%v %s: the rewritten file is still recognised", sample, ipv6, method)
				}
				var rules []pgHBARule
				for _, raw := range fakeHBARules(got, fakePGHBAPath) {
					parts := strings.Split(strings.TrimPrefix(raw, "rule="), "\x1f")
					rules = append(rules, pgHBARule{kind: parts[0], method: parts[1], address: parts[2], netmask: parts[3], everyone: parts[4] == "all"})
				}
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
		"local all all peer # trust me\r\n" +
		"host\tall\tall\t127.0.0.1/32\tscram-sha-256  \r\n" +
		"host all all ::1/128 scram-sha-256\r\n" +
		"local replication all peer\r\n" +
		"host replication all 127.0.0.1/32 scram-sha-256\r\n" +
		"host replication all ::1/128 scram-sha-256"
	if got, ok := pgHBAInitdbRewrite(odd, "scram-sha-256"); !ok || got != want {
		t.Fatalf("rewrite = %q (%v), want %q", got, ok, want)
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
	fake.extraRules = []string{"rule=host\x1ftrust\x1f127.0.0.1\x1f255.255.255.255\x1fsome\x1f4\x1f/var/lib/postgres/data/extra.conf"}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Path != "/var/lib/postgres/data/extra.conf" || page.Line != 4 {
		t.Fatalf("include: page = %+v", page)
	}

	// The running PostgreSQL reads another file: that file is judged, and the
	// step does not touch the one it does not read.
	fake = newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.hbaFile = "/srv/pg/pg_hba.conf"
	fake.extraRules = []string{"rule=local\x1ftrust\x1f\x1f\x1fall\x1f7\x1f/srv/pg/pg_hba.conf"}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Path != "/srv/pg/pg_hba.conf" || page.Line != 7 {
		t.Fatalf("another file: page = %+v", page)
	}
	if change := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); change != nil || fake.writes != 0 {
		t.Fatalf("another file: step = %+v, writes %d", change, fake.writes)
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
	want, _ := pgHBAInitdbRewrite(before, "scram-sha-256")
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
	if page := readArchPGLocalAuth(fake.ops()); page != nil {
		t.Fatalf("after the step the page reads %+v, want nothing", page)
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
		want, _ := pgHBAInitdbRewrite(before, "md5")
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
		{name: "socket role without an account", set: func(f *fakePGLocalAuth) { f.socket = []string{"postgres", "shop"} }, code: transport.PostgreSQLLocalAuthCodeSockets, names: []string{"shop"}, passing: true},
		{name: "accounts unreadable", set: func(f *fakePGLocalAuth) {
			f.socket = []string{"shop"}
			f.accountsErr = errors.New("open /etc/passwd: permission denied")
		}, code: transport.PostgreSQLLocalAuthCodeAccounts},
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
		// A file changed since (by the owner) is judged afresh.
		fake.content = before + "# the owner looked\n"
		if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthPending {
			t.Fatalf("%s: page after an edit = %+v, want pending", tc.name, page)
		}
	}

	// A socket session whose role is named after a system account is let in by
	// peer, and the engine's own administrator account is never listed as a
	// role without a password: no refusal.
	fake := newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.socket = []string{"postgres"}
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("socket postgres: step = %+v, want changed", got)
	}
}

// The pre-check also reads the roles that can sign in with no password (the
// engine's own administrator account, oid 10, apart) and replication
// sessions; it never selects a stored password for output.
func TestArchPGLocalAuthStatementAsksForRolesWithoutAPasswordAndReplication(t *testing.T) {
	if !strings.Contains(archPGLocalAuthStatement, "'nopassword=' || rolname FROM pg_authid WHERE rolcanlogin AND rolpassword IS NULL AND oid <> 10") {
		t.Fatalf("the statement does not list login roles without a password:\n%s", archPGLocalAuthStatement)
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

// CelikPanel's own account is opened by the Panel before the change: without
// its word that the account is open, nothing is changed, and the state says
// why.
func TestCloseArchPGLocalAuthWaitsForThePanelsOwnAccount(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)
	for name, pass := range map[string]archPGLocalAuthPass{
		"no word":   {},
		"not ready": {accounts: &transport.PGLocalAccounts{Detail: "CelikPanel could not open its own account on this server's PostgreSQL: refused"}},
	} {
		got := closeArchPGLocalAuth(fake.ops(), pass)
		if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || got.Code != transport.PostgreSQLLocalAuthCodePanelAccount || got.Retry {
			t.Fatalf("%s: step = %+v, want failed panel_account", name, got)
		}
		if pass.accounts != nil && got.Detail != pass.accounts.Detail {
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
	if page := readArchPGLocalAuth(restarted.ops()); page != nil {
		t.Fatalf("page = %+v, want nothing", page)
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

	// The editor could not put the earlier file back: the record keeps the
	// change, and the next run finishes it.
	fake = newFakePGLocalAuth(t, before)
	fake.writeErr, fake.writeLeaves = errors.New("the previous file could not be put back"), true
	if got := closeArchPGLocalAuth(fake.ops(), pgAccountsReady); got == nil || got.Code != transport.PostgreSQLLocalAuthCodeWrite {
		t.Fatalf("left: step = %+v", got)
	}
	if record := readPGLocalAuthRecordForTest(t); record.Phase != pgLocalAuthConverting {
		t.Fatalf("left: record = %+v, want converting", record)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthFailed {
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
		if got == nil || got.State != transport.PostgreSQLLocalAuthUnknown || got.Code != transport.PostgreSQLLocalAuthCodeRecord {
			t.Fatalf("state = %+v, want could not check (record)", got)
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
