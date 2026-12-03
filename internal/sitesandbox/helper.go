package sitesandbox

import (
	"strconv"
	"strings"
)

// The sandbox helper and its bind unit (alpha.119, docs/SITE-SANDBOX.md
// §1a). systemd resolves the paths of a unit as root and follows links: the
// source of BindPaths=, EnvironmentFile= and the working folder. The site's
// account owns its site home, so it can rename its app folder and put a link
// in its place between the Agent's checks and a start, or before any later
// restart. The unit therefore never names a path inside the site home on the
// host.
//
// systemd sets up a unit's mount namespace (BindPaths=,
// TemporaryFileSystem=) for every command of the unit, "+" commands
// included; only the Protect* settings are skipped for them. So the folder
// cannot be bound by an ExecStartPre= of the unit itself. It is bound by a
// separate oneshot unit without any sandbox, celikpanel-sandbox@<unit>
// (BindTemplateText), which the sandboxed unit requires and starts after.
// Before the sandboxed unit starts, its bind unit runs the helper as root in
// the host's namespace:
//
//   - it reads the sandboxed unit's own settings (User=, BindPaths=,
//     EnvironmentFile=) from systemd;
//   - it opens the app folder from the hosting tree one folder at a time
//     with openat2 RESOLVE_NO_SYMLINKS (no link anywhere, no mount point
//     below the site home), and checks every folder's owner: root above the
//     site home, the site's account from the home down;
//   - it binds that opened folder, by its descriptor and never by its name,
//     onto the root-owned /run/celikpanel-sandbox/<unit>/app, nosuid and
//     nodev.
//
// The helper reads no environment file from the app folder. A runtime app's
// values are in /etc/celikpanel-runtime and a service app's in
// /etc/celikpanel-svcapps (the alpha.118 security fix): root's own files,
// written by the Agent without following links. Values never come from a
// file of the site's folder or a copy of one.
//
// The sandboxed unit binds only that root-owned path into the sandbox, at
// the folder's usual path. The mount holds the folder itself: renaming it or
// swapping it for a link later changes nothing for the running program.
// Every start, stop or restart of the unit starts or stops its bind unit
// with it (PartOf=), it stops when the unit no longer runs
// (StopWhenUnneeded=), and every start checks again. If a check or the mount
// fails, the bind unit fails and the sandboxed unit does not start.
//
// The SMTP egress block stays in the sandboxed unit (ExecStartPre=+ with
// --egress-add, ExecStopPost=-+): the unit's cgroup must exist when nft adds
// it. No privileged command of a sandboxed unit is a dynamically linked
// program: systemd gives every command of a unit the unit's environment, and
// that environment carries values the customer sets. The helper is a static
// Go program (a copy of the Agent, installed under EgressDir so that it keeps
// working without CelikPanel, D-022), and it runs nft with an empty
// environment.
//
// Sandbox yardımcısı ve bağlama birimi: birim ana sistemde site klasöründeki
// hiçbir yolu anmaz. Ayrı, korumasız bir birim uygulama klasörünü bağlantı
// izlemeden açar, sahiplerini denetler ve root'a ait bir noktaya bağlar.

const (
	// HelperName is the helper's file name; the Agent binary acts as the
	// helper when it is started under this name.
	HelperName = "sandbox-helper"
	// HelperPath is where the Agent installs the helper.
	HelperPath = EgressDir + "/" + HelperName
	// TaskHelperName and TaskHelperPath (S4 R2b second fix round): the same
	// program under a second name, which only sites' scheduled tasks
	// (celikcron-*) call. A release before R2b manages and overwrites
	// HelperPath with its own copy; it never touches this file, and the
	// egress guard of alpha.148 and alpha.149 already accepts units that
	// call it (S4 R2a third fix round), so after a return to such a release
	// the tasks still start under the SMTP block (docs/SITE-SANDBOX.md
	// section 9.4).
	TaskHelperName = "sandbox-task-helper"
	TaskHelperPath = EgressDir + "/" + TaskHelperName
	// SiteHelperName and SiteHelperPath (R3a fix round, 3 Dec 2026): the
	// same program under a third name, which only a site's own PHP service
	// (celikphp-*) and that site's tool steps (celiktool-*) call, through
	// their own bind template SiteBindTemplate. alpha.156 and every earlier
	// release install, check and overwrite only HelperPath and TaskHelperPath
	// and write only BindTemplate; they never remove a file of EgressDir or a
	// template unit they do not know (pinned against alpha.156's code by
	// TestTheSitesHelperNamesAreNoEarlierReleases). Their copy of HelperPath
	// refuses the celikphp and celiktool names, so after a return to such a
	// release a site's own PHP service still starts, restarts and reboots
	// from these two native files, written by this release.
	SiteHelperName = "sandbox-site-helper"
	SiteHelperPath = EgressDir + "/" + SiteHelperName
	// MountRoot holds one root-only folder per running unit.
	MountRoot = "/run/celikpanel-sandbox"
	// BindTemplate is the bind unit's template file name.
	BindTemplate = "celikpanel-sandbox@.service"
	// SiteBindTemplate is the bind template of the units HomeUnit names.
	SiteBindTemplate = "celikpanel-sitebind@.service"
)

// UnitMountDir is the unit's root-only folder (root:root 0700).
func UnitMountDir(unit string) string { return MountRoot + "/" + unit }

// BindSource is the root-owned mount point the app folder is bound onto;
// the unit binds only this path into the sandbox.
func BindSource(unit string) string { return UnitMountDir(unit) + "/app" }

// BindUnit is the bind unit of a sandboxed unit:
// celikpanel-sandbox@celikrt-5.service for celikrt-5.service, and
// celikpanel-sitebind@celikphp-5.service for a site's own PHP service or its
// tool step (SiteBindTemplate).
func BindUnit(unit string) string {
	if HomeUnit(unit) {
		return "celikpanel-sitebind@" + strings.TrimSuffix(unit, ".service") + ".service"
	}
	return "celikpanel-sandbox@" + strings.TrimSuffix(unit, ".service") + ".service"
}

// HelperFor is the helper copy a unit's own lines and its bind unit call:
// SiteHelperPath for a site's own PHP service and its tool steps, HelperPath
// for every other sandboxed unit.
func HelperFor(unit string) string {
	if HomeUnit(unit) {
		return SiteHelperPath
	}
	return HelperPath
}

// BindTemplateText is the bind unit's template (a native file the Agent
// writes under the D-031 rule). It has no sandbox on purpose: it runs the
// helper as root in the host's mount namespace.
func BindTemplateText() string {
	return `# CelikPanel site sandbox: binds a sandboxed unit's app folder (docs/SITE-SANDBOX.md §1a).
# The instance is the sandboxed unit's name without ".service" (celikrt-5, celiksvc-12,
# celiksvcinst-12). The sandboxed unit requires this unit and starts after it; a stop or
# restart of the sandboxed unit stops or restarts it too, and it stops when that unit no longer
# runs. It works without CelikPanel:
#   systemctl status celikpanel-sandbox@<name> ; journalctl -u celikpanel-sandbox@<name>
#
# CelikPanel site korumasi: korumali birimin uygulama klasorunu baglantisiz acip baglar.
` + bindTemplateBody(HelperPath)
}

// SiteBindTemplateText is the bind template of a site's own PHP service and
// its tool steps (R3a fix round): BindTemplateText's unit, calling
// SiteHelperPath.
func SiteBindTemplateText() string {
	return `# CelikPanel site sandbox: binds the site home of a site's own PHP service (docs/SITE-SANDBOX.md §10).
# The instance is that unit's name without ".service" (a site's PHP service or tool step). The unit
# requires this unit and starts after it; a stop or restart of the unit stops or restarts it
# too, and it stops when that unit no longer runs. It works without CelikPanel:
#   systemctl status celikpanel-sitebind@<name> ; journalctl -u celikpanel-sitebind@<name>
#
# CelikPanel site korumasi: sitenin kendi PHP hizmetinin site klasorunu baglantisiz acip baglar.
` + bindTemplateBody(SiteHelperPath)
}

func bindTemplateBody(helper string) string {
	return `[Unit]
Description=CelikPanel site sandbox: app folder of %i.service
PartOf=%i.service
StopWhenUnneeded=yes

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=` + helper + ` bind --unit=%i.service
ExecStop=` + helper + ` unbind --unit=%i.service
`
}

// EgressAddArgs and EgressRemoveArgs are the helper's arguments in the
// sandboxed unit itself (a host that holds the SMTP block).
func EgressAddArgs(unit string) []string    { return []string{"egress-add", "--unit=" + unit} }
func EgressRemoveArgs(unit string) []string { return []string{"egress-remove", "--unit=" + unit} }

// PHPSocketPrepareArgs are the helper's arguments in a site's own PHP
// service's ExecStartPre=+ (alpha.157 seventh fix round): the site's number
// and nothing else.
func PHPSocketPrepareArgs(siteID int) []string {
	return []string{"php-socket-prepare", "--site=" + strconv.Itoa(siteID)}
}

// PHPSocketLockArgs are the helper's arguments in a site's own PHP service's
// ExecStartPost=+ (R3a fix round): the site's number and nothing else.
func PHPSocketLockArgs(siteID int) []string {
	return []string{"php-socket-lock", "--site=" + strconv.Itoa(siteID)}
}

// PHPSocketUnpublishArgs are the helper's arguments in a site's own PHP
// service's ExecStopPost=+ (R3a second fix round, N-B1): the site's number
// and nothing else.
func PHPSocketUnpublishArgs(siteID int) []string {
	return []string{"php-socket-unpublish", "--site=" + strconv.Itoa(siteID)}
}

// PHPListenFolder is the folder, under a site's root-owned socket folder,
// that the unit's root prepare step makes before each start and gives the
// site's account (N-B1; alpha.157 seventh fix round): the master binds its
// socket there; root publishes it one level up.
const PHPListenFolder = "fpm"

// phpSocketRunFolder is the folder under /run of the sites' own PHP
// services' socket folders (services.PerSitePHPSocketRoot).
const phpSocketRunFolder = "celikphp"

// PHPSocketFolder is a site's own PHP service's socket folder,
// /run/celikphp/<id> (services.PerSitePHPSocketFolder). alpha.157 seventh fix
// round: the unit asks systemd for no runtime folder (RuntimeDirectory= made
// the account's folder a mount of its own, across which the lock's hard link
// failed); it names this whole folder writable, ReadWritePaths=-<it>, one
// mount, and its root steps make, lock and clear what is in it.
func PHPSocketFolder(siteID int) string {
	return "/run/" + phpSocketRunFolder + "/" + strconv.Itoa(siteID)
}

// HelperCommand is the command text systemd shows for a call of HelperPath
// (`systemctl show`'s "argv[]=" part).
func HelperCommand(args []string) string {
	return HelperPath + " " + strings.Join(args, " ")
}

// UnitHelperCommand is the command text of a helper call in a unit's own
// lines: the copy HelperFor names for that unit.
func UnitHelperCommand(unit string, args []string) string {
	return HelperFor(unit) + " " + strings.Join(args, " ")
}

// TaskHelperCommand is a scheduled task's helper call (TaskHelperPath).
func TaskHelperCommand(args []string) string {
	return TaskHelperPath + " " + strings.Join(args, " ")
}

// HelperLines are a sandboxed unit's lines for its bind unit ([Unit]:
// Requires=, After=) and, on a host that holds the SMTP block, the egress
// lines ([Service]: ExecStartPre=+, which stops the start when it fails, and
// ExecStopPost=-+).
func HelperLines(p Profile, c Caps) (unitLines, pre, post []string, err error) {
	if err := p.Validate(); err != nil {
		return nil, nil, nil, err
	}
	bind := BindUnit(p.Unit)
	unitLines = []string{"Requires=" + bind, "After=" + bind}
	if c.EgressEnforced() {
		pre = []string{"ExecStartPre=+" + UnitHelperCommand(p.Unit, EgressAddArgs(p.Unit))}
		post = []string{"ExecStopPost=-+" + UnitHelperCommand(p.Unit, EgressRemoveArgs(p.Unit))}
	}
	for _, line := range append(append(append([]string{}, unitLines...), pre...), post...) {
		if err := checkLine(line); err != nil {
			return nil, nil, nil, err
		}
	}
	return unitLines, pre, post, nil
}
