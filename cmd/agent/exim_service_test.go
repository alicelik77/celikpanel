package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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
	pkgs := func(rows map[string]string) func() (map[string]string, error) {
		return func() (map[string]string, error) { return rows, nil }
	}
	ii := "install ok installed"
	rc := "deinstall ok config-files"
	for _, test := range []struct {
		name          string
		probe         smtpServerProbe
		want          string
		postfix, exim bool
		unknown       bool
	}{
		{"postfix", smtpServerProbe{family: "apt", postconf: func() bool { return true }, statuses: pkgs(map[string]string{"postfix": ii}), program: absent}, "postfix", true, false, false},
		{"exim heavy", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-base": ii, "exim4-config": ii, "exim4-daemon-heavy": ii}), program: present}, "exim", false, true, false},
		{"exim light", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-base": ii, "exim4-config": ii, "exim4-daemon-light": ii}), program: present}, "exim", false, true, false},
		{"neither", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{}), program: absent}, "", false, false, false},
		// apt's swap for a Postfix installed by hand leaves the three Exim
		// packages in "rc"; exim4-base's init script makes systemd generate
		// exim4.service.
		{"removed, not purged", smtpServerProbe{family: "apt", postconf: func() bool { return true }, statuses: pkgs(map[string]string{"exim4-base": rc, "exim4-config": rc, "exim4-daemon-heavy": rc, "postfix": ii}), program: absent}, "postfix", true, false, false},
		{"known to dpkg, never installed", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-light": "unknown ok not-installed"}), program: absent}, "", false, false, false},
		// Fix round 1, M1: held is Exim; every state in between is unknown.
		{"held", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-light": "hold ok installed"}), program: present}, "exim", false, true, false},
		{"half-configured", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-heavy": "install ok half-configured"}), program: present}, "", false, false, true},
		{"unpacked", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-heavy": "install ok unpacked"}), program: present}, "", false, false, true},
		{"half-installed", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-heavy": "install reinstreq half-installed"}), program: present}, "", false, false, true},
		{"triggers pending", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-heavy": "install ok triggers-pending"}), program: present}, "", false, false, true},
		{"selected for removal, still installed", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-heavy": "deinstall ok installed"}), program: present}, "", false, false, true},
		{"daemon package without its program", smtpServerProbe{family: "apt", postconf: func() bool { return false }, statuses: pkgs(map[string]string{"exim4-daemon-heavy": ii}), program: absent}, "", false, false, true},
		{"both present", smtpServerProbe{family: "apt", postconf: func() bool { return true }, statuses: pkgs(map[string]string{"postfix": ii, "exim4-daemon-heavy": ii}), program: present}, "postfix", true, true, false},
		{"arch keeps the unit answer", smtpServerProbe{family: "pacman", postconf: func() bool { return false }, eximUnit: func() bool { return true }}, "exim", false, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			reading, err := readSMTPServer(test.probe)
			if err != nil {
				t.Fatal(err)
			}
			if reading.installed() != test.want || reading.postfix != test.postfix || reading.exim != test.exim || (reading.eximUnknown != "") != test.unknown {
				t.Fatalf("reading = %+v (%q), want %q postfix=%t exim=%t unknown=%t", reading, reading.installed(), test.want, test.postfix, test.exim, test.unknown)
			}
			if test.unknown && reading.eximAbsent() {
				t.Fatal("an unknown Exim read as not installed")
			}
		})
	}
	unreadable := smtpServerProbe{family: "apt", postconf: func() bool { return false },
		statuses: func() (map[string]string, error) { return nil, errors.New("dpkg-query failed") }, program: present}
	if reading, err := readSMTPServer(unreadable); err == nil || reading.eximUnknown == "" || reading.eximAbsent() {
		t.Fatalf("an unreadable package database was read as no Exim: %+v %v", reading, err)
	}
	if reading, err := readSMTPServer(smtpServerProbe{family: "apt"}); err == nil || reading.eximAbsent() {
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
		"held":  "exim4-daemon-light:amd64\texim4-daemon-light\thi \t4.98.2-1+deb13u7\thold ok installed\n",
		// Fix round 1 (M1): a half-configured daemon is unknown, never "no Exim".
		"half": "exim4-daemon-heavy\texim4-daemon-heavy\tiF \t4.98.2-1+deb13u7\tinstall ok half-configured\n",
	}
	for name, want := range map[string]string{"swap": "absent", "heavy": "exim", "light": "exim", "held": "exim", "half": "unknown"} {
		packageInventoryCache.reset()
		output := rows[name]
		packageVersionQuery = func(context.Context, string, ...string) ([]byte, error) { return []byte(output), nil }
		statuses, err := strictPackageStatuses(newStrictServiceStateProbe(testInventoryProfile), "apt")
		if err != nil {
			t.Fatal(err)
		}
		exim, unknown := eximPresenceFrom(statuses, func(path string) bool { return path == eximProgram })
		got := "absent"
		if exim {
			got = "exim"
		} else if unknown != "" {
			got = "unknown"
		}
		if got != want {
			t.Fatalf("%s: %s (%q), want %s (statuses %v)", name, got, unknown, want, statuses)
		}
	}
}

// Fix round 1 (M1): for every state the chooser cannot tell, each reader
// keeps the answer the server had on origin/main, where Exim's evidence was
// its unit: the firewall's strict scan, the Services rows and the seat.
func TestAnUnknownEximKeepsWhatTheServerHad(t *testing.T) {
	old := smtpServerProgramPresent
	t.Cleanup(func() { smtpServerProgramPresent = old })
	smtpServerProgramPresent = func(string) bool { return true }
	unit := map[string]struct{}{"exim4": {}}
	for name, test := range map[string]struct {
		statuses map[string]string
		err      error
		want     bool
	}{
		"held":            {map[string]string{"exim4-daemon-light": "hold ok installed"}, nil, true},
		"half-configured": {map[string]string{"exim4-daemon-heavy": "install ok half-configured"}, nil, true},
		"unpacked":        {map[string]string{"exim4-daemon-heavy": "install ok unpacked"}, nil, true},
		"read failed":     {nil, errors.New("dpkg-query: signal: killed"), true},
		// The defect S2 fixes stays fixed: apt's swap leaves no Exim.
		"rc after apt's swap": {map[string]string{"exim4-daemon-heavy": "deinstall ok config-files", "exim4-base": "deinstall ok config-files"}, nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			probe := &fakeEximStatusProbe{fakeStrictServiceStateProbe: fakeStrictServiceStateProbe{
				units: unit, canonical: map[string]string{"exim4": "exim4"}, packages: map[string]struct{}{},
			}, statuses: test.statuses, statusErr: test.err}
			ids, err := discoverInstalledServiceIDsStrict(probe, "apt")
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Contains(ids, "exim"); got != test.want {
				t.Fatalf("strict ids contain exim = %t, want %t (the firewall keeps its ports only when true)", got, test.want)
			}
			reading, readErr := readSMTPServer(smtpServerProbe{family: "apt", postconf: func() bool { return false },
				statuses: func() (map[string]string, error) { return test.statuses, test.err }, program: smtpServerProgramPresent})
			services := []core.Service{{Name: "exim4", Status: "active (running)"}}
			kept := dropLeftoverEximUnits(services, func() (string, smtpServerReading, error) { return "apt", reading, readErr })
			if (len(kept) == 1) != test.want {
				t.Fatalf("Services rows kept = %d, want the running exim4 row kept = %t", len(kept), test.want)
			}
			installed := eximInstalledOr(reading, readErr, func() bool { return true })
			if installed != test.want {
				t.Fatalf("installed (the seat's answer) = %t, want %t", installed, test.want)
			}
			if test.want && core.SeatTakenBy(core.GetManagedServiceByID("postfix"), map[string]bool{"exim": installed}) != "Exim" {
				t.Fatal("Postfix would be offered over an Exim that is there")
			}
		})
	}
}

// fakeEximStatusProbe is the strict probe with package states.
type fakeEximStatusProbe struct {
	fakeStrictServiceStateProbe
	statuses  map[string]string
	statusErr error
}

func (f *fakeEximStatusProbe) PackageStatuses(string) (map[string]string, error) {
	return f.statuses, f.statusErr
}

func TestEximCatalogueSetsOnApt(t *testing.T) {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	if exim == nil {
		t.Fatal("no exim entry")
	}
	if !reflect.DeepEqual(exim.Packages["apt"], []string{"exim4-daemon-heavy"}) {
		t.Fatalf("apt install packages = %v", exim.Packages["apt"])
	}
	if !reflect.DeepEqual(exim.RemovalPackages["apt"], []string{"exim4", "exim4-base", "exim4-config", "exim4-daemon-light", "exim4-daemon-heavy"}) || !exim.RemovalPurge {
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
	if got := core.OwnerRemovalCommand(exim, "apt"); got != "apt-get purge exim4 exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy bsd-mailx" {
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
	// The first setup's removal of Debian's Exim (review R2): Debian's Exim
	// settings are the owner's answers, so they are copied, never deleted
	// as the package's own.
	if !reflect.DeepEqual(componentOwnDirs["exim"], []string{"exim4"}) || writtenByScripts("/etc/exim4", "/etc/exim4/update-exim4.conf.conf") ||
		!alwaysKept("/etc/exim4", "/etc/exim4/update-exim4.conf.conf") {
		t.Fatal("Exim's own folder or its settings file is not known to the removal")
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
	if got := names(dropLeftoverEximUnits(services, reader("apt", smtpServerReading{eximUnknown: "dpkg-query failed"}, errors.New("dpkg-query failed")))); got != "exim4,postfix" {
		t.Fatalf("an unread package database dropped the unit: %s", got)
	}
	if got := names(dropLeftoverEximUnits(services, reader("apt", smtpServerReading{eximUnknown: "exim4-daemon-heavy is half-configured"}, nil))); got != "exim4,postfix" {
		t.Fatalf("an Exim in between two states dropped the unit: %s", got)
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
	cmdline    []string // the main process's command line (nil = Debian's own -bdf -q30m)
	cmdlineErr bool     // /proc/<pid>/cmdline cannot be read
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
		if h.active && path == "/proc/"+strconv.Itoa(h.pid)+"/cmdline" {
			if h.cmdlineErr {
				return nil, fs.ErrPermission
			}
			args := h.cmdline
			if args == nil {
				args = []string{"/usr/sbin/exim4", "-bdf", "-q30m"}
			}
			return []byte(strings.Join(args, "\x00") + "\x00"), nil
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
	applied, err := applyEximVerified(host.run, mailServiceStart, eximApplyOptions{})
	state, held := applied.state, applied.held
	if err != nil || state != mailServiceStarted || !reflect.DeepEqual(held, []string{"127.0.0.1:25", "[::1]:25"}) {
		t.Fatalf("state %q held %v err %v", state, held, err)
	}
	if check, start := eximCallIndex(host.calls, "exim4 -bV"), eximCallIndex(host.calls, "systemctl start exim4"); check < 0 || start < 0 || check > start {
		t.Fatalf("Exim's check must come before the start: %v", host.calls)
	}
	// Already running: nothing is sent to the unit.
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77})
	if applied, err := applyEximVerified(host.run, mailServiceStart, eximApplyOptions{}); err != nil || applied.state != mailServiceRunning || eximCallIndex(host.calls, "systemctl start exim4") >= 0 {
		t.Fatalf("state %q err %v calls %v", applied.state, err, host.calls)
	}
}

func TestEximVerifiedFailures(t *testing.T) {
	for name, test := range map[string]struct {
		host    fakeEximHost
		mode    mailServiceMode
		stage   string
		unknown bool
		strict  bool
	}{
		"configuration refused":    {fakeEximHost{checkOutput: "2026-12-19 04:00:00 Exim configuration error in line 12 of /var/lib/exim4/config.autogenerated.tmp:"}, mailServiceStart, mailServiceStageCheck, false, false},
		"check cannot run":         {fakeEximHost{checkCannotRun: true}, mailServiceStart, mailServiceStageCheck, true, false},
		"unit unreadable":          {fakeEximHost{showFails: true}, mailServiceStart, mailServiceStageVerify, true, false},
		"unit not loaded":          {fakeEximHost{notLoaded: true}, mailServiceStart, mailServiceStageVerify, true, false},
		"start job failed":         {fakeEximHost{startOutput: "Job for exim4.service failed because the control process exited with error code."}, mailServiceStart, mailServiceStageStart, false, false},
		"start did not last":       {fakeEximHost{startDies: true}, mailServiceStart, mailServiceStageStart, false, false},
		"main process is not Exim": {fakeEximHost{comm: "sh"}, mailServiceStart, mailServiceStageStart, false, false},
		// On the install path the command line and the configuration are the
		// package's own: a difference is a verified failure.
		"listens off loopback, install":        {fakeEximHost{listeners: []string{"0.0.0.0:25", "[::]:25"}}, mailServiceStart, mailServiceStageVerify, false, true},
		"listens on nothing, install":          {fakeEximHost{listeners: []string{}}, mailServiceStart, mailServiceStageVerify, false, true},
		"command line unreadable, install":     {fakeEximHost{listeners: []string{"0.0.0.0:25"}, cmdlineErr: true}, mailServiceStart, mailServiceStageVerify, true, true},
		"command line not understood, install": {fakeEximHost{listeners: []string{"0.0.0.0:25"}, cmdline: []string{"/usr/sbin/exim4", "-bdf", "-q30m", "-C", "/etc/exim4/other.conf"}}, mailServiceStart, mailServiceStageVerify, true, true},
		// Fix round 1 (M2): on the Services page (an owner's Exim) a
		// difference that cannot be reconciled is unknown, never a failure.
		"listens off loopback, services": {fakeEximHost{listeners: []string{"0.0.0.0:25", "[::]:25"}}, mailServiceStart, mailServiceStageVerify, true, false},
		"listens on nothing, services":   {fakeEximHost{listeners: []string{}}, mailServiceStart, mailServiceStageVerify, true, false},
		"sockets unreadable":             {fakeEximHost{listenFail: true}, mailServiceStart, mailServiceStageVerify, true, false},
		"unknown interface item":         {fakeEximHost{config: "local_interfaces = eth0\ndaemon_smtp_ports = smtp\n"}, mailServiceStart, mailServiceStageVerify, true, false},
		"restart did not reach it":       {fakeEximHost{active: true, pid: 77, restartSame: true}, mailServiceRestart, mailServiceStageStart, false, false},
		"reload refused by systemd":      {fakeEximHost{active: true, pid: 77, reloadOutput: "Job for exim4.service failed."}, mailServiceReload, mailServiceStageReload, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := test.host
			host := newFakeEximHost(t, &h)
			_, err := applyEximVerified(host.run, test.mode, eximApplyOptions{strict: test.strict})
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
	if applied, err := applyEximVerified(host.run, mailServiceRestart, eximApplyOptions{}); err != nil || applied.state != mailServiceRestarted || host.pid == 77 {
		t.Fatalf("restart: %q %v pid %d", applied.state, err, host.pid)
	}
	host = newFakeEximHost(t, &fakeEximHost{})
	if applied, err := applyEximVerified(host.run, mailServiceRestart, eximApplyOptions{}); err != nil || applied.state != mailServiceStarted {
		t.Fatalf("restart of a stopped Exim: %q %v", applied.state, err)
	}
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77})
	if applied, err := applyEximVerified(host.run, mailServiceReload, eximApplyOptions{}); err != nil || applied.state != mailServiceReloaded || eximCallIndex(host.calls, "systemctl reload exim4") < 0 {
		t.Fatalf("reload: %q %v %v", applied.state, err, host.calls)
	}
	host = newFakeEximHost(t, &fakeEximHost{})
	if applied, err := applyEximVerified(host.run, mailServiceReload, eximApplyOptions{}); err != nil || applied.state != mailServiceNotRunning || eximCallIndex(host.calls, "systemctl reload exim4") >= 0 {
		t.Fatalf("reload of a stopped Exim: %q %v %v", applied.state, err, host.calls)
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
	if err := a.prepareInstalledExim(context.Background(), smtpServerReading{eximUnknown: "exim4-daemon-heavy is half-configured"}, nil); err == nil || !strings.Contains(err.Error(), "half-configured") {
		t.Fatalf("an Exim in between two states was accepted: %v", err)
	}
}

// Fix round 1 (M2), measured on Debian 13: Debian's documented port 465
// (EXIMSERVICE='-bdf -q30m -oX 465:25 -oP /run/exim4/exim.pid'), an -oX
// address, and a queue runner without -bd; each restarted from the Services
// page is verified, as a restart of the owner's own Exim was on origin/main.
func TestEximListenersFollowTheDaemonsCommandLine(t *testing.T) {
	for name, test := range map[string]struct {
		cmdline   []string
		listeners []string
	}{
		"port 465 as README.Debian says": {[]string{"/usr/sbin/exim4", "-bdf", "-q30m", "-oX", "465:25", "-oP", "/run/exim4/exim.pid"},
			[]string{"127.0.0.1:25", "127.0.0.1:465", "[::1]:25", "[::1]:465"}},
		"an address on -oX":    {[]string{"/usr/sbin/exim4", "-bdf", "-q30m", "-oX", "127.0.0.1.2525"}, []string{"127.0.0.1:2525"}},
		"a queue runner only":  {[]string{"/usr/sbin/exim4", "-q30m"}, []string{}},
		"the package's own":    {nil, nil},
		"another option, same": {[]string{"/usr/sbin/exim4", "-bdf", "-q30m", "-d"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			host := newFakeEximHost(t, &fakeEximHost{active: true, pid: 77, cmdline: test.cmdline, listeners: test.listeners})
			result := verifiedServiceAction(host.run, "exim", "exim4", "restart")
			if !result.Success || result.Outcome != transport.ServiceActionVerified {
				t.Fatalf("restart of a healthy Exim: %+v", result)
			}
		})
	}
	host := newFakeEximHost(t, &fakeEximHost{active: true, pid: 77, cmdline: []string{"/usr/sbin/exim4", "-q30m"}})
	if result := verifiedServiceAction(host.run, "exim", "exim4", "restart"); result.Success || result.Outcome != transport.ServiceActionUnknown {
		t.Fatalf("queue runner holding sockets: %+v", result)
	}
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77, cmdline: []string{"/usr/sbin/exim4", "-bdf", "-oX", "465:25"}})
	if result := verifiedServiceAction(host.run, "exim", "exim4", "restart"); result.Success || result.Outcome != transport.ServiceActionUnknown {
		t.Fatalf("-oX not held: %+v", result)
	}
	host = newFakeEximHost(t, &fakeEximHost{cmdline: []string{"/usr/sbin/exim4", "-bdf", "-oX", "465:25"}})
	_, err := applyEximVerified(host.run, mailServiceStart, eximApplyOptions{strict: true})
	wantMailServiceError(t, err, mailServiceStageVerify, true)
}

func TestParseEximCommandLine(t *testing.T) {
	for text, want := range map[string]eximCommandLine{
		"/usr/sbin/exim4 -bdf -q30m":                                   {listens: true, understood: true},
		"/usr/sbin/exim4 -bd -q30m -oX 465:25 -oP /run/exim4/exim.pid": {listens: true, override: "465:25", hasOverride: true, understood: true},
		"/usr/sbin/exim4 -q30m":                                        {understood: true},
		"/usr/sbin/exim4 -bdf -q30m -C /etc/x":                         {listens: true},
		"/usr/sbin/exim4 -bdf -oX":                                     {listens: true},
	} {
		got := parseEximCommandLine(strings.Fields(text))
		got.text = ""
		if got != want {
			t.Fatalf("%q: %+v, want %+v", text, got, want)
		}
	}
}

// Fix round 1 (S1): the install's start of an Exim that is already running
// still verifies its listeners and says them.
func TestStartInstalledEximVerifiesARunningExim(t *testing.T) {
	host := newFakeEximHost(t, &fakeEximHost{active: true, pid: 77})
	note, err := startInstalledEximWith(host.run)
	if err != nil || !strings.Contains(note, "already running") || !strings.Contains(note, "127.0.0.1:25, [::1]:25") {
		t.Fatalf("note %q err %v", note, err)
	}
	host = newFakeEximHost(t, &fakeEximHost{active: true, pid: 77, listeners: []string{"0.0.0.0:25", "[::]:25"}})
	_, err = startInstalledEximWith(host.run)
	wantMailServiceError(t, err, mailServiceStageVerify, false)
	host = newFakeEximHost(t, &fakeEximHost{})
	if note, err := startInstalledEximWith(host.run); err != nil || !strings.HasPrefix(note, "Exim started and verified: its daemon listens on 127.0.0.1:25, [::1]:25") {
		t.Fatalf("fresh start: %q %v", note, err)
	}
}

// Fix round 1 (S1): what an earlier Exim left refuses the install before
// apt, with what was found and the purge command.
func TestEximInstallRefusesOverAnEarlierExim(t *testing.T) {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	probe := func(statuses map[string]string, dir bool, load string) eximTraceProbe {
		return eximTraceProbe{
			statuses:      func() (map[string]string, error) { return statuses, nil },
			pathExists:    func(string) (bool, error) { return dir, nil },
			unitLoadState: func() (string, error) { return load, nil },
		}
	}
	clean := probe(map[string]string{"postfix": "install ok installed", "exim4-daemon-light": "unknown ok not-installed"}, false, "not-found")
	if traces, err := eximTraces(clean); err != nil || len(traces) != 0 || eximInstallRefusal(exim, traces, err) != "" {
		t.Fatalf("a clean server: %v %v", traces, err)
	}
	// Review R4: each kind of trace gets the next action that removes it.
	withPaths := func(p eximTraceProbe, fragment, source string) eximTraceProbe {
		p.unitPaths = func() (string, string, error) { return fragment, source, nil }
		return p
	}
	purgeRC := "`sudo apt-get purge exim4-base`"
	for name, test := range map[string]struct {
		probe eximTraceProbe
		want  []string
		not   []string
	}{
		"rc after apt's swap": {probe: withPaths(probe(map[string]string{"exim4-base": "deinstall ok config-files"}, true, "loaded"), "/run/systemd/generator.late/exim4.service", "/etc/init.d/exim4"),
			want: []string{"1. remove its packages completely with " + purgeRC, "2. if /etc/exim4 is still there after that", "`sudo mv /etc/exim4 /root/exim4-earlier`"},
			not:  []string{"3.", "daemon-reload"}},
		"its folder alone": {probe: probe(map[string]string{}, true, "not-found"),
			want: []string{"1. no package owns /etc/exim4 any more: move it out of the way with `sudo mv /etc/exim4 /root/exim4-earlier`"},
			not:  []string{"apt-get purge", "2."}},
		"a unit with no package": {probe: withPaths(probe(map[string]string{}, false, "loaded"), "/etc/systemd/system/exim4.service", ""),
			want: []string{"the unit exim4.service (loaded, from /etc/systemd/system/exim4.service)", "1. move the file exim4.service is read from out of the way with `sudo mv /etc/systemd/system/exim4.service /root/`, then run `sudo systemctl daemon-reload`"},
			not:  []string{"apt-get purge"}},
		"a start script with no package": {probe: withPaths(probe(map[string]string{}, false, "loaded"), "/run/systemd/generator.late/exim4.service", "/etc/init.d/exim4"),
			want: []string{"`sudo mv /etc/init.d/exim4 /root/`", "daemon-reload"}},
		"a unit from nowhere known": {probe: probe(map[string]string{}, false, "loaded"),
			want: []string{"find the file exim4.service is read from with `systemctl cat exim4.service`"}},
		"a masked unit": {probe: probe(map[string]string{}, false, "masked"),
			want: []string{"1. unmask the unit with `sudo systemctl unmask exim4.service`"}},
		"Debian's own Exim": {probe: withPaths(probe(map[string]string{"exim4-daemon-light": "install ok installed", "exim4-base": "install ok installed", "exim4-config": "install ok installed"}, true, "loaded"), "/run/systemd/generator.late/exim4.service", "/etc/init.d/exim4"),
			want: []string{"`sudo apt-get purge exim4-base exim4-config exim4-daemon-light`", "2. if /etc/exim4 is still there"}, not: []string{"3."}},
		"a path no command carries": {probe: withPaths(probe(map[string]string{}, false, "loaded"), "/etc/systemd/system/exim4.service; rm -rf /", ""),
			want: []string{"`systemctl cat exim4.service`"}, not: []string{"rm -rf"}},
	} {
		traces, err := eximTraces(test.probe)
		refusal := eximInstallRefusal(exim, traces, err)
		if err != nil || len(traces) == 0 || !strings.Contains(refusal, "does not take it over") ||
			!strings.Contains(refusal, "Who acts: the server's owner") || !strings.Contains(refusal, "install Exim again here") {
			t.Fatalf("%s: traces %v refusal %q", name, traces, refusal)
		}
		for _, want := range test.want {
			if !strings.Contains(refusal, want) {
				t.Fatalf("%s: %q lacks %q", name, refusal, want)
			}
		}
		for _, not := range test.not {
			if strings.Contains(refusal, not) {
				t.Fatalf("%s: %q has %q", name, refusal, not)
			}
		}
	}
	unreadable := eximTraceProbe{statuses: func() (map[string]string, error) { return nil, errors.New("dpkg-query failed") },
		pathExists: func(string) (bool, error) { return false, nil }, unitLoadState: func() (string, error) { return "not-found", nil }}
	traces, err := eximTraces(unreadable)
	if refusal := eximInstallRefusal(exim, traces, err); err == nil || !strings.Contains(refusal, "could not be read") || !strings.Contains(refusal, "nothing was installed") {
		t.Fatalf("an unreadable server: %q", refusal)
	}
}

// Fix round 1 (M3): the queue is counted without running Exim; a count that
// cannot be read is unknown, never zero.
func TestEximQueuedMessages(t *testing.T) {
	spool := t.TempDir()
	if count, known, _ := eximQueuedMessages(filepath.Join(spool, "missing")); !known || count != 0 {
		t.Fatalf("no spool: %d %t", count, known)
	}
	input := filepath.Join(spool, "input")
	for _, file := range []string{"1xemMT-000000001Ij-1t3e-H", "1xemMT-000000001Ij-1t3e-D", "q/1xemMU-000000001Ik-2a4f-H", "q/1xemMU-000000001Ik-2a4f-D", "q/deeper/x-H"} {
		path := filepath.Join(input, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	if count, known, _ := eximQueuedMessages(spool); !known || count != 2 {
		t.Fatalf("two messages: %d %t", count, known)
	}
	old := eximSpoolDir
	t.Cleanup(func() { eximSpoolDir = old })
	eximSpoolDir = spool
	facts := eximRemovalFacts([]string{"exim4-base", "exim4-config", "exim4-daemon-light"})
	if facts.Server != "exim" || facts.ConfigDir != "/etc/exim4" || facts.KeptFilesDir != keptFilesRoot || facts.QueueDir != spool ||
		!facts.QueueKnown || facts.QueuedMessages != 2 || strings.Join(facts.Packages, " ") != "exim4-base exim4-config exim4-daemon-light" {
		t.Fatalf("facts %+v", facts)
	}
}

func TestEximInstalledOrFallsBackToTheUnit(t *testing.T) {
	unit := func() bool { return true }
	if !eximInstalledOr(smtpServerReading{exim: true}, nil, nil) || eximInstalledOr(smtpServerReading{}, nil, unit) {
		t.Fatal("a known reading is the answer")
	}
	if !eximInstalledOr(smtpServerReading{eximUnknown: "x"}, nil, unit) || !eximInstalledOr(smtpServerReading{}, errors.New("dpkg"), unit) {
		t.Fatal("an unknown or a failed read keeps the unit's answer")
	}
}

// Fix round 1 (M3): the removal preview carries, before the owner confirms,
// the packages, Exim's folder, where his added files are kept and how many
// messages wait in the queue; one version of another component carries none.
func TestEximRemovalPreviewNamesWhatItDeletes(t *testing.T) {
	spool := t.TempDir()
	if err := os.MkdirAll(filepath.Join(spool, "input"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(spool, "input", "1xemMT-000000001Ij-1t3e-H"), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	oldSpool, oldTraces := eximSpoolDir, removalTraceReader
	t.Cleanup(func() { eximSpoolDir, removalTraceReader = oldSpool, oldTraces })
	eximSpoolDir, removalTraceReader = spool, nil
	installed := map[string]bool{"exim4-base": true, "exim4-config": true, "exim4-daemon-light": true}
	ops := serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(pkg string) bool { return installed[pkg] },
		unitExists:          func(unit string) bool { return unit == "exim4" },
		unitsMatching:       func(string) []string { return nil },
	}
	noSimulation := func(string) (packageRemovalExecutor, error) {
		return packageRemovalExecutor{}, errors.New("no simulation here")
	}
	resp := emptyServiceRemovalPreview()
	serviceRemovalPreviewWithOps(context.Background(), &transport.ServiceRemovalPreviewRequest{ID: core.EximServiceID}, &resp, ops, noSimulation)
	facts := resp.MailServerRemoval
	if facts == nil || strings.Join(facts.Packages, " ") != "exim4-base exim4-config exim4-daemon-light" || facts.ConfigDir != "/etc/exim4" ||
		facts.KeptFilesDir != "/var/backups/celikpanel/kept" || facts.QueueDir != spool || !facts.QueueKnown || facts.QueuedMessages != 1 {
		t.Fatalf("facts %+v", facts)
	}
	encoded, err := json.Marshal(resp)
	if err != nil || !strings.Contains(string(encoded), `"mail_server_removal":{"server":"exim"`) || !strings.Contains(string(encoded), `"queued_messages":1`) {
		t.Fatalf("the first setup and the panel read %s (%v)", encoded, err)
	}
	php := emptyServiceRemovalPreview()
	ops.packageInstalled = func(pkg string) bool { return pkg == "php8.4-fpm" }
	serviceRemovalPreviewWithOps(context.Background(), &transport.ServiceRemovalPreviewRequest{ID: "php-fpm", Package: "php8.4-fpm"}, &php, ops, noSimulation)
	if php.MailServerRemoval != nil {
		t.Fatalf("PHP carried mail facts: %+v", php.MailServerRemoval)
	}
}

// Review R3: a link, or anything that is not a folder, at the spool or at
// its input folder, or a link inside it, makes the count unknown, never
// "No message is waiting".
func TestEximQueueThroughALinkIsUnknown(t *testing.T) {
	elsewhere := t.TempDir()
	for _, file := range []string{"input/1xemMT-000000001Ij-1t3e-H", "input/1xemMU-000000001Ik-2a4f-H"} {
		path := filepath.Join(elsewhere, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	spoolLink := filepath.Join(root, "spool-link")
	if err := os.Symlink(elsewhere, spoolLink); err != nil {
		t.Fatal(err)
	}
	inputLink := filepath.Join(root, "input-link")
	if err := os.MkdirAll(inputLink, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(elsewhere, "input"), filepath.Join(inputLink, "input")); err != nil {
		t.Fatal(err)
	}
	inputFile := filepath.Join(root, "input-file")
	if err := os.MkdirAll(inputFile, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inputFile, "input"), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	spoolFile := filepath.Join(root, "spool-file")
	if err := os.WriteFile(spoolFile, []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(root, "inner")
	if err := os.MkdirAll(filepath.Join(inner, "input"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(elsewhere, "input"), filepath.Join(inner, "input", "q")); err != nil {
		t.Fatal(err)
	}
	for name, spool := range map[string]string{"the spool is a link": spoolLink, "input is a link": inputLink, "input is a file": inputFile,
		"the spool is a file": spoolFile, "a link inside input": inner} {
		if count, known, unread := eximQueuedMessages(spool); known || count != 0 || unread == "" {
			t.Fatalf("%s: count %d known %t unread %q", name, count, known, unread)
		}
	}
	if count, known, _ := eximQueuedMessages(elsewhere); !known || count != 2 {
		t.Fatalf("the real folder: %d %t", count, known)
	}
}

// Review of fix round 1, item 5: the failed record is reset only when the
// unit is gone after the purge.
func TestEximForgetsAFailedUnitOnlyWhenItIsGone(t *testing.T) {
	for load, want := range map[string]bool{"not-found": true, "loaded": false, "masked": false, "": false} {
		ran := false
		got := eximForgetFailedUnit(func() (string, error) { return load, nil }, func() { ran = true })
		if got != want || ran != want {
			t.Fatalf("LoadState %q: reset %t ran %t", load, got, ran)
		}
	}
	ran := false
	if eximForgetFailedUnit(func() (string, error) { return "not-found", errors.New("systemctl failed") }, func() { ran = true }) || ran {
		t.Fatal("an unreadable LoadState reset the record")
	}
}
