package siteruntime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheSiteViewStepBringsBetaUnitsToThisReleasesRender (H1, 19 December
// 2026): an uploaded program's and a Python app's unit as v0.1.0-beta.2 wrote
// them (testdata: RenderUnit of the tag 2436d0b1c with these parameters;
// beta.1's is the same text), put through the site view step's form, is byte
// for byte this release's unit: only the one InaccessiblePaths= line changed,
// to the list with Apache's and Exim's folders.
func TestTheSiteViewStepBringsBetaUnitsToThisReleasesRender(t *testing.T) {
	p := params(t)
	python := p
	python.Kind, python.Entry, python.Args = KindPython, "main:app", nil
	python.Python = &PythonUnit{Venv: 1, Settings: PythonSettings{Server: "wsgi", Callable: "main:app", Workers: 1}}
	for name, params := range map[string]UnitParams{"program-unit-beta2-257.service": p, "python-unit-beta2-257.service": python} {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		beta := string(raw)
		now, err := RenderUnit(params)
		if err != nil {
			t.Fatal(err)
		}
		viewed, changed, err := sitesandbox.SiteViewForm(beta)
		if err != nil || !changed {
			t.Fatalf("%s: the step does not take beta's unit: %v %v", name, changed, err)
		}
		if viewed != now {
			t.Fatalf("%s: the step's result is not this release's unit\n--- step\n%s\n--- now\n%s", name, viewed, now)
		}
		if strings.Count(beta, "\nInaccessiblePaths=") != 1 || strings.Count(now, "\n"+sitesandbox.SiteHiddenPathsLine()+"\n") != 1 {
			t.Fatalf("%s: not one hidden-paths line", name)
		}
		betaLines, nowLines := strings.Split(beta, "\n"), strings.Split(now, "\n")
		differ := 0
		for i := range betaLines {
			if i < len(nowLines) && betaLines[i] != nowLines[i] {
				differ++
			}
		}
		if len(betaLines) != len(nowLines) || differ != 1 {
			t.Fatalf("%s: %d lines differ (%d against %d lines)", name, differ, len(betaLines), len(nowLines))
		}
	}
}
