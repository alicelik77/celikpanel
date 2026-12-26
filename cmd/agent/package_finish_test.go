package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// fakeFinishHost is dpkg's list and apt, as the finisher asks them.
type fakeFinishHost struct {
	status      map[string]string // name -> dpkg Status
	order       []string
	interrupted bool
	readErr     error
	readErrFrom int // reads from this one on fail with readErr (0: none)
	reads       int
	busy        bool
	sim         aptSimulation
	simErr      error
	auditExtra  string
	// what the commands do
	configureOut string
	configureErr error
	refused      map[string]bool // packages whose own script fails
	reinstallOut []string        // one output per failing try, then success
	calls        []string
	hold         packageFinishHold
	holdErr      error
}

func newFakeFinishHost(status ...string) *fakeFinishHost {
	host := &fakeFinishHost{status: map[string]string{}, refused: map[string]bool{}}
	for i := 0; i < len(status); i += 2 {
		host.order = append(host.order, status[i])
		host.status[status[i]] = status[i+1]
	}
	return host
}

func (h *fakeFinishHost) inventory() packageInventory {
	inventory := packageInventory{family: "apt"}
	for _, name := range h.order {
		inventory.dpkg = append(inventory.dpkg, dpkgInventoryRow{binary: name, pkg: packageBaseName(name), status: h.status[name]})
	}
	return inventory
}

func (h *fakeFinishHost) finisher() aptPackageFinisher {
	call := func(text string, names []string) {
		h.calls = append(h.calls, strings.TrimSpace(text+" "+strings.Join(names, " ")))
	}
	return aptPackageFinisher{
		read: func(context.Context) (unfinishedPackages, error) {
			h.reads++
			if h.readErrFrom > 0 && h.reads >= h.readErrFrom {
				return unfinishedPackages{}, h.readErr
			}
			inventory := h.inventory()
			return unfinishedPackages{names: inventory.dpkgUnfinished(), reinstall: inventory.dpkgReinstall(), interrupted: h.interrupted}, nil
		},
		audit: func(context.Context) (string, error) { return h.auditExtra, nil },
		busy:  func() (bool, error) { return h.busy, nil },
		holder: func() *transport.PackageManagerHolder {
			return &transport.PackageManagerHolder{Kind: "command", Command: "apt-get", RunningSeconds: 40}
		},
		preflight: func(context.Context) error { return nil },
		hold: func(_ context.Context, names []string) (packageFinishHold, error) {
			call("hold", names)
			return h.hold, h.holdErr
		},
		configure: func(context.Context, []string) ([]byte, error) {
			call("configure", nil)
			h.interrupted = false
			for name, status := range h.status {
				if _, flag, state, _ := dpkgStatusFields(status); flag == "ok" && state != "config-files" && !h.refused[name] {
					h.status[name] = "install ok installed"
				}
			}
			return []byte(h.configureOut), h.configureErr
		},
		refresh: func(_ context.Context, maxAge time.Duration) {
			if maxAge == 0 {
				call("refresh now", nil)
			}
		},
		simulate: func(_ context.Context, names []string) (aptSimulation, error) {
			call("simulate", names)
			sim := h.sim
			sim.Installed = append(slices.Clone(sim.Installed), names...)
			return sim, h.simErr
		},
		reinstall: func(_ context.Context, names []string) ([]byte, error) {
			call("reinstall", names)
			if len(h.reinstallOut) > 0 {
				out := h.reinstallOut[0]
				h.reinstallOut = h.reinstallOut[1:]
				return []byte(out), errors.New("exit status 100")
			}
			for _, name := range names {
				h.status[name] = "install ok installed"
			}
			return nil, nil
		},
	}
}

const (
	finishInstalled = "install ok installed"
	finishUnpacked  = "install ok unpacked"
	finishHalf      = "install ok half-configured"
	finishReinstreq = "install reinstreq half-installed"
)

func TestFinishPackages(t *testing.T) {
	configured := "configure"
	for _, test := range []struct {
		name          string
		host          *fakeFinishHost
		outcome       string
		packages      []string
		remaining     []string
		calls         []string
		reason        string
		removes, more []string
	}{
		{name: "interrupted, one package waits", host: newFakeFinishHost("nginx", finishInstalled, "bash", finishUnpacked),
			outcome: transport.FinishPackagesFinished, packages: []string{"bash"}, calls: []string{"hold bash", configured}},
		{name: "interrupted between two packages", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishInstalled)
			host.interrupted = true
			return host
		}(), outcome: transport.FinishPackagesFinished, calls: []string{"hold", configured}},
		{name: "one package to install again", host: newFakeFinishHost("redis-server", finishReinstreq, "nginx", finishInstalled),
			outcome: transport.FinishPackagesFinished, packages: []string{"redis-server"},
			calls: []string{"hold redis-server", configured, "simulate redis-server", "reinstall redis-server"}},
		{name: "several packages to install again", host: newFakeFinishHost("redis-server", finishReinstreq, "libssl3:amd64", finishReinstreq, "nginx", finishInstalled),
			outcome: transport.FinishPackagesFinished, packages: []string{"redis-server", "libssl3:amd64"},
			calls: []string{"hold redis-server libssl3:amd64", configured, "simulate redis-server libssl3:amd64", "reinstall redis-server libssl3:amd64"}},
		{name: "both states together", host: newFakeFinishHost("redis-server", finishReinstreq, "nginx", finishHalf),
			outcome: transport.FinishPackagesFinished, packages: []string{"redis-server", "nginx"},
			calls: []string{"hold redis-server nginx", configured, "simulate redis-server", "reinstall redis-server"}},
		{name: "nothing unfinished", host: newFakeFinishHost("nginx", finishInstalled, "old", "deinstall ok config-files"),
			outcome: transport.FinishPackagesNothing},
		{name: "another package manager works", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishUnpacked)
			host.busy = true
			return host
		}(), outcome: transport.FinishPackagesBusy},
		{name: "a removal would be needed", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq)
			host.sim.Removed = []string{"apache2"}
			return host
		}(), outcome: transport.FinishPackagesNeedsMore, packages: []string{"nginx"}, remaining: []string{"nginx"},
			removes: []string{"apache2"}, calls: []string{"hold nginx", configured, "simulate nginx"}},
		{name: "another package would be upgraded", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq)
			host.sim.Installed = []string{"openssl"}
			return host
		}(), outcome: transport.FinishPackagesNeedsMore, packages: []string{"nginx"}, remaining: []string{"nginx"},
			more: []string{"openssl"}, calls: []string{"hold nginx", configured, "simulate nginx"}},
		{name: "apt cannot do it", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq)
			host.simErr = errors.New("APT simulation failed: exit status 100: E: The package nginx needs to be reinstalled, but I can't find an archive for it.")
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"nginx"},
			reason: "can't find an archive", calls: []string{"hold nginx", configured, "simulate nginx"}},
		{name: "still unfinished afterwards", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishHalf)
			host.refused["nginx"] = true
			host.configureErr = errors.New("exit status 1")
			host.configureOut = "dpkg: error processing package nginx (--configure):\n installed nginx package post-installation script subprocess returned error exit status 1\n"
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"nginx"},
			reason: "post-installation script", calls: []string{"hold nginx", configured}},
		{name: "dpkg answers success and the package is still unfinished", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", "deinstall ok half-configured")
			host.refused["nginx"] = true
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"nginx"},
			calls: []string{"hold nginx", configured}},
		{name: "the audit names one more", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishUnpacked)
			host.auditExtra = "The following packages have been unpacked but not yet configured.\nThey must be configured:\n redis-server         a store\n"
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"redis-server"},
			calls: []string{"hold nginx", configured}},
		{name: "not known: dpkg does not answer afterwards", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishUnpacked)
			host.readErr, host.readErrFrom = errPackageInventoryTimeout, 3
			return host
		}(), outcome: transport.FinishPackagesUnknown, packages: []string{"nginx"}, reason: "did not answer",
			calls: []string{"hold nginx", configured}},
		{name: "not read before: nothing starts", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishUnpacked)
			host.readErr, host.readErrFrom = errPackageInventoryTimeout, 1
			return host
		}(), outcome: transport.FinishPackagesNotStarted, reason: "did not answer"},
		{name: "a program cannot be held: nothing starts", host: func() *fakeFinishHost {
			host := newFakeFinishHost("postfix", finishUnpacked)
			host.holdErr = errors.New("keep postfix stopped: refused")
			return host
		}(), outcome: transport.FinishPackagesNotStarted, packages: []string{"postfix"}, remaining: []string{"postfix"},
			reason: "keep postfix stopped", calls: []string{"hold postfix"}},
		{name: "the mirror moved on: the lists are read again once", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq)
			host.reinstallOut = []string{"E: Failed to fetch http://mirror.example.test/nginx.deb  404  Not Found"}
			return host
		}(), outcome: transport.FinishPackagesFinished, packages: []string{"nginx"},
			calls: []string{"hold nginx", configured, "simulate nginx", "reinstall nginx", "refresh now", "simulate nginx", "reinstall nginx"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := test.host.finisher().finish(context.Background())
			if got.Outcome != test.outcome || !slices.Equal(got.Packages, test.packages) || !slices.Equal(got.Remaining, test.remaining) ||
				!slices.Equal(got.Removes, test.removes) || !slices.Equal(got.Changes, test.more) {
				t.Fatalf("answer %+v", got)
			}
			if !slices.Equal(test.host.calls, test.calls) {
				t.Fatalf("calls %q, want %q", test.host.calls, test.calls)
			}
			if !strings.Contains(got.Reason, test.reason) || (test.reason == "" && got.Reason != "") {
				t.Fatalf("reason %q, want %q", got.Reason, test.reason)
			}
			if (got.Holder != nil) != (test.outcome == transport.FinishPackagesBusy) {
				t.Fatalf("holder %+v", got.Holder)
			}
		})
	}
}

// A run that was itself cut off leaves a state the same work continues from.
func TestFinishPackagesContinuesItsOwnInterruptedRun(t *testing.T) {
	host := newFakeFinishHost("redis-server", finishReinstreq, "nginx", finishHalf)
	finisher := host.finisher()
	cutOff := finisher
	cutOff.reinstall = func(context.Context, []string) ([]byte, error) {
		host.status["redis-server"] = finishUnpacked
		host.interrupted = true
		return nil, errors.New("signal: killed")
	}
	if got := cutOff.finish(context.Background()); got.Outcome != transport.FinishPackagesUnfinished || !slices.Equal(got.Remaining, []string{"redis-server"}) {
		t.Fatalf("cut off: %+v", got)
	}
	if got := finisher.finish(context.Background()); got.Outcome != transport.FinishPackagesFinished {
		t.Fatalf("pressed again: %+v", got)
	}
	if got := finisher.finish(context.Background()); got.Outcome != transport.FinishPackagesNothing {
		t.Fatalf("pressed once more: %+v", got)
	}
}

// The command lines ask nothing, keep settings files, remove nothing and are
// known to the runner that never stops a package manager.
func TestFinishPackagesCommandLines(t *testing.T) {
	configure, reinstall := dpkgConfigureArgs(), aptReinstallArgs([]string{"nginx"})
	if !changesPackages("/usr/bin/dpkg", configure) || !changesPackages("/usr/bin/apt-get", reinstall) {
		t.Fatal("the runner does not know a finishing command as a package change")
	}
	if changesPackages("/usr/bin/dpkg", []string{"--audit"}) || changesPackages("/usr/bin/apt-get", aptSimulateArgs(reinstall)) {
		t.Fatal("a reading counts as a package change")
	}
	for _, want := range []string{"--no-remove", "--reinstall", "-y", "Dpkg::Options::=--force-confold"} {
		if !slices.Contains(reinstall, want) {
			t.Errorf("apt-get %q misses %s", reinstall, want)
		}
	}
	if !slices.Contains(configure, "--force-confold") || reinstall[len(reinstall)-1] != "nginx" {
		t.Fatalf("%q %q", configure, reinstall)
	}
	if env := aptInstallEnv(nil, []string{"nginx"}); !slices.Contains(env, "DEBIAN_FRONTEND=noninteractive") {
		t.Fatalf("environment %q", env)
	}
}

// Only another package counts as "more"; the version of a named one may move.
func TestFinishPackagesComparesNamesWithTheirArchitecture(t *testing.T) {
	native := aptPackageName("libssl3:amd64")
	sim := aptSimulation{Installed: []string{native, "libssl3:i386"}}
	if _, more := beyondNamed(sim, []string{"libssl3:amd64"}); !slices.Equal(more, []string{"libssl3:i386"}) {
		t.Fatalf("more %q", more)
	}
}

func TestUnfinishedInDpkgAudit(t *testing.T) {
	out := `The following packages are in a mess due to serious problems during
installation.  They must be reinstalled for them (and any packages
that depend on them) to function properly:
 redis-server         a store

The following packages are missing the md5sums control file in the
database, they need to be reinstalled:
 vendor-tool          a tool

The following packages are only half configured, probably due to problems
configuring them the first time.  The configuration should be retried using
dpkg --configure <package> or the configure menu option in dselect:
 nginx                a server
`
	if got := unfinishedInDpkgAudit(out); !slices.Equal(got, []string{"redis-server", "nginx"}) {
		t.Fatalf("audit %q", got)
	}
	if got := unfinishedInDpkgAudit(""); len(got) != 0 {
		t.Fatalf("clean audit %q", got)
	}
}

func finishReadingHost(t *testing.T, manager hostplatform.PackageManager, busy bool, rows string, queryErr error) {
	t.Helper()
	oldProfile, oldQuery, oldBusy, oldHolder, oldDir := packageVersionHostProfile, packageVersionQuery, packageManagerAdmissionBusyProbe, packageManagerHolderProbe, dpkgUpdatesDir
	t.Cleanup(func() {
		packageVersionHostProfile, packageVersionQuery, packageManagerAdmissionBusyProbe, packageManagerHolderProbe, dpkgUpdatesDir = oldProfile, oldQuery, oldBusy, oldHolder, oldDir
		packageInventoryCache.reset()
	})
	packageInventoryCache.reset()
	packageVersionHostProfile = func() (hostplatform.Profile, error) {
		return hostplatform.Profile{PackageManager: manager, Executables: map[string]string{"dpkg-query": "/usr/bin/dpkg-query"}}, nil
	}
	packageVersionQuery = func(context.Context, string, ...string) ([]byte, error) { return []byte(rows), queryErr }
	packageManagerAdmissionBusyProbe = func() (bool, error) { return busy, nil }
	packageManagerHolderProbe = func() *transport.PackageManagerHolder {
		return &transport.PackageManagerHolder{Kind: "list_refresh", Unit: "apt-daily.service", Command: "apt-get", RunningSeconds: 60}
	}
	dpkgUpdatesDir = t.TempDir()
}

func TestUnfinishedPackagesReading(t *testing.T) {
	row := func(name, status string) string { return name + "\t" + name + "\tii \t1\t" + status + "\n" }
	apt := hostplatform.PackageManagerAPT
	for _, test := range []struct {
		name    string
		manager hostplatform.PackageManager
		busy    bool
		rows    string
		err     error
		journal string
		want    transport.UnfinishedPackagesResponse
	}{
		{name: "nothing", manager: apt, rows: row("nginx", finishInstalled), journal: "tmp.i",
			want: transport.UnfinishedPackagesResponse{State: "none"}},
		{name: "two kinds", manager: apt, rows: row("nginx", finishHalf) + row("redis-server", finishReinstreq) + row("bash", finishInstalled),
			want: transport.UnfinishedPackagesResponse{State: "unfinished", Packages: []string{"nginx", "redis-server"}, Reinstall: []string{"redis-server"}}},
		{name: "only the journal", manager: apt, rows: row("nginx", finishInstalled), journal: "0007",
			want: transport.UnfinishedPackagesResponse{State: "unfinished"}},
		{name: "busy", manager: apt, busy: true, err: errors.New("must not be asked"),
			want: transport.UnfinishedPackagesResponse{State: "busy", Holder: &transport.PackageManagerHolder{}}},
		{name: "no answer", manager: apt, err: errors.New("exit status 2"), want: transport.UnfinishedPackagesResponse{State: "unknown"}},
		{name: "an empty list is no answer", manager: apt, want: transport.UnfinishedPackagesResponse{State: "unknown"}},
		{name: "not built for pacman", manager: hostplatform.PackageManagerPacman, want: transport.UnfinishedPackagesResponse{State: "unsupported"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			finishReadingHost(t, test.manager, test.busy, test.rows, test.err)
			if test.journal != "" {
				if err := os.WriteFile(filepath.Join(dpkgUpdatesDir, test.journal), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var got transport.UnfinishedPackagesResponse
			if err := (&Agent{}).UnfinishedPackagesV1(&transport.Empty{}, &got); err != nil {
				t.Fatal(err)
			}
			if got.State != test.want.State || !slices.Equal(got.Packages, test.want.Packages) || !slices.Equal(got.Reinstall, test.want.Reinstall) || (got.Holder != nil) != (test.want.Holder != nil) {
				t.Fatalf("got %+v", got)
			}
			// The screens read lists, never null.
			if raw, _ := json.Marshal(got); strings.Contains(string(raw), "null") {
				t.Fatalf("wire %s", raw)
			}
		})
	}
}

// The work is refused without its own job, and only one job runs at a time.
func TestFinishPackagesNeedsItsOwnJob(t *testing.T) {
	ran := 0
	old := finishPackagesOnHost
	t.Cleanup(func() { finishPackagesOnHost = old })
	finishPackagesOnHost = func(context.Context) transport.FinishPackagesResponse {
		ran++
		return transport.FinishPackagesResponse{Outcome: transport.FinishPackagesFinished}
	}
	for _, req := range []*transport.FinishPackagesRequest{nil, {}} {
		var got transport.FinishPackagesResponse
		if err := (&Agent{}).FinishPackagesV1(req, &got); err != nil || got.Outcome != transport.FinishPackagesNotStarted || got.Reason == "" || ran != 0 {
			t.Fatalf("%+v: %+v %v ran=%d", req, got, err, ran)
		}
	}
	manager, _ := newMutationTestManager(t)
	begin := func(request, owner string) (*ServiceMutationJob, error) {
		return manager.begin(&ServiceMutationBeginRequest{RequestID: request, OwnerID: owner, Kind: packageFinishJobKind, Target: packageFinishJobTarget})
	}
	if _, err := begin(testMutationRequestID, testMutationOwnerID); err != nil {
		t.Fatal(err)
	}
	if _, err := begin(strings.Repeat("b", len(testMutationRequestID)), testMutationOwnerID); err == nil {
		t.Fatal("a second press was admitted beside the first")
	}
	_, done, err := manager.acquireStep(ServiceMutationBinding{MutationRequestID: testMutationRequestID, MutationOwnerID: testMutationOwnerID},
		newServiceMutationStepClaim(serviceMutationStepFinishPackages, packageFinishJobTarget, "", "finish"))
	if err != nil {
		t.Fatal(err)
	}
	done()
}

func configVersions(rows ...string) func(context.Context, []string) (string, error) {
	return func(context.Context, []string) (string, error) { return strings.Join(rows, "\n") + "\n", nil }
}

func TestPackageFinishHoldsAProgramThatWasNeverSetUp(t *testing.T) {
	for _, test := range []struct {
		name     string
		names    []string
		rows     []string
		active   string
		services []string
		units    []string
	}{
		{"never set up", []string{"postfix", "nginx"}, []string{"postfix\t\t" + finishUnpacked}, "", []string{"postfix"}, packageStartGuardUnits["postfix"]},
		{"an upgrade", []string{"postfix"}, []string{"postfix\t3.10.4-1\t" + finishUnpacked}, "", nil, nil},
		{"waits for a trigger", []string{"postfix"}, []string{"postfix\t\tinstall ok triggers-pending"}, "", nil, nil},
		{"it runs", []string{"postfix"}, []string{"postfix\t\t" + finishHalf}, "postfix.service", nil, nil},
		{"a part of Dovecot", []string{"dovecot-imapd"}, []string{"dovecot-imapd\t\t" + finishReinstreq}, "", []string{"dovecot"}, packageStartGuardUnits["dovecot"]},
		{"Exim's daemon", []string{"exim4-daemon-heavy"}, []string{"exim4-daemon-heavy\t\t" + finishHalf}, "", []string{"exim"}, packageStartGuardUnits["exim"]},
		{"a program that is not held", []string{"nginx"}, nil, "", nil, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := newFakeStartGuardHost()
			for _, units := range packageStartGuardUnits {
				for _, unit := range units {
					host.installed[unit] = true
				}
			}
			host.active[test.active] = test.active != ""
			hold, err := beginPackageFinishHold(context.Background(), host.ops(), test.names, configVersions(test.rows...))
			if err != nil || !slices.Equal(hold.services, test.services) {
				t.Fatalf("held %q err=%v", hold.services, err)
			}
			for _, unit := range test.units {
				if !host.masked[unit] {
					t.Errorf("%s is not held", unit)
				}
			}
			if len(test.units) == 0 && (len(host.masked) != 0 || host.marker != nil) {
				t.Fatalf("masked %v marker %s", host.masked, host.marker)
			}
			// The package's own start opens nothing, and the marker lets the
			// component's install go on from here.
			host.packageInstall(test.units...)
			for _, unit := range test.units {
				if host.active[unit] {
					t.Errorf("%s came up", unit)
				}
			}
			if err := hold.end(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(test.services) == 1 {
				resumed, err := resumePackageStartGuard(host.ops(), test.services[0])
				if err != nil || !resumed.wasResumed() || !slices.Equal(resumed.units, test.units) {
					t.Fatalf("the install does not continue: %+v %v", resumed, err)
				}
			}
		})
	}
}

// The state after a power cut in the middle of an install: the masks and the
// marker still stand, and stay.
func TestPackageFinishHoldKeepsAnInstallsOwnMarker(t *testing.T) {
	host := newFakeStartGuardHost()
	if _, err := beginPackageStartGuard(context.Background(), host.ops(), "vsftpd"); err != nil {
		t.Fatal(err)
	}
	marker := string(host.marker)
	hold, err := beginPackageFinishHold(context.Background(), host.ops(), []string{"vsftpd"}, configVersions("vsftpd\t\t"+finishUnpacked))
	if err != nil || !slices.Equal(hold.services, []string{"vsftpd"}) || string(host.marker) != marker || !host.masked["vsftpd.service"] {
		t.Fatalf("hold %+v marker %s err=%v", hold, host.marker, err)
	}
}

func TestPackageFinishHoldRefusesWhatItCannotRead(t *testing.T) {
	host := newFakeStartGuardHost()
	for _, configured := range []func(context.Context, []string) (string, error){
		configVersions("another\t\t" + finishUnpacked),
		func(context.Context, []string) (string, error) { return "", errors.New("exit status 1") },
	} {
		if _, err := beginPackageFinishHold(context.Background(), host.ops(), []string{"postfix"}, configured); err == nil || len(host.masked) != 0 {
			t.Fatalf("err=%v masked=%v", err, host.masked)
		}
	}
	host.installed["postfix.service"], host.failMask = true, "postfix.service"
	if _, err := beginPackageFinishHold(context.Background(), host.ops(), []string{"postfix"}, configVersions("postfix\t\t"+finishUnpacked)); err == nil || len(host.masked) != 0 {
		t.Fatalf("a mask that failed: err=%v masked=%v", err, host.masked)
	}
}

func TestPackageFinishHoldsDNSOnlyForTheWork(t *testing.T) {
	unit := func(load, file string, masked, active bool) *fakeBINDInstallUnit {
		return &fakeBINDInstallUnit{loadState: load, unitFileState: file, masked: masked, active: active}
	}
	for _, test := range []struct {
		name   string
		units  map[string]*fakeBINDInstallUnit
		pkg    string
		held   bool // masked while the work runs
		masked bool // masked afterwards
	}{
		{"PowerDNS never set up", map[string]*fakeBINDInstallUnit{"pdns.service": unit("loaded", "enabled", false, false)}, "pdns-server", true, false},
		{"PowerDNS masked by its install", map[string]*fakeBINDInstallUnit{"pdns.service": unit("loaded", "enabled", true, false)}, "pdns-server", true, true},
		{"BIND never set up", map[string]*fakeBINDInstallUnit{"named.service": unit("loaded", "enabled", false, false), "bind9.service": unit("not-found", "", false, false)}, "bind9", true, false},
		{"BIND runs", map[string]*fakeBINDInstallUnit{"named.service": unit("loaded", "enabled", false, true), "bind9.service": unit("loaded", "enabled", false, true)}, "bind9", false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			systemd, recoveries := newFakeBINDInstallSystemd(test.units), 0
			dns := fakeBINDInstallGuardOps(systemd, &recoveries)
			ops := newFakeStartGuardHost().ops()
			ops.runSystemd, ops.recoveryContext = dns.runSystemd, dns.recoveryContext
			hold, err := beginPackageFinishHold(context.Background(), ops, []string{test.pkg}, configVersions(test.pkg+"\t\t"+finishUnpacked))
			if err != nil || len(hold.services) != 0 {
				t.Fatalf("hold %+v err=%v", hold, err)
			}
			for name, unit := range test.units {
				if unit.masked != test.held {
					t.Errorf("%s masked=%v while the work runs", name, unit.masked)
				}
			}
			if err := hold.end(context.Background()); err != nil {
				t.Fatal(err)
			}
			for name, unit := range test.units {
				if unit.masked != test.masked || (test.held && unit.active) {
					t.Errorf("%s afterwards: %+v", name, unit)
				}
				if test.held && !test.masked && unit.loadState == "loaded" && unit.unitFileState != "disabled" {
					t.Errorf("%s would start with the server: %+v", name, unit)
				}
			}
		})
	}
}
