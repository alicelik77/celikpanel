package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a fourth fix round (3 Dec 2026), the Panel's half.

// SF-2: a customer whose site's PHP version the security emergency's lock
// holds chooses another version and presses Apply once: the switch asks the
// Agent to run the site's own service on the new version exactly as the
// emergency's own move would (enabled again where the lock disabled it,
// started where it ran before the lock), so no second Apply is asked for. A
// service stopped before the lock stays stopped (the answer says so, as
// before); without a lock, or with the new version under a lock too, nothing
// is asked. Without the change the switch asked for neither, the service
// stayed stopped and disabled, and the answer asked for Apply again.
func TestALockedVersionsSwitchStartsTheSitesOwnServiceInOnePress(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	var version string
	if err := panel.db.GetDB().QueryRow(`SELECT php_version FROM sites WHERE id = ?`, siteID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	other := "8.4"
	if version == other {
		other = "8.2"
	}
	choose := func(to string) (int, string) {
		t.Helper()
		recorder := httptest.NewRecorder()
		panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+to+`"}`, roleAdmin))
		var body map[string]string
		_ = json.Unmarshal(recorder.Body.Bytes(), &body)
		return recorder.Code, body["own_service"]
	}
	back := func() {
		t.Helper()
		if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_version = ? WHERE id = ?`, version, siteID); err != nil {
			t.Fatal(err)
		}
	}
	// The fake Agent answers as applyPerSitePHPPool does: a switch of a
	// stopped service that was not asked to start leaves it stopped.
	agent.ownAnswer = func(f *transport.SiteFileResult) {
		if sent := agent.ownWrites[len(agent.ownWrites)-1]; sent.Operation == transport.SitePoolOperationSwitch && !sent.OwnServiceStart {
			f.ServiceActive = transport.SiteFileServiceActiveFalse
		}
	}
	lock := func(id, onVersion string, before transport.EmergencyUnitState) {
		t.Helper()
		if _, err := panel.db.GetDB().Exec(`INSERT INTO security_emergencies (id, component, version, reason, stage) VALUES (?, 'php', ?, 'CVE-2026-0001', 'stopped')`, id, onVersion); err != nil {
			t.Fatal(err)
		}
		image, err := json.Marshal(map[string]transport.EmergencyUnitState{
			"php" + onVersion + "-fpm":         {Present: true, Masked: true},
			fmt.Sprintf("celikphp-%d", siteID): before,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := panel.db.GetDB().Exec(`INSERT INTO security_emergency_before_images (emergency_id, kind, target, before) VALUES (?, ?, ?, ?)`,
			id, emergencyEffectUnits, emergencyComponents["php"].ServiceID+unitsSuffix(onVersion), string(image)); err != nil {
			t.Fatal(err)
		}
	}
	unlock := func(id string) {
		t.Helper()
		for _, statement := range []string{`DELETE FROM security_emergency_before_images WHERE emergency_id = ?`, `DELETE FROM security_emergencies WHERE id = ?`} {
			if _, err := panel.db.GetDB().Exec(statement, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	last := func() transport.SitePoolRequest { return agent.ownWrites[len(agent.ownWrites)-1] }

	// It ran and was enabled before the lock: one press runs it on the other
	// version, and the answer adds nothing.
	lock("emergency-php-lock-000041", version, transport.EmergencyUnitState{Present: true, Active: true})
	if code, note := choose(other); code != http.StatusOK || note != "" {
		t.Fatalf("a locked version's switch: %d %q", code, note)
	}
	if sent := last(); sent.NewPHPVersion != other || !sent.OwnServiceStart || !sent.OwnServiceEnable {
		t.Fatalf("the switch asked start %v enable %v", sent.OwnServiceStart, sent.OwnServiceEnable)
	}
	if v, socket := perSiteRecord(t, panel, siteID); v != other || socket != services.PerSitePHPSocketPath(siteID) {
		t.Fatalf("record %q %q", v, socket)
	}
	unlock("emergency-php-lock-000041")
	back()

	// Its owner had stopped and disabled it before the lock: it stays so,
	// and the answer says it stays stopped.
	lock("emergency-php-lock-000042", version, transport.EmergencyUnitState{Present: true, Disabled: true})
	if code, note := choose(other); code != http.StatusOK || note != sitePHPOwnNoteStopped {
		t.Fatalf("a service stopped before the lock: %d %q", code, note)
	}
	if sent := last(); sent.OwnServiceStart || sent.OwnServiceEnable {
		t.Fatalf("a service stopped before the lock was asked to start %v enable %v", sent.OwnServiceStart, sent.OwnServiceEnable)
	}
	unlock("emergency-php-lock-000042")
	back()

	// The new version is under a lock too: the choice is refused as a
	// withdrawn version (R3a fifth fix round, minor 1: asserted), nothing is
	// sent and nothing is asked.
	lock("emergency-php-lock-000043", version, transport.EmergencyUnitState{Present: true, Active: true})
	lock("emergency-php-lock-000044", other, transport.EmergencyUnitState{})
	writes := len(agent.ownWrites)
	recorder := httptest.NewRecorder()
	panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+other+`"}`, roleAdmin))
	var refused apiErrorBody
	_ = json.Unmarshal(recorder.Body.Bytes(), &refused)
	if recorder.Code != http.StatusConflict || refused.Code != errCodeVersionWithdrawn || len(agent.ownWrites) != writes {
		t.Fatalf("a switch to a locked version: %d %s (%d writes sent)", recorder.Code, recorder.Body.String(), len(agent.ownWrites)-writes)
	}
	// Minor 1: the new version's lock whose version is not (or no longer)
	// withdrawn from choice passes the Panel's check; the switch is sent, but
	// the new version's own lock keeps it from asking for a start or an
	// enable (sitePHPLockedOwnService's check of the new version).
	if _, err := panel.db.GetDB().Exec(`UPDATE security_emergencies SET withdrawn = 0 WHERE id = 'emergency-php-lock-000044'`); err != nil {
		t.Fatal(err)
	}
	if code, _ := choose(other); code != http.StatusOK || len(agent.ownWrites) != writes+1 {
		t.Fatalf("a switch to a version locked but not withdrawn: %d (%d writes sent)", code, len(agent.ownWrites)-writes)
	}
	if sent := last(); sent.NewPHPVersion != other || sent.OwnServiceStart || sent.OwnServiceEnable {
		t.Fatalf("a switch to a locked version asked start %v enable %v", sent.OwnServiceStart, sent.OwnServiceEnable)
	}
	unlock("emergency-php-lock-000043")
	unlock("emergency-php-lock-000044")
	back()

	// No lock at all: a stopped service stays stopped, as before.
	if code, note := choose(other); code != http.StatusOK || note != sitePHPOwnNoteStopped {
		t.Fatalf("a switch without a lock: %d %q", code, note)
	}
	if sent := last(); sent.OwnServiceStart || sent.OwnServiceEnable {
		t.Fatalf("a switch without a lock asked start %v enable %v", sent.OwnServiceStart, sent.OwnServiceEnable)
	}
}

// Minors 4 and 5: the Agent names the owner's drop-in files (systemd's
// DropInPaths, wherever they are) only while the site's limits are not
// confirmed with them. They are one line for the server owner whose Name
// joins them and ends in the last one's .conf (the screens and the alert
// mail word the line by that ending); the alert says the server owner moves
// them away. A changed file beside them is the administrator's own line. A
// version switch whose service runs with them answers nothing extra: its
// state line names them. Without the change a drop-in file counted as a
// changed file (the administrator's line, the wrong words).
func TestTheOwnersDropInFilesAreOneServerOwnersLine(t *testing.T) {
	panel, _, siteID, _ := perSitePHPFixture(t)
	oldStart, oldCall, oldNeeds := startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent
	t.Cleanup(func() {
		startSitePHPServiceRead, sitePHPServicesCall, sitePHPServiceReadNeedsAgent = oldStart, oldCall, oldNeeds
		sitePHPServiceProblemReading = sitePHPServiceReading{}
	})
	startSitePHPServiceRead, sitePHPServiceReadNeedsAgent = func(run func()) { run() }, false
	unit := strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")
	read := func(state transport.SitePHPServiceState) []monitoringProblem {
		sitePHPServiceProblemReading = sitePHPServiceReading{}
		sitePHPServicesCall = func(context.Context, *Panel) (transport.SitePHPServicesResponse, error) {
			return transport.SitePHPServicesResponse{Services: []transport.SitePHPServiceState{state}}, nil
		}
		return panel.sitePHPServiceProblems(context.Background(), time.Now())
	}
	dropIns := []string{
		"/etc/systemd/system/celikphp-.service.d/limits.conf",
		"/etc/systemd/system.control/" + unit + ".service.d/50-MemoryMax.conf",
	}
	state := transport.SitePHPServiceState{SiteID: siteID, Unit: unit, ActiveState: "active", UnitFileState: "enabled", OwnerFiles: dropIns}
	got := read(state)
	if len(got) != 1 || got[0].Kind != "site_php_owner_file" || got[0].Actor != "server_owner" || got[0].Name != strings.Join(dropIns, ", ") {
		t.Fatalf("the owner's drop-in files: %+v", got)
	}
	en, tr := alertLine(pendingAlertMail{kind: got[0].Kind, subject: got[0].Subject, name: got[0].Name})
	// Fifth fix round (SF-b): the limits could not be confirmed, and the files
	// are present and may be the cause (no longer: confirmed with them in place).
	if !strings.Contains(en, dropIns[1]) || !strings.Contains(en, "could not be confirmed") || !strings.Contains(en, "may be the cause") || !strings.Contains(en, "moves them away") ||
		!strings.Contains(tr, dropIns[1]) || !strings.Contains(tr, "neden onlar olabilir") || strings.Contains(en, "take CelikPanel's text") {
		t.Fatalf("the drop-in alert words %q / %q", en, tr)
	}
	state.OwnerFiles = append([]string{"/etc/celikpanel-php/1.conf"}, dropIns...)
	if got := read(state); len(got) != 2 || got[0].Actor != "administrator" || got[0].Name != unit || got[1].Actor != "server_owner" || !strings.HasSuffix(got[1].Name, ".conf") {
		t.Fatalf("a changed file and drop-in files: %+v", got)
	}
	// A long list keeps the last names, so the Name still ends in .conf.
	var many []string
	for i := 0; i < 20; i++ {
		many = append(many, fmt.Sprintf("/etc/systemd/system/%s.service.d/%02d-owner-settings-for-this-site.conf", unit, i))
	}
	if name := sitePHPDropInName(many); len(name) > 400+len("…, ") || !strings.HasPrefix(name, "…, ") || !strings.HasSuffix(name, many[19]) {
		t.Fatalf("a long list's name %q", name)
	}

	// A switch to another version answers no drop-in note (the line names
	// them); the same version applied again does.
	file := &transport.SiteFileResult{Outcome: transport.SiteFileOutcomeWritten, Reason: transport.SiteFileReasonPerSitePHPDropIn}
	if note := sitePHPOwnNote(file, "8.4", "8.3"); note != "" {
		t.Fatalf("a switch's note %q", note)
	}
	file.Outcome = transport.SiteFileOutcomeUnchanged
	if note := sitePHPOwnNote(file, "8.4", "8.4"); note != sitePHPOwnNoteDropIn {
		t.Fatalf("Apply's note %q", note)
	}
}
