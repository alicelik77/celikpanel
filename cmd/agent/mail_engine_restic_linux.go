package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/enginebridge"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Today's backup engine of the mail copies is restic, from the system's own
// packages (design "Mail backup", slice 3). Measured with 0.18.0 on Debian 13
// on 23 Dec 2026; older ones cannot speak over a local socket.
//
// Every command runs in a box of its own: a transient unit whose root folder
// is empty but for the program and the system's libraries, without a network,
// with bounds on memory, processor and time. It sees the finished copy
// read-only, its own cache, and the one socket on which the Panel answers for
// the remote place (internal/enginebridge). The passphrase is written to its
// standard input. Its own configuration and every variable it reads are not
// used.
//
// Bugünkü yedek programı restic'tir: ağsız, boş bir kutuda çalışır; yalnız
// bitmiş kopyayı, kendi önbelleğini ve panelin soketini görür.

const (
	resticInBox   = "/usr/bin/restic"
	resticPackage = "restic"
	resticMajor   = 0
	resticMinor   = 18
	resticUnit    = "celikpanel-mail-engine-"
	resticStderr  = 32 << 10
	resticLine    = 32 << 20
)

// Seams for tests: where the package puts the program, and where the boxes are.
var (
	resticPath  = "/usr/bin/restic"
	resticBoxes = "/run/celikpanel-mail-engine"
)

type resticEngine struct{}

func installedMailBackupEngine() mailBackupEngine { return resticEngine{} }

// ----- the package -----

var resticVersionText = regexp.MustCompile(`^(?:[0-9]+:)?([0-9]+)\.([0-9]+)`)

func resticVersionFits(version string) bool {
	part := resticVersionText.FindStringSubmatch(version)
	if part == nil {
		return false
	}
	major, _ := strconv.Atoi(part[1])
	minor, _ := strconv.Atoi(part[2])
	return major > resticMajor || major == resticMajor && minor >= resticMinor
}

// resticAptFacts reads what the package manager knows. Seams for tests.
var (
	resticFamily     = detectPkgFamily
	resticInstalled  = resticInstalledVersion
	resticAptOffer   = resticOffer
	resticAptInstall = func(ctx context.Context, version string) error {
		_, err := installPackagesAtVersionContext(ctx, []string{resticPackage}, version)
		return err
	}
)

func resticInstalledVersion(ctx context.Context) string {
	if _, err := resolveFixedRootExecutable(resticPath); err != nil {
		return ""
	}
	profile, err := verifiedHostProfile("apt")
	if err != nil {
		return ""
	}
	dpkg, err := executableForProfile(profile, "apt", "dpkg-query")
	if err != nil {
		return ""
	}
	command := serviceMutationCommand(ctx, dpkg, "-W", "-f", "${Status}\t${Version}", "--", resticPackage)
	command.Env = bindSafeAPTCommandEnvironment()
	out, err := command.CombinedOutputLimited(64 << 10)
	if err != nil {
		return ""
	}
	version, _ := strings.CutPrefix(string(out), "install ok installed\t")
	if !validDebianVersion(version) {
		return ""
	}
	return version
}

// resticOffer is the version the system would install, and whether it comes
// from the distribution itself.
func resticOffer(ctx context.Context, refresh bool) (version string, official bool, err error) {
	profile, err := verifiedHostProfile("apt")
	if err != nil {
		return "", false, err
	}
	aptCache, err := executableForProfile(profile, "apt", "apt-cache")
	if err != nil {
		return "", false, err
	}
	if refresh {
		aptGet, err := executableForProfile(profile, "apt", "apt-get")
		if err != nil {
			return "", false, err
		}
		packageOperationMu.Lock()
		defer packageOperationMu.Unlock()
		refreshAptListsIfStaleWithExecutable(ctx, time.Hour, aptGet)
	}
	read := func(args ...string) ([]byte, error) {
		return runServiceMutationCombinedOutputEnv(ctx, append(os.Environ(), "LC_ALL=C", "LANG=C"), aptCache, append([]string{"policy"}, args...)...)
	}
	one, err := read(resticPackage)
	if err != nil {
		return "", false, err
	}
	all, err := read()
	if err != nil {
		return "", false, err
	}
	version = parseAptInstallCandidate(one)
	return version, version != "" && aptVersionIsOfficial(string(one), string(all), version), nil
}

var aptPriority = regexp.MustCompile(`^ *-?[0-9]+ (.+)$`)

// aptVersionIsOfficial: one of the sources that offer this version signs
// itself as Debian or Ubuntu. one is "apt-cache policy <package>", all is
// "apt-cache policy" with the release line of each source.
func aptVersionIsOfficial(one, all, version string) bool {
	official := map[string]bool{}
	source := ""
	for _, line := range strings.Split(all, "\n") {
		if found := aptPriority.FindStringSubmatch(line); found != nil {
			source = strings.TrimSpace(found[1])
			continue
		}
		if release, ok := strings.CutPrefix(strings.TrimSpace(line), "release "); ok {
			for _, field := range strings.Split(release, ",") {
				if field == "o=Debian" || field == "o=Ubuntu" {
					official[source] = true
				}
			}
		}
	}
	_, table, _ := strings.Cut(one, "Version table:")
	mine := false
	for _, line := range strings.Split(table, "\n") {
		words := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "*** "))
		if len(words) == 2 { // a version and its priority
			mine = words[0] == version
			continue
		}
		if found := aptPriority.FindStringSubmatch(line); mine && found != nil && official[strings.TrimSpace(found[1])] {
			return true
		}
	}
	return false
}

func (resticEngine) state(ctx context.Context) transport.MailEngineState {
	state := transport.MailEngineState{Name: "restic", Package: resticPackage}
	refuse := func(code, detail string) transport.MailEngineState {
		state.Code, state.Detail = code, detail
		return state
	}
	need := fmt.Sprintf("%d.%d or later is needed", resticMajor, resticMinor)
	switch resticFamily() {
	case "apt":
	case "":
		return refuse(transport.MailEngineCodeBusy, "the system did not say yet that it is ready")
	default:
		return refuse(transport.MailEngineCodeUnsupported, "CelikPanel uses restic from the packages of Debian and Ubuntu only")
	}
	if version := resticInstalled(ctx); version != "" {
		state.Installed, state.Version = true, version
		if !resticVersionFits(version) {
			return refuse(transport.MailEngineCodeUnsupported, "restic "+version+" is installed; "+need)
		}
		return state
	}
	// The package lists are not refreshed for a question; installing does it.
	offer, _, err := resticAptOffer(ctx, false)
	if err == nil && offer != "" && !resticVersionFits(offer) {
		return refuse(transport.MailEngineCodeUnsupported, "this system's package is restic "+offer+"; "+need)
	}
	state.Available = true
	return refuse(transport.MailEngineCodeMissing, "restic is not installed")
}

func (e resticEngine) install(ctx context.Context) error {
	state := e.state(ctx)
	if state.Code != transport.MailEngineCodeMissing {
		if state.Code == "" {
			return nil
		}
		return mailNightFail(state.Code, state.Detail)
	}
	offer, official, err := resticAptOffer(ctx, true)
	switch {
	case err != nil:
		return mailNightFail(transport.MailEngineCodeInstall, "the package manager could not be asked: "+boundedNativeDetail(err.Error()))
	case offer == "":
		return mailNightFail(transport.MailEngineCodeNoPackage, "the system's package sources do not offer restic; on Ubuntu it is in the part \"universe\"")
	case !resticVersionFits(offer):
		return mailNightFail(transport.MailEngineCodeUnsupported, fmt.Sprintf("this system's package is restic %s; %d.%d or later is needed", offer, resticMajor, resticMinor))
	case !official:
		return mailNightFail(transport.MailEngineCodeNoPackage, "the restic that would be installed does not come from Debian or Ubuntu itself, so it was not installed")
	}
	if err := resticAptInstall(ctx, offer); err != nil {
		// The whole output begins with lists; the reason stands at its end.
		detail := boundedNativeDetail(err.Error())
		if failed := (*packageManagerCommandError)(nil); errors.As(err, &failed) && failed.reason != "" {
			detail = failed.reason
		}
		return mailNightFail(transport.MailEngineCodeInstall, "the package could not be installed: "+detail)
	}
	if after := e.state(ctx); after.Code != "" {
		return mailNightFail(transport.MailEngineCodeInstall, "the package was installed, but the program is not where it should be: "+after.Detail)
	}
	return nil
}

// ----- the box -----

type resticStep struct {
	args   []string
	copy   string // a finished copy, seen read-only as /copy
	into   string // a folder to restore into, seen as /into
	output func(io.Reader) error
}

var resticRunner = "/usr/bin/systemd-run"

// resticMemory is what a run may use: half of the server's, between 256 MB and
// 1 GB (a seam for tests).
var resticMemory = func() int64 {
	const smallest, largest = 256 << 20, 1 << 30
	var info syscall.Sysinfo_t
	if err := syscall.Sysinfo(&info); err != nil {
		return smallest
	}
	return max(smallest, min(largest, int64(info.Totalram)*int64(info.Unit)/2))
}

// resticBox makes the empty root folder of one run.
func resticBox(id string) (string, error) {
	if err := os.MkdirAll(resticBoxes, 0o700); err != nil {
		return "", err
	}
	info, err := os.Lstat(resticBoxes)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return "", errors.Join(err, fmt.Errorf("%s is not the Agent's own folder", resticBoxes))
	}
	box := filepath.Join(resticBoxes, id)
	if err := os.RemoveAll(box); err != nil {
		return "", err
	}
	for _, dir := range []string{"usr/bin", "usr/lib", "usr/lib64", "etc", "proc", "sys", "dev", "run", "tmp", "var/tmp", "copy", "into", "cache"} {
		if err := os.MkdirAll(filepath.Join(box, dir), 0o755); err != nil {
			return "", err
		}
	}
	for name, to := range map[string]string{"lib": "usr/lib", "lib64": "usr/lib64", "bin": "usr/bin"} {
		if err := os.Symlink(to, filepath.Join(box, name)); err != nil {
			return "", err
		}
	}
	for _, name := range []string{"usr/bin/restic", "place"} {
		if err := os.WriteFile(filepath.Join(box, name), nil, 0o600); err != nil {
			return "", err
		}
	}
	return box, nil
}

func (resticEngine) runBoxed(ctx context.Context, run mailEngineRun, step resticStep) error {
	if info, err := os.Lstat(run.socket); err != nil || info.Mode().Type() != os.ModeSocket {
		return mailNightFail(transport.MailEngineCodeInterrupted, "the panel no longer answers for the remote place")
	}
	box, err := resticBox(run.id)
	if err != nil {
		return mailNightFail(transport.MailEngineCodeBox, boundedNativeDetail(err.Error()))
	}
	defer os.RemoveAll(box) // nothing is mounted in it: the binds live in the unit's own view
	work := filepath.Join(run.cache, "work")
	if err := errors.Join(os.MkdirAll(filepath.Join(run.cache, "restic"), 0o700), os.MkdirAll(work, 0o700)); err != nil {
		return err
	}
	unit := resticUnit + run.id + ".service"
	memory := resticMemory()
	until := time.Hour
	if at, ok := ctx.Deadline(); ok {
		until = time.Until(at) + time.Minute
	}
	capabilities := "CAP_DAC_READ_SEARCH"
	if step.into != "" {
		capabilities += " CAP_CHOWN CAP_FOWNER"
	}
	args := []string{"--wait", "--pipe", "--collect", "--unit=" + unit, "--service-type=exec", "--description=CelikPanel: remote copy of a mailbox"}
	for _, property := range []string{
		"RootDirectory=" + box, "MountAPIVFS=yes", "BindReadOnlyPaths=" + resticPath + ":" + resticInBox, "BindReadOnlyPaths=/usr/lib", "BindReadOnlyPaths=-/usr/lib64",
		"BindPaths=" + run.socket + ":/place", "BindPaths=" + run.cache + ":/cache",
		"PrivateNetwork=yes", "RestrictAddressFamilies=AF_UNIX", "IPAddressDeny=any",
		"NoNewPrivileges=yes", "CapabilityBoundingSet=" + capabilities, "PrivateTmp=yes", "PrivateDevices=yes", "PrivateIPC=yes",
		"ProtectProc=invisible", "ProcSubset=pid", "ProtectKernelTunables=yes", "ProtectKernelModules=yes", "ProtectKernelLogs=yes",
		"ProtectControlGroups=yes", "ProtectClock=yes", "ProtectHostname=yes", "RestrictNamespaces=yes", "RestrictRealtime=yes",
		"RestrictSUIDSGID=yes", "LockPersonality=yes", "SystemCallArchitectures=native", "SystemCallFilter=@system-service", "UMask=0077",
		"LimitCORE=0", "MemoryAccounting=yes", fmt.Sprintf("MemoryMax=%d", memory), "MemorySwapMax=0", "TasksMax=128", "OOMPolicy=stop",
		"Nice=19", "CPUSchedulingPolicy=batch", "CPUWeight=20", "CPUQuota=100%", "IOSchedulingClass=idle", "IOWeight=20",
		"KillSignal=SIGINT", "TimeoutStopSec=20", fmt.Sprintf("RuntimeMaxSec=%d", int(until.Seconds())),
	} {
		args = append(args, "--property="+property)
	}
	if step.copy != "" {
		args = append(args, "--property=BindReadOnlyPaths="+step.copy+":/copy", "--property=WorkingDirectory=/copy")
	}
	if step.into != "" {
		args = append(args, "--property=BindPaths="+step.into+":/into")
	}
	for _, variable := range []string{"HOME=/cache", "TMPDIR=/cache/work", "TZ=UTC", "LC_ALL=C.UTF-8", "GOMAXPROCS=2", fmt.Sprintf("GOMEMLIMIT=%d", memory/10*9)} {
		args = append(args, "--setenv="+variable)
	}
	args = append(args, "--", resticInBox, "--json", "--repo", "rest:http+unix:///place:"+enginebridge.Path, "--cache-dir", "/cache/restic", "--cleanup-cache",
		// The panel takes a pack whole and only then sends it on, so on a slow
		// line restic waits without seeing it move: with its own five minutes
		// and five packs at once a line of 1 Mbit/s never finished one
		// (measured, 23 Dec 2026). Two at once also end sooner, and what has
		// ended is not sent again after a break.
		"--stuck-request-timeout", "1h", "--option", "rest.connections=2")
	args = append(args, step.args...)

	inner, cancel := context.WithCancel(ctx)
	defer cancel()
	command := exec.CommandContext(inner, resticRunner, args...)
	command.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C.UTF-8"}
	command.Stdin = strings.NewReader(run.passphrase + "\n")
	// Stopping systemd-run does not stop the unit; the unit's own end ends it.
	command.Cancel = func() error { return resticStop(unit) }
	command.WaitDelay = 40 * time.Second
	stderr := &tailBuffer{limit: resticStderr}
	command.Stderr = stderr
	pipe, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return mailNightFail(transport.MailEngineCodeBox, boundedNativeDetail(err.Error()))
	}
	var said bytes.Buffer // the engine's own last words, when it says them as output
	readErr := step.output(io.TeeReader(pipe, &lastWords{into: &said}))
	if readErr != nil {
		cancel()
	}
	_, _ = io.Copy(io.Discard, pipe)
	err = command.Wait()
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case readErr != nil:
		return readErr
	case err == nil:
		return nil
	}
	return resticFailure(err, stderr.String(), said.String())
}

func resticStop(unit string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/systemctl", "stop", unit).Run()
}

// endOldRuns ends the runs of an Agent that is gone; their stores stay usable.
func (resticEngine) endOldRuns() {
	_ = resticStop(resticUnit + "*.service")
	_ = os.RemoveAll(resticBoxes)
}

// lastWords keeps the end of the output, for an error said there.
type lastWords struct{ into *bytes.Buffer }

func (l *lastWords) Write(p []byte) (int, error) {
	l.into.Write(p)
	if l.into.Len() > 2*resticStderr {
		l.into.Next(l.into.Len() - resticStderr)
	}
	return len(p), nil
}

// resticFailure turns how a run ended into a reason. The detail is for the
// administrator; the engine never knows a credential, and says no passphrase.
func resticFailure(err error, stderr, stdout string) error {
	code := -1
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	}
	detail := resticWords(stderr)
	if detail == "" {
		detail = resticWords(stdout)
	}
	reason := transport.MailEngineCodeFailed
	switch {
	case strings.Contains(stderr, "result: oom-kill"):
		reason, detail = transport.MailEngineCodeMemory, fmt.Sprintf("restic needed more than the %d MB it may use on this server", resticMemory()>>20)
	case strings.Contains(stderr, "result: timeout"):
		reason = transport.MailEngineCodeTimeLimit
	case strings.Contains(stderr, "result: signal"), code == 130:
		reason, detail = transport.MailEngineCodeInterrupted, "it was ended from outside"
	case code == 3:
		reason = transport.MailEngineCodeCopyChanged
	case code == 10:
		reason = transport.MailEngineCodeStoreMissing
	case code == 11:
		reason = transport.MailEngineCodeLocked
	case code == 12:
		reason = transport.MailEngineCodePassphrase
	case code >= 200 && code < 250:
		reason = transport.MailEngineCodeBox
	}
	return mailNightFail(reason, boundedNativeDetail(fmt.Sprintf("restic ended with %d: %s", code, detail)))
}

// resticWords is what a person can read of the engine's messages: the text of
// its last errors, without systemd-run's own lines.
func resticWords(output string) string {
	var words []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		var said struct {
			Type    string `json:"message_type"`
			Message string `json:"message"`
			Error   struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if strings.HasPrefix(line, "{") {
			if json.Unmarshal([]byte(line), &said) != nil || said.Type != "exit_error" && said.Type != "error" {
				continue
			}
			line = cmp.Or(said.Message, said.Error.Message)
		}
		if line == "" || slices.ContainsFunc([]string{"Running as unit", "Finished with result", "Main processes terminated", "Service runtime", "CPU time consumed",
			"Memory peak", "Memory swap peak", "IP traffic", "IO bytes"}, func(start string) bool { return strings.HasPrefix(line, start) }) {
			continue
		}
		words = append(words, line)
	}
	return strings.Join(words[max(0, len(words)-4):], "; ")
}

func skipOutput(r io.Reader) error { _, err := io.Copy(io.Discard, r); return err }

// eachLine reads the engine's JSON, one value on each line.
func eachLine(visit func(line []byte) error) func(io.Reader) error {
	return func(r io.Reader) error {
		lines := bufio.NewScanner(r)
		lines.Buffer(make([]byte, 64<<10), resticLine)
		for lines.Scan() {
			if line := bytes.TrimSpace(lines.Bytes()); len(line) > 0 {
				if err := visit(line); err != nil {
					return err
				}
			}
		}
		return lines.Err()
	}
}

// ----- the work -----

func (e resticEngine) createStore(ctx context.Context, run mailEngineRun) error {
	return e.runBoxed(ctx, run, resticStep{args: []string{"init"}, output: skipOutput})
}

func resticKind(tags []string) string {
	for _, kind := range []string{transport.MailNightKindNight, transport.MailNightKindPressed} {
		if slices.Contains(tags, kind) {
			return kind
		}
	}
	return ""
}

func (e resticEngine) sendCopy(ctx context.Context, run mailEngineRun, dir string, at time.Time, kind string) (transport.MailEngineCopy, error) {
	copied := transport.MailEngineCopy{At: at.UTC().Format(time.RFC3339), Kind: kind}
	// A copy's messages are second names of the same files night after night:
	// only the time their names changed differs, so it is not looked at.
	err := e.runBoxed(ctx, run, resticStep{copy: dir, args: []string{"backup", "--host", run.server, "--tag", kind, "--time", at.UTC().Format(time.DateTime),
		"--ignore-ctime", "--compression", "max", "--retry-lock", "2m", "."}, output: eachLine(func(line []byte) error {
		var said struct {
			Type       string `json:"message_type"`
			TotalBytes int64  `json:"total_bytes"`
			BytesDone  int64  `json:"bytes_done"`
			Files      int    `json:"total_files_processed"`
			Processed  int64  `json:"total_bytes_processed"`
			Snapshot   string `json:"snapshot_id"`
		}
		if err := json.Unmarshal(line, &said); err != nil {
			return nil //nolint:nilerr // not a value of its own: a warning
		}
		switch said.Type {
		case "status":
			run.progress(said.BytesDone, said.TotalBytes)
		case "summary":
			copied.ID, copied.Files, copied.Bytes = said.Snapshot, said.Files, said.Processed
		}
		return nil
	})})
	if err != nil {
		return copied, err
	}
	copies, err := e.storeCopies(ctx, run)
	if err != nil {
		return copied, err
	}
	if copied.ID == "" || !slices.ContainsFunc(copies, func(one transport.MailEngineCopy) bool { return one.ID == copied.ID }) {
		return copied, mailNightFail(transport.MailEngineCodeFailed, "restic ended without an error, but the copy is not in the store")
	}
	return copied, nil
}

func (e resticEngine) storeCopies(ctx context.Context, run mailEngineRun) ([]transport.MailEngineCopy, error) {
	copies := []transport.MailEngineCopy{}
	err := e.runBoxed(ctx, run, resticStep{args: []string{"snapshots", "--host", run.server, "--retry-lock", "2m"}, output: eachLine(func(line []byte) error {
		var list []struct {
			ID      string    `json:"id"`
			Time    time.Time `json:"time"`
			Tags    []string  `json:"tags"`
			Host    string    `json:"hostname"`
			Summary struct {
				Files int   `json:"total_files_processed"`
				Bytes int64 `json:"total_bytes_processed"`
			} `json:"summary"`
		}
		if line[0] != '[' {
			return nil
		}
		if err := json.Unmarshal(line, &list); err != nil {
			return fmt.Errorf("the list of copies could not be read: %w", err)
		}
		for _, one := range list {
			if one.Host == run.server && mailEngineCopyID.MatchString(one.ID) {
				copies = append(copies, transport.MailEngineCopy{ID: one.ID, At: one.Time.UTC().Format(time.RFC3339), Kind: resticKind(one.Tags),
					Files: one.Summary.Files, Bytes: one.Summary.Bytes})
			}
		}
		return nil
	})})
	slices.SortStableFunc(copies, func(a, b transport.MailEngineCopy) int { return strings.Compare(b.At, a.At) })
	return copies, err
}

func (e resticEngine) keepCopies(ctx context.Context, run mailEngineRun, newest string, known []string, daily, weekly int) (int, error) {
	copies, err := e.storeCopies(ctx, run)
	if err != nil {
		return 0, err
	}
	for _, one := range copies {
		if one.ID != newest && !slices.Contains(known, one.ID) {
			return 0, mailNightFail(transport.MailEngineCodeForeign, "the store holds a copy from "+one.At+" that this server did not send, so nothing was taken away")
		}
	}
	if len(copies) == 0 || copies[0].ID != newest {
		return 0, mailNightFail(transport.MailEngineCodeNotNewest, "the store's newest copy is not the one sent just now, so nothing was taken away")
	}
	// Which would go is asked first; that needs no check of the store.
	var remove []string
	err = e.runBoxed(ctx, run, resticStep{args: []string{"forget", "--dry-run", "--host", run.server, "--group-by", "", "--keep-last", "1",
		"--keep-daily", strconv.Itoa(daily), "--keep-weekly", strconv.Itoa(weekly)}, output: eachLine(func(line []byte) error {
		var groups []struct {
			Remove []struct {
				ID string `json:"id"`
			} `json:"remove"`
		}
		if line[0] != '[' || json.Unmarshal(line, &groups) != nil {
			return nil
		}
		for _, group := range groups {
			for _, one := range group.Remove {
				remove = append(remove, one.ID)
			}
		}
		return nil
	})})
	if err != nil || len(remove) == 0 {
		return 0, err
	}
	for _, id := range remove {
		if id == newest || !slices.ContainsFunc(copies, func(one transport.MailEngineCopy) bool { return one.ID == id }) {
			return 0, mailNightFail(transport.MailEngineCodeFailed, "restic would take away a copy it must not; nothing was taken away")
		}
	}
	if len(remove) >= len(copies) {
		return 0, mailNightFail(transport.MailEngineCodeFailed, "restic would leave no copy; nothing was taken away")
	}
	// Nothing goes while the store is not sound.
	if err := e.sound(ctx, run, "--with-cache"); err != nil {
		return 0, err
	}
	return len(remove), e.runBoxed(ctx, run, resticStep{args: append([]string{"forget", "--prune"}, remove...), output: skipOutput})
}

// sound checks the store; damage is only what the engine itself counts as
// errors, never a check that could not be made.
func (e resticEngine) sound(ctx context.Context, run mailEngineRun, how ...string) error {
	errorsFound, counted := 0, false
	err := e.runBoxed(ctx, run, resticStep{args: append([]string{"check", "--retry-lock", "2m"}, how...), output: eachLine(func(line []byte) error {
		var said struct {
			Type   string `json:"message_type"`
			Errors int    `json:"num_errors"`
		}
		if json.Unmarshal(line, &said) == nil && said.Type == "summary" {
			errorsFound, counted = said.Errors, true
		}
		return nil
	})})
	// One that was ended before its end counts what it could not read as
	// errors, too; that says nothing about the store.
	if counted && errorsFound > 0 && (err == nil || mailEngineFailureOf(err).code == transport.MailEngineCodeFailed) {
		detail := "restic found errors in the store"
		if err != nil {
			detail = mailEngineFailureOf(err).detail
		}
		return mailNightFail(transport.MailEngineCodeDamaged, detail)
	}
	return err
}

func (e resticEngine) checkStore(ctx context.Context, run mailEngineRun, part, parts int) error {
	if part == 0 {
		// Without a cache, so that nothing the place lost is made up for here,
		// and nothing is written to this server's disk.
		return e.sound(ctx, run, "--no-cache")
	}
	return e.sound(ctx, run, fmt.Sprintf("--read-data-subset=%d/%d", part, parts), "--with-cache")
}

func (e resticEngine) readCopyFile(ctx context.Context, run mailEngineRun, copied, path string, most int) ([]byte, error) {
	var raw []byte
	err := e.runBoxed(ctx, run, resticStep{args: []string{"dump", copied, path}, output: func(r io.Reader) (err error) {
		if raw, err = io.ReadAll(io.LimitReader(r, int64(most)+1)); err == nil && len(raw) > most {
			err = mailNightFail(transport.MailEngineCodeFailed, path+" in the copy is larger than it can be")
		}
		return err
	}})
	return raw, err
}

func (e resticEngine) listCopyFiles(ctx context.Context, run mailEngineRun, copied string, visit func(mailEngineEntry) error) error {
	return e.runBoxed(ctx, run, resticStep{args: []string{"ls", copied}, output: eachLine(func(line []byte) error {
		var node struct {
			Type string `json:"type"`
			Path string `json:"path"`
			Size int64  `json:"size"`
		}
		if err := json.Unmarshal(line, &node); err != nil {
			return fmt.Errorf("the list of a copy could not be read: %w", err)
		}
		if node.Type != "file" {
			return nil
		}
		return visit(mailEngineEntry{path: node.Path, size: node.Size})
	})})
}

var resticPlainName = regexp.MustCompile(`[^A-Za-z0-9._,=:+&/-]`)

func (e resticEngine) fetchCopyFiles(ctx context.Context, run mailEngineRun, copied string, paths []string, dir string) error {
	// A name is a pattern here, and "$" and "#" have a meaning too: what is
	// not plain becomes "any one character". It may bring a file too many.
	var names strings.Builder
	for _, one := range paths {
		names.WriteString(resticPlainName.ReplaceAllString(strings.ToValidUTF8(one, "?"), "?") + "\n")
	}
	wanted := filepath.Join(run.cache, "wanted")
	if err := os.WriteFile(wanted, []byte(names.String()), 0o600); err != nil {
		return err
	}
	defer os.Remove(wanted)
	return e.runBoxed(ctx, run, resticStep{into: dir, args: []string{"restore", copied, "--target", "/into", "--include-file", "/cache/wanted", "--retry-lock", "2m"},
		output: eachLine(func(line []byte) error {
			var said struct {
				Type  string `json:"message_type"`
				Total int64  `json:"total_bytes"`
				Done  int64  `json:"bytes_restored"`
			}
			if json.Unmarshal(line, &said) == nil && said.Type == "status" {
				run.progress(said.Done, said.Total)
			}
			return nil
		})})
}
