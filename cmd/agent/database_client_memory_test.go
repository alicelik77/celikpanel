package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/backupspec"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A database client the site's own memory limit killed carries the cause
// (database_client_memory.go); a kill for any other or an unknown reason,
// and a client that was not killed, keep the error as it was.
func TestADatabaseClientTheSiteMemoryLimitKilledCarriesTheCause(t *testing.T) {
	killed := errors.New("signal: killed")
	exited := errors.New("exit status 1")
	before := siteToolSliceCounters{read: true, oomKills: 2, memoryLocal: true, memoryLimitHits: 1}
	atLimit := siteToolSliceCounters{read: true, oomKills: 3, memoryLocal: true, memoryLimitHits: 2}
	hostWide := siteToolSliceCounters{read: true, oomKills: 3, memoryLocal: true, memoryLimitHits: 1}
	limitNoKill := siteToolSliceCounters{read: true, oomKills: 2, memoryLocal: true, memoryLimitHits: 2}
	noLocal := siteToolSliceCounters{read: true, oomKills: 3}
	cases := []struct {
		name          string
		err           error
		killed        bool
		before, after siteToolSliceCounters
		want          bool
	}{
		{"killed at the site's own limit", killed, true, before, atLimit, true},
		{"killed in a host-wide shortage", killed, true, before, hostWide, false},
		{"the limit was reached but no kill counted", killed, true, before, limitNoKill, false},
		{"the counters after could not be read", killed, true, before, siteToolSliceCounters{}, false},
		{"the counters before could not be read", killed, true, siteToolSliceCounters{}, atLimit, false},
		{"no memory.events.local", killed, true, siteToolSliceCounters{read: true, oomKills: 2}, noLocal, false},
		{"not killed", exited, false, before, atLimit, false},
		{"no error", nil, true, before, atLimit, false},
	}
	for _, c := range cases {
		got := databaseClientEnd(c.err, c.killed, 7, c.before, c.after)
		if databaseLoadAtSiteMemoryLimit(got) != c.want {
			t.Fatalf("%s: cause = %v, want %v", c.name, databaseLoadAtSiteMemoryLimit(got), c.want)
		}
		if !c.want && got != c.err {
			t.Fatalf("%s: the error was changed: %v", c.name, got)
		}
		if c.want && (got.Error() != "signal: killed" || !errors.Is(got, killed)) {
			t.Fatalf("%s: the error's words changed: %q", c.name, got.Error())
		}
	}
}

// The counters come from the reader the site's tool step uses; it reads the
// slice's own memory.events.local "oom" too.
func TestSiteToolCountersReadTheSlicesOwnMemoryLimit(t *testing.T) {
	old := siteSliceCgroupRoot
	siteSliceCgroupRoot = t.TempDir()
	t.Cleanup(func() { siteSliceCgroupRoot = old })
	dir := filepath.Join(siteSliceCgroupRoot, sitesandbox.SliceName(7))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "memory.events"), []byte("low 0\nhigh 0\nmax 4\noom 2\noom_kill 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c := readSiteToolCounters(7); !c.read || c.oomKills != 3 || c.memoryLocal || c.memoryLimitHits != 0 {
		t.Fatalf("without memory.events.local: %+v", c)
	}
	if err := os.WriteFile(filepath.Join(dir, "memory.events.local"), []byte("low 0\nhigh 0\nmax 4\noom 1\noom_kill 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if c := readSiteToolCounters(7); !c.read || c.oomKills != 3 || !c.memoryLocal || c.memoryLimitHits != 1 {
		t.Fatalf("with memory.events.local: %+v", c)
	}
	if id, ok := databaseClientSiteSlice(sitesandbox.SliceName(7)); !ok || id != 7 {
		t.Fatalf("the site's slice: %d %v", id, ok)
	}
	if _, ok := databaseClientSiteSlice("fixed"); ok {
		t.Fatal("the fixed scope was taken for a site's slice")
	}
}

// A restore's load keeps the cause when the client's output replaces the
// runner's error, with the same words as before; the restore's answer names
// it whether or not the safety copy went back (Code says which).
func TestARestoresLoadKeepsTheSiteMemoryCause(t *testing.T) {
	oldClient, oldRun := mariadbClient, runDatabaseClientAsSiteUser
	t.Cleanup(func() { mariadbClient, runDatabaseClientAsSiteUser = oldClient, oldRun })
	mariadbClient = func() (string, bool) { return "/usr/bin/mariadb", true }
	var output string
	var runErr error
	runDatabaseClientAsSiteUser = func(ctx context.Context, username string, args []string, env []string, stdin io.Reader) (string, error) {
		_, _ = io.Copy(io.Discard, stdin)
		return output, runErr
	}
	target := databaseLoadTarget{
		DatabaseIdentity: backupspec.DatabaseIdentity{ID: 3, Name: "shop", Type: "mysql"},
		Account:          databaseLoadAccount{User: "shop_user", Password: "pw"}, SiteUser: "shop_test",
	}
	load := func() error {
		return loadDatabaseSQL(context.Background(), target, strings.NewReader("INSERT INTO t VALUES (1);\n"), false)
	}
	memory := &databaseClientSiteMemoryError{err: errors.New("signal: killed")}
	for _, c := range []struct{ output, words string }{
		{"", "signal: killed"},
		{"ERROR 2013 (HY000) at line 1: Lost connection to server during query", "mariadb: ERROR 2013 (HY000) at line 1: Lost connection to server during query"},
	} {
		output, runErr = c.output, memory
		err := load()
		if err == nil || err.Error() != c.words || !databaseLoadAtSiteMemoryLimit(err) {
			t.Fatalf("output %q: %v (cause %v)", c.output, err, databaseLoadAtSiteMemoryLimit(err))
		}
		reverted := restoreRollbackError(err, nil)
		if code, _ := restoreFailureOf(reverted); code != backupspec.RestoreCodeLoadReverted || restoreCauseOf(reverted) != backupspec.RestoreCauseSiteMemory {
			t.Fatalf("output %q: reverted %q cause %q", c.output, code, restoreCauseOf(reverted))
		}
		failed := restoreRollbackError(err, errors.New("the safety copy did not load"))
		if code, _ := restoreFailureOf(failed); code != backupspec.RestoreCodeRollbackFailed || restoreCauseOf(failed) != backupspec.RestoreCauseSiteMemory {
			t.Fatalf("output %q: rollback failed %q cause %q", c.output, code, restoreCauseOf(failed))
		}
	}
	output, runErr = "", errors.New("signal: killed")
	err := load()
	if err == nil || err.Error() != "signal: killed" || databaseLoadAtSiteMemoryLimit(err) || restoreCauseOf(restoreRollbackError(err, nil)) != "" {
		t.Fatalf("a kill not proved to be the site's limit: %v", err)
	}
	if restoreCauseOf(errors.New("anything")) != "" || restoreCauseOf(nil) != "" {
		t.Fatal("an untyped failure got a cause")
	}
}

// An import's answer carries the cause beside its code; a kill not proved to
// be the site's limit keeps today's answer.
func TestAnImportTheSiteMemoryLimitStoppedSaysSo(t *testing.T) {
	oldBase := backupBaseDir
	backupBaseDir = t.TempDir()
	t.Cleanup(func() { backupBaseDir = oldBase })
	scope := restoreLockTestScope(71, 72)
	target := databaseLoadTarget{
		DatabaseIdentity: backupspec.DatabaseIdentity{ID: 3, Name: "shop", Type: "mysql"},
		Account:          databaseLoadAccount{User: "shop_user", Password: "pw"}, SiteUser: "shop_test",
	}
	missing := filepath.Join(backupBaseDir, "no-such-safety-copy.cpbak")
	var resp transport.DBToolsImportResponse
	failMariaDBImportLoad(scope, target, missing, "", &databaseClientSiteMemoryError{err: errors.New("signal: killed")}, &resp)
	if resp.Cause != transport.DBImportCauseSiteMemory || resp.Code != transport.DBImportCodeRollbackFailed || !strings.HasPrefix(resp.Error, "signal: killed; ") {
		t.Fatalf("killed at the limit: %+v", resp)
	}
	resp = transport.DBToolsImportResponse{}
	failMariaDBImportLoad(scope, target, missing, "", errors.New("signal: killed"), &resp)
	if resp.Cause != "" || resp.Code != transport.DBImportCodeRollbackFailed || !strings.HasPrefix(resp.Error, "signal: killed; ") {
		t.Fatalf("killed for another reason: %+v", resp)
	}
	resp = transport.DBToolsImportResponse{}
	failMariaDBImportLoad(scope, target, missing, "ERROR 1064 (42000) at line 2: syntax", errors.New("exit status 1"), &resp)
	if resp.Cause != "" || !strings.HasPrefix(resp.Error, "ERROR 1064") {
		t.Fatalf("an engine's refusal: %+v", resp)
	}
}
