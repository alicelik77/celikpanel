package hostingpath

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Review B-M6: the hosting base holds every account's file access root, and
// each root binds the account's site folders from the same device. A walker
// that went down the base (or the sites folder) recursively would meet every
// site through those binds, count it twice or act on it through another
// account's root. Nothing in CelikPanel does so; this guard fails when a
// recursive walker, a recursive removal or a recursive host tool is pointed
// at the base or the sites folder itself, whether by HostingBase(), by
// SitesRoot(), by their literal paths or by a name bound to one of them in
// the same function. Walking one site's folder below them stays allowed.
// Barındırma tabanı ya da siteler klasörü özyinelemeli yürünmez.

// recursiveWalkers name the calls whose root argument is walked down, with
// the position of that argument.
var recursiveWalkers = map[string]int{
	"filepath.Walk":      0,
	"filepath.WalkDir":   0,
	"fs.WalkDir":         1,
	"os.DirFS":           0,
	"os.RemoveAll":       0,
	"walkDiskUsage":      1,
	"diskUsageWalk":      1,
	"measureTreeBeneath": 0,
}

// recursiveTools are host programs that walk a folder they are given.
var recursiveTools = map[string]bool{"du": true, "find": true, "rm": true, "chown": true, "chmod": true, "cp": true, "rsync": true, "tar": true, "setfacl": true, "restorecon": true}

func hostingRootLiteral(value string) bool {
	value = strings.TrimRight(value, "/")
	return value == hostingBase || value == sitesRoot
}

func TestNothingWalksTheHostingBaseOrTheSitesFolderRecursively(t *testing.T) {
	repo := filepath.Join("..", "..")
	var findings []string
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(repo, top), func(file string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if name := entry.Name(); name == "testdata" || name == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
				return nil
			}
			findings = append(findings, hostingWalksIn(t, file)...)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(findings) > 0 {
		t.Fatalf("a recursive walk starts at the hosting base or the sites folder:\n%s", strings.Join(findings, "\n"))
	}
}

func hostingWalksIn(t *testing.T, file string) []string {
	t.Helper()
	set := token.NewFileSet()
	parsed, err := parser.ParseFile(set, file, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	inPackage := parsed.Name.Name == "hostingpath"
	var findings []string
	for _, decl := range parsed.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		bound := map[string]bool{}
		isRoot := func(expr ast.Expr) bool {
			switch e := expr.(type) {
			case *ast.BasicLit:
				if e.Kind == token.STRING {
					value, err := strconv.Unquote(e.Value)
					return err == nil && hostingRootLiteral(value)
				}
			case *ast.Ident:
				return bound[e.Name] || (inPackage && (e.Name == "hostingBase" || e.Name == "sitesRoot"))
			case *ast.CallExpr:
				switch callee := e.Fun.(type) {
				case *ast.SelectorExpr:
					if pkg, ok := callee.X.(*ast.Ident); ok && pkg.Name == "hostingpath" {
						return callee.Sel.Name == "HostingBase" || callee.Sel.Name == "SitesRoot"
					}
				case *ast.Ident:
					return inPackage && (callee.Name == "HostingBase" || callee.Name == "SitesRoot")
				}
			}
			return false
		}
		// Names bound to a root anywhere in the function (a later assignment
		// of something else does not unbind it: the guard stays strict).
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.AssignStmt:
				for i, rhs := range n.Rhs {
					if i < len(n.Lhs) && isRoot(rhs) {
						if id, ok := n.Lhs[i].(*ast.Ident); ok {
							bound[id.Name] = true
						}
					}
				}
			case *ast.ValueSpec:
				for i, value := range n.Values {
					if i < len(n.Names) && isRoot(value) {
						bound[n.Names[i].Name] = true
					}
				}
			}
			return true
		})
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := ""
			switch callee := call.Fun.(type) {
			case *ast.SelectorExpr:
				if pkg, ok := callee.X.(*ast.Ident); ok {
					name = pkg.Name + "." + callee.Sel.Name
				}
			case *ast.Ident:
				name = callee.Name
			}
			if position, ok := recursiveWalkers[name]; ok && position < len(call.Args) && isRoot(call.Args[position]) {
				findings = append(findings, set.Position(call.Pos()).String()+": "+name)
			}
			if name == "exec.Command" || name == "exec.CommandContext" {
				args := call.Args
				if name == "exec.CommandContext" && len(args) > 0 {
					args = args[1:]
				}
				if len(args) == 0 {
					return true
				}
				program, ok := args[0].(*ast.BasicLit)
				if !ok {
					return true
				}
				tool, err := strconv.Unquote(program.Value)
				if err != nil || !recursiveTools[filepath.Base(tool)] {
					return true
				}
				for _, arg := range args[1:] {
					if isRoot(arg) {
						findings = append(findings, set.Position(call.Pos()).String()+": "+tool)
					}
				}
			}
			return true
		})
	}
	return findings
}

// The guard itself: each shape it must catch is caught, and a walk of one
// site's folder is not.
func TestTheHostingWalkGuardCatchesEachShape(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		t.Helper()
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	caught := write("caught.go", `package x
import ("os"; "os/exec"; "path/filepath"; "github.com/alicelik/celikpanel/internal/hostingpath")
func a() { filepath.WalkDir(hostingpath.HostingBase(), nil) }
func b() { root := hostingpath.SitesRoot(); _ = os.RemoveAll(root) }
func c() { _ = exec.Command("du", "-s", "/var/www/celikpanel/").Run() }
func d() { var base = hostingpath.HostingBase(); measureTreeBeneath(base, nil) }
`)
	if got := hostingWalksIn(t, caught); len(got) != 4 {
		t.Fatalf("caught %d of 4: %v", len(got), got)
	}
	allowed := write("allowed.go", `package x
import ("path/filepath"; "github.com/alicelik/celikpanel/internal/hostingpath")
func a() { home, _ := hostingpath.SiteHome("shop.example.test"); filepath.WalkDir(home, nil) }
func b() { root := hostingpath.SitesRoot(); _ = removeTreeBeneath(root, "name") }
`)
	if got := hostingWalksIn(t, allowed); len(got) != 0 {
		t.Fatalf("a site's own folder was flagged: %v", got)
	}
}
