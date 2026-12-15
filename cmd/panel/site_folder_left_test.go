package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-053: a site's folder is named after its domain, so a domain deleted and
// added again meets the same folder. While the earlier site's folder is on
// the server the Agent refuses the new site (transport.SiteFolderExists).
// The administrator reads that the folder of an earlier site with this name
// is still there, the folder, that nothing changed and what to do; a
// customer or reseller reads that the provider puts it right, and no path.
// The domain is not kept.
func TestSiteFolderLeftAnswerSaysWhoActsAndShowsThePathOnlyToTheAdministrator(t *testing.T) {
	p, agent := nameRuleFixture(t)
	const folder = "/var/www/celikpanel/sites/again.test"
	agent.refuseCode, agent.refuseDetail = transport.SiteFolderExists, folder

	w := nameRuleCreate(t, p, nameRuleBob, 3, "again.test")
	nameRuleRefused(t, w, "the customer's again.test")
	customer := decodeClaimAnswer(t, w.Body.String())
	if customer.Reason != hostnameClaimSiteFolderLeft || customer.Vars["folder"] != "" ||
		strings.Contains(w.Body.String(), "/var/www") || strings.Contains(w.Body.String(), "sites/") ||
		!strings.Contains(customer.Error, "Nothing was changed.") || !strings.Contains(customer.Error, "Your provider (the server's administrator) puts it right") {
		t.Fatalf("the customer's answer: %+v\n%s", customer, w.Body.String())
	}

	w = nameRuleCreate(t, p, nameRuleAdmin, 1, "again.test")
	admin := decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || admin.Reason != hostnameClaimSiteFolderLeft+"_admin" || admin.Vars["folder"] != folder ||
		!strings.Contains(admin.Error, "something of an earlier site with this name is still on this server ("+folder+")") ||
		!strings.Contains(admin.Error, "Nothing was changed.") || !strings.Contains(admin.Error, "remove it on the server and add the name again") {
		t.Fatalf("the administrator's answer: %d %+v", w.Code, admin)
	}

	var kept int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = 'again.test'`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("the refused domain was kept: %d %v", kept, err)
	}
}

// Reviews A-M2 c and B-M5: a file access unit or root of the account's name
// that the Agent does not remove refuses the site the same way: the
// administrator reads what is in the way; a customer reads no path.
func TestSiteAccessLeftAnswerShowsWhatIsInTheWayOnlyToTheAdministrator(t *testing.T) {
	p, agent := nameRuleFixture(t)
	const unit = "/etc/systemd/system/celikpanel-files-again_test.service"
	agent.refuseCode, agent.refuseDetail = transport.SiteAccessLeft, unit

	w := nameRuleCreate(t, p, nameRuleBob, 3, "again.test")
	nameRuleRefused(t, w, "the customer's again.test")
	customer := decodeClaimAnswer(t, w.Body.String())
	if customer.Reason != hostnameClaimSiteFolderLeft || strings.Contains(w.Body.String(), "/etc/") || strings.Contains(w.Body.String(), "celikpanel-files") {
		t.Fatalf("the customer's answer: %s", w.Body.String())
	}
	w = nameRuleCreate(t, p, nameRuleAdmin, 1, "again.test")
	admin := decodeClaimAnswer(t, w.Body.String())
	if w.Code != http.StatusConflict || admin.Reason != hostnameClaimSiteFolderLeft+"_admin" || admin.Vars["folder"] != unit {
		t.Fatalf("the administrator's answer: %d %+v", w.Code, admin)
	}
	var kept int
	if err := p.db.GetDB().QueryRow(`SELECT COUNT(*) FROM domains WHERE name = 'again.test'`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("the refused domain was kept: %d %v", kept, err)
	}
}

// The folder-left refusal is its own: it is not the account refusal, whose
// words say an account holds the name.
func TestSiteFolderLeftIsNotTheAccountRefusal(t *testing.T) {
	err := errors.Join(&services.SiteFolderLeftError{Folder: "/var/www/celikpanel/sites/x.test"}, nil)
	if errors.Is(err, services.ErrSiteAccountTaken) {
		t.Fatal("the folder refusal reads as the account refusal")
	}
	var left *services.SiteFolderLeftError
	if !errors.As(err, &left) || left.Folder != "/var/www/celikpanel/sites/x.test" {
		t.Fatalf("the folder is lost: %v", err)
	}
	for _, admin := range []bool{false, true} {
		reason, message, vars := hostnameClaimMessage(&hostnameClaimRefusal{Reason: hostnameClaimSiteFolderLeft, Name: "x.test", Other: left.Folder}, admin)
		if admin != strings.Contains(message, left.Folder) || admin != (vars["folder"] != "") || admin != strings.HasSuffix(reason, "_admin") {
			t.Fatalf("admin=%v: %q %q %v", admin, reason, message, vars)
		}
	}
}
