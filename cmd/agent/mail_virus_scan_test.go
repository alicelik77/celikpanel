package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// virusHost is a server with Postfix (signingPostfix) and ClamAV: the files
// live below a temporary folder, systemctl is answered from units.
type virusHost struct {
	*signingPostfix
	units   map[string]mailVirusUnit
	conf    string
	failSub string
	// socketMode is what systemd says without CelikPanel's drop-in; open is
	// the socket as it stands; ownerDropIn decides over CelikPanel's.
	socketMode, ownerDropIn string
	open                    bool
	commands                []string
}

func (h *virusHost) run(name string, args ...string) ([]byte, error) {
	line := name + " " + strings.Join(args, " ")
	if h.failSub != "" && strings.Contains(line, h.failSub) {
		return []byte("refused\n"), errors.New("exit status 1")
	}
	if name != "systemctl" {
		return h.signingPostfix.run(name, args...)
	}
	h.commands = append(h.commands, line)
	if args[0] != "show" {
		h.change(args)
		return nil, nil
	}
	var blocks []string
	for _, id := range args[2:] {
		mode := h.socketMode
		if _, err := os.Stat(clamAVSocketDropIn().path); err == nil {
			mode = "0660"
		}
		dropIns := "/run/systemd/generator/clamav-daemon.socket.d/listen.conf " + clamAVSocketDropIn().path
		if h.ownerDropIn != "" {
			mode, dropIns = h.ownerDropIn, dropIns+" "+h.ownerDropInPath()
		}
		load, unit := "not-found", h.units[id]
		if unit.loaded {
			load = "loaded"
		}
		blocks = append(blocks, "Id="+id+"\nLoadState="+load+"\nUnitFileState="+unit.file+"\nActiveState="+unit.active+"\nSocketMode="+mode+"\nDropInPaths="+dropIns+"\nResult="+unit.result+"\nActiveEnterTimestampMonotonic=1000000")
	}
	return []byte(strings.Join(blocks, "\n\n") + "\n"), nil
}

func (h *virusHost) ownerDropInPath() string { return filepath.Join(filepath.Dir(h.conf), "own.conf") }

// change does to the scan's two units what systemctl would.
func (h *virusHost) change(args []string) {
	if args[0] == "try-restart" && slices.Contains(args, clamAVDaemonSocket) {
		h.open = false
	}
	for _, name := range []string{mailVirusSMTPUnit, mailVirusLocalUnit} {
		if !slices.Contains(args, name) {
			continue
		}
		unit := h.units[name]
		switch args[0] {
		case "enable":
			unit.loaded, unit.file = true, "enabled"
		case "disable", "unmask":
			unit.file = "disabled"
		case "mask":
			unit.loaded, unit.file = false, "masked"
		}
		if slices.Contains(args, "--now") {
			unit.active = map[bool]string{true: "active", false: "inactive"}[args[0] == "enable"]
		}
		h.units[name] = unit
	}
}

func (h *virusHost) ran(part string) bool {
	return slices.ContainsFunc(h.commands, func(line string) bool { return strings.Contains(line, part) })
}

func newVirusHost(t *testing.T, memoryMiB int) *virusHost {
	t.Helper()
	memoryPort25Record(t)
	dir := t.TempDir()
	host := &virusHost{signingPostfix: newSigningPostfix(), socketMode: "0666", open: true, conf: filepath.Join(dir, "clamd.conf"), units: map[string]mailVirusUnit{
		"clamav-daemon.service": {loaded: true, active: "active"}, clamAVDaemonSocket: {loaded: true, active: "active"},
		mailVirusSMTPUnit: {loaded: true, active: "active"}, mailVirusLocalUnit: {loaded: true, active: "active"},
	}}
	if err := os.WriteFile(host.conf, []byte("ScanMail true\nMaxFileSize 25M\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unitDir, confDir, write, program, queue := mailVirusUnitDir, mailVirusConfDir, mailVirusWriteConfig, mailVirusProgramHere, mailVirusQueueDir
	socketDropIn, bridgeConf, cron, open := clamAVSocketDropInDir, clamAVBridgeConfPath, clamAVUpdaterCron, clamAVSocketOpen
	confPath, dropIn, memory, ping, uptime, present := clamAVConfPath, clamAVDropInDir, clamAVMemoryMiB, clamAVPing, clamAVUptime, clamAVPresent
	signatures, spam, lookup := clamAVSignaturesPresent, panelSpamMilterEndpoint, mailServerBinaryLookup
	t.Cleanup(func() {
		clamAVSocketDropInDir, clamAVBridgeConfPath, clamAVUpdaterCron, clamAVSocketOpen = socketDropIn, bridgeConf, cron, open
		mailVirusUnitDir, mailVirusConfDir, mailVirusWriteConfig, mailVirusProgramHere, mailVirusQueueDir = unitDir, confDir, write, program, queue
		clamAVConfPath, clamAVDropInDir, clamAVMemoryMiB, clamAVPing, clamAVUptime, clamAVPresent = confPath, dropIn, memory, ping, uptime, present
		clamAVSignaturesPresent, panelSpamMilterEndpoint, mailServerBinaryLookup = signatures, spam, lookup
	})
	mailVirusUnitDir, mailVirusConfDir = dir, filepath.Join(dir, "conf")
	mailVirusWriteConfig = os.WriteFile
	mailVirusProgramHere = func(string) bool { return true }
	mailVirusQueueDir = func() string { return filepath.Join(dir, "queue") }
	clamAVConfPath, clamAVDropInDir = host.conf, filepath.Join(dir, "clamav-daemon.service.d")
	clamAVSocketDropInDir, clamAVBridgeConfPath = filepath.Join(dir, "clamav-daemon.socket.d"), filepath.Join(dir, "clamav-milter.conf")
	clamAVUpdaterCron = filepath.Join(dir, "cron")
	clamAVSocketOpen = func() bool { return host.open }
	clamAVMemoryMiB = func() (int, error) { return memoryMiB, nil }
	clamAVPing = func() bool { return true }
	clamAVUptime = func() (time.Duration, bool) { return time.Hour, true }
	clamAVPresent = func() (bool, bool) { return host.units["clamav-daemon.service"].loaded, true }
	clamAVSignaturesPresent = func() bool { return true }
	panelSpamMilterEndpoint = func() string { return rspamdMilter }
	mailServerBinaryLookup = func(string) (string, error) { return "/usr/sbin/postconf", nil }
	return host
}

func (h *virusHost) wire(t *testing.T, dkim bool) string {
	t.Helper()
	note := prepareMailVirusScan(h.run)
	smtp, local := panelVirusMilters()
	if _, _, _, err := composeAndWriteMilterChainWith(h.run, dkim, panelSpamMilterEndpoint(), smtp, local); err != nil {
		t.Fatal(err)
	}
	return note
}

func (h *virusHost) read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// The antivirus stands first on both doors, whichever spam filter is there,
// and on port 25 with OpenDKIM left out; mail that arrives over SMTP is
// refused, mail made here is dropped, and both pass what cannot be scanned.
func TestMailVirusScanStandsFirstWithEverySpamFilter(t *testing.T) {
	for _, spam := range []string{rspamdMilter, packagedSpamassMilter, ""} {
		host := newVirusHost(t, 16000)
		panelSpamMilterEndpoint = func() string { return spam }
		if note := host.wire(t, true); note != "" {
			t.Fatalf("note %q", note)
		}
		for _, list := range []string{host.main["smtpd_milters"], host.params["smtp/inet/smtpd_milters"]} {
			if entries := milterEntries(list); entries[0] != mailVirusSMTPMilter || slices.Contains(entries, mailVirusLocalMilter) || spam != "" && !slices.Contains(entries, spam) {
				t.Fatalf("spam %q: smtpd list %q", spam, list)
			}
		}
		if entries := milterEntries(host.main["non_smtpd_milters"]); entries[0] != mailVirusLocalMilter || entries[len(entries)-1] != opendkimMilter {
			t.Fatalf("local list %v", entries)
		}
		if host.main["milter_default_action"] != "accept" {
			t.Fatal("a bridge that is gone must let mail pass")
		}
	}
	host := newVirusHost(t, 16000)
	host.wire(t, false)
	smtp, local := host.read(t, mailVirusConfDir+"/smtp.conf"), host.read(t, mailVirusConfDir+"/local.conf")
	if !strings.Contains(smtp, "\nOnInfected Reject\n") || !strings.Contains(local, "\nOnInfected Blackhole\n") || strings.Contains(local, "RejectMsg") {
		t.Fatalf("actions:\n%s\n%s", smtp, local)
	}
	for _, conf := range []string{smtp, local} {
		for _, line := range []string{"OnFail Accept", "ReadTimeout 240", "MaxFileSize 25M"} {
			if !strings.Contains(conf, "\n"+line+"\n") {
				t.Fatalf("missing %q in\n%s", line, conf)
			}
		}
	}
	if !host.ran("mask --now "+clamAVPackagedBridge) || !host.ran("enable --now "+mailVirusSMTPUnit+" "+mailVirusLocalUnit) {
		t.Fatalf("units: %v", host.commands)
	}
}

// A second panel start with nothing to change restarts nothing.
func TestMailVirusScanIsQuietWhenNothingChanged(t *testing.T) {
	host := newVirusHost(t, 3900)
	host.wire(t, false)
	if !host.ran("try-restart clamav-daemon.socket clamav-daemon.service") {
		t.Fatalf("the settings were not taken: %v", host.commands)
	}
	host.commands = nil
	host.wire(t, false)
	if host.ran("restart") || host.ran("daemon-reload") {
		t.Fatalf("second start: %v", host.commands)
	}
}

// Below 8 GB the signatures are renewed without a second copy; the owner's own
// value stays, and CelikPanel's goes again, also after the package rewrote the
// file without its comments.
func TestClamAVReloadSetting(t *testing.T) {
	host := newVirusHost(t, 3900)
	before := host.read(t, host.conf)
	host.wire(t, false)
	if !strings.HasSuffix(host.read(t, host.conf), "\n"+clamAVReloadLine+"\n") {
		t.Fatalf("not written:\n%s", host.read(t, host.conf))
	}
	rewritten := before + clamAVReloadLine + "\n"
	if err := os.WriteFile(host.conf, []byte(rewritten), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := disconnectMailVirusScan(host.run, false, rspamdMilter, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got := host.read(t, host.conf); got != before {
		t.Fatalf("after the removal:\n%s", got)
	}

	host = newVirusHost(t, 3900)
	owner := "ConcurrentDatabaseReload yes\n"
	if err := os.WriteFile(host.conf, []byte(owner), 0o644); err != nil {
		t.Fatal(err)
	}
	host.wire(t, false)
	if _, err := disconnectMailVirusScan(host.run, false, rspamdMilter, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got := host.read(t, host.conf); got != owner {
		t.Fatalf("the owner's value was changed:\n%s", got)
	}

	host = newVirusHost(t, 16000)
	host.wire(t, false)
	if strings.Contains(host.read(t, host.conf), "ConcurrentDatabaseReload") {
		t.Fatal("written on a server with enough memory")
	}
}

// Taking the antivirus off mail: nothing names it any more, nothing of it is
// left, and a file the owner changed is kept and said.
func TestMailVirusScanDisconnect(t *testing.T) {
	host := newVirusHost(t, 3900)
	host.wire(t, true)
	reloads := 0
	note, err := disconnectMailVirusScan(host.run, true, rspamdMilter, func() error {
		reloads++
		if _, err := os.Stat(mailVirusUnitPath()); err != nil {
			t.Fatal("the bridge was taken away before Postfix let go of it")
		}
		return nil
	})
	if err != nil || note != "" || reloads != 1 {
		t.Fatalf("note %q err %v reloads %d", note, err, reloads)
	}
	for name, value := range map[string]string{"smtpd": host.main["smtpd_milters"], "local": host.main["non_smtpd_milters"], "port 25": host.params["smtp/inet/smtpd_milters"]} {
		if strings.Contains(value, mailVirusName) || !strings.Contains(value, rspamdMilter) {
			t.Fatalf("%s: %q", name, value)
		}
	}
	for _, file := range clamAVMailFiles("") {
		if _, err := os.Stat(file.path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("left behind: %s", file.path)
		}
	}
	if _, err := os.Stat(mailVirusConfDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the settings folder was left")
	}
	if !host.ran("disable --now "+mailVirusSMTPUnit) || !host.ran("unmask "+clamAVPackagedBridge) {
		t.Fatalf("units: %v", host.commands)
	}

	host = newVirusHost(t, 16000)
	host.wire(t, false)
	changed := mailVirusConfDir + "/smtp.conf"
	if err := os.WriteFile(changed, []byte(host.read(t, changed)+"LogClean Basic\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if note := prepareMailVirusScan(host.run); !strings.Contains(note, "was kept as it is") {
		t.Fatalf("note %q", note)
	}
	note, err = disconnectMailVirusScan(host.run, false, rspamdMilter, func() error { return nil })
	if err != nil || !strings.Contains(note, changed) {
		t.Fatalf("note %q err %v", note, err)
	}
	if _, err := os.Stat(changed); err != nil {
		t.Fatal("the owner's file was removed")
	}
}

// Postfix not taking the chain without the antivirus leaves everything as it
// was, so the removal is refused with mail still scanned.
func TestMailVirusScanDisconnectRefused(t *testing.T) {
	host := newVirusHost(t, 16000)
	host.wire(t, true)
	before := []string{host.main["smtpd_milters"], host.main["non_smtpd_milters"], host.params["smtp/inet/smtpd_milters"]}
	if _, err := disconnectMailVirusScan(host.run, true, rspamdMilter, func() error { return errors.New("refused") }); err == nil {
		t.Fatal("no error")
	}
	after := []string{host.main["smtpd_milters"], host.main["non_smtpd_milters"], host.params["smtp/inet/smtpd_milters"]}
	if !slices.Equal(before, after) {
		t.Fatalf("before %v\nafter  %v", before, after)
	}
	if _, err := os.Stat(mailVirusUnitPath()); err != nil {
		t.Fatal("the bridge was taken away")
	}
}

// A list the owner composes is his: nothing is connected, nothing of the
// package is masked; if he put CelikPanel's entry in it himself, only that
// entry leaves with the antivirus, in main.cf and in master.cf.
func TestMailVirusScanOwnersLists(t *testing.T) {
	const own = "inet:127.0.0.1:10025"
	host := newVirusHost(t, 16000)
	host.main["smtpd_milters"] = own
	host.wire(t, false)
	if host.main["smtpd_milters"] != own || host.ran("mask") {
		t.Fatalf("smtpd %q, commands %v", host.main["smtpd_milters"], host.commands)
	}
	if state := readMailVirusScanState(host.run); state.State != transport.MailVirusOwner {
		t.Fatalf("state %+v", state)
	}

	host = newVirusHost(t, 16000)
	host.wire(t, false)
	host.main["smtpd_milters"] = mailVirusSMTPMilter + ", " + own
	host.params["smtp/inet/smtpd_milters"] = own + "," + mailVirusSMTPMilter
	if state := readMailVirusScanState(host.run); state.State != transport.MailVirusScanning {
		t.Fatalf("state %+v", state)
	}
	if _, err := disconnectMailVirusScan(host.run, false, rspamdMilter, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if host.main["smtpd_milters"] != own || host.params["smtp/inet/smtpd_milters"] != own {
		t.Fatalf("main %q master %q", host.main["smtpd_milters"], host.params["smtp/inet/smtpd_milters"])
	}
}

// An antivirus removed outside CelikPanel: the next panel start takes the
// leftovers away. An unknown answer takes nothing away.
func TestMailVirusScanWithoutAntivirus(t *testing.T) {
	host := newVirusHost(t, 3900)
	host.wire(t, false)
	present := clamAVPresent
	clamAVPresent = func() (bool, bool) { return false, false }
	if note := host.wire(t, false); note == "" || !strings.Contains(host.main["smtpd_milters"], mailVirusSMTPMilter) {
		t.Fatalf("unknown: note %q list %q", note, host.main["smtpd_milters"])
	}
	clamAVPresent = present
	host.units["clamav-daemon.service"] = mailVirusUnit{}
	host.wire(t, false)
	if strings.Contains(host.main["smtpd_milters"]+host.main["non_smtpd_milters"], mailVirusName) {
		t.Fatalf("still named: %v", host.main)
	}
	if _, err := os.Stat(mailVirusUnitPath()); err == nil {
		t.Fatal("the unit was left")
	}
}

func TestMailVirusScanStates(t *testing.T) {
	stopped := func(result string) mailVirusUnit {
		return mailVirusUnit{loaded: true, active: "failed", result: result}
	}
	for _, test := range []struct {
		name          string
		change        func(*virusHost)
		state, reason string
	}{
		{"scanning", func(*virusHost) {}, transport.MailVirusScanning, ""},
		{"loading", func(h *virusHost) {
			clamAVPing = func() bool { return false }
			clamAVUptime = func() (time.Duration, bool) { return 20 * time.Second, true }
		}, transport.MailVirusStarting, ""},
		{"silent", func(h *virusHost) { clamAVPing = func() bool { return false } }, transport.MailVirusStopped, transport.MailVirusReasonSilent},
		{"stopped", func(h *virusHost) {
			h.units["clamav-daemon.service"] = mailVirusUnit{loaded: true, active: "inactive", result: "success"}
			clamAVPing = func() bool { t.Error("asked a stopped ClamAV, which would start it"); return false }
		}, transport.MailVirusStopped, ""},
		{"out of memory", func(h *virusHost) { h.units["clamav-daemon.service"] = stopped("oom-kill") }, transport.MailVirusStopped, transport.MailVirusReasonMemory},
		{"again and again", func(h *virusHost) {
			h.units["clamav-daemon.service"] = stopped("exit-code")
			h.units[clamAVDaemonSocket] = stopped("service-start-limit-hit")
		}, transport.MailVirusStopped, transport.MailVirusReasonRepeated},
		{"signatures", func(h *virusHost) {
			h.units["clamav-daemon.service"] = mailVirusUnit{loaded: true, active: "inactive"}
			clamAVSignaturesPresent = func() bool { return false }
		}, transport.MailVirusSignatures, ""},
		{"bridge stopped", func(h *virusHost) { h.units[mailVirusLocalUnit] = stopped("exit-code") }, transport.MailVirusNotConnected, ""},
		{"not in the list", func(h *virusHost) { h.main["non_smtpd_milters"] = rspamdMilter }, transport.MailVirusNotConnected, ""},
		{"never connected, no bridge package", func(h *virusHost) {
			_ = os.Remove(clamAVDropIn().path)
			mailVirusProgramHere = func(string) bool { return false }
		}, transport.MailVirusBridgeMissing, ""},
		{"bridge package taken away by hand", func(h *virusHost) { mailVirusProgramHere = func(string) bool { return false } }, transport.MailVirusSwitchedOff, ""},
		{"port 25 has the owner's own list", func(h *virusHost) { h.params["smtp/inet/smtpd_milters"] = "inet:127.0.0.1:10025" }, transport.MailVirusOwner, ""},
		{"port 25 has no filter at all", func(h *virusHost) { h.params["smtp/inet/smtpd_milters"] = "" }, transport.MailVirusOwner, ""},
		{"port 25's own list scans too", func(h *virusHost) {
			h.params["smtp/inet/smtpd_milters"] = "inet:127.0.0.1:10025," + mailVirusSMTPMilter
		}, transport.MailVirusScanning, ""},
		{"disabled by hand", func(h *virusHost) { h.change([]string{"disable", "--now", mailVirusSMTPUnit, mailVirusLocalUnit}) }, transport.MailVirusSwitchedOff, ""},
		{"one masked by hand", func(h *virusHost) { h.change([]string{"mask", mailVirusLocalUnit}) }, transport.MailVirusSwitchedOff, ""},
		{"no antivirus", func(h *virusHost) { h.units["clamav-daemon.service"] = mailVirusUnit{} }, transport.MailVirusNoAntivirus, ""},
		{"no mail", func(h *virusHost) {
			mailServerBinaryLookup = func(string) (string, error) { return "", errors.New("none") }
		}, transport.MailVirusNoMailServer, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := newVirusHost(t, 16000)
			host.defaults["message_size_limit"] = "10240000"
			host.wire(t, false)
			host.commands = nil
			test.change(host)
			got := readMailVirusScanState(host.run)
			if got.State != test.state || got.Reason != test.reason {
				t.Fatalf("got %+v", got)
			}
			if got.MailServer && (!got.MessageLimitKnown || got.MessageLimitBytes != 10240000 || got.ScanLimitBytes != 25<<20) {
				t.Fatalf("limits %+v", got)
			}
			for _, command := range host.commands {
				if !strings.HasPrefix(command, "systemctl show") {
					t.Fatalf("reading the state changed something: %s", command)
				}
			}
		})
	}
}

// A scan its owner switched off by hand stays off at every start and every
// mail setup, with everything else as it was, until a person presses Connect.
func TestMailVirusScanSwitchedOffByHandStaysOff(t *testing.T) {
	both := []string{mailVirusSMTPUnit, mailVirusLocalUnit}
	for name, off := range map[string]func(*virusHost){
		"disabled":        func(h *virusHost) { h.change(append([]string{"disable", "--now"}, both...)) },
		"one disabled":    func(h *virusHost) { h.change([]string{"disable", "--now", mailVirusSMTPUnit}) },
		"masked":          func(h *virusHost) { h.change(append([]string{"mask", "--now"}, both...)) },
		"package removed": func(h *virusHost) { mailVirusProgramHere = func(string) bool { return false } },
	} {
		t.Run(name, func(t *testing.T) {
			host := newVirusHost(t, 3900)
			host.wire(t, true)
			lists := []string{host.main["smtpd_milters"], host.main["non_smtpd_milters"], host.params["smtp/inet/smtpd_milters"]}
			conf := host.read(t, host.conf)
			off(host)
			units := map[string]mailVirusUnit{both[0]: host.units[both[0]], both[1]: host.units[both[1]]}
			for start := 0; start < 2; start++ {
				host.commands = nil
				if note := host.wire(t, true); !strings.Contains(note, "by hand") {
					t.Fatalf("note %q", note)
				}
				for _, command := range host.commands {
					if !strings.HasPrefix(command, "systemctl show") {
						t.Fatalf("the start did %s", command)
					}
				}
				if host.units[both[0]] != units[both[0]] || host.units[both[1]] != units[both[1]] {
					t.Fatalf("units %+v", host.units)
				}
			}
			if got := []string{host.main["smtpd_milters"], host.main["non_smtpd_milters"], host.params["smtp/inet/smtpd_milters"]}; !slices.Equal(got, lists) || host.read(t, host.conf) != conf {
				t.Fatalf("taken back: %v", got)
			}
			if state := readMailVirusScanState(host.run); state.State != transport.MailVirusSwitchedOff || state.Component != "clamav" {
				t.Fatalf("state %+v", state)
			}

			// Connect: the install brings the package, then the wiring.
			mailVirusProgramHere = func(string) bool { return true }
			if note := switchMailVirusScanOn(host.run); note != "" {
				t.Fatalf("note %q", note)
			}
			host.wire(t, true)
			if state := readMailVirusScanState(host.run); state.State != transport.MailVirusScanning {
				t.Fatalf("after Connect: %+v, units %+v", state, host.units)
			}
			// From here it is the owner's to switch off again.
			host.change(append([]string{"disable", "--now"}, both...))
			host.wire(t, true)
			if state := readMailVirusScanState(host.run); state.State != transport.MailVirusSwitchedOff {
				t.Fatalf("switched off again: %+v", state)
			}
		})
	}
}

// CelikPanel's own connect, removal or Connect that stopped halfway is not the
// owner's hand: the next start finishes it.
func TestMailVirusScanHalfFinishedConnectIsFinished(t *testing.T) {
	never := func(h *virusHost) {
		h.units[mailVirusSMTPUnit], h.units[mailVirusLocalUnit] = mailVirusUnit{}, mailVirusUnit{}
	}
	disabled := func(h *virusHost) {
		h.change([]string{"disable", "--now", mailVirusSMTPUnit, mailVirusLocalUnit})
	}
	for name, halfway := range map[string]func(*testing.T, *virusHost){
		"files written, units not enabled": func(t *testing.T, h *virusHost) {
			never(h)
			h.failSub = "enable --now"
			if note := h.wire(t, false); !strings.Contains(note, "did not start") {
				t.Fatalf("note %q", note)
			}
			disabled(h)
		},
		"stopped before the first command": func(t *testing.T, h *virusHost) {
			never(h)
			if _, _, err := writeMailVirusFiles(clamAVBridgeFiles(mailVirusQueueDir())); err != nil {
				t.Fatal(err)
			}
			disabled(h)
		},
		"removal stopped after the units": func(t *testing.T, h *virusHost) {
			h.wire(t, false)
			removeOwnMailVirusFile(clamAVDropIn().path)
			disabled(h)
		},
		"Connect stopped before the wiring": func(t *testing.T, h *virusHost) {
			h.wire(t, false)
			disabled(h)
			h.failSub = "systemctl enable"
			if note := switchMailVirusScanOn(h.run); note == "" {
				t.Fatal("no note")
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			host := newVirusHost(t, 16000)
			halfway(t, host)
			if state := readMailVirusScanState(host.run); state.State != transport.MailVirusNotConnected {
				t.Fatalf("halfway: %+v", state)
			}
			host.failSub = ""
			if note := host.wire(t, false); note != "" {
				t.Fatalf("note %q", note)
			}
			if state := readMailVirusScanState(host.run); state.State != transport.MailVirusScanning {
				t.Fatalf("after the start: %+v", state)
			}
		})
	}
}

// Whether it is switched off could not be read: nothing is touched.
func TestMailVirusScanUnreadUnitsAreLeft(t *testing.T) {
	host := newVirusHost(t, 16000)
	host.wire(t, false)
	host.commands, host.failSub = nil, "systemctl show"
	if note := host.wire(t, false); !strings.Contains(note, "left as it is") || len(host.commands) != 0 {
		t.Fatalf("note %q commands %v", note, host.commands)
	}
}

// A removal that starts removes the sign of a finished connect first.
func TestMailVirusScanRemovalTakesTheSignFirst(t *testing.T) {
	host := newVirusHost(t, 16000)
	host.wire(t, false)
	seen := false
	removeMailVirusFiles(func(name string, args ...string) ([]byte, error) {
		if args[0] == "disable" {
			seen = true
			if clamAVMailConnected() {
				t.Error("the units were disabled before the sign was gone")
			}
		}
		return host.run(name, args...)
	})
	if !seen {
		t.Fatal("nothing was disabled")
	}
}

func TestMailVirusCompanionPackage(t *testing.T) {
	for _, test := range []struct {
		id, family      string
		postfix, clamav bool
		want            bool
	}{
		{"clamav", "apt", true, false, true}, {"clamav", "apt", false, false, false},
		{"postfix", "apt", false, true, true}, {"postfix", "apt", false, false, false},
		{"clamav", "pacman", true, false, false}, {"dovecot", "apt", true, true, false},
	} {
		got := withMailVirusCompanion(test.id, test.family, []string{"x"}, test.postfix, test.clamav)
		if slices.Contains(got, clamAVBridgePackage) != test.want {
			t.Errorf("%+v: %v", test, got)
		}
	}
}

// The removal of ClamAV names the bridge's package, so nothing of it stays and
// nothing unexpected goes with it; Postfix takes it only where CelikPanel runs it.
func TestMailVirusBridgePackageLeavesWithClamAV(t *testing.T) {
	newVirusHost(t, 16000)
	ops := serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(string) bool { return true },
		unitExists:          func(string) bool { return false },
		unitsMatching:       func(string) []string { return nil },
	}
	names := func(id string) []string {
		work, refusal := planServiceRemovalWork(core.GetManagedServiceByID(id), "", ops)
		if refusal != "" {
			t.Fatal(refusal)
		}
		return work.request.Packages
	}
	if got := names("clamav"); !slices.Contains(got, clamAVBridgePackage) {
		t.Fatalf("clamav: %v", got)
	}
	if got := names("postfix"); slices.Contains(got, clamAVBridgePackage) {
		t.Fatalf("postfix with the owner's bridge: %v", got)
	}
	if err := os.WriteFile(mailVirusUnitPath(), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := names("postfix"); !slices.Contains(got, clamAVBridgePackage) {
		t.Fatalf("postfix: %v", got)
	}
}

// Mail that cannot be taken off the antivirus refuses its removal before
// anything is stopped.
func TestRemovalRefusedWhileMailIsStillConnected(t *testing.T) {
	stops := 0
	ops := serviceUninstallOps{
		detectPackageFamily: func() string { return "apt" },
		packageInstalled:    func(string) bool { return true },
		unitExists:          func(string) bool { return true },
		unitsMatching:       func(string) []string { return nil },
		disableUnit:         func(string) error { stops++; return nil },
		beforeStop:          func() error { return errors.New("Postfix refused") },
		removePackages: func(_ string, _ packageRemovalRequest, hooks removalHooks) (packageRemovalPlan, string, error) {
			return packageRemovalPlan{}, "", hooks.stop()
		},
	}
	var resp UninstallServiceResponse
	if err := (&Agent{}).uninstallServiceWithOps(&InstallServiceRequest{ID: "clamav"}, &resp, ops); err != nil {
		t.Fatal(err)
	}
	if resp.Removed || resp.ErrorCode != errCodeRemovalMailStillConnected || resp.MutationApplied || resp.PartialSuccess || stops != 0 {
		t.Fatalf("%+v, stops %d", resp, stops)
	}
}

// The lines Postfix 3.10 writes when a filter refuses or drops a message.
func TestDeliveryLookupShowsFilterRefusalAndDrop(t *testing.T) {
	scan := newDeliveryScan("example.test", "")
	for _, line := range []string{
		`2026-12-23T10:19:33+03:00 mail postfix/cleanup[3365]: 05F00E230: milter-reject: END-OF-MESSAGE from unknown[198.51.100.7]: 5.7.1 Message refused: a virus was found (Eicar-Test-Signature); from=<bob@sender.example> to=<alice@example.test> proto=SMTP`,
		`2026-12-23T10:19:33+03:00 mail postfix/cleanup[3365]: 221A3E230: milter-discard: END-OF-MESSAGE from localhost[127.0.0.1]: milter triggers DISCARD action; from=<site@example.test> to=<bob@elsewhere.example>`,
		`2026-12-23T10:19:33+03:00 mail postfix/cleanup[3365]: 321A3E230: milter-discard: END-OF-MESSAGE from localhost[127.0.0.1]: milter triggers DISCARD action; from=<a@other.example> to=<b@elsewhere.example>`,
	} {
		scan.add(line)
	}
	entries := scan.result().Entries
	if len(entries) != 2 {
		t.Fatalf("%+v", entries)
	}
	refused, dropped := entries[0], entries[1]
	if refused.Status != "refused" || refused.Direction != "in" || refused.To != "alice@example.test" || !strings.Contains(refused.Reason, "Eicar-Test-Signature") {
		t.Errorf("refused %+v", refused)
	}
	if dropped.Status != "dropped" || dropped.Direction != "out" || dropped.To != "bob@elsewhere.example" {
		t.Errorf("dropped %+v", dropped)
	}
}

// The packages' real texts (spamass-milter 0.4.0-5 on Ubuntu 26.04, 0.4.0-2 on
// Debian 13): SOCKET= is a comment in the defaults file and the launcher
// decides. Both used to give nothing, so no message reached SpamAssassin.
func TestSpamassMilterEndpointOnThePackagesTexts(t *testing.T) {
	const defaults = `# spamass-milt startup defaults

# OPTIONS are passed directly to spamass-milter.
# man spamass-milter for details

# Non-standard configuration notes:
# See README.Debian if you use the -x option with sendmail
# You should not pass the -d option in OPTIONS; use SOCKET for that.

# Default, use the spamass-milter user as the default user, ignore
# messages from localhost
OPTIONS="-u spamass-milter -i 127.0.0.1"

# Reject emails with spamassassin scores > 15.
#OPTIONS="${OPTIONS} -r 15"

# Do not modify Subject:, Content-Type: or body.
#OPTIONS="${OPTIONS} -m"

######################################
# If /usr/sbin/postfix is executable, the following are set by
# default. You can override them by uncommenting and changing them
# here.
######################################
# SOCKET="/var/spool/postfix/spamass/spamass.sock"
# SOCKETOWNER="postfix:postfix"
# SOCKETMODE="0660"
######################################
`
	const ubuntuCommand = `{ path=/usr/lib/spamass-milter/spamass-milter_wrapper ; argv[]=/usr/lib/spamass-milter/spamass-milter_wrapper ; ignore_errors=no ; start_time=[n/a] ; stop_time=[n/a] ; pid=0 ; code=(null) ; status=0/0 }`
	const ubuntuLauncher = `SOCKET="${RUNTIME_DIRECTORY:-/var/run/spamass}"/spamass.sock
SOCKETMODE=""
SOCKETOWNER=""
if [ -x /usr/sbin/postfix ]; then
    SOCKET="/var/spool/postfix/spamass/spamass.sock"
    SOCKETOWNER="spamass-milter:postfix"
    SOCKETMODE="0660"
fi;
`
	const debianCommand = `{ path=/etc/init.d/spamass-milter ; argv[]=/etc/init.d/spamass-milter start ; ignore_errors=no ; start_time=[n/a] ; stop_time=[n/a] ; pid=0 ; code=(null) ; status=0/0 }`
	const debianLauncher = `SOCKET=/var/run/spamass/spamass.sock
PIDFILE=/var/run/spamass/spamass.pid
if [ -x /usr/lib/sm.bin/sendmail ]; then
    SOCKET=/var/run/sendmail/spamass.sock
    SOCKETMODE="0600"
fi;
if [ -x /usr/sbin/postfix ]; then
    SOCKET="/var/spool/postfix/spamass/spamass.sock"
    SOCKETOWNER="postfix:postfix"
    SOCKETMODE="0660"
fi;
`
	const ubuntuPath, debianPath = "/usr/lib/spamass-milter/default_variables.sh", "/etc/init.d/spamass-milter"
	for _, test := range []struct {
		name, command string
		files         map[string]string
		queue, want   string
	}{
		{"Ubuntu 26.04", ubuntuCommand, map[string]string{"/etc/default/spamass-milter": defaults, ubuntuPath: ubuntuLauncher}, "/var/spool/postfix", packagedSpamassMilter},
		{"Debian 13", debianCommand, map[string]string{"/etc/default/spamass-milter": defaults, debianPath: debianLauncher}, "/var/spool/postfix", packagedSpamassMilter},
		{"the owner's socket", debianCommand, map[string]string{"/etc/default/spamass-milter": defaults + "SOCKET=/run/own/spam.sock\n", debianPath: debianLauncher}, "/var/spool/postfix", "unix:/run/own/spam.sock"},
		{"a unit with -p", `{ path=/usr/sbin/spamass-milter ; argv[]=/usr/sbin/spamass-milter -p /run/spamass-milter/spamass-milter.sock -g postfix ; }`, nil, "/var/spool/postfix", "unix:/run/spamass-milter/spamass-milter.sock"},
		{"nothing known", debianCommand, nil, "/var/spool/postfix", ""},
	} {
		if got := spamassMilterEndpointFrom(test.command, func(path string) string { return test.files[path] }, test.queue); got != test.want {
			t.Errorf("%s: %q, want %q", test.name, got, test.want)
		}
	}
	// Once SpamAssassin is gone its entry must still be CelikPanel's, or the
	// chain would keep naming a socket that is not there.
	if !milterListPanelComposed(opendkimMilter+", "+packagedSpamassMilter, "") {
		t.Error("the written entry is taken for the owner's after the removal")
	}
}

// Only root and the group clamav reach ClamAV once mail passes it, whether
// systemd or clamd itself makes the socket; what the owner set himself stays.
func TestClamAVSocketIsClosedToOtherAccounts(t *testing.T) {
	restarts := "try-restart clamav-daemon.socket clamav-daemon.service"
	for _, test := range []struct {
		name, mode, owner string
		written, restart  bool
	}{
		{"the package's", "0666", "", true, true},
		{"already closed", "0660", "", false, false},
		{"the owner opened it in a drop-in", "0666", "0666", false, true},
		{"the owner closed it in a drop-in", "0666", "0600", false, false},
	} {
		host := newVirusHost(t, 16000)
		host.socketMode, host.ownerDropIn, host.open = test.mode, test.owner, test.mode == "0666" && test.owner != "0600"
		if test.owner != "" {
			if err := os.WriteFile(host.ownerDropInPath(), []byte("[Socket]\nSocketMode = "+test.owner+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			// Written before he opened it: it must not stand over his.
			if test.owner == "0666" {
				if _, _, err := writeMailVirusFiles([]mailVirusFile{clamAVSocketDropIn()}); err != nil {
					t.Fatal(err)
				}
			}
		}
		if note := host.wire(t, false); note != "" {
			t.Fatalf("%s: note %q", test.name, note)
		}
		if _, err := os.Stat(clamAVSocketDropIn().path); (err == nil) != test.written {
			t.Errorf("%s: drop-in %v", test.name, err)
		}
		if host.ran(restarts) != test.restart {
			t.Errorf("%s: %v", test.name, host.commands)
		}
		if strings.Contains(host.read(t, host.conf), clamAVSocketModeKey) {
			t.Errorf("%s: clamd.conf was changed", test.name)
		}
		host.commands = nil
		host.wire(t, false)
		if host.ran("restart") {
			t.Errorf("%s: the second start: %v", test.name, host.commands)
		}
		if _, err := disconnectMailVirusScan(host.run, false, rspamdMilter, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(clamAVSocketDropInDir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: left behind", test.name)
		}
	}

	for name, test := range map[string]struct{ before, during string }{
		"the package's":      {"LocalSocket /x\nLocalSocketMode 666\nUser clamav\n", "LocalSocket /x\nLocalSocketMode 660\nUser clamav\n"},
		"no line":            {"LocalSocket /x\n", "LocalSocket /x\nLocalSocketMode 660\n"},
		"the owner's closed": {"LocalSocketMode 600\n", "LocalSocketMode 600\n"},
	} {
		host := newVirusHost(t, 16000)
		host.units[clamAVDaemonSocket] = mailVirusUnit{file: "masked"}
		if err := os.WriteFile(host.conf, []byte(test.before), 0o644); err != nil {
			t.Fatal(err)
		}
		host.wire(t, false)
		if got := host.read(t, host.conf); got != test.during {
			t.Errorf("%s: %q", name, got)
		}
		if !host.ran("try-restart clamav-daemon.service") || host.ran(restarts) {
			t.Errorf("%s: %v", name, host.commands)
		}
		host.open = false
		host.wire(t, false)
		if _, err := disconnectMailVirusScan(host.run, false, rspamdMilter, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		if got := host.read(t, host.conf); got != test.before {
			t.Errorf("%s: after the removal %q", name, got)
		}
		if _, err := os.Stat(mailVirusConfDir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s: left behind", name)
		}
	}

	// Opened again by the owner after CelikPanel closed it: his.
	host := newVirusHost(t, 16000)
	host.units[clamAVDaemonSocket] = mailVirusUnit{}
	host.wire(t, false)
	open := strings.Replace(host.read(t, host.conf), clamAVSocketModeLine, "LocalSocketMode 666", 1)
	if err := os.WriteFile(host.conf, []byte(open), 0o644); err != nil {
		t.Fatal(err)
	}
	host.commands = nil
	host.wire(t, false)
	if host.read(t, host.conf) != open || host.ran("restart") {
		t.Errorf("overruled: %v\n%s", host.commands, host.read(t, host.conf))
	}
}

// ClamAV's own bridge, connected by the owner: removing ClamAV is refused with
// the place of his entry, and nothing is changed.
func TestRemovalRefusedWhileTheOwnersFilterUsesTheAntivirus(t *testing.T) {
	for name, test := range map[string]struct {
		socket, main, master string
		want                 []string
	}{
		"main.cf, below Postfix's folder": {"/var/spool/postfix/clamav/clamav-milter.ctl", "unix:/clamav/clamav-milter.ctl", "",
			[]string{"/etc/postfix/main.cf: smtpd_milters: unix:/clamav/clamav-milter.ctl"}},
		"master.cf, a port of its own": {"inet:7357@localhost", "", "inet:127.0.0.1:7357",
			[]string{"/etc/postfix/master.cf: submission/inet/smtpd_milters: inet:127.0.0.1:7357"}},
		"a socket under another name": {"/run/scan/a.sock", "inet:127.0.0.1:10025, unix:/run/scan/a.sock", "",
			[]string{"/etc/postfix/main.cf: smtpd_milters: unix:/run/scan/a.sock"}},
		"another server's ClamAV": {"inet:7357", "inet:192.0.2.9:7357", "", nil},
		"another filter":          {"/run/clamav/clamav-milter.ctl", "inet:127.0.0.1:10025", "", nil},
	} {
		host := newVirusHost(t, 16000)
		if err := os.WriteFile(clamAVBridgeConfPath, []byte("MilterSocket "+test.socket+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		host.wire(t, false)
		if test.main != "" {
			host.main["smtpd_milters"] = test.main
		}
		if test.master != "" {
			host.params["submission/inet/smtpd_milters"] = test.master
		}
		if got, err := ownerAntivirusFilters(host.run); err != nil || !slices.Equal(got, test.want) {
			t.Errorf("%s: %v %v", name, got, err)
		}
	}
	refusal := mailVirusRemovalRefusal("ClamAV", &packageRemovalRefusal{Code: errCodeRemovalOwnerMailFilter, Details: []string{"x"}})
	if refusal.Code != errCodeRemovalOwnerMailFilter || len(refusal.Details) != 1 {
		t.Errorf("%+v", refusal)
	}
}

// A signature updater its owner switched off is said, unless the package's
// timer or cron does the work; CelikPanel's own operation leaves it off.
func TestClamAVUpdaterSwitchedOff(t *testing.T) {
	for name, test := range map[string]struct {
		updater, timer mailVirusUnit
		cron, want     bool
	}{
		"runs":             {mailVirusUnit{file: "enabled", active: "active"}, mailVirusUnit{}, false, false},
		"disabled":         {mailVirusUnit{file: "disabled", active: "inactive"}, mailVirusUnit{file: "disabled"}, false, true},
		"masked":           {mailVirusUnit{file: "masked", active: "inactive"}, mailVirusUnit{}, false, true},
		"the timer does":   {mailVirusUnit{file: "disabled", active: "inactive"}, mailVirusUnit{file: "enabled", active: "active"}, false, false},
		"cron does":        {mailVirusUnit{file: "disabled", active: "inactive"}, mailVirusUnit{}, true, false},
		"nothing is known": {mailVirusUnit{}, mailVirusUnit{}, false, false},
	} {
		host := newVirusHost(t, 16000)
		host.wire(t, false)
		host.units[clamAVFreshclamDaemon], host.units[clamAVFreshclamOnceTimer] = test.updater, test.timer
		if test.cron {
			if err := os.WriteFile(clamAVUpdaterCron, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if state := readMailVirusScanState(host.run); state.State != transport.MailVirusScanning || (state.UpdaterOff == clamAVUpdaterUnit) != test.want {
			t.Errorf("%s: %+v", name, state)
		}
	}
	keep := clamAVSystemctl
	t.Cleanup(func() { clamAVSystemctl = keep })
	for state, want := range map[string]bool{"enabled": false, "disabled": true, "masked": true, "masked-runtime": true} {
		clamAVSystemctl = func(context.Context, string, ...string) ([]byte, error) {
			return []byte("UnitFileState=" + state + "\n"), nil
		}
		if got := clamAVHelperLeftOff(context.Background(), "systemctl", clamAVUpdaterUnit); got != want {
			t.Errorf("%s: %v", state, got)
		}
	}
}
