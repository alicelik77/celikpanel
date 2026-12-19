package main

import (
	"context"
	"crypto/md5" // #nosec G501 -- dpkg's own record of conffiles
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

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
}

const (
	apacheShowCall      = "systemctl show apache2.service --property=LoadState --property=FragmentPath --property=DropInPaths"
	apacheConffilesCall = "dpkg-query -W -f=${Conffiles}\\n apache2"
	apacheIsActiveCall  = "systemctl is-active apache2"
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
	}
	return []byte("Syntax OK\n"), nil
}

// mutations are the calls that change something (systemctl show,
// dpkg-query and systemctl is-active are reads).
func (f *fakeApacheRunner) mutations() []string {
	var out []string
	for _, call := range f.calls {
		if call != apacheShowCall && call != apacheConffilesCall && call != apacheIsActiveCall {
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
	// fresh is the install step's evidence (this job installed Apache).
	fresh bool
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
			conffiles: apacheConffilesOf(t, root)},
		proof:     proof,
		unit:      unit,
		fresh:     true,
		hardlinks: "1",
	}
	setup.env.hardlinks = func() (string, error) { return setup.hardlinks, nil }
	setup.env.masterGone = func() bool { return !setup.masterAlive }
	return setup
}

func (s *apacheTestSetup) ensure() ([]string, error) {
	return ensureApacheReadyAt(context.Background(), s.env, s.runner.run, s.fresh)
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
	if want := []string{apacheConffilesCall, apacheShowCall, "systemctl daemon-reload", "apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(runner.calls, want) {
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
	// install evidence, CelikPanel's readiness there) changes nothing and
	// restarts nothing: it reads the unit and proves the view, nothing more.
	runner.calls = nil
	setup.fresh = false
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

func TestApacheReadinessRestartsWhenTheMPMChanges(t *testing.T) {
	// A repair: CelikPanel's readiness is there, then the MPM is changed
	// on the server; readiness puts its own state back and says so.
	setup := newApacheTestSetup(t)
	root := setup.env.root
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.fresh = false
	setup.runner.calls = nil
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
	runner := setup.runner
	changes, err := setup.ensure()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(runner.mutations(), want) {
		t.Fatalf("commands %v, want %v", runner.calls, want)
	}
	for _, want := range []string{"module mpm_event on", "module mpm_prefork off", "Apache restarted, and shown running in its protected view"} {
		if !contains(changes, want) {
			t.Fatalf("changes lack %q: %v", want, changes)
		}
	}
	modules := enabledModules(t, root)
	if !contains(modules, "mpm_event") || contains(modules, "mpm_prefork") {
		t.Fatalf("modules %v", modules)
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
		{name: "no proof, and the stop is not shown by systemd", proof: errors.New("Apache's worker 9 is outside the protected view"),
			active: "active", code: transport.ApacheReadyLinkViewUnknown, want: stopped},
		{name: "no proof, and the master is still there", proof: errors.New("Apache's worker 9 is outside the protected view"),
			masterAlive: true, code: transport.ApacheReadyLinkViewUnknown, want: stopped},
		{name: "no proof, and the stop failed", proof: errors.New("Apache's worker 9 is outside the protected view"),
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
	setup.fresh = false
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
	for _, part := range []string{"was on the server before", "is not taken over", "nothing was changed", "Who acts: the server's administrator",
		"Next: ", "install Apache again from Components"} {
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
	if _, err := setup.ensure(); err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyNotTakenOver+": ") ||
		!strings.Contains(err.Error(), "is not CelikPanel's text") {
		t.Fatalf("a changed CelikPanel file without the job's evidence: %v", err)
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

// Review 1, M1: a repair on CelikPanel's Apache where the owner enabled a
// module of the off list: it is turned off and named, and the restart is
// reported.
func TestApacheReadinessRepairTurnsOffAnOwnersOffListModuleAndNamesIt(t *testing.T) {
	setup := newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	setup.fresh = false
	setup.runner.calls = nil
	root := setup.env.root
	for _, name := range []string{"info.load", "info.conf"} {
		if err := os.Symlink("../mods-available/"+name, filepath.Join(root, "mods-enabled", name)); err != nil {
			t.Fatal(err)
		}
	}
	changes, err := setup.ensure()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(changes, []string{"module info off", "module info off", "Apache restarted, and shown running in its protected view"}) {
		t.Fatalf("changes %v", changes)
	}
	if contains(enabledModules(t, root), "info") {
		t.Fatal("info must be off")
	}
	if want := []string{"apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("commands %v", setup.runner.calls)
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

// The install step's evidence is per job: another job's, or none, is no
// evidence; it is used once.
func TestApacheFreshInstallEvidenceIsThisJobsOnly(t *testing.T) {
	old := apacheFreshInstallDir
	apacheFreshInstallDir = filepath.Join(t.TempDir(), "apache-fresh-install")
	t.Cleanup(func() { apacheFreshInstallDir = old })
	if apacheFreshInstallEvidence("job-1") {
		t.Fatal("no evidence before the install step")
	}
	if err := recordApacheFreshInstall("job-1"); err != nil {
		t.Fatal(err)
	}
	if !apacheFreshInstallEvidence("job-1") || apacheFreshInstallEvidence("job-2") || apacheFreshInstallEvidence("") {
		t.Fatal("evidence must be job-1's only")
	}
	if err := recordApacheFreshInstall("job-2"); err != nil {
		t.Fatal(err)
	}
	if apacheFreshInstallEvidence("job-1") || !apacheFreshInstallEvidence("job-2") {
		t.Fatal("a new install job replaces the earlier one's evidence")
	}
	if info, err := os.Stat(apacheFreshInstallDir); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("the evidence folder is root's only: %v %v", info, err)
	}
	forgetApacheFreshInstall("job-2")
	if apacheFreshInstallEvidence("job-2") {
		t.Fatal("used once")
	}
	if _, err := os.Stat(apacheFreshInstallDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("nothing is left behind: %v", err)
	}
	if err := recordApacheFreshInstall(""); err == nil {
		t.Fatal("an install without a job records nothing")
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
