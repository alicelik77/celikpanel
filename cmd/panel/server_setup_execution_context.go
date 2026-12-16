package main

import (
	"context"
	"log"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Execution context is presentation only. It is derived from the accepted plan
// without rewriting the durable execution or probing the host during polling.
// Sunum bilgisi kabul edilen plandan gelir; sorgu kayit yazmaz ve sunucuyu taramaz.
type serverSetupExecutionContext struct {
	InfrastructureDNS    *serverSetupInfrastructureDNSPlan `json:"infrastructure_dns,omitempty"`
	AccessDNSIP          string                            `json:"access_dns_ip,omitempty"`
	DNSMode              string                            `json:"dns_mode"`
	DNSRole              string                            `json:"dns_role"`
	DNSEngine            string                            `json:"dns_engine"`
	LocalNameserver      string                            `json:"local_nameserver"`
	LocalIP              string                            `json:"local_ip"`
	PeerNameserver       string                            `json:"peer_nameserver"`
	PeerIP               string                            `json:"peer_ip"`
	PanelDomain          string                            `json:"panel_domain"`
	MailHostname         string                            `json:"mail_hostname"`
	DNSHostingManagement string                            `json:"dns_hosting_management"`
	// DNSTopology and SecondNameserver are additive (Bag 1): "standalone" when
	// one server keeps its own DNS. Then there is no peer, and the second
	// nameserver name (ns2) also points to this server, so the screen chooses
	// one-server sentences and names both names, never an empty peer.
	// Tek sunucu kendi DNS'ini tutar: es yok, ikinci ad da bu sunucuyu gosterir.
	DNSTopology      string `json:"dns_topology,omitempty"`
	SecondNameserver string `json:"second_nameserver,omitempty"`
	// DNSPublisherHost is additive (alpha.114 lab E1/E8): the main DNS
	// server's panel name this server publishes its domains' records to,
	// so a wait for it names it.
	DNSPublisherHost string `json:"dns_publisher_host,omitempty"`
	// PeerHostRecord is additive (2026-10-16): on a DNS secondary whose
	// public DNS check waits, whether this server can ask the primary for the
	// record over the authorized DNS connection and what that request got.
	// Ikincilde bekleyen genel DNS kontrolu icin birincilden istenen kayit.
	PeerHostRecord *serverSetupPeerHostRecordContext `json:"peer_host_record,omitempty"`
}

type serverSetupOperationResponse struct {
	*serverSetupExecution
	Context *serverSetupExecutionContext `json:"context,omitempty"`
	// Superseded is additive and presentation only (set18 D1, 2026-10-16):
	// the run succeeded and belongs to a completed setup that is now being
	// extended, so it is not the current operation (serverSetupRunSuperseded).
	// Genisletilen tamamlanmis kurulumun calismasi; guncel islem degildir.
	Superseded bool `json:"superseded,omitempty"`
}

func (p *Panel) serverSetupOperationResponse(ctx context.Context, execution *serverSetupExecution) *serverSetupOperationResponse {
	if execution == nil {
		return nil
	}
	response := &serverSetupOperationResponse{serverSetupExecution: execution}
	plan, err := p.loadServerSetupPlan(ctx, execution.PlanID)
	if err == nil {
		err = validateServerSetupExecution(plan, *execution)
	}
	if err != nil {
		// The existing operation remains available when optional context cannot
		// be proven. Never substitute an editable or unrelated plan.
		// Istege bagli bilgi kanitlanamazsa islem korunur; duzenlenebilir
		// veya ilgisiz plan yerine kullanilmaz.
		log.Printf("server setup progress context unavailable: %v", err)
		return response
	}
	draft := plan.Draft
	response.Context = &serverSetupExecutionContext{
		DNSMode:           draft.DNSMode,
		InfrastructureDNS: plan.InfrastructureDNS,
		AccessDNSIP:       plan.ServerIP,
		PanelDomain:       draft.PanelDomain,
		MailHostname:      draft.MailHostname,
	}
	if draft.DNSMode == setupDNSModeLocal {
		response.Context.DNSRole = draft.DNSRole
		response.Context.DNSEngine = draft.DNSEngine
		response.Context.LocalNameserver = draft.NS1
		if draft.DNSRole == "secondary" {
			response.Context.LocalNameserver = draft.NS2
		}
		response.Context.LocalIP = draft.LocalIP
		response.Context.PeerNameserver = draft.PeerNS
		response.Context.PeerIP = draft.PeerIP
		if serverSetupStandaloneDNS(draft) {
			response.Context.DNSTopology = transport.DNSTopologyStandalone
			response.Context.SecondNameserver = draft.NS2
			response.Context.PeerNameserver, response.Context.PeerIP = "", ""
		}
		if draft.DNSPublisherEndpoint != "" {
			response.Context.DNSPublisherHost = serverSetupPublisherHost(draft.DNSPublisherEndpoint)
		}
		if serverSetupManualSecondaryHosting(draft) {
			response.Context.DNSHostingManagement = "manual"
		} else if serverSetupSecondaryHosting(draft) {
			// Empty in legacy plans means the original panel connector flow.
			// Eski plandaki bos alan ilk panel baglanti akisini belirtir.
			response.Context.DNSHostingManagement = "panel"
		}
	}
	for _, step := range execution.Steps {
		if step.Kind == "access_dns" && step.Status == "running" {
			response.Context.PeerHostRecord = p.serverSetupPeerHostRecordContextFor(ctx, plan, step)
			break
		}
	}
	// External/existing DNS drafts do not prove a local address or DNS role.
	// Harici/mevcut DNS taslagi yerel adres veya DNS rolunu kanitlamaz.
	return response
}
