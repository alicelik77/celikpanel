//go:build linux

package sandboxbind

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The run-as-site step's view (R4c6, 17 December 2026; runassite.go step 3a):
// a scheduled task's view of the same site, built in the step's own mount
// namespace while it is still root and read back from that namespace's own
// table before the account changes. The parts are sitesandbox.TaskStepView's:
// the hidden paths, the account's filtered files, private /tmp and /var/tmp,
// and a /proc of its own with hidepid=invisible.

// stepSource is a bind's source as it was checked in the host's namespace:
// the read-back compares the bound target with it.
type stepSource struct {
	Bind     sitesandbox.StepBind
	Dev, Ino uint64
}

// stepAccountFileLimit bounds what the check reads of an account file.
const stepAccountFileLimit = 8 << 20

// checkStepSources checks each bind's source before anything changes: a
// regular file that root owns and only root can change, opened without
// following a link; the source bound over /etc/passwd must name the account
// with the request's uid and group. A missing file is a refusal (never the
// unfiltered file).
func checkStepSources(v sitesandbox.StepView, req RunAsSiteRequest) ([]stepSource, error) {
	var out []stepSource
	for _, b := range v.ReadOnlyBinds {
		fd, err := unix.Open(b.Source, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", b.Source, err)
		}
		f := os.NewFile(uintptr(fd), b.Source)
		var st unix.Stat_t
		if err := unix.Fstat(fd, &st); err != nil {
			f.Close()
			return nil, fmt.Errorf("%s: %v", b.Source, err)
		}
		if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Uid != 0 || st.Mode&0o022 != 0 {
			f.Close()
			return nil, fmt.Errorf("%s is not a file only root can change", b.Source)
		}
		if b.Target == "/etc/passwd" {
			content, err := io.ReadAll(io.LimitReader(f, stepAccountFileLimit))
			if err != nil {
				f.Close()
				return nil, fmt.Errorf("%s: %v", b.Source, err)
			}
			if !accountFileNames(content, req.Account, req.UID, req.GID) {
				f.Close()
				return nil, fmt.Errorf("%s does not name %s with uid %d and group %d", b.Source, req.Account, req.UID, req.GID)
			}
		}
		f.Close()
		out = append(out, stepSource{Bind: b, Dev: uint64(st.Dev), Ino: uint64(st.Ino)})
	}
	return out, nil
}

// accountFileNames reports whether a passwd file has account's line with uid
// and gid.
func accountFileNames(content []byte, account string, uid, gid uint32) bool {
	for _, line := range bytes.Split(content, []byte("\n")) {
		f := strings.Split(string(line), ":")
		if len(f) == 7 && f[0] == account && f[2] == strconv.FormatUint(uint64(uid), 10) && f[3] == strconv.FormatUint(uint64(gid), 10) {
			return true
		}
	}
	return false
}

// procOptionsPerMount refuses a kernel before 5.8: there a /proc mounted in a
// namespace that shares the server's process list is the server's own /proc
// instance, so hidepid= would change it for the whole server.
func procOptionsPerMount() error {
	var u unix.Utsname
	if err := unix.Uname(&u); err != nil {
		return err
	}
	release := unix.ByteSliceToString(u.Release[:])
	if !kernelAtLeast(release, 5, 8) {
		return fmt.Errorf("kernel %s is older than 5.8", release)
	}
	return nil
}

// kernelAtLeast reads "major.minor" at the start of a kernel release.
func kernelAtLeast(release string, major, minor int) bool {
	parts := strings.SplitN(release, ".", 3)
	if len(parts) < 2 {
		return false
	}
	ma, err1 := strconv.Atoi(parts[0])
	digits := parts[1]
	for i, c := range digits {
		if c < '0' || c > '9' {
			digits = digits[:i]
			break
		}
	}
	mi, err2 := strconv.Atoi(digits)
	if err1 != nil || err2 != nil {
		return false
	}
	return ma > major || (ma == major && mi >= minor)
}

// The step's own file systems' names, and its nodes of mode 0 (the read-back
// knows a node by its file system's device and its root, not by the name).
const (
	stepNodesName = "celikpanel-step-nodes"
	stepTmpName   = "celikpanel-step-tmp"
	stepNodeDir   = "d"
	stepNodeFile  = "f"
	// stepTmpSize bounds each of the step's two memory folders (R4c8; it was
	// a quarter of the server's memory). No step's command writes there:
	// the database client cannot (TMPDIR=/nonexistent), PHP's check and the
	// folder steps write into the site's own folder.
	stepTmpSize = "64m"
)

// stepThreadTable reads the calling thread's own mount table.
func stepThreadTable() ([]MountLine, error) {
	raw, err := os.ReadFile("/proc/thread-self/mountinfo")
	if err != nil {
		return nil, err
	}
	return ParseMountLines(string(raw)), nil
}

// detachAtOrBelow detaches, in the step's namespace, every mount at or below
// path, the shallowest first, in rounds; what is left is an error.
func detachAtOrBelow(path string) error {
	for round := 0; round < 8; round++ {
		table, err := stepThreadTable()
		if err != nil {
			return err
		}
		left := MountsAtOrBelow(table, []string{path})
		if len(left) == 0 {
			return nil
		}
		sort.SliceStable(left, func(i, j int) bool {
			return strings.Count(left[i].MountPoint, "/") < strings.Count(left[j].MountPoint, "/")
		})
		for _, m := range left {
			if err := unix.Unmount(m.MountPoint, unix.MNT_DETACH|unix.UMOUNT_NOFOLLOW); err != nil && !errors.Is(err, unix.EINVAL) && !errors.Is(err, unix.ENOENT) {
				return fmt.Errorf("%s could not be detached (%v)", m.MountPoint, err)
			}
		}
	}
	return fmt.Errorf("mounts stay at or below %s", path)
}

// bindReadOnly binds source over target and makes the bind read-only, with
// no device, set-uid or program files.
func bindReadOnly(source, target string) error {
	if err := unix.Mount(source, target, "", unix.MS_BIND, ""); err != nil {
		return fmt.Errorf("bind %s over %s: %v", source, target, err)
	}
	if err := unix.Mount("", target, "", unix.MS_BIND|unix.MS_REMOUNT|unix.MS_RDONLY|unix.MS_NOSUID|unix.MS_NODEV|unix.MS_NOEXEC, ""); err != nil {
		return fmt.Errorf("make %s read-only: %v", target, err)
	}
	return nil
}

// hiddenStepPath is one hidden path as it exists here: its real path and the
// node bound over it.
type hiddenStepPath struct {
	real, node string
}

// stepHiddenOnce leaves out of paths each one already covered: the same real
// path a second time, or one at or below another path covered by dirNode (a
// folder), whatever the list's order.
func stepHiddenOnce(paths []hiddenStepPath, dirNode string) []hiddenStepPath {
	var out []hiddenStepPath
	for i, p := range paths {
		covered := false
		for j, q := range paths {
			if (q.real == p.real && j < i) || (q.node == dirNode && q.real != p.real && strings.HasPrefix(p.real, strings.TrimSuffix(q.real, "/")+"/")) {
				covered = true
				break
			}
		}
		if !covered {
			out = append(out, p)
		}
	}
	return out
}

// buildStepView builds v in the calling thread's mount namespace (a slave of
// the server's, the roots already detached) and reads it back. The order:
//  1. a small memory file system of root's (mode 0700) on the first private
//     folder holds a folder and a file of mode 0, the nodes;
//  2. each hidden path that exists here (a link is followed, as systemd
//     does): what is mounted at or below it detached, then the matching node
//     bound over it read-only, without devices, set-uid or programs;
//  3. each bind's source bound read-only over its target;
//  4. the nodes' own mount detached (the binds keep it), then each private
//     folder emptied of its mounts and given a memory file system of its own
//     (mode 1777, stepTmpSize at most);
//  5. /proc detached with everything below it and a new instance mounted
//     with hidepid= (the per-mount options of kernel 5.8 and newer);
//  6. the read-back: from the new /proc, the thread's own table.
func buildStepView(v sitesandbox.StepView, sources []stepSource) error {
	if len(v.PrivateTmp) == 0 {
		return errors.New("the view has no private temporary folder")
	}
	nodes := v.PrivateTmp[0]
	if err := detachAtOrBelow(nodes); err != nil {
		return err
	}
	if err := unix.Mount(stepNodesName, nodes, "tmpfs", unix.MS_NOSUID|unix.MS_NODEV|unix.MS_NOEXEC, "mode=0700,size=64k,nr_inodes=16"); err != nil {
		return fmt.Errorf("the nodes' file system on %s: %v", nodes, err)
	}
	var nodesStat unix.Stat_t
	if err := unix.Stat(nodes, &nodesStat); err != nil {
		return err
	}
	// R4c8: the nodes' file system is kept until the read-back, also where
	// no hidden path exists here (no bind keeps it then): a freed device
	// number is given to the next memory file system, a private folder's,
	// and the read-back would take that folder for the nodes' own.
	keep, err := unix.Open(nodes, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("the nodes' file system: %v", err)
	}
	defer unix.Close(keep)
	dirNode, fileNode := filepath.Join(nodes, stepNodeDir), filepath.Join(nodes, stepNodeFile)
	if err := unix.Mkdir(dirNode, 0); err != nil {
		return fmt.Errorf("the folder node: %v", err)
	}
	fd, err := unix.Open(fileNode, unix.O_CREAT|unix.O_EXCL|unix.O_WRONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("the file node: %v", err)
	}
	unix.Close(fd)
	if err := unix.Chmod(dirNode, 0); err != nil {
		return err
	}

	// Every path is resolved first (R4c8, the R4c7 re-read's F7): a path
	// whose real path lies below another hidden folder is covered by that
	// folder's node, so it is not covered a second time (the folder's detach
	// would remove that cover and the read-back would refuse the step).
	var resolved []hiddenStepPath
	for _, p := range v.Hidden {
		real, err := filepath.EvalSymlinks(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: %v", p, err)
		}
		var st unix.Stat_t
		if err := unix.Stat(real, &st); err != nil {
			if errors.Is(err, unix.ENOENT) {
				continue
			}
			return fmt.Errorf("%s: %v", real, err)
		}
		node := fileNode
		if st.Mode&unix.S_IFMT == unix.S_IFDIR {
			node = dirNode
		}
		resolved = append(resolved, hiddenStepPath{real: real, node: node})
	}
	var hidden []hiddenStepPath
	for _, h := range stepHiddenOnce(resolved, dirNode) {
		if err := detachAtOrBelow(h.real); err != nil {
			return err
		}
		if err := bindReadOnly(h.node, h.real); err != nil {
			return err
		}
		hidden = append(hidden, h)
	}

	for _, s := range sources {
		if err := bindReadOnly(s.Bind.Source, s.Bind.Target); err != nil {
			return err
		}
	}

	if err := unix.Unmount(nodes, unix.MNT_DETACH|unix.UMOUNT_NOFOLLOW); err != nil {
		return fmt.Errorf("the nodes' file system: %v", err)
	}
	for _, p := range v.PrivateTmp {
		if err := detachAtOrBelow(p); err != nil {
			return err
		}
		// R4c8: a small fixed size; what is written there is charged to the
		// step's scope, so to the site's memory limit, all the same.
		if err := unix.Mount(stepTmpName, p, "tmpfs", unix.MS_NOSUID|unix.MS_NODEV, "mode=1777,size="+stepTmpSize); err != nil {
			return fmt.Errorf("a private %s: %v", p, err)
		}
	}

	// The server's /proc is held open until the read-back: a mount that is
	// detached and released gives its number back, and the new instance
	// could get the same one; held, its number and device stay its own.
	held, err := unix.Open("/proc", unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("the server's /proc: %v", err)
	}
	defer unix.Close(held)
	oldProc, err := stepThreadTable()
	if err != nil {
		return err
	}
	oldProcID := -1
	if top := topMount(oldProc, "/proc"); top != nil {
		oldProcID = top.ID
	}
	if v.ProcHidePID != "" {
		if err := unix.Unmount("/proc", unix.MNT_DETACH|unix.UMOUNT_NOFOLLOW); err != nil {
			return fmt.Errorf("the server's /proc: %v", err)
		}
		if err := unix.Mount("proc", "/proc", "proc", unix.MS_NOSUID|unix.MS_NODEV|unix.MS_NOEXEC, "hidepid="+v.ProcHidePID); err != nil {
			return fmt.Errorf("a /proc of its own: %v", err)
		}
	}

	table, err := stepThreadTable()
	if err != nil {
		return fmt.Errorf("the table could not be read back: %v", err)
	}
	return checkStepView(table, v, sources, hidden, deviceOf(nodesStat.Dev), oldProcID)
}

// deviceOf is a device number as mountinfo writes it.
func deviceOf(dev uint64) string {
	return strconv.FormatUint(uint64(unix.Major(dev)), 10) + ":" + strconv.FormatUint(uint64(unix.Minor(dev)), 10)
}

// hasOption reports whether a comma list holds option.
func hasOption(list, option string) bool {
	for _, o := range strings.Split(list, ",") {
		if o == option {
			return true
		}
	}
	return false
}

// checkStepView is the read-back: every part of v is in the step's own table
// as the build left it, and nothing is mounted below a part.
func checkStepView(table []MountLine, v sitesandbox.StepView, sources []stepSource, hidden []hiddenStepPath, nodesDev string, oldProcID int) error {
	only := func(path string) (*MountLine, error) {
		top := topMount(table, path)
		if top == nil {
			return nil, fmt.Errorf("%s is no mount point in the step's table", path)
		}
		for _, m := range MountsAtOrBelow(table, []string{path}) {
			if m.MountPoint != path {
				return nil, fmt.Errorf("%s stays mounted below %s", m.MountPoint, path)
			}
		}
		return top, nil
	}
	for _, h := range hidden {
		top, err := only(h.real)
		if err != nil {
			return err
		}
		if top.Device != nodesDev || top.Root != "/"+filepath.Base(h.node) || !hasOption(top.Options, "ro") {
			return fmt.Errorf("%s is not covered by the step's node of mode 0 (%s %s %s)", h.real, top.Device, top.Root, top.Options)
		}
	}
	for _, s := range sources {
		top := topMount(table, s.Bind.Target)
		if top == nil || !hasOption(top.Options, "ro") {
			return fmt.Errorf("%s is not bound read-only", s.Bind.Target)
		}
		var st unix.Stat_t
		if err := unix.Stat(s.Bind.Target, &st); err != nil || uint64(st.Dev) != s.Dev || uint64(st.Ino) != s.Ino {
			return fmt.Errorf("%s is not the account's own copy %s", s.Bind.Target, s.Bind.Source)
		}
	}
	for _, p := range v.PrivateTmp {
		top, err := only(p)
		if err != nil {
			return err
		}
		var st unix.Stat_t
		if top.FSType != "tmpfs" || top.Device == nodesDev || unix.Stat(p, &st) != nil || st.Uid != 0 || st.Mode&0o7777 != 0o1777 {
			return fmt.Errorf("%s is not a memory file system of its own with mode 1777 (%s %s)", p, top.FSType, top.SuperOptions)
		}
		entries, err := os.ReadDir(p)
		if err != nil || len(entries) != 0 {
			return fmt.Errorf("%s is not empty", p)
		}
	}
	if v.ProcHidePID != "" {
		top, err := only("/proc")
		if err != nil {
			return err
		}
		if top.FSType != "proc" || top.ID == oldProcID || !hasOption(top.SuperOptions, "hidepid="+v.ProcHidePID) {
			return fmt.Errorf("/proc is not a new instance with hidepid=%s (%s %s)", v.ProcHidePID, top.FSType, top.SuperOptions)
		}
	}
	return nil
}
