//go:build linux && realsystem

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitecron"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/systemd"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Real-system evidence for D-055 slice S2 (Exim installs, runs and is
// removed as a service; its row stays closed): run only inside a disposable
// QEMU guest booted from a Debian 13 or Ubuntu 26.04 cloud image whose only
// route out is to its package mirrors, with an nftables output drop for tcp
// 25/465/587/2525 off loopback in place before any mail program is
// installed, build tag realsystem plus CELIKPANEL_REAL_SYSTEM_S2=1 and the
// marker file below. Never run it on an installed server. It drives the
// Agent's own code: the install step (with the row opened in a copy of the
// catalogue entry only), the Services page's verified actions, the removal,
// the chooser and the scans. Each check a to f is reported in
// CELIKPANEL_S2_REPORT; a failed check is an error, the others still run.
// With CELIKPANEL_S2_BASE_TEST naming a test binary of the base commit
// (TestS2BaseScan), its answers are recorded beside this branch's in check e.
//
// S2 gerçek sistem kanıtı; yalnız atılabilir sanal makinede.

const s2Marker = "/etc/celikpanel-s2-lab"

type s2Run struct {
	t      *testing.T
	agent  *Agent
	report *os.File
	mu     sync.Mutex
	failed map[string]bool
}

func (r *s2Run) note(check, format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	r.mu.Lock()
	defer r.mu.Unlock()
	fmt.Fprintf(r.report, "%s %s: %s\n", time.Now().UTC().Format("15:04:05Z"), check, line)
}

func (r *s2Run) fail(check, format string, args ...any) {
	r.t.Helper()
	line := fmt.Sprintf(format, args...)
	r.mu.Lock()
	r.failed[check] = true
	fmt.Fprintf(r.report, "%s %s: FAIL %s\n", time.Now().UTC().Format("15:04:05Z"), check, line)
	r.mu.Unlock()
	r.t.Errorf("%s: %s", check, line)
}

func (r *s2Run) expect(check string, ok bool, format string, args ...any) {
	r.t.Helper()
	if ok {
		r.note(check, "ok: "+format, args...)
	} else {
		r.fail(check, format, args...)
	}
}

// s2Sh runs a lab command (bash) and returns its output with its error.
func s2Sh(script string) string {
	out, err := exec.Command("bash", "-c", script).CombinedOutput()
	text := strings.TrimRight(string(out), "\n")
	if err != nil {
		text += " [" + err.Error() + "]"
	}
	return text
}

func s2OneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// s2Apt is a package change made by hand, as the server's owner makes it.
func (r *s2Run) s2Apt(check, args string) {
	out := s2Sh("DEBIAN_FRONTEND=noninteractive apt-get -q -y " + args + " 2>&1 | grep -E '^(Removing|Purging|Setting up|The following packages will be REMOVED|  [a-z0-9])' | head -20; echo apt rc=${PIPESTATUS[0]}")
	r.note(check, "by hand: apt-get %s -> %s", args, s2OneLine(out))
	s2Sh("systemctl daemon-reload")
}

type s2Scan struct {
	chooser                     string
	chooserPostfix, chooserExim bool
	chooserErr                  error
	eximUnknown                 string
	strictExim, strictPostfix   bool
	bestExim, bestPostfix       bool
	unitsExim, unitsPostfix     []string
	foldExim, foldPostfix       bool
	postfixTakenBy, eximTaken   string
}

// scan is what the Agent's own readings say about the two SMTP servers, and
// what the Panel folds from them (Agent.GetServices' units with
// Agent.InstalledServiceIDs, managed_service_handlers.go).
func (r *s2Run) scan(check, label string) s2Scan {
	var s s2Scan
	profile, err := readHostProfile()
	if err == nil {
		var reading smtpServerReading
		reading, s.chooserErr = r.agent.smtpServerOnHost(profile)
		s.chooser, s.chooserPostfix, s.chooserExim, s.eximUnknown = reading.installed(), reading.postfix, reading.exim, reading.eximUnknown
	} else {
		s.chooserErr = err
	}
	var ids []string
	idsErr := r.agent.InstalledServiceIDs(&transport.Empty{}, &ids)
	for _, id := range ids {
		s.strictExim = s.strictExim || id == "exim"
		s.strictPostfix = s.strictPostfix || id == "postfix"
	}
	best := r.agent.installedServiceSet()
	s.bestExim, s.bestPostfix = best["exim"], best["postfix"]
	var units []core.Service
	unitsErr := r.agent.GetServices(&transport.Empty{}, &units)
	exim, postfix := core.GetManagedServiceByID("exim"), core.GetManagedServiceByID("postfix")
	for _, u := range units {
		if core.UnitBelongsTo(u.Name, exim) {
			s.unitsExim = append(s.unitsExim, u.Name+"="+u.Status)
		}
		if core.UnitBelongsTo(u.Name, postfix) {
			s.unitsPostfix = append(s.unitsPostfix, u.Name+"="+u.Status)
		}
	}
	sort.Strings(s.unitsExim)
	sort.Strings(s.unitsPostfix)
	s.foldExim = s.strictExim || len(s.unitsExim) > 0
	s.foldPostfix = s.strictPostfix || len(s.unitsPostfix) > 0
	fold := map[string]bool{"exim": s.foldExim, "postfix": s.foldPostfix}
	s.postfixTakenBy = core.SeatTakenBy(postfix, fold)
	s.eximTaken = core.SeatTakenBy(exim, fold)
	r.note(check, "%s: chooser=%q (postfix %t, exim %t, exim unknown %q, err %v); strict exim %t postfix %t (err %v); best-effort exim %t postfix %t; units exim [%s] postfix [%s] (err %v); panel fold exim %t postfix %t; Postfix's seat taken by %q, Exim's by %q",
		label, s.chooser, s.chooserPostfix, s.chooserExim, s.eximUnknown, s.chooserErr, s.strictExim, s.strictPostfix, idsErr,
		s.bestExim, s.bestPostfix, strings.Join(s.unitsExim, ","), strings.Join(s.unitsPostfix, ","), unitsErr,
		s.foldExim, s.foldPostfix, s.postfixTakenBy, s.eximTaken)
	r.note(check, "%s: packages %s", label, s2OneLine(s2Sh(`dpkg-query -W -f='${db:Status-Abbrev}${Package} ' 'exim4*' postfix 2>/dev/null`)))
	if base := os.Getenv("CELIKPANEL_S2_BASE_TEST"); base != "" {
		out := s2Sh("CELIKPANEL_REAL_SYSTEM_S2=1 " + base + " -test.run '^TestS2BaseScan$' 2>&1 | grep BASESCAN")
		r.note(check, "%s: base commit says: %s", label, strings.ReplaceAll(out, "\n", " | "))
	}
	return s
}

// listeners are every listening TCP socket with its program (ss).
func s2Listeners() []string {
	out := s2Sh(`ss -Hltnp | awk '{print $4, $6}'`)
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

// mailListenersLoopbackOnly: nothing listens on 587 or 465, and 25 only on
// loopback, by any program.
func s2MailListenersLoopbackOnly() (bool, []string) {
	var mail []string
	ok := true
	for _, line := range s2Listeners() {
		address := strings.Fields(line)[0]
		port := address[strings.LastIndex(address, ":")+1:]
		if port != "25" && port != "465" && port != "587" {
			continue
		}
		mail = append(mail, line)
		if port != "25" || !(strings.HasPrefix(address, "127.0.0.1:") || strings.HasPrefix(address, "[::1]:")) {
			ok = false
		}
	}
	return ok, mail
}

func (r *s2Run) eximHeld(check string) []string {
	pid := strings.TrimSpace(s2Sh("systemctl show -p MainPID --value exim4.service"))
	var held []string
	for _, line := range s2Listeners() {
		if strings.Contains(line, "pid="+pid+",") {
			held = append(held, strings.Fields(line)[0])
		}
	}
	sort.Strings(held)
	return held
}

func (r *s2Run) action(check, action string) transport.ServiceActionResult {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	profile, err := readHostProfile()
	if err != nil {
		r.t.Fatal(err)
	}
	systemctl, err := executableForProfile(profile, string(profile.PackageManager), "systemctl")
	if err != nil {
		r.t.Fatal(err)
	}
	started := time.Now()
	result := verifiedServiceAction(serviceActionRunner(ctx, systemctl), "exim", "exim4", action)
	r.note(check, "%s: success %t outcome %q applied %q stage %q error %q detail %q (%.1fs); unit %s",
		action, result.Success, result.Outcome, result.Applied, result.Stage, result.Error, result.Detail,
		time.Since(started).Seconds(), s2OneLine(s2Sh("systemctl show -p ActiveState -p SubState -p Result -p MainPID exim4.service")))
	return result
}

// install runs the Agent's install step for id. Exim's row is opened only
// in a copy of its catalogue entry: the product's row stays closed.
func (r *s2Run) install(check, id string) InstallServiceResponse {
	svc := *core.GetManagedServiceByID(id)
	if id == "exim" {
		if core.ManagedServiceInstallDisabledReason(&svc, "apt") == "" {
			r.fail(check, "the product's Exim row is open")
		}
		svc.InstallDisabledReason = ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	var resp InstallServiceResponse
	started := time.Now()
	err := r.agent.installServiceWith(ctx, &InstallServiceRequest{ID: id}, &svc, nil, "", "", &resp)
	r.note(check, "Agent install step %s: err %v installed %t unit %q error %q detail %q (%.0fs)", id, err, resp.Installed, resp.Unit, resp.Error, resp.Detail, time.Since(started).Seconds())
	if err != nil || resp.Error != "" {
		r.fail(check, "install of %s: %v %s", id, err, resp.Error)
	}
	return resp
}

func (r *s2Run) remove(check, id string) UninstallServiceResponse {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	var resp UninstallServiceResponse
	started := time.Now()
	err := r.agent.uninstallServiceHeld(ctx, &InstallServiceRequest{ID: id}, core.GetManagedServiceByID(id), &resp)
	r.note(check, "Agent removal %s: err %v removed %t error %q code %q detail %q kept %v collateral %v (%.0fs)", id, err, resp.Removed, resp.Error, resp.ErrorCode, resp.Detail, resp.OwnerFilesKept, resp.Collateral, time.Since(started).Seconds())
	if err != nil || !resp.Removed {
		r.fail(check, "removal of %s: %v %s", id, err, resp.Error)
	}
	return resp
}

// eximGone: the clean state after a removal.
func (r *s2Run) eximGone(check, label string) {
	pkgs := strings.TrimSpace(s2Sh(`dpkg-query -W -f='${db:Status-Abbrev}${Package}\n' 'exim4*' 2>/dev/null | grep -v '^un' || true`))
	r.expect(check, pkgs == "", "%s: no exim4 package in any state (dpkg: %q)", label, pkgs)
	etc := s2Sh("ls -A /etc/exim4 2>&1")
	r.expect(check, strings.Contains(etc, "No such file"), "%s: /etc/exim4 is gone (%s)", label, s2OneLine(etc))
	units := strings.TrimSpace(s2Sh("systemctl list-units --all --no-legend --plain 'exim4*' || true; systemctl list-unit-files --no-legend 'exim4*' || true"))
	r.expect(check, units == "", "%s: no exim4 unit of any kind (%q)", label, units)
	r.expect(check, !s2Exists("/etc/init.d/exim4") && !s2Exists("/usr/sbin/exim4"), "%s: no init script and no program", label)
	s := r.scan(check, label)
	r.expect(check, !s.chooserExim && s.chooserErr == nil && !s.strictExim && !s.bestExim && len(s.unitsExim) == 0,
		"%s: the chooser and every scan read no Exim", label)
	r.note(check, "%s: what stays: %s", label, s2OneLine(s2Sh("getent passwd Debian-exim; getent group Debian-exim; ls -ld /var/spool/exim4 /var/log/exim4 /var/lib/exim4 /run/exim4 2>&1; ls /var/backups/celikpanel/kept 2>&1")))
}

func s2Exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func s2Random() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func TestS2EximRealSystem(t *testing.T) {
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_S2") != "1" {
		t.Skip("real-system S2 run only in the disposable lab guest")
	}
	if _, err := os.Stat(s2Marker); err != nil {
		t.Fatalf("refusing to run outside the disposable lab guest (marker %s missing)", s2Marker)
	}
	reportPath := os.Getenv("CELIKPANEL_S2_REPORT")
	if reportPath == "" {
		reportPath = "/var/tmp/s2-report.txt"
	}
	report, err := os.Create(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	defer report.Close()
	r := &s2Run{t: t, report: report, failed: map[string]bool{},
		agent: &Agent{systemdMgr: systemd.NewManager(), userManager: services.NewUserManager()}}
	r.note("system", "%s | %s", s2OneLine(s2Sh(". /etc/os-release; echo $PRETTY_NAME")), s2OneLine(s2Sh("uname -r; systemctl --version | head -1")))
	r.note("system", "egress guard: %s", s2OneLine(s2Sh("nft list table inet s2lab | grep counter")))
	if pre := strings.TrimSpace(s2Sh(`dpkg-query -W -f='${db:Status-Abbrev}${Package}\n' 'exim4*' postfix 2>/dev/null | grep -v '^un' || true`)); pre != "" {
		t.Fatalf("the guest is not fresh: %s", pre)
	}
	s2Sh("apt-get -q update >/dev/null 2>&1")
	// The Agent makes its state directory at its start; the start guard keeps
	// its marker there.
	if err := ensureSecureServiceMutationStateDirectory(serviceMutationStateDirectory()); err != nil {
		t.Fatalf("the Agent's state directory: %v", err)
	}

	// a. Fresh guest: the install step installs heavy; apt does not start
	// the unit, the step does and verifies it; loopback listeners only.
	r.scan("a", "before")
	resp := r.install("a", "exim")
	if resp.Error != "" {
		t.Fatalf("the install step failed; nothing after it would mean anything")
	}
	r.note("a", "packages: %s", s2OneLine(s2Sh(`dpkg-query -W -f='${db:Status-Abbrev}${Package}=${Version} ' 'exim4*'`)))
	heavy := strings.TrimSpace(s2Sh(`dpkg-query -W -f='${Status}' exim4-daemon-heavy`))
	light := strings.TrimSpace(s2Sh(`dpkg-query -W -f='${Status}' exim4-daemon-light 2>&1`))
	r.expect("a", heavy == "install ok installed" && !strings.Contains(light, "install ok installed"), "heavy installed (%q), light not (%q)", heavy, light)
	starts := s2Sh(`journalctl -u exim4.service --no-pager -o short-iso-precise | grep -E 'Starting|Started|Stopping|Stopped|Failed'`)
	r.note("a", "exim4.service journal: %s", strings.ReplaceAll(starts, "\n", " | "))
	r.expect("a", strings.Count(starts, "Starting") == 1, "exim4.service was started once (the install step's own start), never by apt")
	r.note("a", "apt's maintainer scripts on the unit: %s", strings.ReplaceAll(s2Sh(`grep -iE 'exim4.*(mask|invoke-rc|start)|masked' /var/log/apt/term.log | tail -5`), "\n", " | "))
	r.note("a", "configuration: %s", s2OneLine(s2Sh("exim4 -bP local_interfaces daemon_smtp_ports; grep -E '^dc_(eximconfig_configtype|local_interfaces|relay_nets|smarthost)' /etc/exim4/update-exim4.conf.conf")))
	held := r.eximHeld("a")
	r.expect("a", strings.Join(held, ",") == "127.0.0.1:25,[::1]:25", "Exim's daemon holds exactly 127.0.0.1:25 and [::1]:25 (%v)", held)
	loopback, mail := s2MailListenersLoopbackOnly()
	r.expect("a", loopback, "nothing on 587 or 465 and nothing off loopback on 25, by any program (%v)", mail)
	r.expect("a", strings.Contains(resp.Detail, "Exim started and verified"), "the install's answer carries the verified start")
	r.note("a", "units: %s", s2OneLine(s2Sh("systemctl is-enabled exim4.service exim4-base.timer; systemctl is-active exim4.service exim4-base.timer")))
	r.scan("a", "after the install")

	// b. Verified actions, then a broken configuration source.
	for _, action := range []string{"start", "stop", "start", "restart", "reload"} {
		result := r.action("b", action)
		r.expect("b", result.Success && result.Outcome == transport.ServiceActionVerified, "%s verified (%s)", action, result.Applied)
	}
	held = r.eximHeld("b")
	r.expect("b", strings.Join(held, ",") == "127.0.0.1:25,[::1]:25", "after the actions Exim holds the loopback pair (%v)", held)
	// The default configuration is unsplit (the template; conf.d is not
	// read), and update-exim4.conf puts exim4.conf.localmacros, the owner's
	// own file, in front in both modes: a broken line there breaks the source
	// the unit builds its configuration from.
	r.note("b", "configuration mode: %s", s2OneLine(s2Sh("grep -E '^dc_use_split_config' /etc/exim4/update-exim4.conf.conf; ls -la /etc/exim4/exim4.conf.localmacros 2>&1")))
	broken := "/etc/exim4/exim4.conf.localmacros"
	if err := os.WriteFile(broken, []byte("s2_not_an_exim_option = yes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.note("b", "broken source %s written; exim4 -bV now: %s", broken, s2OneLine(s2Sh("exim4 -bV 2>&1 | head -2; echo rc=${PIPESTATUS[0]}")))
	r.note("b", "update-exim4.conf --check: %s; left in /var/lib/exim4: %s", s2OneLine(s2Sh("update-exim4.conf --check 2>&1 | head -3; echo rc=${PIPESTATUS[0]}")), s2OneLine(s2Sh("ls -A /var/lib/exim4")))
	pidBefore := strings.TrimSpace(s2Sh("systemctl show -p MainPID --value exim4.service"))
	result := r.action("b", "reload")
	pidAfter := strings.TrimSpace(s2Sh("systemctl show -p MainPID --value exim4.service"))
	r.expect("b", !result.Success && result.Outcome == transport.ServiceActionFailed, "reload with a broken source is a verified failure (stage %q)", result.Stage)
	r.note("b", "after the refused reload: daemon %s -> %s, listeners %v, journal %s", pidBefore, pidAfter, r.eximHeld("b"),
		strings.ReplaceAll(s2Sh("journalctl -u exim4.service --no-pager -o cat -n 4"), "\n", " | "))
	result = r.action("b", "restart")
	r.expect("b", !result.Success && result.Outcome == transport.ServiceActionFailed, "restart with a broken source is a verified failure (stage %q)", result.Stage)
	r.note("b", "after the refused restart: %s; journal %s; listeners %v", s2OneLine(s2Sh("systemctl is-active exim4.service; pgrep -a -x exim4 || echo no exim4 process")),
		strings.ReplaceAll(s2Sh("journalctl -u exim4.service --no-pager -o cat -n 6"), "\n", " | "), s2Listeners())
	r.note("b", "owner commands: systemctl status exim4 -> %s", strings.ReplaceAll(s2Sh("systemctl status exim4 --no-pager -n 3 2>&1 | head -12"), "\n", " | "))
	r.note("b", "owner commands: tail /var/log/exim4/mainlog -> %s", strings.ReplaceAll(s2Sh("tail -n 3 /var/log/exim4/mainlog; tail -n 3 /var/log/exim4/paniclog 2>/dev/null"), "\n", " | "))
	if err := os.Remove(broken); err != nil {
		t.Fatal(err)
	}
	result = r.action("b", "start")
	r.expect("b", result.Success && result.Outcome == transport.ServiceActionVerified, "after the source is restored the same action recovers (%s)", result.Applied)
	result = r.action("b", "reload")
	r.expect("b", result.Success, "and a reload is verified again")
	r.expect("b", strings.Join(r.eximHeld("b"), ",") == "127.0.0.1:25,[::1]:25", "Exim holds the loopback pair again")

	// m2 (fix round 1, M2): Debian's own way to add port 465 and a
	// queue-only daemon, each restarted through the Services action.
	r.eximDaemonOptions("m2")

	// f. Measure only: what a site's program sees of Exim and what its
	// sendmail does with the default configuration.
	r.measureSite()

	// c. Removal of the Agent's Exim; since fix round 1 (M3) its preview
	// names the folder, the kept copy and the queue first.
	r.removalPreview("c")
	r.remove("c", "exim")
	r.eximGone("c", "after the Agent's removal of heavy")
	kept := strings.TrimSpace(s2Sh("find /var/backups/celikpanel/kept -name s2-owner-added.conf"))
	r.expect("c", kept != "", "the owner's added file is kept (%s)", kept)

	// d. Debian's light flavour installed by hand.
	r.s2Apt("d", "install --no-install-recommends exim4-daemon-light")
	s := r.scan("d", "light by hand")
	r.expect("d", s.chooser == "exim" && s.strictExim && s.bestExim, "chooser and scan say Exim is installed")
	// m1 (fix round 1, M1): held, unpacked and half-configured.
	r.eximInBetween("m1")
	// A failed unit at the removal: none of it may stay listed afterwards.
	if err := os.WriteFile("/etc/exim4/exim4.conf.localmacros", []byte("s2_not_an_exim_option = yes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.note("d", "unit made to fail before the removal: %s", s2OneLine(s2Sh("systemctl restart exim4.service; systemctl is-active exim4.service")))
	r.remove("d", "exim")
	r.eximGone("d", "after the Agent's removal of light")
	r.install("d", "postfix")
	s = r.scan("d", "after the Postfix install step")
	r.expect("d", s.chooser == "postfix" && s.strictPostfix && !s.foldExim, "Postfix installs after Exim's removal and reads as the SMTP server")
	r.remove("d", "postfix")

	// e. One replaced by the other by hand, both ways.
	r.install("e", "exim")
	r.s2Apt("e", "install --no-install-recommends postfix")
	s = r.scan("e", "Postfix by hand over Exim")
	r.expect("e", s.chooser == "postfix" && s.strictPostfix && !s.strictExim && !s.bestExim && len(s.unitsExim) == 0 && s.postfixTakenBy == "",
		"Postfix installed, Exim not, and Postfix's row is not blocked by Exim")
	// With Postfix installed the seat refuses the install first.
	r.installRefused("s1", "Postfix installed")
	r.s2Apt("e", "install --no-install-recommends exim4-daemon-heavy")
	s = r.scan("e", "Exim by hand over Postfix")
	r.expect("e", s.chooser == "exim" && s.strictExim && !s.strictPostfix && !s.bestPostfix && len(s.unitsPostfix) == 0 && s.eximTaken == "",
		"Exim installed, Postfix not, and Exim's row is not blocked by Postfix")

	// s1 (fix round 1, S1): what a plain apt-get remove of the daemon
	// leaves (exim4-base, exim4-config, /etc/exim4) refuses the install.
	r.s2Apt("s1", "remove exim4-daemon-heavy")
	r.scan("s1", "after apt-get remove exim4-daemon-heavy")
	r.installRefused("s1", "Exim's leftovers")

	r.note("end", "egress guard: %s", s2OneLine(s2Sh("nft list table inet s2lab | grep counter")))
	var failed []string
	for check := range r.failed {
		failed = append(failed, check)
	}
	sort.Strings(failed)
	r.note("end", "failed checks: %v", failed)
}

// measureSite is check f: a site made by the Agent's own code, one of its
// scheduled tasks rendered by the Agent's own unit writer (sitecron), and the
// same commands from the site account's crontab under the system's cron.
func (r *s2Run) measureSite() {
	t := r.t
	if _, err := prepareHostingRoot(); err != nil {
		r.fail("f", "hosting root: %v", err)
		return
	}
	domain := "s2-site.test"
	home, err := hostingpath.SiteHome(domain)
	if err != nil {
		t.Fatal(err)
	}
	docroot, err := hostingpath.DocumentRoot(domain)
	if err != nil {
		t.Fatal(err)
	}
	account := services.SiteUsername(domain)
	if err := os.MkdirAll(home, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := writeSiteHomeMark(home, siteHomeMark{DomainID: 301, Creation: s2Random()}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(docroot, 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := r.agent.userManager.CreateUser(account, home, s2Random()); err != nil {
		t.Fatalf("account: %v", err)
	}
	if err := r.agent.userManager.SetOwnership(home, account); err != nil {
		t.Fatal(err)
	}
	if err := applyHostingLayout(docroot, account); err != nil {
		t.Fatal(err)
	}
	// The package's TestMain points the account files at a scratch folder;
	// this run writes them where the Agent writes them on a server.
	oldViewRoot := accountViewRoot
	accountViewRoot = sitesandbox.AccountViewRoot
	defer func() { accountViewRoot = oldViewRoot }()
	if err := prepareSiteAccountView(account); err != nil {
		r.fail("f", "account view: %v", err)
		return
	}
	script := `echo "== id"; id
for p in /etc/exim4 /var/spool/exim4 /var/log/exim4; do echo "== ls $p"; ls -la "$p" 2>&1 | head -4; done
echo "== sendmail local"; printf 'Subject: s2 local\n\nlocal body\n' | /usr/sbin/sendmail -v ` + account + `@localhost 2>&1 | head -8; echo "rc=$?"
echo "== sendmail remote"; printf 'Subject: s2 remote\n\nremote body\n' | /usr/sbin/sendmail -v someone@s2-remote.invalid 2>&1 | head -8; echo "rc=$?"
`
	siteID, n := 301, 1
	if err := os.MkdirAll(sitecron.TaskDir(siteID), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sitecron.ScriptPath(siteID, n), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	slice := filepath.Join("/etc/systemd/system", sitesandbox.SliceName(siteID))
	if err := os.WriteFile(slice, []byte("[Slice]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unit := sitecron.Unit{SiteID: siteID, N: n, TaskID: "00000000000000a1", Domain: domain, Account: account, Group: account,
		Home: home, Shell: "/bin/sh", Spec: sitecron.Spec{Calendars: []string{"*-*-* 03:00:00"}}, Line: 1, SliceFile: slice,
		AddressBlock: true, SocketBind: true}
	text, err := sitecron.ServiceText(unit)
	if err != nil {
		r.fail("f", "task unit: %v", err)
		return
	}
	name := sitecron.UnitBase(siteID, n) + ".service"
	if err := os.WriteFile(filepath.Join("/etc/systemd/system", name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	s2Sh("systemctl daemon-reload")
	queueBefore := s2Sh("exim4 -bpc")
	r.note("f", "site %s account %s; task unit %s (sitecron.ServiceText, AddressBlock and SocketBind on); queue before %s", domain, account, name, queueBefore)
	r.note("f", "unit start: %s", s2OneLine(s2Sh("systemctl start "+name+"; echo rc=$?; systemctl show -p Result --value "+name)))
	time.Sleep(3 * time.Second)
	r.note("f", "inside the task unit: %s", strings.ReplaceAll(s2Sh("journalctl -u "+name+" --no-pager -o cat | grep -v -E '^(Starting|Started|Finished|Deactivated|.*Consumed)'"), "\n", " | "))
	if !strings.Contains(s2Sh("systemctl show -p Result --value "+name), "success") {
		r.note("f", "task unit diagnostics: %s", strings.ReplaceAll(s2Sh("grep -E '^(BindReadOnlyPaths|InaccessiblePaths|User|Slice)=' /etc/systemd/system/"+name+" | cut -c1-400; ls -la "+sitesandbox.AccountViewDir(account)+"; stat -c '%a %U:%G %n' /etc/group /etc/passwd "+sitesandbox.AccountViewRoot), "\n", " | "))
		// Lab only: the same unit without its account-file bind, to measure
		// what its hidden paths and its sendmail do.
		variant := filepath.Join("/etc/systemd/system", sitecron.UnitBase(siteID, n+1)+".service")
		var kept []string
		for _, line := range strings.Split(text, "\n") {
			if !strings.HasPrefix(line, "BindReadOnlyPaths=") {
				kept = append(kept, line)
			}
		}
		if err := os.WriteFile(sitecron.ScriptPath(siteID, n+1), []byte(script), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(variant, []byte(strings.ReplaceAll(strings.Join(kept, "\n"), sitecron.ScriptPath(siteID, n), sitecron.ScriptPath(siteID, n+1))), 0o644); err != nil {
			t.Fatal(err)
		}
		s2Sh("systemctl daemon-reload")
		vname := filepath.Base(variant)
		r.note("f", "lab variant %s (the same unit without BindReadOnlyPaths=): %s", vname, s2OneLine(s2Sh("systemctl start "+vname+"; echo rc=$?")))
		time.Sleep(3 * time.Second)
		r.note("f", "inside the lab variant: %s", strings.ReplaceAll(s2Sh("journalctl -u "+vname+" --no-pager -o cat | grep -v -E '^(Starting|Started|Finished|Deactivated|.*Consumed)'"), "\n", " | "))
	}
	r.mailAfter("f", "after the task unit")

	// The same commands from the account's crontab under the system's cron.
	if !s2Exists("/usr/sbin/cron") {
		r.note("f", "no cron daemon on this image; installing Debian's cron from the mirror for the measurement: %s", s2OneLine(s2Sh("DEBIAN_FRONTEND=noninteractive apt-get -q -y install --no-install-recommends cron 2>&1 | tail -1; systemctl is-active cron")))
	}
	cronScript := "/var/tmp/s2-cron.sh"
	if err := os.WriteFile(cronScript, []byte(strings.ReplaceAll(script, "s2 local", "s2 cron local")), 0o755); err != nil {
		t.Fatal(err)
	}
	out := "/var/tmp/s2-cron.out"
	_ = os.Remove(out)
	r.note("f", "crontab -u %s: %s", account, s2OneLine(s2Sh("echo '* * * * * /bin/sh "+cronScript+" > "+out+" 2>&1' | crontab -u "+account+" - ; echo rc=$?; crontab -u "+account+" -l")))
	deadline := time.Now().Add(150 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(out); err == nil && strings.Contains(string(data), "== sendmail remote") && strings.Count(string(data), "rc=") >= 2 {
			break
		}
		time.Sleep(5 * time.Second)
	}
	s2Sh("crontab -u " + account + " -r")
	time.Sleep(2 * time.Second)
	data, _ := os.ReadFile(out)
	r.note("f", "from the account's crontab (system cron, outside any unit): %s", strings.ReplaceAll(strings.TrimSpace(string(data)), "\n", " | "))
	r.mailAfter("f", "after the crontab run")
	r.note("f", "site processes and units after: %s", s2OneLine(s2Sh("pgrep -u "+account+" -a || echo none; systemctl is-active "+name)))
}

func (r *s2Run) mailAfter(check, label string) {
	r.note(check, "%s: mainlog %s", label, strings.ReplaceAll(s2Sh("tail -n 12 /var/log/exim4/mainlog"), "\n", " | "))
	r.note(check, "%s: paniclog %s", label, strings.ReplaceAll(s2Sh("cat /var/log/exim4/paniclog 2>&1 | tail -n 4"), "\n", " | "))
	r.note(check, "%s: queue %s", label, strings.ReplaceAll(s2Sh("exim4 -bpc; exim4 -bp | head -12"), "\n", " | "))
	r.note(check, "%s: mailboxes %s", label, strings.ReplaceAll(s2Sh("ls -la /var/mail/; for f in /var/mail/*; do [ -s \"$f\" ] && { echo \"-- $f\"; grep -E '^(From |Subject:|X-Failed|Delivered-To)' \"$f\" | head -8; }; done"), "\n", " | "))
}

// eximDaemonOptions is fix round 1's M2 check: the daemon's own options in
// /etc/default/exim4 (README.Debian's port 465, and a queue runner without
// -bd), each restarted through the Services action, read as verified.
func (r *s2Run) eximDaemonOptions(check string) {
	const defaults = "/etc/default/exim4"
	original, err := os.ReadFile(defaults)
	if err != nil {
		r.fail(check, "read %s: %v", defaults, err)
		return
	}
	for _, c := range []struct{ label, line, want string }{
		{"port 465 as README.Debian says", "EXIMSERVICE='-bdf -q30m -oX 465:25 -oP /run/exim4/exim.pid'", "127.0.0.1:25,127.0.0.1:465,[::1]:25,[::1]:465"},
		{"a queue runner only", "EXIMSERVICE='-q30m'", ""},
	} {
		if err := os.WriteFile(defaults, append(append([]byte{}, original...), []byte("\n"+c.line+"\n")...), 0o644); err != nil {
			r.t.Fatal(err)
		}
		// Lab: check b's many actions reach systemd's start rate limit.
		s2Sh("systemctl reset-failed exim4.service")
		result := r.action(check, "restart")
		held := r.eximHeld(check)
		r.note(check, "%s: daemon %s; -bP %s", c.label, s2OneLine(s2Sh("tr '\\0' ' ' < /proc/$(systemctl show -p MainPID --value exim4.service)/cmdline")),
			s2OneLine(s2Sh("exim4 -bP local_interfaces daemon_smtp_ports")))
		r.expect(check, result.Success && result.Outcome == transport.ServiceActionVerified && strings.Join(held, ",") == c.want,
			"%s: the restart is verified (%s) and the daemon holds [%s]", c.label, result.Applied, strings.Join(held, ","))
	}
	if err := os.WriteFile(defaults, original, 0o644); err != nil {
		r.t.Fatal(err)
	}
	s2Sh("systemctl reset-failed exim4.service")
	result := r.action(check, "restart")
	r.expect(check, result.Success && result.Outcome == transport.ServiceActionVerified && strings.Join(r.eximHeld(check), ",") == "127.0.0.1:25,[::1]:25",
		"with the file restored the restart is verified and Exim holds the loopback pair")
}

// removalPreview is fix round 1's M3 check: before the removal, the
// preview names the packages, Exim's folder, where the owner's added files
// are kept and the number of queued messages, as Exim itself counts them.
func (r *s2Run) removalPreview(check string) {
	if err := os.WriteFile("/etc/exim4/s2-owner-added.conf", []byte("# a file the owner added\n"), 0o640); err != nil {
		r.t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		s2Sh("printf 'Subject: s2 queued\\n\\nqueued body\\n' | exim4 -odq someone@s2-remote.invalid")
	}
	count := strings.TrimSpace(s2Sh("exim4 -bpc"))
	var preview transport.ServiceRemovalPreviewResponse
	err := r.agent.ServiceRemovalPreviewV1(&transport.ServiceRemovalPreviewRequest{ID: "exim"}, &preview)
	facts := preview.MailServerRemoval
	r.note(check, "removal preview: err %v state %q error %q requested %v remove %v facts %+v; exim4 -bpc says %s", err, preview.State, preview.Error, preview.Requested, preview.Remove, facts, count)
	r.expect(check, err == nil && facts != nil && facts.QueueKnown && strconv.Itoa(facts.QueuedMessages) == count && count != "0" &&
		facts.ConfigDir == "/etc/exim4" && facts.KeptFilesDir == "/var/backups/celikpanel/kept" && facts.QueueDir == "/var/spool/exim4" &&
		strings.Join(facts.Packages, " ") == strings.Join(preview.Requested, " "),
		"the preview names the packages, the folder, the kept place and the %s queued messages", count)
}

// eximInBetween is fix round 1's M1 check on Debian's light flavour: held is
// Exim; unpacked and half-configured are unknown, which keeps the unit
// answer, the Services row and the seat; back to installed, Exim again.
func (r *s2Run) eximInBetween(check string) {
	state := func() string { return strings.TrimSpace(s2Sh("dpkg-query -W -f='${Status}' exim4-daemon-light")) }
	r.note(check, "hold: %s; state %q", s2OneLine(s2Sh("apt-mark hold exim4-daemon-light")), state())
	s := r.scan(check, "light held")
	r.expect(check, s.chooser == "exim" && s.strictExim && s.bestExim && len(s.unitsExim) > 0 && s.postfixTakenBy == "Exim",
		"a held Exim is Exim: the chooser, the scans, its Services row and the seat")
	r.note(check, "unhold: %s", s2OneLine(s2Sh("apt-mark unhold exim4-daemon-light")))
	unknownKeeps := func(label string) {
		s := r.scan(check, label)
		r.expect(check, s.eximUnknown != "" && !s.chooserExim && s.strictExim && s.bestExim && len(s.unitsExim) > 0 && s.postfixTakenBy == "Exim",
			"%s: Exim is unknown (%q) and keeps the unit answer, its Services row and the seat", label, s.eximUnknown)
	}
	r.note(check, "the owner unpacks the package again: %s; state %q", s2OneLine(s2Sh("cd /var/tmp && apt-get -q download exim4-daemon-light 2>&1 | tail -1; dpkg --unpack /var/tmp/exim4-daemon-light_*.deb 2>&1 | tail -2")), state())
	if strings.Contains(state(), "unpacked") {
		unknownKeeps("light unpacked")
	} else {
		r.fail(check, "the unpacked state was not reached (%q)", state())
	}
	// A broken source makes the package's own restart in its postinst fail.
	broken := "/etc/exim4/exim4.conf.localmacros"
	if err := os.WriteFile(broken, []byte("s2_not_an_exim_option = yes\n"), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.note(check, "dpkg --configure with a broken source: %s; state %q", s2OneLine(s2Sh("dpkg --configure exim4-daemon-light 2>&1 | tail -3")), state())
	if strings.Contains(state(), "half-configured") {
		unknownKeeps("light half-configured")
	} else {
		r.note(check, "half-configured was not reached this way (%q); measured, not checked", state())
	}
	if err := os.Remove(broken); err != nil {
		r.t.Fatal(err)
	}
	r.note(check, "dpkg --configure -a: %s; state %q", s2OneLine(s2Sh("dpkg --configure -a 2>&1 | tail -2; systemctl reset-failed exim4.service; systemctl start exim4.service; systemctl is-active exim4.service")), state())
	s = r.scan(check, "light configured again")
	r.expect(check, s.chooser == "exim" && s.eximUnknown == "" && s.strictExim, "configured again, Exim is Exim")
	s2Sh("rm -f /var/tmp/exim4-daemon-light_*.deb")
}

// installRefused is fix round 1's S1 check: what apt's swap to Postfix left
// of Exim (rc packages, /etc/exim4) refuses the install before apt.
func (r *s2Run) installRefused(check, label string) {
	svc := *core.GetManagedServiceByID("exim")
	svc.InstallDisabledReason = ""
	packages := func() string {
		return s2OneLine(s2Sh(`dpkg-query -W -f='${db:Status-Abbrev}${Package}=${Version} ' 'exim4*' postfix 2>/dev/null; wc -l < /var/log/apt/history.log`))
	}
	before := packages()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var resp InstallServiceResponse
	err := r.agent.installServiceWith(ctx, &InstallServiceRequest{ID: "exim"}, &svc, nil, "", "", &resp)
	after := packages()
	r.note(check, "%s: Agent install step: err %v installed %t code %q error %q; dpkg and apt history before %s, after %s", label, err, resp.Installed, resp.ErrorCode, resp.Error, before, after)
	if label == "Postfix installed" {
		r.expect(check, err == nil && !resp.Installed && resp.Error != "" && before == after, "%s: the install refuses before apt and nothing changed", label)
		return
	}
	r.expect(check, err == nil && !resp.Installed && resp.ErrorCode == errCodeInstallEarlierExim && before == after &&
		strings.Contains(resp.Error, "sudo apt-get purge exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy") && strings.Contains(resp.Error, "Who acts"),
		"%s: the install refuses before apt, says who acts and the purge command, and nothing changed", label)
}
