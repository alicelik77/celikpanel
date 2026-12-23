package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/dnswire"
	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Every address mail leaves from (23 Dec 2026). A server that sends over IPv6
// too was refused by a large provider because only its IPv4 address had been
// looked at. The Agent's mail server role says which addresses there are and
// what public DNS says about each; here each gets its own verdict, the missing
// AAAA record of the mail server's name gets its one button, and SPF is read
// for the IPv6 address. Nothing about how mail is sent is changed.
//
// Postanin ciktigi her adres: her biri kendi sonucunu alir; posta sunucusunun
// adinda eksik AAAA kaydi icin tek dugme vardir. Gonderim ayari degismez.

const (
	mailAddressOK = "ok"
	// The reverse name is not there.
	mailAddressMissing = "missing"
	// It is another name, which does not lead back to the address.
	mailAddressWrongName = "wrong_name"
	// It is another name, which leads back or could not be followed: mail is
	// usually taken, the name should still be the mail server's.
	mailAddressOtherName = "other_name"
	// The reverse name is right; the mail server's name does not have the
	// address in public DNS.
	mailAddressHostRecord = "host_record"
	// As above, and the record is in the zone here: the world sees it later.
	mailAddressHostPending = "host_pending"
	// No resolver answered. Not a fault.
	mailAddressUnknown = "unknown"
	// A private IPv4 address: which address mail reaches the internet with is
	// not visible from here.
	mailAddressNotPublic = "not_public"
	// The mail server has no full host name to compare with (the HELO line).
	mailAddressNoHostName = "no_host_name"
)

// mailAddressView is one sending address as the card shows it.
type mailAddressView struct {
	Family   string `json:"family"`
	IP       string `json:"ip"`
	Code     string `json:"code"`
	PTR      string `json:"ptr,omitempty"`
	Expected string `json:"expected,omitempty"`
}

const (
	mailHostRecordMissing = "missing"
	mailHostRecordPending = "pending"
	mailHostRecordOther   = "other"
)

// mailHostRecordView is the address record the mail server's name lacks.
type mailHostRecordView struct {
	State   string `json:"state"` // missing | pending | other
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	// Zone: the zone on this server that holds the name; empty when its DNS is
	// elsewhere.
	Zone       string `json:"zone,omitempty"`
	EditorPath string `json:"editor_path,omitempty"`
	// Present: what is there instead ("AAAA 2001:db8::1").
	Present []string `json:"present,omitempty"`
	// CanAdd: the one button may add exactly this record.
	CanAdd bool `json:"can_add,omitempty"`
}

// mailSPFMissesIPv6 is the detail of the "spf" line then: the record is there,
// it is not one that is still spreading.
const mailSPFMissesIPv6 = "ipv6"

// mailSPFIPv6View: the domain's SPF does not name the server's IPv6 address.
type mailSPFIPv6View struct {
	Name      string `json:"name"`
	IP        string `json:"ip"`
	Current   string `json:"current"`
	Suggested string `json:"suggested"`
}

func mailAddressStatus(code string) string {
	switch code {
	case mailAddressOK:
		return "ok"
	case mailAddressMissing, mailAddressWrongName, mailAddressHostRecord:
		return "fail"
	case mailAddressUnknown, mailAddressNoHostName, mailAddressNotPublic:
		return "unknown"
	}
	return "warn"
}

// mailAddressCheckID: the IPv4 line keeps the id it always had.
func mailAddressCheckID(family string) string {
	if family == transport.MailFamilyIPv6 {
		return "ptr6"
	}
	return "ptr"
}

// mailAddressVerdict reads one address's facts. hostPending: the mail server's
// name has the address in its zone here.
func mailAddressVerdict(facts transport.MailSendingAddress, myhostname string, hostPending bool) mailAddressView {
	view := mailAddressView{Family: facts.Family, IP: facts.IP, PTR: facts.PTR, Expected: canonicalDNSName(myhostname)}
	switch {
	case mailAddressPrivate(facts.IP):
		view.Code, view.PTR, view.Expected = mailAddressNotPublic, "", ""
	case facts.Lookup == "":
		view.Code, view.Expected = mailAddressNoHostName, ""
	case facts.Lookup != transport.MailDNSLookupDone:
		view.Code = mailAddressUnknown
	case facts.PTR == "":
		view.Code = mailAddressMissing
	case !facts.PTRAligned && facts.LeadsBack == transport.MailNameLeadsElsewhere:
		view.Code = mailAddressWrongName
	case !facts.PTRAligned:
		view.Code = mailAddressOtherName
	case facts.LeadsBack == transport.MailNameLeadsBack:
		view.Code = mailAddressOK
	case facts.LeadsBack != transport.MailNameLeadsElsewhere:
		view.Code = mailAddressUnknown
	case hostPending:
		view.Code = mailAddressHostPending
	default:
		view.Code = mailAddressHostRecord
	}
	return view
}

func mailAddressPrivate(address string) bool {
	ip := net.ParseIP(address)
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback())
}

func mailHostRecordType(family string) string {
	if family == transport.MailFamilyIPv6 {
		return "AAAA"
	}
	return "A"
}

// mailHostRecord says what the mail server's name lacks for one address, or
// nil when public DNS has the address or could not be asked. Only the AAAA
// record gets the button.
func (p *Panel) mailHostRecord(ctx context.Context, facts transport.MailSendingAddress, myhostname string) (*mailHostRecordView, error) {
	if facts.HostLookup != transport.MailDNSLookupDone || mailAddressPrivate(facts.IP) {
		return nil, nil
	}
	want := net.ParseIP(facts.IP)
	for _, address := range facts.HostAddresses {
		if want.Equal(net.ParseIP(address)) {
			return nil, nil
		}
	}
	name, err := hostname.CanonicalFQDN(canonicalDNSName(myhostname))
	if err != nil || want == nil {
		return nil, nil
	}
	view := &mailHostRecordView{State: mailHostRecordMissing, Name: name, Type: mailHostRecordType(facts.Family), Content: want.String()}
	zone, err := p.serverHostnameHostedZone(ctx, name, "", "")
	if err != nil {
		return nil, err
	}
	if zone != nil {
		view.Zone, view.EditorPath = zone.Name, zone.EditorPath
		rows, err := p.db.GetDB().QueryContext(ctx, `SELECT r.type, r.content, COALESCE(r.disabled, 0) FROM pdns_records r
			JOIN pdns_domains z ON z.id = r.domain_id
			WHERE z.name = ? AND lower(r.name) = ? AND r.type IN (?, 'CNAME') ORDER BY r.id LIMIT 16`, zone.Name, name, view.Type)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var recordType, content string
			var disabled int
			if err := rows.Scan(&recordType, &content, &disabled); err != nil {
				return nil, err
			}
			if recordType == view.Type && disabled == 0 && want.Equal(net.ParseIP(content)) {
				view.State = mailHostRecordPending
				view.Present = nil
				return view, nil
			}
			view.Present = append(view.Present, recordType+" "+content)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	if len(view.Present) == 0 {
		for _, address := range facts.HostAddresses {
			view.Present = append(view.Present, view.Type+" "+address)
		}
	}
	if len(view.Present) > 0 {
		view.State = mailHostRecordOther
	}
	view.CanAdd = view.State == mailHostRecordMissing && view.Zone != "" && view.Type == "AAAA"
	return view, nil
}

// ---- SPF and the IPv6 address -----------------------------------------------

const (
	spfIPv6Covered    = "covered"
	spfIPv6NotCovered = "not_covered"
	spfIPv6Unknown    = "unknown"
)

// spfIPv6Coverage: does this SPF record let the server's IPv6 address send?
// Only what can be told for certain is answered: a record that hands the
// question on (include, redirect, exists, ptr, macros) or a lookup nobody
// answered is unknown. mailHost is taken to have the address when hostHasIt:
// its AAAA record is on its way, or has its own button, so a second step is
// not asked for.
func spfIPv6Coverage(ctx context.Context, spf, domain, ip, mailHost string, hostHasIt bool, lookups []setupProviderRecordLookup) string {
	want := net.ParseIP(ip)
	unsure := false
	ask := func(name string, qtype uint16) []string {
		answered := false
		var values []string
		for _, lookup := range lookups {
			got, err := lookup(ctx, name, qtype)
			var dnsErr *net.DNSError
			if err != nil && !(errors.As(err, &dnsErr) && dnsErr.IsNotFound) {
				continue
			}
			answered = true
			values = append(values, got...)
		}
		if !answered {
			unsure = true
		}
		return values
	}
	within := func(address net.IP, prefix string) bool {
		if address == nil || address.To4() != nil || want == nil {
			return false
		}
		if prefix == "" {
			prefix = "128"
		}
		_, network, err := net.ParseCIDR(address.String() + "/" + prefix)
		return err == nil && network.Contains(want)
	}
	hostCovers := func(name, prefix string) bool {
		if hostHasIt && canonicalDNSName(name) == canonicalDNSName(mailHost) {
			return true
		}
		for _, address := range ask(canonicalDNSName(name), dnswire.TypeAAAA) {
			if within(net.ParseIP(address), prefix) {
				return true
			}
		}
		return false
	}
	for _, term := range strings.Fields(strings.ToLower(spf))[1:] {
		qualifier := "+"
		if strings.ContainsAny(term[:1], "+-~?") {
			qualifier, term = term[:1], term[1:]
		}
		if strings.Contains(term, "%") || strings.HasPrefix(term, "redirect=") {
			unsure = true
			continue
		}
		mechanism, value, _ := strings.Cut(term, ":")
		prefix := ""
		if mechanism != "ip6" && mechanism != "ip4" {
			// a, a:name, a/24, a:name//64, a:name/24//64
			target := &mechanism
			if value != "" {
				target = &value
			}
			if before, after, found := strings.Cut(*target, "//"); found {
				*target, prefix = before, after
			}
			*target, _, _ = strings.Cut(*target, "/")
		}
		if value == "" {
			value = domain
		}
		matched := false
		switch mechanism {
		case "ip6":
			address, bits, _ := strings.Cut(value, "/")
			matched = within(net.ParseIP(address), bits)
		case "a":
			matched = hostCovers(value, prefix)
		case "mx":
			for _, mx := range ask(canonicalDNSName(value), dnswire.TypeMX) {
				if fields := strings.Fields(mx); len(fields) == 2 && hostCovers(fields[1], prefix) {
					matched = true
				}
			}
		case "all":
			matched = qualifier == "+"
			if !matched {
				if unsure {
					return spfIPv6Unknown
				}
				return spfIPv6NotCovered
			}
		case "ip4", "":
		default:
			if !strings.HasPrefix(mechanism, "exp=") {
				unsure = true
			}
		}
		if matched {
			if qualifier == "+" {
				return spfIPv6Covered
			}
			// An owner's own rule against the address: not judged here.
			return spfIPv6Unknown
		}
	}
	if unsure {
		return spfIPv6Unknown
	}
	return spfIPv6NotCovered
}

// spfWithIPv6 puts the address first, so nothing in the record stops it.
func spfWithIPv6(spf, ip string) string {
	fields := strings.Fields(spf)
	return strings.Join(append([]string{fields[0], "ip6:" + ip}, fields[1:]...), " ")
}

// mailAddressReport fills the report's per-address part from the Agent's
// answer. An Agent without the new fields leaves it empty.
func (p *Panel) mailAddressReport(ctx context.Context, report *mailHealthReport, mh transport.MailHealthResponse, domain, spf string) error {
	added, err := p.mailHostAddressAddedByPanel(ctx, mh.Myhostname)
	if err != nil {
		return err
	}
	report.HostAdded = added
	for _, facts := range mh.Addresses {
		record, err := p.mailHostRecord(ctx, facts, mh.Myhostname)
		if err != nil {
			return err
		}
		if record != nil {
			report.HostRecords = append(report.HostRecords, *record)
		}
		report.Addresses = append(report.Addresses, mailAddressVerdict(facts, mh.Myhostname, record != nil && record.State == mailHostRecordPending))
		if facts.Family != transport.MailFamilyIPv6 || len(strings.Fields(spf)) == 0 {
			continue
		}
		curedByHost := record == nil && facts.HostLookup == transport.MailDNSLookupDone || record != nil && record.State != mailHostRecordOther
		if spfIPv6Coverage(ctx, spf, domain, facts.IP, mh.Myhostname, curedByHost, setupProviderRecordResolvers()) == spfIPv6NotCovered {
			report.SPFIPv6 = &mailSPFIPv6View{Name: domain, IP: facts.IP, Current: spf, Suggested: spfWithIPv6(spf, facts.IP)}
		}
	}
	return nil
}

// ---- The one button ---------------------------------------------------------

const (
	mailHostAddressPath = "/api/v1/dns/mail-host-address"

	errCodeMailHostAddressChanged   = "MAIL_HOST_ADDRESS_CHANGED"
	errCodeMailHostAddressElsewhere = "MAIL_HOST_ADDRESS_ELSEWHERE"
	errCodeMailHostAddressOther     = "MAIL_HOST_ADDRESS_OTHER"
)

// handleMailHostAddress adds the AAAA record of the mail server's name, the
// one the card showed (POST {name, content}), through the panel's own record
// writing. The record is worked out again here from the server's own answer; a
// request that names another one changes nothing. Nothing that is there is
// changed or removed, and a second press finds the record and says so.
func (p *Panel) handleMailHostAddress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if caller := currentCaller(r); caller == nil || !caller.hasAccountRole(roleAdmin) {
		writeCodedError(w, http.StatusForbidden, "ADMIN_ONLY", "administrator access is required", "")
		return
	}
	if r.Method != http.MethodPost {
		rejectRouteMethod(w, []string{http.MethodPost})
		return
	}
	reportOperationPlan(r.Context(), "check", "save", "publish")
	reportOperationStep(r.Context(), "check")
	var request struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if !decodeDNSRequest(w, r, &request) {
		return
	}
	var mh transport.MailHealthResponse
	if err := p.callAgentContext(r.Context(), "Agent.MailHealth", &transport.Empty{}, &mh); err != nil {
		writeAgentError(w, err, "mail health")
		return
	}
	name := canonicalDNSName(mh.Myhostname)
	var facts *transport.MailSendingAddress
	for i := range mh.Addresses {
		if mh.Addresses[i].Family == transport.MailFamilyIPv6 {
			facts = &mh.Addresses[i]
		}
	}
	if _, err := hostname.CanonicalFQDN(name); err != nil || facts == nil || request.Name != name || !net.ParseIP(facts.IP).Equal(net.ParseIP(request.Content)) {
		writeCodedError(w, http.StatusConflict, errCodeMailHostAddressChanged, "Nothing was changed: the mail server's name or IPv6 address is not the one shown any more. Look at the check again.", "")
		return
	}
	// The zone's records decide here, not what public DNS answered.
	facts.HostLookup, facts.HostAddresses = transport.MailDNSLookupDone, nil
	record, err := p.mailHostRecord(r.Context(), *facts, name)
	if err != nil {
		writeServerError(w, err)
		return
	}
	switch {
	case record == nil || record.Zone == "":
		writeCodedError(w, http.StatusConflict, errCodeMailHostAddressElsewhere, "Nothing was changed: the DNS zone of the mail server's name is not on this server.", "")
		return
	case record.State == mailHostRecordPending:
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "already": true})
		return
	case !record.CanAdd:
		writeMailHostAddressOther(w)
		return
	}
	if !p.requireDNSPublisherOrHeldChange(w, r.Context()) {
		return
	}
	reportOperationStep(r.Context(), "save")
	switch err := p.saveMailHostAddress(r.Context(), mailHostAddressNote{Zone: record.Zone, Name: record.Name, Content: record.Content, By: mailHostAddressByOwner}, ""); {
	case errors.Is(err, errMailHostAddressThere):
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "already": true})
		return
	case errors.Is(err, errMailHostAddressOther):
		writeMailHostAddressOther(w)
		return
	case err != nil:
		writeServerError(w, err)
		return
	}
	if strings.HasPrefix(record.EditorPath, "/domains/infrastructure/") {
		p.audit(r, "dns.infrastructure.record_add", "dns_zone", 0)
	} else {
		p.audit(r, fmt.Sprintf("dns.record_add:%s %s", record.Type, record.Name), "dns_zone", 0)
	}
	reportOperationStep(r.Context(), "publish")
	publication, ok := p.publishDNSMutation(w, r.Context(), record.Zone)
	if !ok {
		return
	}
	if publication == dnsPublicationPublished {
		p.noteMailHostAddressPublished(r.Context(), record.Name)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "publication": publication})
}

func writeMailHostAddressOther(w http.ResponseWriter) {
	writeCodedError(w, http.StatusConflict, errCodeMailHostAddressOther, "Nothing was changed: the mail server's name already has another address record. Look at it in the zone and decide which one stays.", "")
}
