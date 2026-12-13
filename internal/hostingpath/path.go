// Package hostingpath owns the filesystem layout shared by the unprivileged
// panel and the root agent.
//
// A site's home is named after its domain: /var/www/celikpanel/sites/<domain>.
// The name is the canonical, unique, never-renamed domain name that the Panel
// reads from its OWN database row for the domain id that passed the request's
// ownership check; it is never taken from the text of a request. The Agent
// accepts a name only when it already equals its own canonical form
// (hostname.CanonicalFQDN(x) == x) and refuses anything else; it never
// repairs a name (D-053).
//
// Bir sitenin ev dizini alan adıyla adlandırılır. Ad, Panel'in isteğin
// sahiplik denetiminden geçen alan kimliği için KENDİ veritabanı satırından
// okuduğu kanonik, tekil ve hiç yeniden adlandırılmayan alan adıdır; asla bir
// isteğin metninden alınmaz. Agent yalnız kendi kanonik biçimine zaten eşit
// olan adı kabul eder, ötekini reddeder; bir adı asla düzeltmez.
package hostingpath

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostname"
)

const (
	sitesRoot                = hostingBase + "/sites"
	acmeChallengeBaseRoot    = "/var/lib/celikpanel-agent/acme-http-01"
	serviceMutationStateRoot = "/var/lib/celikpanel-agent-private"
)

// ErrSiteName is the typed refusal for a name that cannot name a site's
// folder: it is not a valid domain name, or it is not already in its
// canonical form. Nothing is repaired.
// ErrSiteName, bir sitenin klasörünü adlandıramayan ad için türlü rettir.
var ErrSiteName = errors.New("the domain name cannot name a site's folder")

// ServiceMutationStateRoot returns the root-only state directory used by privileged service mutations.
// ServiceMutationStateRoot, ayrıcalıklı servis işlemlerinin kullandığı yalnızca root erişimli durum dizinini döndürür.
func ServiceMutationStateRoot() string {
	return serviceMutationStateRoot
}

// SitesRoot returns the one folder every site home lives in (root:root 0711).
// Callers use it to prove that an account named in a request is a tenant site
// account and not a system or administrative one, before acting as root on its
// behalf.
// SitesRoot, her site ev dizininin içinde durduğu tek klasörü döndürür.
func SitesRoot() string {
	return sitesRoot
}

// ValidSiteName accepts a domain name only when it is valid and already
// canonical; anything else is ErrSiteName. It never returns a repaired name.
// ValidSiteName bir alan adını yalnız geçerli ve zaten kanonik olduğunda kabul
// eder; aksi ErrSiteName'dir. Düzeltilmiş bir ad asla döndürmez.
func ValidSiteName(name string) error {
	canonical, err := hostname.CanonicalFQDN(name)
	if err != nil || canonical != name {
		return fmt.Errorf("%w: %q", ErrSiteName, name)
	}
	return nil
}

// IsSiteHome reports whether a path is exactly a site home:
// <sites root>/<valid canonical domain>, and nothing else (not the sites root,
// not a folder inside a home, not a staging folder). The path is cleaned
// lexically first, as an account's passwd home is compared.
// IsSiteHome, bir yolun tam olarak bir site ev dizini olup olmadığını bildirir.
func IsSiteHome(home string) bool {
	_, ok := SiteHomeName(home)
	return ok
}

// InSitesTree reports whether an account's home lies anywhere below the sites
// root (the root itself excluded), whatever the folder's name. It is the test
// the side-door closures and the site-account classification use to say "an
// account that runs website code": as broad as the earlier test over the
// numbered tree (everything below its root), so no account a closure caught
// before escapes it now. The path is cleaned lexically first.
// InSitesTree, bir hesabın ev dizininin site kökünün altında herhangi bir
// yerde olup olmadığını bildirir; kapanan yan kapılar bu geniş sınamayı
// kullanır, böylece önce yakalanan hiçbir hesap şimdi kaçmaz.
func InSitesTree(home string) bool {
	if home == "" || !path.IsAbs(home) {
		return false
	}
	rest, ok := strings.CutPrefix(path.Clean(home), sitesRoot+"/")
	return ok && rest != ""
}

// SiteHomeName returns the domain whose home the path is, when the path is
// exactly a site home.
// SiteHomeName, yol tam bir site ev dizini olduğunda onun alan adını döndürür.
func SiteHomeName(home string) (string, bool) {
	if home == "" || !path.IsAbs(home) {
		return "", false
	}
	rest, ok := strings.CutPrefix(path.Clean(home), sitesRoot+"/")
	if !ok || strings.Contains(rest, "/") || ValidSiteName(rest) != nil {
		return "", false
	}
	return rest, true
}

// WithinSiteHome reports whether a path is a site home or lies below one, and
// returns that home's domain. The path must already be clean and absolute:
// it is a containment test for folders the Agent derived itself, not a
// permission check.
// WithinSiteHome, bir yolun bir site ev dizini ya da onun altında olup
// olmadığını bildirir ve o ev dizininin alan adını döndürür.
func WithinSiteHome(p string) (string, bool) {
	if p == "" || !path.IsAbs(p) || path.Clean(p) != p {
		return "", false
	}
	rest, ok := strings.CutPrefix(p, sitesRoot+"/")
	if !ok {
		return "", false
	}
	name, _, _ := strings.Cut(rest, "/")
	if ValidSiteName(name) != nil {
		return "", false
	}
	return name, true
}

// SiteHome returns a site's home from its canonical domain name.
// SiteHome, bir sitenin ev dizinini kanonik alan adından döndürür.
func SiteHome(domain string) (string, error) {
	if err := ValidSiteName(domain); err != nil {
		return "", err
	}
	return sitesRoot + "/" + domain, nil
}

// DocumentRoot returns the document root a site is created with.
// DocumentRoot, bir sitenin oluşturulduğu belge kökünü döndürür.
func DocumentRoot(domain string) (string, error) {
	home, err := SiteHome(domain)
	if err != nil {
		return "", err
	}
	return home + "/public_html", nil
}

// ValidateDocumentRoot binds a stored or sent document root to the site's
// identity: it must be exactly the document root derived from the name.
// ValidateDocumentRoot, saklanan ya da gönderilen bir belge kökünü sitenin
// kimliğine bağlar.
func ValidateDocumentRoot(candidate, domain string) error {
	expected, err := DocumentRoot(domain)
	if err != nil {
		return err
	}
	if candidate != expected {
		return fmt.Errorf("document root must be %s", expected)
	}
	return nil
}

// ACMEChallengeRoot returns the root-owned HTTP-01 webroot for one immutable
// subscription/domain identity. It deliberately lives outside every tenant
// home: certbot runs as root and must never write challenge files into
// tenant-owned public_html.
func ACMEChallengeRoot(subscriptionID, domainID int) (string, error) {
	if subscriptionID <= 0 || domainID <= 0 {
		return "", fmt.Errorf("subscription and domain IDs must be positive")
	}
	return path.Join(
		acmeChallengeBaseRoot,
		"subscriptions",
		fmt.Sprintf("%d", subscriptionID),
		"domains",
		fmt.Sprintf("%d", domainID),
	), nil
}

// PanelACMEChallengeRoot returns the fixed, root-owned HTTP-01 webroot used
// for the panel hostname. It is deliberately outside tenant document roots
// and has no user-controlled path component.
func PanelACMEChallengeRoot() string {
	return path.Join(acmeChallengeBaseRoot, "panel")
}

func ValidateACMEChallengeRoot(candidate string, subscriptionID, domainID int) error {
	expected, err := ACMEChallengeRoot(subscriptionID, domainID)
	if err != nil {
		return err
	}
	if candidate != expected {
		return fmt.Errorf("ACME challenge root must be %s", expected)
	}
	return nil
}
