package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Supervised app processes (Node projects) — roadmap 3A. Every app is a
// systemd unit (celikapp-<siteID>.service): start/stop/restart, restart on
// crash, coming back after reboot and journald logs all come from the init
// system instead of a process manager dependency (deliberately no PM2).
//
// In production the agent is root and manages system units. On a non-root
// development agent, CELIKPANEL_SYSTEMD_USER=1 switches to `systemctl --user`
// and ~/.config/systemd/user — the same code path, honestly supervised.
//
// Gözetimli uygulama süreçleri (Node projeleri) — yol haritası 3A. Her
// uygulama bir systemd unit'idir (celikapp-<siteID>.service): başlat/durdur/
// yeniden başlat, çökünce yeniden başlama, reboot sonrası ayağa kalkma ve
// journald logları bir süreç yöneticisi bağımlılığı yerine init sisteminden
// gelir (bilinçli olarak PM2 yok).

var systemdUserMode = os.Getenv("CELIKPANEL_SYSTEMD_USER") == "1"

// perIDMutex holds one mutex per id, made on first use (S4 R2a second fix
// round, review B10): a program's or a site's lock is its own, never shared
// with another id that happens to fall in the same stripe, so a long step of
// one program (the move's restart and start wait) holds only that program's
// changes, never another site's. A mutex is a few bytes; ids are bounded by
// the panel's own rows.
type perIDMutex struct{ locks sync.Map }

func (p *perIDMutex) of(id int) *sync.Mutex {
	if m, ok := p.locks.Load(id); ok {
		return m.(*sync.Mutex)
	}
	m, _ := p.locks.LoadOrStore(id, &sync.Mutex{})
	return m.(*sync.Mutex)
}

var appUnitMutationLocks perIDMutex

// net/rpc cannot cancel a method that was already dispatched. If the panel
// times out and starts compensation, the original method may therefore still
// be running. Serializing mutations for the same site makes the compensation
// deterministically run after that original method, rather than racing it.
func lockAppUnitMutation(siteID int) func() {
	lock := appUnitMutationLocks.of(siteID)
	lock.Lock()
	return lock.Unlock
}

func systemctlArgs(args ...string) []string {
	if systemdUserMode {
		return append([]string{"--user"}, args...)
	}
	return args
}

// appUnitDirOverride replaces the unit directory in tests.
var appUnitDirOverride string

// appUnitSystemctl runs systemctl (a test seam).
var appUnitSystemctl = func(args ...string) ([]byte, error) {
	return exec.Command("systemctl", args...).CombinedOutput()
}

func unitDir() (string, error) {
	if appUnitDirOverride != "" {
		return appUnitDirOverride, nil
	}
	if systemdUserMode {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, ".config", "systemd", "user"), nil
	}
	return "/etc/systemd/system", nil
}

// appUnitAccountExists reports whether a system account exists. Swapped by
// tests.
var appUnitAccountExists = func(name string) bool {
	_, err := user.Lookup(name)
	return err == nil
}

// appUnitAccount is the account an application unit runs as on this host
// (12 Oct 2026). The Panel asks for `www-data`, which is the web server's
// account on Debian and Ubuntu only: on Arch it is `http`, on the RHEL family
// `nginx`, and a unit with `User=www-data` cannot start there. When the
// account that was asked for is that one and does not exist, the web server's
// account that does exist is used, in the order the rest of the product reads
// it (hosting_layout.go). Anything else is written as asked.
//
// appUnitAccount, bir uygulama unit'inin bu sunucuda çalıştığı hesaptır. Panel
// `www-data` ister; bu yalnız Debian ve Ubuntu'da web sunucusunun hesabıdır.
// İstenen hesap o ise ve yoksa, var olan web sunucusu hesabı kullanılır.
func appUnitAccount(requested string) string {
	if requested != "www-data" || appUnitAccountExists(requested) {
		return requested
	}
	for _, name := range []string{"nginx", "http"} {
		if appUnitAccountExists(name) {
			return name
		}
	}
	return requested
}

var appUnitNameRe = regexp.MustCompile(`^celikapp-[0-9]+$`)

// appUnitName builds and validates the unit name for a site.
// appUnitName, bir site için unit adını üretir ve doğrular.
func appUnitName(siteID int) string { return fmt.Sprintf("celikapp-%d", siteID) }

type AppApplyRequest = transport.AppApplyRequest
type AppApplyResponse = transport.AppApplyResponse

// appUnitFile is the unit of a request as a D-031 site file (second step,
// 2026-10-11): sealed with the render header ("# " comment), classified
// before every write, written through a temporary file and one rename that
// keeps the file's mode and owner, never through a symlink. The owner's own
// settings go in the unit's drop-in directory (<unit>.service.d/*.conf),
// which CelikPanel never writes or removes.
//
// appUnitFile, isteğin birimini D-031 site dosyası olarak verir; sahibin kendi
// ayarları birimin drop-in dizinine gider ve CelikPanel oraya hiç dokunmaz.
func appUnitFile(req *AppApplyRequest, dir string) services.ManagedSiteFile {
	name := appUnitName(req.SiteID)
	// alpha.82 and alpha.81 wrote the Node directory before the Agent's own
	// PATH; their texts are compared as they were written.
	legacyPathEnv := os.Getenv("PATH")
	// This release writes the PATH the start command runs with explicitly:
	// the Panel-installed Node directory (runtime_rpc.go's nodeBinPath), then
	// the system directories. It does not depend on the Agent's environment
	// or on a login shell's profile (set12 observation: a bare `node` exited
	// 127 under `/bin/sh -lc` on Debian 13).
	pathEnv := appUnitSystemPath
	if req.NodeVersion != "" {
		nodeDir := filepath.Dir(nodeBinPath(req.NodeVersion))
		pathEnv = nodeDir + ":" + pathEnv
		legacyPathEnv = nodeDir + ":" + legacyPathEnv
	}
	params := services.AppUnitParams{
		Description:   req.Description,
		WorkDir:       req.WorkDir,
		Port:          req.Port,
		PathEnv:       pathEnv,
		LegacyPathEnv: legacyPathEnv,
		Command:       req.Command,
		InstallTarget: installTarget(),
		DropInDir:     filepath.Join(dir, name+".service.d"),
	}
	unitPath := filepath.Join(dir, name+".service")
	if !systemdUserMode && req.RunAsUser != "" {
		params.User = appUnitAccount(req.RunAsUser)
		params.RequestedUser = req.RunAsUser
	}
	return services.ManagedSiteFile{
		Kind:                 transport.SiteFileKindAppUnit,
		Path:                 unitPath,
		HeaderPrefix:         services.ManagedHeaderPrefixHash,
		Body:                 services.AppUnitBody(params),
		Trigger:              req.Trigger,
		RecordedSHA256:       req.RecordedSHA256,
		ExpectedFileSHA256:   req.ExpectedFileSHA256,
		ExpectedRenderSHA256: req.ExpectedRenderSHA256,
		Legacy:               services.LegacyAppUnitRenders(params),
		IncludeDir:           params.DropInDir,
		// After a put-back (set12 cell RP1): daemon-reload runs (harmless),
		// the running application is restarted (try-restart) only when
		// systemd-analyze verify accepts the put-back unit; without
		// systemd-analyze it is not restarted and the answer says so.
		ServiceActive: func() string { return appUnitActive(name) },
		RestoreCheck:  func() error { return appUnitVerify(unitPath) },
		RestoreReload: func() error {
			args := systemctlArgs("try-restart", name)
			if out, err := appUnitSystemctl(args...); err != nil {
				return fmt.Errorf("systemctl %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
			}
			return nil
		},
	}
}

// appUnitSystemPath is the system part of an application unit's PATH.
const appUnitSystemPath = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

// appUnitActive is `systemctl is-active` of an application unit (a test seam).
var appUnitActive = func(name string) string {
	return services.SystemdUnitActive(systemctlArgs(name)...)
}

// appUnitVerify runs `systemd-analyze verify` on a unit file (a test seam);
// services.ErrServiceCheckUnavailable when systemd-analyze is absent, cannot
// be launched or does not finish in time: only a non-zero exit that printed
// something is the unit being refused.
var appUnitVerify = func(path string) error {
	binary, err := exec.LookPath("systemd-analyze")
	if err != nil {
		return services.ErrServiceCheckUnavailable
	}
	args := []string{"verify", path}
	if systemdUserMode {
		args = []string{"--user", "verify", path}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary, args...).CombinedOutput()
	return appUnitVerifyOutcome(ctx.Err(), err, out)
}

// appUnitVerifyOutcome sorts what running `systemd-analyze verify` came to:
// nil (the unit passed), a refusal that carries the check's own words, or
// services.ErrServiceCheckUnavailable (the check could not be run - a timeout,
// a launch failure, a signal, or a failure that said nothing - which is not
// the unit being refused, so the application is neither restarted nor blamed).
// appUnitVerifyOutcome, denetimin ne ile bittiğini ayırır: birim geçti,
// denetimin kendi sözleriyle ret, ya da denetim çalıştırılamadı (zaman aşımı,
// başlatılamama, sinyal, sessiz hata) - bu birimin reddedilmesi sayılmaz.
func appUnitVerifyOutcome(contextErr, runErr error, output []byte) error {
	if runErr == nil {
		return nil
	}
	if contextErr != nil {
		return services.ErrServiceCheckUnavailable
	}
	var exit *exec.ExitError
	said := strings.TrimSpace(string(output))
	if !errors.As(runErr, &exit) || exit.ExitCode() < 0 || said == "" {
		return services.ErrServiceCheckUnavailable
	}
	return fmt.Errorf("systemd-analyze verify: %s: %w", said, runErr)
}

func validAppApplyRequest(req *AppApplyRequest) string {
	if req == nil || req.SiteID <= 0 || strings.TrimSpace(req.Command) == "" || req.Port <= 0 {
		return "site id, command and port are required"
	}
	if strings.ContainsAny(req.Command, "\n") || strings.ContainsAny(req.WorkDir, "\n") {
		return "invalid characters in command or workdir"
	}
	return ""
}

// appUnitHeldMessage is the error an older Panel reads for a unit the rule
// did not write (a newer Panel reads File).
func appUnitHeldMessage(result transport.SiteFileResult) string {
	switch result.Outcome {
	case transport.SiteFileOutcomeKept:
		return "the application unit file " + result.Path + " is not CelikPanel's unchanged text (" +
			result.State + "); it was kept and not changed"
	case transport.SiteFileOutcomeMissing:
		return "the application unit file " + result.Path + " is missing; it was not recreated"
	}
	return "the application unit file " + result.Path + " was not replaced (" + result.State + " " + result.Reason + ")"
}

// ApplyAppUnit writes the unit file under the D-031 rule, reloads systemd
// only when it wrote, and enables + (re)starts the app. "take" (the site
// configuration page's choice) reloads systemd and restarts the app only if
// it is running.
// ApplyAppUnit, birim dosyasını D-031 kuralıyla yazar; yalnız yazdıysa
// systemd'yi yeniden yükler ve uygulamayı etkinleştirip (yeniden) başlatır.
func (a *Agent) ApplyAppUnit(req *AppApplyRequest, resp *AppApplyResponse) error {
	if req == nil {
		resp.Error = "application unit request is required"
		return nil
	}
	// Bound to the Panel's build, as the pool's RPCs are (2026-10-11).
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "changing an application unit"); err != nil {
		resp.Error = err.Error()
		return nil
	}
	if message := validAppApplyRequest(req); message != "" {
		resp.Error = message
		return nil
	}
	proved, err := proveSiteStepDir("", req.DomainID, req.WorkDir)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	defer proved()
	unlock := lockAppUnitMutation(req.SiteID)
	defer unlock()

	name := appUnitName(req.SiteID)
	dir, err := unitDir()
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		resp.Error = err.Error()
		return nil
	}
	if req.NodeVersion != "" {
		if _, err := os.Stat(nodeBinPath(req.NodeVersion)); err != nil {
			// Honest: refuse to write a unit that cannot start.
			// Dürüstlük: başlayamayacak bir unit yazmayı reddet.
			resp.Error = fmt.Sprintf("node %s is not installed on this server", req.NodeVersion)
			return nil
		}
	}

	// alpha.127: which protection the unit gets (node_site_sandbox.go). A
	// refusal writes nothing.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	file := appUnitFile(req, dir)
	plan, err := planNodeSite(ctx, req, file.Path)
	if err != nil {
		resp.Error = "the application unit was not changed: " + err.Error()
		resp.Sandbox = &transport.NodeSandboxResult{Reason: nodeSiteRefusalCode(err), Detail: err.Error()}
		return nil
	}
	// R4a: the program's own port is in the reach table before it starts,
	// sandboxed or not (site_reach.go); if it cannot be, nothing is changed.
	// A unit written to stay stopped (KeepStopped, NoStart: the security
	// emergency's put-back among them) is written anyway; the failure is
	// kept for the administrator's line (fix round, review L-S5).
	if req.KeepStopped || req.NoStart {
		reachEnsureRunAsStopped(req.RunAsUser, req.Port)
	} else if err := reachEnsureRunAs(req.RunAsUser, req.Port); err != nil {
		// The words may reach a customer (review L-M9): the fixed sentence,
		// or the held port's words; the reason code is in Sandbox.
		resp.Error = err.Error()
		resp.Sandbox = reachRefusalResult(err)
		return nil
	}
	wasServing := false
	if plan.sandboxed {
		if err := nodeSitePrepare(plan); err != nil {
			resp.Error = "the application unit was not changed: " + err.Error()
			resp.Sandbox = &transport.NodeSandboxResult{Reason: nodeSiteRefusalCode(err), Detail: err.Error()}
			return nil
		}
		file.Body = plan.body
		if plan.params.InSlice {
			// S4 R2a: the site's slice is in place before the unit names it.
			ensureSiteSlice(siteSliceFor(req.Slice, req.SiteID))
		}
		if plan.move {
			wasServing = nodeSiteServing(name+".service", req.Port)
		}
	}

	result, err := services.ApplyManagedSiteFile(file, nil, func() error {
		if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
			return fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	})
	resp.File = &result
	if plan.sandboxed {
		resp.Sandbox = &transport.NodeSandboxResult{Generation: sitesandbox.Generation, Level: string(sitesandbox.Assess(plan.caps).Level)}
	} else {
		resp.Sandbox = &transport.NodeSandboxResult{Reason: plan.reason}
	}
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	if result.Outcome == transport.SiteFileOutcomeFailed {
		resp.Error = "application unit not activated, the previous file was put back: " + result.Detail
		switch result.Service {
		case transport.SiteFileServiceNotReloaded:
			resp.Error += "; the application was not restarted (" + result.ServiceReason + ")"
			if result.ServiceCheck != "" {
				resp.Error += ": " + result.ServiceCheck
			}
		case transport.SiteFileServiceNotRunning:
			resp.Error += "; the application was not running before and was not started"
		}
		return nil
	}
	if !services.SiteFileApplied(result.Outcome) {
		resp.Error = appUnitHeldMessage(result)
		if plan.sandboxed {
			// The owner's file is kept: it stays in whatever protection it has.
			resp.Sandbox = &transport.NodeSandboxResult{Reason: "unit_edited", Detail: resp.Error}
		}
		return nil
	}
	if result.AdoptedFrom != "" || result.BackupPath != "" {
		log.Printf("ApplyAppUnit site %d: %s (adopted %q, owner's copy %q)",
			req.SiteID, result.Outcome, result.AdoptedFrom, result.BackupPath)
	}

	steps := [][]string{
		systemctlArgs("enable", name),
		systemctlArgs("restart", name),
	}
	if plan.sandboxed {
		// A sandboxed unit has a start limit (five starts in five
		// minutes): a new start is a real new attempt.
		steps = append([][]string{systemctlArgs("reset-failed", name)}, steps...)
	}
	if result.Outcome == transport.SiteFileOutcomeTaken {
		// The owner's choice changes the file, not whether the app runs.
		steps = [][]string{systemctlArgs("try-restart", name)}
	}
	if req.KeepStopped {
		// D-043: the unit is written for a withdrawn version and must not
		// run there; it stays stopped and off at boot.
		steps = [][]string{systemctlArgs("stop", name), systemctlArgs("disable", name)}
	}
	if req.NoStart {
		// alpha.127: a stopped application moved by the administrator
		// keeps its state; only the file changed.
		steps = nil
	}
	for _, args := range steps {
		if out, err := appUnitSystemctl(args...); err != nil {
			if args[len(args)-2] == "reset-failed" {
				continue
			}
			resp.Error = fmt.Sprintf("systemctl %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
			return nil
		}
	}
	resp.Unit = name
	if !plan.sandboxed || req.KeepStopped || req.NoStart {
		return nil
	}
	// Proof before publish (docs/SITE-SANDBOX.md section 5).
	verdict := proveNodeSite(ctx, plan)
	resp.Sandbox = &verdict.result
	switch {
	case plan.move && (verdict.failed || (wasServing && !verdict.answering)):
		// The move is refuted: the earlier unit is written and started
		// again, and the site keeps answering as before.
		back, err := nodeSitePutBack(req, dir, true)
		resp.File = &back
		resp.Sandbox.PutBack = true
		resp.Sandbox.Generation = 0
		if err != nil {
			resp.Error = "the site sandbox could not be proved (" + verdict.result.Reason + ": " + verdict.result.Detail +
				"), and putting the earlier unit back did not complete: " + err.Error()
			return nil
		}
		resp.Error = "the site sandbox could not be proved (" + verdict.result.Reason + ": " + verdict.result.Detail +
			"); the earlier unit was put back and the application started on it again"
	case verdict.failed:
		// A unit in the sandbox whose proof fails is not published.
		_, _ = appUnitSystemctl(systemctlArgs("stop", name)...)
		resp.Sandbox.Stopped = true
		resp.Error = "the application started, but its sandbox could not be proved (" + verdict.result.Reason + ": " +
			verdict.result.Detail + "), so it was stopped and not published"
	}
	return nil
}

// InspectAppUnit classifies a site's unit file and returns the difference
// from CelikPanel's text for the same inputs. It writes nothing (D-031).
// InspectAppUnit, sitenin birim dosyasını sınıflandırır; yazmaz.
func (a *Agent) InspectAppUnit(req *AppApplyRequest, resp *transport.InspectSiteFileResponse) error {
	if req == nil {
		resp.Error = "application unit request is required"
		return nil
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "inspecting an application unit"); err != nil {
		resp.Error = err.Error()
		return nil
	}
	if message := validAppApplyRequest(req); message != "" {
		resp.Error = message
		return nil
	}
	proved, err := proveSiteStepDir("", req.DomainID, req.WorkDir)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	defer proved()
	unlock := lockAppUnitMutation(req.SiteID)
	defer unlock()
	dir, err := unitDir()
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	file := appUnitFile(req, dir)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// The difference is from the text ApplyAppUnit would write now: the
	// sandbox for a site already in it, the earlier text otherwise.
	if plan, err := planNodeSite(ctx, req, file.Path); err == nil && plan.sandboxed {
		file.Body = plan.body
	}
	resp.File, resp.Diff, resp.DiffTruncated = services.InspectManagedSiteFile(file)
	return nil
}

func installTarget() string {
	if systemdUserMode {
		return "default.target"
	}
	return "multi-user.target"
}

// sanitizeUnitValue strips newlines so a crafted value cannot inject unit
// directives.
// sanitizeUnitValue, satır sonlarını temizler; kurgulanmış bir değer unit
// yönergesi enjekte edemesin.
func sanitizeUnitValue(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, s)
}

type AppControlRequest = transport.AppControlRequest

func (a *Agent) ControlAppUnit(req *AppControlRequest, resp *AppApplyResponse) error {
	if req == nil || req.SiteID <= 0 {
		resp.Error = "a positive site identity is required"
		return nil
	}
	switch req.Action {
	case "start", "stop", "restart":
	default:
		resp.Error = "action must be start, stop or restart"
		return nil
	}
	unlock := lockAppUnitMutation(req.SiteID)
	defer unlock()
	name := appUnitName(req.SiteID)
	if req.Action != "stop" {
		// A sandboxed unit stops being restarted after five starts in five
		// minutes (alpha.127); a start pressed afterwards is a new attempt.
		_, _ = appUnitSystemctl(systemctlArgs("reset-failed", name)...)
		// alpha.149 (lab O2): a program that does not run starts inside its
		// site's limits (site_slice_start.go); a running one is not moved.
		if req.Slice != nil && req.Slice.SiteID == req.SiteID {
			siteUnitIntoSliceBeforeStart(name, req.Slice)
		}
		// R4a fix round (decision D-1): the program's port is in the reach
		// table before it starts, as at the unit's write (a unit written to
		// stay stopped may lack it, review L-S5); an entry that cannot be
		// written stops the start with the same reason. Third fix round
		// (N-S6): a request without the port (the panel could not read its
		// record) takes account and port from the unit this Agent wrote for
		// the program; only when neither is known does the start go ahead
		// as before.
		runAs, port := req.RunAsUser, req.Port
		if port <= 0 {
			unitUser, unitPort := appUnitReachFacts(name)
			if runAs == "" {
				runAs = unitUser
			}
			port = unitPort
		}
		if err := reachEnsureRunAs(runAs, port); err != nil {
			resp.Error = err.Error()
			resp.Sandbox = reachRefusalResult(err)
			return nil
		}
	}
	if out, err := exec.Command("systemctl", systemctlArgs(req.Action, name)...).CombinedOutput(); err != nil {
		resp.Error = fmt.Sprintf("%v: %s", err, strings.TrimSpace(string(out)))
		return nil
	}
	resp.Unit = name
	return nil
}

// appUnitReachFacts reads the account (User=) and the port
// (Environment=PORT=) of the Node.js unit this Agent wrote (third fix round,
// N-S6): the last assignment of each, as systemd reads it. "" and 0 when the
// file or the line is not there.
func appUnitReachFacts(name string) (string, int) {
	dir, err := unitDir()
	if err != nil {
		return "", 0
	}
	raw, err := os.ReadFile(filepath.Join(dir, name+".service"))
	if err != nil {
		return "", 0
	}
	account, port := "", 0
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if v, ok := strings.CutPrefix(line, "User="); ok {
			account = strings.TrimSpace(v)
		}
		if v, ok := strings.CutPrefix(line, "Environment=PORT="); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 && n <= 65535 {
				port = n
			}
		}
	}
	return account, port
}

func appUnitSystemdState(name string) (loadState, activeState string, err error) {
	out, commandErr := appUnitSystemctl(systemctlArgs("show", name, "--property=LoadState,ActiveState")...)
	if commandErr != nil {
		return "", "", fmt.Errorf(
			"systemctl show: %v: %s",
			commandErr,
			strings.TrimSpace(string(out)),
		)
	}
	for _, line := range strings.Split(string(out), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch key {
		case "LoadState":
			loadState = strings.TrimSpace(value)
		case "ActiveState":
			activeState = strings.TrimSpace(value)
		}
	}
	if loadState == "" || activeState == "" {
		return "", "", errors.New("systemctl returned an incomplete unit state")
	}
	return loadState, activeState, nil
}

// RemoveAppUnit stops, disables and deletes the unit (project type changed
// or site deleted).
// RemoveAppUnit, unit'i durdurur, devre dışı bırakır ve siler (proje tipi
// değişti ya da site silindi).
func (a *Agent) RemoveAppUnit(req *AppControlRequest, resp *AppApplyResponse) error {
	if req == nil || req.SiteID <= 0 {
		resp.Error = "a positive site identity is required"
		return nil
	}
	unlock := lockAppUnitMutation(req.SiteID)
	defer unlock()
	name := appUnitName(req.SiteID)
	dir, err := unitDir()
	if err != nil {
		log.Printf("RemoveAppUnit site %d: locate unit directory: %v", req.SiteID, err)
		resp.Error = "application unit cleanup incomplete"
		return nil
	}
	unitPath := filepath.Join(dir, name+".service")
	info, statErr := os.Lstat(unitPath)
	unitFileExists := statErr == nil
	if statErr != nil && !os.IsNotExist(statErr) {
		log.Printf("RemoveAppUnit site %d: inspect unit: %v", req.SiteID, statErr)
		resp.Error = "application unit cleanup incomplete"
		return nil
	}
	if unitFileExists && !info.Mode().IsRegular() {
		log.Printf("RemoveAppUnit site %d: refusing non-regular unit file", req.SiteID)
		resp.Error = "application unit cleanup refused"
		return nil
	}

	loadState, activeState, stateErr := appUnitSystemdState(name)
	if !unitFileExists && stateErr == nil && loadState == "not-found" && activeState == "inactive" {
		resp.Unit = name
		return nil
	}

	// Even when the unit file is already gone, systemd may still have the unit
	// loaded and its process running. Try every cleanup step, then use a final
	// filesystem + systemd proof to decide success. Intermediate command errors
	// are retained for diagnostics but are not fatal if that final proof shows
	// the requested state was nevertheless reached.
	var intermediateFailures []error
	if stateErr != nil {
		intermediateFailures = append(intermediateFailures, stateErr)
	}
	if output, err := appUnitSystemctl(systemctlArgs("stop", name)...); err != nil {
		intermediateFailures = append(intermediateFailures, fmt.Errorf("stop: %v: %s", err, strings.TrimSpace(string(output))))
	}
	if output, err := appUnitSystemctl(systemctlArgs("disable", name)...); err != nil {
		intermediateFailures = append(intermediateFailures, fmt.Errorf("disable: %v: %s", err, strings.TrimSpace(string(output))))
	}
	// D-031: a unit that is not CelikPanel's unchanged text is copied beside
	// it first; the drop-in directory (<unit>.service.d) is never touched.
	if unitFileExists {
		backup, err := services.BackupUnlessManaged(unitPath, services.ManagedHeaderPrefixHash, nil)
		if err != nil {
			log.Printf("RemoveAppUnit site %d: keep a copy of the edited unit: %v", req.SiteID, err)
			resp.Error = "application unit cleanup refused: a copy of the edited unit could not be kept"
			return nil
		}
		if backup != "" {
			log.Printf("RemoveAppUnit site %d: the unit was not CelikPanel's unchanged text; a copy is kept as %s", req.SiteID, backup)
		}
	}
	if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
		intermediateFailures = append(intermediateFailures, fmt.Errorf("remove unit file: %w", err))
	}
	services.RemoveSiteFilePending(unitPath)
	if output, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
		intermediateFailures = append(intermediateFailures, fmt.Errorf("daemon-reload: %v: %s", err, strings.TrimSpace(string(output))))
	}
	// A unit whose application failed (a start that exited with an error, a
	// sandbox proof that stopped it) stays in systemd's memory as "failed"
	// after its file is removed and systemd reloaded: neither stop, disable
	// nor daemon-reload clears that state, so the proof below never saw
	// "inactive" and the site's deletion stopped (alpha.142 lab). Forgetting
	// the failed state of this exact unit is the last cleanup step; systemd
	// answers an error when it holds nothing for the name, and the proof
	// below decides either way.
	_, _ = appUnitSystemctl(systemctlArgs("reset-failed", name)...)

	var finalFailures []error
	if _, err := os.Lstat(unitPath); err == nil {
		finalFailures = append(finalFailures, errors.New("unit file still exists"))
	} else if !os.IsNotExist(err) {
		finalFailures = append(finalFailures, fmt.Errorf("verify unit file removal: %w", err))
	}
	finalLoadState, finalActiveState, finalStateErr := appUnitSystemdState(name)
	if finalStateErr != nil {
		finalFailures = append(finalFailures, fmt.Errorf("verify unit state: %w", finalStateErr))
	} else if finalLoadState != "not-found" || finalActiveState != "inactive" {
		finalFailures = append(finalFailures, fmt.Errorf(
			"unit remains load=%s active=%s",
			finalLoadState,
			finalActiveState,
		))
	}
	if finalErr := errors.Join(finalFailures...); finalErr != nil {
		detail := errors.Join(append(intermediateFailures, finalErr)...)
		log.Printf("RemoveAppUnit site %d: %v", req.SiteID, detail)
		resp.Error = "application unit cleanup incomplete"
	} else if warning := errors.Join(intermediateFailures...); warning != nil {
		log.Printf("RemoveAppUnit site %d: cleanup completed after intermediate errors: %v", req.SiteID, warning)
	}
	resp.Unit = name
	return nil
}

type AppStatusResponse = transport.AppStatusResponse

// AppUnitStatus reads live state from systemd (PID, memory, CPU time) — the
// same honest numbers `systemctl status` would show.
// AppUnitStatus, systemd'den canlı durumu okur (PID, bellek, CPU süresi) —
// `systemctl status`un göstereceği dürüst sayıların aynısı.
func (a *Agent) AppUnitStatus(req *AppControlRequest, resp *AppStatusResponse) error {
	name := appUnitName(req.SiteID)
	out, err := exec.Command("systemctl", systemctlArgs("show", name,
		"--property=LoadState,ActiveState,MainPID,MemoryCurrent,CPUUsageNSec,ActiveEnterTimestamp")...).Output()
	if err != nil {
		return nil
	}

	props := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			props[k] = v
		}
	}

	resp.Exists = props["LoadState"] == "loaded"
	resp.Active = props["ActiveState"]
	resp.PID, _ = strconv.Atoi(props["MainPID"])
	if mem, err := strconv.ParseInt(props["MemoryCurrent"], 10, 64); err == nil && mem >= 0 {
		resp.MemoryMB = mem / (1024 * 1024)
	}
	if cpu, err := strconv.ParseInt(props["CPUUsageNSec"], 10, 64); err == nil && cpu >= 0 {
		resp.CPUUsec = cpu / 1000
	}
	resp.Uptime = props["ActiveEnterTimestamp"]
	resp.SandboxGeneration, resp.UnitRead = nodeSiteUnitGeneration(req.SiteID)
	return nil
}

type AppLogsRequest = transport.AppLogsRequest
type AppLogsResponse = transport.AppLogsResponse

// AppUnitLogs tails the app's journal.
// AppUnitLogs, uygulamanın journal'ını okur.
func (a *Agent) AppUnitLogs(req *AppLogsRequest, resp *AppLogsResponse) error {
	if req.Lines <= 0 || req.Lines > 1000 {
		req.Lines = 100
	}
	name := appUnitName(req.SiteID)
	if !appUnitNameRe.MatchString(name) {
		resp.Error = "invalid unit"
		return nil
	}

	args := []string{"-u", name + ".service", "-n", strconv.Itoa(req.Lines), "--no-pager", "-o", "short-iso"}
	if systemdUserMode {
		args = append([]string{"--user"}, args...)
	}
	out, err := exec.Command("journalctl", args...).CombinedOutput()
	if err != nil {
		resp.Error = strings.TrimSpace(string(out))
		return nil
	}

	resp.Lines = []string{}
	for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if line != "" && !strings.HasPrefix(line, "-- ") {
			resp.Lines = append(resp.Lines, line)
		}
	}
	return nil
}
