package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/repositories"
)

// A domain that has subdomains is not deleted (domain_subdomains.go).

func deleteDomainAs(t *testing.T, p *Panel, domainID int, caller *Caller) (*httptest.ResponseRecorder, apiErrorBody) {
	t.Helper()
	request := teamMemberAuthzTestRequest(http.MethodDelete, fmt.Sprintf("/api/v1/domains/%d", domainID), caller)
	recorder := httptest.NewRecorder()
	p.handleDeleteDomain(recorder, request)
	var body apiErrorBody
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	return recorder, body
}

func subdomainCount(t *testing.T, p *Panel, query string, args ...any) int {
	t.Helper()
	var n int
	if err := p.db.GetDB().QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

var subdomainTestAdmin = &Caller{ID: 1, Role: roleAdmin}

func TestADomainWithASubdomainIsNotDeletedAndNothingChanges(t *testing.T) {
	f := newSubdomainDeletionFixture(t, "parent-guard.example")
	p := f.panel
	records := subdomainCount(t, p, `SELECT COUNT(*) FROM pdns_records`)
	syncs, recoveries := f.calls()

	recorder, body := deleteDomainAs(t, p, f.domainID, subdomainTestAdmin)
	if recorder.Code != http.StatusConflict || body.Code != errCodeDomainHasSubdomains || body.Reason != "dns" ||
		len(body.Details) != 1 || body.Details[0] != f.child || body.Vars["domain"] != f.domain || body.Vars["count"] != "1" {
		t.Fatalf("delete with a subdomain = %d %s", recorder.Code, recorder.Body.String())
	}
	if s, r := f.calls(); s != syncs || r != recoveries {
		t.Fatalf("the refusal reached the Agent: %d->%d %d->%d", syncs, s, recoveries, r)
	}
	if n := subdomainCount(t, p, `SELECT COUNT(*) FROM domain_deletion_operations`); n != 0 {
		t.Fatalf("a deletion began: %d", n)
	}
	if n := subdomainCount(t, p, `SELECT COUNT(*) FROM domains WHERE status = 'active' AND id IN (?, ?)`, f.domainID, f.childID); n != 2 {
		t.Fatalf("active domains after the refusal = %d", n)
	}
	if n := subdomainCount(t, p, `SELECT COUNT(*) FROM pdns_records`); n != records {
		t.Fatalf("DNS records %d -> %d", records, n)
	}

	// The subdomain alone is deleted as before; then the domain goes too.
	if recorder, _ := deleteDomainAs(t, p, f.childID, subdomainTestAdmin); recorder.Code != http.StatusOK {
		t.Fatalf("delete the subdomain = %d %s", recorder.Code, recorder.Body.String())
	}
	if recorder, _ := deleteDomainAs(t, p, f.domainID, subdomainTestAdmin); recorder.Code != http.StatusOK || f.domainLeft(t) {
		t.Fatalf("delete the domain afterwards = %d %s", recorder.Code, recorder.Body.String())
	}
}

// The two sides of the race: whichever write comes first, a domain being
// deleted never has a subdomain.
func TestASubdomainAndItsParentsDeletionExcludeEachOther(t *testing.T) {
	f := newSubdomainDeletionFixture(t, "parent-race.example")
	p, ctx := f.panel, context.Background()
	db := p.db.GetDB()
	var has *domainHasSubdomainsError
	if _, err := p.markDomainDeletionPending(ctx, f.domainID); !errors.As(err, &has) {
		t.Fatalf("marker with a subdomain = %v", err)
	}
	if n := subdomainCount(t, p, `SELECT COUNT(*) FROM domain_deletion_operations`); n != 0 {
		t.Fatalf("markers left by the refusal: %d", n)
	}
	var subscriptionID int
	if err := db.QueryRow(`SELECT subscription_id FROM domains WHERE id = ?`, f.domainID).Scan(&subscriptionID); err != nil {
		t.Fatal(err)
	}
	repository := repositories.NewPostgresDomainRepository(db)
	add := func(name string, parent int) error {
		return repository.Create(ctx, &core.Domain{SubscriptionID: subscriptionID, Name: name, ParentDomainID: &parent, Status: "active", DNSManagement: "local"})
	}
	for i := 0; i < 20; i++ {
		result, err := db.Exec(`INSERT INTO domains (subscription_id, name, status) VALUES (?, ?, 'active')`, subscriptionID, fmt.Sprintf("race%d.example", i))
		if err != nil {
			t.Fatal(err)
		}
		id64, _ := result.LastInsertId()
		parent := int(id64)
		var added, marked error
		var both sync.WaitGroup
		both.Add(2)
		go func() { defer both.Done(); added = add(fmt.Sprintf("sub.race%d.example", i), parent) }()
		go func() { defer both.Done(); _, marked = p.markDomainDeletionPending(ctx, parent) }()
		both.Wait()
		children := subdomainCount(t, p, `SELECT COUNT(*) FROM domains WHERE parent_domain_id = ?`, parent)
		markers := subdomainCount(t, p, `SELECT COUNT(*) FROM domain_deletion_operations WHERE domain_id = ?`, parent)
		if children+markers != 1 || (added == nil) != (children == 1) || (marked == nil) != (markers == 1) {
			t.Fatalf("round %d: subdomains %d (%v), markers %d (%v)", i, children, added, markers, marked)
		}
		if markers == 1 {
			if err := add(fmt.Sprintf("late.race%d.example", i), parent); !errors.Is(err, repositories.ErrParentDomainUnavailable) {
				t.Fatalf("a subdomain under a domain being deleted = %v", err)
			}
		}
	}
}

// A deletion an earlier release began although the domain had a subdomain:
// site, mail and zone gone, stuck on the foreign key.
func TestADeletionAnEarlierReleaseBeganWaitsForItsSubdomainAndThenEnds(t *testing.T) {
	f := newSubdomainDeletionFixture(t, "parent-stuck.example")
	p, ctx := f.panel, context.Background()
	db := p.db.GetDB()
	if _, err := db.Exec(`INSERT INTO domain_deletion_operations (domain_id, previous_status) VALUES (?, 'active')`, f.domainID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE domains SET status = ? WHERE id = ?`, domainDeletionLedgerStatus, f.domainID); err != nil {
		t.Fatal(err)
	}
	if err := p.removeDomainDNSForDeletion(ctx, f.domain, ""); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		p.recordDomainDeletionFinishFailure(ctx, f.domainID, f.domain,
			&domainDeletionFinishStageError{Stage: "ledger_delete", Err: errors.New("delete domain ledger row: FOREIGN KEY constraint failed")})
	}

	status := func() domainDeletionStatusResponse {
		recorder := httptest.NewRecorder()
		p.handleDomainDeletionStatus(recorder, teamMemberAuthzTestRequest(http.MethodGet, "/api/v1/domains/1/deletion-status", subdomainTestAdmin), f.domainID)
		var body domainDeletionStatusResponse
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &body) != nil {
			t.Fatalf("status = %d %s", recorder.Code, recorder.Body.String())
		}
		return body
	}
	if body := status(); body.Reason != domainDeletionWaitsForSubdomainsReason || body.Detail != f.child || !strings.Contains(body.Message, f.child) {
		t.Fatalf("status = %+v", body)
	}
	if recorder, body := deleteDomainAs(t, p, f.domainID, subdomainTestAdmin); recorder.Code != http.StatusConflict || body.Code != errCodeDomainHasSubdomains {
		t.Fatalf("retry with the subdomain = %d %s", recorder.Code, recorder.Body.String())
	}
	f.settle(t, 2)
	if record, _ := readDomainDeletionFinishRecord(ctx, db, f.domainID, f.domain); record.Failures != 3 || !f.domainLeft(t) {
		t.Fatalf("the reconciler tried although the subdomain is there: %+v", record)
	}

	// The subdomain goes although its parent's zone is gone; the parent's
	// deletion then ends at the next pass, not after its six hours.
	if recorder, _ := deleteDomainAs(t, p, f.childID, subdomainTestAdmin); recorder.Code != http.StatusOK || f.childLeft(t) {
		t.Fatalf("delete the subdomain = %d %s", recorder.Code, recorder.Body.String())
	}
	p.reconcileLocalDNSDeletionsOnce(ctx)
	if f.domainLeft(t) {
		t.Fatalf("the deletion did not end: %+v", status())
	}
}

// The same on a joined server, whose zone is on the main DNS server; and no
// subdomain is added under a domain being deleted.
func TestAJoinedServersDeletionWaitsForItsSubdomainAndThenEnds(t *testing.T) {
	f := newRemoteConsumerIntegrationFixture(t)
	f.origin.automaticDKIMKicked = func() {}
	p, ctx := f.origin, context.Background()
	const parent, child = "joined-parent.example.test", "shop.joined-parent.example.test"
	for _, name := range []string{parent, child} {
		if w := f.create(t, name, "static"); w.Code != http.StatusOK {
			t.Fatalf("create %s: %d %s", name, w.Code, w.Body.String())
		}
	}
	attachDomainDeletionRPCAgent(t, p, &domainDeletionRPCAgent{})
	parentID := subdomainCount(t, p, `SELECT id FROM domains WHERE name = ?`, parent)
	childID := subdomainCount(t, p, `SELECT id FROM domains WHERE name = ? AND parent_domain_id = ?`, child, parentID)

	recorder, body := deleteDomainAs(t, p, parentID, subdomainTestAdmin)
	if recorder.Code != http.StatusConflict || body.Code != errCodeDomainHasSubdomains || body.Reason != "dns" {
		t.Fatalf("delete with a subdomain = %d %s", recorder.Code, recorder.Body.String())
	}

	if _, err := p.db.GetDB().Exec(`INSERT INTO domain_deletion_operations (domain_id, previous_status) VALUES (?, 'active')`, parentID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.db.GetDB().Exec(`UPDATE domains SET status = ? WHERE id = ?`, domainDeletionLedgerStatus, parentID); err != nil {
		t.Fatal(err)
	}
	if err := p.recordRemoteDNSDeletionStage(ctx, parentID, parent); err != nil {
		t.Fatal(err)
	}
	// Not sent yet: the zone the subdomain lives in is not removed for it.
	p.reconcileRemoteDNSDeletionsOnce(ctx)
	if n := subdomainCount(t, p, `SELECT COUNT(*) FROM remote_dns_zones WHERE domain_id = ? AND deleted = 0`, parentID); n != 1 {
		t.Fatal("the removal of a zone with a subdomain was sent")
	}
	attachRemoteConsumerAgent(t, p)
	if w := f.create(t, "late."+parent, "static"); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), errCodeParentDomainUnavailable) {
		t.Fatalf("create under a domain being deleted = %d %s", w.Code, w.Body.String())
	}
	attachDomainDeletionRPCAgent(t, p, &domainDeletionRPCAgent{})

	if err := p.syncRemoteDomainDNS(ctx, parent, true); err != nil {
		t.Fatal(err)
	}
	p.reconcileRemoteDNSDeletionsOnce(ctx)
	if n := subdomainCount(t, p, `SELECT COUNT(*) FROM domains WHERE id = ?`, parentID); n != 1 {
		t.Fatal("the parent went before its subdomain")
	}
	if recorder, _ := deleteDomainAs(t, p, childID, subdomainTestAdmin); recorder.Code != http.StatusOK {
		t.Fatalf("delete the subdomain = %d %s", recorder.Code, recorder.Body.String())
	}
	p.reconcileRemoteDNSDeletionsOnce(ctx)
	if n := subdomainCount(t, p, `SELECT COUNT(*) FROM domains WHERE id IN (?, ?)`, parentID, childID); n != 0 {
		t.Fatalf("domains left = %d", n)
	}
}

// Every account that may start a deletion gets the refusal; a subdomain the
// caller may not see is counted, not named; an account with domains is not
// deleted at all.
func TestTheRefusalNamesOnlyWhatTheCallerMaySee(t *testing.T) {
	fixture := newAuthzMatrixFixture(t)
	p := fixture.panel
	const parentID = authzMatrixCustomerDomainID
	add := func(name string, subscriptionID int) {
		t.Helper()
		if _, err := p.db.GetDB().Exec(`INSERT INTO domains (subscription_id, name, parent_domain_id, status) VALUES (?, ?, ?, 'active')`, subscriptionID, name, parentID); err != nil {
			t.Fatal(err)
		}
	}
	customer := &Caller{ID: authzMatrixCustomerID, Role: roleCustomer}
	add("secret.other.test", authzMatrixOutsiderSubID)
	recorder, body := deleteDomainAs(t, p, parentID, customer)
	if recorder.Code != http.StatusConflict || body.Code != errCodeDomainHasSubdomains || body.Reason != "hidden" || body.Vars["count"] != "1" ||
		strings.Contains(recorder.Body.String(), "secret") {
		t.Fatalf("the customer's answer = %d %s", recorder.Code, recorder.Body.String())
	}
	add("own.matrix.test", authzMatrixCustomerSubID)
	for name, caller := range map[string]*Caller{"customer": customer, "reseller": {ID: authzMatrixResellerID, Role: roleReseller}} {
		recorder, body = deleteDomainAs(t, p, parentID, caller)
		if recorder.Code != http.StatusConflict || len(body.Details) != 1 || body.Details[0] != "own.matrix.test" || body.Vars["count"] != "2" ||
			strings.Contains(recorder.Body.String(), "secret") {
			t.Fatalf("the %s's answer = %d %s", name, recorder.Code, recorder.Body.String())
		}
	}
	if _, body = deleteDomainAs(t, p, parentID, subdomainTestAdmin); len(body.Details) != 2 {
		t.Fatalf("the administrator's answer = %+v", body)
	}

	before := subdomainCount(t, p, `SELECT COUNT(*) FROM domains`)
	if answer := accountDeleteRequest(t, p, accountDeleteTarget(t, p, authzMatrixCustomerID)); answer.Code != http.StatusConflict {
		t.Fatalf("delete the account = %d %s", answer.Code, answer.Body.String())
	}
	if after := subdomainCount(t, p, `SELECT COUNT(*) FROM domains`); after != before {
		t.Fatalf("domains %d -> %d", before, after)
	}

	// An outside provider keeps the records: the reason does not blame DNS.
	if uses, err := p.subdomainsUseDomainDNS(context.Background(), setupDNSModeExternal, "customer.matrix.test"); err != nil || uses {
		t.Fatalf("external DNS = %v %v", uses, err)
	}
}
