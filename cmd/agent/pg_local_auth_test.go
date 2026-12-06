package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// testdata/pg_hba holds PostgreSQL's own pg_hba.conf.sample, fetched from
// github.com/postgres/postgres on 5 Dec 2026 (src/backend/libpq/
// pg_hba.conf.sample on REL_16_STABLE, REL_17_STABLE and REL_18_STABLE;
// 16 and 17 are the same file, sha256 773da945...a451; 18 differs only in the
// METHOD comment that adds "oauth", sha256 e3abfe29...c168). initdbPGHBA
// makes from it what initdb's setup_config() (src/bin/initdb/initdb.c on the
// same branches) writes into the new cluster's pg_hba.conf.

// initdbAuthTrustWarning is initdb.c's AUTHTRUST_WARNING (16, 17 and 18).
const initdbAuthTrustWarning = "# CAUTION: Configuring the system for local \"trust\" authentication\n" +
	"# allows any local user to connect as any PostgreSQL user, including\n" +
	"# the database superuser.  If you do not trust all your local users,\n" +
	"# use another authentication method.\n"

var pgHBASamples = []string{"pg_hba.conf.sample-16-17", "pg_hba.conf.sample-18"}

// initdbPGHBA replays setup_config(): the nolocal marker removed, the ::1
// lines commented out where "::1" does not resolve, the methods put in, and
// the CAUTION comment where either method is trust.
func initdbPGHBA(t *testing.T, sample, local, host string, ipv6 bool) string {
	t.Helper()
	comment := ""
	if local == "trust" || host == "trust" {
		comment = initdbAuthTrustWarning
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

// fakePGLocalAuth stands for the host: the file, the running PostgreSQL and
// the configuration editor's write.
type fakePGLocalAuth struct {
	family      string
	content     string
	readErr     error
	answer      string
	queryErr    error
	accounts    map[string]bool
	accountsErr error
	writeErr    error

	reads, writes int
	queries       []string
	written       string
	pre           dnsFileSnapshot
}

const fakePGHBAPath = "/var/lib/postgres/data/pg_hba.conf"

func newFakePGLocalAuth(t *testing.T, content string) *fakePGLocalAuth {
	t.Helper()
	t.Cleanup(func() { archPGLocalAuthRemember(nil, "") })
	archPGLocalAuthRemember(nil, "")
	return &fakePGLocalAuth{
		family:   "pacman",
		content:  content,
		answer:   "file=" + fakePGHBAPath + "\nmd5=0\n",
		accounts: map[string]bool{"root": true, "postgres": true},
	}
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
			return f.answer, f.queryErr
		},
		accounts: func() (map[string]bool, error) { return f.accounts, f.accountsErr },
		write: func(pre dnsFileSnapshot, content []byte) error {
			f.writes++
			f.pre = pre
			if f.writeErr != nil {
				return f.writeErr
			}
			f.written = string(content)
			return nil
		},
	}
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
			if line, ok := pgHBATrustReachesLocal(content); ok {
				t.Fatalf("%s ipv6=%v: line %d still lets a local sign-in in", sample, ipv6, line)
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

// MariaDB on Arch: mariadb-install-db is told to leave out the accounts
// without a name and the test databases every account could use
// (MariaDB's scripts/mariadb_test_db.sql, read on 10.11, 11.4 and 11.8).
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
				// except that initdb's CAUTION comment stays: no byte but a
				// method word changes.
				want := initdbPGHBAWithComment(t, sample, "peer", method, ipv6, initdbAuthTrustWarning)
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
				if line, ok := pgHBATrustReachesLocal(got); ok {
					t.Fatalf("%s ipv6=%v %s: line %d still lets a local sign-in in", sample, ipv6, method, line)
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

// --- trust that still reaches the socket or the loopback address ---------------

func TestPGHBATrustReachesLocal(t *testing.T) {
	cases := []struct {
		content string
		line    int
	}{
		{"local all postgres peer\nlocal shop shop trust\n", 2},
		{"host all all 127.0.0.1/32 scram-sha-256\nhostssl all all 127.0.0.0/8 trust\n", 2},
		{"host all all ::1/128 trust\n", 1},
		{"host all all ::/0 trust\n", 1},
		{"host all all 0.0.0.0/0 trust\n", 1},
		{"host all all samehost trust\n", 1},
		{"host all all samenet trust\n", 1},
		{"host all all all trust\n", 1},
		{"host all all localhost trust\n", 1},
		{"host all all 127.0.0.1 255.0.0.0 trust\n", 1},
		{"# comment\n\nlocal all all trust # owner\n", 3},
		{"host all all 10.0.0.0/8 trust\n", 0},
		{"host all all 127.0.0.1 255.255.255.255 md5\n", 0},
		{"host all all 192.168.1.1 255.255.255.0 trust\n", 0},
		{"host all all example.com trust\n", 0},
		{"host all all \"samehost\" trust\n", 0},
		{"local all all peer\nhost all all 127.0.0.1/32 scram-sha-256\n", 0},
		{"local all all reject\n", 0},
		{"", 0},
	}
	for _, tc := range cases {
		line, ok := pgHBATrustReachesLocal(tc.content)
		if ok != (tc.line != 0) || line != tc.line {
			t.Errorf("%q: line %d (%v), want %d", tc.content, line, ok, tc.line)
		}
	}
}

// --- the step -----------------------------------------------------------------

func TestCloseArchPGLocalAuthChangesTheUnconfiguredFileOnce(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-16-17", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)

	if got := readArchPGLocalAuth(fake.ops()); got == nil || got.State != transport.PostgreSQLLocalAuthPending || got.Path != fakePGHBAPath {
		t.Fatalf("before the step the page reads %+v, want pending", got)
	}
	got := closeArchPGLocalAuth(fake.ops())
	if got == nil || got.State != transport.PostgreSQLLocalAuthChanged || got.HostMethod != "scram-sha-256" || got.Path != fakePGHBAPath {
		t.Fatalf("step = %+v, want changed with scram-sha-256", got)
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

	// Once: the changed file is no longer the unconfigured one, so a second
	// run (after the next panel start) neither asks nor writes.
	fake.content = fake.written
	queries := len(fake.queries)
	if again := closeArchPGLocalAuth(fake.ops()); again != nil {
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
		if got := closeArchPGLocalAuth(fake.ops()); got != nil {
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
	got := closeArchPGLocalAuth(fake.ops())
	wantLine := strings.Count(initdb[:strings.Index(initdb, "local   all")], "\n") + 1
	if got == nil || got.State != transport.PostgreSQLLocalAuthOwner || got.Line != wantLine || got.Path != fakePGHBAPath {
		t.Fatalf("step = %+v, want owner at line %d", got, wantLine)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthOwner || page.Line != wantLine {
		t.Fatalf("page = %+v, want owner at line %d", page, wantLine)
	}
	if fake.writes != 0 || len(fake.queries) != 0 {
		t.Fatalf("the owner's file was written %d times, PostgreSQL asked %d times", fake.writes, len(fake.queries))
	}

	// An owner's file without trust on the socket or loopback: nothing to say.
	fake.content = "local all all peer\nhost all all 127.0.0.1/32 scram-sha-256\nhost all all 10.0.0.0/8 trust\n"
	if got := closeArchPGLocalAuth(fake.ops()); got != nil {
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
	if got := closeArchPGLocalAuth(fake.ops()); got != nil {
		t.Fatalf("missing file: step = %+v", got)
	}
	if page := readArchPGLocalAuth(fake.ops()); page != nil {
		t.Fatalf("missing file: page = %+v", page)
	}
}

// A role that can sign in with a password kept in the older md5 form would
// be refused by scram-sha-256; md5 still checks every password.
func TestCloseArchPGLocalAuthChoosesMd5WhileARoleKeepsAnOlderPassword(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", false)
	fake := newFakePGLocalAuth(t, before)
	fake.answer = "file=" + fakePGHBAPath + "\nmd5=2\n"
	got := closeArchPGLocalAuth(fake.ops())
	if got == nil || got.State != transport.PostgreSQLLocalAuthChanged || got.HostMethod != "md5" {
		t.Fatalf("step = %+v, want changed with md5", got)
	}
	want, _ := pgHBAInitdbRewrite(before, "md5")
	if fake.written != want {
		t.Fatalf("written =\n%s\nwant\n%s", fake.written, want)
	}
}

func TestCloseArchPGLocalAuthChangesNothingWhenSomeoneWouldBeRefused(t *testing.T) {
	file := "file=" + fakePGHBAPath + "\n"
	cases := []struct {
		name        string
		answer      string
		queryErr    error
		accounts    map[string]bool
		accountsErr error
		want        string
	}{
		{name: "PostgreSQL does not answer", queryErr: errors.New("psql: could not connect"), want: "PostgreSQL did not answer"},
		{name: "another file", answer: "file=/srv/pg/pg_hba.conf\nmd5=0\n", want: "/srv/pg/pg_hba.conf"},
		{name: "no count", answer: file, want: "did not say how its passwords are kept"},
		{name: "socket role without an account", answer: file + "md5=0\nsocket=postgres\nsocket=shop\n", want: "local socket as shop"},
		{name: "accounts unreadable", answer: file + "md5=0\nsocket=shop\n", accountsErr: errors.New("open /etc/passwd: permission denied"), want: "accounts could not be read"},
		{name: "TCP role without a password", answer: file + "md5=0\nnopassword=app\n", want: "loopback address as app"},
	}
	for _, tc := range cases {
		before := initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true)
		fake := newFakePGLocalAuth(t, before)
		fake.answer, fake.queryErr, fake.accountsErr = tc.answer, tc.queryErr, tc.accountsErr
		got := closeArchPGLocalAuth(fake.ops())
		if got == nil || got.State != transport.PostgreSQLLocalAuthFailed || !strings.Contains(got.Detail, tc.want) ||
			!strings.Contains(got.Detail, "nothing was changed") {
			t.Fatalf("%s: step = %+v, want failed naming %q", tc.name, got, tc.want)
		}
		if fake.writes != 0 {
			t.Fatalf("%s: the file was written", tc.name)
		}
		// The page says "could not", with the reason, for this file.
		page := readArchPGLocalAuth(fake.ops())
		if page == nil || page.State != transport.PostgreSQLLocalAuthFailed || page.Detail != got.Detail {
			t.Fatalf("%s: page = %+v, want the step's failure", tc.name, page)
		}
		// A file changed since (by the owner) is judged afresh.
		fake.content = before + "# the owner looked\n"
		if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthPending {
			t.Fatalf("%s: page after an edit = %+v, want pending", tc.name, page)
		}
	}

	// A socket session whose role is named after a system account is let in by
	// peer: no refusal.
	fake := newFakePGLocalAuth(t, initdbPGHBA(t, "pg_hba.conf.sample-18", "trust", "trust", true))
	fake.answer = file + "md5=0\nsocket=postgres\n"
	if got := closeArchPGLocalAuth(fake.ops()); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("socket postgres: step = %+v, want changed", got)
	}
}

func TestCloseArchPGLocalAuthAFailedWriteLeavesTheFileAndIsShown(t *testing.T) {
	before := initdbPGHBA(t, "pg_hba.conf.sample-16-17", "trust", "trust", true)
	fake := newFakePGLocalAuth(t, before)
	fake.writeErr = errors.New("the service could not reload with the new configuration file;\n the previous file is back in place and loaded")
	got := closeArchPGLocalAuth(fake.ops())
	if got == nil || got.State != transport.PostgreSQLLocalAuthFailed ||
		got.Detail != "the service could not reload with the new configuration file; the previous file is back in place and loaded" {
		t.Fatalf("step = %+v, want the write's failure on one line", got)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthFailed || page.Detail != got.Detail {
		t.Fatalf("page = %+v, want the failure", page)
	}
	// Try again succeeds: the failure is forgotten.
	fake.writeErr = nil
	if got := closeArchPGLocalAuth(fake.ops()); got == nil || got.State != transport.PostgreSQLLocalAuthChanged {
		t.Fatalf("try again = %+v, want changed", got)
	}
	if page := readArchPGLocalAuth(fake.ops()); page == nil || page.State != transport.PostgreSQLLocalAuthPending {
		t.Fatalf("page with the old file still on disk = %+v, want pending (no stale failure)", page)
	}

	// A file that cannot be read is said, never written.
	fake.readErr = errors.New("permission denied")
	writes := fake.writes
	if got := closeArchPGLocalAuth(fake.ops()); got == nil || got.State != transport.PostgreSQLLocalAuthFailed || !strings.Contains(got.Detail, "could not be read") {
		t.Fatalf("unreadable: step = %+v", got)
	}
	if fake.writes != writes {
		t.Fatal("an unreadable file was written")
	}
}

// The questions asked before the change return counts and role names only:
// no column that holds a stored password is ever selected for output.
func TestArchPGLocalAuthStatementNeverReadsAPasswordOut(t *testing.T) {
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
