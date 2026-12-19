package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Fix round 4 of D-055's Apache site writer (reviews 3A and 3B).

// systemctlCalls are the runner's systemctl commands of any kind.
func systemctlCalls(calls []string) []string {
	var out []string
	for _, call := range calls {
		if strings.HasPrefix(call, "systemctl ") {
			out = append(out, call)
		}
	}
	return out
}

// apacheRefusalTexts are the refusals of this lane that name a next action,
// each produced by its own path.
func apacheRefusalTexts(t *testing.T) map[string]string {
	t.Helper()
	texts := map[string]string{}
	refusal := func(name string, err error) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s: no refusal", name)
		}
		texts[name] = err.Error()
	}

	// NOT_TAKEN_OVER: no record, no CelikPanel setup.
	setup := newApacheTestSetup(t)
	if err := forgetApacheInstallRecord(); err != nil {
		t.Fatal(err)
	}
	_, err := setup.ensure()
	refusal(transport.ApacheReadyNotTakenOver, err)
	// OWN_FILE_CHANGED.
	if err := os.WriteFile(filepath.Join(setup.env.root, "conf-available", apacheReadyConfName), []byte("ServerTokens Full\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = setup.ensure()
	refusal(transport.ApacheReadyOwnFileChanged, err)

	// NOT_THE_PACKAGES_STATE: the job installed it, an owner's module is on.
	setup = newApacheTestSetup(t)
	if err := os.Symlink("../mods-available/info.load", filepath.Join(setup.env.root, "mods-enabled", "info.load")); err != nil {
		t.Fatal(err)
	}
	_, err = setup.ensure()
	refusal(transport.ApacheReadyNotThePackagesState, err)

	// INSTALLED_AGAIN, then INSTALL_INTERRUPTED.
	setup = newApacheTestSetup(t)
	reinstallPackage(t)
	_, err = setup.ensure()
	refusal(transport.ApacheReadyInstalledAgain, err)
	if err := beginApacheInstallRecord("job-2"); err != nil {
		t.Fatal(err)
	}
	_, err = setup.ensure()
	refusal(transport.ApacheReadyInstallInterrupted, err)

	// CelikPanel's names without its setup (leftovers after a hand purge).
	setup = newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.env.root = writeApacheStockTree(t)
	setup.runner.conffiles = apacheConffilesOf(t, setup.env.root)
	_, err = setup.ensure()
	refusal(transport.ApacheReadyNotTakenOver+" (leftovers)", err)

	// PACKAGE_UNFINISHED.
	_, err = apachePackageStateAt(context.Background(), (&fakeApacheRunner{status: "install ok unpacked\n"}).run)
	refusal(transport.ApacheInstallPackageUnfinished, err)

	// The unsupported system, the site's record on an unsupported system,
	// and a setting Apache's writer does not write.
	texts[transport.SiteWebServerNotSupported+" (readiness)"] = apacheUnsupportedRefusal
	texts[transport.SiteWebServerNotSupported+" (site)"] = (&webServerChoiceError{Code: transport.SiteWebServerNotSupported, WebServer: webServerApache,
		Detail: "and CelikPanel writes Apache's sites on Debian 13 and Ubuntu 26.04 only"}).Error()
	texts[transport.SiteWebServerFeatureRefused] = (&services.WebServerFeatureRefusedError{Server: "apache", Feature: "a feature"}).Error()
	return texts
}

// Review 3A, M1: Nginx cannot be installed while any Apache is installed
// (core.SeatTakenBy). No refusal offers Nginx beside an installed Apache:
// one that names Nginx also says it cannot be installed beside an Apache and
// that the Apache is removed first.
func TestApacheRefusalsNeverOfferNginxBesideAnInstalledApache(t *testing.T) {
	for name, text := range apacheRefusalTexts(t) {
		for _, stale := range []string{"serve CelikPanel's sites with Nginx", "keep the site on Nginx", "keep this site on Nginx",
			"serve this server's sites with Nginx"} {
			if strings.Contains(text, stale) {
				t.Fatalf("%s still offers %q: %s", name, stale, text)
			}
		}
		if !strings.Contains(text, "Nginx") {
			continue
		}
		if !strings.Contains(text, apacheNginxNotBeside) {
			t.Fatalf("%s names Nginx without saying it cannot be installed beside an Apache: %s", name, text)
		}
		lower := strings.ToLower(text)
		if !strings.Contains(lower, "remove") && !strings.Contains(lower, "removing") && !strings.Contains(lower, "purge") {
			t.Fatalf("%s names Nginx without the Apache's removal first: %s", name, text)
		}
		if strings.Contains(text, "with Nginx") && !strings.Contains(text, apacheNginxNotBeside) {
			t.Fatalf("%s: %s", name, text)
		}
	}
	// And in the sources: a text with "with Nginx" says on its own line that
	// Nginx cannot be installed beside an Apache.
	files, err := filepath.Glob("apache*.go")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, "web_server.go", "install_rpc.go", filepath.Join("..", "..", "internal", "services", "site_file_engine.go"))
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "with Nginx") && !strings.Contains(line, apacheNginxNotBeside) {
				t.Fatalf("%s:%d offers Nginx beside an Apache: %s", file, n+1, strings.TrimSpace(line))
			}
		}
	}
}

// Review 3A, M2: an owner's Apache that is stopped and disabled. The install
// step asks readiness's authority by reads only; the refusal ends the job
// with its code, and no systemctl command of any kind runs: nothing
// installed, enabled, started or recorded.
func TestApacheInstallStepLeavesAStoppedDisabledOwnersApacheAlone(t *testing.T) {
	setup := newApacheTestSetup(t)
	if err := forgetApacheInstallRecord(); err != nil {
		t.Fatal(err)
	}
	setup.runner.active, setup.runner.enabled = "inactive", "disabled"
	before := setup.state(t)
	begun, installed, err := apacheInstallStepBefore(context.Background(), setup.env, setup.runner.run, "job-9")
	if begun || !installed || err == nil {
		t.Fatalf("begun %v installed %v err %v", begun, installed, err)
	}
	var resp InstallServiceResponse
	apacheInstallRefused(err, &resp)
	if resp.ErrorCode != transport.ApacheReadyNotTakenOver || !strings.HasPrefix(resp.Error, transport.ApacheReadyNotTakenOver+": ") ||
		resp.Installed || strings.Contains(resp.Detail, "verified and repaired") {
		t.Fatalf("the job's answer: %+v", resp)
	}
	if calls := systemctlCalls(setup.runner.calls); len(calls) != 0 {
		t.Fatalf("the install step ran systemctl: %v", calls)
	}
	if !reflect.DeepEqual(setup.runner.calls, []string{apacheStatusCall}) {
		t.Fatalf("reads only, dpkg's words: %v", setup.runner.calls)
	}
	if !apacheInstallRecordGone(t) || !reflect.DeepEqual(setup.state(t), before) {
		t.Fatal("nothing is recorded or changed")
	}
	if !apacheInstallLeavesUnitAsFound(webServerApache, true) || apacheInstallLeavesUnitAsFound(webServerApache, false) ||
		apacheInstallLeavesUnitAsFound(webServerNginx, true) {
		t.Fatal("only an Apache that was there keeps its unit as found")
	}
}

// Review 3A, M2, the question asked: an Apache CelikPanel set up, stopped and
// disabled by its administrator. The install step passes (its authority
// holds) and touches no unit; the repair starts and enables it, and its
// answer says so.
func TestApacheRepairStartsAndEnablesAStoppedCelikPanelApacheAndSaysSo(t *testing.T) {
	setup := newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	setup.runner.active, setup.runner.enabled = "inactive", "disabled"
	begun, installed, err := apacheInstallStepBefore(context.Background(), setup.env, setup.runner.run, "job-10")
	if err != nil || begun || !installed || len(systemctlCalls(setup.runner.calls)) != 0 {
		t.Fatalf("the install step: begun %v installed %v err %v calls %v", begun, installed, err, setup.runner.calls)
	}
	setup.runner.calls = nil
	setup.proof.calls = 0
	setup.proof.results = []error{errors.New("Apache's pid file could not be read: no such file"), nil}
	changes, err := setup.ensure()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"systemctl restart apache2", "systemctl enable apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("mutations %v, want %v", setup.runner.mutations(), want)
	}
	if len(changes) != 2 || !strings.Contains(changes[0], "Apache was not running (systemd said inactive); the repair started it, in its protected view") ||
		changes[1] != "Apache enabled at boot (it was disabled; `systemctl disable apache2` undoes it, and a later repair enables it again)" {
		t.Fatalf("the answer must say Apache was started and enabled: %v", changes)
	}
	// A start-at-boot word CelikPanel does not enable from: told, not changed.
	setup.runner.calls = nil
	setup.runner.active, setup.runner.enabled = "active", "static"
	setup.proof.results = nil
	if _, err := setup.ensure(); err == nil || !strings.Contains(err.Error(), "whether it starts at boot is not known") ||
		!strings.Contains(err.Error(), "Who acts: the server's administrator") || len(setup.runner.mutations()) != 0 {
		t.Fatalf("an unknown word: %v %v", err, setup.runner.calls)
	}
}

// Review 3A, S2: a failed package install that left apache2 absent leaves
// no begun record; one that left the package in some state keeps it; a
// removal that fails is said.
func TestApacheFailedInstallForgetsTheBegunRecord(t *testing.T) {
	useApacheInstallRecordAt(t)
	runner := &fakeApacheRunner{}
	if begun, _, err := apacheInstallStepBegin(context.Background(), runner.run, "job-1"); err != nil || !begun {
		t.Fatalf("%v %v", begun, err)
	}
	if note := apacheAfterFailedInstall(context.Background(), runner.run); note != "" || !apacheInstallRecordGone(t) {
		t.Fatalf("absent after the failure: the record goes (%q)", note)
	}
	// The package is there in some state: the record stays.
	if err := beginApacheInstallRecord("job-2"); err != nil {
		t.Fatal(err)
	}
	runner.status = "install ok unpacked\n"
	if note := apacheAfterFailedInstall(context.Background(), runner.run); note != "" || apacheInstallRecordGone(t) {
		t.Fatalf("a package in some state keeps the record (%q)", note)
	}
	// The removal fails: said, with the path.
	runner.status = ""
	old := apacheInstallRecordRemove
	apacheInstallRecordRemove = func(string) error { return errors.New("read-only file system") }
	t.Cleanup(func() { apacheInstallRecordRemove = old })
	note := apacheAfterFailedInstall(context.Background(), runner.run)
	if !strings.Contains(note, apacheInstallRecordPath()) || !strings.Contains(note, "could not be removed: read-only file system") ||
		!strings.Contains(note, "the next install of Apache replaces it") {
		t.Fatalf("a failed removal is said: %q", note)
	}
}

// Review 3A, S2: INSTALL_INTERRUPTED and INSTALLED_AGAIN say that an Apache
// that is now the owner's can stay his, with the true consequence.
func TestApacheInterruptedAndInstalledAgainSayKeepingItIsPossible(t *testing.T) {
	texts := apacheRefusalTexts(t)
	for _, code := range []string{transport.ApacheReadyInstallInterrupted, transport.ApacheReadyInstalledAgain} {
		text := texts[code]
		for _, part := range []string{"Next: remove Apache in Components", "or, if this Apache is now yours (you installed it yourself), keep this Apache as your own: " +
			"CelikPanel then serves no websites on this server", apacheNginxNotBeside} {
			if !strings.Contains(text, part) {
				t.Fatalf("%s lacks %q: %s", code, part, text)
			}
		}
	}
}

// Review 3A, S3: after a purge by hand the drop-in (outside /etc/apache2)
// stays with CelikPanel's exact text; the owner installs Apache himself.
// That is CelikPanel's name without CelikPanel's setup: refused, the
// leftover named with how to remove it, nothing changed, in readiness and in
// the install step.
func TestApacheHandPurgeLeftoversAreNotCelikPanelsSetup(t *testing.T) {
	setup := newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	dropIn := filepath.Join(setup.env.dropInDir, apacheLinkViewDropInName)
	if _, err := os.Stat(dropIn); err != nil {
		t.Fatalf("the drop-in is there after readiness: %v", err)
	}
	// apt-get purge apache2 by hand, then apt-get install apache2 by hand.
	setup.env.root = writeApacheStockTree(t)
	setup.runner.conffiles = apacheConffilesOf(t, setup.env.root)
	setup.runner.calls = nil
	setup.proof.calls = 0
	before := setup.state(t)
	_, err := setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyNotTakenOver+": ") {
		t.Fatalf("want %s, got %v", transport.ApacheReadyNotTakenOver, err)
	}
	for _, part := range []string{"CelikPanel has no record that it installed this Apache", dropIn + " carry CelikPanel's text but may be left from an earlier setup",
		"CelikPanel's own configuration " + apacheReadyConfName + " with an enabled link of CelikPanel's is not there",
		"remove them only after this Apache was removed or stopped, in that order", "then `systemctl daemon-reload`",
		"an Apache started without these files serves the sites' folder outside that view", "Who acts: the server's administrator"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, err)
		}
	}
	apacheW1Wording(t, err.Error())
	if len(setup.runner.mutations()) != 0 || setup.proof.calls != 0 || !reflect.DeepEqual(setup.state(t), before) {
		t.Fatalf("something ran or changed: %v (proofs %d)", setup.runner.calls, setup.proof.calls)
	}
	setup.runner.calls = nil
	if _, _, err := apacheInstallStepBefore(context.Background(), setup.env, setup.runner.run, "job-3"); err == nil ||
		!strings.HasPrefix(err.Error(), transport.ApacheReadyNotTakenOver+": ") || len(systemctlCalls(setup.runner.calls)) != 0 {
		t.Fatalf("the install step: %v %v", err, setup.runner.calls)
	}
	// CelikPanel's configuration alone, with neither of CelikPanel's links,
	// is not its setup either (fix round 5 keeps this closed).
	if err := os.WriteFile(filepath.Join(setup.env.root, "conf-available", apacheReadyConfName), []byte(apacheReadyConf), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyNotTakenOver+": ") {
		t.Fatalf("a configuration without its link: %v", err)
	}
	apacheW1Wording(t, err.Error())
}

// apacheW1Wording pins review 3A round 5, W1: CelikPanel's files without
// either of its links can be CelikPanel's own Apache with sites after root
// turned off both configurations. The refusal does not say where this Apache
// came from, offers turning the configuration on again first, makes "serves
// no websites" depend on keeping this Apache, and names the leftovers' order
// only after that.
func apacheW1Wording(t *testing.T, text string) {
	t.Helper()
	first := "Next: if CelikPanel set this Apache up and you turned off its configurations, run `a2enconf zz-celikpanel` and repair Apache " +
		"from Components: the repair puts the rest back. Otherwise, either keep this Apache as your own (if you keep it, CelikPanel serves " +
		"no websites on this server, because one web server holds the web ports and " + apacheNginxNotBeside + "); or, to let CelikPanel serve sites here"
	for _, part := range []string{"an Apache that may have been on the server before (or installed by hand) is not taken over", first,
		". If the files named here are leftovers, remove them only after this Apache was removed or stopped, in that order"} {
		if !strings.Contains(text, part) {
			t.Fatalf("the refusal lacks %q: %s", part, text)
		}
	}
	for _, stale := range []string{"an Apache that was on the server before", "CelikPanel then serves no websites", "The files named here are leftovers"} {
		if strings.Contains(text, stale) {
			t.Fatalf("the refusal still says %q: %s", stale, text)
		}
	}
	if strings.Index(text, "a2enconf zz-celikpanel") > strings.Index(text, "keep this Apache as your own") ||
		strings.Index(text, "keep this Apache as your own") > strings.Index(text, "remove them only after") {
		t.Fatalf("the order must be: turn it on again, keep it as yours, then the leftovers: %s", text)
	}
}

// Review 3A, S5: readiness finished but its record outlived it (the removal
// failed after the proof). The owner turns a package default on again. The
// next readiness reads CelikPanel's whole setup first: a repair, refused as
// a repair is, nothing turned off; never a fresh install.
func TestApacheLeftoverCompleteRecordMakesARepairNotAFreshInstall(t *testing.T) {
	setup := newApacheTestSetup(t)
	old := apacheInstallRecordRemove
	apacheInstallRecordRemove = func(string) error { return errors.New("read-only file system") }
	_, err := setup.ensure()
	apacheInstallRecordRemove = old
	if err == nil || !strings.Contains(err.Error(), "could not be removed") {
		t.Fatalf("the forget fails after the proof: %v", err)
	}
	if record, _ := readApacheInstallRecord(); !record.present || record.identity == "" {
		t.Fatalf("the complete record stays: %+v", record)
	}
	root := setup.env.root
	for _, name := range []string{"status.load", "status.conf"} {
		if err := os.Symlink("../mods-available/"+name, filepath.Join(root, "mods-enabled", name)); err != nil {
			t.Fatal(err)
		}
	}
	setup.runner.calls = nil
	before := setup.state(t)
	_, err = setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyRepairWouldTurnOff+": ") || !strings.Contains(err.Error(), "module status") {
		t.Fatalf("want a repair's refusal (%s), got %v", transport.ApacheReadyRepairWouldTurnOff, err)
	}
	if len(setup.runner.mutations()) != 0 || !reflect.DeepEqual(setup.state(t), before) {
		t.Fatalf("something was turned off or changed: %v", setup.runner.calls)
	}
	if _, err := os.Lstat(filepath.Join(root, "mods-enabled", "status.load")); err != nil {
		t.Fatal("status stays on")
	}
	// The owner turns it off again: the repair succeeds and the record goes.
	for _, name := range []string{"status.load", "status.conf"} {
		if err := os.Remove(filepath.Join(root, "mods-enabled", name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := setup.ensure(); err != nil || !apacheInstallRecordGone(t) {
		t.Fatalf("the repair: %v", err)
	}
}

// Review 3A, S4: the lane's commands run with LC_ALL=C. Measured on Debian
// 13 (dpkg 1.22.22) on 19 December 2026, for an absent package, as a
// service of systemd: with the system locale tr_TR.UTF-8 (/etc/locale.conf,
// systemd re-executed) "dpkg-query: apache2 ile eşleşen bir paket
// bulunamadı" (exit 1); with LANG=de_DE.UTF-8 in the service's environment
// "dpkg-query: Kein Paket gefunden, das auf apache2 passt" (exit 1); with
// LC_ALL=C, also with LANGUAGE=tr: "dpkg-query: no packages found matching
// apache2". Without LC_ALL=C a translated answer is not read as absent: a
// read failure, never a guess.
func TestApacheLaneReadsDpkgInTheCLocale(t *testing.T) {
	env := apacheLaneEnv([]string{"PATH=/usr/bin", "LANG=de_DE.UTF-8", "LC_ALL=de_DE.UTF-8", "LANGUAGE=tr", "LC_MESSAGES=tr_TR.UTF-8"})
	count := 0
	for _, entry := range env {
		if strings.HasPrefix(entry, "LANGUAGE=") || (strings.HasPrefix(entry, "LC_ALL=") && entry != "LC_ALL=C") {
			t.Fatalf("a locale choice stays: %v", env)
		}
		if entry == "LC_ALL=C" {
			count++
		}
	}
	if count != 1 || !reflect.DeepEqual(env[:3], []string{"PATH=/usr/bin", "LANG=de_DE.UTF-8", "LC_MESSAGES=tr_TR.UTF-8"}) {
		t.Fatalf("env %v", env)
	}
	for _, measured := range []string{"dpkg-query: apache2 ile eşleşen bir paket bulunamadı\n", "dpkg-query: Kein Paket gefunden, das auf apache2 passt\n"} {
		run := func(context.Context, string, ...string) ([]byte, error) {
			return []byte(measured), errors.New("exit status 1")
		}
		if _, err := apachePackageStateAt(context.Background(), run); err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyReadFailed+": ") {
			t.Fatalf("a translated answer is a read failure: %q %v", measured, err)
		}
	}
	if state, err := apachePackageStateAt(context.Background(), (&fakeApacheRunner{}).run); err != nil || state != apachePackageAbsent {
		t.Fatalf("the C locale's answer is absent: %v %v", state, err)
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no sh")
	}
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	t.Setenv("LANGUAGE", "tr")
	out, err := apacheHostRunner(context.Background(), "sh", "-c", `printf '%s|%s' "$LC_ALL" "${LANGUAGE-unset}"`)
	if err != nil || string(out) != "C|unset" {
		t.Fatalf("the lane's runner: %q %v", out, err)
	}
}

// Fix round 5 (review 3A round 4, SF2): a start-at-boot step that fails
// after readiness changed something keeps those changes in its answer, for
// the job's result and the audit row (EnsureApacheReady passes them on).
func TestApacheReadinessKeepsItsChangesWhenTheStartAtBootFails(t *testing.T) {
	setup := newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(setup.env.root, "mods-enabled", "headers.load")); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	setup.runner.active, setup.runner.enabled = "active", "static"
	changes, err := setup.ensure()
	if err == nil || !strings.Contains(err.Error(), "whether it starts at boot is not known") {
		t.Fatalf("want the start-at-boot answer, got %v", err)
	}
	if !contains(changes, "module headers on") || !contains(changes, "Apache restarted, and shown running in its protected view") {
		t.Fatalf("the changes made must stay in the answer: %v", changes)
	}
}
