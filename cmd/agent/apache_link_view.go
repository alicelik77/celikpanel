package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Apache's protected view (D-055, A1a fix round 1). Apache's workers read
// every site's files through the web server's group, and Apache has no
// setting that refuses links without a race: Options None (and
// SymLinksIfOwnerMatch) are checked by a path walk before the open, so a
// site that swaps a file for a link between the two served another site's
// file (measured: 639 of 20000 requests on Debian 13, 583 on Ubuntu 26.04).
// The boundary is therefore the kernel's: Apache runs in its own mount
// namespace in which the sites' folder is bound onto itself with the mount
// flag nosymfollow (Linux 5.10), so every open through a link anywhere under
// that folder fails at the open itself (ELOOP); no race is left (0 of 20000
// on both systems). Every other process on the server, the sites' PHP pools
// included, sees the folder as before.
//
// Three files make it, all native and left in place when CelikPanel is
// removed (Apache keeps running protected without the panel, D-022):
//
//   - a systemd drop-in (apacheLinkViewDropIn) that starts the stock
//     `apachectl start` inside `unshare --mount --propagation private` after
//     the bind and the remount;
//   - a link in the sites' folder (apacheLinkViewProbeName) that Apache can
//     follow only outside its view;
//   - a configuration (apacheLinkViewConfName) that, when that link can be
//     followed, closes every address of every site with 403: an Apache
//     started outside the view (by hand, or after the drop-in was removed)
//     serves nothing of a customer's.
//
// The "one read" (apacheLinkViewInForce) says whether the view is in force:
// the master's mount table holds the sites' folder with nosymfollow.
//
// Apache'nin korumalı görünümü: Apache kendi bağlama ad alanında çalışır;
// orada sitelerin klasörü nosymfollow ile bağlanır ve çekirdek hiçbir
// bağlantıyı izlemez. Görünüm dışında başlatılan Apache her adrese 403 verir.

const (
	apacheLinkViewDropInName = "celikpanel-nosymfollow.conf"
	apacheLinkViewConfName   = "zz-celikpanel-view.conf"
	// apacheLinkViewProbeName starts with a dot: no site name does
	// (hostingpath.ValidSiteName), so no reader of the sites' folder takes it
	// for a site.
	apacheLinkViewProbeName = ".celikpanel-view-probe"
	// apacheLinkViewProbeTarget is a file every Debian and Ubuntu system has
	// (systemd and the package tools read it; CelikPanel itself recognises
	// the system by it, os_release_facts.go), readable by everyone and
	// holding nothing secret, and a file, not a folder, so a reader that
	// followed the link would find nothing to walk into.
	apacheLinkViewProbeTarget = "/etc/os-release"
	// apacheStockStartCommand is the stock unit's start command the drop-in
	// was measured with on Debian 13 and Ubuntu 26.04.
	apacheStockStartCommand = "/usr/sbin/apachectl start"
	apacheUnsharePath       = "/usr/bin/unshare"
)

// apacheStockUnitTypes are the stock units' types the drop-in was measured
// with: Debian 13's apache2.service is Type=forking, Ubuntu 26.04's is
// Type=notify (with the same ExecStart); the view held on both.
var apacheStockUnitTypes = []string{"forking", "notify"}

// Seams for tests.
var (
	apacheLinkViewDropInDir = "/etc/systemd/system/apache2.service.d"
	apacheMasterPIDFile     = "/run/apache2/apache2.pid"
	apacheProcRoot          = "/proc"
	// apacheHostMountInfo is the mount table of the server's own namespace
	// (systemd's, PID 1); the Agent's may differ.
	apacheHostMountInfo = "/proc/1/mountinfo"
	// apacheLinkViewProofWait bounds the wait for a worker after a restart.
	apacheLinkViewProofWait = 15 * time.Second
)

// apacheLinkViewSafePath: the sites' folder goes into a shell line between
// single quotes and into a systemd line (where % is a specifier), so only
// these characters are accepted.
var apacheLinkViewSafePath = regexp.MustCompile(`^/[A-Za-z0-9._/-]+$`)

// apacheLinkViewDropIn is the drop-in's text for the sites' folder. The
// folder's path appears once in the code (hostingpath) and is put into the
// line from there.
func apacheLinkViewDropIn(sitesRoot string) (string, error) {
	if !apacheLinkViewSafePath.MatchString(sitesRoot) || strings.Contains(sitesRoot, "..") {
		return "", fmt.Errorf("the sites' folder %q cannot be written into Apache's start line", sitesRoot)
	}
	// nosuid,nodev (review 1, S6): a bind remount sets the per-mount flags it
	// names and clears the others, so the view's mount carries them itself
	// whatever the server's own mount of the folder has. Apache only reads
	// files there; nothing it runs is a set-id program or a device in a site.
	mount := fmt.Sprintf("mount --bind %[1]s %[1]s && mount -o remount,bind,nosymfollow,nosuid,nodev %[1]s %[1]s", sitesRoot)
	return "# Written by CelikPanel when it installed Apache (D-055). Apache runs in\n" +
		"# its own mount namespace in which the sites' folder is mounted with\n" +
		"# nosymfollow: the kernel follows no link there, so no site can serve\n" +
		"# another's files through one (and nosuid,nodev). Apache may make\n" +
		"# mount namespaces only.\n" +
		"# Removing CelikPanel leaves this file; Apache keeps running protected.\n" +
		"# CelikPanel yazdi: Apache, sitelerin klasorunde hicbir baglantiyi izlemez.\n" +
		"# Stock start command replaced: " + apacheStockStartCommand + "\n" +
		"[Service]\n" +
		"RestrictNamespaces=\n" +
		"RestrictNamespaces=mnt\n" +
		"ExecStart=\n" +
		"ExecStart=" + apacheUnsharePath + " --mount --propagation private /bin/sh -ec '" + mount +
		" && exec " + apacheStockStartCommand + "'\n", nil
}

// apacheLinkViewConf is the configuration that fails closed outside the view.
func apacheLinkViewConf(sitesRoot string) string {
	return "# Written by CelikPanel when it installed Apache (D-055). The link named\n" +
		"# below can be followed only outside Apache's protected view; an Apache\n" +
		"# started there (by hand, or without CelikPanel's systemd drop-in)\n" +
		"# answers every address with 403. Start it with: systemctl restart apache2\n" +
		"# CelikPanel yazdi: korumali gorunum disinda baslayan Apache her adrese 403 verir.\n" +
		"<IfFile " + filepath.Join(sitesRoot, apacheLinkViewProbeName) + ">\n" +
		"    <Location \"/\">\n" +
		"        Require all denied\n" +
		"    </Location>\n" +
		"</IfFile>\n"
}

// unescapeMountInfo undoes the kernel's octal escapes (\040 for a space).
func unescapeMountInfo(field string) string {
	if !strings.Contains(field, `\`) {
		return field
	}
	var out strings.Builder
	for i := 0; i < len(field); i++ {
		if field[i] == '\\' && i+4 <= len(field) {
			if value, err := strconv.ParseUint(field[i+1:i+4], 8, 8); err == nil {
				out.WriteByte(byte(value))
				i += 3
				continue
			}
		}
		out.WriteByte(field[i])
	}
	return out.String()
}

// mountInfoEntry is one line of a mount table.
type mountInfoEntry struct {
	mountPoint string
	options    []string // the mount's own options (field 6)
	fsType     string
	source     string
}

func parseMountInfo(data []byte) []mountInfoEntry {
	var entries []mountInfoEntry
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 10 {
			continue
		}
		entry := mountInfoEntry{mountPoint: unescapeMountInfo(fields[4]), options: strings.Split(fields[5], ",")}
		for i := 6; i < len(fields)-2; i++ {
			if fields[i] == "-" {
				entry.fsType = fields[i+1]
				entry.source = unescapeMountInfo(fields[i+2])
				break
			}
		}
		entries = append(entries, entry)
	}
	return entries
}

// mountsUnder names what is mounted below folder (not at it).
func mountsUnder(data []byte, folder string) []string {
	prefix := strings.TrimSuffix(filepath.Clean(folder), "/") + "/"
	var found []string
	for _, entry := range parseMountInfo(data) {
		if strings.HasPrefix(entry.mountPoint, prefix) {
			found = append(found, fmt.Sprintf("%s (%s from %s)", entry.mountPoint, entry.fsType, entry.source))
		}
	}
	return found
}

// viewInMountInfo: the topmost mount at folder carries nosymfollow.
func viewInMountInfo(data []byte, folder string) bool {
	folder = filepath.Clean(folder)
	inForce := false
	for _, entry := range parseMountInfo(data) {
		if entry.mountPoint != folder {
			continue
		}
		// A later line at the same point is mounted on top of the earlier.
		inForce = false
		for _, option := range entry.options {
			if option == "nosymfollow" {
				inForce = true
			}
		}
	}
	return inForce
}

// apacheNotRunningError is Apache's master not running (yet): after a boot
// it may still be starting. Review 1, S4: its own state, not "outside the
// view".
type apacheNotRunningError struct{ reason string }

func (e *apacheNotRunningError) Error() string { return e.reason }

// apacheMasterPID is the running master's process, from its pid file.
func apacheMasterPID() (int, error) {
	data, err := os.ReadFile(apacheMasterPIDFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, &apacheNotRunningError{reason: "Apache is not running (it has no pid file)"}
		}
		return 0, fmt.Errorf("Apache's pid file could not be read: %w", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 1 {
		return 0, fmt.Errorf("Apache's pid file does not hold a process number")
	}
	if !apacheProcessIsApache(pid) {
		return 0, &apacheNotRunningError{reason: fmt.Sprintf("Apache is not running (its pid file names process %d, which is not Apache)", pid)}
	}
	return pid, nil
}

func apacheProcessIsApache(pid int) bool {
	comm, err := os.ReadFile(filepath.Join(apacheProcRoot, strconv.Itoa(pid), "comm"))
	if err != nil {
		return false
	}
	name := strings.TrimSpace(string(comm))
	return name == "apache2" || name == "httpd"
}

// processViewInForce is the one read on one process.
func processViewInForce(pid int, sitesRoot string) (bool, error) {
	data, err := os.ReadFile(filepath.Join(apacheProcRoot, strconv.Itoa(pid), "mountinfo"))
	if err != nil {
		return false, fmt.Errorf("the mount table of Apache's process %d could not be read: %w", pid, err)
	}
	return viewInMountInfo(data, sitesRoot), nil
}

// apacheLinkViewInForce is the "one read": nil when Apache's master runs
// and its mount table holds the sites' folder with nosymfollow; otherwise
// the reason. A master that is not running is its own state
// (apacheNotRunningError): every write of an Apache site's file ends in a
// reload, and a stopped Apache cannot be reloaded (the write would be put
// back anyway); the refusal says what to do instead of a failed reload.
func apacheLinkViewInForce(sitesRoot string) error {
	pid, err := apacheMasterPID()
	if err != nil {
		return err
	}
	inForce, err := processViewInForce(pid, sitesRoot)
	if err != nil {
		return err
	}
	if !inForce {
		return fmt.Errorf("Apache (process %d) was started outside its protected view: links in %s can be followed", pid, sitesRoot)
	}
	return nil
}

// apacheWorkerOf is one child process of the master that is Apache.
func apacheWorkerOf(master int) (int, bool) {
	workers := apacheWorkersOf(master)
	if len(workers) == 0 {
		return 0, false
	}
	return workers[0], true
}

// apacheWorkersOf is every child process of the master that is Apache.
func apacheWorkersOf(master int) []int {
	entries, err := os.ReadDir(apacheProcRoot)
	if err != nil {
		return nil
	}
	var workers []int
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid == master {
			continue
		}
		stat, err := os.ReadFile(filepath.Join(apacheProcRoot, entry.Name(), "stat"))
		if err != nil {
			continue
		}
		// The parent is the second field after the command's closing ")".
		end := bytes.LastIndexByte(stat, ')')
		if end < 0 {
			continue
		}
		fields := strings.Fields(string(stat[end+1:]))
		if len(fields) < 2 {
			continue
		}
		if parent, err := strconv.Atoi(fields[1]); err == nil && parent == master && apacheProcessIsApache(pid) {
			workers = append(workers, pid)
		}
	}
	return workers
}

// apacheLinkViewProof is readiness's proof: the one read on the master and
// on one worker, waiting a short while for the worker after a restart.
func apacheLinkViewProof(ctx context.Context, sitesRoot string) error {
	deadline := time.Now().Add(apacheLinkViewProofWait)
	var last error
	for {
		last = func() error {
			if err := apacheLinkViewInForce(sitesRoot); err != nil {
				return err
			}
			master, _ := apacheMasterPID()
			worker, ok := apacheWorkerOf(master)
			if !ok {
				return fmt.Errorf("Apache (process %d) has no worker yet", master)
			}
			inForce, err := processViewInForce(worker, sitesRoot)
			if err != nil {
				return err
			}
			if !inForce {
				return fmt.Errorf("Apache's worker %d is outside the protected view", worker)
			}
			return nil
		}()
		if last == nil || time.Now().After(deadline) {
			return last
		}
		select {
		case <-ctx.Done():
			return errors.Join(last, ctx.Err())
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// apacheLinkViewCheck is the one read before an Apache site's file is
// written (a test seam).
var apacheLinkViewCheck = func() error { return apacheLinkViewInForce(hostingpath.SitesRoot()) }

// apacheLinkViewError is the refusal of a write while the view is not in
// force (D-024: the reason, who acts, the next action, how work resumes).
type apacheLinkViewError struct{ reason error }

func (e *apacheLinkViewError) Error() string {
	return transport.SiteWebServerLinkViewNotInForce + ": " + e.reason.Error() +
		"; the site's Apache file was not written. Apache must run in its protected view, where no link in the sites' folder is followed. " +
		"Who acts: the server's administrator. Next: restart Apache with `systemctl restart apache2`; " +
		"if it stays so, repair Apache from Components. Then save the same change again."
}

func (e *apacheLinkViewError) Unwrap() error { return e.reason }

// apacheNotRunningRefusal is the refusal of a write while Apache is not
// running: a prerequisite not met yet, not a verified failure of the view
// (review 1, S4). The site keeps the file it was last written with.
type apacheNotRunningRefusal struct {
	reason error
	waited time.Duration
}

func (e *apacheNotRunningRefusal) Error() string {
	waited := ""
	if e.waited > 0 {
		waited = fmt.Sprintf(" (waited %s for it to start)", e.waited)
	}
	return transport.SiteWebServerNotRunning + ": " + e.reason.Error() + waited +
		"; the site's Apache file was not written and the site keeps the file it was last written with. " +
		"Who acts: nobody while Apache is starting; if it stays stopped, the server's administrator. " +
		"Next: start Apache with `systemctl start apache2` (it starts in its protected view); " +
		"the Panel writes the file again at its next start, or save the same change again."
}

func (e *apacheNotRunningRefusal) Unwrap() error { return e.reason }

// apacheNotRunningWait is how long a start batch (the Panel's re-render
// after a boot) waits for an Apache that is not running yet; apacheNotRunningPoll
// is how often it looks (test seams).
var (
	apacheNotRunningWait = 60 * time.Second
	apacheNotRunningPoll = time.Second
)

// apacheLinkViewRefusal is the refusal for a batch: every item is answered
// with the code and nothing is written. Apache not running is its own coded
// state; a batch of the Panel's start (every item SiteFileTriggerStartup)
// waits up to apacheNotRunningWait for it to come up, so the re-render after
// a boot resumes by itself once Apache is up instead of being refused.
func apacheLinkViewRefusal(items []services.ManagedVhostItem) error {
	err := apacheLinkViewCheck()
	var notRunning *apacheNotRunningError
	if errors.As(err, &notRunning) && apacheStartBatch(items) {
		started := time.Now()
		for errors.As(err, &notRunning) && time.Since(started) < apacheNotRunningWait {
			time.Sleep(apacheNotRunningPoll)
			err = apacheLinkViewCheck()
		}
		if errors.As(err, &notRunning) {
			return &apacheNotRunningRefusal{reason: err, waited: apacheNotRunningWait}
		}
	}
	if errors.As(err, &notRunning) {
		return &apacheNotRunningRefusal{reason: err}
	}
	if err != nil {
		return &apacheLinkViewError{reason: err}
	}
	return nil
}

func apacheStartBatch(items []services.ManagedVhostItem) bool {
	for _, item := range items {
		if item.Trigger != transport.SiteFileTriggerStartup {
			return false
		}
	}
	return len(items) > 0
}

// ApplyManagedVhosts refuses the whole batch while Apache's view is not in
// force; otherwise the generator writes it. Removing a site's file
// (RemoveSiteVhost) is never refused by this.
func (w apacheWebServer) ApplyManagedVhosts(items []services.ManagedVhostItem) ([]transport.SiteFileResult, error) {
	if err := apacheLinkViewRefusal(items); err != nil {
		return nil, err
	}
	return w.ApacheGenerator.ApplyManagedVhosts(items)
}

// ApplyManagedVhost is ApplyManagedVhosts for one site.
func (w apacheWebServer) ApplyManagedVhost(item services.ManagedVhostItem) (transport.SiteFileResult, error) {
	if err := apacheLinkViewRefusal([]services.ManagedVhostItem{item}); err != nil {
		return transport.SiteFileResult{}, err
	}
	return w.ApacheGenerator.ApplyManagedVhost(item)
}

// apacheUnitForm is what `systemctl show` and the unit's files say about
// apache2.service.
type apacheUnitForm struct {
	fragment string
	dropIns  []string
}

// readApacheUnitForm asks systemd where apache2.service's files are.
func readApacheUnitForm(ctx context.Context, run apacheReadyRunner) (apacheUnitForm, error) {
	output, err := run(ctx, "systemctl", "show", "apache2.service", "--property=LoadState", "--property=FragmentPath", "--property=DropInPaths")
	if err != nil {
		return apacheUnitForm{}, fmt.Errorf("systemctl show apache2 failed (%s): %w", apacheReadyFirstLine(output), err)
	}
	var form apacheUnitForm
	loaded := false
	for _, line := range strings.Split(string(output), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch key {
		case "LoadState":
			loaded = value == "loaded"
		case "FragmentPath":
			form.fragment = value
		case "DropInPaths":
			form.dropIns = strings.Fields(value)
		}
	}
	if !loaded || form.fragment == "" {
		return apacheUnitForm{}, errors.New("systemd has no apache2.service loaded")
	}
	return form, nil
}

// unitServiceValues reads one key's values from a unit file's [Service]
// section; an empty assignment clears the list, as systemd does.
func unitServiceValues(data []byte, key string) []string {
	var values []string
	section := ""
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = line
			continue
		}
		if section != "[Service]" {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(name) != key {
			continue
		}
		value = strings.TrimSpace(value)
		if value == "" {
			values = nil
			continue
		}
		values = append(values, value)
	}
	return values
}

// checkApacheUnitForm refuses a unit that is not the measured form: the
// stock file's Type and ExecStart, and no other drop-in that changes them.
func checkApacheUnitForm(form apacheUnitForm, ourDropIn string) error {
	refuse := func(format string, args ...any) error {
		return &apacheReadyRefusal{code: transport.ApacheReadyUnitNotMeasured,
			reason: fmt.Sprintf(format, args...) + "; CelikPanel starts Apache in its protected view only from the unit the package ships and does not guess another start command",
			who:    "the server's administrator",
			next:   "remove the drop-in or the unit file that changes apache2.service's Type or ExecStart (see `systemctl cat apache2`), run `systemctl daemon-reload`, then repair Apache from Components"}
	}
	data, err := os.ReadFile(form.fragment)
	if err != nil {
		return refuse("apache2.service (%s) could not be read: %v", form.fragment, err)
	}
	if types := unitServiceValues(data, "Type"); len(types) != 1 || !slices.Contains(apacheStockUnitTypes, types[0]) {
		return refuse("%s has Type=%s, not Type=%s", form.fragment, strings.Join(types, ","), strings.Join(apacheStockUnitTypes, " or Type="))
	}
	if starts := unitServiceValues(data, "ExecStart"); len(starts) != 1 || starts[0] != apacheStockStartCommand {
		return refuse("%s starts Apache with %q, not %q", form.fragment, strings.Join(starts, "; "), apacheStockStartCommand)
	}
	for _, dropIn := range form.dropIns {
		if filepath.Clean(dropIn) == filepath.Clean(ourDropIn) {
			continue
		}
		data, err := os.ReadFile(dropIn)
		if err != nil {
			return refuse("the drop-in %s could not be read: %v", dropIn, err)
		}
		for _, key := range []string{"Type", "ExecStart"} {
			if hasServiceKey(data, key) {
				return refuse("the drop-in %s sets %s", dropIn, key)
			}
		}
	}
	return nil
}

func hasServiceKey(data []byte, key string) bool {
	section := ""
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = line
			continue
		}
		if name, _, ok := strings.Cut(line, "="); ok && section == "[Service]" && strings.TrimSpace(name) == key {
			return true
		}
	}
	return false
}

// planApacheLinkView plans the view's files; nothing is changed. A mount
// under the sites' folder, a unit of another form or a changed CelikPanel
// file is a refusal. dropInChanged says the drop-in is among the changes.
func planApacheLinkView(ctx context.Context, env apacheReadyEnv, run apacheReadyRunner) ([]apacheReadyOp, bool, error) {
	mounts, err := os.ReadFile(env.hostMountInfo)
	if err != nil {
		return nil, false, apacheReadyReadRefusal(env.hostMountInfo, err)
	}
	if under := mountsUnder(mounts, env.sitesRoot); len(under) > 0 {
		return nil, false, &apacheReadyRefusal{code: transport.ApacheReadySitesRootHasMount,
			reason: strings.Join(under, ", ") + " is mounted under the sites' folder " + env.sitesRoot + "; Apache's protected view binds that folder alone and would not see it",
			who:    "the server's administrator",
			next:   "unmount it (or mount it at the sites' folder itself), then repair Apache from Components"}
	}
	dropInPath := filepath.Join(env.dropInDir, apacheLinkViewDropInName)
	form, err := readApacheUnitForm(ctx, run)
	if err != nil {
		return nil, false, &apacheReadyRefusal{code: transport.ApacheReadyUnitNotMeasured,
			reason: "systemd could not say where apache2.service's files are (" + err.Error() + ")",
			who:    "the server's administrator",
			next:   "check `systemctl status apache2` and `systemctl cat apache2`, then repair Apache from Components"}
	}
	if err := checkApacheUnitForm(form, dropInPath); err != nil {
		return nil, false, err
	}
	if _, err := os.Stat(apacheUnsharePath); err != nil {
		return nil, false, &apacheReadyRefusal{code: transport.ApacheReadyUnshareMissing,
			reason: apacheUnsharePath + " is not on this server (util-linux): Apache's protected view cannot be made",
			who:    "the server's administrator",
			next:   "install util-linux (`apt-get install util-linux`), then repair Apache from Components"}
	}
	dropIn, err := apacheLinkViewDropIn(env.sitesRoot)
	if err != nil {
		return nil, false, &apacheReadyRefusal{code: transport.ApacheReadyReadFailed,
			reason: "the start in the protected view cannot be written for this sites' folder (" + err.Error() + ")",
			who:    "the server's administrator",
			next:   "report this to CelikPanel's support with this line; the sites' folder is CelikPanel's own and is not changed on a server"}
	}

	var ops []apacheReadyOp
	dropInChanged := false
	switch info, err := os.Lstat(env.dropInDir); {
	case errors.Is(err, os.ErrNotExist):
		ops = append(ops, apacheReadyOp{kind: "mkdir", path: env.dropInDir, mode: 0o755, what: "folder " + env.dropInDir + " made"})
	case err != nil:
		return nil, false, apacheReadyReadRefusal(env.dropInDir, err)
	case !info.IsDir():
		return nil, false, apacheOwnerFileRefusal(env.dropInDir, "is not a folder")
	}
	writeOp, err := planApacheReadyFile(dropInPath, dropIn, "Apache's start in its protected view ("+apacheLinkViewDropInName+") written")
	if err != nil {
		return nil, false, err
	}
	if writeOp != nil {
		ops = append(ops, *writeOp)
		dropInChanged = true
	}

	switch info, err := os.Lstat(env.sitesRoot); {
	case errors.Is(err, os.ErrNotExist):
		ops = append(ops, apacheReadyOp{kind: "mkdir", path: env.sitesRoot, mode: hostingBaseMode, what: "the sites' folder " + env.sitesRoot + " made"})
	case err != nil:
		return nil, false, apacheReadyReadRefusal(env.sitesRoot, err)
	case !info.IsDir():
		return nil, false, apacheOwnerFileRefusal(env.sitesRoot, "is not a folder")
	}
	probe := filepath.Join(env.sitesRoot, apacheLinkViewProbeName)
	switch target, err := os.Readlink(probe); {
	case err == nil && target == apacheLinkViewProbeTarget:
	case err == nil:
		return nil, false, apacheOwnerFileRefusal(probe, "points to "+target+", not to "+apacheLinkViewProbeTarget)
	case errors.Is(err, os.ErrNotExist):
		ops = append(ops, apacheReadyOp{kind: "link", path: probe, target: apacheLinkViewProbeTarget, what: "the view's probe link " + probe + " made"})
	default:
		return nil, false, apacheOwnerFileRefusal(probe, "is not a link")
	}

	confPath := filepath.Join(env.root, "conf-available", apacheLinkViewConfName)
	confOp, err := planApacheReadyFile(confPath, apacheLinkViewConf(env.sitesRoot), "CelikPanel's configuration "+apacheLinkViewConfName+" written")
	if err != nil {
		return nil, false, err
	}
	if confOp != nil {
		ops = append(ops, *confOp)
	}
	linkOp, err := planApacheReadyLink(filepath.Join(env.root, "conf-enabled", apacheLinkViewConfName), "../conf-available/"+apacheLinkViewConfName,
		"configuration "+strings.TrimSuffix(apacheLinkViewConfName, ".conf")+" on")
	if err != nil {
		return nil, false, err
	}
	if linkOp != nil {
		ops = append(ops, *linkOp)
	}
	return ops, dropInChanged, nil
}

// planApacheReadyFile plans one CelikPanel file: written when absent, kept
// as it is when it is CelikPanel's text, a refusal when it was changed.
func planApacheReadyFile(path, content, what string) (*apacheReadyOp, error) {
	switch data, err := os.ReadFile(path); {
	case err == nil && bytes.Equal(data, []byte(content)):
		return nil, nil
	case err == nil:
		return nil, apacheOwnFileChangedRefusal(path)
	case errors.Is(err, os.ErrNotExist):
		return &apacheReadyOp{kind: "write", path: path, content: content, what: what}, nil
	default:
		return nil, apacheReadyReadRefusal(path, err)
	}
}

// planApacheReadyLink plans one enabling link.
func planApacheReadyLink(path, target, what string) (*apacheReadyOp, error) {
	switch got, err := os.Readlink(path); {
	case err == nil && got == target:
		return nil, nil
	case err == nil:
		return nil, apacheOwnerFileRefusal(path, "points to "+got+", not to CelikPanel's configuration")
	case errors.Is(err, os.ErrNotExist):
		return &apacheReadyOp{kind: "link", path: path, target: target, what: what}, nil
	default:
		return nil, apacheOwnerFileRefusal(path, "is not a link")
	}
}
