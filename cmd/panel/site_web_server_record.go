package main

import (
	"context"
	"database/sql"
	"errors"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The record is the truth (D-055, A1a): every request that writes, removes,
// inspects or validates a site's files carries the web server the site is
// recorded on (sites.web_server), and the Agent writes the site with that
// one's adapter or refuses with a code. The wire form is "" for nginx
// (core.SiteWebServerOnTheWire), so the requests of a site on Nginx are the
// ones sent before.

// siteWebServerOfDomain is the wire form of the web server the domain's site
// is recorded on; "" when the domain has no site row.
func (p *Panel) siteWebServerOfDomain(ctx context.Context, domainID int) (string, error) {
	var recorded sql.NullString
	err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT web_server FROM sites WHERE domain_id = ?`, domainID).Scan(&recorded)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return core.SiteWebServerOnTheWire(recorded.String), nil
}

// siteVhostKind is the ledger kind of the file the site's web server reads
// (managed_site_files.kind, migration 083): apache_vhost for a site recorded
// on Apache, nginx_vhost otherwise, as before.
func siteVhostKind(recorded string) string {
	if recorded == "apache" {
		return transport.SiteFileKindApacheVhost
	}
	return transport.SiteFileKindNginxVhost
}

// isSiteVhostKind says whether a ledger kind is a web server's site file.
func isSiteVhostKind(kind string) bool {
	return kind == transport.SiteFileKindNginxVhost || kind == transport.SiteFileKindApacheVhost
}

// siteVhostKindOf is siteVhostKind of the site's record; nginx_vhost when the
// record cannot be read (the kind every site had before A1a).
func (p *Panel) siteVhostKindOf(ctx context.Context, siteID int) string {
	var recorded sql.NullString
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT web_server FROM sites WHERE id = ?`, siteID).Scan(&recorded); err != nil {
		return transport.SiteFileKindNginxVhost
	}
	return siteVhostKind(recorded.String)
}
