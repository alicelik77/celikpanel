package hostingpath

import "testing"

// IsSiteHome is used before the agent acts as root on an account's behalf, so
// a false positive is a privilege boundary failure, not a cosmetic one; a
// false negative silently reopens the at, cron, linger and user-manager
// closures for a website account.
func TestIsSiteHomeAcceptsExactlyASiteHome(t *testing.T) {
	tests := []struct {
		name string
		home string
		want bool
	}{
		{name: "a real site home", home: "/var/www/celikpanel/sites/peptamino.net", want: true},
		{name: "an international name in its ASCII form", home: "/var/www/celikpanel/sites/xn--bcher-kva.example", want: true},
		{name: "an uncleaned path that names a home", home: "/var/www/celikpanel/sites/../sites/peptamino.net", want: true},
		{name: "a trailing slash", home: "/var/www/celikpanel/sites/peptamino.net/", want: true},

		{name: "empty", home: "", want: false},
		{name: "the sites root itself is not a home", home: "/var/www/celikpanel/sites", want: false},
		{name: "a folder inside a home", home: "/var/www/celikpanel/sites/peptamino.net/public_html", want: false},
		{name: "the WordPress staging folder", home: "/var/www/celikpanel/sites/.wordpress-stage-7-x", want: false},
		{name: "a name that is not canonical", home: "/var/www/celikpanel/sites/Peptamino.net", want: false},
		{name: "a name without a dot", home: "/var/www/celikpanel/sites/access", want: false},
		{name: "an IP address", home: "/var/www/celikpanel/sites/10.0.0.1", want: false},
		{name: "the hosting base", home: "/var/www/celikpanel", want: false},
		{name: "the access roots", home: "/var/www/celikpanel/access/peptamino_net", want: false},
		{name: "the earlier numbered home", home: "/var/www/celikpanel/subscriptions/4/sites/9", want: false},
		{name: "the earlier subscription folder", home: "/var/www/celikpanel/subscriptions/4", want: false},
		{name: "root's home", home: "/root", want: false},
		{name: "a system account home", home: "/var/www", want: false},
		{name: "a sibling that merely shares the prefix", home: "/var/www/celikpanel/sites-evil/a.net", want: false},
		{name: "escapes through a parent reference", home: "/var/www/celikpanel/sites/../../../root.net", want: false},
		{name: "relative paths are never a proven home", home: "sites/peptamino.net", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsSiteHome(test.home); got != test.want {
				t.Fatalf("IsSiteHome(%q) = %v, want %v", test.home, got, test.want)
			}
		})
	}
}

func TestWithinSiteHomeNamesTheHomeOfAContainedFolder(t *testing.T) {
	for _, p := range []string{
		"/var/www/celikpanel/sites/peptamino.net",
		"/var/www/celikpanel/sites/peptamino.net/app",
		"/var/www/celikpanel/sites/peptamino.net/apps/shop",
	} {
		if name, ok := WithinSiteHome(p); !ok || name != "peptamino.net" {
			t.Fatalf("WithinSiteHome(%q) = %q, %v", p, name, ok)
		}
	}
	for _, p := range []string{
		"", "/var/www/celikpanel/sites", "/var/www/celikpanel/sites/",
		"/var/www/celikpanel/sites/peptamino.net/", "/var/www/celikpanel/sites/peptamino.net/../other.net",
		"/var/www/celikpanel/sites/.wordpress-stage-1-x/public_html", "/var/www/celikpanel/sites/Peptamino.net/app",
		"/var/www/celikpanel/subscriptions/4/sites/9/app", "var/www/celikpanel/sites/peptamino.net",
		"/var/www/celikpanel/access/x/peptamino.net",
	} {
		if name, ok := WithinSiteHome(p); ok {
			t.Fatalf("WithinSiteHome(%q) = %q, true", p, name)
		}
	}
}

// SitesRoot is the parent every derived site home agrees with; if the two
// ever drift, containment checks silently stop containing.
func TestSitesRootIsTheParentOfEveryDerivedSiteHome(t *testing.T) {
	home, err := SiteHome("peptamino.net")
	if err != nil {
		t.Fatal(err)
	}
	if !IsSiteHome(home) {
		t.Fatalf("SiteHome = %q is not recognised as a site home", home)
	}
	if name, ok := SiteHomeName(home); !ok || name != "peptamino.net" {
		t.Fatalf("SiteHomeName(%q) = %q, %v", home, name, ok)
	}
	if got := SitesRoot(); got != HostingBase()+"/sites" {
		t.Fatalf("SitesRoot() = %q", got)
	}
}
