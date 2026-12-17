package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Beta lab A.9 (17 December 2026): the first save of file access took the
// package's vsftpd over (ftp_config package -> managed) and the card read FTP
// active, but the firewall kept 21 and the passive range closed until the
// administrator pressed Components -> vsftpd install. The take-over now runs
// the Components install's firewall synchronisation, once, in the same save;
// its failure is said on the card. An owner's own configuration opens
// nothing.
func TestTakingThePackagesFTPServerOverOpensItsPorts(t *testing.T) {
	for _, test := range []struct {
		name          string
		before, after string
		syncErr       error
		syncs         int
		warning       bool
	}{
		{"the package's file is taken over", transport.FileAccessFilePackage, transport.FileAccessFileManaged, nil, 1, false},
		{"the take-over's firewall fails", transport.FileAccessFilePackage, transport.FileAccessFileManaged, errors.New("agent unreachable"), 1, true},
		{"the owner's own file", transport.FileAccessFileOwner, transport.FileAccessFileOwner, nil, 0, false},
		{"already CelikPanel's", transport.FileAccessFileManaged, transport.FileAccessFileManaged, nil, 0, false},
		{"the take-over was put back", transport.FileAccessFilePackage, transport.FileAccessFilePackage, nil, 0, false},
		{"no FTP server", transport.FileAccessFileAbsent, transport.FileAccessFileAbsent, nil, 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			agent := &fileAccessPanelAgent{
				capabilities: []string{transport.AgentCapabilityFileAccessV1},
				ftpConfig:    test.before,
				answer: transport.ApplyFileAccessResponse{Applied: true, State: transport.FileAccessStateResponse{
					Account: transport.FileAccessAccount{Enabled: true},
					Server:  transport.FileAccessServer{FTPConfig: test.after},
				}},
			}
			panel := newFileAccessPanel(t, agent)
			syncs := 0
			old := fileAccessFirewallSync
			t.Cleanup(func() { fileAccessFirewallSync = old })
			fileAccessFirewallSync = func(p *Panel, ctx context.Context) error {
				if p != panel {
					t.Error("another panel was synchronised")
				}
				syncs++
				return test.syncErr
			}
			response := fileAccessRequest(panel, http.MethodPut, 7103, false, `{"enabled":true,"ssh":false,"password":"Correct horse battery"}`)
			if response.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
			var answer struct {
				Warnings []string `json:"warnings"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &answer); err != nil {
				t.Fatal(err)
			}
			if syncs != test.syncs {
				t.Fatalf("firewall synchronisations %d, want %d", syncs, test.syncs)
			}
			if got := slices.Contains(answer.Warnings, transport.FileAccessWarnFTPFirewallClosed); got != test.warning {
				t.Fatalf("warning %v, want %v: %v", got, test.warning, answer.Warnings)
			}
			// A review sends nothing and synchronises nothing.
			syncs = 0
			if preview := fileAccessRequest(panel, http.MethodPost, 7103, true, `{"enabled":true,"ssh":false}`); preview.Code != http.StatusOK || syncs != 0 {
				t.Fatalf("review = %d, synchronisations %d", preview.Code, syncs)
			}
		})
	}
}

// The take-over's synchronisation is the Components install's own
// (syncFirewall): with vsftpd installed it applies the catalogue's one list
// of FTP ports, 21 and the passive range; a firewall that is off is not
// turned on.
func TestTheTakeOverAppliesTheCataloguesFTPPorts(t *testing.T) {
	agent := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: true, EngineAvailable: true}, installed: []string{"nginx", "vsftpd"}}
	panel := &Panel{}
	attachFirewallSyncTestAgent(t, panel, agent)
	if err := fileAccessFirewallSync(panel, context.Background()); err != nil {
		t.Fatal(err)
	}
	agent.mu.Lock()
	requests := append([]FirewallSyncApplyRequest(nil), agent.applyRequests...)
	agent.mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("applies %d", len(requests))
	}
	vsftpd := core.GetManagedServiceByID("vsftpd")
	for _, port := range vsftpd.FirewallPorts {
		if !slices.Contains(requests[0].TCPPorts, port.Port) {
			t.Fatalf("FTP port %d not applied: %v", port.Port, requests[0].TCPPorts)
		}
	}
	if !slices.Contains(requests[0].TCPPorts, 21) || !slices.Contains(requests[0].TCPPorts, 40049) {
		t.Fatalf("tcp %v", requests[0].TCPPorts)
	}

	off := &firewallSyncTestAgent{status: FirewallStatusResp{Enabled: false, EngineAvailable: true}, installed: []string{"vsftpd"}}
	quiet := &Panel{}
	attachFirewallSyncTestAgent(t, quiet, off)
	if err := fileAccessFirewallSync(quiet, context.Background()); err != nil {
		t.Fatal(err)
	}
	off.mu.Lock()
	defer off.mu.Unlock()
	if off.applyCalls != 0 {
		t.Fatalf("a firewall that is off was applied %d times", off.applyCalls)
	}
}
