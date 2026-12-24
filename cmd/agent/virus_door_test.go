package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/transport"
	"github.com/alicelik/celikpanel/internal/virusdoor"
)

// doorHost is a server whose systemctl is answered here and whose files live
// below temporary folders.
type doorHost struct {
	t                *testing.T
	dir              string
	scanner, enabled string
	active           bool
	environment      string
	fail             string
	// dies: the Agent ends at the command that would fail.
	dies bool
	// told: systemd was reloaded.
	told     bool
	commands []string
}

func (h *doorHost) run(name string, args ...string) ([]byte, error) {
	line := name + " " + strings.Join(args, " ")
	if h.fail != "" && args[0] == h.fail {
		if h.dies {
			panic("the Agent ends")
		}
		return []byte("refused\n"), errors.New("exit status 1")
	}
	if args[0] == "show" {
		if strings.Contains(line, "UnitFileState") {
			return []byte("UnitFileState=" + h.enabled + "\n"), nil
		}
		return []byte(h.environment), nil
	}
	h.commands = append(h.commands, line)
	switch args[0] {
	case "enable":
		h.enabled, h.active = "enabled", true
	case "disable":
		h.enabled, h.active = "disabled", false
	case "daemon-reload":
		h.told = true
	}
	return nil, nil
}

func newDoorHost(t *testing.T) *doorHost {
	t.Helper()
	useSandboxHost(t, true)
	h := &doorHost{t: t, dir: t.TempDir(), scanner: transport.MailVirusScanning}
	source := filepath.Join(t.TempDir(), "agent")
	if err := os.WriteFile(source, []byte("agent binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir, conf, prog := appUnitDirOverride, virusDoorConfDir, virusDoorProgDir
	run, wait, listWait, here := virusDoorRun, virusDoorOpenWait, virusDoorListWait, virusDoorScannerHere
	lookup, write, from, sum := serviceAppLookupAccount, mailVirusWriteConfig, sandboxHelperSource, sandboxHelperSelfSum
	t.Cleanup(func() {
		appUnitDirOverride, virusDoorConfDir, virusDoorProgDir = dir, conf, prog
		virusDoorRun, virusDoorOpenWait, virusDoorListWait, virusDoorScannerHere = run, wait, listWait, here
		serviceAppLookupAccount, mailVirusWriteConfig, sandboxHelperSource, sandboxHelperSelfSum = lookup, write, from, sum
	})
	appUnitDirOverride, virusDoorRun, virusDoorOpenWait, virusDoorListWait = h.dir, h.run, 0, 0
	virusDoorReloadOwed, virusDoorReloaded = false, false
	virusDoorConfDir, virusDoorProgDir = filepath.Join(t.TempDir(), "door"), filepath.Join(t.TempDir(), "program")
	mailVirusWriteConfig, sandboxHelperSource, sandboxHelperSelfSum = os.WriteFile, source, ""
	virusDoorScannerHere = func() virusDoorScanner {
		s := clamAVDoorScanner()
		s.state = func(postconfRunner) (string, string) { return h.scanner, "" }
		s.answersAt = func(string) bool { return h.active && h.scanner == transport.MailVirusScanning }
		return s
	}
	serviceAppLookupAccount = func(target transport.ServiceAppTarget) (serviceAppAccount, error) {
		if target.Domain == "gone.example.test" {
			return serviceAppAccount{}, errors.New("no account")
		}
		return serviceAppAccount{Name: strings.ReplaceAll(target.Domain, ".", "_")}, nil
	}
	return h
}

var (
	doorShop = transport.VirusDoorProgram{Domain: "shop.example.test", DomainID: 7, Unit: "celikrt-3.service"}
	doorBlog = transport.VirusDoorProgram{Domain: "blog.example.test", DomainID: 8, Unit: "celiksvc-4.service"}
)

func (h *doorHost) sync(programs ...transport.VirusDoorProgram) (note string, err error) {
	h.t.Helper()
	h.commands = nil
	return syncVirusDoor(programs)
}

func (h *doorHost) must(programs ...transport.VirusDoorProgram) string {
	h.t.Helper()
	note, err := h.sync(programs...)
	if err != nil {
		h.t.Fatal(err)
	}
	return note
}

func (h *doorHost) names() []string {
	h.t.Helper()
	list, err := readVirusDoorList()
	if err != nil {
		h.t.Fatal(err)
	}
	return virusdoor.AccountNames(list)
}

func (h *doorHost) dropIn(p transport.VirusDoorProgram) string {
	return filepath.Join(h.dir, p.Unit+".d", virusDoorDropIn)
}

func exists(path string) bool { _, err := os.Lstat(path); return err == nil }

// The door stands while a program may pass, exactly for the accounts named,
// and leaves nothing behind.
func TestVirusDoorFollowsThePrograms(t *testing.T) {
	h := newDoorHost(t)
	previous := syscall.Umask(0o027) // the Agent's own
	t.Cleanup(func() { syscall.Umask(previous) })
	if h.must(); len(h.commands) != 0 || exists(virusDoorConfDir) || exists(virusDoorProgramPath()) {
		t.Fatalf("a server without a program got something: %q", h.commands)
	}
	h.must(doorShop, doorBlog)
	if got := h.names(); !slices.Equal(got, []string{"shop_example_test", "blog_example_test"}) {
		t.Fatalf("accounts %q", got)
	}
	if !slices.Contains(h.commands, "systemctl enable --now "+virusDoorPath) || !h.active {
		t.Fatalf("not started: %q", h.commands)
	}
	content, _ := os.ReadFile(h.dropIn(doorShop))
	if !strings.Contains(string(content), "\nEnvironment=CLAMD_SOCKET=/run/celikpanel-virus-door/scan.sock\n") {
		t.Fatalf("the program's variable: %s", content)
	}
	if copied, _ := os.ReadFile(virusDoorProgramPath()); string(copied) != "agent binary" {
		t.Fatalf("the door's program: %q", copied)
	}
	// The door runs as an account of its own: it must be able to read the
	// inner folder and run the program, whatever the Agent's umask.
	// What names a site is closed to every other account.
	for path, mode := range map[string]os.FileMode{
		virusDoorConfDir: 0o700, virusDoorListDir(): 0o755, virusDoorProgDir: 0o755, virusDoorProgramPath(): 0o755,
		h.dropIn(doorShop): 0o600, filepath.Dir(h.dropIn(doorShop)): 0o700,
	} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
			t.Fatalf("%s: %v %v", path, info, err)
		}
	}
	if err := os.Chmod(virusDoorConfDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Nothing to change: nothing is written, reloaded or restarted.
	if h.must(doorShop, doorBlog); !slices.Equal(h.commands, []string{"systemctl start " + virusDoorPath}) {
		t.Fatalf("a second sync ran %q", h.commands)
	}
	if info, err := os.Stat(virusDoorConfDir); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("an opened folder stayed open: %v %v", info, err)
	}
	h.must(doorBlog)
	if exists(h.dropIn(doorShop)) || exists(filepath.Dir(h.dropIn(doorShop))) || !exists(h.dropIn(doorBlog)) {
		t.Fatal("the program switched off kept its variable, or the other one lost it")
	}
	if got := h.names(); !slices.Equal(got, []string{"blog_example_test"}) {
		t.Fatalf("accounts %q", got)
	}
	h.must()
	left, _ := filepath.Glob(filepath.Join(h.dir, "*"))
	if len(left) != 0 || exists(virusDoorConfDir) || exists(virusDoorProgDir) || h.active {
		t.Fatalf("left behind: %q, commands %q", left, h.commands)
	}
}

// A new release's program and unit text reach a door that stands.
func TestVirusDoorTakesTheNewProgram(t *testing.T) {
	h := newDoorHost(t)
	h.must(doorShop)
	if err := os.WriteFile(sandboxHelperSource, []byte("the next agent"), 0o755); err != nil {
		t.Fatal(err)
	}
	sandboxHelperSelfSum = ""
	h.must(doorShop)
	if copied, _ := os.ReadFile(virusDoorProgramPath()); string(copied) != "the next agent" ||
		!slices.Contains(h.commands, "systemctl try-restart "+virusDoorPath+" "+virusDoorService) {
		t.Fatalf("%q %q", copied, h.commands)
	}
}

// What the server's owner wrote or changed stays: their lines on the list,
// their unit, their drop-in.
func TestVirusDoorKeepsWhatIsTheOwners(t *testing.T) {
	h := newDoorHost(t)
	h.must(doorShop)
	list, _ := readVirusDoorList()
	if err := os.WriteFile(virusDoorAccountsPath(), []byte(list+"mine  # my own program\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed := h.dropIn(doorShop)
	content, _ := os.ReadFile(changed)
	if err := os.WriteFile(changed, append(content, "Environment=MORE=1\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	note := h.must()
	if got := h.names(); !slices.Equal(got, []string{"mine"}) || !h.active {
		t.Fatalf("the owner's line: %q, standing %v", got, h.active)
	}
	if !exists(changed) || !strings.Contains(note, changed) {
		t.Fatalf("the owner's drop-in: %q", note)
	}
	if err := forgetVirusDoorAccount("mine"); err != nil || len(h.names()) != 0 {
		t.Fatalf("%v %q", err, h.names())
	}
}

// A door switched off by hand is left off, on every way through.
func TestVirusDoorSwitchedOffByHandStaysOff(t *testing.T) {
	h := newDoorHost(t)
	h.must(doorShop)
	h.enabled, h.active = "disabled", false
	if note := h.must(doorShop, doorBlog); h.active || !strings.Contains(note, "by hand") {
		t.Fatalf("%q %q", note, h.commands)
	}
	var state transport.VirusDoorState
	if err := (&Agent{}).VirusDoorStateV1(&transport.VirusDoorStateRequest{Program: doorShop}, &state); err != nil || state.Error != "" ||
		state.Door != transport.VirusDoorSwitchedOff || !state.Allowed || !state.Given {
		t.Fatalf("%v %+v", err, state)
	}
	if note := h.must(); !strings.Contains(note, "by hand") || !exists(filepath.Join(h.dir, virusDoorPath)) || exists(h.dropIn(doorShop)) || len(h.names()) != 0 {
		t.Fatalf("%q", note)
	}
}

// A program that cannot be placed takes no right from the others, and the
// right of a program switched off ends even when systemd refuses.
func TestVirusDoorListComesFirst(t *testing.T) {
	h := newDoorHost(t)
	gone := transport.VirusDoorProgram{Domain: "gone.example.test", DomainID: 9, Unit: "celikapp-9.service"}
	odd := transport.VirusDoorProgram{Domain: "shop.example.test", DomainID: 7, Unit: "ssh.service"}
	if _, err := h.sync(gone, odd, doorShop); err == nil || !strings.Contains(err.Error(), "gone.example.test") || !strings.Contains(err.Error(), "ssh.service") {
		t.Fatalf("%v", err)
	}
	if got := h.names(); !slices.Equal(got, []string{"shop_example_test"}) || exists(filepath.Join(h.dir, "ssh.service.d")) {
		t.Fatalf("accounts %q", got)
	}
	h.fail = "daemon-reload"
	if _, err := h.sync(); err == nil {
		t.Fatal("systemd's refusal was not reported")
	}
	if got := h.names(); len(got) != 0 {
		t.Fatalf("the right outlived the switch: %q", got)
	}
}

// Enabling that failed is tried again, not taken for the owner's wish.
func TestVirusDoorHalfFinishedIsFinished(t *testing.T) {
	h := newDoorHost(t)
	h.fail, h.enabled = "enable", "disabled"
	if _, err := h.sync(doorShop); err == nil {
		t.Fatal("the failure was not reported")
	}
	h.fail = ""
	if note := h.must(doorShop); !h.active || note != "" {
		t.Fatalf("%q %q", note, h.commands)
	}
}

// again is a new start of the Agent: what it only knew itself is gone.
func (h *doorHost) again() {
	h.fail, virusDoorReloadOwed, virusDoorReloaded = "", false, false
}

func (h *doorHost) died() {
	h.t.Helper()
	if recover() == nil {
		h.t.Fatal("the Agent did not end where the test wanted")
	}
}

// A change that was cut short at any step, by a refusal or by the end of the
// Agent, is finished by the next one, and nobody is said to have done it by
// hand.
func TestVirusDoorCutShortAnywhere(t *testing.T) {
	path := func(h *doorHost) string { return filepath.Join(h.dir, virusDoorPath) }
	up := []string{"daemon-reload", "enable"}
	down := []string{"disable", "stop", "daemon-reload"}
	for _, ends := range []bool{false, true} {
		for _, first := range []struct {
			switchOn bool
			steps    []string
		}{{true, up}, {false, down}} {
			for _, step := range first.steps {
				for _, then := range []bool{true, false} {
					name := fmt.Sprintf("on=%v %s ends=%v then on=%v", first.switchOn, step, ends, then)
					t.Run(name, func(t *testing.T) {
						h := newDoorHost(t)
						h.enabled = "disabled"
						var programs []transport.VirusDoorProgram
						if first.switchOn {
							programs = append(programs, doorShop)
						} else {
							h.must(doorShop)
						}
						h.fail, h.dies, h.told = step, ends, h.told && step != "daemon-reload"
						if ends {
							func() { defer h.died(); _, _ = h.sync(programs...) }()
						} else if _, err := h.sync(programs...); err == nil {
							t.Fatal("the failure was not reported")
						}
						h.dies = false
						h.fail = ""
						if ends {
							h.again()
						}
						if !then {
							if note := h.must(); note != "" || h.active || exists(path(h)) || exists(virusDoorConfDir) || exists(virusDoorProgDir) {
								t.Fatalf("not taken down: %q %q", note, h.commands)
							}
							return
						}
						if note := h.must(doorShop); note != "" || !h.active || h.enabled != "enabled" || !h.told {
							t.Fatalf("not stood up: %q %q", note, h.commands)
						}
						// From here on it is the owner's to switch off.
						h.enabled, h.active = "disabled", false
						if note := h.must(doorShop); h.active || !strings.Contains(note, "by hand") {
							t.Fatalf("the owner's wish: %q", note)
						}
					})
				}
			}
		}
	}
}

// The owner's own .path file is kept and used. CelikPanel's disabling is not
// the owner's.
func TestVirusDoorWithTheOwnersPathUnit(t *testing.T) {
	h := newDoorHost(t)
	h.must(doorShop)
	path := filepath.Join(h.dir, virusDoorPath)
	content, _ := os.ReadFile(path)
	edited := string(content) + "# mine\n"
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if note := h.must(); h.active || !strings.Contains(note, path) || strings.Contains(note, "by hand") {
		t.Fatalf("%q", note)
	}
	h.must(doorShop)
	if kept, _ := os.ReadFile(path); !h.active || string(kept) != edited {
		t.Fatalf("active %v, %q", h.active, kept)
	}
	// Its file removed by hand: a door like the first.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	h.enabled, h.active = "disabled", false
	if note := h.must(doorShop); note != "" || !h.active {
		t.Fatalf("%q", note)
	}
}

// A record that cannot be read is not a door that nobody switched off.
func TestVirusDoorWithAnUnreadableRecord(t *testing.T) {
	h := newDoorHost(t)
	h.must(doorShop)
	h.enabled, h.active = "disabled", false
	if err := os.WriteFile(sandboxLedgerPath, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := h.sync(doorShop); err == nil || h.active {
		t.Fatalf("%v, active %v", err, h.active)
	}
}

// An account on a line of the owner's is told apart: no switch takes it away.
func TestVirusDoorTellsTheOwnersLine(t *testing.T) {
	h := newDoorHost(t)
	read := func() (state transport.VirusDoorState) {
		t.Helper()
		if err := (&Agent{}).VirusDoorStateV1(&transport.VirusDoorStateRequest{Program: doorShop}, &state); err != nil || state.Error != "" {
			t.Fatalf("%v %+v", err, state)
		}
		return state
	}
	h.must(doorShop)
	if state := read(); !state.Allowed || state.AllowedByOwner {
		t.Fatalf("CelikPanel's line: %+v", state)
	}
	list, _ := readVirusDoorList()
	if err := os.WriteFile(virusDoorAccountsPath(), []byte("shop_example_test # by me\n"+list), 0o644); err != nil {
		t.Fatal(err)
	}
	h.must()
	if state := read(); !state.Allowed || !state.AllowedByOwner || state.Given {
		t.Fatalf("the owner's line: %+v", state)
	}
}

// An account being deleted, and a new site with its name, are off the list.
func TestVirusDoorForgetsTheAccount(t *testing.T) {
	h := newDoorHost(t)
	if err := forgetVirusDoorAccount("shop_example_test"); err != nil || exists(virusDoorConfDir) {
		t.Fatalf("without a door: %v", err)
	}
	h.must(doorShop, doorBlog)
	if err := forgetVirusDoorAccount("shop_example_test"); err != nil {
		t.Fatal(err)
	}
	if got := h.names(); !slices.Equal(got, []string{"blog_example_test"}) {
		t.Fatalf("accounts %q", got)
	}
}

// Whose variable counts is systemd's answer: the last Environment= and every
// environment file.
func TestVirusDoorVariableOfTheirOwn(t *testing.T) {
	h := newDoorHost(t)
	env := filepath.Join(t.TempDir(), "app.env")
	text, err := siteruntime.RenderEnv(map[string]string{"CLAMD_SOCKET": "/x"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(env, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, environment string
		want              bool
	}{
		{"nothing", "Environment=\nEnvironmentFiles=\n", false},
		{"CelikPanel's", "Environment=PORT=1 CLAMD_SOCKET=" + virusDoorSocket + "\n", false},
		{"a later drop-in", "Environment=CLAMD_SOCKET=/run/other.sock PORT=1\n", true},
		{"another name", "Environment=MY_CLAMD_SOCKET=/run/other.sock\n", false},
		{"the environment file", "Environment=CLAMD_SOCKET=" + virusDoorSocket + "\nEnvironmentFiles=" + env + " (ignore_errors=yes)\n", true},
		{"a file that is not there", "Environment=\nEnvironmentFiles=" + env + "x (ignore_errors=yes)\n", false},
	} {
		h.environment = c.environment
		if got := virusDoorVariableIsTheirs("celikrt-3.service", "CLAMD_SOCKET"); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

// Without an antivirus the switch can be saved; the page reads why nothing
// is scanned.
func TestVirusDoorWithoutAnAntivirus(t *testing.T) {
	h := newDoorHost(t)
	h.scanner = transport.MailVirusNoAntivirus
	h.must(doorShop)
	var state transport.VirusDoorState
	if err := (&Agent{}).VirusDoorStateV1(&transport.VirusDoorStateRequest{Program: doorShop}, &state); err != nil || state.Error != "" {
		t.Fatalf("%v %q", err, state.Error)
	}
	if state.Scanner != transport.MailVirusNoAntivirus || state.Door != transport.VirusDoorClosed || !state.Allowed || state.FileLimitBytes != 25<<20 {
		t.Fatalf("%+v", state)
	}
}

// The unit gives the door the scanner's group and nothing more.
func TestVirusDoorUnitHasTheLeastRights(t *testing.T) {
	files := virusDoorUnitFiles("/etc/systemd/system", clamAVDoorScanner())
	for _, line := range []string{"DynamicUser=yes", "SupplementaryGroups=clamav", "CapabilityBoundingSet=", "NoNewPrivileges=yes",
		"PrivateNetwork=yes", "RestrictAddressFamilies=AF_UNIX", "ProtectSystem=strict", "MemoryMax=96M", "Restart=always",
		"ConditionPathExists=/run/clamav/clamd.ctl", "BindReadOnlyPaths=/etc/celikpanel-virus-door/list:/etc/celikpanel-virus-door"} {
		if !strings.Contains(files[0].body, "\n"+line+"\n") {
			t.Errorf("the service lacks %s", line)
		}
	}
	for _, never := range []string{"\nUser=", "\nReadWritePaths=", "\nAmbientCapabilities=", "\nPrivateUsers=", "/opt/celikpanel"} {
		if strings.Contains(files[0].body, never) {
			t.Errorf("the service has %q", never)
		}
	}
}
