package licensing

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
)

// The same vector internal/licensing/operatorlicense and cmd/operator-licence pin.
const operatorServerIDVector = "e3aac186dfddc1aef5381e595ad58bcc41d9b16f8d0d87ff953a856e014c7680"

func TestServerIDIsTheOperatorLicenceServerID(t *testing.T) {
	for _, machine := range []string{"0123456789abcdef0123456789abcdef", "0123456789abcdef0123456789abcdef\n"} {
		got, err := ServerID([]byte(machine))
		if err != nil || got != operatorServerIDVector {
			t.Fatalf("ServerID(%q) = %s, %v", machine, got, err)
		}
	}
	for _, machine := range []string{"fedcba9876543210fedcba9876543210", "00000000000000000000000000000001"} {
		a, errA := ServerID([]byte(machine))
		b, errB := operatorlicense.ServerID([]byte(machine))
		if errA != nil || errB != nil || a != b {
			t.Fatalf("%s: panel %s, tool format %s", machine, a, b)
		}
	}
}

// The panel's tolerance for a clock before an operator licence's issued_at is
// the constant the signing tool dates its files by, and the same five minutes
// as the receipt's.
func TestOperatorClockSkewIsTheReceiptsSkew(t *testing.T) {
	if operatorlicense.ClockSkewSeconds != int64(ClockSkew.Seconds()) || operatorlicense.ClockSkewSeconds != 300 {
		t.Fatalf("operator skew %d s, receipt skew %v", operatorlicense.ClockSkewSeconds, ClockSkew)
	}
}

func TestOperatorPinFailsClosed(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if key, err := operatorKeyFrom(hex.EncodeToString(pub)); err != nil || !key.Equal(pub) {
		t.Fatalf("a real key was refused: %v", err)
	}
	for name, pin := range map[string]string{
		"empty":           "",
		"malformed":       "xyz",
		"upper case":      strings.ToUpper(hex.EncodeToString(pub)),
		"all zero":        strings.Repeat("00", 32),
		"identity":        "01" + strings.Repeat("00", 31),
		"low order":       "26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05",
		"the service key": PublicKeyHex,
	} {
		if _, err := operatorKeyFrom(pin); err == nil {
			t.Errorf("%s pin accepted", name)
		}
	}
	// What this build carries: the constant is checked by the same rule.
	if key, err := OperatorKey(); OperatorPublicKeyHex == "" && (err == nil || key != nil) {
		t.Fatal("an empty pin produced a key")
	}
}

// The operator key has one source: the OperatorPublicKeyHex constant, read by
// New. No environment variable, flag or file can add or replace it, and only
// this package's own tests set the manager's operator fields.
func TestOperatorKeyHasNoOtherSource(t *testing.T) {
	fset := token.NewFileSet()
	ordinary := acceptanceVariantFiles(t)
	tagged := acceptanceVariantFiles(t, "acceptance_license")
	for _, name := range []string{"operator.go", "license.go"} {
		if !slices.Contains(ordinary, name) || !slices.Contains(tagged, name) {
			t.Fatalf("%s is not compiled in both variants", name)
		}
	}
	files := map[string]bool{}
	for _, name := range append(ordinary, tagged...) {
		files[name] = true
	}
	shared, err := filepath.Glob("operatorlicense/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range shared {
		if !strings.HasSuffix(name, "_test.go") {
			files[name] = true
		}
	}
	constFound := false
	for name := range files {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if path == "flag" || path == "os/exec" || strings.HasPrefix(path, "github.com/alicelik/celikpanel/internal/operatorsign") {
				t.Errorf("%s imports %s", name, path)
			}
		}
		var current string
		ast.Inspect(file, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.FuncDecl:
				current = v.Name.Name
			case *ast.GenDecl:
				if v.Tok == token.CONST || v.Tok == token.VAR {
					for _, spec := range v.Specs {
						for _, id := range spec.(*ast.ValueSpec).Names {
							if id.Name == "OperatorPublicKeyHex" {
								constFound = v.Tok == token.CONST
							}
						}
					}
				}
			case *ast.SelectorExpr:
				switch v.Sel.Name {
				case "Getenv", "LookupEnv", "Environ", "ExpandEnv":
					t.Errorf("%s reads the environment (%s)", name, v.Sel.Name)
				}
			case *ast.AssignStmt:
				for _, lhs := range v.Lhs {
					if sel, ok := lhs.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "operator") {
						t.Errorf("%s: %s assigns %s", name, current, sel.Sel.Name)
					}
				}
			case *ast.KeyValueExpr:
				if key, ok := v.Key.(*ast.Ident); ok && strings.HasPrefix(key.Name, "operator") && current != "New" {
					t.Errorf("%s: %s sets %s", name, current, key.Name)
				}
			case *ast.CallExpr:
				// The operator key is parsed from the constant only.
				if id, ok := v.Fun.(*ast.Ident); ok && id.Name == "operatorKeyFrom" && current != "OperatorKey" {
					t.Errorf("%s: %s parses an operator key", name, current)
				}
				if sel, ok := v.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "ParsePublicKey" && current != "operatorKeyFrom" && !strings.HasPrefix(name, "operatorlicense") {
					t.Errorf("%s: %s parses a public key", name, current)
				}
			}
			return true
		})
	}
	if !constFound {
		t.Fatal("OperatorPublicKeyHex is not a constant")
	}
}

// The signing tool's body never reaches a program a release carries: only
// cmd/operator-licence imports internal/operatorsign.
func TestOnlyTheToolImportsTheSigner(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Hidden folders (version control, local tools) and folders
			// without the repository's Go code are not walked.
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			switch d.Name() {
			case "node_modules", "web", "dist", "evidence":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return nil // generated or foreign sources are not ours to judge here
		}
		slashed := filepath.ToSlash(path)
		for _, spec := range file.Imports {
			if p, _ := strconv.Unquote(spec.Path.Value); p == "github.com/alicelik/celikpanel/internal/operatorsign" &&
				!strings.Contains(slashed, "/cmd/operator-licence/") {
				t.Errorf("%s imports the operator licence signer", slashed)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "cmd", "operator-licence", "main.go")); err != nil {
		t.Fatal("the walk did not reach the repository root")
	}
}
