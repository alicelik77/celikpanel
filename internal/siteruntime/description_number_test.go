package siteruntime

import (
	"strings"
	"testing"
)

// TestAPythonBuildsDescriptionNamesNoDomain (the R4b correction round, the
// security review's L1): systemd shows a unit's Description to anyone who
// lists the units, so the Python build's transient unit names itself by its
// unit (the app's number), as a program's unit does, never by the domain.
func TestAPythonBuildsDescriptionNamesNoDomain(t *testing.T) {
	args, err := BuildRunArgs(buildParams(t))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, arg := range args {
		if strings.HasPrefix(arg, "--description=") {
			found = arg == "--description=CelikPanel Python build (celikrtbuild-12)"
			if strings.Contains(arg, "example.com") {
				t.Errorf("%q names the domain", arg)
			}
		}
	}
	if !found {
		t.Errorf("no number-named description in %v", args)
	}
}
