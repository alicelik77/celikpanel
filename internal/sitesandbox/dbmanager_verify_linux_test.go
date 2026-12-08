//go:build linux

package sitesandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestDBManagerUnitsPassSystemdAnalyzeVerify runs `systemd-analyze verify`
// over every rendered form of the four unit files (systemd 257 and 255
// renders, each engine set), placed under an alternate root with a stand-in
// program at the program's path. It installs nothing into the host's systemd
// and starts nothing. Skipped where systemd-analyze is missing.
func TestDBManagerUnitsPassSystemdAnalyzeVerify(t *testing.T) {
	analyze, err := exec.LookPath("systemd-analyze")
	if err != nil {
		t.Skip("systemd-analyze is not installed")
	}
	for _, c := range []Caps{fullCaps(257), {SystemdVersion: 255, CgroupV2: true}} {
		for _, n := range []DBManagerNetwork{dbmMariaDBOnly, dbmPGUnproven, dbmPGRulesEnforce} {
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
			// The alternate root needs systemd's own targets and slices
			// (sysinit.target, sockets.target, system.slice): a copy of the
			// host's vendor unit tree, read only from the host.
			vendor := filepath.Join(root, "usr", "lib", "systemd")
			if err := os.MkdirAll(vendor, 0o755); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("cp", "-a", "/usr/lib/systemd/system", vendor+"/").CombinedOutput(); err != nil {
				t.Skipf("the host's unit tree could not be copied: %v %s", err, out)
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
				t.Fatalf("systemd %d %+v: systemd-analyze verify: %v\n%s", c.SystemdVersion, n, err, text)
			}
			t.Logf("systemd %d %+v: verified (%d bytes of output)", c.SystemdVersion, n, len(out))
		}
	}
}
