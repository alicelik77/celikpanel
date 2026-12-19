package sitecron

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestABetaTaskDiffersFromThisReleasesOnlyByTheLine (H1, 19 December 2026): a
// scheduled task's service as v0.1.0-beta.2 wrote it (testdata: ServiceText of
// the tag 2436d0b1c for r4bTaskUnit(true); beta.1's is the same text) differs
// from this release's only by its one InaccessiblePaths= line, so the render
// the task reconcile makes once after the update (render version 6) changes
// that line and nothing else.
func TestABetaTaskDiffersFromThisReleasesOnlyByTheLine(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "task-unit-beta2.service"))
	if err != nil {
		t.Fatal(err)
	}
	beta := string(raw)
	now, err := ServiceText(r4bTaskUnit(true))
	if err != nil {
		t.Fatal(err)
	}
	bl, nl := strings.Split(beta, "\n"), strings.Split(now, "\n")
	if len(bl) != len(nl) {
		t.Fatalf("%d lines against %d", len(bl), len(nl))
	}
	differ := 0
	for i := range bl {
		if bl[i] != nl[i] {
			differ++
			if !strings.HasPrefix(bl[i], "InaccessiblePaths=") || nl[i] != sitesandbox.SiteHiddenPathsLine() {
				t.Fatalf("line %d differs:\n%s\n%s", i+1, bl[i], nl[i])
			}
		}
	}
	if differ != 1 {
		t.Fatalf("%d lines differ", differ)
	}
}
