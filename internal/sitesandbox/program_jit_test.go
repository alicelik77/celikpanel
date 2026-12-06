package sitesandbox

import (
	"reflect"
	"strings"
	"testing"
)

// D-049 (5 Dec 2026): an uploaded program whose record says it compiles code
// while it runs (Node.js, Java and similar) keeps every protection of the
// program kind but one: its unit has no MemoryDenyWriteExecute=yes and its
// proof accepts the value systemd then shows. ProcSubset=pid and
// NoExecPaths/ExecPaths stay. No other kind may carry the setting.

func jitCapsMatrix() []Caps {
	out := []Caps{}
	for _, version := range []int{249, 252, 255, 256, 257, 258} {
		for _, bpf := range []bool{true, false} {
			for _, nft := range []bool{true, false} {
				out = append(out, Caps{SystemdVersion: version, BPFFramework: bpf, CgroupV2: true, NFTSocketCgroup: nft})
			}
		}
	}
	return out
}

func withoutLine(lines []string, drop string) []string {
	out := []string{}
	for _, l := range lines {
		if l != drop {
			out = append(out, l)
		}
	}
	return out
}

func TestProgramWriteExecuteLeavesOutOnlyTheOneLineOnEveryHost(t *testing.T) {
	for _, c := range jitCapsMatrix() {
		for _, transient := range []bool{false, true} {
			render := Directives
			if transient {
				render = TransientDirectives
			}
			off, err := render(programProfile(), c)
			if err != nil {
				t.Fatalf("%+v: %v", c, err)
			}
			p := programProfile()
			p.WriteExecute = true
			on, err := render(p, c)
			if err != nil {
				t.Fatalf("%+v: %v", c, err)
			}
			if !reflect.DeepEqual(on, withoutLine(off, "MemoryDenyWriteExecute=yes")) || len(on) != len(off)-1 {
				t.Fatalf("%+v transient=%v: the switch changed more than the one line\noff: %q\non:  %q", c, transient, off, on)
			}
			for _, kept := range []string{"ProcSubset=pid", "NoExecPaths=/", "ExecPaths=" + appDir, "NoNewPrivileges=yes", "SystemCallFilter=@system-service", "LockPersonality=yes"} {
				if has(off, kept) != has(on, kept) {
					t.Fatalf("%+v: %s differs with the switch", c, kept)
				}
			}
		}
	}
}

func TestOnlyTheProgramKindMayCompileCodeWhileItRuns(t *testing.T) {
	profiles := map[Kind]Profile{KindNode: nodeProfile(), KindPHP: phpKindProfile()}
	for _, kind := range []Kind{KindServiceApp, KindPython} {
		p := programProfile()
		p.Kind = kind
		profiles[kind] = p
	}
	for kind, p := range profiles {
		if err := p.Validate(); err != nil {
			t.Fatalf("%s: the profile itself is invalid: %v", kind, err)
		}
		p.WriteExecute = true
		if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "only an uploaded program") {
			t.Fatalf("%s accepted the switch: %v", kind, err)
		}
		if lines, err := Directives(p, fullCaps(257)); err == nil || lines != nil {
			t.Fatalf("%s rendered with the switch: %v %v", kind, lines, err)
		}
	}
	p := programProfile()
	p.WriteExecute = true
	if err := p.Validate(); err != nil {
		t.Fatalf("the program kind refused the switch: %v", err)
	}
}

func TestTheProofFollowsTheRecordForWriteExecute(t *testing.T) {
	unit := "celikrt-5.service"
	chain := "table inet celikpanel_egress {\n\tchain output {\n\t\ttcp dport { 25, 465, 587 } socket cgroupv2 level 2 @smtp_blocked counter name \"smtp_rejects\" reject with tcp reset\n\t}\n}\n"
	for _, c := range jitCapsMatrix() {
		off := programProfile()
		on := programProfile()
		on.WriteExecute = true
		// No other expectation changes.
		eOff, eOn := Expected(off, c, unit), Expected(on, c, unit)
		delete(eOff, "MemoryDenyWriteExecute")
		delete(eOn, "MemoryDenyWriteExecute")
		if !reflect.DeepEqual(eOff, eOn) {
			t.Fatalf("%+v: the switch changed another expectation", c)
		}
		show := showFor(off, unit, c)
		if !strings.Contains(show, "MemoryDenyWriteExecute=yes\n") {
			t.Fatalf("%+v: the program kind's proof does not read the setting", c)
		}
		prove := func(p Profile, value string) ProofResult {
			in := ProofInput{Unit: unit, Profile: p, Caps: c,
				Show:        strings.Replace(show, "MemoryDenyWriteExecute=yes\n", value, 1),
				SetElements: []string{"system.slice/" + unit}, OutputChain: chain, Listen: &ListenProof{Serving: true}}
			return Prove(in)
		}
		if r := prove(off, "MemoryDenyWriteExecute=yes\n"); !r.OK {
			t.Fatalf("%+v: switch off, yes: %+v", c, r)
		}
		if r := prove(off, "MemoryDenyWriteExecute=no\n"); r.OK || r.Code != ProofProperty {
			t.Fatalf("%+v: switch off accepted no: %+v", c, r)
		}
		if r := prove(on, "MemoryDenyWriteExecute=no\n"); !r.OK {
			t.Fatalf("%+v: switch on refused no: %+v", c, r)
		}
		if r := prove(on, "MemoryDenyWriteExecute=yes\n"); !r.OK {
			t.Fatalf("%+v: switch on refused the owner's tightening yes: %+v", c, r)
		}
		if r := prove(on, ""); r.OK || r.Code != ProofProperty {
			t.Fatalf("%+v: switch on accepted a missing property: %+v", c, r)
		}
		if r := prove(on, "MemoryDenyWriteExecute=maybe\n"); r.OK || r.Code != ProofProperty {
			t.Fatalf("%+v: switch on accepted another value: %+v", c, r)
		}
	}
}
