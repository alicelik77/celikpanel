//go:build !celikpanel_dbmanager_carried

package dbmanagerpin

import "testing"

// A build without the release's carrying step carries no program (make
// build, go test, a source install): the Agent refuses DBM_NOT_CARRIED.
func TestCurrentWithoutTheCarryingBuildIsNone(t *testing.T) {
	if c, ok := Current(); ok || c != (Carried{}) {
		t.Fatalf("a build without the carried release answered %+v, %t", c, ok)
	}
}
