package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/transport"
)

// TestMain isolates ledger and supervisor tests from package-manager locks on
// the machine running the test binary. Production keeps the real host probe.
// TestMain, ledger ve supervisor testlerini test ikilisini çalıştıran makinenin
// paket yöneticisi kilitlerinden yalıtır. Üretim gerçek host probunu korur.
// Native mail acceptance retains the real package-manager and readiness probes.
// Its test entrypoint separately refuses non-QEMU or installed-panel hosts.
func TestMain(m *testing.M) {
	nativeV3 := runtime.GOOS == "linux" && os.Getenv("CELIKPANEL_V3_NATIVE_TRIAL") == "pdns-switch__intent__after-write__paired-primary__peer-reachable"
	if !nativeV3 && os.Getenv("CELIKPANEL_DISPOSABLE_MAIL_VM") != "debian13-20260911" {
		packageManagerMutationBusyProbe = func() (bool, error) { return false, nil }
		packageManagerAdmissionBusyProbe = packageManagerMutationBusyProbe
	}
	// The same isolation, for the other thing these tests read off the machine:
	// whether the host has finished starting. Startup recovery asks, and when
	// the answer is "still starting" it correctly defers the decision to a
	// goroutine that waits for the host. A test that reloads a manager and
	// asserts the decision was made then returns before the goroutine runs,
	// t.TempDir() removes the state directory underneath it, and the run fails
	// with a missing lock directory - at random, because the answer depends on
	// the machine running the tests rather than on anything the test set up.
	//
	// Ten test files reload a manager that way. Pinning them one at a time
	// would be the same mistake this codebase keeps finding: fixing where it
	// was found and leaving the sibling. So the default is here, once, beside
	// the probe that was already pinned for exactly this reason. The one file
	// that is ABOUT readiness - host_boot_recovery_test.go - overrides it per
	// test to drive all three answers, and always did.
	//
	// Ayni yalitim, bu testlerin makineden okudugu diger sey icin: makinenin
	// acilisinin bitip bitmedigi. On test dosyasi yoneticiyi bu sekilde yeniden
	// yukluyor; onlari tek tek sabitlemek, bu kod tabaninin surekli buldugu
	// hatanin ayni olurdu. Varsayilan burada, bir kez.
	if !nativeV3 && os.Getenv("CELIKPANEL_DISPOSABLE_MAIL_VM") != "debian13-20260911" {
		hostRecoveryProbe = func() (hostRecoveryReadiness, error) { return hostRecoveryDecideNow, nil }
	}
	// R4a: a program's start path puts its port in the reach table on the
	// machine (site_reach.go). The tests of those paths do not reach the
	// machine's table; site_reach_test.go tests the host functions with
	// their paths in a test folder.
	reachEnsurePorts = func(reachAccount, ...int) error { return nil }
	reachForgetPorts = func(string, bool, ...int) error { return nil }
	reachAddDatabasePorts = func(...int) error { return nil }
	// The tests of other things keep their sites in temporary folders
	// without the root-only mark; the proof of a site's step is tested on its
	// own, with the proof on, in site_step_proof_linux_test.go.
	siteStepProofOff = true
	// A Node.js site's account is read by name (reachEnsureRunAs); the test
	// accounts do not exist on the machine, so they read as not a site's.
	reachLookupName = func(name string) (reachAccount, error) { return reachAccount{Name: name}, nil }
	// Unit tests exercise the mutation coordinator on portability builds, where
	// production deliberately refuses every host mutation.
	if runtime.GOOS != "linux" {
		verifyServiceMutationSecurityPolicy = func() error { return nil }
	}
	// No test reads the machine's own PostgreSQL clusters to decide where a
	// statement goes (alpha.127); the tests about it set their own.
	pgStatementClusters = func() ([]transport.PostgreSQLCluster, bool) { return nil, false }
	// Outside the disposable VM trials no test may reach a real CA.
	if !nativeV3 && os.Getenv("CELIKPANEL_DISPOSABLE_MAIL_VM") != "debian13-20260911" {
		blockRealCertificateAuthority()
	}
	// R4c: no test makes a root of the machine (or a test folder) a mount
	// point of its own; site_view_root_mounts_test.go tests the step's and the
	// views' use of it with its own seams, and sandboxbind tests the mounts
	// themselves.
	siteViewEnsureRoot = func(string) (sandboxbind.RootStep, error) { return sandboxbind.RootInOwnGroup, nil }
	fileAccessEnsureRoot = siteViewEnsureRoot
	// The site sandbox's native files (the helper copy, the egress table)
	// go to a throwaway folder, never /usr/lib/celikpanel-sandbox, and the
	// app-folder walk, which reads the real hosting tree, passes unless a
	// test sets its own (sandbox_helper_test.go).
	sandboxDir, err := os.MkdirTemp("", "celikpanel-sandbox-test-")
	if err != nil {
		panic(err)
	}
	sandboxEgressDir = sandboxDir
	sandboxLedgerPath = filepath.Join(sandboxDir, "native-files.json")
	sandboxFolderRefusal = func(string, int) (string, string) { return "", "" }
	sandboxHelperSource = filepath.Join(sandboxDir, "agent-under-test")
	if err := os.WriteFile(sandboxHelperSource, []byte("#!/bin/false\n"), 0o755); err != nil {
		panic(err)
	}
	sandboxEgressDir = filepath.Join(sandboxDir, "celikpanel-sandbox")
	sandboxUnits := filepath.Join(sandboxDir, "systemd")
	if err := os.MkdirAll(sandboxUnits, 0o755); err != nil {
		panic(err)
	}
	sandboxUnitDir = func() (string, error) { return sandboxUnits, nil }
	sandboxDaemonReload = func() error { return nil }
	// A faked systemctl never unloads a unit: do not wait for it.
	transientUnloadWait = 0
	// R4b: the filtered account files go to the throwaway folder, never
	// /etc/celikpanel-passwd; no task test reads the machine's BPF support
	// (site_account_view_test.go and site_tasks_r4b_fix_test.go set their own).
	accountViewRoot = filepath.Join(sandboxDir, "celikpanel-passwd")
	siteTaskSocketBind = func() bool { return false }
	// The test accounts are not in the machine's /etc/passwd, which the
	// filter refuses (the correction round's S5): a task or the site view step
	// writes no account files unless a test sets its own
	// (site_account_view_test.go, site_tasks_r4b_fix_test.go, site_view_step_test.go).
	siteTaskAccountView = func(string) error { return nil }
	siteViewAccountView = func(string) error { return nil }
	siteTaskRenderFailedPath = filepath.Join(sandboxDir, "site-task-render-failed.json")
	// Where the tests do not run as root (CI), nothing can be given to root:
	// the account files keep the test's own owner and the private mail maps
	// get only their mode (the tests that check root's ownership run as root).
	if os.Geteuid() != 0 {
		accountViewChown = func(string, int, int) error { return nil }
		privateMailMapOwner = func() *secureConfigOwner { return nil }
	}
	code := m.Run()
	_ = os.RemoveAll(sandboxDir)
	os.Exit(code)
}
