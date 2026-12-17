package sandboxbind

import "errors"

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

// HasMountAt reports whether table has a mount at exactly path.
func HasMountAt(table []MountLine, path string) bool {
	return topMount(table, path) != nil
}
