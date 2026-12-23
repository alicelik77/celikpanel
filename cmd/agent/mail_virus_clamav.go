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
// Two settings on ClamAV itself, both only while mail passes it:
//
//   - a start limit. Its socket starts clamd for every message; where the
//     memory is not enough that is an endless loop of starts that costs each
//     message several seconds. After four starts in fifteen minutes systemd
//     leaves it down, mail passes at once, and the mail page offers Start.
//   - with less than 8 GB of memory the signatures are renewed without a
//     second copy in memory: clamd answers nobody for about ten seconds then
//     (mail waits or passes) instead of needing 2 GB. A value the owner wrote
//     is kept, and the line is taken back with the bridge.
//
// ClamAV'ın yarısı: Postfix ile clamd arasında ClamAV'ın kendi köprüsü durur;
// panel onu kendi birimi ve ayarlarıyla iki kez çalıştırır. clamd'ye bir
// başlatma sınırı, 8 GB altında da imzaların ikinci kopya olmadan
// yenilenmesi eklenir; sahibin yazdığı değer korunur.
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
)

var (
	clamAVConfPath  = "/etc/clamav/clamd.conf"
	clamAVDropInDir = "/etc/systemd/system/clamav-daemon.service.d"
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
# Mail never stops because of the antivirus: after ten seconds without an
# answer, and for a message over MaxFileSize, the message passes unscanned.
ReadTimeout 10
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

[Service]
# The folder's group is inherited by the socket, so Postfix can use it and the
# bridge needs no group of Postfix.
ExecStartPre=+/usr/bin/install -d -o clamav -g postfix -m 2750 ` + dir + `
ExecStart=` + clamAVBridgePath + ` -c ` + mailVirusConfDir + `/%i.conf
User=clamav
Group=clamav
Restart=always
RestartSec=2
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
	return append(clamAVBridgeFiles(queue), clamAVDropIn(), clamAVReloadRecord())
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
	note = joinNotes(note, reloadNote)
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
	if reloadChanged || len(dropInChanged) > 0 {
		// This start is CelikPanel's own and must not use up the limit.
		_ = systemctl("reset-failed", clamAVDaemonUnit+".service")
		if err := systemctl("try-restart", clamAVDaemonUnit+".service"); err != nil {
			note = joinNotes(note, err.Error())
		}
	}
	return note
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
// drop-in, which removeMailVirusFiles removes with the other files.
func undoClamAVMailTuning(run postconfRunner) string {
	changed, note := takeBackClamAVReload()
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

// pingClamAV asks a running clamd whether it answers.
func pingClamAV() bool {
	connection, err := net.DialTimeout("unix", clamAVSocketPath, time.Second)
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
