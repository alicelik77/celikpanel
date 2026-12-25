package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The VPN rules guard (alpha.165): what its text holds, for which
// configurations it is made, how it is put in place and how its state is
// read. The script's runs are in vpn_rules_guard_linux_test.go.

// TestVPNGuardScriptCarriesTheConfigurationsExactLines: the script's copies
// of the two lines are byte for byte the lines CelikPanel writes into the
// configuration for that interface (vpnForwardFilterPreUp, the pinned
// filter line, and vpnConfigPostUpLine), and what it runs for each is that
// line's value exactly as wg-quick runs it; nothing in the script reads a
// command out of the configuration; it reads nft in the C locale.
func TestVPNGuardScriptCarriesTheConfigurationsExactLines(t *testing.T) {
	for _, wan := range []string{"eth0", "ens3", "enp1s0.100", "br-lan_1"} {
		script := renderVPNGuardScript(wan)
		filterLine, masqueradeLine := vpnForwardFilterPreUp(wan), vpnConfigPostUpLine(wan)
		for name, want := range map[string]string{
			"filter copy":     "filter_line=$(cat <<'" + vpnGuardLineEnd + "'\n" + filterLine + "\n" + vpnGuardLineEnd + "\n)\n",
			"masquerade copy": "masquerade_line=$(cat <<'" + vpnGuardLineEnd + "'\n" + masqueradeLine + "\n" + vpnGuardLineEnd + "\n)\n",
			"masquerade rule": "masquerade_rule=$(cat <<'" + vpnGuardLineEnd + "'\n" + `ip saddr 10.8.0.0/24 oifname "` + wan + `" masquerade comment "celikpanel-vpn-managed"` + "\n" + vpnGuardLineEnd + "\n)\n",
			"filter run":      "run_filter() {\n" + strings.TrimPrefix(filterLine, "PreUp = ") + "\n}\n",
			"masquerade run":  "run_masquerade() {\n" + strings.TrimPrefix(masqueradeLine, "PostUp = ") + "\n}\n",
			"C locale":        "\nLC_ALL=C\nexport PATH LC_ALL\n",
			"the interface":   "this guard carries for " + wan + " exactly",
		} {
			if strings.Count(script, want) < 1 || (name != "the interface" && strings.Count(script, want) != 1) {
				t.Fatalf("%s: the script does not hold the %s exactly once", wan, name)
			}
		}
		// The pinned filter line is what the copy holds (version 1).
		if wan == "eth0" && !strings.Contains(script, "\n"+filterLineV1Eth0+"\n") {
			t.Fatal("the copy is not the pinned filter line")
		}
		// No line of the configuration is ever run: no eval, no source, no
		// sh -c; the section is read once into a variable that only printf
		// prints; the only places nft runs are the two copies' values and
		// the read of the table.
		for _, never := range []string{"eval ", "source ", ". \"$conf\"", "sh -c", "bash", "`", "$(cat \"$conf\")", "echo "} {
			if strings.Contains(script, never) {
				t.Fatalf("%s: the script holds %q", wan, never)
			}
		}
		if strings.Count(script, "$(section)") != 1 || !strings.Contains(script, "\tsec=$(section)\n") ||
			strings.Count(script, "$sec") != strings.Count(script, "printf '%s\\n' \"$sec\"") {
			t.Fatal("the section is used other than as text")
		}
		if strings.Count(script, "$(nft ") != 1 || strings.Count(script, "listing=$(nft list table inet celikpanel_vpn 2>&1)") != 1 {
			t.Fatal("nft is read for more than the table")
		}
		// It starts, stops and restarts nothing: the only systemctl it runs
		// is the read of the VPN unit's state.
		for _, line := range strings.Split(script, "\n") {
			if strings.HasPrefix(strings.TrimLeft(line, "\t "), "systemctl") {
				t.Fatalf("the script runs %q", line)
			}
		}
		if strings.Count(script, "$(systemctl ") != 1 || !strings.Contains(script, "$(systemctl is-active wg-quick@wg0 2>/dev/null)") {
			t.Fatal("the script runs systemctl for more than the read of the VPN unit's state")
		}
		if strings.Count(script, "| grep -F -x -q -e \"$1\"") != 1 {
			t.Fatal("a line is not compared as a fixed, whole line")
		}
		// It never writes the configuration.
		for _, write := range []string{"> \"$conf\"", ">> \"$conf\"", "sed -i", "tee "} {
			if strings.Contains(script, write) {
				t.Fatalf("the script writes with %q", write)
			}
		}
		// The filter comes before the masquerade line, and is found whole
		// before it runs.
		filterAt, wholeAt, masqueradeAt := strings.Index(script, "said=$(run_filter 2>&1)"), strings.Index(script, `if [ "$chains" -ne 3 ]; then`),
			strings.Index(script, "said=$(run_masquerade 2>&1)")
		if filterAt < 0 || !(filterAt < wholeAt && wholeAt < masqueradeAt) {
			t.Fatal("the masquerade line runs before the filter is found whole")
		}
		// It ends with failure exactly where it could not: the file or nft
		// unreadable, nft missing, a line refused or not found back.
		if strings.Count(script, "exit 1") != 7 {
			t.Fatalf("exit 1 appears %d times", strings.Count(script, "exit 1"))
		}
	}
}

// TestVPNGuardFilesAreSealed: every guard file carries the digest of its
// text; a changed byte is the owner's change.
func TestVPNGuardFilesAreSealed(t *testing.T) {
	for _, file := range vpnGuardFiles("eth0") {
		if !vpnGuardIntact([]byte(file.text)) {
			t.Fatalf("%s is not read as CelikPanel's own", file.path)
		}
		at := strings.LastIndex(file.text, "CelikPanel")
		changed := file.text[:at] + "Celikpanel" + file.text[at+len("CelikPanel"):]
		if vpnGuardIntact([]byte(changed)) {
			t.Fatalf("%s: a changed text is read as CelikPanel's", file.path)
		}
		if vpnGuardIntact([]byte(strings.TrimSuffix(file.text, "\n") + "\n# mine\n")) {
			t.Fatalf("%s: an added line is read as CelikPanel's", file.path)
		}
	}
	if !strings.HasPrefix(renderVPNGuardScript("eth0"), "#!/bin/sh\n"+vpnGuardHeader) {
		t.Fatal("the script's first lines")
	}
	if !strings.Contains(renderVPNGuardService(), "ExecStart=/bin/sh "+vpnGuardScriptPath+"\n") ||
		!strings.Contains(renderVPNGuardTimer(), "OnUnitActiveSec=30s\n") {
		t.Fatal("the unit or the timer")
	}
	// The units name no other unit: the guard is ordered after nothing and
	// starts nothing but its script.
	for _, file := range vpnGuardFiles("eth0")[1:] {
		for _, never := range []string{"wg-quick", "nftables", "Requires=", "Wants=", "After=", "ExecStartPre", "ExecStartPost"} {
			if strings.Contains(file.text, never) {
				t.Fatalf("%s names %q", file.path, never)
			}
		}
	}
}

// TestVPNGuardIsMadeOnlyForCelikPanelsLines: the guard is made for the
// interface CelikPanel's own lines name (the filter line first), and for no
// owner's own WireGuard, no look-alike and no interface name that is not a
// plain one.
func TestVPNGuardIsMadeOnlyForCelikPanelsLines(t *testing.T) {
	header := "[Interface]\n" + vpnConfigHeader + "\nAddress = 10.8.0.1/24\nListenPort = 51820\nPrivateKey = " + testVPNKey + "\n"
	full := renderVPNServerConfig(testVPNKey, "eth0")
	earlier := []byte(header + earlierMasqueradeLineEth0 + "\n" + vpnConfigPostDown + "\n")
	for name, test := range map[string]struct {
		config []byte
		wan    string
	}{
		"CelikPanel's configuration":              {full, "eth0"},
		"the form without the filter line":        {earlier, "eth0"},
		"the filter line alone, the owner's file": {[]byte("[Interface]\nPrivateKey = x\n" + vpnForwardFilterPreUp("ens3") + "\n"), "ens3"},
		"the filter line's interface comes first": {[]byte(header + vpnConfigPostUpLine("eth1") + "\n" + vpnForwardFilterPreUp("ens3") + "\n"), "ens3"},
		"with peers":                                  {append(append([]byte(nil), full...), []byte("\n[Peer]\nPublicKey = "+testVPNKey+"\nAllowedIPs = 10.8.0.2/32\n")...), "eth0"},
		"the owner's own WireGuard":                   {[]byte("[Interface]\nAddress = 10.9.0.1/24\nPostUp = nft add table inet owner\n"), ""},
		"a look-alike interface":                      {[]byte(header + strings.Replace(vpnConfigPostUpLine("eth0"), `"eth0"`, `"eth0\"; touch /tmp/x; \""`, 1) + "\n"), ""},
		"a changed masquerade line":                   {[]byte(header + vpnConfigPostUpLine("eth0") + " counter\n"), ""},
		"a changed filter line":                       {[]byte(header + strings.Replace(vpnForwardFilterPreUp("eth0"), "tcp dport 25", "tcp dport 26", 1) + "\n"), ""},
		"the lines only under a peer":                 {[]byte("[Interface]\n" + vpnConfigHeader + "\n[Peer]\n" + vpnForwardFilterPreUp("eth0") + "\n"), ""},
		"an interface name with a space":              {[]byte(header + strings.ReplaceAll(vpnConfigPostUpLine("eth0"), `"eth0"`, `"eth 0"`) + "\n"), ""},
		"the line with a command after it":            {[]byte(header + vpnForwardFilterPreUp("eth0") + "; touch /tmp/x\n"), ""},
		"the line behind a comment sign":              {[]byte(header + "# " + vpnForwardFilterPreUp("eth0") + "\n"), ""},
		"the line with a carriage return (Windows)":   {[]byte(header + vpnForwardFilterPreUp("eth0") + "\r\n"), ""},
		"the line with a command substitution inside": {[]byte(header + strings.Replace(vpnForwardFilterPreUp("eth0"), "add table", "add table $(touch /tmp/x)", 1) + "\n"), ""},
	} {
		wan, ok := vpnGuardWAN(test.config)
		if ok != (test.wan != "") || wan != test.wan {
			t.Fatalf("%s: guard for %q (%v), want %q", name, wan, ok, test.wan)
		}
	}
}

// fakeVPNGuardHost stands for the configuration and systemctl; the guard's
// files are written into the test's folder (useTempVPNGuardPaths).
type fakeVPNGuardHost struct {
	config  []byte
	err     error
	enabled string
	// active is what "systemctl is-active" answers for the timer ("enable
	// --now" makes it "active"; a test sets "inactive" for a stopped timer).
	active string
	calls  []string
	writes []string
	// enableFails: so many "enable --now" calls fail before one succeeds.
	enableFails int
	// notRoot: files of these paths read as owned by someone other than
	// root.
	notRoot map[string]bool
}

func (f *fakeVPNGuardHost) host() vpnGuardHost {
	return vpnGuardHost{
		readConfig: func() ([]byte, error) { return f.config, f.err },
		systemctl: func(_ context.Context, args ...string) ([]byte, error) {
			call := strings.Join(args, " ")
			f.calls = append(f.calls, call)
			switch call {
			case "enable --now " + vpnGuardTimer:
				if f.enableFails > 0 {
					f.enableFails--
					return []byte("Failed to enable unit: Access denied\n"), errors.New("exit status 1")
				}
				f.enabled, f.active = "enabled", "active"
			case "is-enabled " + vpnGuardTimer:
				return []byte(f.enabled + "\n"), nil
			case "is-active " + vpnGuardTimer:
				if f.active != "active" {
					return []byte(f.active + "\n"), errors.New("exit status 3")
				}
				return []byte("active\n"), nil
			}
			return nil, nil
		},
		writeFile: func(path string, content []byte, mode os.FileMode) error {
			f.writes = append(f.writes, path)
			delete(f.notRoot, path)
			os.Remove(path)
			if err := os.WriteFile(path, content, mode); err != nil {
				return err
			}
			return os.Chmod(path, mode)
		},
		rootOwned: func(info os.FileInfo) bool {
			for path := range f.notRoot {
				if filepath.Base(path) == info.Name() {
					return false
				}
			}
			return true
		},
		now: func() time.Time { return time.Date(2026, 12, 11, 20, 0, 0, 0, time.UTC) },
	}
}

func (f *fakeVPNGuardHost) ensure(t *testing.T) (string, string) {
	t.Helper()
	f.calls, f.writes = nil, nil
	return ensureVPNRulesGuard(context.Background(), f.host())
}

func useTempVPNGuardPaths(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	saved := []string{vpnGuardScriptPath, vpnGuardServicePath, vpnGuardTimerPath, vpnGuardStatePath, vpnGuardRecordPath}
	vpnGuardScriptPath = filepath.Join(dir, "libexec", "celikpanel-vpn-guard")
	vpnGuardServicePath = filepath.Join(dir, "systemd", vpnGuardUnit)
	vpnGuardTimerPath = filepath.Join(dir, "systemd", vpnGuardTimer)
	vpnGuardStatePath = filepath.Join(dir, "run", "celikpanel-vpn-guard.state")
	vpnGuardRecordPath = filepath.Join(dir, "state", "vpn-guard.json")
	t.Cleanup(func() {
		vpnGuardScriptPath, vpnGuardServicePath, vpnGuardTimerPath, vpnGuardStatePath, vpnGuardRecordPath = saved[0], saved[1], saved[2], saved[3], saved[4]
	})
	return dir
}

func guardRecordOnDisk(t *testing.T) (vpnGuardRecord, bool) {
	t.Helper()
	record, ok, err := loadVPNGuardRecord()
	if err != nil {
		t.Fatal(err)
	}
	return record, ok
}

var guardPlacementCalls = []string{"daemon-reload", "enable --now " + vpnGuardTimer, "is-active " + vpnGuardTimer}

// TestVPNGuardIsPutInPlaceOnlyWhereCelikPanelsVPNIs: no configuration, or an
// owner's own WireGuard: nothing is written and systemctl is not called.
// CelikPanel's configuration: the three files root's with their modes,
// systemd reads them again and the timer is enabled and started once;
// nothing is restarted; the next start writes and enables nothing.
func TestVPNGuardIsPutInPlaceOnlyWhereCelikPanelsVPNIs(t *testing.T) {
	dir := useTempVPNGuardPaths(t)
	for name, fake := range map[string]*fakeVPNGuardHost{
		"no VPN":                    {err: os.ErrNotExist},
		"the owner's own WireGuard": {config: []byte("[Interface]\nAddress = 10.9.0.1/24\nPostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE\n")},
	} {
		if state, note := fake.ensure(t); state != "" || note != "" || len(fake.calls)+len(fake.writes) != 0 {
			t.Fatalf("%s: state %q, note %q, calls %v, writes %v", name, state, note, fake.calls, fake.writes)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Fatalf("%s: something was written", name)
		}
	}
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "ens3"), enabled: "disabled"}
	state, note := fake.ensure(t)
	if state != transport.VPNRulesGuardOn || note != "" {
		t.Fatalf("state %q, note %q", state, note)
	}
	if !reflect.DeepEqual(fake.calls, guardPlacementCalls) {
		t.Fatalf("systemctl %v", fake.calls)
	}
	for _, file := range vpnGuardFiles("ens3") {
		content, err := os.ReadFile(file.path)
		info, _ := os.Stat(file.path)
		if err != nil || string(content) != file.text || info.Mode().Perm() != file.mode {
			t.Fatalf("%s: %v %v", file.path, err, info)
		}
	}
	if record, ok := guardRecordOnDisk(t); !ok || !record.EnabledOnce || record.Placing {
		t.Fatalf("record %+v %v", record, ok)
	}
	if state, note := fake.ensure(t); state != transport.VPNRulesGuardOn || note != "" || len(fake.writes) != 0 ||
		!reflect.DeepEqual(fake.calls, []string{"is-active " + vpnGuardTimer}) {
		t.Fatalf("the next start: %q %q writes %v calls %v", state, note, fake.writes, fake.calls)
	}
	// The masquerade interface changes (a new setup): the script follows,
	// the timer is not touched again.
	fake.config = renderVPNServerConfig(testVPNKey, "eth0")
	if state, _ := fake.ensure(t); state != transport.VPNRulesGuardOn || !reflect.DeepEqual(fake.writes, []string{vpnGuardScriptPath}) ||
		!reflect.DeepEqual(fake.calls, []string{"is-active " + vpnGuardTimer}) {
		t.Fatalf("another interface: writes %v calls %v", fake.writes, fake.calls)
	}
	// An earlier release's configuration (the masquerade line only) is
	// CelikPanel's VPN too.
	if wan, ok := vpnGuardWAN([]byte(earlierVPNConfig(true))); !ok || wan != "eth0" {
		t.Fatalf("earlier form: %q %v", wan, ok)
	}
}

// TestVPNGuardFinishesAPlacementThatDidNotFinish: the record says
// "placing" before the first file is written; an enable that fails keeps it
// (the state "placing", never the owner's choice) and the next run enables
// the timer and only then saves "enabled once". An Agent stopped between the
// writes and the enable is finished the same way, writing only what is
// missing.
func TestVPNGuardFinishesAPlacementThatDidNotFinish(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0"), enabled: "disabled", enableFails: 1}
	state, note := fake.ensure(t)
	if state != transport.VPNRulesGuardPlacing || !strings.Contains(note, "could not be turned on") || !strings.Contains(note, "systemctl enable --now "+vpnGuardTimer) {
		t.Fatalf("enable failed: state %q, note %q", state, note)
	}
	if record, ok := guardRecordOnDisk(t); !ok || !record.Placing || record.EnabledOnce {
		t.Fatalf("after a failed enable the record is %+v", record)
	}
	state, note = fake.ensure(t)
	if state != transport.VPNRulesGuardOn || note != "" || len(fake.writes) != 0 || !reflect.DeepEqual(fake.calls, guardPlacementCalls) {
		t.Fatalf("the next run: state %q, note %q, writes %v, calls %v", state, note, fake.writes, fake.calls)
	}
	if record, ok := guardRecordOnDisk(t); !ok || record.Placing || !record.EnabledOnce {
		t.Fatalf("after the enable the record is %+v", record)
	}

	// Stopped between the writes and the enable: the record says
	// "placing", one file was written, the others not yet.
	useTempVPNGuardPaths(t)
	fake = &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0"), enabled: "disabled"}
	if err := saveVPNGuardRecord(vpnGuardRecord{Placing: true}); err != nil {
		t.Fatal(err)
	}
	script := vpnGuardFiles("eth0")[0]
	os.MkdirAll(filepath.Dir(script.path), 0o755)
	if err := os.WriteFile(script.path, []byte(script.text), script.mode); err != nil {
		t.Fatal(err)
	}
	state, _ = fake.ensure(t)
	if state != transport.VPNRulesGuardOn || !reflect.DeepEqual(fake.writes, []string{vpnGuardServicePath, vpnGuardTimerPath}) ||
		!reflect.DeepEqual(fake.calls, guardPlacementCalls) {
		t.Fatalf("stopped before the enable: state %q, writes %v, calls %v", state, fake.writes, fake.calls)
	}
	if record, _ := guardRecordOnDisk(t); !record.EnabledOnce {
		t.Fatalf("record %+v", record)
	}
}

// TestVPNGuardKeepsWhatTheOwnerChanged: a guard file the owner changed is
// kept and named (the state "changed", never "on"); after the guard was put
// in place once, a timer the owner turned off stays off and a file the owner
// removed is not made again.
func TestVPNGuardKeepsWhatTheOwnerChanged(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	fake.ensure(t)
	owners := renderVPNGuardService() + "Environment=MINE=1\n"
	if err := os.WriteFile(vpnGuardServicePath, []byte(owners), 0o644); err != nil {
		t.Fatal(err)
	}
	state, note := fake.ensure(t)
	if current, _ := os.ReadFile(vpnGuardServicePath); string(current) != owners || len(fake.writes) != 0 ||
		!strings.Contains(note, vpnGuardServicePath+" was changed on this server and is kept as it is") || state != transport.VPNRulesGuardChanged {
		t.Fatalf("changed: state %q note %q writes %v", state, note, fake.writes)
	}
	os.WriteFile(vpnGuardServicePath, []byte(renderVPNGuardService()), 0o644)
	fake.enabled, fake.active = "disabled", "inactive"
	state, note = fake.ensure(t)
	if state != transport.VPNRulesGuardOff || !strings.Contains(note, vpnGuardTimer+" is not running or not enabled on this server; it stays as it was found") {
		t.Fatalf("disabled: %q %q", state, note)
	}
	for _, call := range fake.calls {
		if strings.HasPrefix(call, "enable") || strings.HasPrefix(call, "start") || strings.Contains(call, "restart") {
			t.Fatalf("the owner's choice was overruled: %v", fake.calls)
		}
	}
	fake.enabled, fake.active = "enabled", "active"
	os.Remove(vpnGuardScriptPath)
	state, note = fake.ensure(t)
	if _, err := os.Lstat(vpnGuardScriptPath); err == nil || state != transport.VPNRulesGuardRemoved ||
		!strings.Contains(note, vpnGuardScriptPath+" was removed on this server after CelikPanel put the guard in place; it is not made again") {
		t.Fatalf("removed: %q %q", state, note)
	}
	// A timer masked by the owner (the file removed, a link to /dev/null in
	// its place) is turned off, not changed, and stays so.
	os.WriteFile(vpnGuardScriptPath, []byte(vpnGuardFiles("eth0")[0].text), 0o755)
	os.Remove(vpnGuardTimerPath)
	if err := os.Symlink("/dev/null", vpnGuardTimerPath); err != nil {
		t.Fatal(err)
	}
	state, _ = fake.ensure(t)
	if target, _ := os.Readlink(vpnGuardTimerPath); target != "/dev/null" || state != transport.VPNRulesGuardOff || len(fake.writes) != 0 {
		t.Fatalf("masked: state %q writes %v", state, fake.writes)
	}
}

// TestVPNGuardWithoutItsRecord: with no record while a guard file is there
// (the record was lost), nothing is written or enabled, no record is made,
// a removed file is not made again and a disabled timer stays so; the state
// says the record is lost, which blames nobody. A record CelikPanel did not
// write stops every write.
func TestVPNGuardWithoutItsRecord(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	fake.ensure(t)
	os.Remove(vpnGuardRecordPath)
	// Every file there, the timer enabled: the guard works and says so.
	if state, _ := fake.ensure(t); state != transport.VPNRulesGuardOn || len(fake.writes) != 0 || !reflect.DeepEqual(fake.calls, []string{"is-active " + vpnGuardTimer}) {
		t.Fatalf("record lost, all in place: %q %v %v", state, fake.writes, fake.calls)
	}
	fake.enabled, fake.active = "disabled", "inactive"
	state, note := fake.ensure(t)
	if state != transport.VPNRulesGuardRecordLost || len(fake.writes) != 0 || !reflect.DeepEqual(fake.calls, []string{"is-active " + vpnGuardTimer}) ||
		!strings.Contains(note, "nothing was written or turned on") {
		t.Fatalf("record lost with all files: %q %v %v %q", state, fake.writes, fake.calls, note)
	}
	if _, ok := guardRecordOnDisk(t); ok {
		t.Fatal("a record was made")
	}
	// One file removed and the timer disabled: both stay so.
	os.Remove(vpnGuardScriptPath)
	for run := 0; run < 2; run++ {
		state, _ = fake.ensure(t)
		if _, err := os.Lstat(vpnGuardScriptPath); err == nil || state != transport.VPNRulesGuardRecordLost || len(fake.writes) != 0 || len(fake.calls) != 0 || fake.enabled != "disabled" {
			t.Fatalf("record lost with a file removed: %q %v %v", state, fake.writes, fake.calls)
		}
	}
	os.MkdirAll(filepath.Dir(vpnGuardRecordPath), 0o700)
	os.WriteFile(vpnGuardRecordPath, []byte("{not ours"), 0o600)
	_, note = fake.ensure(t)
	if len(fake.writes) != 0 || !strings.Contains(note, "nothing was written for the VPN rules guard") {
		t.Fatalf("a record not ours: writes %v note %q", fake.writes, note)
	}
	// Nothing there and no record: a fresh placement.
	useTempVPNGuardPaths(t)
	fake = &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0"), enabled: "disabled"}
	if state, _ := fake.ensure(t); state != transport.VPNRulesGuardOn || len(fake.writes) != 3 {
		t.Fatalf("fresh: %q %v", state, fake.writes)
	}
}

// TestVPNGuardFilesBelongToRoot: CelikPanel's own text with another mode or
// owner is written again root's with its exact mode, and named; it is not
// an owner's change of content.
func TestVPNGuardFilesBelongToRoot(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	fake.ensure(t)
	if err := os.Chmod(vpnGuardScriptPath, 0o777); err != nil {
		t.Fatal(err)
	}
	fake.notRoot = map[string]bool{vpnGuardTimerPath: true}
	state, note := fake.ensure(t)
	if state != transport.VPNRulesGuardOn || !reflect.DeepEqual(fake.writes, []string{vpnGuardScriptPath, vpnGuardTimerPath}) ||
		!strings.Contains(note, vpnGuardScriptPath+" had mode 0777 or an owner other than root") ||
		!reflect.DeepEqual(fake.calls, []string{"daemon-reload", "is-active " + vpnGuardTimer}) {
		t.Fatalf("state %q, writes %v, calls %v, note %q", state, fake.writes, fake.calls, note)
	}
	if info, _ := os.Stat(vpnGuardScriptPath); info.Mode().Perm() != 0o755 {
		t.Fatalf("mode %v", info.Mode())
	}
}

// TestVPNGuardStateFollowsItsOwnFinding: with the guard in place and
// enabled, its state follows the finding its script keeps in /run: no
// failure is "on", a failure or an unreadable rule set "could not", a line
// left as it is "left"; a key the script cannot write, a file another
// account can write, or no state at all before its first look are read as
// "could not", "could not" and "on".
func TestVPNGuardStateFollowsItsOwnFinding(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	fake.ensure(t)
	host := fake.host()
	if state := vpnGuardObserved(context.Background(), host, "eth0"); state != transport.VPNRulesGuardOn {
		t.Fatalf("before its first look: %q", state)
	}
	os.MkdirAll(filepath.Dir(vpnGuardStatePath), 0o755)
	for key, want := range map[string]string{
		"loaded": transport.VPNRulesGuardOn, "reloaded": transport.VPNRulesGuardOn, "down": transport.VPNRulesGuardOn, "noconfig": transport.VPNRulesGuardOn,
		"failed:filter": transport.VPNRulesGuardCouldNot, "failed:masquerade": transport.VPNRulesGuardCouldNot, "failed:verify": transport.VPNRulesGuardCouldNot,
		"unreadable:nft": transport.VPNRulesGuardCouldNot, "unreadable:file": transport.VPNRulesGuardCouldNot, "no_nft": transport.VPNRulesGuardCouldNot,
		"left:p": transport.VPNRulesGuardLeft, "left:fn": transport.VPNRulesGuardLeft, "left:r": transport.VPNRulesGuardLeft, "left:fo": transport.VPNRulesGuardCouldNot,
		"left": transport.VPNRulesGuardCouldNot, "on": transport.VPNRulesGuardCouldNot, "loaded ": transport.VPNRulesGuardCouldNot,
	} {
		if err := os.WriteFile(vpnGuardStatePath, []byte(key+"\nyes\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if state := vpnGuardObserved(context.Background(), host, "eth0"); state != want {
			t.Fatalf("finding %q: state %q, want %q", key, state, want)
		}
	}
	os.WriteFile(vpnGuardStatePath, []byte("loaded\n"), 0o644)
	os.Chmod(vpnGuardStatePath, 0o666)
	if state := vpnGuardObserved(context.Background(), host, "eth0"); state != transport.VPNRulesGuardCouldNot {
		t.Fatalf("a state file others can write: %q", state)
	}
	// Every key the script writes is in the fixed list.
	script := renderVPNGuardScript("eth0")
	keys := vpnGuardFindingKeys()
	for _, key := range []string{"noconfig", "down", "loaded", "reloaded", "unreadable:file", "unreadable:nft", "no_nft", "failed:filter", "failed:verify", "failed:masquerade"} {
		if !strings.Contains(script, "note "+key+" ") && !strings.Contains(script, "note "+key+"\n") && !strings.Contains(script, "did "+key+" ") {
			t.Fatalf("the script does not write %q", key)
		}
		if _, ok := keys[key]; !ok {
			t.Fatalf("%q is not a known finding", key)
		}
	}
	// The other states, from the files, the timer and the record.
	useTempVPNGuardPaths(t)
	fake = &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	if state := vpnGuardObserved(context.Background(), fake.host(), "eth0"); state != transport.VPNRulesGuardNotPlaced {
		t.Fatalf("nothing yet: %q", state)
	}
}

// TestVPNGuardIsOnOnlyWhileItsTimerRuns: the guard's finding decides its
// state only while its timer runs. Enabled but stopped ("systemctl stop") is
// off, and the Agent starts and enables nothing because of it; disabled but
// running is read by its finding (it does put the rules back now); enabled
// and running with a failing finding is "could not". A stopped timer while
// the record is lost or the placing did not finish keeps those states.
func TestVPNGuardIsOnOnlyWhileItsTimerRuns(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	fake.ensure(t)
	os.MkdirAll(filepath.Dir(vpnGuardStatePath), 0o755)
	finding := func(key string) {
		t.Helper()
		if err := os.WriteFile(vpnGuardStatePath, []byte(key+"\n\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		name, enabled, active, finding, want string
	}{
		{"enabled and stopped", "enabled", "inactive", "loaded", transport.VPNRulesGuardOff},
		{"enabled and stopped, a failing finding", "enabled", "inactive", "failed:filter", transport.VPNRulesGuardOff},
		{"disabled and stopped", "disabled", "inactive", "loaded", transport.VPNRulesGuardOff},
		{"disabled and running", "disabled", "active", "reloaded", transport.VPNRulesGuardOn},
		{"disabled and running, left", "disabled", "active", "left:fn", transport.VPNRulesGuardLeft},
		{"enabled and running", "enabled", "active", "loaded", transport.VPNRulesGuardOn},
		{"enabled and running, a failing finding", "enabled", "active", "failed:filter", transport.VPNRulesGuardCouldNot},
		{"enabled and failed", "enabled", "failed", "loaded", transport.VPNRulesGuardOff},
	} {
		fake.enabled, fake.active = test.enabled, test.active
		finding(test.finding)
		state, note := fake.ensure(t)
		if state != test.want || len(fake.writes) != 0 || !reflect.DeepEqual(fake.calls, []string{"is-active " + vpnGuardTimer}) {
			t.Fatalf("%s: state %q, want %q; writes %v, calls %v", test.name, state, test.want, fake.writes, fake.calls)
		}
		if (state == transport.VPNRulesGuardOff) != strings.Contains(note, "is not running or not enabled on this server") {
			t.Fatalf("%s: the Agent's log %q", test.name, note)
		}
		if fake.enabled != test.enabled || fake.active != test.active {
			t.Fatalf("%s: the timer was changed (%s, %s)", test.name, fake.enabled, fake.active)
		}
		if got := observeVPNRulesGuard(fake.config, fake.host()); got != test.want {
			t.Fatalf("%s: the read answers %q", test.name, got)
		}
	}
	// Stopped while the record is lost, or while the placing did not finish.
	fake.enabled, fake.active = "enabled", "inactive"
	os.Remove(vpnGuardRecordPath)
	if state, _ := fake.ensure(t); state != transport.VPNRulesGuardRecordLost || len(fake.writes) != 0 {
		t.Fatalf("stopped, record lost: %q %v", state, fake.writes)
	}
	if err := saveVPNGuardRecord(vpnGuardRecord{Placing: true}); err != nil {
		t.Fatal(err)
	}
	fake.enableFails = 1
	if state, _ := fake.ensure(t); state != transport.VPNRulesGuardPlacing || fake.active != "inactive" {
		t.Fatalf("stopped, placing: %q (timer %s)", state, fake.active)
	}
}

// TestVPNRemovalTakesTheGuardAlong: removing the WireGuard component takes
// the guard's unchanged files (its timer and unit turned off first), its
// state and its record, and keeps a file the owner changed.
func TestVPNRemovalTakesTheGuardAlong(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	fake.ensure(t)
	os.MkdirAll(filepath.Dir(vpnGuardStatePath), 0o755)
	os.WriteFile(vpnGuardStatePath, []byte("loaded\n"), 0o644)
	owners := renderVPNGuardService() + "Environment=MINE=1\n"
	os.WriteFile(vpnGuardServicePath, []byte(owners), 0o644)
	for _, family := range []string{"apt", "pacman"} {
		var paths []string
		for _, file := range removalCleanupFor("wireguard", family).files {
			paths = append(paths, file.path)
		}
		if !reflect.DeepEqual(paths, []string{vpnGuardTimerPath, vpnGuardServicePath, vpnGuardScriptPath, vpnGuardStatePath, vpnGuardRecordPath, wgApplySourcePath(), wgApplyStrippedPath()}) {
			t.Fatalf("%s: cleanup %v", family, paths)
		}
	}
	cleanup := removalCleanupFor("wireguard", "apt")
	var calls []string
	removed, kept, notes := runRemovalCleanup(context.Background(), cleanup, removalCleanupOps{systemctl: func(_ context.Context, args ...string) error {
		calls = append(calls, strings.Join(args, " "))
		return nil
	}})
	if len(notes) != 0 || !reflect.DeepEqual(kept, []string{vpnGuardServicePath}) ||
		!reflect.DeepEqual(removed, []string{vpnGuardTimerPath, vpnGuardScriptPath, vpnGuardStatePath, vpnGuardRecordPath}) {
		t.Fatalf("removed %v kept %v notes %v", removed, kept, notes)
	}
	if !reflect.DeepEqual(calls, []string{"disable --now " + vpnGuardTimer, "daemon-reload", "reset-failed " + vpnGuardTimer}) {
		t.Fatalf("systemctl %v", calls)
	}
}

// TestVPNFilterStepPutsTheGuardInPlace: the filter's step (what
// Agent.VPNForwardFilterV1 runs) puts the guard in place and answers its
// state, on a server whose step was already done on alpha.164, on one set up
// before alpha.163 (the masquerade line only, also where its owner removed
// the limit's line), and on none without CelikPanel's VPN.
func TestVPNFilterStepPutsTheGuardInPlace(t *testing.T) {
	for name, test := range map[string]struct {
		filter *fakeVPNFilterHost
		state  string
		guard  bool
	}{
		"the step done on alpha.164": {&fakeVPNFilterHost{config: []byte(withFilterLine(earlierVPNConfig(true), filterLineV1Eth0)), up: true,
			table: readVPNFilterFixtureRaw(), wan: "eth0", record: vpnForwardFilterRecord{Written: 1}}, transport.VPNForwardFilterFiltered, true},
		"set up before alpha.163": {&fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: false, wan: "eth0"}, transport.VPNForwardFilterApplied, true},
		"set up before alpha.163, the limit's line removed": {&fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: false, wan: "eth0",
			record: vpnForwardFilterRecord{Written: 1}}, transport.VPNForwardFilterOwnerChanged, true},
		"no VPN": {&fakeVPNFilterHost{absent: true}, transport.VPNForwardFilterNone, false},
	} {
		useTempVPNGuardPaths(t)
		filter := test.filter
		guard := &fakeVPNGuardHost{}
		guardHost := guard.host()
		guardHost.readConfig = func() ([]byte, error) {
			if filter.absent {
				return nil, os.ErrNotExist
			}
			return filter.config, nil
		}
		answer := vpnForwardFilterStep(context.Background(), filter.host(), guardHost)
		if answer.State != test.state {
			t.Fatalf("%s: answer %+v", name, answer)
		}
		_, err := os.Lstat(vpnGuardTimerPath)
		if placed := err == nil; placed != test.guard || (test.guard && (answer.Guard != transport.VPNRulesGuardOn ||
			!reflect.DeepEqual(guard.calls, guardPlacementCalls))) || (!test.guard && (answer.Guard != "" || len(guard.calls) != 0)) {
			t.Fatalf("%s: guard placed %v, answer %+v, calls %v", name, placed, answer, guard.calls)
		}
	}
}

// TestVPNGuardReadFillsItsState: the Agent's read of the guard
// (Agent.VPNRulesGuardV1's work) answers its state for CelikPanel's VPN and
// nothing for an owner's own WireGuard.
func TestVPNGuardReadFillsItsState(t *testing.T) {
	useTempVPNGuardPaths(t)
	fake := &fakeVPNGuardHost{config: renderVPNServerConfig(testVPNKey, "eth0")}
	if state := observeVPNRulesGuard(fake.config, fake.host()); state != transport.VPNRulesGuardNotPlaced {
		t.Fatalf("before the placement: %q", state)
	}
	fake.ensure(t)
	if state := observeVPNRulesGuard(fake.config, fake.host()); state != transport.VPNRulesGuardOn {
		t.Fatalf("after the placement: %q", state)
	}
	if state := observeVPNRulesGuard([]byte("[Interface]\nAddress = 10.9.0.1/24\n"), fake.host()); state != "" {
		t.Fatalf("the owner's own WireGuard: %q", state)
	}
}
