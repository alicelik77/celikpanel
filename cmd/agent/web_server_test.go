package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-055 slice A0: the site orchestrator and its callers reach the web server
// through one adapter; Nginx's generator is its only implementation. These
// tests prove the callers call the adapter, and that the Agent's own adapter
// is the generator exactly as the direct calls were.

type fakeWebServer struct {
	calls       []string
	validateErr error
}

func (f *fakeWebServer) record(call string) { f.calls = append(f.calls, call) }

func (f *fakeWebServer) Render(data services.VhostData) (string, error) {
	f.record("Render " + data.Domain)
	return "rendered " + data.Domain, nil
}

func (f *fakeWebServer) RenderACMENamesBlock(data services.VhostData) (string, error) {
	f.record("RenderACMENamesBlock " + data.Domain)
	return "names block", nil
}

func (f *fakeWebServer) ApplyVhost(domain, config string) error {
	f.record("ApplyVhost " + domain + " " + config)
	return nil
}

func (f *fakeWebServer) ApplyVhostWithCommandRunner(_ context.Context, domain, config string, run services.NginxCommandRunner) error {
	if run == nil {
		return errors.New("no runner")
	}
	f.record("ApplyVhostWithCommandRunner " + domain + " " + config)
	return nil
}

func (f *fakeWebServer) ApplyManagedVhost(item services.ManagedVhostItem) (transport.SiteFileResult, error) {
	f.record("ApplyManagedVhost " + item.Domain)
	return transport.SiteFileResult{Outcome: transport.SiteFileOutcomeWritten}, nil
}

func (f *fakeWebServer) ApplyManagedVhosts(items []services.ManagedVhostItem) ([]transport.SiteFileResult, error) {
	names := make([]string, 0, len(items))
	results := make([]transport.SiteFileResult, 0, len(items))
	for _, item := range items {
		names = append(names, item.Domain)
		results = append(results, transport.SiteFileResult{Outcome: transport.SiteFileOutcomeWritten})
	}
	f.record("ApplyManagedVhosts " + strings.Join(names, ","))
	return results, nil
}

func (f *fakeWebServer) InspectManagedVhost(item services.ManagedVhostItem) (transport.SiteFileResult, string, bool) {
	f.record("InspectManagedVhost " + item.Domain)
	return transport.SiteFileResult{}, "", false
}

func (f *fakeWebServer) RemoveSiteVhost(domain string) (string, error) {
	f.record("RemoveSiteVhost " + domain)
	return "", nil
}

func (f *fakeWebServer) ApplySiteSettingsInclude(request transport.SiteSettingsIncludeRequest) transport.SiteSettingsIncludeResponse {
	f.record("ApplySiteSettingsInclude " + request.Domain)
	return transport.SiteSettingsIncludeResponse{}
}

func (f *fakeWebServer) PublishAppInclude(domain, fileName, _ string) error {
	f.record("PublishAppInclude " + domain + " " + fileName)
	return nil
}

func (f *fakeWebServer) RemoveAppInclude(domain, fileName string) error {
	f.record("RemoveAppInclude " + domain + " " + fileName)
	return nil
}

func (f *fakeWebServer) Validate() error {
	f.record("Validate")
	return f.validateErr
}

func wantCalls(t *testing.T, fake *fakeWebServer, want ...string) {
	t.Helper()
	if strings.Join(fake.calls, "\n") != strings.Join(want, "\n") {
		t.Fatalf("adapter calls = %q, want %q", fake.calls, want)
	}
}

// The Agent's own adapter is Nginx's generator, the same pointer the direct
// calls used; without a generator the callers keep their "not available"
// answers.
func TestWebServerAdapterIsTheNginxGenerator(t *testing.T) {
	generator, err := services.NewNginxGenerator()
	if err != nil {
		t.Fatal(err)
	}
	web, ok := (&Agent{nginxGen: generator}).webServer()
	if !ok {
		t.Fatal("an Agent with a generator must have a web server adapter")
	}
	nginx, isNginx := web.(nginxWebServer)
	if !isNginx || nginx.NginxGenerator != generator {
		t.Fatalf("adapter = %#v, want Nginx's generator %p", web, generator)
	}
	for name, agent := range map[string]*Agent{"no generator": {}, "nil agent": nil} {
		web, ok := agent.webServer()
		if ok {
			t.Errorf("%s: ok = true, want false", name)
		}
		if nginx, isNginx := web.(nginxWebServer); !isNginx || nginx.NginxGenerator != nil {
			t.Errorf("%s: adapter = %#v, want Nginx's with no generator", name, web)
		}
	}
	fake := &fakeWebServer{}
	if web, ok := (&Agent{nginxGen: generator, webAdapter: fake}).webServer(); !ok || web != webServerAdapter(fake) {
		t.Fatalf("a test's adapter must be used: %#v %v", web, ok)
	}
}

// The site orchestrator writes and removes a site's file through the
// adapter.
func TestSiteLifecycleOpsUseTheWebServerAdapter(t *testing.T) {
	fake := &fakeWebServer{}
	ops := (&Agent{webAdapter: fake}).resolvedSiteLifecycleOps()
	if err := ops.applyVhost("one.example.test", "text"); err != nil {
		t.Fatal(err)
	}
	if _, err := ops.applySiteVhost(services.ManagedVhostItem{Domain: "two.example.test"}); err != nil {
		t.Fatal(err)
	}
	if err := ops.removeVhost("three.example.test"); err != nil {
		t.Fatal(err)
	}
	wantCalls(t, fake,
		"ApplyVhost one.example.test text",
		"ApplyManagedVhost two.example.test",
		"RemoveSiteVhost three.example.test",
	)
}

// ApplyVhost(s), the site file screen, the settings precheck, the catalogue
// and the panel certificate reach the adapter.
func TestVhostCallersUseTheWebServerAdapter(t *testing.T) {
	fake := &fakeWebServer{}
	agent := &Agent{webAdapter: fake}

	results, err := applyManagedVhostsFor(agent, []services.ManagedVhostItem{{Domain: "a.example.test"}, {Domain: "b.example.test"}})
	if err != nil || len(results) != 2 {
		t.Fatalf("applyManagedVhostsFor = %v, %v", results, err)
	}
	if _, err := agent.managedVhostItem(&ApplyVhostRequest{Domain: "c.example.test"}, services.VhostData{Domain: "c.example.test"}, "body"); err != nil {
		t.Fatal(err)
	}
	request := validApplyVhostRequest(t)
	rendered, _, err := agent.renderValidatedVhostData(&request)
	if err != nil || rendered.Config != "rendered "+request.Domain {
		t.Fatalf("render = %#v, %v", rendered, err)
	}
	if writer := catalogNginx(agent); writer == nil {
		t.Fatal("the catalogue must get the adapter's include writer")
	} else if err := writer.PublishAppInclude("d.example.test", "app.conf", "body"); err != nil {
		t.Fatal(err)
	}
	if err := panelCertApplyVhost(context.Background(), agent, "panel.example.test", "panel text"); err != nil {
		t.Fatal(err)
	}
	fake.validateErr = errors.New("configuration refused")
	precheck := &ApplyVhostRequest{WebSettings: &transport.SiteWebSettingsRequest{PrecheckNginx: true}}
	if got := agent.precheckSiteWebSettings(precheck); got != nginxFailingBeforeMarker+"configuration refused" {
		t.Fatalf("precheck = %q", got)
	}
	wantCalls(t, fake,
		"ApplyManagedVhosts a.example.test,b.example.test",
		"RenderACMENamesBlock c.example.test",
		"Render "+request.Domain,
		"PublishAppInclude d.example.test app.conf",
		"ApplyVhostWithCommandRunner panel.example.test panel text",
		"Validate",
	)
}

// Without a generator the callers that answered "not available" still do,
// with the same words.
func TestWebServerCallersWithoutAGenerator(t *testing.T) {
	agent := &Agent{}
	if writer := catalogNginx(agent); writer != nil {
		t.Fatalf("catalogue writer = %#v, want none", writer)
	}
	err := panelCertApplyVhost(context.Background(), agent, "panel.example.test", "text")
	if err == nil || err.Error() != "nginx configuration manager is unavailable" {
		t.Fatalf("panel certificate = %v", err)
	}
	precheck := &ApplyVhostRequest{WebSettings: &transport.SiteWebSettingsRequest{PrecheckNginx: true}}
	if got := agent.precheckSiteWebSettings(precheck); got != "" {
		t.Fatalf("precheck without a generator = %q, want none", got)
	}
}

// The site file inspection, the PHP limits include and the removal of an
// application's include reach the adapter too (review of 19 Dec 2026).
func TestInspectionIncludesAndIncludeRemovalUseTheWebServerAdapter(t *testing.T) {
	fake := &fakeWebServer{}
	agent := &Agent{webAdapter: fake}

	request := validApplyVhostRequest(t)
	request.ProbeValidation = false
	var inspected transport.InspectSiteFileResponse
	if err := agent.InspectSiteFile(&request, &inspected); err != nil || inspected.Error != "" {
		t.Fatalf("InspectSiteFile = %v, %q", err, inspected.Error)
	}
	settings := transport.SiteSettingsIncludeRequest{Domain: request.Domain, DomainID: request.DomainID}
	var settingsResp transport.SiteSettingsIncludeResponse
	if err := agent.ApplySiteSettingsIncludeV1(&settings, &settingsResp); err != nil || settingsResp.Error != "" {
		t.Fatalf("ApplySiteSettingsIncludeV1 = %v, %q", err, settingsResp.Error)
	}
	writer := catalogNginx(agent)
	if writer == nil {
		t.Fatal("the catalogue must get the adapter's include writer")
	}
	if err := writer.RemoveAppInclude("e.example.test", "app.conf"); err != nil {
		t.Fatal(err)
	}
	wantCalls(t, fake,
		"Render "+request.Domain,
		"RenderACMENamesBlock "+request.Domain,
		"InspectManagedVhost "+request.Domain,
		"ApplySiteSettingsInclude "+request.Domain,
		"RemoveAppInclude e.example.test app.conf",
	)
}
