package sandboxbind

import (
	"sort"
	"strconv"
	"strings"
)

// The private roots (R4c, 17 December 2026; docs/SITE-SANDBOX.md §1a).
//
// A site unit's mount namespace is a copy of the host's and receives the
// host's later mounts (systemd's default propagation for a unit with a mount
// namespace, which this release keeps: the owner's mounts and unmounts still
// reach every unit, D-022). Every bind the helper makes below
// /run/celikpanel-sandbox names a site's folder, and so its domain, and the
// same holds for the logins' jails below /run/celikpanel-ftp and the
// file-access views below /var/www/celikpanel/access. Each of these roots is
// therefore made a mount point of its own with PRIVATE propagation: a mount
// made below a private mount point reaches no other namespace, so a bind made
// after a unit started never appears in that unit's table, and the unit's own
// InaccessiblePaths= line (sitesandbox.SiteHiddenPaths) removes, at its start,
// the binds that existed then. The helper does it before each bind
// (helper_linux.go), and the Agent's site view step and its file-access step
// do it too; all of them call EnsurePrivateRoot under the root's lock.
//
// Measured in the R4c2 experiment (the hand-back): a tmpfs over a root that
// already has binds below it, or a bind of the root onto itself that is not
// recursive, hides those binds (their unit's stop then finds nothing and the
// mounts stay behind); a recursive bind alone leaves the old binds hidden
// under the new layer; make-private on a folder that is no mount point fails.
// The one way that shadows nothing, leaves nothing behind and is idempotent is
// RootBindSelfRecursive below.

// MountLine is one line of /proc/self/mountinfo, the parts the private root
// needs.
type MountLine struct {
	ID, Parent int
	MountPoint string
	// Optional are the optional fields: shared:N, master:N,
	// propagate_from:N, unbindable.
	Optional []string
}

// ParseMountLines reads /proc/self/mountinfo. A line it cannot read is
// skipped.
func ParseMountLines(content string) []MountLine {
	var out []MountLine
	for _, line := range strings.Split(content, "\n") {
		f := strings.Fields(line)
		sep := -1
		for i := 6; i < len(f); i++ {
			if f[i] == "-" {
				sep = i
				break
			}
		}
		if sep < 0 {
			continue
		}
		id, err1 := strconv.Atoi(f[0])
		parent, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		out = append(out, MountLine{ID: id, Parent: parent, MountPoint: unescapeMountField(f[4]), Optional: append([]string{}, f[6:sep]...)})
	}
	return out
}

// unescapeMountField undoes the kernel's octal escapes of a mountinfo field
// (space, tab, newline, backslash).
func unescapeMountField(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if v, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// RootStep is what EnsurePrivateRoot does with a root.
type RootStep int

const (
	// RootAlreadyPrivate: the root's top mount is its own and private (or
	// unbindable); nothing is done.
	RootAlreadyPrivate RootStep = iota
	// RootMakePrivate: the root is a mount point of its own that is shared
	// or a slave; it is made private (not recursively).
	RootMakePrivate
	// RootBindSelf: the root is no mount point and nothing is mounted below
	// it (a boot: /run is empty); it is bound onto itself and made private.
	RootBindSelf
	// RootBindSelfRecursive: the root is no mount point and binds exist below
	// it (a running server updated from alpha.170): it is bound onto itself
	// recursively, so every bind is at its own path on the new layer at once,
	// the new layer is made private, and each old bind, now hidden under the
	// new layer, is detached through a descriptor of the old layer opened
	// before the bind. Nothing is shadowed and nothing is left behind; the
	// detach reaches the copies in running units too.
	RootBindSelfRecursive
)

func (s RootStep) String() string {
	switch s {
	case RootAlreadyPrivate:
		return "already a private mount point"
	case RootMakePrivate:
		return "made private"
	case RootBindSelf:
		return "bound onto itself and made private"
	case RootBindSelfRecursive:
		return "bound onto itself with the binds below it and made private"
	}
	return "unknown"
}

// topMount is the mount on top at exactly path (the one no other mount at
// path hangs on), or nil.
func topMount(table []MountLine, path string) *MountLine {
	var at []MountLine
	for _, m := range table {
		if m.MountPoint == path {
			at = append(at, m)
		}
	}
	for i := range at {
		covered := false
		for _, o := range at {
			if o.Parent == at[i].ID {
				covered = true
				break
			}
		}
		if !covered {
			m := at[i]
			return &m
		}
	}
	return nil
}

// propagates: the mount is shared or receives from a master.
func propagates(m MountLine) bool {
	for _, o := range m.Optional {
		if strings.HasPrefix(o, "shared:") || strings.HasPrefix(o, "master:") {
			return true
		}
	}
	return false
}

// below reports whether p lies strictly below root.
func below(p, root string) bool { return strings.HasPrefix(p, root+"/") }

// PlanPrivateRoot is the step the table calls for.
func PlanPrivateRoot(table []MountLine, root string) RootStep {
	if top := topMount(table, root); top != nil {
		if propagates(*top) {
			return RootMakePrivate
		}
		return RootAlreadyPrivate
	}
	for _, m := range table {
		if below(m.MountPoint, root) {
			return RootBindSelfRecursive
		}
	}
	return RootBindSelf
}

// OldLayer lists the mounts below root that hang directly on a mount outside
// it (relative to root, deepest first): before the root is a mount point of
// its own, every bind below it; after the recursive bind, the old binds the
// new layer hides. A mount below another one below root is detached with
// its parent and is not listed.
func OldLayer(table []MountLine, root string) []string {
	inside := map[int]bool{}
	for _, m := range table {
		if m.MountPoint == root || below(m.MountPoint, root) {
			inside[m.ID] = true
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range table {
		if below(m.MountPoint, root) && !inside[m.Parent] {
			rel := strings.TrimPrefix(m.MountPoint, root+"/")
			if !seen[rel] {
				seen[rel] = true
				out = append(out, rel)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.Count(out[i], "/") > strings.Count(out[j], "/")
	})
	return out
}
