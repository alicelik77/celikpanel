package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// D-055 slice A1a, decision 4: the record is the truth. The Agent writes a
// site with the adapter of the web server the request names (the site's
// record), never with the one that happens to be installed, and refuses with
// a code when that one cannot write the site here.

func withWebServerSeams(t *testing.T, installed map[string]bool, apacheSupported bool) {
	t.Helper()
	oldInstalled, oldSupported := webServerInstalled, apacheSystemSupported
	webServerInstalled = func(id string) bool { return installed[id] }
	apacheSystemSupported = func() bool { return apacheSupported }
	t.Cleanup(func() { webServerInstalled, apacheSystemSupported = oldInstalled, oldSupported })
}

func choiceCode(t *testing.T, err error) string {
	t.Helper()
	var choice *webServerChoiceError
	if !errors.As(err, &choice) {
		t.Fatalf("want a web server choice refusal, got %v", err)
	}
	if !strings.Contains(err.Error(), "nothing was written") {
		t.Fatalf("the refusal must say nothing was written: %v", err)
	}
	// D-024 (review 1, S2): who acts and the next step.
	if !strings.Contains(err.Error(), "Who acts: ") || !strings.Contains(err.Error(), "Next: ") {
		t.Fatalf("the refusal must say who acts and the next step: %v", err)
	}
	return choice.Code
}

func TestTheSitesRecordPicksTheWebServerAdapter(t *testing.T) {
	apacheGen, err := services.NewApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	nginxGen, err := services.NewNginxGenerator()
	if err != nil {
		t.Fatal(err)
	}
	agent := &Agent{nginxGen: nginxGen, apacheGen: apacheGen}

	t.Run("empty and nginx are nginx, as before", func(t *testing.T) {
		withWebServerSeams(t, map[string]bool{webServerNginx: true, webServerApache: true}, true)
		for _, id := range []string{"", webServerNginx} {
			web, ok, err := agent.webServerFor(id)
			if err != nil || !ok {
				t.Fatalf("%q: %v %v", id, ok, err)
			}
			if _, isNginx := web.(nginxWebServer); !isNginx || isApache(web) {
				t.Fatalf("%q: want nginx's adapter, got %T", id, web)
			}
		}
	})
	t.Run("nothing installed keeps nginx's own answers", func(t *testing.T) {
		withWebServerSeams(t, map[string]bool{}, true)
		web, ok, err := agent.webServerFor("")
		if err != nil || !ok {
			t.Fatalf("%v %v", ok, err)
		}
		if _, isNginx := web.(nginxWebServer); !isNginx {
			t.Fatalf("want nginx's adapter, got %T", web)
		}
	})
	// Review 1, S8: on a server with nginx, finding nginx is exactly what it
	// was before this slice, whatever else is installed. The odd layout:
	// /usr/sbin/apache2 is there and nginx is not in /usr/sbin or /usr/bin
	// (an owner-built nginx under /usr/local). The site recorded on nginx
	// (or on nothing) still gets nginx's adapter, never a refusal.
	t.Run("nginx outside /usr/sbin and /usr/bin beside Apache is still nginx", func(t *testing.T) {
		withWebServerSeams(t, map[string]bool{webServerApache: true}, true)
		for _, id := range []string{"", webServerNginx} {
			web, ok, err := agent.webServerFor(id)
			if err != nil || !ok {
				t.Fatalf("%q: %v %v", id, ok, err)
			}
			if _, isNginx := web.(nginxWebServer); !isNginx || isApache(web) {
				t.Fatalf("%q: want nginx's adapter, got %T", id, web)
			}
		}
	})
	t.Run("apache is apache", func(t *testing.T) {
		withWebServerSeams(t, map[string]bool{webServerApache: true}, true)
		web, ok, err := agent.webServerFor(webServerApache)
		if err != nil || !ok || !isApache(web) {
			t.Fatalf("want Apache's adapter, got %T %v %v", web, ok, err)
		}
	})
	t.Run("unknown is refused", func(t *testing.T) {
		withWebServerSeams(t, map[string]bool{webServerNginx: true, webServerApache: true}, true)
		for _, id := range []string{"litespeed", "Apache", "nginx ", "caddy"} {
			_, _, err := agent.webServerFor(id)
			if code := choiceCode(t, err); code != transport.SiteWebServerUnknown {
				t.Fatalf("%q: code %s", id, code)
			}
		}
	})
	t.Run("recorded but not installed is refused", func(t *testing.T) {
		withWebServerSeams(t, map[string]bool{webServerNginx: true}, true)
		if code := choiceCode(t, second(agent.webServerFor(webServerApache))); code != transport.SiteWebServerNotInstalled {
			t.Fatalf("apache not installed: code %s", code)
		}
		if code := choiceCode(t, second((&Agent{}).webServerFor(webServerApache))); code != transport.SiteWebServerNotInstalled {
			t.Fatalf("an Agent without Apache's writer: code %s", code)
		}
	})
	t.Run("apache on a system its writer does not support is refused", func(t *testing.T) {
		withWebServerSeams(t, map[string]bool{webServerApache: true}, false)
		if code := choiceCode(t, second(agent.webServerFor(webServerApache))); code != transport.SiteWebServerNotSupported {
			t.Fatalf("code %s", code)
		}
	})
}

func second(_ webServerAdapter, _ bool, err error) error { return err }

// Every feature Apache's writer does not render in this slice is one coded
// refusal naming it, before anything is rendered or written (decision 6).
func TestApacheRefusesEveryRequestPartItDoesNotWrite(t *testing.T) {
	cases := map[string]ApplyVhostRequest{
		services.WebFeatureValidationProbe:  {ProbeValidation: true},
		services.WebFeatureDirectives:       {WebSettings: &transport.SiteWebSettingsRequest{Directives: "add_header X 1;"}},
		services.WebFeaturePageCache:        {WebSettings: &transport.SiteWebSettingsRequest{Settings: transport.SiteWebSettings{PageCache: true}}},
		services.WebFeatureWebSettings:      {WebSettings: &transport.SiteWebSettingsRequest{}},
		services.WebFeatureMailAutoconfig:   {MailAutoconfig: &transport.MailAutoconfigRequest{}},
		services.WebFeatureProtectedFolders: {ProtectedDirs: []transport.SiteProtectedDirRequest{{}}},
		services.WebFeatureRedirects:        {Redirects: []transport.SiteRedirectRequest{{}}},
	}
	for feature, req := range cases {
		req := req
		err := apacheRequestRefusal(&req)
		var refused *services.WebServerFeatureRefusedError
		if !errors.As(err, &refused) || refused.Feature != feature || refused.Server != webServerApache {
			t.Fatalf("%s: want its coded refusal, got %v", feature, err)
		}
		if !strings.HasPrefix(err.Error(), transport.SiteWebServerFeatureRefused) || !strings.Contains(err.Error(), "nothing was written") ||
			!strings.Contains(err.Error(), "Who acts: ") || !strings.Contains(err.Error(), "Next: ") {
			t.Fatalf("%s: %v", feature, err)
		}
	}
	if err := apacheRequestRefusal(&ApplyVhostRequest{Domain: "a.example"}); err != nil {
		t.Fatalf("a plain site must not be refused: %v", err)
	}

	web := apacheWebServer{}
	if got := web.ApplySiteSettingsInclude(transport.SiteSettingsIncludeRequest{Domain: "a.example"}); got.Outcome != transport.SiteSettingsIncludeRefused ||
		!strings.Contains(got.Error, services.WebFeaturePHPLimits) {
		t.Fatalf("the PHP limits include must be refused: %+v", got)
	}
	for name, err := range map[string]error{
		"publish application include": web.PublishAppInclude("a.example", "app", "x"),
		"remove application include":  web.RemoveAppInclude("a.example", "app"),
	} {
		var refused *services.WebServerFeatureRefusedError
		if !errors.As(err, &refused) || refused.Feature != services.WebFeatureAppInclude {
			t.Fatalf("%s: %v", name, err)
		}
	}
	for name, err := range map[string]error{
		"apply vhost":             web.ApplyVhost("a.example", "x"),
		"apply vhost with runner": web.ApplyVhostWithCommandRunner(context.Background(), "a.example", "x", nil),
	} {
		var refused *services.WebServerFeatureRefusedError
		if !errors.As(err, &refused) || refused.Feature != services.WebFeaturePanelCertificate {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
