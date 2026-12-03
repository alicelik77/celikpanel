package sitesandbox

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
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
			"is-enabled) [ \"$2\" = --quiet ] || cat " + dir + "/word 2>/dev/null; exit $(cat " + dir + "/enabled) ;;\nrestart) exit $(cat " + dir + "/restart) ;;\nesac\nexit 0\n",
	}
	for name, body := range fakes {
		if err := os.WriteFile(filepath.Join(r.bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r.set(t, "gone", 0, 0, true)
	r.clock(t, "1000000")
	return r
}

// clock sets what the guard reads as the time now, in seconds (the clock
// seam: run replaces the script's "date +%s" with reading this file).
func (r *reachGuardRun) clock(t *testing.T, now string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, "now"), []byte(now+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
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
	if !strings.Contains(script, "now=$(date +%s 2>/dev/null || true)") {
		t.Fatal("the guard reads the time otherwise: the clock seam does not reach it")
	}
	script = strings.Replace(script, "now=$(date +%s 2>/dev/null || true)", "now=$(cat "+filepath.Join(r.dir, "now")+" 2>/dev/null || true)", 1)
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
	// A load that fails: said once, never a failed guard; the same file is
	// not restarted at every run (third fix round, N-M4), but again a minute
	// after each of its first five failed tries, then ten minutes after its
	// last try (fifth fix round, M-7; fourth: ten minutes), without a new line.
	r.clock(t, "1000000")
	r.set(t, "gone", 0, 1, true)
	err, out, calls = r.run(t)
	if err != nil || !strings.Contains(calls, restart) || !strings.Contains(out, "could not load it (systemctl status "+ReachUnit+" says why); it is tried again in a minute, after five such tries every ten minutes, at once when "+r.file+" changes, or run: systemctl restart "+ReachUnit) {
		t.Fatalf("a failed load: %v %q %q", err, out, calls)
	}
	if kept, _ := os.ReadFile(r.state); !strings.HasPrefix(string(kept), "failed ") || !strings.HasSuffix(string(kept), " 1000000 1\n") {
		t.Fatalf("the state keeps the checksum, the time and the count: %q", kept)
	}
	// Tries 2 to 6: each a minute after the last; nothing between.
	at := 1000000
	for try := 2; try <= 6; try++ {
		for _, wait := range []int{0, 30, 59} {
			r.clock(t, strconv.Itoa(at+wait))
			if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") || out != "" {
				t.Fatalf("try %d, %d seconds after the last: %v %q %q", try, wait, err, out, calls)
			}
		}
		at += 60
		r.clock(t, strconv.Itoa(at))
		if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || out != "" {
			t.Fatalf("try %d a minute later: tried again, no new line: %v %q %q", try, err, out, calls)
		}
		if kept, _ := os.ReadFile(r.state); !strings.HasSuffix(string(kept), " "+strconv.Itoa(at)+" "+strconv.Itoa(try)+"\n") {
			t.Fatalf("try %d: %q", try, kept)
		}
	}
	// Six tries failed: the next is ten minutes after the last.
	for _, wait := range []int{60, 300, 599} {
		r.clock(t, strconv.Itoa(at+wait))
		if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") || out != "" {
			t.Fatalf("after six tries, %d seconds: %v %q %q", wait, err, out, calls)
		}
	}
	at += 600
	r.clock(t, strconv.Itoa(at))
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || out != "" {
		t.Fatalf("ten minutes later: tried again, no new line: %v %q %q", err, out, calls)
	}
	r.clock(t, strconv.Itoa(at+100))
	if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") || out != "" {
		t.Fatalf("ten minutes count from the last try: %v %q %q", err, out, calls)
	}
	// The state the fourth round's script kept ("failed <checksum> <time>", no
	// count): tried at once, no new line, then counted from one.
	sum, _ := os.ReadFile(r.state)
	fields := strings.Fields(string(sum))
	if err := os.WriteFile(r.state, []byte(strings.Join(fields[:len(fields)-1], " ")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || out != "" {
		t.Fatalf("the fourth round's state: %v %q %q", err, out, calls)
	}
	if kept, _ := os.ReadFile(r.state); !strings.HasSuffix(string(kept), " "+strconv.Itoa(at+100)+" 1\n") {
		t.Fatalf("the fourth round's state, counted: %q", kept)
	}
	// A clock that went back: tried again at once; no clock: only when the
	// file changes.
	r.clock(t, "999000")
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || out != "" {
		t.Fatalf("the clock went back: %v %q %q", err, out, calls)
	}
	r.clock(t, "unknown")
	for i := 0; i < 2; i++ {
		if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") || out != "" {
			t.Fatalf("no clock: %v %q %q", err, out, calls)
		}
	}
	// The state the third round's script kept ("failed <checksum>", no time,
	// no count): tried once, and said.
	kept, _ := os.ReadFile(r.state)
	parts := strings.Fields(string(kept))
	if err := os.WriteFile(r.state, []byte(strings.Join(parts[:3], " ")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.clock(t, "1000800")
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || !strings.Contains(out, "could not load it") {
		t.Fatalf("an earlier script's state: %v %q %q", err, out, calls)
	}
	// The file changed (CelikPanel wrote it again): tried again at once.
	if err := os.WriteFile(r.file, []byte("y"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err, _, calls := r.run(t); err != nil || !strings.Contains(calls, restart) {
		t.Fatalf("a changed file after a failed load: %v %q", err, calls)
	}
	// Loaded by hand meanwhile, then gone again: tried again at once.
	r.set(t, "loaded", 0, 1, true)
	if err, _, calls := r.run(t); err != nil || strings.Contains(calls, "restart") {
		t.Fatalf("loaded: %v %q", err, calls)
	}
	r.set(t, "gone", 0, 0, true)
	if err, out, calls := r.run(t); err != nil || !strings.Contains(calls, restart) || !strings.Contains(out, "loaded it again") {
		t.Fatalf("gone after a failure and a load by hand: %v %q %q", err, out, calls)
	}
}

// TestReachGuardDoesNothingWhenOff (decision D-2): the owner's "off" - the
// unit disabled (or masked), its file removed (is-enabled fails) - is
// respected: no restart; CelikPanel's file not there is no restart either,
// with a line of its own (N-M5); and an nft error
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
		{"the unit disabled and CelikPanel's file not there", 1, false},
	} {
		r.set(t, "gone", c.enabled, 0, c.file)
		if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") {
			t.Fatalf("%s: %v %q %q", c.name, err, out, calls)
		}
	}
	// N-M6: a masked unit is a line of its own that says how to undo it.
	if err := os.WriteFile(filepath.Join(r.dir, "word"), []byte("masked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.set(t, "gone", 1, 0, true)
	if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") || !strings.Contains(out, ReachUnit+" is masked on this server: the table is turned off, nothing is loaded; systemctl unmask "+ReachUnit+" undoes the mask") {
		t.Fatalf("masked: %v %q %q", err, out, calls)
	}
	_ = os.Remove(filepath.Join(r.dir, "word"))
	// N-M5: CelikPanel's file deleted while the unit is enabled is not "off":
	// nothing is restarted and the line says it is written again.
	r.set(t, "gone", 0, 0, false)
	if err, out, calls := r.run(t); err != nil || strings.Contains(calls, "restart") || strings.Contains(out, "turned off, nothing") || !strings.Contains(out, r.file+" is missing, so nothing is loaded again until CelikPanel writes it again at its next step (deleting it does not turn the table off; disabling "+ReachUnit+" does)") {
		t.Fatalf("CelikPanel's file deleted: %v %q %q", err, out, calls)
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

const reachGuardScriptSHA256 = "ffa35df95091fb5dc1b51d1673004202036e0d9e6e3941834716da081f31f76b"

// TestReachGuardUnitAndTimer: the oneshot runs the fixed script and keeps
// systemd's lines every 30 seconds out of the journal while its own go in;
// the timer's lines are ReachGuardTimerSchedule's.
func TestReachGuardUnitAndTimer(t *testing.T) {
	unit := ReachGuardServiceText()
	for _, want := range []string{"Type=oneshot\n", "TimeoutStartSec=180s\n", "ExecStart=/bin/sh /usr/lib/celikpanel-sandbox/reach-guard.sh\n", "SyslogLevel=notice\n", "LogLevelMax=notice\n", "NoNewPrivileges=yes\n"} {
		if !strings.Contains(unit, want) {
			t.Fatalf("unit lacks %q:\n%s", want, unit)
		}
	}
	// N-M4: the guard waits longer than the reach unit's start may take, so
	// its restart returns and it ends with success; the unit's start takes
	// longer than its two lock waits.
	seconds := func(s string) int {
		n, err := strconv.Atoi(strings.TrimSuffix(s, "s"))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if seconds(ReachGuardStartTimeout) <= seconds(ReachUnitStartTimeout) || seconds(ReachUnitStartTimeout) <= 2*seconds(ReachLockWait) {
		t.Fatalf("timeouts: guard %s, unit %s, lock %s", ReachGuardStartTimeout, ReachUnitStartTimeout, ReachLockWait)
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
