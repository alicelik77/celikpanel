package sandboxbind

import (
	"sort"
	"strconv"
	"strings"
)

// The roots' own mounts (R4c, 17 December 2026; docs/SITE-SANDBOX.md §1a).
//
// A site unit's mount namespace is a copy of the host's and receives the
// host's later mounts and unmounts (systemd's default propagation for a unit
// with a mount namespace, which this release keeps: the owner's mounts and
// unmounts still reach every unit, D-022). Every bind the helper makes below
// /run/celikpanel-sandbox names a site's folder, and so its domain, and the
// same holds for the logins' jails below /run/celikpanel-ftp and the
// file-access views below /var/www/celikpanel/access. Each of these roots is
// therefore made a mount point of its own, SHARED in a peer group of its own
// (not /run's or /'s):
//   - a unit that hides the root (sitesandbox.SiteHiddenPaths, every site unit
//     and task of this release) unmounts its copy of the root's mount at its
//     start, so neither the binds that existed then nor a later one (which
//     propagates only to copies of the root's own mount) reach its table;
//   - every other namespace (the Panel, the mail servers, systemd-logind, a
//     unit the owner changed, the database tool's instance) holds a copy of
//     the root's mount that receives the later binds AND their unmounts, so a
//     site's folder is never kept busy after its unit stopped (a PRIVATE root,
//     the first form of R4c, kept every bind such a namespace copied at its
//     start, and with it the owner's disk that holds the sites: review B's
//     B1). Such a namespace sees the later binds, as under alpha.170.
// The helper does it before each bind (helper_linux.go), and the Agent's site
// view step and its file-access step do it too; all of them call
// EnsureRootMount under the root's lock. The views' root lies on the owner's
// own file system and is made a mount point only when something is mounted
// below it or is about to be (RootInUse).
//
// Measured in the R4c2 experiment and its correction round (the hand-backs):
// a tmpfs over a root that already has binds below it, or a bind of the root
// onto itself that is not recursive, hides those binds (their unit's stop then
// finds nothing and the mounts stay behind); a recursive bind alone leaves the
// old binds hidden under the new layer; make-private on a folder that is no
// mount point fails. The one way that shadows nothing, leaves nothing behind
// and is idempotent is RootBindSelfRecursive below.

// MountLine is one line of /proc/self/mountinfo, the parts the roots need.
type MountLine struct {
	ID, Parent int
	MountPoint string
	// Optional are the optional fields: shared:N, master:N,
	// propagate_from:N, unbindable.
	Optional []string
	// Device is the file system's major:minor, Root the folder of it the
	// mount shows (a bind of a folder onto itself shows that folder's own path
	// on its file system), Options the mount's own options; FSType and
	// SuperOptions come after the "-" (R4c6: the step's read-back and the
	// repair's owner check).
	Device, Root, Options, FSType, SuperOptions string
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
		m := MountLine{ID: id, Parent: parent, MountPoint: unescapeMountField(f[4]), Optional: append([]string{}, f[6:sep]...),
			Device: f[2], Root: unescapeMountField(f[3]), Options: f[5]}
		if sep+1 < len(f) {
			m.FSType = f[sep+1]
		}
		if sep+3 < len(f) {
			m.SuperOptions = f[sep+3]
		}
		out = append(out, m)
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

// RootStep is what EnsureRootMount does with a root, as PlanRootMount reads
// it from the mount table.
type RootStep int

const (
	// RootInOwnGroup: the root's top mount is its own, shared in a peer group
	// of its own (its shared:N is not the group of the mount it hangs on, and
	// it is no slave), and nothing is hidden below it; nothing is done.
	RootInOwnGroup RootStep = iota
	// RootJoinOwnGroup: the root's top mount is its own but shares the group
	// of the mount it hangs on (a bind onto itself whose propagation was not
	// changed yet: a helper killed in between) or is a slave: it is made
	// private, then shared, which gives it a group of its own.
	RootJoinOwnGroup
	// RootMakeShared: the root's top mount is its own and private (or
	// unbindable: a helper killed between the two changes, or a private root
	// of R4c's first form): it is made shared, in a group of its own.
	RootMakeShared
	// RootBindSelf: the root is no mount point and nothing is mounted below
	// it (a boot: /run is empty): it is bound onto itself, made private, then
	// shared.
	RootBindSelf
	// RootBindSelfRecursive: the root is no mount point and binds exist below
	// it (a running server updated from alpha.170): it is bound onto itself
	// recursively, so every bind is at its own path on the new layer at once,
	// the new layer is made private, then shared, and each old bind, now
	// hidden under the new layer, is detached through a descriptor of the old
	// layer opened before the bind.
	RootBindSelfRecursive
	// RootRepairHidden: the root's top mount is its own and mounts are hidden
	// below it (a helper killed between the recursive bind and the end of the
	// old layer's detach). When every bind on the top layer is also on the
	// hidden one, the top layer (it holds only copies) is made private and
	// detached, and the root is planned again from the table
	// (RootBindSelfRecursive); otherwise the hidden binds are named and
	// nothing is changed.
	RootRepairHidden
)

func (s RootStep) String() string {
	switch s {
	case RootInOwnGroup:
		return "already a mount point of its own in a group of its own"
	case RootJoinOwnGroup:
		return "given a group of its own"
	case RootMakeShared:
		return "made shared in a group of its own"
	case RootBindSelf:
		return "bound onto itself in a group of its own"
	case RootBindSelfRecursive:
		return "bound onto itself with the binds below it, in a group of its own"
	case RootRepairHidden:
		return "the binds hidden below it were put back on one layer"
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

// optional is the value of an optional field ("shared", "master"), or "".
func optional(m MountLine, name string) string {
	for _, o := range m.Optional {
		if v, ok := strings.CutPrefix(o, name+":"); ok {
			return v
		}
	}
	return ""
}

// below reports whether p lies strictly below root.
func below(p, root string) bool { return strings.HasPrefix(p, root+"/") }

// RootInUse reports whether anything is mounted at root or below it.
func RootInUse(table []MountLine, root string) bool {
	for _, m := range table {
		if m.MountPoint == root || below(m.MountPoint, root) {
			return true
		}
	}
	return false
}

// shownBy are the IDs of the mounts the top mount at root shows: the top and
// every mount that hangs on it, directly or not.
func shownBy(table []MountLine, top MountLine) map[int]bool {
	shown := map[int]bool{top.ID: true}
	for grew := true; grew; {
		grew = false
		for _, m := range table {
			if !shown[m.ID] && shown[m.Parent] {
				shown[m.ID] = true
				grew = true
			}
		}
	}
	return shown
}

// HiddenBelow lists the mount points at or below root that the top mount at
// root hides (a lower layer at root and whatever hangs on it, or a bind that
// hangs on the mount below the root): what a helper killed between the
// recursive bind and the old layer's detach leaves. Empty without a top
// mount. Each path once, deepest first.
func HiddenBelow(table []MountLine, root string) []string {
	top := topMount(table, root)
	if top == nil {
		return nil
	}
	shown := shownBy(table, *top)
	seen := map[string]bool{}
	var out []string
	for _, m := range table {
		if (m.MountPoint == root || below(m.MountPoint, root)) && !shown[m.ID] && !seen[m.MountPoint] {
			seen[m.MountPoint] = true
			out = append(out, m.MountPoint)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.Count(out[i], "/") > strings.Count(out[j], "/")
	})
	return out
}

// TopOnly lists the mount points below root that only the top layer holds:
// a bind there would be lost if the top layer were detached (the hidden
// layer has nothing at that path). Empty without a top mount.
func TopOnly(table []MountLine, root string) []string {
	top := topMount(table, root)
	if top == nil {
		return nil
	}
	shown := shownBy(table, *top)
	hidden := map[string]bool{}
	for _, m := range table {
		if (m.MountPoint == root || below(m.MountPoint, root)) && !shown[m.ID] {
			hidden[m.MountPoint] = true
		}
	}
	var out []string
	for _, m := range table {
		if m.ID != top.ID && shown[m.ID] && below(m.MountPoint, root) && m.Parent == top.ID && !hidden[m.MountPoint] {
			out = append(out, m.MountPoint)
		}
	}
	sort.Strings(out)
	return out
}

// OwnersTopMount reports whether the top mount at root is NOT the root's own
// folder bound onto itself (R4c6, the re-read's N6): its device or its folder
// on that device differs from the folder the root names on the mount it lies
// on (found by following the layers at root down to the first mount that is
// not at root). Every layer CelikPanel makes at a root is such a bind (one
// bind shows the same folder of the same device as the next), so any other
// top mount is the server owner's: a file system, or a bind of another
// folder, mounted there by hand. Such a mount is never made private, shared
// or detached (D-022); ensureRootMount names it instead. A top whose layers
// cannot be followed in the table counts as the owner's. Without a top mount
// it reports false.
func OwnersTopMount(table []MountLine, root string) (MountLine, bool) {
	top := topMount(table, root)
	if top == nil {
		return MountLine{}, false
	}
	byID := make(map[int]MountLine, len(table))
	for _, m := range table {
		byID[m.ID] = m
	}
	cur := *top
	for range table {
		under, ok := byID[cur.Parent]
		if !ok || under.ID == cur.ID {
			return *top, true
		}
		if under.MountPoint == root {
			cur = under
			continue
		}
		rel, inside := strings.CutPrefix(root, strings.TrimSuffix(under.MountPoint, "/")+"/")
		if !inside {
			return *top, true
		}
		folder := strings.TrimSuffix(under.Root, "/") + "/" + rel
		return *top, top.Device != under.Device || top.Root != folder
	}
	return *top, true
}

// PlanRootMount is the step the table calls for (the states of
// docs/SITE-SANDBOX.md §1a).
func PlanRootMount(table []MountLine, root string) RootStep {
	top := topMount(table, root)
	if top == nil {
		for _, m := range table {
			if below(m.MountPoint, root) {
				return RootBindSelfRecursive
			}
		}
		return RootBindSelf
	}
	if len(HiddenBelow(table, root)) > 0 {
		return RootRepairHidden
	}
	group, master := optional(*top, "shared"), optional(*top, "master")
	if group == "" && master == "" {
		return RootMakeShared
	}
	if master != "" || group == "" {
		return RootJoinOwnGroup
	}
	for _, m := range table {
		if m.ID == top.Parent && optional(m, "shared") == group {
			return RootJoinOwnGroup
		}
	}
	return RootInOwnGroup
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
