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
	// R3a part 4: the writes sent in the per-site form, and whether this
	// "server" can hold a site's own PHP service at all.
	ownWrites  []transport.SitePoolRequest
	hostCannot bool
	// R3a fix round: changes the answer to a per-site write (kept, limits
	// not confirmed, stays stopped).
	ownAnswer func(*transport.SiteFileResult)
}

// ApplySitePool answers a per-site write as the Agent's applyPerSitePHPPool
// does (gone: refused for every change but the version choice, which sets
// the service up again unless the host cannot hold one); a shared-form
// write goes to the shared form's fake.
func (a *perSitePHPTestAgent) ApplySitePool(req *transport.SitePoolRequest, resp *transport.ApplySiteFileResponse) error {
	if req.PHPForm != transport.SitePHPFormPerSite {
		return a.phpHostingTestAgent.ApplySitePool(req, resp)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ownWrites = append(a.ownWrites, *req)
	file := transport.SiteFileResult{Kind: transport.SiteFileKindPHPPool, Path: fmt.Sprintf("/etc/celikpanel-php/%d.conf", req.SiteID),
		State: transport.SiteFileManagedUnchanged, Outcome: transport.SiteFileOutcomeWritten}
	gone := a.unitGone && a.configGone
	if (gone && req.Operation != transport.SitePoolOperationSwitch) || (gone && a.hostCannot) {
		file.State, file.Outcome, file.Reason = transport.SiteFileStateUnknown, transport.SiteFileOutcomeRefused, transport.SiteFileReasonPerSitePHPGone
	} else if req.Operation == transport.SitePoolOperationSwitch {
		a.unitGone, a.configGone = false, false
	}
	if a.ownAnswer != nil {
		a.ownAnswer(&file)
	}
	resp.File = &file
	return nil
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
	gone := a.unitGone && a.configGone
	a.mu.Unlock()
	if gone && req.PHPForm == transport.SitePHPFormPerSite {
		return fmt.Errorf("read %s: no such file or directory", "/etc/celikpanel-php/"+fmt.Sprint(req.SiteID)+".conf")
	}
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

// R3a part 4: every write of such a site goes to the Agent in the per-site
// form (its own service; never the shared form's pool), with the site's
// slice; the version choice moves its own service and the record keeps its
// own socket, the vhost unchanged. A request whose form is not the record's
// is refused before anything is sent.
func TestAPerSitePHPSiteIsNeverWrittenInTheSharedForm(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	ownSocket := fmt.Sprintf("/run/celikphp/%d/php.sock", siteID)

	recorder := postPHPVersion(panel, domainID, "8.4")
	if recorder.Code != http.StatusOK {
		t.Fatalf("switch answer %d %s", recorder.Code, recorder.Body.String())
	}
	if len(agent.ownWrites) != 1 || agent.ownWrites[0].Operation != transport.SitePoolOperationSwitch ||
		agent.ownWrites[0].PHPVersion != "8.2" || agent.ownWrites[0].NewPHPVersion != "8.4" || agent.ownWrites[0].Slice == nil {
		t.Fatalf("switch sent %#v", agent.ownWrites)
	}
	if version, socket := perSiteRecord(t, panel, siteID); version != "8.4" || socket != ownSocket {
		t.Fatalf("switch record: %q %q", version, socket)
	}
	// Every other pool write (the pool page, the settings, the plan's and the
	// disk's re-render, take, recreate).
	site, err := panel.loadSiteFileSite(context.Background(), domainID)
	if err != nil {
		t.Fatal(err)
	}
	agent.ownWrites = nil
	operations := []string{
		transport.SitePoolOperationSave, transport.SitePoolOperationSettings, transport.SitePoolOperationApply,
		transport.SitePoolOperationTake, transport.SitePoolOperationRecreate,
	}
	for _, operation := range operations {
		request := panel.sitePoolRequest(context.Background(), site, operation)
		if request.PHPForm != transport.SitePHPFormPerSite {
			t.Fatalf("%s: form %q", operation, request.PHPForm)
		}
		if file, err := panel.applySitePool(context.Background(), site, request); err != nil || file == nil || file.Outcome != transport.SiteFileOutcomeWritten {
			t.Fatalf("%s: %+v, %v", operation, file, err)
		}
	}
	if len(agent.ownWrites) != len(operations) {
		t.Fatalf("own writes %#v", agent.ownWrites)
	}
	for _, sent := range agent.ownWrites {
		if sent.PHPForm != transport.SitePHPFormPerSite || sent.Slice == nil || sent.SiteID != siteID {
			t.Fatalf("sent %#v", sent)
		}
	}
	// A request in the shared form for this site (its record changed
	// meanwhile) is refused; an administrator's words name the unit and the
	// commands that show it, nothing that removes it.
	shared := panel.sitePoolRequest(context.Background(), site, transport.SitePoolOperationSave)
	shared.PHPForm = ""
	file, err := panel.applySitePool(context.Background(), site, shared)
	if !sitePHPOwnServiceHeldError(err) || file == nil || file.Reason != transport.SiteFileReasonPerSitePHP {
		t.Fatalf("mismatch: %+v, %v", file, err)
	}
	classification, ok := classifySiteFileError(err)
	unit := fmt.Sprintf("celikphp-%d", siteID)
	if !ok || classification.Code != errCodeSitePHPOwnService || classification.Reason != "change" ||
		classification.AdminVars["status"] != "systemctl status "+unit || classification.AdminVars["journal"] != "journalctl -u "+unit ||
		strings.Contains(classification.AdminMessage, "rm -f") || strings.Contains(classification.Message, "celikphp") {
		t.Fatalf("mismatch classified %+v", classification)
	}
	if len(agent.poolRequests) != 0 || len(agent.vhostSockets) != 0 {
		t.Fatalf("the shared form or the vhost was written: pool %#v vhost %#v", agent.poolRequests, agent.vhostSockets)
	}
	if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_version = '8.2' WHERE id = ?`, siteID); err != nil {
		t.Fatal(err)
	}
	// The emergency's move of the site to another version (its source
	// present or removed) moves its own service; the record keeps its own
	// socket, never the shared form's.
	for _, sourceGone := range []bool{false, true} {
		agent.ownWrites = nil
		// R3a part 5: the lock's before-image says the service ran and was
		// enabled (sourceGone false) or was stopped and disabled by its owner
		// (true); the move asks for exactly that again on the new version.
		ownService := transport.EmergencyUnitState{Present: true, Active: !sourceGone, Disabled: sourceGone}
		if err := panel.moveSitePHPVersion(context.Background(), domainID, "8.2", "8.4", sourceGone, ownService); err != nil {
			t.Fatalf("emergency move (source gone %v): %v", sourceGone, err)
		}
		if len(agent.ownWrites) != 1 || agent.ownWrites[0].Operation != transport.SitePoolOperationSwitch || agent.ownWrites[0].NewPHPVersion != "8.4" {
			t.Fatalf("emergency move sent %#v", agent.ownWrites)
		}
		if w := agent.ownWrites[0]; w.OwnServiceStart != !sourceGone || w.OwnServiceEnable != !sourceGone {
			t.Fatalf("emergency move (before %+v) asked start %v enable %v", ownService, w.OwnServiceStart, w.OwnServiceEnable)
		}
		if version, socket := perSiteRecord(t, panel, siteID); version != "8.4" || socket != ownSocket || len(agent.poolRequests) != 0 {
			t.Fatalf("the emergency's move wrote: %q %q %#v", version, socket, agent.poolRequests)
		}
		if _, err := panel.db.GetDB().Exec(`UPDATE sites SET php_version = '8.2' WHERE id = ?`, siteID); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAPerSitePHPSiteIsReadFromItsOwnService(t *testing.T) {
	panel, domainID, siteID, agent := perSitePHPFixture(t)
	site, err := panel.loadSiteFileSite(context.Background(), domainID)
	if err != nil {
		t.Fatal(err)
	}

	// The site configuration page: the own configuration; an owner's line in
	// it is offered keep, take and merge (R3a part 6: each true: take writes
	// CelikPanel's text, checked and reloaded in that site's service alone).
	view, file, err := panel.inspectOtherSiteFile(context.Background(), site, transport.SiteFileKindPHPPool, false)
	if err != nil || file == nil {
		t.Fatalf("inspect: %v", err)
	}
	if len(agent.inspected) != 1 || agent.inspected[0].PHPForm != transport.SitePHPFormPerSite ||
		view.Path != fmt.Sprintf("/etc/celikpanel-php/%d.conf", siteID) || strings.Join(view.Actions, " ") != "keep take merge" || !view.ownPHP {
		t.Fatalf("inspect sent %#v; view %+v", agent.inspected, view)
	}
	// Without the service's unit file the Agent refuses every write but the
	// version choice: nothing that writes is offered (the PHP page's Apply
	// sets the service up again).
	agent.unitGone = true
	if view, _, err = panel.inspectOtherSiteFile(context.Background(), site, transport.SiteFileKindPHPPool, false); err != nil || strings.Join(view.Actions, " ") != "keep merge" {
		t.Fatalf("without the unit file: %v %q", err, view.Actions)
	}
	// An action that is not offered is refused before anything is sent: a
	// "take" posted anyway writes nothing.
	agent.ownWrites = nil
	take := httptest.NewRecorder()
	takeRequest := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/site-config/take", domainID), nil)
	takeRequest = takeRequest.WithContext(context.WithValue(takeRequest.Context(), callerKey, &Caller{ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount}))
	panel.handleOtherSiteFileAction(take, takeRequest, domainID, "take", siteConfigActionRequest{
		Kind: transport.SiteFileKindPHPPool, FileSHA256: strings.Repeat("a", 64), RenderSHA256: strings.Repeat("b", 64)})
	if take.Code != http.StatusConflict || !strings.Contains(take.Body.String(), errCodeSiteConfigNotApplicable) || len(agent.ownWrites) != 0 {
		t.Fatalf("take without the unit file: %d %s, writes %#v", take.Code, take.Body.String(), agent.ownWrites)
	}
	agent.unitGone = false
	for _, offered := range [][]string{{"recreate"}, {"keep", "take", "merge", "recheck"}, {"apply"}} {
		for _, unitThere := range []bool{true, false} {
			got := sitePHPOwnConfigActions(offered, &transport.SitePHPServiceFiles{UnitFile: unitThere})
			for _, action := range got {
				if !unitThere && (action == "take" || action == "recreate" || action == "apply") {
					t.Fatalf("%q offered without the unit file", action)
				}
			}
			if unitThere && len(got) != len(offered) {
				t.Fatalf("%v became %v", offered, got)
			}
		}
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

// R3a: a site whose PHP runs in a service of its own is deleted as any site
// (the Agent's DeleteSite removes that service first,
// TestADeletionRemovesTheSitesOwnPHPServiceBeforeItsAccount); the Panel's
// deletion no longer reads the site's PHP place to refuse it.
func TestAPerSitePHPSiteIsDeletedAsAnySite(t *testing.T) {
	source := readPanelSource(t, "domain_handlers.go")
	if strings.Contains(source, "refuseDeleteOfSiteWithOwnPHP") || strings.Contains(source, "sitePHPPlace(") {
		t.Fatal("the domain deletion still refuses a site whose PHP runs in a service of its own")
	}
}

// R3a part 4 (R3-0's gap): while the site's own PHP service is on the server
// (either of its files), the version it has can be chosen again and another
// version chosen, and a customer's pool save goes to that service: nothing
// is refused, nothing of the shared form or the vhost is written, and the
// record keeps its own socket.
func TestASiteWhoseOwnPHPServiceIsThereTakesEveryChange(t *testing.T) {
	for _, files := range []struct{ unitGone, configGone bool }{{false, false}, {true, false}, {false, true}} {
		panel, domainID, siteID, agent := perSitePHPFixture(t)
		agent.unitGone, agent.configGone = files.unitGone, files.configGone
		ownSocket := fmt.Sprintf("/run/celikphp/%d/php.sock", siteID)

		for _, version := range []string{"8.2", "8.4"} {
			recorder := httptest.NewRecorder()
			panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+version+`"}`, roleAdmin))
			if recorder.Code != http.StatusOK {
				t.Fatalf("%+v %s: answer %d %s", files, version, recorder.Code, recorder.Body.String())
			}
			last := agent.ownWrites[len(agent.ownWrites)-1]
			if last.Operation != transport.SitePoolOperationSwitch || last.NewPHPVersion != version {
				t.Fatalf("%+v %s: sent %#v", files, version, last)
			}
			if got, socket := perSiteRecord(t, panel, siteID); got != version || socket != ownSocket {
				t.Fatalf("%+v %s: record %q %q", files, version, got, socket)
			}
		}
		// A customer's pool save: to the site's own service, the count only.
		recorder := httptest.NewRecorder()
		panel.handleDomainPHPPool(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php/pool", domainID), `{"pool_config":{"pm_max_children":3}}`, roleCustomer))
		last := agent.ownWrites[len(agent.ownWrites)-1]
		if recorder.Code != http.StatusOK || last.Operation != transport.SitePoolOperationSave || last.Values == nil || last.Values.PMMaxChildren != 3 {
			t.Fatalf("%+v customer's pool save: %d %s; sent %#v", files, recorder.Code, recorder.Body.String(), last)
		}
		if len(agent.poolRequests) != 0 || len(agent.vhostSockets) != 0 || len(agent.deleted) != 0 {
			t.Fatalf("%+v: written: pool %#v vhost %#v deleted %#v", files, agent.poolRequests, agent.vhostSockets, agent.deleted)
		}
	}
}

// R3a part 4: with neither file on the server, the PHP settings screen says
// the site has its own service and the pool page says why it cannot read it;
// every write but the version choice is refused "gone" with the way on; the
// version choice (the same version or another) sets the site's own service
// up again, the record keeping its own socket and the vhost unchanged.
func TestAVersionChoiceSetsUpAGoneServiceAgain(t *testing.T) {
	for _, version := range []string{"8.2", "8.4"} {
		panel, domainID, siteID, agent := perSitePHPFixture(t)
		agent.unitGone, agent.configGone = true, true
		site, err := panel.loadSiteFileSite(context.Background(), domainID)
		if err != nil {
			t.Fatal(err)
		}
		_, err = panel.applySitePool(context.Background(), site, panel.sitePoolRequest(context.Background(), site, transport.SitePoolOperationSettings))
		if classification, ok := classifySiteFileError(err); !ok || classification.Code != errCodeSitePHPOwnService || classification.Reason != "gone" ||
			!strings.Contains(classification.Message, "Apply the site's PHP version again") {
			t.Fatalf("settings while gone: %+v %v", classification, err)
		}
		read := httptest.NewRecorder()
		panel.handleDomainPHPPool(read, perSiteRequestAs(http.MethodGet, fmt.Sprintf("/api/v1/domains/%d/php/pool", domainID), "", roleCustomer))
		var body apiErrorBody
		_ = json.Unmarshal(read.Body.Bytes(), &body)
		if read.Code != http.StatusConflict || body.Code != errCodeSitePHPOwnService || body.Reason != "gone" || strings.Contains(read.Body.String(), "celikphp") {
			t.Fatalf("pool page while gone: %d %s", read.Code, read.Body.String())
		}
		settings := httptest.NewRecorder()
		panel.handleDomainPHPSettings(settings, perSiteRequestAs(http.MethodGet, fmt.Sprintf("/api/v1/domains/%d/php", domainID), "", roleAdmin))
		if !strings.Contains(settings.Body.String(), `"own_service":true`) {
			t.Fatalf("settings read: %s", settings.Body.String())
		}

		recorder := httptest.NewRecorder()
		panel.handleDomainPHPSettings(recorder, perSiteRequestAs(http.MethodPost, fmt.Sprintf("/api/v1/domains/%d/php", domainID), `{"php_version":"`+version+`"}`, roleAdmin))
		last := agent.ownWrites[len(agent.ownWrites)-1]
		if recorder.Code != http.StatusOK || last.Operation != transport.SitePoolOperationSwitch || last.NewPHPVersion != version {
			t.Fatalf("%s: answer %d %s; sent %#v", version, recorder.Code, recorder.Body.String(), last)
		}
		if got, socket := perSiteRecord(t, panel, siteID); got != version || socket != fmt.Sprintf("/run/celikphp/%d/php.sock", siteID) {
			t.Fatalf("%s: record %q %q", version, got, socket)
		}
		if len(agent.poolRequests) != 0 || len(agent.vhostSockets) != 0 {
			t.Fatalf("%s: shared form or vhost written: %#v %#v", version, agent.poolRequests, agent.vhostSockets)
		}
	}
}

// On a host that cannot hold a site's own PHP service at all, a version
// choice (the same version or another) and the pool page's save give a site
// whose own service is gone this release's shared pool, record and vhost -
// the pool "create" in the shared form (R3-0's way out).
func TestAVersionChoiceGivesASiteWhoseOwnPHPServiceIsGoneThisReleasesPool(t *testing.T) {
	for _, version := range []string{"8.2", "8.4"} {
		panel, domainID, siteID, agent := perSitePHPFixture(t)
		agent.unitGone, agent.configGone, agent.hostCannot = true, true, true
		agent.poolExists = false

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
	agent.unitGone, agent.configGone, agent.hostCannot = true, true, true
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
	agent.unitGone, agent.configGone, agent.hostCannot = true, true, true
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

// R3-0 fix round, R3a part 5: the emergency's lock does not mask a site's
// own PHP service (it cannot), so its result line names those apart: since
// R3a part 5 stopped and disabled, so they stay stopped across a reboot, and
// the screen's note says that. alpha.155's line (stopped, not locked) is still
// read with its own note. Without such a service the line is exactly the
// earlier one and carries no note.
func TestTheEmergencyLockNamesSitesOwnPHPServicesAsStoppedAndDisabled(t *testing.T) {
	line := emergencyLockText("stopped and locked (masked): ", "", []string{"php8.4-fpm", "celikphp-12", "celikphp-x"})
	if line != "stopped and locked (masked): php8.4-fpm, celikphp-x; stopped and kept from starting at boot (disabled, not masked): celikphp-12" {
		t.Fatalf("line %q", line)
	}
	if note := emergencyEffectNote(emergencyEffectUnits, line); note != "site_php_disabled" {
		t.Fatalf("note %q", note)
	}
	if again := emergencyLockText("already stopped and locked: ", "already ", []string{"php8.4-fpm", "celikphp-12"}); again !=
		"already stopped and locked: php8.4-fpm; already stopped and kept from starting at boot (disabled, not masked): celikphp-12" {
		t.Fatalf("again %q", again)
	}
	earlier := "stopped and locked (masked): php8.4-fpm; stopped, not locked: celikphp-12 (they start again if the server restarts while the emergency lasts)"
	if note := emergencyEffectNote(emergencyEffectUnits, earlier); note != "site_php_not_locked" {
		t.Fatalf("alpha.155's line: note %q", note)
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
