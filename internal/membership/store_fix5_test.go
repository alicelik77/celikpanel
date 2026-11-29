package membership

// The fifth round, the owner's rule for money that goes back (29 November 2026): "When the money
// comes the system works; when the money goes back it stops. But we can step in when we want."
// Each test fails without its fix.

import (
	"strings"
	"testing"
)

// fifthTables are the store's tables of version 3 (fifth round, 7).
var fifthTables = []string{"store_disputes", "store_freezes", "store_freeze_disputes", "store_freeze_holds"}

func tableExists(t *testing.T, s *Service, name string) bool {
	t.Helper()
	var n int
	if err := s.DB().QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

// 7. The store's version 3: a version 2 file (S2 to the fourth fix round: version 3's file without
// its four tables) is brought to it by migrate-store, its rows kept, the step in the log; a store
// of a version this program does not know is refused as "not set up" and its migration changes
// nothing -- what an earlier head of this branch does with a version 3 file (its code refuses any
// version but its own the same way). Before the fix the store stayed at version 2 with no place for
// a freeze.
func TestTheStoreMigratesFromVersion2(t *testing.T) {
	f := newStore(t)
	s := f.s
	order := must(s.CreateOrder(f.member, f.licence.ID, ChargingTest))
	for _, name := range fifthTables {
		f.h.exec("DROP TABLE " + name)
	}
	f.h.exec("UPDATE store_meta SET value='2' WHERE key='version'")
	if s.StoreReady() {
		t.Fatal("a version 2 store is read as ready")
	}
	if err := s.MigrateStore("operator:test"); err != nil {
		t.Fatal(err)
	}
	if !s.StoreReady() {
		t.Fatal("not version 3 after the migration")
	}
	for _, name := range fifthTables {
		if !tableExists(t, s, name) {
			t.Fatalf("%s missing after the migration", name)
		}
	}
	if got := must(s.GetOrder(order.ID)); got.State != OrderCreated {
		t.Fatalf("the version 2 order: %+v", got)
	}
	upgraded := false
	for _, l := range must(s.Audit("store")) {
		upgraded = upgraded || (l.Action == "store_upgraded" && l.Before == "version 2" && l.After == "version 3")
	}
	if !upgraded {
		t.Fatal("the step is not in the log")
	}
	// Again: nothing more.
	if err := s.MigrateStore("operator:test"); err != nil {
		t.Fatal(err)
	}

	// A later version than this program knows: not ready, and its migration changes nothing.
	f.h.exec("DROP TABLE store_freeze_holds")
	f.h.exec("UPDATE store_meta SET value='4' WHERE key='version'")
	if s.StoreReady() {
		t.Fatal("a version 4 store is read as ready")
	}
	if err := s.MigrateStore("operator:test"); err == nil || !strings.Contains(err.Error(), "nothing was changed") {
		t.Fatalf("a version 4 store migrated: %v", err)
	}
	if tableExists(t, s, "store_freeze_holds") {
		t.Fatal("the refused migration changed the file")
	}
	if _, err := s.CreateOrder(f.member, f.licence.ID, ChargingTest); err != ErrStoreNotReady {
		t.Fatalf("an order on a store of another version: %v", err)
	}
}
