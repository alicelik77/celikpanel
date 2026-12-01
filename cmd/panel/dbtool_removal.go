package main

import (
	"sync"
	"time"
)

// A database tool being removed (slice C1, 1 December 2026; design addendum
// Point 5 (d); lab of alpha.153, 7 (d)).
//
// The door's read of which tools are installed is up to 30 seconds old, and
// the Agent removes the package and rewrites the tools' local web server
// while a window is open: for those seconds the window met the local web
// server's bare "404 Not Found". Now every path that removes a tool marks it
// "being removed" from the moment its removal starts:
//
//   - handleServiceUninstall's own removal (POST /api/v1/service/uninstall
//     for phpmyadmin or phppgadmin, the Components page's Remove),
//   - removeComponentInOperation (a removal that takes the tool together with
//     another component, as PostgreSQL takes phpPgAdmin, also when resumed
//     after a restart),
//   - the security emergency's removal (panelEmergencyNative.removePackage);
//
// these are the only callers of Agent.UninstallService (the Agent's other
// paths move the tools between PHP versions; none removes one). While the
// mark stands the door closes the tool's windows with its own page (409),
// mints no pass for it and redeems none. When the removal succeeded the
// door's installed read says "not installed" at once; when it failed the
// mark goes and the next request reads the Agent again.
//
// Bir aracın kaldırılması başlar başlamaz kapı onun pencerelerini kendi
// sayfasıyla kapatır; web sunucusunun çıplak 404'ü görünmez.

type dbToolsRemoval struct {
	mu       sync.Mutex
	removing map[string]int
}

// beginDBToolRemoval marks the tool being removed and ends its windows; the
// answer ends the mark: removed says whether the removal went through. For
// anything that is not a whole tool it does nothing.
func (p *Panel) beginDBToolRemoval(serviceID, pkg string) func(removed bool) {
	if _, tool := dbToolNames[serviceID]; !tool || pkg != "" || p == nil {
		return func(bool) {}
	}
	marks := &p.dbTools.removal
	marks.mu.Lock()
	if marks.removing == nil {
		marks.removing = map[string]int{}
	}
	marks.removing[serviceID]++
	marks.mu.Unlock()
	p.dbTools.endTool(serviceID, dbToolsReasonRemoving)
	var once sync.Once
	return func(removed bool) {
		once.Do(func() {
			marks.mu.Lock()
			if marks.removing[serviceID]--; marks.removing[serviceID] <= 0 {
				delete(marks.removing, serviceID)
			}
			marks.mu.Unlock()
			p.dbTools.installed.afterRemoval(serviceID, removed, time.Now())
		})
	}
}

// dbToolRemoving: the tool's removal has started and not ended.
func (p *Panel) dbToolRemoving(tool string) bool {
	marks := &p.dbTools.removal
	marks.mu.Lock()
	defer marks.mu.Unlock()
	return marks.removing[tool] > 0
}

// afterRemoval: a removal that went through is "not installed" at once; one
// that failed makes the next request read the Agent again.
func (c *dbToolsInstalledCache) afterRemoval(tool string, removed bool, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.read {
		return
	}
	if removed {
		c.ids[tool] = false
		c.at = now
		return
	}
	c.at = time.Time{}
}
