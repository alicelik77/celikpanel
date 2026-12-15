package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A database tool being removed (slice C1, 1 December 2026; design addendum
// Point 5 (d); lab of alpha.153, 7 (d)).
//
// The door's read of which tools are installed is up to 30 seconds old, and
// the Agent removes the package and rewrites the tools' local web server
// while a window is open: for those seconds the window met the local web
// server's bare "404 Not Found". Now every path that removes a tool marks it
// "being removed" while the Agent removes it (dbToolRemovalCall):
//
//   - handleServiceUninstall's own removal (POST /api/v1/service/uninstall
//     for phpmyadmin or phppgadmin, the Components page's Remove),
//   - removeComponentInOperation (a removal that takes the tool together with
//     another component, as PostgreSQL takes phpPgAdmin, also when resumed
//     after a restart),
//   - the security emergency's removal (panelEmergencyNative.removePackage);
//
// these are the only callers of Agent.UninstallService (the Agent's other
// paths move the tools between PHP versions; none removes one). The mark is
// set, and the tool's windows end, only inside the admitted mutation,
// immediately before the Agent's removal call (fix round 1 after the first
// review, point 4): a removal refused before it (the panel's own lock, a busy
// lease, the Agent refusing the lease) leaves every window as it was. The
// mark ends with the removal call itself: at its answer, and when the
// request or the mutation stops waiting first (a cancelled request, a lost
// lease) only once the Agent's answer came or the call's own time ran out,
// as the Agent may still be removing meanwhile. While the mark stands the
// door closes the tool's windows with its own page (409), mints no pass for
// it and redeems none. When the removal went through the door's installed
// read says "not installed" at once; otherwise the mark goes and the next
// request reads the Agent again.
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

// dbToolRemovalCall makes the Agent's removal call for serviceID (pkg: one
// version of it) through call, which answers into the response it is given.
// ctx is the admitted mutation's own. For anything but a whole database tool
// it is call itself. For a tool it marks the tool being removed and ends its
// windows right before the call, and ends the mark when the call ended (the
// outcome: removed when the call answered without a refusal, or the Agent
// says the change was applied). The call itself does not stop with ctx: when
// ctx ends first the answer is the context's error, as before, while the call
// is still waited for (up to its own time limit, agent_rpc_policy.go), so the
// mark stays as long as the Agent may still be removing.
func (p *Panel) dbToolRemovalCall(ctx context.Context, serviceID, pkg string, resp *transport.UninstallServiceResponse, call func(context.Context, *transport.UninstallServiceResponse) error) error {
	if serviceID == core.DBManagerServiceID && pkg == "" && p != nil {
		return p.dbmRemovalCall(ctx, resp, call)
	}
	if _, tool := dbToolNames[serviceID]; !tool || pkg != "" || p == nil {
		return call(ctx, resp)
	}
	end := p.beginDBToolRemoval(serviceID, pkg)
	type outcome struct {
		answer transport.UninstallServiceResponse
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		var got outcome
		defer func() {
			if recovered := recover(); recovered != nil {
				got.err = fmt.Errorf("the removal call of %s stopped: %v", serviceID, recovered)
			}
			end(got.err == nil && (got.answer.Error == "" || got.answer.MutationApplied))
			done <- got
		}()
		got.err = call(context.WithoutCancel(ctx), &got.answer)
	}()
	select {
	case got := <-done:
		*resp = got.answer
		return got.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// dbmRemovalCall is the removal of the database tool of the door on 1925
// (design C.5, D.5; fix round 1, 11 December 2026): the door's "being turned
// off" mark first (new passes and enters are refused), then every window ends
// with its page, then the Agent's removal, which stops every instance. A
// removal that went through closes the door (dbmAfterRemoval); one that
// failed clears the mark and leaves the door as it was. As for the other
// tools, the call does not stop with ctx and the mark stays while the Agent
// may still be removing.
func (p *Panel) dbmRemovalCall(ctx context.Context, resp *transport.UninstallServiceResponse, call func(context.Context, *transport.UninstallServiceResponse) error) error {
	p.dbManager.beginRemoving()
	// The door's firewall step waits for the operation's own sync (fix
	// round 4 of S3, decision 4; dbmAfterRemoval bounds or ends the hold).
	p.dbManager.fwFollow.hold()
	// "Being changed", true also when the removal then fails and the tool
	// stays (fix round 2).
	p.dbManager.endWhere(dbmFilter{All: true}, dbmCodeToolChanging)
	type outcome struct {
		answer transport.UninstallServiceResponse
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		var got outcome
		defer func() {
			if recovered := recover(); recovered != nil {
				got.err = fmt.Errorf("the removal call of %s stopped: %v", core.DBManagerServiceID, recovered)
			}
			func() {
				defer func() {
					if recovered := recover(); recovered != nil {
						log.Printf("[dbmanager] closing the database tool's door after its removal met an error and caught it")
					}
				}()
				p.dbmAfterRemoval(got.err == nil && (got.answer.Error == "" || got.answer.MutationApplied))
			}()
			done <- got
		}()
		got.err = call(context.WithoutCancel(ctx), &got.answer)
	}()
	select {
	case got := <-done:
		*resp = got.answer
		return got.err
	case <-ctx.Done():
		return ctx.Err()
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
