package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site's tool steps (R3a second part, 2 Dec 2026). For a site whose PHP
// runs in a service of its own (celikphp-<id>), every command the panel runs
// as that site's account for the application catalogue (installer, the steps
// after it, removal) and the WordPress tools (inventory, copies of verified
// files, WordPress's own database step, maintenance on and off, the copy's
// inventory) runs as the transient unit celiktool-<site id>.service in the
// site's slice, with the sandbox the site's own PHP service has
// (sitesandbox.ToolRunArgs). A site in the earlier form keeps the runners it
// always had (runAsSiteUser, wordpressRunAsSite's direct form), unchanged.
//
// One step runs at a time per site (siteToolLock). Before a step, a unit of
// that name left over is stopped and must be gone (clearTransientUnit, as for
// a Node.js site's install step). Killing systemd-run does not stop the
// unit: when the caller's time ends, the unit is killed and stopped, and the
// answer is the runner's own "did not finish in time". RuntimeMaxSec= a
// minute above the caller's time is systemd's backstop. An Agent that starts
// stops every celiktool-* unit before it serves a request: the steps of an
// earlier Agent end with it, as its children always did.
//
// What a step could not do is told apart (D-024): the step could not be
// started (the server's administrator acts), the step was ended by the site's
// memory limit or reached its task limit (the plan decides), the step's own
// program ended with an error (its exit code, as before), the step did not
// finish in time (as before).
//
// Sitenin araç adımları: kendi PHP hizmeti olan sitede panelin site hesabıyla
// çalıştırdığı her komut, sitenin diliminde ve PHP hizmetiyle aynı korumada
// geçici celiktool-<id> birimi olarak çalışır; eski biçimdeki siteler aynen
// kalır.

// Outcomes of a step beyond its program's own exit code.
const (
	siteToolNotStarted = "not_started"
	siteToolMemory     = "memory"
	siteToolTasks      = "tasks"
)

// siteToolError is a step that did not end by its program's own exit: it
// could not be started, or the site's limits ended it. Its text names no
// unit: a customer may read it.
type siteToolError struct {
	Outcome string
	// Detail is the administrator's reason (logged, never shown to a
	// customer).
	Detail string
}

func (e *siteToolError) Error() string {
	switch e.Outcome {
	case siteToolMemory:
		return "the step was ended because the site reached the memory its plan gives"
	case siteToolTasks:
		return "the step stopped because the site reached the number of processes its plan gives"
	}
	return "the server could not start the step inside the site's protection; the server's administrator reads why in the server's journal"
}

// siteToolExitError is the program's own exit code (the text exec gives).
type siteToolExitError struct{ code int }

func (e *siteToolExitError) Error() string { return "exit status " + strconv.Itoa(e.code) }

// siteToolCall is one command for a site's tool step.
type siteToolCall struct {
	siteID   int
	account  serviceAppAccount
	dir      string
	argv     []string
	stdin    []byte
	umask    string
	env      []string
	readOnly []string
	stdout   io.Writer
	stderr   io.Writer
	// form is the operation's decision (nil: none was carried).
	form *siteToolForm
}

// siteToolForm is whether a site is in the new form, decided ONCE when an
// operation (an application's setup or removal, a WordPress read, update or
// copy) begins and carried through all its steps (R3a fix round, L-S3 and
// A-M6): a later step never changes runner. filesThere: the site's own PHP
// service's unit or configuration was on the server then; a step that finds
// both gone (the site was deleted meanwhile) is refused.
//
// R3a second fix round (M-3): refused is set when the Panel's record says the
// site's PHP runs in a service of its own and the server holds neither that
// service's files nor CelikPanel's record of them: every step of the
// operation is then refused as not started (the reason is the
// administrator's line), never run by the earlier, unlimited runner, which
// absence alone would otherwise choose.
type siteToolForm struct {
	newForm, filesThere bool
	refused             string
}

// decideSiteToolForm makes that decision for siteID. panelForm is the Panel's
// record of the site's form (transport.SitePHPForm*; "" from an earlier Panel:
// the server alone decides, as before). A record of the shared form never
// widens a step: a site whose own service is on the server keeps the tool
// step.
func decideSiteToolForm(siteID int, panelForm string) *siteToolForm {
	form := &siteToolForm{newForm: siteToolNewForm(siteID)}
	if siteID > 0 {
		files := perSitePHPServiceFiles(siteID)
		form.filesThere = files.UnitFile || files.ConfigFile
	}
	if panelForm == transport.SitePHPFormPerSite && !form.newForm {
		form.refused = "the panel records that the site's PHP runs in a service of its own, but neither that service's files nor CelikPanel's record of them are on this server, so the step was not run outside the site's limits; the administrator chooses the site's PHP version again on its PHP settings page, which sets that service up again, then runs the step again"
	}
	return form
}

// siteToolFormKey carries an operation's decisions (one per site) in its
// context.
type siteToolFormKey struct{}

// withSiteToolForms decides once for each of the operation's sites (a copy
// has two) and carries the decisions through its calls.
func withSiteToolForms(ctx context.Context, sites ...transport.WordPressSite) context.Context {
	forms := map[int]*siteToolForm{}
	for _, site := range sites {
		forms[site.SiteID] = decideSiteToolForm(site.SiteID, site.PHPForm)
	}
	return context.WithValue(ctx, siteToolFormKey{}, forms)
}

// siteToolFormOf is the operation's decision for siteID: the one carried by
// ctx, or one made now (from the server alone) when none was carried.
func siteToolFormOf(ctx context.Context, siteID int) *siteToolForm {
	if forms, ok := ctx.Value(siteToolFormKey{}).(map[int]*siteToolForm); ok && forms[siteID] != nil {
		return forms[siteID]
	}
	return decideSiteToolForm(siteID, "")
}

// siteToolFormRefusal is the step's "not started" answer for a refused
// decision (nil when the decision is not refused); the reason goes to the
// Agent's log, never to the customer's words.
func siteToolFormRefusal(siteID int, form *siteToolForm) error {
	if form == nil || form.refused == "" {
		return nil
	}
	log.Printf("site tool step of site %d was not started: %s", siteID, form.refused)
	return &siteToolError{Outcome: siteToolNotStarted, Detail: form.refused}
}

// siteToolNewForm reports whether a site's PHP runs in a service of its own:
// its unit file or its configuration is there, or CelikPanel's record of its
// own files still names the unit (the owner removed the files: R3-0's
// "gone"; the site is still in the new form). A read only (tests replace it).
var siteToolNewForm = func(siteID int) bool {
	if siteID <= 0 {
		return false
	}
	files := perSitePHPServiceFiles(siteID)
	if files.UnitFile || files.ConfigFile {
		return true
	}
	_, recorded := readSandboxLedger()[perSitePHPUnitFile(siteID)]
	return recorded
}

// Seams (tests replace them).
var (
	siteToolCaps    = func(ctx context.Context) sitesandbox.Caps { return sandboxCaps(ctx) }
	siteToolPrepare = func(caps sitesandbox.Caps, account serviceAppAccount) error {
		if err := perSitePHPPrepareSandbox(caps); err != nil {
			return err
		}
		if code, detail := sandboxFolderRefusal(account.Home, account.UID); code != "" {
			return fmt.Errorf("%s: %s", code, detail)
		}
		return nil
	}
	siteToolClear = clearTransientUnit
	// siteToolSystemdRun runs systemd-run with the step's input and output;
	// it returns the exit code of systemd-run (the program's own, or
	// systemd-run's when the unit did not run) or an error when systemd-run
	// itself could not be run.
	siteToolSystemdRun = func(ctx context.Context, args []string, stdin []byte, stdout, stderr io.Writer) (int, error) {
		cmd := exec.CommandContext(ctx, "systemd-run", args...)
		cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
		if stdin != nil {
			cmd.Stdin = bytes.NewReader(stdin)
		}
		cmd.Stdout, cmd.Stderr = stdout, stderr
		cmd.WaitDelay = 5 * time.Second
		err := cmd.Run()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode(), nil
		}
		if err != nil {
			return -1, err
		}
		return 0, nil
	}
	// siteToolKill kills every process of the unit (the time is up).
	siteToolKill = func(unit string) {
		_, _ = appUnitSystemctl(systemctlArgs("kill", "--signal=SIGKILL", unit)...)
	}
	// siteToolManagerLines are systemd's own journal lines about the unit
	// since the step began (_PID=1: a process of the step cannot write one).
	siteToolManagerLines = func(ctx context.Context, unit string, since time.Time) ([]string, error) {
		args := []string{"--no-pager", "-o", "cat", "--since=@" + strconv.FormatFloat(float64(since.UnixMicro())/1e6, 'f', 6, 64), "_PID=1", "UNIT=" + unit}
		out, err := serviceAppRun(ctx, "journalctl", args...)
		if err != nil {
			return nil, fmt.Errorf("journalctl: %v", err)
		}
		return strings.Split(strings.TrimRight(string(out), "\n"), "\n"), nil
	}
	siteToolCounters = readSiteToolCounters
	// siteToolSettle bounds the wait for systemd's last line about a step.
	siteToolSettle = 3 * time.Second
)

// siteToolLocks serialise a site's tool steps (one celiktool-<id> at a
// time); a waiter gives up when its own time ends.
var siteToolLocks sync.Map

func siteToolLock(ctx context.Context, siteID int) (func(), error) {
	value, _ := siteToolLocks.LoadOrStore(siteID, make(chan struct{}, 1))
	slot := value.(chan struct{})
	select {
	case slot <- struct{}{}:
		return func() { <-slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// siteToolClosed holds the sites whose deletion runs (R3a fix round, L-S3
// and A-M6): no tool step of theirs starts, by either runner.
var siteToolClosed sync.Map

// siteToolStepClosed says whether the site's deletion runs.
func siteToolStepClosed(siteID int) bool {
	_, closed := siteToolClosed.Load(siteID)
	return closed
}

// siteToolCloseWait bounds how long a deletion waits for a running step of
// the site to end after it was killed; siteToolCloseTry is how often the
// kill is sent again meanwhile (a step that was about to start is killed
// too).
var (
	siteToolCloseWait = 30 * time.Second
	siteToolCloseTry  = time.Second
)

// closeSiteToolSteps closes a site for tool steps before its deletion: the
// site is marked closed (no new step starts), a running step is killed
// (SIGKILL to every process of celiktool-<id>), the site's step lock is
// taken (held until the deletion ends) and the unit is cleared. It returns
// the function that opens the site again; an error when a step still holds
// the lock after siteToolCloseWait or the unit cannot be cleared (the site
// is then open again and nothing of it was removed).
func closeSiteToolSteps(siteID int) (func(), error) {
	siteToolClosed.Store(siteID, true)
	unit := sitesandbox.ToolUnitName(siteID)
	deadline := time.Now().Add(siteToolCloseWait)
	var unlock func()
	for unlock == nil {
		siteToolKill(unit)
		wait := siteToolCloseTry
		if left := time.Until(deadline); left < wait {
			wait = left
		}
		if wait <= 0 {
			siteToolClosed.Delete(siteID)
			return nil, fmt.Errorf("a tool step of the site (%s) still runs %v after it was stopped", unit, siteToolCloseWait)
		}
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		unlock, _ = siteToolLock(ctx, siteID)
		cancel()
	}
	if err := siteToolClear(unit); err != nil {
		unlock()
		siteToolClosed.Delete(siteID)
		return nil, err
	}
	log.Printf("site %d: closed for tool steps while it is deleted", siteID)
	return func() {
		unlock()
		siteToolClosed.Delete(siteID)
	}, nil
}

// siteToolRuntimeMax is RuntimeMaxSec=: a minute above the caller's time.
func siteToolRuntimeMax(ctx context.Context) int {
	deadline, ok := ctx.Deadline()
	if !ok {
		return sitesandbox.ToolRuntimeMaxSec
	}
	left := int(math.Ceil(time.Until(deadline).Seconds()))
	if left < 1 {
		left = 1
	}
	return left + 60
}

// runSiteToolStep runs one command as the site's tool step. It returns nil
// when the program ended with 0, a *siteToolExitError with its own exit code,
// a *siteToolError for the outcomes above, or ctx's error when the time ended
// (the unit is then stopped).
func runSiteToolStep(ctx context.Context, call siteToolCall) error {
	if siteToolStepClosed(call.siteID) {
		log.Printf("site tool step of site %d was not started: the site is being deleted", call.siteID)
		return &siteToolError{Outcome: siteToolNotStarted, Detail: "the site is being deleted"}
	}
	unlock, err := siteToolLock(ctx, call.siteID)
	if err != nil {
		return err
	}
	defer unlock()
	unit := sitesandbox.ToolUnitName(call.siteID)
	notStarted := func(detail string) error {
		log.Printf("site tool step of site %d was not started: %s", call.siteID, detail)
		return &siteToolError{Outcome: siteToolNotStarted, Detail: detail}
	}
	// R3a fix round (L-S3, A-M6): never while the site is deleted, and never
	// for a site whose own PHP service's files were there when the operation
	// began and are gone now (the deletion removed them): such a step is
	// refused, not run by the earlier runner.
	if siteToolStepClosed(call.siteID) {
		return notStarted("the site is being deleted")
	}
	if call.form != nil && call.form.filesThere && !perSitePHPServiceFiles(call.siteID).UnitFile && !perSitePHPServiceFiles(call.siteID).ConfigFile {
		return notStarted("the site's own PHP service was removed while the operation ran (the site was deleted)")
	}
	caps := siteToolCaps(ctx)
	// The sandbox is the site's own PHP service's, from the function that
	// renders that service.
	service := services.PerSitePHPService{SiteID: call.siteID, User: call.account.Name, Group: call.account.Group, Home: call.account.Home, Caps: caps}
	args, err := sitesandbox.ToolRunArgs(sitesandbox.ToolStep{
		Service: service.Profile(), SiteID: call.siteID, User: call.account.Name, Group: call.account.Group, Home: call.account.Home,
		WorkDir: call.dir, UMask: call.umask, ReadOnly: call.readOnly, Env: call.env,
		RuntimeMaxSec: siteToolRuntimeMax(ctx), Argv: call.argv,
	}, caps)
	if err != nil {
		return notStarted(err.Error())
	}
	if err := siteToolPrepare(caps, call.account); err != nil {
		return notStarted(err.Error())
	}
	if err := siteToolClear(unit); err != nil {
		return notStarted(err.Error())
	}
	before := siteToolCounters(call.siteID)
	since := time.Now()
	code, runErr := siteToolSystemdRun(ctx, args, call.stdin, call.stdout, call.stderr)
	if ctx.Err() != nil {
		siteToolKill(unit)
		if err := siteToolClear(unit); err != nil {
			log.Printf("site tool step of site %d: after its time ended: %v", call.siteID, err)
		}
		return ctx.Err()
	}
	if runErr != nil {
		return notStarted("systemd-run: " + runErr.Error())
	}
	if code == 0 {
		return nil
	}
	after := siteToolCounters(call.siteID)
	lines, readErr := siteToolSettledLines(ctx, unit, since)
	verdict := classifySiteToolEnd(lines, readErr == nil, before, after)
	switch verdict {
	case siteToolNotStarted:
		return notStarted(fmt.Sprintf("systemd-run ended with %d; systemd: %s", code, strings.Join(siteToolLastLines(lines, 6), " | ")))
	case siteToolMemory, siteToolTasks:
		log.Printf("site tool step of site %d ended at the site's %s limit (exit %d)", call.siteID, verdict, code)
		return &siteToolError{Outcome: verdict, Detail: fmt.Sprintf("exit %d", code)}
	}
	return &siteToolExitError{code: code}
}

// siteToolSettledLines reads systemd's lines about the step until its last
// one is there (systemd writes them while systemd-run returns).
func siteToolSettledLines(ctx context.Context, unit string, since time.Time) ([]string, error) {
	deadline := time.Now().Add(siteToolSettle)
	for {
		lines, err := siteToolManagerLines(ctx, unit, since)
		if err == nil && siteToolEnded(lines) {
			return lines, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return lines, err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

var (
	siteToolEndLine = regexp.MustCompile(`Failed with result|Dependency failed|Failed to start|Deactivated successfully|Succeeded\.`)
	// siteToolResultLine is the unit's own result (systemd's line).
	siteToolResultLine = regexp.MustCompile(`Failed with result '([a-z-]+)'`)
	// siteToolStartedLine: the start job finished, so the program was
	// executed (the step runs with Type=exec).
	siteToolStartedLine = regexp.MustCompile(`^Started `)
	// siteToolFailedStartLine: the start job failed, so the program was never
	// executed (its set-up, a dependency or the helper's step failed).
	siteToolFailedStartLine = regexp.MustCompile(`^(Failed to start |Dependency failed for )`)
)

// siteToolEnded says whether systemd's lines about a step are complete: the
// unit's end is there and so is the end of its start job (either "Started"
// or "Failed to start" / "Dependency failed for"), which systemd writes in
// separate lines.
func siteToolEnded(lines []string) bool {
	end, job := false, false
	for _, line := range lines {
		if siteToolEndLine.MatchString(line) {
			end = true
		}
		if siteToolStartedLine.MatchString(line) || siteToolFailedStartLine.MatchString(line) {
			job = true
		}
	}
	return end && job
}

// classifySiteToolEnd says why a step ended with a non-zero code: its site's
// memory limit, its task limit, not started, or "" for the program's own
// exit.
//
// R3a fix round (A-M4): "not started" only when systemd's own lines of this
// run (PID 1's, since the step began; one step of a site at a time) say the
// start job failed - "Failed to start" or "Dependency failed for", and no
// "Started" - never from the exit status alone: a program that ran may exit
// with any status, 200-245 included. A memory end is the unit's own result
// ('oom-kill') when systemd gave a result; only when no result could be read
// is the slice's kill counter taken (it also counts the site's PHP service's
// kills). The task limit has no unit result: the slice's counter decides it,
// as before. Lines that could not be read never make a step "not started".
func classifySiteToolEnd(lines []string, read bool, before, after siteToolSliceCounters) string {
	result := ""
	started, failedStart := false, false
	for _, line := range lines {
		if m := siteToolResultLine.FindStringSubmatch(line); m != nil {
			result = m[1]
		}
		if siteToolStartedLine.MatchString(line) {
			started = true
		}
		if siteToolFailedStartLine.MatchString(line) {
			failedStart = true
		}
	}
	counters := before.read && after.read
	switch {
	case result == "oom-kill":
		return siteToolMemory
	case (!read || result == "") && counters && after.oomKills > before.oomKills:
		return siteToolMemory
	case counters && after.tasksHit(before):
		return siteToolTasks
	case read && failedStart && !started:
		return siteToolNotStarted
	}
	return ""
}

// siteToolSliceCounters are the site's slice counters a step's end is read
// against (the slice's own files; the step's cgroup is gone by then).
type siteToolSliceCounters struct {
	read     bool
	oomKills int64
	// local: pids.events.local exists (its "max" counts the slice's own
	// limit); otherwise the slice's peak is compared with its limit.
	local     bool
	limitHits int64
	atLimit   bool
	// memoryLocal: memory.events.local was read; memoryLimitHits is its
	// "oom", which rises only when the slice's OWN memory limit was reached
	// (internal/sitesandbox/slice.go, SliceCounters). The database client's
	// runner reads it (database_client_memory.go); the step's own rule above
	// does not.
	memoryLocal     bool
	memoryLimitHits int64
}

func (c siteToolSliceCounters) tasksHit(before siteToolSliceCounters) bool {
	if c.local && before.local {
		return c.limitHits > before.limitHits
	}
	return c.atLimit && !before.atLimit
}

func readSiteToolCounters(siteID int) siteToolSliceCounters {
	dir := filepath.Join(siteSliceCgroupRoot, sitesandbox.SliceName(siteID))
	events, err := os.ReadFile(filepath.Join(dir, "memory.events"))
	if err != nil {
		return siteToolSliceCounters{}
	}
	c := siteToolSliceCounters{read: true, oomKills: cgroupCount(string(events), "oom_kill")}
	if local, err := os.ReadFile(filepath.Join(dir, "memory.events.local")); err == nil {
		c.memoryLocal, c.memoryLimitHits = true, cgroupCount(string(local), "oom")
	}
	if local, err := os.ReadFile(filepath.Join(dir, "pids.events.local")); err == nil {
		c.local, c.limitHits = true, cgroupCount(string(local), "max")
		return c
	}
	peak, limit := strings.TrimSpace(readSmallFile(filepath.Join(dir, "pids.peak"))), strings.TrimSpace(readSmallFile(filepath.Join(dir, "pids.max")))
	p, perr := strconv.ParseInt(peak, 10, 64)
	l, lerr := strconv.ParseInt(limit, 10, 64)
	c.atLimit = perr == nil && lerr == nil && l > 0 && p >= l
	return c
}

func cgroupCount(text, key string) int64 {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == key {
			n, _ := strconv.ParseInt(fields[1], 10, 64)
			return n
		}
	}
	return 0
}

func siteToolLastLines(lines []string, n int) []string {
	if len(lines) > n {
		return lines[len(lines)-n:]
	}
	return lines
}

// siteToolProgram finds a command's program in a runner's own search list
// (the one its PATH had), so the step runs the program the earlier runner
// ran; a name with a slash is taken as it is.
func siteToolProgram(name string, dirs []string) (string, error) {
	if strings.Contains(name, "/") {
		return name, nil
	}
	for _, dir := range dirs {
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("%s is not installed", name)
}

// siteToolReadOnly lists the panel's files a command names (a word, or the
// value after a word's "="): the files the step's view binds back.
func siteToolReadOnly(argv []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, word := range argv {
		candidates := []string{word}
		if _, value, ok := strings.Cut(word, "="); ok {
			candidates = append(candidates, value)
		}
		for _, candidate := range candidates {
			for _, folder := range sitesandbox.ToolPanelFolders {
				if strings.HasPrefix(candidate, folder+"/") && filepath.Clean(candidate) == candidate && !seen[candidate] {
					seen[candidate] = true
					out = append(out, candidate)
				}
			}
		}
	}
	return out
}

// siteToolKilledError is a step whose time ended: the unit was killed, as
// the earlier runner killed its process group. Its text is the one that
// runner gave ("signal: killed").
type siteToolKilledError struct{ cause error }

func (e *siteToolKilledError) Error() string { return "signal: killed" }
func (e *siteToolKilledError) Unwrap() error { return e.cause }

// wordpressRunInToolStep is wordpressRunAsSite for a site whose PHP runs in a
// service of its own: the same account checks ran before it, the same
// program, environment, umask (the Agent's 0027) and output limits (8 MiB
// out, 4 KiB of errors), and the same answer: the output, or
// "<program>: <error>: <detail>".
var wordpressRunInToolStep = func(ctx context.Context, site wordpressToolSite, dir string, stdin []byte, binary string, args []string) ([]byte, error) {
	account, err := serviceAppLookupAccountByName(site.Username, site.Home)
	if err != nil {
		return nil, err
	}
	argv := append([]string{binary}, args...)
	stdout := &limitedBuffer{left: 8 << 20}
	stderr := &limitedBuffer{left: 4 << 10}
	err = runSiteToolStep(ctx, siteToolCall{
		siteID: site.SiteID, account: account, dir: dir, argv: argv, stdin: stdin, umask: "0027",
		env: []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C", "LANG=C",
			"HOME=" + account.Home, "USER=" + account.Name},
		readOnly: siteToolReadOnly(argv), stdout: stdout, stderr: stderr, form: siteToolFormOf(ctx, site.SiteID),
	})
	if err == nil {
		return stdout.buffer.Bytes(), nil
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		err = &siteToolKilledError{cause: err}
	}
	var limit *siteToolError
	if errors.As(err, &limit) {
		return nil, fmt.Errorf("%s: %w", filepath.Base(binary), err)
	}
	detail := strings.TrimSpace(stderr.buffer.String())
	if detail == "" {
		detail = strings.TrimSpace(boundedText(stdout.buffer.String(), 300))
	}
	if detail != "" {
		return nil, fmt.Errorf("%s: %w: %s", filepath.Base(binary), err, boundedText(detail, 300))
	}
	return nil, fmt.Errorf("%s: %w", filepath.Base(binary), err)
}

// wordpressToolSite is the part of a WordPress site a tool step needs (its
// home was proved by wordpressRunAsSite).
type wordpressToolSite struct {
	SiteID   int
	Username string
	Home     string
}

// wordpressToolCode is a WordPress answer's code for a step that did not end
// by its own program ("" for any other error).
func wordpressToolCode(err error) string {
	// R4c6 (N3): the run-as-site step refused it before it ran.
	if _, ok := siteAccountRefusalOf(err); ok {
		return transport.SiteStepRefused
	}
	var limit *siteToolError
	if !errors.As(err, &limit) {
		return ""
	}
	switch limit.Outcome {
	case siteToolMemory:
		return transport.WordPressCodeSiteMemory
	case siteToolTasks:
		return transport.WordPressCodeSiteTasks
	}
	return transport.WordPressCodeToolNotStarted
}

// siteToolScriptDir holds the fixed scripts a step runs instead of a shell or
// PHP text on its command line ("$" cannot be passed to systemd-run): root's
// files, readable by every account, named by their digest, no secret in them.
var siteToolScriptDir = "/var/lib/celikpanel-app-setup/steps"

// siteToolFolderOwner is the owner the step files' folders must have: root
// (tests that run as an ordinary account set their own).
var siteToolFolderOwner = 0

// siteToolFolders are the two folders a step's files live in: the setup
// folder (the prepend file) and its steps folder (the fixed scripts).
func siteToolFolders() []string {
	return []string{filepath.Dir(siteToolScriptDir), siteToolScriptDir}
}

// siteToolCheckFolder is the R3a fix round's check (A-M3), made without
// following a link (Lstat): the folder is a real folder, root's, and not
// writable by its group or by others. Anything else is a step that is not
// started, with its reason for the administrator; nothing in the folder is
// read, written or removed. A folder that is not there passes when absentOK
// (nothing of it is used; it is made and checked when a file is written).
func siteToolCheckFolder(dir string, absentOK bool) error {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) && absentOK {
		return nil
	}
	if err != nil {
		return &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step files' folder %s could not be read: %v", dir, err)}
	}
	if !info.IsDir() {
		return &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step files' folder %s is not a real folder (a link or a file is there); CelikPanel follows nothing in it", dir)}
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != siteToolFolderOwner {
		return &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step files' folder %s does not belong to root; CelikPanel uses nothing in it until root owns it again", dir)}
	}
	if info.Mode().Perm()&0o022 != 0 {
		return &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step files' folder %s can be written by accounts other than root (mode %04o); CelikPanel uses nothing in it until only root can write it", dir, info.Mode().Perm())}
	}
	return nil
}

// logSiteToolRefusal writes a not-started step's reason to the Agent's log
// (the answer carries only the customer's words) and returns err.
func logSiteToolRefusal(siteID int, err error) error {
	var refused *siteToolError
	if errors.As(err, &refused) && refused.Outcome == siteToolNotStarted {
		log.Printf("site tool step of site %d was not started: %s", siteID, refused.Detail)
	}
	return err
}

// siteToolCheckFolders checks both folders before a step that may use a
// file of theirs (the prepend file, a fixed script) runs.
func siteToolCheckFolders() error {
	for _, dir := range siteToolFolders() {
		if err := siteToolCheckFolder(dir, true); err != nil {
			return err
		}
	}
	return nil
}

// ensureSiteToolScript writes one such script (once) and returns its path.
// R3a fix round (A-M3): each folder is checked by siteToolCheckFolder after
// it is made and before anything in it is read or written; a script already
// there is used only when it is a regular file of root's that only root can
// write, else it is replaced (the folder is root's alone by then).
func ensureSiteToolScript(extension, content string) (string, error) {
	for _, dir := range siteToolFolders() {
		if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
			return "", &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step files' folder %s could not be made: %v", dir, err)}
		}
		if err := siteToolCheckFolder(dir, false); err != nil {
			return "", err
		}
		if info, err := os.Lstat(dir); err == nil && info.Mode().Perm() != 0o755 {
			// Made under the Agent's UMask=0027 (0750): every site's account
			// must read the scripts.
			if err := os.Chmod(dir, 0o755); err != nil {
				return "", &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step files' folder %s could not be made readable: %v", dir, err)}
			}
		}
	}
	sum := sha256.Sum256([]byte(content))
	target := filepath.Join(siteToolScriptDir, hex.EncodeToString(sum[:])+"."+extension)
	if info, err := os.Lstat(target); err == nil {
		stat, ok := info.Sys().(*syscall.Stat_t)
		if info.Mode().IsRegular() && ok && int(stat.Uid) == siteToolFolderOwner && info.Mode().Perm()&0o022 == 0 {
			if current, err := os.ReadFile(target); err == nil && string(current) == content {
				return target, nil
			}
		}
		if err := os.Remove(target); err != nil {
			return "", &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step file %s could not be replaced: %v", target, err)}
		}
	}
	if err := services.WriteFileDurably(target, []byte(content), 0o644); err != nil {
		return "", &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step file %s could not be written: %v", target, err)}
	}
	if err := os.Chmod(target, 0o644); err != nil {
		return "", &siteToolError{Outcome: siteToolNotStarted, Detail: fmt.Sprintf("the step file %s could not be made readable: %v", target, err)}
	}
	return target, nil
}

// siteToolArgv turns a command whose text holds "$" into the same command
// that reads that text from a fixed script: `sh -c <text> <name> <args>`
// becomes `/bin/sh <script> <args>`, and `php … -r <code> …` becomes
// `php … <script> …` with "<?php" before the code. Any other word with "$"
// is refused.
func siteToolArgv(argv []string) ([]string, error) {
	if len(argv) >= 3 && filepath.Base(argv[0]) == "sh" && argv[1] == "-c" {
		script, err := ensureSiteToolScript("sh", argv[2])
		if err != nil {
			return nil, err
		}
		out := []string{argv[0], script}
		if len(argv) > 4 {
			out = append(out, argv[4:]...)
		}
		return out, nil
	}
	out := append([]string(nil), argv...)
	for i := 1; i+1 < len(out); i++ {
		if out[i] == "-r" && strings.HasPrefix(filepath.Base(out[0]), "php") {
			script, err := ensureSiteToolScript("php", "<?php\n"+out[i+1])
			if err != nil {
				return nil, err
			}
			out = append(append(out[:i:i], script), out[i+2:]...)
			break
		}
	}
	for _, word := range out {
		if why := sitesandbox.ToolWordRefusal(word); why != "" {
			return nil, errors.New("a word of the command cannot be run inside the site's protection: " + why)
		}
	}
	return out, nil
}

// stopLeftoverSiteToolSteps stops every celiktool-* unit an earlier Agent
// left (it runs before any request is served: this Agent has started none).
// The step's operation then answers as when its Agent stopped before this
// release (its program was killed with the Agent).
func stopLeftoverSiteToolSteps(systemctl func(args ...string) ([]byte, error)) []string {
	out, err := systemctl(systemctlArgs("list-units", "--all", "--plain", "--no-legend", "--no-pager", "celiktool-*.service")...)
	if err != nil {
		return []string{"the tool steps of an earlier Agent could not be listed: " + strings.TrimSpace(string(out))}
	}
	var notes []string
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || !sitesandbox.ToolUnit(fields[0]) {
			continue
		}
		unit := fields[0]
		_, _ = systemctl(systemctlArgs("kill", "--signal=SIGKILL", unit)...)
		if err := siteToolClear(unit); err != nil {
			notes = append(notes, unit+" of an earlier Agent could not be cleared: "+err.Error())
			continue
		}
		notes = append(notes, unit+" of an earlier Agent was stopped")
	}
	return notes
}
