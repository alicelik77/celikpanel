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

// HasMountAt reports whether table has a mount at exactly path.
func HasMountAt(table []MountLine, path string) bool {
	return topMount(table, path) != nil
}
