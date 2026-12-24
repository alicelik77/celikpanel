package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Mail scanned for viruses (23 Dec 2026).
//
// This file is the antivirus role's ONE place on the mail side (D-056): it
// says when mail passes an antivirus, puts it into Postfix's filter chain,
// takes it out again, and reads what is true now. What one program needs (its
// bridge, its settings, its units) is that program's own half; ClamAV's is
// mail_virus_clamav.go. A second program writes its half and is named here.
//
// Two entries, because one refusal does not suit all mail:
//
//   - `smtp` stands on everything that arrives over SMTP: mail from outside
//     and mail of signed-in senders (587, 465). A virus is refused at the
//     door (550), so the sending server or the sender's own program says so.
//     Nobody receives a bounce for a forged sender.
//   - `local` stands on mail made on this server without SMTP, through the
//     sendmail command: the system's own notices and cron, and a site's
//     mail() only where the owner lets sites send without a password (D-046
//     refuses it before it becomes a message). There is no door to refuse a
//     virus at: Postfix would answer a refusal with a bounce to whatever
//     sender the script claimed. The message is dropped, with a line in the
//     mail log that the delivery lookup shows.
//
// Mail never stops because of the antivirus. The bridge waits at most ten
// seconds for it and then lets the message pass; a bridge that is gone is
// passed by Postfix's own milter_default_action = accept, which the chain
// writes. The bridge and its files keep working without CelikPanel (D-022).
//
// A scan its owner switched off by hand stays off (D-022). There is no record
// of its own for that: what stands on the server says it, see
// mailVirusSwitchedOff.
//
// Postaların virüse karşı taranması. Bu dosya antivirüs görevinin posta
// tarafındaki TEK yeridir; bir programın gerektirdiği her şey o programın
// kendi yarısındadır (ClamAV: mail_virus_clamav.go). SMTP ile gelen virüs
// kapıda reddedilir; sunucunun kendi ürettiği postadaki virüs düşürülür ve
// günlüğe yazılır. Posta, antivirüs yüzünden hiçbir zaman durmaz.
const (
	mailVirusName        = "celikpanel-virus-scan"
	mailVirusUnitFile    = mailVirusName + "@.service"
	mailVirusSMTPUnit    = mailVirusName + "@smtp.service"
	mailVirusLocalUnit   = mailVirusName + "@local.service"
	mailVirusSMTPMilter  = "unix:" + mailVirusName + "/smtp.sock"
	mailVirusLocalMilter = "unix:" + mailVirusName + "/local.sock"

	// mailVirusFileHeader seals every file written here: the digest of the
	// rest. A file the owner changed is kept and never removed.
	mailVirusFileHeader = "# Managed by CelikPanel: scans mail for viruses. sha256="
)

var (
	mailVirusUnitDir = "/etc/systemd/system"
	mailVirusConfDir = "/etc/" + mailVirusName

	mailVirusWriteConfig = secureWriteConfig
	mailVirusProgramHere = func(name string) bool {
		_, err := exec.LookPath(name)
		return err == nil
	}
)

// mailVirusFile is one file the panel writes for the role. header is another
// first line than the mail scan's (virus_door.go).
type mailVirusFile struct {
	path   string
	body   string
	header string
	// closed: only root may read it, and a folder made for it.
	closed bool
}

func (f mailVirusFile) head() string {
	if f.header != "" {
		return f.header
	}
	return mailVirusFileHeader
}

func (f mailVirusFile) content() string {
	sum := sha256.Sum256([]byte(f.body))
	return f.head() + hex.EncodeToString(sum[:]) + "\n" + f.body
}

// panelVirusMilters are the two entries the chain composes on this host, both
// empty when no antivirus can be asked. A variable so the chain can be tested
// without the host's units.
var panelVirusMilters = func() (smtp, local string) {
	if !clamAVMailBridgeReady() {
		return "", ""
	}
	return mailVirusSMTPMilter, mailVirusLocalMilter
}

// prepareMailVirusScan makes this host's antivirus, if there is one, ready to
// be asked, before the chain is composed. It returns a note and never fails
// the caller: whatever stops it, mail flows as before and the mail page says
// what is missing. Without an antivirus it takes away what is left of one.
func prepareMailVirusScan(run postconfRunner) string {
	switch present, known := clamAVPresent(); {
	case !known:
		return "whether an antivirus is installed could not be read; its connection to mail was left as it is"
	case !present:
		return removeMailVirusFiles(run)
	}
	smtpd, smtpErr := readMilterList(run, "smtpd_milters")
	other, otherErr := readMilterList(run, "non_smtpd_milters")
	if err := errors.Join(smtpErr, otherErr); err != nil {
		return "mail is not connected to the antivirus: " + err.Error()
	}
	if mailVirusListsOwners(smtpd, other) {
		// The owner composes the chain; the packaged bridge may be his.
		return ""
	}
	units, err := readMailVirusUnits(run)
	if err != nil {
		return "whether the mail virus scan is switched on could not be read; it was left as it is: " + err.Error()
	}
	if mailVirusSwitchedOff(units) {
		return "mail is not scanned for viruses: the scan was switched off on this server by hand, and it was left off"
	}
	return prepareClamAVMailBridge(run)
}

// mailVirusSwitchedOff: the owner switched the scan off by hand. Either he
// masked one of the two units, which CelikPanel never does, or the scan was
// connected once (clamAVMailConnected) and now a unit is disabled or the
// bridge's package is gone. A connect of CelikPanel's own that did not finish
// was never connected in this sense, so the next start finishes it.
func mailVirusSwitchedOff(units map[string]mailVirusUnit) bool {
	disabled := false
	for _, name := range []string{mailVirusSMTPUnit, mailVirusLocalUnit} {
		if strings.HasPrefix(units[name].file, "masked") {
			return true
		}
		disabled = disabled || units[name].file == "disabled"
	}
	return clamAVMailConnected() && (disabled || !mailVirusProgramHere(clamAVBridgeProgram))
}

// switchMailVirusScanOn undoes the owner's switching off, because a person
// asked for it: Connect on the mail page, which is an install of the antivirus.
// The wiring that follows connects mail as the first time. The sign of a
// finished connect goes first, so a stop halfway is finished at the next start.
func switchMailVirusScanOn(run postconfRunner) string {
	units, err := readMailVirusUnits(run)
	if err != nil {
		return "whether the mail virus scan is switched off could not be read: " + err.Error()
	}
	if !mailVirusSwitchedOff(units) {
		return ""
	}
	removeOwnMailVirusFile(clamAVDropIn().path)
	var notes []string
	do := func(args ...string) {
		if out, err := run("systemctl", args...); err != nil {
			notes = append(notes, "the mail virus scan was not switched on: "+firstLine(string(out)))
		}
	}
	for _, name := range []string{mailVirusSMTPUnit, mailVirusLocalUnit} {
		switch units[name].file {
		case "masked":
			do("unmask", name)
		case "masked-runtime":
			do("unmask", "--runtime", name)
		}
	}
	if _, err := os.Lstat(mailVirusUnitPath()); err == nil {
		do("enable", mailVirusSMTPUnit, mailVirusLocalUnit)
	}
	return joinNotes(notes...)
}

func switchMailVirusScanOnAfterInstall(ctx context.Context) string {
	if _, err := mailServerBinaryLookup("postconf"); err != nil {
		return ""
	}
	mailMutex.Lock()
	defer mailMutex.Unlock()
	return switchMailVirusScanOn(func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	})
}

// removeOwnMailVirusFile removes a file CelikPanel wrote, unless it was changed.
func removeOwnMailVirusFile(path string) {
	if current, err := os.ReadFile(path); err == nil && digestHeaderIntact(current, mailVirusFileHeader) {
		_ = os.Remove(path)
	}
}

// mailVirusListsOwners: one of the lists holds an entry CelikPanel never
// writes and does not name CelikPanel's own antivirus entry, so whether mail
// is scanned is the owner's decision (D-022).
func mailVirusListsOwners(smtpd, other string) bool {
	spam := panelSpamMilterEndpoint()
	owner := func(list, ours string) bool {
		return !milterListPanelComposed(list, spam) && !slices.Contains(milterEntries(list), ours)
	}
	return owner(smtpd, mailVirusSMTPMilter) || owner(other, mailVirusLocalMilter)
}

// port25LeavesTheScanOut: the smtpd that receives mail on port 25 has a list of
// its own in master.cf without CelikPanel's entry, so mail from outside does not
// pass where the rest does. CelikPanel never writes such a list beside a
// main.cf that names the entry; whether his scans mail is the owner's to know.
func port25LeavesTheScanOut(run postconfRunner) (bool, error) {
	for _, entry := range port25SMTPDEntries(run) {
		list, set, err := masterServiceParam(run, entry, "smtpd_milters")
		if err != nil {
			return false, err
		}
		if set && !slices.Contains(milterEntries(list), mailVirusSMTPMilter) {
			return true, nil
		}
	}
	return false, nil
}

// ownerAntivirusFilters are the places in Postfix's settings that name the
// antivirus's packaged bridge, as "file: setting: entry". Only an owner writes
// one. Removing the antivirus would leave Postfix asking a filter that is
// gone, and by Postfix's own default it then puts every message off.
func ownerAntivirusFilters(run postconfRunner) ([]string, error) {
	if !mailVirusProgramHere(clamAVBridgeProgram) {
		return nil, nil
	}
	var found []string
	look := func(file, setting, list string) {
		for _, entry := range milterEntries(list) {
			if clamAVPackagedMilter(entry) {
				found = append(found, file+": "+setting+": "+entry)
			}
		}
	}
	for _, name := range []string{"smtpd_milters", "non_smtpd_milters"} {
		out, err := run("postconf", "-x", "-h", name)
		value, known := postconfOneValue(out)
		if err != nil || !known {
			return nil, &postconfUnreadError{setting: name, command: "postconf -x -h " + name}
		}
		look("/etc/postfix/main.cf", name, value)
	}
	out, err := run("postconf", "-x", "-P")
	if err != nil {
		return nil, fmt.Errorf("postconf -x -P: %s", firstLine(string(out)))
	}
	for _, line := range strings.Split(string(out), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok && strings.HasSuffix(strings.TrimSpace(key), "smtpd_milters") {
			look("/etc/postfix/master.cf", strings.TrimSpace(key), value)
		}
	}
	return found, nil
}

func readMilterList(run postconfRunner, name string) (string, error) {
	out, err := run("postconf", "-h", name)
	value, known := postconfOneValue(out)
	if err != nil || !known {
		return "", &postconfUnreadError{setting: name, command: "postconf -h " + name}
	}
	return value, nil
}

// disconnectMailVirusScan takes the antivirus out of the chain, then away:
// Postfix must have verifiably taken a chain that no longer names it before
// the bridge is stopped. reload is Postfix's verified reload. An error means
// the antivirus is still connected as before, and nothing of it was removed.
func disconnectMailVirusScan(run postconfRunner, hasDKIM bool, spam string, reload func() error) (string, error) {
	var undos []func() error
	putBack := func() error {
		var errs []error
		for i := len(undos) - 1; i >= 0; i-- {
			errs = append(errs, undos[i]())
		}
		return errors.Join(errs...)
	}
	set := func(flag, key, value, before string) error {
		if out, err := run("postconf", flag, key+"="+value); err != nil {
			return fmt.Errorf("postconf %s %s: %s", flag, key, firstLine(string(out)))
		}
		undos = append(undos, func() error {
			if out, err := run("postconf", flag, key+"="+before); err != nil {
				return fmt.Errorf("postconf %s %s: %s", flag, key, firstLine(string(out)))
			}
			return nil
		})
		return nil
	}
	// A list the owner extended keeps his entries; only ours leaves it.
	for _, item := range [][2]string{{"smtpd_milters", mailVirusSMTPMilter}, {"non_smtpd_milters", mailVirusLocalMilter}} {
		current, err := readMilterList(run, item[0])
		if err == nil && slices.Contains(milterEntries(current), item[1]) && !milterListPanelComposed(current, spam) {
			err = set("-e", item[0], milterListWithout(current, item[1], ", "), current)
		}
		if err != nil {
			return "", errors.Join(err, putBack())
		}
	}
	_, undo, _, err := composeAndWriteMilterChainWith(run, hasDKIM, spam, "", "")
	if err != nil {
		return "", errors.Join(err, putBack())
	}
	undos = append(undos, func() error { return undo.undo(run) })
	// The same for a list of his own on port 25 (master.cf).
	for _, entry := range port25SMTPDEntries(run) {
		current, isSet, err := masterServiceParam(run, entry, "smtpd_milters")
		if err == nil && isSet && slices.Contains(milterEntries(current), mailVirusSMTPMilter) {
			err = set("-P", entry+"/smtpd_milters", milterListWithout(current, mailVirusSMTPMilter, ","), current)
		}
		if err != nil {
			return "", errors.Join(err, putBack())
		}
	}
	if err := reload(); err != nil {
		return "", errors.Join(fmt.Errorf("Postfix did not take the settings without the antivirus, so the earlier ones were put back: %w", err), putBack(), reload())
	}
	return removeMailVirusFiles(run), nil
}

func milterListWithout(list, gone, separator string) string {
	return strings.Join(slices.DeleteFunc(milterEntries(list), func(entry string) bool { return entry == gone }), separator)
}

// errCodeRemovalMailStillConnected: Postfix did not take the chain without the
// antivirus, so the antivirus was not removed.
const errCodeRemovalMailStillConnected = "REMOVAL_MAIL_STILL_CONNECTED"

// errCodeRemovalOwnerMailFilter: the owner's own filter list names the
// antivirus; Details says where.
const errCodeRemovalOwnerMailFilter = "REMOVAL_OWNER_MAIL_FILTER"

// mailVirusRemovalRefusal words an error of mailVirusRemoval.disconnect.
func mailVirusRemovalRefusal(name string, err error) *packageRemovalRefusal {
	var refusal *packageRemovalRefusal
	if errors.As(err, &refusal) {
		return refusal
	}
	return &packageRemovalRefusal{
		Code:    errCodeRemovalMailStillConnected,
		Message: fmt.Sprintf("mail could not be taken off %s first, so nothing was removed and mail is delivered as before: %v", name, err),
		Details: []string{err.Error()},
	}
}

// mailVirusRemoval is what the removal of an antivirus does with mail: off it
// before anything is stopped, and on it again when the removal did not happen.
type mailVirusRemoval struct {
	disconnected bool
	// switchedOff: its owner had switched the scan off before.
	switchedOff bool
	note        string
}

func (r *mailVirusRemoval) disconnect(ctx context.Context) error {
	if _, err := mailServerBinaryLookup("postconf"); err != nil {
		return nil
	}
	mailMutex.Lock()
	defer mailMutex.Unlock()
	run := func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	}
	switch filters, err := ownerAntivirusFilters(run); {
	case err != nil:
		return err
	case len(filters) > 0:
		return &packageRemovalRefusal{
			Code: errCodeRemovalOwnerMailFilter,
			Message: "nothing was removed or changed: a mail filter line the server owner wrote uses this antivirus (" + strings.Join(filters, "; ") +
				"). Take the entry out, reload Postfix and remove it again",
			Details: filters,
		}
	}
	if units, err := readMailVirusUnits(run); err == nil {
		r.switchedOff = mailVirusSwitchedOff(units)
	}
	note, err := disconnectMailVirusScan(run, panelHasDKIM(), panelSpamMilterEndpoint(), func() error {
		_, err := applyPostfixVerified(mailServiceLeaseRunner(ctx), mailServiceReload)
		return err
	})
	r.disconnected, r.note = err == nil, note
	return err
}

func (r *mailVirusRemoval) finish(ctx context.Context, removed bool) string {
	if present, known := clamAVPresent(); !r.disconnected || removed || known && !present {
		return r.note
	}
	mailMutex.Lock()
	defer mailMutex.Unlock()
	run := func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	}
	note := prepareMailVirusScan(run)
	if _, _, err := applyMilterChainDetailed(ctx); err != nil {
		note = joinNotes(note, "mail was not connected to the antivirus again: "+err.Error())
	}
	if r.switchedOff {
		if out, err := run("systemctl", "disable", "--now", mailVirusSMTPUnit, mailVirusLocalUnit); err != nil {
			note = joinNotes(note, "the mail virus scan was not switched off again: "+firstLine(string(out)))
		}
	}
	return joinNotes(r.note, note)
}

// removeMailVirusScanAfterPostfix: without a mail server nothing is scanned,
// so the bridge and the two settings on ClamAV go with Postfix.
func removeMailVirusScanAfterPostfix(ctx context.Context) string {
	mailMutex.Lock()
	defer mailMutex.Unlock()
	return removeMailVirusFiles(func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	})
}

// removeMailVirusFiles stops the bridge and removes what CelikPanel wrote for
// it, never a file the owner changed. It changes nothing when nothing is there.
func removeMailVirusFiles(run postconfRunner) string {
	var notes []string
	present := false
	for _, file := range clamAVMailFiles("") {
		if _, err := os.Lstat(file.path); err == nil {
			present = true
		}
	}
	if !present {
		return ""
	}
	// First, so that a removal that stops halfway is not taken for the
	// owner's switching off (mailVirusSwitchedOff).
	removeOwnMailVirusFile(clamAVDropIn().path)
	if _, err := os.Lstat(mailVirusUnitPath()); err == nil {
		if out, err := run("systemctl", "disable", "--now", mailVirusSMTPUnit, mailVirusLocalUnit); err != nil {
			notes = append(notes, "the mail virus scan could not be stopped: "+firstLine(string(out)))
		}
	}
	notes = append(notes, undoClamAVMailTuning(run))
	for _, file := range clamAVMailFiles("") {
		current, err := os.ReadFile(file.path)
		if err != nil {
			continue
		}
		if !digestHeaderIntact(current, mailVirusFileHeader) {
			notes = append(notes, file.path+" was changed outside CelikPanel and was kept as it is")
			continue
		}
		if err := os.Remove(file.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			notes = append(notes, file.path+" could not be removed: "+err.Error())
		}
	}
	// Only an empty folder goes.
	_ = os.Remove(mailVirusConfDir)
	_ = os.Remove(clamAVDropInDir)
	_ = os.Remove(clamAVSocketDropInDir)
	removeMailVirusSocketDir()
	if out, err := run("systemctl", "daemon-reload"); err != nil {
		notes = append(notes, "systemctl daemon-reload: "+firstLine(string(out)))
	}
	return joinNotes(notes...)
}

// removeMailVirusSocketDir removes the bridge's own folder in Postfix's queue
// directory with the two sockets that a stopped bridge leaves in it.
func removeMailVirusSocketDir() {
	dir := mailVirusSocketDir(mailVirusQueueDir())
	for _, name := range []string{"smtp.sock", "local.sock"} {
		if info, err := os.Lstat(dir + "/" + name); err == nil && info.Mode()&os.ModeSocket != 0 {
			_ = os.Remove(dir + "/" + name)
		}
	}
	_ = os.Remove(dir)
}

// mailVirusQueueDir is Postfix's queue directory, where the sockets must live
// so that a chrooted smtpd finds them too.
var mailVirusQueueDir = func() string {
	if dir := strings.TrimSuffix(postconfExpanded("queue_directory"), "/"); strings.HasPrefix(dir, "/") && !strings.ContainsAny(dir, " \t\n%") {
		return dir
	}
	return "/var/spool/postfix"
}

func mailVirusSocketDir(queue string) string { return queue + "/" + mailVirusName }

func mailVirusUnitPath() string { return mailVirusUnitDir + "/" + mailVirusUnitFile }

// writeMailVirusFiles writes each file unless it is there already or the
// owner changed it. changed names the paths written.
func writeMailVirusFiles(files []mailVirusFile) (changed []string, note string, err error) {
	var notes []string
	for _, file := range files {
		current, readErr := os.ReadFile(file.path)
		switch {
		case readErr == nil && string(current) == file.content():
			continue
		case readErr == nil && !digestHeaderIntact(current, file.head()):
			notes = append(notes, file.path+" was changed outside CelikPanel and was kept as it is")
			continue
		case readErr != nil && !errors.Is(readErr, os.ErrNotExist):
			return changed, joinNotes(notes...), fmt.Errorf("read %s: %w", file.path, readErr)
		}
		dir, dirMode, fileMode := filepath.Dir(file.path), os.FileMode(0o755), os.FileMode(0o644)
		if file.closed {
			dirMode, fileMode = 0o700, 0o600
		}
		if err := os.Mkdir(dir, dirMode); err == nil {
			// The Agent's own umask would close it to the bridge's account.
			err = os.Chmod(dir, dirMode)
			if err != nil {
				return changed, joinNotes(notes...), err
			}
		} else if !errors.Is(err, os.ErrExist) {
			return changed, joinNotes(notes...), err
		}
		if err := mailVirusWriteConfig(file.path, []byte(file.content()), fileMode); err != nil {
			return changed, joinNotes(notes...), fmt.Errorf("write %s: %w", file.path, err)
		}
		changed = append(changed, file.path)
	}
	return changed, joinNotes(notes...), nil
}

// MailVirusScanStateV1 reports, read-only, whether this server's mail passes
// an antivirus now, and if not, which of the known reasons it is. systemd is
// asked before the antivirus: connecting to its socket would start it.
func (a *Agent) MailVirusScanStateV1(_ *transport.Empty, resp *transport.MailVirusScanState) error {
	*resp = readMailVirusScanState(runMailTLSCommand)
	return nil
}

func readMailVirusScanState(run postconfRunner) transport.MailVirusScanState {
	state := transport.MailVirusScanState{State: transport.MailVirusNoMailServer, ScanLimitBytes: mailVirusScanLimit}
	if _, err := mailServerBinaryLookup("postconf"); err != nil {
		return state
	}
	state.MailServer = true
	if out, err := run("postconf", "-h", "message_size_limit"); err == nil {
		if value, known := postconfOneValue(out); known {
			if limit, ok := parseMessageSize(value); ok {
				state.MessageLimitBytes, state.MessageLimitKnown = limit, true
			}
		}
	}
	units, err := readMailVirusUnits(run)
	if err != nil {
		state.State, state.Detail = transport.MailVirusUnknown, err.Error()
		return state
	}
	if !units[clamAVDaemonUnit+".service"].loaded {
		state.State = transport.MailVirusNoAntivirus
		return state
	}
	state.Component, state.Program, state.Unit = "clamav", "ClamAV", clamAVDaemonUnit
	state.ProgramRunning = units[clamAVDaemonUnit+".service"].active == "active"

	smtpd, smtpErr := readMilterList(run, "smtpd_milters")
	other, otherErr := readMilterList(run, "non_smtpd_milters")
	if err := errors.Join(smtpErr, otherErr); err != nil {
		state.State, state.Detail = transport.MailVirusUnknown, err.Error()
		return state
	}
	if mailVirusListsOwners(smtpd, other) {
		state.State = transport.MailVirusOwner
		return state
	}
	if mailVirusSwitchedOff(units) {
		state.State = transport.MailVirusSwitchedOff
		if !mailVirusProgramHere(clamAVBridgeProgram) {
			state.MissingPackages = []string{clamAVBridgePackage}
		}
		return state
	}
	if !mailVirusProgramHere(clamAVBridgeProgram) {
		state.State = transport.MailVirusBridgeMissing
		state.MissingPackages = []string{clamAVBridgePackage}
		return state
	}
	connected := slices.Contains(milterEntries(smtpd), mailVirusSMTPMilter) &&
		slices.Contains(milterEntries(other), mailVirusLocalMilter) &&
		units[mailVirusSMTPUnit].active == "active" && units[mailVirusLocalUnit].active == "active"
	if !connected {
		state.State = transport.MailVirusNotConnected
		return state
	}
	if leftOut, err := port25LeavesTheScanOut(run); err != nil {
		state.State, state.Detail = transport.MailVirusUnknown, err.Error()
		return state
	} else if leftOut {
		state.State = transport.MailVirusOwner
		return state
	}
	if clamAVUpdaterOff(units) {
		state.UpdaterOff = clamAVUpdaterUnit
	}
	state.State, state.Reason = clamAVMailState(units)
	return state
}

// mailVirusUnit is one unit as systemd shows it.
type mailVirusUnit struct {
	loaded bool
	// file is UnitFileState: enabled, disabled, masked; empty without a file.
	file   string
	active string
	result string
	// since is when it became active, on the system's uptime clock.
	since time.Duration
}

func readMailVirusUnits(run postconfRunner) (map[string]mailVirusUnit, error) {
	names := []string{clamAVDaemonUnit + ".service", clamAVDaemonSocket, mailVirusSMTPUnit, mailVirusLocalUnit, clamAVFreshclamDaemon, clamAVFreshclamOnceTimer}
	out, err := run("systemctl", append([]string{"show", "--property=Id,LoadState,UnitFileState,ActiveState,Result,ActiveEnterTimestampMonotonic"}, names...)...)
	if err != nil {
		return nil, fmt.Errorf("systemctl show: %s", firstLine(string(out)))
	}
	units := map[string]mailVirusUnit{}
	for _, block := range strings.Split(strings.TrimSpace(string(out)), "\n\n") {
		values := unitProperties(block)
		since, _ := strconv.ParseInt(values["ActiveEnterTimestampMonotonic"], 10, 64)
		units[values["Id"]] = mailVirusUnit{loaded: values["LoadState"] == "loaded", file: values["UnitFileState"], active: values["ActiveState"],
			result: values["Result"], since: time.Duration(since) * time.Microsecond}
	}
	return units, nil
}

// unitProperties reads the Key=value lines of one unit in `systemctl show`.
func unitProperties(block string) map[string]string {
	values := map[string]string{}
	for _, line := range strings.Split(block, "\n") {
		if key, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			values[key] = value
		}
	}
	return values
}
