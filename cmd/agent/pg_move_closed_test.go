package main

import (
	"bytes"
	"context"
	"encoding/gob"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.158: the copy of a PostgreSQL database to another cluster is closed
// (it read and loaded the database with the rights of PostgreSQL's
// administrator). The RPC refuses before anything is asked; the function that
// made the copy stays in the tree, called from no production code; a move made
// earlier is still finished, and its source checks read PostgreSQL's catalogue
// and statistics only, never the database's tables.

func TestPGCopyRPCIsClosedBeforeAnythingIsAsked(t *testing.T) {
	previousHost, previousDir := pgClusterHostActive, pgDumpDir
	pgDumpDir = filepath.Join(t.TempDir(), "pg-moves")
	t.Cleanup(func() { pgClusterHostActive, pgDumpDir = previousHost, previousDir })
	var asked []string
	note := func(what string) { asked = append(asked, what) }
	pgClusterHostActive = func() pgClusterHost {
		note("host")
		return pgClusterHost{
			family:     func() string { note("family"); return "apt" },
			lsclusters: func(context.Context) (string, error) { note("lsclusters"); return fakeLsclusters, nil },
			query: func(_ context.Context, _ string, port int, database, statement string) (string, error) {
				note("query " + database + ": " + statement)
				return "", nil
			},
			stream: func(_ context.Context, _, client string, _ io.Reader, _ io.Writer, args ...string) error {
				note("client " + client + " " + strings.Join(args, " "))
				return nil
			},
			freeBytes: func(string) (int64, error) { note("freeBytes"); return 1 << 40, nil },
		}
	}
	request := &transport.PostgreSQLCopyRequest{
		ServiceMutationBinding: ServiceMutationBinding{MutationRequestID: testMutationRequestID, MutationOwnerID: testMutationOwnerID},
		Database:               "shop", SourcePort: 5432, TargetPort: 5433,
	}
	var resp transport.PostgreSQLCopyResponse
	if err := (&Agent{}).CopyPostgreSQLDatabaseV1(request, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ErrorCode != transport.PostgreSQLCopyClosedCode || resp.Copied || resp.Cleaned || resp.Error != pgCopyClosedWords {
		t.Fatalf("the copy was not refused as closed: %+v", resp)
	}
	for _, part := range []string{
		"CelikPanel does not copy a PostgreSQL database to another cluster: the copy would read and load the database with the rights of PostgreSQL's administrator.",
		"Nothing was changed.",
		"The server's administrator can move one on the server: make its user and the database on the other cluster and load a dump of it there signed in as that user, not as postgres.",
		"CelikPanel keeps managing the database on the cluster it is on; the one made by hand is managed on the server.",
	} {
		if !strings.Contains(resp.Error, part) {
			t.Fatalf("the refusal lacks %q: %s", part, resp.Error)
		}
	}
	if len(asked) != 0 {
		t.Fatalf("the closed copy asked the host: %v", asked)
	}
	if _, err := os.Stat(pgDumpDir); !os.IsNotExist(err) {
		t.Fatalf("the closed copy made its working directory: %v", err)
	}
	if resp.Proof.Tables == nil || resp.Proof.RolesCreated == nil || resp.Proof.RolesKept == nil || resp.Proof.TablesTotal != 0 {
		t.Fatalf("the refusal's proof is not the empty one: %+v", resp.Proof)
	}
	// A request of the wrong shape is still refused as such, also asking nothing.
	resp = transport.PostgreSQLCopyResponse{}
	if err := (&Agent{}).CopyPostgreSQLDatabaseV1(&transport.PostgreSQLCopyRequest{Database: "shop", SourcePort: 5432, TargetPort: 5432}, &resp); err != nil || resp.ErrorCode != "INVALID_REQUEST" {
		t.Fatalf("a request of the wrong shape = %+v %v", resp, err)
	}
	if len(asked) != 0 {
		t.Fatalf("a request of the wrong shape asked the host: %v", asked)
	}
}

// agentProductionFiles parses every non-test Go file of this package.
func agentProductionFiles(t *testing.T) (*token.FileSet, map[string]*ast.File) {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = file
	}
	return fset, files
}

// The closed copy is used nowhere in production code: no call and no use of
// its name as a value (a function variable, a map of handlers). The parts
// only the closed copy may use — the roles it creates on the other cluster
// (createPGMissingRoles, pgRoleScript, pgNeededRolesStatement) and the rows it
// counts (pgTableCounts, pgTableCountsStatement) — are named in production
// code only by their own definition and inside the closed copy's own
// functions (alpha.158 review). copyPGDatabase is named only by its own
// definition. Comments are not code and are not counted; test files are not
// read (a test may still call the parts directly).
func TestPGCopyFunctionIsCalledFromNoProductionCode(t *testing.T) {
	closedFuncs := map[string]bool{"copyPGDatabase": true, "createPGMissingRoles": true, "pgTableCounts": true, "pgRoleScript": true}
	closedNames := map[string]bool{"pgTableCountsStatement": true, "pgNeededRolesStatement": true}
	for name := range closedFuncs {
		closedNames[name] = true
	}
	fset, files := agentProductionFiles(t)
	definitions := map[string]int{}
	for name, file := range files {
		declared := map[token.Pos]bool{}
		type span struct{ start, end token.Pos }
		var closedBodies []span
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil && closedNames[decl.Name.Name] {
					definitions[decl.Name.Name]++
					declared[decl.Name.Pos()] = true
				}
				if decl.Recv == nil && closedFuncs[decl.Name.Name] && decl.Body != nil {
					closedBodies = append(closedBodies, span{decl.Body.Pos(), decl.Body.End()})
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if value, ok := spec.(*ast.ValueSpec); ok {
						for _, ident := range value.Names {
							if closedNames[ident.Name] {
								definitions[ident.Name]++
								declared[ident.Pos()] = true
							}
						}
					}
				}
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if !ok || !closedNames[ident.Name] || declared[ident.Pos()] {
				return true
			}
			if ident.Name != "copyPGDatabase" {
				for _, body := range closedBodies {
					if ident.Pos() >= body.start && ident.End() <= body.end {
						return true
					}
				}
			}
			t.Errorf("%s uses %s outside the closed copy at %s: it is rebuilt before it is opened again", name, ident.Name, fset.Position(ident.Pos()))
			return true
		})
	}
	for name := range closedNames {
		if definitions[name] != 1 {
			t.Fatalf("%s is defined %d times in production code, want 1", name, definitions[name])
		}
	}
}

// The clients that load a database and read every role's definition run only
// inside the closed copy: the strings "pg_restore" and "pg_dumpall" appear in
// production code only in copyPGDatabase and createPGMissingRoles (comments are
// not code). A name assembled at run time, or one run from another package,
// would slip past this test.
func TestPGLoadingClientsAppearOnlyInTheClosedCopy(t *testing.T) {
	fset, files := agentProductionFiles(t)
	found := 0
	for name, file := range files {
		inside := map[token.Pos]token.Pos{}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && (fn.Name.Name == "copyPGDatabase" || fn.Name.Name == "createPGMissingRoles") && name == "pg_move.go" {
				inside[fn.Pos()] = fn.End()
			}
		}
		ast.Inspect(file, func(node ast.Node) bool {
			lit, ok := node.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || (!strings.Contains(lit.Value, "pg_restore") && !strings.Contains(lit.Value, "pg_dumpall")) {
				return true
			}
			for start, end := range inside {
				if lit.Pos() >= start && lit.End() <= end {
					found++
					return true
				}
			}
			t.Errorf("%s names a loading client outside the closed copy at %s: %s", name, fset.Position(lit.Pos()), lit.Value)
			return true
		})
	}
	if found == 0 {
		t.Fatal("the closed copy names no loading client: the test reads the wrong files")
	}
}

// The catalogue-only list names the same tables the closed copy counted: the
// two statements keep the same FROM and WHERE clause.
func TestPGTableListKeepsTheCountsFilter(t *testing.T) {
	clause := func(statement string) string {
		at := strings.Index(statement, " FROM pg_class c ")
		if at < 0 {
			t.Fatalf("no catalogue clause in %q", statement)
		}
		return statement[at:]
	}
	if clause(pgTableListStatement) != clause(pgTableCountsStatement) {
		t.Fatalf("the table list and the counts read different tables:\n%s\n%s", clause(pgTableListStatement), clause(pgTableCountsStatement))
	}
	if strings.Contains(pgTableListStatement, "count(") || strings.Contains(pgTableListStatement, "query_to_xml") {
		t.Fatalf("the table list reads the tables: %s", pgTableListStatement)
	}
}

// sourceCheckHost answers the source check and the drop of a move's source
// on 17/main (5432) with the copy on 18/main (5433), and fails on any
// statement outside the allow-list. tables is the catalogue's list of the
// source's ordinary tables, writes its write counters.
func sourceCheckHost(t *testing.T, tables, writes *string) (*fakePGHost, *[]string) {
	f := newFakePGHost(t)
	var dropped []string
	f.answers = func(owner string, port int, database, statement string) (string, error) {
		if strings.Contains(statement, "query_to_xml") {
			t.Fatalf("a statement reads the database's tables: %q", statement)
		}
		if database == "shop" {
			if strings.Contains(statement, "count(") {
				t.Fatalf("a statement counts inside the database: %q", statement)
			}
			if port != 5432 {
				t.Fatalf("the source check read the database on port %d", port)
			}
			switch statement {
			case pgWritesStatement("shop"):
				return *writes, nil
			case pgTableListStatement:
				return *tables, nil
			}
			t.Fatalf("a statement outside the allow-list went into the database: %q", statement)
		}
		if database != "postgres" {
			t.Fatalf("a statement went into database %q: %q", database, statement)
		}
		switch statement {
		case "SELECT count(*) FROM pg_database WHERE datname = 'shop';":
			// The existence check of the drop (a shared catalogue, unchanged).
			if port == 5432 && len(dropped) > 0 {
				return "0\n", nil
			}
			return "1\n", nil
		case `DROP DATABASE "shop";`:
			dropped = append(dropped, statement)
			return "", nil
		}
		t.Fatalf("a statement outside the allow-list went into postgres: %q", statement)
		return "", nil
	}
	f.streamFn = func(client string, _ io.Reader, _ io.Writer, args []string) error {
		t.Fatalf("a client tool ran: %s %v", client, args)
		return nil
	}
	return f, &dropped
}

func TestPGSourceCheckAndDropOfTheSourceReadOnlyTheCatalogue(t *testing.T) {
	const kept = "100\x1f20\x1f3\x1f2026-10-01 00:00:00+00\n"
	expect := transport.PostgreSQLSourceExpectation{
		Writes:      transport.PostgreSQLWriteMark{Inserted: 100, Updated: 20, Deleted: 3, StatsReset: "2026-10-01 00:00:00+00"},
		Tables:      []transport.PostgreSQLTableCount{{Schema: "public", Table: "orders", Source: 10, Target: 10}, {Schema: "public", Table: "users", Source: 3, Target: 3}},
		TablesTotal: 2,
	}
	cases := []struct {
		name, writes, tables, code string
	}{
		{"unchanged", kept, "public\x1forders\npublic\x1fusers\n", ""},
		{"written after the copy", "100\x1f21\x1f3\x1f2026-10-01 00:00:00+00\n", "public\x1forders\npublic\x1fusers\n", "SOURCE_CHANGED"},
		{"a table gone", kept, "public\x1forders\n", "SOURCE_CHANGED"},
		{"a table added", kept, "public\x1forders\npublic\x1fusers\nshop\x1fextra\n", "SOURCE_CHANGED"},
		{"a table replaced", kept, "public\x1forders\npublic\x1fother\n", "SOURCE_CHANGED"},
		{"statistics reset", "0\x1f0\x1f0\x1f2026-10-25 00:00:00+00\n", "public\x1forders\npublic\x1fusers\n", "SOURCE_UNKNOWN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writes, tables := tc.writes, tc.tables
			f, dropped := sourceCheckHost(t, &tables, &writes)

			var check transport.PostgreSQLSourceCheckResponse
			sourceCheck(context.Background(), f.host(), &transport.PostgreSQLSourceCheckRequest{Database: "shop", Port: 5432, Expect: expect}, &check)
			if check.Code != tc.code || check.Unchanged != (tc.code == "") {
				t.Fatalf("source check = %+v, want code %q", check, tc.code)
			}

			var drop transport.PostgreSQLDropResponse
			dropPGDatabase(context.Background(), f.host(), &transport.PostgreSQLDropRequest{Database: "shop", Port: 5432, KeepPort: 5433, ExpectSource: &expect}, &drop)
			if tc.code == "" {
				if !drop.Dropped || drop.ErrorCode != "" || len(*dropped) != 1 {
					t.Fatalf("the drop of an unchanged source = %+v, dropped %v", drop, *dropped)
				}
			} else if drop.Dropped || drop.ErrorCode != tc.code || len(*dropped) != 0 {
				t.Fatalf("the drop of a source that is not proved unchanged = %+v, dropped %v", drop, *dropped)
			}
			if tc.code != "" {
				pgAssertWayOn(t, check.Error, drop.Error)
			}
			if len(f.streams) != 0 {
				t.Fatalf("client tools ran: %v", f.streams)
			}
		})
	}
}

// pgAssertWayOn: the switch's refusal names removing the copy and the move on
// the server; the refusal of the source's removal (CelikPanel's record already
// uses the copy) names its own way on and never "Remove the copy", which would
// lose what was written to the copy since the switch.
func pgAssertWayOn(t *testing.T, switchWords, dropWords string) {
	t.Helper()
	for _, words := range []string{switchWords, dropWords} {
		if strings.Contains(words, "copy it again") || strings.Contains(words, "copy again") {
			t.Fatalf("the refusal says copy again: %s", words)
		}
	}
	if !strings.HasSuffix(switchWords, pgMoveWayOn) || !strings.Contains(switchWords, "Remove the copy") || !strings.Contains(switchWords, "make its user and the database on the other cluster") {
		t.Fatalf("the switch's refusal does not name its way on: %s", switchWords)
	}
	if !strings.HasSuffix(dropWords, pgDropSourceWayOn) || strings.Contains(dropWords, "Remove the copy") || strings.Contains(strings.ToLower(dropWords), "remove the copy") {
		t.Fatalf("the refusal of the source's removal does not name its own way on: %s", dropWords)
	}
}

// A stored write mark with nothing inserted, updated or deleted cannot tell
// "nothing written" from statistics PostgreSQL discarded after an unclean
// stop: both steps refuse it as unprovable before anything is read from the
// database, each with its own way on.
func TestPGStoredWriteMarkOfZerosProvesNothing(t *testing.T) {
	expect := transport.PostgreSQLSourceExpectation{
		Writes:      transport.PostgreSQLWriteMark{StatsReset: "2026-10-01 00:00:00+00"},
		Tables:      []transport.PostgreSQLTableCount{{Schema: "public", Table: "orders"}},
		TablesTotal: 1,
	}
	writes, tables := "0\x1f0\x1f0\x1f2026-10-01 00:00:00+00\n", "public\x1forders\n"
	f, dropped := sourceCheckHost(t, &tables, &writes)
	var inside []string
	answers := f.answers
	f.answers = func(owner string, port int, database, statement string) (string, error) {
		if database == "shop" {
			inside = append(inside, statement)
		}
		return answers(owner, port, database, statement)
	}

	var check transport.PostgreSQLSourceCheckResponse
	sourceCheck(context.Background(), f.host(), &transport.PostgreSQLSourceCheckRequest{Database: "shop", Port: 5432, Expect: expect}, &check)
	var drop transport.PostgreSQLDropResponse
	dropPGDatabase(context.Background(), f.host(), &transport.PostgreSQLDropRequest{Database: "shop", Port: 5432, KeepPort: 5433, ExpectSource: &expect}, &drop)
	if check.Code != "SOURCE_UNKNOWN" || check.Unchanged || drop.ErrorCode != "SOURCE_UNKNOWN" || drop.Dropped || len(*dropped) != 0 {
		t.Fatalf("a mark of zeros was taken as proof: check %+v, drop %+v, dropped %v", check, drop, *dropped)
	}
	for _, words := range []string{check.Error, drop.Error} {
		if !strings.Contains(words, "the copy's proof counted no writes on the source, which cannot be told from statistics lost since, so whether shop on cluster 17/main was written after the copy cannot be proved; nothing was changed.") {
			t.Fatalf("the refusal does not say why: %s", words)
		}
	}
	pgAssertWayOn(t, check.Error, drop.Error)
	if len(inside) != 0 {
		t.Fatalf("an unprovable mark still read the database: %v", inside)
	}
}

// Remove the source records a source the administrator already removed on the
// server: dropPGDatabase answers Dropped when the source is gone and the copy
// is there, before any check of the source, reading nothing inside it and
// dropping nothing. The refusal's last clause relies on it.
func TestPGSourceRemovedOnTheServerIsRecordedByRemoveTheSource(t *testing.T) {
	f := newFakePGHost(t)
	f.answers = func(_ string, port int, database, statement string) (string, error) {
		if database != "postgres" || statement != "SELECT count(*) FROM pg_database WHERE datname = 'shop';" {
			t.Fatalf("a statement other than the existence check ran: %s on %d: %q", database, port, statement)
		}
		if port == 5433 {
			return "1\n", nil
		}
		return "0\n", nil
	}
	f.streamFn = func(client string, _ io.Reader, _ io.Writer, args []string) error {
		t.Fatalf("a client tool ran: %s %v", client, args)
		return nil
	}
	for _, mark := range []transport.PostgreSQLWriteMark{
		{Inserted: 100, Updated: 20, Deleted: 3, StatsReset: "2026-10-01 00:00:00+00"},
		{StatsReset: "2026-10-01 00:00:00+00"}, // a mark of zeros proves nothing, but there is nothing left to prove
	} {
		expect := transport.PostgreSQLSourceExpectation{Writes: mark, TablesTotal: 1}
		var drop transport.PostgreSQLDropResponse
		dropPGDatabase(context.Background(), f.host(), &transport.PostgreSQLDropRequest{Database: "shop", Port: 5432, KeepPort: 5433, ExpectSource: &expect}, &drop)
		if !drop.Dropped || drop.ErrorCode != "" {
			t.Fatalf("a source already removed on the server was not recorded: %+v", drop)
		}
	}
}

// alpha.158 review: for a proof without write counters the Panel sends the
// drop of the source with an EMPTY expectation (a write mark of zeros) and
// lets the Agent decide exactly; it never decides from its cluster list.
// The empty expectation never drops a source that exists: the fake host sees
// no DROP DATABASE and nothing is read inside the database. The Agent answers
// Dropped only when the source is gone and the copy is there, COPY_MISSING
// when the copy is gone, CLUSTER_DOWN when a cluster does not run.
func TestPGEmptyExpectationNeverDropsAnExistingSource(t *testing.T) {
	// The empty expectation reaches the Agent as one: the RPC's encoding keeps
	// a pointer to a struct of zeros (it is not taken as "no expectation").
	var wire bytes.Buffer
	if err := gob.NewEncoder(&wire).Encode(&transport.PostgreSQLDropRequest{Database: "shop", Port: 5432, KeepPort: 5433, ExpectSource: &transport.PostgreSQLSourceExpectation{}}); err != nil {
		t.Fatal(err)
	}
	var received transport.PostgreSQLDropRequest
	if err := gob.NewDecoder(&wire).Decode(&received); err != nil || received.ExpectSource == nil {
		t.Fatalf("the empty expectation did not survive the RPC's encoding: %+v %v", received, err)
	}

	errUnreadable := errors.New("connection refused")
	cases := []struct {
		name                 string
		sourceUp, copyUp     bool
		sourceAnswer, copyIs string // the existence check's answer: "1", "0" or "error"
		code                 string
		dropped              bool
	}{
		{"source and copy there", true, true, "1", "1", "SOURCE_UNKNOWN", false},
		{"the source's existence cannot be read", true, true, "error", "1", "SOURCE_UNKNOWN", false},
		{"source gone, copy there", true, true, "0", "1", "", true},
		{"copy gone", true, true, "1", "0", "COPY_MISSING", false},
		{"copy unreadable", true, true, "1", "error", "COPY_MISSING", false},
		{"both gone", true, true, "0", "0", "COPY_MISSING", false},
		{"the copy's cluster down", true, false, "1", "1", "CLUSTER_DOWN", false},
		{"the source's cluster down", false, true, "0", "1", "CLUSTER_DOWN", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakePGHost(t)
			if !tc.sourceUp {
				f.ls = strings.Replace(f.ls, "5432 online", "5432 down  ", 1)
			}
			if !tc.copyUp {
				f.ls = strings.Replace(f.ls, "5433 online", "5433 down  ", 1)
			}
			var drops, inside []string
			f.answers = func(_ string, port int, database, statement string) (string, error) {
				if database != "postgres" {
					inside = append(inside, statement)
					return "", nil
				}
				switch statement {
				case "SELECT count(*) FROM pg_database WHERE datname = 'shop';":
					answer := tc.sourceAnswer
					if port == 5433 {
						answer = tc.copyIs
					}
					if answer == "error" {
						return "", errUnreadable
					}
					return answer + "\n", nil
				case `DROP DATABASE "shop";`:
					drops = append(drops, statement)
					return "", nil
				}
				t.Fatalf("a statement outside the allow-list went into postgres on %d: %q", port, statement)
				return "", nil
			}
			f.streamFn = func(client string, _ io.Reader, _ io.Writer, args []string) error {
				t.Fatalf("a client tool ran: %s %v", client, args)
				return nil
			}
			var drop transport.PostgreSQLDropResponse
			dropPGDatabase(context.Background(), f.host(), &transport.PostgreSQLDropRequest{Database: "shop", Port: 5432, KeepPort: 5433, ExpectSource: &transport.PostgreSQLSourceExpectation{}}, &drop)
			if drop.ErrorCode != tc.code || drop.Dropped != tc.dropped {
				t.Fatalf("drop with an empty expectation = %+v, want code %q dropped %v", drop, tc.code, tc.dropped)
			}
			if len(drops) != 0 {
				t.Fatalf("an empty expectation dropped the source: %v", drops)
			}
			if len(inside) != 0 {
				t.Fatalf("an empty expectation read inside the database: %v", inside)
			}
			if tc.code == "SOURCE_UNKNOWN" {
				if !strings.Contains(drop.Error, "the copy's proof counted no writes on the source, which cannot be told from statistics lost since, so whether shop on cluster 17/main was written after the copy cannot be proved; nothing was changed.") ||
					!strings.HasSuffix(drop.Error, pgDropSourceWayOn) || strings.Contains(strings.ToLower(drop.Error), "remove the copy") {
					t.Fatalf("the refusal does not say why and the source's own way on: %s", drop.Error)
				}
			}
		})
	}
}

// The source's way on is true for a move CelikPanel has no record of (no
// record, so it never says the record uses the copy as a fact), names no
// person, and keeps the source's cluster running until the removal is
// recorded (alpha.158 review).
func TestPGDropSourceWayOnHoldsWithoutARecord(t *testing.T) {
	for _, part := range []string{
		"The copy may already be in use (CelikPanel's record uses it after a switch) and hold what was written since, so neither is removed.",
		"The server's administrator compares the source with the copy on the server and carries over what only the source has;",
		"when nothing on the source is needed any more, the database is removed there — its cluster keeps running until Remove the source has recorded it — and Remove the source then records it.",
	} {
		if !strings.Contains(pgDropSourceWayOn, part) {
			t.Fatalf("the source's way on lacks %q: %s", part, pgDropSourceWayOn)
		}
	}
	for _, word := range []string{"CelikPanel's record already uses the copy", " he ", "since the switch"} {
		if strings.Contains(pgDropSourceWayOn, word) {
			t.Fatalf("the source's way on still says %q: %s", word, pgDropSourceWayOn)
		}
	}
}
