package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

func (a *serviceOperationTestAgent) WireMailFilters(_ *transport.ServiceMutationRequest, out *transport.WireMailFiltersResponse) error {
	a.wireMailCalls.Add(1)
	out.Error = a.wireMailError
	out.Wired = out.Error == ""
	return nil
}

func (a *serviceOperationTestAgent) MailFilterWiringState(_ *transport.Empty, out *transport.MailFilterWiringStateResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	out.MailServerInstalled = a.installed["postfix"]
	return nil
}

func stubMailVirusScan(t *testing.T, read func() (transport.MailVirusScanState, error)) {
	t.Helper()
	keepRead, keepLicensed, keepMemory := readMailVirusScan, webmailAutoLicensed, hostMemoryMB
	t.Cleanup(func() {
		readMailVirusScan, webmailAutoLicensed, hostMemoryMB = keepRead, keepLicensed, keepMemory
		mailVirusProblemReading = mailVirusProblemCache{}
	})
	mailVirusProblemReading = mailVirusProblemCache{}
	readMailVirusScan = func(*Panel, context.Context) (transport.MailVirusScanState, error) { return read() }
	webmailAutoLicensed = func(*Panel, context.Context) bool { return true }
}

func bridgeMissing() transport.MailVirusScanState {
	return transport.MailVirusScanState{MailServer: true, State: transport.MailVirusBridgeMissing, Component: "clamav", Program: "ClamAV",
		ProgramRunning: true, MissingPackages: []string{"clamav-milter"}}
}

func TestInstallingAnAntivirusConnectsItToMail(t *testing.T) {
	install := func(t *testing.T, wire string) (serviceOperationTestFixture, *serviceOperationFailure) {
		f := newServiceOperationTestFixture(t)
		seedInstalledServices(f.agent, "postfix", "dovecot")
		f.agent.wireMailError, f.agent.installUnit = wire, "clamav-daemon"
		_, failure := f.panel.runServiceInstall(serviceOperationBoundContext(), serviceInstallRequest{ServiceID: "clamav"}, func(string) error { return nil })
		return f, failure
	}
	f, failure := install(t, "")
	if failure != nil || f.agent.wireMailCalls.Load() != 1 {
		t.Fatalf("install: %+v, wired %d times", failure, f.agent.wireMailCalls.Load())
	}
	alone := newServiceOperationTestFixture(t)
	alone.agent.installUnit = "clamav-daemon"
	if _, failure := alone.panel.runServiceInstall(serviceOperationBoundContext(), serviceInstallRequest{ServiceID: "clamav"}, func(string) error { return nil }); failure != nil || alone.agent.wireMailCalls.Load() != 0 {
		t.Fatalf("without a mail server: %+v, wired %d times", failure, alone.agent.wireMailCalls.Load())
	}
	// A connection that failed is the operation's failure: the owner pressed
	// Connect and reads why.
	if _, failure = install(t, "the bridge did not start"); failure == nil {
		t.Fatal("a failed connection was reported as a finished install")
	}
}

func TestThePanelConnectsMailToClamAVOnlyWhenOnePackageIsMissing(t *testing.T) {
	for name, test := range map[string]struct {
		state    transport.MailVirusScanState
		err      error
		licensed bool
		settled  bool
		installs int32
	}{
		"mail and ClamAV without the bridge": {state: bridgeMissing(), licensed: true, settled: true, installs: 1},
		"mail without an antivirus":          {state: transport.MailVirusScanState{MailServer: true, State: transport.MailVirusNoAntivirus}, licensed: true, settled: true},
		"already scanning":                   {state: transport.MailVirusScanState{MailServer: true, State: transport.MailVirusScanning}, licensed: true, settled: true},
		"the owner's own lists":              {state: transport.MailVirusScanState{MailServer: true, State: transport.MailVirusOwner}, licensed: true, settled: true},
		"ClamAV was stopped by its owner": {state: func() transport.MailVirusScanState {
			state := bridgeMissing()
			state.ProgramRunning = false
			return state
		}(), licensed: true, settled: true},
		"another package is missing too": {state: func() transport.MailVirusScanState {
			state := bridgeMissing()
			state.MissingPackages = append(state.MissingPackages, "other")
			return state
		}(), licensed: true, settled: true},
		"not readable yet": {err: errors.New("the server is starting"), licensed: true},
		"no licence":       {state: bridgeMissing(), settled: true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newServiceOperationTestFixture(t)
			seedInstalledServices(f.agent, "postfix", "dovecot", "clamav")
			f.agent.installUnit = "clamav-daemon"
			stubMailVirusScan(t, func() (transport.MailVirusScanState, error) { return test.state, test.err })
			webmailAutoLicensed = func(*Panel, context.Context) bool { return test.licensed }
			if settled := f.panel.connectMailVirusScan(context.Background()); settled != test.settled {
				t.Fatalf("settled: %v", settled)
			}
			var rows int
			if err := f.database.GetDB().QueryRow(`SELECT COUNT(*) FROM service_operations WHERE kind=? AND service_id='clamav'`, serviceOperationKindInstall).Scan(&rows); err != nil || rows != int(test.installs) {
				t.Fatalf("operations: %d %v", rows, err)
			}
			if test.installs == 0 {
				return
			}
			var id string
			if err := f.database.GetDB().QueryRow(`SELECT id FROM service_operations`).Scan(&id); err != nil {
				t.Fatal(err)
			}
			waitForServiceOperation(t, f.panel, f.userID, id, serviceOperationSucceeded)
			if f.agent.installCalls.Load() != 1 || f.agent.wireMailCalls.Load() != 1 {
				t.Fatalf("installs %d, wired %d", f.agent.installCalls.Load(), f.agent.wireMailCalls.Load())
			}
			// A signature updater the owner switched off stays off, also when
			// the panel is restarted in the middle and resumes this install.
			var data string
			if err := f.database.GetDB().QueryRow(`SELECT operation_data FROM service_operations`).Scan(&data); err != nil {
				t.Fatal(err)
			}
			resumed := serviceInstallRequest{ServiceID: "clamav"}
			restoreServiceInstallChoices(&resumed, data)
			if !f.agent.installRequests[0].LeaveHelpersOff || !resumed.LeaveHelpersOff {
				t.Fatalf("sent %v, resumed %v", f.agent.installRequests[0].LeaveHelpersOff, resumed.LeaveHelpersOff)
			}
		})
	}
}

func TestThePanelDoesNotConnectMailWhileTheServerIsBusy(t *testing.T) {
	f := newServiceOperationTestFixture(t)
	stubMailVirusScan(t, func() (transport.MailVirusScanState, error) { return bridgeMissing(), nil })
	f.panel.serviceMutationMu.Lock()
	settled := f.panel.connectMailVirusScan(context.Background())
	f.panel.serviceMutationMu.Unlock()
	if settled || f.agent.installCalls.Load() != 0 {
		t.Fatalf("busy: settled %v, installs %d", settled, f.agent.installCalls.Load())
	}
}

func TestMailVirusProblems(t *testing.T) {
	postfix := []serviceObservation{{ID: "postfix", IsInstalled: true}}
	var state transport.MailVirusScanState
	var failure error
	stubMailVirusScan(t, func() (transport.MailVirusScanState, error) { return state, failure })
	hostMemoryMB = func() int { return 7900 }
	keep := startMailVirusRead
	t.Cleanup(func() { startMailVirusRead = keep })
	startMailVirusRead = func(run func()) {
		var done sync.WaitGroup
		done.Add(1)
		go func() { defer done.Done(); run() }()
		t.Cleanup(done.Wait)
	}
	p := &Panel{}
	read := func(alerts bool) ([]monitoringProblem, *monitoringUnknown) {
		t.Helper()
		mailVirusProblemReading.forget()
		p.mailVirusProblems(postfix, time.Now(), alerts)
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
			mailVirusProblemReading.mu.Lock()
			busy := mailVirusProblemReading.refreshing
			mailVirusProblemReading.mu.Unlock()
			if !busy {
				return p.mailVirusProblems(postfix, time.Now(), alerts)
			}
			if time.Now().After(deadline) {
				t.Fatal("the reading did not end")
			}
		}
	}
	if problems, unknown := p.mailVirusProblems([]serviceObservation{{ID: "nginx", IsInstalled: true}}, time.Now(), false); problems != nil || unknown != nil {
		t.Fatalf("without a mail server: %+v %+v", problems, unknown)
	}
	for _, test := range []struct {
		state, reason, name string
		inAlerts            bool
	}{
		{transport.MailVirusBridgeMissing, "", "bridge_missing", true},
		{transport.MailVirusNotConnected, "", "not_connected", true},
		{transport.MailVirusStopped, transport.MailVirusReasonSilent, "silent", true},
		{transport.MailVirusNoAntivirus, "", "no_antivirus", false},
		{transport.MailVirusSwitchedOff, "", "switched_off", false},
		{transport.MailVirusStopped, "", "", false},
		{transport.MailVirusStopped, transport.MailVirusReasonMemory, "", false},
		{transport.MailVirusOwner, "", "", false},
		{transport.MailVirusSignatures, "", "", false},
		{transport.MailVirusStarting, "", "", false},
		{transport.MailVirusScanning, "", "", false},
	} {
		state, failure = transport.MailVirusScanState{MailServer: true, State: test.state, Reason: test.reason}, nil
		for _, alerts := range []bool{false, true} {
			problems, unknown := read(alerts)
			want := test.name != "" && (!alerts || test.inAlerts)
			if unknown != nil || (len(problems) == 1) != want {
				t.Fatalf("%s/%s alerts=%v: %+v %+v", test.state, test.reason, alerts, problems, unknown)
			}
			if want && (problems[0].Name != test.name || problems[0].Action.To != "/components/postfix" || problems[0].Kind != "mail_virus_scan") {
				t.Fatalf("%s: %+v", test.state, problems[0])
			}
		}
	}
	// Where the panel itself advises against one, its absence is no problem.
	hostMemoryMB = func() int { return 1900 }
	state = transport.MailVirusScanState{MailServer: true, State: transport.MailVirusNoAntivirus}
	if problems, _ := read(false); problems != nil {
		t.Fatalf("no antivirus on a small server: %+v", problems)
	}
	// Unreadable is not the same as scanned, and keeps the last known line.
	state = transport.MailVirusScanState{MailServer: true, State: transport.MailVirusNotConnected}
	read(false)
	failure = errors.New("no answer")
	if problems, unknown := read(false); len(problems) != 1 || unknown == nil || unknown.Reason != "unreadable" {
		t.Fatalf("unreadable: %+v %+v", problems, unknown)
	}
	if problemSource["mail_virus_scan"] != "mail_virus" || problemKindOrder["mail_virus_scan"] == 0 {
		t.Fatal("the kind has no source or place")
	}
}

func TestTheMailVirusScanAnswerSaysWhetherMemoryIsLow(t *testing.T) {
	stubMailVirusScan(t, func() (transport.MailVirusScanState, error) {
		return transport.MailVirusScanState{MailServer: true, State: transport.MailVirusNoAntivirus, ScanLimitBytes: 25 << 20}, nil
	})
	for memory, low := range map[int]bool{0: false, 1900: true, 3499: true, 3500: false, 7900: false} {
		hostMemoryMB = func() int { return memory }
		w := httptest.NewRecorder()
		(&Panel{}).handleMailVirusScan(w, httptest.NewRequest(http.MethodGet, mailVirusScanPath, nil))
		var answer struct {
			State     string `json:"state"`
			MemoryMB  int    `json:"memory_mb"`
			MemoryLow bool   `json:"memory_low"`
			Limit     int64  `json:"scan_limit_bytes"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil || answer.State != "no_antivirus" || answer.MemoryMB != memory || answer.MemoryLow != low || answer.Limit != 25<<20 {
			t.Fatalf("%d MB: %s %v", memory, w.Body.String(), err)
		}
	}
	w := httptest.NewRecorder()
	(&Panel{}).handleMailVirusScan(w, httptest.NewRequest(http.MethodPost, mailVirusScanPath, nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", w.Code)
	}
}

func TestSetupChoosesTheAntivirusWhereTheMemoryIsEnough(t *testing.T) {
	host := core.ManagedServiceHostProfile{PackageFamily: "apt", DistroFamily: "debian", ServiceManager: "systemd", DistroID: "ubuntu", VersionID: "26.04", Architecture: "amd64"}
	catalog := func(memory int, installed ...string) serverSetupComponentCatalog {
		return buildServerSetupComponentCatalogFrom(serverSetupCatalogInputs{Host: host, InventoryReady: true, InstalledIDs: installed, DNSState: &dnsEngineDBState{}, MemoryMB: memory})
	}
	row := func(c serverSetupComponentCatalog) serverSetupComponentChoice {
		for _, choice := range c.Components {
			if choice.ID == "clamav" {
				return choice
			}
		}
		t.Fatal("no antivirus row")
		return serverSetupComponentChoice{}
	}
	for _, test := range []struct {
		memory int
		chosen bool
		advice string
	}{{7900, true, ""}, {3500, true, ""}, {1900, false, serverSetupAdviceAntivirusMemory}, {0, false, ""}} {
		c := catalog(test.memory)
		if slices.Contains(c.Presets["web_mail"], "clamav") != test.chosen || row(c).Advice != test.advice || slices.Contains(c.Presets["web"], "clamav") {
			t.Fatalf("%d MB: %v %q", test.memory, c.Presets, row(c).Advice)
		}
	}
	if row(catalog(1900, "clamav")).Advice != "" {
		t.Fatal("an installed antivirus is advised against")
	}
}

func antivirusSetupDraft(draft serverSetupDraft) serverSetupDraft {
	draft.Purpose, draft.MailHostname = "custom", "mail.example.test"
	draft.Customization = &serverSetupCustomization{Components: []string{"clamav", "dovecot", "mariadb", "nginx", "php-fpm", "postfix", "rspamd"}}
	return draft
}

func TestTheAntivirusOfASetupNeverFailsIt(t *testing.T) {
	f, state := setupOperationFixture(t)
	var err error
	if state, err = f.panel.saveServerSetupDraft(context.Background(), state.Revision, antivirusSetupDraft(state.Draft)); err != nil {
		t.Fatal(err)
	}
	plan, err := f.panel.buildServerSetupPlan(context.Background(), state, serviceOperationActor{UserID: f.userID})
	if err != nil {
		t.Fatal(err)
	}
	mail, antivirus := -1, -1
	for index, step := range plan.Steps {
		if step.Kind == "mail_profile" {
			mail = index
		}
		if serverSetupAntivirusStep(plan.Draft, step.Kind, step.Target) {
			antivirus = index
		}
	}
	if mail < 0 || antivirus < mail {
		t.Fatalf("mail step %d, antivirus step %d: %+v", mail, antivirus, plan.Steps)
	}
	step := serverSetupExecutionStep{serverSetupPlanStep: plan.Steps[antivirus]}
	if !serverSetupAntivirusSoft(plan.Draft, &step, &serverSetupChildFailure{Code: "PACKAGE_DOWNLOAD_FAILED"}) || step.Antivirus == nil || step.Antivirus.State != "failed" || step.Antivirus.Code != "PACKAGE_DOWNLOAD_FAILED" {
		t.Fatalf("outcome: %+v", step.Antivirus)
	}
	// Every other step, and an antivirus in a setup without mail, still fails.
	engine := serverSetupExecutionStep{serverSetupPlanStep: serverSetupPlanStep{Kind: "service", Target: "mariadb"}}
	without := serverSetupDraft{Purpose: "custom", Customization: &serverSetupCustomization{Components: []string{"clamav"}}}
	if serverSetupAntivirusSoft(plan.Draft, &engine, errors.New("x")) || serverSetupAntivirusSoft(without, &step, errors.New("x")) {
		t.Fatal("another step's failure was passed over")
	}
}

func TestAddingMailFromComponentsBringsTheAntivirus(t *testing.T) {
	for memory, want := range map[int]bool{7900: true, 1900: false} {
		f, _ := setupOperationFixture(t)
		keep := hostMemoryMB
		hostMemoryMB = func() int { return memory }
		ready := markServerSetupReadyForTest(t, f)
		w := postSetupExtendForTest(t, f, map[string]any{"revision": ready.Revision, "action": "begin", "mail_profile": "core-mail", "mail_hostname": "mail.example.test", "scope": "mail"})
		hostMemoryMB = keep
		if w.Code != http.StatusOK {
			t.Fatalf("%d MB: %d %s", memory, w.Code, w.Body.String())
		}
		state, err := f.panel.loadServerSetup(context.Background())
		if err != nil || state.Draft.Customization == nil || slices.Contains(state.Draft.Customization.Components, "clamav") != want {
			t.Fatalf("%d MB: %+v %v", memory, state.Draft.Customization, err)
		}
		if state.ExtensionScope != serverSetupExtensionScopeMail {
			t.Fatalf("%d MB: the extension is no longer mail only", memory)
		}
	}
}

func TestTheMailVirusAlertNamesNoStoppedService(t *testing.T) {
	en, tr := alertLine(pendingAlertMail{kind: "mail_virus_scan", name: transport.MailVirusNotConnected})
	if !strings.Contains(en, "not being scanned") || !strings.Contains(tr, "taranmıyor") {
		t.Fatalf("alert: %q %q", en, tr)
	}
}
