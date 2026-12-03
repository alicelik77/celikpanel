//go:build linux

package main

import (
	"context"
	"errors"
	"os"
	"os/user"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a second fix round (3 Dec 2026), M-3: a tool step never falls back to the
// earlier, unlimited runner by absence alone. The Panel sends its record of
// the site's form; when it says "own service" and the server holds neither
// that service's files nor CelikPanel's record of them, the step is refused
// as not started (the administrator's reason in the Agent's log). Without the
// Panel's record (an earlier Panel) the server alone decides, as before; a
// record of the shared form never takes a site's own service's tool step away.

const panelFormRefusalWords = "the panel records that the site's PHP runs in a service of its own"

func notStartedByThePanelsRecord(err error) bool {
	var refused *siteToolError
	return errors.As(err, &refused) && refused.Outcome == siteToolNotStarted && strings.Contains(refused.Detail, panelFormRefusalWords)
}

func TestACatalogueStepOfASiteRecordedInItsOwnServiceIsRefusedWhenTheServerHoldsNone(t *testing.T) {
	h := fakePerSitePHPHost(t) // no unit file, no configuration, an empty record
	catalog := newCatalogTestSite(t, "8.3")
	earlier, tool := 0, 0
	oldEarlier, oldTool := catalogRunAsSiteUser, catalogRunInToolStep
	t.Cleanup(func() { catalogRunAsSiteUser, catalogRunInToolStep = oldEarlier, oldTool })
	catalogRunAsSiteUser = func(context.Context, string, string, []string, []byte) (string, error) { earlier++; return "", nil }
	catalogRunInToolStep = func(context.Context, catalogSite, string, []string, []byte) (string, error) { tool++; return "", nil }

	identity := catalog.site
	identity.PHPForm = transport.SitePHPFormPerSite
	site, err := resolveCatalogSite("nextcloud", identity)
	if err != nil {
		t.Fatal(err)
	}
	_, refused := catalogRunStep(context.Background(), site, site.docRoot, []string{"true"}, nil)
	if !notStartedByThePanelsRecord(refused) || earlier+tool != 0 {
		t.Fatalf("own service recorded, nothing on the server: %v (earlier %d, tool %d)", refused, earlier, tool)
	}
	// The customer reads the existing "not started" words, never the reason.
	if refused.Error() != (&siteToolError{Outcome: siteToolNotStarted}).Error() {
		t.Fatalf("the customer's words changed: %q", refused.Error())
	}

	// An earlier Panel sends no record: the server alone decides, as before.
	identity.PHPForm = ""
	if site, err = resolveCatalogSite("nextcloud", identity); err != nil {
		t.Fatal(err)
	}
	if _, err := catalogRunStep(context.Background(), site, site.docRoot, []string{"true"}, nil); err != nil || earlier != 1 || tool != 0 {
		t.Fatalf("no record: %v (earlier %d, tool %d)", err, earlier, tool)
	}

	// The site's own service is on the server: its tool step, whatever the
	// record says (a record of the shared form never widens a step).
	if err := os.WriteFile(h.units+"/celikphp-21.service", []byte("[Service]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, form := range []string{transport.SitePHPFormPerSite, transport.SitePHPFormShared, ""} {
		identity.PHPForm = form
		if site, err = resolveCatalogSite("nextcloud", identity); err != nil {
			t.Fatal(err)
		}
		if _, err := catalogRunStep(context.Background(), site, site.docRoot, []string{"true"}, nil); err != nil {
			t.Fatalf("%q with the service there: %v", form, err)
		}
	}
	if earlier != 1 || tool != 3 {
		t.Fatalf("with the service there: earlier %d, tool %d", earlier, tool)
	}
}

// The WordPress runner keeps the decision its operation carried: refused,
// and neither runner is used.
func TestTheWordPressRunnerRefusesASiteRecordedInItsOwnServiceWhenTheServerHoldsNone(t *testing.T) {
	f := installFakeToolStep(t, false)
	home := toolStepHome(t)
	saved, savedStep := wordpressLookupAccount, wordpressRunInToolStep
	t.Cleanup(func() { wordpressLookupAccount, wordpressRunInToolStep = saved, savedStep })
	wordpressLookupAccount = func(name string) (*user.User, error) {
		return &user.User{Username: name, Uid: "1005", Gid: "1005", HomeDir: home}, nil
	}
	called := false
	wordpressRunInToolStep = func(context.Context, wordpressToolSite, string, []byte, string, []string) ([]byte, error) {
		called = true
		return nil, nil
	}
	site := transport.WordPressSite{SiteID: 12, SubscriptionID: 3, DomainID: 7, Domain: "shop.example.com",
		Username: "shop_example_com", PHPForm: transport.SitePHPFormPerSite}
	ctx := withSiteToolForms(context.Background(), site)
	_, err := wordpressRunAsSite(ctx, site, home+"/public_html", nil, "/usr/bin/true")
	if !notStartedByThePanelsRecord(err) || called || len(f.args) != 0 {
		t.Fatalf("%v (tool step %v, runs %d)", err, called, len(f.args))
	}
	if code, _ := classifyWordPressRunError(err); code != transport.WordPressCodeToolNotStarted {
		t.Fatalf("code %q", code)
	}
}

// The three WordPress entry points (the read, the update, the copy) decide
// with the Panel's record of each site: a site recorded in its own service
// whose service the server does not hold is refused as not started; the
// same request from an earlier Panel is decided as before.
func TestTheWordPressEntryPointsCarryThePanelsRecordOfTheSitesForm(t *testing.T) {
	fakePerSitePHPHost(t) // sites 12 and 13: nothing of an own service on the server
	oldDir, oldPresent, oldRun := wordpressToolsDir, wordpressCoreFilesPresent, wordpressRunAsSite
	t.Cleanup(func() { wordpressToolsDir, wordpressCoreFilesPresent, wordpressRunAsSite = oldDir, oldPresent, oldRun })
	wordpressToolsDir = t.TempDir()
	wordpressCoreFilesPresent = func(string) bool { return true }
	ran := 0
	// The runner's own first step (wordpress_site_linux.go): the decision
	// carried by the operation's context.
	wordpressRunAsSite = func(ctx context.Context, site transport.WordPressSite, _ string, _ []byte, _ string, _ ...string) ([]byte, error) {
		if err := siteToolFormRefusal(site.SiteID, siteToolFormOf(ctx, site.SiteID)); err != nil {
			return nil, err
		}
		ran++
		return nil, errors.New("ran")
	}
	source := transport.WordPressSite{SiteID: 12, SubscriptionID: 3, DomainID: 7, Domain: "shop.example.com",
		Username: services.SiteUsername("shop.example.com"), PHPVersion: "8.3"}
	target := transport.WordPressSite{SiteID: 13, SubscriptionID: 3, DomainID: 8, Domain: "copy.example.com",
		Username: services.SiteUsername("copy.example.com"), PHPVersion: "8.3"}
	agent := &Agent{}
	entries := map[string]func(source, target transport.WordPressSite) (code, detail string){
		"read": func(s, _ transport.WordPressSite) (string, string) {
			var resp transport.WordPressStatusResponse
			_ = agent.WordPressStatusV1(&transport.WordPressStatusRequest{Site: s}, &resp)
			return resp.Code, resp.Error
		},
		"update": func(s, _ transport.WordPressSite) (string, string) {
			var resp transport.WordPressUpdateResponse
			_ = agent.WordPressUpdateV1(&transport.WordPressUpdateRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit),
				OperationID: strings.Repeat("ab", 16), Kind: "plugin", Items: []string{"akismet"}, Site: s}, &resp)
			return resp.Code, resp.Error
		},
		"copy": func(s, d transport.WordPressSite) (string, string) {
			var resp transport.WordPressCloneResponse
			_ = agent.WordPressCloneV1(&transport.WordPressCloneRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit),
				OperationID: strings.Repeat("cd", 16), Source: s, Target: d, SourceDatabase: "shop_wp", TargetDatabase: "copy_wp",
				TargetDBUser: "copy_wp", TargetDBPass: "CopySecretValue123456"}, &resp)
			return resp.Code, resp.Error
		},
	}
	for name, entry := range entries {
		ran = 0
		recorded, recordedTarget := source, target
		recorded.PHPForm, recordedTarget.PHPForm = transport.SitePHPFormPerSite, transport.SitePHPFormPerSite
		if code, detail := entry(recorded, recordedTarget); code != transport.WordPressCodeToolNotStarted || ran != 0 {
			t.Fatalf("%s, own service recorded: code %q (%s), ran %d", name, code, detail, ran)
		}
		if code, detail := entry(source, target); code == transport.WordPressCodeToolNotStarted || ran != 1 {
			t.Fatalf("%s, no record (an earlier Panel): code %q (%s), ran %d", name, code, detail, ran)
		}
	}
}
