package main

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
	"github.com/alicelik/celikpanel/internal/operatorsign"
)

const testPass = "correct horse battery"
const testMachine = "0123456789abcdef0123456789abcdef"
const serverIDVector = "e3aac186dfddc1aef5381e595ad58bcc41d9b16f8d0d87ff953a856e014c7680"

type harness struct {
	out, errOut bytes.Buffer
	// answers are typed at the hidden prompt, shown at the visible one (--show).
	answers, shown      []string
	asked, visibleAsked int
	server              bool
	// home and program, when set, are the home folder and the folder that
	// holds the running program; unset, neither can be found.
	home, program string
}

func (h *harness) env() env {
	return env{out: &h.out, errOut: &h.errOut, now: func() time.Time { return time.Unix(1_800_000_000, 0) },
		home: func() (string, error) {
			if h.home == "" {
				return "", errors.New("no home in tests")
			}
			return h.home, nil
		},
		programDir: func() (string, error) {
			if h.program == "" {
				return "", errors.New("no program folder in tests")
			}
			return h.program, nil
		},
		onServer: func() bool { return h.server },
		kdf:      operatorsign.KDFParams{Time: 1, MemoryKiB: 8 * 1024, Threads: 1},
		prompt: func(string) ([]byte, error) {
			if h.asked >= len(h.answers) {
				return nil, errors.New("not a terminal")
			}
			h.asked++
			return []byte(h.answers[h.asked-1]), nil
		},
		visible: func(string) ([]byte, error) {
			if h.visibleAsked >= len(h.shown) {
				return nil, errors.New("not a terminal")
			}
			h.visibleAsked++
			return []byte(h.shown[h.visibleAsked-1]), nil
		}}
}

func runWith(t *testing.T, answers []string, args ...string) (*harness, int) {
	t.Helper()
	h := &harness{answers: answers}
	return h, run(args, h.env())
}

func listDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestNewKeySignPublic(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "keys")
	h, code := runWith(t, []string{testPass, testPass}, "new-key", "--dir", dir)
	if code != 0 {
		t.Fatalf("new-key: %d %s", code, h.errOut.String())
	}
	out := h.out.String()
	for _, want := range []string{filepath.Join(dir, "operator-signing-key.json"), filepath.Join(dir, "operator-public-key.txt"),
		"two separate safe places", "iki ayrı güvenli yerde"} {
		if !strings.Contains(out, want) {
			t.Fatalf("new-key output lacks %q:\n%s", want, out)
		}
	}
	publicFile, _ := os.ReadFile(filepath.Join(dir, "operator-public-key.txt"))
	h, code = runWith(t, nil, "public", "--dir", dir)
	if code != 0 || h.out.String() != string(publicFile) || len(strings.TrimSpace(h.out.String())) != 64 {
		t.Fatalf("public: %d %q vs %q", code, h.out.String(), publicFile)
	}
	if strings.Contains(out+h.out.String(), testPass) {
		t.Fatal("the passphrase was printed")
	}

	// A second new-key is refused before any passphrase is asked.
	before, _ := os.ReadFile(filepath.Join(dir, "operator-signing-key.json"))
	h, code = runWith(t, []string{testPass, testPass}, "new-key", "--dir", dir)
	after, _ := os.ReadFile(filepath.Join(dir, "operator-signing-key.json"))
	if code != 1 || h.asked != 0 || !bytes.Equal(before, after) || !strings.Contains(h.errOut.String(), "never overwrites") {
		t.Fatalf("second new-key: %d asked=%d %s", code, h.asked, h.errOut.String())
	}

	// A wrong passphrase writes nothing.
	files := listDir(t, dir)
	h, code = runWith(t, []string{"wrong passphrase!"}, "sign", "--dir", dir, "--machine-id", testMachine, "--holder", "Frankfurt")
	if code != 1 || !strings.Contains(h.errOut.String(), "Wrong passphrase; nothing was written.") ||
		!slices.Equal(files, listDir(t, dir)) || h.out.Len() != 0 {
		t.Fatalf("wrong passphrase: %d %s %v", code, h.errOut.String(), listDir(t, dir))
	}

	h, code = runWith(t, []string{testPass}, "sign", "--dir", dir, "--machine-id", testMachine, "--holder", "CelikPanel Frankfurt")
	if code != 0 {
		t.Fatalf("sign: %d %s", code, h.errOut.String())
	}
	out = h.out.String()
	licencePath := filepath.Join(dir, "operator-license-e3aac186dfdd.json")
	file, err := os.ReadFile(licencePath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Server id: "+serverIDVector) || !strings.Contains(out, "Valid from 2027-01-15 07:55 UTC until 2028-01-15 07:55 UTC.") ||
		!strings.Contains(out, "install -o root -g celikpanel -m 0640 /dev/stdin /etc/celikpanel/operator-license.json <<'CELIKPANEL_OPERATOR_LICENSE'\n"+
			strings.TrimSpace(string(file))+"\nCELIKPANEL_OPERATOR_LICENSE\n") {
		t.Fatalf("sign output:\n%s", out)
	}
	// After the block: what to do when a broken paste damaged the file.
	if !strings.HasSuffix(out, "\nCELIKPANEL_OPERATOR_LICENSE\n\n"+
		"If the server's panel then says the file is damaged, copy the licence file above to the server instead, as root, to /etc/celikpanel/operator-license.json with owner root, group celikpanel and mode 0640.\n"+
		"Sunucudaki panel ardından dosyanın bozuk olduğunu söylerse yukarıdaki lisans dosyasını bunun yerine root olarak sunucuya /etc/celikpanel/operator-license.json adıyla kopyalayın: sahibi root, grubu celikpanel, izni 0640 olsun.\n") {
		t.Fatalf("sign output does not end with the copy guidance:\n%s", out)
	}
	if strings.Contains(out, testPass) {
		t.Fatal("the passphrase was printed")
	}
	// What the tool signed, the panel's verifier accepts with the public half.
	key, err := operatorlicense.ParsePublicKey(strings.TrimSpace(string(publicFile)))
	if err != nil {
		t.Fatal(err)
	}
	c, err := operatorlicense.Verify(file, key, serverIDVector)
	if err != nil || c.Holder != "CelikPanel Frankfurt" || c.ExpiresAt-c.IssuedAt != 365*86400 {
		t.Fatalf("panel verifier: %+v %v", c, err)
	}
	h, code = runWith(t, []string{testPass}, "sign", "--dir", dir, "--machine-id", testMachine, "--holder", "x", "--days", "367")
	if code != 1 || !strings.Contains(h.errOut.String(), "days must be between 1 and 366") {
		t.Fatalf("367 days: %d %s", code, h.errOut.String())
	}
}

func TestNewKeyRefusals(t *testing.T) {
	dir := t.TempDir()
	h, code := runWith(t, []string{"short", "short"}, "new-key", "--dir", dir)
	if code != 1 || !strings.Contains(h.errOut.String(), "at least 12 characters") || len(listDir(t, dir)) != 0 {
		t.Fatalf("short: %d %s", code, h.errOut.String())
	}
	h, code = runWith(t, []string{testPass, testPass + "x"}, "new-key", "--dir", dir)
	if code != 1 || !strings.Contains(h.errOut.String(), "differ") || len(listDir(t, dir)) != 0 {
		t.Fatalf("mismatch: %d %s", code, h.errOut.String())
	}
	h, code = runWith(t, nil, "new-key", "--dir", dir)
	if code != 1 || !strings.Contains(h.errOut.String(), "only be typed at a terminal") || len(listDir(t, dir)) != 0 {
		t.Fatalf("no terminal: %d %s", code, h.errOut.String())
	}
	h = &harness{answers: []string{testPass, testPass}, server: true}
	if code = run([]string{"new-key", "--dir", dir}, h.env()); code != 1 || h.asked != 0 ||
		!strings.Contains(h.errOut.String(), "never belongs on a server") {
		t.Fatalf("on a server: %d %s", code, h.errOut.String())
	}
	for _, args := range [][]string{{}, {"rotate"}, {"new-key", "--passphrase", "x"}, {"public", "extra"}, {"sign", "--dir", dir}} {
		if _, code = runWith(t, nil, args...); code != 2 {
			t.Fatalf("%v: exit %d", args, code)
		}
	}
}

// new-key seals a real run's key with the full cost: argon2id with 3 passes
// over 256 MiB and 4 lanes. (The other tests use a cheap cost of their own.)
func TestNewKeyUsesTheFullKeyCost(t *testing.T) {
	want := operatorsign.KDFParams{Time: 3, MemoryKiB: 256 * 1024, Threads: 4}
	if operatorsign.DefaultKDF != want {
		t.Fatalf("DefaultKDF %+v, want %+v", operatorsign.DefaultKDF, want)
	}
	if e := defaultEnv(); e.kdf != want || e.onServer == nil || e.programDir == nil {
		t.Fatalf("a real run seals with %+v", e.kdf)
	}
}

// On a machine with either folder a CelikPanel installation creates, the
// tool refuses before it asks anything or writes anything. The real paths
// stay the default; the test points them at a temporary root.
func TestRefusesOnACelikPanelServer(t *testing.T) {
	if !slices.Equal(serverPaths, []string{"/etc/celikpanel", "/opt/celikpanel"}) {
		t.Fatalf("server paths %v", serverPaths)
	}
	saved := serverPaths
	t.Cleanup(func() { serverPaths = saved })
	root := t.TempDir()
	serverPaths = []string{filepath.Join(root, "etc", "celikpanel"), filepath.Join(root, "opt", "celikpanel")}
	if isCelikPanelServer() {
		t.Fatal("a machine without the folders counted as a server")
	}
	if runtime.GOOS == "windows" {
		t.Skip("the check is for Linux servers; on Windows it is never a server")
	}
	for _, path := range serverPaths {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		if !isCelikPanelServer() {
			t.Fatalf("%s present: not counted as a server", path)
		}
		for _, args := range [][]string{{"new-key"}, {"sign", "--machine-id", testMachine, "--holder", "x"}, {"public"}} {
			dir := t.TempDir()
			h := &harness{answers: []string{testPass, testPass}, shown: []string{testPass}}
			e := h.env()
			e.onServer = isCelikPanelServer
			if code := run(append(args, "--dir", dir), e); code != 1 || h.asked != 0 || h.visibleAsked != 0 || h.out.Len() != 0 ||
				!strings.Contains(h.errOut.String(), "This is a CelikPanel server. The signing key never belongs on a server") ||
				len(listDir(t, dir)) != 0 {
				t.Fatalf("%v with %s present: %d asked=%d %s", args, path, code, h.asked, h.errOut.String())
			}
		}
		if err := os.RemoveAll(path); err != nil {
			t.Fatal(err)
		}
	}
}

// The tool takes its passphrase only from the hidden terminal prompt and has
// no network code: no environment lookup, no passphrase flag, no file read but
// the key file, and nothing from net in its dependencies.
func TestNoPassphraseOutsideThePromptAndNoNetwork(t *testing.T) {
	fset := token.NewFileSet()
	var flagNames []string
	for _, name := range []string{"main.go", "prompt.go", "../../internal/operatorsign/operatorsign.go"} {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.SelectorExpr:
				switch v.Sel.Name {
				case "Getenv", "LookupEnv", "Environ", "ExpandEnv", "Args":
					if id, ok := v.X.(*ast.Ident); ok && id.Name == "os" && !(v.Sel.Name == "Args" && name == "main.go") {
						t.Errorf("%s reads os.%s", name, v.Sel.Name)
					}
				}
			case *ast.CallExpr:
				// Every flag the tool declares; none carries a secret.
				if sel, ok := v.Fun.(*ast.SelectorExpr); ok && isIdent(sel.X, "flags") && len(v.Args) > 0 {
					if lit, ok := v.Args[0].(*ast.BasicLit); ok {
						flagNames = append(flagNames, lit.Value)
					}
				}
			}
			return true
		})
	}
	slices.Sort(flagNames)
	if !slices.Equal(flagNames, []string{`"days"`, `"dir"`, `"holder"`, `"machine-id"`, `"show"`}) {
		t.Errorf("declared flags %v", flagNames)
	}
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH")
	}
	for _, goos := range []string{"windows", "linux"} {
		cmd := exec.Command(goTool, "list", "-deps", "-f", "{{.ImportPath}}:{{range .Imports}} {{.}}{{end}}", ".")
		cmd.Env = append(os.Environ(), "GOOS="+goos, "CGO_ENABLED=0")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list (%s): %v", goos, err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			pkg, imports, _ := strings.Cut(line, ":")
			if pkg == "net/http" || strings.HasPrefix(pkg, "crypto/tls") || strings.HasPrefix(pkg, "golang.org/x/net") ||
				pkg == "github.com/alicelik/celikpanel/internal/licensing" {
				t.Errorf("%s build depends on %s", goos, pkg)
			}
			// golang.org/x/sys/windows (under golang.org/x/term) names the net
			// package for socket types; nothing else may import it.
			if slices.Contains(strings.Fields(imports), "net") && pkg != "golang.org/x/sys/windows" && !strings.HasPrefix(pkg, "net") {
				t.Errorf("%s: %s imports net", goos, pkg)
			}
		}
	}
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

func TestShowTypesThePassphraseVisiblyOnce(t *testing.T) {
	dir := t.TempDir()
	h := &harness{shown: []string{testPass}, answers: []string{testPass, testPass}}
	if code := run([]string{"new-key", "--show", "--dir", dir}, h.env()); code != 0 || h.visibleAsked != 1 || h.asked != 0 {
		t.Fatalf("new-key --show: %d visible=%d hidden=%d %s", code, h.visibleAsked, h.asked, h.errOut.String())
	}
	for _, want := range []string{"The passphrase will be visible on this screen as you type it. Close this window when you are done.",
		"Parola yazarken bu ekranda görünecek. İşiniz bitince bu pencereyi kapatın."} {
		if !strings.Contains(h.errOut.String(), want) {
			t.Fatalf("no notice %q: %s", want, h.errOut.String())
		}
	}
	h = &harness{shown: []string{testPass}, answers: []string{testPass}}
	if code := run([]string{"sign", "--show", "--dir", dir, "--machine-id", testMachine, "--holder", "Boston"}, h.env()); code != 0 ||
		h.visibleAsked != 1 || h.asked != 0 || !strings.Contains(h.errOut.String(), "Close this window when you are done.") {
		t.Fatalf("sign --show: %d visible=%d hidden=%d %s", code, h.visibleAsked, h.asked, h.errOut.String())
	}
	if strings.Contains(h.out.String()+h.errOut.String(), testPass) {
		t.Fatal("the passphrase was printed")
	}
	// Without --show: the hidden prompt, twice for new-key, once for sign.
	other := t.TempDir()
	h = &harness{shown: []string{testPass, testPass}, answers: []string{testPass, testPass}}
	if code := run([]string{"new-key", "--dir", other}, h.env()); code != 0 || h.asked != 2 || h.visibleAsked != 0 ||
		strings.Contains(h.errOut.String(), "visible") {
		t.Fatalf("new-key: %d hidden=%d visible=%d", code, h.asked, h.visibleAsked)
	}
	h = &harness{shown: []string{testPass}, answers: []string{testPass}}
	if code := run([]string{"sign", "--dir", other, "--machine-id", testMachine, "--holder", "Boston"}, h.env()); code != 0 || h.asked != 1 || h.visibleAsked != 0 {
		t.Fatalf("sign: %d hidden=%d visible=%d", code, h.asked, h.visibleAsked)
	}
	// --show away from a terminal is refused and writes nothing.
	empty := t.TempDir()
	h = &harness{answers: []string{testPass, testPass}}
	if code := run([]string{"new-key", "--show", "--dir", empty}, h.env()); code != 1 || h.asked != 0 ||
		!strings.Contains(h.errOut.String(), "only be typed at a terminal") || len(listDir(t, empty)) != 0 {
		t.Fatalf("new-key --show without a terminal: %d %s", code, h.errOut.String())
	}
	files := listDir(t, dir)
	h = &harness{answers: []string{testPass}}
	if code := run([]string{"sign", "--show", "--dir", dir, "--machine-id", "fedcba9876543210fedcba9876543210", "--holder", "x"}, h.env()); code != 1 ||
		h.asked != 0 || !slices.Equal(files, listDir(t, dir)) || h.out.Len() != 0 {
		t.Fatalf("sign --show without a terminal: %d %s", code, h.errOut.String())
	}
	// A short visible passphrase is refused like a hidden one.
	h = &harness{shown: []string{"short"}}
	if code := run([]string{"new-key", "--show", "--dir", empty}, h.env()); code != 1 || len(listDir(t, empty)) != 0 {
		t.Fatalf("short --show: %d", code)
	}
	// The usage text names the option; public has none.
	h, _ = runWith(t, nil)
	if !strings.Contains(h.errOut.String(), "new-key [--show]") || !strings.Contains(h.errOut.String(), "[--days N] [--show]") {
		t.Fatalf("usage: %s", h.errOut.String())
	}
	if _, code := runWith(t, nil, "public", "--show", "--dir", dir); code != 2 {
		t.Fatalf("public --show: %d", code)
	}
}

// The line editor ends the line on CR or LF (a console without line input
// sends CR), edits with Backspace and Ctrl+U, ignores key sequences and other
// control characters, and stops on Ctrl+C. With echo it shows what is typed
// and erases on the screen; without, it shows nothing.
func TestEditLine(t *testing.T) {
	for _, c := range []struct{ in, want, shown string }{
		{"a passphrase\r", "a passphrase", "a passphrase"},
		{"a passphrase\r\nrest", "a passphrase", "a passphrase"},
		{"a passphrase\n", "a passphrase", "a passphrase"},
		{"no line end", "no line end", "no line end"},
		{"abcd\x7f\x08e\r", "abe", "abcd\b \b\b \be"},
		{"\x7fab\x15cd\r", "cd", "ab\b \b\b \bcd"},
		{"a\x1b[Db\x1bOAc\x1b[1;5Cd\r", "abcd", "abcd"},
		{"a\x1bb\tc\x00\r", "abc", "abc"},
		{"\xc3\xa7a\x7f\x7f\r", "", "\xc3\xa7a\b \b\b \b"},
	} {
		for _, echo := range []bool{true, false} {
			var screen bytes.Buffer
			got, err := editLine(&lineSource{r: strings.NewReader(c.in)}, &screen, echo)
			if err != nil || string(got) != c.want {
				t.Fatalf("editLine(%q) = %q, %v", c.in, got, err)
			}
			want := c.shown
			if !echo {
				want = ""
			}
			if screen.String() != want {
				t.Fatalf("editLine(%q, echo %v) showed %q, want %q", c.in, echo, screen.String(), want)
			}
		}
	}
	for _, in := range []string{"", strings.Repeat("x", maxVisibleLine+1)} {
		if _, err := editLine(&lineSource{r: strings.NewReader(in)}, io.Discard, true); err == nil {
			t.Fatalf("editLine accepted %d bytes", len(in))
		}
	}
	if _, err := editLine(&lineSource{r: strings.NewReader("secret\x03more\r")}, io.Discard, false); !errors.Is(err, errInterrupted) {
		t.Fatalf("Ctrl+C: %v", err)
	}
}

// A terminal that sends CR LF for Enter: the LF that follows the CR which
// ended a line is not the next line's content, so new-key's second prompt
// reads the passphrase typed there, not an empty line. Only that one LF is
// skipped: an Enter of its own (LF, or CR LF) at the next prompt still ends
// the line, and after a line ended by LF nothing is skipped.
func TestEditLineAfterCRLF(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"pass\r\npass\r\n", []string{"pass", "pass"}},
		{"pass\r\n\r\npass\r\n", []string{"pass", "", "pass"}},
		{"pass\r\n\npass\r", []string{"pass", "", "pass"}},
		{"pass\n\npass\n", []string{"pass", "", "pass"}},
		{"pass\rpass\r", []string{"pass", "pass"}},
	} {
		src := &lineSource{r: strings.NewReader(c.in)}
		for i, want := range c.want {
			got, err := editLine(src, io.Discard, false)
			if err != nil || string(got) != want {
				t.Fatalf("%q, line %d: %q, %v; want %q", c.in, i+1, got, err, want)
			}
		}
	}
}

// Ctrl+C at any prompt ends the run with 130 and the plain sentence; nothing
// is written.
func TestInterruptedPromptWritesNothing(t *testing.T) {
	dir := t.TempDir()
	h, code := runWith(t, []string{testPass, testPass}, "new-key", "--dir", dir)
	if code != 0 {
		t.Fatalf("new-key: %d %s", code, h.errOut.String())
	}
	stop := func(string) ([]byte, error) { return nil, errInterrupted }
	for _, c := range []struct {
		args          []string
		prompt, shown func(string) ([]byte, error)
	}{
		{[]string{"new-key", "--dir", "NEW"}, stop, nil},
		{[]string{"new-key", "--show", "--dir", "NEW"}, nil, stop},
		{[]string{"sign", "--machine-id", testMachine, "--holder", "x", "--dir", dir}, stop, nil},
		{[]string{"sign", "--show", "--machine-id", testMachine, "--holder", "x", "--dir", dir}, nil, stop},
	} {
		empty := t.TempDir()
		args := slices.Clone(c.args)
		for i := range args {
			if args[i] == "NEW" {
				args[i] = empty
			}
		}
		before := listDir(t, dir)
		h := &harness{}
		e := h.env()
		if c.prompt != nil {
			e.prompt = c.prompt
		}
		if c.shown != nil {
			e.visible = c.shown
		}
		if code := run(args, e); code != 130 || !strings.Contains(h.errOut.String(), stoppedEN) || !strings.Contains(h.errOut.String(), stoppedTR) {
			t.Fatalf("%v: %d %q", args, code, h.errOut.String())
		}
		if len(listDir(t, empty)) != 0 || !slices.Equal(listDir(t, dir), before) {
			t.Fatalf("%v wrote something", args)
		}
	}
	// The second hidden prompt of new-key, too.
	empty := t.TempDir()
	h = &harness{answers: []string{testPass}}
	e := h.env()
	first := e.prompt
	e.prompt = func(label string) ([]byte, error) {
		if h.asked == 0 {
			return first(label)
		}
		return nil, errInterrupted
	}
	if code := run([]string{"new-key", "--dir", empty}, e); code != 130 || len(listDir(t, empty)) != 0 {
		t.Fatalf("second prompt: %d", code)
	}
}

// new-key takes only printable ASCII, hidden or shown. (That a key made
// before this rule still opens is internal/operatorsign's test.)
func TestNewKeyTakesOnlyPrintableASCII(t *testing.T) {
	for _, pass := range []string{"şifre parola 12345", "parola\tparola123", "passphrase\x7fabc"} {
		for _, show := range []bool{false, true} {
			dir := t.TempDir()
			h := &harness{answers: []string{pass, pass}, shown: []string{pass}}
			args := []string{"new-key", "--dir", dir}
			if show {
				args = append(args, "--show")
			}
			if code := run(args, h.env()); code != 1 || len(listDir(t, dir)) != 0 ||
				!strings.Contains(h.errOut.String(), "Use only English letters, digits and signs in the passphrase; nothing was written.") ||
				!strings.Contains(h.errOut.String(), "Parolada yalnız İngilizce harfler, rakamlar ve işaretler kullanın; hiçbir şey yazılmadı.") {
				t.Fatalf("%q show=%v: %d %s", pass, show, code, h.errOut.String())
			}
		}
	}
	if !operatorsign.ASCIIPassphrase([]byte(" !~Az09 correct horse")) {
		t.Fatal("printable ASCII refused")
	}
}

// makeKey makes a key in dir with --dir and returns its public half.
func makeKey(t *testing.T, dir string) string {
	t.Helper()
	if h, code := runWith(t, []string{testPass, testPass}, "new-key", "--dir", dir); code != 0 {
		t.Fatalf("new-key --dir %s: %d %s", dir, code, h.errOut.String())
	}
	public, err := os.ReadFile(filepath.Join(dir, operatorsign.PublicFileName))
	if err != nil {
		t.Fatal(err)
	}
	return string(public)
}

// keysAtHomeAndBesideTheProgram: one key in the folder under the home, another
// beside the program.
func keysAtHomeAndBesideTheProgram(t *testing.T) (h *harness, homeKeys, homePublic, programPublic string) {
	t.Helper()
	h = &harness{home: t.TempDir(), program: t.TempDir()}
	homeKeys = filepath.Join(h.home, DefaultFolderName)
	homePublic, programPublic = makeKey(t, homeKeys), makeKey(t, h.program)
	if homePublic == programPublic {
		t.Fatal("two keys with one public half")
	}
	return h, homeKeys, homePublic, programPublic
}

// Without --dir, a key beside the program is the key: public prints its public
// half and sign writes the licence beside it.
func TestNoDirUsesTheKeyBesideTheProgram(t *testing.T) {
	h, homeKeys, _, programPublic := keysAtHomeAndBesideTheProgram(t)
	if code := run([]string{"public"}, h.env()); code != 0 || h.out.String() != programPublic {
		t.Fatalf("public: %d %q, want %q %s", code, h.out.String(), programPublic, h.errOut.String())
	}
	homeFiles := listDir(t, homeKeys)
	s := &harness{answers: []string{testPass}, home: h.home, program: h.program}
	if code := run([]string{"sign", "--machine-id", testMachine, "--holder", "Frankfurt"}, s.env()); code != 0 ||
		!strings.Contains(s.out.String(), "Licence file: "+filepath.Join(h.program, "operator-license-e3aac186dfdd.json")) {
		t.Fatalf("sign: %d %s %s", code, s.out.String(), s.errOut.String())
	}
	if _, err := os.Lstat(filepath.Join(h.program, "operator-license-e3aac186dfdd.json")); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(homeFiles, listDir(t, homeKeys)) {
		t.Fatalf("sign wrote under the home: %v", listDir(t, homeKeys))
	}
	// Either key file counts: the public half alone points to the folder too.
	if err := os.Remove(filepath.Join(h.program, operatorsign.KeyFileName)); err != nil {
		t.Fatal(err)
	}
	p := &harness{home: h.home, program: h.program}
	if code := run([]string{"public"}, p.env()); code != 1 || !strings.Contains(p.errOut.String(), "No usable key file in "+h.program) {
		t.Fatalf("public half alone: %d %q %s", code, p.out.String(), p.errOut.String())
	}
}

// Without --dir and without a key beside the program, the folder under the home
// is used as before, new-key included; a folder that only bears a key file's
// name does not count.
func TestNoDirWithoutAKeyBesideTheProgramUsesTheHome(t *testing.T) {
	h := &harness{answers: []string{testPass, testPass}, home: t.TempDir(), program: t.TempDir()}
	if err := os.Mkdir(filepath.Join(h.program, operatorsign.KeyFileName), 0o755); err != nil {
		t.Fatal(err)
	}
	homeKeys := filepath.Join(h.home, DefaultFolderName)
	if code := run([]string{"new-key"}, h.env()); code != 0 ||
		!strings.Contains(h.out.String(), "Key file (encrypted): "+filepath.Join(homeKeys, operatorsign.KeyFileName)) {
		t.Fatalf("new-key: %d %s %s", code, h.out.String(), h.errOut.String())
	}
	if !slices.Equal(listDir(t, h.program), []string{operatorsign.KeyFileName}) {
		t.Fatalf("new-key wrote beside the program: %v", listDir(t, h.program))
	}
	public, _ := os.ReadFile(filepath.Join(homeKeys, operatorsign.PublicFileName))
	p := &harness{home: h.home, program: h.program}
	if code := run([]string{"public"}, p.env()); code != 0 || p.out.String() != string(public) {
		t.Fatalf("public: %d %q, want %q", code, p.out.String(), public)
	}
}

// --dir always wins over a key beside the program.
func TestDirWinsOverTheKeyBesideTheProgram(t *testing.T) {
	h, homeKeys, homePublic, _ := keysAtHomeAndBesideTheProgram(t)
	if code := run([]string{"public", "--dir", homeKeys}, h.env()); code != 0 || h.out.String() != homePublic {
		t.Fatalf("public --dir: %d %q, want %q", code, h.out.String(), homePublic)
	}
	programFiles := listDir(t, h.program)
	s := &harness{answers: []string{testPass}, home: h.home, program: h.program}
	if code := run([]string{"sign", "--dir", homeKeys, "--machine-id", testMachine, "--holder", "Boston"}, s.env()); code != 0 ||
		!strings.Contains(s.out.String(), "Licence file: "+filepath.Join(homeKeys, "operator-license-e3aac186dfdd.json")) ||
		!slices.Equal(programFiles, listDir(t, h.program)) {
		t.Fatalf("sign --dir: %d %s %s", code, s.out.String(), s.errOut.String())
	}
}

// When the program's own folder cannot be found, the folder under the home is
// used.
func TestUnknownProgramFolderUsesTheHome(t *testing.T) {
	h, _, homePublic, _ := keysAtHomeAndBesideTheProgram(t)
	h.program = ""
	if code := run([]string{"public"}, h.env()); code != 0 || h.out.String() != homePublic {
		t.Fatalf("public: %d %q, want %q %s", code, h.out.String(), homePublic, h.errOut.String())
	}
}

// new-key without --dir lands beside the program when a key is there, and so
// refuses before it asks anything; nothing is overwritten and nothing is made
// under the home.
func TestNewKeyRefusesBesideTheProgram(t *testing.T) {
	h := &harness{answers: []string{testPass, testPass}, home: t.TempDir(), program: t.TempDir()}
	makeKey(t, h.program)
	key, _ := os.ReadFile(filepath.Join(h.program, operatorsign.KeyFileName))
	files := listDir(t, h.program)
	if code := run([]string{"new-key"}, h.env()); code != 1 || h.asked != 0 ||
		!strings.Contains(h.errOut.String(), "A key already exists in "+h.program+". new-key never overwrites a key") {
		t.Fatalf("new-key: %d asked=%d %s", code, h.asked, h.errOut.String())
	}
	after, _ := os.ReadFile(filepath.Join(h.program, operatorsign.KeyFileName))
	if !bytes.Equal(key, after) || !slices.Equal(files, listDir(t, h.program)) || len(listDir(t, h.home)) != 0 {
		t.Fatalf("new-key changed something: %v %v", listDir(t, h.program), listDir(t, h.home))
	}
}
