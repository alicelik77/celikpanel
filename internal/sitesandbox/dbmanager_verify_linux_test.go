//go:build linux

package sitesandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// dbmSupportedSystemd are the systemd versions of the supported systems
// (Ubuntu 22.04, Debian 12, Ubuntu 24.04, Debian 13).
var dbmSupportedSystemd = []int{MinSystemd, 252, 255, 257}

// dbmVerifyVersions splits the supported versions, and the host's own, into
// those the host's systemd can judge (at or below its own version) and those
// left to another system (newer keys an older systemd does not know, such as
// PrivatePIDs= on 257).
func dbmVerifyVersions(host int) (judged, left []int) {
	seen := map[int]bool{}
	for _, v := range append(append([]int{}, dbmSupportedSystemd...), host) {
		if seen[v] || v < MinSystemd {
			continue
		}
		seen[v] = true
		if v <= host {
			judged = append(judged, v)
		} else {
			left = append(left, v)
		}
	}
	return judged, left
}

func TestDBManagerVerifyVersionsFollowTheHost(t *testing.T) {
	judged, left := dbmVerifyVersions(255)
	if dbmJoinInts(judged) != "249,252,255" || dbmJoinInts(left) != "257" {
		t.Fatalf("255: judged %v, left %v", judged, left)
	}
	judged, left = dbmVerifyVersions(258)
	if dbmJoinInts(judged) != "249,252,255,257,258" || len(left) != 0 {
		t.Fatalf("258: judged %v, left %v", judged, left)
	}
}

func dbmJoinInts(v []int) string {
	out := make([]string, len(v))
	for i, n := range v {
		out[i] = strconv.Itoa(n)
	}
	return strings.Join(out, ",")
}

// TestDBManagerUnitsPassSystemdAnalyzeVerify runs `systemd-analyze verify`
// over every rendered form of the four unit files that the host's own systemd
// can judge: the renders for its own version and for every supported version
// below it, down to the lowest (MinSystemd), each with and without the BPF
// framework and for each engine set. Renders for newer versions are left to a
// system that runs them, and the log names them (the 257 forms are verified
// on Debian 13). The files are placed under an alternate root with a stand-in
// program at the program's path; nothing is installed into the host's systemd
// and nothing is started. Where systemd-analyze is missing the test says so
// and passes, as the family's verify tests do.
func TestDBManagerUnitsPassSystemdAnalyzeVerify(t *testing.T) {
	analyze, err := exec.LookPath("systemd-analyze")
	if err != nil {
		t.Skip("systemd-analyze is not installed; the rendered units are verified on a system that has it")
	}
	out, err := exec.Command(analyze, "--version").CombinedOutput()
	host, _ := ParseSystemctlVersion(string(out))
	if err != nil || host == 0 {
		t.Fatalf("the host's systemd version could not be read (%v): %q", err, out)
	}
	judged, left := dbmVerifyVersions(host)
	if len(judged) == 0 {
		t.Logf("host systemd %d is older than every supported system; forms %v are left to those systems", host, left)
		return
	}
	if len(left) > 0 {
		t.Logf("host systemd %d: the forms for systemd %v are left to a system that runs them", host, left)
	}
	for _, v := range judged {
		for _, c := range []Caps{fullCaps(v), {SystemdVersion: v, CgroupV2: true}} {
			for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
				dbmVerifyForm(t, analyze, host, c, n)
			}
		}
	}
}

func dbmVerifyForm(t *testing.T, analyze string, host int, c Caps, n DBManagerNetwork) {
	t.Helper()
	root := t.TempDir()
	units := filepath.Join(root, "etc", "systemd", "system")
	bin := filepath.Join(root, "opt", "celikpanel", "bin")
	for _, dir := range []string{units, bin} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "celikdbmanager"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A stand-in sandbox helper at its path, which the SMTP block's lines
	// name where the instances have a network (part D).
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(HelperPath)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, HelperPath), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The alternate root needs systemd's own targets and slices
	// (sysinit.target, sockets.target, system.slice): a copy of the host's
	// vendor unit tree, read only from the host.
	vendor := filepath.Join(root, "usr", "lib", "systemd")
	if err := os.MkdirAll(vendor, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cp", "-a", "/usr/lib/systemd/system", vendor+"/").CombinedOutput(); err != nil {
		t.Fatalf("the host's unit tree could not be copied: %v %s", err, out)
	}
	service, err := DBManagerServiceText(c, 2, dbmTestMemory, n)
	if err != nil {
		t.Fatal(err)
	}
	httpSocket, _ := DBManagerSocketText("http")
	controlSocket, _ := DBManagerSocketText("control")
	slice, err := DBManagerSliceText(2048, dbmTestMemory)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		DBManagerServiceTemplate:               service,
		DBManagerSocketTemplate("http", ""):    httpSocket,
		DBManagerSocketTemplate("control", ""): controlSocket,
		DBManagerSlice:                         slice,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(units, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(analyze, "verify", "--root="+root, "--man=no",
		DBManagerInstanceUnit(7), DBManagerSocketTemplate("http", "7"), DBManagerSocketTemplate("control", "7"), DBManagerSlice)
	out, err := cmd.CombinedOutput()
	text := string(out)
	if err != nil || strings.Contains(text, "Unknown key") || strings.Contains(text, "Invalid") || strings.Contains(text, "Failed to parse") {
		t.Fatalf("host systemd %d, render for %d (bpf %v) %+v: systemd-analyze verify: %v\n%s", host, c.SystemdVersion, c.BPFFramework, n, err, text)
	}
	t.Logf("host systemd %d verified the render for systemd %d (bpf %v) %+v (%d bytes of output)", host, c.SystemdVersion, c.BPFFramework, n, len(out))
}
