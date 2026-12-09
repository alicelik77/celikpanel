package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The masquerade line exactly as every release since alpha.1 writes it for
// eth0 (cmd/agent/vpn_rpc.go before 8 December 2026), kept literally here so
// a change of its bytes cannot pass unnoticed.
const earlierMasqueradeLineEth0 = `PostUp = nft add table inet celikpanel_vpn '{ comment "celikpanel-vpn-managed"; }'; nft add chain inet celikpanel_vpn postrouting '{ type nat hook postrouting priority 100 ; }'; nft add rule inet celikpanel_vpn postrouting ip saddr 10.8.0.0/24 oifname "eth0" masquerade comment "celikpanel-vpn-managed"`

const testVPNKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

func earlierVPNConfig(withPeers bool) string {
	config := "[Interface]\n# CelikPanel VPN server - managed by the panel.\nAddress = 10.8.0.1/24\nListenPort = 51820\nPrivateKey = " +
		testVPNKey + "\n" + earlierMasqueradeLineEth0 + "\nPostDown = nft delete table inet celikpanel_vpn\n"
	if withPeers {
		commitment, err := mutationpayload.CanonicalVPNPeerSync(1, []transport.VPNPeerSpec{{PublicKey: testVPNKey, PresharedKey: testVPNKey, IP: "10.8.0.2"}})
		if err != nil {
			panic(err)
		}
		marker, err := formatVPNPeerSyncReceiptMarker("0123456789abcdef0123456789abcdef", commitment.Qualifier)
		if err != nil {
			panic(err)
		}
		config += marker + "\n"
		config += "\n[Peer]\nPublicKey = " + testVPNKey + "\nPresharedKey = " + testVPNKey + "\nAllowedIPs = 10.8.0.2/32\n"
	}
	return config
}

// The listing an earlier release's running table gives (nft list table), and
// the same with the filter, counters included.
const earlierVPNTableEth0 = `table inet celikpanel_vpn {
	comment "celikpanel-vpn-managed"
	chain postrouting {
		type nat hook postrouting priority srcnat; policy accept;
		ip saddr 10.8.0.0/24 oifname "eth0" masquerade comment "celikpanel-vpn-managed"
	}
}
`

func filteredVPNTable(wan string) string {
	rules := vpnForwardFilterRules(wan)
	var chain strings.Builder
	chain.WriteString("\tchain forward {\n\t\ttype filter hook forward priority filter; policy accept;\n")
	for _, match := range rules {
		chain.WriteString("\t\tiifname \"wg0\" " + match + " counter packets 3 bytes 180 drop comment \"celikpanel-vpn-filter\"\n")
	}
	chain.WriteString("\t}\n")
	return strings.Replace(strings.ReplaceAll(earlierVPNTableEth0, "eth0", wan), "\tchain postrouting {", chain.String()+"\tchain postrouting {", 1)
}

func TestVPNNewSetupConfigurationHoldsTheFilter(t *testing.T) {
	config := renderVPNServerConfig(testVPNKey, "eth0")
	if !strings.Contains(string(config), "\n"+earlierMasqueradeLineEth0+"\n"+vpnForwardFilterPostUp("eth0")+"\nPostDown = nft delete table inet celikpanel_vpn\n") {
		t.Fatalf("the new setup's lines are not the earlier masquerade line, then the filter, then PostDown:\n%s", config)
	}
	if form, wan := classifyVPNConfig(config); form != vpnConfigFiltered || wan != "eth0" {
		t.Fatalf("a new setup's configuration is read as %d/%q", form, wan)
	}
	if !managedVPNConfig(config) {
		t.Fatal("a new setup's configuration is not managed")
	}
	line := vpnForwardFilterPostUp("eth0")
	script := strings.TrimSuffix(strings.TrimPrefix(line, "PostUp = nft '"), "'")
	// wg-quick cuts a line at '#', replaces %i and runs it through bash.
	for _, forbidden := range []string{"#", "'", "%"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("the filter script holds %q", forbidden)
		}
	}
	for _, want := range []string{
		"add table inet celikpanel_vpn; add chain inet celikpanel_vpn forward { type filter hook forward priority 0; policy accept; }",
		`iifname "wg0" oifname "wg0" counter drop comment "celikpanel-vpn-filter"`,
		`iifname "wg0" meta nfproto ipv6 counter drop comment "celikpanel-vpn-filter"`,
		`iifname "wg0" oifname != "eth0" counter drop comment "celikpanel-vpn-filter"`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the filter script lacks %q", want)
		}
	}
	if strings.Contains(script, "masquerade") || strings.Contains(script, "delete") || strings.Contains(script, "flush") {
		t.Error("the filter script touches more than its own chain")
	}
}

// TestVPNForwardFilterRangesComeFromTheOneList: the set the filter drops is
// sitesandbox.NotPublicIPv4, element for element, with the metadata address.
func TestVPNForwardFilterRangesComeFromTheOneList(t *testing.T) {
	var parts []string
	for _, prefix := range sitesandbox.NotPublicIPv4() {
		parts = append(parts, prefix.String())
	}
	want := `iifname "wg0" ip daddr { ` + strings.Join(parts, ", ") + ` } counter drop`
	if !strings.Contains(vpnForwardFilterScript("eth0"), want) {
		t.Fatalf("the filter's ranges are not the one list:\n%s", vpnForwardFilterScript("eth0"))
	}
	for _, needed := range []string{"169.254.0.0/16", "10.0.0.0/8", "100.64.0.0/10", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8", "224.0.0.0/4", "240.0.0.0/4"} {
		if !strings.Contains(want, needed) {
			t.Errorf("%s is not dropped", needed)
		}
	}
}

func TestVPNConfigRecognisersAcceptBothForms(t *testing.T) {
	for _, peers := range []bool{false, true} {
		earlier := []byte(earlierVPNConfig(peers))
		if form, wan := classifyVPNConfig(earlier); form != vpnConfigEarlier || wan != "eth0" {
			t.Fatalf("peers=%v: the earlier form is read as %d/%q", peers, form, wan)
		}
		filtered := []byte(strings.Replace(string(earlier), earlierMasqueradeLineEth0+"\n", earlierMasqueradeLineEth0+"\n"+vpnForwardFilterPostUp("eth0")+"\n", 1))
		if form, _ := classifyVPNConfig(filtered); form != vpnConfigFiltered {
			t.Fatalf("peers=%v: the filtered form is read as %d", peers, form)
		}
		// What an earlier release checks before it manages the VPN.
		if !managedVPNConfig(earlier) || !managedVPNConfig(filtered) {
			t.Fatal("a form CelikPanel wrote is not recognised as managed")
		}
	}
	base := earlierVPNConfig(true)
	for _, tc := range []struct{ name, config string }{
		{"an extra line", strings.Replace(base, "ListenPort = 51820\n", "ListenPort = 51820\nDNS = 10.0.0.1\n", 1)},
		{"another address", strings.Replace(base, "Address = 10.8.0.1/24", "Address = 10.9.0.1/24", 1)},
		{"the owner's own PostUp", strings.Replace(base, earlierMasqueradeLineEth0, "PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE", 1)},
		{"a filter for another interface", strings.Replace(base, earlierMasqueradeLineEth0+"\n", earlierMasqueradeLineEth0+"\n"+vpnForwardFilterPostUp("ens3")+"\n", 1)},
		{"a changed masquerade line", strings.Replace(base, "priority 100 ;", "priority 90 ;", 1)},
		{"no header", strings.Replace(base, "# CelikPanel VPN server - managed by the panel.\n", "", 1)},
	} {
		if form, _ := classifyVPNConfig([]byte(tc.config)); form != vpnConfigOther {
			t.Errorf("%s: read as CelikPanel's form %d", tc.name, form)
		}
	}
}

func TestVPNTableRecognisersAcceptBothForms(t *testing.T) {
	filtered := filteredVPNTable("eth0")
	// What an earlier release checks before it keeps or removes the table.
	if !managedVPNNFTTable(earlierVPNTableEth0) || !managedVPNNFTTable(filtered) {
		t.Fatal("a table CelikPanel brings up is not recognised as managed")
	}
	if earlier, filter := classifyVPNTable(earlierVPNTableEth0, "eth0"); !earlier || filter != vpnTableFilterAbsent {
		t.Fatalf("earlier table: %v/%d", earlier, filter)
	}
	if earlier, filter := classifyVPNTable(filtered, "eth0"); !earlier || filter != vpnTableFilterOurs {
		t.Fatalf("filtered table: %v/%d", earlier, filter)
	}
	if _, filter := classifyVPNTable(filtered, ""); filter != vpnTableFilterOurs {
		t.Fatal("the read that only looks does not see the filter")
	}
	older := strings.Replace(earlierVPNTableEth0, "priority srcnat;", "priority 100;", 1)
	if earlier, _ := classifyVPNTable(older, "eth0"); !earlier {
		t.Fatal("a numeric priority is not read as the earlier table")
	}
	ownerRule := strings.Replace(earlierVPNTableEth0, "\t}\n}", "\t\tip saddr 10.8.0.0/24 oifname \"eth1\" masquerade\n\t}\n}", 1)
	if earlier, _ := classifyVPNTable(ownerRule, "eth0"); earlier {
		t.Fatal("a table with the owner's rule is read as CelikPanel's")
	}
	if earlier, _ := classifyVPNTable(earlierVPNTableEth0, "ens3"); earlier {
		t.Fatal("a table for another interface is read as this configuration's")
	}
	ownerChain := strings.Replace(filtered, `oifname "wg0" counter packets 3 bytes 180 drop`, `oifname "wg0" counter packets 3 bytes 180 accept`, 1)
	if _, filter := classifyVPNTable(ownerChain, "eth0"); filter != vpnTableFilterOther {
		t.Fatal("a changed forward chain is read as the filter")
	}
}

// fakeVPNFilterHost keeps the configuration and the running table and counts
// every change.
type fakeVPNFilterHost struct {
	config     []byte
	absent     bool
	up         bool
	table      string
	applyErr   error
	writeErr   error
	applied    []string
	writes     int
	inspected  int
	readErr    error
	upErr      error
	wan        string
	appliedRun func(script string)
}

func (f *fakeVPNFilterHost) host() vpnForwardFilterHost {
	return vpnForwardFilterHost{
		readConfig: func() ([]byte, error) {
			if f.absent {
				return nil, fs.ErrNotExist
			}
			return append([]byte(nil), f.config...), f.readErr
		},
		interfaceUp: func(context.Context) (bool, error) { return f.up, f.upErr },
		inspectTable: func(context.Context) (bool, string, error) {
			f.inspected++
			return f.table != "", f.table, nil
		},
		apply: func(_ context.Context, script string) error {
			f.applied = append(f.applied, script)
			if f.applyErr != nil {
				return f.applyErr
			}
			f.table = filteredVPNTable(f.wan)
			return nil
		},
		defaultRoute: func(context.Context) (string, error) { return "eth0", nil },
		writeConfig: func(before, after []byte) error {
			if string(before) != string(f.config) {
				return errors.New("changed meanwhile")
			}
			if f.writeErr != nil {
				return f.writeErr
			}
			f.writes++
			f.config = append([]byte(nil), after...)
			return nil
		},
		now: func() time.Time { return time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC) },
	}
}

func TestVPNForwardFilterStepOnAnEarlierFormServer(t *testing.T) {
	fake := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0"}
	answer := runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterApplied || len(fake.applied) != 1 || fake.writes != 1 {
		t.Fatalf("answer=%+v applied=%d writes=%d", answer, len(fake.applied), fake.writes)
	}
	if fake.applied[0] != vpnForwardFilterScript("eth0") {
		t.Fatal("the running table did not get the filter's own transaction")
	}
	if form, _ := classifyVPNConfig(fake.config); form != vpnConfigFiltered {
		t.Fatalf("the configuration was not brought to the new form:\n%s", fake.config)
	}
	if !strings.Contains(string(fake.config), "[Peer]\nPublicKey = "+testVPNKey) ||
		strings.Replace(string(fake.config), vpnForwardFilterPostUp("eth0")+"\n", "", 1) != earlierVPNConfig(true) {
		t.Fatal("the configuration changed beyond the one added line")
	}
	// A second run changes nothing.
	again := runVPNForwardFilter(context.Background(), fake.host())
	if again.State != transport.VPNForwardFilterFiltered || len(fake.applied) != 1 || fake.writes != 1 {
		t.Fatalf("second run: answer=%+v applied=%d writes=%d", again, len(fake.applied), fake.writes)
	}
}

func TestVPNForwardFilterStepWithTheInterfaceDownWritesOnlyTheConfiguration(t *testing.T) {
	fake := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(false)), up: false, wan: "eth0"}
	answer := runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterApplied || len(fake.applied) != 0 || fake.inspected != 0 || fake.writes != 1 {
		t.Fatalf("answer=%+v applied=%d inspected=%d writes=%d", answer, len(fake.applied), fake.inspected, fake.writes)
	}
}

func TestVPNForwardFilterStepLeavesAnOwnerChangedServerAlone(t *testing.T) {
	owner := strings.Replace(earlierVPNConfig(true), "ListenPort = 51820\n", "ListenPort = 51820\nMTU = 1380\n", 1)
	filteredConfig := []byte(strings.Replace(earlierVPNConfig(true), earlierMasqueradeLineEth0+"\n", earlierMasqueradeLineEth0+"\n"+vpnForwardFilterPostUp("eth0")+"\n", 1))
	ownerTable := strings.Replace(earlierVPNTableEth0, "\t}\n}", "\t\tip saddr 10.8.0.0/24 oifname \"eth1\" masquerade\n\t}\n}", 1)
	for _, tc := range []struct {
		name string
		fake *fakeVPNFilterHost
	}{
		{"configuration", &fakeVPNFilterHost{config: []byte(owner), up: true, table: earlierVPNTableEth0, wan: "eth0"}},
		{"table", &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: ownerTable, wan: "eth0"}},
		{"table gone", &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, wan: "eth0"}},
		{"chain removed", &fakeVPNFilterHost{config: filteredConfig, up: true, table: earlierVPNTableEth0, wan: "eth0"}},
	} {
		name, fake := tc.name, tc.fake
		before := string(fake.config)
		answer := runVPNForwardFilter(context.Background(), fake.host())
		if answer.State != transport.VPNForwardFilterOwnerChanged || len(fake.applied) != 0 || fake.writes != 0 || string(fake.config) != before {
			t.Errorf("%s: answer=%+v applied=%d writes=%d", name, answer, len(fake.applied), fake.writes)
		}
		if answer.Line != vpnForwardFilterPostUp("eth0") {
			t.Errorf("%s: the line to add is %q", name, answer.Line)
		}
	}
}

func TestVPNForwardFilterStepFailureTakesNothingDown(t *testing.T) {
	fake := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0",
		applyErr: errors.New("nftables did not take the filter: Error: syntax error")}
	answer := runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterFailed || answer.Part != "apply" || fake.writes != 0 ||
		fake.table != earlierVPNTableEth0 || string(fake.config) != earlierVPNConfig(true) {
		t.Fatalf("answer=%+v writes=%d", answer, fake.writes)
	}
	// The configuration cannot be written after the running table got the
	// filter: the filter stays (it only limits), and the next start writes
	// the configuration alone.
	fake = &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0",
		writeErr: errors.New("read-only file system")}
	answer = runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterFailed || answer.Part != "write" || len(fake.applied) != 1 || fake.table != filteredVPNTable("eth0") {
		t.Fatalf("write failure: answer=%+v applied=%d", answer, len(fake.applied))
	}
	fake.writeErr = nil
	answer = runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterApplied || len(fake.applied) != 1 || fake.writes != 1 {
		t.Fatalf("next start: answer=%+v applied=%d writes=%d", answer, len(fake.applied), fake.writes)
	}
	// No configuration: nothing to do; an unreadable one is a failure.
	if answer := runVPNForwardFilter(context.Background(), (&fakeVPNFilterHost{absent: true}).host()); answer.State != transport.VPNForwardFilterNone {
		t.Fatalf("no configuration: %+v", answer)
	}
	if answer := runVPNForwardFilter(context.Background(), (&fakeVPNFilterHost{readErr: errors.New("bad mode")}).host()); answer.State != transport.VPNForwardFilterFailed {
		t.Fatalf("unreadable configuration: %+v", answer)
	}
}

// TestVPNForwardFilterNftCheck hands the new setup's table to nft's check
// mode (nothing is loaded) where the system allows it: the masquerade line's
// commands as bash would pass them, then the filter's transaction.
func TestVPNForwardFilterNftCheck(t *testing.T) {
	nft := "/usr/sbin/nft"
	unshare, err := exec.LookPath("unshare")
	if _, statErr := os.Stat(nft); statErr != nil || err != nil {
		t.Skip("nft or unshare is not available")
	}
	var commands []string
	for _, command := range strings.Split(strings.TrimPrefix(earlierMasqueradeLineEth0, "PostUp = "), "; nft ") {
		commands = append(commands, strings.ReplaceAll(strings.TrimPrefix(command, "nft "), "'", ""))
	}
	commands = append(commands, vpnForwardFilterScript("eth0"))
	file := filepath.Join(t.TempDir(), "vpn.nft")
	if err := os.WriteFile(file, []byte(strings.Join(commands, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(unshare, "-rn", nft, "-c", "-f", file).CombinedOutput()
	if err != nil {
		if strings.Contains(string(output), "Operation not permitted") || strings.Contains(string(output), "unshare failed") {
			t.Skipf("this system does not allow the check: %s", output)
		}
		t.Fatalf("nft -c refused the table: %v\n%s", err, output)
	}
}
