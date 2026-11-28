package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"path/filepath"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// alpha.151 (boot ordering): the update check on a server that has not
// finished starting says so - and, when the Agent names start jobs systemd
// deleted to break an ordering cycle at this boot, the one command that lets
// the boot finish - instead of "signed-update trust is unavailable".

// startingHostAgent is the update test Agent whose host identity is refused
// with the Agent's own words.
type startingHostAgent struct {
	*systemUpdateTestAgent
	hostErr string
}

func (a *startingHostAgent) HostPlatform(_ *transport.Empty, _ *transport.HostPlatformResponse) error {
	return errors.New(a.hostErr)
}

func startingHostPanel(t *testing.T, hostErr string) (*Panel, *systemUpdateTestAgent) {
	t.Helper()
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	agent := &startingHostAgent{systemUpdateTestAgent: newSystemUpdateTestAgent(), hostErr: hostErr}
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", agent); err != nil {
		t.Fatal(err)
	}
	connector := func(ctx context.Context) (*rpc.Client, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		serverConn, clientConn := net.Pipe()
		go server.ServeConn(serverConn)
		return rpc.NewClient(clientConn), nil
	}
	client, err := connector(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &Panel{db: database, agentClient: transport.NewReconnectingClientWithContextConnector(client, connector)}, agent.systemUpdateTestAgent
}

func TestTheUpdateCheckSaysTheServerHasNotFinishedStarting(t *testing.T) {
	withSystemUpdateBuild(t)
	const starting = `detect host platform: systemd is not ready: systemd state "starting" exited with status 1`
	for _, c := range []struct {
		name, hostErr, reason, command string
	}{
		{"the boot's ordering cycle (the lab)", starting + "; " + transport.HostBootCycleMarker + " cloud-init-network.service", panelUpdateReasonHostBootCycle, "sudo systemctl start cloud-init-network.service"},
		{"two deleted jobs", starting + "; " + transport.HostBootCycleMarker + " cloud-init.service systemd-networkd.service", panelUpdateReasonHostBootCycle, "sudo systemctl start cloud-init.service systemd-networkd.service"},
		{"still starting, no cycle seen", starting, panelUpdateReasonHostStarting, ""},
		{"a unit name that is not safe", starting + "; " + transport.HostBootCycleMarker + " $(reboot).service", panelUpdateReasonHostStarting, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			panel, agent := startingHostPanel(t, c.hostErr)
			recorder := httptest.NewRecorder()
			panel.handlePanelUpdateCheck(recorder, systemUpdateRequest(http.MethodGet, panelUpdateCheckPath, "", roleAdmin))
			var body struct {
				Error, Code, Reason string
				Vars                map[string]string
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if recorder.Code != http.StatusServiceUnavailable || body.Code != "PANEL_UPDATE_UNAVAILABLE" || body.Reason != c.reason || body.Vars["command"] != c.command {
				t.Fatalf("%d %s", recorder.Code, recorder.Body.String())
			}
			if agent.checkCalls != 0 || agent.startCalls != 0 {
				t.Fatalf("the Agent was asked to check (%d) or start (%d)", agent.checkCalls, agent.startCalls)
			}
		})
	}
	// Any other refusal of the host keeps the earlier answer.
	panel, _ := startingHostPanel(t, "detect host platform: read /etc/os-release: no such file or directory")
	recorder := httptest.NewRecorder()
	panel.handlePanelUpdateCheck(recorder, systemUpdateRequest(http.MethodGet, panelUpdateCheckPath, "", roleAdmin))
	var body map[string]any
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	if recorder.Code != http.StatusServiceUnavailable || body["code"] != "PANEL_UPDATE_UNAVAILABLE" || body["reason"] != nil {
		t.Fatalf("another refusal: %d %s", recorder.Code, recorder.Body.String())
	}
}
