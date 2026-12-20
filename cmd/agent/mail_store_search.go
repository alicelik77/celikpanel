package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The mail store's one place (D-056) for the search index of messages' text,
// beside its place for copying mail in (mail_store_copy.go): only here is it
// known which program keeps the mailboxes, which package holds its index,
// which native settings turn the index on and which commands index or empty
// one mailbox. The search RPCs (mail_search_rpc.go), the Panel and the screen
// never name the program. A second mail store pays only its own half: a
// mailStoreSearcher of its own and a line in installedMailStoreSearcher.
//
// Today: Dovecot 2.4's own index, "flatcurve" (Xapian), measured on Debian 13
// with Dovecot 2.4.1 and the distribution's package dovecot-flatcurve on
// 21 Dec 2026 (numbers in the pull request). Dovecot 2.3 is not offered, as
// for the copy: the screen says the mail store cannot do it yet.
//
// Facts this file is built on (measured):
//
//   - Installing dovecot-flatcurve also installs the distribution's own
//     /etc/dovecot/conf.d/90-fts-flatcurve.conf, which turns the index on at
//     once, with substring search. CelikPanel never edits that file (ucf owns
//     it); its own 95-celikpanel-search.conf is read after it and decides:
//     on with CelikPanel's limits, or both plugins off.
//   - Removing the package keeps that file (ucf removes it only on purge), so
//     Dovecot would name a plugin that is gone and refuse to start. Turning
//     the index off therefore keeps the package; only the index files go.
//   - Messages Postfix delivers straight into the maildir are not indexed when
//     they arrive; fts_search_add_missing indexes them at the next search
//     (three new messages: 0.35 s), and the Panel's pass looks again later.
//   - The index lives in each folder of the mailbox (fts-flatcurve/), is not
//     counted by the mailbox size limit (the "count" quota counts messages),
//     and goes with the mailbox when the mailbox is deleted.
//
// Posta deposunun ileti içinde arama için tek yeri: hangi programın kutuları
// tuttuğu, dizinin paketi, ayarları ve komutları yalnız burada bilinir.

// mailStoreSearcher is what the search index needs from the mail store.
type mailStoreSearcher interface {
	// status reads what the server holds now (read only, quick: no package
	// manager is asked).
	status(ctx context.Context) transport.MailSearchStatus
	// ensurePackage installs the index's package when it is missing.
	ensurePackage(ctx context.Context) (changed bool, err error)
	// apply writes the mail store's settings for on or off, validated by the
	// mail store itself, and reloads it.
	apply(ctx context.Context, enabled bool) (changed bool, steps []string, err error)
	// mailboxUsable: the mail store knows the mailbox.
	mailboxUsable(ctx context.Context, address string) error
	// freeBytes is the space left where the mailbox keeps its mail.
	freeBytes(ctx context.Context, address string) (int64, error)
	// mailboxCommand indexes one mailbox's mail, or with remove deletes its
	// index (no message is touched). No shell; no secret in it.
	mailboxCommand(address string, remove bool) []string
}

// mailSearchFailure is a refusal with its reason code.
type mailSearchFailure struct {
	code, detail string
}

func (f *mailSearchFailure) Error() string { return f.detail }

func mailSearchFail(code, detail string) *mailSearchFailure {
	return &mailSearchFailure{code: code, detail: detail}
}

// mailSearchFailureOf turns any error into a coded failure.
func mailSearchFailureOf(err error, fallback string) *mailSearchFailure {
	var f *mailSearchFailure
	if errors.As(err, &f) {
		return f
	}
	return mailSearchFail(fallback, boundedNativeDetail(err.Error()))
}

// Seams for tests.
var (
	mailSearchDropInPath = dovecotConfDirPath + "/95-celikpanel-search.conf"
	mailSearchModules    = []string{
		"/usr/lib/dovecot/modules/lib21_fts_flatcurve_plugin.so",
		"/usr/lib64/dovecot/modules/lib21_fts_flatcurve_plugin.so",
	}
	mailSearchFileExists = func(path string) bool {
		info, err := os.Stat(path)
		return err == nil && info.Mode().IsRegular()
	}
	mailSearchVersion   = func() (string, error) { return dovecotVersionText(runMailTLSCommand) }
	mailSearchPlugins   = func() ([]byte, error) { return runMailTLSCommand("doveconf", "-h", "mail_plugins") }
	mailSearchApplyConf = applyDovecotConf
	mailSearchReload    = func(ctx context.Context) (string, error) {
		return applyDovecotVerified(mailServiceLeaseRunner(ctx), mailServiceReload)
	}
	mailSearchPkgFamily  = detectPkgFamily
	mailSearchAptFacts   = aptMailSearchPackageFacts
	mailSearchAptInstall = func(ctx context.Context, version string) error {
		_, err := installPackagesAtVersionContext(ctx, []string{mailSearchAptPackage}, version)
		return err
	}
	// mailSearchDoveadmBase is what every doveadm call starts with (a test
	// adds "-c <its settings>").
	mailSearchDoveadmBase = []string{mailStoreDoveadm}
	// mailSearchLanguageFiles: Turkish is added only when this build of the
	// mail store has its stop words and the language guesser's data.
	mailSearchTurkishStopwords = "/usr/share/dovecot/stopwords/stopwords_tr.txt"
	mailSearchTextcatConfig    = "/usr/share/libexttextcat/fpdb.conf"
)

const (
	// mailSearchAptPackage is Debian's and Ubuntu's package of the index,
	// built from the same source as dovecot-core and depending on exactly its
	// version (measured: Depends dovecot-core (= 1:2.4.1+dfsg1-6+deb13u7)).
	mailSearchAptPackage = "dovecot-flatcurve"
	mailSearchAptCore    = "dovecot-core"
	mailSearchHeader     = "# Managed by CelikPanel: search inside messages. sha256="
	// mailSearchMemoryLimit bounds the address space of one indexing run:
	// measured peak 30 MiB resident on 20,000 messages, and the same run
	// passed under a 512 MiB limit.
	mailSearchMemoryLimit = 1 << 30
)

// installedMailStoreSearcher is the searcher of the mail store installed
// here, or the reason there is none (mailStoreSearcherForFunc is its seam).
func mailStoreSearcherFor() (mailStoreSearcher, error) { return mailStoreSearcherForFunc() }

var mailStoreSearcherForFunc = installedMailStoreSearcher

func installedMailStoreSearcher() (mailStoreSearcher, error) {
	if !mailStoreHasDovecot() {
		return nil, mailSearchFail(transport.MailSearchCodeNoMailStore, "this server keeps no mailboxes CelikPanel manages")
	}
	is24, err := mailStoreIs24()
	if err != nil {
		return nil, mailSearchFail(transport.MailSearchCodeUnreadable, "the version of this server's mail store could not be read")
	}
	if !is24 {
		return nil, mailSearchFail(transport.MailSearchCodeOldMailStore,
			"this server's mail store (Dovecot 2.3) cannot keep this search index yet; Dovecot 2.4 can")
	}
	return dovecot24Search{}, nil
}

type dovecot24Search struct{}

// dovecotVersionText is "Dovecot 2.4.1" for the administrator.
func dovecotVersionText(run mailTLSCommandRunner) (string, error) {
	out, err := run("dovecot", "--version")
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return "", errors.New("no version")
	}
	return "Dovecot " + fields[0], nil
}

func (dovecot24Search) moduleInstalled() bool {
	for _, path := range mailSearchModules {
		if mailSearchFileExists(path) {
			return true
		}
	}
	return false
}

// mailSearchSettings renders CelikPanel's settings for on or off. The first
// line carries the SHA-256 of the rest, so an administrator's edit is told
// from CelikPanel's own text (as 99-celikpanel.conf).
func mailSearchSettings(enabled, turkish bool) string {
	body := mailSearchBody(enabled, turkish)
	sum := sha256.Sum256([]byte(body))
	return mailSearchHeader + hex.EncodeToString(sum[:]) + "\n" + body
}

const mailSearchPreamble = `# Search inside messages: the mail store keeps an index of the text of every
# message, so a search in a large mailbox is fast in every mail program and in
# webmail. CelikPanel rewrites this file only while it is exactly as CelikPanel
# wrote it; once you edit it, CelikPanel keeps your version and says so. Your
# own settings belong in /etc/dovecot/local.conf. Dovecot runs from this file
# with or without CelikPanel.
`

func mailSearchBody(enabled, turkish bool) string {
	if !enabled {
		// Read after the distribution's 90-fts-flatcurve.conf, which turns
		// the index on by itself: both plugins off (measured: with only fts
		// off Dovecot refuses to load fts_flatcurve).
		return mailSearchPreamble + `# Search inside messages is off: searches read the messages themselves.
mail_plugins {
  fts = no
  fts_flatcurve = no
}
`
	}
	var text strings.Builder
	text.WriteString(mailSearchPreamble)
	text.WriteString(`mail_plugins {
  fts = yes
  fts_flatcurve = yes
}
# New mail saved through Dovecot is indexed at once; mail Postfix delivers
# straight into the maildir is indexed at the next search.
fts_autoindex = yes
fts_autoindex_max_recent_msgs = 999
fts_search_add_missing = yes
# The text of a message is read up to 20 MB; attachments are not decoded
# (no PDF or office file is read), only text parts are indexed.
fts_message_max_size = 20M
fts_decoder_driver =
language_tokenizers = generic email-address
language_tokenizer_generic_algorithm = simple
`)
	if turkish {
		text.WriteString("textcat_config_path = " + mailSearchTextcatConfig + "\n")
	}
	text.WriteString(`language en {
  default = yes
  filters = lowercase snowball english-possessive stopwords
}
`)
	if turkish {
		text.WriteString(`language tr {
  filters = normalizer-icu snowball stopwords
}
`)
	}
	text.WriteString(`# Whole words and their beginnings are found; parts inside a word are not
# (substring search makes the index several times larger).
fts flatcurve {
  substring_search = no
}
# One mailbox is indexed at a time, in a bounded process, so one mailbox
# cannot slow the others down.
service indexer-worker {
  process_limit = 1
  vsz_limit = 512M
}
`)
	return text.String()
}

// mailSearchTurkish: this build can index Turkish (stop words and the
// language guesser's data are present).
func mailSearchTurkish() bool {
	return mailSearchFileExists(mailSearchTurkishStopwords) && mailSearchFileExists(mailSearchTextcatConfig)
}

// mailSearchFileState is whose the settings file is and what it says.
type mailSearchFileState string

const (
	mailSearchFileAbsent mailSearchFileState = "absent"
	mailSearchFileOn     mailSearchFileState = "on"
	mailSearchFileOff    mailSearchFileState = "off"
	mailSearchFileEdited mailSearchFileState = "edited"
)

func classifyMailSearchFile(content []byte, exists bool) mailSearchFileState {
	if !exists {
		return mailSearchFileAbsent
	}
	first, body, ok := bytes.Cut(content, []byte("\n"))
	if !ok || !bytes.HasPrefix(first, []byte(mailSearchHeader)) {
		return mailSearchFileEdited
	}
	sum := sha256.Sum256(body)
	if string(bytes.TrimPrefix(first, []byte(mailSearchHeader))) != hex.EncodeToString(sum[:]) {
		return mailSearchFileEdited
	}
	if bytes.Contains(body, []byte("\n  fts_flatcurve = yes\n")) {
		return mailSearchFileOn
	}
	return mailSearchFileOff
}

// mailSearchPluginsOn reads `doveconf -h mail_plugins` (one "name = yes|no"
// per line in 2.4): the index is used when both plugins are yes.
func mailSearchPluginsOn(out []byte) bool {
	plugins := map[string]bool{}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		name, value, ok := strings.Cut(scanner.Text(), "=")
		if ok {
			plugins[strings.TrimSpace(name)] = strings.TrimSpace(value) == "yes"
		}
	}
	return plugins["fts"] && plugins["fts_flatcurve"]
}

const mailSearchEditedDetail = "/etc/dovecot/conf.d/95-celikpanel-search.conf was changed outside CelikPanel, so CelikPanel keeps it and changes nothing; searching works as that file says. " +
	"The server administrator either keeps it or moves it aside (for example `sudo mv /etc/dovecot/conf.d/95-celikpanel-search.conf /root/`) and turns the setting on or off here again."

func (s dovecot24Search) status(ctx context.Context) transport.MailSearchStatus {
	status := transport.MailSearchStatus{PackageInstalled: s.moduleInstalled()}
	if name, err := mailSearchVersion(); err == nil {
		status.Store = name
	}
	snapshot, err := snapshotMailFile(mailSearchDropInPath)
	if err != nil {
		status.State, status.Code = transport.MailSearchUnknown, transport.MailSearchCodeUnreadable
		status.Detail = "the settings file could not be read: " + boundedNativeDetail(err.Error())
		return status
	}
	file := classifyMailSearchFile(snapshot.content, snapshot.exists)
	if file == mailSearchFileEdited {
		status.State, status.Code, status.Detail = transport.MailSearchEdited, transport.MailSearchCodeEdited, mailSearchEditedDetail
		return status
	}
	used := false
	if status.PackageInstalled {
		out, err := mailSearchPlugins()
		if err != nil {
			status.State, status.Code = transport.MailSearchUnknown, transport.MailSearchCodeUnreadable
			status.Detail = "the mail store's settings could not be read: " + boundedNativeDetail(dovecotFirstError(string(out)))
			return status
		}
		used = mailSearchPluginsOn(out)
	}
	switch {
	case used && file == mailSearchFileOn:
		status.State = transport.MailSearchOn
	case used:
		status.State = transport.MailSearchOutside
		status.Detail = "the mail store searches from an index by settings CelikPanel did not write (for example /etc/dovecot/conf.d/90-fts-flatcurve.conf from its package)"
	case file == mailSearchFileOn:
		status.State = transport.MailSearchOutside
		status.Detail = "CelikPanel's settings turn the index on, but other settings read after them turn it off (for example /etc/dovecot/local.conf)"
	default:
		status.State = transport.MailSearchOff
	}
	return status
}

// aptMailSearchFacts are what the package decision reads.
type aptMailSearchFacts struct {
	core      string // dovecot-core's installed version
	candidate string // the package's candidate ("" when the distribution offers none)
}

// mailSearchPackageDecision: install the package at the mail store's own
// version, or the reason not to. Installing it at any other version would
// upgrade or downgrade the mail store itself as a side effect.
func mailSearchPackageDecision(facts aptMailSearchFacts) (string, *mailSearchFailure) {
	switch {
	case facts.core == "":
		return "", mailSearchFail(transport.MailSearchCodeNoMailStore, "the mail store's package is not installed through the package manager")
	case facts.candidate == "":
		return "", mailSearchFail(transport.MailSearchCodeNoPackage,
			"this distribution's package sources offer no "+mailSearchAptPackage+" package; nothing was changed")
	case facts.candidate != facts.core:
		return "", mailSearchFail(transport.MailSearchCodeUpdateFirst,
			"the package sources offer "+mailSearchAptPackage+" "+facts.candidate+" while the mail store is "+facts.core+
				"; installing it would change the mail store too, so nothing was changed. Install the server's pending updates first, then turn it on again")
	}
	return facts.core, nil
}

func aptMailSearchPackageFacts(ctx context.Context) (aptMailSearchFacts, error) {
	profile, err := verifiedHostProfile("apt")
	if err != nil {
		return aptMailSearchFacts{}, err
	}
	dpkg, err := executableForProfile(profile, "apt", "dpkg-query")
	if err != nil {
		return aptMailSearchFacts{}, err
	}
	aptGet, err := executableForProfile(profile, "apt", "apt-get")
	if err != nil {
		return aptMailSearchFacts{}, err
	}
	aptCache, err := executableForProfile(profile, "apt", "apt-cache")
	if err != nil {
		return aptMailSearchFacts{}, err
	}
	var facts aptMailSearchFacts
	command := serviceMutationCommand(ctx, dpkg, "-W", "-f", "${Status}\t${Version}", "--", mailSearchAptCore)
	command.Env = bindSafeAPTCommandEnvironment()
	if out, err := command.CombinedOutputLimited(64 << 10); err == nil {
		if version, ok := strings.CutPrefix(string(out), "install ok installed\t"); ok && validDebianVersion(version) {
			facts.core = version
		}
	}
	packageOperationMu.Lock()
	defer packageOperationMu.Unlock()
	refreshAptListsIfStaleWithExecutable(ctx, time.Hour, aptGet)
	candidate, err := aptInstallCandidateWithExecutable(ctx, aptCache, mailSearchAptPackage)
	if err != nil {
		return facts, err
	}
	facts.candidate = candidate
	return facts, nil
}

func (s dovecot24Search) ensurePackage(ctx context.Context) (bool, error) {
	if s.moduleInstalled() {
		return false, nil
	}
	if family := mailSearchPkgFamily(); family != "apt" {
		return false, mailSearchFail(transport.MailSearchCodeNoPackage,
			"CelikPanel installs the search index's package on Debian and Ubuntu only; this system's mail store has no index module and nothing was changed")
	}
	facts, err := mailSearchAptFacts(ctx)
	if err != nil {
		return false, mailSearchFail(transport.MailSearchCodeInstallFailed, "the package manager could not be asked: "+boundedNativeDetail(err.Error()))
	}
	version, refusal := mailSearchPackageDecision(facts)
	if refusal != nil {
		return false, refusal
	}
	if err := mailSearchAptInstall(ctx, version); err != nil {
		if strings.Contains(err.Error(), "not the required version") {
			return false, mailSearchFail(transport.MailSearchCodeUpdateFirst,
				"after refreshing the package lists the package sources offer another version than the mail store's; nothing was installed. Install the server's pending updates first, then turn it on again")
		}
		return false, mailSearchFail(transport.MailSearchCodeInstallFailed, "the package could not be installed: "+boundedNativeDetail(err.Error()))
	}
	if !s.moduleInstalled() {
		return true, mailSearchFail(transport.MailSearchCodeInstallFailed, "the package was installed but its module is not where the mail store reads it")
	}
	return true, nil
}

func (s dovecot24Search) apply(ctx context.Context, enabled bool) (bool, []string, error) {
	path := mailSearchDropInPath
	snapshot, err := snapshotMailFile(path)
	if err != nil {
		return false, nil, mailSearchFail(transport.MailSearchCodeUnreadable, "the settings file could not be read: "+boundedNativeDetail(err.Error()))
	}
	file := classifyMailSearchFile(snapshot.content, snapshot.exists)
	if file == mailSearchFileEdited {
		return false, nil, mailSearchFail(transport.MailSearchCodeEdited, mailSearchEditedDetail)
	}
	module := s.moduleInstalled()
	if enabled && !module {
		return false, nil, mailSearchFail(transport.MailSearchCodeNoPackage, "the search index's package is not installed; nothing was changed")
	}
	if !enabled && file == mailSearchFileAbsent {
		// CelikPanel never turned it on here: there is nothing of its own to
		// turn off, and settings made outside CelikPanel stay theirs.
		return false, nil, nil
	}
	want := mailSearchSettings(enabled, mailSearchTurkish())
	if snapshot.exists && bytes.Equal(snapshot.content, []byte(want)) {
		return false, nil, nil
	}
	if err := mailSearchApplyConf(path, want); err != nil {
		// applyDovecotConf put the previous file back.
		return false, nil, mailSearchFail(transport.MailSearchCodeRefused,
			"the mail store refused the settings, so the previous file was put back and mail works as before: "+boundedNativeDetail(err.Error()))
	}
	steps := []string{"the mail store's settings say " + map[bool]string{true: "on", false: "off"}[enabled] + " (" + path + ")"}
	state, err := mailSearchReload(ctx)
	if err != nil {
		var serviceErr *mailServiceError
		if errors.As(err, &serviceErr) && serviceErr.unknown {
			return true, steps, mailSearchFail(transport.MailSearchCodeReloadUnknown,
				"the settings are written and checked, but whether the mail store reloaded them is not known; the server administrator runs `sudo systemctl reload dovecot`")
		}
		return true, steps, mailSearchFail(transport.MailSearchCodeReloadFailed,
			"the settings are written and checked, but the mail store did not reload them ("+boundedNativeDetail(err.Error())+"); the server administrator runs `sudo systemctl reload dovecot` and reads `journalctl -u dovecot`")
	}
	if state == mailServiceNotRunning {
		steps = append(steps, "the mail store is stopped and reads them when it starts")
	} else {
		steps = append(steps, "the mail store reloaded them")
	}
	return true, steps, nil
}

func (dovecot24Search) mailboxUsable(ctx context.Context, address string) error {
	_, err := dovecot24Copier{}.mailboxUID(ctx, address)
	if err != nil {
		return mailSearchFail(transport.MailSearchCodeMailboxUnknown, "the mail store does not know this mailbox")
	}
	return nil
}

func (dovecot24Search) freeBytes(ctx context.Context, address string) (int64, error) {
	return dovecot24Copier{}.freeBytes(ctx, address)
}

// mailboxCommand: the lowest CPU and disk priority (nice 19, ionice idle) and
// a bounded address space, as the Agent's other long readers (disk usage,
// malware scan). The removal loads the two plugins for its one command, so
// it also works after the settings say off (measured).
func (dovecot24Search) mailboxCommand(address string, remove bool) []string {
	var args []string
	if mailSearchFileExists("/usr/bin/nice") {
		args = append(args, "/usr/bin/nice", "-n", "19")
	}
	if mailSearchFileExists("/usr/bin/ionice") {
		args = append(args, "/usr/bin/ionice", "-c", "3")
	}
	if mailSearchFileExists("/usr/bin/prlimit") {
		args = append(args, "/usr/bin/prlimit", "--as="+strconv.Itoa(mailSearchMemoryLimit))
	}
	args = append(args, mailSearchDoveadmBase...)
	if remove {
		return append(args, "-o", "mail_plugins/fts=yes", "-o", "mail_plugins/fts_flatcurve=yes",
			"fts", "flatcurve", "remove", "-u", address, "*")
	}
	return append(args, "index", "-u", address, "*")
}

// mailSearchExec runs one mailbox's command without a shell. On cancel it is
// asked to stop (SIGTERM) and killed after a grace time; it dies with the
// Agent. It returns the last line of its error output.
var mailSearchExec = func(ctx context.Context, args []string) (string, error) {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = mailStoreEnv
	cmd.SysProcAttr = mailCopyProcAttr()
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = mailCopyStopGrace
	var stderr strings.Builder
	cmd.Stderr = &limitedWriter{w: &stderr, left: 64 << 10}
	err := cmd.Run()
	return lastMailSearchLine(stderr.String()), err
}

// lastMailSearchLine is the last line of the tool's error output that is not
// an "Info:" line, bounded.
func lastMailSearchLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line != "" && !strings.Contains(line, ": Info: ") {
			return boundedNativeDetail(line)
		}
	}
	return ""
}
