package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// sessionTestHost is a fake host for the session limits: the account list,
// the unit folder, the cgroup tree and systemctl.
type sessionTestHost struct {
	units, cgroup string
	mu            sync.Mutex
	reloads       int
	calls         []string
	// effective is what `systemctl show` answers per unit (nil: the file's
	// numbers as written).
	effective map[string]map[string]string
}

func useSessionTestHost(t *testing.T) *sessionTestHost {
	t.Helper()
	useSandboxHost(t, true)
	units, _ := sandboxUnitDir()
	host := &sessionTestHost{units: units, cgroup: t.TempDir(), effective: map[string]map[string]string{}}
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

// systemctl answers show with the file's numbers (or h.effective), and
// set-property --runtime writes the kernel files as systemd does.
func (h *sessionTestHost) systemctl(args ...string) ([]byte, error) {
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

// fileNumbers reads what a drop-in on disk says (systemd's effective values;
// none: no limit).
func (h *sessionTestHost) fileNumbers(unit string) map[string]string {
	props := map[string]string{"MemoryMax": "infinity", "MemorySwapMax": "infinity", "TasksMax": "infinity", "CPUQuotaPerSecUSec": "infinity"}
	uid, ok := siteSessionSliceUID(unit)
	if !ok {
		return props
	}
	raw, err := os.ReadFile(siteSessionLimitsPath(h.units, uid))
	if err != nil {
		return props
	}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, _ := strings.Cut(line, "=")
		switch key {
		case "MemoryMax":
			var mb int64
			_, _ = fmt.Sscanf(value, "%dM", &mb)
			props["MemoryMax"] = fmt.Sprint(mb << 20)
		case "MemorySwapMax":
			props["MemorySwapMax"] = value
		case "TasksMax":
			props["TasksMax"] = value
		case "CPUQuota":
			var percent int
			_, _ = fmt.Sscanf(value, "%d%%", &percent)
			props["CPUQuotaPerSecUSec"] = fmt.Sprintf("%dms", percent*10)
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
