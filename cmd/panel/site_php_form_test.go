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

	"github.com/alicelik/celikpanel/internal/core"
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
}

func (a *perSitePHPTestAgent) InspectSitePool(req *transport.SitePoolRequest, resp *transport.InspectSiteFileResponse) error {
	a.mu.Lock()
	a.inspected = append(a.inspected, *req)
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

func TestDeletingAPerSitePHPSiteIsRefusedBeforeAnythingChanges(t *testing.T) {
	panel, _, siteID, _ := perSitePHPFixture(t)
	recorder := httptest.NewRecorder()
	if !panel.refuseDeleteOfSiteWithOwnPHP(recorder, context.Background(), siteID) {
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
	if panel.refuseDeleteOfSiteWithOwnPHP(httptest.NewRecorder(), context.Background(), siteID) {
		t.Fatal("a shared-form site was refused")
	}
	// The deletion asks before the Agent's build is checked or anything is
	// recorded.
	source := readPanelSource(t, "domain_handlers.go")
	refuse := strings.Index(source, "p.refuseDeleteOfSiteWithOwnPHP(w, ctx, siteID)")
	build := strings.Index(source, "p.requireMatchingAgentBuild(ctx)")
	running := strings.Index(source, "p.deletionsRunning.begin(domainID)")
	if refuse < 0 || build < 0 || running < 0 || refuse > build || refuse > running {
		t.Fatalf("the refusal is not before the deletion starts (%d %d %d)", refuse, build, running)
	}
}

func TestAPerSitePHPSiteCountsAsAUserOfItsVersion(t *testing.T) {
	panel, _, _, _ := perSitePHPFixture(t)
	count, lines, err := runtimeVersionBlockers(context.Background(), panel.db.GetDB(), "php-fpm", "8.2")
	if err != nil || count != 1 || len(lines) == 0 {
		t.Fatalf("users of 8.2: %d %v %v", count, lines, err)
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
