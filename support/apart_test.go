package support

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// This program is no part of the panel. The release archive does not carry its files: it holds what the
// Makefile's dist-assemble copies, one named source after the other.
func TestNotInThePanelOrItsArchive(t *testing.T) {
	makefile, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(makefile), "\ndist-assemble:")
	recipe, _, _ := strings.Cut(rest, "\n\n")
	if !ok || !strings.Contains(recipe, "tar --sort=name") {
		t.Fatal("the archive's recipe is not where it was: look again at what it carries")
	}
	copies := 0
	for _, line := range strings.Split(recipe, "\n") {
		words := strings.Fields(strings.TrimLeft(line, "\t@"))
		if len(words) == 0 || !strings.Contains(" cp install rsync ln mv ", " "+words[0]+" ") {
			continue
		}
		copies++
		for _, source := range words[1 : len(words)-1] {
			if source = strings.TrimPrefix(source, "./"); source == "." || source == "*" || source == "" || strings.HasPrefix(source, "support") {
				t.Errorf("the archive would carry support/: %s", line)
			}
		}
	}
	if copies < 8 {
		t.Fatalf("only %d copies found in the recipe", copies)
	}
	if regexp.MustCompile(`(^|[^\w-])\.?/?support/`).MatchString(string(makefile)) {
		t.Error("the Makefile names support/")
	}
}

const module = "github.com/alicelik/celikpanel"

// importsOf gives the imports of the Go files in a folder of the repository, tests left out.
func importsOf(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	files, _ := filepath.Glob(filepath.Join("..", dir, "*.go"))
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range parsed.Imports {
			name, _ := strconv.Unquote(i.Path.Value)
			out = append(out, name)
		}
	}
	return out
}

// It imports the standard library and nothing else, and none of the programs that the panel's release
// builds imports it, whatever way round.
func TestImportsApart(t *testing.T) {
	if len(importsOf(t, "support")) < 50 || len(importsOf(t, "support/cmd/support")) == 0 {
		t.Fatal("this program's files are not where they were")
	}
	for _, dir := range []string{"support", "support/cmd/support"} {
		for _, name := range importsOf(t, dir) {
			if first, _, _ := strings.Cut(name, "/"); strings.Contains(first, ".") && !(dir != "support" && name == module+"/support") {
				t.Errorf("%s imports %s", dir, name)
			}
		}
	}
	makefile, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var next []string
	for _, m := range regexp.MustCompile(`[ \t]\./((?:cmd|deploy|tools)/[\w/-]+)`).FindAllStringSubmatch(string(makefile), -1) {
		next = append(next, m[1])
	}
	for len(next) > 0 {
		dir := next[0]
		next = next[1:]
		if seen[dir] {
			continue
		}
		seen[dir] = true
		if dir == "support" || strings.HasPrefix(dir, "support/") {
			t.Error("a program of the panel imports support")
			continue
		}
		for _, name := range importsOf(t, dir) {
			if rest, ok := strings.CutPrefix(name, module+"/"); ok {
				next = append(next, rest)
			}
		}
	}
	for _, dir := range []string{"cmd/panel", "cmd/agent", "cmd/recovery", "cmd/firewall-restore"} {
		if !seen[dir] {
			t.Errorf("%s is no longer among the Makefile's programs", dir)
		}
	}
	t.Logf("%d packages looked at", len(seen))
}

// The fonts are the site's own files, byte for byte.
func TestFontsAreTheSitesOwn(t *testing.T) {
	files, _ := filepath.Glob("assets/fonts/*")
	if len(files) < 5 {
		t.Fatal(files)
	}
	for _, f := range files {
		a, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if b, err := os.ReadFile(filepath.Join("../download-portal", f)); err != nil || !bytes.Equal(a, b) {
			t.Errorf("%s differs from the site's (%v)", f, err)
		}
	}
}

// Every text a page or the program names exists, and none is left over.
func TestTextsAreUsed(t *testing.T) {
	all, err := loadTexts()
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	files, _ := filepath.Glob("*.go")
	pages, _ := filepath.Glob("templates/*.html")
	for _, f := range append(files, pages...) {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, _ := os.ReadFile(f)
		source.Write(data)
	}
	s := source.String()
	for _, m := range regexp.MustCompile(`"((?:site|title|nav|footer|span|form|kind|system|reason|secret|sent|lookup|state|status|delete|deleted|missing|privacy|mail|sign|desk)\.[a-z0-9_-]+)"`).FindAllStringSubmatch(s, -1) {
		if _, ok := all["en"][m[1]]; !ok && !strings.HasSuffix(m[1], "_") && !regexp.MustCompile(`\.(js|css|key)$`).MatchString(m[1]) {
			t.Errorf("text %q is missing", m[1])
		}
	}
	made := regexp.MustCompile(`^(title|kind|system|state|sign|secret|reason|form|desk\.error|desk\.setting|desk\.done)[._]`) // keys put together from a value
	for key := range all["en"] {
		if !strings.Contains(s, `"`+key+`"`) && !made.MatchString(key) {
			t.Errorf("text %q is used nowhere", key)
		}
	}
	reasons := regexp.MustCompile(`refused(?:Field)?\((?:http\.\w+, )?"(\w+)"|look\([^"]+"(\w+)"\)|Reason: "(\w+)"|:\s+"(picture_\w+)"|reason (?::)?= "(\w+)"`)
	for _, m := range reasons.FindAllStringSubmatch(s, -1) {
		if key := "reason." + strings.Join(m[1:], ""); all["tr"][key] == "" {
			t.Errorf("text %q is missing", key)
		}
	}
	for _, sys := range systems {
		if all["tr"]["system."+sys] == "" {
			t.Errorf("system %q has no name", sys)
		}
	}
	// Nothing on a page can be left without its value.
	r := newRig(t, nil)
	for _, p := range []string{"/", "/tr/", "/privacy", "/tr/gizlilik", "/status", "/tr/status", "/x"} {
		if m := regexp.MustCompile(`\{\w+\}|ZgotmplZ|no value`).FindString(r.get(p).Body.String()); m != "" {
			t.Errorf("%s shows %s", p, m)
		}
	}
	want(t, r.get("/tr/gizlilik").Body.String(), "12 ay sonra", "90 gün sonra")
}
