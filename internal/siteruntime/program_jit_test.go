package siteruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// D-049 (5 Dec 2026): with "compiles code while it runs" the uploaded
// program's unit is exactly the unit without it, minus the one line
// MemoryDenyWriteExecute=yes, plus a comment and a marker line for the owner.
// The sandbox generation stays, so no existing unit is rewritten; the risk
// summary gains one line, so the administrator offers programs again once.

func TestTheJITUnitIsTheOtherUnitMinusOneLinePlusTheComment(t *testing.T) {
	for _, version := range []int{249, 252, 255, 257} {
		for _, bpf := range []bool{true, false} {
			off := params(t)
			off.Caps = sitesandbox.Caps{SystemdVersion: version, BPFFramework: bpf, CgroupV2: true, NFTSocketCgroup: true}
			if !bpf {
				off.Level = sitesandbox.LevelReduced
			}
			on := off
			on.WriteExecute = true
			textOff, err := RenderUnit(off)
			if err != nil {
				t.Fatalf("%d/%v: %v", version, bpf, err)
			}
			textOn, err := RenderUnit(on)
			if err != nil {
				t.Fatalf("%d/%v: %v", version, bpf, err)
			}
			marker := RuntimeMarker + string(KindProgram) + "\n"
			want := strings.Replace(textOff, "MemoryDenyWriteExecute=yes\n", "", 1)
			want = strings.Replace(want, marker, marker+WriteExecuteComment+"\n"+WriteExecuteMarker+"\n", 1)
			if textOn != want {
				t.Fatalf("%d/%v: the JIT unit differs elsewhere\n--- want\n%s\n--- got\n%s", version, bpf, want, textOn)
			}
			if !strings.Contains(textOff, "MemoryDenyWriteExecute=yes\n") || strings.Contains(textOn, "MemoryDenyWriteExecute=yes") ||
				strings.Contains(textOff, WriteExecuteMarker) {
				t.Fatalf("%d/%v: the line or the marker is where it does not belong", version, bpf)
			}
			for _, kept := range []string{"ProcSubset=pid\n", "NoExecPaths=/\n", "ExecPaths=" + off.Layout.Root + " "} {
				if !strings.Contains(textOn, kept) {
					t.Fatalf("%d/%v: %q is gone with the switch", version, bpf, kept)
				}
			}
			if UnitKind(textOn) != KindProgram || !strings.Contains(textOn, sitesandbox.GenerationMarker+fmt.Sprint(sitesandbox.Generation)+"\n") {
				t.Fatalf("%d/%v: the kind or the generation marker changed", version, bpf)
			}
		}
	}
	if sitesandbox.Generation != 3 {
		t.Fatalf("the sandbox generation is %d; the switch must not rewrite existing units", sitesandbox.Generation)
	}
}

// With the switch off the unit is byte for byte what alpha.158 rendered
// (testdata: RenderUnit of origin/main 6136ab5ec with these parameters, one
// systemd version per protection level), so the Agent's ledger hash and the
// owner-change detection of every existing unit stay as they were. With it
// on, the same text minus the one line plus the comment and the marker.
func TestTheSwitchOffUnitIsByteForByteTheAlpha158Unit(t *testing.T) {
	for name, caps := range map[string]sitesandbox.Caps{
		"program-unit-alpha158-full-257.service":    fullCaps(257),
		"program-unit-alpha158-reduced-249.service": {SystemdVersion: 249, BPFFramework: false, CgroupV2: true, NFTSocketCgroup: true},
	} {
		golden, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		p := params(t)
		p.Caps = caps
		if !caps.BPFFramework {
			p.Level = sitesandbox.LevelReduced
		}
		off, err := RenderUnit(p)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if off != string(golden) {
			t.Fatalf("%s: the switch-off unit is not alpha.158's\n--- alpha.158\n%s\n--- now\n%s", name, golden, off)
		}
		p.WriteExecute = true
		on, err := RenderUnit(p)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		marker := RuntimeMarker + string(KindProgram) + "\n"
		want := strings.Replace(string(golden), "MemoryDenyWriteExecute=yes\n", "", 1)
		want = strings.Replace(want, marker, marker+WriteExecuteComment+"\n"+WriteExecuteMarker+"\n", 1)
		if on != want || strings.Count(string(golden), "MemoryDenyWriteExecute=yes\n") != 1 {
			t.Fatalf("%s: the switch-on unit is not alpha.158's minus the one line plus the two\n%s", name, on)
		}
	}
}

// The status read tells the card whether the file CelikPanel wrote leaves
// the line out (the marker, and no MemoryDenyWriteExecute line); display
// only, the proof never reads it.
func TestTheUnitFileSaysWhetherItLeavesTheLineOut(t *testing.T) {
	p := params(t)
	off, err := RenderUnit(p)
	if err != nil {
		t.Fatal(err)
	}
	p.WriteExecute = true
	on, err := RenderUnit(p)
	if err != nil {
		t.Fatal(err)
	}
	if !UnitAllowsWriteExecute(on) || UnitAllowsWriteExecute(off) || UnitAllowsWriteExecute("") {
		t.Fatal("the file reading of the switch is wrong")
	}
	// An owner who wrote the line back into the file itself: the file keeps it.
	edited := strings.Replace(on, "NoExecPaths=/\n", "MemoryDenyWriteExecute=yes\nNoExecPaths=/\n", 1)
	if UnitAllowsWriteExecute(edited) {
		t.Fatal("a file with the line was read as leaving it out")
	}
	// Fix round 2, F4: the other way round, the file has the line.
	if !UnitDeniesWriteExecute(off) || UnitDeniesWriteExecute(on) || !UnitDeniesWriteExecute(edited) || UnitDeniesWriteExecute("") ||
		UnitDeniesWriteExecute("MemoryDenyWriteExecute=no\n") {
		t.Fatal("the file reading of the line is wrong")
	}
}

func TestOnlyAnUploadedProgramUnitTakesTheSwitch(t *testing.T) {
	p := params(t)
	p.Kind, p.Entry, p.Args = KindPython, "main:app", nil
	p.Python = &PythonUnit{Venv: 1, Settings: PythonSettings{Server: "wsgi", Callable: "main:app", Workers: 1}}
	if _, err := RenderUnit(p); err != nil {
		t.Fatalf("the Python unit itself: %v", err)
	}
	p.WriteExecute = true
	if text, err := RenderUnit(p); err == nil || text != "" {
		t.Fatalf("a Python unit took the switch: %v", err)
	}
}

// oldProgramDigest is the digest alpha.158 offered uploaded programs with
// (the risk summary before the jit_memory line).
func oldProgramDigest() string {
	r := RiskOf(KindProgram)
	l := DefaultLimits(KindProgram)
	parts := []string{string(KindProgram), fmt.Sprint(sitesandbox.Generation), fmt.Sprint(l.MemoryMB, l.CPUPercent, l.Tasks),
		strings.Join(r.CanDo, ","), strings.Join(r.Blocked, ","), strings.Join(r.Network, ","),
		"outbound_abuse,mail_apis,cpu_memory_share,reduced_level,customer_code"}
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:8])
}

func TestTheRiskSummaryNamesTheSwitchAndAsksTheAdministratorAgain(t *testing.T) {
	if !slices.Contains(RiskOf(KindProgram).Remains, "jit_memory") {
		t.Fatal("the program kind's risk summary does not name the switch")
	}
	if slices.Contains(RiskOfOffer(KindPython, false).Remains, "jit_memory") || slices.Contains(RiskOfOffer(KindPython, true).Remains, "jit_memory") {
		t.Fatal("the Python kind names a switch it does not have")
	}
	if RiskDigest(KindProgram) == oldProgramDigest() {
		t.Fatal("the digest did not change, so the administrator would not read the new line")
	}
	// No default limit changes (the brief): the re-offer is for the summary only.
	if l := DefaultLimits(KindProgram); l != (Limits{MemoryMB: 512, CPUPercent: 100, Tasks: 256}) {
		t.Fatalf("default limits changed: %+v", l)
	}
}
