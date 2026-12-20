package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The mail server's forwarding map, in one place (D-056; 20 Dec 2026).
//
// The Panel says what it wants for each forwarded address
// (transport.MailForwarding): the address, the one to twenty addresses its
// mail goes to, and whether the mailbox of the same address keeps the mail
// too. Only this file knows how the mail server writes that down; the RPCs
// that write or read the map (UpdateMailForwarding, SyncMailConfig,
// DeleteMailAccount, the out-of-office reply's address rule) ask here. A
// second mail server (Exim is planned, D-055) pays only its own half: its own
// form of these few functions.
//
// Today: Postfix's virtual_alias_maps file, one line per address:
//
//	source target[,target...]
//
// Several destinations are one line with the targets separated by commas
// (virtual(5)). "Keep it in the mailbox too" is the address listed among its
// own targets, first: Postfix does not expand an address that a lookup maps
// to itself again, so that copy is delivered to the mailbox through
// virtual_mailbox_maps while the other targets get theirs. Without it the
// alias map takes the mail away from the mailbox, which is what every
// forwarder did before 20 Dec 2026 and what one without the choice still
// does. Checked by this file's unit tests on the rendered lines; delivery on a
// real Postfix is the release's real-system check.
//
// A catch-all (21 Dec 2026). Postfix asks the alias map before the mailbox
// map, and a catch-all line "@domain target" answers for every address of the
// domain that has no line of its own, mailboxes included. So while a domain
// has a catch-all, the map also holds "box box" for every mailbox of that
// domain without a line of its own: the mailbox keeps its mail and only
// addresses that are no mailbox reach the catch-all, as the screen promises.
// A domain without a catch-all gets no such line. Such an identity line is
// never read back as a forwarder: "box box" alone means "delivered to its
// mailbox".
//
// Posta sunucusunun yönlendirme haritası tek yerde: panel ne istediğini
// söyler, Postfix'in satırını yalnız bu dosya yazar. Birden çok hedef virgülle
// tek satırdır; "posta kutusunda da kalsın" adresin kendi hedefleri arasında
// ilk sırada yazılmasıdır.

// canonicalAgentForwardings checks the Panel's whole forwarding state and
// returns it canonical: one entry per source, its destinations in the order
// given. A request an earlier Panel sent (one Destination) is read as a list
// of one. Refused as a whole: an invalid address, a source given twice, no
// destination or more than transport.MaxForwardDestinations, a destination
// listed twice, both forms in one entry, or "keep" on a catch-all. A
// destination equal to its source stays accepted: such a forwarder could be
// stored before 20 Dec 2026 and the map keeps meaning what it meant.
func canonicalAgentForwardings(forwardings []transport.MailForwarding) ([]transport.MailForwarding, error) {
	out := make([]transport.MailForwarding, 0, len(forwardings))
	seen := make(map[string]struct{}, len(forwardings))
	for _, forwarding := range forwardings {
		source, err := transport.CanonicalForwardSource(forwarding.Source)
		if err != nil {
			return nil, fmt.Errorf("invalid forwarding source: %w", err)
		}
		if _, duplicate := seen[source]; duplicate {
			return nil, fmt.Errorf("duplicate forwarding source: %s", source)
		}
		seen[source] = struct{}{}
		if strings.TrimSpace(forwarding.Destination) != "" && len(forwarding.Destinations) > 0 {
			return nil, fmt.Errorf("forwarding %s carries both a destination and a list of destinations", source)
		}
		targets := forwarding.Targets()
		if len(targets) == 0 {
			// Read like before (CanonicalMailAddress of the empty string), so an
			// empty request is refused in the words it always was.
			targets = []string{""}
		}
		if len(targets) > transport.MaxForwardDestinations {
			return nil, fmt.Errorf("forwarding %s has %d destinations; at most %d are accepted",
				source, len(targets), transport.MaxForwardDestinations)
		}
		destinations := make([]string, 0, len(targets))
		listed := make(map[string]struct{}, len(targets))
		for _, target := range targets {
			destination, err := transport.CanonicalMailAddress(target)
			if err != nil {
				return nil, fmt.Errorf("invalid forwarding destination: %w", err)
			}
			if _, twice := listed[destination]; twice {
				return nil, fmt.Errorf("forwarding %s lists %s twice", source, destination)
			}
			listed[destination] = struct{}{}
			destinations = append(destinations, destination)
		}
		if forwarding.KeepInMailbox && strings.HasPrefix(source, "@") {
			return nil, fmt.Errorf("a catch-all cannot keep mail in a mailbox")
		}
		out = append(out, transport.MailForwarding{
			Source: source, Destinations: destinations, KeepInMailbox: forwarding.KeepInMailbox,
		})
	}
	return out, nil
}

// postfixVirtualLine is one canonical forwarding as a line of Postfix's alias
// map.
func postfixVirtualLine(forwarding transport.MailForwarding) string {
	targets := make([]string, 0, len(forwarding.Destinations)+1)
	if forwarding.KeepInMailbox {
		targets = append(targets, forwarding.Source)
	}
	for _, destination := range forwarding.Destinations {
		if forwarding.KeepInMailbox && destination == forwarding.Source {
			continue
		}
		targets = append(targets, destination)
	}
	return forwarding.Source + " " + strings.Join(targets, ",")
}

// postfixVirtualLines is the whole canonical state as the map's lines, sorted
// (the order a lookup table is written in does not change what it answers):
// the forwarders' lines and, for each domain with a catch-all, the identity
// line of every mailbox of that domain that has no line of its own. mailboxes
// are the server's mailbox addresses (the mailbox map's keys).
func postfixVirtualLines(forwardings []transport.MailForwarding, mailboxes []string) []string {
	lines := make([]string, 0, len(forwardings))
	sources := make(map[string]bool, len(forwardings))
	catchAll := map[string]bool{}
	for _, forwarding := range forwardings {
		lines = append(lines, postfixVirtualLine(forwarding))
		sources[forwarding.Source] = true
		if strings.HasPrefix(forwarding.Source, "@") {
			catchAll[forwarding.Source[1:]] = true
		}
	}
	added := map[string]bool{}
	for _, mailbox := range mailboxes {
		mailbox = strings.ToLower(strings.TrimSpace(mailbox))
		if sources[mailbox] || added[mailbox] || !catchAll[mailDomainOf(mailbox)] {
			continue
		}
		added[mailbox] = true
		lines = append(lines, mailbox+" "+mailbox)
	}
	sort.Strings(lines)
	return lines
}

// mailDomainOf is the domain of an address ("" when it has none).
func mailDomainOf(address string) string {
	at := strings.LastIndexByte(address, '@')
	if at < 0 {
		return ""
	}
	return address[at+1:]
}

// mailboxesInPostfixMailboxMap lists the mailbox addresses of Postfix's
// mailbox map (its keys), the server's own record of the mailboxes.
func mailboxesInPostfixMailboxMap(content []byte) []string {
	var mailboxes []string
	for _, line := range splitMailFile(content) {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.HasPrefix(fields[0], "#") || !strings.Contains(fields[0], "@") {
			continue
		}
		mailboxes = append(mailboxes, strings.ToLower(fields[0]))
	}
	return mailboxes
}

// postfixVirtualIdentity reports whether a map line maps its address only to
// itself (a catch-all's identity line, or a forwarder to itself an earlier
// release could store): its mail is delivered to its mailbox.
func postfixVirtualIdentity(fields []string) bool {
	if len(fields) < 2 {
		return false
	}
	targets := transport.SplitForwardDestinations(strings.Join(fields[1:], " "))
	return len(targets) == 1 && strings.EqualFold(targets[0], fields[0])
}

// postfixVirtualHasCatchAll reports whether the map holds a catch-all line
// of the domain.
func postfixVirtualHasCatchAll(content []byte, domain string) bool {
	return domain != "" && mailFileHasKey(content, "@"+domain)
}

// withMailboxInPostfixVirtual gives a new mailbox its identity line when its
// domain has a catch-all and the address has no line of its own, so the
// catch-all does not take the new mailbox's mail. changed reports whether the
// map's text changed.
func withMailboxInPostfixVirtual(content []byte, email string) (next []byte, changed bool) {
	if !postfixVirtualHasCatchAll(content, mailDomainOf(email)) || mailFileHasKey(content, email) {
		return content, false
	}
	lines := append(splitMailFile(content), email+" "+email)
	sort.Strings(lines)
	return renderMailFile(lines), true
}

// forwardingsFromPostfixVirtual reads the map back: one entry per line, its
// targets as written (Destination "a,b"; Targets splits it). Comments and
// lines without a target are skipped.
func forwardingsFromPostfixVirtual(content []byte) []transport.MailForwarding {
	var forwardings []transport.MailForwarding
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || postfixVirtualIdentity(fields) {
			continue
		}
		forwardings = append(forwardings, transport.MailForwarding{Source: fields[0], Destination: strings.Join(fields[1:], " ")})
	}
	return forwardings
}

// withoutMailboxInPostfixVirtual takes a deleted mailbox out of its own
// forwarding's targets (the "keep it in the mailbox too" copy), so its mail
// keeps going to the other destinations and no copy is sent to a mailbox
// that is gone. A line that maps the address only to itself goes when its
// domain has a catch-all (the address is no mailbox any more, so the
// catch-all answers for it) and is left as it was otherwise. changed reports
// whether the map's text changed.
func withoutMailboxInPostfixVirtual(content []byte, email string) (next []byte, changed bool) {
	lines := splitMailFile(content)
	for index, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != email {
			continue
		}
		if postfixVirtualIdentity(fields) {
			if !postfixVirtualHasCatchAll(content, mailDomainOf(email)) {
				return content, false
			}
			return renderMailFile(append(lines[:index:index], lines[index+1:]...)), true
		}
		targets := transport.SplitForwardDestinations(strings.Join(fields[1:], " "))
		kept := make([]string, 0, len(targets))
		for _, target := range targets {
			if !strings.EqualFold(target, email) {
				kept = append(kept, target)
			}
		}
		if len(kept) == len(targets) || len(kept) == 0 {
			return content, false
		}
		lines[index] = email + " " + strings.Join(kept, ",")
		return renderMailFile(lines), true
	}
	return content, false
}
