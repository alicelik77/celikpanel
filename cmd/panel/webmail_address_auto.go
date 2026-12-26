package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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
// the mail host name the owner or the setup saved, otherwise "webmail." + the
// domain of the panel's host name when the panel has a record of owning that
// domain (the setup's main domain, or an infrastructure zone the panel host
// lies in); neither may be one of the names the panel itself answers on. The
// work is EXACTLY the person's: the same read-only check
// (checkWebmailAddressFor), the record added through the zone's own record
// editor where this panel serves the zone and an administrator owns it
// (handleInfrastructureDNSZones and handleDomainDNS, the endpoints the card's
// "Add to the zone" calls), and the same durable enable
// (launchWebmailAddressEnable: the Agent's certificate, web server file,
// Roundcube's lines and proof). There is no second path.
//
// What cannot finish yet is a waiting state with its reason and who acts:
// nobody while DNS spreads (the panel looks again by itself), the owner when a
// record must be added at his DNS provider, when the name points elsewhere,
// when the firewall is closed. The certificate authority is asked only after
// the panel's own look-up has seen the name reach this server, and at most
// webmailAutoRequestsPerDay times a UTC day in all (a try that ended before
// the authority was asked does not count; it has its own bounded wait).
// Nothing that reads (a page, a poll, Problems now) starts anything: only the
// one worker below does (D-024).
//
// Every read the automatic way acts on reports its error: a pass that cannot
// read stops and tries later; a failed read never looks like "no address" or
// "not removed". After the service-mutation admission (under the lease) the
// address, the owner's choice and the newest webmail address operation are
// read again; anything changed since the pass began starts nothing. Only a
// person's own action ends the owner's removal.
//
// The state is recorded in panel_settings (no schema change): the worker's
// record (settingWebmailAddressAuto, version 1) and the owner's choice
// (settingWebmailOwnerChoice, version 1), which the panel never undoes by
// itself. Anything in either that is not exactly the panel's own record of a
// known version starts nothing. After a restart of the panel the worker
// carries on from the record; an enable a restart interrupted is first
// settled read-only by the existing recovery
// (reconcileInterruptedWebmailAddress) and its end is read here.
//
// Web postası adresini kendisi alır: ad yalnız panelin kayıtlarından gelir;
// iş, kişinin Denetle ve onayıyla aynı işlevlerden geçer; bekleme nedeni ve
// kimin işlem yapacağı söylenir; sertifika isteği günde birkaç kezle
// sınırlıdır; sahibin kaldırdığı adres yeniden verilmez; okunamayan kayıt
// hiçbir şey başlatmaz.

const (
	settingWebmailAddressAuto = "webmail_address_auto"
	settingWebmailOwnerChoice = "webmail_address_owner_choice"

	webmailAutoRecordVersion  = 1
	webmailOwnerChoiceVersion = 1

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
	// Another change holds the server, or a read failed: the pass is tried
	// again after this.
	webmailAutoBusyWait = 2 * time.Minute
	// The read-only look-ups while waiting: growing pauses, capped; after a
	// day of waiting, hourly.
	webmailAutoLookupWaits = []time.Duration{time.Minute, 2 * time.Minute, 5 * time.Minute, 10 * time.Minute, 15 * time.Minute, 30 * time.Minute}
	webmailAutoLookupSlow  = time.Hour
	webmailAutoSlowAfter   = 24 * time.Hour
	// Public DNS that cannot be asked is nobody's for this long from the
	// first look, then the owner's (the server's own resolvers may be at fault).
	webmailAutoDNSUnknownOwnerAfter = 24 * time.Hour
	// Certificate requests that reached the authority: at most this many a
	// UTC day for the automatic way in all, the next one only after a pause
	// that grows with each refusal.
	webmailAutoRequestsPerDay = 3
	webmailAutoRefusalWaits   = []time.Duration{30 * time.Minute, 2 * time.Hour}
	// Tries whose result is not known (or that were interrupted): at most
	// this many a UTC day, each followed by webmailAutoUnknownWait.
	webmailAutoUnknownsPerDay = 3
	webmailAutoUnknownWait    = 10 * time.Minute
	// The zone editor's temporary refusals (busy, catching up, a server
	// error): retried after the look-up pauses, at most this many times in a
	// row, then the owner's.
	webmailAutoZoneTries = 6
	// A record the panel added to a zone it serves that public DNS does not
	// show after this long needs the owner (the zone may not be delegated).
	webmailAutoZoneSeenWithin = 2 * time.Hour
	// Nothing to do, or nothing the panel can do by itself: looked at again
	// this rarely (an install, an address or mail host name change or a
	// restart look sooner).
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
	// The automatic way's setting read: it reports its error ("" and nil when
	// the row is absent). p.setting, which the rest of the panel uses, is not
	// changed. A seam for tests only.
	webmailAutoSetting = func(p *Panel, ctx context.Context, key string) (string, error) {
		var value string
		err := p.db.GetDB().QueryRowContext(ctx, `SELECT value FROM panel_settings WHERE key = ?`, key).Scan(&value)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return value, err
	}
	// Called between the pass's first read and the service-mutation
	// admission (a seam for tests only: the race).
	webmailAutoBeforeAdmit = func() {}
)

// webmailAutoRecord is the worker's record (version 1). Anything that is not
// this version is not read: it starts nothing.
type webmailAutoRecord struct {
	Version int    `json:"version"`
	State   string `json:"state"`
	Host    string `json:"host,omitempty"`
	Source  string `json:"source,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Who     string `json:"who,omitempty"`
	// ReasonSince: when the current reason was first seen.
	ReasonSince string `json:"reason_since,omitempty"`
	// Code: the server's refusal code, kept apart from the words (Detail,
	// the server's own bounded sentence); the screens word the code.
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Records: what must be added where the name's DNS lives (record_needed).
	Records   []webmailAddressDNSRecord `json:"records,omitempty"`
	Peer      string                    `json:"peer,omitempty"`
	ManagedBy *webmailAddressManagedBy  `json:"managed_by,omitempty"`
	// Zone and RecordAddedAt: the zone this panel serves that the records
	// were added to, and when; nothing already there is added twice.
	// ZoneTries: the zone editor's temporary refusals in a row.
	Zone          string `json:"zone,omitempty"`
	RecordAddedAt string `json:"record_added_at,omitempty"`
	ZoneTries     int    `json:"zone_tries,omitempty"`
	// FirewallUnknown: the last check could not read the firewall's state.
	FirewallUnknown bool `json:"firewall_unknown,omitempty"`
	// Day, Requests and Unknowns: on that UTC day, the certificate requests
	// that reached the authority and the tries whose result was not known,
	// for the automatic way in all (a changed name does not reset them). A
	// request is counted before it starts and given back when its end shows
	// the authority was not asked. Refusals: refused in a row.
	Day      string `json:"day,omitempty"`
	Requests int    `json:"requests,omitempty"`
	Unknowns int    `json:"unknowns,omitempty"`
	Refusals int    `json:"refusals,omitempty"`
	// NotBefore: no certificate request before this time.
	NotBefore string `json:"not_before,omitempty"`
	// RequestID: the enable this record follows, saved before it is launched
	// (intent first), so a stop in between is reconciled, never retried blind.
	RequestID string `json:"request_id,omitempty"`
	Lookups   int    `json:"lookups,omitempty"`
	Since     string `json:"since,omitempty"`
	NextAt    string `json:"next_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// webmailOwnerChoice is the owner's choice (version 1): "removed" (the panel
// gives webmail no address by itself) or "set" (an address was given since).
type webmailOwnerChoice struct {
	Version int    `json:"version"`
	Choice  string `json:"choice"`
	Host    string `json:"host,omitempty"`
	At      string `json:"at"`
}

// readWebmailAutoRecordStrict: the record, or unreadable when a row is there
// that is not exactly the panel's own record of the known version; a read
// that fails is an error.
func (p *Panel) readWebmailAutoRecordStrict(ctx context.Context) (webmailAutoRecord, bool, error) {
	raw, err := webmailAutoSetting(p, ctx, settingWebmailAddressAuto)
	if err != nil {
		return webmailAutoRecord{}, false, err
	}
	if raw == "" {
		return webmailAutoRecord{}, false, nil
	}
	var record webmailAutoRecord
	if json.Unmarshal([]byte(raw), &record) != nil || record.Version != webmailAutoRecordVersion {
		return webmailAutoRecord{}, true, nil
	}
	return record, false, nil
}

// readWebmailAutoRecord is the record as far as it can be read (tests).
func (p *Panel) readWebmailAutoRecord(ctx context.Context) webmailAutoRecord {
	record, _, _ := p.readWebmailAutoRecordStrict(ctx)
	return record
}

func (p *Panel) saveWebmailAutoRecord(ctx context.Context, record webmailAutoRecord) error {
	record.Version = webmailAutoRecordVersion
	record.UpdatedAt = webmailAutoNow().UTC().Format(time.RFC3339)
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = writeWaiting(ctx, p.db.GetDB(), setSettingStatement, settingWebmailAddressAuto, string(raw))
	return err
}

// webmailAutoSnapshot is what the automatic way acts on, read with reads that
// report their errors: the address row, the owner's choice row and the newest
// webmail address operation. Two snapshots are equal when nothing of it
// changed.
type webmailAutoSnapshot struct {
	address    string
	addressSet bool
	addressErr bool
	choice     string
	lastID     string
	lastKind   string
	lastStatus string
	lastHost   string
	lastAt     string
}

func (p *Panel) webmailAutoRead(ctx context.Context) (webmailAutoSnapshot, error) {
	var snap webmailAutoSnapshot
	raw, err := webmailAutoSetting(p, ctx, settingWebmailAddress)
	if err != nil {
		return snap, fmt.Errorf("read webmail's address: %w", err)
	}
	snap.address = raw
	if raw != "" {
		var value webmailAddressSetting
		host, hostErr := "", error(nil)
		if json.Unmarshal([]byte(raw), &value) == nil {
			host, hostErr = hostname.CanonicalFQDN(value.Host)
		}
		if host == "" || hostErr != nil || host != value.Host {
			return snap, errors.New("webmail's recorded address cannot be read")
		}
		snap.addressSet = true
	}
	if snap.choice, err = webmailAutoSetting(p, ctx, settingWebmailOwnerChoice); err != nil {
		return snap, fmt.Errorf("read the owner's choice: %w", err)
	}
	last, err := p.lastWebmailAddressOperation(ctx)
	if err != nil {
		return snap, fmt.Errorf("read the last webmail address operation: %w", err)
	}
	if last != nil {
		snap.lastID, snap.lastKind, snap.lastStatus, snap.lastHost, snap.lastAt = last.ID, last.Kind, last.Status, last.PackageName, last.FinishedAt
	}
	return snap, nil
}

// ownerChoice reads the owner's choice from the snapshot. Removed: the owner
// removed webmail's address and no person has given it one since, or the row
// is not exactly the panel's own "set" of the known version (unreadable: the
// screens say the record could not be read). With no row, a server whose last
// address operation was a removal that succeeded counts as removed too.
func (s webmailAutoSnapshot) ownerChoice() (choice webmailOwnerChoice, removed, unreadable bool) {
	if s.choice != "" {
		if json.Unmarshal([]byte(s.choice), &choice) != nil || choice.Version != webmailOwnerChoiceVersion || (choice.Choice != "set" && choice.Choice != "removed") {
			return webmailOwnerChoice{}, true, true
		}
		return choice, choice.Choice == "removed", false
	}
	if s.lastKind == serviceOperationKindWebmailAddressRemove && s.lastStatus == serviceOperationSucceeded {
		return webmailOwnerChoice{Version: webmailOwnerChoiceVersion, Choice: "removed", Host: s.lastHost, At: s.lastAt}, true, false
	}
	return webmailOwnerChoice{}, false, false
}

// webmailOwnerRemoved: the owner's removal decides; a choice that cannot be
// read counts as removed (nothing is assigned).
func (p *Panel) webmailOwnerRemoved(ctx context.Context) (webmailOwnerChoice, bool) {
	snap, err := p.webmailAutoRead(ctx)
	if err != nil {
		return webmailOwnerChoice{}, true
	}
	choice, removed, _ := snap.ownerChoice()
	return choice, removed
}

func (p *Panel) recordWebmailOwnerRemoved(ctx context.Context, host string) error {
	raw, err := json.Marshal(webmailOwnerChoice{Version: webmailOwnerChoiceVersion, Choice: "removed", Host: host, At: webmailAutoNow().UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	return p.setSetting(ctx, settingWebmailOwnerChoice, string(raw))
}

// clearWebmailOwnerRemoved: a person gave webmail an address; an earlier
// removal no longer decides anything. Only a person's own action calls it
// (runWebmailAddressEnable and the recovery of an enable that was not the
// panel's own); "set" is written (not a deleted row) so the history fallback
// above never reads an older removal again.
func (p *Panel) clearWebmailOwnerRemoved(ctx context.Context) {
	if p == nil || p.db == nil {
		return
	}
	raw, _ := json.Marshal(webmailOwnerChoice{Version: webmailOwnerChoiceVersion, Choice: "set", At: webmailAutoNow().UTC().Format(time.RFC3339)})
	if err := p.setSetting(ctx, settingWebmailOwnerChoice, string(raw)); err != nil {
		log.Printf("webmail address: the owner's choice could not be recorded: %v", err)
	}
}

// webmailAutoNames are the panel's records the name is chosen from: the mail
// host name the owner or the setup saved, the panel's host name, the domains
// the panel has a record of owning, and every name the panel can know from
// its records that it answers on itself (own): its certificate's names, the
// setup's panel host name and the system's own fully qualified host name. A
// name the browser used is no record; the manual check adds it, this one
// cannot. Any read that fails is an error: the pass stops.
type webmailAutoNames struct {
	mail  string
	panel string
	owned []string
	own   []string
}

func (p *Panel) webmailAutoNamesFor(ctx context.Context) (webmailAutoNames, error) {
	var names webmailAutoNames
	setup, err := p.loadServerSetup(ctx)
	if err != nil {
		return names, err
	}
	saved, err := webmailAutoSetting(p, ctx, settingMailHostname)
	if err != nil {
		return names, fmt.Errorf("read the mail host name: %w", err)
	}
	if canonical, err := hostname.CanonicalFQDN(strings.TrimSpace(saved)); err == nil {
		names.mail = canonical
	}
	names.own = p.panelOwnNames(nil)
	recorded := []string{webmailAutoPanelCertHost(), setup.Draft.PanelDomain}
	if system, err := readMailProfileHostname(); err == nil {
		recorded = append(recorded, system)
	}
	for _, raw := range recorded {
		if canonical, err := hostname.CanonicalFQDN(strings.TrimSpace(raw)); err == nil && !slices.Contains(names.own, canonical) {
			names.own = append(names.own, canonical)
		}
	}
	names.panel = webmailAutoPanelCertHost()
	if names.panel == "" {
		if canonical, err := hostname.CanonicalFQDN(strings.TrimSpace(setup.Draft.PanelDomain)); err == nil {
			names.panel = canonical
		}
	}
	if names.owned, err = p.webmailOwnedDomains(ctx, setup.Draft.MainDomain, names.panel); err != nil {
		return names, err
	}
	return names, nil
}

// webmailOwnedDomains: the domains the panel has a record of owning that
// matter for host: the setup's main domain, and every infrastructure zone of
// this panel that host lies in (the setup's verified ownership record).
func (p *Panel) webmailOwnedDomains(ctx context.Context, mainDomain, host string) ([]string, error) {
	var owned []string
	if canonical, err := hostname.CanonicalFQDN(strings.TrimSpace(mainDomain)); err == nil {
		owned = append(owned, canonical)
	}
	if host == "" {
		return owned, nil
	}
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT name FROM pdns_domains`)
	if err != nil {
		return nil, err
	}
	var zones []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		name = strings.ToLower(strings.TrimSuffix(name, "."))
		if host == name || strings.HasSuffix(host, "."+name) {
			zones = append(zones, name)
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for _, zone := range zones {
		infrastructure, err := p.isInfrastructureDNSZone(ctx, zone)
		if err != nil {
			return nil, err
		}
		if infrastructure && !slices.Contains(owned, zone) {
			owned = append(owned, zone)
		}
	}
	return owned, nil
}

// webmailOwnsParent: parent is a domain the panel has a record of owning, or
// lies inside one. No public-suffix list is a dependency of this repository;
// the ownership record is what keeps "webmail." + a public suffix out.
func webmailOwnsParent(parent string, owned []string) bool {
	if !strings.Contains(parent, ".") {
		return false
	}
	for _, domain := range owned {
		if domain != "" && strings.Contains(domain, ".") && (parent == domain || strings.HasSuffix(parent, "."+domain)) {
			return true
		}
	}
	return false
}

// webmailAutoName chooses the name: the mail host name the owner or the
// setup saved when it is not one of the panel's own names, otherwise
// "webmail." + the domain of the panel's host name when the panel has a
// record of owning that domain and the name is not one of them; "" when
// neither gives a usable name.
func webmailAutoName(names webmailAutoNames) (string, string) {
	if host, err := hostname.CanonicalFQDN(names.mail); err == nil && !slices.Contains(names.own, host) {
		return host, webmailAutoSourceMail
	}
	if panel, err := hostname.CanonicalFQDN(names.panel); err == nil {
		parent := parentDomain(panel)
		if webmailOwnsParent(parent, names.owned) {
			if host, err := hostname.CanonicalFQDN("webmail." + parent); err == nil && !slices.Contains(names.own, host) {
				return host, webmailAutoSourcePanel
			}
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

// webmailAutoRun is one pass: what it read first, and abort when a later read
// found it changed (or could not read): nothing is then recorded.
type webmailAutoRun struct {
	snap  webmailAutoSnapshot
	abort bool
}

// unchanged reads again and compares with the pass's first read.
func (p *Panel) webmailAutoUnchanged(ctx context.Context, run *webmailAutoRun) bool {
	again, err := p.webmailAutoRead(ctx)
	if err != nil {
		log.Printf("webmail address: the panel could not read again before a change, so it changes nothing now: %v", err)
		run.abort = true
		return false
	}
	if again != run.snap {
		log.Printf("webmail address: webmail's address, the owner's choice or an operation changed during the panel's own pass; it changes nothing now")
		run.abort = true
		return false
	}
	return true
}

// webmailAutoPass is one pass: it reads, and starts at most one change (the
// records added to a zone this panel serves, or one enable). It returns when
// the next pass should run.
func (p *Panel) webmailAutoPass(ctx context.Context) time.Duration {
	if p == nil || p.db == nil {
		return webmailAutoIdleWait
	}
	p.webmailAuto.passMu.Lock()
	defer p.webmailAuto.passMu.Unlock()
	now := webmailAutoNow().UTC()
	fresh := p.takeWebmailAutoFresh()

	snap, err := p.webmailAutoRead(ctx)
	if err != nil {
		log.Printf("webmail address: the panel's own pass could not read, so it waits: %v", err)
		return webmailAutoBusyWait
	}
	record, unreadable, err := p.readWebmailAutoRecordStrict(ctx)
	if err != nil {
		log.Printf("webmail address: the panel's own record could not be read, so it waits: %v", err)
		return webmailAutoBusyWait
	}
	if snap.addressSet {
		if !unreadable && (record.State != webmailAutoDone || record.Reason != "" || record.RequestID != "") {
			record.State, record.Reason, record.Who, record.Code, record.Detail, record.Records, record.Peer, record.ManagedBy = webmailAutoDone, "", "", "", "", nil, "", nil
			record.RequestID = ""
			_ = p.saveWebmailAutoRecord(ctx, record)
		}
		return webmailAutoIdleWait
	}
	if _, removed, _ := snap.ownerChoice(); removed {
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
	// A record that is not the panel's own of the known version starts
	// nothing; the screens say so and offer the owner's own action.
	if unreadable {
		return webmailAutoIdleWait
	}
	// D-055: webmail runs behind nginx. On a server whose web server is
	// Apache it stays refused with its reason and nothing is assigned.
	if installed["apache"] && !installed["nginx"] && record.RequestID == "" {
		if record.State != webmailAutoNone || record.Reason != "apache" {
			record = webmailAutoRecord{State: webmailAutoNone, Reason: "apache", Who: webmailAutoWhoOwner, Since: now.Format(time.RFC3339), Day: record.Day, Requests: record.Requests, Unknowns: record.Unknowns}
			_ = p.saveWebmailAutoRecord(ctx, record)
		}
		return webmailAutoIdleWait
	}
	// An enable this worker started (or meant to start): its end is read
	// from its durable row, whoever finished it (the run, or the recovery
	// after a restart). A row that is not there is a result that is not known.
	if record.RequestID != "" {
		op, err := p.serviceOperationByRequestID(ctx, record.RequestID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			record = p.absorbWebmailAutoOperation(ctx, record, serviceOperation{Status: serviceOperationFailed}, now)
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
		}
		if record.State == webmailAutoDone {
			return webmailAutoIdleWait
		}
	}
	// A person's enable or removal running now: the pass waits for it.
	if snap.lastStatus == serviceOperationQueued || snap.lastStatus == serviceOperationRunning {
		return webmailAutoWorkingWait
	}

	names, err := p.webmailAutoNamesFor(ctx)
	if err != nil {
		log.Printf("webmail address: the panel's names could not be read, so it waits: %v", err)
		return webmailAutoBusyWait
	}
	host, source := webmailAutoName(names)
	if host == "" {
		if record.State != webmailAutoNone || record.Reason != "no_name" {
			record = webmailAutoRecord{State: webmailAutoNone, Reason: "no_name", Who: webmailAutoWhoOwner, Since: now.Format(time.RFC3339), Day: record.Day, Requests: record.Requests, Unknowns: record.Unknowns}
			_ = p.saveWebmailAutoRecord(ctx, record)
		}
		return webmailAutoIdleWait
	}
	if record.Host != host {
		// A new name starts afresh; the day's counts are the automatic way's
		// own, not the name's.
		record = webmailAutoRecord{Host: host, Source: source, Since: now.Format(time.RFC3339), Day: record.Day, Requests: record.Requests, Unknowns: record.Unknowns}
	}
	if record.State == webmailAutoStopped && !fresh {
		return webmailAutoIdleWait
	}
	if fresh && record.State == webmailAutoStopped {
		record.State, record.Reason, record.Code, record.Detail, record.Lookups, record.ZoneTries = "", "", "", "", 0, 0
	}

	run := &webmailAutoRun{snap: snap}
	check := p.checkWebmailAddressFor(ctx, names.own, host)
	wait := p.webmailAutoFollowCheck(ctx, run, &record, check, now)
	if run.abort {
		return wait
	}
	record.NextAt = now.Add(wait).Format(time.RFC3339)
	if err := p.saveWebmailAutoRecord(ctx, record); err != nil {
		log.Printf("webmail address: the panel's own record could not be saved: %v", err)
	}
	return wait
}

// The reasons of a pause after an enable ended: the pause keeps its reason.
var webmailAutoPauseReasons = map[string]bool{"certificate_refused": true, "result_unknown": true, "interrupted": true, "web_server": true, "busy": true}

// webmailAutoFollowCheck acts on one check, exactly as the card's buttons
// would after it, and records the state.
func (p *Panel) webmailAutoFollowCheck(ctx context.Context, run *webmailAutoRun, record *webmailAutoRecord, check webmailAddressCheck, now time.Time) time.Duration {
	prev := *record
	waiting := func(reason, who string) time.Duration {
		if record.Reason != reason || record.State != webmailAutoWaiting {
			record.Lookups = 0
			record.ReasonSince = now.Format(time.RFC3339)
		}
		record.State, record.Reason, record.Who = webmailAutoWaiting, reason, who
		record.Lookups++
		return webmailAutoLookupWait(*record, now)
	}
	record.Records, record.Peer, record.ManagedBy, record.Code, record.Detail = nil, "", nil, "", ""
	record.FirewallUnknown = check.Firewall.State == "unknown"
	switch check.State {
	case webmailAddressRefused:
		// Not reached: the name was chosen against the same rules.
		record.State, record.Reason, record.Who = webmailAutoNone, "no_name", webmailAutoWhoOwner
		return webmailAutoIdleWait
	case webmailAddressUnknown:
		if check.Code == "server_address_unknown" {
			// This server's own public address could not be read: the
			// owner's (the manual Check's guidance).
			return waiting("server_address_unknown", webmailAutoWhoOwner)
		}
		wait := waiting("dns_unknown", webmailAutoWhoNobody)
		if since, err := time.Parse(time.RFC3339, record.ReasonSince); err == nil && now.Sub(since) >= webmailAutoDNSUnknownOwnerAfter {
			record.Who = webmailAutoWhoOwner
		}
		return wait
	case webmailAddressElsewhere:
		return waiting("points_elsewhere", webmailAutoWhoOwner)
	case webmailAddressNotFound:
		switch {
		case check.Zone != nil:
			return p.webmailAutoZoneRecord(ctx, run, record, check, now, waiting)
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
	return p.webmailAutoEnable(ctx, run, record, prev, check, now, waiting)
}

// webmailAutoMayWriteZone: the automatic way writes only into an
// infrastructure zone of this panel or the zone of a domain an administrator
// owns; a reseller's or a customer's zone is shown to the owner instead.
func (p *Panel) webmailAutoMayWriteZone(ctx context.Context, zone string) (bool, error) {
	infrastructure, err := p.isInfrastructureDNSZone(ctx, zone)
	if err != nil || infrastructure {
		return infrastructure, err
	}
	var role string
	err = p.db.GetDB().QueryRowContext(ctx, `
		SELECT u.role FROM domains d
		JOIN subscriptions s ON s.id = d.subscription_id
		JOIN users u ON u.id = s.owner_id
		WHERE d.name = ?`, zone).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil && role == roleAdmin, err
}

// webmailAutoZoneRecord adds the missing records to the zone this panel
// serves, through the zone's own record editor (the same handlers the card's
// "Add to the zone" sends to), then waits for public DNS. A record already
// there is never added again; a set that got in only partly is completed.
func (p *Panel) webmailAutoZoneRecord(ctx context.Context, run *webmailAutoRun, record *webmailAutoRecord, check webmailAddressCheck, now time.Time, waiting func(string, string) time.Duration) time.Duration {
	zone := check.Zone
	if record.RecordAddedAt != "" && record.Zone == zone.Name {
		if added, err := time.Parse(time.RFC3339, record.RecordAddedAt); err == nil && now.Sub(added) >= webmailAutoZoneSeenWithin {
			return waiting("zone_not_seen", webmailAutoWhoOwner)
		}
		return waiting("dns_spreading", webmailAutoWhoNobody)
	}
	held, err := p.webmailAutoZoneHolds(ctx, zone.Name, check.Host)
	if err != nil {
		log.Printf("webmail address: the zone %s could not be read: %v", zone.Name, err)
		record.Zone = zone.Name
		return waiting("zone_busy", webmailAutoWhoNobody)
	}
	missing, foreign := webmailAutoZoneMissing(held, check.Records)
	if foreign {
		// The zone holds something else at the name: the owner's. Nothing is
		// added beside it; what it holds is for him to decide.
		record.Zone, record.Records = zone.Name, check.Records
		return waiting("zone_has_record", webmailAutoWhoOwner)
	}
	if len(missing) == 0 {
		// Exactly this server's records, not public yet.
		record.Zone, record.RecordAddedAt, record.ZoneTries = zone.Name, now.Format(time.RFC3339), 0
		return waiting("dns_spreading", webmailAutoWhoNobody)
	}
	mayWrite, err := p.webmailAutoMayWriteZone(ctx, zone.Name)
	if err != nil {
		log.Printf("webmail address: the owner of the zone %s could not be read: %v", zone.Name, err)
		record.Zone = zone.Name
		return waiting("zone_busy", webmailAutoWhoNobody)
	}
	if !mayWrite {
		record.Zone, record.Records = zone.Name, check.Records
		return waiting("record_needed_zone", webmailAutoWhoOwner)
	}
	// No zone write while the first setup is still changing the server.
	if mutating, err := p.serverSetupExecutionMutating(ctx); err != nil || mutating {
		return waiting("busy", webmailAutoWhoNobody)
	}
	if !p.webmailAutoUnchanged(ctx, run) {
		return webmailAutoBusyWait
	}
	for _, item := range missing {
		status, detail := webmailAutoAddRecord(p, ctx, zone, item)
		if status >= 200 && status < 300 {
			p.auditServiceOperation(withAuditDetails(ctx, map[string]any{
				"component": "roundcube", "automatic": true, "by": "the panel itself",
				"zone": zone.Name, "name": item.Name, "type": item.Type, "content": item.Content, "ttl": item.TTL,
			}), serviceOperationActor{}, "webmail.address.dns_record.added:"+check.Host)
			continue
		}
		record.Zone, record.Records = zone.Name, check.Records
		log.Printf("webmail address: the record %s was not added to %s: %d %s", item.Text, zone.Name, status, detail)
		if webmailAutoZoneTemporary(status) && record.ZoneTries < webmailAutoZoneTries {
			// Busy, catching up, an engine change or a server error: the next
			// pass reads the zone again and adds only what is still missing.
			record.ZoneTries++
			return waiting("zone_busy", webmailAutoWhoNobody)
		}
		record.State, record.Reason, record.Who, record.Detail = webmailAutoStopped, "record_refused", webmailAutoWhoOwner, boundedWebmailReason(detail)
		return webmailAutoIdleWait
	}
	record.Zone, record.RecordAddedAt, record.ZoneTries = zone.Name, now.Format(time.RFC3339), 0
	log.Printf("webmail address: the records for %s were added to the zone %s served here", check.Host, zone.Name)
	return waiting("dns_spreading", webmailAutoWhoNobody)
}

// webmailAutoZoneTemporary: a refusal of the zone editor that passes by
// itself. A conflict (409) is read again on the next pass: a record that
// is there then is either this server's (complete) or the owner's (his).
func webmailAutoZoneTemporary(status int) bool {
	return status >= 500 || status == http.StatusConflict || status == http.StatusLocked || status == http.StatusTooManyRequests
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

// webmailAutoZoneMissing: the wanted records the zone does not hold yet, and
// whether it holds anything else at the name (foreign).
func webmailAutoZoneMissing(held []webmailAutoHeld, records []webmailAddressDNSRecord) (missing []webmailAddressDNSRecord, foreign bool) {
	is := func(item webmailAutoHeld, want webmailAddressDNSRecord) bool {
		return strings.EqualFold(item.Type, want.Type) && strings.TrimSpace(item.Content) == want.Content
	}
	for _, item := range held {
		if !slices.ContainsFunc(records, func(want webmailAddressDNSRecord) bool { return is(item, want) }) {
			return nil, true
		}
	}
	for _, want := range records {
		if !slices.ContainsFunc(held, func(item webmailAutoHeld) bool { return is(item, want) }) {
			missing = append(missing, want)
		}
	}
	return missing, false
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
func (p *Panel) webmailAutoEnable(ctx context.Context, run *webmailAutoRun, record *webmailAutoRecord, prev webmailAutoRecord, check webmailAddressCheck, now time.Time, waiting func(string, string) time.Duration) time.Duration {
	today := now.Format("2006-01-02")
	if record.Day != today {
		record.Day, record.Requests, record.Unknowns = today, 0, 0
	}
	if record.Requests >= webmailAutoRequestsPerDay {
		// Said only when it is true: three requests that reached the
		// certificate authority today.
		record.State, record.Reason, record.Who = webmailAutoWaiting, "limit_today", webmailAutoWhoOwner
		return webmailAutoUntilTomorrow(now)
	}
	if record.Unknowns >= webmailAutoUnknownsPerDay {
		record.State, record.Reason, record.Who = webmailAutoWaiting, "result_unknown", webmailAutoWhoNobody
		return webmailAutoUntilTomorrow(now)
	}
	if notBefore, err := time.Parse(time.RFC3339, record.NotBefore); err == nil && now.Before(notBefore) {
		// The pause after the last enable keeps its reason, who acts and the
		// server's words.
		if prev.State == webmailAutoWaiting && webmailAutoPauseReasons[prev.Reason] {
			record.Reason, record.Who, record.Code, record.Detail = prev.Reason, prev.Who, prev.Code, prev.Detail
		} else {
			record.Reason, record.Who = "result_unknown", webmailAutoWhoNobody
		}
		record.State = webmailAutoWaiting
		return notBefore.Sub(now)
	}
	if _, degraded := p.subsystemDegraded(degradedSubsystemServiceOperations); degraded {
		return waiting("busy", webmailAutoWhoNobody)
	}
	webmailAutoBeforeAdmit()
	release, refusal, err := p.admitServiceMutation(ctx)
	if err != nil || refusal != "" {
		return waiting("busy", webmailAutoWhoNobody)
	}
	// Under the lease: the address, the owner's choice and the newest
	// operation are read again; anything changed (or unreadable) starts
	// nothing and records nothing.
	if !p.webmailAutoUnchanged(ctx, run) {
		release()
		return webmailAutoBusyWait
	}
	requestID, err := newServiceOperationID()
	if err != nil {
		release()
		return waiting("busy", webmailAutoWhoNobody)
	}
	// Intent first: the request is counted and its id recorded before it is
	// launched, so a stop in between is reconciled, never retried blind.
	record.Requests++
	record.State, record.Reason, record.Who, record.RequestID = webmailAutoWorking, "", webmailAutoWhoNobody, requestID
	if err := p.saveWebmailAutoRecord(ctx, *record); err != nil {
		release()
		record.Requests--
		record.RequestID = ""
		return waiting("busy", webmailAutoWhoNobody)
	}
	op, err := p.launchWebmailAddressEnable(ctx, check, requestID, serviceOperationActor{}, p.webmailAutoCertificateEmail(ctx), true, release)
	if err != nil {
		// The next pass finds no row for the id: a result that is not known,
		// with its bounded wait.
		log.Printf("webmail address: the panel could not start giving webmail the address %s: %v", check.Host, err)
		return webmailAutoWorkingWait
	}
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

// The Agent's refusals that pass by themselves (the authority's refusal, the
// name not reached yet on port 80, a proof that did not answer); any other
// stops the automatic way until the owner acts or webmail is installed again.
var webmailAutoPassingCodes = map[string]bool{
	"CERTIFICATE_FAILED": true, "CHALLENGE_UNREACHABLE": true, "PROOF_FAILED": true,
}

// absorbWebmailAutoOperation reads the end of the enable the worker started.
func (p *Panel) absorbWebmailAutoOperation(ctx context.Context, record webmailAutoRecord, op serviceOperation, now time.Time) webmailAutoRecord {
	record.RequestID = ""
	record.Records, record.Peer, record.ManagedBy, record.Code, record.Detail = nil, "", nil, "", ""
	var result struct {
		Outcome           string `json:"outcome"`
		Code              string `json:"code"`
		Reason            string `json:"reason"`
		CertificateIssued bool   `json:"certificate_issued"`
	}
	_ = json.Unmarshal(op.Result, &result)
	if op.Status == serviceOperationSucceeded {
		record.State, record.Reason, record.Who, record.Refusals, record.NotBefore = webmailAutoDone, "", "", 0, ""
		_ = p.saveWebmailAutoRecord(ctx, record)
		return record
	}
	// Only a try that reached the certificate authority counts against the
	// day's requests; the one counted before it started is given back.
	if !result.CertificateIssued && result.Code != "CERTIFICATE_FAILED" && record.Requests > 0 {
		record.Requests--
	}
	reason := boundedWebmailReason(result.Reason)
	if reason == "" && op.Error != nil {
		reason = boundedWebmailReason(op.Error.Message)
	}
	unknown := func(name string) {
		record.State, record.Reason, record.Who = webmailAutoWaiting, name, webmailAutoWhoNobody
		record.Unknowns++
		record.NotBefore = now.Add(webmailAutoUnknownWait).Format(time.RFC3339)
	}
	switch {
	case result.Outcome == "rollback_failed" || result.Code == "ROLLBACK_FAILED":
		// The web server file could not be put back: the owner's, at once.
		record.State, record.Reason, record.Who, record.Code, record.Detail = webmailAutoStopped, "refused", webmailAutoWhoOwner, "ROLLBACK_FAILED", reason
	case result.Outcome == "interrupted" || (op.Error != nil && op.Error.Code == "webmail_address_interrupted"):
		// A restart or a lost Agent contact interrupted it; the recovery read
		// the server's state. Said as interrupted; looked at again shortly.
		unknown("interrupted")
	case result.Outcome == "not_enabled" && result.Code == "NGINX_UNAVAILABLE":
		// The web server is not running (refused before the authority is
		// asked): the owner starts it; the panel looks again after a pause.
		record.State, record.Reason, record.Who, record.Code, record.Detail = webmailAutoWaiting, "web_server", webmailAutoWhoOwner, result.Code, reason
		record.NotBefore = now.Add(webmailAutoRefusalWaits[0]).Format(time.RFC3339)
	case result.Outcome == "not_enabled" && result.Code == "BUSY":
		// Another certificate operation ran on the server: nothing changed.
		record.State, record.Reason, record.Who, record.Code = webmailAutoWaiting, "busy", webmailAutoWhoNobody, result.Code
		record.NotBefore = now.Add(webmailAutoUnknownWait).Format(time.RFC3339)
	case result.Outcome == "not_enabled" && webmailAutoPassingCodes[result.Code]:
		// Refused for now (the authority, the name not reached yet, the
		// proof): asked again after a growing pause, within the day's bound;
		// from the second refusal in a row the owner is told what to check.
		record.Refusals++
		record.State, record.Reason, record.Code, record.Detail = webmailAutoWaiting, "certificate_refused", result.Code, reason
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
		// changed is kept, the name is in use, PHP or certbot missing): the
		// owner's; nothing is asked again. The code is kept apart from the
		// server's words; the screens word it.
		record.State, record.Reason, record.Who, record.Code, record.Detail = webmailAutoStopped, "refused", webmailAutoWhoOwner, result.Code, reason
	default:
		// The result is not known, the row is gone, or the run could not
		// start on the server (busy, the Agent away): the next pass reads
		// the server again, within the day's bound.
		unknown("result_unknown")
	}
	_ = p.saveWebmailAutoRecord(ctx, record)
	return record
}

// --- What the screens read (nothing here starts anything) ---

// webmailAutoView is the panel's own giving of webmail's address, as the card,
// the Components row and the setup's ready screen read it.
type webmailAutoView struct {
	State           string                    `json:"state"`
	Host            string                    `json:"host,omitempty"`
	Reason          string                    `json:"reason,omitempty"`
	Who             string                    `json:"who,omitempty"`
	Code            string                    `json:"code,omitempty"`
	Detail          string                    `json:"detail,omitempty"`
	Records         []webmailAddressDNSRecord `json:"records,omitempty"`
	Peer            string                    `json:"peer,omitempty"`
	ManagedBy       *webmailAddressManagedBy  `json:"managed_by,omitempty"`
	Zone            string                    `json:"zone,omitempty"`
	NextAt          string                    `json:"next_at,omitempty"`
	FirewallUnknown bool                      `json:"firewall_unknown,omitempty"`
}

func (p *Panel) webmailAutoViewFor(ctx context.Context) webmailAutoView {
	snap, err := p.webmailAutoRead(ctx)
	if err != nil {
		// Not known: nothing is claimed, the person's own form stays.
		return webmailAutoView{State: webmailAutoOff}
	}
	if snap.addressSet {
		return webmailAutoView{State: webmailAutoDone}
	}
	if choice, removed, unreadable := snap.ownerChoice(); removed {
		view := webmailAutoView{State: webmailAutoRemoved, Host: choice.Host}
		if unreadable {
			view.Reason = "choice_unreadable"
		}
		return view
	}
	if !webmailAutoLicensed(p, ctx) {
		return webmailAutoView{State: webmailAutoOff}
	}
	// Webmail not installed: nothing is being given (lab, 20 Dec 2026: the
	// view said "pending" after Roundcube was uninstalled).
	if installed := webmailAutoInstalled(p, ctx); installed != nil && !installed["roundcube"] {
		return webmailAutoView{State: webmailAutoOff}
	}
	record, unreadable, err := p.readWebmailAutoRecordStrict(ctx)
	if err != nil {
		return webmailAutoView{State: webmailAutoOff}
	}
	if unreadable {
		return webmailAutoView{State: webmailAutoStopped, Reason: "record_unreadable", Who: webmailAutoWhoOwner}
	}
	switch record.State {
	case webmailAutoWorking, webmailAutoWaiting, webmailAutoStopped, webmailAutoNone:
	default:
		return webmailAutoView{State: webmailAutoPending}
	}
	view := webmailAutoView{
		State: record.State, Host: record.Host, Reason: record.Reason, Who: record.Who, Code: record.Code, Detail: record.Detail,
		Records: record.Records, Peer: record.Peer, ManagedBy: record.ManagedBy, Zone: record.Zone, NextAt: record.NextAt,
		FirewallUnknown: record.FirewallUnknown,
	}
	if record.State == webmailAutoWaiting && record.NotBefore != "" && webmailAutoPauseReasons[record.Reason] {
		view.NextAt = record.NotBefore
	}
	return view
}

// webmailAutoProblems: Problems now names the owner's part only. Waiting that
// needs nobody is not a problem; the owner's removal (or his "leave without
// an address") is his choice. Value is 1 when the panel looks again and
// finishes by itself once he acted (a waiting state), 0 when it does not
// (stopped, no name): the alert e-mail says "finishes by itself" only then.
func (p *Panel) webmailAutoProblems(ctx context.Context) []monitoringProblem {
	if installed := webmailAutoInstalled(p, ctx); installed == nil || !installed["roundcube"] {
		return nil
	}
	view := p.webmailAutoViewFor(ctx)
	switch {
	case view.State == webmailAutoNone && view.Reason == "apache",
		view.Reason == "record_unreadable":
		// A stated refusal (D-055), not something the owner can finish here;
		// a record of another version (a panel put back to an older release)
		// is said on the card only.
		return nil
	case view.State == webmailAutoNone,
		(view.State == webmailAutoWaiting || view.State == webmailAutoStopped) && view.Who == webmailAutoWhoOwner:
	default:
		return nil
	}
	retried := 0.0
	if view.State == webmailAutoWaiting {
		retried = 1
	}
	return []monitoringProblem{{
		Key: "webmail_address_waiting:" + view.Host, Kind: "webmail_address_waiting", Severity: "warning", Actor: "server_owner",
		Subject: view.Host, Reason: view.Reason, Name: view.Detail, Value: retried,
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

// --- Leave webmail without an address (the owner's quiet choice) ---

const webmailAddressLeavePath = webmailAddressPath + "/leave"

// handleWebmailAddressLeave records the owner's choice to leave webmail
// without an address, exactly as a removal is recorded: the panel gives it
// none by itself; the Problems now line and its alert end; "Give webmail an
// address" (the person's own enable) brings it back. It changes nothing on
// the server. It holds the service-mutation lease, so it never crosses the
// panel's own enable.
func (p *Panel) handleWebmailAddressLeave(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		rejectRouteMethod(w, []string{http.MethodPost})
		return
	}
	release, busy := p.beginServiceMutation(w, r)
	if busy {
		return
	}
	defer release()
	ctx := r.Context()
	snap, err := p.webmailAutoRead(ctx)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if snap.addressSet {
		writeClientError(w, http.StatusConflict, "webmail has an address; remove it on the card instead")
		return
	}
	if snap.lastStatus == serviceOperationQueued || snap.lastStatus == serviceOperationRunning {
		writeServiceOperationBusy(w)
		return
	}
	host := ""
	if record, unreadable, err := p.readWebmailAutoRecordStrict(ctx); err == nil && !unreadable {
		host = record.Host
	}
	if err := p.recordWebmailOwnerRemoved(ctx, host); err != nil {
		writeServerError(w, err)
		return
	}
	p.auditServiceOperation(withAuditDetails(ctx, map[string]any{"component": "roundcube", "host": host, "choice": "removed"}), captureServiceOperationActor(r), "webmail.address.leave:"+host)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}
