package main

import (
	"context"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// webServerAdapter is what the site orchestrator and its callers need from
// the web server that writes this server's sites (D-055, slice A0): render a
// site's file, apply one site, apply a batch with one validation, one reload
// and an exact put-back, read a site's file against the Panel's text, remove
// a site, write the per-site settings and application includes, and validate
// the whole configuration. Each implementation holds its own mutation lock
// and owns its own paths; the callers never take the lock or name a path.
// Its shape is what the callers use today; Nginx's generator is its only
// implementation. A second web server's adapter adds its case to
// (*Agent).webServer, chosen by the web server that is installed.
//
// Site düzenleyicisinin ve çağıranlarının sitelerin web sunucusundan
// istedikleri. Bugün tek uygulaması Nginx'in üreticisidir.
type webServerAdapter interface {
	// Render is a site's whole file from its validated data.
	Render(data services.VhostData) (string, error)
	// RenderACMENamesBlock is the validation-only block of the site's extra
	// names ("" when it has none).
	RenderACMENamesBlock(data services.VhostData) (string, error)
	// ApplyVhost writes one site's file, validates and reloads; every
	// failure puts the previous file back.
	ApplyVhost(domain, config string) error
	// ApplyVhostWithCommandRunner is ApplyVhost with the commands run by the
	// owning mutation supervisor (the panel certificate's webroot site).
	ApplyVhostWithCommandRunner(ctx context.Context, domain, config string, run services.NginxCommandRunner) error
	// ApplyManagedVhost is ApplyManagedVhosts for one site.
	ApplyManagedVhost(item services.ManagedVhostItem) (transport.SiteFileResult, error)
	// ApplyManagedVhosts classifies every file first (D-031), writes the
	// ones it may, validates once, reloads once and puts every file back
	// exactly when the validation or the reload fails.
	ApplyManagedVhosts(items []services.ManagedVhostItem) ([]transport.SiteFileResult, error)
	// InspectManagedVhost reads a site's file against the Panel's text,
	// writing nothing.
	InspectManagedVhost(item services.ManagedVhostItem) (transport.SiteFileResult, string, bool)
	// RemoveSiteVhost removes a site's file, validates and reloads; a file
	// that is not CelikPanel's unchanged text is kept as the returned copy.
	RemoveSiteVhost(domain string) (string, error)
	// ApplySiteSettingsInclude writes a site's PHP limits include.
	ApplySiteSettingsInclude(request transport.SiteSettingsIncludeRequest) transport.SiteSettingsIncludeResponse
	// PublishAppInclude and RemoveAppInclude: the application catalogue's
	// per-site includes.
	appIncludeWriter
	// Validate checks the whole configuration as it is on disk.
	Validate() error
}

// nginxWebServer is Nginx's generator as the adapter. The generator may be
// nil (an Agent built without one): every call then reaches the generator
// exactly as a direct call did before the seam.
type nginxWebServer struct {
	*services.NginxGenerator
}

var _ webServerAdapter = nginxWebServer{}

// Validate is `nginx -t` (the generator's ValidateNginx).
func (n nginxWebServer) Validate() error {
	return n.ValidateNginx()
}

// webServer is the adapter of the web server that writes this server's
// sites, and whether the Agent has one. Nginx's is the only adapter, so it
// is the answer whether nginx is installed or not: with nginx absent, the
// callers see the generator's own errors exactly as before the seam, and
// with no generator (ok false) their own "not available" answers. A test
// sets webAdapter.
//
// Sitelerin web sunucusunun bağdaştırıcısı; bugün yalnız Nginx'inki.
func (a *Agent) webServer() (webServerAdapter, bool) {
	if a == nil {
		return nginxWebServer{}, false
	}
	if a.webAdapter != nil {
		return a.webAdapter, true
	}
	return nginxWebServer{a.nginxGen}, a.nginxGen != nil
}
