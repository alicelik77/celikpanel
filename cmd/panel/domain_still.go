package main

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
)

// domainRowStill reads a domain's row by its id right before an Agent call
// that names the site: true when the row is still there with the name and
// the subscription the operation started with (D-053 and its amendment of 14
// December 2026). A site's folder is named after its domain, and a name can
// be given to a later site of another customer once the first one is deleted:
// an operation that waited (a download, a queue, a timer, a retry) must
// never land its step in that later site. The Agent holds the same rule by
// itself (cmd/agent/site_step_proof.go); this read keeps the Panel from
// sending the step at all.
//
// domainRowStill, siteyi adlandıran bir Agent çağrısından hemen önce alan
// adının satırını kimliğiyle okur: satır hâlâ işlemin başladığı ad ve
// abonelikle duruyorsa doğrudur.
func (p *Panel) domainRowStill(ctx context.Context, domainID int, name string, subscriptionID int) (bool, error) {
	var storedName string
	var storedSubscription int
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT name, subscription_id FROM domains WHERE id = ?`, domainID).Scan(&storedName, &storedSubscription)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return storedName == name && storedSubscription == subscriptionID, nil
}

// errSiteChanged: the row read right before an Agent call no longer has
// the name and the subscription of the request; nothing was sent.
var errSiteChanged = errors.New(errCodeSiteChanged + ": the site was deleted, renamed or moved to another subscription, or its name now belongs to another site; nothing was sent for it")

const errCodeSiteChanged = "SITE_CHANGED"

// requestSite is one site a request names by id.
type requestSite struct {
	domainID       int
	domain         string
	subscriptionID int
}

// sitesOfRequest finds the sites a request names: each one's domain id,
// domain name and subscription, in its Source, Target, Site or Account (the
// shapes of the site-family requests) or else in the request itself. A
// request that names no site by id gives none.
func sitesOfRequest(req any) []requestSite {
	v := reflect.ValueOf(req)
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil
	}
	var sites []requestSite
	for _, name := range []string{"Source", "Target", "Site", "Account"} {
		if inner := v.FieldByName(name); inner.IsValid() && inner.Kind() == reflect.Struct {
			if id, d, sub, found := siteOfRequest(inner); found {
				sites = append(sites, requestSite{id, d, sub})
			}
		}
	}
	if len(sites) > 0 {
		return sites
	}
	if id, d, sub, found := siteOfRequest(v); found {
		sites = append(sites, requestSite{id, d, sub})
	}
	return sites
}

// siteOfRequest reads one struct's DomainID, Domain (or DomainName) and
// SubscriptionID.
func siteOfRequest(v reflect.Value) (domainID int, domain string, subscriptionID int, ok bool) {
	intField := func(name string) int {
		if f := v.FieldByName(name); f.IsValid() && f.CanInt() {
			return int(f.Int())
		}
		return 0
	}
	stringField := func(names ...string) string {
		for _, name := range names {
			if f := v.FieldByName(name); f.IsValid() && f.Kind() == reflect.String && f.String() != "" {
				return f.String()
			}
		}
		return ""
	}
	domainID, domain, subscriptionID = intField("DomainID"), stringField("Domain", "DomainName"), intField("SubscriptionID")
	if domainID <= 0 || domain == "" || subscriptionID <= 0 {
		return 0, "", 0, false
	}
	return domainID, domain, subscriptionID, true
}

// callSiteAgent is callAgentContext for a step of one site that can run
// after a wait (a queue, a background operation, a retry, a long step
// before it): the domain's row is read again by its id right before the call
// and must still have the request's name and subscription; otherwise nothing
// is sent and the answer is errSiteChanged. A request that names no site by
// id is sent as it is.
func (p *Panel) callSiteAgent(ctx context.Context, method string, req, resp any) error {
	if err := p.requestSitesStill(ctx, req); err != nil {
		return err
	}
	return p.callAgentContext(ctx, method, req, resp)
}

// requestSitesStill reads the row of every site a request names
// (sitesOfRequest); errSiteChanged when one no longer matches.
func (p *Panel) requestSitesStill(ctx context.Context, req any) error {
	for _, site := range sitesOfRequest(req) {
		still, err := p.domainRowStill(ctx, site.domainID, site.domain, site.subscriptionID)
		if err != nil {
			return err
		}
		if !still {
			return errSiteChanged
		}
	}
	return nil
}
