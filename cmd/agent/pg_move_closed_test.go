package main

import (
	"context"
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
		"The server's administrator moves it on the server: he makes the database on the other cluster for its own user and loads a dump of it there signed in as that user, not as postgres.",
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

func TestPGCopyFunctionIsCalledFromNoProductionCode(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	definitions := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		uses := strings.Count(text, "copyPGDatabase(")
		own := strings.Count(text, "func copyPGDatabase(")
		definitions += own
		if uses != own {
			t.Errorf("%s calls the closed copyPGDatabase (%d uses, %d definitions): it is rebuilt before it is opened again", name, uses, own)
		}
	}
	if definitions != 1 {
		t.Fatalf("copyPGDatabase is defined %d times in production code, want 1", definitions)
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
				for _, words := range []string{check.Error, drop.Error} {
					if strings.Contains(words, "copy it again") || strings.Contains(words, "copy again") || !strings.Contains(words, "Remove the copy") || !strings.Contains(words, "not as postgres") {
						t.Fatalf("the refusal does not name the way on: %s", words)
					}
				}
			}
			if len(f.streams) != 0 {
				t.Fatalf("client tools ran: %v", f.streams)
			}
		})
	}
}
