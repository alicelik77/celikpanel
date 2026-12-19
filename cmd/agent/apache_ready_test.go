package main

import (
	"context"
	"crypto/md5" // #nosec G501 -- dpkg's own record of conffiles
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-055 slice A1a, decision 3: Apache's readiness step, on a copy of the
// links and files a fresh Debian 13 install leaves (APACHE-FACTS Q3), with a
// fake command runner.

// apacheStockModules are the modules the apache2 package enables by itself
// (measured, apachePackageEnabledModules).
var apacheStockModules = apachePackageEnabledModules

var apacheAvailableModules = []string{
	"access_compat", "alias", "auth_basic", "authn_core", "authn_file", "authz_core", "authz_host", "authz_user",
	"autoindex", "cgi", "cgid", "dav", "dav_fs", "deflate", "dir", "env", "filter", "headers", "http2", "include", "info",
	"mime", "mpm_event", "mpm_prefork", "mpm_worker", "negotiation", "php8.4", "proxy", "proxy_fcgi", "proxy_http",
	"reqtimeout", "rewrite", "setenvif", "socache_shmcb", "ssl", "status", "userdir",
}

// apacheModulesWithConf have a .conf beside their .load (Debian).
var apacheModulesWithConf = map[string]bool{
	"alias": true, "autoindex": true, "deflate": true, "dir": true, "mime": true, "mpm_event": true, "mpm_prefork": true,
	"mpm_worker": true, "negotiation": true, "reqtimeout": true, "setenvif": true, "status": true, "ssl": true, "http2": true,
	"info": true, "userdir": true, "php8.4": true, "proxy": true, "cgid": true, "dav_fs": true,
}

func writeApacheStockTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"mods-available", "mods-enabled", "conf-available", "conf-enabled", "sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, text string) {
		if err := os.WriteFile(filepath.Join(root, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := func(target, path string) {
		if err := os.Symlink(target, filepath.Join(root, path)); err != nil {
			t.Fatal(err)
		}
	}
	for _, module := range apacheAvailableModules {
		write("mods-available/"+module+".load", "LoadModule "+module+"_module x.so\n")
		if apacheModulesWithConf[module] {
			write("mods-available/"+module+".conf", "# "+module+"\n")
		}
	}
	for _, module := range apacheStockModules {
		link("../mods-available/"+module+".load", "mods-enabled/"+module+".load")
		if apacheModulesWithConf[module] {
			link("../mods-available/"+module+".conf", "mods-enabled/"+module+".conf")
		}
	}
	for _, conf := range apachePackageEnabledConfs {
		write("conf-available/"+conf+".conf", "# "+conf+"\n")
		link("../conf-available/"+conf+".conf", "conf-enabled/"+conf+".conf")
	}
	// php-fpm's configuration is available, not enabled (measured).
	write("conf-available/php8.4-fpm.conf", "# php8.4-fpm\n")
	write("apache2.conf", "IncludeOptional conf-enabled/*.conf\n")
	write("sites-available/000-default.conf", "<VirtualHost *:80>\n</VirtualHost>\n")
	link("../sites-available/000-default.conf", "sites-enabled/000-default.conf")
	return root
}

// apacheTreeState is every entry of the enabled folders (name -> link target)
// and CelikPanel's file, for exact comparisons.
func apacheTreeState(t *testing.T, root string) map[string]string {
	t.Helper()
	state := map[string]string{}
	for _, dir := range []string{"mods-enabled", "conf-enabled", "sites-enabled", "conf-available"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			path := filepath.Join(root, dir, entry.Name())
			if target, err := os.Readlink(path); err == nil {
				state[dir+"/"+entry.Name()] = "-> " + target
				continue
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			state[dir+"/"+entry.Name()] = string(data)
		}
	}
	return state
}

func enabledModules(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, "mods-enabled"))
	if err != nil {
		t.Fatal(err)
	}
	var modules []string
	for _, entry := range entries {
		if name, ok := strings.CutSuffix(entry.Name(), ".load"); ok {
			modules = append(modules, name)
		}
	}
	sort.Strings(modules)
	return modules
}

type fakeApacheRunner struct {
	calls []string
	fail  map[string]error
	// show is systemctl show's answer about apache2.service.
	show string
	// conffiles is dpkg-query's answer: the package's conffiles and MD5s.
	conffiles string
	// active is `systemctl is-active apache2`'s word after a stop.
	active string
	// version is dpkg's version of apache2; status its three words.
	version, status string
	// enabled is `systemctl is-enabled apache2`'s word ("" is enabled).
	enabled string
}

const (
	apacheShowCall      = "systemctl show apache2.service --property=LoadState --property=FragmentPath --property=DropInPaths"
	apacheConffilesCall = "dpkg-query -W -f=${Conffiles}\\n apache2"
	apacheIsActiveCall  = "systemctl is-active apache2"
	apacheVersionCall   = "dpkg-query -W -f=${Version} apache2"
	apacheStatusCall    = "dpkg-query -W -f=${db:Status-Want} ${db:Status-Eflag} ${db:Status-Status} apache2"
	apacheIsEnabledCall = "systemctl is-enabled apache2"
)

// apacheConffilesOf is dpkg's record of every file of the tree as it is now,
// named under /etc/apache2.
func apacheConffilesOf(t *testing.T, root string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Type()&fs.ModeSymlink != 0 {
			return err
		}
		if dir := filepath.Base(filepath.Dir(path)); strings.HasSuffix(dir, "-enabled") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		sum := md5.Sum(data) // #nosec G401
		out.WriteString(" " + apacheReadyRoot + "/" + filepath.ToSlash(rel) + " " + hex.EncodeToString(sum[:]) + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func (f *fakeApacheRunner) run(_ context.Context, name string, args ...string) ([]byte, error) {
	call := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, call)
	if err := f.fail[call]; err != nil {
		return []byte("AH00526: Syntax error on line 1\n"), err
	}
	switch call {
	case apacheShowCall:
		return []byte(f.show), nil
	case apacheConffilesCall:
		return []byte(f.conffiles), nil
	case apacheIsActiveCall:
		if f.active == "" {
			return []byte("inactive\n"), errors.New("exit status 3")
		}
		return []byte(f.active + "\n"), nil
	case apacheIsEnabledCall:
		if f.enabled == "" {
			return []byte("enabled\n"), nil
		}
		if f.enabled != "enabled" {
			return []byte(f.enabled + "\n"), errors.New("exit status 1")
		}
		return []byte(f.enabled + "\n"), nil
	case apacheVersionCall:
		return []byte(f.version), nil
	case apacheStatusCall:
		if f.status == "" {
			return []byte("dpkg-query: no packages found matching apache2\n"), errors.New("exit status 1")
		}
		return []byte(f.status), nil
	}
	return []byte("Syntax OK\n"), nil
}

// mutations are the calls that change something (systemctl show,
// dpkg-query and systemctl is-active are reads).
func (f *fakeApacheRunner) mutations() []string {
	var out []string
	for _, call := range f.calls {
		if call != apacheShowCall && call != apacheConffilesCall && call != apacheIsActiveCall &&
			call != apacheVersionCall && call != apacheStatusCall && call != apacheIsEnabledCall {
			out = append(out, call)
		}
	}
	return out
}

// apacheStockUnit is Debian 13's apache2.service as the package ships it.
const apacheStockUnit = `[Unit]
Description=The Apache HTTP Server
After=network.target remote-fs.target nss-lookup.target
Documentation=https://httpd.apache.org/docs/2.4/

[Service]
Type=forking
Environment=APACHE_STARTED_BY_SYSTEMD=true
ExecStart=/usr/sbin/apachectl start
ExecStop=/usr/sbin/apachectl graceful-stop
ExecReload=/usr/sbin/apachectl graceful
KillMode=mixed
PrivateTmp=true
Restart=on-abort
OOMPolicy=continue

[Install]
WantedBy=multi-user.target
`

// fakeApacheProof answers the one read on the master and a worker.
type fakeApacheProof struct {
	results []error // one per call; the last repeats
	calls   int
}

func (p *fakeApacheProof) proof(context.Context) error {
	p.calls++
	if len(p.results) == 0 {
		return nil
	}
	i := p.calls - 1
	if i >= len(p.results) {
		i = len(p.results) - 1
	}
	return p.results[i]
}

// apacheTestSetup is a stock Apache tree, a stock unit, a sites' folder and
// a mount table, all in temporary folders.
type apacheTestSetup struct {
	env    apacheReadyEnv
	runner *fakeApacheRunner
	proof  *fakeApacheProof
	unit   string
	// hardlinks is fs.protected_hardlinks as read.
	hardlinks string
	// masterAlive keeps Apache's master running after a stop.
	masterAlive bool
}

func newApacheTestSetup(t *testing.T) *apacheTestSetup {
	t.Helper()
	base := t.TempDir()
	unit := filepath.Join(base, "apache2.service")
	if err := os.WriteFile(unit, []byte(apacheStockUnit), 0o644); err != nil {
		t.Fatal(err)
	}
	sites := filepath.Join(base, "www", "sites")
	if err := os.MkdirAll(sites, 0o711); err != nil {
		t.Fatal(err)
	}
	mounts := filepath.Join(base, "mountinfo")
	if err := os.WriteFile(mounts, []byte("22 1 8:1 / / rw,relatime shared:1 - ext4 /dev/sda1 rw\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	proof := &fakeApacheProof{}
	useApacheInstallRecordAt(t)
	root := writeApacheStockTree(t)
	setup := &apacheTestSetup{
		env: apacheReadyEnv{
			root:          root,
			sitesRoot:     sites,
			dropInDir:     filepath.Join(base, "apache2.service.d"),
			hostMountInfo: mounts,
			proof:         proof.proof,
		},
		runner: &fakeApacheRunner{show: "LoadState=loaded\nFragmentPath=" + unit + "\nDropInPaths=\n",
			conffiles: apacheConffilesOf(t, root), version: "2.4.66-1\n", status: "install ok installed\n"},
		proof:     proof,
		unit:      unit,
		hardlinks: "1",
	}
	setup.env.hardlinks = func() (string, error) { return setup.hardlinks, nil }
	setup.env.masterGone = func() bool { return !setup.masterAlive }
	// This Apache was installed by CelikPanel's install job: the record was
	// begun before the package and completed after it.
	setup.installedByJob(t, "job-1")
	return setup
}

// useApacheInstallRecordAt puts the install record and dpkg's list of
// apache2's files in temporary folders, with an installation's list.
func useApacheInstallRecordAt(t *testing.T) {
	t.Helper()
	oldRecord, oldInfo := apacheInstallRecordDir, apacheDpkgInfoDir
	apacheInstallRecordDir = filepath.Join(t.TempDir(), "service-mutations", "apache-install")
	apacheDpkgInfoDir = t.TempDir()
	t.Cleanup(func() { apacheInstallRecordDir, apacheDpkgInfoDir = oldRecord, oldInfo })
	if err := os.WriteFile(filepath.Join(apacheDpkgInfoDir, "apache2.list"), []byte("/usr/sbin/apache2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// installedByJob is the install step of job: the record begun, the package
// "installed", the record completed.
func (s *apacheTestSetup) installedByJob(t *testing.T, job string) {
	t.Helper()
	if err := beginApacheInstallRecord(job); err != nil {
		t.Fatal(err)
	}
	if err := completeApacheInstallStep(context.Background(), s.runner.run); err != nil {
		t.Fatal(err)
	}
	s.runner.calls = nil
}

// reinstallPackage is dpkg writing apache2's list again (an install,
// reinstall or purge and install, measured).
func reinstallPackage(t *testing.T) {
	t.Helper()
	path := filepath.Join(apacheDpkgInfoDir, "apache2.list")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("/usr/sbin/apache2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func apacheInstallRecordGone(t *testing.T) bool {
	t.Helper()
	_, err := os.Stat(apacheInstallRecordDir)
	return errors.Is(err, os.ErrNotExist)
}

func (s *apacheTestSetup) ensure() ([]string, error) {
	return ensureApacheReadyAt(context.Background(), s.env, s.runner.run)
}

// state is the Apache tree plus the view's files.
func (s *apacheTestSetup) state(t *testing.T) map[string]string {
	t.Helper()
	state := apacheTreeState(t, s.env.root)
	if entries, err := os.ReadDir(s.env.dropInDir); err == nil {
		state["dropin-dir"] = "present"
		for _, entry := range entries {
			data, _ := os.ReadFile(filepath.Join(s.env.dropInDir, entry.Name()))
			state["dropin/"+entry.Name()] = string(data)
		}
	}
	entries, err := os.ReadDir(s.env.sitesRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		target, _ := os.Readlink(filepath.Join(s.env.sitesRoot, entry.Name()))
		state["sites/"+entry.Name()] = "-> " + target
	}
	return state
}

func TestApacheReadinessMakesTheStockInstallReadyAndIsIdempotent(t *testing.T) {
	setup := newApacheTestSetup(t)
	root, runner := setup.env.root, setup.runner
	changes, err := setup.ensure()
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) == 0 {
		t.Fatal("the first run must change the stock install")
	}
	if want := []string{apacheVersionCall, apacheConffilesCall, apacheShowCall, "systemctl daemon-reload", "apache2ctl -t", "systemctl restart apache2",
		apacheIsEnabledCall}; !reflect.DeepEqual(runner.calls, want) {
		t.Fatalf("commands %v, want %v", runner.calls, want)
	}
	// Every change is reported, the reload of systemd and the restart
	// included (review 1, M1), and alias.conf is off (S1).
	for _, want := range []string{"module status off", "module autoindex off", "site 000-default off",
		"module configuration alias off (alias.conf: the package's /icons/ on every site; a site's own /icons/ folder answers)",
		"systemd reloaded (apache2.service's drop-in changed)", "Apache restarted, and shown running in its protected view"} {
		if !contains(changes, want) {
			t.Fatalf("changes lack %q: %v", want, changes)
		}
	}
	if setup.proof.calls != 1 {
		t.Fatalf("the proof must be read once after the restart, read %d times", setup.proof.calls)
	}
	if !apacheInstallRecordGone(t) {
		t.Fatal("readiness succeeded: CelikPanel's install record and its folder must be gone")
	}
	want := []string{"access_compat", "alias", "auth_basic", "authn_core", "authn_file", "authz_core", "authz_host",
		"authz_user", "deflate", "dir", "env", "filter", "headers", "http2", "mime", "mpm_event", "proxy", "proxy_fcgi",
		"reqtimeout", "rewrite", "setenvif", "socache_shmcb", "ssl"}
	if got := enabledModules(t, root); !reflect.DeepEqual(got, want) {
		t.Fatalf("enabled modules\n got %v\nwant %v", got, want)
	}
	state := apacheTreeState(t, root)
	for _, gone := range []string{"conf-enabled/serve-cgi-bin.conf", "mods-enabled/alias.conf",
		"conf-enabled/other-vhosts-access-log.conf", "sites-enabled/000-default.conf"} {
		if _, ok := state[gone]; ok {
			t.Fatalf("%s must be off", gone)
		}
	}
	if _, ok := state["mods-enabled/proxy_http.load"]; ok {
		t.Fatal("proxy_http must not be enabled")
	}
	if state["conf-enabled/"+apacheReadyConfName] != "-> ../conf-available/"+apacheReadyConfName ||
		state["conf-available/"+apacheReadyConfName] != apacheReadyConf {
		t.Fatal("CelikPanel's configuration must be written and enabled")
	}
	for _, line := range []string{"ServerTokens Prod", "ServerSignature Off", "TraceEnable Off", "Header always unset X-Powered-By",
		"<Directory /var/www/celikpanel>", "AllowOverride None", "<VirtualHost *:80>", "Require all denied"} {
		if !strings.Contains(apacheReadyConf, line) {
			t.Fatalf("configuration lacks %q", line)
		}
	}

	view := setup.state(t)
	wantDropIn, _ := apacheLinkViewDropIn(setup.env.sitesRoot)
	if view["dropin/"+apacheLinkViewDropInName] != wantDropIn ||
		view["sites/"+apacheLinkViewProbeName] != "-> "+apacheLinkViewProbeTarget ||
		view["conf-available/"+apacheLinkViewConfName] != apacheLinkViewConf(setup.env.sitesRoot) ||
		view["conf-enabled/"+apacheLinkViewConfName] != "-> ../conf-available/"+apacheLinkViewConfName {
		t.Fatalf("the view's files are not in place: %v", view)
	}

	// The second run (a second install job on a CelikPanel Apache: no
	// install record, CelikPanel's readiness there) changes nothing and
	// restarts nothing: it reads the unit and proves the view, nothing more.
	runner.calls = nil
	again, err := setup.ensure()
	if err != nil || len(again) != 0 || len(runner.mutations()) != 0 {
		t.Fatalf("second run: changes %v err %v commands %v", again, err, runner.calls)
	}
	if setup.proof.calls != 2 {
		t.Fatalf("the second run must prove the view too (%d proofs)", setup.proof.calls)
	}
	if !reflect.DeepEqual(setup.state(t), view) || !reflect.DeepEqual(apacheTreeState(t, root), state) {
		t.Fatal("the second run changed something")
	}
}

// Review 2, M2: a repair only puts CelikPanel's own missing pieces back.
// CelikPanel's readiness is there; the owner removed a module of its list and
// the link of its configuration: both are made again and Apache restarted.
func TestApacheRepairPutsBackCelikPanelsOwnMissingPieces(t *testing.T) {
	setup := newApacheTestSetup(t)
	root := setup.env.root
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	if err := os.Remove(filepath.Join(root, "mods-enabled/headers.load")); err != nil {
		t.Fatal(err)
	}
	changes, err := setup.ensure()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("commands %v, want %v", setup.runner.calls, want)
	}
	for _, want := range []string{"module headers on", "Apache restarted, and shown running in its protected view"} {
		if !contains(changes, want) {
			t.Fatalf("changes lack %q: %v", want, changes)
		}
	}
	if !contains(enabledModules(t, root), "headers") {
		t.Fatal("headers must be on again")
	}
	// Fix round 5 (review 3A round 4, N1): CelikPanel's setup is its
	// configuration with one of its two links. An administrator's
	// `a2disconf zz-celikpanel` (the view's link still there), then a
	// repair: the link is back in one step, nothing turned off; the same
	// with the view's link removed and CelikPanel's own link there.
	for _, removed := range []string{apacheReadyConfName, apacheLinkViewConfName} {
		link := filepath.Join(root, "conf-enabled", removed)
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
		setup.runner.calls = nil
		changes, err := setup.ensure()
		if err != nil {
			t.Fatalf("%s's link removed: %v", removed, err)
		}
		if want := []string{"apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
			t.Fatalf("%s: commands %v, want %v", removed, setup.runner.calls, want)
		}
		want := "configuration " + strings.TrimSuffix(removed, ".conf") + " on"
		if !contains(changes, want) || !contains(changes, "Apache restarted, and shown running in its protected view") {
			t.Fatalf("%s: changes lack %q: %v", removed, want, changes)
		}
		for _, change := range changes {
			if strings.Contains(change, " off") {
				t.Fatalf("%s: a repair turned something off: %v", removed, changes)
			}
		}
		if target, err := os.Readlink(link); err != nil || target != "../conf-available/"+removed {
			t.Fatalf("%s must be linked again: %q %v", removed, target, err)
		}
	}
}

// Review 2, M2: a repair that would switch the MPM (the owner turned
// mpm_prefork on, mpm_event off) is refused before any change, with the
// commands.
func TestApacheRepairRefusesToSwitchTheMPM(t *testing.T) {
	setup := newApacheTestSetup(t)
	root := setup.env.root
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	setup.proof.calls = 0
	for _, name := range []string{"mpm_event.load", "mpm_event.conf"} {
		if err := os.Remove(filepath.Join(root, "mods-enabled", name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"mpm_prefork.load", "mpm_prefork.conf"} {
		if err := os.Symlink("../mods-available/"+name, filepath.Join(root, "mods-enabled", name)); err != nil {
			t.Fatal(err)
		}
	}
	before := setup.state(t)
	_, err := setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyRepairWouldTurnOff+": ") ||
		!strings.Contains(err.Error(), "MPM mpm_prefork (`a2dismod mpm_prefork` and `a2enmod mpm_event`)") ||
		!strings.Contains(err.Error(), "nothing was changed") || strings.Contains(err.Error(), "not kept apart") ||
		strings.Contains(err.Error(), "sent as text") {
		t.Fatalf("want the repair refusal naming the MPM, got %v", err)
	}
	if len(setup.runner.mutations()) != 0 || setup.proof.calls != 0 || !reflect.DeepEqual(setup.state(t), before) {
		t.Fatalf("something ran or changed: %v", setup.runner.calls)
	}
}

func TestApacheReadinessPutsEverythingBackWhenRefused(t *testing.T) {
	stopped := []string{"systemctl daemon-reload", "apache2ctl -t", "systemctl restart apache2", "systemctl daemon-reload", "systemctl stop apache2"}
	cases := []struct {
		name        string
		fail        string
		proof       error
		active      string // is-active's word after the stop
		masterAlive bool
		want        []string
		code        string // "" when Apache was never restarted
		stopped     bool   // the refusal says Apache stays stopped
	}{
		{name: "validation refused", fail: "apache2ctl -t",
			want: []string{"systemctl daemon-reload", "apache2ctl -t", "systemctl daemon-reload"}},
		// Review 1, S3: a restart that failed or timed out is an unknown
		// result, even when the stop afterwards is shown.
		{name: "restart failed", fail: "systemctl restart apache2", stopped: true,
			code: transport.ApacheReadyLinkViewUnknown, want: stopped},
		{name: "unshare refused: no proof", proof: errors.New("Apache (process 812) was started outside its protected view"), stopped: true,
			code: transport.ApacheReadyLinkViewNotProven, want: stopped},
		{name: "no proof and the stop not shown by systemd", proof: errors.New("Apache's worker 9 is outside the protected view"),
			active: "active", code: transport.ApacheReadyLinkViewUnknown, want: stopped},
		{name: "no proof and the master still there", proof: errors.New("Apache's worker 9 is outside the protected view"),
			masterAlive: true, code: transport.ApacheReadyLinkViewUnknown, want: stopped},
		{name: "no proof and the stop failed", proof: errors.New("Apache's worker 9 is outside the protected view"),
			fail: "systemctl stop apache2", code: transport.ApacheReadyLinkViewUnknown, want: stopped},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setup := newApacheTestSetup(t)
			before := setup.state(t)
			if tc.fail != "" {
				setup.runner.fail = map[string]error{tc.fail: errors.New("exit status 1")}
			}
			if tc.proof != nil {
				setup.proof.results = []error{tc.proof}
			}
			setup.runner.active = tc.active
			setup.masterAlive = tc.masterAlive
			changes, err := setup.ensure()
			if err == nil || changes != nil {
				t.Fatalf("want a refusal, got %v %v", changes, err)
			}
			if !strings.Contains(err.Error(), "put back") {
				t.Fatalf("the refusal must say everything was put back: %v", err)
			}
			if tc.fail != "" && !strings.Contains(err.Error(), "AH00526") {
				t.Fatalf("the refusal must say what failed: %v", err)
			}
			if tc.code != "" && !strings.HasPrefix(err.Error(), tc.code+": ") {
				t.Fatalf("want code %s, got %v", tc.code, err)
			}
			if tc.code == "" && (strings.Contains(err.Error(), transport.ApacheReadyLinkViewNotProven) || strings.Contains(err.Error(), transport.ApacheReadyLinkViewUnknown)) {
				t.Fatalf("Apache was not restarted, yet: %v", err)
			}
			if tc.stopped != strings.Contains(err.Error(), "is shown stopped, and stays stopped") {
				t.Fatalf("stopped=%v, refusal %v", tc.stopped, err)
			}
			if after := setup.state(t); !reflect.DeepEqual(after, before) {
				t.Fatalf("not put back exactly:\nbefore %v\nafter  %v", before, after)
			}
			if got := setup.runner.mutations(); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("commands %v, want %v", got, tc.want)
			}
		})
	}
}

func TestApacheReadinessRefusesTheOwnersFilesBeforeChangingAnything(t *testing.T) {
	cases := map[string]func(root string){
		"a regular file where a link is expected": func(root string) {
			path := filepath.Join(root, "mods-enabled", "status.load")
			_ = os.Remove(path)
			_ = os.WriteFile(path, []byte("LoadModule status_module x.so\n"), 0o644)
		},
		"a changed CelikPanel configuration": func(root string) {
			_ = os.WriteFile(filepath.Join(root, "conf-available", apacheReadyConfName), []byte("ServerTokens Full\n"), 0o644)
		},
		"a module that is not there": func(root string) {
			_ = os.Remove(filepath.Join(root, "mods-available", "http2.load"))
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			setup := newApacheTestSetup(t)
			change(setup.env.root)
			before := setup.state(t)
			if _, err := setup.ensure(); err == nil ||
				!strings.Contains(err.Error(), "nothing was changed") {
				t.Fatalf("want a refusal that changed nothing, got %v", err)
			}
			if len(setup.runner.mutations()) != 0 || setup.proof.calls != 0 || !reflect.DeepEqual(setup.state(t), before) {
				t.Fatalf("something changed: %v", setup.runner.calls)
			}
		})
	}
}

// Review 1, M1: the package's own enabled set, measured on 19 December 2026
// on Debian 13 and Ubuntu 26.04 (identical): `apt-get install -y
// --no-install-recommends apache2`, alone and after php-fpm.
func TestApachePackageEnabledSetIsTheMeasuredOne(t *testing.T) {
	const measuredModules = "access_compat.load alias.conf alias.load auth_basic.load authn_core.load authn_file.load authz_core.load " +
		"authz_host.load authz_user.load autoindex.conf autoindex.load deflate.conf deflate.load dir.conf dir.load env.load filter.load " +
		"mime.conf mime.load mpm_event.conf mpm_event.load negotiation.conf negotiation.load reqtimeout.conf reqtimeout.load " +
		"setenvif.conf setenvif.load status.conf status.load"
	const measuredConfs = "charset.conf localized-error-pages.conf other-vhosts-access-log.conf security.conf serve-cgi-bin.conf"
	modules := map[string]bool{}
	for _, name := range strings.Fields(measuredModules) {
		modules[strings.TrimSuffix(strings.TrimSuffix(name, ".load"), ".conf")] = true
	}
	var want []string
	for module := range modules {
		want = append(want, module)
	}
	sort.Strings(want)
	if !reflect.DeepEqual(apachePackageEnabledModules, want) {
		t.Fatalf("modules\n got %v\nwant %v", apachePackageEnabledModules, want)
	}
	var confs []string
	for _, name := range strings.Fields(measuredConfs) {
		confs = append(confs, strings.TrimSuffix(name, ".conf"))
	}
	if !reflect.DeepEqual(apachePackageEnabledConfs, confs) || !reflect.DeepEqual(apachePackageEnabledSites, []string{"000-default"}) {
		t.Fatalf("confs %v sites %v", apachePackageEnabledConfs, apachePackageEnabledSites)
	}
}

// Review 1, M1: an Apache that was there before (no install evidence for
// this job, no CelikPanel readiness) is refused with the code before any
// change: nothing changes byte for byte, no command but the reads runs.
func TestApacheReadinessNeverTakesOverAnApacheThatWasThere(t *testing.T) {
	setup := newApacheTestSetup(t)
	if err := forgetApacheInstallRecord(); err != nil {
		t.Fatal(err)
	}
	// The owner's own module and site.
	root := setup.env.root
	if err := os.Symlink("../mods-available/info.load", filepath.Join(root, "mods-enabled", "info.load")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sites-available", "owner.conf"), []byte("<VirtualHost *:80>\n</VirtualHost>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../sites-available/owner.conf", filepath.Join(root, "sites-enabled", "owner.conf")); err != nil {
		t.Fatal(err)
	}
	prepared := false
	setup.env.prepare = func() error { prepared = true; return nil }
	before := setup.state(t)
	sitesBefore, _ := os.ReadDir(setup.env.sitesRoot)
	_, err := setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyNotTakenOver+": ") {
		t.Fatalf("want %s, got %v", transport.ApacheReadyNotTakenOver, err)
	}
	for _, part := range []string{"CelikPanel has no record that it installed this Apache", "was on the server before", "is not taken over",
		"nothing was changed", "Who acts: the server's administrator", "Next: ", "keep this Apache as your own: CelikPanel then serves no websites on this server",
		"Nginx cannot be installed while an Apache is installed",
		"remove this Apache yourself (`apt-get purge apache2`), then install Apache or Nginx from Components"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, err)
		}
	}
	sitesAfter, _ := os.ReadDir(setup.env.sitesRoot)
	if len(setup.runner.calls) != 0 || setup.proof.calls != 0 || prepared || !reflect.DeepEqual(setup.state(t), before) ||
		len(sitesAfter) != len(sitesBefore) {
		t.Fatalf("something ran or changed: calls %v proofs %d prepared %v", setup.runner.calls, setup.proof.calls, prepared)
	}
	// The same with a CelikPanel configuration the owner changed.
	if err := os.WriteFile(filepath.Join(root, "conf-available", apacheReadyConfName), []byte("ServerTokens Full\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.ensure(); err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyOwnFileChanged+": ") ||
		!strings.Contains(err.Error(), "not CelikPanel's text") || !strings.Contains(err.Error(), "delete the files named here") ||
		!strings.Contains(err.Error(), "if this Apache is yours, keep this Apache as your own: CelikPanel then serves no websites on this server") {
		t.Fatalf("a changed CelikPanel file without an install record: %v", err)
	}
}

// Review 1, M1: this job installed the package, but what is there is not the
// package's own (an earlier Apache removed without purging left its
// entries; an owner enabled a module): refused, every entry named, none of
// it turned off.
func TestApacheReadinessNamesLeftoversOfAnEarlierApache(t *testing.T) {
	setup := newApacheTestSetup(t)
	root := setup.env.root
	if err := os.Symlink("../mods-available/info.load", filepath.Join(root, "mods-enabled", "info.load")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sites-available", "old-shop.conf"), []byte("<VirtualHost *:80>\n</VirtualHost>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../sites-available/old-shop.conf", filepath.Join(root, "sites-enabled", "old-shop.conf")); err != nil {
		t.Fatal(err)
	}
	// A conffile changed since dpkg installed it.
	if err := os.WriteFile(filepath.Join(root, "apache2.conf"), []byte("IncludeOptional /srv/*.conf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := setup.state(t)
	_, err := setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyNotThePackagesState+": ") {
		t.Fatalf("want %s, got %v", transport.ApacheReadyNotThePackagesState, err)
	}
	for _, named := range []string{
		filepath.Join(root, "mods-enabled", "info.load") + " (enabled, not by the package)",
		filepath.Join(root, "sites-enabled", "old-shop.conf") + " (enabled, not by the package)",
		filepath.Join(root, "apache2.conf") + " (changed from the package's file)",
		"none of it was turned off", "nothing was changed", "Who acts: the server's administrator", "Next: ",
	} {
		if !strings.Contains(err.Error(), named) {
			t.Fatalf("the refusal lacks %q: %v", named, err)
		}
	}
	if len(setup.runner.mutations()) != 0 || setup.proof.calls != 0 || !reflect.DeepEqual(setup.state(t), before) {
		t.Fatalf("something changed: %v", setup.runner.calls)
	}
}

// Review 2, M2 (the opposite of review 1's test): a repair on CelikPanel's
// Apache where the owner turned on a module of the off list, a global
// php-fpm configuration and a site of his own: nothing is turned off,
// unlinked or restarted; what a repair would turn off is named with its
// command, and the isolation breakers as such. The owner's own site is never
// something readiness turns off, so it is not named and stays. After the
// owner turned the two off, the repair succeeds in one step, his site on.
func TestApacheRepairNeverTurnsOffWhatTheOwnerTurnedOn(t *testing.T) {
	setup := newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	setup.proof.calls = 0
	root := setup.env.root
	links := []string{"mods-enabled/info.load", "mods-enabled/info.conf", "conf-enabled/php8.4-fpm.conf", "sites-enabled/owner.conf"}
	if err := os.WriteFile(filepath.Join(root, "sites-available", "owner.conf"), []byte("<VirtualHost *:80>\n</VirtualHost>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range links {
		dir := strings.TrimSuffix(filepath.Dir(path), "-enabled") + "-available"
		if err := os.Symlink("../"+dir+"/"+filepath.Base(path), filepath.Join(root, path)); err != nil {
			t.Fatal(err)
		}
	}
	prepared := false
	setup.env.prepare = func() error { prepared = true; return nil }
	before := setup.state(t)
	_, err := setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyRepairWouldTurnOff+": ") {
		t.Fatalf("want %s, got %v", transport.ApacheReadyRepairWouldTurnOff, err)
	}
	for _, part := range []string{"module info (`a2dismod info`)", "configuration php8.4-fpm (`a2disconf php8.4-fpm`)",
		"turns nothing off", "Of them, module info, configuration php8.4-fpm break the isolation between customers",
		"while one of them is on, CelikPanel's sites on Apache are not kept apart", "nothing was changed",
		"Who acts: the server's administrator", "Next: turn them off yourself",
		"its .php files sent as text (their source, passwords included); give such a site its own PHP handler first"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, err)
		}
	}
	if strings.Count(err.Error(), "module info (") != 1 {
		t.Fatalf("info's .load and .conf are one entry: %v", err)
	}
	if strings.Contains(err.Error(), "owner") {
		t.Fatalf("the owner's own site is not readiness's to turn off: %v", err)
	}
	if len(setup.runner.mutations()) != 0 || setup.proof.calls != 0 || prepared || !reflect.DeepEqual(setup.state(t), before) {
		t.Fatalf("something ran or changed: calls %v proofs %d prepared %v", setup.runner.calls, setup.proof.calls, prepared)
	}
	// The owner turns the two off; the next repair succeeds in one step.
	for _, path := range links[:3] {
		if err := os.Remove(filepath.Join(root, path)); err != nil {
			t.Fatal(err)
		}
	}
	if changes, err := setup.ensure(); err != nil || len(changes) != 0 {
		t.Fatalf("after the owner's own change: changes %v err %v", changes, err)
	}
	if target, err := os.Readlink(filepath.Join(root, "sites-enabled", "owner.conf")); err != nil || target != "../sites-available/owner.conf" {
		t.Fatalf("the owner's site must stay on: %q %v", target, err)
	}
}

// Review 1, S5: fs.protected_hardlinks is read, never set; anything but 1
// is a coded refusal before any change.
func TestApacheReadinessRefusesUnprotectedHardlinks(t *testing.T) {
	for _, value := range []string{"0", ""} {
		setup := newApacheTestSetup(t)
		setup.hardlinks = value
		before := setup.state(t)
		_, err := setup.ensure()
		if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyHardlinksUnprotected+": ") ||
			!strings.Contains(err.Error(), "nothing was changed") || !strings.Contains(err.Error(), "Who acts: ") {
			t.Fatalf("%q: %v", value, err)
		}
		if len(setup.runner.mutations()) != 0 || !reflect.DeepEqual(setup.state(t), before) {
			t.Fatalf("%q: something changed", value)
		}
	}
}

// Review 2, M1: dpkg's three words of apache2 at the install step, one case
// per state. Absent: the record is begun with the job, nothing else. There:
// no record, and the package is not missing for this job. Anything else: a
// coded refusal before apt, no record.
func TestApacheInstallStepReadsEveryDpkgState(t *testing.T) {
	cases := []struct {
		answer string // "" is dpkg's "no packages found" (exit 1)
		fail   bool   // dpkg failed otherwise
		want   string // "absent", "installed", or the refusal's code
	}{
		{answer: "", want: "absent"},
		{answer: "unknown ok not-installed", want: "absent"},
		{answer: "purge ok not-installed", want: "absent"},
		{answer: "deinstall ok config-files", want: "absent"},
		{answer: "install ok config-files", want: "absent"},
		{answer: "install ok installed", want: "installed"},
		{answer: "hold ok installed", want: "installed"},
		{answer: "deinstall ok installed", want: "installed"},
		{answer: "purge ok installed", want: "installed"},
		{answer: "install ok half-installed", want: transport.ApacheInstallPackageUnfinished},
		{answer: "install ok unpacked", want: transport.ApacheInstallPackageUnfinished},
		{answer: "install ok half-configured", want: transport.ApacheInstallPackageUnfinished},
		{answer: "install ok triggers-awaited", want: transport.ApacheInstallPackageUnfinished},
		{answer: "install ok triggers-pending", want: transport.ApacheInstallPackageUnfinished},
		{answer: "install reinstreq installed", want: transport.ApacheInstallPackageUnfinished},
		{answer: "hold reinstreq half-installed", want: transport.ApacheInstallPackageUnfinished},
		{answer: "install ok", want: transport.ApacheReadyReadFailed},
		{fail: true, want: transport.ApacheReadyReadFailed},
	}
	for _, tc := range cases {
		t.Run(tc.answer+map[bool]string{true: "dpkg fails"}[tc.fail], func(t *testing.T) {
			useApacheInstallRecordAt(t)
			runner := &fakeApacheRunner{status: tc.answer}
			if tc.fail {
				runner.fail = map[string]error{apacheStatusCall: errors.New("exit status 2")}
			}
			begun, installed, err := apacheInstallStepBegin(context.Background(), runner.run, "job-7")
			record, readErr := readApacheInstallRecord()
			if readErr != nil {
				t.Fatal(readErr)
			}
			switch tc.want {
			case "absent":
				if err != nil || !begun || installed || !record.present || record.job != "job-7" || record.identity != "" {
					t.Fatalf("begun %v installed %v err %v record %+v", begun, installed, err, record)
				}
			case "installed":
				if err != nil || begun || !installed || record.present {
					t.Fatalf("begun %v installed %v err %v record %+v", begun, installed, err, record)
				}
			default:
				if err == nil || !strings.HasPrefix(err.Error(), tc.want+": ") || begun || installed || record.present ||
					!strings.Contains(err.Error(), "Who acts: the server's administrator") || !strings.Contains(err.Error(), "Next: ") {
					t.Fatalf("want %s and no record, got begun %v installed %v err %v record %+v", tc.want, begun, installed, err, record)
				}
			}
			if !reflect.DeepEqual(runner.calls, []string{apacheStatusCall}) {
				t.Fatalf("the install step reads dpkg's words only: %v", runner.calls)
			}
		})
	}
}

// The record is root's only and one per server; a job without a name records
// nothing; only a begun record is completed; its removal leaves nothing.
func TestApacheInstallRecordIsOnePerServerAndRootsOnly(t *testing.T) {
	useApacheInstallRecordAt(t)
	if err := beginApacheInstallRecord(""); err == nil {
		t.Fatal("an install without a job records nothing")
	}
	if err := completeApacheInstallRecord("version=1"); err == nil {
		t.Fatal("only a begun record is completed")
	}
	if err := beginApacheInstallRecord("job-1"); err != nil {
		t.Fatal(err)
	}
	if err := beginApacheInstallRecord("job-2"); err != nil {
		t.Fatal(err)
	}
	runner := &fakeApacheRunner{version: "2.4.66-1\n"}
	if err := completeApacheInstallStep(context.Background(), runner.run); err != nil {
		t.Fatal(err)
	}
	record, err := readApacheInstallRecord()
	if err != nil || record.job != "job-2" || !strings.HasPrefix(record.identity, "version=2.4.66-1 list-inode=") {
		t.Fatalf("record %+v err %v", record, err)
	}
	dir, err := os.Stat(apacheInstallRecordDir)
	if err != nil || dir.Mode().Perm() != 0o700 {
		t.Fatalf("folder %v %v", dir, err)
	}
	file, err := os.Stat(apacheInstallRecordPath())
	if err != nil || file.Mode().Perm() != 0o600 {
		t.Fatalf("file %v %v", file, err)
	}
	// The identity follows dpkg's list: written again, it differs.
	before := record.identity
	reinstallPackage(t)
	if now, err := apacheInstalledIdentity(context.Background(), runner.run); err != nil || now == before {
		t.Fatalf("a new installation must have a new identity: %q %q %v", before, now, err)
	}
	runner.fail = map[string]error{apacheVersionCall: errors.New("exit status 1")}
	if _, err := apacheInstalledIdentity(context.Background(), runner.run); err == nil {
		t.Fatal("no version, no identity")
	}
	if err := forgetApacheInstallRecord(); err != nil || !apacheInstallRecordGone(t) {
		t.Fatalf("nothing is left behind: %v", err)
	}
}

// Review 2, M1: a record begun and never completed (the job was interrupted,
// or apt failed) is its own refusal. It stays through any number of later
// install jobs (the package is there, so none begins a new one) until the
// Agent's removal of Apache removed the package; then an install succeeds in
// one step.
func TestApacheReadinessRefusesAnInterruptedInstallUntilRemoved(t *testing.T) {
	setup := newApacheTestSetup(t)
	if err := beginApacheInstallRecord("job-1"); err != nil {
		t.Fatal(err)
	}
	before := setup.state(t)
	for job := 2; job <= 3; job++ {
		begun, installed, err := apacheInstallStepBegin(context.Background(), setup.runner.run, "job-x")
		if err != nil || begun || !installed {
			t.Fatalf("a later install job finds the package there: %v %v %v", begun, installed, err)
		}
		_, err = setup.ensure()
		if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyInstallInterrupted+": ") ||
			!strings.Contains(err.Error(), "whether CelikPanel installed this Apache is not known") ||
			!strings.Contains(err.Error(), "Next: remove Apache in Components") || !strings.Contains(err.Error(), "nothing was changed") {
			t.Fatalf("job %d: %v", job, err)
		}
		if len(setup.runner.mutations()) != 0 || !reflect.DeepEqual(setup.state(t), before) {
			t.Fatalf("job %d changed something: %v", job, setup.runner.calls)
		}
		if record, _ := readApacheInstallRecord(); !record.present || record.job != "job-1" {
			t.Fatalf("job %d: the record must stay: %+v", job, record)
		}
	}
	// The removal while the package is still there keeps the record.
	if note := apacheAfterRemoval(context.Background(), setup.runner.run); note != "" || apacheInstallRecordGone(t) {
		t.Fatalf("the package is there: the record stays (%q)", note)
	}
	// The Agent's removal purged the package: the record goes.
	setup.runner.status = "purge ok not-installed\n"
	if note := apacheAfterRemoval(context.Background(), setup.runner.run); note != "" || !apacheInstallRecordGone(t) {
		t.Fatalf("after the removal the record must be gone (%q)", note)
	}
	// Installed again by CelikPanel: one step.
	begun, _, err := apacheInstallStepBegin(context.Background(), setup.runner.run, "job-4")
	if err != nil || !begun {
		t.Fatalf("%v %v", begun, err)
	}
	setup.runner.status = "install ok installed\n"
	reinstallPackage(t)
	setup.installedByJob(t, "job-4")
	if _, err := setup.ensure(); err != nil || !apacheInstallRecordGone(t) {
		t.Fatalf("the install after the removal succeeds and its record goes: %v", err)
	}
}

// Review 2, M1: the package was installed again (or upgraded) after
// CelikPanel recorded its installation: refused as such, nothing changed,
// the record kept; an unreadable identity is a read failure.
func TestApacheReadinessRefusesAnApacheInstalledAgain(t *testing.T) {
	setup := newApacheTestSetup(t)
	before := setup.state(t)
	reinstallPackage(t)
	_, err := setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyInstalledAgain+": ") ||
		!strings.Contains(err.Error(), "was installed again or upgraded") || !strings.Contains(err.Error(), "Next: remove Apache in Components") {
		t.Fatalf("want %s, got %v", transport.ApacheReadyInstalledAgain, err)
	}
	if len(setup.runner.mutations()) != 0 || !reflect.DeepEqual(setup.state(t), before) || apacheInstallRecordGone(t) {
		t.Fatalf("something changed: %v", setup.runner.calls)
	}
	setup.runner.version = "2.4.67-1\n"
	if _, err := setup.ensure(); err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyInstalledAgain+": ") {
		t.Fatalf("another version: %v", err)
	}
	if err := os.Remove(filepath.Join(apacheDpkgInfoDir, "apache2.list")); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.ensure(); err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyReadFailed+": ") {
		t.Fatalf("no list: %v", err)
	}
	if !reflect.DeepEqual(setup.state(t), before) {
		t.Fatal("something changed")
	}
}

// Review 2, M1: after every refusal before a change, the record stays, and
// the next install job (which finds the package there and writes no record)
// succeeds in one step once the cause is gone; then the record goes.
func TestApacheReadinessRetryAfterEachRefusalSucceedsInOneStep(t *testing.T) {
	cases := map[string]struct {
		cause, fix func(s *apacheTestSetup)
		code       string
	}{
		"hard links unprotected": {
			cause: func(s *apacheTestSetup) { s.hardlinks = "0" },
			fix:   func(s *apacheTestSetup) { s.hardlinks = "1" },
			code:  transport.ApacheReadyHardlinksUnprotected},
		"a mount under the sites' folder": {
			cause: func(s *apacheTestSetup) {
				_ = os.WriteFile(s.env.hostMountInfo, []byte("22 1 8:1 / / rw - ext4 /dev/sda1 rw\n40 22 0:40 / "+s.env.sitesRoot+"/a/b rw - nfs4 f:/a rw\n"), 0o644)
			},
			fix: func(s *apacheTestSetup) {
				_ = os.WriteFile(s.env.hostMountInfo, []byte("22 1 8:1 / / rw - ext4 /dev/sda1 rw\n"), 0o644)
			},
			code: transport.ApacheReadySitesRootHasMount},
		"a unit of another form": {
			cause: func(s *apacheTestSetup) {
				_ = os.WriteFile(s.unit, []byte(strings.Replace(apacheStockUnit, "Type=forking", "Type=simple", 1)), 0o644)
			},
			fix:  func(s *apacheTestSetup) { _ = os.WriteFile(s.unit, []byte(apacheStockUnit), 0o644) },
			code: transport.ApacheReadyUnitNotMeasured},
		"an owner's file where CelikPanel's configuration goes": {
			cause: func(s *apacheTestSetup) {
				_ = os.WriteFile(filepath.Join(s.env.root, "conf-available", apacheReadyConfName), []byte("# mine\n"), 0o644)
			},
			fix: func(s *apacheTestSetup) {
				_ = os.Remove(filepath.Join(s.env.root, "conf-available", apacheReadyConfName))
			},
			code: transport.ApacheReadyOwnFileChanged},
		"the hosting folder cannot be prepared": {
			cause: func(s *apacheTestSetup) {
				s.env.prepare = func() error { return errors.New("the hosting folder is refused") }
			},
			fix: func(s *apacheTestSetup) { s.env.prepare = nil },
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			setup := newApacheTestSetup(t)
			tc.cause(setup)
			before := setup.state(t)
			_, err := setup.ensure()
			if err == nil || tc.code != "" && !strings.HasPrefix(err.Error(), tc.code+": ") {
				t.Fatalf("want %s, got %v", tc.code, err)
			}
			if len(setup.runner.mutations()) != 0 || !reflect.DeepEqual(setup.state(t), before) {
				t.Fatalf("the refusal changed something: %v", setup.runner.calls)
			}
			if record, _ := readApacheInstallRecord(); record.job != "job-1" || record.identity == "" {
				t.Fatalf("the record must stay complete: %+v", record)
			}
			tc.fix(setup)
			if begun, installed, err := apacheInstallStepBegin(context.Background(), setup.runner.run, "job-2"); err != nil || begun || !installed {
				t.Fatalf("the next install job: %v %v %v", begun, installed, err)
			}
			setup.runner.calls = nil
			changes, err := setup.ensure()
			if err != nil || len(changes) == 0 || !contains(changes, "Apache restarted, and shown running in its protected view") {
				t.Fatalf("the retry must succeed in one step: %v %v", changes, err)
			}
			if !apacheInstallRecordGone(t) {
				t.Fatal("the record goes on success")
			}
		})
	}
}

// Review 2, M1: after a failure that put everything back (apache2ctl -t, the
// restart or the proof), the record stays and the next install job succeeds
// in one step.
func TestApacheReadinessRetryAfterAPutBackSucceedsInOneStep(t *testing.T) {
	for _, fail := range []string{"apache2ctl -t", "systemctl restart apache2", "proof"} {
		t.Run(fail, func(t *testing.T) {
			setup := newApacheTestSetup(t)
			before := setup.state(t)
			if fail == "proof" {
				setup.proof.results = []error{errors.New("Apache's worker 9 is outside the protected view"), nil}
			} else {
				setup.runner.fail = map[string]error{fail: errors.New("exit status 1")}
			}
			if _, err := setup.ensure(); err == nil || !strings.Contains(err.Error(), "put back") {
				t.Fatalf("want a put-back failure, got %v", err)
			}
			if !reflect.DeepEqual(setup.state(t), before) || apacheInstallRecordGone(t) {
				t.Fatal("put back exactly, the record kept")
			}
			setup.runner.fail = nil
			if _, err := setup.ensure(); err != nil || !apacheInstallRecordGone(t) {
				t.Fatalf("the retry: %v", err)
			}
		})
	}
}

// Two install jobs: the first is refused, the second finds the package there
// (no new record), uses the first job's record and succeeds; a third finds
// CelikPanel's readiness and changes nothing.
func TestApacheReadinessTwoInstallJobsShareTheRecord(t *testing.T) {
	setup := newApacheTestSetup(t)
	setup.hardlinks = "2"
	if _, err := setup.ensure(); err == nil {
		t.Fatal("job-1's readiness must be refused")
	}
	setup.hardlinks = "1"
	if _, _, err := apacheInstallStepBegin(context.Background(), setup.runner.run, "job-2"); err != nil {
		t.Fatal(err)
	}
	if record, _ := readApacheInstallRecord(); record.job != "job-1" {
		t.Fatalf("job-2 must not replace the record: %+v", record)
	}
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	if changes, err := setup.ensure(); err != nil || len(changes) != 0 || len(setup.runner.mutations()) != 0 || !apacheInstallRecordGone(t) {
		t.Fatalf("job-3: %v %v %v", changes, err, setup.runner.calls)
	}
}

// Review 1, R2 (A1b's to turn): today's answer to a name no site has on port
// 443. CelikPanel's configuration has a default virtual host on port 80
// only; on 443 the first HTTPS site in Apache's order answers such a name.
// A1b adds the default HTTPS server and turns this test.
func TestTodayAnUnknownNameOn443HasNoCelikPanelDefault_A1bTurnsThis(t *testing.T) {
	if !strings.Contains(apacheReadyConf, "<VirtualHost *:80>") || strings.Contains(apacheReadyConf, ":443") {
		t.Fatalf("today's configuration has its default host on port 80 only:\n%s", apacheReadyConf)
	}
}

// Review 2, S5: the texts CelikPanel writes for Apache, pinned. Readiness,
// the guard and the removal recognise CelikPanel's Apache by these exact
// texts. From the release that opens Apache's row, changing one of these
// texts means adding the old one to a list of published texts that
// readiness, the guard and removal recognise; that list must exist before
// the row opens.
func TestApacheCelikPanelTextsArePinned(t *testing.T) {
	sum := func(text string) string {
		digest := sha256.Sum256([]byte(text))
		return hex.EncodeToString(digest[:])
	}
	sites := hostingpath.SitesRoot()
	dropIn, err := apacheLinkViewDropIn(sites)
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{
		"apacheReadyConf":    sum(apacheReadyConf),
		"apacheLinkViewConf": sum(apacheLinkViewConf(sites)),
		"the drop-in":        sum(dropIn),
	} {
		want := map[string]string{
			"apacheReadyConf":    "0e2a9fd75fd5d279fcd8cbb72920a92dfe7f75600f8deb751c28d31a0ec2e460",
			"apacheLinkViewConf": "ee07dfdd004794c02875533697f815e94808b5cfc5a2efc1d87e3d5e5c620b37",
			"the drop-in":        "f2aa2c36d6c4c31fb1419b1bf3e7300320fd68cb599e8982f45e9d87bc9382d2",
		}[name]
		if got != want {
			t.Fatalf("%s's SHA-256 is %s, pinned %s: see this test's comment before changing it", name, got, want)
		}
	}
}

// Review 2, S8: readiness keeps no journal. An Agent stopped in the middle
// of its changes (here: the first half of the plan made, nothing put back)
// leaves that partial change, and the install record; the next install job
// of Apache finishes it in one step, and a run after that changes nothing.
func TestApacheReadinessFinishesAPartialChangeOnTheNextInstallJob(t *testing.T) {
	setup := newApacheTestSetup(t)
	ops, _, err := planApacheReady(setup.env.root)
	if err != nil || len(ops) < 4 {
		t.Fatalf("plan %d ops %v", len(ops), err)
	}
	if _, err := applyApacheReadyOps(ops[:len(ops)/2]); err != nil {
		t.Fatal(err)
	}
	if record, _ := readApacheInstallRecord(); record.identity == "" {
		t.Fatal("the record stays through the stop")
	}
	if begun, installed, err := apacheInstallStepBegin(context.Background(), setup.runner.run, "job-2"); err != nil || begun || !installed {
		t.Fatalf("the next install job: %v %v %v", begun, installed, err)
	}
	changes, err := setup.ensure()
	if err != nil || !contains(changes, "Apache restarted, and shown running in its protected view") || !apacheInstallRecordGone(t) {
		t.Fatalf("the next install job must finish it: %v %v", changes, err)
	}
	want := []string{"access_compat", "alias", "auth_basic", "authn_core", "authn_file", "authz_core", "authz_host",
		"authz_user", "deflate", "dir", "env", "filter", "headers", "http2", "mime", "mpm_event", "proxy", "proxy_fcgi",
		"reqtimeout", "rewrite", "setenvif", "socache_shmcb", "ssl"}
	if got := enabledModules(t, setup.env.root); !reflect.DeepEqual(got, want) {
		t.Fatalf("modules %v", got)
	}
	setup.runner.calls = nil
	if again, err := setup.ensure(); err != nil || len(again) != 0 || len(setup.runner.mutations()) != 0 {
		t.Fatalf("after finishing: %v %v %v", again, err, setup.runner.calls)
	}
}
