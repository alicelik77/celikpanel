package main

import (
	"errors"
	"log"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// A database load the site's memory limit stopped (17 December 2026).
//
// Where each load runs, and which limit bounds it:
//   - MariaDB (an import from the database tools, a restore's load, the
//     safety copy put back after either): the sandboxed client runs with the
//     site's own account in a step scope (siteAccountCommand,
//     site_account_scope_linux.go). When one of the account's units runs in
//     the site's slice, the scope is in that slice and the site's memory
//     limit (the slice's MemoryMax=) bounds the client together with the
//     site's own programs; otherwise the fixed scope bounds it
//     (sandboxbind.StepFixedMemoryMax); on a server that cannot hold a site's
//     limits nothing does. The MariaDB server itself runs in its own service,
//     never in the site's slice. The client holds one statement at a time (up
//     to --max-allowed-packet), so a very large statement is what reaches the
//     limit.
//   - PostgreSQL: no client program. The Agent sends the statements itself
//     from its own process (database_import_pg.go), outside every site's
//     slice; the site's memory limit does not bound it.
//
// The rule: the client was killed (SIGKILL), it ran in a site's slice, and
// between the slice's counters read before and after the run both the
// hierarchical oom_kill (a program of the site was killed for lack of
// memory) and memory.events.local oom (the slice's OWN limit was reached; a
// host-wide shortage does not raise it) rose. Anything else, an unreadable
// counter included, keeps the error as it was (D-024: unknown stays unknown).
//
// Veritabanı istemcisi öldürüldüyse ve çalıştığı sürede sitenin kendi bellek
// sınırına ulaşıldığı dilimin sayaçlarıyla kanıtlandıysa yükleme bu nedeni
// taşır; başka her durumda hata eskisi gibi kalır.

// databaseClientSiteMemoryError is a database client the site's own memory
// limit stopped. Its text is the error it wraps, so every caller that does
// not look for the cause says what it said before.
type databaseClientSiteMemoryError struct{ err error }

func (e *databaseClientSiteMemoryError) Error() string { return e.err.Error() }
func (e *databaseClientSiteMemoryError) Unwrap() error { return e.err }

// databaseLoadAtSiteMemoryLimit reports whether err carries the cause.
func databaseLoadAtSiteMemoryLimit(err error) bool {
	var cause *databaseClientSiteMemoryError
	return errors.As(err, &cause)
}

// keepSiteMemoryCause gives err the cause cause carries (a caller that
// replaces the runner's error with the client's output keeps it).
func keepSiteMemoryCause(cause, err error) error {
	if err != nil && databaseLoadAtSiteMemoryLimit(cause) && !databaseLoadAtSiteMemoryLimit(err) {
		return &databaseClientSiteMemoryError{err: err}
	}
	return err
}

// databaseClientSiteSlice is the site whose slice the step of a command runs
// in (siteAccountScopeWords): false for the fixed scope or no scope.
func databaseClientSiteSlice(slice string) (int, bool) {
	return sitesandbox.ParseSliceName(slice)
}

// databaseClientKilledAtSiteLimit is the rule above.
func databaseClientKilledAtSiteLimit(killed bool, before, after siteToolSliceCounters) bool {
	return killed && before.read && after.read && before.memoryLocal && after.memoryLocal &&
		after.oomKills > before.oomKills && after.memoryLimitHits > before.memoryLimitHits
}

// databaseClientEnd is the runner's error after the client ended: err as it
// is, or err carrying the cause when the rule holds for the site siteID.
func databaseClientEnd(err error, killed bool, siteID int, before, after siteToolSliceCounters) error {
	if err == nil || !databaseClientKilledAtSiteLimit(killed, before, after) {
		return err
	}
	log.Printf("database client of site %d was killed at the site's memory limit (%v)", siteID, err)
	return &databaseClientSiteMemoryError{err: err}
}
