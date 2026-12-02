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
}
