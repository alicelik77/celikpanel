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
		"fts_message_max_size = 512K\n", "fts_search_timeout = 2 min\n", "fts_decoder_driver =\n",
		"language en {\n  default = yes\n", "fts flatcurve {\n  substring_search = no\n  commit_limit = 10\n}\n",
		"service indexer-worker {\n  process_limit = 2\n  vsz_limit = 256M\n",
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
		{"a changed line", strings.Replace(on, "process_limit = 2", "process_limit = 4", 1), true, mailSearchFileEdited},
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
	oldFree, oldCheck := mailSearchMailDiskFree, mailSearchCheckConf
	t.Cleanup(func() { mailSearchMailDiskFree, mailSearchCheckConf = oldFree, oldCheck })
	mailSearchCheckConf = func() ([]byte, error) { return nil, nil }
	mailSearchMailDiskFree = func() (int64, error) { return 7 << 30, nil }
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
	if got := search.status(ctx); got.State != transport.MailSearchOff || got.PackageInstalled || got.Store != "Dovecot 2.4.1" || got.Managed ||
		!got.FreeKnown || got.FreeBytes != 7<<30 {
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
	if got := search.status(ctx); got.State != transport.MailSearchOff || !got.Managed {
		t.Fatalf("off by CelikPanel: %+v", got)
	}
	s.write(t, mailSearchSettings(true, false)+"# mine\n")
	if got := search.status(ctx); got.State != transport.MailSearchEdited || got.Code != transport.MailSearchCodeEdited || got.Managed ||
		!strings.Contains(got.Detail, "keeps it") {
		t.Fatalf("edited: %+v", got)
	}
	mailSearchMailDiskFree = func() (int64, error) { return 0, errors.New("statfs failed") }
	if got := search.status(ctx); got.FreeKnown {
		t.Fatalf("unreadable free space was taken as known: %+v", got)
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
	// After the install the mail store's settings are checked and it must
	// be running (Ubuntu's package restarts it).
	s.module = false
	s.reload = func() (string, error) { return mailServiceNotRunning, nil }
	if changed, err := search.ensurePackage(ctx); !changed || mailSearchFailureOf(err, "").code != transport.MailSearchCodeStoreStopped {
		t.Fatalf("stopped after the install: %v %v", changed, err)
	}
	s.module = false
	s.reload = func() (string, error) { return "reloaded", nil }
	mailSearchCheckConf = func() ([]byte, error) {
		return []byte("doveconf: Fatal: Plugin 'fts' not found"), errors.New("exit 89")
	}
	// Nothing is put back here (the package is installed, and on Ubuntu its
	// own restart has already failed): a code of its own, not "refused".
	if _, err := search.ensurePackage(ctx); mailSearchFailureOf(err, "").code != transport.MailSearchCodeStoreCheckFailed ||
		transport.MailSearchClassOf(transport.MailSearchCodeStoreCheckFailed) != transport.MailSearchVerifiedFailure ||
		!strings.Contains(err.Error(), "doveconf -n") || !strings.Contains(err.Error(), "systemctl start dovecot") ||
		strings.Contains(err.Error(), "put back") {
		t.Fatalf("settings refused after the install: %v", err)
	}
}

// On writes the off form before the package is installed, so the package's
// own file (which turns the index on, and Ubuntu's package restarts the mail
// store at once) never makes the server search from an index.
func TestMailSearchPackageStepWritesTheOffFormBeforeInstalling(t *testing.T) {
	s := useMailSearchSeams(t)
	old := mailStoreSearcherForFunc
	t.Cleanup(func() { mailStoreSearcherForFunc = old })
	mailStoreSearcherForFunc = func() (mailStoreSearcher, error) { return dovecot24Search{}, nil }
	var atInstall mailSearchFileState
	mailSearchAptInstall = func(context.Context, string) error {
		content, err := os.ReadFile(mailSearchDropInPath)
		atInstall = classifyMailSearchFile(content, err == nil)
		s.module = true
		return nil
	}
	var resp transport.MailSearchApplyResponse
	if err := (&Agent{}).MailSearchPackageV1(&transport.MailSearchPackageRequest{}, &resp); err != nil || !resp.Applied || !resp.Changed {
		t.Fatalf("package step: %v %+v", err, resp)
	}
	if atInstall != mailSearchFileOff {
		t.Fatalf("at the install CelikPanel's file was %s, want the off form", atInstall)
	}
	if got := (dovecot24Search{}).status(context.Background()); got.State != transport.MailSearchOff || !got.Managed {
		t.Fatalf("after the package step: %+v", got)
	}
}

func TestMailSearchApplyKeepsTheAdministratorsFileAndReportsTheReload(t *testing.T) {
	s := useMailSearchSeams(t)
	ctx := context.Background()
	search := dovecot24Search{}

	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeNoPackage || len(s.applied) != 0 {
		t.Fatalf("on without the package: %v", err)
	}
	// Off is never a no-op: with no file of CelikPanel's it writes the off
	// form, also before the package is installed (On writes it first, so the
	// package's own file never turns the index on).
	if changed, _, err := search.apply(ctx, false); !changed || err != nil || len(s.applied) != 1 ||
		classifyMailSearchFile([]byte(s.applied[0]), true) != mailSearchFileOff {
		t.Fatalf("off when CelikPanel never wrote: %v %v %d", changed, err, len(s.applied))
	}
	if err := os.Remove(mailSearchDropInPath); err != nil {
		t.Fatal(err)
	}
	if changed, _, err := search.settleOff(ctx); !changed || err != nil || len(s.applied) != 2 ||
		classifyMailSearchFile([]byte(s.applied[1]), true) != mailSearchFileOff {
		t.Fatalf("settle: %v %v", changed, err)
	}
	if changed, _, err := search.settleOff(ctx); changed || err != nil || len(s.applied) != 2 {
		t.Fatalf("settle again: %v %v", changed, err)
	}
	s.module = true
	s.applied = nil
	changed, steps, err := search.apply(ctx, true)
	if !changed || err != nil || len(s.applied) != 1 || len(steps) != 2 || !strings.Contains(steps[1], "reloaded") {
		t.Fatalf("on: %v %v %v", changed, steps, err)
	}
	if changed, _, err := search.apply(ctx, true); changed || err != nil || len(s.applied) != 1 {
		t.Fatalf("on again: %v %v", changed, err)
	}
	// The package step never turns an on file off.
	if changed, _, err := search.settleOff(ctx); changed || err != nil || len(s.applied) != 1 {
		t.Fatalf("settle over the on form: %v %v", changed, err)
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
	// The on form is never left on disk after its reload failed or is not
	// known: the next reload or a reboot would put it in force unwatched.
	onDisk := func() mailSearchFileState {
		content, err := os.ReadFile(mailSearchDropInPath)
		return classifyMailSearchFile(content, err == nil)
	}
	if got := onDisk(); got != mailSearchFileOff {
		t.Fatalf("after an unknown reload of the on form the file is %s", got)
	}
	failedOnce := false
	s.reload = func() (string, error) {
		if failedOnce {
			return "reloaded", nil
		}
		failedOnce = true
		return "", &mailServiceError{service: "dovecot", stage: mailServiceStageReload, detail: "failed"}
	}
	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeReloadFailed ||
		!strings.Contains(err.Error(), "wrote the off settings back and the mail store reloaded them") || onDisk() != mailSearchFileOff {
		t.Fatalf("reload of the on form failed: %v, file %s", err, onDisk())
	}
	s.reload = func() (string, error) {
		return "", &mailServiceError{service: "dovecot", stage: mailServiceStageReload, detail: "failed"}
	}
	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeReloadFailed ||
		!strings.Contains(err.Error(), "next reload or start uses them") || onDisk() != mailSearchFileOff {
		t.Fatalf("both reloads failed: %v, file %s", err, onDisk())
	}
	// Writing the off form back refused too: the on form stays and the words
	// say so (the panel's one-minute look goes by what the server holds).
	writes := 0
	mailSearchApplyConf = func(path, content string) error {
		writes++
		if writes > 1 {
			return errors.New("disk full")
		}
		return os.WriteFile(path, []byte(content), 0o644)
	}
	if _, _, err := search.apply(ctx, true); mailSearchFailureOf(err, "").code != transport.MailSearchCodeReloadFailed ||
		!strings.Contains(err.Error(), "aside") || onDisk() != mailSearchFileOn {
		t.Fatalf("off could not be written back: %v, file %s", err, onDisk())
	}
	mailSearchApplyConf = func(path, content string) error { return os.WriteFile(path, []byte(content), 0o644) }
	if _, _, err := search.apply(ctx, false); mailSearchFailureOf(err, "").code != transport.MailSearchCodeReloadFailed || onDisk() != mailSearchFileOff {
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

func TestMailSearchMailboxCommandIsBoundedAndCarriesItsOwnSettings(t *testing.T) {
	oldExists, oldBase, oldConf, oldDir := mailSearchFileExists, mailSearchDoveadmBase, mailStoreDovecotConf, mailSearchPrivateDir
	t.Cleanup(func() {
		mailSearchFileExists, mailSearchDoveadmBase, mailStoreDovecotConf, mailSearchPrivateDir = oldExists, oldBase, oldConf, oldDir
	})
	dir := t.TempDir()
	mailStoreDovecotConf = filepath.Join(dir, "dovecot.conf")
	if err := os.WriteFile(mailStoreDovecotConf, []byte("## Dovecot configuration file\n\ndovecot_config_version = 2.4.0\n!include conf.d/*.conf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	private := filepath.Join(dir, "state", "mail-search")
	mailSearchPrivateDir = func() string { return private }
	mailSearchFileExists = func(string) bool { return true }
	mailSearchDoveadmBase = []string{"/usr/bin/doveadm"}
	index, err := dovecot24Search{}.mailboxCommand("box@example.test", false)
	settings := filepath.Join(private, mailSearchPrivateName)
	want := []string{"/usr/bin/nice", "-n", "19", "/usr/bin/ionice", "-c", "3", "/usr/bin/prlimit", "--as=536870912",
		"/usr/bin/doveadm", "-c", settings, "index", "-u", "box@example.test", "*"}
	if err != nil || !slices.Equal(index, want) {
		t.Fatalf("index: %q %v", index, err)
	}
	// The private settings: the server's version line first, the server's
	// own settings whole, then the on block; root only.
	content, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(content), "dovecot_config_version = 2.4.0\n") ||
		!strings.Contains(string(content), "\n!include "+mailStoreDovecotConf+"\n") ||
		!strings.Contains(string(content), mailSearchOnSettings(mailSearchTurkish())) ||
		strings.Index(string(content), "!include") > strings.Index(string(content), "fts_flatcurve = yes") {
		t.Fatalf("private settings:\n%s", content)
	}
	if info, err := os.Stat(settings); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("private settings mode: %v %v", info.Mode(), err)
	}
	remove, err := dovecot24Search{}.mailboxCommand("box@example.test", true)
	if err != nil || !slices.Equal(remove[8:], []string{"/usr/bin/doveadm", "-c", settings, "fts", "flatcurve", "remove", "-u", "box@example.test", "*"}) {
		t.Fatalf("remove: %q %v", remove, err)
	}
	mailSearchFileExists = func(string) bool { return false }
	if got, _ := (dovecot24Search{}).mailboxCommand("box@example.test", false); got[0] != "/usr/bin/doveadm" {
		t.Fatalf("without the helpers: %q", got)
	}
	// A main settings file without its version line: nothing runs.
	if err := os.WriteFile(mailStoreDovecotConf, []byte("!include conf.d/*.conf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := (dovecot24Search{}).mailboxCommand("box@example.test", false); mailSearchFailureOf(err, "").code != transport.MailSearchCodeIndexFailed {
		t.Fatalf("no version line: %v", err)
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
	managed  bool
	cmdErr   error
	unknown  bool
	free     func() (int64, error)
	commands [][]string
	mu       sync.Mutex
}

func (f *fakeMailSearcher) status(context.Context) transport.MailSearchStatus {
	return transport.MailSearchStatus{State: f.state, PackageInstalled: true, Managed: f.managed}
}
func (f *fakeMailSearcher) ensurePackage(context.Context) (bool, error) { return false, nil }
func (f *fakeMailSearcher) apply(context.Context, bool) (bool, []string, error) {
	return false, nil, nil
}
func (f *fakeMailSearcher) settleOff(context.Context) (bool, []string, error) { return false, nil, nil }
func (f *fakeMailSearcher) mailboxUsable(context.Context, string) error {
	if f.unknown {
		return mailSearchFail(transport.MailSearchCodeMailboxUnknown, "the mail store does not know this mailbox")
	}
	return nil
}
func (f *fakeMailSearcher) freeBytes(context.Context, string) (int64, error) { return f.free() }
func (f *fakeMailSearcher) mailboxCommand(address string, remove bool) ([]string, error) {
	if f.cmdErr != nil {
		return nil, f.cmdErr
	}
	command := []string{"index", address}
	if remove {
		command[0] = "remove"
	}
	f.mu.Lock()
	f.commands = append(f.commands, command)
	f.mu.Unlock()
	return command, nil
}

func useFakeMailSearcher(t *testing.T) *fakeMailSearcher {
	t.Helper()
	fake := &fakeMailSearcher{state: transport.MailSearchOn, managed: true, free: func() (int64, error) { return 50 << 30, nil }}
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
	// Index first: a mailbox is indexed while the server's settings still
	// say off, with the command's own settings.
	fake.state = transport.MailSearchOff
	if resp := runMailSearchBox(t, false); !resp.Done {
		t.Fatalf("indexing under off: %+v", resp)
	}
	if resp := runMailSearchBox(t, true); !resp.Done {
		t.Fatalf("a removal after the index was turned off: %+v", resp)
	}
	// Settings that are not CelikPanel's own decide for themselves.
	fake.managed = false
	for _, remove := range []bool{false, true} {
		if resp := runMailSearchBox(t, remove); resp.Code != transport.MailSearchCodeNotManaged || resp.Class != transport.MailSearchPrerequisite {
			t.Fatalf("not managed, remove=%v: %+v", remove, resp)
		}
	}
	fake.managed = true
	fake.cmdErr = mailSearchFail(transport.MailSearchCodeIndexFailed, "no version line")
	if resp := runMailSearchBox(t, false); resp.Code != transport.MailSearchCodeIndexFailed {
		t.Fatalf("command not prepared: %+v", resp)
	}
	fake.cmdErr = nil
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
	// The status says a run is going (the Panel's guard sends Stop again
	// while its row says the pass waits).
	var status transport.MailSearchStatus
	if err := (&Agent{}).MailSearchStatusV1(&transport.Empty{}, &status); err != nil || !status.Running {
		t.Fatalf("status during a run: %v %+v", err, status)
	}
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
	var finished bool
	var mu sync.Mutex
	fake.free = func() (int64, error) {
		mu.Lock()
		defer mu.Unlock()
		if finished {
			t.Error("the disk watch of a finished run still looked")
		}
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
	// A run that ends any other way also ends its watch before it answers:
	// nothing of a finished run reads or writes later.
	mu.Lock()
	calls = -1 << 30
	mu.Unlock()
	for _, run := range []func(context.Context, []string) (string, error){
		func(context.Context, []string) (string, error) { time.Sleep(30 * time.Millisecond); return "", nil },
		func(context.Context, []string) (string, error) {
			time.Sleep(30 * time.Millisecond)
			return "x", errors.New("exit status 75")
		},
	} {
		mailSearchExec = run
		runMailSearchBox(t, false)
		mu.Lock()
		finished = true
		mu.Unlock()
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		finished = false
		mu.Unlock()
	}
}

func TestMailSearchMailboxRefusesAnAddressThatIsNotCanonical(t *testing.T) {
	fake := useFakeMailSearcher(t)
	for _, address := range []string{"", "Box@Example.test", "box@example.test\n", "-o x@example.test"} {
		// A coded answer: the Panel counts the mailbox and goes on.
		var resp transport.MailSearchMailboxResponse
		if err := (&Agent{}).MailSearchMailboxV1(&transport.MailSearchMailboxRequest{Address: address}, &resp); err != nil ||
			resp.Done || resp.Code != transport.MailSearchCodeMailboxUnknown || resp.Class != transport.MailSearchPrerequisite {
			t.Fatalf("%q: %v %+v", address, err, resp)
		}
	}
	if len(fake.commands) != 0 {
		t.Fatalf("a command ran: %v", fake.commands)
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
