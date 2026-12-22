package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// This program is no part of the panel: no other package can import it, and the release archive does not
// carry it. The archive is what the Makefile's dist-assemble copies, one named source after the other.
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
	// Go refuses to import a "package main", so being one is the proof that nothing imports this program.
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if data, err := os.ReadFile(f); err != nil || !regexp.MustCompile(`(?m)^package main$`).Match(data) {
			t.Errorf("%s is not of package main (%v)", f, err)
		}
	}
	if len(files) < 10 {
		t.Fatal(files)
	}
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
