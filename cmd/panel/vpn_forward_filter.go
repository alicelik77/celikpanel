package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The VPN's filter on a server that already runs the VPN (8 December 2026;
// first fix round 10 December 2026; the Agent's
// cmd/agent/vpn_forward_filter.go, docs/VPN.md). A new setup writes the
// filter with the configuration; a server set up by an earlier release gets
// it from ONE step after the Panel's start, the side doors' pattern:
//
//   - it waits a few minutes after the start; a read-only status comes first,
//     so a server where CelikPanel set up no VPN (or whose WireGuard carries
//     no marker of CelikPanel at all) gets no job, no lease and no line;
//   - then it waits for a quiet server and takes the background mutation
//     lease (no setup run, no operation, no Agent job); the step is its own
//     job (vpn_forward_filter);
//   - the Agent adds the chains to the running table without taking the
//     interface down, then the line to the configuration; what is not what
//     CelikPanel wrote is left alone and answered owner_changed;
//   - the answer is kept in panel_settings (vpn_forward_filter_v1); an owner
//     change, a failure, rules that are not loaded, or a step that could not
//     run while a read says the VPN runs without the filter is a Problems now
//     line for the administrator. A line leaves only when a read sees both
//     facts: the running table holds the filter AND the configuration holds
//     the line.
//   - second fix round: the VPN's state is read (only) every hour for as long
//     as a read says CelikPanel's VPN is configured here, whatever the kept
//     answer says; the read ends where there is no CelikPanel VPN (it takes
//     no lease and writes no line there). A setup or install from the panel
//     runs the step and starts the read at once, without waiting for the
//     next start. A read (hourly or the VPN page's) that finds the
//     configuration holding the line while the running table lacks the
//     filter raises the "not loaded" line, also with no kept answer; one that
//     finds the filter's running chains changed raises the owner's live
//     change. Every read writes by compare-and-set, so it never overwrites a
//     newer answer of the step.
//   - alpha.165: the Agent's step also puts the VPN rules guard in place
//     (cmd/agent/vpn_rules_guard.go), which puts the rules back within about
//     half a minute after the server's firewall rules were cleared. Its state
//     goes with the step's answer, and a read that finds the rules not
//     loaded reads it (Agent.VPNRulesGuardV1, only then) and keeps the
//     latest beside the "not loaded" answer; the line is worded by it
//     (Name guard_<state>): only "on" says the rules come back by
//     themselves. From whichever read wrote "not loaded", the next read
//     comes within two minutes and every two minutes while the line stands
//     (the hourly wait is slept in two-minute steps), so the line leaves
//     soon after the rules are back.
//
// VPN'in süzgeci: VPN'i zaten çalışan sunucuya başlangıçtan sonra bir kez,
// kendi işinde getirilir; sahibin değiştirdiği yapılandırmaya dokunulmaz,
// Şu anki sorunlar'da gösterilir; satır ancak hem çalışan kurallar hem
// yapılandırma süzgeci tuttuğunda kalkar.

const (
	settingVPNForwardFilter   = "vpn_forward_filter_v1"
	vpnForwardFilterJobKind   = "vpn_forward_filter"
	vpnForwardFilterJobTarget = "wireguard"
)

var (
	vpnForwardFilterFirstWait = 3 * time.Minute
	vpnForwardFilterRetry     = 5 * time.Minute
	vpnForwardFilterAttempts  = 12
	vpnForwardFilterReadEvery = time.Hour
	vpnForwardFilterReadSoon  = 2 * time.Minute
	vpnForwardFilterSleep     = time.Sleep

	// vpnForwardFilterBegin takes the background mutation lease or answers
	// false.
	vpnForwardFilterBegin = func(p *Panel, ctx context.Context) (func(), bool) { return p.tryBackgroundServiceMutation(ctx) }

	// vpnForwardFilterThroughAgent runs the step in its own job.
	vpnForwardFilterThroughAgent = func(p *Panel, ctx context.Context) (transport.VPNForwardFilterResponse, error) {
		var response transport.VPNForwardFilterResponse
		err := p.withStandaloneAgentMutation(ctx, vpnForwardFilterJobKind, vpnForwardFilterJobTarget, "", func(callCtx context.Context, binding agentMutationBinding) error {
			request := transport.VPNForwardFilterRequest{ServiceMutationBinding: binding}
			if err := p.callAgentContext(callCtx, "Agent.VPNForwardFilterV1", &request, &response); err != nil {
				return err
			}
			if response.Error != "" {
				return errors.New(response.Error)
			}
			return nil
		})
		return response, err
	}

	// vpnForwardFilterStatus is the read (Agent.VPNStatus) that says whether
	// the running table and the configuration hold the filter.
	vpnForwardFilterStatus = func(p *Panel, ctx context.Context) (transport.VPNStatusResponse, error) {
		var status transport.VPNStatusResponse
		if p == nil || p.agentClient == nil {
			return status, errors.New("the agent is not connected")
		}
		err := p.callAgentContext(ctx, "Agent.VPNStatus", &transport.Empty{}, &status)
		return status, err
	}

	// vpnRulesGuardRead reads the VPN rules guard's state (alpha.165;
	// Agent.VPNRulesGuardV1, read only), only where it is shown: by a read
	// that finds the VPN's rules not loaded. An earlier Agent, or no answer,
	// is "" (no claim about a guard).
	vpnRulesGuardRead = func(p *Panel, ctx context.Context) string {
		var answer transport.VPNRulesGuardResponse
		if p == nil || p.agentClient == nil || p.callAgentContext(ctx, "Agent.VPNRulesGuardV1", &transport.Empty{}, &answer) != nil {
			return ""
		}
		return answer.State
	}
)

// vpnForwardFilterConcerns: the read says CelikPanel's VPN is configured
// here (or a configuration with CelikPanel's markers that the Agent could not
// read), so the step has something to look at. No VPN, no WireGuard tools,
// or the owner's own WireGuard with no marker of CelikPanel: nothing.
func vpnForwardFilterConcerns(status transport.VPNStatusResponse) bool {
	if !status.Installed || status.ForwardFilterConfig == transport.VPNForwardFilterConfigForeign {
		return false
	}
	return status.Configured || status.Error != "" || status.ForwardFilterConfig != ""
}

// vpnForwardFilterInPlace: both facts hold, the running table has the filter
// and the configuration has the line.
func vpnForwardFilterInPlace(status transport.VPNStatusResponse) bool {
	return status.ForwardFilter == transport.VPNForwardFilterSeen && status.ForwardFilterConfig == transport.VPNForwardFilterSeen
}

// vpnForwardFilterWatch is the Panel's state of the step and the hourly
// read: armed once the Panel's start began them (so a setup in a handler
// test starts nothing), attempts one run of the step's attempts at a time,
// running while the hourly read loops, again when a setup asked for the read
// while the loop was deciding to end.
type vpnForwardFilterWatch struct {
	mu       sync.Mutex
	armed    bool
	running  bool
	again    bool
	attempts sync.Mutex
}

// startVPNForwardFilter runs the step once after the start, in the
// background, then reads the VPN's state every hour while CelikPanel's VPN is
// configured here.
func (p *Panel) startVPNForwardFilter() {
	p.vpnForwardFilter.mu.Lock()
	p.vpnForwardFilter.armed = true
	p.vpnForwardFilter.mu.Unlock()
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("vpn forward filter: the step stopped (%v); it runs again at the next start", recovered)
			}
		}()
		vpnForwardFilterSleep(vpnForwardFilterFirstWait)
		if p.runVPNForwardFilterAttempts() {
			p.watchVPNForwardFilter()
		}
	}()
}

// startVPNForwardFilterAfterSetup: a VPN set up or installed from the panel
// gets the step's answer kept and the hourly read at once, without waiting
// for the next start (second fix round). Only where the Panel's start armed
// the step; nothing in handler tests.
func (p *Panel) startVPNForwardFilterAfterSetup() {
	p.vpnForwardFilter.mu.Lock()
	armed := p.vpnForwardFilter.armed
	p.vpnForwardFilter.mu.Unlock()
	if !armed {
		return
	}
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("vpn forward filter: the step stopped (%v); it runs again at the next start", recovered)
			}
		}()
		if p.runVPNForwardFilterAttempts() {
			p.watchVPNForwardFilter()
		}
	}()
}

// watchVPNForwardFilter starts the hourly read unless it runs already; a
// running loop that is deciding to end reads once more.
func (p *Panel) watchVPNForwardFilter() {
	watch := &p.vpnForwardFilter
	watch.mu.Lock()
	if watch.running {
		watch.again = true
		watch.mu.Unlock()
		return
	}
	watch.running = true
	watch.mu.Unlock()
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("vpn forward filter: the hourly read stopped (%v); it runs again at the next start", recovered)
				watch.mu.Lock()
				watch.running, watch.again = false, false
				watch.mu.Unlock()
			}
		}()
		for {
			for p.readVPNForwardFilterOnce() {
			}
			watch.mu.Lock()
			if !watch.again {
				watch.running = false
				watch.mu.Unlock()
				return
			}
			watch.again = false
			watch.mu.Unlock()
		}
	}()
}

// readVPNForwardFilterOnce waits an hour, or less (vpnForwardFilterWait),
// then reads the VPN's state (only): true while the read says CelikPanel's
// VPN is configured here (or the Agent did not answer), false where there is
// none (a kept answer from before leaves).
func (p *Panel) readVPNForwardFilterOnce() bool {
	p.vpnForwardFilterWait()
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCQuickReadTimeout+10*time.Second)
	defer cancel()
	status, err := vpnForwardFilterStatus(p, ctx)
	if err != nil {
		return true
	}
	if !vpnForwardFilterConcerns(status) {
		p.forgetVPNForwardFilter(ctx)
		return false
	}
	p.noteVPNForwardFilterRead(ctx, status)
	return true
}

// vpnForwardFilterWait is the wait before the next read: an hour, slept in
// steps of vpnForwardFilterReadSoon, ended after the step in which the kept
// answer is "not loaded" (alpha.165: whichever read wrote it, the VPN page's
// included, the next read comes within two minutes and every two minutes
// while the line stands, so it leaves soon after the VPN rules guard put
// the rules back, not an hour later). Nothing but the kept answer is read
// between the steps; no change is started.
func (p *Panel) vpnForwardFilterWait() {
	for waited := time.Duration(0); waited < vpnForwardFilterReadEvery; {
		step := vpnForwardFilterReadSoon
		if rest := vpnForwardFilterReadEvery - waited; rest < step {
			step = rest
		}
		vpnForwardFilterSleep(step)
		waited += step
		if p.vpnForwardFilterUnloadedKept() {
			return
		}
	}
}

// vpnForwardFilterUnloadedKept: the kept answer is "not loaded".
func (p *Panel) vpnForwardFilterUnloadedKept() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return vpnForwardFilterKept(p.setting(ctx, settingVPNForwardFilter)).State == transport.VPNForwardFilterUnloaded
}

// runVPNForwardFilterAttempts is the step's attempts: each first reads the
// VPN's status (only); then the step runs under the lease. When every
// attempt found the server busy or the Agent silent, a read that says
// CelikPanel's VPN runs without the filter leaves the "could not be checked
// yet" line (a known line is kept as it is). It answers false only when a
// read said there is no CelikPanel VPN here (no hourly read then).
func (p *Panel) runVPNForwardFilterAttempts() bool {
	p.vpnForwardFilter.attempts.Lock()
	defer p.vpnForwardFilter.attempts.Unlock()
	for attempt := 0; attempt < vpnForwardFilterAttempts; attempt++ {
		if attempt > 0 {
			vpnForwardFilterSleep(vpnForwardFilterRetry)
		}
		ctx, cancel := context.WithTimeout(context.Background(), agentRPCMutationTimeout+2*time.Minute)
		status, err := vpnForwardFilterStatus(p, ctx)
		if err == nil && !vpnForwardFilterConcerns(status) {
			p.forgetVPNForwardFilter(ctx)
			cancel()
			return false
		}
		done := err == nil && p.vpnForwardFilterOnce(ctx)
		cancel()
		if done {
			return true
		}
	}
	log.Printf("vpn forward filter: the step could not run (the server stayed busy or the Agent did not answer); it runs again at the next start")
	ctx, cancel := context.WithTimeout(context.Background(), agentRPCQuickReadTimeout+10*time.Second)
	defer cancel()
	status, err := vpnForwardFilterStatus(p, ctx)
	if err == nil && !vpnForwardFilterConcerns(status) {
		p.forgetVPNForwardFilter(ctx)
		return false
	}
	if err != nil || vpnForwardFilterInPlace(status) {
		return true
	}
	raw := p.setting(ctx, settingVPNForwardFilter)
	if vpnForwardFilterLineStands(raw) {
		return true
	}
	unknown := transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterUnknown, Line: status.ForwardFilterLine,
		CheckedAt: time.Now().UTC().Format(time.RFC3339)}
	if _, err := p.swapVPNForwardFilter(ctx, raw, unknown); err != nil {
		log.Printf("vpn forward filter: the answer was not kept: %v", err)
	}
	return true
}

// forgetVPNForwardFilter: no CelikPanel VPN here; a kept answer from before
// (a VPN since removed) leaves.
func (p *Panel) forgetVPNForwardFilter(ctx context.Context) {
	raw := p.setting(ctx, settingVPNForwardFilter)
	if raw == "" || vpnForwardFilterKept(raw).State == transport.VPNForwardFilterNone {
		return
	}
	if _, err := p.swapVPNForwardFilter(ctx, raw, transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterNone,
		CheckedAt: time.Now().UTC().Format(time.RFC3339)}); err != nil {
		log.Printf("vpn forward filter: the answer was not kept: %v", err)
	}
}

// vpnForwardFilterOnce is one attempt: done is true when the outcome is final.
func (p *Panel) vpnForwardFilterOnce(ctx context.Context) bool {
	release, ok := vpnForwardFilterBegin(p, ctx)
	if !ok {
		return false
	}
	defer release()
	answer, err := vpnForwardFilterThroughAgent(p, ctx)
	if err != nil {
		if strings.Contains(err.Error(), "can't find method") {
			// An Agent older than this Panel: nothing to do until it is
			// updated; nothing is kept and no line is made.
			log.Printf("vpn forward filter: the Agent does not have the step yet: %v", err)
			return true
		}
		log.Printf("vpn forward filter: %v", err)
		return false
	}
	p.recordVPNForwardFilter(ctx, answer)
	switch answer.State {
	case transport.VPNForwardFilterApplied:
		p.recordAudit(auditRecord{Action: "vpn.forward_filter.applied", ResourceType: "service",
			Details: auditDetailsText(map[string]any{"automatic": true})})
		log.Printf("vpn forward filter: added to the running VPN and to its configuration")
	case transport.VPNForwardFilterOwnerChanged:
		log.Printf("vpn forward filter: the VPN's %s is not what CelikPanel set, so nothing was changed (Problems now says what to do)", answer.Part)
	case transport.VPNForwardFilterUnloaded:
		log.Printf("vpn forward filter: the configuration holds the line but the running VPN's rules are not loaded; restarting the VPN loads them")
	case transport.VPNForwardFilterUnknown:
		log.Printf("vpn forward filter: the Agent changed nothing, because %s; Problems now says what to do", answer.Detail)
	case transport.VPNForwardFilterFailed:
		if answer.Part == "restarting" {
			// The VPN was restarting: the result is not known; tried again.
			log.Printf("vpn forward filter: the VPN was restarting; tried again in a few minutes")
			return false
		}
		log.Printf("vpn forward filter: not finished (%s: %s); the VPN keeps running as it was and the next start tries again", answer.Part, answer.Detail)
	}
	return true
}

// recordVPNForwardFilter keeps the step's answer (the step's answer is the
// newest: it is written as it is).
func (p *Panel) recordVPNForwardFilter(ctx context.Context, answer transport.VPNForwardFilterResponse) {
	answer.Error = ""
	raw, err := json.Marshal(answer)
	if err != nil {
		return
	}
	if err := p.setSetting(ctx, settingVPNForwardFilter, string(raw)); err != nil {
		log.Printf("vpn forward filter: the answer was not kept: %v", err)
	}
}

// swapVPNForwardFilter writes next only while the kept answer is still
// previous (compare-and-set), so a read never overwrites a newer answer of
// the step; swapped says whether it was written.
func (p *Panel) swapVPNForwardFilter(ctx context.Context, previous string, next transport.VPNForwardFilterResponse) (bool, error) {
	next.Error = ""
	raw, err := json.Marshal(next)
	if err != nil {
		return false, err
	}
	db := p.db.GetDB()
	if previous == "" {
		result, err := db.ExecContext(ctx,
			`INSERT INTO panel_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP
			 WHERE panel_settings.value = ''`, settingVPNForwardFilter, string(raw))
		if err != nil {
			return false, err
		}
		rows, err := result.RowsAffected()
		return rows == 1, err
	}
	result, err := db.ExecContext(ctx,
		`UPDATE panel_settings SET value = ?, updated_at = CURRENT_TIMESTAMP WHERE key = ? AND value = ?`,
		string(raw), settingVPNForwardFilter, previous)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}

func vpnForwardFilterKept(raw string) transport.VPNForwardFilterResponse {
	var answer transport.VPNForwardFilterResponse
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &answer)
	}
	return answer
}

// vpnForwardFilterLineStands: the kept answer makes a Problems now line.
func vpnForwardFilterLineStands(raw string) bool {
	return len(vpnForwardFilterProblems(raw)) > 0
}

// noteVPNForwardFilterRead takes what a read (the VPN page, the hourly read)
// saw: a standing line leaves only when both facts hold; the configuration
// holding the line while the running table lacks the filter is the "not
// loaded" line, and the filter's running chains changed are the owner's live
// change, whatever the kept answer says and also with none (second fix
// round). Only a read that finds the rules not loaded reads the VPN rules
// guard's state (alpha.165) and keeps the latest beside "not loaded" (the
// time it was first seen stays). Read only on the host; one compare-and-set
// write here.
func (p *Panel) noteVPNForwardFilterRead(ctx context.Context, status transport.VPNStatusResponse) {
	raw := p.setting(ctx, settingVPNForwardFilter)
	kept := vpnForwardFilterKept(raw)
	now := time.Now().UTC().Format(time.RFC3339)
	fileHoldsLine := status.ForwardFilterConfig == transport.VPNForwardFilterSeen
	unloaded := fileHoldsLine && status.ForwardFilter == transport.VPNForwardFilterNotSeen
	guard := ""
	if unloaded && !(vpnForwardFilterLineStands(raw) && vpnForwardFilterInPlace(status)) {
		guard = vpnRulesGuardRead(p, ctx)
	}
	var next transport.VPNForwardFilterResponse
	switch {
	case vpnForwardFilterLineStands(raw) && vpnForwardFilterInPlace(status):
		next = transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterFiltered, Part: "seen", CheckedAt: now}
	case unloaded && kept.State != transport.VPNForwardFilterUnloaded:
		next = transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterUnloaded, Part: "read", CheckedAt: now,
			Guard: guard}
	case unloaded && kept.Guard != guard:
		next = kept
		next.Guard = guard
	case fileHoldsLine && status.ForwardFilter == transport.VPNForwardFilterChanged &&
		!(kept.State == transport.VPNForwardFilterOwnerChanged && kept.Part == "live"):
		next = transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterOwnerChanged, Part: "live", CheckedAt: now}
	default:
		return
	}
	if _, err := p.swapVPNForwardFilter(ctx, raw, next); err != nil {
		log.Printf("vpn forward filter: the answer was not kept: %v", err)
	}
}

// vpnForwardFilterProblems turns the kept answer into Problems now. Subject
// is the exact line that holds the filter (empty when it could not be
// known), Reason which part the line is about (the screen words it), Name a
// technical detail for the administrator (the Agent's words, or the command
// that shows the table).
func vpnForwardFilterProblems(raw string) []monitoringProblem {
	if raw == "" {
		return nil
	}
	var answer transport.VPNForwardFilterResponse
	if err := json.Unmarshal([]byte(raw), &answer); err != nil {
		return nil
	}
	line := monitoringProblem{Severity: "warning", Subject: answer.Line, Reason: answer.Part, ObservedAt: answer.CheckedAt,
		Action: monitoringProblemAction{Kind: "open", To: "/vpn"}}
	switch {
	case answer.State == transport.VPNForwardFilterOwnerChanged && answer.Part == "removed":
		line.Kind, line.Actor = "vpn_forward_removed", "server_owner"
	case answer.State == transport.VPNForwardFilterOwnerChanged:
		line.Kind, line.Actor = "vpn_forward_owner_changed", "server_owner"
		if answer.Part == "table" || answer.Part == "live" {
			line.Name = "nft list table inet celikpanel_vpn"
		}
	case answer.State == transport.VPNForwardFilterFailed:
		line.Kind, line.Actor, line.Name = "vpn_forward_failed", "administrator", answer.Detail
	case answer.State == transport.VPNForwardFilterUnloaded:
		line.Kind, line.Actor, line.Subject = "vpn_forward_unloaded", "administrator", ""
		// alpha.165: the words follow the VPN rules guard's state of the
		// latest read (guard_<state>); none, or one this Panel does not
		// know, makes no claim about a guard.
		for _, state := range transport.VPNRulesGuardStates() {
			if answer.Guard == state {
				line.Name = "guard_" + state
			}
		}
	case answer.State == transport.VPNForwardFilterUnknown:
		line.Kind, line.Actor = "vpn_forward_unknown", "administrator"
		if answer.Part == "record" {
			// The Agent's words name its record's file (second fix round).
			line.Name = answer.Detail
		}
	default:
		return nil
	}
	line.Key = line.Kind
	return []monitoringProblem{line}
}

// vpnForwardFilterPageState is what the VPN page may say of the filter:
// "on" only when both facts hold now; anything else says nothing about
// reach to a customer (the administrator has the Problems now line).
func vpnForwardFilterPageState(status transport.VPNStatusResponse) string {
	if vpnForwardFilterInPlace(status) {
		return transport.VPNForwardFilterSeen
	}
	return transport.VPNForwardFilterNotSeen
}
