package main

import (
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
	units    map[string]mailVirusUnit
	conf     string
	failSub  string
	commands []string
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
		return nil, nil
	}
	var blocks []string
	for _, id := range args[2:] {
		load, unit := "not-found", h.units[id]
		if unit.loaded {
			load = "loaded"
		}
		blocks = append(blocks, "Id="+id+"\nLoadState="+load+"\nActiveState="+unit.active+"\nResult="+unit.result+"\nActiveEnterTimestampMonotonic=1000000")
	}
	return []byte(strings.Join(blocks, "\n\n") + "\n"), nil
}

func (h *virusHost) ran(part string) bool {
	return slices.ContainsFunc(h.commands, func(line string) bool { return strings.Contains(line, part) })
}

func newVirusHost(t *testing.T, memoryMiB int) *virusHost {
	t.Helper()
	memoryPort25Record(t)
	dir := t.TempDir()
	host := &virusHost{signingPostfix: newSigningPostfix(), conf: filepath.Join(dir, "clamd.conf"), units: map[string]mailVirusUnit{
		"clamav-daemon.service": {loaded: true, active: "active"}, clamAVDaemonSocket: {loaded: true, active: "active"},
		mailVirusSMTPUnit: {loaded: true, active: "active"}, mailVirusLocalUnit: {loaded: true, active: "active"},
	}}
	if err := os.WriteFile(host.conf, []byte("ScanMail true\nMaxFileSize 25M\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	unitDir, confDir, write, program, queue := mailVirusUnitDir, mailVirusConfDir, mailVirusWriteConfig, mailVirusProgramHere, mailVirusQueueDir
	confPath, dropIn, memory, ping, uptime, present := clamAVConfPath, clamAVDropInDir, clamAVMemoryMiB, clamAVPing, clamAVUptime, clamAVPresent
	signatures, spam, lookup := clamAVSignaturesPresent, panelSpamMilterEndpoint, mailServerBinaryLookup
	t.Cleanup(func() {
		mailVirusUnitDir, mailVirusConfDir, mailVirusWriteConfig, mailVirusProgramHere, mailVirusQueueDir = unitDir, confDir, write, program, queue
		clamAVConfPath, clamAVDropInDir, clamAVMemoryMiB, clamAVPing, clamAVUptime, clamAVPresent = confPath, dropIn, memory, ping, uptime, present
		clamAVSignaturesPresent, panelSpamMilterEndpoint, mailServerBinaryLookup = signatures, spam, lookup
	})
	mailVirusUnitDir, mailVirusConfDir = dir, filepath.Join(dir, "conf")
	mailVirusWriteConfig = os.WriteFile
	mailVirusProgramHere = func(string) bool { return true }
	mailVirusQueueDir = func() string { return filepath.Join(dir, "queue") }
	clamAVConfPath, clamAVDropInDir = host.conf, filepath.Join(dir, "clamav-daemon.service.d")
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
		if entries := milterEntries(host.main["non_smtpd_milters"]); entries[0] != mailVirusLocalMilter || entries[1] != opendkimMilter {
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
		for _, line := range []string{"OnFail Accept", "ReadTimeout 10", "MaxFileSize 25M"} {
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
	if !host.ran("try-restart clamav-daemon.service") {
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
		{"no bridge package", func(h *virusHost) { mailVirusProgramHere = func(string) bool { return false } }, transport.MailVirusBridgeMissing, ""},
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
