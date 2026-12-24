package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The mail server's missing AAAA record, added by the panel itself (23 Dec
// 2026, the owner: no work for the server's owner). A server set up before
// the setup prepared this record gets it once, some minutes after a start,
// only when every condition of mailHostIPv6Wanted holds; anything not known
// changes nothing and is looked at again at the next start. What was done is
// kept beside the record in one transaction (panel_settings), so a record the
// owner removes or changes later is never put back, and a run cut off between
// saving and publishing is published by the next start, never saved twice.
//
// Posta sunucusunun adinda eksik AAAA kaydini panel bir kez kendisi ekler;
// sahibin sildigi ya da degistirdigi kayit geri konmaz.

const (
	mailHostAddressNotePrefix = "mail_host_ipv6_v1:"

	mailHostAddressByPanel = "panel" // added at a start
	mailHostAddressByOwner = "owner" // the button, or found in the zone
)

// mailHostIPv6FirstWait leaves the start to the rest of the server.
var mailHostIPv6FirstWait = 3 * time.Minute

// mailHostAddressNote is what the panel remembers about one mail server name.
type mailHostAddressNote struct {
	Zone      string `json:"zone"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	By        string `json:"by"`
	Published bool   `json:"published"`
}

var (
	errMailHostAddressThere = errors.New("the mail server's name already has this address record")
	errMailHostAddressOther = errors.New("the mail server's name already has another address record")
	errMailHostAddressMoved = errors.New("the mail server's name no longer has exactly this server's IPv4 address")
	errMailHostAddressNoted = errors.New("the mail server's address record was handled before")
)

func mailHostAddressNoteKey(name string) string {
	return mailHostAddressNotePrefix + canonicalDNSName(name)
}

func (p *Panel) mailHostAddressNote(ctx context.Context, name string) (*mailHostAddressNote, error) {
	var raw string
	err := p.db.GetDB().QueryRowContext(ctx, `SELECT value FROM panel_settings WHERE key = ?`, mailHostAddressNoteKey(name)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var note mailHostAddressNote
	if err := json.Unmarshal([]byte(raw), &note); err != nil {
		return nil, fmt.Errorf("read what was done about the mail server's address record: %w", err)
	}
	return &note, nil
}

// saveMailHostAddress saves the AAAA record and its note in one transaction,
// under the write lock, only when the name has no AAAA and no CNAME record.
// onlyWithIPv4, when set, is the panel's own run: nothing may have been noted
// before and the name's one A record must be this address. The caller
// publishes the zone.
func (p *Panel) saveMailHostAddress(ctx context.Context, note mailHostAddressNote, onlyWithIPv4 string) error {
	recordType, content, _, err := normalizeDNSRecord("AAAA", note.Name, note.Content, serverHostnameRecordTTL, 0, note.Zone)
	if err != nil {
		return err
	}
	note.Content = content
	tx, err := beginDNSWriteTx(ctx, p.db.GetDB())
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if onlyWithIPv4 != "" {
		if raw, err := readSettingTx(ctx, tx, mailHostAddressNoteKey(note.Name)); err != nil {
			return err
		} else if raw != "" {
			return errMailHostAddressNoted
		}
	}
	var zoneID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM pdns_domains WHERE name = ?`, note.Zone).Scan(&zoneID); err != nil {
		return fmt.Errorf("find zone %s: %w", note.Zone, err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT type, content FROM pdns_records WHERE domain_id = ? AND lower(name) = ? AND type IN ('A', 'AAAA', 'CNAME')`, zoneID, note.Name)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ipv4 []string
	there, other := false, false
	for rows.Next() {
		var kind, value string
		if err := rows.Scan(&kind, &value); err != nil {
			return err
		}
		switch {
		case kind == "A":
			ipv4 = append(ipv4, value)
		case kind == "AAAA" && net.ParseIP(value).Equal(net.ParseIP(content)):
			there = true
		default:
			other = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	switch {
	case other:
		return errMailHostAddressOther
	case there:
		return errMailHostAddressThere
	case onlyWithIPv4 != "" && (len(ipv4) != 1 || ipv4[0] != onlyWithIPv4):
		return errMailHostAddressMoved
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO pdns_records (domain_id, name, type, content, ttl) VALUES (?, ?, ?, ?, ?)`,
		zoneID, note.Name, recordType, content, serverHostnameRecordTTL); err != nil {
		return fmt.Errorf("insert the mail server's address record: %w", err)
	}
	raw, err := json.Marshal(note)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO panel_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`, mailHostAddressNoteKey(note.Name), string(raw)); err != nil {
		return err
	}
	return tx.Commit()
}

// noteMailHostAddressPublished: the zone went out with the record; no start
// has to publish it again.
func (p *Panel) noteMailHostAddressPublished(ctx context.Context, name string) {
	ctx = context.WithoutCancel(ctx)
	note, err := p.mailHostAddressNote(ctx, name)
	if err != nil || note == nil || note.Published {
		return
	}
	note.Published = true
	if raw, err := json.Marshal(note); err == nil {
		if err := p.setSetting(ctx, mailHostAddressNoteKey(name), string(raw)); err != nil {
			log.Printf("[mail-host-ipv6] %s: published, but that could not be noted (the next start publishes the zone once more): %v", name, err)
		}
	}
}

// mailHostAddressAddedByPanel is the record CelikPanel added by itself, while
// it is still in the zone; the card says so.
func (p *Panel) mailHostAddressAddedByPanel(ctx context.Context, name string) (*mailHostRecordView, error) {
	name = canonicalDNSName(name)
	if name == "" {
		return nil, nil
	}
	note, err := p.mailHostAddressNote(ctx, name)
	if err != nil || note == nil || note.By != mailHostAddressByPanel {
		return nil, err
	}
	var there int
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT COUNT(*) FROM pdns_records r JOIN pdns_domains z ON z.id = r.domain_id
		WHERE z.name = ? AND lower(r.name) = ? AND r.type = 'AAAA' AND r.content = ?`, note.Zone, name, note.Content).Scan(&there); err != nil || there == 0 {
		return nil, err
	}
	return &mailHostRecordView{State: "added", Name: name, Type: "AAAA", Content: note.Content, Zone: note.Zone}, nil
}

// addMailHostIPv6AtStart runs the step once after the start.
func (p *Panel) addMailHostIPv6AtStart(ctx context.Context) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("[mail-host-ipv6] the step stopped (%v); it runs again at the next start", recovered)
		}
	}()
	time.Sleep(mailHostIPv6FirstWait)
	outcome := p.addMailHostIPv6(ctx)
	if outcome != "" {
		log.Printf("[mail-host-ipv6] %s", outcome)
	}
}

// addMailHostIPv6 adds the record when it is wanted, and publishes one that a
// cut-off run left unpublished. It answers what it did or why it did nothing.
func (p *Panel) addMailHostIPv6(ctx context.Context) string {
	setup, err := p.loadServerSetup(ctx)
	if err != nil {
		return "nothing was done: the server setup could not be read: " + err.Error()
	}
	if setup.Status != "ready" || setup.Draft.DNSMode != setupDNSModeLocal {
		return "" // no finished setup with DNS on this server
	}
	if identity, ready, err := p.activeDNSPublisher(ctx); err != nil || !ready || identity.PairRole == transport.DNSPairRoleSecondary {
		return "nothing was done: this server's DNS is not ready to publish"
	}
	var mh transport.MailHealthResponse
	if err := p.callAgentContext(ctx, "Agent.MailHealth", &transport.Empty{}, &mh); err != nil {
		return "nothing was done: the mail server's facts could not be read: " + err.Error()
	}
	name, err := hostname.CanonicalFQDN(canonicalDNSName(mh.Myhostname))
	if err != nil {
		return ""
	}
	note, err := p.mailHostAddressNote(ctx, name)
	if err != nil {
		return "nothing was done: " + err.Error()
	}
	if note != nil {
		if note.Published {
			return ""
		}
		return p.publishMailHostAddress(ctx, *note)
	}

	p.serverSetupMu.Lock()
	defer p.serverSetupMu.Unlock()
	if active, err := p.serverSetupExecutionActive(ctx); err != nil || active {
		return "nothing was done: a server setup is running"
	}
	zone, err := p.serverHostnameHostedZone(ctx, name, "", "")
	if err != nil {
		return "nothing was done: the DNS zones could not be read: " + err.Error()
	}
	if zone == nil || zone.Kind != infrastructureDNSZoneKind {
		return ""
	}
	if mode, err := p.domainDNSManagementMode(ctx, zone.Name); err != nil || mode != setupDNSModeLocal {
		return ""
	}
	for _, record := range zone.Present {
		if strings.HasPrefix(record, "AAAA ") {
			// There already: from here on it is the owner's to keep or remove.
			raw, _ := json.Marshal(mailHostAddressNote{Zone: zone.Name, Name: name, By: mailHostAddressByOwner, Published: true})
			if err := p.setSetting(ctx, mailHostAddressNoteKey(name), string(raw)); err != nil {
				return "the record that is there could not be noted: " + err.Error()
			}
			return ""
		}
	}
	address, why := mailHostIPv6Wanted(mh, zone.Present, setupMailIPv6())
	if why != "" {
		return "nothing was done for " + name + ": " + why
	}
	added := mailHostAddressNote{Zone: zone.Name, Name: name, Content: address, By: mailHostAddressByPanel}
	if err := p.saveMailHostAddress(ctx, added, net.ParseIP(mh.ServerIP).String()); err != nil {
		return "nothing was done for " + name + ": " + err.Error()
	}
	p.recordAudit(auditRecord{Action: "dns.infrastructure.record_add", ResourceType: "dns_zone",
		Details: auditDetailsText(map[string]any{"zone": zone.Name, "name": name, "type": "AAAA", "content": address, "automatic": true})})
	return p.publishMailHostAddress(ctx, added)
}

// publishMailHostAddress publishes the zone the saved record is in. One that
// does not finish is taken up by the publication reconciler, and by the next
// start.
func (p *Panel) publishMailHostAddress(ctx context.Context, note mailHostAddressNote) string {
	publishCtx, cancel := context.WithTimeout(ctx, dnsPublishTimeout)
	defer cancel()
	defer noteDisplayChange()
	if err := p.syncZoneToDNS(publishCtx, note.Zone, false); err != nil {
		scheduler := p.dnsPendingPublications()
		scheduler.armRepublish()
		scheduler.poke()
		return fmt.Sprintf("%s AAAA %s is saved in %s; its publication waits: %v", note.Name, note.Content, note.Zone, err)
	}
	p.noteMailHostAddressPublished(ctx, note.Name)
	return fmt.Sprintf("%s AAAA %s is published in %s", note.Name, note.Content, note.Zone)
}

// mailHostIPv6Wanted: the address to add, or why nothing is added. present is
// what the zone has at the mail server's name; own the address the panel
// itself reads as this server's public IPv6 address.
func mailHostIPv6Wanted(mh transport.MailHealthResponse, present []string, own string) (address, why string) {
	var v6 *transport.MailSendingAddress
	for i := range mh.Addresses {
		if mh.Addresses[i].Family == transport.MailFamilyIPv6 {
			v6 = &mh.Addresses[i]
		}
	}
	if v6 == nil {
		return "", "mail does not leave over a public IPv6 address"
	}
	ip := net.ParseIP(v6.IP)
	switch {
	case ip == nil || ip.To4() != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || !ip.Equal(net.ParseIP(own)):
		return "", "the server has no public IPv6 address of its own that mail leaves from"
	case len(present) != 1 || present[0] != "A "+mh.ServerIP || net.ParseIP(mh.ServerIP).To4() == nil:
		return "", "its records are not exactly this server's IPv4 address"
	case mh.MailPortsIPv6 != transport.MailPortsIPv6Listen:
		return "", "the mail services do not all listen on IPv6, or that is not known"
	case v6.HostLookup != transport.MailDNSLookupDone:
		return "", "public DNS did not answer"
	case len(v6.HostAddresses) != 0:
		return "", "public DNS already has an IPv6 address for it"
	}
	return ip.String(), ""
}

// ---- The end of the first setup ----------------------------------------------

// handleServerSetupMailAddresses (GET) answers the ready screen's block about
// the addresses mail leaves from: the deliverability card's own reading,
// without a domain. Read only; it holds nothing up.
func (p *Panel) handleServerSetupMailAddresses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if caller := currentCaller(r); caller == nil || !caller.hasAccountRole(roleAdmin) {
		writeCodedError(w, http.StatusForbidden, "ADMIN_ONLY", "administrator access is required", "")
		return
	}
	if r.Method != http.MethodGet {
		rejectRouteMethod(w, []string{http.MethodGet})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	var mh transport.MailHealthResponse
	if err := p.callAgentContext(ctx, "Agent.MailHealth", &transport.Empty{}, &mh); err != nil {
		writeAgentError(w, err, "mail health")
		return
	}
	var report mailHealthReport
	if err := p.mailAddressReport(ctx, &report, mh, "", ""); err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"expected_ptr": canonicalDNSName(mh.Myhostname), "addresses": report.Addresses,
		"host_records": report.HostRecords, "host_added": report.HostAdded,
	})
}
