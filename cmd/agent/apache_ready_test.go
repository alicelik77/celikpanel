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
}

func (f *fakeApacheRunner) run(_ context.Context, name string, args ...string) ([]byte, error) {
	call := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, call)
	if err := f.fail[call]; err != nil {
		return []byte("AH00526: Syntax error on line 1\n"), err
	}
	return []byte("Syntax OK\n"), nil
}

func TestApacheReadinessMakesTheStockInstallReadyAndIsIdempotent(t *testing.T) {
	root := writeApacheStockTree(t)
	runner := &fakeApacheRunner{}
	changes, err := ensureApacheReadyAt(context.Background(), root, runner.run)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) == 0 {
		t.Fatal("the first run must change the stock install")
	}
	if want := []string{"apache2ctl -t", "systemctl reload-or-restart apache2"}; !reflect.DeepEqual(runner.calls, want) {
		t.Fatalf("commands %v, want %v", runner.calls, want)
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

	// The second run changes nothing and runs no command.
	runner.calls = nil
	again, err := ensureApacheReadyAt(context.Background(), root, runner.run)
	if err != nil || len(again) != 0 || len(runner.calls) != 0 {
		t.Fatalf("second run: changes %v err %v commands %v", again, err, runner.calls)
	}
	if !reflect.DeepEqual(apacheTreeState(t, root), state) {
		t.Fatal("the second run changed the tree")
	}
}

func TestApacheReadinessRestartsWhenTheMPMChanges(t *testing.T) {
	root := writeApacheStockTree(t)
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
	runner := &fakeApacheRunner{}
	if _, err := ensureApacheReadyAt(context.Background(), root, runner.run); err != nil {
		t.Fatal(err)
	}
	if want := []string{"apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(runner.calls, want) {
		t.Fatalf("commands %v, want %v", runner.calls, want)
	}
	modules := enabledModules(t, root)
	if !contains(modules, "mpm_event") || contains(modules, "mpm_prefork") {
		t.Fatalf("modules %v", modules)
	}
}

func TestApacheReadinessPutsEverythingBackWhenRefused(t *testing.T) {
	for _, failing := range []string{"apache2ctl -t", "systemctl reload-or-restart apache2"} {
		t.Run(failing, func(t *testing.T) {
			root := writeApacheStockTree(t)
			before := apacheTreeState(t, root)
			runner := &fakeApacheRunner{fail: map[string]error{failing: errors.New("exit status 1")}}
			changes, err := ensureApacheReadyAt(context.Background(), root, runner.run)
			if err == nil || changes != nil {
				t.Fatalf("want a refusal, got %v %v", changes, err)
			}
			if !strings.Contains(err.Error(), "put back") || !strings.Contains(err.Error(), "AH00526") {
				t.Fatalf("the refusal must say what failed and that everything was put back: %v", err)
			}
			if after := apacheTreeState(t, root); !reflect.DeepEqual(after, before) {
				t.Fatalf("not put back exactly:\nbefore %v\nafter  %v", before, after)
			}
			if failing == "apache2ctl -t" && len(runner.calls) != 1 {
				t.Fatalf("nothing is reloaded after a refused validation: %v", runner.calls)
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
			root := writeApacheStockTree(t)
			change(root)
			before := apacheTreeState(t, root)
			runner := &fakeApacheRunner{}
			if _, err := ensureApacheReadyAt(context.Background(), root, runner.run); err == nil ||
				!strings.Contains(err.Error(), "nothing was changed") {
				t.Fatalf("want a refusal that changed nothing, got %v", err)
			}
			if len(runner.calls) != 0 || !reflect.DeepEqual(apacheTreeState(t, root), before) {
				t.Fatalf("something changed: %v", runner.calls)
			}
		})
	}
}
