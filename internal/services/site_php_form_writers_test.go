package services

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// R3-0's "no writer": nothing in this release writes a per-site PHP unit, a
// per-site PHP configuration or the per-site socket into a site's record or
// vhost. Proved on the source, the way the lane's other "only this function
// writes X" tests are:
//
//  1. The new form's names (/etc/celikpanel-php, /run/celikphp, a
//     celikphp-<number> unit) are spelled in one file only,
//     internal/services/site_php_form.go, which defines the readers' helpers.
//  2. No function that uses those helpers (or the per-site form's wire value)
//     also calls anything that writes a file, runs a program or writes the
//     database, except the reviewed ones listed below with their reason.
//
// Hiçbir şey yeni biçimi yazmaz: adları tek dosyada, onları kullanan hiçbir
// işlev dosya, program ya da veritabanı yazmaz (aşağıdaki gerekçeli istisnalar
// dışında).

// perSiteFormNames are the identifiers that reach the new form.
var perSiteFormNames = map[string]bool{
	"PerSitePHPSocketPath": true, "PerSitePHPConfigPath": true, "PerSitePHPUnit": true,
	"PerSitePHPConfigDir": true, "PerSitePHPSocketRoot": true, "PerSitePHPUnitPrefix": true,
	"perSitePHPConfigDir": true, "SitePHPFormPerSite": true, "perSitePHPUnitsOfVersion": true,
	"perSitePHPUnitDir": true, "readPerSitePHPConfig": true, "perSitePoolSection": true,
	"perSitePHPUnit": true, "PerSitePHPUnitSiteID": true, "PerSitePHPSocketSiteID": true,
	"emergencyLockedStateOf": true,
}

// SitePHPPlaceOf and the Panel's sitePHPPlace are not in the list: the shared
// form's writers read the site's pool name through them (and are refused
// before writing for a per-site site, which the Panel's tests prove).

// writePrimitives are calls that write a file, run a program or write the
// database.
var writePrimitives = map[string]bool{
	"WriteFile": true, "Create": true, "OpenFile": true, "Rename": true, "Remove": true, "RemoveAll": true,
	"MkdirAll": true, "Mkdir": true, "Symlink": true, "Link": true, "Chmod": true, "Chown": true, "Lchown": true,
	"writePrivateFile": true, "writeUnitBytes": true, "writeManagedConfigFile": true, "writeFileAtomic": true,
	"ApplyManagedSiteFile": true, "applySitePoolLocked": true, "removeManagedConfigFile": true,
	"Command": true, "CommandContext": true, "serviceMutationCommand": true, "runServiceMutationCombinedOutput": true,
	"appUnitSystemctl": true, "ExecContext": true, "Exec": true, "setSetting": true,
}

// No function is exempt. The one place that acts on a per-site service is the
// security emergency (cmd/agent/security_emergency.go): its lock stops it and
// its unlock starts it again only when it ran before, through the emergency's
// own systemctl seam; it never masks, writes or removes it
// (TestSecurityEmergencyStopReachesTheVersionsPerSitePHPServices).

var perSiteFormLiteral = regexp.MustCompile(`/etc/celikpanel-php($|/)|/run/celikphp($|/)|celikphp-($|%|[0-9])`)

func TestNothingInThisReleaseWritesThePerSitePHPForm(t *testing.T) {
	root := filepath.Join("..", "..")
	var scanned int
	for _, tree := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, tree), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			scanned++
			ast.Inspect(file, func(node ast.Node) bool {
				lit, ok := node.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					value = lit.Value
				}
				if perSiteFormLiteral.MatchString(value) && rel != "internal/services/site_php_form.go" {
					t.Errorf("%s: the per-site PHP form is spelled outside site_php_form.go: %q", fset.Position(lit.Pos()), value)
				}
				return true
			})
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				usesForm, writes := false, []string{}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					switch n := node.(type) {
					case *ast.Ident:
						if perSiteFormNames[n.Name] {
							usesForm = true
						}
					case *ast.CallExpr:
						name := ""
						switch callee := n.Fun.(type) {
						case *ast.Ident:
							name = callee.Name
						case *ast.SelectorExpr:
							name = callee.Sel.Name
						}
						if writePrimitives[name] {
							writes = append(writes, name)
						}
					}
					return true
				})
				key := rel + ":" + fn.Name.Name
				if usesForm && len(writes) > 0 {
					t.Errorf("%s uses the per-site PHP form and calls %v", key, writes)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if scanned < 500 {
		t.Fatalf("only %d source files were scanned", scanned)
	}
}
