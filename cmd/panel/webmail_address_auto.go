package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/hostname"
)

// Webmail gets its address by itself (owner, 20 December 2026: "bence
// otomatik olarak mail yada webmail atasın. istenirse değişebilsin."). When
// Roundcube is installed and has no address, the panel gives it one without
// being asked: after the step that installs webmail in the first setup, after
// an install from Components, and on a server that already has webmail
// without an address, by itself after the update.
//
// The name comes from the panel's own records only, never from a request:
// the mail server's own host name (the card's suggestion), otherwise
// "webmail." + the domain of the panel's host name; neither may be one of the
// panel's own names. The work is EXACTLY the person's: the same read-only
// check (checkWebmailAddressFor), the record added through the zone's own
// record editor where this panel serves the zone (handleInfrastructureDNSZones
// and handleDomainDNS, the endpoints the card's "Add to the zone" calls), and
// the same durable enable (launchWebmailAddressEnable: the Agent's
// certificate, web server file, Roundcube's lines and proof). There is no
// second path.
//
// What cannot finish yet is a waiting state with its reason and who acts:
// nobody while DNS spreads (the panel looks again by itself), the owner when a
// record must be added at his DNS provider, when the name points elsewhere,
// when the firewall is closed. The certificate authority is asked only after
// the panel's own look-up has seen the name reach this server, and at most
// webmailAutoRequestsPerDay times a day for one name. Nothing that reads
// (a page, a poll, Problems now) starts anything: only the one worker below
// does (D-024). The state is recorded in panel_settings (no schema change):
// the worker's record (settingWebmailAddressAuto, version 1) and the owner's
// removal (settingWebmailOwnerChoice), which the panel never undoes by itself.
// After a restart of the panel the worker carries on from the record; an
// enable a restart interrupted is first settled read-only by the existing
// recovery (reconcileInterruptedWebmailAddress) and its end is read here.
//
// Web postası adresini kendisi alır: ad yalnız panelin kayıtlarından gelir;
// iş, kişinin Denetle ve onayıyla aynı işlevlerden geçer; bekleme nedeni ve
// kimin işlem yapacağı söylenir; sertifika isteği günde birkaç kezle
// sınırlıdır; sahibin kaldırdığı adres yeniden verilmez.

const (
	settingWebmailAddressAuto = "webmail_address_auto"
	settingWebmailOwnerChoice = "webmail_address_owner_choice"

	webmailAutoRecordVersion = 1

	// The worker's states (recorded) and the screens' extra ones (read).
	webmailAutoWorking = "working" // an enable runs
	webmailAutoWaiting = "waiting" // it cannot finish yet; Reason and Who say why
	webmailAutoStopped = "stopped" // the server refused for a reason that does not pass by itself
	webmailAutoNone    = "none"    // no usable name from the panel's records
	webmailAutoDone    = "done"    // webmail has its address
	webmailAutoRemoved = "removed" // the owner removed the address: never given again by the panel
	webmailAutoPending = "pending" // nothing recorded yet: the panel looks shortly
	webmailAutoOff     = "off"     // nothing is done (licence closes the panel, webmail not installed)

	webmailAutoWhoNobody = "nobody"
	webmailAutoWhoOwner  = "owner"

	webmailAutoSourceMail  = "mail_hostname"
	webmailAutoSourcePanel = "panel_domain"
)

// Bounds. Variables only so tests can read and shorten them.
var (
	// The first pass after the panel starts waits for its start-up work.
	webmailAutoFirstWait = 2 * time.Minute
	// Another change holds the server: the pass is tried again after this.
	webmailAutoBusyWait = 2 * time.Minute
	// The read-only look-ups while waiting: growing pauses, capped; after a
	// day of waiting, hourly.
	webmailAutoLookupWaits = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute, 30 * time.Minute}
	webmailAutoLookupSlow  = time.Hour
	webmailAutoSlowAfter   = 24 * time.Hour
	// Certificate requests: at most this many a UTC day for one name, the
	// next one only after a pause that grows with each refusal.
	webmailAutoRequestsPerDay = 3
	webmailAutoRefusalWaits   = []time.Duration{30 * time.Minute, 2 * time.Hour}
	// A record the panel added to a zone it serves that public DNS does not
	// show after this long needs the owner (the zone may not be delegated).
	webmailAutoZoneSeenWithin = 2 * time.Hour
	// Nothing to do, or nothing the panel can do by itself: looked at again
	// this rarely (an install, an address change or a restart look sooner).
	webmailAutoIdleWait = 6 * time.Hour
	// While an enable runs.
	webmailAutoWorkingWait = time.Minute

	webmailAutoNow = time.Now

	// The gate the person's request passes (allowLicensedPanel): a licence
	// that closes the panel's own actions assigns nothing.
	webmailAutoLicensed = func(p *Panel, ctx context.Context) bool { return p.panelLicenseStatus(ctx).CanProvision }
	// The installed components from the last scan (nil: not known).
	webmailAutoInstalled = func(p *Panel, ctx context.Context) map[string]bool { return p.cachedInstalledSet(ctx) }
	// The name the panel's own certificate is for.
	webmailAutoPanelCertHost = panelCertificateHostname
	// The zone editor's own add (a seam for tests only).
	webmailAutoAddRecord = (*Panel).addWebmailRecordThroughZoneEditor
)

// webmailAutoRecord is the worker's record (version 1). Every field is
// additive; an unknown version is read as nothing recorded.
type webmailAutoRecord struct {
	Version int    `json:"version"`
	State   string `json:"state"`
	Host    string `json:"host,omitempty"`
	Source  string `json:"source,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Who     string `json:"who,omitempty"`
	// Detail: the server's own bounded words for a refusal.
	Detail string `json:"detail,omitempty"`
	// Records: what must be added where the name's DNS lives (record_needed).
	Records   []webmailAddressDNSRecord `json:"records,omitempty"`
	Peer      string                    `json:"peer,omitempty"`
	ManagedBy *webmailAddressManagedBy  `json:"managed_by,omitempty"`
	// Zone and RecordAddedAt: the zone this panel serves that the record was
	// added to, and when; it is never added twice.
	Zone          string `json:"zone,omitempty"`
	RecordAddedAt string `json:"record_added_at,omitempty"`
	// Day and Requests: certificate requests started on that UTC day for
	// Host (each counted before it starts). Refusals: refused in a row.
	Day      string `json:"day,omitempty"`
	Requests int    `json:"requests,omitempty"`
	Refusals int    `json:"refusals,omitempty"`
	// NotBefore: no certificate request before this time.
	NotBefore string `json:"not_before,omitempty"`
	// OperationID: the enable this record follows; Absorbed: its end was read.
	OperationID string `json:"operation_id,omitempty"`
	Lookups     int    `json:"lookups,omitempty"`
	Since       string `json:"since,omitempty"`
	NextAt      string `json:"next_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type webmailOwnerChoice struct {
	Choice string `json:"choice"` // "removed"
	Host   string `json:"host"`
	At     string `json:"at"`
}

func (p *Panel) readWebmailAutoRecord(ctx context.Context) webmailAutoRecord {
	var record webmailAutoRecord
	raw := p.setting(ctx, settingWebmailAddressAuto)
	if raw == "" || json.Unmarshal([]byte(raw), &record) != nil || record.Version != webmailAutoRecordVersion {
		return webmailAutoRecord{}
	}
	return record
}

func (p *Panel) saveWebmailAutoRecord(ctx context.Context, record webmailAutoRecord) error {
	record.Version = webmailAutoRecordVersion
	record.UpdatedAt = webmailAutoNow().UTC().Format(time.RFC3339)
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return p.setSetting(ctx, settingWebmailAddressAuto, string(raw))
}

// webmailOwnerRemoved: the owner removed webmail's address and has not given
// it one since. A server whose last address operation, before this record
// existed, was a removal that succeeded counts as removed too.
func (p *Panel) webmailOwnerRemoved(ctx context.Context) (webmailOwnerChoice, bool) {
	var choice webmailOwnerChoice
	if raw := p.setting(ctx, settingWebmailOwnerChoice); raw != "" {
		if json.Unmarshal([]byte(raw), &choice) == nil && choice.Choice == "removed" {
			return choice, true
		}
		return webmailOwnerChoice{}, false
	}
	last, err := p.lastWebmailAddressOperation(ctx)
	if err == nil && last != nil && last.Kind == serviceOperationKindWebmailAddressRemove && last.Status == serviceOperationSucceeded {
		return webmailOwnerChoice{Choice: "removed", Host: last.PackageName, At: last.FinishedAt}, true
	}
	return webmailOwnerChoice{}, false
}

func (p *Panel) recordWebmailOwnerRemoved(ctx context.Context, host string) error {
	raw, err := json.Marshal(webmailOwnerChoice{Choice: "removed", Host: host, At: webmailAutoNow().UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	return p.setSetting(ctx, settingWebmailOwnerChoice, string(raw))
}

// clearWebmailOwnerRemoved: an address was set; an earlier removal no longer
// decides anything. "set" is written (not a deleted row) so the history
// fallback above never reads an older removal again.
func (p *Panel) clearWebmailOwnerRemoved(ctx context.Context) {
	if p == nil || p.db == nil {
		return
	}
	raw, _ := json.Marshal(webmailOwnerChoice{Choice: "set", At: webmailAutoNow().UTC().Format(time.RFC3339)})
	if err := p.setSetting(ctx, settingWebmailOwnerChoice, string(raw)); err != nil {
		log.Printf("webmail address: the owner's choice could not be recorded: %v", err)
	}
}

// webmailAutoOwnNames are the panel's own names from its records: its
// certificate's names and the panel host name the setup recorded. A name the
// browser used is no record; the manual check adds it, this one cannot.
func (p *Panel) webmailAutoOwnNames(ctx context.Context) []string {
	names := p.panelOwnNames(nil)
	recorded := []string{webmailAutoPanelCertHost()}
	if setup, err := p.loadServerSetup(ctx); err == nil {
		recorded = append(recorded, setup.Draft.PanelDomain)
	}
	for _, raw := range recorded {
		if canonical, err := hostname.CanonicalFQDN(strings.TrimSpace(raw)); err == nil && !slices.Contains(names, canonical) {
			names = append(names, canonical)
		}
	}
	return names
}

// webmailAutoPanelHost is the panel's host name: its certificate's name,
// else the setup's recorded panel host name.
func (p *Panel) webmailAutoPanelHost(ctx context.Context) string {
	if host := webmailAutoPanelCertHost(); host != "" {
		return host
	}
	if setup, err := p.loadServerSetup(ctx); err == nil {
		if canonical, err := hostname.CanonicalFQDN(strings.TrimSpace(setup.Draft.PanelDomain)); err == nil {
			return canonical
		}
	}
	return ""
}

// webmailAutoName chooses the name: the mail server's own host name when it is
// not one of the panel's own names (the card's suggestion), otherwise
// "webmail." + the domain of the panel's host name when that is not one of
// them; "" when neither gives a usable name.
func webmailAutoName(mailHost, panelHost string, ownNames []string) (string, string) {
	if host, err := hostname.CanonicalFQDN(mailHost); err == nil && !slices.Contains(ownNames, host) {
		return host, webmailAutoSourceMail
	}
	if panel, err := hostname.CanonicalFQDN(panelHost); err == nil {
		if host, err := hostname.CanonicalFQDN("webmail." + parentDomain(panel)); err == nil && !slices.Contains(ownNames, host) {
			return host, webmailAutoSourcePanel
		}
	}
	return "", ""
}

// --- The worker ---

type webmailAutoWorker struct {
	once   sync.Once
	kick   chan struct{}
	passMu sync.Mutex
	// fresh: an install of webmail asked for a pass; a stopped record is
	// looked at again (the install may have removed its cause).
	freshMu sync.Mutex
	fresh   bool
}

func (w *webmailAutoWorker) channel() chan struct{} {
	w.once.Do(func() { w.kick = make(chan struct{}, 1) })
	return w.kick
}

// pokeWebmailAddressAuto asks the worker for a pass soon. It never acts
// itself and nothing that only reads calls it.
func (p *Panel) pokeWebmailAddressAuto() {
	if p == nil {
		return
	}
	select {
	case p.webmailAuto.channel() <- struct{}{}:
	default:
	}
}

// pokeWebmailAddressAutoAfterInstall: webmail was installed (Components, a
// mail profile, the first setup's webmail step).
func (p *Panel) pokeWebmailAddressAutoAfterInstall() {
	if p == nil {
		return
	}
	p.webmailAuto.freshMu.Lock()
	p.webmailAuto.fresh = true
	p.webmailAuto.freshMu.Unlock()
	p.pokeWebmailAddressAuto()
}

func (p *Panel) takeWebmailAutoFresh() bool {
	p.webmailAuto.freshMu.Lock()
	defer p.webmailAuto.freshMu.Unlock()
	fresh := p.webmailAuto.fresh
	p.webmailAuto.fresh = false
	return fresh
}

// startWebmailAddressAuto runs the one worker: a first pass some minutes
// after the start, then each pass sets when the next one runs; a poke runs
// one sooner.
func (p *Panel) startWebmailAddressAuto() {
	kick := p.webmailAuto.channel()
	go func() {
		timer := time.NewTimer(webmailAutoFirstWait)
		for {
			select {
			case <-timer.C:
			case <-kick:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			wait := p.webmailAutoPass(ctx)
			cancel()
			timer.Reset(wait)
		}
	}()
}

func webmailAutoLookupWait(record webmailAutoRecord, now time.Time) time.Duration {
	if since, err := time.Parse(time.RFC3339, record.Since); err == nil && now.Sub(since) >= webmailAutoSlowAfter {
		return webmailAutoLookupSlow
	}
	index := max(record.Lookups-1, 0)
	if index >= len(webmailAutoLookupWaits) {
		index = len(webmailAutoLookupWaits) - 1
	}
	return webmailAutoLookupWaits[index]
}

// webmailAutoPass is one pass: it reads, and starts at most one change (a
// record added to a zone this panel serves, or one enable). It returns when
// the next pass should run.
func (p *Panel) webmailAutoPass(ctx context.Context) time.Duration {
	if p == nil || p.db == nil {
		return webmailAutoIdleWait
	}
	p.webmailAuto.passMu.Lock()
	defer p.webmailAuto.passMu.Unlock()
	now := webmailAutoNow().UTC()
	fresh := p.takeWebmailAutoFresh()

	if _, ok := p.webmailAddress(ctx); ok {
		record := p.readWebmailAutoRecord(ctx)
		if record.State != webmailAutoDone || record.Reason != "" || record.OperationID != "" {
			record.State, record.Reason, record.Who, record.Detail, record.Records, record.Peer, record.ManagedBy = webmailAutoDone, "", "", "", nil, "", nil
			record.OperationID = ""
			_ = p.saveWebmailAutoRecord(ctx, record)
		}
		return webmailAutoIdleWait
	}
	if _, removed := p.webmailOwnerRemoved(ctx); removed {
		return webmailAutoIdleWait
	}
	installed := webmailAutoInstalled(p, ctx)
	if installed == nil {
		return webmailAutoBusyWait
	}
	if !installed["roundcube"] {
		return webmailAutoIdleWait
	}
	// The same gate the person's request passes: a licence that closes the
	// panel's own actions assigns nothing.
	if !webmailAutoLicensed(p, ctx) {
		return webmailAutoBusyWait * 15
	}

	record := p.readWebmailAutoRecord(ctx)
	// D-055: webmail runs behind nginx. On a server whose web server is
	// Apache it stays refused with its reason and nothing is assigned.
	if installed["apache"] && !installed["nginx"] && record.OperationID == "" {
		if record.State != webmailAutoNone || record.Reason != "apache" {
			record = webmailAutoRecord{State: webmailAutoNone, Reason: "apache", Who: webmailAutoWhoOwner, Since: now.Format(time.RFC3339)}
			_ = p.saveWebmailAutoRecord(ctx, record)
		}
		return webmailAutoIdleWait
	}
	// An enable this worker started: its end is read from its durable row,
	// whoever finished it (the run, or the recovery after a restart).
	if record.OperationID != "" {
		op, err := p.serviceOperationByID(ctx, record.OperationID)
		switch {
		case err != nil:
			// The row cannot be read: nothing new starts until it can.
			return webmailAutoBusyWait
		case op.Status == serviceOperationQueued || op.Status == serviceOperationRunning:
			if record.State != webmailAutoWorking {
				record.State, record.Reason, record.Who = webmailAutoWorking, "", webmailAutoWhoNobody
				_ = p.saveWebmailAutoRecord(ctx, record)
			}
			return webmailAutoWorkingWait
		default:
			record = p.absorbWebmailAutoOperation(ctx, record, op, now)
			if record.State == webmailAutoDone {
				return webmailAutoIdleWait
			}
		}
	}
	// A person's enable or removal running now: the pass waits for it.
	if last, err := p.lastWebmailAddressOperation(ctx); err == nil && last != nil && (last.Status == serviceOperationQueued || last.Status == serviceOperationRunning) {
		return webmailAutoWorkingWait
	}

	host, source := webmailAutoName(p.mailHostnameIdentity(ctx).Hostname, p.webmailAutoPanelHost(ctx), p.webmailAutoOwnNames(ctx))
	if host == "" {
		if record.State != webmailAutoNone {
			record = webmailAutoRecord{State: webmailAutoNone, Reason: "no_name", Who: webmailAutoWhoOwner, Since: now.Format(time.RFC3339)}
			_ = p.saveWebmailAutoRecord(ctx, record)
		}
		return webmailAutoIdleWait
	}
	if record.Host != host {
		record = webmailAutoRecord{Host: host, Source: source, Since: now.Format(time.RFC3339)}
	}
	if record.State == webmailAutoStopped && !fresh {
		return webmailAutoIdleWait
	}
	if fresh && record.State == webmailAutoStopped {
		record.State, record.Reason, record.Detail, record.Lookups = "", "", "", 0
	}

	check := p.checkWebmailAddressFor(ctx, p.webmailAutoOwnNames(ctx), host)
	wait := p.webmailAutoFollowCheck(ctx, &record, check, now)
	record.NextAt = now.Add(wait).Format(time.RFC3339)
	if err := p.saveWebmailAutoRecord(ctx, record); err != nil {
		log.Printf("webmail address: the panel's own record could not be saved: %v", err)
	}
	return wait
}

// webmailAutoFollowCheck acts on one check, exactly as the card's buttons
// would after it, and records the state.
func (p *Panel) webmailAutoFollowCheck(ctx context.Context, record *webmailAutoRecord, check webmailAddressCheck, now time.Time) time.Duration {
	waiting := func(reason, who string) time.Duration {
		if record.Reason != reason || record.State != webmailAutoWaiting {
			record.Lookups = 0
		}
		record.State, record.Reason, record.Who = webmailAutoWaiting, reason, who
		record.Lookups++
		return webmailAutoLookupWait(*record, now)
	}
	record.Records, record.Peer, record.ManagedBy, record.Detail = nil, "", nil, ""
	switch check.State {
	case webmailAddressRefused:
		// Not reached: the name was chosen against the same rules.
		record.State, record.Reason, record.Who = webmailAutoNone, "no_name", webmailAutoWhoOwner
		return webmailAutoIdleWait
	case webmailAddressUnknown:
		return waiting("dns_unknown", webmailAutoWhoNobody)
	case webmailAddressElsewhere:
		return waiting("points_elsewhere", webmailAutoWhoOwner)
	case webmailAddressNotFound:
		switch {
		case check.Zone != nil:
			return p.webmailAutoZoneRecord(ctx, record, check, now, waiting)
		case check.PeerZone != nil:
			record.Records, record.Peer = check.Records, check.PeerZone.Server
			return waiting("record_needed_peer", webmailAutoWhoOwner)
		default:
			record.Records, record.ManagedBy = check.Records, check.ManagedBy
			return waiting("record_needed", webmailAutoWhoOwner)
		}
	}
	if !check.Ready {
		// Ready DNS, closed firewall ports.
		return waiting("firewall_closed", webmailAutoWhoOwner)
	}
	return p.webmailAutoEnable(ctx, record, check, now, waiting)
}

// webmailAutoZoneRecord adds the missing records to the zone this panel
// serves, once, through the zone's own record editor (the same handlers the
// card's "Add to the zone" sends to), then waits for public DNS.
func (p *Panel) webmailAutoZoneRecord(ctx context.Context, record *webmailAutoRecord, check webmailAddressCheck, now time.Time, waiting func(string, string) time.Duration) time.Duration {
	if record.RecordAddedAt != "" && record.Zone == check.Zone.Name {
		if added, err := time.Parse(time.RFC3339, record.RecordAddedAt); err == nil && now.Sub(added) >= webmailAutoZoneSeenWithin {
			return waiting("zone_not_seen", webmailAutoWhoOwner)
		}
		return waiting("dns_spreading", webmailAutoWhoNobody)
	}
	// The zone already holds something at the name: the owner's. Nothing is
	// added beside it; what it holds is for him to decide.
	held, err := p.webmailAutoZoneHolds(ctx, check.Zone.Name, check.Host)
	if err != nil {
		return waiting("dns_unknown", webmailAutoWhoNobody)
	}
	if len(held) > 0 {
		if webmailAutoZoneHoldsOnly(held, check.Records) {
			// Exactly this server's records, not public yet.
			record.Zone, record.RecordAddedAt = check.Zone.Name, now.Format(time.RFC3339)
			return waiting("dns_spreading", webmailAutoWhoNobody)
		}
		record.Zone, record.Records = check.Zone.Name, check.Records
		return waiting("zone_has_record", webmailAutoWhoOwner)
	}
	for _, item := range check.Records {
		status, detail := webmailAutoAddRecord(p, ctx, check.Zone, item)
		if status >= 200 && status < 300 {
			continue
		}
		record.Zone, record.Records = check.Zone.Name, check.Records
		record.State, record.Reason, record.Who, record.Detail = webmailAutoStopped, "record_refused", webmailAutoWhoOwner, boundedWebmailReason(detail)
		log.Printf("webmail address: the record %s was not added to %s: %d %s", item.Text, check.Zone.Name, status, detail)
		return webmailAutoIdleWait
	}
	record.Zone, record.RecordAddedAt = check.Zone.Name, now.Format(time.RFC3339)
	log.Printf("webmail address: the records for %s were added to the zone %s served here", check.Host, check.Zone.Name)
	return waiting("dns_spreading", webmailAutoWhoNobody)
}

type webmailAutoHeld struct{ Type, Content string }

func (p *Panel) webmailAutoZoneHolds(ctx context.Context, zone, host string) ([]webmailAutoHeld, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `
		SELECT r.type, r.content FROM pdns_records r JOIN pdns_domains d ON d.id = r.domain_id
		WHERE d.name = ? AND r.name = ?`, zone, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var held []webmailAutoHeld
	for rows.Next() {
		var item webmailAutoHeld
		if err := rows.Scan(&item.Type, &item.Content); err != nil {
			return nil, err
		}
		held = append(held, item)
	}
	return held, rows.Err()
}

func webmailAutoZoneHoldsOnly(held []webmailAutoHeld, records []webmailAddressDNSRecord) bool {
	for _, item := range held {
		ok := false
		for _, want := range records {
			if strings.EqualFold(item.Type, want.Type) && strings.TrimSpace(item.Content) == want.Content {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// addWebmailRecordThroughZoneEditor sends one record to the zone's own record
// editor, exactly the request the card's confirmed "Add to the zone" sends
// (webmailAddressRecords.ts confirmAddToZone), as the panel itself: the same
// handler, its publisher gate, its conflict and duplicate refusals and its
// publication. It answers the status and the editor's words.
func (p *Panel) addWebmailRecordThroughZoneEditor(ctx context.Context, zone *webmailAddressZone, record webmailAddressDNSRecord) (int, string) {
	body, _ := json.Marshal(map[string]any{"name": record.Name, "type": record.Type, "content": record.Content, "ttl": record.TTL, "prio": 0})
	request := httptest.NewRequest(http.MethodPost, zone.RecordsURL, strings.NewReader(string(body))).WithContext(ctx)
	request.Header.Set("Content-Type", "application/json")
	request.RemoteAddr = "127.0.0.1:0"
	recorder := httptest.NewRecorder()
	switch {
	case strings.HasPrefix(zone.RecordsURL, infrastructureDNSZonesPath+"/"):
		p.handleInfrastructureDNSZones(recorder, request)
	case strings.HasPrefix(zone.RecordsURL, "/api/v1/domains/"):
		p.handleDomainDNS(recorder, request)
	default:
		return http.StatusBadRequest, "the zone's record editor is not known"
	}
	var answer struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(recorder.Body.Bytes(), &answer)
	return recorder.Code, answer.Error
}

// webmailAutoEnable starts the one enable, within the bounds.
func (p *Panel) webmailAutoEnable(ctx context.Context, record *webmailAutoRecord, check webmailAddressCheck, now time.Time, waiting func(string, string) time.Duration) time.Duration {
	today := now.Format("2006-01-02")
	if record.Day != today {
		record.Day, record.Requests = today, 0
	}
	if record.Requests >= webmailAutoRequestsPerDay {
		record.State, record.Reason, record.Who = webmailAutoWaiting, "limit_today", webmailAutoWhoOwner
		return webmailAutoUntilTomorrow(now)
	}
	if notBefore, err := time.Parse(time.RFC3339, record.NotBefore); err == nil && now.Before(notBefore) {
		// The pause after the last enable: its own reason stays (a refusal,
		// or a result that was not known).
		if record.Reason != "certificate_refused" && record.Reason != "result_unknown" && record.Reason != "web_server" {
			record.Reason = "result_unknown"
			if record.Refusals > 0 {
				record.Reason = "certificate_refused"
			}
		}
		record.State = webmailAutoWaiting
		if record.Reason == "web_server" {
			record.Who = webmailAutoWhoOwner
		} else if record.Who == "" || record.Reason == "result_unknown" {
			record.Who = webmailAutoWhoNobody
		}
		if record.Refusals > 1 && record.Reason == "certificate_refused" {
			record.Who = webmailAutoWhoOwner
		}
		return notBefore.Sub(now)
	}
	if _, degraded := p.subsystemDegraded(degradedSubsystemServiceOperations); degraded {
		return waiting("busy", webmailAutoWhoNobody)
	}
	release, refusal, err := p.admitServiceMutation(ctx)
	if err != nil || refusal != "" {
		return waiting("busy", webmailAutoWhoNobody)
	}
	requestID, err := newServiceOperationID()
	if err != nil {
		release()
		return waiting("busy", webmailAutoWhoNobody)
	}
	// The request is counted before it starts: a stop in between can never
	// make the panel ask more often than the bound.
	record.Requests++
	record.State, record.Reason, record.Who, record.OperationID = webmailAutoWorking, "", webmailAutoWhoNobody, ""
	if err := p.saveWebmailAutoRecord(ctx, *record); err != nil {
		release()
		record.Requests--
		return waiting("busy", webmailAutoWhoNobody)
	}
	op, err := p.launchWebmailAddressEnable(ctx, check, requestID, serviceOperationActor{}, p.webmailAutoCertificateEmail(ctx), true, release)
	if err != nil {
		log.Printf("webmail address: the panel could not start giving webmail the address %s: %v", check.Host, err)
		return waiting("busy", webmailAutoWhoNobody)
	}
	record.OperationID = op.ID
	log.Printf("webmail address: the panel gives webmail the address %s by itself (operation %s)", check.Host, op.ID)
	return webmailAutoWorkingWait
}

func webmailAutoUntilTomorrow(now time.Time) time.Duration {
	next := time.Date(now.Year(), now.Month(), now.Day(), 0, 10, 0, 0, time.UTC).Add(24 * time.Hour)
	return next.Sub(now)
}

// webmailAutoCertificateEmail is the first administrator's own email for
// certbot's account (the person's enable uses the signed-in one's).
func (p *Panel) webmailAutoCertificateEmail(ctx context.Context) string {
	var id int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT id FROM users WHERE role = 'admin' ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		return ""
	}
	return p.certificateEmailFor(ctx, id)
}

// The Agent's refusals that pass by themselves (the name not reached yet, the
// authority's refusal, a proof that did not answer, a busy server); any other
// stops the automatic way until the owner acts or webmail is installed again.
var webmailAutoPassingCodes = map[string]bool{
	"CERTIFICATE_FAILED": true, "CHALLENGE_UNREACHABLE": true, "PROOF_FAILED": true, "BUSY": true,
}

// absorbWebmailAutoOperation reads the end of the enable the worker started.
func (p *Panel) absorbWebmailAutoOperation(ctx context.Context, record webmailAutoRecord, op serviceOperation, now time.Time) webmailAutoRecord {
	record.OperationID = ""
	record.Records, record.Peer, record.ManagedBy, record.Detail = nil, "", nil, ""
	if op.Status == serviceOperationSucceeded {
		record.State, record.Reason, record.Who, record.Refusals, record.NotBefore = webmailAutoDone, "", "", 0, ""
		_ = p.saveWebmailAutoRecord(ctx, record)
		return record
	}
	var result struct {
		Outcome string `json:"outcome"`
		Code    string `json:"code"`
		Reason  string `json:"reason"`
	}
	_ = json.Unmarshal(op.Result, &result)
	if _, ok := p.webmailAddress(ctx); ok {
		record.State, record.Reason, record.Who = webmailAutoDone, "", ""
		_ = p.saveWebmailAutoRecord(ctx, record)
		return record
	}
	reason := boundedWebmailReason(result.Reason)
	if reason == "" && op.Error != nil {
		reason = boundedWebmailReason(op.Error.Message)
	}
	switch {
	case result.Outcome == "rollback_failed":
		// The web server file could not be put back: the owner's, at once.
		record.State, record.Reason, record.Who, record.Detail = webmailAutoStopped, "refused", webmailAutoWhoOwner, strings.TrimSpace("ROLLBACK_FAILED: "+reason)
	case result.Outcome == "not_enabled" && result.Code == "NGINX_UNAVAILABLE":
		// The web server is not running (refused before the authority is
		// asked): the owner starts it; the panel looks again after a pause,
		// within the day's bound.
		record.State, record.Reason, record.Who, record.Detail = webmailAutoWaiting, "web_server", webmailAutoWhoOwner, reason
		record.NotBefore = now.Add(webmailAutoRefusalWaits[0]).Format(time.RFC3339)
	case result.Outcome == "not_enabled" && webmailAutoPassingCodes[result.Code]:
		// Refused for now (the authority, the name not reached yet, the
		// proof): asked again after a growing pause, within the day's bound;
		// from the second refusal in a row the owner is told what to check.
		record.Refusals++
		record.State, record.Reason, record.Detail = webmailAutoWaiting, "certificate_refused", reason
		record.Who = webmailAutoWhoNobody
		if record.Refusals > 1 {
			record.Who = webmailAutoWhoOwner
		}
		if record.Refusals <= len(webmailAutoRefusalWaits) {
			record.NotBefore = now.Add(webmailAutoRefusalWaits[record.Refusals-1]).Format(time.RFC3339)
		} else {
			record.NotBefore = now.Add(webmailAutoUntilTomorrow(now)).Format(time.RFC3339)
		}
	case result.Outcome == "not_enabled":
		// A refusal that does not pass by itself (a web server file the owner
		// changed is kept, the name is in use, the web server is not Nginx,
		// PHP or certbot missing): the owner's; nothing is asked again.
		record.State, record.Reason, record.Who, record.Detail = webmailAutoStopped, "refused", webmailAutoWhoOwner, reason
		if result.Code != "" {
			record.Detail = boundedWebmailReason(result.Code + ": " + reason)
		}
	default:
		// The result is not known, or the run could not start on the server
		// (busy, the Agent away): the next pass reads the server again.
		record.State, record.Reason, record.Who = webmailAutoWaiting, "result_unknown", webmailAutoWhoNobody
		record.NotBefore = now.Add(10 * time.Minute).Format(time.RFC3339)
	}
	_ = p.saveWebmailAutoRecord(ctx, record)
	return record
}

// --- What the screens read (nothing here starts anything) ---

// webmailAutoView is the panel's own giving of webmail's address, as the card,
// the Components row and the setup's ready screen read it.
type webmailAutoView struct {
	State     string                    `json:"state"`
	Host      string                    `json:"host,omitempty"`
	Reason    string                    `json:"reason,omitempty"`
	Who       string                    `json:"who,omitempty"`
	Detail    string                    `json:"detail,omitempty"`
	Records   []webmailAddressDNSRecord `json:"records,omitempty"`
	Peer      string                    `json:"peer,omitempty"`
	ManagedBy *webmailAddressManagedBy  `json:"managed_by,omitempty"`
	Zone      string                    `json:"zone,omitempty"`
	NextAt    string                    `json:"next_at,omitempty"`
}

func (p *Panel) webmailAutoViewFor(ctx context.Context) webmailAutoView {
	if _, ok := p.webmailAddress(ctx); ok {
		return webmailAutoView{State: webmailAutoDone}
	}
	if choice, removed := p.webmailOwnerRemoved(ctx); removed {
		return webmailAutoView{State: webmailAutoRemoved, Host: choice.Host}
	}
	if !webmailAutoLicensed(p, ctx) {
		return webmailAutoView{State: webmailAutoOff}
	}
	// Webmail not installed: nothing is being given (lab, 20 Dec 2026: the
	// view said "pending" after Roundcube was uninstalled).
	if installed := webmailAutoInstalled(p, ctx); installed != nil && !installed["roundcube"] {
		return webmailAutoView{State: webmailAutoOff}
	}
	record := p.readWebmailAutoRecord(ctx)
	switch record.State {
	case webmailAutoWorking, webmailAutoWaiting, webmailAutoStopped, webmailAutoNone:
	default:
		return webmailAutoView{State: webmailAutoPending}
	}
	view := webmailAutoView{
		State: record.State, Host: record.Host, Reason: record.Reason, Who: record.Who, Detail: record.Detail,
		Records: record.Records, Peer: record.Peer, ManagedBy: record.ManagedBy, Zone: record.Zone, NextAt: record.NextAt,
	}
	if record.State == webmailAutoWaiting && record.NotBefore != "" && (record.Reason == "certificate_refused" || record.Reason == "result_unknown" || record.Reason == "web_server") {
		view.NextAt = record.NotBefore
	}
	return view
}

// webmailAutoProblems: Problems now names the owner's part only. Waiting that
// needs nobody is not a problem; the owner's removal is his choice.
func (p *Panel) webmailAutoProblems(ctx context.Context) []monitoringProblem {
	if installed := webmailAutoInstalled(p, ctx); installed == nil || !installed["roundcube"] {
		return nil
	}
	view := p.webmailAutoViewFor(ctx)
	switch {
	case view.State == webmailAutoNone && view.Reason == "apache":
		// A stated refusal (D-055), not something the owner can finish here.
		return nil
	case view.State == webmailAutoNone,
		(view.State == webmailAutoWaiting || view.State == webmailAutoStopped) && view.Who == webmailAutoWhoOwner:
	default:
		return nil
	}
	return []monitoringProblem{{
		Key: "webmail_address_waiting:" + view.Host, Kind: "webmail_address_waiting", Severity: "warning", Actor: "server_owner",
		Subject: view.Host, Reason: view.Reason, Name: view.Detail,
		Action: monitoringProblemAction{Kind: "open", To: "/components/roundcube"},
	}}
}

// webmailAutoSummary is the Components row's short form of the same.
func (p *Panel) webmailAutoSummary(ctx context.Context) map[string]string {
	view := p.webmailAutoViewFor(ctx)
	summary := map[string]string{"state": view.State}
	for key, value := range map[string]string{"host": view.Host, "reason": view.Reason, "who": view.Who} {
		if value != "" {
			summary[key] = value
		}
	}
	return summary
}
