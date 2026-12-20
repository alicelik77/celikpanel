package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A domain's forwarders (20 Dec 2026, the owner's order "email ile ilgili
// eksiklikleri düzelt"): a forwarded address goes to one or more addresses
// (at most transport.MaxForwardDestinations), and when the address is also a
// mailbox of the domain its mail can stay in the mailbox too.
//
// What the Panel keeps (migration 85): email_forwardings.destination holds
// the canonical destinations joined by ","; keep_in_mailbox says whether the
// mailbox of the same address keeps the mail. A row from before keeps its one
// destination and 0, which is what it always did: the mail goes only to the
// destination. The Panel sends what it wants (transport.MailForwarding); the
// Agent's one place for the mail server's map writes the program's form
// (cmd/agent/mail_forwarding_map.go, D-056).
//
// Rules, each refusal with its reason and next step:
//   - one forwarder per address; a second one for the same address is
//     refused with "change the one there is" (before, the database's unique
//     rule refused it as a server error). An address that is a mailbox's
//     alias is such a forwarder: more addresses are added by changing it;
//   - a destination equal to the forwarded address is a loop, or, for a
//     mailbox, what "Keep it in the mailbox too" is for;
//   - a destination listed twice, none, or more than the cap is refused;
//   - "keep" only for an address that is a mailbox of this domain; a new
//     forwarder of a mailbox keeps by default, so nothing is taken from a
//     mailbox silently. A mailbox that is deleted loses its "keep": its mail
//     goes on to the other destinations (handleDeleteEmailAccount);
//   - the forwarded address is always of this domain (today's check);
//     destinations may be anywhere, as before.
//
// Bir alan adının yönlendirmeleri: bir adres birden çok adrese gidebilir;
// adres aynı zamanda posta kutusuysa posta kutuda da kalabilir. Her ret
// nedenini ve sonraki adımı söyler.

// EmailForwarding is one forwarder as the screens read it.
type EmailForwarding struct {
	ID     int    `json:"id"`
	Source string `json:"source"`
	// Destination is the destinations joined by "," (what earlier screens
	// and API callers read).
	Destination  string   `json:"destination"`
	Destinations []string `json:"destinations"`
	// KeepInMailbox: the mail stays in the mailbox of the same address too.
	KeepInMailbox bool `json:"keep_in_mailbox"`
	// SourceIsMailbox: the forwarded address is also a mailbox here, so
	// "keep" can be chosen; without it the mailbox receives no mail.
	SourceIsMailbox bool `json:"source_is_mailbox"`
	// Version identifies the stored row a change is built from; a change
	// carries it back and is refused when the row changed meanwhile
	// (SETTINGS_CHANGED, like the catch-all).
	Version string `json:"version"`
}

// Refusal codes of the forwarding writes (the screen has words for each).
const (
	errCodeMailForwardNoDestination      = "MAIL_FORWARD_NO_DESTINATION"
	errCodeMailForwardInvalidDestination = "MAIL_FORWARD_INVALID_DESTINATION"
	errCodeMailForwardDuplicate          = "MAIL_FORWARD_DUPLICATE_DESTINATION"
	errCodeMailForwardTooMany            = "MAIL_FORWARD_TOO_MANY"
	errCodeMailForwardLoop               = "MAIL_FORWARD_LOOP"
	errCodeMailForwardSelfMailbox        = "MAIL_FORWARD_SELF_MAILBOX"
	errCodeMailForwardExists             = "MAIL_FORWARD_EXISTS"
	errCodeMailForwardKeepNeedsMailbox   = "MAIL_FORWARD_KEEP_NEEDS_MAILBOX"
	errCodeMailForwardNotFound           = "MAIL_FORWARD_NOT_FOUND"
)

// forwardRefusal is a refused forwarding write: nothing was changed. It is an
// error so a refusal found inside the write's transaction rolls it back.
type forwardRefusal struct {
	status  int
	code    string
	message string
	vars    map[string]string
}

func (r *forwardRefusal) Error() string { return r.message }

func (r *forwardRefusal) write(w http.ResponseWriter) {
	writeCodedErrorVars(w, r.status, r.code, r.message, "", nil, r.vars)
}

// writeForwardingError answers a forwarding write that did not happen.
func writeForwardingError(w http.ResponseWriter, err error) {
	var refusal *forwardRefusal
	if errors.As(err, &refusal) {
		refusal.write(w)
		return
	}
	writeMailDomainMutationError(w, err)
}

// canonicalForwardDestinations reads the destinations a person typed or
// pasted: the list, and the single text field (an earlier screen's and an
// API caller's), each item split at line breaks, spaces, commas and
// semicolons. The result is canonical, in the order given.
func canonicalForwardDestinations(list []string, text string) ([]string, *forwardRefusal) {
	raw := make([]string, 0, len(list)+1)
	for _, item := range list {
		raw = append(raw, transport.SplitForwardDestinations(item)...)
	}
	raw = append(raw, transport.SplitForwardDestinations(text)...)
	if len(raw) == 0 {
		return nil, &forwardRefusal{status: http.StatusBadRequest, code: errCodeMailForwardNoDestination,
			message: "no address to forward to was given, so nothing was changed. Type at least one address."}
	}
	if len(raw) > transport.MaxForwardDestinations {
		return nil, &forwardRefusal{status: http.StatusBadRequest, code: errCodeMailForwardTooMany,
			message: fmt.Sprintf("%d addresses were given; one address can be forwarded to at most %d, so nothing was changed. Remove addresses until %d or fewer remain.",
				len(raw), transport.MaxForwardDestinations, transport.MaxForwardDestinations),
			vars: map[string]string{"count": strconv.Itoa(len(raw)), "max": strconv.Itoa(transport.MaxForwardDestinations)}}
	}
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		address, err := transport.CanonicalMailAddress(item)
		if err != nil {
			return nil, &forwardRefusal{status: http.StatusBadRequest, code: errCodeMailForwardInvalidDestination,
				message: "\"" + item + "\" is not a mail address the panel can forward to, so nothing was changed. Correct it or remove it.",
				vars:    map[string]string{"address": item}}
		}
		if seen[address] {
			return nil, &forwardRefusal{status: http.StatusBadRequest, code: errCodeMailForwardDuplicate,
				message: address + " is listed twice, so nothing was changed. Remove one of them.",
				vars:    map[string]string{"address": address}}
		}
		seen[address] = true
		out = append(out, address)
	}
	return out, nil
}

// forwardSelfRefusal refuses a destination equal to the forwarded address:
// for a mailbox, "keep it in the mailbox too" says that; otherwise it is a
// loop.
func forwardSelfRefusal(source string, destinations []string, isMailbox bool) *forwardRefusal {
	for _, destination := range destinations {
		if destination != source {
			continue
		}
		if isMailbox {
			return &forwardRefusal{status: http.StatusBadRequest, code: errCodeMailForwardSelfMailbox,
				message: source + " is the mailbox itself, so nothing was changed. To keep its mail in the mailbox, remove it from the list and choose \"Keep it in the mailbox too\".",
				vars:    map[string]string{"address": source}}
		}
		return &forwardRefusal{status: http.StatusBadRequest, code: errCodeMailForwardLoop,
			message: source + " would be forwarded to itself, a loop that delivers nowhere, so nothing was changed. Remove it from the list.",
			vars:    map[string]string{"address": source}}
	}
	return nil
}

type forwardingQueryRower interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// forwardSourceIsMailbox reports whether the address is a mailbox here.
func forwardSourceIsMailbox(ctx context.Context, queryer forwardingQueryRower, source string) (bool, error) {
	var count int
	err := queryer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM email_accounts WHERE lower(address) = lower(?)", source).Scan(&count)
	return count > 0, err
}

// storedForwardDestinations reads a stored destination column: one or more
// addresses joined by ",".
func storedForwardDestinations(raw string) ([]string, error) {
	parts := transport.SplitForwardDestinations(raw)
	if len(parts) == 0 {
		return nil, errors.New("no destination")
	}
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		address, err := transport.CanonicalMailAddress(part)
		if err != nil {
			return nil, err
		}
		out = append(out, address)
	}
	return out, nil
}

func (p *Panel) handleListEmailForwardings(w http.ResponseWriter, r *http.Request, domainID int) {
	rows, err := p.db.GetDB().QueryContext(r.Context(), `
		SELECT f.id, f.source, f.destination, f.keep_in_mailbox,
		       EXISTS(SELECT 1 FROM email_accounts a WHERE lower(a.address) = lower(f.source))
		FROM email_forwardings f WHERE f.domain_id = ? ORDER BY f.id`, domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	defer rows.Close()
	forwardings := make([]EmailForwarding, 0)
	for rows.Next() {
		var forwarding EmailForwarding
		var keep, isMailbox bool
		if err := rows.Scan(&forwarding.ID, &forwarding.Source, &forwarding.Destination, &keep, &isMailbox); err != nil {
			writeServerError(w, err)
			return
		}
		forwarding.Version = forwardingVersion(forwarding.Destination, keep)
		forwarding.Destinations = transport.SplitForwardDestinations(forwarding.Destination)
		forwarding.Destination = strings.Join(forwarding.Destinations, ",")
		forwarding.SourceIsMailbox = isMailbox
		// What the map holds: keep only while the mailbox exists.
		forwarding.KeepInMailbox = keep && isMailbox
		// A row from an earlier release may list the mailbox itself among
		// its destinations (the map then keeps the mail in the mailbox): the
		// screens are told that as "keep", with the other destinations.
		if isMailbox {
			others := make([]string, 0, len(forwarding.Destinations))
			for _, destination := range forwarding.Destinations {
				if strings.EqualFold(destination, forwarding.Source) {
					forwarding.KeepInMailbox = true
					continue
				}
				others = append(others, destination)
			}
			forwarding.Destinations = others
		}
		forwardings = append(forwardings, forwarding)
	}
	if err := rows.Err(); err != nil {
		writeServerError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"forwardings": forwardings, "max_destinations": transport.MaxForwardDestinations,
	})
}

type mailForwardingQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// loadAllForwardings is the whole state the Agent's map is written from:
// every forwarder of a domain that is not being deleted, and every
// catch-all. "Keep" is sent only while the mailbox of the address exists.
func loadAllForwardings(ctx context.Context, queryer mailForwardingQueryer) ([]transport.MailForwarding, error) {
	all := make([]transport.MailForwarding, 0)
	rows, err := queryer.QueryContext(ctx, `
		SELECT f.source, f.destination,
		       f.keep_in_mailbox = 1 AND EXISTS(SELECT 1 FROM email_accounts a WHERE lower(a.address) = lower(f.source))
		FROM email_forwardings f
		LEFT JOIN domain_deletion_operations op ON op.domain_id = f.domain_id
		WHERE op.domain_id IS NULL
		ORDER BY f.id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var rawSource, rawDestination string
		var keep bool
		if err := rows.Scan(&rawSource, &rawDestination, &keep); err != nil {
			_ = rows.Close()
			return nil, err
		}
		source, err := transport.CanonicalForwardSource(rawSource)
		if err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("invalid stored forwarding source: %w", err)
		}
		destinations, err := storedForwardDestinations(rawDestination)
		if err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("invalid stored forwarding destination: %w", err)
		}
		all = append(all, transport.MailForwarding{Source: source, Destinations: destinations, KeepInMailbox: keep})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	catchAllRows, err := queryer.QueryContext(ctx, `
		SELECT '@' || d.name, c.destination
		FROM mail_catch_all c
		JOIN domains d ON d.id = c.domain_id
		LEFT JOIN domain_deletion_operations op ON op.domain_id = c.domain_id
		WHERE op.domain_id IS NULL
		ORDER BY c.domain_id`)
	if err != nil {
		return nil, err
	}
	defer catchAllRows.Close()
	for catchAllRows.Next() {
		var rawSource, rawDestination string
		if err := catchAllRows.Scan(&rawSource, &rawDestination); err != nil {
			return nil, err
		}
		source, err := transport.CanonicalForwardSource(rawSource)
		if err != nil {
			return nil, fmt.Errorf("invalid stored catch-all source: %w", err)
		}
		destination, err := transport.CanonicalMailAddress(rawDestination)
		if err != nil {
			return nil, fmt.Errorf("invalid stored catch-all destination: %w", err)
		}
		all = append(all, transport.MailForwarding{Source: source, Destinations: []string{destination}})
	}
	if err := catchAllRows.Err(); err != nil {
		return nil, err
	}
	return all, nil
}

func (p *Panel) applyForwardingState(ctx context.Context, forwardings []transport.MailForwarding) error {
	return p.callMailMutation(ctx, "Agent.UpdateMailForwarding",
		&transport.UpdateMailForwardingRequest{Forwardings: forwardings})
}

func (p *Panel) mutateForwardings(
	ctx context.Context,
	domainID int,
	mutation func(*sql.Tx) error,
) error {
	if err := p.ensureMailDomainMutable(ctx, domainID); err != nil {
		return err
	}
	previous, err := loadAllForwardings(ctx, p.db.GetDB())
	if err != nil {
		return err
	}
	tx, err := p.db.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := mutation(tx); err != nil {
		return rollbackMailTx(tx, err)
	}
	next, err := loadAllForwardings(ctx, tx)
	if err != nil {
		return rollbackMailTx(tx, err)
	}
	if err := p.applyForwardingState(ctx, next); err != nil {
		return rollbackMailTx(tx, err)
	}
	if err := tx.Commit(); err != nil {
		compensationCtx, cancel := mailCompensationContext(ctx)
		compensation := p.applyForwardingState(compensationCtx, previous)
		cancel()
		if compensation != nil {
			err = errors.Join(err, fmt.Errorf("agent compensation failed: %w", compensation))
		}
		return err
	}
	// 22 Nov 2026 (second review of alpha.143, B2): a forwarder or catch-all
	// that was added, changed or removed can change where an address an
	// out-of-office reply names delivers; such a reply is rewritten now. Every
	// caller holds p.mailMutationMu.
	p.reconcileAutoresponderAddressesLocked(context.WithoutCancel(ctx), "forwarding_changed")
	return nil
}

// forwardingWrite is the body of a create (Source) or a change (ID).
type forwardingWrite struct {
	ID           int      `json:"id"`
	Source       string   `json:"source"`
	Destination  string   `json:"destination"`
	Destinations []string `json:"destinations"`
	// KeepInMailbox: absent keeps the default (create: keep when the address
	// is a mailbox; change: as it is).
	KeepInMailbox *bool `json:"keep_in_mailbox"`
	// Version: a change carries the version the list gave for the row.
	Version string `json:"version"`
}

// settingsResourceEmailForwarding names a forwarder in the stale-write refusals.
const settingsResourceEmailForwarding = "email_forwarding"

// forwardingVersion identifies a forwarder's stored destinations and keep
// choice. Two people changing the same forwarder: the later Save, built from
// the earlier state, is refused instead of silently replacing the other's.
func forwardingVersion(storedDestination string, keep bool) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%t\x00%s", keep, storedDestination)))
	return "fw1-" + hex.EncodeToString(sum[:])
}

// forwardKeep decides "keep" for an address: wanted (nil: fallback) and
// allowed only for a mailbox.
func forwardKeep(source string, wanted *bool, fallback, isMailbox bool) (bool, *forwardRefusal) {
	if wanted == nil {
		return fallback && isMailbox, nil
	}
	if *wanted && !isMailbox {
		return false, &forwardRefusal{status: http.StatusBadRequest, code: errCodeMailForwardKeepNeedsMailbox,
			message: source + " is not a mailbox here, so its mail cannot stay in one; nothing was changed. Create the mailbox first, or forward without keeping.",
			vars:    map[string]string{"address": source}}
	}
	return *wanted, nil
}

func forwardingAuditDetails(source string, destinations []string, keep bool) map[string]any {
	return map[string]any{"source": source, "destinations": len(destinations), "keep_in_mailbox": keep}
}

func (p *Panel) handleAddEmailForwarding(w http.ResponseWriter, r *http.Request, domainID int) {
	var request forwardingWrite
	if err := decodeStrictJSON(w, r, &request); err != nil || request.ID != 0 {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	domain, err := p.domainNameByIDStrict(r.Context(), domainID)
	if err != nil {
		writeServerError(w, err)
		return
	}
	source, err := transport.CanonicalMailboxForDomain(request.Source, domain)
	if err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	destinations, refusal := canonicalForwardDestinations(request.Destinations, request.Destination)
	if refusal != nil {
		refusal.write(w)
		return
	}
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	var newID int64
	keep := false
	err = p.mutateForwardings(r.Context(), domainID, func(tx *sql.Tx) error {
		isMailbox, err := forwardSourceIsMailbox(r.Context(), tx, source)
		if err != nil {
			return err
		}
		if refusal := forwardSelfRefusal(source, destinations, isMailbox); refusal != nil {
			return refusal
		}
		var existing int
		switch err := tx.QueryRowContext(r.Context(),
			"SELECT id FROM email_forwardings WHERE lower(source) = lower(?)", source).Scan(&existing); {
		case err == nil:
			return &forwardRefusal{status: http.StatusConflict, code: errCodeMailForwardExists,
				message: source + " is already forwarded, so nothing was changed. Change that forwarding in the list to add or remove addresses.",
				vars:    map[string]string{"address": source, "id": strconv.Itoa(existing)}}
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}
		var refusal *forwardRefusal
		if keep, refusal = forwardKeep(source, request.KeepInMailbox, true, isMailbox); refusal != nil {
			return refusal
		}
		result, err := tx.ExecContext(r.Context(),
			"INSERT INTO email_forwardings (domain_id, source, destination, keep_in_mailbox) VALUES (?, ?, ?, ?)",
			domainID, source, strings.Join(destinations, ","), boolInt(keep))
		if err != nil {
			return err
		}
		newID, err = result.LastInsertId()
		return err
	})
	if err != nil {
		writeForwardingError(w, err)
		return
	}
	p.requestDomainMailOptionsApply(r.Context())
	p.auditDetailed(r, "mail.forwarding.add", "email_forwarding", int(newID), forwardingAuditDetails(source, destinations, keep))
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "id": newID, "keep_in_mailbox": keep})
}

// handleUpdateEmailForwarding changes the destinations of a forwarder and,
// for a mailbox, whether the mailbox keeps the mail. Its address does not
// change (delete it and forward the other address instead).
func (p *Panel) handleUpdateEmailForwarding(w http.ResponseWriter, r *http.Request, domainID int) {
	var request forwardingWrite
	if err := decodeStrictJSON(w, r, &request); err != nil || request.ID <= 0 || request.Source != "" {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if request.Version == "" {
		writeSettingsVersionRequired(w, settingsResourceEmailForwarding)
		return
	}
	destinations, refusal := canonicalForwardDestinations(request.Destinations, request.Destination)
	if refusal != nil {
		refusal.write(w)
		return
	}
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	var source string
	keep := false
	err := p.mutateForwardings(r.Context(), domainID, func(tx *sql.Tx) error {
		var stored bool
		var storedDestination string
		err := tx.QueryRowContext(r.Context(),
			"SELECT source, destination, keep_in_mailbox FROM email_forwardings WHERE id = ? AND domain_id = ?",
			request.ID, domainID).Scan(&source, &storedDestination, &stored)
		if errors.Is(err, sql.ErrNoRows) {
			return &forwardRefusal{status: http.StatusNotFound, code: errCodeMailForwardNotFound,
				message: "this forwarding is no longer there (it was deleted meanwhile), so nothing was changed. The list is read again; forward the address anew if it is still wanted."}
		}
		if err != nil {
			return err
		}
		if request.Version != forwardingVersion(storedDestination, stored) {
			return &forwardRefusal{status: http.StatusConflict, code: errCodeSettingsChanged,
				message: "this forwarding was changed since the page read it, so nothing was changed. The list is read again; check it and make the change again."}
		}
		canonical, err := transport.CanonicalMailAddress(source)
		if err != nil {
			return fmt.Errorf("invalid stored forwarding source: %w", err)
		}
		source = canonical
		isMailbox, err := forwardSourceIsMailbox(r.Context(), tx, source)
		if err != nil {
			return err
		}
		if refusal := forwardSelfRefusal(source, destinations, isMailbox); refusal != nil {
			return refusal
		}
		var refusal *forwardRefusal
		if keep, refusal = forwardKeep(source, request.KeepInMailbox, stored, isMailbox); refusal != nil {
			return refusal
		}
		_, err = tx.ExecContext(r.Context(),
			"UPDATE email_forwardings SET destination = ?, keep_in_mailbox = ? WHERE id = ? AND domain_id = ?",
			strings.Join(destinations, ","), boolInt(keep), request.ID, domainID)
		return err
	})
	if err != nil {
		writeForwardingError(w, err)
		return
	}
	p.requestDomainMailOptionsApply(r.Context())
	p.auditDetailed(r, "mail.forwarding.change", "email_forwarding", request.ID, forwardingAuditDetails(source, destinations, keep))
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "keep_in_mailbox": keep})
}

func (p *Panel) handleDeleteEmailForwarding(w http.ResponseWriter, r *http.Request, domainID int) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		writeClientError(w, http.StatusBadRequest, "invalid forwarding id")
		return
	}
	p.mailMutationMu.Lock()
	defer p.mailMutationMu.Unlock()
	var source string
	err = p.mutateForwardings(r.Context(), domainID, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(r.Context(),
			"SELECT source FROM email_forwardings WHERE id = ? AND domain_id = ?", id, domainID).Scan(&source); err != nil {
			return err
		}
		result, err := tx.ExecContext(r.Context(),
			"DELETE FROM email_forwardings WHERE id = ? AND domain_id = ?", id, domainID)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return sql.ErrNoRows
		}
		return nil
	})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "forwarding not found", http.StatusNotFound)
		return
	}
	if err != nil {
		writeMailDomainMutationError(w, err)
		return
	}
	p.requestDomainMailOptionsApply(r.Context())
	p.auditDetailed(r, "mail.forwarding.delete", "email_forwarding", id, map[string]any{"source": source})
	_ = json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (p *Panel) pushForwardingsToAgent(ctx context.Context) error {
	all, err := loadAllForwardings(ctx, p.db.GetDB())
	if err != nil {
		return err
	}
	return p.applyForwardingState(ctx, all)
}

// catchAllStartRetry is the wait between the tries of
// applyCatchAllMailboxLinesAtStart (a test shortens it).
var catchAllStartRetry = 30 * time.Second

// applyCatchAllMailboxLinesAtStart (21 Dec 2026): a server that had a
// catch-all before the release that gives the domain's mailboxes their own
// lines in the forwarding map gets them without anybody pressing anything.
// Once at start, when any domain has a catch-all, the whole forwarding state
// is sent to the Agent again: the same write every forwarding change does,
// and it changes nothing when the map already holds the lines. Without a
// catch-all nothing is sent. The Agent may not answer yet at start, so it is
// tried a few times and then left to the next mail change, which writes the
// same map.
func (p *Panel) applyCatchAllMailboxLinesAtStart(ctx context.Context) {
	var catchAlls int
	if err := p.db.GetDB().QueryRowContext(ctx, "SELECT COUNT(*) FROM mail_catch_all").Scan(&catchAlls); err != nil || catchAlls == 0 {
		return
	}
	const tries = 5
	for attempt := 1; attempt <= tries; attempt++ {
		p.mailMutationMu.Lock()
		err := p.pushForwardingsToAgent(ctx)
		p.mailMutationMu.Unlock()
		if err == nil {
			log.Printf("[mail] the forwarding map was written again at start: %d catch-all address(es); the mailboxes of their domains keep their own mail", catchAlls)
			return
		}
		log.Printf("[mail] the forwarding map was not written at start (try %d of %d): %v", attempt, tries, err)
		if attempt == tries {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(catchAllStartRetry):
		}
	}
}

// clearForwardKeep ends "keep it in the mailbox too" for a mailbox that is
// being deleted, in the deletion's own transaction; cleared reports whether a
// forwarding kept it (so a compensation can put it back).
func clearForwardKeep(ctx context.Context, tx *sql.Tx, domainID int, address string) (cleared bool, err error) {
	result, err := tx.ExecContext(ctx,
		"UPDATE email_forwardings SET keep_in_mailbox = 0 WHERE domain_id = ? AND lower(source) = lower(?) AND keep_in_mailbox = 1",
		domainID, address)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

// importedForwardings reads an archive's forwarders for the domain: every
// address of each list, lines of the same address joined, a destination named
// twice taken once. The forwarded address itself in its own list means its
// mail stays in its mailbox: it is left out of the list, and every imported
// forwarder asks to keep the mail (applied only where the address is a
// mailbox here), the default of the screen. A forwarder that cannot be
// imported is named with its reason through fail and the others go on.
func importedForwardings(archive []transport.CpmoveForwarder, domain string, fail func(step string, err error)) []transport.MailForwarding {
	order := make([]string, 0, len(archive))
	lists := make(map[string][]string, len(archive))
	for _, forwarder := range archive {
		source, err := transport.CanonicalMailboxForDomain(forwarder.Source, domain)
		if err != nil {
			fail("forwarder:"+forwarder.Source, err)
			continue
		}
		if _, seen := lists[source]; !seen {
			order = append(order, source)
		}
		lists[source] = append(lists[source], transport.SplitForwardDestinations(forwarder.Destination)...)
	}
	out := make([]transport.MailForwarding, 0, len(order))
next:
	for _, source := range order {
		destinations := make([]string, 0, len(lists[source]))
		seen := map[string]bool{}
		for _, item := range lists[source] {
			address, err := transport.CanonicalMailAddress(item)
			if err != nil {
				fail("forwarder:"+source, fmt.Errorf("%q is not a mail address the panel can forward to: %w", item, err))
				continue next
			}
			if address == source || seen[address] {
				continue
			}
			seen[address] = true
			destinations = append(destinations, address)
		}
		switch {
		case len(destinations) == 0:
			// The archive forwards the address only to itself: its mail stays
			// in its mailbox, which is what the panel does without a forwarder.
			// Nothing to do, not a failed step.
			continue
		case len(destinations) > transport.MaxForwardDestinations:
			fail("forwarder:"+source, fmt.Errorf("the archive forwards this address to %d addresses; at most %d are accepted. Forward it by hand with the addresses that matter",
				len(destinations), transport.MaxForwardDestinations))
			continue
		}
		out = append(out, transport.MailForwarding{Source: source, Destinations: destinations, KeepInMailbox: true})
	}
	return out
}
