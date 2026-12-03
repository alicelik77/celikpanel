package main

import (
	"bytes"
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a (pg_role_names.go): PostgreSQL roles and system accounts keep apart,
// checked again by the Agent before anything is written.

// withPGRoleSeams restores the read's seams after one test.
func withPGRoleSeams(t *testing.T) {
	t.Helper()
	installed, single, authid, lookup := pgSingleServerInstalled, pgSingleServerRoleNames, pgAuthidRead, pgRoleNameAccountLookup
	t.Cleanup(func() {
		pgSingleServerInstalled, pgSingleServerRoleNames, pgAuthidRead, pgRoleNameAccountLookup = installed, single, authid, lookup
	})
}

func pgRoleTestHost(ls string, lsErr error, queries map[int]string, queryErrs map[int]error) pgClusterHost {
	return pgClusterHost{
		family:     func() string { return "apt" },
		lsclusters: func(context.Context) (string, error) { return ls, lsErr },
		query: func(_ context.Context, owner string, port int, database, statement string) (string, error) {
			if owner != "postgres" || database != "postgres" || statement != pgRoleNamesStatement {
				return "", errors.New("an unexpected statement")
			}
			if err := queryErrs[port]; err != nil {
				return "", err
			}
			return queries[port], nil
		},
	}
}

// Every cluster is read: a running one by its own answer, a stopped one
// from its files; one that cannot be read is said with its reason.
func TestPGRoleNamesReadEveryClusterAndSayWhatCouldNotBeRead(t *testing.T) {
	withPGRoleSeams(t)
	pgAuthidRead = func(path string) ([]byte, error) {
		if path != "/var/lib/postgresql/16/old/global/1260" {
			return nil, errors.New("unexpected file " + path)
		}
		return append(pgAuthidPage([]pgRoleRow{{16390, "old_role"}, {16391, "unasked"}}), make([]byte, pgPageSize)...), nil
	}
	ls := "17  main    5432 online postgres /var/lib/postgresql/17/main /var/log/postgresql/postgresql-17-main.log\n" +
		"18  main    5433 online postgres /var/lib/postgresql/18/main /var/log/postgresql/postgresql-18-main.log\n" +
		"16  old     5434 down   postgres /var/lib/postgresql/16/old /var/log/postgresql/postgresql-16-old.log\n" +
		"11  ancient 5435 down   postgres /var/lib/postgresql/11/ancient /var/log/postgresql/postgresql-11-ancient.log\n"
	host := pgRoleTestHost(ls, nil,
		map[int]string{5432: "role=shop_com_main_user\x1ftrue\nrole=nologin_x\x1ffalse\nrole=postgres\x1ftrue\n"},
		map[int]error{5433: errors.New("connection refused")})
	resp := pgRoleNamesRead(context.Background(), host, []string{"shop_com_main_user", "nologin_x", "old_role", "free_name"})
	if !resp.Installed || resp.Error != "" {
		t.Fatalf("resp = %+v", resp)
	}
	got := map[string]transport.PostgreSQLRoleNameFound{}
	for _, hit := range resp.Found {
		got[hit.Name] = hit
	}
	if len(got) != 3 || got["shop_com_main_user"].Cluster != "PostgreSQL 17/main" || !got["shop_com_main_user"].Login ||
		got["nologin_x"].Login || !got["old_role"].FromFiles || got["old_role"].Cluster != "PostgreSQL 16/old" || got["old_role"].Port != 5434 {
		t.Fatalf("found = %+v", resp.Found)
	}
	unread := map[string]string{}
	for _, u := range resp.Unread {
		unread[u.Cluster] = u.Reason
	}
	if len(unread) != 2 || !strings.Contains(unread["PostgreSQL 18/main"], "did not answer") || !strings.Contains(unread["PostgreSQL 11/ancient"], "before PostgreSQL 12") {
		t.Fatalf("unread = %+v", resp.Unread)
	}
	// The site's check: a role of that name refuses; an unread cluster
	// refuses with its reason; a free name on a fully read server passes.
	if code, detail := siteAccountRoleRefusal(resp, "shop_com_main_user"); code != transport.SiteAccountDatabaseRole || detail != "PostgreSQL 17/main" {
		t.Fatalf("role: %q %q", code, detail)
	}
	if code, detail := siteAccountRoleRefusal(resp, "free_name"); code != transport.SiteAccountDatabaseRolesUnread || !strings.Contains(detail, "PostgreSQL 18/main") {
		t.Fatalf("unread: %q %q", code, detail)
	}
	clean := pgRoleTestHost("17  main    5432 online postgres /var/lib/postgresql/17/main log\n", nil, map[int]string{5432: "role=postgres\x1ftrue\n"}, nil)
	if code, _ := siteAccountRoleRefusal(pgRoleNamesRead(context.Background(), clean, []string{"free_name"}), "free_name"); code != "" {
		t.Fatalf("a free name was refused: %s", code)
	}
}

// Review S4: a stopped cluster's role file is read whole or not at all. A
// file one page over the 16 MiB bound (a role on that page) is "unread" with
// its own reason, never a clean prefix that misses the role; so are a size
// that is not whole pages, a short read and a file that grows while read.
func TestPGRoleFileOverTheBoundIsUnreadNotAPrefix(t *testing.T) {
	withPGRoleSeams(t)
	data := t.TempDir()
	if err := os.MkdirAll(filepath.Join(data, "global"), 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(data, "global", "1260")
	write := func(size int64, pages map[int64][]byte) {
		t.Helper()
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := file.Truncate(size); err != nil { // sparse
			t.Fatal(err)
		}
		for at, page := range pages {
			if _, err := file.WriteAt(page, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	ls := "16  old     5434 down   postgres " + data + " /var/log/postgresql/postgresql-16-old.log\n"
	host := pgRoleTestHost(ls, nil, nil, nil)
	asked := []string{"early_role", "late_role"}

	// One page over the bound, a role on that page: unread, nothing found.
	write(pgAuthidReadCap+pgPageSize, map[int64][]byte{
		0:               pgAuthidPage([]pgRoleRow{{16390, "early_role"}}),
		pgAuthidReadCap: pgAuthidPage([]pgRoleRow{{16391, "late_role"}}),
	})
	resp := pgRoleNamesRead(context.Background(), host, asked)
	if len(resp.Found) != 0 || len(resp.Unread) != 1 || resp.Unread[0].Cluster != "PostgreSQL 16/old" ||
		!strings.Contains(resp.Unread[0].Reason, "larger than the 16 MiB") {
		t.Fatalf("over the bound: %+v", resp)
	}
	if code, _ := siteAccountRoleRefusal(resp, "late_role"); code != transport.SiteAccountDatabaseRolesUnread {
		t.Fatalf("a role file over the bound let a site through: %q", code)
	}
	// At the bound exactly, both pages read: both roles are found.
	write(pgAuthidReadCap, map[int64][]byte{
		0:                            pgAuthidPage([]pgRoleRow{{16390, "early_role"}}),
		pgAuthidReadCap - pgPageSize: pgAuthidPage([]pgRoleRow{{16391, "late_role"}}),
	})
	if resp := pgRoleNamesRead(context.Background(), host, asked); len(resp.Found) != 2 || len(resp.Unread) != 0 {
		t.Fatalf("at the bound: %+v", resp)
	}
	// Not a whole number of pages: unread with that reason.
	write(pgPageSize+1, map[int64][]byte{0: pgAuthidPage([]pgRoleRow{{16390, "early_role"}})})
	if resp := pgRoleNamesRead(context.Background(), host, asked); len(resp.Found) != 0 || len(resp.Unread) != 1 ||
		!strings.Contains(resp.Unread[0].Reason, "whole number of 8 KiB pages") {
		t.Fatalf("not whole pages: %+v", resp)
	}
	// A read shorter than the size said, and a file that grew while read.
	page := pgAuthidPage([]pgRoleRow{{16390, "early_role"}})
	if _, err := pgAuthidReadWhole(bytes.NewReader(page[:pgPageSize-1]), pgPageSize); !errors.Is(err, errPGAuthidShortRead) {
		t.Fatalf("short read: %v", err)
	}
	if _, err := pgAuthidReadWhole(bytes.NewReader(append(append([]byte{}, page...), 0)), pgPageSize); !errors.Is(err, errPGAuthidGrewInRead) {
		t.Fatalf("grown: %v", err)
	}
	if got, err := pgAuthidReadWhole(bytes.NewReader(page), pgPageSize); err != nil || len(got) != pgPageSize {
		t.Fatalf("whole: %d %v", len(got), err)
	}
}

// No PostgreSQL: no roles. Clusters that cannot be listed: unread. A name
// CelikPanel does not make is not asked.
func TestPGRoleNamesWithoutPostgreSQLAndWhenItsClustersCannotBeListed(t *testing.T) {
	withPGRoleSeams(t)
	resp := pgRoleNamesRead(context.Background(), pgRoleTestHost("", errPGLsclustersMissing, nil, nil), []string{"a_b"})
	if resp.Installed || len(resp.Found)+len(resp.Unread) != 0 || resp.Error != "" {
		t.Fatalf("without PostgreSQL: %+v", resp)
	}
	if code, _ := siteAccountRoleRefusal(resp, "a_b"); code != "" {
		t.Fatalf("without PostgreSQL a site was refused: %s", code)
	}
	resp = pgRoleNamesRead(context.Background(), pgRoleTestHost("", errors.New("exit status 1"), nil, nil), []string{"a_b"})
	if !resp.Installed || len(resp.Unread) != 1 || !strings.Contains(resp.Unread[0].Reason, "could not be listed") {
		t.Fatalf("unlisted clusters: %+v", resp)
	}
	if code, _ := siteAccountRoleRefusal(resp, "a_b"); code != transport.SiteAccountDatabaseRolesUnread {
		t.Fatalf("unlisted clusters let a site through: %s", code)
	}
	resp = pgRoleNamesRead(context.Background(), pgRoleTestHost("", nil, nil, nil), []string{"a b; DROP"})
	if resp.Error == "" {
		t.Fatalf("a name that is no account was asked: %+v", resp)
	}
	if code, _ := siteAccountRoleRefusal(resp, "a b; DROP"); code != transport.SiteAccountDatabaseRolesUnread {
		t.Fatalf("an asked error let a site through: %s", code)
	}
}

// A host without postgresql-common has one PostgreSQL, read with the Agent's
// own runner; without its server program there is none.
func TestPGRoleNamesOnAHostWithOnePostgreSQL(t *testing.T) {
	withPGRoleSeams(t)
	host := pgClusterHost{family: func() string { return "pacman" }}
	pgSingleServerInstalled = func() bool { return false }
	pgSingleServerRoleNames = func(context.Context) (string, error) {
		t.Fatal("asked a PostgreSQL that is not installed")
		return "", nil
	}
	if resp := pgRoleNamesRead(context.Background(), host, []string{"a_b"}); resp.Installed || len(resp.Found)+len(resp.Unread) != 0 {
		t.Fatalf("not installed: %+v", resp)
	}
	pgSingleServerInstalled = func() bool { return true }
	pgSingleServerRoleNames = func(context.Context) (string, error) { return "role=a_b\x1ftrue\n", nil }
	if resp := pgRoleNamesRead(context.Background(), host, []string{"a_b"}); !resp.Installed || len(resp.Found) != 1 || resp.Found[0].Cluster != "PostgreSQL" {
		t.Fatalf("installed: %+v", resp)
	}
	pgSingleServerRoleNames = func(context.Context) (string, error) { return "", errors.New("could not connect") }
	if resp := pgRoleNamesRead(context.Background(), host, []string{"a_b"}); len(resp.Unread) != 1 {
		t.Fatalf("unread: %+v", resp)
	}
}

// CreateSite refuses an account that is a role's name, or whose roles could
// not be read, before anything is made; the Agent's own operations always
// ask.
func TestCreateSiteRefusesAnAccountThatIsAPostgreSQLRole(t *testing.T) {
	withLifecycleTestBuild(t)
	for _, tc := range []struct {
		what   string
		answer transport.PostgreSQLRoleNamesResponse
		code   string
	}{
		{"a role", transport.PostgreSQLRoleNamesResponse{Installed: true, Found: []transport.PostgreSQLRoleNameFound{{Name: "example_test", Cluster: "PostgreSQL 17/main", Login: true}}}, transport.SiteAccountDatabaseRole},
		{"unread", transport.PostgreSQLRoleNamesResponse{Installed: true, Unread: []transport.PostgreSQLRoleNamesUnread{{Cluster: "PostgreSQL 17/main", Reason: "it did not answer"}}}, transport.SiteAccountDatabaseRolesUnread},
	} {
		req := validLifecycleCreateRequest(t)
		home, _ := hostingpath.SiteHome(req.SubscriptionID, req.DomainID)
		fake := &fakeSiteLifecycle{home: home, failures: map[string]error{}}
		agent := lifecycleTestAgent(t, fake)
		var asked []string
		agent.siteOps.databaseRoles = func(names []string) transport.PostgreSQLRoleNamesResponse { asked = names; return tc.answer }
		reply := &transport.CreateSiteResponse{}
		if err := agent.CreateSite(req, reply); err != nil {
			t.Fatal(err)
		}
		if reply.Success || reply.ErrorCode != tc.code || reply.ErrorDetail == "" || len(asked) != 1 || asked[0] != req.Username {
			t.Fatalf("%s: reply = %#v asked %v", tc.what, reply, asked)
		}
		for _, call := range fake.calls {
			if call != "path-exists" && call != "lookup-user" {
				t.Fatalf("%s: something was made before the refusal: %v", tc.what, fake.calls)
			}
		}
	}
	// A free name goes on to make the account.
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.SubscriptionID, req.DomainID)
	fake := &fakeSiteLifecycle{home: home, failures: map[string]error{}}
	agent := lifecycleTestAgent(t, fake)
	agent.siteOps.databaseRoles = func([]string) transport.PostgreSQLRoleNamesResponse { return transport.PostgreSQLRoleNamesResponse{} }
	if err := agent.CreateSite(req, &transport.CreateSiteResponse{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(fake.calls, ","), "create-user") {
		t.Fatalf("a free name did not go on: %v", fake.calls)
	}
	// The lock is released whatever the outcome: a database user can be made.
	if !accountRoleNamesMu.TryLock() {
		t.Fatal("the account names lock was kept")
	}
	accountRoleNamesMu.Unlock()
	if (&Agent{}).resolvedSiteLifecycleOps().databaseRoles == nil {
		t.Fatal("the Agent's own site operations do not ask for PostgreSQL roles")
	}
}

// A new PostgreSQL user named like a system account is refused before any
// statement runs: the user made with a database and an added user.
func TestNewPostgreSQLUserNamedLikeASystemAccountIsRefused(t *testing.T) {
	withPGRoleSeams(t)
	oldPG, oldClusters := postgreSQLExecStatementOnPort, pgStatementClusters
	t.Cleanup(func() { postgreSQLExecStatementOnPort, pgStatementClusters = oldPG, oldClusters })
	var ran []string
	postgreSQLExecStatementOnPort = func(_ int, statement string) ([]byte, error) { ran = append(ran, statement); return nil, nil }
	pgStatementClusters = func() ([]transport.PostgreSQLCluster, bool) { return nil, false }
	pgRoleNameAccountLookup = func(name string) (*user.User, error) {
		switch name {
		case "shop_com_main_user":
			return &user.User{Username: name, Uid: "2001"}, nil
		case "unreadable_x":
			return nil, errors.New("nsswitch failed")
		}
		return nil, user.UnknownUserError(name)
	}
	resp := &CreateDatabaseResponse{}
	if err := (&Agent{}).createPostgreSQLDatabase(CreateDatabaseRequest{Name: "shop_com_main", User: "shop_com_main_user", Password: "Owner-Passw0rd!12"}, resp); err != nil {
		t.Fatal(err)
	}
	if !resp.NameReserved || !strings.Contains(resp.Error, "without a password") || len(ran) != 0 {
		t.Fatalf("database user: %+v ran %v", resp, ran)
	}
	access := &transport.DatabaseAccessUserResponse{}
	req := &transport.DatabaseAccessUserRequest{Engine: "postgresql", Database: "shop_com_other", Username: "shop_com_main_user", Password: "Read-Passw0rd!123", Access: transport.DatabaseAccessRead}
	if err := (&Agent{}).CreateDatabaseAccessUserV1(req, access); err != nil {
		t.Fatal(err)
	}
	if !access.NameReserved || access.Applied || len(ran) != 0 {
		t.Fatalf("access user: %+v ran %v", access, ran)
	}
	// Accounts that cannot be read refuse too, but say so (not "reserved").
	if refused, reserved, text := refusePGUserNamedLikeAccount("unreadable_x"); !refused || reserved || !strings.Contains(text, "could not be read") {
		t.Fatalf("unreadable: %v %v %q", refused, reserved, text)
	}
	if refused, _, _ := refusePGUserNamedLikeAccount("free_user"); refused {
		t.Fatal("a free name was refused")
	}
}

// Review M4: the real read-only guarantee of the role-names code, pinned on
// its syntax (not a search of words): the one SQL it sends is the constant
// pgRoleNamesStatement, a SELECT with no formatting verb (no name is ever put
// into it); every statement-running call passes that constant and nothing
// else; and the role file is opened with os.Open (read only), never with a
// call that writes, creates, removes or changes a file.
func TestPGRoleNamesRunsOnlyItsOneConstantStatement(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "pg_role_names.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var statement string
	sqlLiterals, runs, opens := 0, 0, 0
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.ValueSpec:
			for i, name := range node.Names {
				if name.Name == "pgRoleNamesStatement" {
					literal, ok := node.Values[i].(*ast.BasicLit)
					if !ok || literal.Kind != token.STRING {
						t.Fatalf("pgRoleNamesStatement is not one string literal")
					}
					statement, _ = strconv.Unquote(literal.Value)
				}
			}
		case *ast.BasicLit:
			if node.Kind == token.STRING {
				text, _ := strconv.Unquote(node.Value)
				if strings.Contains(strings.ToUpper(text), "SELECT ") {
					sqlLiterals++
				}
			}
		case *ast.CallExpr:
			name := ""
			switch fun := node.Fun.(type) {
			case *ast.Ident:
				name = fun.Name
			case *ast.SelectorExpr:
				name = fun.Sel.Name
				if pkg, ok := fun.X.(*ast.Ident); ok && pkg.Name == "os" {
					switch fun.Sel.Name {
					case "Open":
						opens++
					case "Lstat", "Stat", "SameFile":
					default:
						t.Errorf("%s: os.%s in the role-names code", fset.Position(node.Pos()), fun.Sel.Name)
					}
				}
				if pkg, ok := fun.X.(*ast.Ident); ok && (pkg.Name == "exec" && fun.Sel.Name != "LookPath" || pkg.Name == "syscall" || pkg.Name == "unix") {
					t.Errorf("%s: %s.%s in the role-names code", fset.Position(node.Pos()), pkg.Name, fun.Sel.Name)
				}
			}
			if name == "query" || name == "run" {
				runs++
				var last *ast.Ident
				if len(node.Args) > 0 {
					last, _ = node.Args[len(node.Args)-1].(*ast.Ident)
				}
				if last == nil || last.Name != "pgRoleNamesStatement" {
					t.Errorf("%s: %s is given a statement other than pgRoleNamesStatement", fset.Position(node.Pos()), name)
				}
			}
		}
		return true
	})
	if !strings.HasPrefix(statement, "SELECT ") || strings.ContainsAny(statement, "%$") || strings.Count(statement, ";") != 1 || !strings.HasSuffix(statement, ";") {
		t.Fatalf("the statement is not one SELECT without a verb or a parameter: %q", statement)
	}
	for _, word := range []string{"INSERT", "UPDATE", "DELETE", "ALTER", "DROP", "CREATE", "GRANT", "REVOKE", "SET ", "COPY", "DO "} {
		if strings.Contains(strings.ToUpper(statement), word) {
			t.Fatalf("the statement holds %s: %q", word, statement)
		}
	}
	if sqlLiterals != 1 || runs != 2 || opens != 1 {
		t.Fatalf("SQL literals %d (want 1), statement runs %d (want 2: the single server and a cluster), os.Open %d (want 1)", sqlLiterals, runs, opens)
	}
}
