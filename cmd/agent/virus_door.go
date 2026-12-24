package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
	"github.com/alicelik/celikpanel/internal/virusdoor"
)

// The door to the virus scanner for the programs of sites (beta.10, 24
// December 2026, D-058; the filter behind it is internal/virusdoor).
//
// This is the antivirus role's place on the programs' side (D-056): it says
// which programs may ask the scanner and stands the door up or takes it down.
// What one antivirus needs is virusDoorScanner, and ClamAV fills it in its own
// file (clamAVDoorScanner).
//
// On the server it is native and works without CelikPanel (D-022):
//
//   - celikpanel-virus-door.path starts celikpanel-virus-door.service once the
//     scanner's socket is there, so an antivirus installed later or anew needs
//     nobody's help;
//   - the service is a copy of the Agent's program under a name of its own in
//     /usr/lib/celikpanel-virus-door, for the reason of the sandbox's helpers:
//     it stays when CelikPanel goes. The folder is its own, for the helpers'
//     folder is closed to the account the door runs with;
//   - /etc/celikpanel-virus-door/accounts is the list of accounts that may
//     pass, for the server's owner to read and edit. CelikPanel writes and
//     removes only the lines with its mark;
//   - a drop-in of each program's unit gives it the variable with the socket's
//     path. The unit's own environment file and a later drop-in of the owner's
//     count over it, so a value set by hand stays without being looked for.
//
// Everything is there only while a program may pass. A door its owner switched
// off (systemctl disable) stays off, with its files, until they enable it.
//
// A site's account is the measure: its programs, its PHP and its tasks run
// with one account, and the kernel tells accounts apart, not programs.
//
// Sitelerin programları için virüs tarayıcısının kapısı. Kapı CelikPanel'den
// bağımsız, yerel systemd birimleriyle çalışır; hangi hesabın geçebileceği
// sahibin de düzenleyebileceği tek bir listededir.
const (
	virusDoorName    = "celikpanel-virus-door"
	virusDoorHeader  = "# Managed by CelikPanel: the programs' door to the virus scanner. sha256="
	virusDoorProgram = "virus-scan-door"
	virusDoorSocket  = "/run/" + virusDoorName + "/scan.sock"
	virusDoorPath    = virusDoorName + ".path"
	virusDoorService = virusDoorName + ".service"
	// virusDoorDropIn sorts before a name an owner is likely to choose.
	virusDoorDropIn = "10-" + virusDoorName + ".conf"
	// virusDoorMark ends the lines of the list that are CelikPanel's.
	virusDoorMark = "# CelikPanel"
)

var (
	virusDoorConfDir = "/etc/" + virusDoorName
	virusDoorProgDir = "/usr/lib/" + virusDoorName
	virusDoorMu      sync.Mutex
	virusDoorRun     = runMailTLSCommand
	// virusDoorOpenWait is how long a start waits for the door's first answer.
	virusDoorOpenWait = 5 * time.Second
	virusDoorUnits    = regexp.MustCompile(`^(celiksvc|celikrt|celikapp)-[1-9][0-9]*\.service$`)
)

// virusDoorScanner is what the door needs to know of an antivirus.
type virusDoorScanner struct {
	component, program string
	// socket is where it listens, group whose members may connect.
	socket, group string
	// variable names the socket to a program.
	variable  string
	fileLimit int64
	// state is one of transport.MailVirus*; answersAt asks a socket that
	// speaks the scanner's protocol, the scanner's own or the door's.
	state     func(postconfRunner) (state, reason string)
	answersAt func(socket string) bool
}

var virusDoorScannerHere = clamAVDoorScanner

// virusDoorMode reports whether this process was started as the door.
func virusDoorMode() bool {
	return len(os.Args) > 0 && filepath.Base(os.Args[0]) == virusDoorProgram
}

func virusDoorAccountsPath() string { return virusDoorConfDir + "/accounts" }
func virusDoorProgramPath() string  { return filepath.Join(virusDoorProgDir, virusDoorProgram) }

// virusDoorUnitFiles are the two units. The door needs no right but the
// scanner's group: no root, no network, nothing it may write.
func virusDoorUnitFiles(dir string, s virusDoorScanner) []mailVirusFile {
	unit := func(name, body string) mailVirusFile {
		return mailVirusFile{path: filepath.Join(dir, name), body: body, header: virusDoorHeader}
	}
	return []mailVirusFile{
		unit(virusDoorService, `# The door to the virus scanner for the programs of sites: PING, VERSION and
# INSTREAM pass, for the accounts in `+virusDoorAccountsPath()+`.
# It works without CelikPanel. `+virusDoorPath+` starts it.
[Unit]
Description=Door to the virus scanner for the programs of sites
ConditionPathExists=`+s.socket+`
StartLimitIntervalSec=0

[Service]
ExecStart=`+virusDoorProgramPath()+` --socket=`+virusDoorSocket+` --scanner=`+s.socket+` --accounts=`+virusDoorAccountsPath()+`
Restart=always
RestartSec=5
# An account that exists only while the door runs. The group is the scanner's
# own; no site's account is ever in it.
DynamicUser=yes
SupplementaryGroups=`+s.group+`
RuntimeDirectory=`+virusDoorName+`
Environment=GOMEMLIMIT=48MiB GOMAXPROCS=2
MemoryMax=96M
MemorySwapMax=0
TasksMax=64
LimitNOFILE=128
OOMScoreAdjust=300
# No PrivateUsers=: the door must see which account knocks.
PrivateNetwork=yes
RestrictAddressFamilies=AF_UNIX
IPAddressDeny=any
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
PrivateDevices=yes
PrivateIPC=yes
ProtectProc=invisible
ProcSubset=pid
ProtectClock=yes
ProtectHostname=yes
ProtectKernelLogs=yes
ProtectKernelModules=yes
ProtectKernelTunables=yes
ProtectControlGroups=yes
InaccessiblePaths=-/var/lib -/var/log -/var/mail -/var/spool -/var/www -/var/backups -/srv -/opt -/boot -/mnt -/media
NoExecPaths=/
ExecPaths=`+virusDoorProgramPath()+`
CapabilityBoundingSet=
NoNewPrivileges=yes
RestrictNamespaces=yes
RestrictRealtime=yes
RestrictSUIDSGID=yes
LockPersonality=yes
MemoryDenyWriteExecute=yes
SystemCallArchitectures=native
SystemCallFilter=@system-service
SystemCallFilter=~@privileged @resources @keyring
SystemCallErrorNumber=EPERM
UMask=0077
`),
		unit(virusDoorPath, `# Opens the door to the virus scanner as soon as the scanner's socket is there.
# To switch the door off for good:
#   systemctl disable --now `+virusDoorPath+` `+virusDoorService+`
[Unit]
Description=Opens the door to the virus scanner for the programs of sites

[Path]
PathExists=`+s.socket+`

[Install]
WantedBy=multi-user.target
`),
	}
}

func virusDoorDropInFile(dir, unit string, s virusDoorScanner) mailVirusFile {
	return mailVirusFile{path: filepath.Join(dir, unit+".d", virusDoorDropIn), header: virusDoorHeader, body: `# Tells the program where it may ask the virus scanner. The program's own
# environment and a drop-in of yours that sorts after this one count over it.
[Service]
Environment=` + s.variable + `=` + virusDoorSocket + `
`}
}

// virusDoorList is the list with exactly these accounts of CelikPanel's; every
// other line stays.
func virusDoorList(current string, names []string) string {
	if current == "" {
		current = `# The accounts whose programs may ask the virus scanner through
# ` + virusDoorSocket + `, one name on a line. A change counts at once.
# CelikPanel writes and removes only the lines that end with its name.
`
	}
	var kept []string
	for _, line := range strings.Split(strings.TrimRight(current, "\n"), "\n") {
		if virusdoor.AccountOnLine(line) == "" || !strings.HasSuffix(strings.TrimSpace(line), virusDoorMark) {
			kept = append(kept, line)
		}
	}
	for _, name := range names {
		kept = append(kept, name+"  "+virusDoorMark)
	}
	return strings.Join(kept, "\n") + "\n"
}

// makeVirusDoorDir makes a folder the door's own account may enter, whatever
// the Agent's umask. One that is there is its owner's and stays as it is.
func makeVirusDoorDir(dir string) error {
	switch err := os.Mkdir(dir, 0o755); {
	case err == nil:
		return os.Chmod(dir, 0o755)
	case errors.Is(err, os.ErrExist):
		return nil
	default:
		return err
	}
}

// writeVirusDoorList replaces the list whole, so the door never reads half of
// it.
func writeVirusDoorList(current, wanted string) error {
	if current == wanted {
		return nil
	}
	if err := makeVirusDoorDir(virusDoorConfDir); err != nil {
		return err
	}
	return mailVirusWriteConfig(virusDoorAccountsPath(), []byte(wanted), 0o644)
}

func readVirusDoorList() (string, error) {
	content, err := os.ReadFile(virusDoorAccountsPath())
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(content), err
}

// SyncVirusDoorV1 brings the server to exactly the programs named. The list
// comes first: a right that ends has ended before anything else is touched.
func (a *Agent) SyncVirusDoorV1(req *transport.VirusDoorSyncRequest, resp *transport.VirusDoorSyncResponse) error {
	if req == nil {
		resp.Error = "a request is required"
		return nil
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "changing who may ask the virus scanner"); err != nil {
		resp.Error = err.Error()
		return nil
	}
	note, err := syncVirusDoor(req.Programs)
	if resp.Note = note; err != nil {
		resp.Error = err.Error()
	}
	return nil
}

func syncVirusDoor(programs []transport.VirusDoorProgram) (note string, err error) {
	virusDoorMu.Lock()
	defer virusDoorMu.Unlock()
	dir, err := unitDir()
	if err != nil {
		return "", err
	}
	scanner := virusDoorScannerHere()
	var names []string
	var problems []error
	wanted := map[string]mailVirusFile{}
	for _, p := range programs {
		if !virusDoorUnits.MatchString(p.Unit) || !sitesandbox.ValidUnitName(p.Unit) {
			problems = append(problems, fmt.Errorf("%q is not a program's unit", p.Unit))
			continue
		}
		account, err := serviceAppLookupAccount(transport.ServiceAppTarget{DomainID: p.DomainID, Domain: p.Domain})
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", p.Domain, err))
			continue
		}
		names = append(names, account.Name)
		file := virusDoorDropInFile(dir, p.Unit, scanner)
		wanted[file.path] = file
	}
	list, err := readVirusDoorList()
	if err != nil {
		return "", err
	}
	if next := virusDoorList(list, names); list != "" || len(names) > 0 {
		if err := writeVirusDoorList(list, next); err != nil {
			return "", fmt.Errorf("the list of accounts could not be written: %w", err)
		}
		list = next
	}
	reload := false
	present, _ := filepath.Glob(filepath.Join(dir, "celik*.service.d", virusDoorDropIn))
	for _, path := range present {
		if _, keep := wanted[path]; keep {
			continue
		}
		removed, why := removeVirusDoorFile(path)
		reload, note = reload || removed, joinNotes(note, why)
		_ = os.Remove(filepath.Dir(path)) // only an empty folder goes
	}
	for _, file := range wanted {
		changed, why, err := writeMailVirusFiles([]mailVirusFile{file})
		reload, note = reload || len(changed) > 0, joinNotes(note, why)
		if err != nil {
			problems = append(problems, err)
		}
	}
	if len(virusdoor.AccountNames(list)) == 0 {
		why, err := takeVirusDoorDown(dir, scanner, reload)
		return joinNotes(note, why), errors.Join(append(problems, err)...)
	}
	why, err := standVirusDoorUp(dir, scanner, reload)
	return joinNotes(note, why), errors.Join(append(problems, err)...)
}

func removeVirusDoorFile(path string) (removed bool, note string) {
	current, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return false, ""
	case err != nil:
		return false, err.Error()
	case !digestHeaderIntact(current, virusDoorHeader):
		return false, path + " was changed outside CelikPanel and was kept as it is"
	}
	if err := os.Remove(path); err != nil {
		return false, err.Error()
	}
	return true, ""
}

func virusDoorSystemctl(args ...string) error {
	if out, err := virusDoorRun("systemctl", args...); err != nil {
		return fmt.Errorf("systemctl %s: %s", strings.Join(args, " "), firstLine(string(out)))
	}
	return nil
}

// virusDoorSwitchedOff: the door was stood up here and its owner disabled it.
// CelikPanel removes the unit's file whenever its own enabling failed, so a
// disabled one is never CelikPanel's doing.
func virusDoorSwitchedOff(dir string) (bool, error) {
	if _, err := os.Lstat(filepath.Join(dir, virusDoorPath)); errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	out, err := virusDoorRun("systemctl", "show", "--property=UnitFileState", virusDoorPath)
	state := unitProperties(string(out))["UnitFileState"]
	if err != nil || state == "" {
		return false, fmt.Errorf("systemctl show %s: %s", virusDoorPath, firstLine(string(out)))
	}
	return state == "disabled" || strings.HasPrefix(state, "masked"), nil
}

func standVirusDoorUp(dir string, scanner virusDoorScanner, reload bool) (note string, err error) {
	off, err := virusDoorSwitchedOff(dir)
	if err != nil {
		return "", err
	}
	newProgram, err := ensureVirusDoorProgram()
	if err != nil {
		return "", err
	}
	_, statErr := os.Lstat(filepath.Join(dir, virusDoorPath))
	fresh := errors.Is(statErr, os.ErrNotExist)
	changed, note, err := writeMailVirusFiles(virusDoorUnitFiles(dir, scanner))
	if err != nil {
		return note, err
	}
	if reload || len(changed) > 0 {
		if err := virusDoorSystemctl("daemon-reload"); err != nil {
			return note, err
		}
	}
	if off {
		return joinNotes(note, "the door to the virus scanner was switched off on this server by hand, and it was left off"), nil
	}
	if fresh {
		if err := virusDoorSystemctl("enable", "--now", virusDoorPath); err != nil {
			_ = os.Remove(filepath.Join(dir, virusDoorPath))
			return note, err
		}
	} else if err := virusDoorSystemctl("start", virusDoorPath); err != nil {
		return note, err
	}
	if !fresh && (newProgram || len(changed) > 0) {
		if err := virusDoorSystemctl("try-restart", virusDoorPath, virusDoorService); err != nil {
			return note, err
		}
	}
	if fresh || newProgram || len(changed) > 0 {
		if state, _ := scanner.state(virusDoorRun); state == transport.MailVirusScanning {
			for end := time.Now().Add(virusDoorOpenWait); !scanner.answersAt(virusDoorSocket) && time.Now().Before(end); {
				time.Sleep(100 * time.Millisecond)
			}
		}
	}
	return note, nil
}

// takeVirusDoorDown removes the door when nobody may pass any more. What its
// owner changed or switched off stays.
func takeVirusDoorDown(dir string, scanner virusDoorScanner, reload bool) (note string, err error) {
	files := virusDoorUnitFiles(dir, scanner)
	present := false
	for _, path := range []string{files[0].path, files[1].path, virusDoorAccountsPath(), virusDoorProgramPath()} {
		if _, err := os.Lstat(path); err == nil {
			present = true
		}
	}
	if present {
		off, err := virusDoorSwitchedOff(dir)
		if err != nil {
			return "", err
		}
		if off {
			note, present = "the door to the virus scanner was switched off on this server by hand, and its files were kept", false
		}
	}
	if present {
		if _, err := os.Lstat(files[1].path); err == nil {
			if err := virusDoorSystemctl("disable", "--now", virusDoorPath); err != nil {
				return "", err
			}
		}
		if _, err := os.Lstat(files[0].path); err == nil {
			if err := virusDoorSystemctl("stop", virusDoorService); err != nil {
				return "", err
			}
		}
		kept := false
		for _, file := range files {
			removed, why := removeVirusDoorFile(file.path)
			reload, note, kept = reload || removed, joinNotes(note, why), kept || why != ""
		}
		if !kept {
			note = joinNotes(note, removeVirusDoorProgram())
			if err := os.Remove(virusDoorAccountsPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
				note = joinNotes(note, err.Error())
			}
			_ = os.Remove(virusDoorConfDir)
		}
	}
	if reload {
		err = virusDoorSystemctl("daemon-reload")
	}
	return note, err
}

// ensureVirusDoorProgram copies the running Agent to the door's place, by the
// rule of the sandbox's helpers: an owner's file there is kept and used.
func ensureVirusDoorProgram() (changed bool, err error) {
	sandboxHelperMu.Lock()
	defer sandboxHelperMu.Unlock()
	if sandboxHelperSelfSum == "" {
		if sandboxHelperSelfSum, err = fileSHA256(sandboxHelperSource); err != nil {
			return false, fmt.Errorf("read the Agent's own program: %w", err)
		}
	}
	if err := makeVirusDoorDir(virusDoorProgDir); err != nil {
		return false, err
	}
	before, _ := fileSHA256(virusDoorProgramPath())
	if err := ensureSandboxHelperCopy(virusDoorProgramPath(), virusDoorProgram); err != nil {
		return false, err
	}
	after, err := fileSHA256(virusDoorProgramPath())
	return before != after, err
}

func removeVirusDoorProgram() (note string) {
	path := virusDoorProgramPath()
	current, err := fileSHA256(path)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		return err.Error()
	}
	if readSandboxLedger()[path].RenderSHA256 != current {
		return path + " is not CelikPanel's copy and was kept as it is"
	}
	if err := os.Remove(path); err != nil {
		return err.Error()
	}
	if err := updateSandboxLedger(func(l map[string]sandboxLedgerEntry) bool { delete(l, path); return true }); err != nil {
		log.Printf("virus door: %v", err)
	}
	_ = os.Remove(virusDoorProgDir) // only an empty folder goes
	return ""
}

// forgetVirusDoorAccount takes an account off the list, whoever put it there:
// it is being deleted, or a new site is about to get its name. The next sync
// takes down what is not needed any more.
func forgetVirusDoorAccount(account string) error {
	virusDoorMu.Lock()
	defer virusDoorMu.Unlock()
	list, err := readVirusDoorList()
	if err != nil || list == "" {
		return err
	}
	var kept []string
	for _, line := range strings.Split(list, "\n") {
		if virusdoor.AccountOnLine(line) != account {
			kept = append(kept, line)
		}
	}
	return writeVirusDoorList(list, strings.Join(kept, "\n"))
}

// VirusDoorStateV1 reads one program's state. It changes nothing, and asks the
// scanner nothing where asking would start it.
func (a *Agent) VirusDoorStateV1(req *transport.VirusDoorStateRequest, resp *transport.VirusDoorState) error {
	scanner := virusDoorScannerHere()
	*resp = transport.VirusDoorState{Socket: virusDoorSocket, Variable: scanner.variable, FileLimitBytes: scanner.fileLimit,
		Component: scanner.component, Program: scanner.program, Door: transport.VirusDoorNone}
	if req == nil || !virusDoorUnits.MatchString(req.Program.Unit) {
		resp.Error = "a program is required"
		return nil
	}
	dir, err := unitDir()
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	resp.Scanner, resp.Reason = scanner.state(virusDoorRun)
	list, err := readVirusDoorList()
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	if account, err := serviceAppLookupAccount(transport.ServiceAppTarget{DomainID: req.Program.DomainID, Domain: req.Program.Domain}); err == nil {
		for _, name := range virusdoor.AccountNames(list) {
			resp.Allowed = resp.Allowed || name == account.Name
		}
	}
	if content, err := os.ReadFile(virusDoorDropInFile(dir, req.Program.Unit, scanner).path); err == nil {
		resp.Given, resp.Kept = true, !digestHeaderIntact(content, virusDoorHeader)
	}
	resp.OwnVariable = virusDoorVariableIsTheirs(req.Program.Unit, scanner.variable)
	if _, err := os.Lstat(filepath.Join(dir, virusDoorPath)); err == nil {
		switch off, err := virusDoorSwitchedOff(dir); {
		case err != nil:
			resp.Error = err.Error()
		case resp.Scanner == transport.MailVirusScanning && scanner.answersAt(virusDoorSocket):
			resp.Door = transport.VirusDoorOpen
		case off:
			resp.Door = transport.VirusDoorSwitchedOff
		default:
			resp.Door = transport.VirusDoorClosed
		}
	}
	return nil
}

// virusDoorVariableIsTheirs: the program gets the variable from somebody else
// than CelikPanel's drop-in. systemd is asked, so every place counts in its own
// order; no value is reported.
func virusDoorVariableIsTheirs(unit, variable string) bool {
	out, err := virusDoorRun("systemctl", "show", "--property=Environment,EnvironmentFiles", unit)
	if err != nil {
		return false
	}
	given := ""
	for _, line := range strings.Split(string(out), "\n") {
		if values, ok := strings.CutPrefix(line, "Environment="); ok {
			for _, word := range strings.Fields(values) {
				if value, ok := strings.CutPrefix(strings.Trim(word, `"`), variable+"="); ok {
					given = value
				}
			}
			continue
		}
		file, ok := strings.CutPrefix(line, "EnvironmentFiles=")
		if !ok {
			continue
		}
		path, _, _ := strings.Cut(file, " (")
		if raw, err := os.ReadFile(path); err == nil {
			if _, theirs := siteruntime.ParseEnv(string(raw))[variable]; theirs {
				return true
			}
		}
	}
	return given != "" && given != virusDoorSocket
}
