package main

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.157 thirteenth fix round (the lab's fourth attempt, Run B, B-H1): a
// unit file at a site's number that runs as another account and binds
// another home is another site's (a panel database restored beside the units
// of sites made after its backup). A deletion, a creation's undo and a type
// changed away from PHP leave it, its service, its configuration, its
// drop-ins, its records and its socket folder as they are (D-022: a hosted
// workload is never stopped; D-025: an undo takes back only what its
// operation made). Without the change the removal ran `systemctl disable
// --now` on it and removed its unit file.

const (
	otherSiteAccount = "other_example_com"
	otherSiteHome    = "/var/www/celikpanel/subscriptions/3/sites/9"
)

// anotherSitesServiceAt writes, at siteID, the genuine service of another
// site (another account, another home) with everything the removal could
// touch beside it: an owner's drop-in folder, a pending file, the owner-links
// record and the socket folder with a file in it.
func anotherSitesServiceAt(t *testing.T, siteID int) {
	t.Helper()
	req := perSitePHPFixtureRequest()
	req.SiteID, req.Slice.SiteID = siteID, siteID
	req.Username, req.Home = otherSiteAccount, otherSiteHome
	if err := writePerSitePHPService(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	addAnotherSitesSurroundings(t, siteID)
}

func addAnotherSitesSurroundings(t *testing.T, siteID int) {
	t.Helper()
	unitFile := perSitePHPUnitFile(siteID)
	for _, file := range [][2]string{
		{unitFile + ".d/owner.conf", "[Service]\nNice=5\n"},
		{unitFile + services.SiteFilePendingSuffix, "pending text\n"},
		{perSitePHPOwnerLinksPath(siteID), `{"unit":"x","folders":["multi-user.target.wants"]}`},
		{filepath.Join(perSitePHPRuntimeRoot, strconv.Itoa(siteID), "fpm", "php.sock"), "a socket stands here\n"},
	} {
		if err := os.MkdirAll(filepath.Dir(file[0]), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file[0], []byte(file[1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// perSitePHPTree is every entry under the fake host's folders and the
// ledger's folder: its mode and, for a file, its bytes.
func perSitePHPTree(t *testing.T, h *perSitePHPHost) map[string]string {
	t.Helper()
	tree := map[string]string{}
	for _, root := range []string{h.units, h.configs, h.runtime, filepath.Dir(sandboxLedgerPath)} {
		err := filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := os.Lstat(path)
			if err != nil {
				return err
			}
			entry := info.Mode().String()
			if info.Mode().IsRegular() {
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				entry += " " + string(body)
			}
			tree[path] = entry
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return tree
}

func TestTheRemovalLeavesAnotherSitesUnitAtTheNumberAsItIs(t *testing.T) {
	for _, c := range []struct {
		name   string
		active string
		plant  func(t *testing.T, h *perSitePHPHost)
	}{
		{"another account and home, not running", "inactive", func(t *testing.T, _ *perSitePHPHost) { anotherSitesServiceAt(t, 12) }},
		{"another account and home, running", "active", func(t *testing.T, _ *perSitePHPHost) { anotherSitesServiceAt(t, 12) }},
		// The lab's form: a byte copy of another number's unit (its BindPaths=
		// names that number's bind source, so no home is read at this number).
		{"a byte copy of another number's unit", "inactive", func(t *testing.T, h *perSitePHPHost) {
			anotherSitesServiceAt(t, 14)
			for from, to := range map[string]string{perSitePHPUnitFile(14): h.unitFile(), services.PerSitePHPConfigPath(14): h.configFile()} {
				body, err := os.ReadFile(from)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(to, body, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			addAnotherSitesSurroundings(t, 12)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			c.plant(t, h)
			h.active = c.active
			h.calls = nil
			before := perSitePHPTree(t, h)
			if len(readSandboxLedger()) == 0 {
				t.Fatal("the fixture wrote no ledger row")
			}
			logged := captureAgentLog(t)
			req := perSitePHPFixtureRequest()
			aside, err := removePerSitePHPService(12, req.Username, req.Home)
			if err != nil || len(aside) != 0 {
				t.Fatalf("removal: aside %q, error %v", aside, err)
			}
			if len(h.calls) != 0 {
				t.Fatalf("systemctl was called on another site's unit: %q", h.calls)
			}
			if after := perSitePHPTree(t, h); !reflect.DeepEqual(after, before) {
				t.Fatalf("something was changed:\nbefore %q\nafter  %q", before, after)
			}
			line := logged.String()
			if !strings.Contains(line, "site 12: the unit file "+h.unitFile()+" runs as "+otherSiteAccount) ||
				!strings.Contains(line, "not this site's account shop_example_com and home "+req.Home+": it belongs to another site and was left as it is") {
				t.Fatalf("log: %q", line)
			}
		})
	}
}

// A unit that names this site's account or this site's home (either one) is
// the site's: it is removed as before.
func TestTheRemovalStillRemovesAUnitNamingThisAccountOrThisHome(t *testing.T) {
	req := perSitePHPFixtureRequest()
	for name, who := range map[string][2]string{
		"this account, another home": {req.Username, otherSiteHome},
		"another account, this home": {otherSiteAccount, req.Home},
	} {
		t.Run(name, func(t *testing.T) {
			h := fakePerSitePHPHost(t)
			if err := writePerSitePHPService(context.Background(), req); err != nil {
				t.Fatal(err)
			}
			h.calls = nil
			if aside, err := removePerSitePHPService(12, who[0], who[1]); err != nil || len(aside) != 0 {
				t.Fatalf("remove: %q %v", aside, err)
			}
			want := []string{"disable --now celikphp-12.service", "daemon-reload", "reset-failed celikphp-12.service"}
			if !reflect.DeepEqual(h.calls, want) {
				t.Fatalf("calls:\n got %q\nwant %q", h.calls, want)
			}
			for _, path := range []string{h.unitFile(), h.configFile()} {
				if _, err := os.Lstat(path); err == nil {
					t.Errorf("%s is left", path)
				}
			}
		})
	}
}

// An empty account or home while a unit file is there is refused before
// anything changes, directly and through RemoveSitePHPServiceV1; with neither
// file there the removal answers as before (no systemctl call).
func TestTheRemovalRefusesAnEmptyAccountOrHomeWhileAUnitFileIsThere(t *testing.T) {
	h := fakePerSitePHPHost(t)
	if aside, err := removePerSitePHPService(12, "", ""); err != nil || aside != nil || len(h.calls) != 0 {
		t.Fatalf("no files: %q %v %q", aside, err, h.calls)
	}
	req := perSitePHPFixtureRequest()
	if err := writePerSitePHPService(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	before := perSitePHPTree(t, h)
	for _, who := range [][2]string{{"", req.Home}, {req.Username, ""}, {" ", " "}} {
		if _, err := removePerSitePHPService(12, who[0], who[1]); err == nil ||
			err.Error() != "the site's account and home are required to remove its own PHP service; nothing was changed" {
			t.Fatalf("%q: error %v", who, err)
		}
	}
	var resp transport.RemoveSitePHPServiceResponse
	if err := (&Agent{}).RemoveSitePHPServiceV1(&transport.RemoveSitePHPServiceRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit), SiteID: 12}, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Removed || !strings.Contains(resp.Error, "the site's account and home are required") {
		t.Fatalf("RemoveSitePHPServiceV1 without the account and home: %+v", resp)
	}
	if len(h.calls) != 0 {
		t.Fatalf("systemctl was called: %q", h.calls)
	}
	if after := perSitePHPTree(t, h); !reflect.DeepEqual(after, before) {
		t.Fatal("something was changed by a refused removal")
	}
}

// Through the deletion's step and the creation's undo: the removal is given
// the account and the home the request names, and another site's unit at the
// number is left as it is while the deletion goes on with what is the site's.
func TestADeletionAndACreationsUndoLeaveAnotherSitesUnitAtTheNumber(t *testing.T) {
	for _, way := range []string{"deletion", "creation's undo"} {
		t.Run(way, func(t *testing.T) {
			l := newPerSitePHPLifecycle(t)
			l.fake.userExists = true
			h := fakePerSitePHPHost(t)
			anotherSitesServiceAt(t, 13)
			h.active = "active"
			h.calls = nil
			before := perSitePHPTree(t, h)
			l.remove = removePerSitePHPService
			create := validLifecycleCreateRequest(t)
			switch way {
			case "deletion":
				req := validLifecycleDeleteRequest(t)
				resp := &DeleteSiteResponse{}
				if err := l.agent.DeleteSite(&req, resp); err != nil || !resp.Success {
					t.Fatalf("%v %+v", err, resp)
				}
				if callIndex(l.fake.calls, "delete-user") < 0 {
					t.Fatalf("the deletion did not go on with the site's account: %v", l.fake.calls)
				}
			default:
				if failures := rollbackCreateSite(*l.agent.siteOps, create, l.fake.home, false, false, false, true); len(failures) != 0 {
					t.Fatalf("failures %+v", failures)
				}
			}
			if want := []string{create.Username + " " + l.fake.home}; !reflect.DeepEqual(l.removed, want) {
				t.Fatalf("the removal was given %q, want %q", l.removed, want)
			}
			for _, call := range h.calls {
				if strings.Contains(call, "celikphp-13") {
					t.Fatalf("systemctl was called on another site's unit: %q", h.calls)
				}
			}
			if after := perSitePHPTree(t, h); !reflect.DeepEqual(after, before) {
				t.Fatal("another site's unit, configuration or records were changed")
			}
		})
	}
}
