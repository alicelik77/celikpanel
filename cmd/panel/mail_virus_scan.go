package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The panel's side of the mail virus scan (23 Dec 2026; the Agent's is
// cmd/agent/mail_virus_scan.go). Mail is scanned wherever an antivirus is
// installed: there is no switch. The panel shows the state at the top of the
// mail page and in Problems now, and installs one small package by itself in
// one case only: a server that already had mail and ClamAV before the update
// lacks the bridge between them. That is the ordinary install operation of
// ClamAV, with its lock, record and progress, at most once in a run of the
// panel, and it does not switch on a signature updater its owner switched
// off. When it cannot, mail is unaffected and the notice offers Connect,
// which is the same operation. A server without an antivirus only gets the
// offer.
//
// Posta virüs taramasının panel tarafı. Antivirüs kurulu olan her yerde posta
// taranır; düğmesi yoktur. Panel kendiliğinden tek bir küçük paketi, yalnız
// posta ve ClamAV güncellemeden önce kuruluysa kurar; antivirüsü olmayan
// sunucuya yalnızca önerir.

const mailVirusScanPath = "/api/v1/mail/virus-scan"

const (
	// ClamAV holds about 1.1 GB. The panel chooses it by itself for a new
	// mail server from 4 GB, which such a server reports as a little less.
	antivirusAdviceMemoryMB = 3500

	mailVirusConnectPackage = "clamav-milter"
)

// Bounds. Variables only so tests can shorten them.
var (
	mailVirusConnectWait = 2 * time.Minute
	problemMailVirusAge  = time.Minute
)

var readMailVirusScan = func(p *Panel, ctx context.Context) (transport.MailVirusScanState, error) {
	var state transport.MailVirusScanState
	err := p.callAgentContext(ctx, "Agent.MailVirusScanStateV1", &transport.Empty{}, &state)
	return state, err
}

// mailVirusScanView is the state with what the offer needs to say.
type mailVirusScanView struct {
	transport.MailVirusScanState
	MemoryMB int `json:"memory_mb"`
	// MemoryLow: the panel does not recommend an antivirus here.
	MemoryLow bool `json:"memory_low"`
}

// handleMailVirusScan: GET /api/v1/mail/virus-scan (administrator). A read only.
func (p *Panel) handleMailVirusScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		rejectRouteMethod(w, []string{http.MethodGet})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	state, err := readMailVirusScan(p, r.Context())
	if err != nil {
		writeServerError(w, err)
		return
	}
	memory := hostMemoryMB()
	_ = json.NewEncoder(w).Encode(mailVirusScanView{MailVirusScanState: state, MemoryMB: memory, MemoryLow: antivirusMemoryLow(memory)})
}

// antivirusMemoryLow: memory that could not be read is not called too little.
func antivirusMemoryLow(memoryMB int) bool {
	return memoryMB > 0 && memoryMB < antivirusAdviceMemoryMB
}

// wireInstalledMailFilter hands mail to the filter just installed: a spam
// filter or an antivirus. An antivirus without a mail server here has nothing
// to be connected to; the site scanner uses it.
func (p *Panel) wireInstalledMailFilter(ctx context.Context, serviceID string, request *transport.ServiceMutationRequest) error {
	antivirus := core.FillsSeat(serviceID, core.SeatAntivirus)
	if !antivirus && !core.FillsSeat(serviceID, core.SeatSpamFilter) {
		return nil
	}
	if antivirus {
		if present, _ := p.mailFilterWiringSubject(); !present {
			return nil
		}
	}
	var response transport.WireMailFiltersResponse
	err := p.callAgentContext(ctx, "Agent.WireMailFilters", request, &response)
	p.recordMailSigningCall(ctx, response.Signing, err)
	switch {
	case err != nil:
		return err
	case response.Error != "":
		return errors.New(response.Error)
	case !response.Wired:
		return errors.New("agent did not confirm mail filter wiring")
	}
	if antivirus {
		mailVirusProblemReading.forget()
	}
	return nil
}

// startMailVirusConnect looks after the panel's start-up work whether this
// server has mail and ClamAV without the bridge, and connects them once.
func (p *Panel) startMailVirusConnect() {
	go func() {
		for {
			time.Sleep(mailVirusConnectWait)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			settled := p.connectMailVirusScan(ctx)
			cancel()
			if settled {
				return
			}
		}
	}()
}

// connectMailVirusScan is one look. It returns true when there is nothing
// (more) to do in this run of the panel, false when it could not look or the
// server was busy.
func (p *Panel) connectMailVirusScan(ctx context.Context) bool {
	if !webmailAutoLicensed(p, ctx) {
		return true
	}
	if p.serviceOperationsWaitForAgent() {
		return false
	}
	if _, degraded := p.subsystemDegraded(degradedSubsystemServiceOperations); degraded {
		return true
	}
	if !mailVirusConnectNeeded(p, ctx) {
		_, err := readMailVirusScan(p, ctx)
		return err == nil
	}
	release, refusal, err := p.admitServiceMutation(ctx)
	if err != nil || refusal != "" {
		return false
	}
	// Under the lock: the owner may have installed, removed or stopped it.
	if !mailVirusConnectNeeded(p, ctx) {
		release()
		return false
	}
	request := serviceInstallRequest{ServiceID: "clamav", LeaveHelpersOff: true}
	actor := serviceOperationActor{}
	op, err := p.createServiceOperationRequestWithState(ctx, serviceOperationKindInstall, request.ServiceID, "", "", actor,
		"queued", encodeServiceInstallOperationData(request))
	if err != nil {
		release()
		log.Printf("mail virus scan: the panel could not start connecting mail to ClamAV: %v", err)
		return false
	}
	log.Printf("mail virus scan: the panel installs %s and connects mail to ClamAV by itself (operation %s)", mailVirusConnectPackage, op.ID)
	p.launchServiceOperation(op, actor, "installing", "service.install:clamav", "service.install.failed:clamav", release,
		func(ctx context.Context, advance func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			return p.runServiceInstall(ctx, request, advance)
		})
	return true
}

// mailVirusConnectNeeded: exactly the one package is missing, and ClamAV runs.
// One that its owner stopped is not started by the panel; the notice stands.
func mailVirusConnectNeeded(p *Panel, ctx context.Context) bool {
	state, err := readMailVirusScan(p, ctx)
	return err == nil && state.State == transport.MailVirusBridgeMissing && state.Component == "clamav" && state.ProgramRunning &&
		slices.Equal(state.MissingPackages, []string{mailVirusConnectPackage})
}

// mailVirusProblemCache is the last reading for Problems now, at most a minute
// old while the list is looked at; the alert check looks once a minute.
type mailVirusProblemCache struct {
	mu         sync.Mutex
	state      transport.MailVirusScanState
	at         time.Time
	failed     bool
	refreshing bool
}

var (
	mailVirusProblemReading mailVirusProblemCache
	startMailVirusRead      = func(run func()) { go run() }
)

func (c *mailVirusProblemCache) forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = time.Time{}
}

// mailVirusProblems: an antivirus is installed and mail does not pass it, or
// there is none. A stopped one is already the line "ClamAV is not running"
// with its Start, so it is not said twice. That no antivirus is installed is
// said on the screen only (alerts is false), and only where the memory is
// enough: it can be the owner's choice, and an alert mail is for something
// that broke. The mail page says it on every server. For the same reason a
// scan its owner switched off by hand is on the screen and in no mail.
func (p *Panel) mailVirusProblems(observations []serviceObservation, now time.Time, alerts bool) ([]monitoringProblem, *monitoringUnknown) {
	if !postfixInstalled(observations) {
		return nil, nil
	}
	c := &mailVirusProblemReading
	c.mu.Lock()
	defer c.mu.Unlock()
	if now.Sub(c.at) >= problemMailVirusAge && !c.refreshing {
		c.refreshing = true
		startMailVirusRead(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			state, err := readMailVirusScan(p, ctx)
			if err != nil {
				log.Printf("monitoring: the mail virus scan could not be read: %v", err)
			}
			c.mu.Lock()
			defer c.mu.Unlock()
			c.refreshing, c.at, c.failed = false, time.Now(), err != nil || state.State == transport.MailVirusUnknown
			if !c.failed {
				c.state = state
			}
		})
	}
	var unknown *monitoringUnknown
	switch {
	case c.failed:
		unknown = &monitoringUnknown{Source: "mail_virus", Reason: "unreadable"}
	case c.state.State == "":
		return nil, &monitoringUnknown{Source: "mail_virus", Reason: "checking"}
	}
	name := c.state.State
	switch {
	case name == transport.MailVirusBridgeMissing, name == transport.MailVirusNotConnected:
	case name == transport.MailVirusStopped && c.state.Reason == transport.MailVirusReasonSilent:
		name = c.state.Reason
	case name == transport.MailVirusSwitchedOff && !alerts:
	case name == transport.MailVirusNoAntivirus && !alerts && !antivirusMemoryLow(hostMemoryMB()):
	default:
		return nil, unknown
	}
	return []monitoringProblem{{
		Key: "mail_virus_scan", Kind: "mail_virus_scan", Severity: "warning", Actor: "administrator",
		Name: name, ObservedAt: metricsTime(c.at),
		Action: monitoringProblemAction{Kind: "open", To: "/components/postfix"},
	}}, unknown
}
