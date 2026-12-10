//go:build linux

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/mutationpayload"
	"github.com/alicelik/celikpanel/internal/transport"
)

// TestVPNForwardFilterLiveStepLaunchesOnlyReadsAndOneTransaction runs the
// step with the live host (the live configuration read and write, the live
// interface probe, table reads and nft apply) against stand-in programs on
// PATH that record every launch: the step reads, runs one nft transaction
// without "add table", reads again, and never launches wg-quick, systemctl or
// ip link (the interface is never taken down). The live write re-reads the
// file and refuses one that changed meanwhile.
func TestVPNForwardFilterLiveStepLaunchesOnlyReadsAndOneTransaction(t *testing.T) {
	root := t.TempDir()
	configDirectory := filepath.Join(root, "wireguard")
	if err := os.Mkdir(configDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(configDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	previousDirectory, previousOwner := wgConfDir, repoFileOwnerUID
	wgConfDir = configDirectory
	repoFileOwnerUID = func(os.FileInfo) (uint32, bool) { return 0, true }
	t.Cleanup(func() { wgConfDir, repoFileOwnerUID = previousDirectory, previousOwner })

	launches := filepath.Join(root, "launches")
	table := filepath.Join(root, "table")
	filtered := filepath.Join(root, "filtered")
	touch := filepath.Join(root, "touch")
	if err := os.WriteFile(filtered, []byte(readVPNFilterFixture(t)), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	stand := `#!/bin/sh
name="${0##*/}"
printf '%s' "$name" >> "$VPN_FF_LAUNCHES"
for argument in "$@"; do printf ' [%s]' "$argument" >> "$VPN_FF_LAUNCHES"; done
printf '\n' >> "$VPN_FF_LAUNCHES"
case "$name" in
  wg)
    [ "$1 $2" = "show interfaces" ] && printf '%s\n' wg0
    ;;
  ip)
    printf '%s\n' 'default via 192.0.2.1 dev eth0'
    ;;
  nft)
    if [ "$1" = "-j" ]; then
      if [ -s "$VPN_FF_TABLE" ]; then
        printf '%s\n' '{"nftables":[{"table":{"family":"inet","name":"celikpanel_vpn","handle":1}}]}'
      else
        printf '%s\n' '{"nftables":[]}'
      fi
    elif [ "$1" = "list" ]; then
      /bin/cat "$VPN_FF_TABLE"
    else
      [ -s "$VPN_FF_TABLE" ] || exit 1
      /bin/cp "$VPN_FF_FILTERED" "$VPN_FF_TABLE"
      if [ -n "${VPN_FF_TOUCH:-}" ]; then printf '%s\n' '# changed meanwhile' >> "$VPN_FF_TOUCH"; fi
    fi
    ;;
esac
exit 0
`
	for _, name := range []string{"wg", "ip", "nft", "wg-quick", "systemctl"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(stand), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("VPN_FF_LAUNCHES", launches)
	t.Setenv("VPN_FF_TABLE", table)
	t.Setenv("VPN_FF_FILTERED", filtered)

	run := func(touchConfig bool) transport.VPNForwardFilterResponse {
		t.Helper()
		for path, value := range map[string]string{wgConfPath(): earlierVPNConfig(true), table: earlierVPNTableEth0, launches: ""} {
			if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("VPN_FF_TOUCH", "")
		if touchConfig {
			if err := os.WriteFile(touch, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("VPN_FF_TOUCH", wgConfPath())
		}
		host := vpnForwardFilterLiveHost()
		recordPath := filepath.Join(root, "record.json")
		_ = os.Remove(recordPath)
		host.loadRecord = func() vpnForwardFilterRecord { return loadVPNForwardFilterRecord(recordPath) }
		host.saveRecord = func(record vpnForwardFilterRecord) error { return saveVPNForwardFilterRecord(recordPath, record) }
		return runVPNForwardFilter(context.Background(), host)
	}

	answer := run(false)
	if answer.State != transport.VPNForwardFilterApplied {
		t.Fatalf("answer=%+v", answer)
	}
	raw, err := os.ReadFile(launches)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"wg [show] [interfaces]",
		"nft [-j] [list] [tables]",
		"nft [list] [table] [inet] [celikpanel_vpn]",
		"nft [" + vpnForwardFilterScript("eth0", true) + "]",
		"nft [-j] [list] [tables]",
		"nft [list] [table] [inet] [celikpanel_vpn]",
		"nft [-j] [list] [tables]",
		"nft [list] [table] [inet] [celikpanel_vpn]",
	}
	if got := strings.Split(strings.TrimSpace(string(raw)), "\n"); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("the step launched:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if strings.Contains(string(raw), "wg-quick") || strings.Contains(string(raw), "systemctl") || strings.Contains(string(raw), "ip [link]") {
		t.Fatal("the step took the interface down or restarted the VPN")
	}
	config, err := os.ReadFile(wgConfPath())
	if err != nil || string(config) != withFilterLine(earlierVPNConfig(true), filterLineV1Eth0) {
		t.Fatalf("the configuration was not written as the new form: %v\n%s", err, config)
	}

	// A file changed between the step's read and its write is not
	// overwritten.
	answer = run(true)
	if answer.State != transport.VPNForwardFilterFailed || answer.Part != "write" || answer.Detail != errVPNConfigChangedMeanwhile.Error() {
		t.Fatalf("a changed file: %+v", answer)
	}
	config, _ = os.ReadFile(wgConfPath())
	if !strings.HasSuffix(string(config), "# changed meanwhile\n") || strings.Contains(string(config), wgFilterMarkerPrefix) {
		t.Fatalf("the changed file was overwritten:\n%s", config)
	}
}

// TestVPNPeerSyncKeepsTheFilterLine runs the peer sync (Agent.SyncVPNPeersV2,
// whose code is the earlier release's: this branch does not change it) on a
// configuration with the filter line: the interface section, the line
// included, is kept; only the receipt marker and the peers change.
func TestVPNPeerSyncKeepsTheFilterLine(t *testing.T) {
	host := newVPNRPCTestHost(t)
	original := []byte(withFilterLine(earlierVPNConfig(true), filterLineV1Eth0))
	for _, path := range []string{host.configPath, host.liveConfigPath} {
		if err := os.WriteFile(path, original, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(host.interfacePath, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	peers := []transport.VPNPeerSpec{{PublicKey: testVPNKey, PresharedKey: testVPNKey, IP: "10.8.0.7"}}
	commitment, err := mutationpayload.CanonicalVPNPeerSync(23, peers)
	if err != nil {
		t.Fatal(err)
	}
	binding := beginVPNRPCTestMutation(t, "vpn_peer_sync", commitment.Qualifier)
	var response SyncVPNPeersResponse
	if err := (&Agent{}).SyncVPNPeersV2(&SyncVPNPeersRequest{ServiceMutationBinding: binding, DesiredGeneration: 23, Peers: peers}, &response); err != nil {
		t.Fatal(err)
	}
	if !response.Applied || response.Error != "" {
		t.Fatalf("sync response=%+v", response)
	}
	durable, err := os.ReadFile(host.configPath)
	if err != nil {
		t.Fatal(err)
	}
	if form, _, line := classifyVPNConfig(durable); form != vpnConfigFiltered || line != filterLineV1Eth0 ||
		!strings.Contains(string(durable), "AllowedIPs = 10.8.0.7/32") {
		t.Fatalf("the peer sync did not keep the filter line (form %d):\n%s", form, durable)
	}
}

// namespaceShell runs a bash script in a private network namespace (nothing
// of this machine's own network is touched), or skips where the system has
// no nft or does not allow user namespaces.
func namespaceShell(t *testing.T, flags []string, script string) string {
	t.Helper()
	if _, err := os.Stat("/usr/sbin/nft"); err != nil {
		t.Skip("nft is not installed")
	}
	unshare, err := exec.LookPath("unshare")
	if err != nil {
		t.Skip("unshare is not available")
	}
	file := filepath.Join(t.TempDir(), "run.sh")
	if err := os.WriteFile(file, []byte("set -e\nexport PATH=/usr/sbin:/usr/bin:/sbin:/bin\n"+script), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(unshare, append(flags, "bash", file)...).CombinedOutput()
	if err != nil {
		text := string(output)
		if strings.Contains(text, "Operation not permitted") || strings.Contains(text, "unshare failed") ||
			strings.Contains(text, "newuidmap") || strings.Contains(text, "unrecognized option") {
			t.Skipf("this system does not allow the namespace: %s", text)
		}
		t.Fatalf("%v\n%s", err, text)
	}
	return string(output)
}

func shellQuote(value string) string { return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'" }

// TestVPNForwardFilterLoadsForReal runs the new setup's two PostUp lines as
// wg-quick runs them (bash), in a private network namespace: nftables takes
// them and lists exactly the committed fixture; running the line a second
// time (a restart without CelikPanel's PostDown) lists the same; the live
// add over the loaded table lists the same; and the live add without the
// table fails as a whole and creates nothing.
func TestVPNForwardFilterLoadsForReal(t *testing.T) {
	masquerade := strings.TrimPrefix(earlierMasqueradeLineEth0, "PostUp = ")
	filter := strings.TrimPrefix(vpnForwardFilterPostUp("eth0"), "PostUp = ")
	output := namespaceShell(t, []string{"-rn"}, `
bash -c `+shellQuote(masquerade)+`
bash -c `+shellQuote(filter)+`
nft list table inet celikpanel_vpn
echo ===
bash -c `+shellQuote(filter)+`
nft list table inet celikpanel_vpn
echo ===
nft `+shellQuote(vpnForwardFilterScript("eth0", true))+`
nft list table inet celikpanel_vpn
echo ===
nft delete table inet celikpanel_vpn
if nft `+shellQuote(vpnForwardFilterScript("eth0", true))+` 2>/dev/null; then echo LIVE-ADD-WITHOUT-TABLE-TOOK; fi
nft list tables
echo ===
nft -c `+shellQuote(vpnForwardFilterScript("eth0", false))+` && echo CHECKED
`)
	parts := strings.Split(output, "===\n")
	if len(parts) != 5 {
		t.Fatalf("unexpected output:\n%s", output)
	}
	fixture := readVPNFilterFixture(t)
	version, _ := exec.Command("/usr/sbin/nft", "--version").Output()
	for index, listing := range parts[:3] {
		if earlier, filter := classifyVPNTable(listing, "eth0"); !earlier || filter != vpnTableFilterOurs {
			t.Fatalf("listing %d is not read as the filter (%v/%d):\n%s", index, earlier, filter, listing)
		}
		if strings.Contains(string(version), "v1.1.3") && listing != fixture {
			t.Fatalf("listing %d differs from the fixture printed by the same nft:\n%s", index, listing)
		}
	}
	if strings.TrimSpace(parts[3]) != "" {
		t.Fatalf("the live add without the table created something:\n%s", parts[3])
	}
	if !strings.Contains(parts[4], "CHECKED") {
		t.Fatalf("nft -c refused the line's script:\n%s", parts[4])
	}
	t.Logf("checked with %s", strings.TrimSpace(string(version)))
}

// TestVPNForwardFilterOutputSparesRootOnly loads the filter in a private
// network and user namespace with a stand-in wg0 (a dummy interface): a
// datagram root sends to a device's address leaves, one an ordinary account
// sends is dropped and counted by the output rule. Skipped where the system
// does not map further accounts into a user namespace.
func TestVPNForwardFilterOutputSparesRootOnly(t *testing.T) {
	for _, tool := range []string{"/usr/sbin/ip", "/usr/bin/setpriv"} {
		if _, err := os.Stat(tool); err != nil {
			if _, err := exec.LookPath(filepath.Base(tool)); err != nil {
				t.Skipf("%s is not available", tool)
			}
		}
	}
	output := namespaceShell(t, []string{"--map-root-user", "--map-auto", "-n"}, `
ip link add wg0 type dummy
ip addr add 10.8.0.1/24 dev wg0
ip link set wg0 up
bash -c `+shellQuote(strings.TrimPrefix(earlierMasqueradeLineEth0, "PostUp = "))+`
bash -c `+shellQuote(strings.TrimPrefix(vpnForwardFilterPostUp("eth0"), "PostUp = "))+`
bash -c 'echo root > /dev/udp/10.8.0.2/9' || echo ROOT-REFUSED
nft list chain inet celikpanel_vpn output
echo ===
setpriv --reuid=1000 --regid=1000 --clear-groups bash -c 'echo site > /dev/udp/10.8.0.2/9' 2>/dev/null && echo ACCOUNT-SENT || echo ACCOUNT-REFUSED
nft list chain inet celikpanel_vpn output
`)
	parts := strings.Split(output, "===\n")
	if len(parts) != 2 {
		t.Fatalf("unexpected output:\n%s", output)
	}
	counter := regexp.MustCompile(`counter packets ([0-9]+) bytes`)
	before, after := counter.FindStringSubmatch(parts[0]), counter.FindStringSubmatch(parts[1])
	if before == nil || after == nil {
		t.Fatalf("no counter:\n%s", output)
	}
	if strings.Contains(parts[0], "ROOT-REFUSED") || before[1] != "0" {
		t.Fatalf("root's datagram to a device was dropped:\n%s", parts[0])
	}
	if !strings.Contains(parts[1], "ACCOUNT-REFUSED") || after[1] != "1" {
		t.Fatalf("an ordinary account's datagram to a device was not dropped:\n%s", parts[1])
	}
}
