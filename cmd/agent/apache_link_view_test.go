package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-055 A1a fix round 1: Apache's protected view (apache_link_view.go).

func TestApacheLinkViewDropInIsTheMeasuredText(t *testing.T) {
	root := hostingpath.SitesRoot()
	text, err := apacheLinkViewDropIn(root)
	if err != nil {
		t.Fatal(err)
	}
	want := "[Service]\n" +
		"RestrictNamespaces=\n" +
		"RestrictNamespaces=mnt\n" +
		"ExecStart=\n" +
		"ExecStart=/usr/bin/unshare --mount --propagation private /bin/sh -ec 'mount --bind " + root + " " + root +
		" && mount -o remount,bind,nosymfollow,nosuid,nodev " + root + " " + root + " && exec /usr/sbin/apachectl start'\n"
	if !strings.HasSuffix(text, want) {
		t.Fatalf("drop-in\n%s\nmust end with the measured lines\n%s", text, want)
	}
	if !strings.Contains(text, "\n# Stock start command replaced: /usr/sbin/apachectl start\n") {
		t.Fatalf("the drop-in must record the stock command it replaced:\n%s", text)
	}
	if root != "/var/www/celikpanel/sites" {
		t.Fatalf("the measured drop-in was for /var/www/celikpanel/sites, the sites' folder is %s", root)
	}
	for _, bad := range []string{"/var/www/it's", "/var/www/a b", "/var/www/%n", "relative", "/var/www/../etc"} {
		if _, err := apacheLinkViewDropIn(bad); err == nil {
			t.Fatalf("%q must not be written into the start line", bad)
		}
	}
	conf := apacheLinkViewConf(root)
	for _, line := range []string{"<IfFile " + root + "/" + apacheLinkViewProbeName + ">", `<Location "/">`, "Require all denied", "</IfFile>"} {
		if !strings.Contains(conf, line+"\n") {
			t.Fatalf("view configuration lacks %q:\n%s", line, conf)
		}
	}
}

func TestMountInfoReadsTheTopmostMountAndNamesMountsUnderTheFolder(t *testing.T) {
	const sites = "/var/www/celikpanel/sites"
	host := "22 1 8:1 / / rw,relatime shared:1 - ext4 /dev/sda1 rw\n" +
		"40 22 0:40 / /var/www/celikpanel/sites rw,relatime shared:20 - xfs /dev/sdb1 rw\n"
	if under := mountsUnder([]byte(host), sites); len(under) != 0 {
		t.Fatalf("a file system mounted at the sites' folder is fine: %v", under)
	}
	if viewInMountInfo([]byte(host), sites) {
		t.Fatal("the host's mount has no nosymfollow")
	}
	view := host + "60 40 0:40 / /var/www/celikpanel/sites rw,nosymfollow,relatime - xfs /dev/sdb1 rw\n"
	if !viewInMountInfo([]byte(view), sites) {
		t.Fatal("the bind on top carries nosymfollow")
	}
	// A later mount on top without the flag hides the view.
	hidden := view + "61 60 0:41 / /var/www/celikpanel/sites rw,relatime - tmpfs tmpfs rw\n"
	if viewInMountInfo([]byte(hidden), sites) {
		t.Fatal("the topmost mount decides")
	}
	under := host + "70 40 0:50 / /var/www/celikpanel/sites/a.example/public_html rw - tmpfs tmpfs rw\n" +
		`71 40 0:51 / /var/www/celikpanel/sites/b\040c rw - fuse.sshfs me@x:/ rw` + "\n" +
		"72 22 0:52 / /var/www/celikpanel/sites-other rw - tmpfs tmpfs rw\n"
	got := mountsUnder([]byte(under), sites)
	want := []string{"/var/www/celikpanel/sites/a.example/public_html (tmpfs from tmpfs)", "/var/www/celikpanel/sites/b c (fuse.sshfs from me@x:/)"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mounts under\n got %v\nwant %v", got, want)
	}
}

// fakeApacheProc is a /proc with a master, a worker and their mount tables.
func fakeApacheProc(t *testing.T, sites string, masterView, workerView bool) {
	t.Helper()
	proc := t.TempDir()
	run := t.TempDir()
	oldProc, oldPID := apacheProcRoot, apacheMasterPIDFile
	apacheProcRoot, apacheMasterPIDFile = proc, filepath.Join(run, "apache2.pid")
	t.Cleanup(func() { apacheProcRoot, apacheMasterPIDFile = oldProc, oldPID })
	table := func(view bool) string {
		flag := ""
		if view {
			flag = ",nosymfollow"
		}
		return "22 1 8:1 / / rw,relatime - ext4 /dev/sda1 rw\n61 22 8:1 /var/www/celikpanel/sites " + sites + " rw" + flag + ",relatime - ext4 /dev/sda1 rw\n"
	}
	process := func(pid, parent int, comm string, view bool) {
		dir := filepath.Join(proc, strconv.Itoa(pid))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		_ = os.WriteFile(filepath.Join(dir, "comm"), []byte(comm+"\n"), 0o644)
		_ = os.WriteFile(filepath.Join(dir, "stat"), []byte(strconv.Itoa(pid)+" ("+comm+") S "+strconv.Itoa(parent)+" 812 812 0 -1\n"), 0o644)
		_ = os.WriteFile(filepath.Join(dir, "mountinfo"), []byte(table(view)), 0o644)
	}
	process(812, 1, "apache2", masterView)
	process(900, 1, "sshd", false)
	process(913, 812, "apache2", workerView)
	if err := os.WriteFile(apacheMasterPIDFile, []byte("812\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheOneReadOnTheMasterAndAWorker(t *testing.T) {
	const sites = "/var/www/celikpanel/sites"
	oldWait := apacheLinkViewProofWait
	apacheLinkViewProofWait = 0
	t.Cleanup(func() { apacheLinkViewProofWait = oldWait })

	fakeApacheProc(t, sites, true, true)
	if err := apacheLinkViewInForce(sites); err != nil {
		t.Fatal(err)
	}
	if err := apacheLinkViewProof(t.Context(), sites); err != nil {
		t.Fatal(err)
	}

	fakeApacheProc(t, sites, false, false)
	if err := apacheLinkViewInForce(sites); err == nil || !strings.Contains(err.Error(), "outside its protected view") {
		t.Fatalf("an Apache started outside the view: %v", err)
	}

	fakeApacheProc(t, sites, true, false)
	if err := apacheLinkViewProof(t.Context(), sites); err == nil || !strings.Contains(err.Error(), "worker 913") {
		t.Fatalf("the proof reads a worker too: %v", err)
	}

	fakeApacheProc(t, sites, true, true)
	_ = os.Remove(apacheMasterPIDFile)
	if err := apacheLinkViewInForce(sites); err == nil || !strings.Contains(err.Error(), "not running") {
		t.Fatalf("a master that is not running is not in force: %v", err)
	}
	// A pid file left behind naming another program.
	_ = os.WriteFile(apacheMasterPIDFile, []byte("900\n"), 0o644)
	if err := apacheLinkViewInForce(sites); err == nil || !strings.Contains(err.Error(), "not Apache") {
		t.Fatalf("a stale pid file: %v", err)
	}
}

func TestApacheSiteFileWritesAreRefusedOutsideTheView(t *testing.T) {
	old := apacheLinkViewCheck
	t.Cleanup(func() { apacheLinkViewCheck = old })
	apacheLinkViewCheck = func() error {
		return errors.New("Apache (process 812) was started outside its protected view: links in /var/www/celikpanel/sites can be followed")
	}
	gen, err := services.NewApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	web := apacheWebServer{gen}
	results, err := web.ApplyManagedVhosts([]services.ManagedVhostItem{{}})
	if results != nil || err == nil {
		t.Fatalf("want a refusal before anything, got %v %v", results, err)
	}
	_, single := web.ApplyManagedVhost(services.ManagedVhostItem{})
	for _, err := range []error{err, single} {
		var refused *apacheLinkViewError
		if !errors.As(err, &refused) || !strings.HasPrefix(err.Error(), transport.SiteWebServerLinkViewNotInForce+": ") {
			t.Fatalf("want the coded refusal, got %v", err)
		}
		// D-024: the reason, who acts, the next action, how work resumes.
		for _, part := range []string{"started outside its protected view", "was not written", "Who acts: the server's administrator",
			"systemctl restart apache2", "repair Apache from Components", "save the same change again"} {
			if !strings.Contains(err.Error(), part) {
				t.Fatalf("the refusal lacks %q: %v", part, err)
			}
		}
	}
	// The adapter shadows exactly the two writes; removal is the generator's
	// own method and never asks the view.
	var adapter webServerAdapter = web
	if _, ok := adapter.(interface {
		RemoveSiteVhost(string) (string, error)
	}); !ok {
		t.Fatal("removal must stay on the adapter")
	}
}

func TestApacheReadinessRefusesAMountUnderTheSitesFolder(t *testing.T) {
	setup := newApacheTestSetup(t)
	before := setup.state(t)
	table := "22 1 8:1 / / rw,relatime - ext4 /dev/sda1 rw\n" +
		"40 22 0:40 / " + setup.env.sitesRoot + "/a.example/public_html rw - nfs4 files:/a rw\n"
	if err := os.WriteFile(setup.env.hostMountInfo, []byte(table), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := setup.ensure()
	if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadySitesRootHasMount+": ") ||
		!strings.Contains(err.Error(), setup.env.sitesRoot+"/a.example/public_html (nfs4 from files:/a)") ||
		!strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("want the coded refusal naming the mount, got %v", err)
	}
	if len(setup.runner.mutations()) != 0 || setup.proof.calls != 0 || !reflect.DeepEqual(setup.state(t), before) {
		t.Fatalf("something changed: %v", setup.runner.calls)
	}

	// A file system mounted at the sites' folder itself is fine.
	table = "22 1 8:1 / / rw,relatime - ext4 /dev/sda1 rw\n40 22 0:40 / " + setup.env.sitesRoot + " rw - xfs /dev/sdb1 rw\n"
	if err := os.WriteFile(setup.env.hostMountInfo, []byte(table), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
}

func TestApacheReadinessRefusesAUnitOfAnotherForm(t *testing.T) {
	cases := map[string]func(s *apacheTestSetup){
		"Type=simple": func(s *apacheTestSetup) {
			_ = os.WriteFile(s.unit, []byte(strings.Replace(apacheStockUnit, "Type=forking", "Type=simple", 1)), 0o644)
		},
		"another start command": func(s *apacheTestSetup) {
			_ = os.WriteFile(s.unit, []byte(strings.Replace(apacheStockUnit, "ExecStart=/usr/sbin/apachectl start", "ExecStart=/usr/sbin/apache2 -DFOREGROUND", 1)), 0o644)
		},
		"a drop-in of the owner that sets ExecStart": func(s *apacheTestSetup) {
			owner := filepath.Join(filepath.Dir(s.unit), "owner.conf")
			_ = os.WriteFile(owner, []byte("[Service]\nExecStart=\nExecStart=/opt/start-apache\n"), 0o644)
			s.runner.show = "LoadState=loaded\nFragmentPath=" + s.unit + "\nDropInPaths=" + owner + "\n"
		},
		"no unit loaded": func(s *apacheTestSetup) {
			s.runner.show = "LoadState=not-found\nFragmentPath=\nDropInPaths=\n"
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			setup := newApacheTestSetup(t)
			change(setup)
			before := setup.state(t)
			_, err := setup.ensure()
			if err == nil || !strings.HasPrefix(err.Error(), transport.ApacheReadyUnitNotMeasured+": ") || !strings.Contains(err.Error(), "nothing was changed") {
				t.Fatalf("want the coded refusal, got %v", err)
			}
			if len(setup.runner.mutations()) != 0 || !reflect.DeepEqual(setup.state(t), before) {
				t.Fatalf("something changed: %v", setup.runner.calls)
			}
		})
	}
	// Ubuntu 26.04's stock unit is Type=notify with the same start command:
	// measured with the view, accepted.
	ubuntu := newApacheTestSetup(t)
	_ = os.WriteFile(ubuntu.unit, []byte(strings.Replace(apacheStockUnit, "Type=forking", "Type=notify", 1)+"RestrictNamespaces=yes\n"), 0o644)
	if _, err := ubuntu.ensure(); err != nil {
		t.Fatalf("Ubuntu's stock unit: %v", err)
	}
	// An owner's drop-in that changes something else is no refusal; CelikPanel's
	// own drop-in is not "another".
	setup := newApacheTestSetup(t)
	owner := filepath.Join(filepath.Dir(setup.unit), "limits.conf")
	_ = os.WriteFile(owner, []byte("[Service]\nLimitNOFILE=65536\n"), 0o644)
	setup.runner.show = "LoadState=loaded\nFragmentPath=" + setup.unit + "\nDropInPaths=" + owner + " " +
		filepath.Join(setup.env.dropInDir, apacheLinkViewDropInName) + "\n"
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
}

func TestApacheReadinessRefusesChangedViewFiles(t *testing.T) {
	cases := map[string]func(s *apacheTestSetup){
		"a changed drop-in": func(s *apacheTestSetup) {
			_ = os.MkdirAll(s.env.dropInDir, 0o755)
			_ = os.WriteFile(filepath.Join(s.env.dropInDir, apacheLinkViewDropInName), []byte("[Service]\n"), 0o644)
		},
		"a probe link to elsewhere": func(s *apacheTestSetup) {
			_ = os.Symlink("/etc/shadow", filepath.Join(s.env.sitesRoot, apacheLinkViewProbeName))
		},
		"a changed view configuration": func(s *apacheTestSetup) {
			_ = os.WriteFile(filepath.Join(s.env.root, "conf-available", apacheLinkViewConfName), []byte("# mine\n"), 0o644)
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			setup := newApacheTestSetup(t)
			change(setup)
			before := setup.state(t)
			if _, err := setup.ensure(); err == nil || !strings.Contains(err.Error(), "nothing was changed") {
				t.Fatalf("want a refusal that changed nothing, got %v", err)
			}
			if len(setup.runner.mutations()) != 0 || !reflect.DeepEqual(setup.state(t), before) {
				t.Fatalf("something changed: %v", setup.runner.calls)
			}
		})
	}
}

// Everything in place but Apache running outside its view (started by
// hand): one restart, then the proof.
func TestApacheReadinessRestartsAnApacheOutsideItsView(t *testing.T) {
	setup := newApacheTestSetup(t)
	if _, err := setup.ensure(); err != nil {
		t.Fatal(err)
	}
	view := setup.state(t)

	setup.runner.calls = nil
	setup.proof.calls = 0
	setup.proof.results = []error{errors.New("Apache (process 812) was started outside its protected view"), nil}
	setup.runner.active = "active"
	changes, err := setup.ensure()
	if err != nil || len(changes) != 1 || !strings.Contains(changes[0], "restarted into its protected view") {
		t.Fatalf("changes %v err %v", changes, err)
	}
	if want := []string{"systemctl restart apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("commands %v", setup.runner.calls)
	}
	setup.runner.active = ""

	// Still outside after the restart: a verified failure, Apache stopped,
	// CelikPanel's files (made by an earlier run) left in place.
	setup.runner.calls = nil
	setup.proof.calls = 0
	setup.proof.results = []error{errors.New("outside")}
	if _, err := setup.ensure(); err == nil || !strings.Contains(err.Error(), transport.ApacheReadyLinkViewNotProven) {
		t.Fatalf("want a verified failure, got %v", err)
	}
	if want := []string{"systemctl restart apache2", "systemctl stop apache2"}; !reflect.DeepEqual(setup.runner.mutations(), want) {
		t.Fatalf("commands %v", setup.runner.calls)
	}
	if !reflect.DeepEqual(setup.state(t), view) {
		t.Fatal("files made by an earlier run must stay")
	}
}

// Review 1, S4: Apache not running (yet) is its own coded state, never
// "outside the view"; a batch of the Panel's start waits a bounded time and
// is written once Apache is up, so the re-render after a boot resumes by
// itself.
func TestApacheNotRunningIsItsOwnStateAndTheStartBatchWaitsForIt(t *testing.T) {
	old, oldWait, oldPoll := apacheLinkViewCheck, apacheNotRunningWait, apacheNotRunningPoll
	t.Cleanup(func() { apacheLinkViewCheck, apacheNotRunningWait, apacheNotRunningPoll = old, oldWait, oldPoll })
	apacheNotRunningWait, apacheNotRunningPoll = 200*time.Millisecond, 5*time.Millisecond
	checks := 0
	upAfter := 3
	apacheLinkViewCheck = func() error {
		checks++
		if checks < upAfter {
			return &apacheNotRunningError{reason: "Apache is not running (it has no pid file)"}
		}
		return nil
	}
	start := []services.ManagedVhostItem{{Trigger: transport.SiteFileTriggerStartup}, {Trigger: transport.SiteFileTriggerStartup}}
	if err := apacheLinkViewRefusal(start); err != nil || checks != upAfter {
		t.Fatalf("a start batch must wait for Apache and go on: %v after %d checks", err, checks)
	}

	// A change saved by someone is not held: answered at once, coded.
	checks, upAfter = 0, 1000
	err := apacheLinkViewRefusal([]services.ManagedVhostItem{{Trigger: transport.SiteFileTriggerCreate}})
	var notRunning *apacheNotRunningRefusal
	if !errors.As(err, &notRunning) || checks != 1 || !strings.HasPrefix(err.Error(), transport.SiteWebServerNotRunning+": ") {
		t.Fatalf("want the not-running code at once, got %v after %d checks", err, checks)
	}
	for _, part := range []string{"was not written", "keeps the file it was last written with", "Who acts: nobody while Apache is starting",
		"systemctl start apache2", "the Panel writes the file again at its next start"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the refusal lacks %q: %v", part, err)
		}
	}
	if strings.Contains(err.Error(), transport.SiteWebServerLinkViewNotInForce) {
		t.Fatalf("not running is not 'outside the view': %v", err)
	}

	// A start batch whose Apache does not come up within the bound is
	// refused with the same code and says it waited.
	checks = 0
	err = apacheLinkViewRefusal(start)
	if !errors.As(err, &notRunning) || !strings.Contains(err.Error(), "waited") || checks < 2 {
		t.Fatalf("want the bounded wait's refusal, got %v after %d checks", err, checks)
	}
}
