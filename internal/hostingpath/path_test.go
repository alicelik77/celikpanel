package hostingpath

import (
	"errors"
	"strings"
	"testing"
)

func TestSitePathsAreDerivedFromTheCanonicalDomainName(t *testing.T) {
	home, err := SiteHome("peptamino.net")
	if err != nil {
		t.Fatal(err)
	}
	if want := "/var/www/celikpanel/sites/peptamino.net"; home != want {
		t.Fatalf("home = %q, want %q", home, want)
	}
	if got := SitesRoot(); got != "/var/www/celikpanel/sites" {
		t.Fatalf("SitesRoot() = %q", got)
	}
	docroot, err := DocumentRoot("peptamino.net")
	if err != nil {
		t.Fatal(err)
	}
	if want := home + "/public_html"; docroot != want {
		t.Fatalf("docroot = %q, want %q", docroot, want)
	}
	challengeRoot, err := ACMEChallengeRoot(4, 13)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/var/lib/celikpanel-agent/acme-http-01/subscriptions/4/domains/13"; challengeRoot != want {
		t.Fatalf("challenge root = %q, want %q", challengeRoot, want)
	}
	if strings.HasPrefix(challengeRoot, home+"/") || strings.HasPrefix(home, challengeRoot+"/") {
		t.Fatalf("challenge root %q overlaps tenant home %q", challengeRoot, home)
	}
	panelChallengeRoot := PanelACMEChallengeRoot()
	if want := "/var/lib/celikpanel-agent/acme-http-01/panel"; panelChallengeRoot != want {
		t.Fatalf("panel challenge root = %q, want %q", panelChallengeRoot, want)
	}
	if strings.HasPrefix(panelChallengeRoot, home+"/") ||
		strings.HasPrefix(home, panelChallengeRoot+"/") {
		t.Fatalf("panel challenge root %q overlaps tenant home %q", panelChallengeRoot, home)
	}
	privateStateRoot := ServiceMutationStateRoot()
	if strings.HasPrefix(challengeRoot, privateStateRoot+"/") ||
		strings.HasPrefix(privateStateRoot, challengeRoot+"/") ||
		challengeRoot == privateStateRoot {
		t.Fatalf("challenge root %q overlaps private agent state %q", challengeRoot, privateStateRoot)
	}
	if want := "/var/lib/celikpanel-agent-private"; privateStateRoot != want {
		t.Fatalf("private agent state = %q, want %q", privateStateRoot, want)
	}
}

// A name becomes a path only when it already is its own canonical form: the
// builder refuses with the typed error and never repairs the name.
func TestSitePathsRefuseANameThatIsNotCanonical(t *testing.T) {
	for _, name := range []string{
		"", "Peptamino.net", "peptamino.net.", " peptamino.net", "peptamino.net ",
		"peptamino", "../etc", "a/b.net", ".wordpress-stage-1-x", "-a.net", "a..net",
		"127.0.0.1", "a_b.net", "peptamino.net/public_html", "sites", "xn--bcher-kva.example\n",
		strings.Repeat("a", 64) + ".net",
	} {
		if _, err := SiteHome(name); !errors.Is(err, ErrSiteName) {
			t.Fatalf("SiteHome(%q) err = %v, want ErrSiteName", name, err)
		}
		if _, err := DocumentRoot(name); !errors.Is(err, ErrSiteName) {
			t.Fatalf("DocumentRoot(%q) err = %v, want ErrSiteName", name, err)
		}
		if err := ValidSiteName(name); !errors.Is(err, ErrSiteName) {
			t.Fatalf("ValidSiteName(%q) err = %v, want ErrSiteName", name, err)
		}
	}
	if err := ValidSiteName("xn--bcher-kva.example"); err != nil {
		t.Fatalf("an ASCII international name was refused: %v", err)
	}
}

func TestValidateDocumentRootRejectsSiblingAndNginxText(t *testing.T) {
	cases := []string{
		"/var/www/celikpanel/sites/other.net/public_html",
		"/var/www/celikpanel/sites/peptamino.net/public_html/../other",
		"/var/www/celikpanel/sites/peptamino.net/public_html; return 200",
		"/var/www/celikpanel/sites/Peptamino.net/public_html",
		"/var/www/celikpanel/sites/peptamino.net",
		"/var/www/celikpanel/subscriptions/4/sites/13/public_html",
	}
	for _, candidate := range cases {
		if err := ValidateDocumentRoot(candidate, "peptamino.net"); err == nil {
			t.Fatalf("ValidateDocumentRoot(%q) succeeded", candidate)
		}
	}
	if err := ValidateDocumentRoot(
		"/var/www/celikpanel/sites/peptamino.net/public_html", "peptamino.net",
	); err != nil {
		t.Fatalf("canonical document root rejected: %v", err)
	}
	// A candidate built from a name that is not canonical never matches.
	if err := ValidateDocumentRoot(
		"/var/www/celikpanel/sites/Peptamino.net/public_html", "Peptamino.net",
	); !errors.Is(err, ErrSiteName) {
		t.Fatalf("a non-canonical name was accepted: %v", err)
	}
}

func TestValidateACMEChallengeRootRejectsTenantAndSiblingPaths(t *testing.T) {
	for _, candidate := range []string{
		"/var/www/celikpanel/sites/peptamino.net/public_html",
		"/var/lib/celikpanel-agent/acme-http-01/subscriptions/4/domains/12",
		"/var/lib/celikpanel-agent/acme-http-01/subscriptions/4/domains/13/../12",
		"/var/lib/celikpanel-agent/acme-http-01/subscriptions/4/domains/13; return 200",
	} {
		if err := ValidateACMEChallengeRoot(candidate, 4, 13); err == nil {
			t.Fatalf("ValidateACMEChallengeRoot(%q) succeeded", candidate)
		}
	}
	if err := ValidateACMEChallengeRoot(
		"/var/lib/celikpanel-agent/acme-http-01/subscriptions/4/domains/13", 4, 13,
	); err != nil {
		t.Fatalf("canonical challenge root rejected: %v", err)
	}
}

func TestChallengeRootsRejectNonPositiveIdentities(t *testing.T) {
	for _, ids := range [][2]int{{0, 1}, {1, 0}, {-1, 1}, {1, -1}} {
		if _, err := ACMEChallengeRoot(ids[0], ids[1]); err == nil {
			t.Fatalf("ACMEChallengeRoot(%d, %d) succeeded", ids[0], ids[1])
		}
	}
}
