package nodesite

import (
	"strings"
	"testing"
)

// TestATransientStepsDescriptionNamesTheSiteByNumber (the R4b correction
// round, the security review's L1): systemd shows a unit's Description to
// anyone who lists the units, so the Git deploy's and the Node.js install's
// transient units name the site by its number, never by its domain, as every
// unit of a site does since R4b.
func TestATransientStepsDescriptionNamesTheSiteByNumber(t *testing.T) {
	caps := systems[3].caps
	git, err := GitDeployRunArgs(GitDeployParams{SiteID: 12, Domain: "shop.example.com", User: "shop_example_com", Group: "shop_example_com",
		AppDir: docRoot, RepoURL: "https://github.com/acme/site.git", Branch: "main", Caps: caps})
	if err != nil {
		t.Fatal(err)
	}
	install, err := InstallRunArgs(InstallParams{SiteID: 12, Domain: "shop.example.com", User: "shop_example_com", Group: "shop_example_com",
		AppDir: docRoot, NodeVersion: "22.11.0", Caps: caps})
	if err != nil {
		t.Fatal(err)
	}
	for want, args := range map[string][]string{
		"--description=CelikPanel Git deploy of site 12":      git,
		"--description=CelikPanel Node.js install of site 12": install,
	} {
		found := false
		for _, arg := range args {
			if strings.HasPrefix(arg, "--description=") {
				found = arg == want
				if strings.Contains(arg, "example.com") {
					t.Errorf("%q names the domain", arg)
				}
			}
		}
		if !found {
			t.Errorf("no %q in %v", want, args)
		}
	}
}
