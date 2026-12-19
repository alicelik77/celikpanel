package main

import (
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/nodesite"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
)

// The probe link is a new entry in the sites' folder: every reader of that
// folder must refuse it as a site or ignore it (fix round 1, point 4).
func TestTheViewProbeIsNoSiteForAnyReaderOfTheSitesFolder(t *testing.T) {
	probe := filepath.Join(hostingpath.SitesRoot(), apacheLinkViewProbeName)
	if err := hostingpath.ValidSiteName(apacheLinkViewProbeName); err == nil {
		t.Fatal("ValidSiteName must refuse the probe's name")
	}
	if name, ok := hostingpath.SiteHomeName(probe); ok {
		t.Fatalf("SiteHomeName took the probe for site %q", name)
	}
	if hostingpath.IsSiteHome(probe) {
		t.Fatal("IsSiteHome took the probe for a site home")
	}
	if name, ok := hostingpath.WithinSiteHome(probe + "/x"); ok {
		t.Fatalf("WithinSiteHome took the probe for site %q", name)
	}
	if _, err := hostingpath.SiteHome(apacheLinkViewProbeName); err == nil {
		t.Fatal("SiteHome must refuse the probe's name")
	}
	if _, _, err := fileaccess.SplitLoginFolderPath(probe); err == nil {
		t.Fatal("file access logins must not take the probe for a site's folder")
	}
	if _, _, err := fileaccess.SplitLoginFolderPath(probe + "/public_html"); err == nil {
		t.Fatal("file access logins must not take a folder under the probe for a site's folder")
	}
	if err := nodesite.ValidAppDir(probe + "/public_html"); err == nil {
		t.Fatal("the Node helper must not take the probe for a site")
	}
	for _, dir := range []string{probe, probe + "/app", probe + "/public_html"} {
		if _, err := sandboxbind.PlanFor(dir, 1001); err == nil {
			t.Fatalf("the sandbox plan must refuse %s", dir)
		}
	}
	if siteStagingNameOf(apacheLinkViewProbeName, "7") {
		t.Fatal("the staging cleanup must not take the probe for a staging folder")
	}
}
