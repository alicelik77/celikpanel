package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheSiteViewStepBringsABetaPHPServiceToThisReleasesRender (H1, 19
// December 2026): a site's own PHP service's unit as v0.1.0-beta.2 wrote it
// (testdata: RenderPerSitePHPUnit of the tag 2436d0b1c for the fixture site;
// beta.1's is the same text), put through the site view step's form, is byte
// for byte this release's unit; only the one InaccessiblePaths= line differs.
func TestTheSiteViewStepBringsABetaPHPServiceToThisReleasesRender(t *testing.T) {
	perSiteFixtureHost(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "php-unit-beta2-257.service"))
	if err != nil {
		t.Fatal(err)
	}
	beta := string(raw)
	now, err := RenderPerSitePHPUnit(perSiteFixtureService())
	if err != nil {
		t.Fatal(err)
	}
	if now != perSiteFixtureUnit {
		t.Fatal("the render is not the pinned fixture")
	}
	viewed, changed, err := sitesandbox.SiteViewForm(beta)
	if err != nil || !changed || viewed != now {
		t.Fatalf("changed %v err %v\n--- step\n%s\n--- now\n%s", changed, err, viewed, now)
	}
	bl, nl := strings.Split(beta, "\n"), strings.Split(now, "\n")
	differ := 0
	for i := range bl {
		if i < len(nl) && bl[i] != nl[i] {
			differ++
		}
	}
	if len(bl) != len(nl) || differ != 1 || !strings.Contains(now, "\n"+sitesandbox.SiteHiddenPathsLine()+"\n") {
		t.Fatalf("%d lines differ", differ)
	}
}
