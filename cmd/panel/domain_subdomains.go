package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// A domain that has subdomains is not deleted (24 December 2026).
//
// A subdomain keeps its address in its parent's DNS zone (subdomain.go), and
// its row names the parent (migration 010). A parent used to lose its site,
// mail and zone before its row's deletion failed on that foreign key: the
// subdomain stopped answering too, and the deletion never ended. Now:
//
//   - a deletion is refused before any change while the domain has a
//     subdomain, whatever its state: the request's own check, and again in the
//     transaction that writes the deletion marker (markDomainDeletionPending).
//     A subdomain's row is added only while its parent is active and not being
//     deleted, in one statement (repositories.Create). Both are writes of the
//     one database, so whichever comes first is seen by the other.
//   - a deletion an earlier release began is not carried further while a
//     subdomain is there: its status names the subdomain and the next step,
//     and the reconcilers leave it alone. Deleting the subdomain works
//     although the parent's zone is gone already, and lets the parent's
//     deletion go on at once (letParentDeletionGoOn).
//
// Alt alan adı olan alan adı silinmez: hiçbir şey değişmeden reddedilir.

const (
	errCodeDomainHasSubdomains     = "DOMAIN_HAS_SUBDOMAINS"
	errCodeParentDomainUnavailable = "PARENT_DOMAIN_UNAVAILABLE"

	// domainDeletionWaitsForSubdomainsReason: a deletion already begun that
	// cannot go on while the domain has a subdomain. Detail holds the names
	// the reader may see, separated by commas ("" when there is none).
	domainDeletionWaitsForSubdomainsReason = "deletion_waits_for_subdomains"

	// A refusal names at most this many subdomains; the count is complete.
	domainSubdomainsNamed = 20
	// Inside a sentence, the first ones and how many more.
	domainSubdomainsSaid = 5
)

type domainSubdomain struct {
	ID   int
	Name string
}

type domainHasSubdomainsError struct{ Subdomains []domainSubdomain }

func (e *domainHasSubdomainsError) Error() string {
	return fmt.Sprintf("the domain has %d subdomain(s), the first is %s", len(e.Subdomains), e.Subdomains[0].Name)
}

type rowsQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// readDomainSubdomains lists the domains whose parent is domainID, by name.
func readDomainSubdomains(ctx context.Context, q rowsQueryer, domainID int) ([]domainSubdomain, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name FROM domains WHERE parent_domain_id = ? ORDER BY name`, domainID)
	if err != nil {
		return nil, fmt.Errorf("read the domain's subdomains: %w", err)
	}
	defer rows.Close()
	var subdomains []domainSubdomain
	for rows.Next() {
		var row domainSubdomain
		if err := rows.Scan(&row.ID, &row.Name); err != nil {
			return nil, fmt.Errorf("read the domain's subdomains: %w", err)
		}
		subdomains = append(subdomains, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read the domain's subdomains: %w", err)
	}
	return subdomains, nil
}

// requireNoSubdomains is the check inside a transaction that changes a
// domain's deletion: nil, or *domainHasSubdomainsError.
func requireNoSubdomains(ctx context.Context, q rowsQueryer, domainID int) error {
	subdomains, err := readDomainSubdomains(ctx, q, domainID)
	if err != nil {
		return err
	}
	if len(subdomains) > 0 {
		return &domainHasSubdomainsError{Subdomains: subdomains}
	}
	return nil
}

// domainDeletionHeldBySubdomains: the reconcilers leave such a deletion
// alone. A read that failed holds it too; the next pass reads again.
func (p *Panel) domainDeletionHeldBySubdomains(ctx context.Context, domainID int, domain string) bool {
	err := requireNoSubdomains(ctx, p.db.GetDB(), domainID)
	var has *domainHasSubdomainsError
	if err != nil && !errors.As(err, &has) {
		log.Printf("deletion of %s: %v", domain, err)
	}
	return err != nil
}

// visibleSubdomainNames are the names the caller may see; another account's
// subdomain is only counted.
func (p *Panel) visibleSubdomainNames(ctx context.Context, caller *Caller, subdomains []domainSubdomain) ([]string, error) {
	var team map[int]bool
	if caller != nil && caller.isAdditionalUser() {
		var err error
		if team, err = p.teamMemberVisibleDomainIDs(ctx, caller); err != nil {
			return nil, err
		}
	}
	names := []string{}
	for _, subdomain := range subdomains {
		if team != nil {
			if team[subdomain.ID] {
				names = append(names, subdomain.Name)
			}
			continue
		}
		err := p.canAccessDomain(ctx, caller, subdomain.ID)
		if err == nil {
			names = append(names, subdomain.Name)
		} else if !errors.Is(err, errNotFound) {
			return nil, err
		}
	}
	return names, nil
}

// subdomainsUseDomainDNS: whether deleting the domain takes its subdomains'
// addresses out of DNS. Not when an outside provider keeps the records, or
// when the zone is the infrastructure zone, which stays.
func (p *Panel) subdomainsUseDomainDNS(ctx context.Context, mode, domain string) (bool, error) {
	if mode == setupDNSModeExternal {
		return false, nil
	}
	if mode != setupDNSModeLocal {
		return true, nil
	}
	infrastructure, err := p.isInfrastructureDNSZone(ctx, domain)
	return !infrastructure, err
}

// refuseDomainDeleteWithSubdomains answers a deletion of a domain that has
// subdomains; false when it has none. Reads only.
func (p *Panel) refuseDomainDeleteWithSubdomains(w http.ResponseWriter, r *http.Request, domainID int, domain, dnsMode string) bool {
	err := requireNoSubdomains(r.Context(), p.db.GetDB(), domainID)
	if err == nil {
		return false
	}
	p.writeDomainSubdomainsRefusal(w, r, domain, dnsMode, err)
	return true
}

func (p *Panel) writeDomainSubdomainsRefusal(w http.ResponseWriter, r *http.Request, domain, dnsMode string, err error) {
	var has *domainHasSubdomainsError
	if !errors.As(err, &has) {
		writeServerError(w, err)
		return
	}
	names, err := p.visibleSubdomainNames(r.Context(), currentCaller(r), has.Subdomains)
	if err != nil {
		writeServerError(w, err)
		return
	}
	usesDNS, err := p.subdomainsUseDomainDNS(r.Context(), dnsMode, domain)
	if err != nil {
		writeServerError(w, err)
		return
	}
	said := strings.Join(names, ", ")
	if len(names) > domainSubdomainsSaid {
		said = strings.Join(names[:domainSubdomainsSaid], ", ") + " (+" + strconv.Itoa(len(has.Subdomains)-domainSubdomainsSaid) + ")"
	}
	hidden := len(has.Subdomains) - len(names)
	// The screen's sentence for the refusal (err.DOMAIN_HAS_SUBDOMAINS.<reason>).
	reason := "linked"
	if usesDNS {
		reason = "dns"
	}
	if len(has.Subdomains) > 1 {
		reason += "_many"
	}
	if len(names) == 0 {
		reason = "hidden"
	}
	shown := names
	if len(shown) > domainSubdomainsNamed {
		shown = shown[:domainSubdomainsNamed]
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{
		Error: domainSubdomainsEnglish(domain, names, hidden, usesDNS), Code: errCodeDomainHasSubdomains,
		Reason: reason, Details: shown,
		Vars: map[string]string{
			"domain": domain, "count": strconv.Itoa(len(has.Subdomains)), "names": said,
		},
	})
}

func domainSubdomainsEnglish(domain string, names []string, hidden int, usesDNS bool) string {
	sentence := "Nothing was deleted: " + domain + " still has " + countedSubdomains(names, hidden) + "."
	if usesDNS {
		sentence += " The address of a subdomain is kept in this domain's DNS, so it would stop working too."
	}
	if len(names) == 0 {
		return sentence + " It belongs to another account. The server's administrator deletes it first; then delete " + domain + "."
	}
	return sentence + " Delete that first, then delete " + domain + "."
}

// countedSubdomains names the first subdomains and counts the rest.
func countedSubdomains(names []string, hidden int) string {
	rest := hidden
	if len(names) > domainSubdomainsSaid {
		rest += len(names) - domainSubdomainsSaid
		names = names[:domainSubdomainsSaid]
	}
	switch {
	case len(names) == 0:
		return strconv.Itoa(hidden) + " subdomain(s)"
	case rest == 0:
		return "the subdomain(s) " + strings.Join(names, ", ")
	}
	return "the subdomains " + strings.Join(names, ", ") + " and " + strconv.Itoa(rest) + " more"
}

// domainDeletionSubdomainsStatus is the status of a deletion an earlier
// release began for a domain that has subdomains; false when it has none.
// Read only.
func (p *Panel) domainDeletionSubdomainsStatus(ctx context.Context, caller *Caller, domainID int, domain string) (domainDeletionStatusResponse, bool, error) {
	err := requireNoSubdomains(ctx, p.db.GetDB(), domainID)
	if err == nil {
		return domainDeletionStatusResponse{}, false, nil
	}
	var has *domainHasSubdomainsError
	if !errors.As(err, &has) {
		return domainDeletionStatusResponse{}, false, err
	}
	names, err := p.visibleSubdomainNames(ctx, caller, has.Subdomains)
	if err != nil {
		return domainDeletionStatusResponse{}, false, err
	}
	hidden := len(has.Subdomains) - len(names)
	who := "Delete that first."
	if len(names) == 0 {
		who = "It belongs to another account; the server's administrator deletes it first."
	}
	if len(names) > domainSubdomainsNamed {
		names = names[:domainSubdomainsNamed]
	}
	return domainDeletionStatusResponse{
		Status: domainDeletionPendingStatus, Stage: domainDeletionIncompleteStage,
		Reason: domainDeletionWaitsForSubdomainsReason, Detail: strings.Join(names, ","),
		Message: "This deletion was begun but cannot end: " + domain + " still has " + countedSubdomains(names, hidden) + ". " + who +
			" The deletion of " + domain + " then goes on; if it is still listed after a few minutes, use “Retry this deletion”.",
		FollowUp: domainDeletionFollowUpPerson,
	}, true, nil
}

// letParentDeletionGoOn: a subdomain has gone; its parent's deletion, begun by
// an earlier release and held by it, is due at once rather than after the
// pause its failures earned.
func (p *Panel) letParentDeletionGoOn(ctx context.Context, parentID int) {
	var marked bool
	if err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM domain_deletion_operations WHERE domain_id = ?)`, parentID).Scan(&marked); err != nil {
		log.Printf("domain %d: read the deletion its subdomain held: %v", parentID, err)
		return
	}
	if marked {
		p.clearDomainDeletionFinish(ctx, parentID)
		p.remoteDNSDeletions().forget(parentID)
	}
}

// parentZoneRemovedByItsDeletion: the parent's zone is gone from this
// server's records because the parent's own deletion removed it, and the
// subdomain's records with it. Nothing is left to take out.
func parentZoneRemovedByItsDeletion(ctx context.Context, q rowQueryer, parentName string) (bool, error) {
	var removed bool
	err := q.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM domains d
			JOIN domain_deletion_operations op ON op.domain_id = d.id
			WHERE lower(d.name) = lower(?) AND d.parent_domain_id IS NULL
		) AND NOT EXISTS (SELECT 1 FROM pdns_domains WHERE lower(name) = lower(?))`,
		parentName, parentName).Scan(&removed)
	return removed, err
}

// writeParentDomainUnavailable: a subdomain is not added under a parent that
// is being deleted, or that is not ready yet.
func writeParentDomainUnavailable(w http.ResponseWriter, name string) {
	writeCodedErrorVars(w, http.StatusConflict, errCodeParentDomainUnavailable,
		"Nothing was created: the domain above "+name+" is being deleted or is not ready yet, so nothing can be added under it now. Open Domains to see its state, then try again.",
		"", nil, map[string]string{"domain": name})
}
