//go:build linux

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/hostplatform"
)

// heldPackageManager is an apt-get that says it started, then works until the
// test lets it finish. A killed one never writes "finished".
type heldPackageManager struct {
	path, dir string
}

func newHeldPackageManager(t *testing.T) heldPackageManager {
	t.Helper()
	dir := t.TempDir()
	held := heldPackageManager{path: filepath.Join(dir, "apt-get"), dir: dir}
	script := `#!/bin/sh
echo x >> "` + dir + `/started"
i=0
while [ ! -e "` + dir + `/go" ]; do
  i=$((i+1)); [ "$i" -gt 1000 ] && exit 9
  sleep 0.02
done
echo done > "` + dir + `/finished"
echo "Setting up bind9"
`
	if err := os.WriteFile(held.path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return held
}

func (held heldPackageManager) starts() int {
	raw, _ := os.ReadFile(filepath.Join(held.dir, "started"))
	return strings.Count(string(raw), "x")
}

func (held heldPackageManager) finished() bool {
	_, err := os.Stat(filepath.Join(held.dir, "finished"))
	return err == nil
}

func (held heldPackageManager) letGo(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(held.dir, "go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func waitUntil(t *testing.T, what string, ready func() bool) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if ready() {
			return
		}
	}
	t.Fatalf("%s did not happen", what)
}

type packageRunAnswer struct {
	out []byte
	err error
}

// The lab of 25 December 2026: the lease could not be renewed while the
// package manager worked. The run is left to finish, nothing further of the
// operation starts, and the operation then ends with its recorded reason.
func TestPackageRunSurvivesALeaseThatEnds(t *testing.T) {
	for _, test := range []struct {
		name, code string
		end        func(*testing.T, *serviceMutationManager)
	}{
		{"the renewal is late", serviceMutationErrorLeaseExpired, func(t *testing.T, manager *serviceMutationManager) {
			manager.mu.Lock()
			late := manager.now().Add(serviceMutationLeaseDuration + time.Second)
			manager.now = func() time.Time { return late }
			runtime := manager.active
			manager.mu.Unlock()
			manager.expire(runtime)
		}},
		{"the waiting panel gives up", "panel_restarted_during_mutation", func(t *testing.T, manager *serviceMutationManager) {
			if _, err := manager.cancelJob(&ServiceMutationCancelRequest{
				RequestID: testMutationRequestID, ExpectedOwner: testMutationOwnerID, Reason: "panel_gave_up",
			}); err != nil {
				t.Error(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			manager, _ := newMutationTestManager(t)
			beginMutationTestJob(t, manager)
			ctx, done, err := manager.acquireStep(ServiceMutationBinding{
				MutationRequestID: testMutationRequestID, MutationOwnerID: testMutationOwnerID,
			}, nginxInstallTestStepClaim())
			if err != nil {
				t.Fatal(err)
			}
			apt := newHeldPackageManager(t)
			answered := make(chan packageRunAnswer, 1)
			go func() {
				out, err := runServiceMutationCombinedOutput(ctx, apt.path, "install", "-y", "nginx")
				answered <- packageRunAnswer{out, err}
			}()
			waitUntil(t, "the package run's start", func() bool {
				job := manager.status(testMutationRequestID)
				return apt.starts() == 1 && job != nil && job.WorkerPID != 0
			})
			test.end(t, manager)
			if ctx.Err() == nil {
				t.Fatal("the operation did not end; this test proves nothing")
			}
			select {
			case answer := <-answered:
				t.Fatalf("the package run ended with the lease: finished=%v out=%q err=%v", apt.finished(), answer.out, answer.err)
			case <-time.After(300 * time.Millisecond):
			}
			if job := manager.status(testMutationRequestID); job.Status != serviceMutationStatusCancelling || job.WorkerPID == 0 {
				t.Fatalf("the operation hides the run that still works: %+v", job)
			}
			apt.letGo(t)
			answer := <-answered
			if answer.err != nil || !strings.Contains(string(answer.out), "Setting up bind9") || !apt.finished() {
				t.Fatalf("the package run's true result was lost: out=%q err=%v", answer.out, answer.err)
			}
			// Nothing further starts, a package run least of all.
			if out, err := runServiceMutationCombinedOutput(ctx, apt.path, "install", "-y", "nginx"); err == nil || apt.starts() != 1 {
				t.Fatalf("an ended operation started a second package run: starts=%d out=%q err=%v", apt.starts(), out, err)
			}
			if _, err := runServiceMutationCombinedOutput(ctx, "/bin/true"); err == nil {
				t.Fatal("an ended operation ran its next command")
			}
			done()
			job := manager.status(testMutationRequestID)
			if job == nil || job.Status != serviceMutationStatusFailed || job.ErrorCode != test.code || job.WorkerPID != 0 {
				t.Fatalf("the operation did not end with its reason: %+v", job)
			}
		})
	}
}

// A caller's own time limit does not reach a package change either; a
// read-only call keeps its limit, so a hanging simulation still ends.
func TestPackageRunHasNoClockAndAReadOnlyCallKeepsIts(t *testing.T) {
	apt := newHeldPackageManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	answered := make(chan error, 1)
	go func() {
		_, err := serviceMutationCommand(ctx, apt.path, "-y", "install", "bind9").CombinedOutput()
		answered <- err
	}()
	<-ctx.Done()
	select {
	case err := <-answered:
		t.Fatalf("the package run was ended by the caller's limit: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	apt.letGo(t)
	if err := <-answered; err != nil || !apt.finished() {
		t.Fatalf("package run finished=%v err=%v", apt.finished(), err)
	}

	simulated := newHeldPackageManager(t)
	short, stop := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer stop()
	if _, err := serviceMutationCommand(short, simulated.path, "-s", "install", "bind9").CombinedOutput(); err == nil || simulated.finished() {
		t.Fatalf("a hanging simulation was not ended: %v", err)
	}
}

// A run whose process could not be written down is waited for, not killed,
// and says why it was not recorded.
func TestPackageRunThatCannotBeRecordedIsLeftToFinish(t *testing.T) {
	manager, _ := newMutationTestManager(t)
	beginMutationTestJob(t, manager)
	ctx, done, err := manager.acquireStep(ServiceMutationBinding{
		MutationRequestID: testMutationRequestID, MutationOwnerID: testMutationOwnerID,
	}, nginxInstallTestStepClaim())
	if err != nil {
		t.Fatal(err)
	}
	previousHook := serviceMutationWorkerFaultHook
	t.Cleanup(func() { serviceMutationWorkerFaultHook = previousHook })
	// Another worker's identity stands in the record, so this one is refused.
	serviceMutationWorkerFaultHook = func(_ string, _ *exec.Cmd) error {
		manager.mu.Lock()
		manager.active.job.WorkerPID = 1
		manager.mu.Unlock()
		return nil
	}
	apt := newHeldPackageManager(t)
	apt.letGo(t)
	out, err := runServiceMutationCombinedOutput(ctx, apt.path, "install", "-y", "nginx")
	manager.mu.Lock()
	manager.active.job.WorkerPID = 0
	manager.mu.Unlock()
	if err == nil || !strings.Contains(err.Error(), "persist privileged worker identity") ||
		!apt.finished() || !strings.Contains(string(out), "Setting up bind9") {
		t.Fatalf("finished=%v out=%q err=%v", apt.finished(), out, err)
	}
	done()
}

func TestChangesPackages(t *testing.T) {
	for _, test := range []struct {
		command string
		want    bool
	}{
		{"/usr/bin/apt-get install -y -o Dpkg::Options::=--force-confold nginx", true},
		{"apt-get update -o Dir::Etc::sourceparts=/dev/null", true},
		{"apt-get -o APT::Get::List-Cleanup=0 update", true},
		{"apt-get purge -y -o APT::Get::AutomaticRemove=false bind9", true},
		{"apt-get autoremove -y", true},
		{"apt-get a-verb-of-tomorrow", true},
		{"apt-get install -s -y nginx", false},
		{"apt-get --simulate install nginx", false},
		{"apt-get --version", false},
		{"apt list --upgradable", false},
		{"apt-cache policy nginx", false},
		{"dpkg --configure -a", true},
		{"dpkg --add-architecture i386", true},
		{"dpkg --audit", false},
		{"dpkg -l nginx", false},
		{"dpkg-query -W nginx", false},
		{"dpkg-statoverride --list", false},
		{"pacman -Syu --noconfirm --needed nginx", true},
		{"pacman -Sy", true},
		{"pacman -Rns --noconfirm nginx", true},
		{"pacman -U /tmp/a.pkg.tar.zst", true},
		{"pacman -Syup --print-format %n nginx", false},
		{"pacman -Si nginx", false},
		{"pacman -Ss nginx", false},
		{"pacman -Qi nginx", false},
		{"pacman -Qu", false},
		{"dnf install -y nginx", true},
		{"dnf --assumeno install nginx", false},
		{"dnf repolist", false},
		{"systemctl enable nginx", false},
	} {
		words := strings.Fields(test.command)
		if got := changesPackages(words[0], words[1:]); got != test.want {
			t.Errorf("changesPackages(%q)=%v want %v", test.command, got, test.want)
		}
	}
}

// apt refuses every change after a run that was cut off: the owner reads
// what happened and the one command, in place of the package manager's line.
func TestInterruptedPackageRunNamesTheOneCommand(t *testing.T) {
	const want = "A package installation on this server stopped before it was finished, so the server's package manager refuses every new change until that one is finished. The server owner runs `sudo dpkg --configure -a` on the server, waits until it ends, then starts the same change again."
	for _, line := range []string{
		"E: dpkg was interrupted, you must manually run 'sudo dpkg --configure -a' to correct the problem. ",
		"E: dpkg kesildi, sorunu düzeltmek için 'dpkg --configure -a' komutunu elle çalıştırmalısınız. ",
	} {
		err := newPackageManagerCommandError([]string{"bind9"}, []byte("Reading package lists...\n"+line+"\n"), errors.New("exit status 100"))
		if got := operatorSentenceOf(err); got != want {
			t.Fatalf("sentence=%q", got)
		}
	}
	other := newPackageManagerCommandError([]string{"bind9"}, []byte("E: Unable to locate package bind9\n"), errors.New("exit status 100"))
	if got := operatorSentenceOf(other); strings.Contains(got, "dpkg --configure") || !strings.Contains(got, "Unable to locate package") {
		t.Fatalf("another failure lost its reason: %q", got)
	}
}

// withUnfinishedPackages answers in place of dpkg's own list and counts how
// often it was asked.
func withUnfinishedPackages(t *testing.T, state unfinishedPackages) *int {
	t.Helper()
	asked := 0
	previous := unfinishedAfterFailedRun
	unfinishedAfterFailedRun = func(context.Context, hostplatform.Profile) unfinishedPackages { asked++; return state }
	t.Cleanup(func() { unfinishedAfterFailedRun = previous })
	return &asked
}

func markedPackages(names ...string) unfinishedPackages {
	return unfinishedPackages{names: names, reinstall: names}
}

const dpkgReinstallOutput = `Setting up nginx (1.28.0-6ubuntu1) ...
dpkg: error processing package redis-server (--configure):
 package is in a very bad inconsistent state; you should
 reinstall it before attempting configuration
Errors were encountered while processing:
 redis-server
E: Sub-process /usr/bin/dpkg returned an error code (1)
`

// A package cut off while it was unpacking (dpkg's reinstreq): the command
// that works is the reinstall, and it names every package dpkg marks, also
// those the output did not reach.
func TestAHalfUnpackedPackageNamesTheReinstall(t *testing.T) {
	apt := hostplatform.Profile{PackageManager: hostplatform.PackageManagerAPT}
	asked := withUnfinishedPackages(t, markedPackages("redis-server", "libssl3:amd64"))
	err := packageManagerFailure(context.Background(), apt, []string{"nginx"}, []byte(dpkgReinstallOutput), errors.New("exit status 100"))
	sentence := operatorSentenceOf(err)
	if !strings.Contains(sentence, "`sudo apt-get install --reinstall redis-server libssl3:amd64`") || strings.Contains(sentence, "--configure") {
		t.Fatalf("sentence=%q", sentence)
	}
	// The Panel reads the same command out of what crosses to it.
	for _, text := range []string{err.Error(), dnsEngineSwitchIncompleteText(err)} {
		if got := hostcmd.ReadPackageRepair(text); got.Command() != "sudo apt-get install --reinstall redis-server libssl3:amd64" {
			t.Fatalf("command=%q from %q", got.Command(), text)
		}
	}
	// An interrupted run whose list marks a package: both, in the order that works.
	err = packageManagerFailure(context.Background(), apt, []string{"nginx"},
		[]byte("E: dpkg was interrupted, you must manually run 'sudo dpkg --configure -a' to correct the problem.\n"), errors.New("exit status 100"))
	if got := hostcmd.ReadPackageRepair(err.Error()).Command(); got != "sudo dpkg --configure -a; sudo apt-get install --reinstall redis-server libssl3:amd64" {
		t.Fatalf("command=%q", got)
	}
	if *asked != 2 {
		t.Fatalf("dpkg's list was read %d times for two failed runs", *asked)
	}
}

// The run's output need not say it: when dpkg itself was ended ("exited
// unexpectedly", the first setup with PowerDNS), or a package's own script
// failed, only dpkg's list shows that something is unfinished. The repair is
// offered, and the package manager's own reason stays beside it.
func TestAFailedRunReadsWhatDpkgItselfLists(t *testing.T) {
	apt := hostplatform.Profile{PackageManager: hostplatform.PackageManagerAPT}
	const ended = "Unpacking pdns-server (5.0.2-1build1) ...\nE: Sub-process /usr/bin/dpkg exited unexpectedly\n"
	for _, test := range []struct {
		name, command string
		state         unfinishedPackages
	}{
		{"unpacked, not set up", "sudo dpkg --configure -a", unfinishedPackages{names: []string{"pdns-server"}}},
		{"cut off while unpacking", "sudo apt-get install --reinstall pdns-server", markedPackages("pdns-server")},
		{"both", "sudo dpkg --configure -a; sudo apt-get install --reinstall pdns-server",
			unfinishedPackages{names: []string{"libluajit-5.1-2:amd64", "pdns-server"}, reinstall: []string{"pdns-server"}}},
		{"only the journal", "sudo dpkg --configure -a", unfinishedPackages{interrupted: true}},
	} {
		asked := withUnfinishedPackages(t, test.state)
		err := packageManagerFailure(context.Background(), apt, []string{"pdns-server"}, []byte(ended), errors.New("exit status 100"))
		for _, text := range []string{err.Error(), dnsEngineSwitchIncompleteText(err)} {
			if got := hostcmd.ReadPackageRepair(text).Command(); got != test.command {
				t.Errorf("%s: command=%q from %q", test.name, got, text)
			}
			if !strings.Contains(text, "dpkg exited unexpectedly") {
				t.Errorf("%s: the reason is lost in %q", test.name, text)
			}
		}
		if *asked != 1 {
			t.Errorf("%s: dpkg's list was read %d times", test.name, *asked)
		}
	}
	// Nothing unfinished: another failure keeps only its own reason.
	withUnfinishedPackages(t, unfinishedPackages{})
	err := packageManagerFailure(context.Background(), apt, []string{"nginx"}, []byte("E: Unable to locate package nginx\n"), errors.New("exit status 100"))
	if hostcmd.ReadPackageRepair(err.Error()).Needed() || !strings.Contains(operatorSentenceOf(err), "Unable to locate package nginx") {
		t.Fatalf("err=%v", err)
	}
	// Another family's packages are not dpkg's.
	asked := withUnfinishedPackages(t, markedPackages("nginx"))
	pacman := hostplatform.Profile{PackageManager: hostplatform.PackageManagerPacman}
	if err := packageManagerFailure(context.Background(), pacman, []string{"nginx"}, []byte("error: failed\n"), errors.New("exit status 1")); *asked != 0 || strings.Contains(err.Error(), "--reinstall") {
		t.Fatalf("asked=%d err=%v", *asked, err)
	}
}

// A removal meets the same refusal and says the same sentence.
func TestARemovalThatMeetsAnInterruptedRunNamesTheCommand(t *testing.T) {
	for _, test := range []struct {
		name, out, command string
		marked             []string
	}{
		{"interrupted", "E: dpkg was interrupted, you must manually run 'sudo dpkg --configure -a' to correct the problem.\n", "sudo dpkg --configure -a", nil},
		{"half unpacked", strings.ReplaceAll(strings.ReplaceAll(dpkgReinstallOutput, "--configure", "--purge"), "configuration", "a removal"),
			"sudo apt-get install --reinstall redis-server", []string{"redis-server"}},
		{"dpkg was ended", "E: Sub-process /usr/bin/dpkg exited unexpectedly\n", "sudo apt-get install --reinstall redis-server", []string{"redis-server"}},
	} {
		executor := packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get",
			mutate: func(context.Context, []string, string, ...string) ([]byte, error) {
				return []byte(test.out), errors.New("exit status 100")
			},
			unfinished: func(context.Context) unfinishedPackages { return markedPackages(test.marked...) }}
		_, err := executor.remove(context.Background(), packageRemovalPlan{Remove: []string{"nginx"}})
		if err == nil || !strings.Contains(operatorSentenceOf(err), "`"+test.command+"`") {
			t.Fatalf("%s: err=%v", test.name, err)
		}
		var resp UninstallServiceResponse
		failUninstallRemoval(&resp, err, true)
		if got := hostcmd.ReadPackageRepair(resp.Error).Command(); got != test.command {
			t.Fatalf("%s: the panel reads %q out of %q", test.name, got, resp.Error)
		}
	}
	// Any other refusal keeps its own words.
	executor := packageRemovalExecutor{family: "apt", tool: "/usr/bin/apt-get",
		mutate: func(context.Context, []string, string, ...string) ([]byte, error) {
			return []byte("E: Held packages\n"), errors.New("exit status 100")
		}}
	if _, err := executor.remove(context.Background(), packageRemovalPlan{Remove: []string{"nginx"}}); err == nil || err.Error() != "exit status 100: E: Held packages" {
		t.Fatalf("err=%v", err)
	}
}

func TestDpkgsListNamesThePackagesToReinstall(t *testing.T) {
	rows := parseDpkgInventory("nginx\tnginx\tii \t1.0\tinstall ok installed\n" +
		"redis-server\tredis-server\tiHR\t2.0\tinstall reinstreq half-installed\n" +
		"libssl3:amd64\tlibssl3\tiUR\t3.0\tinstall reinstreq unpacked\n" +
		"postfix\tpostfix\tiF \t4.0\tinstall ok half-configured\n")
	if got := (packageInventory{family: "apt", dpkg: rows}).dpkgReinstall(); !slices.Equal(got, []string{"redis-server", "libssl3:amd64"}) {
		t.Fatalf("got %v", got)
	}
}
