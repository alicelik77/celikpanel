package sandboxbind

import (
	"errors"
	"strings"
)

// The parts of the account view's repair (R7) every system builds
// (accountview_repair_linux.go is the repair).

// HiddenFileNode is systemd's own node of mode 0 that InaccessiblePaths=
// binds over a hidden file (a seam for the tests). A hidden single file is a
// bind on a single file too: when the server's file is replaced by rename
// (useradd rewrites /etc/subuid and /etc/subgid, which name every account
// with subordinate ids, the sites' among them), the node is detached in every
// unit the same way, and the repair binds it over the file again.
var HiddenFileNode = "/run/systemd/inaccessible/reg"

// ErrProcessEnded is the answer when the process ended meanwhile.
var ErrProcessEnded = errors.New("the process ended")

// ErrHostNamespace (R7 fix round, B1): the process runs in the server's own
// mount namespace, the Agent's or PID 1's (a unit's ExecStartPre=+ or
// ExecStopPost=+ helper, systemd's own process before it built the unit's
// namespace, or a number that now names a process of the server), or the
// comparison could not be made. A repair there would bind one site's
// account files over the server's own /etc/passwd and /etc/group: it is
// never entered, whatever the caller asks.
var ErrHostNamespace = errors.New("the process runs in the server's own mount namespace (or that could not be ruled out); it is not entered")

// ErrPropagatesToServer (R7 second fix round, B2.1): in the process's mount
// namespace the mount the target lies on is a peer of one of the server's own
// mounts (or that could not be ruled out: the server's tables, the entered
// table or the mount could not be read or found). A mount attached there
// would be copied onto the server's own file by mount propagation, whatever
// namespace it was attached in: a namespace systemd has just made for a unit
// (its mounts are still the server's peers until systemd makes them slaves) is
// such a one. Nothing is moved. A unit starting or stopping: the next pass
// looks again; it is no reason to restart anything.
var ErrPropagatesToServer = errors.New("in the process's namespace the file lies on a mount that is a peer of the server's own (or that could not be ruled out), so a mount there would reach the server's own file; it is not entered")

// ErrStillRoot (R7 second fix round, B2.2): the process still runs as root.
// Every kind of unit that carries the account view runs its processes as the
// site's own account, and systemd changes to that account only after it has
// built the unit's mount namespace and made its mounts slaves of the server's:
// a process still root is systemd's own process of the unit in its set-up, a
// root helper of the unit, or not a site's process. It is not entered; a unit
// starting or stopping.
var ErrStillRoot = errors.New("the process still runs as root (systemd has not finished setting up the unit's process, or it is a root helper); it is not entered")

// ErrTargetReplacedAgain (R7 fix round, S2): the target was replaced again
// while the repair ran (a rename still going on: the file missing for a
// moment under the move, or no mount on it any more when the table was read
// back). That rename has already woken the next pass, which binds the new
// file; it is no reason to restart anything.
var ErrTargetReplacedAgain = errors.New("the file was replaced again while it was being bound; the next pass binds the new one")

// ErrNotTheSource (R7 fix round, S2): the read-back found a mount on the
// target that is not the checked read-only copy of the account's file. A
// next pass would find the same mount there.
var ErrNotTheSource = errors.New("the file the process sees there is not the account's own read-only copy")

// ErrTargetNotAFile: the target inside the process's namespace is not a
// regular file (a folder or a link); a next pass would find the same.
var ErrTargetNotAFile = errors.New("the target in the process's namespace is not a regular file")

// ErrNotTheRepairsMount (R7 third fix round, B3): the uppermost mount on a
// server's file is not the one the net named when it was to be taken off
// (another mount was made there meanwhile); nothing was taken off.
var ErrNotTheRepairsMount = errors.New("the uppermost mount there is not the one named; nothing was taken off")

// ServerMount is one mount of the server's own mount tables (R7 second fix
// round, B2.3): Table is "agent" (the Agent's own, /proc/self/mountinfo) or
// "init" (PID 1's).
type ServerMount struct {
	Table string
	Line  MountLine
	// Repairs (R7 third fix round, B3): the mount is recognisably the
	// account-file repair's own (RepairMarks.Owns); ServerMounts sets it.
	Repairs bool
}

// RepairMarks (R7 third fix round, B3) tell the account-file repair's own
// mounts from anyone else's by what a mount is, never by when it appeared:
// the file system (mountinfo's major:minor) of the views' folder
// (sitesandbox.AccountViewRoot, where every account file the repair binds
// lies) and that folder's place on it, and the same of the hidden-file node
// (HiddenFileNode). ServerMounts reads them from the Agent's own table.
type RepairMarks struct {
	ViewsDevice, ViewsRoot string
	NodeDevice, NodeRoot   string
}

// deletedSuffix is what the kernel adds to a mount's root in mountinfo once
// the file it shows was replaced or removed (a view written again by rename).
const deletedSuffix = "//deleted"

// Owns reports whether a mount is the repair's: on the views' file system
// with its root below the views' folder, or on the node's file system with
// the node as its root (a root the kernel shows with "//deleted" counts as
// the same). Anything else, and everything while a mark is unknown, is not.
func (k RepairMarks) Owns(m MountLine) bool {
	root := strings.TrimSuffix(m.Root, deletedSuffix)
	if k.ViewsDevice != "" && k.ViewsRoot != "" && m.Device == k.ViewsDevice &&
		(k.ViewsRoot == "/" && root != "/" || below(root, k.ViewsRoot)) {
		return true
	}
	return k.NodeDevice != "" && k.NodeRoot != "" && m.Device == k.NodeDevice && root == k.NodeRoot
}

// HasMountAt reports whether table has a mount at exactly path.
func HasMountAt(table []MountLine, path string) bool {
	return topMount(table, path) != nil
}

// TopMountAt is the uppermost of the mounts at exactly path (the one a
// lookup of path reaches), or nil.
func TopMountAt(table []MountLine, path string) *MountLine {
	return topMount(table, path)
}
