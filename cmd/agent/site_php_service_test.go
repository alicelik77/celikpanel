package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a part 2: the Agent's writer of a site's own PHP service, one recoverable
// operation, and its removal at a site's deletion. Nothing here starts a real
// PHP-FPM or unit: every systemctl call, the proof and the ping are seams.

type perSitePHPHost struct {
	calls      []string
	failOn     string // a systemctl call ("enable", "disable", "daemon-reload") that fails
	active     string // what "systemctl show ActiveState" answers
	proofFails bool
	pingFails  bool
	testFails  bool
	// socketUnsafe: the socket folder's check refuses with this reason.
	socketUnsafe string
	// unitFileState: what "systemctl show UnitFileState" answers.
	unitFileState string
	// dropIns: what "systemctl show DropInPaths" answers (R3a fourth fix
	// round, minor 4: the unit's drop-ins as systemd loaded them).
	dropIns string
	order   []string
	units   string
	configs string
	runtime string
}

func fakePerSitePHPHost(t *testing.T) *perSitePHPHost {
	t.Helper()
	h := &perSitePHPHost{active: "inactive", units: t.TempDir(), configs: t.TempDir(), runtime: t.TempDir()}
	oldCaps, oldProgram, oldPrepare, oldSlice, oldSessions := perSitePHPCaps, perSitePHPProgramPresent, perSitePHPPrepareSandbox, perSitePHPEnsureSlice, perSitePHPSessions
	oldTest, oldProve, oldPing, oldSettle, oldRuntime := perSitePHPConfigTest, perSitePHPProve, perSitePHPPingSocket, perSitePHPSettle, perSitePHPRuntimeRoot
	oldSystemctl, oldLookup, oldRefusal, oldSupport := appUnitSystemctl, serviceAppLookupAccountByName, sandboxFolderRefusal, siteSliceHostSupport
	oldUnitDir, oldLedger := perSitePHPUnitDir, sandboxLedgerPath
	oldDirOwner, oldSocketCheck := perSitePHPConfigDirOwner, perSitePHPSocketCheck
	oldVersionLocked, oldRemoveFolder := perSitePHPVersionLocked, perSitePHPRemoveSocketFolder
	// R3a fifth fix round (minor 3): no version is under the security
	// emergency's lock here unless a test says so.
	perSitePHPVersionLocked = func(string) (bool, error) { return false, nil }
	// alpha.157 eighth fix round: the socket folder's removal is the real one,
	// with this test's account as root (site_php_socket_folder_test.go).
	perSitePHPRemoveSocketFolder = removeSocketFolderAsThisTest
	restoreConfigs := services.SetPerSitePHPConfigDirForTest(h.configs)
	// R3a fix round: the configurations' folder is this test's own ("root"
	// here), and the socket folder's check answers as h says.
	perSitePHPConfigDirOwner = [2]int{os.Getuid(), os.Getgid()}
	perSitePHPSocketCheck = func(siteID, uid int) error {
		h.order = append(h.order, "socket check")
		if h.socketUnsafe != "" {
			return &sandboxbind.PHPSocketRefusal{Reason: h.socketUnsafe}
		}
		return nil
	}
	t.Cleanup(func() {
		perSitePHPConfigDirOwner, perSitePHPSocketCheck = oldDirOwner, oldSocketCheck
		perSitePHPVersionLocked, perSitePHPRemoveSocketFolder = oldVersionLocked, oldRemoveFolder
		perSitePHPCaps, perSitePHPProgramPresent, perSitePHPPrepareSandbox, perSitePHPEnsureSlice, perSitePHPSessions = oldCaps, oldProgram, oldPrepare, oldSlice, oldSessions
		perSitePHPConfigTest, perSitePHPProve, perSitePHPPingSocket, perSitePHPSettle, perSitePHPRuntimeRoot = oldTest, oldProve, oldPing, oldSettle, oldRuntime
		appUnitSystemctl, serviceAppLookupAccountByName, sandboxFolderRefusal, siteSliceHostSupport = oldSystemctl, oldLookup, oldRefusal, oldSupport
		perSitePHPUnitDir, sandboxLedgerPath = oldUnitDir, oldLedger
		restoreConfigs()
	})
	perSitePHPUnitDir = h.units
	perSitePHPRuntimeRoot = h.runtime
	sandboxLedgerPath = filepath.Join(t.TempDir(), "native-files.json")
	perSitePHPSettle = 0
	siteSliceHostSupport = func() string { return "" }
	perSitePHPCaps = func(context.Context) sitesandbox.Caps {
		return sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	}
	perSitePHPProgramPresent = func(string) bool { return true }
	perSitePHPPrepareSandbox = func(sitesandbox.Caps) error { h.order = append(h.order, "prepare"); return nil }
	perSitePHPEnsureSlice = func(*transport.SiteSlice) error { h.order = append(h.order, "slice"); return nil }
	perSitePHPSessions = func(serviceAppAccount) error { h.order = append(h.order, "sessions"); return nil }
	perSitePHPConfigTest = func(_ serviceAppAccount, program, config string) error {
		h.order = append(h.order, "check "+filepath.Base(program))
		if h.testFails {
			return errors.New("ERROR: [pool site12] unknown entry")
		}
		return nil
	}
	perSitePHPProve = func(context.Context, sitesandbox.Profile, sitesandbox.Caps) sitesandbox.ProofResult {
		h.order = append(h.order, "prove")
		if h.proofFails {
			return sitesandbox.ProofResult{Code: sitesandbox.ProofUnreadable, Detail: "a property differs"}
		}
		return sitesandbox.ProofResult{OK: true}
	}
	perSitePHPPingSocket = func(socket, path string) error {
		h.order = append(h.order, "ping "+socket+" "+path)
		if h.pingFails {
			return errors.New("the socket does not accept a connection")
		}
		return nil
	}
	serviceAppLookupAccountByName = func(name, home string) (serviceAppAccount, error) {
		return serviceAppAccount{Name: name, Group: name, UID: 1005, GID: 1005, Home: home}, nil
	}
	sandboxFolderRefusal = func(string, int) (string, string) { return "", "" }
	appUnitSystemctl = func(args ...string) ([]byte, error) {
		call := strings.Join(args, " ")
		if args[0] == "show" {
			if strings.Contains(call, "--property=UnitFileState") {
				return []byte(h.unitFileState + "\n"), nil
			}
			if strings.HasSuffix(call, " --property=DropInPaths") {
				return []byte("DropInPaths=" + h.dropIns + "\n"), nil
			}
			return []byte(h.active + "\n"), nil
		}
		h.calls = append(h.calls, call)
		h.order = append(h.order, "systemctl "+call)
		if h.failOn != "" && strings.HasPrefix(call, h.failOn) {
			return []byte("Job failed"), errors.New("exit status 1")
		}
		return nil, nil
	}
	return h
}

func perSitePHPFixtureRequest() perSitePHPRequest {
	return perSitePHPRequest{
		SiteID: 12, Username: "shop_example_com", Version: "8.4",
		Home:  "/var/www/celikpanel/subscriptions/3/sites/7",
		Slice: &transport.SiteSlice{SiteID: 12, Domain: "shop.example.com", MemoryMB: 1024, Tasks: 256, CPUPercent: 100},
	}
}

// removeFixturePHPService is the deletion's removal of the fixture's site,
// with its account and home (alpha.157 thirteenth fix round).
func removeFixturePHPService() ([]string, error) {
	req := perSitePHPFixtureRequest()
	return removePerSitePHPService(req.SiteID, req.Username, req.Home)
}

func (h *perSitePHPHost) unitFile() string   { return filepath.Join(h.units, "celikphp-12.service") }
func (h *perSitePHPHost) configFile() string { return filepath.Join(h.configs, "12.conf") }

func TestASitesPHPServiceIsWrittenStartedAndProvenBeforeItsSocketIsGiven(t *testing.T) {
	h := fakePerSitePHPHost(t)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"prepare", "slice", "sessions", "check php-fpm8.4",
		"systemctl daemon-reload", "systemctl reset-failed celikphp-12.service", "systemctl enable celikphp-12.service", "systemctl start celikphp-12.service",
		"prove", "socket check", "ping /run/celikphp/12/php.sock /celikpanel-fpm-ping",
	}
	if !reflect.DeepEqual(h.order, want) {
		t.Fatalf("order:\n got %q\nwant %q", h.order, want)
	}
	unit, err := os.ReadFile(h.unitFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(unit), services.ManagedHeaderPrefixHash) ||
		!strings.Contains(string(unit), "\nExecStart=/usr/sbin/php-fpm8.4 -F -O -y "+h.configFile()+"\n") ||
		!strings.Contains(string(unit), "\nSlice=celiksite_12.slice\n") {
		t.Fatalf("unit:\n%s", unit)
	}
	config, err := os.ReadFile(h.configFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(config), services.ManagedHeaderPrefixINI) || !strings.Contains(string(config), "\n[site12]\nlisten = /run/celikphp/12/fpm/php.sock\n") {
		t.Fatalf("configuration:\n%s", config)
	}
	for path, mode := range map[string]os.FileMode{h.unitFile(): 0o644, h.configFile(): 0o640} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
			t.Errorf("%s: %v %v, want %v", path, info.Mode().Perm(), err, mode)
		}
	}
	ledger := readSandboxLedger()
	if ledger[h.unitFile()].Kind != perSitePHPUnitLedgerKind || ledger[h.configFile()].Kind != perSitePHPConfigLedgerKind {
		t.Fatalf("ledger: %+v", ledger)
	}
	// A second write of the same site changes nothing on disk and is proven again.
	h.order = nil
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	again, _ := os.ReadFile(h.unitFile())
	if string(again) != string(unit) {
		t.Fatal("a repeated write changed the unit")
	}
}

// Every failure point of the operation leaves nothing of it behind.
func TestEveryFailureOfTheWriterLeavesNoHalfMadeService(t *testing.T) {
	for _, c := range []struct {
		name     string
		set      func(*perSitePHPHost)
		code     string
		systemct []string
	}{
		{"the FPM program refuses the configuration", func(h *perSitePHPHost) { h.testFails = true }, PerSitePHPConfigRefused, nil},
		// R3a fourth fix round (SF-1): enable (never reenable), then start.
		{"the links are refused", func(h *perSitePHPHost) { h.failOn = "enable" }, PerSitePHPNotStarted,
			[]string{"daemon-reload", "reset-failed celikphp-12.service", "enable celikphp-12.service", "disable celikphp-12.service", "daemon-reload"}},
		{"the start fails", func(h *perSitePHPHost) { h.failOn = "start" }, PerSitePHPNotStarted,
			[]string{"daemon-reload", "reset-failed celikphp-12.service", "enable celikphp-12.service", "start celikphp-12.service", "disable --now celikphp-12.service", "daemon-reload"}},
		{"the proof fails", func(h *perSitePHPHost) { h.proofFails = true }, PerSitePHPProofFailed,
			[]string{"daemon-reload", "reset-failed celikphp-12.service", "enable celikphp-12.service", "start celikphp-12.service", "disable --now celikphp-12.service", "daemon-reload"}},
		{"the ping does not answer", func(h *perSitePHPHost) { h.pingFails = true }, PerSitePHPPingFailed,
			[]string{"daemon-reload", "reset-failed celikphp-12.service", "enable celikphp-12.service", "start celikphp-12.service", "disable --now celikphp-12.service", "daemon-reload"}},
		// The undo still removes both files and reloads again (that reload
		// fails here too, so the error says the undo did not finish).
		{"daemon-reload fails", func(h *perSitePHPHost) { h.failOn = "daemon-reload" }, PerSitePHPNotStarted,
			[]string{"daemon-reload", "daemon-reload"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			c.set(h)
			err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
			var e *perSitePHPError
			if !errors.As(err, &e) || e.Code != c.code {
				t.Fatalf("error = %v, want %s", err, c.code)
			}
			if c.name != "daemon-reload fails" && !e.Undone {
				t.Fatalf("not undone: %v", err)
			}
			if !reflect.DeepEqual(h.calls, c.systemct) {
				t.Fatalf("systemctl calls:\n got %q\nwant %q", h.calls, c.systemct)
			}
			for _, path := range []string{h.unitFile(), h.configFile()} {
				if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("%s is left: %v", path, err)
				}
			}
			for path := range readSandboxLedger() {
				if strings.Contains(path, "celikphp") || strings.HasSuffix(path, "12.conf") {
					t.Errorf("ledger row left: %s", path)
				}
			}
			for _, step := range h.order {
				if strings.HasPrefix(step, "ping") && c.code != PerSitePHPPingFailed {
					t.Errorf("pinged after a failure: %q", h.order)
				}
			}
		})
	}
}

// A file that is not CelikPanel's at either path is kept: the operation stops
// before anything starts and takes back only its own write.
func TestAnOwnersFileInTheWayStopsTheWriterAndIsKept(t *testing.T) {
	h := fakePerSitePHPHost(t)
	// The owner's own edit of this site's unit (R3a third fix round, MINOR-2:
	// a unit file already there must run the site's account and bind its home).
	owner := "[Unit]\nDescription=mine\n[Service]\nUser=shop_example_com\n" +
		"BindPaths=" + sitesandbox.BindSource("celikphp-12.service") + ":/var/www/celikpanel/subscriptions/3/sites/7\n"
	if err := os.WriteFile(h.unitFile(), []byte(owner), 0o644); err != nil {
		t.Fatal(err)
	}
	err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
	var e *perSitePHPError
	if !errors.As(err, &e) || e.Code != PerSitePHPFileKept || !e.Undone {
		t.Fatalf("error = %v", err)
	}
	if got, _ := os.ReadFile(h.unitFile()); string(got) != owner {
		t.Fatalf("the owner's unit was changed: %q", got)
	}
	if _, err := os.Lstat(h.configFile()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the configuration this attempt wrote is left: %v", err)
	}
	if len(h.calls) != 0 {
		t.Fatalf("systemctl was called: %q", h.calls)
	}
}

// A host that cannot hold a site's limits, or lacks the version's program, is
// refused before anything changes.
func TestTheWriterRefusesAHostThatCannotHoldIt(t *testing.T) {
	for name, set := range map[string]func(){
		"no cgroup v2":   func() { siteSliceHostSupport = func() string { return "cgroup v2" } },
		"no FPM program": func() { perSitePHPProgramPresent = func(string) bool { return false } },
		"systemd unknown": func() {
			perSitePHPCaps = func(context.Context) sitesandbox.Caps { return sitesandbox.Caps{} }
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			set()
			if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err == nil {
				t.Fatal("refusal expected")
			}
			if len(h.order) != 0 || len(h.calls) != 0 {
				t.Fatalf("something ran: %q %q", h.order, h.calls)
			}
			if entries, _ := os.ReadDir(h.units); len(entries) != 0 {
				t.Fatalf("a unit was written: %v", entries)
			}
		})
	}
}

// A deletion: a shared-form site's deletion touches nothing (no systemctl
// call); a site's own service is stopped and disabled before its files go.
func TestADeletedSiteNeverLeavesItsPHPServiceRunning(t *testing.T) {
	h := fakePerSitePHPHost(t)
	if aside, err := removeFixturePHPService(); err != nil || aside != nil || len(h.calls) != 0 {
		t.Fatalf("a site without its own service: %v %v %q", aside, err, h.calls)
	}
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(h.runtime, "12"), 0o711); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	aside, err := removeFixturePHPService()
	if err != nil || len(aside) != 0 {
		t.Fatalf("remove: %v %v", aside, err)
	}
	want := []string{"disable --now celikphp-12.service", "daemon-reload", "reset-failed celikphp-12.service"}
	if !reflect.DeepEqual(h.calls, want) {
		t.Fatalf("calls:\n got %q\nwant %q", h.calls, want)
	}
	for _, path := range []string{h.unitFile(), h.configFile(), filepath.Join(h.runtime, "12")} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is left: %v", path, err)
		}
	}
	if len(readSandboxLedger()) != 0 {
		t.Fatalf("ledger rows left: %+v", readSandboxLedger())
	}
}

func TestADeletionKeepsTheFilesOfAServiceThatDidNotStop(t *testing.T) {
	h := fakePerSitePHPHost(t)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	h.active = "deactivating"
	if _, err := removeFixturePHPService(); err == nil || !strings.Contains(err.Error(), "still deactivating") {
		t.Fatalf("error = %v", err)
	}
	for _, path := range []string{h.unitFile(), h.configFile()} {
		if _, err := os.Lstat(path); err != nil {
			t.Errorf("%s was removed while the service ran: %v", path, err)
		}
	}
}

func TestADeletionMovesAnOwnersChangesAsideAndNeverLoadsThem(t *testing.T) {
	h := fakePerSitePHPHost(t)
	if err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest()); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(h.configFile(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("php_admin_value[memory_limit] = 512M\n")
	_ = f.Close()
	if err := os.MkdirAll(h.unitFile()+".d", 0o755); err != nil {
		t.Fatal(err)
	}
	aside, err := removeFixturePHPService()
	if err != nil || len(aside) != 2 {
		t.Fatalf("aside = %q, %v", aside, err)
	}
	for _, name := range aside {
		if !strings.Contains(name, ".celikpanel-aside-") {
			t.Errorf("aside name %s", name)
		}
	}
	for _, path := range []string{h.unitFile(), h.configFile(), h.unitFile() + ".d"} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is left under its loaded name: %v", path, err)
		}
	}
}

// The ping speaks FastCGI to a socket and accepts only "pong".
func TestThePingAcceptsOnlyPong(t *testing.T) {
	for name, answer := range map[string]struct {
		stdout string
		ok     bool
	}{
		"pong":           {"Content-type: text/plain;charset=UTF-8\r\nExpires: Thu, 01 Jan 1970 00:00:00 GMT\r\n\r\npong", true},
		"no ping path":   {"Status: 404 Not Found\r\nContent-type: text/html\r\n\r\nFile not found.\n", false},
		"something else": {"Content-type: text/html\r\n\r\n<html></html>", false},
	} {
		t.Run(name, func(t *testing.T) {
			socket := filepath.Join(t.TempDir(), "php.sock")
			listener, err := net.Listen("unix", socket)
			if err != nil {
				t.Skip("no unix sockets here:", err)
			}
			defer listener.Close()
			got := make(chan map[string]string, 1)
			go fakeFPM(listener, answer.stdout, got)
			err = fastCGIPing(socket, services.PerSitePHPPingPath)
			if (err == nil) != answer.ok {
				t.Fatalf("ping = %v", err)
			}
			params := <-got
			if params["SCRIPT_NAME"] != "/celikpanel-fpm-ping" || params["REQUEST_METHOD"] != "GET" {
				t.Fatalf("params %v", params)
			}
		})
	}
	if err := fastCGIPing(filepath.Join(t.TempDir(), "none.sock"), "/x"); err == nil {
		t.Fatal("a missing socket answered")
	}
}

// fakeFPM reads one FastCGI request and answers stdout.
func fakeFPM(l net.Listener, stdout string, got chan<- map[string]string) {
	conn, err := l.Accept()
	if err != nil {
		got <- nil
		return
	}
	defer conn.Close()
	params := map[string]string{}
	header := make([]byte, 8)
	for {
		if _, err := io.ReadFull(conn, header); err != nil {
			got <- params
			return
		}
		length := int(header[4])<<8 | int(header[5])
		body := make([]byte, length+int(header[6]))
		if _, err := io.ReadFull(conn, body); err != nil {
			got <- params
			return
		}
		body = body[:length]
		if header[1] == fcgiParams {
			for len(body) > 0 {
				n, rest := int(body[0]), body[1:]
				v, rest := int(rest[0]), rest[1:]
				params[string(rest[:n])] = string(rest[n : n+v])
				body = rest[n+v:]
			}
		}
		if header[1] == fcgiStdin && length == 0 {
			break
		}
	}
	var out bytes.Buffer
	writeFastCGIRecord(&out, fcgiStdout, []byte(stdout))
	writeFastCGIRecord(&out, fcgiStdout, nil)
	writeFastCGIRecord(&out, fcgiEndRequest, make([]byte, 8))
	_, _ = conn.Write(out.Bytes())
	got <- params
}
