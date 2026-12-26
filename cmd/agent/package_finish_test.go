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
	fixOut       []string        // one output per failing try, then success
	missing      []string        // what apt adds, because an unfinished package needs it
	needsRemoval []string        // apt refuses with --no-remove and names them without
	againOut     []string        // one output per failing reinstall, then success
	unseen       []string        // marked in dpkg's list, but nothing apt calls broken
	offered      *aptSimulation  // what --reinstall would do; nil: exactly the names
	calls        []string
	hold         packageFinishHold
	holdErr      error
	holdAddedErr error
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
			return unfinishedPackages{names: inventory.dpkgUnfinished(), reinstall: inventory.dpkgReinstall(), present: inventory.dpkgPresent(), interrupted: h.interrupted}, nil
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
		holdAdded: func(_ context.Context, _ *packageFinishHold, added []string, _ unfinishedPackages) error {
			call("hold added", added)
			return h.holdAddedErr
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
		refresh: func(context.Context) { call("refresh now", nil) },
		simulate: func(_ context.Context, args []string) (aptSimulation, error) {
			if at := slices.Index(args, "--reinstall"); at >= 0 {
				if !slices.Contains(args, "--no-remove") {
					return aptSimulation{}, errors.New("a reinstall was asked for without --no-remove")
				}
				call("simulate again", args[at+1:])
				if h.offered != nil {
					return *h.offered, nil
				}
				return aptSimulation{Installed: args[at+1:]}, nil
			}
			if !slices.Contains(args, "--no-remove") {
				call("read removals", nil)
				return aptSimulation{Removed: h.needsRemoval}, nil
			}
			call("simulate", nil)
			if len(h.needsRemoval) > 0 {
				return aptSimulation{}, errors.New("APT simulation failed: exit status 100: E: Packages need to be removed but remove is disabled.")
			}
			inventory, sim := h.inventory(), h.sim
			marked := slices.DeleteFunc(inventory.dpkgReinstall(), func(name string) bool { return slices.Contains(h.unseen, name) })
			sim.Installed = slices.Concat(sim.Installed, marked, h.missing)
			return sim, h.simErr
		},
		fixBroken: func(_ context.Context, names []string) ([]byte, error) {
			call("fix", names)
			if len(h.fixOut) > 0 {
				out := h.fixOut[0]
				h.fixOut = h.fixOut[1:]
				return []byte(out), errors.New("exit status 100")
			}
			for _, name := range names {
				if slices.Contains(h.unseen, name) {
					continue
				}
				if _, known := h.status[name]; !known {
					h.order = append(h.order, name)
				}
				h.status[name] = "install ok installed"
			}
			return nil, nil
		},
		reinstall: func(_ context.Context, names []string) ([]byte, error) {
			call("install again", names)
			if len(h.againOut) > 0 {
				out := h.againOut[0]
				h.againOut = h.againOut[1:]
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
		added         []string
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
			calls: []string{"hold redis-server", configured, "simulate", "hold added", "fix redis-server"}},
		{name: "several packages to install again", host: newFakeFinishHost("redis-server", finishReinstreq, "libssl3:amd64", finishReinstreq, "nginx", finishInstalled),
			outcome: transport.FinishPackagesFinished, packages: []string{"redis-server", "libssl3:amd64"},
			calls: []string{"hold redis-server libssl3:amd64", configured, "simulate", "hold added", "fix redis-server libssl3:amd64"}},
		{name: "both states together", host: newFakeFinishHost("redis-server", finishReinstreq, "nginx", finishHalf),
			outcome: transport.FinishPackagesFinished, packages: []string{"redis-server", "nginx"},
			calls: []string{"hold redis-server nginx", configured, "simulate", "hold added", "fix redis-server"}},
		{name: "a dependency is missing, nothing to install again", host: func() *fakeFinishHost {
			host := newFakeFinishHost("dovecot-sieve", finishUnpacked, "nginx", finishInstalled)
			host.refused["dovecot-sieve"], host.missing = true, []string{"dovecot-core"}
			host.configureErr = errors.New("exit status 1")
			host.configureOut = "dpkg: dependency problems prevent configuration of dovecot-sieve:\n"
			return host
		}(), outcome: transport.FinishPackagesFinished, packages: []string{"dovecot-sieve"}, added: []string{"dovecot-core"},
			calls: []string{"hold dovecot-sieve", configured, "simulate", "hold added dovecot-core", "fix dovecot-sieve dovecot-core"}},
		{name: "one to install again and one missing", host: func() *fakeFinishHost {
			host := newFakeFinishHost("libsodium23:amd64", finishReinstreq, "dovecot-sieve", finishUnpacked, "gone", "deinstall ok config-files")
			host.refused["dovecot-sieve"], host.missing = true, []string{"dovecot-core", "gone"}
			return host
		}(), outcome: transport.FinishPackagesFinished, packages: []string{"libsodium23:amd64", "dovecot-sieve"}, added: []string{"dovecot-core", "gone"},
			calls: []string{"hold libsodium23:amd64 dovecot-sieve", configured, "simulate", "hold added dovecot-core gone",
				"fix libsodium23:amd64 dovecot-sieve dovecot-core gone"}},
		{name: "a program that would arrive cannot be held: apt does not start", host: func() *fakeFinishHost {
			host := newFakeFinishHost("dovecot-sieve", finishUnpacked)
			host.refused["dovecot-sieve"], host.missing = true, []string{"dovecot-core"}
			host.holdAddedErr = errors.New("keep dovecot stopped: refused")
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"dovecot-sieve"}, remaining: []string{"dovecot-sieve"},
			reason: "keep dovecot stopped", calls: []string{"hold dovecot-sieve", configured, "simulate", "hold added dovecot-core"}},
		{name: "the missing one would upgrade an installed package", host: func() *fakeFinishHost {
			host := newFakeFinishHost("dovecot-sieve", finishUnpacked, "openssl", finishInstalled)
			host.refused["dovecot-sieve"], host.missing = true, []string{"dovecot-core"}
			host.sim.Installed, host.sim.Upgrades = []string{"openssl"}, map[string]aptUpgrade{"openssl": {From: "1", To: "2"}}
			return host
		}(), outcome: transport.FinishPackagesNeedsMore, packages: []string{"dovecot-sieve"}, remaining: []string{"dovecot-sieve"},
			more: []string{"openssl"}, calls: []string{"hold dovecot-sieve", configured, "simulate"}},
		{name: "nothing unfinished", host: newFakeFinishHost("nginx", finishInstalled, "old", "deinstall ok config-files"),
			outcome: transport.FinishPackagesNothing},
		{name: "another package manager works", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishUnpacked)
			host.busy = true
			return host
		}(), outcome: transport.FinishPackagesBusy},
		{name: "a removal would be needed", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq)
			host.needsRemoval = []string{"apache2"}
			return host
		}(), outcome: transport.FinishPackagesNeedsMore, packages: []string{"nginx"}, remaining: []string{"nginx"},
			removes: []string{"apache2"}, calls: []string{"hold nginx", configured, "simulate", "read removals"}},
		{name: "another package would be upgraded", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq, "openssl", finishInstalled)
			host.sim.Installed = []string{"openssl"}
			return host
		}(), outcome: transport.FinishPackagesNeedsMore, packages: []string{"nginx"}, remaining: []string{"nginx"},
			more: []string{"openssl"}, calls: []string{"hold nginx", configured, "simulate"}},
		{name: "apt cannot do it", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq)
			host.simErr = errors.New("APT simulation failed: exit status 100: E: The package nginx needs to be reinstalled, but I can't find an archive for it.")
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"nginx"},
			reason: "can't find an archive", calls: []string{"hold nginx", configured, "simulate", "read removals", "refresh now", "simulate", "read removals"}},
		{name: "the sources do not offer the marked package", host: func() *fakeFinishHost {
			host := newFakeFinishHost("pdns-server", "install reinstreq unpacked")
			host.unseen, host.offered = []string{"pdns-server"}, &aptSimulation{}
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"pdns-server"}, remaining: []string{"pdns-server"},
			reason: "do not offer pdns-server", calls: []string{"hold pdns-server", configured, "simulate", "simulate again pdns-server", "refresh now", "simulate again pdns-server"}},
		{name: "the second step failed: no third one starts", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishReinstreq)
			host.fixOut = []string{"E: You don't have enough free space in /var/cache/apt/archives/.\n"}
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"nginx"},
			reason: "enough free space", calls: []string{"hold nginx", configured, "simulate", "hold added", "fix nginx"}},
		{name: "unpacked and still marked: apt sees nothing broken, it is installed again by name", host: func() *fakeFinishHost {
			host := newFakeFinishHost("pdns-server", "install reinstreq unpacked", "nginx", finishInstalled)
			host.unseen, host.configureErr = []string{"pdns-server"}, errors.New("exit status 1")
			host.configureOut = dpkgReinstallOutput
			return host
		}(), outcome: transport.FinishPackagesFinished, packages: []string{"pdns-server"},
			calls: []string{"hold pdns-server", configured, "simulate", "simulate again pdns-server", "install again pdns-server"}},
		{name: "one apt brings and one only the name brings", host: func() *fakeFinishHost {
			host := newFakeFinishHost("pdns-server", "install reinstreq unpacked", "redis-server", finishReinstreq)
			host.unseen = []string{"pdns-server"}
			return host
		}(), outcome: transport.FinishPackagesFinished, packages: []string{"pdns-server", "redis-server"},
			calls: []string{"hold pdns-server redis-server", configured, "simulate", "hold added", "fix pdns-server redis-server",
				"simulate again pdns-server", "install again pdns-server"}},
		{name: "installing it again would remove a package", host: func() *fakeFinishHost {
			host := newFakeFinishHost("pdns-server", "install reinstreq unpacked")
			host.unseen, host.offered = []string{"pdns-server"}, &aptSimulation{Installed: []string{"pdns-server"}, Removed: []string{"bind9"}}
			return host
		}(), outcome: transport.FinishPackagesNeedsMore, packages: []string{"pdns-server"}, remaining: []string{"pdns-server"}, removes: []string{"bind9"},
			calls: []string{"hold pdns-server", configured, "simulate", "simulate again pdns-server"}},
		{name: "installing it again would change another package", host: func() *fakeFinishHost {
			host := newFakeFinishHost("pdns-server", "install reinstreq unpacked", "openssl", finishInstalled)
			host.unseen, host.offered = []string{"pdns-server"}, &aptSimulation{Installed: []string{"pdns-server", "openssl"}}
			return host
		}(), outcome: transport.FinishPackagesNeedsMore, packages: []string{"pdns-server"}, remaining: []string{"pdns-server"}, more: []string{"openssl"},
			calls: []string{"hold pdns-server", configured, "simulate", "simulate again pdns-server"}},
		{name: "installing it again would bring a package dpkg does not name", host: func() *fakeFinishHost {
			host := newFakeFinishHost("pdns-server", "install reinstreq unpacked")
			host.unseen, host.offered = []string{"pdns-server"}, &aptSimulation{Installed: []string{"pdns-server", "liblua5.4-0"}}
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"pdns-server"}, remaining: []string{"pdns-server"},
			reason: "would also install liblua5.4-0", calls: []string{"hold pdns-server", configured, "simulate", "simulate again pdns-server"}},
		{name: "the mirror moved on for the reinstall", host: func() *fakeFinishHost {
			host := newFakeFinishHost("pdns-server", "install reinstreq unpacked")
			host.unseen, host.againOut = []string{"pdns-server"}, []string{"E: Failed to fetch http://mirror.example.test/pdns.deb  404  Not Found"}
			return host
		}(), outcome: transport.FinishPackagesFinished, packages: []string{"pdns-server"},
			calls: []string{"hold pdns-server", configured, "simulate", "simulate again pdns-server", "install again pdns-server", "refresh now",
				"simulate again pdns-server", "install again pdns-server"}},
		{name: "still unfinished afterwards", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", finishHalf)
			host.refused["nginx"] = true
			host.configureErr = errors.New("exit status 1")
			host.configureOut = "dpkg: error processing package nginx (--configure):\n installed nginx package post-installation script subprocess returned error exit status 1\n"
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"nginx"},
			reason: "post-installation script", calls: []string{"hold nginx", configured, "simulate"}},
		{name: "dpkg answers success and the package is still unfinished", host: func() *fakeFinishHost {
			host := newFakeFinishHost("nginx", "deinstall ok half-configured")
			host.refused["nginx"] = true
			return host
		}(), outcome: transport.FinishPackagesUnfinished, packages: []string{"nginx"}, remaining: []string{"nginx"},
			calls: []string{"hold nginx", configured, "simulate"}},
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
			host.fixOut = []string{"E: Failed to fetch http://mirror.example.test/nginx.deb  404  Not Found"}
			return host
		}(), outcome: transport.FinishPackagesFinished, packages: []string{"nginx"},
			calls: []string{"hold nginx", configured, "simulate", "hold added", "fix nginx", "refresh now", "simulate", "hold added", "fix nginx"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := test.host.finisher().finish(context.Background())
			if got.Outcome != test.outcome || !slices.Equal(got.Packages, test.packages) || !slices.Equal(got.Remaining, test.remaining) ||
				!slices.Equal(got.Removes, test.removes) || !slices.Equal(got.Changes, test.more) || !slices.Equal(got.Added, test.added) {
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
	cutOff.fixBroken = func(context.Context, []string) ([]byte, error) {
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
	configure, fix := dpkgConfigureArgs(), aptFixBrokenArgs()
	if !changesPackages("/usr/bin/dpkg", configure) || !changesPackages("/usr/bin/apt-get", fix) {
		t.Fatal("the runner does not know a finishing command as a package change")
	}
	if changesPackages("/usr/bin/dpkg", []string{"--audit"}) || changesPackages("/usr/bin/apt-get", aptSimulateArgs(fix)) {
		t.Fatal("a reading counts as a package change")
	}
	for _, want := range []string{"--no-remove", "--no-install-recommends", "--fix-broken", "-y", "Dpkg::Options::=--force-confold"} {
		if !slices.Contains(fix, want) {
			t.Errorf("apt-get %q misses %s", fix, want)
		}
	}
	again := aptReinstallArgs([]string{"pdns-server"})
	if !changesPackages("/usr/bin/apt-get", again) || changesPackages("/usr/bin/apt-get", aptSimulateArgs(again)) ||
		!slices.Contains(again, "--no-remove") || !slices.Contains(again, "--reinstall") || again[len(again)-1] != "pdns-server" {
		t.Fatalf("%q", again)
	}
	// "--fix-broken" names no package: one named beside a missing dependency
	// makes apt refuse.
	if !slices.Contains(configure, "--force-confold") || !strings.HasPrefix(fix[len(fix)-1], "--") {
		t.Fatalf("%q %q", configure, fix)
	}
	if reading := aptRemovalReadingArgs(); slices.Contains(reading, "--no-remove") || len(reading) != len(fix)-1 {
		t.Fatalf("%q", reading)
	}
	if env := aptInstallEnv(nil, []string{"nginx"}); !slices.Contains(env, "DEBIAN_FRONTEND=noninteractive") {
		t.Fatalf("environment %q", env)
	}
}

// Only an installed package that is not the work counts as "more"; the version
// of one that is installed again may move.
func TestFinishPackagesComparesNamesWithTheirArchitecture(t *testing.T) {
	native := aptPackageName("libssl3:amd64")
	sim := aptSimulation{Installed: []string{native, "libssl3:i386", "libc6:i386"}, Upgrades: map[string]aptUpgrade{native: {From: "1", To: "2"}}}
	state := unfinishedPackages{reinstall: []string{"libssl3:amd64"}, present: []string{"libssl3:amd64", "libssl3:i386"}}
	if added, more := fixBrokenPlan(sim, state); !slices.Equal(more, []string{"libssl3:i386"}) || !slices.Equal(added, []string{"libc6:i386"}) {
		t.Fatalf("added %q more %q", added, more)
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

// A program that arrives with a missing package gets the same care, and one
// the run already holds is not held twice.
func TestPackageFinishHoldsAProgramThatArrives(t *testing.T) {
	for _, test := range []struct {
		name     string
		before   unfinishedPackages
		rows     []string
		added    []string
		services []string
	}{
		{"its program arrives", unfinishedPackages{names: []string{"libsodium23"}, present: []string{"libsodium23"}}, nil, []string{"libssl3", "postfix"}, []string{"postfix"}},
		{"held already", unfinishedPackages{names: []string{"dovecot-sieve"}, present: []string{"dovecot-sieve"}}, []string{"dovecot-sieve\t\t" + finishUnpacked}, []string{"dovecot-core"}, []string{"dovecot"}},
		{"another part was finished, the program itself arrives", unfinishedPackages{names: []string{"exim4-base"}, present: []string{"exim4-base", "exim4-config"}}, []string{"exim4-base\t4.98-1\t" + finishUnpacked}, []string{"exim4-daemon-light"}, []string{"exim"}},
		{"the owner's stopped program gets a new part", unfinishedPackages{names: []string{"libsodium23"}, present: []string{"libsodium23", "dovecot-core"}}, nil, []string{"dovecot-lua"}, nil},
		{"an upgrade of the owner's program brings a new part", unfinishedPackages{names: []string{"dovecot-core"}, present: []string{"dovecot-core"}}, []string{"dovecot-core\t2.4\t" + finishUnpacked}, []string{"dovecot-lua"}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := newFakeStartGuardHost()
			for _, units := range packageStartGuardUnits {
				for _, unit := range units {
					host.installed[unit] = true
				}
			}
			hold, err := beginPackageFinishHold(context.Background(), host.ops(), test.before.names, configVersions(test.rows...))
			if err != nil {
				t.Fatal(err)
			}
			marker := string(host.marker)
			if err := hold.addMissing(context.Background(), host.ops(), test.added, test.before); err != nil || !slices.Equal(hold.services, test.services) {
				t.Fatalf("held %q err=%v", hold.services, err)
			}
			if marker != "" && string(host.marker) != marker {
				t.Fatalf("a second marker: %s", host.marker)
			}
			if len(test.services) == 0 {
				if len(host.masked) != 0 {
					t.Fatalf("masked %v", host.masked)
				}
				return
			}
			for _, unit := range packageStartGuardUnits[test.services[0]] {
				if !host.masked[unit] {
					t.Errorf("%s is not held", unit)
				}
			}
		})
	}
	host := newFakeStartGuardHost()
	host.installed["postfix.service"], host.failMask = true, "postfix.service"
	if err := new(packageFinishHold).addMissing(context.Background(), host.ops(), []string{"postfix"}, unfinishedPackages{}); err == nil {
		t.Fatal("a mask that failed was not told")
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
