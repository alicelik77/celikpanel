package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// S3 fix round 1, decision 7: the tool-wide reading (no subscription, the
// one the panel's timer makes and Components shows) names what belongs to
// the tool as a whole, read only and bounded.

func swapDBMRuntimeDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := dbmRuntimeUnitDir
	dbmRuntimeUnitDir = dir
	t.Cleanup(func() { dbmRuntimeUnitDir = old })
	return dir
}

func dbmFindingCodes(findings []transport.DBManagerFinding) string {
	var out []string
	for _, f := range findings {
		out = append(out, f.Code+":"+f.Setting+"@"+f.File+"#"+f.Unit)
	}
	return strings.Join(out, " ")
}

func writeDBMTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDBManagerToolWideReadingNamesTheTemplateFindings(t *testing.T) {
	runtime := swapDBMRuntimeDir(t)
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	state := func() transport.DBManagerResponse {
		t.Helper()
		s := f.sys.State(context.Background(), 0)
		if !s.OK {
			t.Fatalf("%+v", s)
		}
		return s
	}
	if s := state(); len(s.Findings) != 0 {
		t.Fatalf("a clean tool: %s", dbmFindingCodes(s.Findings))
	}
	before := len(f.calls)

	// A changed template: DBM_TEMPLATE_CHANGED, and a key of the fixed lists
	// it leaves out.
	template := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate)
	raw, err := os.ReadFile(template)
	if err != nil {
		t.Fatal(err)
	}
	ours := string(raw)
	writeDBMTestFile(t, template, ours+"Nice=5\n")
	if got := dbmFindingCodes(state().Findings); got != sitesandbox.DBMTemplateChanged+":@"+template+"#" {
		t.Fatalf("changed template: %s", got)
	}
	changed := strings.Replace(ours, "LimitCORE=0\n", "", 1)
	if changed == ours {
		t.Fatal("the render has no LimitCORE=0 line")
	}
	writeDBMTestFile(t, template, changed)
	if got := dbmFindingCodes(state().Findings); got != sitesandbox.DBMTemplateChanged+":@"+template+"# "+sitesandbox.DBMReducedByOwner+":LimitCORE@"+template+"#" {
		t.Fatalf("a changed template that lowers the protection: %s", got)
	}
	writeDBMTestFile(t, template, ours)
	if s := state(); len(s.Findings) != 0 {
		t.Fatalf("CelikPanel's text back: %s", dbmFindingCodes(s.Findings))
	}

	// Drop-ins of the template units, in the unit directory and the runtime
	// one.
	dropDir := template + ".d"
	nice := filepath.Join(dropDir, "nice.conf")
	home := filepath.Join(dropDir, "home.conf")
	writeDBMTestFile(t, nice, "[Service]\nNice=5\n")
	writeDBMTestFile(t, home, "[Service]\nBindPaths=/home\n")
	writeDBMTestFile(t, filepath.Join(dropDir, "notes.txt"), "not a drop-in\n")
	http := sitesandbox.DBManagerSocketTemplate("http", "")
	accept := filepath.Join(runtime, http+".d", "accept.conf")
	writeDBMTestFile(t, accept, "[Socket]\nAccept=yes\n")
	s := state()
	want := sitesandbox.DBMReducedByOwner + ":BindPaths@" + home + "# " + sitesandbox.DBMOwnerSetting + ":@" + nice + "# " +
		sitesandbox.DBMBreakingSetting + ":Accept@" + accept + "#"
	if got := dbmFindingCodes(s.Findings); got != want {
		t.Fatalf("drop-ins:\n got %s\nwant %s", got, want)
	}
	for _, finding := range s.Findings {
		if finding.Blocking != (finding.Code == sitesandbox.DBMBreakingSetting) {
			t.Fatalf("blocking: %+v", finding)
		}
	}
	// A subscription's reading has them from its instance's own read, not
	// from this one (no file named twice).
	for _, finding := range f.sys.State(context.Background(), 7).Findings {
		if finding.File == nice || finding.File == home || finding.File == accept {
			t.Fatalf("a subscription's reading: %+v", finding)
		}
	}
	_ = os.RemoveAll(dropDir)
	_ = os.RemoveAll(filepath.Dir(accept))

	// Bounded: at most dbmDropInsMax files of one directory; one that is not
	// a regular file is named as an owner's setting, not read.
	for i := 0; i < dbmDropInsMax+4; i++ {
		writeDBMTestFile(t, filepath.Join(dropDir, fmt.Sprintf("%02d.conf", i)), "[Service]\nNice=5\n")
	}
	if got := len(state().Findings); got != dbmDropInsMax {
		t.Fatalf("bounded: %d findings", got)
	}
	_ = os.RemoveAll(dropDir)
	link := filepath.Join(dropDir, "link.conf")
	if err := os.MkdirAll(dropDir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target.conf")
	writeDBMTestFile(t, target, "[Service]\nBindPaths=/home\n")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if got := dbmFindingCodes(state().Findings); got != sitesandbox.DBMOwnerSetting+":@"+link+"#" {
		t.Fatalf("a link: %s", got)
	}

	// Read only: the reading ran no systemctl verb other than its reads.
	for _, call := range f.calls[before:] {
		if !strings.HasPrefix(call, "list-units") && !strings.HasPrefix(call, "show") {
			t.Fatalf("the reading changed something: %q", call)
		}
	}
}

func TestDBManagerToolWideReadingNamesFailedInstances(t *testing.T) {
	swapDBMRuntimeDir(t)
	const svc = "celikpanel-dbmanager@4.service"
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	f.states[svc] = "failed/failed/exit-code"
	s := f.sys.State(context.Background(), 0)
	if got := dbmFindingCodes(s.Findings); !s.OK || got != dbmUnitFailed+":ActiveState@#"+svc {
		t.Fatalf("tool-wide: %s", got)
	}
	// The subscription's own reading names it once (its units' read).
	failed := 0
	for _, finding := range f.sys.State(context.Background(), 4).Findings {
		if finding.Code == dbmUnitFailed && finding.Unit == svc {
			failed++
		}
	}
	if failed != 1 {
		t.Fatalf("the subscription's reading named it %d times", failed)
	}
	// Another subscription's reading does not name it.
	for _, finding := range f.sys.State(context.Background(), 5).Findings {
		if finding.Unit == svc {
			t.Fatalf("subscription 5: %+v", finding)
		}
	}
	for _, call := range f.calls {
		if strings.HasPrefix(call, "reset-failed") || strings.HasPrefix(call, "start") || strings.HasPrefix(call, "stop") {
			t.Fatalf("the reading changed something: %q", call)
		}
	}
}

// TestDBManagerRemovalNamesTheOwnersFilesItKept (decision 9): the removal's
// answer names the files it left with the server's owner the way every
// removal does (OwnerFilesKept), and names none when it kept none.
func TestDBManagerRemovalNamesTheOwnersFilesItKept(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	template := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate)
	raw, err := os.ReadFile(template)
	if err != nil {
		t.Fatal(err)
	}
	writeDBMTestFile(t, template, string(raw)+"Nice=5\n")
	var resp UninstallServiceResponse
	carriedRemoveAnswer(f.sys.Remove(context.Background()), &resp)
	if !resp.Removed || resp.Error != "" || len(resp.OwnerFilesKept) != 1 || resp.OwnerFilesKept[0] != template {
		t.Fatalf("%+v", resp)
	}
	g := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, g)
	var clean UninstallServiceResponse
	carriedRemoveAnswer(g.sys.Remove(context.Background()), &clean)
	if !clean.Removed || len(clean.OwnerFilesKept) != 0 {
		t.Fatalf("%+v", clean)
	}
}

func TestDBManagerPartlyReadingNamesTheOwnersFile(t *testing.T) {
	swapDBMRuntimeDir(t)
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	slice := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerSlice)
	if err := os.Remove(slice); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/null", slice); err != nil {
		t.Fatal(err)
	}
	s := f.sys.State(context.Background(), 0)
	if s.OK || s.Code != dbmPartlyInstalled {
		t.Fatalf("%+v", s)
	}
	if got := dbmFindingCodes(s.Findings); got != dbmOwnerFile+":@"+slice+"#" {
		t.Fatalf("partly: %s", got)
	}
	if s.Findings[0].Want != dbmOwnerFileWay || s.Findings[0].Blocking {
		t.Fatalf("%+v", s.Findings[0])
	}
	// Only absent: nothing of the owner's is named.
	_ = os.Remove(slice)
	if s := f.sys.State(context.Background(), 0); s.Code != dbmPartlyInstalled || len(s.Findings) != 0 {
		t.Fatalf("absent: %+v", s)
	}
}
