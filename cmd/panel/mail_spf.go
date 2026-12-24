package main

import (
	"context"
	"errors"
	"net"
	"strings"

	"github.com/alicelik/celikpanel/internal/dnswire"
	"github.com/alicelik/celikpanel/internal/transport"
)

// One judgement of a domain's SPF record for the mail health line, the mail
// authentication card and its button: does the record let every address this
// server sends from send? A record that does is right, whatever its wording.
// One that does not is completed, never replaced: the owner's terms and
// ending stay and only the missing addresses are added.
//
// Bir alan adinin SPF kaydi icin tek yargi: saglik satiri, kimlik dogrulama
// karti ve dugmesi ayni sonucu kullanir. Kayit tamamlanir, degistirilmez.

const (
	spfCovered    = "covered"
	spfNotCovered = "not_covered"
	spfUnknown    = "unknown"

	// RFC 7208 4.6.4: more terms that need a DNS question make the whole
	// record invalid for the receiver.
	spfMaxLookupTerms = 10
)

// Why a record cannot be completed safely; nothing is written then.
const (
	mailPolicySeveral    = "several"
	mailPolicyUnreadable = "unreadable"
	spfRedirects         = "redirect"
	spfTooManyLookups    = "lookups"
)

// spfSender is one address mail leaves from. HostHasIt: the mail server's
// name has the address, or its missing record is already dealt with
// elsewhere on the page, so a second step is not asked for.
type spfSender struct {
	IP        string
	HostHasIt bool
}

// spfAsker asks every lookup once per question.
type spfAsker struct {
	lookups []setupProviderRecordLookup
	known   map[string]spfAnswer
}

type spfAnswer struct {
	values   []string
	answered bool
}

func (a *spfAsker) ask(ctx context.Context, name string, qtype uint16) ([]string, bool) {
	name = canonicalDNSName(name)
	key := name + "/" + string(rune(qtype))
	if got, ok := a.known[key]; ok {
		return got.values, got.answered
	}
	var got spfAnswer
	for _, lookup := range a.lookups {
		values, err := lookup(ctx, name, qtype)
		var dnsErr *net.DNSError
		if err != nil && !(errors.As(err, &dnsErr) && dnsErr.IsNotFound) {
			continue
		}
		got.answered = true
		got.values = append(got.values, values...)
	}
	if a.known == nil {
		a.known = map[string]spfAnswer{}
	}
	a.known[key] = got
	return got.values, got.answered
}

// spfWalk reads one record for one address.
type spfWalk struct {
	asker    *spfAsker
	want     net.IP
	mailHost string
	hostHas  bool
	terms    int
	// broken: the record is not valid SPF; redirects: it hands on.
	broken, redirects bool
}

// spfCoverage: does this SPF record let the address send? Only what can be
// told for certain is answered: exists, ptr, macros, or a lookup nobody
// answered make it unknown.
func (w *spfWalk) coverage(ctx context.Context, spf, domain string, nested bool) string {
	v4 := w.want.To4() != nil
	unsure := false
	within := func(address net.IP, prefix string) bool {
		if address == nil || (address.To4() != nil) != v4 {
			return false
		}
		if prefix == "" {
			return address.Equal(w.want)
		}
		_, network, err := net.ParseCIDR(address.String() + "/" + prefix)
		return err == nil && network.Contains(w.want)
	}
	hostCovers := func(name, prefix string) bool {
		if w.hostHas && canonicalDNSName(name) == canonicalDNSName(w.mailHost) {
			return true
		}
		qtype := uint16(dnswire.TypeAAAA)
		if v4 {
			qtype = dnswire.TypeA
		}
		addresses, answered := w.asker.ask(ctx, name, qtype)
		unsure = unsure || !answered
		for _, address := range addresses {
			if within(net.ParseIP(address), prefix) {
				return true
			}
		}
		return false
	}
	// other reads the record another name publishes.
	other := func(name string) string {
		if name == "" || strings.Contains(name, "%") {
			return spfUnknown
		}
		values, answered := w.asker.ask(ctx, name, dnswire.TypeTXT)
		policies := []string{}
		for _, value := range values {
			// Two resolvers give the same record twice.
			if mailTXTFamily(value) == mailTXTSPF && !stringIn(value, policies...) {
				policies = append(policies, value)
			}
		}
		if !answered || len(policies) != 1 {
			return spfUnknown
		}
		return w.coverage(ctx, policies[0], canonicalDNSName(name), true)
	}
	redirect := ""
	for _, term := range strings.Fields(strings.ToLower(spf))[1:] {
		qualifier := "+"
		if strings.ContainsAny(term[:1], "+-~?") {
			qualifier, term = term[:1], term[1:]
		}
		if at := strings.IndexAny(term, "=:/"); at > 0 && term[at] == '=' {
			// A modifier; the ones RFC 7208 does not know are ignored.
			if name, value, _ := strings.Cut(term, "="); name == "redirect" {
				redirect = value
				w.redirects = w.redirects || !nested
			}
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
			var prefix6 string
			*target, prefix6, _ = strings.Cut(*target, "//")
			*target, prefix, _ = strings.Cut(*target, "/")
			if !v4 {
				prefix = prefix6
			}
		}
		if stringIn(mechanism, "include", "a", "mx", "ptr", "exists") {
			if w.terms++; w.terms > spfMaxLookupTerms {
				return spfUnknown
			}
		}
		if strings.Contains(value, "%") {
			unsure = true
			continue
		}
		if value == "" && stringIn(mechanism, "a", "mx") {
			value = domain
		}
		matched := false
		switch mechanism {
		case "ip4", "ip6":
			address, bits, _ := strings.Cut(value, "/")
			ip := net.ParseIP(address)
			if ip == nil || (ip.To4() != nil) != (mechanism == "ip4") {
				w.broken = w.broken || !nested
				return spfUnknown
			}
			matched = within(ip, bits)
		case "a":
			matched = hostCovers(value, prefix)
		case "mx":
			servers, answered := w.asker.ask(ctx, value, dnswire.TypeMX)
			unsure = unsure || !answered
			for _, mx := range servers {
				if fields := strings.Fields(mx); len(fields) == 2 && hostCovers(fields[1], prefix) {
					matched = true
				}
			}
		case "include":
			switch other(value) {
			case spfCovered:
				matched = true
			case spfUnknown:
				unsure = true
			}
		case "ptr", "exists":
			unsure = true
		case "all":
			switch {
			case qualifier == "+":
				return spfCovered
			case unsure:
				return spfUnknown
			}
			return spfNotCovered
		default:
			w.broken = w.broken || !nested
			return spfUnknown
		}
		switch {
		case matched && qualifier == "+":
			return spfCovered
		case matched && nested:
			return spfNotCovered
		case matched:
			// An owner's own rule against the address: not judged here.
			return spfUnknown
		}
	}
	if redirect != "" {
		if w.terms++; w.terms > spfMaxLookupTerms {
			return spfUnknown
		}
		if got := other(redirect); got != spfNotCovered {
			return got
		}
	}
	if unsure {
		return spfUnknown
	}
	return spfNotCovered
}

// spfJudgement is what the policies found at one place say.
type spfJudgement struct {
	// Right: every address may send, as far as can be told.
	Right   bool
	Missing []string
	// Problem: why the record cannot be completed (mailPolicy*, spf*).
	Problem string
	// Needs: the terms this server needs; New: the record with them.
	Needs, New string
}

func judgeSPF(ctx context.Context, policies []string, domain, mailHost string, senders []spfSender, lookups []setupProviderRecordLookup) spfJudgement {
	if len(policies) != 1 {
		return spfJudgement{Problem: mailPolicySeveral}
	}
	policy := policies[0]
	if !mailPolicyReadable(policy) || len(strings.Fields(policy)) == 0 {
		return spfJudgement{Problem: mailPolicyUnreadable}
	}
	judgement := spfJudgement{}
	asker := &spfAsker{lookups: lookups}
	var needs []string
	for _, sender := range senders {
		ip := net.ParseIP(sender.IP)
		if ip == nil {
			continue
		}
		walk := &spfWalk{asker: asker, want: ip, mailHost: mailHost, hostHas: sender.HostHasIt}
		covered := walk.coverage(ctx, policy, domain, false)
		tooMany := walk.terms > spfMaxLookupTerms && covered != spfCovered
		switch {
		case walk.broken:
			judgement.Problem = mailPolicyUnreadable
		case covered != spfNotCovered && !tooMany:
			continue
		case tooMany:
			judgement.Problem = spfTooManyLookups
		case walk.redirects && judgement.Problem == "":
			judgement.Problem = spfRedirects
		}
		judgement.Missing = append(judgement.Missing, ip.String())
		term := "ip6:"
		if ip.To4() != nil {
			term = "ip4:"
		}
		needs = append(needs, term+ip.String())
	}
	judgement.Right = len(judgement.Missing) == 0
	judgement.Needs = strings.Join(needs, " ")
	if !judgement.Right && judgement.Problem == "" {
		judgement.New = completeSPF(policy, needs...)
	}
	return judgement
}

// completeSPF adds the terms an SPF record lacks before its ending ("all" or
// "redirect=") and keeps everything else in its order. The first setup
// (mergeServerSetupSPF) and the mail card both complete with it.
func completeSPF(policy string, terms ...string) string {
	fields := strings.Fields(policy)
	insert := len(fields)
	for index, field := range fields {
		lower := strings.ToLower(field)
		if strings.HasSuffix(lower, "all") && len(lower) <= 4 || strings.HasPrefix(lower, "redirect=") {
			insert = index
			break
		}
	}
	completed := append([]string{}, fields[:insert]...)
	for _, term := range terms {
		present := false
		for _, field := range fields {
			present = present || strings.EqualFold(field, term)
		}
		if !present {
			completed = append(completed, term)
		}
	}
	return strings.Join(append(completed, fields[insert:]...), " ")
}

const (
	mailSPFOK         = "ok"
	mailSPFPending    = "pending"
	mailSPFMissing    = "missing"
	mailSPFIncomplete = "incomplete"
	mailSPFReview     = "review"
)

// mailSPFState is the state of a domain's SPF record: right in public DNS
// (ok), right in the zone and not seen outside yet (pending), not there
// (missing), without an address of this server (incomplete), or one that the
// owner has to look at (review). Current is what the judgement is about.
type mailSPFState struct {
	Status  string
	Current []string
	spfJudgement
}

// mailSPFQuestion is what the state is worked out from. ZoneKept: the panel
// writes this domain's DNS (here or on the main DNS server).
type mailSPFQuestion struct {
	Domain, MailHost string
	ZoneKept         bool
	Zone, Live       []string
	Senders          []spfSender
	Lookups          []setupProviderRecordLookup
}

func (q mailSPFQuestion) state(ctx context.Context) mailSPFState {
	judge := func(policies []string) mailSPFState {
		judgement := judgeSPF(ctx, policies, q.Domain, q.MailHost, q.Senders, q.Lookups)
		state := mailSPFState{Status: mailSPFIncomplete, Current: policies, spfJudgement: judgement}
		if judgement.Problem != "" {
			state.Status = mailSPFReview
		}
		return state
	}
	if len(q.Live) > 0 {
		state := judge(q.Live)
		if state.Right {
			state.Status = mailSPFOK
		}
		if state.Right || !q.ZoneKept {
			return state
		}
	}
	if len(q.Zone) == 0 {
		return mailSPFState{Status: mailSPFMissing, spfJudgement: spfJudgement{New: spfRecommended()}}
	}
	state := judge(q.Zone)
	if state.Right {
		state.Status = mailSPFPending
	}
	return state
}

// spfSenders are the addresses SPF is read for: the ones mail leaves from
// that are visible from outside.
func (p *Panel) spfSenders(ctx context.Context, mh transport.MailHealthResponse) ([]spfSender, error) {
	var senders []spfSender
	for _, facts := range mh.Addresses {
		if mailAddressPrivate(facts.IP) {
			continue
		}
		record, err := p.mailHostRecord(ctx, facts, mh.Myhostname)
		if err != nil {
			return nil, err
		}
		senders = append(senders, spfSender{IP: facts.IP,
			HostHasIt: record == nil && facts.HostLookup == transport.MailDNSLookupDone || record != nil && record.State != mailHostRecordOther})
	}
	return senders, nil
}

// recordsLookup answers from a zone the panel keeps, so a record that is in
// it and not seen outside yet counts. It says nothing about other names.
func recordsLookup(zone string, records []DNSRecord) setupProviderRecordLookup {
	types := map[uint16]string{dnswire.TypeA: "A", dnswire.TypeAAAA: "AAAA", dnswire.TypeMX: "MX", dnswire.TypeTXT: "TXT"}
	return func(_ context.Context, name string, qtype uint16) ([]string, error) {
		if types[qtype] == "" || !serverSetupDNSNameWithin(name, zone) {
			return nil, errors.New("not in this zone")
		}
		var values []string
		for range 8 {
			alias := ""
			for _, record := range records {
				if record.Disabled || canonicalDNSName(record.Name) != name {
					continue
				}
				switch {
				case record.Type == "CNAME":
					alias = canonicalDNSName(record.Content)
				case record.Type != types[qtype]:
				case qtype == dnswire.TypeMX:
					values = append(values, "0 "+canonicalDNSName(record.Content))
				case qtype == dnswire.TypeTXT:
					value, _ := storedMailPolicy(record.Content)
					values = append(values, value)
				default:
					values = append(values, record.Content)
				}
			}
			if alias == "" || len(values) > 0 {
				break
			}
			if !serverSetupDNSNameWithin(alias, zone) {
				return nil, errors.New("not in this zone")
			}
			name = alias
		}
		if len(values) == 0 {
			return nil, &net.DNSError{Err: "no such record", Name: name, IsNotFound: true}
		}
		return values, nil
	}
}

// localZoneRecords are the records of a zone here that a mail check reads.
func (p *Panel) localZoneRecords(ctx context.Context, zoneID int) ([]DNSRecord, error) {
	rows, err := p.db.GetDB().QueryContext(ctx, `SELECT name, type, content FROM pdns_records
		WHERE domain_id = ? AND type IN ('A', 'AAAA', 'MX', 'CNAME', 'TXT') AND COALESCE(disabled, 0) = 0 ORDER BY id`, zoneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []DNSRecord
	for rows.Next() {
		var record DNSRecord
		if err := rows.Scan(&record.Name, &record.Type, &record.Content); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}
