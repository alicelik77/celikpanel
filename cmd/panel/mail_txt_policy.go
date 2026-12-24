package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The TXT records mail needs share their names with the owner's others: a
// domain's own name also holds site verifications and the like. Until beta.7
// the mail card's button wrote its value over every TXT record at the name.
// Now one write names the one record it may change (mailTXTWrite); everything
// else at the name, disabled records too, stays as it is. The zone on this
// server and the zone on the main DNS server go through the same decision.
//
// Posta kayitlari adlarini sahibin baska TXT kayitlariyla paylasir. Bir yazma
// yalniz kendi kaydina dokunur; ayni addaki her sey oldugu gibi kalir.

const (
	mailTXTSPF   = "v=spf1"
	mailTXTDKIM  = "v=dkim1"
	mailTXTDMARC = "v=dmarc1"
)

// storedTXT reads a TXT value as it is stored: plain, or quoted strings with
// the escapes of a zone file. ok is false when it cannot be read.
func storedTXT(content string) (value string, ok bool) {
	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, `"`) {
		return content, content != ""
	}
	var b strings.Builder
	for i := 0; i < len(content); {
		if content[i] == ' ' || content[i] == '\t' {
			i++
			continue
		}
		if content[i] != '"' {
			return "", false
		}
		closed := false
		for i++; i < len(content) && !closed; i++ {
			switch c := content[i]; {
			case c == '"':
				closed = true
			case c != '\\':
				b.WriteByte(c)
			case i+3 < len(content) && content[i+1] >= '0' && content[i+1] <= '9':
				code, err := strconv.ParseUint(content[i+1:i+4], 10, 8)
				if err != nil {
					return "", false
				}
				b.WriteByte(byte(code))
				i += 3
			case i+1 < len(content):
				i++
				b.WriteByte(content[i])
			default:
				return "", false
			}
		}
		if !closed {
			return "", false
		}
	}
	return b.String(), true
}

// mailTXTFamily says which mail policy a TXT value is ("" for any other
// record), whatever its letter case.
func mailTXTFamily(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == mailTXTSPF || strings.HasPrefix(value, mailTXTSPF+" ") || strings.HasPrefix(value, mailTXTSPF+";") {
		return mailTXTSPF
	}
	first, _, _ := strings.Cut(value, ";")
	tag, version, found := strings.Cut(first, "=")
	if !found || strings.TrimSpace(tag) != "v" {
		return ""
	}
	switch strings.TrimSpace(version) {
	case "dkim1":
		return mailTXTDKIM
	case "dmarc1":
		return mailTXTDMARC
	}
	return ""
}

// storedMailPolicy is storedTXT and mailTXTFamily together. A record that
// cannot be read but names the policy is still that policy: it is never
// skipped as somebody else's, and mailPolicyReadable refuses to work on it.
func storedMailPolicy(content string) (value, family string) {
	value, ok := storedTXT(content)
	if ok {
		return value, mailTXTFamily(value)
	}
	lower := strings.ToLower(content)
	for _, family := range []string{mailTXTSPF, mailTXTDKIM, mailTXTDMARC} {
		if strings.Contains(lower, family) {
			return content, family
		}
	}
	return content, ""
}

// mailPolicyReadable: printable ASCII without quotes, so writing it back
// cannot change it.
func mailPolicyReadable(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || value[i] > 0x7e || value[i] == '"' || value[i] == '\\' {
			return false
		}
	}
	return true
}

// mailPolicies are the values of one policy family among stored TXT records.
func mailPolicies(contents []string, family string) []string {
	var found []string
	for _, content := range contents {
		if value, kind := storedMailPolicy(content); kind == family {
			found = append(found, value)
		}
	}
	return found
}

// remoteTXTContents are the enabled TXT records at a name in a record list.
func remoteTXTContents(records []DNSRecord, name string) []string {
	var contents []string
	for _, record := range records {
		if record.Type == "TXT" && record.Name == name && !record.Disabled {
			contents = append(contents, record.Content)
		}
	}
	return contents
}

func (p *Panel) zoneTXTContents(ctx context.Context, zoneID int, name string) ([]string, error) {
	rows, err := p.db.GetDB().QueryContext(ctx,
		`SELECT content FROM pdns_records WHERE domain_id = ? AND type = 'TXT' AND name = ? AND COALESCE(disabled, 0) = 0 ORDER BY id`, zoneID, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var contents []string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return nil, err
		}
		contents = append(contents, content)
	}
	return contents, rows.Err()
}

var (
	// errMailTXTChanged: what is at the name is not what the value was made
	// from any more.
	errMailTXTChanged = errors.New("the mail record changed since it was read")
	// errMailTXTOwners: another DKIM record is at the name; it is the owner's.
	errMailTXTOwners = errors.New("a different record at this name is kept")
)

// mailTXTWrite is one mail record to write: Value takes the place of the
// policy Old, or is added when Old is empty and there is none.
type mailTXTWrite struct {
	Name, Family string
	Old, Value   string
}

// target picks, among the enabled TXT records at the name, the one the write
// changes; -1 adds a record. At a DKIM name every record that is not exactly
// the value is the owner's, whatever it looks like.
func (w mailTXTWrite) target(contents []string) (int, error) {
	index, others := -1, false
	for i, content := range contents {
		value, family := storedMailPolicy(content)
		switch {
		case w.Family == mailTXTDKIM:
			if value == w.Value {
				return i, nil
			}
			others = true
		case family != w.Family:
		case index >= 0 || value != w.Old:
			return -1, errMailTXTChanged
		default:
			index = i
		}
	}
	if others {
		return -1, errMailTXTOwners
	}
	if index < 0 && w.Old != "" {
		return -1, errMailTXTChanged
	}
	return index, nil
}

// saveMailTXT writes the record into a zone of this server.
func (p *Panel) saveMailTXT(ctx context.Context, zoneID int, w mailTXTWrite) error {
	tx, err := beginDNSWriteTx(ctx, p.db.GetDB())
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx,
		`SELECT id, content FROM pdns_records WHERE domain_id = ? AND type = 'TXT' AND name = ? AND COALESCE(disabled, 0) = 0 ORDER BY id`, zoneID, w.Name)
	if err != nil {
		return fmt.Errorf("read TXT records: %w", err)
	}
	defer rows.Close()
	var ids []int64
	var contents []string
	for rows.Next() {
		var id int64
		var content string
		if err := rows.Scan(&id, &content); err != nil {
			return err
		}
		ids, contents = append(ids, id), append(contents, content)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	index, err := w.target(contents)
	if err != nil {
		return err
	}
	if index >= 0 {
		if value, _ := storedMailPolicy(contents[index]); value == w.Value {
			return nil
		}
		_, err = tx.ExecContext(ctx, `UPDATE pdns_records SET content = ? WHERE id = ?`, splitTXTContent(w.Value), ids[index])
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO pdns_records (domain_id, name, type, content, ttl) VALUES (?, ?, 'TXT', ?, 3600)`, zoneID, w.Name, splitTXTContent(w.Value))
	}
	if err != nil {
		return fmt.Errorf("write TXT record: %w", err)
	}
	return tx.Commit()
}

// inRecords is the same write in the record list of a zone kept on the main
// DNS server.
func (w mailTXTWrite) inRecords(records []DNSRecord) ([]DNSRecord, error) {
	var at []int
	for i, record := range records {
		if record.Type == "TXT" && record.Name == w.Name && !record.Disabled {
			at = append(at, i)
		}
	}
	index, err := w.target(remoteTXTContents(records, w.Name))
	if err != nil {
		return nil, err
	}
	content, err := encodeDNSUserTXT(w.Value)
	if err != nil {
		return nil, err
	}
	if index < 0 {
		return append(records, DNSRecord{Name: w.Name, Type: "TXT", Content: content, TTL: 3600}), nil
	}
	if value, _ := storedMailPolicy(records[at[index]].Content); value != w.Value {
		records[at[index]].Content = content
	}
	return records, nil
}

// dmarcWithPolicy sets the policy in a DMARC record and keeps every other tag
// as the owner wrote it. ok is false when the record cannot be read.
func dmarcWithPolicy(record, policy string) (string, bool) {
	if !mailPolicyReadable(record) {
		return "", false
	}
	tags := strings.Split(record, ";")
	at := -1
	for i, tag := range tags {
		if name, _, found := strings.Cut(tag, "="); found && strings.EqualFold(strings.TrimSpace(name), "p") {
			if at >= 0 {
				return "", false
			}
			at = i
		}
	}
	if at < 0 {
		return strings.Join(append([]string{tags[0], " p=" + policy}, tags[1:]...), ";"), true
	}
	name, value, _ := strings.Cut(tags[at], "=")
	if !strings.EqualFold(strings.TrimSpace(value), policy) {
		tags[at] = name + "=" + policy
	}
	return strings.Join(tags, ";"), true
}

// dmarcPolicyOf is the policy a DMARC record has.
func dmarcPolicyOf(record string) string {
	for _, tag := range strings.Split(record, ";") {
		if name, value, found := strings.Cut(tag, "="); found && strings.EqualFold(strings.TrimSpace(name), "p") {
			return strings.ToLower(strings.TrimSpace(value))
		}
	}
	return ""
}

var dmarcPolicies = []string{"none", "quarantine", "reject"}

// mailServerFacts is what the mail server says about itself and the addresses
// mail leaves from, for screens: the last answer while it is read again.
func (p *Panel) mailServerFacts(ctx context.Context) (transport.MailHealthResponse, error) {
	facts, _, err := p.displayChecks.ready().mailServer.get(ctx, "mail", func(ctx context.Context) (transport.MailHealthResponse, error) {
		var mh transport.MailHealthResponse
		err := p.callAgentContext(ctx, "Agent.MailHealth", &transport.Empty{}, &mh)
		return mh, err
	})
	return facts, err
}
