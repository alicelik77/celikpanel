//go:build linux

package main

import (
	"context"
	"errors"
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
		host.loadRecord = func() (vpnForwardFilterRecord, error) { return loadVPNForwardFilterRecord(recordPath) }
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

// TestVPNForwardFilterLoadsForReal runs the new setup's lines as wg-quick
// runs them (bash), in a private network namespace where no VPN interface
// exists: the PreUp line first (wg-quick runs it before it creates the
// interface; the rules name the interface, so they load without it), which
// leaves a table SetupVPN knows as its own; then the masquerade PostUp line
// (its "add table" over the table the PreUp line made is taken); nftables
// lists exactly the committed fixture. Running the PreUp line again (a
// restart without CelikPanel's PostDown) lists the same; the live add over
// the loaded table lists the same; and the live add without the table fails
// as a whole and creates nothing.
func TestVPNForwardFilterLoadsForReal(t *testing.T) {
	masquerade := strings.TrimPrefix(earlierMasqueradeLineEth0, "PostUp = ")
	filter := strings.TrimPrefix(vpnForwardFilterPreUp("eth0"), "PreUp = ")
	output := namespaceShell(t, []string{"-rn"}, `
if ip link show wg0 >/dev/null 2>&1; then echo WG0-EXISTS; fi
bash -c `+shellQuote(filter)+`
nft list table inet celikpanel_vpn
echo ===
bash -c `+shellQuote(masquerade)+`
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
	if len(parts) != 6 {
		t.Fatalf("unexpected output:\n%s", output)
	}
	if strings.Contains(parts[0], "WG0-EXISTS") {
		t.Fatalf("the namespace already had a VPN interface:\n%s", parts[0])
	}
	if !vpnFilterOnlyTable(parts[0]) {
		t.Fatalf("the PreUp line alone did not leave the filter's own table:\n%s", parts[0])
	}
	fixture := readVPNFilterFixture(t)
	version, _ := exec.Command("/usr/sbin/nft", "--version").Output()
	for index, listing := range parts[1:4] {
		if earlier, filter := classifyVPNTable(listing, "eth0"); !earlier || filter != vpnTableFilterOurs {
			t.Fatalf("listing %d is not read as the filter (%v/%d):\n%s", index+1, earlier, filter, listing)
		}
		if strings.Contains(string(version), "v1.1.3") && listing != fixture {
			t.Fatalf("listing %d differs from the fixture printed by the same nft:\n%s", index+1, listing)
		}
	}
	if strings.TrimSpace(parts[4]) != "" {
		t.Fatalf("the live add without the table created something:\n%s", parts[4])
	}
	if !strings.Contains(parts[5], "CHECKED") {
		t.Fatalf("nft -c refused the line's script:\n%s", parts[5])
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
bash -c `+shellQuote(strings.TrimPrefix(vpnForwardFilterPreUp("eth0"), "PreUp = "))+`
bash -c `+shellQuote(strings.TrimPrefix(earlierMasqueradeLineEth0, "PostUp = "))+`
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

// TestVPNForwardFilterCutsAFlowOpenedBeforeTheAdd opens, in a private network
// and user namespace, a connection from an ordinary account to a stand-in
// device (a veth pair whose far end lives in a second network namespace)
// while only the masquerade line is loaded; then the live add loads the
// filter; the next data the account sends on that already open connection is
// dropped by the output chain's direction rule (second fix round): an
// established connection is no way around the filter. Skipped where the
// system lacks a tool or does not map further accounts.
func TestVPNForwardFilterCutsAFlowOpenedBeforeTheAdd(t *testing.T) {
	for _, tool := range []string{"ip", "setpriv", "nsenter", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			if _, err := os.Stat(filepath.Join("/usr/sbin", tool)); err != nil {
				t.Skipf("%s is not available", tool)
			}
		}
	}
	server := `import socket
listener = socket.socket()
listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
listener.bind(("10.8.0.2", 7000))
listener.listen(1)
connection, _ = listener.accept()
while True:
    data = connection.recv(1)
    if not data:
        break
    connection.sendall(data)
`
	client := `import socket, time
connection = socket.create_connection(("10.8.0.2", 7000), timeout=3)
connection.sendall(b"a")
if connection.recv(1) == b"a":
    print("BEFORE-OK", flush=True)
time.sleep(2.5)
connection.settimeout(2)
try:
    connection.sendall(b"b")
    answer = connection.recv(1)
    print("AFTER-PASSED" if answer == b"b" else "AFTER-CLOSED", flush=True)
except OSError:
    print("AFTER-CUT", flush=True)
`
	output := namespaceShell(t, []string{"--map-root-user", "--map-auto", "-n"}, `
trap 'kill $(jobs -p) 2>/dev/null || true' EXIT
if ! setpriv --reuid=1000 --regid=1000 --clear-groups true 2>/dev/null; then echo NO-ACCOUNT; exit 0; fi
ip link add wg0 type veth peer name dev0
unshare -n sleep 30 &
device=$!
for attempt in $(seq 50); do
  [ "$(readlink /proc/$device/ns/net)" != "$(readlink /proc/self/ns/net)" ] && break
  sleep 0.1
done
ip link set dev0 netns "$device"
nsenter -t "$device" -n sh -c 'ip link set lo up && ip addr add 10.8.0.2/24 dev dev0 && ip link set dev0 up'
ip addr add 10.8.0.1/24 dev wg0
ip link set wg0 up
bash -c `+shellQuote(strings.TrimPrefix(earlierMasqueradeLineEth0, "PostUp = "))+`
nsenter -t "$device" -n python3 -c `+shellQuote(server)+` &
sleep 0.5
setpriv --reuid=1000 --regid=1000 --clear-groups python3 -c `+shellQuote(client)+` &
client=$!
sleep 1.5
nft `+shellQuote(vpnForwardFilterScript("eth0", true))+`
echo ADDED
wait "$client"
nft list chain inet celikpanel_vpn output
`)
	if strings.Contains(output, "NO-ACCOUNT") {
		t.Skip("this system does not map an ordinary account into the namespace")
	}
	before, added, after := strings.Index(output, "BEFORE-OK"), strings.Index(output, "ADDED"), strings.Index(output, "AFTER-CUT")
	if before < 0 || added < 0 || after < 0 || !(before < added && added < after) {
		t.Fatalf("the connection opened before the add was not cut after it:\n%s", output)
	}
	counters := regexp.MustCompile(`counter packets ([0-9]+) bytes`).FindAllStringSubmatch(output, -1)
	if len(counters) != 2 || counters[1][1] == "0" {
		t.Fatalf("the output chain's direction rule did not count the cut data:\n%s", output)
	}
}

// TestVPNSetupClearsTheTableAFailedStartLeft: a table that holds only the
// filter's chains (the PreUp line ran, then wg-quick stopped before its
// PostUp lines, for example on a server that cannot load the WireGuard
// module) is CelikPanel's own: SetupVPN's check removes it like the full
// table when the interface is down, so the setup's own rollback and a later
// setup do not stop at "an unmanaged nftables policy". A table that also
// holds an owner's chain is still refused and kept.
func TestVPNSetupClearsTheTableAFailedStartLeft(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	table := filepath.Join(root, "table")
	stand := `#!/bin/sh
[ "$1" = "-j" ] && { if [ -s "$VPN_RT_TABLE" ]; then printf '%s\n' '{"nftables":[{"table":{"family":"inet","name":"celikpanel_vpn","handle":1}}]}'; else printf '%s\n' '{"nftables":[]}'; fi; exit 0; }
[ "$1" = "list" ] && { /bin/cat "$VPN_RT_TABLE"; exit 0; }
[ "$1" = "delete" ] && { : > "$VPN_RT_TABLE"; exit 0; }
exit 1
`
	if err := os.WriteFile(filepath.Join(bin, "nft"), []byte(stand), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("VPN_RT_TABLE", table)

	fixture := readVPNFilterFixture(t)
	filterOnly := regexp.MustCompile(`(?s)\n\tchain postrouting \{.*?\n\t\}`).ReplaceAllString(fixture, "")
	withOwnerChain := strings.Replace(filterOnly, "\n}\n", "\n\tchain owner {\n\t\ttype filter hook forward priority 10; policy accept;\n\t}\n}\n", 1)
	config := renderVPNServerConfig(testVPNKey, "eth0")
	for _, check := range []struct {
		name    string
		table   string
		refused bool
	}{
		{"the filter's chains alone", filterOnly, false},
		{"the full table", fixture, false},
		{"the filter's chains and an owner's chain", withOwnerChain, true},
	} {
		if err := os.WriteFile(table, []byte(check.table), 0o600); err != nil {
			t.Fatal(err)
		}
		err := reconcileVPNNFTTable(context.Background(), config, false)
		left, _ := os.ReadFile(table)
		if check.refused {
			if err == nil || !strings.Contains(err.Error(), "unmanaged") || string(left) != check.table {
				t.Fatalf("%s: err=%v, table left:\n%s", check.name, err, left)
			}
			continue
		}
		if err != nil || len(left) != 0 {
			t.Fatalf("%s: err=%v, table left:\n%s", check.name, err, left)
		}
	}
}

// TestSetupVPNWritesTheFilterRecordBeforeTheLine: a new setup writes the
// filter's record while no configuration exists yet, then the configuration
// that holds the line (second fix round: a line CelikPanel writes always has
// its record).
func TestSetupVPNWritesTheFilterRecordBeforeTheLine(t *testing.T) {
	host := newVPNRPCTestHost(t)
	binding := beginVPNRPCTestMutation(t, "vpn_setup", "")
	previous := setupVPNSaveFilterRecord
	saves, configAtSave := 0, false
	setupVPNSaveFilterRecord = func(path string, record vpnForwardFilterRecord) error {
		saves++
		if _, err := os.Lstat(host.configPath); err == nil {
			configAtSave = true
		}
		return previous(path, record)
	}
	t.Cleanup(func() { setupVPNSaveFilterRecord = previous })

	var response SetupVPNResponse
	if err := (&Agent{}).SetupVPN(&SetupVPNRequest{ServiceMutationBinding: binding, Port: 51820}, &response); err != nil {
		t.Fatal(err)
	}
	if !response.Created || response.Error != "" {
		t.Fatalf("setup response=%+v", response)
	}
	if saves != 1 || configAtSave {
		t.Fatalf("the record was written %d times, after the configuration: %v", saves, configAtSave)
	}
	record, err := loadVPNForwardFilterRecord(vpnForwardFilterRecordPath)
	if err != nil || record.Written != vpnForwardFilterVersion {
		t.Fatalf("record=%+v err=%v", record, err)
	}
	config, err := os.ReadFile(host.configPath)
	if err != nil || !vpnConfigHoldsFilter(config) {
		t.Fatalf("the new configuration does not hold the filter: %v\n%s", err, config)
	}
	// alpha.165: the VPN rules guard is put in place at the setup's end,
	// once, after the VPN is up.
	if *host.guardPlacements != 1 {
		t.Fatalf("the setup put the VPN rules guard in place %d times", *host.guardPlacements)
	}
}

// TestSetupVPNWithoutTheFilterRecordWritesNoConfiguration: a record that
// cannot be written stops the setup before the configuration is written; the
// forwarding policy and the unit are as before, and the answer names who acts.
func TestSetupVPNWithoutTheFilterRecordWritesNoConfiguration(t *testing.T) {
	host := newVPNRPCTestHost(t)
	binding := beginVPNRPCTestMutation(t, "vpn_setup", "")
	previous := setupVPNSaveFilterRecord
	setupVPNSaveFilterRecord = func(string, vpnForwardFilterRecord) error {
		return errors.New("the record could not be written: no space left on device")
	}
	t.Cleanup(func() { setupVPNSaveFilterRecord = previous })

	var response SetupVPNResponse
	if err := (&Agent{}).SetupVPN(&SetupVPNRequest{ServiceMutationBinding: binding, Port: 51820}, &response); err != nil {
		t.Fatal(err)
	}
	if response.Created || response.Error != vpnForwardFilterRecordSetupError {
		t.Fatalf("setup response=%+v", response)
	}
	if _, err := os.Lstat(host.configPath); !os.IsNotExist(err) {
		t.Fatalf("a configuration was written without the record: %v", err)
	}
	if _, err := os.Lstat(host.sysctlPath); !os.IsNotExist(err) {
		t.Fatalf("the forwarding policy was left: %v", err)
	}
	for path, want := range map[string]string{host.forwardingPath: "0", host.interfacePath: "0", host.enabledPath: "0"} {
		if got := readVPNTestState(t, path); got != want {
			t.Fatalf("%s=%q, want %q", filepath.Base(path), got, want)
		}
	}
}
