package sitesandbox

import (
	"strings"
	"testing"
)

// TestTheAddressBlockFollowsTheUnifiedHierarchyAndThePortBindTheBPFFramework
// (10 Dec 2026): every kind renders IPAddressDeny= wherever cgroup v2 is
// mounted, with or without systemd's BPF framework (Ubuntu 22.04 and 24.04,
// Debian 12); SocketBind* only with the framework; the proof expects exactly
// what was rendered, in both forms (unit file and transient).
func TestTheAddressBlockFollowsTheUnifiedHierarchyAndThePortBindTheBPFFramework(t *testing.T) {
	// A site's own PHP service: internal/services TestThePerSitePHPUnit…; a
	// scheduled task: internal/sitecron TestUnitTexts and the Agent's tests.
	profiles := map[string]Profile{"program": programProfile()}
	for _, kind := range []Kind{KindPython, KindServiceApp, KindNode} {
		p := programProfile()
		p.Kind = kind
		if kind == KindNode {
			p.Port = 3000
		}
		profiles[string(kind)] = p
	}
	for _, version := range []int{249, 252, 255, 257} {
		for _, bpf := range []bool{false, true} {
			for _, cgroup := range []bool{false, true} {
				c := Caps{SystemdVersion: version, BPFFramework: bpf, CgroupV2: cgroup, NFTSocketCgroup: true}
				for name, p := range profiles {
					p.Level = Assess(c).Level
					for _, transient := range []bool{false, true} {
						lines, err := render(p, c, transient)
						if err != nil {
							t.Fatalf("%s %d bpf=%v cgroup=%v: %v", name, version, bpf, cgroup, err)
						}
						if has(lines, AddressBlockLine()) != cgroup {
							t.Errorf("%s %d bpf=%v cgroup=%v transient=%v: address block %v", name, version, bpf, cgroup, transient, !cgroup)
						}
						if has(lines, "SocketBindDeny=any") != (bpf && cgroup) {
							t.Errorf("%s %d bpf=%v cgroup=%v: port-bind lines must follow the BPF framework", name, version, bpf, cgroup)
						}
					}
					e := Expected(p, c, p.Unit)
					if _, ok := e["IPAddressDeny"]; ok != cgroup {
						t.Errorf("%s %d bpf=%v cgroup=%v: the proof's address block %v", name, version, bpf, cgroup, ok)
					}
					if _, ok := e["SocketBindDeny"]; ok != (bpf && cgroup) {
						t.Errorf("%s %d bpf=%v cgroup=%v: the proof's port-bind %v", name, version, bpf, cgroup, ok)
					}
					c.UnitWithoutAddressBlock = true
					if _, ok := Expected(p, c, p.Unit)["IPAddressDeny"]; ok {
						t.Errorf("%s: a unit read without the line is still expected to carry it", name)
					}
					c.UnitWithoutAddressBlock = false
				}
			}
		}
	}
	if gaps := Assess(Caps{SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}).Gaps; len(gaps) != 1 || gaps[0] != GapBPF {
		t.Fatalf("Ubuntu 24.04's gaps = %v", gaps)
	}
}

// TestTheProofRefusesARunningUnitWithoutTheAddressBlock: on a host without
// the BPF framework a unit whose systemd view lacks the line is refused by
// name; one the reader says was written without it is not refused for it.
func TestTheProofRefusesARunningUnitWithoutTheAddressBlock(t *testing.T) {
	c := Caps{SystemdVersion: 255, CgroupV2: true}
	p := programProfile()
	p.Level = LevelReduced
	var show []string
	for name, want := range Expected(p, c, p.Unit) {
		value := want.Value
		if len(want.Either) > 0 {
			value = want.Either[0]
		}
		if name == "IPAddressDeny" {
			value = ""
		}
		for _, also := range want.Also {
			value += " " + also
		}
		show = append(show, name+"="+value)
	}
	in := ProofInput{Unit: p.Unit, Profile: p, Caps: c, Show: strings.Join(show, "\n")}
	got := Prove(in)
	if got.OK || got.Code != ProofProperty || !strings.Contains(got.Detail, "IPAddressDeny") {
		t.Fatalf("proof = %+v", got)
	}
	in.Caps.UnitWithoutAddressBlock = true
	if got := Prove(in); !got.OK {
		t.Fatalf("a unit read without the line was refused: %+v", got)
	}
}
