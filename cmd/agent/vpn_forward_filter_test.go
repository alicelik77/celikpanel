package main

import (
	"context"
	"errors"
	"io/fs"
	"math/rand"
	"net/netip"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/netguard"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The masquerade line exactly as every release since alpha.1 writes it for
// eth0 (cmd/agent/vpn_rpc.go before 8 December 2026), kept literally here so
// a change of its bytes cannot pass unnoticed.
const earlierMasqueradeLineEth0 = `PostUp = nft add table inet celikpanel_vpn '{ comment "celikpanel-vpn-managed"; }'; nft add chain inet celikpanel_vpn postrouting '{ type nat hook postrouting priority 100 ; }'; nft add rule inet celikpanel_vpn postrouting ip saddr 10.8.0.0/24 oifname "eth0" masquerade comment "celikpanel-vpn-managed"`

// filterLineV1Eth0 is the filter line of version 1 for eth0, exactly as this
// release writes it. A change of the rendered line is a new version: raise
// vpnForwardFilterVersion, keep this literal as the earlier version the step
// must recognise and replace, and pin the new line beside it.
const filterLineV1Eth0 = `PostUp = nft 'add table inet celikpanel_vpn; add chain inet celikpanel_vpn forward { type filter hook forward priority 0; policy accept; }; flush chain inet celikpanel_vpn forward; add rule inet celikpanel_vpn forward iifname "wg0" oifname "wg0" counter drop comment "celikpanel-vpn-filter-v1"; add rule inet celikpanel_vpn forward iifname "wg0" meta nfproto ipv6 counter drop comment "celikpanel-vpn-filter-v1"; add rule inet celikpanel_vpn forward iifname "wg0" ip daddr { 0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 168.63.129.16/32, 169.254.0.0/16, 172.16.0.0/12, 192.0.0.0/24, 192.0.2.0/24, 192.88.99.0/24, 192.168.0.0/16, 198.18.0.0/15, 198.51.100.0/24, 203.0.113.0/24, 224.0.0.0/4, 240.0.0.0/4 } counter drop comment "celikpanel-vpn-filter-v1"; add rule inet celikpanel_vpn forward iifname "wg0" oifname != "eth0" counter drop comment "celikpanel-vpn-filter-v1"; add rule inet celikpanel_vpn forward iifname "wg0" tcp dport 25 counter drop comment "celikpanel-vpn-filter-v1"; add rule inet celikpanel_vpn forward oifname "wg0" ct state != { established, related } counter drop comment "celikpanel-vpn-filter-v1"; add chain inet celikpanel_vpn output { type filter hook output priority 0; policy accept; }; flush chain inet celikpanel_vpn output; add rule inet celikpanel_vpn output oifname "wg0" meta skuid != 0 ct state != { established, related } counter drop comment "celikpanel-vpn-filter-v1"; add chain inet celikpanel_vpn input { type filter hook input priority 0; policy accept; }; flush chain inet celikpanel_vpn input; add rule inet celikpanel_vpn input iifname "wg0" meta nfproto ipv6 counter drop comment "celikpanel-vpn-filter-v1"; add rule inet celikpanel_vpn input iifname "wg0" ip daddr != 10.8.0.1 ip daddr { 0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 168.63.129.16/32, 169.254.0.0/16, 172.16.0.0/12, 192.0.0.0/24, 192.0.2.0/24, 192.88.99.0/24, 192.168.0.0/16, 198.18.0.0/15, 198.51.100.0/24, 203.0.113.0/24, 224.0.0.0/4, 240.0.0.0/4 } counter drop comment "celikpanel-vpn-filter-v1"'`

// The unreleased form of 8 December 2026 (head 7dfeb1934): a marker without
// a version. It was never published, so it is not recognised as ours.
const unreleasedFilterLineEth0 = `PostUp = nft 'add table inet celikpanel_vpn; add chain inet celikpanel_vpn forward { type filter hook forward priority 0; policy accept; }; add rule inet celikpanel_vpn forward iifname "wg0" oifname "wg0" counter drop comment "celikpanel-vpn-filter"'`

// vpnFilterFixture is `nft list table inet celikpanel_vpn` as nftables
// v1.1.3 (Debian 13) printed it after the new setup's two PostUp lines for
// eth0 ran in a private network namespace (10 December 2026).
const vpnFilterFixture = "testdata/vpn-forward-filter-v1.nft-1.1.3.txt"

func readVPNFilterFixture(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(vpnFilterFixture)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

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

func withFilterLine(config, line string) string {
	return strings.Replace(config, earlierMasqueradeLineEth0+"\n", earlierMasqueradeLineEth0+"\n"+line+"\n", 1)
}

// The listing an earlier release's running table gives (nft list table).
const earlierVPNTableEth0 = `table inet celikpanel_vpn {
	comment "celikpanel-vpn-managed"
	chain postrouting {
		type nat hook postrouting priority srcnat; policy accept;
		ip saddr 10.8.0.0/24 oifname "eth0" masquerade comment "celikpanel-vpn-managed"
	}
}
`

func TestVPNNewSetupConfigurationHoldsTheFilter(t *testing.T) {
	config := renderVPNServerConfig(testVPNKey, "eth0")
	if !strings.Contains(string(config), "\n"+earlierMasqueradeLineEth0+"\n"+vpnForwardFilterPostUp("eth0")+"\nPostDown = nft delete table inet celikpanel_vpn\n") {
		t.Fatalf("the new setup's lines are not the earlier masquerade line, then the filter, then PostDown:\n%s", config)
	}
	if form, wan, _ := classifyVPNConfig(config); form != vpnConfigFiltered || wan != "eth0" {
		t.Fatalf("a new setup's configuration is read as %d/%q", form, wan)
	}
	if !managedVPNConfig(config) {
		t.Fatal("a new setup's configuration is not managed")
	}
	script := strings.TrimSuffix(strings.TrimPrefix(vpnForwardFilterPostUp("eth0"), "PostUp = nft '"), "'")
	// wg-quick cuts a line at '#', replaces %i and runs it through bash.
	for _, forbidden := range []string{"#", "'", "%"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("the filter script holds %q", forbidden)
		}
	}
	// Each chain is added, then flushed, then filled, in the one
	// transaction: the line is safe at every start.
	for _, chain := range vpnFilterChainNames {
		added := "add chain inet celikpanel_vpn " + chain + " { type filter hook " + chain + " priority 0; policy accept; }; flush chain inet celikpanel_vpn " + chain + "; add rule inet celikpanel_vpn " + chain + " "
		if !strings.Contains(script, added) {
			t.Errorf("the %s chain is not added, flushed and filled in that order", chain)
		}
	}
	if !strings.HasPrefix(script, "add table inet celikpanel_vpn; ") {
		t.Error("the configuration's line does not stand alone")
	}
	live := vpnForwardFilterScript("eth0", true)
	if strings.Contains(live, "add table") || live != strings.TrimPrefix(script, "add table inet celikpanel_vpn; ") {
		t.Errorf("the live add is not the line's script without its add table:\n%s", live)
	}
	for _, flushed := range regexp.MustCompile(`flush chain inet celikpanel_vpn ([^;\s]+)`).FindAllStringSubmatch(script, -1) {
		if !vpnFilterChainName(flushed[1]) {
			t.Errorf("the line flushes %s, which is not the filter's", flushed[1])
		}
	}
	if strings.Contains(script, "masquerade") || strings.Contains(script, "delete") || strings.Contains(script, "postrouting") {
		t.Error("the filter script touches more than its own chains")
	}
}

// TestVPNForwardFilterRenderedLineIsPinned: today's line, literally. A
// change of the list or of a rule changes these bytes, and that is a new
// version of the filter, made on purpose.
func TestVPNForwardFilterRenderedLineIsPinned(t *testing.T) {
	if got := vpnForwardFilterPostUp("eth0"); got != filterLineV1Eth0 {
		t.Fatalf("the filter line changed: that is a new filter version (raise vpnForwardFilterVersion, keep the earlier line as one the step replaces, pin the new one):\n%s", got)
	}
	if version, ok := vpnFilterLineVersion(filterLineV1Eth0); !ok || version != 1 || vpnForwardFilterVersion != 1 {
		t.Fatalf("the published line is version %d/%v", version, ok)
	}
}

// TestVPNForwardFilterSetIsTheAddressRule: the set every "not public" rule
// holds is netguard's rule, address for address: at each edge of every range
// and at a sample of addresses, an address is in the set exactly when
// netguard.IsInternal says so. The sandbox's denied IPv4 addresses are in it.
func TestVPNForwardFilterSetIsTheAddressRule(t *testing.T) {
	script := vpnForwardFilterScript("eth0", false)
	sets := regexp.MustCompile(`ip daddr \{ ([^{}]*) \}`).FindAllStringSubmatch(script, -1)
	if len(sets) != 2 || sets[0][1] != sets[1][1] {
		t.Fatalf("the forward and input chains do not hold the one set: %v", sets)
	}
	var list []netip.Prefix
	for _, element := range strings.Split(sets[0][1], ", ") {
		list = append(list, netip.MustParsePrefix(element))
	}
	inList := func(addr netip.Addr) bool {
		for _, prefix := range list {
			if prefix.Contains(addr) {
				return true
			}
		}
		return false
	}
	var probes []netip.Addr
	for _, prefix := range list {
		span := prefixSpan(prefix)
		for _, value := range []uint32{span.first, span.last, span.first - 1, span.last + 1} {
			probes = append(probes, netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)}))
		}
	}
	random := rand.New(rand.NewSource(10122026))
	for range 200000 {
		value := random.Uint32()
		probes = append(probes, netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)}))
	}
	for _, addr := range probes {
		if inList(addr) != netguard.IsInternal(addr) {
			t.Fatalf("%s: the VPN's filter says %v, the address rule %v", addr, inList(addr), netguard.IsInternal(addr))
		}
	}
	for _, value := range sitesandbox.DeniedAddresses {
		if prefix, err := netip.ParsePrefix(value); err == nil && prefix.Addr().Is4() && !inList(prefix.Addr()) {
			t.Errorf("the sandbox's denied %s is not in the filter's set", value)
		}
	}
}

// TestVPNFilterRulesTouchOnlyTheVPNInterface: every rule names the VPN
// interface on the way in (forward, input) or out (forward, output), so
// traffic that neither enters nor leaves the VPN matches none of them.
func TestVPNFilterRulesTouchOnlyTheVPNInterface(t *testing.T) {
	rules := vpnFilterChainRules("eth0")
	for _, chain := range vpnFilterChainNames {
		for _, rule := range rules[chain] {
			in, out := strings.HasPrefix(rule, `iifname "wg0" `), strings.HasPrefix(rule, `oifname "wg0" `)
			switch {
			case chain == "output" && !out,
				chain == "input" && !in,
				chain == "forward" && !in && !out:
				t.Errorf("%s: %q does not name the VPN interface", chain, rule)
			}
		}
	}
	if len(rules["forward"]) != 6 || len(rules["output"]) != 1 || len(rules["input"]) != 2 {
		t.Fatalf("the chains hold %d/%d/%d rules", len(rules["forward"]), len(rules["output"]), len(rules["input"]))
	}
}

func TestVPNConfigRecognisersAcceptEveryForm(t *testing.T) {
	for _, peers := range []bool{false, true} {
		earlier := []byte(earlierVPNConfig(peers))
		if form, wan, _ := classifyVPNConfig(earlier); form != vpnConfigEarlier || wan != "eth0" {
			t.Fatalf("peers=%v: the earlier form is read as %d/%q", peers, form, wan)
		}
		filtered := []byte(withFilterLine(string(earlier), filterLineV1Eth0))
		if form, _, line := classifyVPNConfig(filtered); form != vpnConfigFiltered || line != filterLineV1Eth0 {
			t.Fatalf("peers=%v: the filtered form is read as %d", peers, form)
		}
		// A later release (version 2) reads this release's line as its own,
		// earlier version.
		if form, wan, line := classifyVPNConfigAt(filtered, 2); form != vpnConfigFilterEarlier || wan != "eth0" || line != filterLineV1Eth0 {
			t.Fatalf("peers=%v: version 1 under version 2 is read as %d/%q", peers, form, wan)
		}
		// What an earlier release checks before it manages the VPN.
		if !managedVPNConfig(earlier) || !managedVPNConfig(filtered) {
			t.Fatal("a form CelikPanel wrote is not recognised as managed")
		}
		if !vpnConfigHoldsFilter(filtered) || vpnConfigHoldsFilter(earlier) {
			t.Fatal("the configuration's fact is not read")
		}
	}
	base := earlierVPNConfig(true)
	for _, tc := range []struct{ name, config string }{
		{"an extra line", strings.Replace(base, "ListenPort = 51820\n", "ListenPort = 51820\nDNS = 10.0.0.1\n", 1)},
		{"another address", strings.Replace(base, "Address = 10.8.0.1/24", "Address = 10.9.0.1/24", 1)},
		{"the owner's own PostUp", strings.Replace(base, earlierMasqueradeLineEth0, "PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE", 1)},
		{"a filter for another interface", withFilterLine(base, vpnForwardFilterPostUp("ens3"))},
		{"a changed masquerade line", strings.Replace(base, "priority 100 ;", "priority 90 ;", 1)},
		{"no header", strings.Replace(base, "# CelikPanel VPN server - managed by the panel.\n", "", 1)},
		{"the unreleased line without a version", withFilterLine(base, unreleasedFilterLineEth0)},
		{"a hand-changed version 1 line", withFilterLine(base, strings.Replace(filterLineV1Eth0, " tcp dport 25", " tcp dport 26", 1))},
		{"a line of a later version", withFilterLine(base, strings.ReplaceAll(filterLineV1Eth0, "filter-v1", "filter-v2"))},
		{"a line that touches another table", withFilterLine(base, strings.Replace(filterLineV1Eth0, "flush chain inet celikpanel_vpn input", "flush chain inet filter input", 1))},
	} {
		if form, _, _ := classifyVPNConfig([]byte(tc.config)); form != vpnConfigOther {
			t.Errorf("%s: read as CelikPanel's form %d", tc.name, form)
		}
	}
	if _, ok := vpnFilterLineVersion(unreleasedFilterLineEth0); ok {
		t.Error("the unreleased line is read as a version of ours")
	}
	if vpnConfigCarriesOurMarker([]byte("[Interface]\nAddress = 10.9.0.1/24\nPrivateKey = " + testVPNKey + "\n")) {
		t.Error("an owner's own WireGuard configuration is read as CelikPanel's")
	}
}

// TestVPNTableRecognisersReadTheRealListing: the recogniser reads what
// nftables printed (the fixture), compares every rule and the set's
// addresses, and tells an earlier version, an owner's change and a trimmed
// set apart.
func TestVPNTableRecognisersReadTheRealListing(t *testing.T) {
	fixture := readVPNFilterFixture(t)
	if !managedVPNNFTTable(earlierVPNTableEth0) || !managedVPNNFTTable(fixture) {
		t.Fatal("a table CelikPanel brings up is not recognised as managed by an earlier release")
	}
	if earlier, filter := classifyVPNTable(earlierVPNTableEth0, "eth0"); !earlier || filter != vpnTableFilterAbsent {
		t.Fatalf("earlier table: %v/%d", earlier, filter)
	}
	if earlier, filter := classifyVPNTable(fixture, "eth0"); !earlier || filter != vpnTableFilterOurs {
		t.Fatalf("the real listing: %v/%d", earlier, filter)
	}
	if earlier, filter := classifyVPNTable(fixture, ""); !earlier || filter != vpnTableFilterOurs {
		t.Fatal("the read that only looks does not see the filter")
	}
	counted := regexp.MustCompile(`packets 0 bytes 0`).ReplaceAllString(fixture, "packets 17 bytes 1020")
	if _, filter := classifyVPNTable(counted, "eth0"); filter != vpnTableFilterOurs {
		t.Fatal("counters that rose change the answer")
	}
	// The set as the configuration writes it (a /32 with its length, the two
	// ranges unmerged), and wrapped over several lines.
	unmerged := strings.ReplaceAll(strings.ReplaceAll(fixture, "168.63.129.16,", "168.63.129.16/32,"), "224.0.0.0/3 }", "224.0.0.0/4, 240.0.0.0/4 }")
	wrapped := strings.ReplaceAll(unmerged, "ip daddr { 0.0.0.0/8, ", "ip daddr { 0.0.0.0/8,\n\t\t\t\t")
	for name, listing := range map[string]string{"unmerged": unmerged, "wrapped": wrapped} {
		if _, filter := classifyVPNTable(listing, "eth0"); filter != vpnTableFilterOurs {
			t.Errorf("%s: the set is not read by its addresses", name)
		}
	}
	// A later release (version 2) reads this release's chains as an earlier
	// version.
	if earlier, filter := classifyVPNTableAt(fixture, "eth0", 2); !earlier || filter != vpnTableFilterEarlier {
		t.Fatalf("version 1 under version 2: %v/%d", earlier, filter)
	}
	older := strings.Replace(earlierVPNTableEth0, "priority srcnat;", "priority 100;", 1)
	if earlier, _ := classifyVPNTable(older, "eth0"); !earlier {
		t.Fatal("a numeric priority is not read as the earlier table")
	}
	for _, tc := range []struct {
		name, table, wan string
		earlier          bool
		filter           vpnTableFilter
	}{
		{"the owner's masquerade rule", strings.Replace(earlierVPNTableEth0, "\t}\n}", "\t\tip saddr 10.8.0.0/24 oifname \"eth1\" masquerade\n\t}\n}", 1), "eth0", false, vpnTableFilterAbsent},
		{"another interface", earlierVPNTableEth0, "ens3", false, vpnTableFilterAbsent},
		{"an accept in place of a drop", strings.Replace(fixture, `oifname "wg0" counter packets 0 bytes 0 drop`, `oifname "wg0" counter packets 0 bytes 0 accept`, 1), "eth0", true, vpnTableFilterOther},
		{"a trimmed set", strings.Replace(fixture, " 169.254.0.0/16,", "", 1), "eth0", true, vpnTableFilterOther},
		{"a rule removed", strings.Replace(fixture, "\t\tiifname \"wg0\" tcp dport 25 counter packets 0 bytes 0 drop comment \"celikpanel-vpn-filter-v1\"\n", "", 1), "eth0", true, vpnTableFilterOther},
		{"a chain removed", regexp.MustCompile(`(?s)\tchain output \{.*?\n\t\}\n\n`).ReplaceAllString(fixture, ""), "eth0", true, vpnTableFilterOther},
		{"the owner's rule in the output chain", strings.Replace(fixture, "\tchain output {\n\t\ttype filter hook output priority filter; policy accept;\n", "\tchain output {\n\t\ttype filter hook output priority filter; policy accept;\n\t\tmeta skuid 1000 accept\n", 1), "eth0", true, vpnTableFilterOther},
		{"a policy drop", strings.Replace(fixture, "hook input priority filter; policy accept;", "hook input priority filter; policy drop;", 1), "eth0", true, vpnTableFilterOther},
		{"another chain of the owner", strings.Replace(fixture, "\tchain input {", "\tchain mine {\n\t\ttype filter hook input priority 10; policy accept;\n\t}\n\n\tchain input {", 1), "eth0", false, vpnTableFilterOurs},
		{"the unreleased marker", strings.ReplaceAll(fixture, "celikpanel-vpn-filter-v1", "celikpanel-vpn-filter"), "eth0", true, vpnTableFilterOther},
	} {
		if earlier, filter := classifyVPNTable(tc.table, tc.wan); earlier != tc.earlier || filter != tc.filter {
			t.Errorf("%s: %v/%d, want %v/%d", tc.name, earlier, filter, tc.earlier, tc.filter)
		}
	}
}

// fakeVPNFilterHost keeps the configuration, the running table and the
// Agent's record, and counts every change.
type fakeVPNFilterHost struct {
	config      []byte
	absent      bool
	up          bool
	table       string
	applyErr    error
	writeErr    error
	applied     []string
	writes      int
	inspected   int
	readErr     error
	permissions bool
	upErr       error
	wan         string
	noRoute     bool
	record      vpnForwardFilterRecord
	recordSaves int
	// afterApply and afterWrite change the host between the step's own
	// changes (a VPN restart that races the step).
	afterApply func(*fakeVPNFilterHost)
	afterWrite func(*fakeVPNFilterHost)
}

func (f *fakeVPNFilterHost) host() vpnForwardFilterHost {
	return vpnForwardFilterHost{
		readConfig: func() ([]byte, error) {
			if f.absent {
				return nil, fs.ErrNotExist
			}
			return append([]byte(nil), f.config...), f.readErr
		},
		configPermissionsChanged: func() bool { return f.permissions },
		interfaceUp:              func(context.Context) (bool, error) { return f.up, f.upErr },
		inspectTable: func(context.Context) (bool, string, error) {
			f.inspected++
			return f.table != "", f.table, nil
		},
		apply: func(_ context.Context, script string) error {
			f.applied = append(f.applied, script)
			if f.applyErr != nil {
				return f.applyErr
			}
			if f.table == "" || strings.Contains(script, "add table") {
				return errors.New("a live add without the table")
			}
			// The chains of the version the script carries, as nft prints them.
			marker := regexp.MustCompile(`celikpanel-vpn-filter-v[0-9]+`).FindString(script)
			f.table = strings.ReplaceAll(strings.ReplaceAll(readVPNFilterFixtureRaw(), "eth0", f.wan), "celikpanel-vpn-filter-v1", marker)
			if f.afterApply != nil {
				f.afterApply(f)
			}
			return nil
		},
		defaultRoute: func(context.Context) (string, error) {
			if f.noRoute {
				return "", errors.New("no default network route is available")
			}
			return "eth0", nil
		},
		writeConfig: func(before, after []byte) error {
			if string(before) != string(f.config) {
				return errVPNConfigChangedMeanwhile
			}
			if f.writeErr != nil {
				return f.writeErr
			}
			f.writes++
			f.config = append([]byte(nil), after...)
			if f.afterWrite != nil {
				f.afterWrite(f)
			}
			return nil
		},
		loadRecord: func() vpnForwardFilterRecord { return f.record },
		saveRecord: func(record vpnForwardFilterRecord) error {
			f.recordSaves++
			f.record = record
			return nil
		},
		now: func() time.Time { return time.Date(2026, 12, 10, 1, 0, 0, 0, time.UTC) },
	}
}

func readVPNFilterFixtureRaw() string {
	raw, err := os.ReadFile(vpnFilterFixture)
	if err != nil {
		panic(err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

func TestVPNForwardFilterStepOnAnEarlierFormServer(t *testing.T) {
	fake := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0"}
	answer := runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterApplied || len(fake.applied) != 1 || fake.writes != 1 {
		t.Fatalf("answer=%+v applied=%d writes=%d", answer, len(fake.applied), fake.writes)
	}
	if fake.applied[0] != vpnForwardFilterScript("eth0", true) || strings.Contains(fake.applied[0], "add table") {
		t.Fatal("the running table did not get the filter's own transaction, without add table")
	}
	if form, _, _ := classifyVPNConfig(fake.config); form != vpnConfigFiltered {
		t.Fatalf("the configuration was not brought to the new form:\n%s", fake.config)
	}
	if string(fake.config) != withFilterLine(earlierVPNConfig(true), filterLineV1Eth0) {
		t.Fatal("the configuration changed beyond the one added line")
	}
	if fake.record.Written != 1 || fake.recordSaves != 1 {
		t.Fatalf("the Agent's record: %+v", fake.record)
	}
	// The table was read before, after the live add and after the write.
	if fake.inspected != 3 {
		t.Fatalf("the table was read %d times", fake.inspected)
	}
	// A second run changes nothing.
	again := runVPNForwardFilter(context.Background(), fake.host())
	if again.State != transport.VPNForwardFilterFiltered || len(fake.applied) != 1 || fake.writes != 1 || fake.recordSaves != 1 {
		t.Fatalf("second run: answer=%+v applied=%d writes=%d", again, len(fake.applied), fake.writes)
	}
}

func TestVPNForwardFilterStepWithTheInterfaceDownWritesOnlyTheConfiguration(t *testing.T) {
	fake := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(false)), up: false, wan: "eth0"}
	answer := runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterApplied || len(fake.applied) != 0 || fake.inspected != 0 || fake.writes != 1 || fake.record.Written != 1 {
		t.Fatalf("answer=%+v applied=%d inspected=%d writes=%d", answer, len(fake.applied), fake.inspected, fake.writes)
	}
}

// TestVPNForwardFilterEarlierVersionIsReplaced: under a later version, this
// release's line and chains are "ours, earlier": the live chains are replaced
// in one transaction (add, flush, fill) and the line is replaced in place.
func TestVPNForwardFilterEarlierVersionIsReplaced(t *testing.T) {
	config := []byte(withFilterLine(earlierVPNConfig(true), filterLineV1Eth0))
	fake := &fakeVPNFilterHost{config: config, up: true, table: readVPNFilterFixtureRaw(), wan: "eth0", record: vpnForwardFilterRecord{Written: 1}}
	answer := runVPNForwardFilterAt(context.Background(), fake.host(), 2)
	if answer.State != transport.VPNForwardFilterApplied || len(fake.applied) != 1 || fake.writes != 1 || fake.record.Written != 2 {
		t.Fatalf("version 1 under version 2: answer=%+v applied=%d writes=%d record=%+v", answer, len(fake.applied), fake.writes, fake.record)
	}
	if fake.applied[0] != renderVPNFilterScript("eth0", true, 2) {
		t.Fatal("the live chains were not replaced by version 2's transaction")
	}
	if string(fake.config) != withFilterLine(earlierVPNConfig(true), vpnFilterPostUpAt("eth0", 2)) {
		t.Fatalf("the line was not replaced in place:\n%s", fake.config)
	}
	// The owner's removal is still told apart under the later version.
	removed := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0", record: vpnForwardFilterRecord{Written: 1}}
	if answer := runVPNForwardFilterAt(context.Background(), removed.host(), 2); answer.Part != "removed" || len(removed.applied) != 0 {
		t.Fatalf("removed under version 2: %+v", answer)
	}
}

func TestVPNForwardFilterStepLeavesAnOwnerChangedServerAlone(t *testing.T) {
	owner := strings.Replace(earlierVPNConfig(true), "ListenPort = 51820\n", "ListenPort = 51820\nMTU = 1380\n", 1)
	filteredConfig := []byte(withFilterLine(earlierVPNConfig(true), filterLineV1Eth0))
	ownerTable := strings.Replace(earlierVPNTableEth0, "\t}\n}", "\t\tip saddr 10.8.0.0/24 oifname \"eth1\" masquerade\n\t}\n}", 1)
	for _, tc := range []struct {
		name, part string
		fake       *fakeVPNFilterHost
	}{
		{"configuration", "config", &fakeVPNFilterHost{config: []byte(owner), up: true, table: earlierVPNTableEth0, wan: "eth0"}},
		{"table", "table", &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: ownerTable, wan: "eth0"}},
		{"line removed by the owner", "removed", &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0", record: vpnForwardFilterRecord{Written: 1}}},
		{"line removed, interface down", "removed", &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), wan: "eth0", record: vpnForwardFilterRecord{Written: 1}}},
		{"permissions", "permissions", &fakeVPNFilterHost{readErr: errors.New("VPN configuration file failed security validation"), permissions: true, wan: "eth0"}},
		{"a changed chain", "table", &fakeVPNFilterHost{config: filteredConfig, up: true, wan: "eth0",
			table: strings.Replace(readVPNFilterFixtureRaw(), " 169.254.0.0/16,", "", 2)}},
	} {
		name, fake := tc.name, tc.fake
		before := string(fake.config)
		answer := runVPNForwardFilter(context.Background(), fake.host())
		if answer.State != transport.VPNForwardFilterOwnerChanged || answer.Part != tc.part || len(fake.applied) != 0 || fake.writes != 0 || string(fake.config) != before || fake.recordSaves != 0 {
			t.Errorf("%s: answer=%+v applied=%d writes=%d", name, answer, len(fake.applied), fake.writes)
		}
		if answer.Line != vpnForwardFilterPostUp("eth0") {
			t.Errorf("%s: the line to add is %q", name, answer.Line)
		}
	}
	// An owner's own WireGuard, with no marker of CelikPanel: nothing to say.
	foreign := &fakeVPNFilterHost{config: []byte("[Interface]\nAddress = 10.9.0.1/24\nPrivateKey = " + testVPNKey + "\nPostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE\n"), up: true, wan: "eth0"}
	if answer := runVPNForwardFilter(context.Background(), foreign.host()); answer.State != transport.VPNForwardFilterNone || answer.Line != "" || foreign.inspected != 0 {
		t.Fatalf("an owner's own WireGuard: %+v", answer)
	}
}

func TestVPNForwardFilterStepFailureTakesNothingDown(t *testing.T) {
	fake := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0",
		applyErr: errors.New("nftables did not take the filter: Error: syntax error")}
	answer := runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterFailed || answer.Part != "apply" || fake.writes != 0 ||
		fake.table != earlierVPNTableEth0 || string(fake.config) != earlierVPNConfig(true) || fake.record.Written != 0 {
		t.Fatalf("answer=%+v writes=%d", answer, fake.writes)
	}
	// The configuration cannot be written after the running table got the
	// filter: the filter stays (it only limits), and the next start writes
	// the configuration alone.
	fake = &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0",
		writeErr: errors.New("read-only file system")}
	answer = runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterFailed || answer.Part != "write" || len(fake.applied) != 1 || fake.record.Written != 0 {
		t.Fatalf("write failure: answer=%+v applied=%d", answer, len(fake.applied))
	}
	fake.writeErr = nil
	answer = runVPNForwardFilter(context.Background(), fake.host())
	if answer.State != transport.VPNForwardFilterApplied || len(fake.applied) != 1 || fake.writes != 1 || fake.record.Written != 1 {
		t.Fatalf("next start: answer=%+v applied=%d writes=%d", answer, len(fake.applied), fake.writes)
	}
	// No configuration: nothing to do, and the record is forgotten.
	gone := &fakeVPNFilterHost{absent: true, record: vpnForwardFilterRecord{Written: 1}}
	if answer := runVPNForwardFilter(context.Background(), gone.host()); answer.State != transport.VPNForwardFilterNone || gone.record.Written != 0 {
		t.Fatalf("no configuration: %+v", answer)
	}
	// An unreadable configuration is a failure; the line is given only when
	// it can be known.
	if answer := runVPNForwardFilter(context.Background(), (&fakeVPNFilterHost{readErr: errors.New("input/output error")}).host()); answer.State != transport.VPNForwardFilterFailed || answer.Part != "read" || answer.Line == "" {
		t.Fatalf("unreadable configuration: %+v", answer)
	}
	if answer := runVPNForwardFilter(context.Background(), (&fakeVPNFilterHost{readErr: errors.New("input/output error"), noRoute: true}).host()); answer.Part != "read" || answer.Line != "" {
		t.Fatalf("unreadable configuration without a route: %+v", answer)
	}
}

// TestVPNForwardFilterStepAndARestartingVPN: the live add has no "add
// table", so a table that is gone makes it fail as a whole ("restarting",
// the Panel tries again); a restart between the live add and the write is
// seen by the read after the write; an interface up without its table gets
// only the configuration and the words "not loaded".
func TestVPNForwardFilterStepAndARestartingVPN(t *testing.T) {
	gone := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0"}
	gone.applyErr = errors.New("nftables did not take the filter: No such file or directory")
	host := gone.host()
	inspect := host.inspectTable
	reads := 0
	host.inspectTable = func(ctx context.Context) (bool, string, error) {
		reads++
		if reads > 1 {
			gone.table = ""
		}
		return inspect(ctx)
	}
	if answer := runVPNForwardFilter(context.Background(), host); answer.State != transport.VPNForwardFilterFailed || answer.Part != "restarting" || gone.writes != 0 {
		t.Fatalf("table gone at the live add: %+v", answer)
	}

	raced := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(true)), up: true, table: earlierVPNTableEth0, wan: "eth0",
		afterWrite: func(f *fakeVPNFilterHost) { f.table = earlierVPNTableEth0 }}
	if answer := runVPNForwardFilter(context.Background(), raced.host()); answer.State != transport.VPNForwardFilterUnloaded || raced.writes != 1 || raced.record.Written != 1 {
		t.Fatalf("restart between the live add and the write: %+v", answer)
	}
	// At the next start the same state is still "not loaded", never the
	// owner's change.
	if answer := runVPNForwardFilter(context.Background(), raced.host()); answer.State != transport.VPNForwardFilterUnloaded || len(raced.applied) != 1 {
		t.Fatalf("next start after the race: %+v", answer)
	}

	flushed := &fakeVPNFilterHost{config: []byte(earlierVPNConfig(false)), up: true, wan: "eth0"}
	if answer := runVPNForwardFilter(context.Background(), flushed.host()); answer.State != transport.VPNForwardFilterUnloaded || len(flushed.applied) != 0 || flushed.writes != 1 {
		t.Fatalf("interface up without its table: %+v", answer)
	}
}
