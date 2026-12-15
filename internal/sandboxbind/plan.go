// Package sandboxbind is the site sandbox's helper (alpha.119,
// docs/SITE-SANDBOX.md §1a). It runs as root outside any sandbox, in the
// bind unit celikpanel-sandbox@<unit>.service that every sandboxed unit
// requires: it reads the sandboxed unit's settings from systemd, opens the
// app folder without following any link, checks who owns every folder on
// the way, binds the opened folder by its descriptor onto a root-owned mount
// point the unit binds into the sandbox. It reads no environment file: the
// units' values are root's own files outside the hosting tree
// (/etc/celikpanel-runtime, /etc/celikpanel-svcapps). In the sandboxed unit
// itself it loads the
// SMTP egress block with nft in an empty environment.
//
// The helper is the Agent binary started as "sandbox-helper" (a copy the
// Agent installs beside the egress table, so it keeps working without
// CelikPanel, D-022). It reads nothing from its environment.
//
// Paket sandboxbind, site korumasının yardımcısıdır: uygulama klasörünü hiçbir
// bağlantıyı izlemeden açar, sahiplerini denetler ve açtığı klasörü root'a ait
// bir bağlama noktasına bağlar.
package sandboxbind

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// PHPSocketRefusedStatus is the exit status of the socket step of a site's
// own PHP service (php-socket-lock) when it verified that what is in the
// service's socket folder is not the service's own socket and refused to
// publish it (R3a third fix round, M6). Any other failure of the step (it
// could not check) exits 1. systemd keeps the status in the unit's
// ExecStartPost property ("status=3"), where the Agent reads it.
const PHPSocketRefusedStatus = 3

// Refusal codes. They are the runtime's entry codes and the service apps'
// reasons; the screens word them (D-024).
const (
	// CodeNotReal: a folder on the way is a link, not a folder, missing, or
	// another file system's mount point below the site home.
	CodeNotReal = "app_folder_not_real"
	// CodeNotOwned: a folder belongs to another account than it must, or
	// others may change it.
	CodeNotOwned = "app_folder_not_owned"
	// CodeUnreadable: the folder could not be checked (an unknown result).
	CodeUnreadable = "app_folder_unreadable"
	// CodeLoginsFolder (review A-M9): the logins' folder (/run/celikpanel-ftp)
	// is a file, a link or not root's, so the unit's view could not hide the
	// logins' folders and the unit was not started (fail closed). The
	// administrator removes what is in its place; the logins' units make the
	// folder again.
	CodeLoginsFolder = "logins_folder_unsafe"
)

// Refusal is why the helper did not start a unit.
type Refusal struct {
	Code   string
	Path   string
	Reason string
}

func (r *Refusal) Error() string {
	if r.Path == "" {
		return r.Reason
	}
	return r.Path + " " + r.Reason
}

func refused(code, p, format string, args ...any) *Refusal {
	return &Refusal{Code: code, Path: p, Reason: fmt.Sprintf(format, args...)}
}

// AsRefusal returns the refusal inside err, if any.
func AsRefusal(err error) (*Refusal, bool) {
	var r *Refusal
	ok := errors.As(err, &r)
	return r, ok
}

// Step is one folder the walk opens beneath the previous one.
type Step struct {
	Name string
	// UID is the owner the folder must have.
	UID uint32
	// Private: neither its group nor others may write to it (a folder above
	// the site home: whoever can write to it can rename the site home).
	Private bool
	// SameMount: the folder may not be a mount point (below the site home,
	// where only the customer creates folders).
	SameMount bool
}

// Plan is the walk from a trusted root-owned folder to an app folder.
type Plan struct {
	// Start is opened by its name; it is root's (the hosting tree).
	Start    string
	StartUID uint32
	Steps    []Step
	// Home is the site home on the way (the account's home must be it).
	Home string
	// AppDir is the app folder's path, for messages.
	AppDir string
}

var appPart = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// homeWalk is the start and the root-owned steps down to a site's home
// <base>/sites/<domain>: the walk starts at the hosting base (root's, opened
// by its name), opens "sites" beneath it (root's, writable by nobody else)
// and then the home, which the site's account owns. Every folder above the
// home is root's and not writable by its group or others, so no other
// account can rename or replace the home or the folder it lives in; that is
// the same guarantee the earlier, deeper tree gave, with one root-owned level
// fewer that held nothing of its own.
func homeWalk(domain string, siteUID uint32) (Plan, error) {
	home, err := hostingpath.SiteHome(domain)
	if err != nil {
		return Plan{}, err
	}
	return Plan{
		Start: hostingpath.HostingBase(), StartUID: 0, Home: home,
		Steps: []Step{
			{Name: path.Base(hostingpath.SitesRoot()), UID: 0, Private: true},
			{Name: domain, UID: siteUID},
		},
	}, nil
}

// PlanFor is the walk to appDir, which must be a site's runtime folder
// (<sites>/<domain>/app), a service app's folder (<sites>/<domain>/apps/<app>)
// or a Node.js site's document root (<sites>/<domain>/public_html,
// alpha.127), or the site home itself (<sites>/<domain>, R3a: the folder of a
// site's own PHP service only, see HomeFolder): root owns the hosting base
// and its "sites" folder, the site's account owns its home and everything
// below it. The domain must already be canonical (hostingpath.ValidSiteName).
func PlanFor(appDir string, siteUID uint32) (Plan, error) {
	root := hostingpath.SitesRoot()
	clean := path.Clean(appDir)
	if clean != appDir || !strings.HasPrefix(clean, root+"/") {
		return Plan{}, fmt.Errorf("%s is not an app folder in the hosting tree", appDir)
	}
	parts := strings.Split(strings.TrimPrefix(clean, root+"/"), "/")
	ok := hostingpath.ValidSiteName(parts[0]) == nil
	switch {
	case !ok:
	case len(parts) == 1:
	case len(parts) == 2 && (parts[1] == "app" || parts[1] == "public_html"):
	case len(parts) == 3 && parts[1] == "apps" && appPart.MatchString(parts[2]):
	default:
		ok = false
	}
	if !ok {
		return Plan{}, fmt.Errorf("%s is not an app folder of a site", appDir)
	}
	if siteUID < 1000 {
		return Plan{}, errors.New("the site's account is a system account")
	}
	plan, err := homeWalk(parts[0], siteUID)
	if err != nil {
		return Plan{}, err
	}
	plan.AppDir = clean
	for _, name := range parts[1:] {
		plan.Steps = append(plan.Steps, Step{Name: name, UID: siteUID, SameMount: true})
	}
	return plan, nil
}

// HomeFolder reports whether a plan binds the site home itself (R3a). Only a
// site's own PHP service binds the whole home; every other unit binds one
// folder below it, and the helper refuses any other pairing (KindFits).
func (p Plan) HomeFolder() bool { return p.AppDir == p.Home }

// KindFits says whether a unit may bind the plan's folder: a site's own PHP
// service (celikphp-<id>) and that site's tool steps (celiktool-<id>, R3a
// second part: they have the service's view) bind exactly the site home and
// nothing else; every other sandboxed unit binds a folder below the home,
// never the home itself. The helper reads the folder from the unit's own
// BindPaths=, so this keeps an edited program unit from binding the whole
// home (the pool's sessions, other applications' folders) into its sandbox.
func KindFits(unit string, plan Plan) error {
	if sitesandbox.HomeUnit(unit) != plan.HomeFolder() {
		if plan.HomeFolder() {
			return refused(CodeNotReal, plan.AppDir, "is a site home, which only the site's own PHP service binds")
		}
		return refused(CodeNotReal, plan.AppDir, "is not the site home, which a site's PHP service binds")
	}
	return nil
}

// StartRequest is one "start" call.
type StartRequest struct {
	Unit   string
	AppDir string
	User   string
}
