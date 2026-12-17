package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// sessionTestHost is a fake host for the session limits: the account list,
// the unit folder, the cgroup tree and systemctl.
type sessionTestHost struct {
	units, cgroup string
	// etcControl stands for /etc/systemd/system.control, where the owner's
	// own `systemctl set-property` (without --runtime) writes.
	etcControl string
	mu         sync.Mutex
	reloads    int
	calls      []string
	// effective is what `systemctl show` answers per unit (nil: the unit's
	// drop-ins on disk, merged by file name as systemd does).
	effective map[string]map[string]string
	// hook runs at the start of every systemctl call, outside mu (a race
	// test holds a call there).
	hook func(args []string)
}

func useSessionTestHost(t *testing.T) *sessionTestHost {
	t.Helper()
	useSandboxHost(t, true)
	units, _ := sandboxUnitDir()
	host := &sessionTestHost{units: units, cgroup: t.TempDir(), etcControl: t.TempDir(), effective: map[string]map[string]string{}}
	oldPasswd, oldGroup, oldReload, oldSupport := sideDoorsPasswd, sideDoorsGroup, sandboxDaemonReload, siteSliceHostSupport
	oldRoot, oldControl, oldJournal, oldCtl := siteSliceCgroupRoot, siteSliceControlDir, siteSliceRuntimeJournalPath, appUnitSystemctl
	t.Cleanup(func() {
		sideDoorsPasswd, sideDoorsGroup, sandboxDaemonReload, siteSliceHostSupport = oldPasswd, oldGroup, oldReload, oldSupport
		siteSliceCgroupRoot, siteSliceControlDir, siteSliceRuntimeJournalPath, appUnitSystemctl = oldRoot, oldControl, oldJournal, oldCtl
	})
	etc := t.TempDir()
	sideDoorsPasswd, sideDoorsGroup = filepath.Join(etc, "passwd"), filepath.Join(etc, "group")
	siteSliceCgroupRoot, siteSliceControlDir = host.cgroup, filepath.Join(t.TempDir(), "system.control")
	siteSliceRuntimeJournalPath = filepath.Join(t.TempDir(), "site-slice-runtime.json")
	siteSliceHostSupport = func() string { return "" }
	sandboxDaemonReload = func() error { host.mu.Lock(); host.reloads++; host.mu.Unlock(); return nil }
	appUnitSystemctl = func(args ...string) ([]byte, error) { return host.systemctl(args...) }
	writeTaskFile(t, sideDoorsGroup, "root:x:0:\nsudo:x:27:anna,adm4\n")
	return host
}

// sessionSite is a site account's passwd line: its name is the one the
// Panel derives from the domain, its home the domain's site home.
func sessionSite(domain string, uid int) string {
	return fmt.Sprintf("%s:x:%d:%d::%s/%s:/usr/sbin/nologin\n", services.SiteUsername(domain), uid, uid, hostingpath.SitesRoot(), domain)
}

func (h *sessionTestHost) passwd(t *testing.T, lines ...string) {
	t.Helper()
	writeTaskFile(t, sideDoorsPasswd, "root:x:0:0:root:/root:/bin/bash\nanna:x:1000:1000::/home/anna:/bin/bash\n"+strings.Join(lines, ""))
}

func (h *sessionTestHost) file(uid int) string { return siteSessionLimitsPath(h.units, uid) }

// loaded makes the account's session unit run (a session is open), its
// kernel files holding no limit.
func (h *sessionTestHost) loaded(t *testing.T, uid int) string {
	t.Helper()
	dir := filepath.Join(h.cgroup, "user.slice", siteSessionSlice(uid))
	for name, value := range map[string]string{"memory.max": "max\n", "memory.swap.max": "max\n", "pids.max": "max\n", "cpu.max": "max 100000\n"} {
		writeTaskFile(t, filepath.Join(dir, name), value)
	}
	return dir
}

// systemctl answers show with the drop-ins' numbers (or h.effective), and
// set-property --runtime writes its control drop-ins and the kernel files as
// systemd does.
func (h *sessionTestHost) systemctl(args ...string) ([]byte, error) {
	if h.hook != nil {
		h.hook(args)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.calls = append(h.calls, strings.Join(args, " "))
	switch {
	case len(args) > 0 && args[0] == "daemon-reload":
		h.reloads++
	case len(args) > 2 && args[0] == "show":
		var out strings.Builder
		for _, unit := range args[2:] {
			props := h.effective[unit]
			if props == nil {
				props = h.fileNumbers(unit)
			}
			fmt.Fprintf(&out, "Id=%s\nMemoryMax=%s\nMemorySwapMax=%s\nTasksMax=%s\nCPUQuotaPerSecUSec=%s\n\n", unit,
				props["MemoryMax"], props["MemorySwapMax"], props["TasksMax"], props["CPUQuotaPerSecUSec"])
		}
		return []byte(out.String()), nil
	case len(args) > 3 && args[0] == "set-property" && args[1] == "--runtime":
		dir := sliceCgroupDir(args[2])
		for _, assignment := range args[3:] {
			key, value, _ := strings.Cut(assignment, "=")
			control := filepath.Join(siteSliceControlDir, args[2]+".d", "50-"+key+".conf")
			_ = os.MkdirAll(filepath.Dir(control), 0o755)
			_ = os.WriteFile(control, []byte("[Slice]\n"+assignment+"\n"), 0o644)
			if value == "infinity" {
				value = "max"
			}
			if key == "CPUQuota" && value == "" {
				_ = os.WriteFile(filepath.Join(dir, "cpu.max"), []byte("max 100000\n"), 0o644)
				continue
			}
			switch key {
			case "MemoryMax":
				_ = os.WriteFile(filepath.Join(dir, "memory.max"), []byte(value+"\n"), 0o644)
			case "MemorySwapMax":
				_ = os.WriteFile(filepath.Join(dir, "memory.swap.max"), []byte(value+"\n"), 0o644)
			case "TasksMax":
				_ = os.WriteFile(filepath.Join(dir, "pids.max"), []byte(value+"\n"), 0o644)
			case "CPUQuota":
				var percent int
				_, _ = fmt.Sscanf(value, "%d%%", &percent)
				_ = os.WriteFile(filepath.Join(dir, "cpu.max"), []byte(fmt.Sprintf("%d 100000\n", percent*1000)), 0o644)
			}
		}
	}
	return nil, nil
}

// fileNumbers reads what the unit's drop-ins on disk say, as systemd does:
// the *.conf files of its folders in /etc/systemd/system, in
// /run/systemd/system.control and in /etc/systemd/system.control (a name in a
// later folder of that list masks the same name in an earlier one), read in
// the order of their file names, the last setting of a key winning (none: no
// limit).
func (h *sessionTestHost) fileNumbers(unit string) map[string]string {
	props := map[string]string{"MemoryMax": "infinity", "MemorySwapMax": "infinity", "TasksMax": "infinity", "CPUQuotaPerSecUSec": "infinity"}
	byName := map[string]string{}
	for _, dir := range []string{h.units, siteSliceControlDir, h.etcControl} {
		matches, _ := filepath.Glob(filepath.Join(dir, unit+".d", "*.conf"))
		for _, path := range matches {
			byName[filepath.Base(path)] = path
		}
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		raw, err := os.ReadFile(byName[name])
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			key, value, _ := strings.Cut(line, "=")
			switch key {
			case "MemoryMax":
				if mb, ok := strings.CutSuffix(value, "M"); ok {
					n, _ := strconv.ParseInt(mb, 10, 64)
					value = fmt.Sprint(n << 20)
				}
				props["MemoryMax"] = value
			case "MemorySwapMax":
				props["MemorySwapMax"] = value
			case "TasksMax":
				props["TasksMax"] = value
			case "CPUQuota":
				if value == "" {
					props["CPUQuotaPerSecUSec"] = "infinity"
					continue
				}
				var percent int
				_, _ = fmt.Sscanf(value, "%d%%", &percent)
				props["CPUQuotaPerSecUSec"] = fmt.Sprintf("%dms", percent*10)
			}
		}
	}
	return props
}

func sessionSlice(id int, domain string, mb, tasks, cpu int) transport.SiteSlice {
	return transport.SiteSlice{SiteID: id, Domain: domain, MemoryMB: mb, Tasks: tasks, CPUPercent: cpu}
}

// TestSiteSessionLimitsFollowTheSitesLimits: the drop-in of every site
// account whose site's limits come is written with exactly the site's three
// numbers (an existing site after an update, with no file and no record
// before), recorded, rewritten when the numbers change and removed with the
// site; the owner's own file of that name is kept and said, the owner's
// edit of CelikPanel's file is kept and said, the owner's removal stands and
// is said; an account sharing an administrator's uid never gets one; an
// account that does not exist (yet) gets nothing.
func TestSiteSessionLimitsFollowTheSitesLimits(t *testing.T) {
	host := useSessionTestHost(t)
	host.passwd(t, sessionSite("a.example", 1501), sessionSite("b.example", 1502), sessionSite("c.example", 1503),
		sessionSite("d.example", 1504), "adm4:x:1504:1504::/home/adm4:/bin/bash\n", sessionSite("e.example", 1505))
	ownerText := "[Slice]\n# the owner's own\nTasksMax=4000\n"
	writeTaskFile(t, host.file(1502), ownerText)
	slices := []transport.SiteSlice{
		sessionSlice(7, "a.example", 512, 64, 50), sessionSlice(8, "b.example", 1024, 128, 100),
		sessionSlice(9, "c.example", 256, 32, 20), sessionSlice(10, "d.example", 512, 64, 50),
		sessionSlice(11, "e.example", 512, 64, 50), sessionSlice(12, "nobody.example", 512, 64, 50),
	}
	out := syncSiteSessionLimits(slices)
	raw := readTaskFile(t, host.file(1501))
	for _, want := range []string{"[Slice]\nMemoryMax=512M\nMemorySwapMax=0\nTasksMax=64\nCPUQuota=50%\n", "celiksite_7.slice",
		"systemctl cat user-1501.slice", "rm " + host.file(1501) + " && systemctl daemon-reload", "written by CelikPanel"} {
		if !strings.Contains(raw, want) {
			t.Fatalf("the drop-in lacks %q:\n%s", want, raw)
		}
	}
	if !strings.HasPrefix(raw, services.ManagedHeaderPrefixHash) || strings.Contains(raw, "a_example") || strings.Contains(raw, "a.example") {
		t.Fatalf("the drop-in's header, or it names the account or domain:\n%s", raw)
	}
	if entry := readSandboxLedger()[host.file(1501)]; entry.Kind != siteSessionLimitsKind || entry.RenderSHA256 == "" {
		t.Fatalf("not recorded: %+v", entry)
	}
	if readTaskFile(t, host.file(1502)) != ownerText || len(out.Owner) != 1 || out.Owner[0] != "b_example" {
		t.Fatalf("the owner's own file: %+v\n%s", out, readTaskFile(t, host.file(1502)))
	}
	if _, err := os.Stat(host.file(1502) + services.SiteFilePendingSuffix); err != nil {
		t.Fatalf("CelikPanel's text does not wait beside the owner's file: %v", err)
	}
	for _, uid := range []int{1504, 1000, 0} {
		if _, err := os.Lstat(host.file(uid)); !os.IsNotExist(err) {
			t.Fatalf("uid %d got a drop-in (an administrator's, or not a site account's)", uid)
		}
	}
	if len(out.Administrator) != 1 || out.Administrator[0] != "d_example" || out.Written != 3 || host.reloads != 1 {
		t.Fatalf("answer %+v reloads %d", out, host.reloads)
	}
	// The same limits again: nothing written, nothing reloaded.
	out = syncSiteSessionLimits(slices)
	if out.Written != 0 || out.Current != 3 || host.reloads != 1 {
		t.Fatalf("unchanged: %+v reloads %d", out, host.reloads)
	}
	// The owner edits CelikPanel's file of e and removes the one of c.
	edited := readTaskFile(t, host.file(1505)) + "TasksMax=9\n"
	writeTaskFile(t, host.file(1505), edited)
	_ = os.Remove(host.file(1503))
	// a's limits change.
	slices[0] = sessionSlice(7, "a.example", 768, 96, 75)
	slices[2] = sessionSlice(9, "c.example", 300, 40, 30)
	slices[4] = sessionSlice(11, "e.example", 300, 40, 30)
	out = syncSiteSessionLimits(slices)
	if raw := readTaskFile(t, host.file(1501)); !strings.Contains(raw, "MemoryMax=768M\nMemorySwapMax=0\nTasksMax=96\nCPUQuota=75%\n") || out.Written != 1 || host.reloads != 2 {
		t.Fatalf("a change of limits: %+v reloads %d\n%s", out, host.reloads, raw)
	}
	if readTaskFile(t, host.file(1505)) != edited || !containsString(out.Owner, "e_example") {
		t.Fatalf("the owner's edit was not kept and said: %+v", out)
	}
	if _, err := os.Lstat(host.file(1503)); !os.IsNotExist(err) || len(out.Removed) != 1 || out.Removed[0] != "c_example" {
		t.Fatalf("the owner's removal did not stand: %+v", out)
	}
	// a's site is deleted: its account is gone, and its drop-in with it.
	host.passwd(t, sessionSite("b.example", 1502), sessionSite("c.example", 1503), sessionSite("e.example", 1505))
	out = syncSiteSessionLimits(nil)
	if _, err := os.Lstat(filepath.Dir(host.file(1501))); !os.IsNotExist(err) || out.Gone != 1 || host.reloads != 3 {
		t.Fatalf("a deleted site's drop-in stayed: %v %+v reloads %d", err, out, host.reloads)
	}
	if _, ok := readSandboxLedger()[host.file(1501)]; ok {
		t.Fatal("a deleted site's drop-in is still recorded")
	}
	// The owner's files stay: his own (never recorded) and his edit.
	if readTaskFile(t, host.file(1502)) != ownerText || readTaskFile(t, host.file(1505)) != edited {
		t.Fatal("a removal pass touched the owner's files")
	}
}

// TestSiteSessionLimitsNeverForAnAdministratorsUID: a site account's uid
// that an administrator comes to share loses CelikPanel's drop-in, and an
// account an administrator shares never gets one.
func TestSiteSessionLimitsNeverForAnAdministratorsUID(t *testing.T) {
	host := useSessionTestHost(t)
	host.passwd(t, sessionSite("a.example", 1501))
	slices := []transport.SiteSlice{sessionSlice(7, "a.example", 512, 64, 50)}
	if out := syncSiteSessionLimits(slices); out.Written != 1 {
		t.Fatalf("not written: %+v", out)
	}
	host.passwd(t, sessionSite("a.example", 1501), "adm4:x:1501:1501::/home/adm4:/bin/bash\n")
	out := syncSiteSessionLimits(slices)
	if _, err := os.Lstat(host.file(1501)); !os.IsNotExist(err) || out.Gone != 1 || len(out.Administrator) != 1 {
		t.Fatalf("an administrator's uid kept CelikPanel's drop-in: %+v", out)
	}
}

// TestSiteSessionLimitsNothingWhereTheServerCannotHoldThem: on a host that
// cannot hold a site's limits nothing is written (the site limits' own notice
// covers it).
func TestSiteSessionLimitsNothingWhereTheServerCannotHoldThem(t *testing.T) {
	host := useSessionTestHost(t)
	host.passwd(t, sessionSite("a.example", 1501))
	siteSliceHostSupport = func() string { return "cgroup v2" }
	out := syncSiteSessionLimits([]transport.SiteSlice{sessionSlice(7, "a.example", 512, 64, 50)})
	if _, err := os.Lstat(host.file(1501)); !os.IsNotExist(err) || out.Unsupported != "cgroup v2" || host.reloads != 0 {
		t.Fatalf("written on a host that cannot hold limits: %+v", out)
	}
}

// TestSiteSessionLimitsReachAnOpenSession: a session open while the numbers
// change gets them without being cut (measured on systemd 257: a reload alone
// left the running unit on its earlier numbers): the kernel files of the
// loaded unit hold the file's numbers after the step, and the runtime
// settings it used are gone again. A mismatch that remains (another drop-in
// decides) is said.
func TestSiteSessionLimitsReachAnOpenSession(t *testing.T) {
	host := useSessionTestHost(t)
	host.passwd(t, sessionSite("a.example", 1501), sessionSite("b.example", 1502))
	dir := host.loaded(t, 1501)
	host.loaded(t, 1502)
	// b's unit: an owner's later drop-in sets another process limit.
	host.effective["user-1502.slice"] = map[string]string{"MemoryMax": fmt.Sprint(512 << 20), "MemorySwapMax": "0", "TasksMax": "4000", "CPUQuotaPerSecUSec": "500ms"}
	out := syncSiteSessionLimits([]transport.SiteSlice{sessionSlice(7, "a.example", 512, 64, 50), sessionSlice(8, "b.example", 512, 64, 50)})
	for file, want := range map[string]string{"memory.max": fmt.Sprint(512 << 20), "memory.swap.max": "0", "pids.max": "64", "cpu.max": "50000 100000"} {
		if got := strings.TrimSpace(readTaskFile(t, filepath.Join(dir, file))); got != want {
			t.Fatalf("the open session's %s is %q, not %q; calls %v", file, got, want, host.calls)
		}
	}
	if entries, _ := os.ReadDir(siteSliceControlDir); len(entries) != 0 {
		t.Fatalf("runtime settings left behind: %v", entries)
	}
	if len(out.Differs) != 1 || out.Differs[0] != "b_example" || !strings.Contains(out.Detail, "user-1502.slice") {
		t.Fatalf("the mismatch was not said: %+v", out)
	}
	// The site is deleted while a session of it is open: the unit loses the
	// limits at once.
	host.passwd(t, sessionSite("b.example", 1502))
	syncSiteSessionLimits(nil)
	if got := strings.TrimSpace(readTaskFile(t, filepath.Join(dir, "pids.max"))); got != "max" {
		t.Fatalf("a removed drop-in's limit stayed on the running unit: pids.max %q", got)
	}
}

// TestSiteSessionLimitsFollowAChangeOfLimits: ApplySiteSlicesV1 (a change of
// limits) rewrites the sessions' drop-in, also for a site whose slice file
// is not written yet.
func TestSiteSessionLimitsFollowAChangeOfLimits(t *testing.T) {
	useSliceTestHost(t)
	host := useSessionTestHost(t)
	appUnitSystemctl = func(args ...string) ([]byte, error) { return host.systemctl(args...) }
	host.passwd(t, sessionSite("shop.example.com", 1501))
	var resp transport.ApplySiteSlicesResponse
	s := transport.SiteSlice{SiteID: 7, Domain: "shop.example.com", MemoryMB: 1024, Tasks: 256, CPUPercent: 150}
	if err := (&Agent{}).ApplySiteSlicesV1(&transport.ApplySiteSlicesRequest{Sites: []transport.SiteSlice{s}}, &resp); err != nil || resp.Error != "" {
		t.Fatalf("apply: %v %+v", err, resp)
	}
	if raw := readTaskFile(t, host.file(1501)); !strings.Contains(raw, "MemoryMax=1024M\nMemorySwapMax=0\nTasksMax=256\nCPUQuota=150%\n") {
		t.Fatalf("the change did not reach the sessions:\n%s", raw)
	}
	s.MemoryMB, s.Tasks = 2048, 300
	if err := (&Agent{}).ApplySiteSlicesV1(&transport.ApplySiteSlicesRequest{Sites: []transport.SiteSlice{s}}, &resp); err != nil || resp.Error != "" {
		t.Fatalf("apply: %v %+v", err, resp)
	}
	if raw := readTaskFile(t, host.file(1501)); !strings.Contains(raw, "MemoryMax=2048M\nMemorySwapMax=0\nTasksMax=300\n") {
		t.Fatalf("the second change did not reach the sessions:\n%s", raw)
	}
}

// TestSiteSessionLimitsAreWiredIntoEveryStep: the site's creation, its
// deletion and the side doors step after each Panel start (the pass that
// brings existing sites in after an update) call the step.
func TestSiteSessionLimitsAreWiredIntoEveryStep(t *testing.T) {
	read := func(name string) string {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	section := func(src, from, to string) string {
		start := strings.Index(src, from)
		if start < 0 {
			t.Fatalf("%q not found", from)
		}
		rest := src[start:]
		if end := strings.Index(rest[len(from):], to); end >= 0 {
			return rest[:len(from)+end]
		}
		return rest
	}
	rpc := read("site_rpc.go")
	if !strings.Contains(section(rpc, "func (a *Agent) resolvedSiteLifecycleOps()", "\nfunc "), "syncSessionLimits: func(slices []transport.SiteSlice) { syncSiteSessionLimits(slices) }") {
		t.Fatal("the site operations do not carry the session limits step")
	}
	if !strings.Contains(section(rpc, "func (a *Agent) CreateSite(", "\nfunc "), "ops.syncSessionLimits([]transport.SiteSlice{*req.Slice})") {
		t.Fatal("a new site's account does not get its session limits")
	}
	if !strings.Contains(section(rpc, "func (a *Agent) DeleteSite(", "\nfunc "), "ops.syncSessionLimits(nil)") {
		t.Fatal("a deleted site's session limits do not go")
	}
	doors := section(read("side_doors.go"), "func (a *Agent) CloseSideDoorsV1(", "\nfunc ")
	if !strings.Contains(section(doors, "\tdefault:", "resp.State = &state"), "state.SessionLimits = syncSiteSessionLimits(req.Slices)") {
		t.Fatal("the side doors step after each start does not bring existing sites' sessions into their limits")
	}
}

// controlFiles lists every file below the runtime control folder.
func controlFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(siteSliceControlDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestSiteSessionLimitsAndASitesSlicePushedAtOnceLeaveNothing: a site's
// slice pushed (its limits change, under siteSliceMu) while a site account's
// session unit is pushed (its drop-in written, under siteSessionLimitsMu)
// leave no record of runtime files and no runtime control drop-in behind
// (17 December 2026 review: the two shared one record, one's cleanup could
// delete the other's, and the files of both stayed until a reboot). The
// fake's hooks hold each push where the other would interleave: the site's
// set-property waits until the session push has written its record, and the
// session's set-property waits until the site's push has returned. With one
// push at a time the first wait ends by its bound and nothing is left.
func TestSiteSessionLimitsAndASitesSlicePushedAtOnceLeaveNothing(t *testing.T) {
	host := useSessionTestHost(t)
	host.passwd(t, sessionSite("a.example", 1501))
	session := host.loaded(t, 1501)
	site := filepath.Join(host.cgroup, "celiksite_7.slice")
	for name, value := range map[string]string{"memory.max": "max\n", "memory.swap.max": "max\n", "pids.max": "max\n", "cpu.max": "max 100000\n"} {
		writeTaskFile(t, filepath.Join(site, name), value)
	}
	host.effective["celiksite_7.slice"] = map[string]string{"MemoryMax": fmt.Sprint(1024 << 20), "MemorySwapMax": "0", "TasksMax": "128", "CPUQuotaPerSecUSec": "1s"}

	sessionRecorded, siteDone, siteInSetProperty := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var recordedOnce, setOnce sync.Once
	oldWrite := siteSliceRuntimeJournalWrite
	t.Cleanup(func() { siteSliceRuntimeJournalWrite = oldWrite })
	siteSliceRuntimeJournalWrite = func(path string, raw []byte) error {
		err := oldWrite(path, raw)
		if strings.Contains(string(raw), "user-1501.slice") {
			recordedOnce.Do(func() { close(sessionRecorded) })
		}
		return err
	}
	wait := func(ch <-chan struct{}) {
		select {
		case <-ch:
		case <-time.After(time.Second):
		}
	}
	host.hook = func(args []string) {
		if len(args) < 3 || args[0] != "set-property" {
			return
		}
		switch args[2] {
		case "celiksite_7.slice":
			setOnce.Do(func() { close(siteInSetProperty) })
			wait(sessionRecorded)
		case "user-1501.slice":
			wait(siteDone)
		}
	}

	var siteFailed map[int]string
	go func() {
		defer close(siteDone)
		siteFailed = pushSiteSlicesToKernel([]int{7})
	}()
	select {
	case <-siteInSetProperty:
	case <-time.After(10 * time.Second):
		t.Fatalf("the site's push never reached set-property; calls %v", host.calls)
	}
	out := syncSiteSessionLimits([]transport.SiteSlice{sessionSlice(7, "a.example", 512, 64, 50)})
	<-siteDone

	host.mu.Lock()
	calls := strings.Join(host.calls, "\n")
	host.mu.Unlock()
	for _, want := range []string{"set-property --runtime celiksite_7.slice", "set-property --runtime user-1501.slice"} {
		if !strings.Contains(calls, want) {
			t.Fatalf("no %q; calls:\n%s", want, calls)
		}
	}
	if left := controlFiles(t); len(left) != 0 {
		t.Fatalf("runtime control drop-ins left behind (they would keep these numbers until a reboot): %v", left)
	}
	if _, err := os.Lstat(siteSliceRuntimeJournalPath); !os.IsNotExist(err) {
		t.Fatalf("the record of runtime files stayed: %v", err)
	}
	if len(siteFailed) != 0 || len(out.Differs) != 0 || out.Written != 1 {
		t.Fatalf("site %v, sessions %+v", siteFailed, out)
	}
	for dir, want := range map[string]string{site: "128", session: "64"} {
		if got := strings.TrimSpace(readTaskFile(t, filepath.Join(dir, "pids.max"))); got != want {
			t.Fatalf("%s pids.max %q, not %q", dir, got, want)
		}
	}
}

// TestSiteSessionLimitsLeaveTheOwnersSetPropertyDeciding: the owner's own
// `systemctl set-property user-<uid>.slice ...` (its 50-<Key>.conf files)
// sorts after CelikPanel's drop-in and decides for those keys (D-022; review
// of 17 December 2026: the earlier name "50-celikpanel-..." sorted after
// "50-MemoryMax.conf" and silently won), and the step's read back says that
// another drop-in decides. His files are untouched.
func TestSiteSessionLimitsLeaveTheOwnersSetPropertyDeciding(t *testing.T) {
	host := useSessionTestHost(t)
	host.passwd(t, sessionSite("a.example", 1501))
	dir := host.loaded(t, 1501)
	// systemctl set-property user-1501.slice TasksMax=25 MemoryMax=100M
	head := "# This is a drop-in unit file extension, created via \"systemctl set-property\"\n# or an equivalent operation. Do not edit.\n[Slice]\n"
	owner := map[string]string{
		filepath.Join(host.etcControl, "user-1501.slice.d", "50-MemoryMax.conf"): head + "MemoryMax=104857600\n",
		filepath.Join(host.etcControl, "user-1501.slice.d", "50-TasksMax.conf"):  head + "TasksMax=25\n",
	}
	for path, text := range owner {
		writeTaskFile(t, path, text)
	}
	out := syncSiteSessionLimits([]transport.SiteSlice{sessionSlice(7, "a.example", 200, 40, 20)})
	if out.Written != 1 || !strings.Contains(readTaskFile(t, host.file(1501)), "TasksMax=40\n") {
		t.Fatalf("CelikPanel's drop-in was not written: %+v", out)
	}
	for file, want := range map[string]string{"memory.max": "104857600", "pids.max": "25", "cpu.max": "20000 100000"} {
		if got := strings.TrimSpace(readTaskFile(t, filepath.Join(dir, file))); got != want {
			t.Fatalf("the running unit's %s is %q, not %q (the owner's setting must decide its keys, the file the others)", file, got, want)
		}
	}
	if len(out.Differs) != 1 || out.Differs[0] != "a_example" || !strings.Contains(out.Detail, "another drop-in of user-1501.slice decides") ||
		!strings.Contains(out.Detail, "TasksMax=25") {
		t.Fatalf("the step does not say that the owner's setting decides: %+v", out)
	}
	for path, text := range owner {
		if readTaskFile(t, path) != text {
			t.Fatalf("the owner's %s was touched", path)
		}
	}
	if left := controlFiles(t); len(left) != 0 {
		t.Fatalf("runtime control drop-ins left behind: %v", left)
	}
	// The documents name the file: its name is part of the contract.
	if filepath.Base(host.file(1501)) != "40-celikpanel-site-limits.conf" {
		t.Fatalf("the drop-in's name: %s", host.file(1501))
	}
}
