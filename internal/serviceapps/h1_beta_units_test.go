package serviceapps

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheSiteViewStepBringsABetaServiceAppToThisReleasesRender (H1, 19
// December 2026): a service app's unit as v0.1.0-beta.2 wrote it (testdata:
// RenderUnit of the tag 2436d0b1c with n8nParams; beta.1's is the same text),
// put through the site view step's form under its header and sealed again (as
// the step does: cmd/agent siteUnitSealedBody and siteUnitSeal), is byte for
// byte this release's unit; under the header only the one InaccessiblePaths=
// line differs.
func TestTheSiteViewStepBringsABetaServiceAppToThisReleasesRender(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "n8n-unit-beta2-252.service"))
	if err != nil {
		t.Fatal(err)
	}
	header, body, ok := strings.Cut(string(raw), "\n")
	if !ok || header != RenderHeader+BodyHash(body) {
		t.Fatal("the beta unit is not sealed")
	}
	now, err := RenderUnit(n8nParams(t))
	if err != nil {
		t.Fatal(err)
	}
	viewed, changed, err := sitesandbox.SiteViewForm(body)
	if err != nil || !changed || Seal(viewed) != now {
		t.Fatalf("changed %v err %v\n--- step\n%s\n--- now\n%s", changed, err, Seal(viewed), now)
	}
	_, nowBody, _ := strings.Cut(now, "\n")
	bl, nl := strings.Split(body, "\n"), strings.Split(nowBody, "\n")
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
