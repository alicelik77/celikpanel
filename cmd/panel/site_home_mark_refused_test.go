package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Review S7: a file system that does not keep the site's mark refuses the
// site's creation through the real request chain (handler, orchestrator,
// the Agent's refusal, the take-back, the records). "Nothing was created" is
// said only when the take-back was confirmed and the records are gone; the
// administrator reads the cause and the sites folder, a customer reads that
// the provider puts the server right and no path.
func TestSiteCreationOnAFileSystemWithoutMarksIsRefusedAndLeavesNothing(t *testing.T) {
	p, agent := nameRuleFixture(t)
	agent.refuseCode = transport.SiteHomeMarkRefused

	decode := func(raw string) apiErrorBody {
		t.Helper()
		var body apiErrorBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			t.Fatalf("answer %s: %v", raw, err)
		}
		return body
	}
	count := func(query, name string) int {
		t.Helper()
		var n int
		if err := p.db.GetDB().QueryRow(query, name).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	kept := func(name string) (domains, sites int) {
		return count(`SELECT COUNT(*) FROM domains WHERE name = ?`, name),
			count(`SELECT COUNT(*) FROM sites s JOIN domains d ON d.id = s.domain_id WHERE d.name = ?`, name)
	}

	w := nameRuleCreate(t, p, nameRuleBob, 3, "nomark.test")
	customer := decode(w.Body.String())
	if w.Code != http.StatusConflict || customer.Code != errCodeSiteNotCreated || customer.Reason != "" || customer.Vars != nil ||
		len(customer.Details) != 0 || strings.Contains(w.Body.String(), "/var/www") ||
		!strings.Contains(customer.Error, "nothing was created") || !strings.Contains(customer.Error, "your provider does that") {
		t.Fatalf("the customer's answer: %d %s", w.Code, w.Body.String())
	}
	if d, s := kept("nomark.test"); d != 0 || s != 0 {
		t.Fatalf("records kept after a confirmed take-back: domains %d sites %d", d, s)
	}

	w = nameRuleCreate(t, p, nameRuleAdmin, 1, "nomark.test")
	admin := decode(w.Body.String())
	if w.Code != http.StatusConflict || admin.Code != errCodeSiteNotCreated || admin.Reason != "no_mark_admin" ||
		admin.Vars["folder"] != hostingpath.SitesRoot() || admin.Vars["name"] != "nomark.test" || len(admin.Details) != 1 ||
		!strings.Contains(admin.Error, "extended attributes") || !strings.Contains(admin.Error, "ext4, XFS or Btrfs") ||
		!strings.Contains(admin.Error, "nothing was created") {
		t.Fatalf("the administrator's answer: %d %s", w.Code, w.Body.String())
	}
	if d, s := kept("nomark.test"); d != 0 || s != 0 {
		t.Fatalf("records kept after a confirmed take-back: domains %d sites %d", d, s)
	}
	agent.mu.Lock()
	takeBacks := append([]transport.DeleteSiteRequest(nil), agent.deleted...)
	agent.mu.Unlock()
	if len(takeBacks) != 2 || takeBacks[0].CreationID == "" || takeBacks[1].CreationID == "" {
		t.Fatalf("each refused creation is taken back by its own identity: %+v", takeBacks)
	}

	// The take-back was not confirmed: the records stay, and nobody reads
	// that nothing was created.
	agent.failDelete = true
	for _, caller := range []struct {
		who          *Caller
		subscription int
		name         string
	}{{nameRuleBob, 3, "unconfirmed-b.test"}, {nameRuleAdmin, 1, "unconfirmed-a.test"}} {
		w = nameRuleCreate(t, p, caller.who, caller.subscription, caller.name)
		body := decode(w.Body.String())
		if w.Code != http.StatusConflict || body.Reason != "unconfirmed" || strings.Contains(body.Error, "nothing was created") ||
			!strings.Contains(body.Error, "stays in the list") || strings.Contains(w.Body.String(), "/var/www") {
			t.Fatalf("%s: %d %s", caller.name, w.Code, w.Body.String())
		}
		if d, _ := kept(caller.name); d != 1 {
			t.Fatalf("%s: the domain is not listed although its take-back was not confirmed: %d", caller.name, d)
		}
	}
	agent.failDelete = false

	// The Agent could not take the empty folder back: no take-back removes
	// an unmarked folder, so none is asked for and the records stay.
	agent.refuseMessage = "site provisioning failed during site home mark; automatic rollback is incomplete"
	agent.mu.Lock()
	before := len(agent.deleted)
	agent.mu.Unlock()
	w = nameRuleCreate(t, p, nameRuleBob, 3, "leftfolder.test")
	body := decode(w.Body.String())
	if w.Code != http.StatusConflict || body.Reason != "unconfirmed" || strings.Contains(body.Error, "nothing was created") {
		t.Fatalf("an empty folder left: %d %s", w.Code, w.Body.String())
	}
	agent.mu.Lock()
	after := len(agent.deleted)
	agent.mu.Unlock()
	if d, _ := kept("leftfolder.test"); d != 1 || after != before {
		t.Fatalf("an empty folder left: domain listed %d, take-backs %d -> %d", d, before, after)
	}
}
