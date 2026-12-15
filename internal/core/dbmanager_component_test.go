package core

import "testing"

// TestDBManagerEntryIsListedForTheAdministratorOnly: slice S3 joins the
// carried entry to the catalogue (slice S1 kept it out): listed once, the
// administrator's only, carried (no packages, no Requires), its evidence the
// Agent's own record, and port 1925 named for CelikPanel's firewall.
func TestDBManagerEntryIsListedForTheAdministratorOnly(t *testing.T) {
	entry := GetManagedServiceByID(DBManagerServiceID)
	if entry == nil {
		t.Fatal("the database tool's entry is not listed")
	}
	listed := 0
	for i := range ManagedServices {
		if ManagedServices[i].ID == DBManagerServiceID {
			listed++
		}
		if ManagedServices[i].Carried() && ManagedServices[i].ID != DBManagerServiceID {
			t.Fatalf("%s is carried too", ManagedServices[i].ID)
		}
	}
	if listed != 1 {
		t.Fatalf("listed %d times", listed)
	}
	if !entry.Carried() || !entry.AdminOnly || entry.Kind != KindTool || len(entry.Packages) != 0 || len(entry.Requires) != 0 {
		t.Fatalf("%+v", *entry)
	}
	if len(entry.FirewallPorts) != 1 || entry.FirewallPorts[0] != (FirewallPort{Port: 1925, Proto: "tcp"}) {
		t.Fatalf("firewall ports %+v", entry.FirewallPorts)
	}
	for _, family := range []string{"apt", "pacman", "dnf", ""} {
		if got := InstalledEvidenceFor(entry, family); got != EvidenceCarried {
			t.Fatalf("evidence on %q: %q", family, got)
		}
	}
	// Turning it off stops nothing but the tool itself.
	if rule, ok := ComponentRules[DBManagerServiceID]; !ok || len(rule.Stops) != 1 || rule.Stops[0] != StopDatabaseTool {
		t.Fatalf("rule %+v", rule)
	}
	// No other entry requires it.
	for i := range ManagedServices {
		for _, required := range ManagedServices[i].Requires {
			if required == DBManagerServiceID {
				t.Fatalf("%s requires the tool", ManagedServices[i].ID)
			}
		}
	}
}
