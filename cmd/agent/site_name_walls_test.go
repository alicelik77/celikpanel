//go:build linux

package main

import (
	"errors"
	"os"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-053: a site's folder is <sites>/<domain>. The name reaches the Agent from
// the Panel's own row; every entry that turns a name into a path accepts it
// only when it is already canonical and refuses anything else, never
// repairing it. Each test below fails if its entry's check is removed or
// loosened to a repair.

// notCanonicalNames are names that must name no folder: upper case, a
// trailing dot, spaces, a climb, a slash, an address, empty, a staging-like
// name and a label with an underscore.
var notCanonicalNames = []string{
	"Example.test", "example.test.", " example.test", "../example.test", "example.test/x",
	"10.0.0.1", "", ".wordpress-stage-1", "shop_example.test", "localhost",
}

func TestCreateSiteRefusesANameThatIsNotCanonical(t *testing.T) {
	withLifecycleTestBuild(t)
	for _, name := range notCanonicalNames {
		req := validLifecycleCreateRequest(t)
		req.Domain = name
		fake := &fakeSiteLifecycle{failures: map[string]error{}}
		reply := &transport.CreateSiteResponse{}
		if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
			t.Fatal(err)
		}
		if reply.Success || len(fake.calls) != 0 {
			t.Fatalf("%q: reply %#v, calls %v: a name that is not canonical must be refused before anything is done", name, reply, fake.calls)
		}
	}
}

// The document root must be the one the request's own name derives; another
// site's folder (or a repaired spelling of this one) is refused.
func TestCreateSiteRefusesAnotherSitesDocumentRoot(t *testing.T) {
	withLifecycleTestBuild(t)
	other, _ := hostingpath.DocumentRoot("other.test")
	for _, root := range []string{other, "/var/www/celikpanel/sites/Example.test/public_html", "/var/www/celikpanel/sites/example.test/www"} {
		req := validLifecycleCreateRequest(t)
		req.DocumentRoot = root
		fake := &fakeSiteLifecycle{failures: map[string]error{}}
		reply := &transport.CreateSiteResponse{}
		if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
			t.Fatal(err)
		}
		if reply.Success || len(fake.calls) != 0 {
			t.Fatalf("%s: reply %#v, calls %v", root, reply, fake.calls)
		}
	}
}

// Wall 12: a domain deleted and added again meets the same folder; while the
// earlier site's folder is there nothing is made, and the answer is its own
// typed code (not the account's), naming the folder for the administrator.
func TestCreateSiteRefusesWhileTheFolderOfAnEarlierSiteIsThere(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{home: home, folderLeft: true, failures: map[string]error{}}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || reply.ErrorCode != transport.SiteFolderExists || reply.ErrorDetail != home {
		t.Fatalf("reply = %#v", reply)
	}
	for _, call := range fake.calls {
		if call != "path-exists" {
			t.Fatalf("something was done while the earlier folder is there: %v", fake.calls)
		}
	}
}

func TestDeleteSiteRefusesANameThatIsNotCanonical(t *testing.T) {
	withLifecycleTestBuild(t)
	for _, name := range notCanonicalNames {
		req := validLifecycleDeleteRequest(t)
		req.Domain = name
		req.SiteHome = ""
		fake := &fakeSiteLifecycle{failures: map[string]error{}}
		resp := &DeleteSiteResponse{}
		if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
			t.Fatal(err)
		}
		if resp.Success || resp.Error == "" || len(fake.calls) != 0 {
			t.Fatalf("%q: resp %#v, calls %v", name, resp, fake.calls)
		}
	}
}

// Wall 13: the folder measured is exactly the home the request's name
// derives; another site's home, a folder inside one, or a name that is not
// canonical is refused before anything is measured.
func TestSiteUsageMeasuresOnlyTheHomeItsNameDerives(t *testing.T) {
	home, _ := hostingpath.SiteHome("example.test")
	other, _ := hostingpath.SiteHome("other.test")
	cases := []transport.SiteUsageRequest{
		{Domain: "example.test", SiteHome: other, DiskOnly: true},
		{Domain: "example.test", SiteHome: home + "/public_html", DiskOnly: true},
		{Domain: "example.test", SiteHome: hostingpath.SitesRoot(), DiskOnly: true},
		{Domain: "example.test", SiteHome: "/var/www/celikpanel/subscriptions/1/sites/2", DiskOnly: true},
	}
	for _, name := range notCanonicalNames {
		cases = append(cases, transport.SiteUsageRequest{Domain: name, SiteHome: "/var/www/celikpanel/sites/" + name, DiskOnly: true})
	}
	for _, req := range cases {
		var resp SiteUsageResponse
		if err := (&Agent{}).SiteUsage(&req, &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Error != "site home outside the hosting base" || resp.DiskBytes != 0 {
			t.Fatalf("%+v: resp %+v", req, resp)
		}
	}
}

func TestCronTenantRefusesANameThatIsNotCanonical(t *testing.T) {
	for _, name := range notCanonicalNames {
		if _, err := cronTenantUser(transport.CronTenant{SubscriptionID: 7, DomainID: 11, Domain: name}); err == nil ||
			!strings.Contains(err.Error(), "refusing") {
			t.Fatalf("%q: err %v", name, err)
		}
	}
}

// Wall 10: the File manager opens nothing for a name that is not canonical.
func TestSiteFileRootRefusesANameThatIsNotCanonical(t *testing.T) {
	for _, name := range notCanonicalNames {
		var asked []string
		old := siteFileDocumentRoot
		siteFileDocumentRoot = func(domain string) (string, error) {
			asked = append(asked, domain)
			return old(domain)
		}
		fd, err := siteFileIdentity(7, 11, name)
		siteFileDocumentRoot = old
		if err == nil {
			_ = unix.Close(fd)
			t.Fatalf("%q was opened", name)
		}
		// The name went to the derivation unchanged (no repair before it),
		// and the derivation's refusal is the answer.
		if !errors.Is(err, os.ErrPermission) || len(asked) != 1 || asked[0] != name {
			t.Fatalf("%q: err %v, asked %q", name, err, asked)
		}
	}
}

// Wall 11: the import opens the home its name derives and nothing else; a
// name that is not canonical names no folder at all.
func TestImportHomeIsDerivedOnlyFromACanonicalName(t *testing.T) {
	for _, name := range notCanonicalNames {
		if home, err := cpmoveSiteHome(name); err == nil {
			t.Fatalf("%q named %q", name, home)
		}
	}
	home, err := cpmoveSiteHome("import.example.com")
	if err != nil || home != hostingpath.SitesRoot()+"/import.example.com" {
		t.Fatalf("home %q, err %v", home, err)
	}
}
