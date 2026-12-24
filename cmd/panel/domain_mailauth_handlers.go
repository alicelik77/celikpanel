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
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/dnswire"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Mail authentication (SPF / DKIM / DMARC) for a domain — roadmap 3C.
// The panel generates recommended records, writes them into the PowerDNS
// zone on request, and verifies them with a live DNS lookup so the status
// shown is what the world actually sees, not what we hope is there.
//
// Bir domain için e-posta kimlik doğrulaması (SPF / DKIM / DMARC) — yol
// haritası 3C. Panel önerilen kayıtları üretir, istek üzerine PowerDNS
// zone'una yazar ve canlı DNS sorgusuyla doğrular; böylece gösterilen durum
// umduğumuz değil, dünyanın gerçekten gördüğüdür.

const dkimSelector = "celik"

type mailAuthRecord struct {
	Name        string `json:"name"`
	Recommended string `json:"recommended"`
	ZoneValue   string `json:"zone_value"`
	DNSValue    string `json:"dns_value"`
	Resolved    bool   `json:"resolved"`
	// Status: ok (live DNS matches), served (in our zone and answered by
	// this server's own DNS, while the public lookup from this server could
	// not read the name at all), pending (in our zone, not confirmed by
	// either lookup), missing (nowhere), no_key (DKIM only), no_zone.
	// Durum: ok (canlı DNS eşleşiyor), pending (zone'umuzda var, canlı
	// DNS'te görünmüyor), missing (hiçbir yerde yok), no_key (yalnız DKIM),
	// no_zone. SPF alone: incomplete (a policy without an address of this
	// server; New completes it) and review (Problem: the owner looks at it).
	Status string `json:"status"`
	// Current: the policy (or policies) the status is about. New: what the
	// button writes; empty when there is nothing to change or it must not
	// write. Problem: why not (mailPolicy*, spf*); Needs: the terms this
	// server needs in the record; Missing: its addresses that lack them.
	Current []string `json:"current,omitempty"`
	New     string   `json:"new,omitempty"`
	Problem string   `json:"problem,omitempty"`
	Needs   string   `json:"needs,omitempty"`
	Missing []string `json:"missing,omitempty"`
	// Policy and Choices (DMARC): the policy there is, and the record the
	// button writes for each one that can be chosen.
	Policy  string            `json:"policy,omitempty"`
	Choices map[string]string `json:"choices,omitempty"`
}

type mailAuthStatus struct {
	DNSManagementMode string         `json:"dns_management_mode"`
	RequiredRecords   []DNSRecord    `json:"required_records,omitempty"`
	Domain            string         `json:"domain"`
	ZoneExists        bool           `json:"zone_exists"`
	SPF               mailAuthRecord `json:"spf"`
	DKIM              mailAuthRecord `json:"dkim"`
	DMARC             mailAuthRecord `json:"dmarc"`
	DKIMSelector      string         `json:"dkim_selector"`
	SigningInstalled  bool           `json:"signing_installed"`
	// DKIMSigned: the key is in CelikPanel's OpenDKIM signing table.
	DKIMSigned bool `json:"dkim_signed"`
	// DKIMOwnerRecord: the zone holds a different record at the DKIM name;
	// CelikPanel keeps it and says so (30 Oct 2026).
	DKIMOwnerRecord bool `json:"dkim_owner_record"`
	// Automatic is the automatic DKIM work for this domain while it is not
	// finished (domain_dkim_automatic.go); absent when there is none.
	Automatic *dkimAutomaticView `json:"automatic,omitempty"`
}

// handleMailAuth routes the /mail/auth* endpoints (called from the domain
// dispatcher, so ownership is already enforced).
// handleMailAuth, /mail/auth* uç noktalarını yönlendirir (domain
// yönlendiricisinden çağrılır; sahiplik zaten uygulanmıştır).
func (p *Panel) handleMailAuth(w http.ResponseWriter, r *http.Request, domainID int) {
	var domainName string
	if err := p.db.GetDB().QueryRowContext(r.Context(),
		`SELECT name FROM domains WHERE id = ?`, domainID).Scan(&domainName); err != nil {
		http.Error(w, "Domain not found", http.StatusNotFound)
		return
	}

	switch {
	case strings.HasSuffix(r.URL.Path, "/auth") && r.Method == http.MethodGet:
		p.handleMailAuthStatus(w, r, domainID, domainName)
	case strings.HasSuffix(r.URL.Path, "/auth/dkim") && r.Method == http.MethodPost:
		p.handleMailAuthDKIM(w, r, domainID, domainName)
	case strings.HasSuffix(r.URL.Path, "/auth/apply") && r.Method == http.MethodPost:
		p.handleMailAuthApply(w, r, domainName)
	case strings.HasSuffix(r.URL.Path, "/auth/automatic") && r.Method == http.MethodPost:
		p.handleMailAuthAutomatic(w, r, domainID, domainName)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func spfRecommended() string { return "v=spf1 a mx ~all" }

func dmarcRecommended(domain, policy string) string {
	switch policy {
	case "quarantine", "reject":
	default:
		policy = "none"
	}
	return fmt.Sprintf("v=DMARC1; p=%s; rua=mailto:dmarc@%s", policy, domain)
}

func dkimRecommended(publicKeyB64 string) string {
	return "v=DKIM1; k=rsa; p=" + publicKeyB64
}

// joinTXTSegments turns `"abc" "def"` (PowerDNS TXT storage format) into
// `abcdef`; unquoted content passes through unchanged.
// joinTXTSegments, `"abc" "def"` (PowerDNS TXT saklama biçimi) girdisini
// `abcdef` yapar; tırnaksız içerik olduğu gibi geçer.
func joinTXTSegments(content string) string {
	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, `"`) {
		return content
	}
	var b strings.Builder
	inQuote := false
	for _, r := range content {
		if r == '"' {
			inQuote = !inQuote
			continue
		}
		if inQuote {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// splitTXTContent renders a TXT value in PowerDNS storage format, splitting
// at 255 characters (the DNS string-segment limit — DKIM keys exceed it).
// splitTXTContent, bir TXT değerini PowerDNS saklama biçiminde üretir ve 255
// karakterde böler (DNS dizi-parça sınırı — DKIM anahtarları bunu aşar).
func splitTXTContent(value string) string {
	var segs []string
	for len(value) > 255 {
		segs = append(segs, `"`+value[:255]+`"`)
		value = value[255:]
	}
	segs = append(segs, `"`+value+`"`)
	return strings.Join(segs, " ")
}

// liveTXT queries public DNS for a TXT record. resolved=false means the
// lookup itself failed (offline dev box, NXDOMAIN, .local names) — reported
// honestly instead of being conflated with "record missing".
// liveTXT, bir TXT kaydı için genel DNS'i sorgular. resolved=false, sorgunun
// kendisinin başarısız olduğu anlamına gelir (çevrimdışı geliştirme kutusu,
// NXDOMAIN, .local adları) — "kayıt yok" ile karıştırılmadan dürüstçe
// bildirilir.
//
// The values are the name's records of one mail policy family (mailTXT*).
func liveTXT(ctx context.Context, name, family string) (values []string, resolved bool) {
	// alpha.127: the lookups of one screen run at the same time; a resolver
	// that has not answered in 2 s is not waited for longer.
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	txts, err := net.DefaultResolver.LookupTXT(ctx, name)
	if err != nil {
		return nil, false
	}
	for _, txt := range txts {
		if mailTXTFamily(txt) == family {
			values = append(values, txt)
		}
	}
	return values, true
}

// The card's two lookups; tests replace them.
var (
	mailAuthLiveTXT = liveTXT
	mailAuthOwnTXT  = ownAuthoritativeTXT
)

// ownAuthoritativeTXT asks this server's own DNS server (its primary
// address, port 53, without recursion) for the TXT values at name. ok is
// false when no authoritative answer was read; the caller then keeps what
// the public lookup said.
func ownAuthoritativeTXT(ctx context.Context, name string) ([]string, bool) {
	ip := serverPrimaryIP()
	if net.ParseIP(ip) == nil {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	message, err := dnswire.Exchange(ctx, net.JoinHostPort(ip, "53"), name, dnswire.TypeTXT, false)
	if err != nil || !message.Authoritative || (message.RCode != 0 && message.RCode != 3) {
		return nil, false
	}
	values := []string{}
	for _, rr := range message.Answer {
		if rr.Type == dnswire.TypeTXT {
			values = append(values, rr.Value)
		}
	}
	return values, true
}

// markServedMailAuthRecord: final alpha.113 acceptance run 4 found the DKIM
// card saying "In zone — waiting for DNS" while the record was in the zone
// and both DNS servers answered it; only the public lookup from the panel
// host could not read the name (a domain not delegated to these servers yet,
// or a host without a public resolver). Waiting was not true: nothing in
// CelikPanel was still to happen. When the public lookup could not read the
// name and this server's own DNS answers the record, the status says that
// (served); a public answer that differs stays pending, and an unreadable
// own answer keeps the earlier status (D-024: unknown is not claimed).
// Kayıt bu sunucunun DNS'inde yayımlanıyorsa ve yalnız genel sorgu adı
// çözemiyorsa durum "bekleniyor" değil, "bu sunucunun DNS'i yayımlıyor"dur.
func markServedMailAuthRecord(ctx context.Context, record *mailAuthRecord, matches func(string) bool) {
	if record.Status != "pending" || record.Resolved || record.Name == "" {
		return
	}
	values, ok := mailAuthOwnTXT(ctx, record.Name)
	if ok && slices.ContainsFunc(values, matches) {
		record.Status = "served"
	}
}

func deriveStatus(recommended, zoneValue, dnsValue string, resolved bool) string {
	if resolved && dnsValue == recommended {
		return "ok"
	}
	if zoneValue == recommended {
		return "pending"
	}
	return "missing"
}

func (p *Panel) handleMailAuthStatus(w http.ResponseWriter, r *http.Request, domainID int, domain string) {
	ctx := r.Context()
	w.Header().Set("Content-Type", "application/json")

	mode, err := p.domainDNSManagementMode(ctx, domain)
	if err != nil {
		writeServerError(w, err)
		return
	}
	st := mailAuthStatus{Domain: domain, DKIMSelector: dkimSelector, DNSManagementMode: mode}
	// Read only: the automatic work is shown, never started, by this read.
	if record, ok, err := p.readDKIMAutomaticRecord(ctx, domainID, domain); err != nil {
		writeServerError(w, err)
		return
	} else if ok {
		st.Automatic = dkimAutomaticViewOf(record, time.Now())
	}

	var zoneID int
	if mode == setupDNSModeLocal {
		// A subdomain's records live in its parent's zone.
		var zoneErr error
		zoneID, _, st.ZoneExists, zoneErr = p.mailAuthZone(ctx, domain)
		if zoneErr != nil {
			writeServerError(w, zoneErr)
			return
		}
	}
	var remoteRecords []DNSRecord
	if mode == setupDNSModeExisting {
		st.ZoneExists, err = p.remoteDomainDNSExists(ctx, domain)
		if err == nil {
			remoteRecords, err = p.remoteDomainDNSRecords(ctx, domain)
		}
		if err != nil {
			writeServerError(w, err)
			return
		}
	} else if mode != setupDNSModeLocal {
		st.ZoneExists = false
	}
	// The enabled TXT records at a name in the zone the panel writes.
	zoneTXT := func(name string) ([]string, error) {
		switch {
		case !st.ZoneExists:
			return nil, nil
		case mode == setupDNSModeExisting:
			return remoteTXTContents(remoteRecords, name), nil
		}
		return p.zoneTXTContents(ctx, zoneID, name)
	}

	// The three public lookups run beside the Agent's DKIM read (alpha.127);
	// they used to run one after another, up to 3 s each.
	// Uc genel sorgu Agent okumasinin yaninda ayni anda kosar.
	dkimName := dkimSelector + "._domainkey." + domain
	dmarcName := "_dmarc." + domain
	type liveAnswer struct {
		values   []string
		resolved bool
	}
	lookups := [3][2]string{{domain, mailTXTSPF}, {dkimName, mailTXTDKIM}, {dmarcName, mailTXTDMARC}}
	var liveAnswers [3]liveAnswer
	var liveWG sync.WaitGroup
	for i := range lookups {
		liveWG.Add(1)
		go func() {
			defer liveWG.Done()
			v, ok := mailAuthLiveTXT(ctx, lookups[i][0], lookups[i][1])
			liveAnswers[i] = liveAnswer{values: v, resolved: ok}
		}()
	}
	// Which addresses mail leaves from; without an answer a record that is
	// there is not called incomplete (mail health says it could not check).
	var mailServer transport.MailHealthResponse
	liveWG.Add(1)
	go func() {
		defer liveWG.Done()
		mailServer, _ = p.mailServerFacts(ctx)
	}()

	// DKIM key state from the agent (never creates a key on GET).
	// DKIM anahtar durumu agent'tan (GET'te asla anahtar oluşturmaz).
	var dkimSt transport.DKIMStatusResponse
	if err := p.callAgentContext(ctx, "Agent.GetDKIMStatus",
		&transport.DKIMStatusRequest{Domain: domain, Selector: dkimSelector}, &dkimSt); err != nil {
		liveWG.Wait()
		writeAgentError(w, err, "DKIM status")
		return
	}
	liveWG.Wait()
	st.SigningInstalled = dkimSt.SigningInstalled
	st.DKIMSigned = dkimSt.Signed

	// SPF: the judgement the mail health line uses (mail_spf.go).
	spfZone, err := zoneTXT(domain)
	if err != nil {
		writeServerError(w, err)
		return
	}
	spf, err := p.mailSPF(ctx, domain, mode, zoneID, remoteRecords, spfZone, liveAnswers[0].values, mailServer)
	if err != nil {
		writeServerError(w, err)
		return
	}
	st.SPF = mailAuthRecord{Name: domain, Status: spf.Status, Resolved: liveAnswers[0].resolved,
		DNSValue: firstOf(liveAnswers[0].values), ZoneValue: firstOf(mailPolicies(spfZone, mailTXTSPF)),
		Current: spf.Current, New: spf.New, Problem: spf.Problem, Needs: spf.Needs, Missing: spf.Missing}
	st.SPF.Recommended = firstNonEmpty(st.SPF.New, firstOf(st.SPF.Current))

	// DKIM
	st.DKIM.Name = dkimName
	if dkimSt.HasKey {
		st.DKIM.Recommended = dkimRecommended(dkimSt.PublicKeyB64)
		contents, err := zoneTXT(dkimName)
		if err != nil {
			writeServerError(w, err)
			return
		}
		st.DKIM.ZoneValue = firstOf(mailPolicies(contents, mailTXTDKIM))
		st.DKIM.DNSValue, st.DKIM.Resolved = firstOf(liveAnswers[1].values), liveAnswers[1].resolved
		if slices.Contains(liveAnswers[1].values, st.DKIM.Recommended) {
			st.DKIM.DNSValue = st.DKIM.Recommended
		}
		// The same rule the button's address keeps: another record is the
		// owner's (mailTXTWrite.target).
		index, targetErr := mailTXTWrite{Name: dkimName, Family: mailTXTDKIM, Value: st.DKIM.Recommended}.target(contents)
		st.DKIMOwnerRecord = errors.Is(targetErr, errMailTXTOwners)
		if index >= 0 {
			st.DKIM.ZoneValue = st.DKIM.Recommended
		}
		st.DKIM.Status = deriveStatus(st.DKIM.Recommended, st.DKIM.ZoneValue, st.DKIM.DNSValue, st.DKIM.Resolved)
	} else {
		st.DKIM.Status = "no_key"
	}

	// DMARC: the policy is the owner's choice; any valid record counts.
	// DMARC: politika sahibinin seçimidir; geçerli herhangi bir kayıt sayılır.
	dmarcZone, err := zoneTXT(dmarcName)
	if err != nil {
		writeServerError(w, err)
		return
	}
	st.DMARC = mailDMARCRecord(domain, mailPolicies(dmarcZone, mailTXTDMARC), liveAnswers[2].values, liveAnswers[2].resolved)

	// Only a zone this server keeps is asked of this server's own DNS.
	if mode == setupDNSModeLocal && st.ZoneExists {
		// Each record is asked at the same time (alpha.127).
		spfWant, dkimWant := st.SPF.ZoneValue, st.DKIM.Recommended
		var servedWG sync.WaitGroup
		for _, served := range []struct {
			record  *mailAuthRecord
			matches func(string) bool
		}{
			{&st.SPF, func(value string) bool { return value == spfWant }},
			{&st.DKIM, func(value string) bool { return value == dkimWant }},
			{&st.DMARC, func(value string) bool { return mailTXTFamily(value) == mailTXTDMARC }},
		} {
			servedWG.Add(1)
			go func() {
				defer servedWG.Done()
				markServedMailAuthRecord(ctx, served.record, served.matches)
			}()
		}
		servedWG.Wait()
	}

	if mode == setupDNSModeExternal || mode == setupDNSModeExisting {
		st.RequiredRecords = externalMailDNSRecords(domain, serverPrimaryIP(), serverPrimaryIPv6(), st)
	}
	json.NewEncoder(w).Encode(st)
}

func firstOf(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// mailSPF is the state of the domain's SPF record, for the card, its button
// and the mail health line. zone holds the enabled TXT records at the
// domain's name in the zone the panel writes, live the SPF records public
// DNS answers.
func (p *Panel) mailSPF(ctx context.Context, domain, mode string, zoneID int, remote []DNSRecord, zone, live []string, mailServer transport.MailHealthResponse) (mailSPFState, error) {
	senders, err := p.spfSenders(ctx, mailServer)
	if err != nil {
		return mailSPFState{}, err
	}
	records := remote
	if zoneID > 0 {
		if records, err = p.localZoneRecords(ctx, zoneID); err != nil {
			return mailSPFState{}, err
		}
	}
	// A record that waits for slow public DNS is not judged, never refused.
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	lookups := setupProviderRecordResolvers()
	if len(records) > 0 {
		lookups = append([]setupProviderRecordLookup{recordsLookup(domain, records)}, lookups...)
	}
	question := mailSPFQuestion{Domain: domain, MailHost: mailServer.Myhostname, Live: live, Zone: mailPolicies(zone, mailTXTSPF),
		ZoneKept: mode == setupDNSModeLocal || mode == setupDNSModeExisting,
		Senders:  senders, Lookups: lookups}
	return question.state(ctx), nil
}

// mailDMARCRecord is the DMARC part of the card.
func mailDMARCRecord(domain string, zone, live []string, resolved bool) mailAuthRecord {
	record := mailAuthRecord{Name: "_dmarc." + domain, Resolved: resolved, DNSValue: firstOf(live), ZoneValue: firstOf(zone), Current: zone}
	if len(zone) == 0 {
		record.Current = live
	}
	switch {
	case len(live) > 0:
		record.Status = "ok"
	case len(zone) > 0:
		record.Status = "pending"
	default:
		record.Status = "missing"
	}
	record.Policy = dmarcPolicyOf(firstOf(record.Current))
	record.Recommended = firstNonEmpty(firstOf(record.Current), dmarcRecommended(domain, "none"))
	record.Choices = map[string]string{}
	for _, policy := range dmarcPolicies {
		value, problem := dmarcToWrite(domain, zone, policy)
		if problem != "" {
			record.Problem, record.Choices = problem, nil
			break
		}
		record.Choices[policy] = value
	}
	return record
}

// dmarcToWrite is the DMARC record with the chosen policy, made from the one
// in the zone; or why it cannot be made. No choice keeps the policy there is.
func dmarcToWrite(domain string, zone []string, policy string) (value, problem string) {
	switch {
	case len(zone) == 0:
		return dmarcRecommended(domain, policy), ""
	case len(zone) > 1:
		return "", mailPolicySeveral
	case !mailPolicyReadable(zone[0]):
		return "", mailPolicyUnreadable
	case !stringIn(policy, dmarcPolicies...):
		return zone[0], ""
	}
	value, ok := dmarcWithPolicy(zone[0], policy)
	if !ok {
		return "", mailPolicyUnreadable
	}
	return value, ""
}

// handleMailAuthDKIM generates (or reuses) the DKIM key pair via the agent.
// handleMailAuthDKIM, DKIM anahtar çiftini agent üzerinden üretir (ya da
// mevcut olanı kullanır).
func (p *Panel) handleMailAuthDKIM(w http.ResponseWriter, r *http.Request, domainID int, domain string) {
	w.Header().Set("Content-Type", "application/json")

	var resp transport.DKIMEnsureResponse
	err := p.callAgentContext(r.Context(), "Agent.EnsureDKIMKey",
		&transport.DKIMEnsureRequest{Domain: domain, Selector: dkimSelector}, &resp)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if resp.Error != "" {
		writeClientError(w, http.StatusConflict, resp.Error)
		return
	}
	// A new key must reach the signing tables, or the record passes and the
	// signature never appears.
	// Yeni anahtar imzalama tablolarına ulaşmalı; yoksa kayıt var, imza yok.
	var sign transport.ConfigureDKIMSigningResponse
	signErr := p.withStandaloneAgentMutation(r.Context(), "dkim_signing_configure", "opendkim", "", func(callCtx context.Context, binding agentMutationBinding) error {
		request := transport.ServiceMutationRequest{ServiceMutationBinding: binding}
		callErr := p.callAgentContext(callCtx, "Agent.ConfigureDKIMSigning", &request, &sign)
		p.recordMailSigningCall(callCtx, sign.Signing, callErr)
		if err := callErr; err != nil {
			return err
		}
		if sign.Error != "" {
			return errors.New(sign.Error)
		}
		return nil
	})
	// The key exists either way; whether mail is signed with it is said, not
	// assumed (until 30 Oct 2026 a failed signing step was discarded and the
	// screen reported only "key generated" while mail left unsigned).
	// Anahtar her durumda vardır; postanın onunla imzalanıp imzalanmadığı
	// varsayılmaz, söylenir.
	body := map[string]any{
		"success":     true,
		"created":     resp.Created,
		"signing":     sign.Configured && signErr == nil,
		"recommended": dkimRecommended(resp.PublicKeyB64),
	}
	if signErr != nil || !sign.Configured {
		reason := sign.Error
		if reason == "" && signErr != nil {
			reason = signErr.Error()
		}
		log.Printf("[mail-auth] DKIM key for %s is ready but signing was not configured: %s", domain, reason)
		body["signing_error"] = reason
	} else {
		if sign.Detail != "" {
			body["signing_detail"] = sign.Detail
		}
		// The owner's own "Generate" finished what an automatic attempt
		// stopped at; a stopped (not pending) record is no longer current.
		if record, ok, err := p.readDKIMAutomaticRecord(r.Context(), domainID, domain); err == nil && ok &&
			record.State != dkimAutoPending && record.State != dkimAutoWaiting {
			_ = p.clearDKIMAutomaticRecord(r.Context(), domainID)
		}
	}
	json.NewEncoder(w).Encode(body)
}

// ensureZone returns the ledger zone id, creating only the authoritative
// SOA/NS baseline needed by the mail-auth flow. It uses the server's shared
// nameserver identity and current cluster kind; all rows are committed
// together, so a failed baseline never leaves a half-created zone behind.
// ensureZone, defterdeki zone kimliğini döndürür; yoksa posta-kimlik akışının
// gerektirdiği yetkili SOA/NS temelini oluşturur. Sunucunun ortak ad sunucusu
// kimliğini ve güncel küme türünü kullanır; bütün satırlar birlikte kaydedilir,
// dolayısıyla başarısız bir temel yarım zone bırakmaz.
func (p *Panel) ensureZone(ctx context.Context, domain string) (int, error) {
	ns1, ns2 := p.configuredNameservers(ctx)
	if ns1 == "" || ns2 == "" {
		return 0, fmt.Errorf("nameserver identity is not configured")
	}
	if !p.dnsIdentityConfigured(ctx) {
		return 0, fmt.Errorf("DNS operating mode is not configured")
	}
	zoneType := p.dnsZoneType(ctx)

	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var zoneID int
	err = tx.QueryRowContext(ctx, `SELECT id FROM pdns_domains WHERE name = ?`, domain).Scan(&zoneID)
	if err == nil {
		return zoneID, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	result, err := tx.ExecContext(ctx, `INSERT INTO pdns_domains (name, type) VALUES (?, ?)`, domain, zoneType)
	if err != nil {
		return 0, err
	}
	id64, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	zoneID = int(id64)

	soa := fmt.Sprintf("%s hostmaster.%s %s 10800 3600 604800 3600",
		ns1, domain, time.Now().UTC().Format("2006010200"))
	for _, record := range []struct {
		typ     string
		content string
	}{
		{typ: "SOA", content: soa},
		{typ: "NS", content: ns1},
		{typ: "NS", content: ns2},
	} {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO pdns_records (domain_id, name, type, content, ttl) VALUES (?, ?, ?, ?, 3600)`,
			zoneID, domain, record.typ, record.content); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return zoneID, nil
}

// upsertTXT makes value the TXT record of a name, whatever TXT was there. It
// is for a name whose only TXT record is CelikPanel's: the first setup writes
// the DKIM record of the key it has just made with it. A name the owner's
// records share is written with saveMailTXT (mail_txt_policy.go).
// upsertTXT, zone'daki bir ad için TXT kaydını değiştirir (ya da ekler).
func (p *Panel) upsertTXT(ctx context.Context, zoneID int, name, value string) error {
	content := splitTXTContent(value)
	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin TXT record update: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`UPDATE pdns_records SET content = ?, disabled = 0 WHERE domain_id = ? AND type = 'TXT' AND name = ?`,
		content, zoneID, name)
	if err != nil {
		return fmt.Errorf("update TXT record: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verify TXT record update: %w", err)
	}
	if affected == 0 {
		res, err = tx.ExecContext(ctx,
			`INSERT INTO pdns_records (domain_id, name, type, content, ttl) VALUES (?, ?, 'TXT', ?, 3600)`,
			zoneID, name, content)
		if err != nil {
			return fmt.Errorf("insert TXT record: %w", err)
		}
		if _, err := res.LastInsertId(); err != nil {
			return fmt.Errorf("read inserted TXT record identity: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit TXT record update: %w", err)
	}
	return nil
}

// handleMailAuthApply writes the requested record into the zone.
// handleMailAuthApply, istenen kaydı zone'a yazar.
func (p *Panel) handleMailAuthApply(w http.ResponseWriter, r *http.Request, domain string) {
	mode, err := p.domainDNSManagementMode(r.Context(), domain)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if mode == setupDNSModeExternal {
		writeExternalDNSManaged(w)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if mode == setupDNSModeLocal {
		if _, ready := p.requireActiveDNSPublisherForMutation(w, r.Context()); !ready {
			return
		}
	}

	var req struct {
		Record      string `json:"record"` // spf | dkim | dmarc
		DMARCPolicy string `json:"dmarc_policy,omitempty"`
		// Value: the record the card showed before the press. When it is not
		// what would be written now, nothing is written.
		Value string `json:"value,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if !stringIn(req.Record, "spf", "dkim", "dmarc") {
		writeClientError(w, http.StatusBadRequest, "record must be spf, dkim or dmarc")
		return
	}
	// A subdomain's records go into its parent's zone (30 Oct 2026; this
	// used to create a separate zone for the subdomain).
	var zoneID int
	var zoneName string
	var remote []DNSRecord
	found := false
	if mode == setupDNSModeExisting {
		if remote, err = p.remoteDomainDNSRecords(r.Context(), domain); err != nil && !errors.Is(err, sql.ErrNoRows) {
			writeRemoteDNSUnavailable(w)
			return
		}
	} else if zoneID, zoneName, found, err = p.mailAuthZone(r.Context(), domain); err != nil {
		writeServerError(w, err)
		return
	}
	// contents: the enabled TXT records at the name the button writes.
	contents := func(name string) ([]string, error) {
		switch {
		case mode == setupDNSModeExisting:
			return remoteTXTContents(remote, name), nil
		case !found:
			return nil, nil
		}
		return p.zoneTXTContents(r.Context(), zoneID, name)
	}

	var write mailTXTWrite
	switch req.Record {
	case "spf":
		zone, err := contents(domain)
		if err != nil {
			writeServerError(w, err)
			return
		}
		policies := mailPolicies(zone, mailTXTSPF)
		var mailServer transport.MailHealthResponse
		if len(policies) > 0 {
			// What the policy lacks is told from the addresses mail leaves from.
			if mailServer, err = p.mailServerFacts(r.Context()); err != nil {
				writeAgentError(w, err, "mail health")
				return
			}
		}
		state, err := p.mailSPF(r.Context(), domain, mode, zoneID, remote, zone, nil, mailServer)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if state.Status == mailSPFReview {
			writeMailRecordReview(w, state.Problem)
			return
		}
		write = mailTXTWrite{Name: domain, Family: mailTXTSPF, Old: firstOf(policies), Value: firstNonEmpty(state.New, firstOf(policies))}
	case "dmarc":
		zone, err := contents("_dmarc." + domain)
		if err != nil {
			writeServerError(w, err)
			return
		}
		policies := mailPolicies(zone, mailTXTDMARC)
		value, problem := dmarcToWrite(domain, policies, req.DMARCPolicy)
		if problem != "" {
			writeMailRecordReview(w, problem)
			return
		}
		write = mailTXTWrite{Name: "_dmarc." + domain, Family: mailTXTDMARC, Old: firstOf(policies), Value: value}
	case "dkim":
		var st transport.DKIMStatusResponse
		if err := p.callAgentContext(r.Context(), "Agent.GetDKIMStatus",
			&transport.DKIMStatusRequest{Domain: domain, Selector: dkimSelector}, &st); err != nil {
			writeServerError(w, err)
			return
		}
		if !st.HasKey {
			writeClientError(w, http.StatusConflict, "generate the DKIM key first")
			return
		}
		write = mailTXTWrite{Name: dkimSelector + "._domainkey." + domain, Family: mailTXTDKIM, Value: dkimRecommended(st.PublicKeyB64)}
	}
	if req.Value != "" && req.Value != write.Value {
		writeMailTXTRefused(w, errMailTXTChanged)
		return
	}

	if mode == setupDNSModeExisting {
		ipv4, ipv6 := serverPrimaryIP(), serverPrimaryIPv6()
		if ipv4 == "" && ipv6 == "" {
			writeCodedError(w, http.StatusConflict, "REMOTE_DNS_MAIL_ADDRESS_REQUIRED", "the mail server address must be known before publishing mail records", "")
			return
		}
		if err := p.remoteDNSMailRecords(r.Context(), domain, externalMailDNSRecords(domain, ipv4, ipv6, mailAuthStatus{}), write); err != nil {
			if errors.Is(err, errRemoteDNSMailConflict) {
				writeCodedError(w, http.StatusConflict, "REMOTE_DNS_MAIL_RECORD_CONFLICT", "existing mail routing records differ; review them in DNS before enabling this mail destination", "")
			} else if !writeMailTXTRefused(w, err) {
				writeRemoteDNSUnavailable(w)
			}
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "name": write.Name, "value": write.Value})
		return
	}
	if !found {
		zoneName = domain
		zoneID, err = p.ensureZone(r.Context(), domain)
		if err != nil {
			writeServerError(w, err)
			return
		}
	}
	if err := p.saveMailTXT(r.Context(), zoneID, write); err != nil {
		if !writeMailTXTRefused(w, err) {
			writeServerError(w, err)
		}
		return
	}

	publication, ok := p.publishDNSMutation(w, r.Context(), zoneName)
	if !ok {
		return
	}
	if err := json.NewEncoder(w).Encode(map[string]any{
		"success": true, "name": write.Name, "value": write.Value, "publication": publication,
	}); err != nil {
		log.Printf("encode mail authentication result for %s: %v", domain, err)
	}
}

// writeMailRecordReview: the record that is there cannot be completed safely;
// the card shows it, what this server needs in it, and who changes it.
func writeMailRecordReview(w http.ResponseWriter, problem string) {
	writeCodedError(w, http.StatusConflict, "MAIL_RECORD_REVIEW", "Nothing was changed: the record that is there cannot be completed safely ("+problem+"). Look at it in the DNS records.", "")
}

// writeMailTXTRefused answers a write that found somebody else's record or a
// changed one; false for any other error.
func writeMailTXTRefused(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, errMailTXTOwners):
		writeCodedError(w, http.StatusConflict, "MAIL_RECORD_OWNERS", "Nothing was changed: a different DKIM record is at this name and is kept. Remove it in the DNS records if it is not needed, then add this one.", "")
	case errors.Is(err, errMailTXTChanged):
		writeCodedError(w, http.StatusConflict, "MAIL_RECORD_CHANGED", "Nothing was changed: the record is not the one shown any more. Look at the card again.", "")
	default:
		return false
	}
	return true
}
