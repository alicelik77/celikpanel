package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-055 slice S2: the chooser, Exim's catalogue sets, its start guard, its
// verified actions and its removal set.

func TestSMTPServerChooser(t *testing.T) {
	present := func(string) bool { return true }
	absent := func(string) bool { return false }
	pkgs := func(names ...string) func() (map[string]struct{}, error) {
		return func() (map[string]struct{}, error) {
			set := map[string]struct{}{}
			for _, name := range names {
				set[name] = struct{}{}
			}
			return set, nil
		}
	}
	for _, test := range []struct {
		name          string
		probe         smtpServerProbe
		want          string
		postfix, exim bool
	}{
		{"postfix", smtpServerProbe{family: "apt", postconf: func() bool { return true }, packages: pkgs("postfix"), program: absent}, "postfix", true, false},
		{"exim heavy", smtpServerProbe{family: "apt", postconf: func() bool { return false }, packages: pkgs("exim4-base", "exim4-config", "exim4-daemon-heavy"), program: present}, "exim", false, true},
		{"exim light", smtpServerProbe{family: "apt", postconf: func() bool { return false }, packages: pkgs("exim4-base", "exim4-config", "exim4-daemon-light"), program: present}, "exim", false, true},
		{"both absent", smtpServerProbe{family: "apt", postconf: func() bool { return false }, packages: pkgs(), program: absent}, "", false, false},
		// apt's swap for a Postfix installed by hand leaves the three Exim
		// packages in "rc": not fully installed, so not in the strict view,
		// and exim4-base's init script makes systemd generate exim4.service.
		{"removed, not purged", smtpServerProbe{family: "apt", postconf: func() bool { return false }, packages: pkgs(), program: absent}, "", false, false},
		{"daemon package without its program", smtpServerProbe{family: "apt", postconf: func() bool { return false }, packages: pkgs("exim4-daemon-heavy"), program: absent}, "", false, false},
		{"both present", smtpServerProbe{family: "apt", postconf: func() bool { return true }, packages: pkgs("postfix", "exim4-daemon-heavy"), program: present}, "postfix", true, true},
		{"arch keeps the unit answer", smtpServerProbe{family: "pacman", postconf: func() bool { return false }, eximUnit: func() bool { return true }}, "exim", false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			reading, err := readSMTPServer(test.probe)
			if err != nil {
				t.Fatal(err)
			}
			if reading.installed() != test.want || reading.postfix != test.postfix || reading.exim != test.exim {
				t.Fatalf("reading = %+v (%q), want %q postfix=%t exim=%t", reading, reading.installed(), test.want, test.postfix, test.exim)
			}
		})
	}
	unreadable := smtpServerProbe{family: "apt", postconf: func() bool { return false },
		packages: func() (map[string]struct{}, error) { return nil, errors.New("dpkg-query failed") }, program: present}
	if _, err := readSMTPServer(unreadable); err == nil {
		t.Fatal("an unreadable package database was read as no Exim")
	}
	if _, err := readSMTPServer(smtpServerProbe{family: "apt"}); err == nil {
		t.Fatal("no package reader was read as no Exim")
	}
}

func TestSMTPServerChooserReadsTheSharedPackageInventory(t *testing.T) {
	stubInventory(t, func([]string) ([]byte, error) { return nil, errors.New("no systemctl here") })
	oldQuery := packageVersionQuery
	t.Cleanup(func() { packageVersionQuery = oldQuery })
	// Measured on Debian 13 after `apt-get install postfix` over Exim: the
	// three Exim packages stay "rc" (deinstall ok config-files).
	rows := map[string]string{
		"swap": "exim4-base\texim4-base\trc \t4.98.2-1+deb13u7\tdeinstall ok config-files\n" +
			"exim4-config\texim4-config\trc \t4.98.2-1+deb13u7\tdeinstall ok config-files\n" +
			"exim4-daemon-heavy\texim4-daemon-heavy\trc \t4.98.2-1+deb13u7\tdeinstall ok config-files\n" +
			"postfix\tpostfix\tii \t3.10.13-0+deb13u1\tinstall ok installed\n",
		"heavy": "exim4-base\texim4-base\tii \t4.98.2-1+deb13u7\tinstall ok installed\n" +
			"exim4-daemon-heavy\texim4-daemon-heavy\tii \t4.98.2-1+deb13u7\tinstall ok installed\n",
		"light": "exim4-daemon-light\texim4-daemon-light\tii \t4.98.2-1+deb13u7\tinstall ok installed\n",
		// A half-configured daemon is not Exim installed.
		"half": "exim4-daemon-heavy\texim4-daemon-heavy\tiF \t4.98.2-1+deb13u7\tinstall ok half-configured\n",
	}
	for name, want := range map[string]bool{"swap": false, "heavy": true, "light": true, "half": false} {
		packageInventoryCache.reset()
		output := rows[name]
		packageVersionQuery = func(context.Context, string, ...string) ([]byte, error) { return []byte(output), nil }
		packages, err := newStrictServiceStateProbe(testInventoryProfile).InstalledPackages("apt")
		if err != nil {
			t.Fatal(err)
		}
		if got := eximInstalledFrom(packages, func(path string) bool { return path == eximProgram }); got != want {
			t.Fatalf("%s: exim installed = %t, want %t (packages %v)", name, got, want, packages)
		}
	}
}

func TestEximCatalogueSetsOnApt(t *testing.T) {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	if exim == nil {
		t.Fatal("no exim entry")
	}
	if !reflect.DeepEqual(exim.Packages["apt"], []string{"exim4-daemon-heavy"}) {
		t.Fatalf("apt install packages = %v", exim.Packages["apt"])
	}
	if !reflect.DeepEqual(exim.RemovalPackages["apt"], []string{"exim4-base", "exim4-config", "exim4-daemon-light", "exim4-daemon-heavy"}) || !exim.RemovalPurge {
		t.Fatalf("apt removal = %v purge %t", exim.RemovalPackages["apt"], exim.RemovalPurge)
	}
	if !reflect.DeepEqual(exim.Packages["pacman"], []string{"exim"}) || !reflect.DeepEqual(exim.RemovalPackages["pacman"], []string{"exim"}) {
		t.Fatalf("arch changed: %v %v", exim.Packages["pacman"], exim.RemovalPackages["pacman"])
	}
	if !eximRecognisedByPackage(exim, "apt") || eximRecognisedByPackage(exim, "pacman") {
		t.Fatal("Exim's presence on apt is the package rule, on Arch the unit")
	}
	// The row stays closed.
	if reason := core.ManagedServiceInstallDisabledReason(exim, "apt"); reason == "" {
		t.Fatal("the Exim row was opened")
	}
	if got := core.OwnerRemovalCommand(exim, "apt"); got != "apt-get purge exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy" {
		t.Fatalf("owner removal command = %q", got)
	}
}

func TestEximRemovalNamesOnlyTheInstalledMembers(t *testing.T) {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	for name, test := range map[string]struct {
		installed map[string]bool
		want      []string
	}{
		"heavy":   {map[string]bool{"exim4-base": true, "exim4-config": true, "exim4-daemon-heavy": true}, []string{"exim4-base", "exim4-config", "exim4-daemon-heavy"}},
		"light":   {map[string]bool{"exim4-base": true, "exim4-config": true, "exim4-daemon-light": true}, []string{"exim4-base", "exim4-config", "exim4-daemon-light"}},
		"nothing": {map[string]bool{}, nil},
	} {
		installed := test.installed
		ops := serviceUninstallOps{
			detectPackageFamily: func() string { return "apt" },
			packageInstalled:    func(pkg string) bool { return installed[pkg] },
			unitExists:          func(unit string) bool { return unit == "exim4" },
			unitsMatching:       func(string) []string { return nil },
		}
		work, refusal := planServiceRemovalWork(exim, "", ops)
		if test.want == nil {
			if refusal == "" {
				t.Fatalf("%s: nothing installed and no refusal: %+v", name, work)
			}
			continue
		}
		if refusal != "" {
			t.Fatalf("%s: refusal %q", name, refusal)
		}
		if !reflect.DeepEqual(work.request.Packages, test.want) || !reflect.DeepEqual(work.units, []string{"exim4"}) {
			t.Fatalf("%s: packages %v units %v", name, work.request.Packages, work.units)
		}
	}
	if !reflect.DeepEqual(componentOwnDirs["exim"], []string{"exim4"}) || !writtenByScripts("/etc/exim4", "/etc/exim4/update-exim4.conf.conf") {
		t.Fatal("Exim's own folder or its postinst-written file is not known to the removal")
	}
	if writtenByScripts("/etc/exim4", "/etc/exim4/exim4.conf.localmacros") {
		t.Fatal("an owner's macro file was treated as written by the package")
	}
}

func TestServicesScanDropsALeftoverEximUnit(t *testing.T) {
	services := []core.Service{{Name: "exim4", Status: "inactive (dead)"}, {Name: "postfix", Status: "active (running)"}}
	names := func(list []core.Service) string {
		var out []string
		for _, s := range list {
			out = append(out, s.Name)
		}
		return strings.Join(out, ",")
	}
	reads := 0
	reader := func(family string, reading smtpServerReading, err error) func() (string, smtpServerReading, error) {
		return func() (string, smtpServerReading, error) { reads++; return family, reading, err }
	}
	if got := names(dropLeftoverEximUnits(services, reader("apt", smtpServerReading{postfix: true}, nil))); got != "postfix" {
		t.Fatalf("left over after apt's swap: %s", got)
	}
	if got := names(dropLeftoverEximUnits(services, reader("apt", smtpServerReading{exim: true}, nil))); got != "exim4,postfix" {
		t.Fatalf("installed Exim dropped: %s", got)
	}
	if got := names(dropLeftoverEximUnits(services, reader("apt", smtpServerReading{}, errors.New("dpkg-query failed")))); got != "exim4,postfix" {
		t.Fatalf("an unread package database dropped the unit: %s", got)
	}
	if got := names(dropLeftoverEximUnits([]core.Service{{Name: "exim", Status: "inactive (dead)"}}, reader("pacman", smtpServerReading{}, nil))); got != "exim" {
		t.Fatalf("Arch changed: %s", got)
	}
	reads = 0
	if got := names(dropLeftoverEximUnits(services[1:], reader("apt", smtpServerReading{}, nil))); got != "postfix" || reads != 0 {
		t.Fatalf("the host was read with no Exim unit listed: %s reads %d", got, reads)
	}
}

func TestEximStartGuardHoldsOnlyItsDaemon(t *testing.T) {
	if !reflect.DeepEqual(packageStartGuardUnits["exim"], []string{"exim4.service"}) {
		t.Fatalf("exim guard units = %v", packageStartGuardUnits["exim"])
	}
	if !packageStartGuardApplies("exim", "apt") || packageStartGuardApplies("exim", "pacman") {
		t.Fatal("the guard applies on apt only")
	}
	if !serviceStartsAfterPanelSetup("exim") {
		t.Fatal("Exim is enabled without a start and started by the install step's own verified start")
	}
}

// fakeEximHost is Debian's exim4.service as the verified actions see it.
type fakeEximHost struct {
	calls []string

	checkOutput    string // non-empty: `exim4 -bV` exits 1 printing this
	checkCannotRun bool   // `exim4 -bV` cannot be executed
	showFails      bool   // `systemctl show` cannot be run
	notLoaded      bool   // exim4.service is not loaded

	active  bool
	pid     int
	nextPID int
	result  string

	startOutput  string // non-empty: `systemctl start|restart` exits 1 printing this
	startDies    bool   // the job succeeds and the unit ends failed
	restartSame  bool   // the restart leaves the same main process
	reloadOutput string // non-empty: `systemctl reload` exits 1
	stopLeaves   bool   // `systemctl stop` exits 0, the daemon keeps running
	comm         string // the main process's program ("" = exim4)

	config     string   // `exim4 -bP local_interfaces daemon_smtp_ports`
	listeners  []string // what the daemon holds (nil = the default loopback pair)
	listenFail bool     // its sockets cannot be read
}

func (h *fakeEximHost) run(name string, args ...string) ([]byte, error) {
	call := name + " " + strings.Join(args, " ")
	h.calls = append(h.calls, call)
	switch {
	case call == "exim4 -bV":
		if h.checkCannotRun {
			return nil, errors.New(`exec: "exim4": executable file not found in $PATH`)
		}
		if h.checkOutput != "" {
			return []byte(h.checkOutput + "\n"), fakeExit{"exit status 1"}
		}
		return []byte("Exim version 4.98.2 #2 built 01-Oct-2025\nConfiguration file is /var/lib/exim4/config.autogenerated\n"), nil
	case call == "exim4 -bP local_interfaces daemon_smtp_ports":
		if h.config != "" {
			return []byte(h.config), nil
		}
		return []byte("local_interfaces = <; 127.0.0.1 ; ::1\ndaemon_smtp_ports = smtp\n"), nil
	case strings.HasPrefix(call, "systemctl show exim4.service"):
		if h.showFails {
			return nil, errors.New("systemctl: signal: killed")
		}
		load := "loaded"
		if h.notLoaded {
			load = "not-found"
		}
		state, sub, pid := "inactive", "dead", 0
		if h.active {
			state, sub, pid = "active", "running", h.pid
		} else if h.result != "" && h.result != "success" {
			state, sub = "failed", "failed"
		}
		result := h.result
		if result == "" {
			result = "success"
		}
		return []byte("LoadState=" + load + "\nActiveState=" + state + "\nSubState=" + sub + "\nResult=" + result + "\nMainPID=" + strconv.Itoa(pid) + "\n"), nil
	case call == "systemctl start exim4" || call == "systemctl restart exim4":
		if h.startOutput != "" {
			h.active, h.result = false, "exit-code"
			return []byte(h.startOutput + "\n"), fakeExit{"exit status 1"}
		}
		if h.startDies {
			h.active, h.result = false, "exit-code"
			return nil, nil
		}
		if call == "systemctl restart exim4" && h.active && h.restartSame {
			return nil, nil
		}
		h.nextPID++
		h.active, h.pid, h.result = true, h.nextPID, "success"
		return nil, nil
	case call == "systemctl reload exim4":
		if h.reloadOutput != "" {
			return []byte(h.reloadOutput + "\n"), fakeExit{"exit status 1"}
		}
		return nil, nil
	case call == "systemctl stop exim4":
		if !h.stopLeaves {
			h.active = false
		}
		return nil, nil
	}
	return nil, errors.New("unexpected command: " + call)
}

func newFakeEximHost(t *testing.T, h *fakeEximHost) *fakeEximHost {
	t.Helper()
	if h.nextPID == 0 {
		h.nextPID = 4000
	}
	oldSleep, oldRead, oldExited, oldListeners := mailServiceSleep, mailServiceReadFile, mailServiceExited, eximProcessListeners
	t.Cleanup(func() {
		mailServiceSleep, mailServiceReadFile, mailServiceExited, eximProcessListeners = oldSleep, oldRead, oldExited, oldListeners
	})
	mailServiceSleep = func(time.Duration) {}
	mailServiceReadFile = func(path string) ([]byte, error) {
		if h.active && path == "/proc/"+strconv.Itoa(h.pid)+"/comm" {
			comm := h.comm
			if comm == "" {
				comm = "exim4"
			}
			return []byte(comm + "\n"), nil
		}
		if strings.HasPrefix(path, "/proc/") {
			return nil, fs.ErrNotExist
		}
		return nil, errors.New("unexpected file: " + path)
	}
	mailServiceExited = func(err error) bool {
		var exit fakeExit
		return errors.As(err, &exit)
	}
	eximProcessListeners = func(pid int) ([]string, error) {
		if h.listenFail {
			return nil, errors.New("open /proc/" + strconv.Itoa(pid) + "/fd: permission denied")
		}
		if h.listeners != nil {
			return h.listeners, nil
		}
		return []string{"127.0.0.1:25", "[::1]:25"}, nil
	}
	return h
}

func eximCallIndex(calls []string, want string) int {
	for i, call := range calls {
		if call == want {
			return i
		}
	}
	return -1
}

func TestEximVerifiedStart(t *testing.T) {
	host := newFakeEximHost(t, &fakeEximHost{})
	state, held, err := applyEximVerified(host.run, mailServiceStart)
	if err != nil || state != mailServiceStarted || !reflect.DeepEqual(held, []string{"127.0.0.1:25", "[::1]:25"}) {
		t.Fatalf("state %q held %v err %v", state, held, err)
	}
	if check, start := eximCallIndex(host.calls, "exim4 -bV"), eximCallIndex(host.calls, "systemctl start exim4"); check < 0 || start < 0 || check > start {
		t.Fatalf("Exim's check must come before the start: %v", host.calls)
	}
	// Already running: nothing is sent to the unit.
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77})
	if state, _, err := applyEximVerified(host.run, mailServiceStart); err != nil || state != mailServiceRunning || eximCallIndex(host.calls, "systemctl start exim4") >= 0 {
		t.Fatalf("state %q err %v calls %v", state, err, host.calls)
	}
}

func TestEximVerifiedFailures(t *testing.T) {
	for name, test := range map[string]struct {
		host    fakeEximHost
		mode    mailServiceMode
		stage   string
		unknown bool
	}{
		"configuration refused":     {fakeEximHost{checkOutput: "2026-12-19 04:00:00 Exim configuration error in line 12 of /var/lib/exim4/config.autogenerated.tmp:"}, mailServiceStart, mailServiceStageCheck, false},
		"check cannot run":          {fakeEximHost{checkCannotRun: true}, mailServiceStart, mailServiceStageCheck, true},
		"unit unreadable":           {fakeEximHost{showFails: true}, mailServiceStart, mailServiceStageVerify, true},
		"unit not loaded":           {fakeEximHost{notLoaded: true}, mailServiceStart, mailServiceStageVerify, true},
		"start job failed":          {fakeEximHost{startOutput: "Job for exim4.service failed because the control process exited with error code."}, mailServiceStart, mailServiceStageStart, false},
		"start did not last":        {fakeEximHost{startDies: true}, mailServiceStart, mailServiceStageStart, false},
		"main process is not Exim":  {fakeEximHost{comm: "sh"}, mailServiceStart, mailServiceStageStart, false},
		"listens off loopback":      {fakeEximHost{listeners: []string{"0.0.0.0:25", "[::]:25"}}, mailServiceStart, mailServiceStageVerify, false},
		"listens on nothing":        {fakeEximHost{listeners: []string{}}, mailServiceStart, mailServiceStageVerify, false},
		"sockets unreadable":        {fakeEximHost{listenFail: true}, mailServiceStart, mailServiceStageVerify, true},
		"unknown interface item":    {fakeEximHost{config: "local_interfaces = eth0\ndaemon_smtp_ports = smtp\n"}, mailServiceStart, mailServiceStageVerify, true},
		"restart did not reach it":  {fakeEximHost{active: true, pid: 77, restartSame: true}, mailServiceRestart, mailServiceStageStart, false},
		"reload refused by systemd": {fakeEximHost{active: true, pid: 77, reloadOutput: "Job for exim4.service failed."}, mailServiceReload, mailServiceStageReload, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := test.host
			host := newFakeEximHost(t, &h)
			_, _, err := applyEximVerified(host.run, test.mode)
			failure := wantMailServiceError(t, err, test.stage, test.unknown)
			if failure.service != "Exim" {
				t.Fatalf("failure %+v", failure)
			}
			if test.stage == mailServiceStageCheck && (eximCallIndex(host.calls, "systemctl start exim4") >= 0 || eximCallIndex(host.calls, "systemctl restart exim4") >= 0) {
				t.Fatalf("a refused configuration was sent to the unit: %v", host.calls)
			}
		})
	}
}

func TestEximVerifiedRestartReloadStop(t *testing.T) {
	host := newFakeEximHost(t, &fakeEximHost{active: true, pid: 77})
	if state, _, err := applyEximVerified(host.run, mailServiceRestart); err != nil || state != mailServiceRestarted || host.pid == 77 {
		t.Fatalf("restart: %q %v pid %d", state, err, host.pid)
	}
	host = newFakeEximHost(t, &fakeEximHost{})
	if state, _, err := applyEximVerified(host.run, mailServiceRestart); err != nil || state != mailServiceStarted {
		t.Fatalf("restart of a stopped Exim: %q %v", state, err)
	}
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77})
	if state, _, err := applyEximVerified(host.run, mailServiceReload); err != nil || state != mailServiceReloaded || eximCallIndex(host.calls, "systemctl reload exim4") < 0 {
		t.Fatalf("reload: %q %v %v", state, err, host.calls)
	}
	host = newFakeEximHost(t, &fakeEximHost{})
	if state, _, err := applyEximVerified(host.run, mailServiceReload); err != nil || state != mailServiceNotRunning || eximCallIndex(host.calls, "systemctl reload exim4") >= 0 {
		t.Fatalf("reload of a stopped Exim: %q %v %v", state, err, host.calls)
	}
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77})
	if state, err := stopEximVerified(host.run); err != nil || state != mailServiceStopped {
		t.Fatalf("stop: %q %v", state, err)
	}
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77, stopLeaves: true})
	_, err := stopEximVerified(host.run)
	wantMailServiceError(t, err, mailServiceStageStop, false)
	host = newFakeEximHost(t, &fakeEximHost{showFails: true})
	_, err = stopEximVerified(host.run)
	wantMailServiceError(t, err, mailServiceStageVerify, true)
}

func TestServicesPageRoutesExim4ToItsVerification(t *testing.T) {
	host := newFakeEximHost(t, &fakeEximHost{})
	if result := verifiedServiceAction(host.run, "exim", "exim4", "start"); !result.Success || result.Outcome != transport.ServiceActionVerified || result.Applied != mailServiceStarted {
		t.Fatalf("verified: %+v", result)
	}
	host = newFakeEximHost(t, &fakeEximHost{checkOutput: "Exim configuration error in line 3"})
	if result := verifiedServiceAction(host.run, "exim", "exim4", "restart"); result.Success || result.Outcome != transport.ServiceActionFailed || result.Stage != mailServiceStageCheck {
		t.Fatalf("verified failure: %+v", result)
	}
	host = newFakeEximHost(t, &fakeEximHost{listenFail: true})
	if result := verifiedServiceAction(host.run, "exim", "exim4", "start"); result.Success || result.Outcome != transport.ServiceActionUnknown {
		t.Fatalf("unknown: %+v", result)
	}
	host = newFakeEximHost(t, &fakeEximHost{})
	if result := verifiedServiceAction(host.run, "exim", "exim4", "reload"); result.Success || result.Stage != transport.ServiceActionStageNotRunning {
		t.Fatalf("not running: %+v", result)
	}
}

func TestEximConfiguredListeners(t *testing.T) {
	for config, want := range map[string]string{
		"local_interfaces = <; 127.0.0.1 ; ::1\ndaemon_smtp_ports = smtp\n":                   "127.0.0.1:25,[::1]:25",
		"local_interfaces = 127.0.0.1 : ::::1\ndaemon_smtp_ports = 25 : 587\n":                "127.0.0.1:25,127.0.0.1:587,[::1]:25,[::1]:587",
		"local_interfaces = <; 192.0.2.1.465 ; [2001:db8::1]:587\ndaemon_smtp_ports = smtp\n": "192.0.2.1:465,[2001:db8::1]:587",
	} {
		host := &fakeEximHost{config: config}
		exact, wildcard, detail, ok := eximConfiguredListeners(host.run)
		if !ok || wildcard != nil || strings.Join(exact, ",") != want {
			t.Fatalf("%q: exact %v wildcard %v detail %q ok %t", config, exact, wildcard, detail, ok)
		}
	}
	host := &fakeEximHost{config: "local_interfaces = \ndaemon_smtp_ports = smtp : submission\n"}
	exact, wildcard, _, ok := eximConfiguredListeners(host.run)
	if !ok || exact != nil || wildcard == nil || !reflect.DeepEqual(wildcard.ports, []int{25, 587}) {
		t.Fatalf("wildcard: %v %+v %t", exact, wildcard, ok)
	}
	if !eximListenersAgree([]string{"[::]:25", "[::]:587"}, nil, wildcard) || eximListenersAgree([]string{"[::]:25"}, nil, wildcard) {
		t.Fatal("wildcard comparison")
	}
	for _, config := range []string{
		"local_interfaces = 127.0.0.1\ndaemon_smtp_ports = 2525x\n",
		"local_interfaces = 127.0.0.1\n",
		"warning: something\nlocal_interfaces = 127.0.0.1\ndaemon_smtp_ports = smtp\n",
	} {
		if _, _, _, ok := eximConfiguredListeners((&fakeEximHost{config: config}).run); ok {
			t.Fatalf("%q was read", config)
		}
	}
}

func TestProcListenersOfAProcess(t *testing.T) {
	root := t.TempDir()
	old := eximProcRoot
	t.Cleanup(func() { eximProcRoot = old })
	eximProcRoot = root
	if err := os.MkdirAll(filepath.Join(root, "net"), 0o755); err != nil {
		t.Fatal(err)
	}
	header := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	tcp := header +
		"   0: 0100007F:0019 00000000:0000 0A 00000000:00000000 00:00000000 00000000   101        0 1111 1 0000000000000000 100 0 0 10 0\n" +
		"   1: 00000000:0016 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 2222 1 0000000000000000 100 0 0 10 0\n" +
		"   2: 0100007F:0019 0100007F:A000 01 00000000:00000000 00:00000000 00000000   101        0 3333 1 0000000000000000 100 0 0 10 0\n"
	tcp6 := header +
		"   0: 00000000000000000000000001000000:0019 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000   101        0 4444 1 0000000000000000 100 0 0 10 0\n"
	if err := os.WriteFile(filepath.Join(root, "net", "tcp"), []byte(tcp), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "net", "tcp6"), []byte(tcp6), 0o644); err != nil {
		t.Fatal(err)
	}
	fd := filepath.Join(root, "42", "fd")
	if err := os.MkdirAll(fd, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{"3": "socket:[1111]", "4": "socket:[4444]", "5": "/dev/null", "6": "socket:[3333]"} {
		if err := os.Symlink(target, filepath.Join(fd, name)); err != nil {
			t.Fatal(err)
		}
	}
	held, err := processListeners(42)
	if err != nil || !reflect.DeepEqual(held, []string{"127.0.0.1:25", "[::1]:25"}) {
		t.Fatalf("held %v err %v", held, err)
	}
	if _, err := processListeners(43); err == nil {
		t.Fatal("a process that is gone was read as listening on nothing")
	}
	for field, want := range map[string]string{"0100007F:0019": "127.0.0.1:25", "00000000:024B": "0.0.0.0:587",
		"00000000000000000000000000000000:0019": "[::]:25", "0000000000000000FFFF00000100007F:0019": "[::ffff:127.0.0.1]:25"} {
		if got, ok := procSocketAddress(field); !ok || got != want {
			t.Fatalf("%s = %q, want %q", field, got, want)
		}
	}
}

func TestPrepareInstalledEximNeedsTheChooserAndTheCheck(t *testing.T) {
	a := &Agent{}
	if err := a.prepareInstalledExim(context.Background(), smtpServerReading{}, errors.New("dpkg-query failed")); err == nil {
		t.Fatal("an unread chooser was accepted")
	}
	if err := a.prepareInstalledExim(context.Background(), smtpServerReading{postfix: true, exim: true}, nil); err == nil || !strings.Contains(err.Error(), "postfix") {
		t.Fatalf("Postfix in the seat: %v", err)
	}
	if err := a.prepareInstalledExim(context.Background(), smtpServerReading{}, nil); err == nil || !strings.Contains(err.Error(), "no SMTP server") {
		t.Fatalf("no daemon: %v", err)
	}
}
