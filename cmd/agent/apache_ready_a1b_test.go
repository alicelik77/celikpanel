package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice A1b: items 12, 19 and 22 of PR #502's list and RB3 for readiness.

// readyInView is a setup whose Apache ran in its protected view before the
// step, with a reload proof that answers from results (the last repeats).
func readyInView(t *testing.T, setup *apacheTestSetup, results ...error) *int {
	t.Helper()
	calls := 0
	setup.env.inView = func() bool { return true }
	setup.env.reloadProof = func() func() error {
		return func() error {
			calls++
			if len(results) == 0 {
				return nil
			}
			i := calls - 1
			if i >= len(results) {
				i = len(results) - 1
			}
			return results[i]
		}
	}
	return &calls
}

// Fix round 1 (review A M1 = B M3): only the Apache CelikPanel installed and
// readied is "the installed web server"; an owner's own Apache, apache2-bin
// left after `apt remove apache2`, and a CelikPanel install whose readiness
// has not finished are not.
func TestOnlyCelikPanelsOwnApacheIsTheInstalledWebServer(t *testing.T) {
	setup := newApacheTestSetup(t)
	if celikPanelApacheAt(setup.env, setup.runner.run) {
		t.Fatal("installed by CelikPanel's job, readiness not finished: not yet CelikPanel's Apache")
	}
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	if !celikPanelApacheAt(setup.env, setup.runner.run) {
		t.Fatal("CelikPanel's own Apache after readiness")
	}
	// The administrator turned one of CelikPanel's configurations off: still
	// CelikPanel's (a repair puts it back), as readiness's authority reads.
	if err := os.Remove(filepath.Join(setup.env.root, "conf-enabled", apacheLinkViewConfName)); err != nil {
		t.Fatal(err)
	}
	if !celikPanelApacheAt(setup.env, setup.runner.run) {
		t.Fatal("CelikPanel's Apache with one link turned off")
	}
	// `apt remove apache2`: the conffiles and apache2-bin's program stay.
	for _, status := range []string{"deinstall ok config-files\n", "purge ok not-installed\n", "install ok half-configured\n"} {
		setup.runner.status = status
		if celikPanelApacheAt(setup.env, setup.runner.run) {
			t.Fatalf("dpkg says %q: not CelikPanel's Apache", status)
		}
	}
	setup.runner.status = "hold ok installed\n"
	if !celikPanelApacheAt(setup.env, setup.runner.run) {
		t.Fatal("a held package is installed (dpkgStatusInstalled)")
	}
	// An owner's own Apache: the package's tree, no record, no readiness.
	owner := setup.env
	owner.root = writeApacheStockTree(t)
	owner.dropInDir = t.TempDir()
	if celikPanelApacheAt(owner, setup.runner.run) {
		t.Fatal("an owner's own Apache")
	}
	// CelikPanel's names with another text are the owner's.
	conf := filepath.Join(owner.root, "conf-available", apacheReadyConfName)
	if err := os.WriteFile(conf, []byte(apacheReadyConf+"# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../conf-available/"+apacheReadyConfName, filepath.Join(owner.root, "conf-enabled", apacheReadyConfName)); err != nil {
		t.Fatal(err)
	}
	if celikPanelApacheAt(owner, setup.runner.run) {
		t.Fatal("CelikPanel's name with the owner's text")
	}
	// A begun install record (an install in progress or interrupted).
	if err := beginApacheInstallRecord("job-2"); err != nil {
		t.Fatal(err)
	}
	if celikPanelApacheAt(setup.env, setup.runner.run) {
		t.Fatal("an install record only begun")
	}
}

// Item 22: a repair that only turns enabling links on is loaded by a reload,
// proved by the reload's new generation; Apache is not restarted.
func TestApacheRepairOfLinksOnlyReloadsInsteadOfRestarting(t *testing.T) {
	setup := newApacheTestSetup(t)
	root := setup.env.root
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	proofs := readyInView(t, setup)
	setup.runner.calls = nil
	setup.proof.calls = 0
	if err := os.Remove(filepath.Join(root, "mods-enabled/headers.load")); err != nil {
		t.Fatal(err)
	}
	changes, err := setup.ensure()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"apache2ctl -t", "systemctl reload apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("commands %v, want %v", setup.runner.calls, want)
	}
	if *proofs != 1 || setup.proof.calls != 0 {
		t.Fatalf("one proof of the reload's generation, no restart's proof: %d %d", *proofs, setup.proof.calls)
	}
	if !contains(changes, "module headers on") ||
		!contains(changes, "Apache reloaded (only enabled links changed), and shown running its new configuration in its protected view") {
		t.Fatalf("changes %v", changes)
	}
	// A written file (the view's configuration removed) restarts.
	if err := os.Remove(filepath.Join(root, "conf-available", apacheLinkViewConfName)); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("a written file: commands %v, want %v", setup.runner.calls, want)
	}
	// Apache not in its view before: a links-only repair restarts it (a
	// reload keeps the view it runs in).
	setup.env.inView = func() bool { return false }
	if err := os.Remove(filepath.Join(root, "mods-enabled/headers.load")); err != nil {
		t.Fatal(err)
	}
	setup.runner.calls = nil
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"apache2ctl -t", "systemctl restart apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("outside the view: commands %v, want %v", setup.runner.calls, want)
	}
}

// Item 19: a failed repair of an Apache that ran in its view ends with
// Apache running in the state put back, shown in its view; a reload that was
// not taken puts the links back and runs nothing more.
func TestApacheFailedRepairEndsRunningInThePutBackState(t *testing.T) {
	cases := []struct {
		name     string
		remove   string // what the owner removed before the repair
		proof    []error
		reload   []error
		want     []string
		words    []string
		viewRuns bool
	}{
		{name: "a restart's proof fails", remove: "conf-available/" + apacheLinkViewConfName,
			proof: []error{errors.New("Apache's worker 9 is outside the protected view"), nil},
			want:  []string{"apache2ctl -t", "systemctl restart apache2", "apache2ctl -t", "systemctl restart apache2"},
			words: []string{transport.ApacheReadyLinkViewNotProven + ": ", "Apache was started again in the state it was in before this step and is shown running in its protected view"}},
		{name: "a reload's generation is not shown", remove: "mods-enabled/headers.load",
			reload: []error{errors.New("no worker of the reload's generation was seen")},
			want:   []string{"apache2ctl -t", "systemctl reload apache2", "apache2ctl -t", "systemctl restart apache2"},
			words:  []string{"Apache was started again in the state it was in before this step"}},
		{name: "a reload not taken", remove: "mods-enabled/headers.load",
			reload: []error{&services.SiteFileReloadNotTakenError{Detail: "the pid file was not written again"}},
			want:   []string{"apache2ctl -t", "systemctl reload apache2"},
			words:  []string{"every link this step made was put back, and Apache keeps serving as before in its protected view"}},
		{name: "the start into the put-back state fails too", remove: "conf-available/" + apacheLinkViewConfName,
			proof: []error{errors.New("Apache's worker 9 is outside the protected view")},
			want:  []string{"apache2ctl -t", "systemctl restart apache2", "apache2ctl -t", "systemctl restart apache2", "systemctl stop apache2"},
			words: []string{"the start into the state put back did not hold", "is shown stopped, and stays stopped"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setup := newApacheTestSetup(t)
			if _, err := setup.ensure(); err != nil {
				t.Fatal(err)
			}
			readyInView(t, setup, tc.reload...)
			if err := os.Remove(filepath.Join(setup.env.root, tc.remove)); err != nil {
				t.Fatal(err)
			}
			before := setup.state(t)
			setup.runner.calls = nil
			setup.proof.calls = 0
			setup.proof.results = tc.proof
			_, err := setup.ensure()
			if err == nil {
				t.Fatal("want a failure")
			}
			for _, part := range tc.words {
				if !strings.Contains(err.Error(), part) {
					t.Fatalf("lacks %q: %v", part, err)
				}
			}
			if got := setup.runner.mutations(); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("commands %v, want %v", got, tc.want)
			}
			if after := setup.state(t); !reflect.DeepEqual(after, before) {
				t.Fatalf("not put back exactly:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
}

// RB3: a pair that does not load is refused after apache2ctl -t and before
// any restart or reload; everything is put back.
func TestApacheRepairRefusesAPairThatDoesNotLoadBeforeAnyRestart(t *testing.T) {
	setup := newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	readyInView(t, setup)
	setup.env.checkPairs = func() error {
		return errors.New(transport.SiteWebServerKeyPairRefused + ": the certificate /etc/ssl/a.crt and key /etc/ssl/a.key named by /etc/apache2/sites-enabled/a.conf do not load")
	}
	if err := os.Remove(filepath.Join(setup.env.root, "mods-enabled/headers.load")); err != nil {
		t.Fatal(err)
	}
	before := setup.state(t)
	setup.runner.calls = nil
	_, err := setup.ensure()
	if err == nil || !strings.Contains(err.Error(), "the readiness changes were put back and Apache was neither restarted nor reloaded, because "+transport.SiteWebServerKeyPairRefused) {
		t.Fatalf("%v", err)
	}
	if got := setup.runner.mutations(); !reflect.DeepEqual(got, []string{"apache2ctl -t"}) {
		t.Fatalf("commands %v", got)
	}
	if !reflect.DeepEqual(setup.state(t), before) {
		t.Fatal("put back exactly")
	}
}

// Item 12 (review 1, R2, turned by A1b): a name no site has on port 443 is
// answered by CelikPanel's default HTTPS host, with its placeholder
// certificate and a 403, never another site's certificate or content.
func TestAnUnknownNameOn443GetsCelikPanelsPlaceholderAndA403(t *testing.T) {
	for _, line := range []string{"<IfModule ssl_module>", "<VirtualHost *:443>", "ServerName celikpanel-default.invalid",
		"SSLEngine on", "SSLCertificateFile /etc/apache2/" + apacheDefaultHTTPSCertName,
		"SSLCertificateKeyFile /etc/apache2/" + apacheDefaultHTTPSKeyName, "Require all denied"} {
		if !strings.Contains(apacheReadyConf, line) {
			t.Fatalf("CelikPanel's configuration lacks %q:\n%s", line, apacheReadyConf)
		}
	}
	// CelikPanel's configuration is read before sites-enabled (conf-enabled
	// comes first in apache2.conf), so its hosts are the first, the default,
	// on each address.
	if strings.Index(apacheReadyConf, "<VirtualHost *:443>") < strings.Index(apacheReadyConf, "<VirtualHost *:80>") {
		t.Fatal("the port-80 default keeps its place")
	}

	setup := newApacheTestSetup(t)
	root := setup.env.root
	changes, err := setup.ensure()
	if err != nil {
		t.Fatal(err)
	}
	keyPath, certPath := filepath.Join(root, apacheDefaultHTTPSKeyName), filepath.Join(root, apacheDefaultHTTPSCertName)
	if !contains(changes, "the default HTTPS host's placeholder key "+keyPath+" made") ||
		!contains(changes, "the default HTTPS host's placeholder certificate "+certPath+" made") {
		t.Fatalf("changes %v", changes)
	}
	info, err := os.Stat(keyPath)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the key is root's only: %v %v", info, err)
	}
	certPEM, _ := os.ReadFile(certPath)
	keyPEM, _ := os.ReadFile(keyPath)
	if !apacheDefaultHTTPSPlaceholder(certPEM, keyPEM) {
		t.Fatal("the pair is CelikPanel's placeholder for the placeholder name only")
	}
	// Kept as it is on the next run; one file without the other is refused
	// before any change.
	setup.runner.calls = nil
	if again, err := setup.ensure(); err != nil || len(again) != 0 {
		t.Fatalf("second run: %v %v", again, err)
	}
	if err := os.Remove(keyPath); err != nil {
		t.Fatal(err)
	}
	before := setup.state(t)
	setup.runner.calls = nil
	_, err = setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyOwnerFileInPlace) ||
		!strings.Contains(err.Error(), certPath+" is there without "+keyPath) || len(setup.runner.mutations()) != 0 {
		t.Fatalf("%v %v", err, setup.runner.calls)
	}
	if !reflect.DeepEqual(setup.state(t), before) {
		t.Fatal("nothing changed")
	}
}
