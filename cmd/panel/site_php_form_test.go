package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/rpc"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3-0: a site whose record names its own PHP service (/run/celikphp/<id>/
// php.sock) is read from that service and never written in either form. The
// record is set by the tests; no product code writes it.

type perSitePHPTestAgent struct {
	*phpSwitchTestAgent
	mu        sync.Mutex
	inspected []transport.SitePoolRequest
	poolReads []transport.GetPHPPoolConfigRequest
	settings  []transport.SitePHPSettingsSite
	// The site's own PHP service's files on the "server" (fix round): both
	// there unless a test removes them.
	unitGone, configGone bool
}

func (a *perSitePHPTestAgent) InspectSitePool(req *transport.SitePoolRequest, resp *transport.InspectSiteFileResponse) error {
	a.mu.Lock()
	a.inspected = append(a.inspected, *req)
	if req.PHPForm == transport.SitePHPFormPerSite {
		resp.PHPService = &transport.SitePHPServiceFiles{SiteID: req.SiteID, Unit: fmt.Sprintf("celikphp-%d.service", req.SiteID),
			UnitFile: !a.unitGone, ConfigFile: !a.configGone}
	}
	a.mu.Unlock()
	// An owner's line in the site's own configuration: the state for which
	// the shared form's page would offer keep, take and merge.
	resp.File = transport.SiteFileResult{Kind: transport.SiteFileKindPHPPool, State: transport.SiteFileOwnerEdited,
		Path: "/etc/celikpanel-php/" + fmt.Sprint(req.SiteID) + ".conf", FileSHA256: strings.Repeat("a", 64)}
	return nil
}

func (a *perSitePHPTestAgent) GetPHPPoolConfig(req transport.GetPHPPoolConfigRequest, resp *transport.PHPPoolConfig) error {
	a.mu.Lock()
	a.poolReads = append(a.poolReads, req)
	a.mu.Unlock()
	*resp = transport.PHPPoolConfig{Name: req.PoolName, PM: "ondemand", PMMaxChildren: 7}
	return nil
}

func (a *perSitePHPTestAgent) SitePHPSettingsV1(req *transport.SitePHPSettingsRequest, resp *transport.SitePHPSettingsResponse) error {
	a.mu.Lock()
	a.settings = append(a.settings, req.Sites...)
	a.mu.Unlock()
	for _, site := range req.Sites {
		resp.Sites = append(resp.Sites, transport.SitePHPSettingsState{SiteID: site.SiteID, PoolState: transport.SiteFileManagedUnchanged,
			Own: transport.SitePHPSettings{MemoryMB: 256}, Processes: 7})
	}
	return nil
}

// perSitePHPFixture is a PHP site on 8.2 whose record names its own PHP
// service.
func perSitePHPFixture(t *testing.T) (*Panel, int, int, *perSitePHPTestAgent) {
	t.Helper()
	panel, domainID, base := phpSwitchFixture(t, "active")
	var siteID int
	if err := panel.db.GetDB().QueryRow(`SELECT id FROM sites WHERE domain_id = ?`, domainID).Scan(&siteID); err != nil {
		t.Fatal(err)
	}
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_fpm_socket = ? WHERE id = ?`,
		fmt.Sprintf("/run/celikphp/%d/php.sock", siteID), siteID); err != nil {
		t.Fatal(err)
	}
	agent := &perSitePHPTestAgent{phpSwitchTestAgent: base}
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
	panel.agentClient = transport.NewReconnectingClientWithContextConnector(client, connector)
	t.Cleanup(func() { _ = client.Close() })
	return panel, domainID, siteID, agent
}

func perSiteRecord(t *testing.T, panel *Panel, siteID int) (string, string) {
	t.Helper()
	var version, socket string
	if err := panel.db.GetDB().QueryRow(`SELECT php_version, php_fpm_socket FROM sites WHERE id = ?`, siteID).Scan(&version, &socket); err != nil {
		t.Fatal(err)
	}
	return version, socket
}

func TestAPerSitePHPSiteIsNeverWrittenInTheSharedForm(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	ownSocket := fmt.Sprintf("/run/celikphp/%d/php.sock", siteID)

	// The PHP version switch: refused before the Agent is asked.
	recorder := postPHPVersion(panel, domainID, "8.4")
	if recorder.Code != http.StatusConflict || phpSwitchAnswerCode(t, recorder) != errCodeSitePHPOwnService {
		t.Fatalf("switch answer %d %s", recorder.Code, recorder.Body.String())
	}
	// Every other pool write (the pool page, the settings, the plan's and the
	// disk's re-render, take, recreate, create).
	site, err := panel.loadSiteFileSite(context.Background(), domainID)
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range []string{
		transport.SitePoolOperationSave, transport.SitePoolOperationSettings, transport.SitePoolOperationApply,
		transport.SitePoolOperationTake, transport.SitePoolOperationRecreate, transport.SitePoolOperationCreate,
		transport.SitePoolOperationSwitch,
	} {
		request := panel.sitePoolRequest(context.Background(), site, operation)
		if request.PHPForm != transport.SitePHPFormPerSite {
			t.Fatalf("%s: form %q", operation, request.PHPForm)
		}
		file, err := panel.applySitePool(context.Background(), site, request)
		if !sitePHPOwnServiceHeldError(err) || file == nil || file.Reason != transport.SiteFileReasonPerSitePHP ||
			file.Path != fmt.Sprintf("/etc/celikpanel-php/%d.conf", siteID) {
			t.Fatalf("%s: %+v, %v", operation, file, err)
		}
		classification, ok := classifySiteFileError(err)
		if !ok || classification.Code != errCodeSitePHPOwnService || classification.Status != http.StatusConflict {
			t.Fatalf("%s: classified %+v", operation, classification)
		}
	}
	if len(agent.poolRequests) != 0 || len(agent.vhostSockets) != 0 {
		t.Fatalf("the Agent was asked to write: pool %#v vhost %#v", agent.poolRequests, agent.vhostSockets)
	}
	if version, socket := perSiteRecord(t, panel, siteID); version != "8.2" || socket != ownSocket {
		t.Fatalf("the record was rewritten: %q %q", version, socket)
	}
	// The emergency's move of the site to another version is refused with the
	// same reason, the record untouched.
	if err := panel.moveSitePHPVersion(context.Background(), domainID, "8.2", "8.4", false); err == nil ||
		!strings.Contains(err.Error(), "celikphp-") {
		t.Fatalf("emergency move: %v", err)
	}
	if version, socket := perSiteRecord(t, panel, siteID); version != "8.2" || socket != ownSocket || len(agent.poolRequests) != 0 {
		t.Fatalf("the emergency's move wrote: %q %q %#v", version, socket, agent.poolRequests)
	}
}

func TestAPerSitePHPSiteIsReadFromItsOwnService(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	site, err := panel.loadSiteFileSite(context.Background(), domainID)
	if err != nil {
		t.Fatal(err)
	}

	// The site configuration page: the own configuration, no action offered.
	view, file, err := panel.inspectOtherSiteFile(context.Background(), site, transport.SiteFileKindPHPPool, false)
	if err != nil || file == nil {
		t.Fatalf("inspect: %v", err)
	}
	if len(agent.inspected) != 1 || agent.inspected[0].PHPForm != transport.SitePHPFormPerSite ||
		view.Path != fmt.Sprintf("/etc/celikpanel-php/%d.conf", siteID) || len(view.Actions) != 0 {
		t.Fatalf("inspect sent %#v; view %+v", agent.inspected, view)
	}

	// The pool page reads the site's own service's pool section.
	request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/domains/%d/php/pool", domainID), nil)
	request = request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount}))
	recorder := httptest.NewRecorder()
	panel.handleDomainPHPPool(recorder, request)
	var pool transport.PHPPoolConfig
	_ = json.Unmarshal(recorder.Body.Bytes(), &pool)
	if recorder.Code != http.StatusOK || pool.PM != "ondemand" || len(agent.poolReads) != 1 ||
		agent.poolReads[0].PHPForm != transport.SitePHPFormPerSite || agent.poolReads[0].SiteID != siteID ||
		agent.poolReads[0].PoolName != fmt.Sprintf("site%d", siteID) {
		t.Fatalf("pool page %d %s; reads %#v", recorder.Code, recorder.Body.String(), agent.poolReads)
	}

	// The PHP settings screen reads the same.
	state, err := panel.readSitePHPSettings(context.Background(), site)
	if err != nil || state.Own.MemoryMB != 256 || len(agent.settings) != 1 || agent.settings[0].PHPForm != transport.SitePHPFormPerSite {
		t.Fatalf("settings %+v %v; sent %#v", state, err, agent.settings)
	}
	if len(agent.poolRequests) != 0 {
		t.Fatalf("a read wrote: %#v", agent.poolRequests)
	}
}

func TestASharedFormSiteIsAskedAsBefore(t *testing.T) {
	panel, domainID, agent := phpSwitchFixture(t, "active")
	site, err := panel.loadSiteFileSite(context.Background(), domainID)
	if err != nil {
		t.Fatal(err)
	}
	request := panel.sitePoolRequest(context.Background(), site, transport.SitePoolOperationApply)
	if request.PHPForm != "" {
		t.Fatalf("form %q for a shared-form site", request.PHPForm)
	}
	if _, err := panel.applySitePool(context.Background(), site, request); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if len(agent.poolRequests) != 1 || agent.poolRequests[0].PHPForm != "" {
		t.Fatalf("pool requests %#v", agent.poolRequests)
	}
}

// perSiteRequestAs is a request of `role` (an administrator or a customer).
func perSiteRequestAs(method, target, body string, role string) *http.Request {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	return request.WithContext(context.WithValue(request.Context(), callerKey, &Caller{ID: 1, Role: role, AccountType: core.AccountTypeAccount}))
}

func TestDeletingAPerSitePHPSiteIsRefusedBeforeAnythingChanges(t *testing.T) {
	panel, domainID, siteID, _ := perSitePHPFixture(t)
	recorder := httptest.NewRecorder()
	if !panel.refuseDeleteOfSiteWithOwnPHP(recorder, perSiteRequestAs(http.MethodDelete, "/", "", roleAdmin), domainID, siteID) {
		t.Fatal("not refused")
	}
	var body apiErrorBody
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	if recorder.Code != http.StatusConflict || body.Code != errCodeSitePHPOwnService || body.Reason != "delete" {
		t.Fatalf("answer %d %+v", recorder.Code, body)
	}
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_fpm_socket = '/var/run/php/php8.2-fpm-site1.sock' WHERE id = ?`, siteID); err != nil {
		t.Fatal(err)
	}
	if panel.refuseDeleteOfSiteWithOwnPHP(httptest.NewRecorder(), perSiteRequestAs(http.MethodDelete, "/", "", roleAdmin), domainID, siteID) {
		t.Fatal("a shared-form site was refused")
	}
	// The deletion asks before the Agent's build is checked or anything is
	// recorded.
	source := readPanelSource(t, "domain_handlers.go")
	refuse := strings.Index(source, "p.refuseDeleteOfSiteWithOwnPHP(w, r, domainID, siteID)")
	build := strings.Index(source, "p.requireMatchingAgentBuild(ctx)")
	running := strings.Index(source, "p.deletionsRunning.begin(domainID)")
	if refuse < 0 || build < 0 || running < 0 || refuse > build || refuse > running {
		t.Fatalf("the refusal is not before the deletion starts (%d %d %d)", refuse, build, running)
	}
}

// R3-0 fix round: the way out. While the site's own PHP service is on the
// server (either of its files), the version choice and the deletion are
// refused, nothing is written, and an administrator's answer names the real
// unit, its two files and the commands that remove it; a customer's names no
// server internals.
func TestASiteWhoseOwnPHPServiceIsThereIsRefusedWithTheOwnersWay(t *testing.T) {
	for _, files := range []struct{ unitGone, configGone bool }{{false, false}, {true, false}, {false, true}} {
		panel, domainID, siteID, agent := perSitePHPFixture(t)
		agent.unitGone, agent.configGone = files.unitGone, files.configGone
		ownSocket := fmt.Sprintf("/run/celikphp/%d/php.sock", siteID)
		unit := fmt.Sprintf("celikphp-%d", siteID)

		for _, version := range []string{"8.2", "8.4"} {
			recorder := httptest.NewRecorder()
			panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+version+`"}`, roleAdmin))
			var body apiErrorBody
			_ = json.Unmarshal(recorder.Body.Bytes(), &body)
			if recorder.Code != http.StatusConflict || body.Code != errCodeSitePHPOwnService || body.Reason != "change" ||
				body.Vars["unit"] != unit || !strings.Contains(body.Vars["command"], "sudo systemctl disable --now "+unit+" && sudo rm -f /etc/systemd/system/"+unit+".service /etc/celikpanel-php/") ||
				body.Vars["config_file"] != fmt.Sprintf("/etc/celikpanel-php/%d.conf", siteID) || !strings.Contains(body.Error, unit+",") {
				t.Fatalf("%+v %s: answer %d %s", files, version, recorder.Code, recorder.Body.String())
			}
		}
		// A customer's answer: the code's own words, no unit, file or command.
		recorder := httptest.NewRecorder()
		panel.handleDomainPHPPool(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php/pool", domainID), `{"pool_config":{"pm_max_children":3}}`, roleCustomer))
		var body apiErrorBody
		_ = json.Unmarshal(recorder.Body.Bytes(), &body)
		if recorder.Code != http.StatusConflict || body.Code != errCodeSitePHPOwnService || body.Vars != nil || strings.Contains(body.Error, "celikphp") {
			t.Fatalf("%+v customer's pool save: %d %s", files, recorder.Code, recorder.Body.String())
		}
		recorder = httptest.NewRecorder()
		if !panel.refuseDeleteOfSiteWithOwnPHP(recorder, perSiteRequestAs(http.MethodDelete, "/", "", roleAdmin), domainID, siteID) {
			t.Fatalf("%+v: the deletion was not refused", files)
		}
		body = apiErrorBody{}
		_ = json.Unmarshal(recorder.Body.Bytes(), &body)
		if body.Reason != "delete" || body.Vars["unit"] != unit || !strings.Contains(body.Error, "then delete the site again here") {
			t.Fatalf("%+v: deletion answer %s", files, recorder.Body.String())
		}
		if len(agent.poolRequests) != 0 || len(agent.vhostSockets) != 0 || len(agent.deleted) != 0 {
			t.Fatalf("%+v: written: pool %#v vhost %#v deleted %#v", files, agent.poolRequests, agent.vhostSockets, agent.deleted)
		}
		if version, socket := perSiteRecord(t, panel, siteID); version != "8.2" || socket != ownSocket {
			t.Fatalf("%+v: the record changed: %q %q", files, version, socket)
		}
	}
}

// With neither file on the server the site's PHP place is gone: its deletion
// goes ahead as for any site.
func TestASiteWhoseOwnPHPServiceIsGoneIsDeletedAsAnySite(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	agent.unitGone, agent.configGone = true, true
	if panel.refuseDeleteOfSiteWithOwnPHP(httptest.NewRecorder(), perSiteRequestAs(http.MethodDelete, "/", "", roleAdmin), domainID, siteID) {
		t.Fatal("the deletion of a site whose own PHP service is gone was refused")
	}
	// The question went to this site's own service only.
	if len(agent.inspected) != 1 || agent.inspected[0].SiteID != siteID || agent.inspected[0].PHPForm != transport.SitePHPFormPerSite {
		t.Fatalf("asked %#v", agent.inspected)
	}
}

// With neither file on the server, a PHP version choice (the same version or
// another) and the pool page's save give the site this release's own pool,
// record and vhost - the pool "create" in the shared form, nothing of the
// per-site form - and every other pool write is refused with reason "gone".
func TestAVersionChoiceGivesASiteWhoseOwnPHPServiceIsGoneThisReleasesPool(t *testing.T) {
	for _, version := range []string{"8.2", "8.4"} {
		panel, domainID, siteID, agent := perSitePHPFixture(t)
		agent.unitGone, agent.configGone = true, true
		agent.poolExists = false
		site, err := panel.loadSiteFileSite(context.Background(), domainID)
		if err != nil {
			t.Fatal(err)
		}
		// Any other write first: refused, its words name the way.
		_, err = panel.applySitePool(context.Background(), site, panel.sitePoolRequest(context.Background(), site, transport.SitePoolOperationSettings))
		if classification, ok := classifySiteFileError(err); !ok || classification.Code != errCodeSitePHPOwnService || classification.Reason != "gone" ||
			!strings.Contains(classification.Message, "Choose the site's PHP version again") {
			t.Fatalf("settings while gone: %+v %v", classification, err)
		}

		recorder := httptest.NewRecorder()
		panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+version+`"}`, roleAdmin))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: answer %d %s", version, recorder.Code, recorder.Body.String())
		}
		shared := services.PHPFPMSocketPath(version, fmt.Sprintf("site%d", siteID))
		if len(agent.poolRequests) != 1 || agent.poolRequests[0].Operation != transport.SitePoolOperationCreate ||
			agent.poolRequests[0].PHPForm != "" || agent.poolRequests[0].PHPVersion != version || agent.poolRequests[0].SiteID != siteID {
			t.Fatalf("%s: pool requests %#v", version, agent.poolRequests)
		}
		if got, socket := perSiteRecord(t, panel, siteID); got != version || socket != shared {
			t.Fatalf("%s: record %q %q", version, got, socket)
		}
		if len(agent.vhostSockets) != 1 || agent.vhostSockets[0] != shared {
			t.Fatalf("%s: vhost %#v", version, agent.vhostSockets)
		}
	}

	// The pool page's save: the same pool and record first, then the save
	// into it (a customer's count only).
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	agent.unitGone, agent.configGone = true, true
	agent.poolExists = false
	recorder := httptest.NewRecorder()
	panel.handleDomainPHPPool(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php/pool", domainID), `{"pool_config":{"pm_max_children":3}}`, roleCustomer))
	if recorder.Code != http.StatusOK {
		t.Fatalf("pool save: %d %s", recorder.Code, recorder.Body.String())
	}
	if len(agent.poolRequests) != 2 || agent.poolRequests[0].Operation != transport.SitePoolOperationCreate ||
		agent.poolRequests[1].Operation != transport.SitePoolOperationSave || agent.poolRequests[1].PHPForm != "" ||
		agent.poolRequests[1].Values == nil || agent.poolRequests[1].Values.PMMaxChildren != 3 || agent.poolRequests[1].Values.PM != "" {
		t.Fatalf("pool save sent %#v", agent.poolRequests)
	}
	if _, socket := perSiteRecord(t, panel, siteID); socket != services.PHPFPMSocketPath("8.2", fmt.Sprintf("site%d", siteID)) {
		t.Fatalf("record socket %q", socket)
	}
}

// A vhost that does not take the shared socket puts the record back and
// removes the pool written for it: the site is as it was.
func TestGivingAGoneSiteThisReleasesPoolIsUndoneWhenTheVhostIsRefused(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	agent.unitGone, agent.configGone = true, true
	agent.poolExists = false
	agent.applyVhost = func(_ *transport.ApplyVhostRequest, resp *transport.ApplyVhostResponse) error {
		resp.Error = "nginx reload failed"
		return nil
	}
	recorder := httptest.NewRecorder()
	panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"8.4"}`, roleAdmin))
	if recorder.Code == http.StatusOK {
		t.Fatalf("answer %d %s", recorder.Code, recorder.Body.String())
	}
	if version, socket := perSiteRecord(t, panel, siteID); version != "8.2" || socket != fmt.Sprintf("/run/celikphp/%d/php.sock", siteID) {
		t.Fatalf("the record was not put back: %q %q", version, socket)
	}
	if len(agent.deleted) != 1 || agent.deleted[0].Version != "8.4" || agent.deleted[0].PoolName != fmt.Sprintf("site%d", siteID) {
		t.Fatalf("the pool written was not removed: %#v", agent.deleted)
	}
}

func TestAPerSitePHPSiteCountsAsAUserOfItsVersion(t *testing.T) {
	panel, _, _, _ := perSitePHPFixture(t)
	count, lines, err := runtimeVersionBlockers(context.Background(), panel.db.GetDB(), "php-fpm", "8.2")
	if err != nil || count != 1 || len(lines) == 0 {
		t.Fatalf("users of 8.2: %d %v %v", count, lines, err)
	}
}

// R3-0 fix round: a newer release's unfinished PHP move reaches the site's
// card with its own reason and the Problems now line says it (reason
// later_release), not that a program may be stopped.
func TestALaterReleasesPHPMoveReachesTheCardAndProblemsWithItsReason(t *testing.T) {
	f := newRightsFixture(t)
	siteID := round2Site(t, f)
	ctx := context.Background()
	oldRead, oldNeeds, oldStart := readSiteSlicesCall, siteLimitReadNeedsAgent, startSiteLimitRead
	t.Cleanup(func() { readSiteSlicesCall, siteLimitReadNeedsAgent, startSiteLimitRead = oldRead, oldNeeds, oldStart })
	siteLimitReadNeedsAgent, startSiteLimitRead = false, func(func()) {}
	reading := siteLimitsStatus(siteID, 0, 0)
	reading.Sites[0].MoveInterrupted = &transport.SiteSliceMoveRecovery{At: "2026-12-02T08:00:00Z", Kept: true, Units: map[string]string{},
		Reason: transport.SiteMoveReasonLaterRelease}
	readSiteSlicesCall = func(p *Panel, ctx context.Context, req *transport.SiteSlicesStatusRequest) (transport.SiteSlicesStatusResponse, error) {
		return reading, nil
	}
	view := round3Card(t, f, siteLimitsMux(f), authzMatrixAdminID)
	if view.MoveInterrupted == nil || !view.MoveInterrupted.Kept || view.MoveInterrupted.Reason != transport.SiteMoveReasonLaterRelease || len(view.MoveInterrupted.Units) != 0 {
		t.Fatalf("card %+v", view.MoveInterrupted)
	}
	var found []monitoringProblem
	for _, p := range f.panel.siteLimitProblems(ctx, time.Now()) {
		if p.Kind == "site_move_kept" {
			found = append(found, p)
		}
	}
	if len(found) != 1 || found[0].Reason != transport.SiteMoveReasonLaterRelease || found[0].Name != "" || found[0].Action.Kind != "open" {
		t.Fatalf("Problems now %+v", found)
	}
}

// R3-0 fix round: the emergency's lock does not mask a site's own PHP
// service, so its result line names those apart, as stopped and not locked,
// and the screen's note says they start again after a restart. Without such
// a service the line is exactly the earlier one and carries no note.
func TestTheEmergencyLockNamesSitesOwnPHPServicesAsStoppedNotLocked(t *testing.T) {
	line := emergencyLockText("stopped and locked (masked): ", "", []string{"php8.4-fpm", "celikphp-12", "celikphp-x"})
	if line != "stopped and locked (masked): php8.4-fpm, celikphp-x; stopped, not locked: celikphp-12 (they start again if the server restarts while the emergency lasts)" {
		t.Fatalf("line %q", line)
	}
	if note := emergencyEffectNote(emergencyEffectUnits, line); note != "site_php_not_locked" {
		t.Fatalf("note %q", note)
	}
	if again := emergencyLockText("already stopped and locked: ", "already ", []string{"php8.4-fpm", "celikphp-12"}); again !=
		"already stopped and locked: php8.4-fpm; already stopped, not locked: celikphp-12 (they start again if the server restarts while the emergency lasts)" {
		t.Fatalf("again %q", again)
	}
	plain := emergencyLockText("stopped and locked (masked): ", "", []string{"php8.4-fpm"})
	if plain != "stopped and locked (masked): php8.4-fpm" || emergencyEffectNote(emergencyEffectUnits, plain) != "" {
		t.Fatalf("without a per-site service %q", plain)
	}
}

func TestSiteAutoMarksKeepALaterReleasesPHPPart(t *testing.T) {
	panel, _ := newDomainAliasFixture(t)
	stored := `{"version":"later+abc","sites":{"5":{"state":"moved","at":"2026-12-01T00:00:00Z","part":"php"}},"php":{"batch":[5],"pending_reload":"8.4"}}`
	if err := panel.setSetting(context.Background(), settingSiteAutoMove, stored); err != nil {
		t.Fatal(err)
	}
	if _, err := panel.readSiteAutoMarks(context.Background()); err != nil {
		t.Fatalf("read: %v", err)
	}
	if err := panel.setSiteAutoMark(context.Background(), 6, siteAutoMark{State: siteAutoMoved, At: "2026-12-02T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	var raw string
	if err := panel.db.GetDB().QueryRow(`SELECT value FROM panel_settings WHERE key = ?`, settingSiteAutoMove).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(raw, `"php":{"batch":[5],"pending_reload":"8.4"}`) {
		t.Fatalf("the later release's PHP part was not kept: %s", raw)
	}
}
