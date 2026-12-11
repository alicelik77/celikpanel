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
		// Fix round 2, decision 4: only the first three name servers the
		// resolver library asks count; any one of them inside is enough.
		"third of three": {file: ptr("nameserver 192.0.2.1\nnameserver 192.0.2.2\nnameserver 169.254.169.253\n"), want: "169.254.169.253"},
		"fourth line":    {file: ptr("nameserver 192.0.2.1\nnameserver 192.0.2.2\nnameserver 192.0.2.3\n# extra\nnameserver 169.254.169.253\n"), block: true},
		"not an address": {file: ptr("nameserver 192.0.2.1\nnameserver resolver.invalid\nnameserver 192.0.2.3\nnameserver 169.254.169.253\n"), want: "169.254.169.253"},
	} {
		r := &fakeRunner{version: "systemd 255 (255.4-1ubuntu8)\n+PAM -BPF_FRAMEWORK\n", files: map[string]bool{CgroupControllers: true, NFT: true}, nftOK: true, contents: map[string]string{}}
		if tc.file != nil {
			r.contents[ResolvConf] = *tc.file
		}
		c := Probe(context.Background(), r)
		if c.ResolverInBlock != tc.want || c.AddressBlockEnforced() != tc.block {
			t.Errorf("%s: resolver %q enforced %v, want %q %v", name, c.ResolverInBlock, c.AddressBlockEnforced(), tc.want, tc.block)
		}
		a := Assess(c)
		if notesContain(a.Notes, NoteResolverInBlock) == tc.block || strings.Contains(strings.Join(gapStrings(a.Gaps), ","), "resolver") {
			t.Errorf("%s: notes %v gaps %v", name, a.Notes, a.Gaps)
		}
	}
	// The reach table's own reading is not cut: it still reads every line.
	if got := ParseResolvConf("nameserver 192.0.2.1\nnameserver 192.0.2.2\nnameserver 192.0.2.3\nnameserver 169.254.169.253\n"); len(got) != 4 {
		t.Fatalf("ParseResolvConf = %v, want all four", got)
	}
	// Without cgroup v2 the block is out anyway; cgroup_v2_missing says so.
	noCgroup := Caps{SystemdVersion: 255, ResolverInBlock: "169.254.169.254"}
	if notesContain(Assess(noCgroup).Notes, NoteResolverInBlock) {
		t.Fatal("resolver_in_block named on a host without cgroup v2")
	}
}

func notesContain(notes []Note, n Note) bool {
	for _, x := range notes {
		if x == n {
			return true
		}
	}
	return false
}

// TestTheTwoNotesCloseNothing (fix round 2, decision 1): a resolver inside
// the refused addresses and a container are notes, not gaps. On every kind
// of host, the same host with them has the same level, the same gaps and the
// same extras, Permit answers the same for a profile accepted at either
// level, and a host with only these two reads full.
func TestTheTwoNotesCloseNothing(t *testing.T) {
	hosts := map[string]Caps{
		"debian 13":    {SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true},
		"ubuntu 24.04": {SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true},
		"ubuntu 22.04": {SystemdVersion: 249, CgroupV2: true, NFTSocketCgroup: true},
		"no nft":       {SystemdVersion: 257, BPFFramework: true, CgroupV2: true},
		"no cgroup v2": {SystemdVersion: 255},
		"old systemd":  {SystemdVersion: 245, CgroupV2: true, NFTSocketCgroup: true},
		"unknown":      {CgroupV2: true},
	}
	for name, plain := range hosts {
		for _, notes := range []struct{ resolver, container string }{{"169.254.169.254", ""}, {"", "lxc"}, {"fe80::1", "systemd-nspawn"}} {
			with := plain
			with.ResolverInBlock, with.Container = notes.resolver, notes.container
			a, b := Assess(plain), Assess(with)
			if a.Level != b.Level || strings.Join(gapStrings(a.Gaps), ",") != strings.Join(gapStrings(b.Gaps), ",") || len(a.Extras) != len(b.Extras) || len(a.Notes) != 0 {
				t.Errorf("%s %+v: %+v, without them %+v", name, notes, b, a)
			}
			if notes.container != "" && !notesContain(b.Notes, NoteContainer) {
				t.Errorf("%s: the container note is missing: %+v", name, b.Notes)
			}
			if plain.CgroupV2 && notes.resolver != "" && !notesContain(b.Notes, NoteResolverInBlock) {
				t.Errorf("%s: the resolver note is missing: %+v", name, b.Notes)
			}
			for _, level := range []Level{LevelFull, LevelReduced} {
				p := programProfile()
				p.Level = level
				if e1, e2 := Permit(p, plain), Permit(p, with); (e1 == nil) != (e2 == nil) || (e1 != nil && e1.Error() != e2.Error()) {
					t.Errorf("%s %s: Permit %v, without the notes %v", name, level, e2, e1)
				}
			}
		}
	}
	only := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true, ResolverInBlock: "169.254.169.254", Container: "lxc"}
	if a := Assess(only); a.Level != LevelFull || len(a.Gaps) != 0 || len(a.Notes) != 2 {
		t.Fatalf("a host with only the two notes = %+v, want full", a)
	}
}

func ptr(s string) *string { return &s }

// TestInsideAContainerTheNoteSaysTheRulesAreNotConfirmed (decision 7; fix
// round 2, decision 1): systemd's own /run/systemd/container names the note;
// the level stays what the gaps make it and the rendering is unchanged.
func TestInsideAContainerTheNoteSaysTheRulesAreNotConfirmed(t *testing.T) {
	r := &fakeRunner{version: "systemd 257 (257.8-1~deb13u2)\n+PAM +BPF_FRAMEWORK\n", nftOK: true,
		files: map[string]bool{CgroupControllers: true, NFT: true}, contents: map[string]string{ContainerFile: "lxc\n"}}
	c := Probe(context.Background(), r)
	if c.Container != "lxc" || !c.AddressBlockEnforced() {
		t.Fatalf("caps = %+v", c)
	}
	if a := Assess(c); a.Level != LevelFull || len(a.Gaps) != 0 || len(a.Notes) != 1 || a.Notes[0] != NoteContainer {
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
		// The database tool (joined in v0.1.0-alpha.163): never less than
		// the program kind on the same host. With PostgreSQL and the address
		// rules not proven it carries the block exactly where the program
		// kind does; with the rules proven it carries it whatever the
		// condition; with MariaDB only it has no network and no address line.
		for _, resolver := range []string{"169.254.169.254", ""} {
			dc := c
			dc.ResolverInBlock = resolver
			program := programProfile()
			program.Level = Assess(dc).Level
			programLines, err := render(program, dc, false)
			if err != nil {
				t.Fatal(err)
			}
			want := has(programLines, AddressBlockLine())
			if got := has(dbmLines(t, dc, dbmPGUnproven), AddressBlockLine()); got != want {
				t.Errorf("bpf=%v resolver=%q: the tool's block without proven rules is %v, the program kind's %v", bpf, resolver, got, want)
			}
			if _, got := DBManagerExpected(dc, 2, dbmTestMemory, dbmPGUnproven, 7)["IPAddressDeny"]; got != want {
				t.Errorf("bpf=%v resolver=%q: the tool's read-back expects the block: %v, the program kind renders it: %v", bpf, resolver, got, want)
			}
			if !has(dbmLines(t, dc, dbmPGRulesEnforce), AddressBlockLine()) {
				t.Errorf("bpf=%v resolver=%q: the tool lacks the block with proven rules", bpf, resolver)
			}
			if has(dbmLines(t, dc, dbmMariaDBOnly), "IPAddressDeny=") {
				t.Errorf("bpf=%v resolver=%q: the tool with MariaDB only carries an address line", bpf, resolver)
			}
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
