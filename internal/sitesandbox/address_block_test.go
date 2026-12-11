package sitesandbox

import (
	"context"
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

// TestTheAddressBlockLineIsPinned (review A, MINOR 1): the exact text every
// unit carries. A change of DeniedAddresses changes this line, and units
// written by an earlier release then carry the earlier text: the Agent's
// address block step (site_address_block.go) refuses a unit with another
// IPAddressDeny= line and removes only this exact one, so such a change must
// first teach the step to recognise and replace the earlier text.
func TestTheAddressBlockLineIsPinned(t *testing.T) {
	const want = "IPAddressDeny=169.254.0.0/16 fe80::/10 fd00:ec2::254/128 100.100.100.200/32"
	if got := AddressBlockLine(); got != want {
		t.Fatalf("AddressBlockLine() = %q, want %q (see the comment before changing it)", got, want)
	}
}

// TestAResolverInsideTheRefusedAddressesHoldsTheBlockBack (11 Dec 2026): the
// one condition. A name server inside DeniedAddresses (IPv4, IPv6 link-local
// with its interface, one of several) turns the block off; loopback, a
// public resolver and a missing file (the library then asks loopback, as the
// reach table assumes) leave it on.
func TestAResolverInsideTheRefusedAddressesHoldsTheBlockBack(t *testing.T) {
	for name, tc := range map[string]struct {
		file  *string
		want  string
		block bool
	}{
		"inside":         {file: ptr("nameserver 169.254.169.254\n"), want: "169.254.169.254"},
		"outside":        {file: ptr("# stub\nnameserver 127.0.0.53\noptions edns0\n"), block: true},
		"public":         {file: ptr("nameserver 192.0.2.53\nnameserver 2001:db8::53\n"), block: true},
		"several":        {file: ptr("nameserver 127.0.0.53\nnameserver 169.254.169.253\n"), want: "169.254.169.253"},
		"ipv6 linklocal": {file: ptr("nameserver fe80::1%eth0\n"), want: "fe80::1"},
		"aws ipv6":       {file: ptr("nameserver fd00:ec2::254\n"), want: "fd00:ec2::254"},
		"none named":     {file: ptr("search example.test\n"), block: true},
		"file missing":   {block: true},
	} {
		r := &fakeRunner{version: "systemd 255 (255.4-1ubuntu8)\n+PAM -BPF_FRAMEWORK\n", files: map[string]bool{CgroupControllers: true, NFT: true}, nftOK: true, contents: map[string]string{}}
		if tc.file != nil {
			r.contents[ResolvConf] = *tc.file
		}
		c := Probe(context.Background(), r)
		if c.ResolverInBlock != tc.want || c.AddressBlockEnforced() != tc.block {
			t.Errorf("%s: resolver %q enforced %v, want %q %v", name, c.ResolverInBlock, c.AddressBlockEnforced(), tc.want, tc.block)
		}
		gaps := strings.Join(gapStrings(Assess(c).Gaps), ",")
		if strings.Contains(gaps, string(GapResolverInBlock)) == tc.block {
			t.Errorf("%s: gaps %s", name, gaps)
		}
	}
	// Without cgroup v2 the block is out anyway; cgroup_v2_missing says so.
	noCgroup := Caps{SystemdVersion: 255, ResolverInBlock: "169.254.169.254"}
	if strings.Contains(strings.Join(gapStrings(Assess(noCgroup).Gaps), ","), string(GapResolverInBlock)) {
		t.Fatal("resolver_in_block named on a host without cgroup v2")
	}
}

func ptr(s string) *string { return &s }

// TestInsideAContainerTheGapSaysTheRulesAreNotConfirmed (decision 7): systemd's
// own /run/systemd/container names the gap; the rendering is unchanged.
func TestInsideAContainerTheGapSaysTheRulesAreNotConfirmed(t *testing.T) {
	r := &fakeRunner{version: "systemd 257 (257.8-1~deb13u2)\n+PAM +BPF_FRAMEWORK\n", nftOK: true,
		files: map[string]bool{CgroupControllers: true, NFT: true}, contents: map[string]string{ContainerFile: "lxc\n"}}
	c := Probe(context.Background(), r)
	if c.Container != "lxc" || !c.AddressBlockEnforced() {
		t.Fatalf("caps = %+v", c)
	}
	if a := Assess(c); a.Level != LevelReduced || strings.Join(gapStrings(a.Gaps), ",") != "container" {
		t.Fatalf("assessment = %+v", a)
	}
	if got := containerName([]byte("<b>docker</b>\n")); got != "bdockerb" {
		t.Fatalf("container name = %q", got)
	}
}

// TestNoKindRendersOrExpectsTheBlockWhereTheResolverIsInside: every kind,
// unit and transient form, the tool step, and the proof's Expected.
func TestNoKindRendersOrExpectsTheBlockWhereTheResolverIsInside(t *testing.T) {
	for _, bpf := range []bool{false, true} {
		c := Caps{SystemdVersion: 257, BPFFramework: bpf, CgroupV2: true, NFTSocketCgroup: true, ResolverInBlock: "169.254.169.254"}
		profiles := map[string]Profile{"program": programProfile(), "php": phpKindProfile()}
		for _, kind := range []Kind{KindPython, KindServiceApp, KindNode} {
			p := programProfile()
			p.Kind = kind
			if kind == KindNode {
				p.Port = 3000
			}
			profiles[string(kind)] = p
		}
		for name, p := range profiles {
			p.Level = Assess(c).Level
			for _, transient := range []bool{false, true} {
				lines, err := render(p, c, transient)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if has(lines, AddressBlockLine()) {
					t.Errorf("%s bpf=%v transient=%v: the block is rendered", name, bpf, transient)
				}
			}
			if _, ok := Expected(p, c, p.Unit)["IPAddressDeny"]; ok {
				t.Errorf("%s bpf=%v: the proof expects the block", name, bpf)
			}
		}
		tool, err := ToolDirectives(toolStepFor(c), c)
		if err != nil {
			t.Fatal(err)
		}
		if has(tool, AddressBlockLine()) {
			t.Errorf("bpf=%v: the tool step carries the block", bpf)
		}
		c.ResolverInBlock = ""
		if tool, _ := ToolDirectives(toolStepFor(c), c); !has(tool, AddressBlockLine()) {
			t.Errorf("bpf=%v: the tool step lacks the block where it holds", bpf)
		}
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
