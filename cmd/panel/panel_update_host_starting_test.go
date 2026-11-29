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
	"strings"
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
		{"the boot's ordering cycle (the lab)", starting + "; " + transport.HostBootCycleMarker + " cloud-init-network.service", panelUpdateReasonHostBootCycle, "sudo systemctl start -- cloud-init-network.service"},
		{"two deleted jobs", starting + "; " + transport.HostBootCycleMarker + " cloud-init.service systemd-networkd.service", panelUpdateReasonHostBootCycle, "sudo systemctl start -- cloud-init.service systemd-networkd.service"},
		{"still starting, no cycle seen", starting, "", ""},
		{"a unit name that is not safe", starting + "; " + transport.HostBootCycleMarker + " $(reboot).service", "", ""},
		// Fix round (review finding 7): a name that would be read as an option.
		{"a unit name that starts with a dash", starting + "; " + transport.HostBootCycleMarker + " -x.service", "", ""},
		{"one more such name after a good one (nothing is named)", starting + "; " + transport.HostBootCycleMarker + " cloud-init.service -x.service", "", ""},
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
			if recorder.Code != http.StatusServiceUnavailable || body.Code != panelUpdateHostStartingCode || body.Reason != c.reason || body.Vars["command"] != c.command {
				t.Fatalf("%d %s", recorder.Code, recorder.Body.String())
			}
			// Second fix round (review finding 3): a boot whose dropped start
			// is the filter's own service or timer ends by itself, so the
			// words never say it cannot end.
			if c.reason != "" && (strings.Contains(body.Error, "cannot end") ||
				!strings.Contains(body.Error, "until the server has finished starting") ||
				!strings.Contains(body.Error, "If it has not finished by itself within a few minutes, the server's administrator runs "+c.command)) {
				t.Fatalf("the words: %s", body.Error)
			}
			if agent.checkCalls != 0 || agent.startCalls != 0 {
				t.Fatalf("the Agent was asked to check (%d) or start (%d)", agent.checkCalls, agent.startCalls)
			}
		})
	}
	// Any other refusal of the host keeps the earlier answer (fix round,
	// review finding 3: also every other "systemd is not ready" refusal -
	// stopping, maintenance, and the refused /run/systemd/private, a tamper
	// signal - even when a boot cycle marker follows it).
	for _, other := range []string{
		"detect host platform: read /etc/os-release: no such file or directory",
		`detect host platform: systemd is not ready: systemd state "stopping" exited with status 1; ` + transport.HostBootCycleMarker + " cloud-init-network.service",
		`detect host platform: systemd is not ready: systemd state "maintenance" exited with status 1`,
		"detect host platform: systemd is not ready: /run/systemd/private must have exactly one hard link",
	} {
		panel, agent := startingHostPanel(t, other)
		recorder := httptest.NewRecorder()
		panel.handlePanelUpdateCheck(recorder, systemUpdateRequest(http.MethodGet, panelUpdateCheckPath, "", roleAdmin))
		var body map[string]any
		_ = json.Unmarshal(recorder.Body.Bytes(), &body)
		if recorder.Code != http.StatusServiceUnavailable || body["code"] != "PANEL_UPDATE_UNAVAILABLE" || body["reason"] != nil || body["vars"] != nil {
			t.Fatalf("another refusal (%s): %d %s", other, recorder.Code, recorder.Body.String())
		}
		if agent.checkCalls != 0 || agent.startCalls != 0 {
			t.Fatalf("the Agent was asked to check (%d) or start (%d)", agent.checkCalls, agent.startCalls)
		}
	}
}
