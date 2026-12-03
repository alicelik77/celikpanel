package sitesandbox

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
)

// A site's tool step (R3a second part, 2 Dec 2026): what the panel itself
// runs as the account of a site whose PHP runs in a service of its own
// (celikphp-<id>) - an application catalogue's installer or removal step, a
// WordPress tool's inventory, copy or database step. Each step is the
// transient unit celiktool-<site id>.service made by
// `systemd-run --wait --pipe --collect --quiet`, one at a time per site, in
// the site's slice, with exactly the sandbox the site's own PHP service has:
// the php kind's directives rendered by the same code (TransientDirectives of
// the service's own profile). Only two things differ, each named here:
//
//   - the site home is bound from the step's own mount point (the helper binds
//     it for celiktool-<id> as it does for celikphp-<id>), never from the
//     service's;
//   - UMask= is the one the step's runner always had (0027 for the catalogue,
//     the Agent's 0027 for the WordPress tools), not the service's 0022.
//
// And one addition: the panel's own tool folders (ToolPanelFolders) are an
// empty read-only tmpfs in the step's view, with only the files the step
// reads bound back read-only (ToolStep.ReadOnly). Nothing of another site,
// nothing of the panel is in its view.
//
// Nothing on the command line or in the environment is a secret: systemd
// shows a transient unit's command and environment to every local account
// (`systemctl show`) and puts its start in the journal. A step's secret
// travels on standard input (the --pipe of systemd-run). A word with "$" is
// refused: systemd-run of some supported versions expands "$NAME" in a
// transient command and others do not, so no escape is right for both
// (the rule of CheckValue, for the command's words).
//
// Sitenin araç adımı: panelin bir site hesabıyla çalıştırdığı her adım,
// sitenin kendi PHP hizmetiyle aynı koruma içinde, sitenin diliminde geçici
// celiktool-<id> birimi olarak çalışır; gizli bilgi yalnız standart girişten.

// ToolPanelFolders are the panel's folders that hold the files a tool step
// may read: the WordPress tools' scripts and update folders, and the
// catalogue's setup files. A step sees each as an empty read-only folder with
// only its own files bound back.
var ToolPanelFolders = []string{"/var/lib/celikpanel-wordpress-tools", "/var/lib/celikpanel-app-setup"}

// ToolRuntimeMaxSec bounds a step that has no deadline of its own: the
// longest caller (a WordPress copy, two hours) and five minutes more.
const ToolRuntimeMaxSec = 2*60*60 + 5*60

var toolUnitPattern = regexp.MustCompile(`^celiktool-([1-9][0-9]{0,9})\.service$`)

// ToolUnitName is the step's unit: celiktool-<site id>.service.
func ToolUnitName(siteID int) string { return "celiktool-" + strconv.Itoa(siteID) + ".service" }

// ToolUnit reports whether name (with ".service") is a site's tool step.
func ToolUnit(name string) bool { return toolUnitPattern.MatchString(name) }

// HomeUnit reports whether a unit binds the whole site home: a site's own
// PHP service and that site's tool steps, which have its view.
func HomeUnit(name string) bool { return PHPUnit(name) || ToolUnit(name) }

// ToolStep is one command a tool step runs.
type ToolStep struct {
	// Service is the profile of the site's own PHP service, from the
	// function that renders that service (services.PerSitePHPService's
	// Profile): its directives are the step's.
	Service Profile
	SiteID  int
	User    string
	Group   string
	// Home is the site home (the folder the step's view binds).
	Home string
	// WorkDir is the step's working folder, inside Home.
	WorkDir string
	// UMask is the runner's own: 0027 (catalogue, WordPress tools).
	UMask string
	// ReadOnly are files or folders inside ToolPanelFolders the step reads.
	ReadOnly []string
	// Env are NAME=value lines (no secret).
	Env []string
	// RuntimeMaxSec is systemd's backstop (0: ToolRuntimeMaxSec).
	RuntimeMaxSec int
	// Argv is the command; Argv[0] is an absolute program of the system.
	Argv []string
}

var (
	toolUMaskPattern = regexp.MustCompile(`^0[0-7]{3}$`)
	toolEnvName      = regexp.MustCompile(`^[A-Z_][A-Z0-9_]{0,63}=`)
)

// ToolWordRefusal says why a command word cannot be passed to systemd-run
// ("" when it can).
func ToolWordRefusal(word string) string {
	switch {
	case strings.Contains(word, "$"):
		return "it holds \"$\", which systemd-run expands on some systems and not on others"
	case strings.ContainsRune(word, 0):
		return "it holds a NUL byte"
	}
	return ""
}

// ToolDirectives are the step's sandbox in systemd-run's form: the php kind's
// directives for the site's own service, with the step's own bind source and
// umask, then the panel folders' view. The service's profile is validated and
// Permit-ted by the same code that renders the service.
func ToolDirectives(s ToolStep, c Caps) ([]string, error) {
	service := s.Service
	if service.Kind != KindPHP || !PHPUnit(service.Unit) || service.SiteID != s.SiteID || service.User != s.User ||
		service.Group != s.Group || service.AppDir != s.Home || !service.InSlice {
		return nil, errors.New("a tool step takes the sandbox of its own site's PHP service")
	}
	if err := Permit(service, c); err != nil {
		return nil, err
	}
	lines, err := TransientDirectives(service, c)
	if err != nil {
		return nil, err
	}
	if !toolUMaskPattern.MatchString(s.UMask) {
		return nil, errors.New("a tool step needs its runner's umask")
	}
	tool := ToolUnitName(s.SiteID)
	serviceBind := "BindPaths=" + BindSource(service.Unit) + ":" + s.Home
	umask := "UMask=" + kindUMask(KindPHP)
	binds, masks := 0, 0
	for i, line := range lines {
		switch line {
		case serviceBind:
			lines[i] = "BindPaths=" + BindSource(tool) + ":" + s.Home
			binds++
		case umask:
			lines[i] = "UMask=" + s.UMask
			masks++
		}
	}
	if binds != 1 || masks != 1 {
		return nil, errors.New("the site's PHP service's sandbox did not render its site home and umask once each")
	}
	for _, folder := range ToolPanelFolders {
		lines = append(lines, "TemporaryFileSystem="+folder+":ro")
	}
	for _, ro := range s.ReadOnly {
		if err := CheckValue(ro); err != nil {
			return nil, err
		}
		if !toolPanelFile(ro) {
			return nil, fmt.Errorf("%s is not a file of the panel's tool folders", ro)
		}
		lines = append(lines, "BindReadOnlyPaths="+ro)
	}
	for _, line := range lines {
		if err := checkLine(line); err != nil {
			return nil, err
		}
	}
	return lines, nil
}

func toolPanelFile(p string) bool {
	if path.Clean(p) != p || !path.IsAbs(p) {
		return false
	}
	for _, folder := range ToolPanelFolders {
		if strings.HasPrefix(p, folder+"/") {
			return true
		}
	}
	return false
}

// ToolHelperLines are the step's bind unit and SMTP block lines, from the
// same helper commands every sandboxed unit uses.
func ToolHelperLines(siteID int, c Caps) []string {
	unit := ToolUnitName(siteID)
	bind := BindUnit(unit)
	lines := []string{"Requires=" + bind, "After=" + bind}
	if c.EgressEnforced() {
		lines = append(lines, "ExecStartPre=+"+UnitHelperCommand(unit, EgressAddArgs(unit)), "ExecStopPost=-+"+UnitHelperCommand(unit, EgressRemoveArgs(unit)))
	}
	return lines
}

// ToolRunArgs are systemd-run's arguments for one step (after the program
// name): the unit, the account, the working folder, the environment, the
// backstop, the sandbox and the helper's lines, then "--" and the command.
func ToolRunArgs(s ToolStep, c Caps) ([]string, error) {
	if s.SiteID <= 0 {
		return nil, errors.New("a tool step needs its site")
	}
	if !userPattern.MatchString(s.User) || !userPattern.MatchString(s.Group) || s.User == "root" || s.Group == "root" {
		return nil, errors.New("a tool step runs as the site's own account")
	}
	if !SiteHomeFolder(s.Home) {
		return nil, errors.New("a tool step binds its site home")
	}
	if err := CheckValue(s.WorkDir); err != nil {
		return nil, err
	}
	if s.WorkDir != s.Home && !strings.HasPrefix(s.WorkDir, s.Home+"/") || path.Clean(s.WorkDir) != s.WorkDir {
		return nil, errors.New("a tool step works inside its site home")
	}
	if len(s.Argv) == 0 || !path.IsAbs(s.Argv[0]) || path.Clean(s.Argv[0]) != s.Argv[0] ||
		strings.HasPrefix(s.Argv[0]+"/", hostingpath.HostingBase()+"/") {
		return nil, errors.New("a tool step's program is a program of the system, named by its full path")
	}
	for _, word := range s.Argv {
		if why := ToolWordRefusal(word); why != "" {
			return nil, errors.New("a word of the step's command cannot be passed to systemd-run: " + why)
		}
	}
	sandbox, err := ToolDirectives(s, c)
	if err != nil {
		return nil, err
	}
	runtimeMax := s.RuntimeMaxSec
	if runtimeMax <= 0 {
		runtimeMax = ToolRuntimeMaxSec
	}
	unit := ToolUnitName(s.SiteID)
	args := []string{
		"--unit=" + unit, "--description=CelikPanel tool step of site " + strconv.Itoa(s.SiteID),
		"--uid=" + s.User, "--gid=" + s.Group, "--working-directory=" + s.WorkDir,
		"--wait", "--pipe", "--collect", "--quiet",
	}
	for _, env := range s.Env {
		if !toolEnvName.MatchString(env) || ToolWordRefusal(env) != "" || strings.ContainsAny(env, "\n\r") {
			return nil, fmt.Errorf("the environment line %q cannot be passed to systemd-run", env)
		}
		args = append(args, "--setenv="+env)
	}
	// R3a fix round (A-M4): Type=exec, so the start job ends only when the
	// step's program was executed. A step whose set-up failed (namespaces,
	// the account, the program, the helper's ExecStartPre) is then a failed
	// start job with systemd's own "Failed to start" line, and a program that
	// ran has systemd's "Started" line before its own exit, whatever status
	// (200-245 included) it chose.
	args = append(args, "--property=Type=exec", "--property=RuntimeMaxSec="+strconv.Itoa(runtimeMax))
	for _, line := range append(ToolHelperLines(s.SiteID, c), sandbox...) {
		args = append(args, "--property="+line)
	}
	args = append(args, "--")
	return append(args, s.Argv...), nil
}
