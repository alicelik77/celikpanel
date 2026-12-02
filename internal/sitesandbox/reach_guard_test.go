package sitesandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// runReachGuard runs the egress guard with a fake nft (listing reach as
// given) and a fake systemctl (is-enabled answers enabled; restart answers
// restart) that logs its calls, and the reach file present or not.
func runReachGuard(t *testing.T, reachListed string, fileThere bool, enabled, restart int) (error, string, string) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("runs the guard with /bin/sh")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	log := filepath.Join(dir, "calls.log")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	reachFile := filepath.Join(dir, "reach.nft")
	if fileThere {
		if err := os.WriteFile(reachFile, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fakes := map[string]string{
		"nft":       "#!/bin/sh\ncase \"$*\" in\n*" + ReachTable + "*) echo '" + reachListed + "'; exit 0 ;;\nlist*) echo '@smtp_blocked'; exit 0 ;;\nesac\n",
		"systemctl": "#!/bin/sh\necho \"systemctl $*\" >> " + log + "\ncase \"$1\" in\nis-enabled) exit " + itoa(enabled) + " ;;\nrestart) exit " + itoa(restart) + " ;;\nesac\nexit 0\n",
	}
	for name, body := range fakes {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script := strings.ReplaceAll(EgressGuardScriptText(), "/sys/fs/cgroup", filepath.Join(dir, "no-cgroups"))
	script = strings.Replace(script, "nft="+NFT, "nft="+filepath.Join(bin, "nft"), 1)
	script = strings.ReplaceAll(script, ReachFile, reachFile)
	cmd := exec.Command("/bin/sh", "-c", script)
	cmd.Env = []string{"PATH=" + bin + ":/usr/bin:/bin"}
	out, err := cmd.CombinedOutput()
	raw, _ := os.ReadFile(log)
	return err, string(out), string(raw)
}

func itoa(n int) string {
	return string(rune('0' + n))
}

// TestEgressGuardLoadsTheReachTableAgain: the guard restarts the reach unit
// when the table's rule is gone, its file is there and the unit is enabled;
// never when the table is there, the file is not (no table was ever put in
// place) or the owner turned the unit off. A restart that fails is said and
// fails the run.
func TestEgressGuardLoadsTheReachTableAgain(t *testing.T) {
	restart := "systemctl restart " + ReachUnit
	err, out, calls := runReachGuard(t, "", true, 0, 0)
	if err != nil || !strings.Contains(calls, restart) || !strings.Contains(out, "the reach table was missing") {
		t.Fatalf("a missing table was not loaded again: %v\n%s\n%s", err, out, calls)
	}
	for _, c := range []struct {
		name    string
		listed  string
		file    bool
		enabled int
	}{
		{"in place", "meta skuid != @" + ReachSiteSet + " accept", true, 0},
		{"never installed", "", false, 0},
		{"turned off by the owner", "", true, 1},
	} {
		err, out, calls := runReachGuard(t, c.listed, c.file, c.enabled, 0)
		if err != nil || strings.Contains(calls, "restart "+ReachUnit) {
			t.Fatalf("%s: %v\n%s\n%s", c.name, err, out, calls)
		}
	}
	err, out, _ = runReachGuard(t, "", true, 0, 1)
	if err == nil || !strings.Contains(out, "the reach table could not be loaded") {
		t.Fatalf("a failed restart passed silently: %v\n%s", err, out)
	}
}
