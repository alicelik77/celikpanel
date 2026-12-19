package main

import (
	"context"
	"errors"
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

// apacheStockModules are the modules Debian 13's apache2 enables by itself,
// plus the ones a later package may turn on (php8.4, prefork).
var apacheStockModules = []string{
	"access_compat", "alias", "auth_basic", "authn_core", "authn_file", "authz_core", "authz_host", "authz_user",
	"autoindex", "deflate", "dir", "env", "filter", "mime", "mpm_event", "negotiation", "reqtimeout", "setenvif", "status",
}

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
	for _, module := range append(apacheStockModules, "php8.4") {
		link("../mods-available/"+module+".load", "mods-enabled/"+module+".load")
		if apacheModulesWithConf[module] {
			link("../mods-available/"+module+".conf", "mods-enabled/"+module+".conf")
		}
	}
	for _, conf := range []string{"charset", "localized-error-pages", "other-vhosts-access-log", "security", "serve-cgi-bin", "php8.4-fpm"} {
		write("conf-available/"+conf+".conf", "# "+conf+"\n")
		link("../conf-available/"+conf+".conf", "conf-enabled/"+conf+".conf")
	}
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
}

const apacheShowCall = "systemctl show apache2.service --property=LoadState --property=FragmentPath --property=DropInPaths"

func (f *fakeApacheRunner) run(_ context.Context, name string, args ...string) ([]byte, error) {
	call := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, call)
	if err := f.fail[call]; err != nil {
		return []byte("AH00526: Syntax error on line 1\n"), err
	}
	if call == apacheShowCall {
		return []byte(f.show), nil
	}
	return []byte("Syntax OK\n"), nil
}

// mutations are the calls that change something (systemctl show is a read).
func (f *fakeApacheRunner) mutations() []string {
	var out []string
	for _, call := range f.calls {
		if call != apacheShowCall {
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
	return &apacheTestSetup{
		env: apacheReadyEnv{
			root:          writeApacheStockTree(t),
			sitesRoot:     sites,
			dropInDir:     filepath.Join(base, "apache2.service.d"),
			hostMountInfo: mounts,
			proof:         proof.proof,
		},
		runner: &fakeApacheRunner{show: "LoadState=loaded\nFragmentPath=" + unit + "\nDropInPaths=\n"},
		proof:  proof,
		unit:   unit,
	}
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
	if want := []string{apacheShowCall, "systemctl daemon-reload", "apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(runner.calls, want) {
		t.Fatalf("commands %v, want %v", runner.calls, want)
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
	for _, gone := range []string{"conf-enabled/php8.4-fpm.conf", "conf-enabled/serve-cgi-bin.conf",
		"conf-enabled/other-vhosts-access-log.conf", "sites-enabled/000-default.conf", "mods-enabled/php8.4.conf"} {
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

	// The second run changes nothing and restarts nothing: it reads the
	// unit and proves the view, nothing more.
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

func TestApacheReadinessRestartsWhenTheMPMChanges(t *testing.T) {
	setup := newApacheTestSetup(t)
	root := setup.env.root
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
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"systemctl daemon-reload", "apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(runner.mutations(), want) {
		t.Fatalf("commands %v, want %v", runner.calls, want)
	}
	modules := enabledModules(t, root)
	if !contains(modules, "mpm_event") || contains(modules, "mpm_prefork") {
		t.Fatalf("modules %v", modules)
	}
}

func TestApacheReadinessPutsEverythingBackWhenRefused(t *testing.T) {
	cases := []struct {
		name    string
		fail    string
		proof   error
		want    []string
		stopped bool
	}{
		{name: "validation refused", fail: "apache2ctl -t",
			want: []string{"systemctl daemon-reload", "apache2ctl -t", "systemctl daemon-reload"}},
		{name: "restart failed", fail: "systemctl restart apache2", stopped: true,
			want: []string{"systemctl daemon-reload", "apache2ctl -t", "systemctl restart apache2", "systemctl daemon-reload", "systemctl stop apache2"}},
		{name: "unshare refused: no proof", proof: errors.New("Apache (process 812) was started outside its protected view"), stopped: true,
			want: []string{"systemctl daemon-reload", "apache2ctl -t", "systemctl restart apache2", "systemctl daemon-reload", "systemctl stop apache2"}},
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
			if tc.stopped != strings.Contains(err.Error(), transport.ApacheReadyLinkViewNotProven) ||
				tc.stopped != strings.Contains(err.Error(), "stays stopped") {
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
