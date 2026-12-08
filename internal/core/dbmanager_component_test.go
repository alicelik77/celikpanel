package core

import "testing"

// TestDBManagerEntryIsHiddenFromTheCatalogue: slice S1 adds the carried
// install kind and the tool's entry, but nothing lists it before S3.
func TestDBManagerEntryIsHiddenFromTheCatalogue(t *testing.T) {
	if GetManagedServiceByID(DBManagerServiceID) != nil {
		t.Fatal("the database tool's entry is listed")
	}
	for i := range ManagedServices {
		if ManagedServices[i].ID == DBManagerServiceID || ManagedServices[i].Carried() {
			t.Fatalf("%s is in the catalogue", ManagedServices[i].ID)
		}
	}
	if !DBManagerComponent.Carried() || DBManagerComponent.Kind != KindTool || len(DBManagerComponent.Packages) != 0 || len(DBManagerComponent.Requires) != 0 {
		t.Fatalf("%+v", DBManagerComponent)
	}
}
