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
// systemd version per protection level; its site folder since D-053 is
// <sites>/shop.example.com and its InaccessiblePaths= line ends with the
// logins' hidden folder, §2.2, the only changes), so the Agent's ledger hash and the
// owner-change detection of every existing unit stay as they were. With it
// on, the same text minus the one line plus the comment and the marker.
func TestTheSwitchOffUnitIsByteForByteTheAlpha158Unit(t *testing.T) {
	for name, caps := range map[string]sitesandbox.Caps{
		"program-unit-alpha158-full-257.service":    fullCaps(257),
		"program-unit-alpha158-reduced-249.service": {SystemdVersion: 249, BPFFramework: false, CgroupV2: true, NFTSocketCgroup: true},
	} {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		golden := raw
		if !caps.BPFFramework {
			// 10 Dec 2026: where systemd lacks its BPF framework this release
			// renders the address block too; an alpha.158 unit plus that one
			// line right after its InaccessiblePaths= line (what the step after
			// the start adds in place) is exactly this release's unit.
			at := strings.Index(string(raw), "\nInaccessiblePaths=")
			end := strings.Index(string(raw)[at+1:], "\n") + at + 1
			if at < 0 || strings.Contains(string(raw), "IPAddressDeny=") {
				t.Fatalf("%s: the golden unit is not alpha.158's reduced form", name)
			}
			golden = []byte(string(raw[:end+1]) + sitesandbox.AddressBlockLine() + "\n" + string(raw[end+1:]))
		}
		// The fixtures carry what this release renders on its
		// InaccessiblePaths= line: the additional logins' closed-in folders
		// hidden as its last word (13 Dec 2026, docs/SITE-SANDBOX.md §2.2).
		if !strings.Contains(string(raw), " -"+sitesandbox.LoginJailsHidden+"\n") {
			t.Fatalf("%s: the golden unit does not hide the logins' folders", name)
		}
		// R4b (16 Dec 2026): this release's unit is alpha.158's after the site
		// view step (sitesandbox.SiteViewForm: the one hidden-paths list and the
		// account's filtered files, in place) with the Description that names
		// the unit instead of the domain; nothing else differs.
		viewed, changed, err := sitesandbox.SiteViewForm(string(golden))
		if err != nil || !changed {
			t.Fatalf("%s: the site view step does not take alpha.158's unit: %v", name, err)
		}
		const oldDescription = "Description=CelikPanel uploaded program of shop.example.com\n"
		if strings.Count(viewed, oldDescription) != 1 {
			t.Fatalf("%s: the golden unit's Description is not alpha.158's", name)
		}
		golden = []byte(strings.Replace(viewed, oldDescription, "Description=CelikPanel uploaded program (celikrt-12)\n", 1))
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

// oldProgramDigest is the digest alpha.158 and alpha.159 offered uploaded
// programs with (the risk summary before the jit_memory line and before the
// summary was made to say only what is enforced).
func oldProgramDigest() string {
	return alpha159Digest(KindProgram, false)
}

// alpha159Digest is the digest of an offer as alpha.159 computed it: its
// lists written out, so a later change of the lists is seen as a change.
func alpha159Digest(k Kind, sourceBuilds bool) string {
	canDo := "any_code,own_folder,loopback_port,own_outbound"
	blocked := "other_sites,panel_files,privileges,mail_ports,metadata,other_ports,system_interpreters"
	remains := "outbound_abuse,mail_apis,cpu_memory_share,reduced_level,customer_code"
	if k == KindPython {
		canDo += ",pypi_packages"
		blocked = "other_sites,panel_files,privileges,mail_ports,metadata,other_ports"
		remains += ",pypi_third_party,interpreter_exec"
		if sourceBuilds {
			remains += ",source_builds"
		}
	}
	l := DefaultLimits(k)
	parts := []string{string(k), fmt.Sprint(sitesandbox.Generation), fmt.Sprint(l.MemoryMB, l.CPUPercent, l.Tasks),
		canDo, blocked, "https_only,outbound_open", remains}
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:8])
}

// The lab of 6 Dec 2026 (its D3): a program reached services on the server's
// inside address, while the summary said the sandbox blocks "reaching other
// inside services" and that its port is "reached only through the site's
// HTTPS address". The
// summary now says only what this release enforces, with new codes where the
// meaning changed, for both kinds; every offer of alpha.159 becomes stale.
func TestTheRiskSummarySaysOnlyWhatThisReleaseEnforces(t *testing.T) {
	summaries := map[string]Risk{
		"program":                   RiskOf(KindProgram),
		"python":                    RiskOfOffer(KindPython, false),
		"python with source builds": RiskOfOffer(KindPython, true),
	}
	for name, r := range summaries {
		for _, gone := range []string{"loopback_port", "other_ports"} {
			if slices.Contains(r.CanDo, gone) || slices.Contains(r.Blocked, gone) {
				t.Errorf("%s: the summary still carries %s, whose words claim more than is enforced", name, gone)
			}
		}
		if !slices.Contains(r.CanDo, "own_port") || !slices.Contains(r.CanDo, "inside_services") {
			t.Errorf("%s: \"It can\" does not say the own port and the inside services: %v", name, r.CanDo)
		}
		if !slices.Contains(r.Blocked, "other_listen") || slices.Contains(r.CanDo, "other_listen") {
			t.Errorf("%s: \"The sandbox blocks\" does not keep listening on another port: %v", name, r.Blocked)
		}
	}
	for _, c := range []struct {
		k      Kind
		source bool
	}{{KindProgram, false}, {KindPython, false}, {KindPython, true}} {
		if RiskDigestFor(c.k, c.source) == alpha159Digest(c.k, c.source) {
			t.Errorf("%s (source builds %v): the digest is alpha.159's, so its offer would not be asked again", c.k, c.source)
		}
	}
	// alpha.159's two Python summaries differ (source builds named or not).
	if alpha159Digest(KindPython, true) == alpha159Digest(KindPython, false) {
		t.Fatal("the helper does not tell the two Python summaries apart")
	}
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
