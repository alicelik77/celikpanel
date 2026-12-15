package main

import (
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// alpha.169 fix round (S3 (b)): the lab's drop-ins on the tool's template
// (a sandbox line, the privileges, the memory limit, the capabilities) are
// each "protection reduced by your settings", never an ordinary owner
// setting; the slice's drop-ins that "systemctl set-property" writes in the
// system.control places are read too: a scheduling weight is an owner
// setting, a memory limit lifted is reduced. Test values only.
func TestDBManagerToolWideReadingCallsNoUnnamedKeyHarmless(t *testing.T) {
	swapDBMRuntimeDir(t)
	f := newDBMFake(t, true, dbmMariaDB)
	dbmInstalled(t, f)
	dropDir := filepath.Join(f.sys.unitDir, sitesandbox.DBManagerServiceTemplate) + ".d"
	sliceDir := func(i int) string { return filepath.Join(dbmControlUnitDirs[i], sitesandbox.DBManagerSlice+".d") }
	files := map[string]string{
		filepath.Join(dropDir, "60-owner-home.conf"):    "[Service]\nProtectHome=no\n",
		filepath.Join(dropDir, "61-owner-nnp.conf"):     "[Service]\nNoNewPrivileges=no\n",
		filepath.Join(dropDir, "62-owner-mem.conf"):     "[Service]\nMemoryMax=infinity\n",
		filepath.Join(dropDir, "63-owner-cap.conf"):     "[Service]\nCapabilityBoundingSet=\nAmbientCapabilities=CAP_DAC_OVERRIDE\n",
		filepath.Join(dropDir, "64-owner-new.conf"):     "[Service]\nSomeKeyNobodyListed=yes\n",
		filepath.Join(dropDir, "50-owner-nice.conf"):    "[Service]\nNice=5\nCPUWeight=50\nIOWeight=50\n",
		filepath.Join(sliceDir(0), "50-CPUWeight.conf"): "[Slice]\nCPUWeight=50\n",
		filepath.Join(sliceDir(1), "50-MemoryMax.conf"): "[Slice]\nMemoryMax=infinity\n",
	}
	for path, text := range files {
		writeDBMTestFile(t, path, text)
	}
	want := map[string]string{
		filepath.Join(dropDir, "60-owner-home.conf"):    sitesandbox.DBMReducedByOwner + ":ProtectHome",
		filepath.Join(dropDir, "61-owner-nnp.conf"):     sitesandbox.DBMReducedByOwner + ":NoNewPrivileges",
		filepath.Join(dropDir, "62-owner-mem.conf"):     sitesandbox.DBMReducedByOwner + ":MemoryMax",
		filepath.Join(dropDir, "63-owner-cap.conf"):     sitesandbox.DBMReducedByOwner + ":AmbientCapabilities",
		filepath.Join(dropDir, "64-owner-new.conf"):     sitesandbox.DBMReducedByOwner + ":SomeKeyNobodyListed",
		filepath.Join(dropDir, "50-owner-nice.conf"):    sitesandbox.DBMOwnerSetting + ":",
		filepath.Join(sliceDir(0), "50-CPUWeight.conf"): sitesandbox.DBMOwnerSetting + ":",
		filepath.Join(sliceDir(1), "50-MemoryMax.conf"): sitesandbox.DBMReducedByOwner + ":MemoryMax",
	}
	got := map[string]string{}
	findings := dbmToolWideState(t, f).Findings
	for _, finding := range findings {
		got[finding.File] = finding.Code + ":" + finding.Setting
	}
	for path, judged := range want {
		if got[path] != judged {
			t.Errorf("%s: %q, want %q", filepath.Base(path), got[path], judged)
		}
	}
	if len(findings) != len(want) {
		t.Errorf("findings: %s", dbmFindingCodes(findings))
	}
}
