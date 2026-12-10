package main

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestReachEveryProgramStartWritesItsEntry: every function of the Agent that
// renders or plans a site program's long-running unit with its port also
// writes the port's reach entry first (site_reach.go). A new start path
// without it fails here.
func TestReachEveryProgramStartWritesItsEntry(t *testing.T) {
	starts := []string{"siteruntime.RenderUnit(", "serviceapps.RenderUnit(", "planNodeSite("}
	writers := []string{"reachEnsurePorts(", "reachEnsureRunAs("}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	found := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			var b strings.Builder
			if err := printer.Fprint(&b, fset, fn.Body); err != nil {
				t.Fatal(err)
			}
			body := b.String()
			for _, start := range starts {
				if !strings.Contains(body, start) {
					continue
				}
				// The renderers' own definitions and read-only proofs.
				if fn.Name.Name == "planNodeSite" || strings.HasPrefix(fn.Name.Name, "Inspect") || strings.Contains(fn.Name.Name, "Proof") || strings.Contains(fn.Name.Name, "Status") || strings.Contains(fn.Name.Name, "Check") {
					continue
				}
				found[name+":"+fn.Name.Name] = true
				wrote := false
				for _, w := range writers {
					// Anywhere in the function: the unit may be planned
					// before the entry is written; it is started after.
					if strings.Contains(body, w) {
						wrote = true
					}
				}
				if !wrote {
					t.Errorf("%s %s gives a program its port (%s) without writing its reach entry", name, fn.Name.Name, start)
				}
			}
		}
	}
	if len(found) < 3 {
		t.Fatalf("the start paths were not found: %v", found)
	}
	// Decision D-1 (fix round): a program started through a control path
	// gets its entry first too - a unit written to stay stopped may lack it
	// (review L-S5). Each control function writes the entry before its
	// systemctl steps, and refuses the start with reach_entry (a Node.js
	// site's through reachRefusalResult since the fourth fix round, N-M7).
	bodies := reachFuncBodies(t, "app_rpc.go", "service_apps.go", "runtime_apps.go", "site_reach.go")
	if !strings.Contains(bodies["reachRefusalResult"], `Reason: "reach_entry"`) {
		t.Fatal("reachRefusalResult does not answer reach_entry")
	}
	for name, steps := range map[string]string{
		"ControlAppUnit":      `exec.Command("systemctl"`,
		"ServiceAppControlV1": "for _, step := range steps",
		"RuntimeAppControlV1": "for _, s := range steps",
	} {
		body := bodies[name]
		at, run := -1, strings.Index(body, steps)
		for _, w := range writers {
			if i := strings.Index(body, w); i >= 0 && (at < 0 || i < at) {
				at = i
			}
		}
		if body == "" || run < 0 {
			t.Fatalf("%s or its systemctl steps were not found", name)
		}
		if at < 0 || at > run || !(strings.Contains(body, `"reach_entry"`) || strings.Contains(body, "reachRefusalResult(err)")) {
			t.Errorf("%s starts a program without writing its reach entry first (decision D-1)", name)
		}
	}
}

// reachFuncBodies prints every function body of the named files.
func reachFuncBodies(t *testing.T, names ...string) map[string]string {
	t.Helper()
	fset := token.NewFileSet()
	out := map[string]string{}
	for _, name := range names {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			var b strings.Builder
			if err := printer.Fprint(&b, fset, fn.Body); err != nil {
				t.Fatal(err)
			}
			out[fn.Name.Name] = b.String()
		}
	}
	return out
}

// TestReachWritersTakeTheLock (review L-M2, L-M5): every function that
// writes the reach record takes the lock the boot unit's nft steps share
// (reachNoteRefused is called with it held, by reachEnsurePortsOnHost; in
// the third fix round reachEnsureUnit by syncReach (N-S4) and
// loadReachModelForWrite by every writer (N-S5): each of their callers
// takes the lock).
func TestReachWritersTakeTheLock(t *testing.T) {
	bodies := reachFuncBodies(t, "site_reach.go")
	held := map[string]int{"reachNoteRefused": 1, "reachEnsureUnit": 1, "loadReachModelForWrite": 5}
	writers := 0
	for name, body := range bodies {
		if !strings.Contains(body, "saveReachModel(") {
			continue
		}
		if want, ok := held[name]; ok {
			callers := 0
			for other, body := range bodies {
				if other == name || !strings.Contains(body, name+"(") {
					continue
				}
				callers++
				if !strings.Contains(body, "reachLock()") {
					t.Errorf("%s calls %s without the lock", other, name)
				}
			}
			if callers != want {
				t.Errorf("%s has %d callers, want %d", name, callers, want)
			}
			continue
		}
		writers++
		if !strings.Contains(body, "reachLock()") {
			t.Errorf("%s writes the reach record without the lock", name)
		}
	}
	if !strings.Contains(bodies["readReachState"], "reachLock()") {
		t.Error("the read is not stamped inside the lock")
	}
	if writers < 5 {
		t.Fatalf("the writers were not found (%d)", writers)
	}
}

// TestReachStoppedUnitsAreWrittenAnyway (review L-S5): a program written to
// stay stopped is never refused for its entry; the failure is kept.
func TestReachStoppedUnitsAreWrittenAnyway(t *testing.T) {
	bodies := reachFuncBodies(t, "app_rpc.go", "service_apps.go")
	for name, want := range map[string][2]string{
		"ApplyAppUnit":         {"if req.KeepStopped || req.NoStart {", "reachEnsureRunAsStopped("},
		"ServiceAppActivateV1": {"if req.KeepStopped {", "reachMarkStopped("},
	} {
		// The first such branch of the function is the reach entry's.
		body := bodies[name]
		at := strings.Index(body, want[0])
		if at < 0 || !strings.Contains(body[at:min(len(body), at+400)], want[1]) {
			t.Errorf("%s refuses a unit that stays stopped for its reach entry", name)
		}
	}
}
