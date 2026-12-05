package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
	"github.com/jackc/pgx/v5/pgconn"
)

// alpha.158 (security): a database copied to another cluster is counted and
// loaded as its own user. The cluster administrator's session only reads the
// catalogue and runs CelikPanel's fixed statements; what the database's own
// user could not do is refused before anything is copied.

// superuserTouchesRows: a statement the cluster's administrator ran that
// counts or names one of the customer's tables.
func superuserTouchesRows(f *fakePGHost) string {
	for _, statement := range f.statement {
		lower := strings.ToLower(statement)
		if strings.Contains(lower, "count(") || strings.Contains(lower, "orders") || strings.Contains(lower, "public.users") || strings.Contains(lower, "create table") {
			return statement
		}
	}
	return ""
}

func ownerAsked(s *moveOwnerSessions, port, statement string) bool {
	for _, asked := range s.asked {
		if asked == port+": "+statement {
			return true
		}
	}
	return false
}

func copyChangedSomething(f *fakePGHost) bool {
	for _, statement := range f.statement {
		if strings.HasPrefix(statement, "CREATE DATABASE") || strings.HasPrefix(statement, "BEGIN;") || strings.HasPrefix(statement, "DROP ") {
			return true
		}
	}
	return len(f.streams) != 0
}

// The copy, the source check and the drop: the administrator's session never
// counts or names a customer's table and pg_restore never runs; the owner's
// own session is asked for the counts on both sides and receives the load.
func TestPGMoveNeverReadsOrLoadsACustomersTableAsTheAdministrator(t *testing.T) {
	f, s, _, _ := copyHostWithOwner(t, "public\x1forders\x1f10\npublic\x1fusers\x1f3\n")
	var resp transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), pgMoveRequest(), &resp)
	if !resp.Copied || resp.Error != "" {
		t.Fatalf("copy = %+v", resp)
	}
	if bad := superuserTouchesRows(f); bad != "" {
		t.Fatalf("the administrator's session ran %q", bad)
	}
	for _, stream := range f.streams {
		if strings.HasPrefix(stream, "pg_restore") {
			t.Fatalf("pg_restore ran: %v", f.streams)
		}
	}
	if !ownerAsked(s, "5432", pgOwnerTableCountsStatement) || !ownerAsked(s, "5433", pgOwnerTableCountsStatement) {
		t.Fatalf("the owner's session was not asked for the counts on both sides: %q", s.asked)
	}
	if !s.committed || !strings.Contains(strings.Join(s.loaded, "\n"), "CREATE TABLE public.orders") {
		t.Fatalf("the load did not go through the owner's session: %q", s.loaded)
	}
	for _, signIn := range s.signIns {
		if !strings.HasSuffix(signIn, " shop shop_user owner-secret-pw") {
			t.Fatalf("a sign-in was not the database's own user's: %q", signIn)
		}
	}
	if s.lockHeld {
		t.Fatal("an owner session ran while the account names lock was held")
	}
	lockReleased(t, "copied")

	cluster := transport.PostgreSQLCluster{Version: "17", Name: "main", Port: 5432, Owner: "postgres", Online: true}
	f.statement, s.asked = nil, nil
	var check transport.PostgreSQLSourceCheckResponse
	expect := transport.PostgreSQLSourceExpectation{Writes: *resp.Proof.SourceWrites, Tables: resp.Proof.Tables, TablesTotal: resp.Proof.TablesTotal}
	sourceCheckOn(t, f, cluster, &transport.PostgreSQLSourceCheckRequest{Database: "shop", Port: 5432, Expect: expect, OwnerUser: "shop_user", OwnerPassword: "owner-secret-pw"}, &check)
	if !check.Unchanged || check.Code != "" {
		t.Fatalf("source check = %+v", check)
	}
	if bad := superuserTouchesRows(f); bad != "" || !ownerAsked(s, "5432", pgOwnerTableCountsStatement) {
		t.Fatalf("source check: administrator ran %q; owner asked %q", bad, s.asked)
	}

	f.statement, s.asked = nil, nil
	base := f.answers
	f.answers = func(owner string, port int, database, statement string) (string, error) {
		if statement == `DROP DATABASE "shop";` {
			return "", nil
		}
		return base(owner, port, database, statement)
	}
	var drop transport.PostgreSQLDropResponse
	dropPGDatabase(context.Background(), f.host(), &transport.PostgreSQLDropRequest{Database: "shop", Port: 5432, KeepPort: 5433, ExpectSource: &expect, OwnerUser: "shop_user", OwnerPassword: "owner-secret-pw"}, &drop)
	if drop.ErrorCode != "" && drop.ErrorCode != "DROP_UNPROVED" {
		t.Fatalf("drop = %+v", drop)
	}
	if bad := superuserTouchesRows(f); bad != "" || !ownerAsked(s, "5432", pgOwnerTableCountsStatement) {
		t.Fatalf("drop: administrator ran %q; owner asked %q", bad, s.asked)
	}
}

func sourceCheckOn(t *testing.T, f *fakePGHost, cluster transport.PostgreSQLCluster, req *transport.PostgreSQLSourceCheckRequest, resp *transport.PostgreSQLSourceCheckResponse) {
	t.Helper()
	*resp = transport.PostgreSQLSourceCheckResponse{}
	sourceCheck(context.Background(), f.host(), req, resp)
}

// Every refusal of what the database's own user could not do comes before
// anything is created or copied, with its code and words.
func TestPGMoveRefusesBeforeAnythingWhatTheOwnUserCannotDo(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *transport.PostgreSQLCopyRequest, s *moveOwnerSessions, c *moveCatalogue)
		code  string
		words []string
	}{
		{"no stored password", func(r *transport.PostgreSQLCopyRequest, _ *moveOwnerSessions, _ *moveCatalogue) { r.OwnerPassword = "" },
			"OWNER_ACCOUNT", []string{"holds no user with a stored password for database shop", "Set the password of the database's user in the panel"}},
		{"refused password", func(_ *transport.PostgreSQLCopyRequest, s *moveOwnerSessions, _ *moveCatalogue) {
			s.signInErr = &pgconn.PgError{Code: "28P01", Message: "password authentication failed"}
		}, "OWNER_ACCOUNT", []string{"did not let the user shop_user of database shop sign in on cluster 17/main", "Set that user's password again"}},
		{"administrator role", func(_ *transport.PostgreSQLCopyRequest, s *moveOwnerSessions, _ *moveCatalogue) { s.superuser = "on" },
			"OWNER_IS_ADMINISTRATOR", []string{"is an administrator role of PostgreSQL", "moves this database on the server himself"}},
		{"not the owner by the catalogue", func(r *transport.PostgreSQLCopyRequest, _ *moveOwnerSessions, _ *moveCatalogue) {
			r.OwnerUser = "shop_reader"
		},
			"OWNER_NOT_OWNER", []string{"the user shop_reader CelikPanel holds for database shop is not the database's owner (its owner is shop_user)"}},
		{"not the owner by its own session", func(_ *transport.PostgreSQLCopyRequest, s *moveOwnerSessions, _ *moveCatalogue) {
			s.owner = "someone_else"
		},
			"OWNER_NOT_OWNER", []string{"is not the database's owner"}},
		{"objects of another role", func(_ *transport.PostgreSQLCopyRequest, _ *moveOwnerSessions, c *moveCatalogue) {
			c.others = `[["function","public.f","other_user"],["relation","public.t","postgres"]]`
		}, "FOREIGN_OWNED_OBJECTS", []string{"belong to another user than its owner shop_user", "function public.f (other_user), relation public.t (postgres)"}},
		{"forced row security", func(_ *transport.PostgreSQLCopyRequest, _ *moveOwnerSessions, c *moveCatalogue) {
			c.forced = `["public.secret"]`
		},
			"FORCED_ROW_SECURITY", []string{"FORCE ROW LEVEL SECURITY", "public.secret"}},
		{"extension not installed", func(_ *transport.PostgreSQLCopyRequest, _ *moveOwnerSessions, c *moveCatalogue) {
			c.extensions, c.offered = `["hstore","postgis"]`, `[["hstore",true]]`
		}, "EXTENSION_MISSING", []string{"not installed for PostgreSQL 18", "postgis", "apt search postgresql-18-"}},
		{"extension only an administrator creates", func(_ *transport.PostgreSQLCopyRequest, _ *moveOwnerSessions, c *moveCatalogue) {
			c.extensions, c.offered = `["postgis"]`, `[["postgis",false]]`
		}, "EXTENSION_UNTRUSTED", []string{"lets only its administrator create: postgis"}},
		{"locale not carried", func(_ *transport.PostgreSQLCopyRequest, _ *moveOwnerSessions, c *moveCatalogue) {
			c.facts = strings.Replace(moveFactsDefault, `"datcollate":"C"`, `"datcollate":"C' TEMPLATE x"`, 1)
		}, "LOCALE_UNSUPPORTED", []string{"cannot be made on cluster 18/main as it is on the source"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, s, c, _ := copyHostWithOwner(t, "public\x1forders\x1f10\npublic\x1fusers\x1f3\n")
			req := pgMoveRequest()
			tc.setup(req, s, c)
			var resp transport.PostgreSQLCopyResponse
			copyPGDatabase(context.Background(), f.host(), req, &resp)
			if resp.Copied || resp.ErrorCode != tc.code {
				t.Fatalf("refusal = %+v", resp)
			}
			for _, words := range tc.words {
				if !strings.Contains(resp.Error, words) {
					t.Fatalf("words %q lack %q", resp.Error, words)
				}
			}
			if !strings.Contains(resp.Error, "nothing was changed") || resp.Refusal == nil || resp.Refusal.Database != "shop" {
				t.Fatalf("refusal = %+v", resp)
			}
			if copyChangedSomething(f) || s.committed {
				t.Fatalf("something was created or copied: %q streams %v", f.statement, f.streams)
			}
			if ownerAsked(s, "5432", pgOwnerTableCountsStatement) {
				t.Fatal("rows were counted before the refusal")
			}
			if strings.Contains(resp.Error, "owner-secret-pw") {
				t.Fatal("the password is in the words")
			}
		})
	}
}

// A load the target refuses removes the partial copy and the roles it made;
// the source is never touched.
func TestPGMoveFailedLoadRemovesThePartialTarget(t *testing.T) {
	f, s, _, _ := copyHostWithOwner(t, "")
	s.failLoad = "CREATE TABLE public.users"
	var resp transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), pgMoveRequest(), &resp)
	if resp.Copied || resp.ErrorCode != "RESTORE_FAILED" || !resp.Cleaned {
		t.Fatalf("failed load = %+v", resp)
	}
	if !strings.Contains(resp.Error, "as the database's user shop_user stopped") || !strings.Contains(resp.Error, "the partial copy was removed from the target and the source is unchanged") {
		t.Fatalf("words = %q", resp.Error)
	}
	joined := strings.Join(f.statement, "\n")
	if !strings.Contains(joined, `DROP DATABASE IF EXISTS "shop";`) || !strings.Contains(joined, `DROP ROLE IF EXISTS "shop_user";`) {
		t.Fatalf("cleanup = %s", joined)
	}
	if s.committed || s.loaded[len(s.loaded)-1] != "ROLLBACK" {
		t.Fatalf("the load was not rolled back: %q", s.loaded)
	}
}

// The password is never on a command line, in a statement the administrator
// runs, in a log line or in an answer.
func TestPGMovePasswordAppearsNowhereButTheSignIn(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	f, s, c, _ := copyHostWithOwner(t, "public\x1forders\x1f10\npublic\x1fusers\x1f3\n")
	c.sourceRights = `[["shop_user","CONNECT",false],["shop_user","CREATE",false],["shop_user","TEMPORARY",false]]`
	c.facts = strings.Replace(moveFactsDefault, `"acl_null":true`, `"acl_null":false`, 1)
	var resp transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), pgMoveRequest(), &resp)
	failed := pgMoveRequest()
	failed.OwnerUser = "shop_reader"
	var refused transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), failed, &refused)
	answers, _ := json.Marshal([]any{resp, refused})
	everything := strings.Join(f.statement, "\n") + strings.Join(f.streams, "\n") + logged.String() + string(answers)
	if !resp.Copied || strings.Contains(everything, "owner-secret-pw") {
		t.Fatalf("the password escaped (copied %v)", resp.Copied)
	}
	if len(s.signIns) == 0 {
		t.Fatal("no sign-in")
	}
}

// The target is made by one fixed statement from the source's own encoding
// and locale, owned by the source's owner, with the source's database rights
// read back; settings it cannot carry are said with the lines to run.
func TestPGMoveMakesTheTargetFromTheSourcesCatalogue(t *testing.T) {
	f, _, c, _ := copyHostWithOwner(t, "public\x1forders\x1f10\npublic\x1fusers\x1f3\n")
	c.facts = strings.Replace(moveFactsDefault, `"acl_null":true`, `"acl_null":false`, 1)
	c.facts = strings.Replace(c.facts, `"comment":null`, `"comment":"Shop's data"`, 1)
	c.sourceRights = `[["shop_user","CONNECT",false],["extra_user","CONNECT",false],["shop_user","TEMPORARY",false],["shop_user","CREATE",false]]`
	c.settings = `[["",["search_path=\"$user\", public, \"My Schema\"","work_mem=64MB"]],["shop_user",["statement_timeout=5s"]]]`
	c.rights = `[3,["extra_user","PUBLIC"]]`
	var resp transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), pgMoveRequest(), &resp)
	if !resp.Copied {
		t.Fatalf("copy = %+v", resp)
	}
	var create, rights string
	for _, statement := range f.statement {
		switch {
		case strings.HasPrefix(statement, "CREATE DATABASE"):
			create = statement
		case strings.HasPrefix(statement, "BEGIN;\nREVOKE ALL ON DATABASE"):
			rights = statement
		}
	}
	if create != `CREATE DATABASE "shop" OWNER "shop_user" TEMPLATE template0 ENCODING 'UTF8' LOCALE_PROVIDER builtin BUILTIN_LOCALE 'C.UTF-8' LC_COLLATE 'C' LC_CTYPE 'C';` {
		t.Fatalf("create = %q", create)
	}
	want := "BEGIN;\nREVOKE ALL ON DATABASE \"shop\" FROM PUBLIC;\nREVOKE ALL ON DATABASE \"shop\" FROM \"shop_user\";\n" +
		"GRANT CONNECT ON DATABASE \"shop\" TO \"extra_user\";\nGRANT CONNECT ON DATABASE \"shop\" TO \"shop_user\";\n" +
		"GRANT CREATE ON DATABASE \"shop\" TO \"shop_user\";\nGRANT TEMPORARY ON DATABASE \"shop\" TO \"shop_user\";\nCOMMIT;"
	if rights != want {
		t.Fatalf("rights =\n%s", rights)
	}
	left := resp.Proof.LeftOut
	if left == nil || left.RightsObjects != 3 || strings.Join(left.RightsUsers, ",") != "PUBLIC,extra_user" {
		t.Fatalf("left out = %+v", left)
	}
	lines := strings.Join(left.Lines, "\n")
	for _, line := range []string{
		`ALTER DATABASE "shop" SET search_path TO '$user', 'public', 'My Schema';`,
		`ALTER DATABASE "shop" SET work_mem TO '64MB';`,
		`ALTER ROLE "shop_user" IN DATABASE "shop" SET statement_timeout TO '5s';`,
		`COMMENT ON DATABASE "shop" IS 'Shop''s data';`,
	} {
		if !strings.Contains(lines, line) {
			t.Fatalf("lines lack %q:\n%s", line, lines)
		}
	}

	// Rights that do not read back the same remove the copy.
	f, _, c, _ = copyHostWithOwner(t, "public\x1forders\x1f10\npublic\x1fusers\x1f3\n")
	c.facts = strings.Replace(moveFactsDefault, `"acl_null":true`, `"acl_null":false`, 1)
	c.sourceRights = `[["shop_user","CONNECT",false]]`
	base := f.answers
	f.answers = func(owner string, port int, database, statement string) (string, error) {
		if strings.HasPrefix(statement, "BEGIN;\nREVOKE ALL ON DATABASE") {
			return "", nil // the target keeps PUBLIC's defaults
		}
		return base(owner, port, database, statement)
	}
	resp = transport.PostgreSQLCopyResponse{}
	copyPGDatabase(context.Background(), f.host(), pgMoveRequest(), &resp)
	if resp.Copied || resp.ErrorCode != "DATABASE_RIGHTS_FAILED" || !resp.Cleaned {
		t.Fatalf("rights not read back = %+v", resp)
	}
}

// The target's statement as each version writes it; values outside the
// closed patterns are refused, never written.
func TestPGCreateTargetStatementWritesOnlyCheckedValues(t *testing.T) {
	text := func(s string) *string { return &s }
	libc := pgDatabaseFacts{Owner: "shop_user", Encoding: "UTF8", DB: pgDatabaseFields{Collate: "en_US.UTF-8", Ctype: "en_US.UTF-8"}}
	if got, _ := pgCreateTargetStatement("shop", libc, "14"); got != `CREATE DATABASE "shop" OWNER "shop_user" TEMPLATE template0 ENCODING 'UTF8' LC_COLLATE 'en_US.UTF-8' LC_CTYPE 'en_US.UTF-8';` {
		t.Fatalf("14 = %q", got)
	}
	libc.DB.Provider = "c"
	if got, _ := pgCreateTargetStatement("shop", libc, "16"); !strings.Contains(got, " LOCALE_PROVIDER libc LC_COLLATE") {
		t.Fatalf("16 libc = %q", got)
	}
	icu := libc
	icu.DB.Provider, icu.DB.ICULocale = "i", text("tr-TR")
	if got, _ := pgCreateTargetStatement("shop", icu, "16"); !strings.Contains(got, " LOCALE_PROVIDER icu ICU_LOCALE 'tr-TR' ") {
		t.Fatalf("16 icu = %q", got)
	}
	if _, err := pgCreateTargetStatement("shop", icu, "14"); err == nil {
		t.Fatal("ICU on 14 was written")
	}
	builtin := libc
	builtin.DB.Provider, builtin.DB.Locale = "b", text("C.UTF-8")
	if _, err := pgCreateTargetStatement("shop", builtin, "16"); err == nil {
		t.Fatal("builtin on 16 was written")
	}
	for name, bad := range map[string]pgDatabaseFacts{
		"owner":    {Owner: "a\"b; DROP", Encoding: "UTF8", DB: libc.DB},
		"encoding": {Owner: "shop_user", Encoding: "UTF8'", DB: libc.DB},
		"collate":  {Owner: "shop_user", Encoding: "UTF8", DB: pgDatabaseFields{Collate: "C' x", Ctype: "C"}},
		"rules":    {Owner: "shop_user", Encoding: "UTF8", DB: pgDatabaseFields{Provider: "i", ICULocale: text("und"), ICURules: text("&a<b"), Collate: "C", Ctype: "C"}},
	} {
		if got, err := pgCreateTargetStatement("shop", bad, "17"); err == nil {
			t.Fatalf("%s: written %q", name, got)
		}
	}
}

// The source check and the drop of an earlier copy need the owner's account
// too: without it, nothing is counted and nothing is dropped.
func TestPGSourceCheckAndDropWithoutTheOwnersAccountAreRefused(t *testing.T) {
	f, s, _, copyThere := copyHostWithOwner(t, "")
	*copyThere = true // the copy of an earlier move is on 5433
	cluster := transport.PostgreSQLCluster{Version: "17", Name: "main", Port: 5432, Owner: "postgres", Online: true}
	expect := transport.PostgreSQLSourceExpectation{Writes: transport.PostgreSQLWriteMark{Inserted: 100, Updated: 20, Deleted: 3, StatsReset: "2026-10-01 00:00:00+00"}, TablesTotal: 2}
	var check transport.PostgreSQLSourceCheckResponse
	sourceCheckOn(t, f, cluster, &transport.PostgreSQLSourceCheckRequest{Database: "shop", Port: 5432, Expect: expect}, &check)
	if check.Unchanged || check.Code != "OWNER_ACCOUNT" || check.Refusal == nil || !strings.Contains(check.Error, "nothing was changed") {
		t.Fatalf("check = %+v", check)
	}
	var drop transport.PostgreSQLDropResponse
	dropPGDatabase(context.Background(), f.host(), &transport.PostgreSQLDropRequest{Database: "shop", Port: 5432, KeepPort: 5433, ExpectSource: &expect}, &drop)
	if drop.Dropped || drop.ErrorCode != "OWNER_ACCOUNT" || drop.Refusal == nil {
		t.Fatalf("drop = %+v", drop)
	}
	for _, statement := range f.statement {
		if strings.HasPrefix(statement, "DROP DATABASE") {
			t.Fatalf("dropped: %q", statement)
		}
	}
	if len(s.signIns) != 0 {
		t.Fatalf("signed in without an account: %q", s.signIns)
	}
}

func TestPGSettingLineWritesListsAsPgDumpDoes(t *testing.T) {
	if line, ok := pgSettingLine(`ALTER DATABASE "d"`, `search_path="$user", public`); !ok || line != `ALTER DATABASE "d" SET search_path TO '$user', 'public';` {
		t.Fatalf("list = %q", line)
	}
	if line, ok := pgSettingLine(`ALTER DATABASE "d"`, `application_name=it's`); !ok || line != `ALTER DATABASE "d" SET application_name TO 'it''s';` {
		t.Fatalf("value = %q", line)
	}
	if _, ok := pgSettingLine(`ALTER DATABASE "d"`, `bad name;=x`); ok {
		t.Fatal("a name outside the pattern was written")
	}
}

// The check of objects owned by another user judges an object, not the
// parts PostgreSQL makes with it: an extension's composite type has its own
// relation (owned by whoever created the extension), and an identity
// column's sequence belongs to its table. On PostgreSQL 18.6 an untrusted
// extension was refused as "objects of another user" before this filter.
func TestPGOwnedByOthersJudgesTheObjectNotItsParts(t *testing.T) {
	relations, _, _ := strings.Cut(pgOwnedByOthersStatement, " UNION ALL ")
	if !strings.Contains(relations, `FROM pg_class c`) ||
		!strings.Contains(relations, `NOT EXISTS (SELECT 1 FROM pg_depend i WHERE i.classid = 'pg_class'::regclass AND i.objid = c.oid AND i.deptype = 'i')`) {
		t.Fatalf("relations made with another object are judged on their own: %s", relations)
	}
	if !strings.Contains(pgOwnedByOthersStatement, `e.deptype = 'e'`) || !strings.Contains(pgOwnedByOthersStatement, `o.oid >= 16384`) {
		t.Fatal("extension members or PostgreSQL's own objects are judged")
	}
}
