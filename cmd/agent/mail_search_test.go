package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Search inside messages: the mail store's one place (settings, package
// decision, status, apply, commands) and the one-mailbox run.

func TestMailSearchSettingsSayWhatTheMeasurementsChose(t *testing.T) {
	on := mailSearchSettings(true, false)
	for _, want := range []string{
		"\n  fts = yes\n", "\n  fts_flatcurve = yes\n",
		"fts_autoindex = yes\n", "fts_search_add_missing = yes\n",
		"fts_message_max_size = 20M\n", "fts_decoder_driver =\n",
		"language en {\n  default = yes\n", "substring_search = no\n",
		"service indexer-worker {\n  process_limit = 1\n  vsz_limit = 512M\n",
	} {
		if !strings.Contains(on, want) {
			t.Fatalf("on settings lack %q:\n%s", want, on)
		}
	}
	if strings.Contains(on, "language tr") || strings.Contains(on, "textcat_config_path") {
		t.Fatal("Turkish was added without its files")
	}
	turkish := mailSearchSettings(true, true)
	if !strings.Contains(turkish, "language tr {\n  filters = normalizer-icu snowball stopwords\n}") ||
		!strings.Contains(turkish, "textcat_config_path = "+mailSearchTextcatConfig+"\n") {
		t.Fatalf("Turkish settings:\n%s", turkish)
	}
	off := mailSearchSettings(false, true)
	if !strings.Contains(off, "\n  fts = no\n  fts_flatcurve = no\n") || strings.Contains(off, "fts_autoindex") || strings.Contains(off, "language") {
		t.Fatalf("off settings:\n%s", off)
	}
	for _, text := range []string{on, turkish, off} {
		if !strings.HasPrefix(text, mailSearchHeader) {
			t.Fatal("the settings do not start with CelikPanel's header")
		}
	}
}

func TestMailSearchFileIsToldFromAnEditedOne(t *testing.T) {
	on := mailSearchSettings(true, true)
	off := mailSearchSettings(false, false)
	for _, test := range []struct {
		name    string
		content string
		exists  bool
		want    mailSearchFileState
	}{
		{"absent", "", false, mailSearchFileAbsent},
		{"on", on, true, mailSearchFileOn},
		{"off", off, true, mailSearchFileOff},
		{"a changed line", strings.Replace(on, "process_limit = 1", "process_limit = 4", 1), true, mailSearchFileEdited},
		{"a line added", on + "fts_autoindex = no\n", true, mailSearchFileEdited},
		{"no header", strings.SplitN(on, "\n", 2)[1], true, mailSearchFileEdited},
		{"empty", "", true, mailSearchFileEdited},
	} {
		if got := classifyMailSearchFile([]byte(test.content), test.exists); got != test.want {
			t.Fatalf("%s: %s, want %s", test.name, got, test.want)
		}
	}
}

func TestMailSearchPluginsAreReadFromTheMailStoresOwnAnswer(t *testing.T) {
	for _, test := range []struct {
		out  string
		want bool
	}{
		{"fts = yes\nfts_flatcurve = yes\nquota = yes\n", true},
		{"quota = yes\nfts = yes\nfts_flatcurve = no\n", false},
		{"fts = no\nfts_flatcurve = no\n", false},
		{"quota = yes\n", false},
		{"", false},
	} {
		if got := mailSearchPluginsOn([]byte(test.out)); got != test.want {
			t.Fatalf("%q: %v", test.out, got)
		}
	}
}

func TestMailSearchPackageIsInstalledOnlyAtTheMailStoresVersion(t *testing.T) {
	core := "1:2.4.1+dfsg1-6+deb13u7"
	for _, test := range []struct {
		facts aptMailSearchFacts
		code  string
	}{
		{aptMailSearchFacts{core: "", candidate: core}, transport.MailSearchCodeNoMailStore},
		{aptMailSearchFacts{core: core, candidate: ""}, transport.MailSearchCodeNoPackage},
		{aptMailSearchFacts{core: core, candidate: "1:2.4.2+dfsg1-1"}, transport.MailSearchCodeUpdateFirst},
		{aptMailSearchFacts{core: core, candidate: core}, ""},
	} {
		version, refusal := mailSearchPackageDecision(test.facts)
		switch {
		case test.code == "" && (refusal != nil || version != core):
			t.Fatalf("%+v: %q %v", test.facts, version, refusal)
		case test.code != "" && (refusal == nil || refusal.code != test.code || version != ""):
			t.Fatalf("%+v: %q %v, want %s", test.facts, version, refusal, test.code)
		}
	}
	if transport.MailSearchClassOf(transport.MailSearchCodeNoPackage) != transport.MailSearchPrerequisite ||
		transport.MailSearchClassOf(transport.MailSearchCodeUpdateFirst) != transport.MailSearchPrerequisite {
		t.Fatal("a missing package is not an unmet prerequisite")
	}
}

// mailSearchSeams swaps the file, module, plugins, apply and reload seams.
type mailSearchSeams struct {
	dir     string
	module  bool
	plugins string
	applied []string
	reload  func() (string, error)
}

func useMailSearchSeams(t *testing.T) *mailSearchSeams {
	t.Helper()
	s := &mailSearchSeams{dir: t.TempDir(), plugins: "fts = no\nfts_flatcurve = no\n"}
	s.reload = func() (string, error) { return "reloaded", nil }
	oldPath, oldExists, oldPlugins, oldApply, oldReload := mailSearchDropInPath, mailSearchFileExists, mailSearchPlugins, mailSearchApplyConf, mailSearchReload
	oldVersion, oldFamily, oldFacts, oldInstall := mailSearchVersion, mailSearchPkgFamily, mailSearchAptFacts, mailSearchAptInstall
	t.Cleanup(func() {
		mailSearchDropInPath, mailSearchFileExists, mailSearchPlugins, mailSearchApplyConf, mailSearchReload = oldPath, oldExists, oldPlugins, oldApply, oldReload
		mailSearchVersion, mailSearchPkgFamily, mailSearchAptFacts, mailSearchAptInstall = oldVersion, oldFamily, oldFacts, oldInstall
	})
	mailSearchDropInPath = filepath.Join(s.dir, "95-celikpanel-search.conf")
	mailSearchFileExists = func(path string) bool {
		if slices.Contains(mailSearchModules, path) {
			return s.module
		}
		return false
	}
	mailSearchVersion = func() (string, error) { return "Dovecot 2.4.1", nil }
	mailSearchPlugins = func() ([]byte, error) { return []byte(s.plugins), nil }
	mailSearchApplyConf = func(path, content string) error {
		s.applied = append(s.applied, content)
		return os.WriteFile(path, []byte(content), 0o644)
	}
	mailSearchReload = func(context.Context) (string, error) { return s.reload() }
	mailSearchPkgFamily = func() string { return "apt" }
	mailSearchAptFacts = func(context.Context) (aptMailSearchFacts, error) {
		return aptMailSearchFacts{core: "2.4.1", candidate: "2.4.1"}, nil
	}
	mailSearchAptInstall = func(context.Context, string) error { s.module = true; return nil }
	return s
}

func (s *mailSearchSeams) write(t *testing.T, content string) {
	t.Helper()
	if err := os.WriteFile(mailSearchDropInPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMailSearchStatusTellsWhoseSettingsDecide(t *testing.T) {
	s := useMailSearchSeams(t)
	ctx := context.Background()
	search := dovecot24Search{}
	if got := search.status(ctx); got.State != transport.MailSearchOff || got.PackageInstalled || got.Store != "Dovecot 2.4.1" {
		t.Fatalf("nothing installed: %+v", got)
	}
	// The package's own file turns it on before CelikPanel wrote anything.
	s.module, s.plugins = true, "fts = yes\nfts_flatcurve = yes\n"
	if got := search.status(ctx); got.State != transport.MailSearchOutside || got.Detail == "" {
		t.Fatalf("on by the package's file: %+v", got)
	}
	s.write(t, mailSearchSettings(true, false))
	if got := search.status(ctx); got.State != transport.MailSearchOn {
		t.Fatalf("on by CelikPanel: %+v", got)
	}
	s.plugins = "fts = no\nfts_flatcurve = no\n"
	if got := search.status(ctx); got.State != transport.MailSearchOutside || !strings.Contains(got.Detail, "local.conf") {
		t.Fatalf("turned off after CelikPanel's file: %+v", got)
	}
	s.write(t, mailSearchSettings(false, false))
	if got := search.status(ctx); got.State != transport.MailSearchOff {
		t.Fatalf("off by CelikPanel: %+v", got)
	}
	s.write(t, mailSearchSettings(true, false)+"# mine\n")
	if got := search.status(ctx); got.State != transport.MailSearchEdited || got.Code != transport.MailSearchCodeEdited ||
		!strings.Contains(got.Detail, "keeps it") {
		t.Fatalf("edited: %+v", got)
	}
	s.write(t, mailSearchSettings(true, false))
	mailSearchPlugins = func() ([]byte, error) { return []byte("doveconf: Fatal: broken"), errors.New("exit 89") }
	if got := search.status(ctx); got.State != transport.MailSearchUnknown || got.Code != transport.MailSearchCodeUnreadable {
		t.Fatalf("unreadable settings: %+v", got)
	}
}

func TestMailSearchPackageStepRefusesWhatWouldChangeTheMailStore(t *testing.T) {
	s := useMailSearchSeams(t)
	ctx := context.Background()
	search := dovecot24Search{}
	installs := 0
	mailSearchAptInstall = func(context.Context, string) error { installs++; s.module = true; return nil }

	s.module = true
	if changed, err := search.ensurePackage(ctx); changed || err != nil || installs != 0 {
		t.Fatalf("present: %v %v %d", changed, err, installs)
	}
	s.module = false
	mailSearchPkgFamily = func() string { return "pacman" }
	if _, err := search.ensurePackage(ctx); mailSearchFailureOf(err, "").code != transport.MailSearchCodeNoPackage || installs != 0 {
		t.Fatalf("another family: %v", err)
	}
	mailSearchPkgFamily = func() string { return "apt" }
	mailSearchAptFacts = func(context.Context) (aptMailSearchFacts, error) {
		return aptMailSearchFacts{core: "2.4.1", candidate: "2.4.2"}, nil
	}
	if _, err := search.ensurePackage(ctx); mailSearchFailureOf(err, "").code != transport.MailSearchCodeUpdateFirst || installs != 0 {
		t.Fatalf("another version: %v", err)
	}
	mailSearchAptFacts = func(context.Context) (aptMailSearchFacts, error) {
		return aptMailSearchFacts{}, errors.New("lock held")
	}
	if _, err := search.ensurePackage(ctx); mailSearchFailureOf(err, "").code != transport.MailSearchCodeInstallFailed || installs != 0 {
		t.Fatalf("package manager unreadable: %v", err)
	}
	mailSearchAptFacts = func(context.Context) (aptMailSearchFacts, error) {
		return aptMailSearchFacts{core: "2.4.1", candidate: "2.4.1"}, nil
	}
	mailSearchAptInstall = func(context.Context, string) error {
		return errors.New("dovecot-flatcurve candidate 2.4.2 is not the required version 2.4.1")
	}
	if _, err := search.ensurePackage(ctx); mailSearchFailureOf(err, "").code != transport.MailSearchCodeUpdateFirst {
		t.Fatalf("moved meanwhile: %v", err)
	}
	mailSearchAptInstall = func(context.Context, string) error { return nil }
	if changed, err := search.ensurePackage(ctx); !changed || mailSearchFailureOf(err, "").code != transport.MailSearchCodeInstallFailed {
		t.Fatalf("installed without its module: %v %v", changed, err)
	}
	var version string
	mailSearchAptInstall = func(_ context.Context, v string) error { version = v; s.module = true; return nil }
	if changed, err := search.ensurePackage(ctx); !changed || err != nil || version != "2.4.1" {
		t.Fatalf("installed: %v %v %q", changed, err, version)
	}
}

func TestMailSearchApplyKeepsTheAdministratorsFileAndReportsTheReload(t *testing.T) {
	s := useMailSearchSeams(t)
	ctx := context.Background()
	search := dovecot24Search{}

	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeNoPackage || len(s.applied) != 0 {
		t.Fatalf("on without the package: %v", err)
	}
	if changed, _, err := search.apply(ctx, false); changed || err != nil || len(s.applied) != 0 {
		t.Fatalf("off when CelikPanel never wrote: %v %v", changed, err)
	}
	s.module = true
	changed, steps, err := search.apply(ctx, true)
	if !changed || err != nil || len(s.applied) != 1 || len(steps) != 2 || !strings.Contains(steps[1], "reloaded") {
		t.Fatalf("on: %v %v %v", changed, steps, err)
	}
	if changed, _, err := search.apply(ctx, true); changed || err != nil || len(s.applied) != 1 {
		t.Fatalf("on again: %v %v", changed, err)
	}
	s.reload = func() (string, error) { return mailServiceNotRunning, nil }
	if changed, steps, err := search.apply(ctx, false); !changed || err != nil || !strings.Contains(steps[1], "stopped") {
		t.Fatalf("off while stopped: %v %v %v", changed, steps, err)
	}
	if got := classifyMailSearchFile([]byte(s.applied[1]), true); got != mailSearchFileOff {
		t.Fatalf("off wrote %s", got)
	}
	s.reload = func() (string, error) {
		return "", &mailServiceError{service: "dovecot", stage: mailServiceStageReload, unknown: true}
	}
	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeReloadUnknown ||
		transport.MailSearchClassOf(transport.MailSearchCodeReloadUnknown) != transport.MailSearchUnknownResult {
		t.Fatalf("reload unknown: %v", err)
	}
	s.reload = func() (string, error) {
		return "", &mailServiceError{service: "dovecot", stage: mailServiceStageReload, detail: "failed"}
	}
	if _, _, err := search.apply(ctx, false); mailSearchFailureOf(err, "").code != transport.MailSearchCodeReloadFailed {
		t.Fatalf("reload failed: %v", err)
	}
	mailSearchApplyConf = func(string, string) error { return errors.New("doveconf: Fatal: unknown setting") }
	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeRefused {
		t.Fatalf("refused: %v", err)
	}
	edited := mailSearchSettings(true, false) + "fts_autoindex = no\n"
	s.write(t, edited)
	for _, enabled := range []bool{true, false} {
		if _, _, err := search.apply(ctx, enabled); mailSearchFailureOf(err, "").code != transport.MailSearchCodeEdited {
			t.Fatalf("edited, enabled=%v: %v", enabled, err)
		}
	}
	if content, _ := os.ReadFile(mailSearchDropInPath); string(content) != edited {
		t.Fatal("the administrator's file was changed")
	}
}

func TestMailSearchMailboxCommandIsBoundedAndNamesOneMailbox(t *testing.T) {
	oldExists, oldBase := mailSearchFileExists, mailSearchDoveadmBase
	t.Cleanup(func() { mailSearchFileExists, mailSearchDoveadmBase = oldExists, oldBase })
	mailSearchFileExists = func(string) bool { return true }
	mailSearchDoveadmBase = []string{"/usr/bin/doveadm"}
	index := dovecot24Search{}.mailboxCommand("box@example.test", false)
	want := []string{"/usr/bin/nice", "-n", "19", "/usr/bin/ionice", "-c", "3", "/usr/bin/prlimit", "--as=1073741824",
		"/usr/bin/doveadm", "index", "-u", "box@example.test", "*"}
	if !slices.Equal(index, want) {
		t.Fatalf("index: %q", index)
	}
	remove := dovecot24Search{}.mailboxCommand("box@example.test", true)
	if !slices.Equal(remove[8:], []string{"/usr/bin/doveadm", "-o", "mail_plugins/fts=yes", "-o", "mail_plugins/fts_flatcurve=yes",
		"fts", "flatcurve", "remove", "-u", "box@example.test", "*"}) {
		t.Fatalf("remove: %q", remove)
	}
	mailSearchFileExists = func(string) bool { return false }
	if got := (dovecot24Search{}).mailboxCommand("box@example.test", false); got[0] != "/usr/bin/doveadm" {
		t.Fatalf("without the helpers: %q", got)
	}
}

func TestMailSearchLastLineSkipsInfo(t *testing.T) {
	text := "doveadm(box@example.test): Error: Mailbox INBOX: index broken\ndoveadm(box@example.test): Info: done\n"
	if got := lastMailSearchLine(text); !strings.Contains(got, "index broken") {
		t.Fatalf("%q", got)
	}
	if lastMailSearchLine("") != "" {
		t.Fatal("empty")
	}
}

// fakeMailSearcher is a mail store for the run's states.
type fakeMailSearcher struct {
	state    string
	unknown  bool
	free     func() (int64, error)
	commands [][]string
	mu       sync.Mutex
}

func (f *fakeMailSearcher) status(context.Context) transport.MailSearchStatus {
	return transport.MailSearchStatus{State: f.state}
}
func (f *fakeMailSearcher) ensurePackage(context.Context) (bool, error) { return false, nil }
func (f *fakeMailSearcher) apply(context.Context, bool) (bool, []string, error) {
	return false, nil, nil
}
func (f *fakeMailSearcher) mailboxUsable(context.Context, string) error {
	if f.unknown {
		return mailSearchFail(transport.MailSearchCodeMailboxUnknown, "the mail store does not know this mailbox")
	}
	return nil
}
func (f *fakeMailSearcher) freeBytes(context.Context, string) (int64, error) { return f.free() }
func (f *fakeMailSearcher) mailboxCommand(address string, remove bool) []string {
	command := []string{"index", address}
	if remove {
		command[0] = "remove"
	}
	f.mu.Lock()
	f.commands = append(f.commands, command)
	f.mu.Unlock()
	return command
}

func useFakeMailSearcher(t *testing.T) *fakeMailSearcher {
	t.Helper()
	fake := &fakeMailSearcher{state: transport.MailSearchOn, free: func() (int64, error) { return 50 << 30, nil }}
	oldFor, oldExec, oldLimit, oldWatch := mailStoreSearcherForFunc, mailSearchExec, mailSearchRunLimit, mailSearchWatchEvery
	t.Cleanup(func() {
		mailStoreSearcherForFunc, mailSearchExec, mailSearchRunLimit, mailSearchWatchEvery = oldFor, oldExec, oldLimit, oldWatch
	})
	mailStoreSearcherForFunc = func() (mailStoreSearcher, error) { return fake, nil }
	mailSearchExec = func(context.Context, []string) (string, error) { return "", nil }
	return fake
}

func runMailSearchBox(t *testing.T, remove bool) transport.MailSearchMailboxResponse {
	t.Helper()
	var resp transport.MailSearchMailboxResponse
	if err := (&Agent{}).MailSearchMailboxV1(&transport.MailSearchMailboxRequest{Address: "box@example.test", Remove: remove}, &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestMailSearchMailboxRunStates(t *testing.T) {
	fake := useFakeMailSearcher(t)
	if resp := runMailSearchBox(t, false); !resp.Done || resp.Code != "" {
		t.Fatalf("done: %+v", resp)
	}
	fake.state = transport.MailSearchOff
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeNotOn || resp.Class != transport.MailSearchPrerequisite {
		t.Fatalf("not on: %+v", resp)
	}
	if resp := runMailSearchBox(t, true); !resp.Done {
		t.Fatalf("a removal after the index was turned off: %+v", resp)
	}
	fake.state = transport.MailSearchOn
	fake.unknown = true
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeMailboxUnknown {
		t.Fatalf("unknown mailbox: %+v", resp)
	}
	fake.unknown = false
	fake.free = func() (int64, error) { return transport.MailSearchDiskFloorBytes, nil }
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeDiskLow || resp.Class != transport.MailSearchPrerequisite {
		t.Fatalf("disk at the floor: %+v", resp)
	}
	fake.free = func() (int64, error) { return 0, errors.New("statfs failed") }
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeDiskLow {
		t.Fatalf("free space unreadable: %+v", resp)
	}
	fake.free = func() (int64, error) { return 50 << 30, nil }
	mailSearchExec = func(context.Context, []string) (string, error) {
		return "doveadm(box@example.test): Error: broken", errors.New("exit status 75")
	}
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeIndexFailed || !strings.Contains(resp.Detail, "broken") ||
		resp.Class != transport.MailSearchVerifiedFailure {
		t.Fatalf("tool failed: %+v", resp)
	}
	mailSearchExec = func(ctx context.Context, _ []string) (string, error) { <-ctx.Done(); return "", ctx.Err() }
	mailSearchRunLimit = 50 * time.Millisecond
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeTimeLimit {
		t.Fatalf("time limit: %+v", resp)
	}
}

func TestMailSearchMailboxRunIsOneAtATimeAndStops(t *testing.T) {
	useFakeMailSearcher(t)
	started := make(chan struct{})
	mailSearchExec = func(ctx context.Context, _ []string) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	}
	result := make(chan transport.MailSearchMailboxResponse, 1)
	go func() {
		var resp transport.MailSearchMailboxResponse
		_ = (&Agent{}).MailSearchMailboxV1(&transport.MailSearchMailboxRequest{Address: "box@example.test"}, &resp)
		result <- resp
	}()
	<-started
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeBusy {
		t.Fatalf("second run: %+v", resp)
	}
	var stop transport.MailSearchStopResponse
	if err := (&Agent{}).MailSearchStopV1(&transport.MailSearchStopRequest{}, &stop); err != nil || !stop.Stopped {
		t.Fatalf("stop: %v %+v", err, stop)
	}
	if resp := <-result; resp.Code != transport.MailSearchCodeStopped || resp.Done {
		t.Fatalf("stopped run: %+v", resp)
	}
	if err := (&Agent{}).MailSearchStopV1(&transport.MailSearchStopRequest{}, &stop); err != nil || stop.Stopped {
		t.Fatalf("stop with nothing running: %v %+v", err, stop)
	}
}

func TestMailSearchMailboxRunStopsWhenTheDiskFills(t *testing.T) {
	fake := useFakeMailSearcher(t)
	mailSearchWatchEvery = 10 * time.Millisecond
	var calls int
	var mu sync.Mutex
	fake.free = func() (int64, error) {
		mu.Lock()
		defer mu.Unlock()
		calls++
		if calls > 2 {
			return 1 << 30, nil
		}
		return 50 << 30, nil
	}
	mailSearchExec = func(ctx context.Context, _ []string) (string, error) { <-ctx.Done(); return "", ctx.Err() }
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeDiskLow || !strings.Contains(resp.Detail, "stays") {
		t.Fatalf("disk filled during the run: %+v", resp)
	}
}

func TestMailSearchMailboxRefusesAnAddressThatIsNotCanonical(t *testing.T) {
	useFakeMailSearcher(t)
	for _, address := range []string{"", "Box@Example.test", "box@example.test\n", "-o x@example.test"} {
		var resp transport.MailSearchMailboxResponse
		if err := (&Agent{}).MailSearchMailboxV1(&transport.MailSearchMailboxRequest{Address: address}, &resp); err == nil {
			t.Fatalf("%q was accepted", address)
		}
	}
}

func TestMailSearchCallsNeverNameAnotherMailStore(t *testing.T) {
	// The RPC file is the role's door: the program is named only in the mail
	// store's one place (D-056).
	content, err := os.ReadFile("mail_search_rpc.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"dovecot", "doveadm", "flatcurve", "apt-get"} {
		if strings.Contains(strings.ToLower(string(content)), word) {
			t.Fatalf("mail_search_rpc.go names %q", word)
		}
	}
}
