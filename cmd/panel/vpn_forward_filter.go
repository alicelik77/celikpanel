package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The VPN's forward filter on a server that already runs the VPN (8 December
// 2026; the Agent's cmd/agent/vpn_forward_filter.go, docs/VPN.md). A packet
// that arrives on the VPN interface is forwarded only to a public address of
// another machine. A new setup writes the filter with the configuration; a
// server set up by an earlier release gets it from ONE step after the
// Panel's start, the side doors' pattern:
//
//   - it waits a few minutes after the start, then for a quiet server, and
//     takes the background mutation lease (no setup run, no operation, no
//     Agent job); the step is its own job (vpn_forward_filter);
//   - the Agent adds the chain to the running table without taking the
//     interface down, then the line to the configuration; what is not
//     exactly what CelikPanel wrote is left alone and answered owner_changed;
//   - the answer is kept in panel_settings (vpn_forward_filter_v1); an owner
//     change or a failure is a Problems now line for the administrator, with
//     the exact line; the next start runs the step again (a repeat changes
//     nothing), and while a line stands the VPN's state is read (only) every
//     hour and the line leaves once the filter is seen (also when the VPN
//     page reads it).
//
// VPN'in yönlendirme süzgeci: VPN'i zaten çalışan sunucuya başlangıçtan sonra
// bir kez, kendi işinde getirilir; sahibin değiştirdiği yapılandırmaya
// dokunulmaz, Şu anki sorunlar'da tam satırıyla gösterilir.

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
	// the running table holds the filter.
	vpnForwardFilterStatus = func(p *Panel, ctx context.Context) (transport.VPNStatusResponse, error) {
		var status transport.VPNStatusResponse
		if p == nil || p.agentClient == nil {
			return status, errors.New("the agent is not connected")
		}
		err := p.callAgentContext(ctx, "Agent.VPNStatus", &transport.Empty{}, &status)
		return status, err
	}
)

// startVPNForwardFilter runs the step once after the start, in the
// background, then reads the VPN's state every hour while a line stands.
func (p *Panel) startVPNForwardFilter() {
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("vpn forward filter: the step stopped (%v); it runs again at the next start", recovered)
			}
		}()
		vpnForwardFilterSleep(vpnForwardFilterFirstWait)
		done := false
		for attempt := 0; attempt < vpnForwardFilterAttempts && !done; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), agentRPCMutationTimeout+2*time.Minute)
			done = p.vpnForwardFilterOnce(ctx)
			cancel()
			if !done {
				vpnForwardFilterSleep(vpnForwardFilterRetry)
			}
		}
		if !done {
			log.Printf("vpn forward filter: the step could not run (the server stayed busy or the Agent did not answer); it runs again at the next start")
		}
		for vpnForwardFilterLineStands(p.setting(context.Background(), settingVPNForwardFilter)) {
			vpnForwardFilterSleep(vpnForwardFilterReadEvery)
			ctx, cancel := context.WithTimeout(context.Background(), agentRPCQuickReadTimeout+10*time.Second)
			if status, err := vpnForwardFilterStatus(p, ctx); err == nil {
				p.noteVPNForwardFilterSeen(ctx, status.ForwardFilter)
			}
			cancel()
		}
	}()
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
			// An Agent older than this Panel: nothing to do until it is updated.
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
		log.Printf("vpn forward filter: the VPN's %s is not what CelikPanel wrote, so nothing was changed (Problems now names the line to add)", answer.Part)
	case transport.VPNForwardFilterFailed:
		log.Printf("vpn forward filter: not finished (%s: %s); the VPN keeps running as it was and the next start tries again", answer.Part, answer.Detail)
	}
	return true
}

// recordVPNForwardFilter keeps the step's answer.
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

// vpnForwardFilterLineStands: the kept answer makes a Problems now line.
func vpnForwardFilterLineStands(raw string) bool {
	return len(vpnForwardFilterProblems(raw)) > 0
}

// noteVPNForwardFilterSeen ends a standing line once a read sees the filter
// in the running table (whoever put it there).
func (p *Panel) noteVPNForwardFilterSeen(ctx context.Context, observed string) {
	if observed != transport.VPNForwardFilterSeen {
		return
	}
	raw := p.setting(ctx, settingVPNForwardFilter)
	if !vpnForwardFilterLineStands(raw) {
		return
	}
	p.recordVPNForwardFilter(ctx, transport.VPNForwardFilterResponse{State: transport.VPNForwardFilterFiltered,
		Part: "seen", CheckedAt: time.Now().UTC().Format(time.RFC3339)})
}

// vpnForwardFilterProblems turns the kept answer into Problems now: Subject
// is the exact line that holds the filter, Name what was found changed (the
// configuration file or the running table) or why the step did not finish.
func vpnForwardFilterProblems(raw string) []monitoringProblem {
	if raw == "" {
		return nil
	}
	var answer transport.VPNForwardFilterResponse
	if err := json.Unmarshal([]byte(raw), &answer); err != nil {
		return nil
	}
	line := monitoringProblem{Severity: "warning", Subject: answer.Line, ObservedAt: answer.CheckedAt,
		Action: monitoringProblemAction{Kind: "open", To: "/vpn"}}
	switch answer.State {
	case transport.VPNForwardFilterOwnerChanged:
		line.Kind, line.Actor, line.Name = "vpn_forward_owner_changed", "server_owner", "/etc/wireguard/wg0.conf"
		if answer.Part == "table" {
			line.Name = "nft list table inet celikpanel_vpn"
		}
	case transport.VPNForwardFilterFailed:
		line.Kind, line.Actor, line.Name = "vpn_forward_failed", "administrator", answer.Detail
	default:
		return nil
	}
	line.Key = line.Kind
	return []monitoringProblem{line}
}
