package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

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

	// The new version is under a lock too: nothing is asked.
	lock("emergency-php-lock-000043", version, transport.EmergencyUnitState{Present: true, Active: true})
	lock("emergency-php-lock-000044", other, transport.EmergencyUnitState{})
	writes := len(agent.ownWrites)
	choose(other)
	if len(agent.ownWrites) > writes {
		if sent := last(); sent.OwnServiceStart || sent.OwnServiceEnable {
			t.Fatalf("a switch to a locked version asked start %v enable %v", sent.OwnServiceStart, sent.OwnServiceEnable)
		}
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
