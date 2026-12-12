//go:build celikpanel_dbmanager_carried

package dbmanagerpin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/dbmanagerrelease"
)

// A carrying build answers the pin's own values (go test -tags
// celikpanel_dbmanager_carried after deploy/dbmanager/carry place).
func TestCurrentInACarryingBuildIsThePin(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "deploy", "dbmanager", "PIN"))
	if err != nil {
		t.Fatal(err)
	}
	pin, err := dbmanagerrelease.ParsePin(raw)
	if err != nil {
		t.Fatal(err)
	}
	c, ok := Current()
	want := Carried{ProgramSHA256: pin.ProgramSHA256, MemoryMaxMiB: pin.MemoryMaxMiB, LargeAnswers: pin.LargeAnswers}
	if !ok || c != want || carriedVersion != pin.Version {
		t.Fatalf("carrying build answered %+v, %t (version %s); the pin says %+v (version %s)", c, ok, carriedVersion, want, pin.Version)
	}
}
