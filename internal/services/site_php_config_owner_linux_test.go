//go:build linux

package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fix round (a test the boundary review's result owes): a site's own PHP
// service's configuration is created root:<the site's group> 0640, so the
// site's master (the site's account) reads it and no other site's account
// does. The test runs as an ordinary account: it takes root's place
// (managedFileRoot) and records the owner and group the new file is given
// (chownManagedFile) instead of giving them. Without NewGroupID on the file,
// or without the group in the write, the file is given no group (it keeps
// the Agent's own, celikpanel) and the test fails.
func TestASitesOwnPHPConfigurationIsCreatedRootAndTheSitesGroup(t *testing.T) {
	perSiteFixtureHost(t)
	const siteGroup = 4242
	previousRoot, previousChown := managedFileRoot, chownManagedFile
	t.Cleanup(func() { managedFileRoot, chownManagedFile = previousRoot, previousChown })
	managedFileRoot = func() (int, bool) { return 0, true }
	var given [][2]int
	chownManagedFile = func(_ *os.File, uid, gid int) error {
		given = append(given, [2]int{uid, gid})
		return nil
	}

	file := PerSitePHPConfigFileForService(transport.SitePoolRequest{
		SiteID: 12, Username: "shop_example_com", PHPVersion: "8.4", Operation: transport.SitePoolOperationCreate,
	}, perSiteFixtureHome, siteGroup)
	file.Path = filepath.Join(t.TempDir(), "12.conf")
	result, err := ApplyManagedSiteFile(file, nil, nil)
	if err != nil || result.Outcome != transport.SiteFileOutcomeWritten {
		t.Fatalf("%+v %v", result, err)
	}
	if len(given) != 1 || given[0] != [2]int{0, siteGroup} {
		t.Fatalf("the new file was given %v, want root:%d once", given, siteGroup)
	}
	info, err := os.Lstat(file.Path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("mode %v (%v), want 0640", info.Mode().Perm(), err)
	}
}
