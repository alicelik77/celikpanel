package main

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The mail() line of every PHP site's pool, brought by the panel itself
// (23 Dec 2026; internal/services/site_php_mail.go says what the line does).
//
// A pool gets the line whenever CelikPanel writes it. The sites that are
// already there get it here, without a button: some minutes after the
// panel's start, then once an hour, one read asks the Agent which of
// CelikPanel's own unchanged pool texts do not carry the line they should
// have, and only those are written again, one site at a time, by the write
// every other pool change uses (applySitePool, operation "apply"): the
// version's own check first, a reload after it, the previous file put back
// when either fails, a file the owner changed kept. The same read takes the
// line away once the owner sets a sendmail_path in php.ini. Nothing is
// written while an update or another change runs on the server.
//
// Var olan PHP sitelerinin havuzuna mail() satırını panel kendisi getirir:
// saatte bir okuma, yalnız eksik olana yazma; sahibin değiştirdiği dosya
// korunur, reddedilen yapılandırmada eski dosya geri konur.

var (
	// As the other optional work after a start: well past the update's own
	// health confirmation (pgLeftoverCleanupFirstWait).
	sitePHPMailFirstWait = 10 * time.Minute
	sitePHPMailEvery     = time.Hour
	sitePHPMailBusyWait  = 5 * time.Minute
	// sitePHPMailPause: between two writes; sites on the shared form reload
	// the same PHP-FPM.
	sitePHPMailPause = 10 * time.Second
	// sitePHPMailFailedWait: a site whose write failed is not asked again
	// every hour.
	sitePHPMailFailedWait = 24 * time.Hour

	sitePHPMailSleep = time.Sleep
	sitePHPMailGate  = func(p *Panel, ctx context.Context) (func(), bool) {
		if siteMoveUpdateInProgress(p, ctx) {
			return nil, false
		}
		return p.tryBackgroundServiceMutation(ctx)
	}
	sitePHPMailKick = make(chan struct{}, 1)
)

// sitePHPMailBatch bounds one read (the Agent answers at most 2000).
const sitePHPMailBatch = 500

func (p *Panel) startSitePHPMail() {
	go func() {
		failed := map[int]time.Time{}
		timer := time.NewTimer(sitePHPMailFirstWait)
		for {
			select {
			case <-timer.C:
			case <-sitePHPMailKick:
				timer.Stop()
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
			done := p.sitePHPMailPass(ctx, failed)
			cancel()
			if done {
				timer.Reset(sitePHPMailEvery)
			} else {
				timer.Reset(sitePHPMailBusyWait)
			}
		}
	}()
}

// pokeSitePHPMail asks for a pass now: a php.ini was saved.
func pokeSitePHPMail() {
	select {
	case sitePHPMailKick <- struct{}{}:
	default:
	}
}

// sitePHPMailPass is one pass; false when the server was busy or could not be
// read, so the rest is tried again soon.
func (p *Panel) sitePHPMailPass(ctx context.Context, failed map[int]time.Time) bool {
	due, err := p.sitePHPMailDueSites(ctx)
	if err != nil {
		log.Printf("site PHP mail line: the sites could not be read, tried again later: %v", err)
		return false
	}
	wrote := false
	for _, domainID := range due {
		if at, ok := failed[domainID]; ok && time.Since(at) < sitePHPMailFailedWait {
			continue
		}
		if wrote {
			sitePHPMailSleep(sitePHPMailPause)
		}
		release, ok := sitePHPMailGate(p, ctx)
		if !ok {
			return false
		}
		// The site as it is now, not as it was when the pass began.
		site, err := p.loadSiteFileSite(ctx, domainID)
		if err == nil && site.ProjectType == "php" && services.ValidatePHPVersion(site.PHPVersion) == nil {
			_, err = p.applySitePool(ctx, site, p.sitePoolRequest(ctx, site, transport.SitePoolOperationApply))
			wrote = true
		}
		release()
		delete(failed, domainID)
		if err != nil {
			failed[domainID] = time.Now()
			log.Printf("site PHP mail line: site %s keeps its pool for now (its mail() may still answer \"sent\" for a refused message): %v", site.Domain, err)
		}
	}
	return true
}

// sitePHPMailDueSites are the domains whose pool the Agent says is due.
func (p *Panel) sitePHPMailDueSites(ctx context.Context) ([]int, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT s.id, d.id, d.name, COALESCE(s.php_version, '')
		FROM sites s JOIN domains d ON d.id = s.domain_id
		WHERE COALESCE(s.project_type, 'php') = 'php' ORDER BY s.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sites := []siteFileSite{}
	for rows.Next() {
		site := siteFileSite{ProjectType: "php"}
		if err := rows.Scan(&site.SiteID, &site.DomainID, &site.Domain, &site.PHPVersion); err != nil {
			return nil, err
		}
		if services.ValidatePHPVersion(site.PHPVersion) == nil {
			sites = append(sites, site)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	due := []int{}
	for start := 0; start < len(sites); start += sitePHPMailBatch {
		batch := sites[start:min(start+sitePHPMailBatch, len(sites))]
		request := transport.SitePHPSettingsRequest{ExpectedBuildCommit: strings.TrimSpace(buildCommit)}
		for _, site := range batch {
			asked, err := p.sitePHPSettingsSite(ctx, site)
			if err != nil {
				return nil, err
			}
			request.Sites = append(request.Sites, asked)
		}
		var response transport.SitePHPSettingsResponse
		if err := p.callAgentContext(ctx, "Agent.SitePHPSettingsV1", &request, &response); err != nil {
			return nil, err
		}
		if response.Error != "" {
			return nil, errors.New(response.Error)
		}
		if len(response.Sites) != len(batch) {
			return nil, errors.New("the Agent did not answer for every site")
		}
		for i, state := range response.Sites {
			if state.MailLineDue {
				due = append(due, batch[i].DomainID)
			}
		}
	}
	return due, nil
}
