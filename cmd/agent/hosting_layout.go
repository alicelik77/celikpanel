package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"

	"github.com/alicelik/celikpanel/internal/hostingpath"
)

// The on-disk permission model for hosted sites (the Plesk psaserv/psacln
// idea): every site runs and owns its files as its own Linux user, the web
// server reaches the files through group membership, and other site users
// are locked out. Explicit chmods — the agent runs under UMask=0027, so
// MkdirAll modes alone are not what lands on disk.
//
// Barındırılan sitelerin diskteki izin modeli (Plesk'in psaserv/psacln
// fikri): her site kendi Linux kullanıcısıyla çalışır ve dosyalarının sahibi
// odur, web sunucusu dosyalara grup üyeliğiyle ulaşır, diğer site
// kullanıcıları dışarıda kalır. Chmod'lar açıktır — agent UMask=0027 ile
// çalışır; MkdirAll kipleri diske olduğu gibi yansımaz.
//
//   base                    0711 root      — herkes geçer, yalnız root listeler
//                                           (20 Nov 2026; 0755 before)
//   base/sites              0711 root:root — herkes geçer, yalnız root listeler
//                                           (D-053: site folders are named
//                                           after the domain, sites/<domain>)
//   site home               0750 user:web  — web sunucusu okur, başkası giremez
//   public_html             2750 user:web  — setgid: yeni dosya web grubunu alır
//   files                   0640 user:web

// webServerGroup reports the group the local web server runs as, or "" when
// none is installed yet (Debian family: www-data; RHEL family: nginx).
// webServerGroup, yerel web sunucusunun çalıştığı grubu bildirir; henüz
// kurulu değilse "" (Debian ailesi: www-data; RHEL ailesi: nginx).
func webServerGroup() string {
	// Debian: www-data · RHEL: nginx · Arch: http. First that exists wins.
	// Debian: www-data · RHEL: nginx · Arch: http. Var olan ilki kazanır.
	for _, g := range []string{"www-data", "nginx", "http"} {
		if _, err := user.LookupGroup(g); err == nil {
			return g
		}
	}
	return ""
}

// applyHostingLayout enforces the layout above for one freshly created site.
// Returns the first error for the caller to log; a dev (non-root) agent will
// fail here harmlessly and the caller must not abort site creation.
// applyHostingLayout, yukarıdaki düzeni yeni oluşturulan bir site için
// uygular. Günlüklemesi için ilk hatayı döndürür; dev (root olmayan) agent
// burada zararsızca başarısız olur ve çağıran site oluşturmayı iptal etmemeli.
func applyHostingLayout(documentRoot, username string) error {
	return applyHostingLayoutUnder(hostingpath.SitesRoot(), documentRoot, username)
}

// applyHostingLayoutUnder is applyHostingLayout with the sites root named
// (tests use a temporary one). The document root must be
// <sitesRoot>/<domain>/public_html: two levels below the sites root, whose
// parent is the hosting base.
func applyHostingLayoutUnder(sitesRoot, documentRoot, username string) error {
	siteHome := filepath.Dir(documentRoot)
	sitesDir := filepath.Dir(siteHome)
	if sitesDir != filepath.Clean(sitesRoot) || filepath.Base(documentRoot) != "public_html" {
		return fmt.Errorf("%s is not a site's web folder under %s", documentRoot, sitesRoot)
	}
	baseDir := filepath.Dir(sitesDir)

	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	// The hosting base: passable by everyone, listed only by root (20 Nov
	// 2026). A mode that already lets others pass is left as it is (the
	// owner's, or set at the Agent's start by tightenTenantVisibleModesOnce);
	// one that does not, such as the 0750 the Agent's umask gives a new
	// directory, becomes 0711.
	keep(ensurePassableNotListable(baseDir))
	// The sites root (D-053): exactly root:root 0711. Every site account and
	// the web server pass through it to their own folder; none but root lists
	// which sites the server holds (each name is public in the name service
	// anyway, so passing reveals nothing more). The sandbox walks
	// (internal/sandboxbind) demand it root's and writable by nobody else.
	keep(setSitesRootLayout(sitesDir))

	group := webServerGroup()
	if group == "" {
		// No web server yet — the site stays user-private; installing nginx
		// later and recreating/repairing the site applies the web group.
		// Henüz web sunucusu yok — site kullanıcıya özel kalır; nginx sonra
		// kurulunca siteyi yeniden oluşturmak/onarmak web grubunu uygular.
		return firstErr
	}

	owner := fmt.Sprintf("%s:%s", username, group)
	if out, err := exec.Command("chown", owner, siteHome).CombinedOutput(); err != nil {
		keep(fmt.Errorf("chown %s: %s", siteHome, string(out)))
	}
	if out, err := exec.Command("chown", "-R", owner, documentRoot).CombinedOutput(); err != nil {
		keep(fmt.Errorf("chown -R %s: %s", documentRoot, string(out)))
	}
	keep(os.Chmod(siteHome, 0o750))
	// Setgid is a separate FileMode flag in Go — a raw 0o2750 literal would
	// silently drop the bit.
	// Setgid, Go'da ayrı bir FileMode bayrağıdır — düz 0o2750 sabiti biti
	// sessizce düşürürdü.
	keep(os.Chmod(documentRoot, 0o750|os.ModeSetgid))

	// Only regular files at creation time (the placeholder index).
	// Oluşturma anında yalnız düz dosyalar var (yer tutucu index).
	entries, err := os.ReadDir(documentRoot)
	keep(err)
	for _, e := range entries {
		if e.Type().IsRegular() {
			keep(os.Chmod(filepath.Join(documentRoot, e.Name()), 0o640))
		}
	}
	return firstErr
}

// hostingBaseMode is the hosting base's and the sites root's mode: every
// account passes through, only root lists what is in them.
const hostingBaseMode os.FileMode = 0o711

// setSitesRootLayout makes the sites root exactly root:root 0711. It must be
// a directory, never a link (Lstat); its owner and mode are the product's,
// as the numbered tree's levels were (0751, set at every creation).
var setSitesRootLayout = func(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	if err := os.Lchown(dir, 0, 0); err != nil {
		return err
	}
	return os.Chmod(dir, hostingBaseMode)
}

// ensurePassableNotListable sets hostingBaseMode on a directory others cannot
// pass through; any other mode is left as it is.
func ensurePassableNotListable(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	if info.Mode().Perm()&0o001 != 0 {
		return nil
	}
	return os.Chmod(dir, hostingBaseMode)
}
