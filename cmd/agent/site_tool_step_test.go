//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/appcatalog"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a second part: a site's tool step, through its seams. Nothing here runs
// systemd-run or systemctl.

type fakeToolStep struct {
	mu       sync.Mutex
	args     [][]string
	stdin    [][]byte
	cleared  []string
	killed   []string
	lines    []string
	before   siteToolSliceCounters
	after    siteToolSliceCounters
	counters int
	run      func(ctx context.Context, args []string, stdin []byte, stdout, stderr io.Writer) (int, error)
}

func toolStepHome(t *testing.T) string {
	t.Helper()
	home, err := hostingpath.SiteHome("shop.example.com")
	if err != nil {
		t.Fatal(err)
	}
	return home
}

func installFakeToolStep(t *testing.T, newForm bool) *fakeToolStep {
	t.Helper()
	f := &fakeToolStep{}
	home := toolStepHome(t)
	saved := []func(){}
	keep := func(restore func()) { saved = append(saved, restore) }
	{
		v := siteToolNewForm
		keep(func() { siteToolNewForm = v })
		siteToolNewForm = func(int) bool { return newForm }
	}
	{
		v := siteToolCaps
		keep(func() { siteToolCaps = v })
		siteToolCaps = func(context.Context) sitesandbox.Caps {
			return sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
		}
	}
	{
		v := siteToolPrepare
		keep(func() { siteToolPrepare = v })
		siteToolPrepare = func(sitesandbox.Caps, serviceAppAccount) error { return nil }
	}
	{
		v := siteToolClear
		keep(func() { siteToolClear = v })
		siteToolClear = func(unit string) error {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.cleared = append(f.cleared, unit)
			return nil
		}
	}
	{
		v := siteToolKill
		keep(func() { siteToolKill = v })
		siteToolKill = func(unit string) {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.killed = append(f.killed, unit)
		}
	}
	{
		v := siteToolSystemdRun
		keep(func() { siteToolSystemdRun = v })
		siteToolSystemdRun = func(ctx context.Context, args []string, stdin []byte, stdout, stderr io.Writer) (int, error) {
			f.mu.Lock()
			f.args = append(f.args, args)
			f.stdin = append(f.stdin, stdin)
			run := f.run
			f.mu.Unlock()
			if run == nil {
				return 0, nil
			}
			return run(ctx, args, stdin, stdout, stderr)
		}
	}
	{
		v := siteToolManagerLines
		keep(func() { siteToolManagerLines = v })
		siteToolManagerLines = func(context.Context, string, time.Time) ([]string, error) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.lines, nil
		}
	}
	{
		v := siteToolCounters
		keep(func() { siteToolCounters = v })
		siteToolCounters = func(int) siteToolSliceCounters {
			f.mu.Lock()
			defer f.mu.Unlock()
			f.counters++
			if f.counters == 1 {
				return f.before
			}
			return f.after
		}
	}
	{
		v := siteToolSettle
		keep(func() { siteToolSettle = v })
		siteToolSettle = 50 * time.Millisecond
	}
	{
		v := serviceAppLookupAccountByName
		keep(func() { serviceAppLookupAccountByName = v })
		serviceAppLookupAccountByName = func(name, wantHome string) (serviceAppAccount, error) {
			if name != "shop_example_com" || wantHome != home {
				return serviceAppAccount{}, fmt.Errorf("the account %s does not belong to this site", name)
			}
			return serviceAppAccount{Name: name, Group: name, UID: 1005, GID: 1005, Home: home}, nil
		}
	}
	{
		v := catalogRunAsSiteUser
		keep(func() { catalogRunAsSiteUser = v })
		catalogRunAsSiteUser = func(context.Context, string, string, []string, []byte) (string, error) {
			return "", errors.New("the earlier runner ran")
		}
	}
	{
		v := siteToolScriptDir
		keep(func() { siteToolScriptDir = v })
		siteToolScriptDir = filepath.Join(t.TempDir(), "app-setup", "steps")
	}
	{
		v := siteToolFolderOwner
		keep(func() { siteToolFolderOwner = v })
		siteToolFolderOwner = os.Getuid()
	}
	t.Cleanup(func() {
		for i := len(saved) - 1; i >= 0; i-- {
			saved[i]()
		}
	})
	return f
}

func toolCatalogSite(t *testing.T) catalogSite {
	home := toolStepHome(t)
	return catalogSite{siteID: 12, domain: "shop.example.com", siteHome: home, docRoot: home + "/public_html", username: "shop_example_com", phpLine: "8.3"}
}

func toolArgsText(args []string) string { return "\n" + strings.Join(args, "\n") + "\n" }

// A new-form site's catalogue step runs as celiktool-<id> with the earlier
// runner's account, folder, environment and umask; its input reaches the
// step on standard input, its output comes back as before.
func TestCatalogStepRunsAsTheSitesToolStep(t *testing.T) {
	f := installFakeToolStep(t, true)
	f.run = func(_ context.Context, _ []string, _ []byte, stdout, _ io.Writer) (int, error) {
		_, _ = io.WriteString(stdout, "installed\n")
		return 0, nil
	}
	site := toolCatalogSite(t)
	out, err := catalogRunStep(context.Background(), site, site.docRoot, []string{"/usr/bin/php8.3", "-d", "auto_prepend_file=/var/lib/celikpanel-app-setup/prepend.php", site.docRoot + "/install.php", "--db-pass=@@CELIKPANEL:DBPASS@@"}, []byte(`{"secrets":{"DBPASS":"from-stdin"}}`))
	if err != nil || out != "installed" {
		t.Fatalf("%q %v", out, err)
	}
	if len(f.args) != 1 {
		t.Fatalf("%d runs", len(f.args))
	}
	text := toolArgsText(f.args[0])
	for _, want := range []string{
		"--unit=celiktool-12.service", "--uid=shop_example_com", "--gid=shop_example_com", "--working-directory=" + site.docRoot,
		"--wait", "--pipe", "--collect", "--setenv=PATH=/usr/local/bin:/usr/bin:/bin", "--setenv=HOME=" + site.siteHome,
		"--setenv=LANG=C.UTF-8", "--setenv=LC_ALL=C.UTF-8", "--setenv=LOGNAME=shop_example_com", "--property=UMask=0027",
		"--property=Slice=celiksite_12.slice", "--property=BindReadOnlyPaths=/var/lib/celikpanel-app-setup/prepend.php",
		"--property=TemporaryFileSystem=/var/lib/celikpanel-app-setup:ro", "--", "/usr/bin/php8.3",
	} {
		if !strings.Contains(text, "\n"+want+"\n") {
			t.Errorf("missing %s", want)
		}
	}
	// Every directive of the site's own PHP service, as its own render gives
	// it, is the step's (its bind source and umask are the step's own).
	caps := siteToolCaps(context.Background())
	service, err := sitesandbox.TransientDirectives(services.PerSitePHPService{SiteID: 12, Version: "8.3", User: "shop_example_com", Group: "shop_example_com", Home: site.siteHome, Caps: caps}.Profile(), caps)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range service {
		line = strings.Replace(line, sitesandbox.BindSource(services.PerSitePHPUnit(12)), sitesandbox.BindSource("celiktool-12.service"), 1)
		if line == "UMask=0022" {
			line = "UMask=0027"
		}
		if !strings.Contains(text, "\n--property="+line+"\n") {
			t.Errorf("the service's %s is not the step's", line)
		}
	}
	// alpha.157 ninth fix round: the step, like the service, has no
	// RestrictSUIDSGID= (a plugin makes its own folder under the uploads).
	if strings.Contains(text, "RestrictSUIDSGID") {
		t.Error("the tool step carries RestrictSUIDSGID")
	}
	if strings.Contains(text, "from-stdin") || string(f.stdin[0]) != `{"secrets":{"DBPASS":"from-stdin"}}` {
		t.Fatal("the step's input travels on standard input only")
	}
	if len(f.cleared) != 1 || f.cleared[0] != "celiktool-12.service" {
		t.Fatalf("a leftover of the name is cleared first: %v", f.cleared)
	}
}

// An earlier-form site keeps the earlier runner: nothing of the tool step.
func TestCatalogStepOfAnEarlierFormSiteKeepsItsRunner(t *testing.T) {
	f := installFakeToolStep(t, false)
	site := toolCatalogSite(t)
	_, err := catalogRunStep(context.Background(), site, site.docRoot, []string{"/usr/bin/true"}, nil)
	if err == nil || err.Error() != "the earlier runner ran" || len(f.args) != 0 || len(f.cleared) != 0 {
		t.Fatalf("%v, %d runs", err, len(f.args))
	}
}

// A shell or PHP text holding "$" becomes a fixed script; the command line
// never carries "$".
func TestCatalogStepTextsBecomeFixedScripts(t *testing.T) {
	f := installFakeToolStep(t, true)
	site := toolCatalogSite(t)
	if _, err := catalogRunStep(context.Background(), site, site.docRoot,
		[]string{"/bin/sh", "-c", `set -C; umask 027; cat > "$1"`, "sh", site.docRoot + "/index.html"}, []byte("page")); err != nil {
		t.Fatal(err)
	}
	if _, err := catalogRunStep(context.Background(), site, site.docRoot,
		[]string{"/usr/bin/php8.3", "-d", "memory_limit=1024M", "-r", `$in=stream_get_contents(STDIN);echo "ok";`}, nil); err != nil {
		t.Fatal(err)
	}
	for _, args := range f.args {
		if strings.Contains(strings.Join(args, " "), "$") {
			t.Fatalf("a word with $: %q", args)
		}
	}
	sh, php := toolArgsText(f.args[0]), toolArgsText(f.args[1])
	if !strings.Contains(sh, "\n--\n/bin/sh\n"+siteToolScriptDir+"/") || !strings.Contains(sh, ".sh\n"+site.docRoot+"/index.html\n") {
		t.Fatalf("sh: %s", sh)
	}
	if !strings.Contains(php, "\nmemory_limit=1024M\n"+siteToolScriptDir+"/") || strings.Contains(php, "\n-r\n") {
		t.Fatalf("php: %s", php)
	}
	if _, err := siteToolArgv([]string{"/usr/bin/find", "$HOME"}); err == nil {
		t.Fatal("a word with $ outside a shell or PHP text was taken")
	}
}

// R3a fix round (A-M3): the folders of a step's files are checked without
// following links before a file of theirs is written or used: a folder that
// is a link, is not root's, or can be written by group or others makes the
// step "not started" (nothing runs, nothing in the folder is touched); a
// script that only root should write but others can is replaced. Without
// the check each case below runs the step.
func TestSiteToolStepFoldersAreCheckedBeforeTheirFilesAreUsed(t *testing.T) {
	shell := []string{"/bin/sh", "-c", `rm -f -- "$1"`, "sh", "x"}
	notStarted := func(t *testing.T, err error) {
		t.Helper()
		var refused *siteToolError
		if !errors.As(err, &refused) || refused.Outcome != siteToolNotStarted {
			t.Fatalf("err = %v, want a step that was not started", err)
		}
		if strings.Contains(err.Error(), "/") {
			t.Fatalf("the customer's words name a path: %q", err.Error())
		}
	}
	t.Run("the steps folder is a link", func(t *testing.T) {
		f := installFakeToolStep(t, true)
		parent, elsewhere := filepath.Dir(siteToolScriptDir), t.TempDir()
		if err := os.Mkdir(parent, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(elsewhere, siteToolScriptDir); err != nil {
			t.Fatal(err)
		}
		site := toolCatalogSite(t)
		_, err := catalogRunStep(context.Background(), site, site.docRoot, shell, nil)
		notStarted(t, err)
		if entries, _ := os.ReadDir(elsewhere); len(f.args) != 0 || len(entries) != 0 {
			t.Fatalf("%d runs, %d files written through the link", len(f.args), len(entries))
		}
	})
	t.Run("the setup folder can be written by others", func(t *testing.T) {
		f := installFakeToolStep(t, true)
		parent := filepath.Dir(siteToolScriptDir)
		if err := os.Mkdir(parent, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(parent, 0o777); err != nil {
			t.Fatal(err)
		}
		site := toolCatalogSite(t)
		// A step with no script of its own uses the folder's prepend file.
		_, err := catalogRunStep(context.Background(), site, site.docRoot, []string{"/usr/bin/true"}, nil)
		notStarted(t, err)
		if len(f.args) != 0 {
			t.Fatalf("%d runs", len(f.args))
		}
	})
	t.Run("the steps folder is not root's", func(t *testing.T) {
		f := installFakeToolStep(t, true)
		if err := os.MkdirAll(siteToolScriptDir, 0o755); err != nil {
			t.Fatal(err)
		}
		siteToolFolderOwner = os.Getuid() + 1 // another owner than the folder's
		site := toolCatalogSite(t)
		_, err := catalogRunStep(context.Background(), site, site.docRoot, shell, nil)
		notStarted(t, err)
		if len(f.args) != 0 {
			t.Fatalf("%d runs", len(f.args))
		}
	})
	t.Run("a script others can write is replaced", func(t *testing.T) {
		f := installFakeToolStep(t, true)
		if err := os.MkdirAll(siteToolScriptDir, 0o750); err != nil {
			t.Fatal(err)
		}
		script, err := ensureSiteToolScript("sh", shell[2])
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(script, []byte("planted"), 0o666); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(script, 0o666); err != nil {
			t.Fatal(err)
		}
		site := toolCatalogSite(t)
		if _, err := catalogRunStep(context.Background(), site, site.docRoot, shell, nil); err != nil {
			t.Fatal(err)
		}
		content, _ := os.ReadFile(script)
		info, _ := os.Lstat(script)
		folder, _ := os.Lstat(siteToolScriptDir)
		if string(content) != shell[2] || info.Mode().Perm() != 0o644 || folder.Mode().Perm() != 0o755 || len(f.args) != 1 {
			t.Fatalf("script %q mode %v, folder %v, %d runs", content, info.Mode().Perm(), folder.Mode().Perm(), len(f.args))
		}
	})
}

// The time ends: the unit is killed and cleared, and the answer is the
// earlier runner's "it did not finish in time".
func TestCatalogStepThatRunsOutOfTimeIsStopped(t *testing.T) {
	f := installFakeToolStep(t, true)
	f.run = func(ctx context.Context, _ []string, _ []byte, _, _ io.Writer) (int, error) {
		<-ctx.Done()
		return -1, ctx.Err()
	}
	site := toolCatalogSite(t)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := catalogRunStep(ctx, site, site.docRoot, []string{"/usr/bin/true"}, nil)
	if err == nil || err.Error() != "it did not finish in time" {
		t.Fatalf("%v", err)
	}
	if len(f.killed) != 1 || f.killed[0] != "celiktool-12.service" || len(f.cleared) != 2 {
		t.Fatalf("killed %v cleared %v", f.killed, f.cleared)
	}
	if !strings.Contains(toolArgsText(f.args[0]), "\n--property=RuntimeMaxSec=61\n") {
		t.Fatalf("the backstop is a minute above the caller's time: %q", f.args[0])
	}
}

// How a step that ended non-zero is told apart.
func TestToolStepOutcomes(t *testing.T) {
	cases := []struct {
		name          string
		code          int
		runErr        error
		lines         []string
		before, after siteToolSliceCounters
		catalog       string
		limit         string
		wordpress     string
	}{
		{name: "own exit", code: 3, lines: []string{"Started celiktool-12.service - CelikPanel tool step of site 12.", "celiktool-12.service: Main process exited, code=exited, status=3/NOTIMPLEMENTED", "celiktool-12.service: Failed with result 'exit-code'."},
			catalog: "it ended with exit code 3"},
		{name: "own exit, lines unreadable", code: 3, catalog: "it ended with exit code 3"},
		// R3a fix round (A-M4): a program that ran and chose a status systemd
		// also uses for its set-up steps is the program's own end.
		{name: "own exit with a set-up status", code: 203, lines: []string{"Started CelikPanel tool step of site 12.", "celiktool-12.service: Main process exited, code=exited, status=203/EXEC", "celiktool-12.service: Failed with result 'exit-code'."},
			catalog: "it ended with exit code 203"},
		{name: "a set-up status without systemd's start job line", code: 1, lines: []string{"celiktool-12.service: Main process exited, code=exited, status=226/NAMESPACE", "celiktool-12.service: Failed with result 'exit-code'."},
			catalog: "it ended with exit code 1"},
		{name: "namespace set-up", code: 1, lines: []string{"celiktool-12.service: Main process exited, code=exited, status=226/NAMESPACE", "celiktool-12.service: Failed with result 'exit-code'.", "Failed to start celiktool-12.service - CelikPanel tool step of site 12."},
			limit: siteToolNotStarted, wordpress: transport.WordPressCodeToolNotStarted},
		{name: "the helper's step before the program", code: 1, lines: []string{"celiktool-12.service: Control process exited, code=exited, status=1/FAILURE", "celiktool-12.service: Failed with result 'exit-code'.", "Failed to start CelikPanel tool step of site 12."},
			limit: siteToolNotStarted, wordpress: transport.WordPressCodeToolNotStarted},
		{name: "bind unit failed", code: 1, lines: []string{"Dependency failed for celiktool-12.service - CelikPanel tool step of site 12.", "celiktool-12.service: Job celiktool-12.service/start failed with result 'dependency'."},
			limit: siteToolNotStarted, wordpress: transport.WordPressCodeToolNotStarted},
		{name: "systemd-run missing", code: -1, runErr: errors.New("exec: \"systemd-run\": executable file not found in $PATH"),
			limit: siteToolNotStarted, wordpress: transport.WordPressCodeToolNotStarted},
		{name: "oom result", code: 137, lines: []string{"Started CelikPanel tool step of site 12.", "celiktool-12.service: A process of this unit has been killed by the OOM killer.", "celiktool-12.service: Main process exited, code=killed, status=9/KILL", "celiktool-12.service: Failed with result 'oom-kill'."},
			limit: siteToolMemory, wordpress: transport.WordPressCodeSiteMemory},
		// R3a fix round (A-M4): the unit's own result wins over the slice's
		// counter (another process of the site, its PHP service, was killed).
		{name: "slice oom counter, the unit's own result says otherwise", code: 137, lines: []string{"Started CelikPanel tool step of site 12.", "celiktool-12.service: Main process exited, code=killed, status=9/KILL", "celiktool-12.service: Failed with result 'signal'."},
			before: siteToolSliceCounters{read: true, oomKills: 2}, after: siteToolSliceCounters{read: true, oomKills: 3},
			catalog: "it ended with exit code 137"},
		{name: "slice oom counter, no result could be read", code: 137,
			before: siteToolSliceCounters{read: true, oomKills: 2}, after: siteToolSliceCounters{read: true, oomKills: 3},
			limit: siteToolMemory, wordpress: transport.WordPressCodeSiteMemory},
		{name: "task limit", code: 1, lines: []string{"celiktool-12.service: Main process exited, code=exited, status=1/FAILURE", "celiktool-12.service: Failed with result 'exit-code'."},
			before: siteToolSliceCounters{read: true, local: true, limitHits: 4}, after: siteToolSliceCounters{read: true, local: true, limitHits: 5},
			limit: siteToolTasks, wordpress: transport.WordPressCodeSiteTasks},
		{name: "task limit, older kernel", code: 1, lines: []string{"celiktool-12.service: Main process exited, code=exited, status=1/FAILURE", "celiktool-12.service: Failed with result 'exit-code'."},
			before: siteToolSliceCounters{read: true}, after: siteToolSliceCounters{read: true, atLimit: true},
			limit: siteToolTasks, wordpress: transport.WordPressCodeSiteTasks},
		{name: "already at the limit before", code: 1, lines: []string{"celiktool-12.service: Main process exited, code=exited, status=1/FAILURE", "celiktool-12.service: Failed with result 'exit-code'."},
			before: siteToolSliceCounters{read: true, atLimit: true}, after: siteToolSliceCounters{read: true, atLimit: true},
			catalog: "it ended with exit code 1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := installFakeToolStep(t, true)
			f.lines, f.before, f.after = c.lines, c.before, c.after
			f.run = func(context.Context, []string, []byte, io.Writer, io.Writer) (int, error) { return c.code, c.runErr }
			site := toolCatalogSite(t)
			_, err := catalogRunStep(context.Background(), site, site.docRoot, []string{"/usr/bin/true"}, nil)
			if err == nil {
				t.Fatal("no error")
			}
			if got := catalogStepLimit(err); got != c.limit {
				t.Fatalf("limit %q, want %q (%v)", got, c.limit, err)
			}
			if c.catalog != "" && err.Error() != c.catalog {
				t.Fatalf("%q", err.Error())
			}
			if c.limit != "" && strings.Contains(err.Error(), "celiktool") {
				t.Fatalf("a customer's text names the unit: %q", err.Error())
			}
			if got := wordpressToolCode(err); got != c.wordpress {
				t.Fatalf("WordPress code %q, want %q", got, c.wordpress)
			}
		})
	}
}

// One step at a time per site; another site's step does not wait.
func TestToolStepsOfASiteRunOneAtATime(t *testing.T) {
	f := installFakeToolStep(t, true)
	var running, most int32
	f.run = func(_ context.Context, args []string, _ []byte, _, _ io.Writer) (int, error) {
		now := atomic.AddInt32(&running, 1)
		for {
			seen := atomic.LoadInt32(&most)
			if now <= seen || atomic.CompareAndSwapInt32(&most, seen, now) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&running, -1)
		return 0, nil
	}
	site := toolCatalogSite(t)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := catalogRunStep(context.Background(), site, site.docRoot, []string{"/usr/bin/true"}, nil); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if most != 1 || len(f.args) != 4 {
		t.Fatalf("%d at once, %d runs", most, len(f.args))
	}
	// A waiter gives up when its own time ends.
	unlock, err := siteToolLock(context.Background(), 12)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := siteToolLock(ctx, 12); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("%v", err)
	}
	other, err := siteToolLock(context.Background(), 13)
	if err != nil {
		t.Fatal(err)
	}
	other()
	unlock()
}

// The WordPress tools: a new-form site's command runs as its tool step with
// the earlier runner's environment, and answers in the earlier form.
func TestWordPressCommandRunsAsTheSitesToolStep(t *testing.T) {
	f := installFakeToolStep(t, true)
	home := toolStepHome(t)
	saved := wordpressLookupAccount
	t.Cleanup(func() { wordpressLookupAccount = saved })
	wordpressLookupAccount = func(name string) (*user.User, error) {
		return &user.User{Username: name, Uid: "1005", Gid: "1005", HomeDir: home}, nil
	}
	f.run = func(_ context.Context, _ []string, _ []byte, stdout, stderr io.Writer) (int, error) {
		_, _ = io.WriteString(stdout, `{"core":"6.7"}`)
		return 0, nil
	}
	site := transport.WordPressSite{SiteID: 12, SubscriptionID: 3, DomainID: 7, Domain: "shop.example.com", Username: "shop_example_com", PHPVersion: "8.3"}
	out, err := wordpressRunAsSite(context.Background(), site, home+"/public_html", nil, "/usr/bin/true", "-d", "display_errors=0", wordpressToolsDir+"/inventory.php", home+"/public_html")
	if err != nil || string(out) != `{"core":"6.7"}` {
		t.Fatalf("%q %v", out, err)
	}
	text := toolArgsText(f.args[0])
	for _, want := range []string{
		"--unit=celiktool-12.service", "--setenv=PATH=/usr/sbin:/usr/bin:/sbin:/bin", "--setenv=LC_ALL=C", "--setenv=LANG=C",
		"--setenv=USER=shop_example_com", "--property=UMask=0027", "--property=BindReadOnlyPaths=" + wordpressToolsDir + "/inventory.php",
		"--property=TemporaryFileSystem=" + wordpressToolsDir + ":ro",
	} {
		if !strings.Contains(text, "\n"+want+"\n") {
			t.Errorf("missing %s", want)
		}
	}
	// alpha.157 ninth fix round: a plugin the tools activate makes its own
	// folder under the uploads; the step has no RestrictSUIDSGID=.
	if strings.Contains(text, "RestrictSUIDSGID") || !strings.Contains(text, "\n--property=NoNewPrivileges=yes\n") {
		t.Error("the WordPress tools' step carries RestrictSUIDSGID or lost NoNewPrivileges")
	}
	// The program's own failure keeps the earlier form.
	f.run = func(_ context.Context, _ []string, _ []byte, _, stderr io.Writer) (int, error) {
		_, _ = io.WriteString(stderr, "PHP Fatal error: x\n")
		return 255, nil
	}
	f.lines = []string{"celiktool-12.service: Main process exited, code=exited, status=255/EXCEPTION", "celiktool-12.service: Failed with result 'exit-code'."}
	_, err = wordpressRunAsSite(context.Background(), site, home+"/public_html", nil, "/usr/bin/true")
	if err == nil || err.Error() != "true: exit status 255: PHP Fatal error: x" {
		t.Fatalf("%v", err)
	}
	// The time ends: the earlier "signal: killed".
	f.run = func(ctx context.Context, _ []string, _ []byte, _, _ io.Writer) (int, error) {
		<-ctx.Done()
		return -1, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err = wordpressRunAsSite(ctx, site, home+"/public_html", nil, "/usr/bin/true")
	if err == nil || err.Error() != "true: signal: killed" || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("%v", err)
	}
	if code, _ := classifyWordPressRunError(err); code != "" {
		t.Fatalf("a time-out got the code %s", code)
	}
	// The site's memory limit ended it: the tools' own code.
	f.run = func(context.Context, []string, []byte, io.Writer, io.Writer) (int, error) { return 137, nil }
	f.lines = []string{"celiktool-12.service: Main process exited, code=killed, status=9/KILL", "celiktool-12.service: Failed with result 'oom-kill'."}
	_, err = wordpressRunAsSite(context.Background(), site, home+"/public_html", nil, "/usr/bin/true")
	if code, _ := classifyWordPressRunError(err); code != transport.WordPressCodeSiteMemory {
		t.Fatalf("%v: code %q", err, code)
	}
}

func TestWordPressCommandOfAnEarlierFormSiteKeepsItsRunner(t *testing.T) {
	f := installFakeToolStep(t, false)
	home := toolStepHome(t)
	saved := wordpressLookupAccount
	t.Cleanup(func() { wordpressLookupAccount = saved })
	wordpressLookupAccount = func(name string) (*user.User, error) {
		return &user.User{Username: name, Uid: "1005", Gid: "1005", HomeDir: home}, nil
	}
	savedStep := wordpressRunInToolStep
	t.Cleanup(func() { wordpressRunInToolStep = savedStep })
	called := false
	wordpressRunInToolStep = func(context.Context, wordpressToolSite, string, []byte, string, []string) ([]byte, error) {
		called = true
		return nil, nil
	}
	site := transport.WordPressSite{SiteID: 12, SubscriptionID: 3, DomainID: 7, Domain: "shop.example.com", Username: "shop_example_com"}
	// The direct form runs the program itself (here it cannot change to the
	// account or enter the folder, which is the point: it ran).
	_, _ = wordpressRunAsSite(context.Background(), site, t.TempDir(), nil, "/usr/bin/true")
	if called || len(f.args) != 0 {
		t.Fatal("an earlier-form site's command went to a tool step")
	}
	// Another site's account is refused before either form.
	site.DomainID = 8
	if _, err := wordpressRunAsSite(context.Background(), site, home, nil, "/usr/bin/true"); err == nil || called {
		t.Fatalf("%v", err)
	}
}

// An Agent that starts stops the steps an earlier one left.
func TestAgentStartStopsLeftoverToolSteps(t *testing.T) {
	f := installFakeToolStep(t, true)
	var calls []string
	systemctl := func(args ...string) ([]byte, error) {
		calls = append(calls, strings.Join(args, " "))
		if len(args) > 0 && args[0] == "list-units" {
			return []byte("celiktool-12.service loaded active running CelikPanel tool step of site 12\ncelikphp-12.service loaded active running x\nceliktool-012.service loaded failed failed x\n"), nil
		}
		return nil, nil
	}
	notes := stopLeftoverSiteToolSteps(systemctl)
	if len(notes) != 1 || !strings.Contains(notes[0], "celiktool-12.service") {
		t.Fatalf("%v", notes)
	}
	if len(f.cleared) != 1 || f.cleared[0] != "celiktool-12.service" {
		t.Fatalf("cleared %v", f.cleared)
	}
	killed := 0
	for _, call := range calls {
		if strings.HasPrefix(call, "kill") {
			killed++
			if !strings.Contains(call, "--signal=SIGKILL celiktool-12.service") {
				t.Fatalf("%s", call)
			}
		}
	}
	if killed != 1 {
		t.Fatalf("%v", calls)
	}
	// A listing that fails is said, nothing else is done.
	notes = stopLeftoverSiteToolSteps(func(...string) ([]byte, error) { return []byte("bus down"), errors.New("exit 1") })
	if len(notes) != 1 || !strings.Contains(notes[0], "could not be listed") {
		t.Fatalf("%v", notes)
	}
}

// R3a fix round (A-M5's first half, A-M8): every catalogue application's
// setup steps run as a new-form site's tool step with an administrator's
// e-mail that holds "$"; neither the e-mail nor the database user is a word
// of any step's command line (systemd shows those to every local account),
// both reach the installer on standard input. Without the tokens the e-mail
// is a command-line word and its "$" makes the step refused.
func TestCatalogSetupStepsCarryTheEmailAndTheDatabaseUserOnStandardInput(t *testing.T) {
	const email, dbUser = "o$w$ner@example.test", "shop_dbuser_x9"
	for _, app := range appcatalog.All() {
		if app.Legacy() {
			continue
		}
		t.Run(app.ID, func(t *testing.T) {
			f := installFakeToolStep(t, true)
			previousPrepend := setupPrependPath
			setupPrependPath = filepath.Join(t.TempDir(), "setup", "prepend.php")
			t.Cleanup(func() { setupPrependPath = previousPrepend })
			bin, previousPHP := t.TempDir(), phpCLIAlternative
			if err := os.WriteFile(filepath.Join(bin, "php8.3"), []byte("#!/bin/sh\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			phpCLIAlternative = filepath.Join(bin, "php")
			t.Cleanup(func() { phpCLIAlternative = previousPHP })
			site := toolCatalogSite(t)
			site.app, site.form = app, &siteToolForm{newForm: true}
			plan, err := buildSetupPlan(site, &transport.SetupCatalogAppRequest{
				DBName: "shop_db_x9", DBUser: dbUser, DBPass: "DbSecretValue123456789",
				AdminPass: "AdminSecretValue987654", AdminEmail: email, HTTPS: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			carried := false
			for _, step := range append(append([]setupStep{}, plan.steps...), plan.after...) {
				argv, stdin, err := step.command(site)
				if err != nil {
					t.Fatalf("%s: %v", step.name, err)
				}
				if _, err := catalogRunStep(context.Background(), site, site.docRoot, argv, stdin); err != nil {
					t.Fatalf("%s was not run: %v", step.name, err)
				}
				if strings.Contains(string(stdin), email) && strings.Contains(string(stdin), dbUser) {
					carried = true
				}
			}
			if !carried {
				t.Fatal("the installer does not receive the e-mail and the database user on standard input")
			}
			for _, args := range f.args {
				for _, word := range args {
					if strings.Contains(word, "o$w") || strings.Contains(word, "ner@example.test") || strings.Contains(word, dbUser) {
						t.Fatalf("a command-line word carries the e-mail or the database user: %q", word)
					}
				}
			}
		})
	}
}

// The setup and the removal carry a step's limit in their answer
// (StepLimit), so the panel can say which limit ended it.
func TestCatalogSetupAndRemovalCarryTheStepsLimit(t *testing.T) {
	previousForm, previousRun := siteToolNewForm, catalogRunInToolStep
	t.Cleanup(func() { siteToolNewForm, catalogRunInToolStep = previousForm, previousRun })
	siteToolNewForm = func(int) bool { return true }
	outcome := siteToolMemory
	catalogRunInToolStep = func(context.Context, catalogSite, string, []string, []byte) (string, error) {
		return "", &siteToolError{Outcome: outcome}
	}
	useOwnFolderOwner(t)
	previousPrepend := setupPrependPath
	setupPrependPath = filepath.Join(t.TempDir(), "prepend.php")
	t.Cleanup(func() { setupPrependPath = previousPrepend })

	site := newCatalogTestSite(t, "8.3")
	useRecordingIncludes(t)
	writeMarkers(t, site.docRoot, catalogTestApp(t, "nextcloud"))
	var setup transport.SetupCatalogAppResponse
	_ = (&Agent{}).SetupCatalogAppV1(&transport.SetupCatalogAppRequest{
		OperationID: strings.Repeat("ef", 16), AppID: "nextcloud", Site: site.site,
		DBName: "shop_nc", DBUser: "shop_nc", DBPass: "x1234567890", AdminPass: "Admin1234567890", AdminEmail: "o@example.test",
	}, &setup)
	if setup.Configured || setup.StepLimit != transport.AppStepMemory {
		t.Fatalf("setup: %+v", setup)
	}

	outcome = siteToolTasks
	site = newCatalogTestSite(t, "8.3")
	useRecordingIncludes(t)
	writeMarkers(t, site.docRoot, catalogTestApp(t, "drupal"))
	var removal transport.RemoveCatalogAppResponse
	_ = (&Agent{}).RemoveCatalogAppV1(&transport.RemoveCatalogAppRequest{AppID: "drupal", Site: site.site}, &removal)
	if removal.Error == "" || removal.StepLimit != transport.AppStepTasks {
		t.Fatalf("removal: %+v", removal)
	}
}
