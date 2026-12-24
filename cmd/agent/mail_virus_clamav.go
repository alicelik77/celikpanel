package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// ClamAV's half of the mail virus scan (mail_virus_scan.go, 23 Dec 2026).
//
// ClamAV's own bridge, clamav-milter, stands between Postfix and the clamd
// daemon. CelikPanel runs it from its own unit with its own settings, twice
// (see the two entries in mail_virus_scan.go); the package's unit, whose
// defaults hold a message when clamd is away and take no action on a virus,
// is stopped and masked while CelikPanel's stands.
//
// Measured with ClamAV 1.5.5 on Ubuntu 26.04: 8 to 11 MiB for each bridge; a
// stopped, hanging or removed clamd lets mail pass (at once or after the ten
// seconds of ReadTimeout) and scanning resumes by itself.
//
// Three settings on ClamAV itself, only while mail passes it:
//
//   - a start limit. Its socket starts clamd for every message; where the
//     memory is not enough that is an endless loop of starts that costs each
//     message several seconds. After four starts in fifteen minutes systemd
//     leaves it down, mail passes at once, and the mail page offers Start.
//   - with less than 8 GB of memory the signatures are renewed without a
//     second copy in memory: clamd answers nobody for about ten seconds then
//     (mail waits or passes) instead of needing 2 GB. A value the owner wrote
//     is kept, and the line is taken back with the bridge.
//   - its socket is closed to other accounts (review of 23 Dec 2026). The
//     package leaves it open to all, a site's programs included, and whoever
//     can connect can stop an older clamd or keep it busy, which would now
//     leave everybody's mail unscanned. The bridge and freshclam run as clamav
//     and the site scan as root, so they still reach it. An owner's stricter
//     value is kept, and a drop-in of his decides over this one.
//
// ClamAV'ın yarısı: Postfix ile clamd arasında ClamAV'ın kendi köprüsü durur;
// panel onu kendi birimi ve ayarlarıyla iki kez çalıştırır. clamd'ye bir
// başlatma sınırı, 8 GB altında da imzaların ikinci kopya olmadan
// yenilenmesi eklenir; soketi başka hesaplara (sitelerin programları dahil)
// kapatılır. Sahibin yazdığı değer korunur.
const (
	clamAVDaemonUnit     = "clamav-daemon"
	clamAVPackagedBridge = "clamav-milter.service"
	clamAVBridgeProgram  = "clamav-milter"
	clamAVBridgePackage  = "clamav-milter"
	clamAVBridgePath     = "/usr/sbin/clamav-milter"
	clamAVSocketPath     = "/run/clamav/clamd.ctl"

	// mailVirusScanLimit is the largest message that is scanned. A larger one
	// passes unscanned (OnFail Accept); the mail page says so.
	mailVirusScanLimit = 25 << 20

	clamAVReloadLine    = "ConcurrentDatabaseReload no"
	clamAVReloadComment = "# Added by CelikPanel for the mail virus scan: signatures are renewed without a second copy in memory."
	// clamAVReloadBelowMiB: a server sold as 8 GB reports a little less.
	clamAVReloadBelowMiB = 7000

	clamAVSocketModeKey  = "LocalSocketMode"
	clamAVSocketModeLine = clamAVSocketModeKey + " 660"

	clamAVUpdaterUnit = "clamav-freshclam"
)

var (
	clamAVConfPath        = "/etc/clamav/clamd.conf"
	clamAVDropInDir       = "/etc/systemd/system/clamav-daemon.service.d"
	clamAVSocketDropInDir = "/etc/systemd/system/clamav-daemon.socket.d"
	clamAVBridgeConfPath  = "/etc/clamav/clamav-milter.conf"
	clamAVUpdaterCron     = "/etc/cron.d/clamav-freshclam"
	// clamAVSocketOpen: every account of the server can connect now.
	clamAVSocketOpen = func() bool {
		info, err := os.Stat(clamAVSocketPath)
		return err == nil && info.Mode()&os.ModeSocket != 0 && info.Mode().Perm()&0o002 != 0
	}
	clamAVMemoryMiB = readMemTotalMiB
	clamAVPing      = pingClamAV
	// clamAVPresent asks systemd whether ClamAV's daemon is installed. known
	// is false when systemd did not say; unitExists answers "no" then (while
	// the server is still starting, for one), and what stands here must not
	// be taken down on that.
	clamAVPresent = func() (present, known bool) {
		out, err := runMailTLSCommand("systemctl", "show", "--property=LoadState", clamAVDaemonUnit+".service")
		_, state, found := strings.Cut(string(out), "LoadState=")
		if state = strings.TrimSpace(state); err != nil || !found || state == "" {
			return false, false
		}
		return state != "not-found", true
	}
	clamAVUptime = func() (time.Duration, bool) {
		raw, err := os.ReadFile("/proc/uptime")
		if err != nil {
			return 0, false
		}
		first, _, _ := strings.Cut(string(raw), " ")
		uptime, err := time.ParseDuration(first + "s")
		return uptime, err == nil
	}
)

// clamAVReloadRecord says that CelikPanel wrote the reload line. The package
// rewrites clamd.conf with the values it finds and without their comments, so
// a comment alone would not tell whose value it is.
func clamAVReloadRecord() mailVirusFile {
	return mailVirusFile{path: mailVirusConfDir + "/clamd-reload.conf", body: "# CelikPanel added \"" + clamAVReloadLine + "\" to " + clamAVConfPath + " and removes it with the mail virus scan.\n"}
}

// clamAVSocketRecord keeps the line that LocalSocketMode had before.
func clamAVSocketRecord(before string) mailVirusFile {
	return mailVirusFile{path: mailVirusConfDir + "/clamd-socket.conf", body: "# CelikPanel wrote \"" + clamAVSocketModeLine + "\" to " + clamAVConfPath + " and puts this back with the mail virus scan:\n" + before + "\n"}
}

// clamAVSocketDropIn sorts after listen.conf, which Ubuntu 26.04's package
// generates from clamd.conf at every reload with SocketMode=666, and before
// override.conf, the name `systemctl edit` gives an owner's own.
func clamAVSocketDropIn() mailVirusFile {
	return mailVirusFile{path: clamAVSocketDropInDir + "/mail-" + mailVirusName + ".conf", body: `# Only root and the group clamav may ask ClamAV. A program of yours that asks
# it needs that group; a drop-in of yours in this folder decides over this one.
[Socket]
SocketMode=0660
`}
}

// clamAVDropIn is also the sign that mail was connected once: it is written
// last, after both units were enabled, and removed first (clamAVMailConnected).
func clamAVDropIn() mailVirusFile {
	return mailVirusFile{path: clamAVDropInDir + "/" + mailVirusName + ".conf", body: `# ClamAV's socket starts it for every message. Where the memory is not enough
# it is left down after four starts, so mail does not wait for each new try:
#   systemctl reset-failed clamav-daemon.service clamav-daemon.socket
#   systemctl start clamav-daemon.socket clamav-daemon.service
[Unit]
StartLimitIntervalSec=900
StartLimitBurst=4

[Service]
# Short of memory, the kernel ends ClamAV before the mail and web servers.
OOMScoreAdjust=500
`}
}

// clamAVBridgeFiles are the unit and the two settings files.
func clamAVBridgeFiles(queue string) []mailVirusFile {
	dir := mailVirusSocketDir(queue)
	conf := func(kind, action string) mailVirusFile {
		return mailVirusFile{path: mailVirusConfDir + "/" + kind + ".conf", body: `# clamav-milter's settings for ` + mailVirusName + `@` + kind + `.service.
MilterSocket unix:` + dir + `/` + kind + `.sock
MilterSocketMode 660
FixStaleSocket true
Foreground true
ClamdSocket unix:` + clamAVSocketPath + `
# Mail never stops because of the antivirus: after four minutes without an
# answer, and for a message over MaxFileSize, the message passes unscanned.
# ClamAV is silent while it renews its signatures: up to a minute, and before
# that it finishes the scans that run, two minutes each at most. Mail waits for
# it. Postfix itself waits longer (milter_content_timeout, 300 seconds).
ReadTimeout 240
MaxFileSize ` + strconv.Itoa(mailVirusScanLimit>>20) + `M
OnClean Accept
OnFail Accept
` + action + `
AddHeader No
LogSyslog true
LogFacility LOG_MAIL
LogInfected Full
`}
	}
	return []mailVirusFile{
		conf("smtp", "OnInfected Reject\nRejectMsg Message refused: a virus was found (%v)"),
		conf("local", "# There is no sender's program to refuse: a refusal would become a bounce\n# to whatever address a script claimed.\nOnInfected Blackhole"),
		{path: mailVirusUnitPath(), body: `# Hands mail to ClamAV: @smtp for mail that arrives over SMTP, @local for mail
# made on this server. It works without CelikPanel.
[Unit]
Description=Mail virus scan (%i)
Documentation=man:clamav-milter(8)
# Without the program it is not started, and below (203) not started again.
ConditionFileIsExecutable=` + clamAVBridgePath + `

[Service]
# The folder's group is inherited by the socket, so Postfix can use it and the
# bridge needs no group of Postfix.
ExecStartPre=+/usr/bin/install -d -o clamav -g postfix -m 2750 ` + dir + `
ExecStart=` + clamAVBridgePath + ` -c ` + mailVirusConfDir + `/%i.conf
User=clamav
Group=clamav
Restart=always
RestartSec=2
RestartPreventExitStatus=203
OOMScoreAdjust=300
# No private /tmp or other mount namespace: ClamAV is handed the open message
# file, and its AppArmor profile must recognise that file's path.
NoNewPrivileges=true
CapabilityBoundingSet=
RestrictAddressFamilies=AF_UNIX
RestrictSUIDSGID=true
RestrictNamespaces=true
LockPersonality=true
MemoryDenyWriteExecute=true

[Install]
WantedBy=multi-user.target
`},
	}
}

// clamAVMailFiles are all files of this half, for their removal.
func clamAVMailFiles(queue string) []mailVirusFile {
	return append(clamAVBridgeFiles(queue), clamAVDropIn(), clamAVSocketDropIn(), clamAVReloadRecord(), clamAVSocketRecord(""))
}

// clamAVMailConnected: a connect of CelikPanel's was finished here and nothing
// of it was taken away since.
func clamAVMailConnected() bool {
	for _, path := range []string{mailVirusUnitPath(), clamAVDropIn().path} {
		if _, err := os.Lstat(path); err != nil {
			return false
		}
	}
	return true
}

// clamAVMailBridgeReady: ClamAV, its bridge and CelikPanel's unit are there,
// so the chain may name the two entries. A scan switched off by hand keeps
// them, whichever way its owner did it: Postfix passes mail without them.
func clamAVMailBridgeReady() bool {
	if _, err := os.Stat(mailVirusUnitPath()); err != nil {
		return false
	}
	present, known := clamAVPresent()
	return (present || !known) && (mailVirusProgramHere(clamAVBridgeProgram) || clamAVMailConnected())
}

// prepareClamAVMailBridge writes the files that differ, stands the bridge up
// and tunes clamd. It is run at every panel start, unless the owner switched
// the scan off: with nothing to change it only asks systemd to keep the two
// instances enabled and started.
func prepareClamAVMailBridge(run postconfRunner) string {
	if !mailVirusProgramHere(clamAVBridgeProgram) {
		return "mail is not scanned for viruses: the package " + clamAVBridgePackage + " is not installed"
	}
	systemctl := func(args ...string) error {
		if out, err := run("systemctl", args...); err != nil {
			return fmt.Errorf("systemctl %s: %s", strings.Join(args, " "), firstLine(string(out)))
		}
		return nil
	}
	changed, note, err := writeMailVirusFiles(clamAVBridgeFiles(mailVirusQueueDir()))
	if err != nil {
		return joinNotes(note, "mail is not scanned for viruses: "+err.Error())
	}
	if len(changed) > 0 {
		if err := systemctl("daemon-reload"); err != nil {
			return joinNotes(note, err.Error())
		}
	}
	// The packaged bridge is not used by this chain (prepareMailVirusScan
	// leaves a chain of the owner's alone).
	if err := systemctl("mask", "--now", clamAVPackagedBridge); err != nil {
		note = joinNotes(note, err.Error())
	}
	if err := systemctl("enable", "--now", mailVirusSMTPUnit, mailVirusLocalUnit); err != nil {
		return joinNotes(note, "the mail virus scan did not start: "+err.Error())
	}
	if len(changed) > 0 {
		if err := systemctl("restart", mailVirusSMTPUnit, mailVirusLocalUnit); err != nil {
			return joinNotes(note, "the mail virus scan did not start: "+err.Error())
		}
	}
	reloadChanged, reloadNote := tuneClamAVReload()
	closeSocket, socketNote := closeClamAVSocket(run)
	note = joinNotes(note, reloadNote, socketNote)
	// Last: from here on a disabled unit is the owner's doing.
	dropInChanged, dropInNote, err := writeMailVirusFiles([]mailVirusFile{clamAVDropIn()})
	note = joinNotes(note, dropInNote)
	if err != nil {
		note = joinNotes(note, err.Error())
	}
	if len(dropInChanged) > 0 {
		if err := systemctl("daemon-reload"); err != nil {
			note = joinNotes(note, err.Error())
		}
	}
	if reloadChanged || len(closeSocket) > 0 || len(dropInChanged) > 0 {
		// This start is CelikPanel's own and must not use up the limit.
		_ = systemctl("reset-failed", clamAVDaemonUnit+".service")
		if err := systemctl(append(append([]string{"try-restart"}, closeSocket...), clamAVDaemonUnit+".service")...); err != nil {
			note = joinNotes(note, err.Error())
		}
	}
	return note
}

// closeClamAVSocket lets only root and the group clamav connect to clamd. The
// socket is systemd's (clamav-daemon.socket); where an owner runs clamd without
// that unit, clamd makes it with the mode in clamd.conf. restart names what
// must be started again for the setting to be in force.
func closeClamAVSocket(run postconfRunner) (restart []string, note string) {
	unit, err := readClamAVSocketUnit(run)
	if err != nil {
		return nil, "who can connect to ClamAV could not be read: " + err.Error()
	}
	if !unit.used {
		closed, note := closeClamAVOwnSocket()
		if closed && clamAVSocketOpen() {
			restart = []string{clamAVDaemonUnit + ".service"}
		}
		return restart, note
	}
	_, statErr := os.Lstat(clamAVSocketDropIn().path)
	changed := false
	switch ours := statErr == nil; {
	case unit.ownerOpens && ours:
		removeOwnMailVirusFile(clamAVSocketDropIn().path)
		changed, restart = true, []string{clamAVDaemonSocket}
	case !unit.ownerOpens && (ours || unit.mode&0o002 != 0):
		written, fileNote, err := writeMailVirusFiles([]mailVirusFile{clamAVSocketDropIn()})
		if note = fileNote; err != nil {
			return nil, joinNotes(note, err.Error())
		}
		changed = len(written) > 0
	}
	if changed {
		if out, err := run("systemctl", "daemon-reload"); err != nil {
			return nil, joinNotes(note, "systemctl daemon-reload: "+firstLine(string(out)))
		}
		if unit, err = readClamAVSocketUnit(run); err != nil {
			return nil, joinNotes(note, "who can connect to ClamAV could not be read: "+err.Error())
		}
	}
	if unit.mode&0o002 == 0 && clamAVSocketOpen() {
		restart = []string{clamAVDaemonSocket}
	}
	return restart, note
}

// clamAVSocketUnit is clamav-daemon.socket as systemd has it.
type clamAVSocketUnit struct {
	// used is false where the unit is not there or clamd runs without it.
	used bool
	mode uint64
	// ownerOpens: a drop-in of the owner's, under whatever name, lets others in.
	ownerOpens bool
}

func readClamAVSocketUnit(run postconfRunner) (unit clamAVSocketUnit, err error) {
	out, err := run("systemctl", "show", "--property=LoadState,ActiveState,SocketMode,DropInPaths", clamAVDaemonSocket)
	values := unitProperties(string(out))
	if err != nil || values["LoadState"] == "" {
		return unit, fmt.Errorf("systemctl show %s: %s", clamAVDaemonSocket, firstLine(string(out)))
	}
	if values["LoadState"] != "loaded" {
		return unit, nil
	}
	if values["ActiveState"] != "active" {
		daemon, err := run("systemctl", "show", "--property=ActiveState", clamAVDaemonUnit+".service")
		if err != nil {
			return unit, fmt.Errorf("systemctl show %s: %s", clamAVDaemonUnit, firstLine(string(daemon)))
		}
		if unitProperties(string(daemon))["ActiveState"] == "active" {
			return unit, nil
		}
	}
	if unit.mode, err = strconv.ParseUint(values["SocketMode"], 8, 32); err != nil {
		return unit, fmt.Errorf("systemctl show %s: SocketMode=%q", clamAVDaemonSocket, values["SocketMode"])
	}
	unit.used = true
	for _, path := range strings.Fields(values["DropInPaths"]) {
		if path == clamAVSocketDropIn().path || strings.HasPrefix(path, "/run/systemd/generator") {
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return unit, err
		}
		mode, err := strconv.ParseUint(unitProperties(strings.ReplaceAll(string(content), " ", ""))["SocketMode"], 8, 32)
		unit.ownerOpens = unit.ownerOpens || err == nil && mode&0o002 != 0
	}
	return unit, nil
}

// closeClamAVOwnSocket is the same in clamd.conf. Without the line clamd lets
// everybody in. A value that is already closed is the owner's and stays; so is
// one opened again after CelikPanel closed it (the record is there).
func closeClamAVOwnSocket() (closed bool, note string) {
	content, err := os.ReadFile(clamAVConfPath)
	if err != nil {
		return false, clamAVConfPath + " could not be read: " + err.Error()
	}
	lines, before, found := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n"), "", false
	for i, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], clamAVSocketModeKey) {
			continue
		}
		mode, err := strconv.ParseUint(fields[1], 8, 32)
		if err != nil || mode&0o002 == 0 {
			return err == nil, ""
		}
		lines[i], before, found = clamAVSocketModeLine, line, true
		break
	}
	record := clamAVSocketRecord(before)
	if _, err := os.Lstat(record.path); err == nil {
		return false, ""
	}
	if !found {
		lines = append(lines, clamAVSocketModeLine)
	}
	if err := writeClamAVConf(strings.Join(lines, "\n") + "\n"); err != nil {
		return false, clamAVConfPath + " could not be written: " + err.Error()
	}
	_, note, err = writeMailVirusFiles([]mailVirusFile{record})
	if err != nil {
		note = joinNotes(note, err.Error())
	}
	return true, note
}

// takeBackClamAVOwnSocket puts the recorded line back while clamd.conf still
// says what CelikPanel wrote. The record itself goes with the other files.
func takeBackClamAVOwnSocket() (changed bool, note string) {
	record, err := os.ReadFile(clamAVSocketRecord("").path)
	if err != nil || !digestHeaderIntact(record, mailVirusFileHeader) {
		return false, ""
	}
	text := strings.Split(strings.TrimSuffix(string(record), "\n"), "\n")
	content, err := os.ReadFile(clamAVConfPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, ""
	} else if err != nil {
		return false, clamAVConfPath + " could not be read: " + err.Error()
	}
	var kept []string
	for _, line := range strings.Split(string(content), "\n") {
		if strings.Join(strings.Fields(line), " ") == clamAVSocketModeLine && !changed {
			changed = true
			if line = text[len(text)-1]; line == "" {
				continue
			}
		}
		kept = append(kept, line)
	}
	if !changed {
		return false, ""
	}
	if err := writeClamAVConf(strings.Join(kept, "\n")); err != nil {
		return false, clamAVConfPath + " could not be written: " + err.Error()
	}
	return true, ""
}

// clamAVUpdaterOff: nothing of the package renews the signatures, because its
// updater was switched off (or is run from neither the timer nor cron).
func clamAVUpdaterOff(units map[string]mailVirusUnit) bool {
	updater, timer := units[clamAVFreshclamDaemon], units[clamAVFreshclamOnceTimer]
	if _, err := os.Lstat(clamAVUpdaterCron); err == nil {
		return false
	}
	return (updater.file == "disabled" || strings.HasPrefix(updater.file, "masked")) && updater.active != "active" && timer.active != "active"
}

// clamAVHelperLeftOff: the operation is CelikPanel's own (LeaveHelpersOff) and
// the owner switched this helper unit off; an unread state is left too.
func clamAVHelperLeftOff(ctx context.Context, systemctl, unit string) bool {
	out, err := clamAVSystemctl(ctx, systemctl, "show", "--property=UnitFileState", unit+".service")
	state := unitProperties(string(out))["UnitFileState"]
	return err != nil || state == "disabled" || strings.HasPrefix(state, "masked")
}

// clamAVPackagedMilter: the entry of a filter list is the package's own bridge
// (clamav-milter with /etc/clamav/clamav-milter.conf), which only an owner
// connects; CelikPanel's own entries are named otherwise.
func clamAVPackagedMilter(entry string) bool {
	kind, address, _ := strings.Cut(entry, ":")
	content, _ := os.ReadFile(clamAVBridgeConfPath)
	socket := ""
	for _, line := range strings.Split(string(content), "\n") {
		if fields := strings.Fields(line); len(fields) > 1 && fields[0] == "MilterSocket" {
			socket = fields[1]
		}
	}
	switch kind {
	case "unix", "local":
		if strings.Contains(address, "clamav") {
			return true
		}
		path := strings.TrimPrefix(strings.TrimPrefix(socket, "unix:"), "local:")
		return strings.HasPrefix(path, "/") && (address == path || mailVirusQueueDir()+"/"+strings.TrimPrefix(address, "/") == path)
	case "inet":
		port, _, _ := strings.Cut(strings.TrimPrefix(socket, "inet:"), "@")
		at := strings.LastIndexByte(address, ':')
		host := strings.Trim(address[:max(at, 0)], "[]")
		return strings.HasPrefix(socket, "inet:") && address[at+1:] == port && (host == "" || host == "localhost" || net.ParseIP(host).IsLoopback())
	}
	return false
}

// tuneClamAVReload writes the reload line on a server with less than 8 GB,
// and takes CelikPanel's own back on one that has more now.
func tuneClamAVReload() (changed bool, note string) {
	memory, err := clamAVMemoryMiB()
	if err != nil {
		return false, ""
	}
	if memory >= clamAVReloadBelowMiB {
		return takeBackClamAVReload()
	}
	content, err := os.ReadFile(clamAVConfPath)
	if err != nil {
		return false, clamAVConfPath + " could not be read: " + err.Error()
	}
	for _, line := range strings.Split(string(content), "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && strings.EqualFold(fields[0], "ConcurrentDatabaseReload") {
			return false, ""
		}
	}
	// The record first: a line without it would stay for good.
	if _, note, err = writeMailVirusFiles([]mailVirusFile{clamAVReloadRecord()}); err != nil {
		return false, joinNotes(note, err.Error())
	}
	text := string(content)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if err := writeClamAVConf(text + clamAVReloadComment + "\n" + clamAVReloadLine + "\n"); err != nil {
		return false, clamAVConfPath + " could not be written: " + err.Error()
	}
	return true, ""
}

// takeBackClamAVReload removes the line CelikPanel recorded as its own, while
// it still says what CelikPanel wrote.
func takeBackClamAVReload() (changed bool, note string) {
	record := clamAVReloadRecord()
	if current, err := os.ReadFile(record.path); err != nil || !digestHeaderIntact(current, mailVirusFileHeader) {
		return false, ""
	}
	content, err := os.ReadFile(clamAVConfPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return false, clamAVConfPath + " could not be read: " + err.Error()
	default:
		var kept []string
		for _, line := range strings.Split(string(content), "\n") {
			if line == clamAVReloadComment || strings.Join(strings.Fields(line), " ") == clamAVReloadLine {
				changed = true
				continue
			}
			kept = append(kept, line)
		}
		if changed {
			if err := writeClamAVConf(strings.Join(kept, "\n")); err != nil {
				return false, clamAVConfPath + " could not be written: " + err.Error()
			}
		}
	}
	if err := os.Remove(record.path); err != nil {
		note = record.path + " could not be removed: " + err.Error()
	}
	return changed, note
}

// writeClamAVConf keeps the file's mode, and secureWriteConfig its owner.
func writeClamAVConf(content string) error {
	info, err := os.Lstat(clamAVConfPath)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("not a regular file")
	}
	return mailVirusWriteConfig(clamAVConfPath, []byte(content), info.Mode().Perm())
}

// undoClamAVMailTuning gives ClamAV back as its package has it, except for the
// two drop-ins, which removeMailVirusFiles removes with the other files.
func undoClamAVMailTuning(run postconfRunner) string {
	changed, note := takeBackClamAVReload()
	socketChanged, socketNote := takeBackClamAVOwnSocket()
	changed, note = changed || socketChanged, joinNotes(note, socketNote)
	_, _ = run("systemctl", "unmask", clamAVPackagedBridge)
	if present, _ := clamAVPresent(); changed && present {
		_, _ = run("systemctl", "reset-failed", clamAVDaemonUnit+".service")
		if out, err := run("systemctl", "try-restart", clamAVDaemonUnit+".service"); err != nil {
			note = joinNotes(note, "ClamAV was not restarted: "+firstLine(string(out)))
		}
	}
	return note
}

// clamAVMailState is the state once mail is connected.
func clamAVMailState(units map[string]mailVirusUnit) (state, reason string) {
	daemon, socket := units[clamAVDaemonUnit+".service"], units[clamAVDaemonSocket]
	switch {
	case daemon.active == "activating":
		return transport.MailVirusStarting, ""
	case daemon.active == "active":
		if clamAVPing() {
			return transport.MailVirusScanning, ""
		}
		// It answers nobody while it loads its signatures (about ten seconds,
		// longer on a slow disk). After three minutes it hangs.
		if uptime, known := clamAVUptime(); known && daemon.since > 0 && uptime-daemon.since > 3*time.Minute {
			return transport.MailVirusStopped, transport.MailVirusReasonSilent
		}
		return transport.MailVirusStarting, ""
	case !clamAVSignaturesPresent():
		return transport.MailVirusSignatures, ""
	}
	for _, unit := range []mailVirusUnit{daemon, socket} {
		switch unit.result {
		case "oom-kill":
			return transport.MailVirusStopped, transport.MailVirusReasonMemory
		case "start-limit-hit", "service-start-limit-hit":
			return transport.MailVirusStopped, transport.MailVirusReasonRepeated
		}
	}
	return transport.MailVirusStopped, ""
}

// clamAVDoorScanner is what the door for the programs of sites needs to know
// of ClamAV (virus_door.go): where clamd listens, the group that may connect,
// the variable in which programs commonly look for the socket, and the largest
// file it takes (its StreamMaxLength). What passes the door is clamd's own
// protocol (internal/virusdoor).
func clamAVDoorScanner() virusDoorScanner {
	return virusDoorScanner{
		component: "clamav", program: "ClamAV", socket: clamAVSocketPath, group: "clamav",
		variable: "CLAMD_SOCKET", fileLimit: mailVirusScanLimit,
		state: func(run postconfRunner) (state, reason string) {
			units, err := readMailVirusUnits(run)
			switch {
			case err != nil:
				return transport.MailVirusUnknown, ""
			case !units[clamAVDaemonUnit+".service"].loaded:
				return transport.MailVirusNoAntivirus, ""
			}
			return clamAVMailState(units)
		},
		answersAt: pingClamAVAt,
	}
}

// pingClamAV asks a running clamd whether it answers.
func pingClamAV() bool { return pingClamAVAt(clamAVSocketPath) }

func pingClamAVAt(socket string) bool {
	connection, err := net.DialTimeout("unix", socket, time.Second)
	if err != nil {
		return false
	}
	defer connection.Close()
	_ = connection.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := connection.Write([]byte("zPING\x00")); err != nil {
		return false
	}
	answer, _ := io.ReadAll(io.LimitReader(connection, 5))
	return strings.HasPrefix(string(answer), "PONG")
}

// parseMessageSize reads message_size_limit; 0 is Postfix's "no limit".
func parseMessageSize(value string) (int64, bool) {
	limit, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	return limit, err == nil && limit >= 0
}

// withMailVirusCompanion adds ClamAV's bridge to the packages of an install:
// ClamAV on a server with Postfix, or Postfix on a server with ClamAV. There
// is no Install or Connect of the bridge alone.
func withMailVirusCompanion(serviceID, family string, pkgs []string, postfixHere, clamAVHere bool) []string {
	if family != "apt" || !(serviceID == "clamav" && postfixHere || serviceID == "postfix" && clamAVHere) {
		return pkgs
	}
	for _, pkg := range pkgs {
		if pkg == clamAVBridgePackage {
			return pkgs
		}
	}
	return append(append([]string(nil), pkgs...), clamAVBridgePackage)
}

// clamAVAllowStart clears what a start limit left, so that a start asked for
// by a person is made. Best effort: a unit that never failed has nothing.
func clamAVAllowStart(ctx context.Context, systemctl string) {
	_, _ = clamAVSystemctl(ctx, systemctl, "reset-failed", clamAVDaemonUnit+".service", clamAVDaemonSocket)
}

// clamAVSocketFor does the socket's part of a person's Start, Stop or Restart
// of ClamAV, before the daemon's own.
func clamAVSocketFor(run mailServiceRunner, action string) error {
	verb := "start"
	switch action {
	case "start", "restart":
		_, _ = run("systemctl", "reset-failed", clamAVDaemonUnit+".service", clamAVDaemonSocket)
	case "stop":
		verb = "stop"
	default:
		return nil
	}
	if out, err := run("systemctl", "show", "--property=LoadState", clamAVDaemonSocket); err != nil || !strings.Contains(string(out), "LoadState=loaded") {
		return nil
	}
	if out, err := run("systemctl", verb, clamAVDaemonSocket); err != nil {
		return fmt.Errorf("systemctl %s %s: %s", verb, clamAVDaemonSocket, firstLine(string(out)))
	}
	return nil
}
