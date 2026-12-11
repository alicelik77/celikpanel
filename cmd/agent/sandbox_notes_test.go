package main

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// TestTheTwoNotesAreSentBesideTheGapsAndCloseNothing (fix round 2, decision
// 1): on a host that is full without them, a resolver inside the refused
// addresses and a container are sent as notes: the answer's level stays full
// and its gaps empty. The Agent's own gate of programs and Python apps (Check,
// Render, Build: runtimeAppLevel) answers exactly as on the same host without
// them, for an offering accepted at full and for one accepted at reduced with
// bpf_missing (an acceptance recorded before this release).
func TestTheTwoNotesAreSentBesideTheGapsAndCloseNothing(t *testing.T) {
	runner := useSandboxHost(t, true)
	runner.contents = map[string]string{sitesandbox.ResolvConf: "nameserver 169.254.169.254\n", sitesandbox.ContainerFile: "lxc\n"}
	old, oldDir := appUnitSystemctl, appUnitDirOverride
	t.Cleanup(func() { appUnitSystemctl, appUnitDirOverride = old, oldDir })
	appUnitSystemctl = func(args ...string) ([]byte, error) { return []byte("inactive\n"), nil }
	units, _ := sandboxUnitDir()
	appUnitDirOverride = units
	var resp transport.SandboxCapsResponse
	if err := (&Agent{}).SandboxCapsV1(&transport.Empty{}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Level != "full" || len(resp.Gaps) != 0 || strings.Join(resp.Notes, ",") != "resolver_in_block,container" ||
		resp.Caps.ResolverInBlock != "169.254.169.254" || resp.Caps.Container != "lxc" {
		t.Fatalf("response = %+v", resp)
	}

	debian := sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	ubuntu := sitesandbox.Caps{SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}
	specs := []transport.RuntimeAppSpec{
		{Level: string(sitesandbox.LevelFull)},
		{Level: string(sitesandbox.LevelReduced), AcceptedGaps: []string{"bpf_missing"}},
		{Level: string(sitesandbox.LevelReduced)},
	}
	for _, plain := range []sitesandbox.Caps{debian, ubuntu} {
		with := plain
		with.ResolverInBlock, with.Container = "169.254.169.254", "lxc"
		for _, spec := range specs {
			a1, r1 := runtimeAppLevel(plain, spec)
			a2, r2 := runtimeAppLevel(with, spec)
			if r1 != r2 || a1.Level != a2.Level || strings.Join(gapNames(a1), ",") != strings.Join(gapNames(a2), ",") {
				t.Errorf("%+v %+v: %q %v, without the notes %q %v", plain, spec, r2, a2, r1, a1)
			}
		}
	}
	// The acceptance recorded before this release still holds where both notes
	// stand: Ubuntu 24.04 with bpf_missing accepted is not refused.
	with := ubuntu
	with.ResolverInBlock, with.Container = "169.254.169.254", "lxc"
	if _, refusal := runtimeAppLevel(with, specs[1]); refusal != "" {
		t.Fatalf("an earlier acceptance was refused: %s", refusal)
	}
}
