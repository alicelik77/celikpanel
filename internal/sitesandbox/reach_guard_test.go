package sitesandbox

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// reachGuardRun is one run of the reach guard's script with a fake nft and a
// fake systemctl in a test folder: nft answers as the folder's "nft" file
// says (loaded, gone, flushed, denied), systemctl logs its calls and answers
// is-enabled and restart with the exit codes of the folder's files.
type reachGuardRun struct {
	dir   string
	bin   string
	file  string
	state string
	log   string
	shell string
}

func newReachGuardRun(t *testing.T) *reachGuardRun {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("runs the guard with /bin/sh")
	}
	dir := t.TempDir()
	r := &reachGuardRun{dir: dir, bin: filepath.Join(dir, "bin"), file: filepath.Join(dir, "reach.nft"),
		state: filepath.Join(dir, "guard.state"), log: filepath.Join(dir, "calls.log")}
	if err := os.MkdirAll(r.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	fakes := map[string]string{
		"nft": "#!/bin/sh\ncase \"$(cat " + dir + "/nft)\" in\n" +
			"loaded) echo 'table inet " + ReachTable + " {'; echo '\tchain output {'; echo '\t\tmeta skuid != @" + ReachSiteSet + " accept'; exit 0 ;;\n" +
			"flushed) echo 'table inet " + ReachTable + " {'; echo '\tchain output {'; echo '\t}'; exit 0 ;;\n" +
			"gone) echo 'Error: No such file or directory' >&2; echo 'list chain inet " + ReachTable + " output' >&2; exit 1 ;;\n" +
			"denied) echo 'netlink: Error: cache initialization failed: Operation not permitted' >&2; exit 1 ;;\n" +
			"esac\nexit 1\n",
		"systemctl": "#!/bin/sh\necho \"systemctl $*\" >> " + r.log + "\ncase \"$1\" in\n" +
			"is-enabled) exit $(cat " + dir + "/enabled) ;;\nrestart) exit $(cat " + dir + "/restart) ;;\nesac\nexit 0\n",
	}
	for name, body := range fakes {
		if err := os.WriteFile(filepath.Join(r.bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r.set(t, "gone", 0, 0, true)
	return r
}

// set says what nft finds, is-enabled's and restart's exit codes and whether
// CelikPanel's file is there.
func (r *reachGuardRun) set(t *testing.T, nft string, enabled, restart int, fileThere bool) {
	t.Helper()
	for name, value := range map[string]string{"nft": nft, "enabled": string(rune('0' + enabled)), "restart": string(rune('0' + restart))} {
		if err := os.WriteFile(filepath.Join(r.dir, name), []byte(value+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if fileThere {
		if err := os.WriteFile(r.file, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	} else {
		_ = os.Remove(r.file)
	}
}

// run runs the script once: its exit error, its output and the systemctl
// calls of this run.
func (r *reachGuardRun) run(t *testing.T) (error, string, string) {
	t.Helper()
	_ = os.Remove(r.log)
	script := ReachGuardScriptText()
	script = strings.Replace(script, "nft="+NFT, "nft="+filepath.Join(r.bin, "nft"), 1)
	script = strings.ReplaceAll(script, ReachFile, r.file)
	script = strings.ReplaceAll(script, ReachGuardStateFile, r.state)
	shell := r.shell
	if shell == "" {
		shell = "/bin/sh"
	}
	cmd := exec.Command(shell, "-c", script)
	cmd.Env = []string{"PATH=" + r.bin + ":/usr/bin:/bin"}
	out, err := cmd.CombinedOutput()
	calls, _ := os.ReadFile(r.log)
	return err, string(out), string(calls)
}

// TestReachGuardLoadsTheTableAgain (decision D-2): with the unit enabled and
// its file there, a table that is gone (nft's "No such file or directory")
// or whose chain lost its rule is loaded again by restarting the unit; the
// line is written once per change of what the guard found, not at every
// run; the run always succeeds, also when the load fails.
func TestReachGuardLoadsTheTableAgain(t *testing.T) {
	r := newReachGuardRun(t)
	restart := "systemctl restart " + ReachUnit
	err, out, calls := r.run(t)
	if err != nil || !strings.Contains(calls, restart) || !strings.Contains(out, "the reach table was gone; "+ReachUnit+" loaded it again") {
		t.Fatalf("a missing table was not loaded again: %v\n%s\n%s", err, out, calls)
	}
	// Gone again at the next run (another flush): loaded again, no new line.
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || out != "" {
		t.Fatalf("the second run: %v %q %q", err, out, calls)
	}
	// In place: nothing done, nothing said.
	r.set(t, "loaded", 0, 0, true)
	if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") || out != "" {
		t.Fatalf("in place: %v %q %q", err, out, calls)
	}
	// The chain without the table's rule (someone flushed the chain).
	r.set(t, "flushed", 0, 0, true)
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || !strings.Contains(out, "loaded it again") {
		t.Fatalf("a flushed chain: %v %q %q", err, out, calls)
	}
	// A load that fails: said once, tried again every run, never a failed guard.
	r.set(t, "gone", 0, 1, true)
	err, out, calls = r.run(t)
	if err != nil || !strings.Contains(calls, restart) || !strings.Contains(out, "could not load it") {
		t.Fatalf("a failed load: %v %q %q", err, out, calls)
	}
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || out != "" {
		t.Fatalf("a failed load, again: %v %q %q", err, out, calls)
	}
}

// TestReachGuardDoesNothingWhenOff (decision D-2): the owner's "off" - the
// unit disabled (or masked), its file removed (is-enabled fails), or
// CelikPanel's file not there - is respected: no restart; and an nft error
// that is not "no such table" does nothing either and is said once.
func TestReachGuardDoesNothingWhenOff(t *testing.T) {
	r := newReachGuardRun(t)
	for _, c := range []struct {
		name    string
		enabled int
		file    bool
	}{
		{"the unit disabled", 1, true},
		{"the unit's file removed", 4, true},
		{"CelikPanel's file not there", 0, false},
	} {
		r.set(t, "gone", c.enabled, 0, c.file)
		if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") {
			t.Fatalf("%s: %v %q %q", c.name, err, out, calls)
		}
	}
	r.set(t, "denied", 0, 0, true)
	err, out, calls := r.run(t)
	if err != nil || strings.Contains(calls, "restart") || !strings.Contains(out, "nft could not read the reach table, so nothing was done: netlink: Error: cache initialization failed: Operation not permitted") {
		t.Fatalf("another nft error: %v %q %q", err, out, calls)
	}
	if err, out, _ := r.run(t); err != nil || out != "" {
		t.Fatalf("said twice: %v %q", err, out)
	}
}

// TestReachGuardWithoutNFT (third fix round, N-M1): nft not at its path is a
// line of its own, said once, and nothing is restarted - under the shell the
// unit runs and under bash, whose "No such file or directory" for a missing
// program once read as "the table is gone".
func TestReachGuardWithoutNFT(t *testing.T) {
	for _, shell := range []string{"/bin/sh", "/bin/bash"} {
		if _, err := os.Stat(shell); err != nil {
			continue
		}
		r := newReachGuardRun(t)
		r.shell = shell
		if err := os.Remove(filepath.Join(r.bin, "nft")); err != nil {
			t.Fatal(err)
		}
		err, out, calls := r.run(t)
		if err != nil || strings.Contains(calls, "restart") || !strings.Contains(out, "nft is not at "+filepath.Join(r.bin, "nft")+" on this server, so the reach table can be neither read nor loaded and nothing was done") {
			t.Fatalf("%s: nft missing: %v %q %q", shell, err, out, calls)
		}
		if err, out, calls := r.run(t); err != nil || out != "" || strings.Contains(calls, "restart") {
			t.Fatalf("%s: nft missing, again: %v %q %q", shell, err, out, calls)
		}
	}
}

// TestReachGuardTextPinned: the guard's text is pinned; every exit is 0
// (decision D-2: never a failed guard for this table's own state).
func TestReachGuardTextPinned(t *testing.T) {
	text := ReachGuardScriptText()
	sum := sha256.Sum256([]byte(text))
	if got := hex.EncodeToString(sum[:]); got != reachGuardScriptSHA256 {
		t.Errorf("the reach guard's text changed (sha256 %s): read it again, then pin it", got)
	}
	for _, line := range strings.Split(text, "\n") {
		if f := strings.Fields(line); len(f) > 0 && f[0] == "exit" && (len(f) != 2 || f[1] != "0") {
			t.Fatalf("the guard can fail its own unit: %q", line)
		}
	}
	for _, no := range []string{EgressTable, "systemctl enable", "systemctl start", "systemctl disable", `"$nft" -f`, `"$nft" delete`, `"$nft" flush`, `"$nft" add`} {
		if strings.Contains(text, no) {
			t.Fatalf("the reach guard does more than restart the reach unit: %q", no)
		}
	}
}

const reachGuardScriptSHA256 = "afc46bd334e42a9b07ed55e772125718580e9ccbe12dceb6771e203fc46ab799"

// TestReachGuardUnitAndTimer: the oneshot runs the fixed script and keeps
// systemd's lines every 30 seconds out of the journal while its own go in;
// the timer's lines are ReachGuardTimerSchedule's.
func TestReachGuardUnitAndTimer(t *testing.T) {
	unit := ReachGuardServiceText()
	for _, want := range []string{"Type=oneshot\n", "ExecStart=/bin/sh /usr/lib/celikpanel-sandbox/reach-guard.sh\n", "SyslogLevel=notice\n", "LogLevelMax=notice\n", "NoNewPrivileges=yes\n"} {
		if !strings.Contains(unit, want) {
			t.Fatalf("unit lacks %q:\n%s", want, unit)
		}
	}
	for _, no := range []string{"After=" + ReachUnit, "Requires=", "[Install]"} {
		if strings.Contains(unit, no) {
			t.Fatalf("unit has %q:\n%s", no, unit)
		}
	}
	timer := ReachGuardTimerText()
	if !strings.Contains(timer, "[Timer]\nOnBootSec=20s\nOnUnitActiveSec=30s\nAccuracySec=5s\n\n[Install]\nWantedBy=timers.target\n") {
		t.Fatalf("timer:\n%s", timer)
	}
}

// TestTheMailGuardHasNoReachLine (decision D-2): the SMTP guard is the mail
// table's alone; egress_r2b_test.go pins its text at origin/main's value.
func TestTheMailGuardHasNoReachLine(t *testing.T) {
	text := EgressGuardScriptText()
	for _, name := range []string{ReachTable, ReachUnit, ReachFile} {
		if strings.Contains(text, name) {
			t.Fatalf("the SMTP guard names %s", name)
		}
	}
}
