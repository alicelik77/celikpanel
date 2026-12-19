package services

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Apache's site writer (D-055, A1a): one render case per item of the
// brief's decision 6, one refusal per refused feature, and the shared
// engine's put-back with Apache's profile.

func apacheTestData(domain string) VhostData {
	return VhostData{
		SiteID: 7, Domain: domain, ProjectType: "php", PHPSocket: "/run/php/php8.4-fpm-site7.sock",
		DocumentRoot:      "/var/www/celikpanel/sites/" + domain + "/public_html",
		ACMEChallengeRoot: testACMEChallengeRoot, SSLType: "none",
		ServerNames: []string{domain, "www." + domain},
	}
}

func apacheTLS(data VhostData) VhostData {
	data.SSLType = "letsencrypt"
	data.SSLCert = "/etc/letsencrypt/live/" + data.Domain + "/fullchain.pem"
	data.SSLKey = "/etc/letsencrypt/live/" + data.Domain + "/privkey.pem"
	return data
}

func renderApache(t *testing.T, data VhostData) string {
	t.Helper()
	ag, err := NewApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	text, err := ag.Render(data)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func mustContain(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Fatalf("missing %q in:\n%s", part, text)
		}
	}
}

func mustNotContain(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if strings.Contains(text, part) {
			t.Fatalf("unexpected %q in:\n%s", part, text)
		}
	}
}

// virtualHosts splits a render into its virtual hosts.
func virtualHosts(text string) []string {
	var hosts []string
	for _, part := range strings.Split(text, "<VirtualHost ")[1:] {
		end := strings.Index(part, "</VirtualHost>")
		hosts = append(hosts, "<VirtualHost "+part[:end])
	}
	return hosts
}

func TestApachePHPSiteIsolationAndHandOff(t *testing.T) {
	text := renderApache(t, apacheTestData("a.example"))
	hosts := virtualHosts(text)
	if len(hosts) != 1 || !strings.HasPrefix(hosts[0], "<VirtualHost *:80>") {
		t.Fatalf("want one port-80 virtual host, got %d:\n%s", len(hosts), text)
	}
	mustContain(t, hosts[0],
		"ServerName a.example\n", "ServerAlias www.a.example\n",
		"DocumentRoot /var/www/celikpanel/sites/a.example/public_html\n",
		"<Directory /var/www/celikpanel/sites/a.example>\n        Options None\n        AllowOverride None\n        Require all denied\n",
		"<Directory /var/www/celikpanel/sites/a.example/public_html>\n        Options None\n        AllowOverride None\n        Require all granted\n        DirectoryIndex index.php index.html index.htm\n        CGIPassAuth On\n    </Directory>\n",
		"<FilesMatch \"\\.php$\">\n        <If \"-f %{REQUEST_FILENAME}\">\n            SetHandler \"proxy:unix:/run/php/php8.4-fpm-site7.sock|fcgi://localhost\"\n",
		"RewriteCond %{REQUEST_URI} !\\.php$\n",
		"RewriteCond %{DOCUMENT_ROOT}%{REQUEST_URI} !-f\n",
		"RewriteCond %{DOCUMENT_ROOT}%{REQUEST_URI} !-d\n",
		"RewriteRule ^ /index.php [L,NS]\n",
		"<LocationMatch \"/\\.(?!well-known)\">\n        Require all denied\n",
		"ErrorLog /var/log/apache2/a.example-error.log\n",
		"CustomLog /var/log/apache2/a.example-access.log combined\n",
		"IncludeOptional "+ApachePanelManagedDir("a.example")+"/*.conf\n",
		"IncludeOptional "+ApacheOwnerIncludeDir("a.example")+"/*.conf\n",
	)
	// Nothing a site's file could use to change what Apache does.
	mustNotContain(t, text, "AllowOverrideList", "FollowSymLinks", "SymLinksIfOwnerMatch", "Indexes", "ExecCGI",
		"Includes", "MultiViews", "AllowOverride All", "AllowOverride FileInfo", "proxy:http", "ProxyPass", "[P")
	// No rewrite inside a Directory or Location (it would need a link option).
	for _, section := range strings.Split(text, "<Directory")[1:] {
		body := section[:strings.Index(section, "</Directory>")]
		mustNotContain(t, body, "Rewrite")
	}
	// The front controller (the only rewrite without a www choice) leaves the
	// validation path alone.
	if strings.Count(text, "RewriteCond %{REQUEST_URI} !^/\\.well-known/acme-challenge/") != 1 {
		t.Fatalf("every rewrite must exempt the ACME path:\n%s", text)
	}
}

func TestApacheStaticSiteRefusesPHPAndDotfiles(t *testing.T) {
	data := apacheTestData("s.example")
	data.ProjectType = "static"
	data.PHPSocket = ""
	text := renderApache(t, data)
	mustContain(t, text,
		"DirectoryIndex index.html index.htm\n",
		"<FilesMatch \"\\.(php|phtml|phps|php[0-9])$\">\n        Require all denied\n",
		"<LocationMatch \"/\\.(?!well-known)\">\n        Require all denied\n",
	)
	mustNotContain(t, text, "SetHandler", "index.php", "CGIPassAuth")
}

// Review 1, S7: a page text goes into an ErrorDocument string (ap_expr): a
// %, $, \, double quote or line break in it is refused, never written.
func TestApachePageTextsAreRefusedWhenApacheWouldReadThemAsMore(t *testing.T) {
	for name, page := range apachePages {
		if err := apacheSafePageText(page.marker, page.retry, htmlCharacterReferences(page.html)); err != nil {
			t.Fatalf("%s: CelikPanel's own page is refused: %v", name, err)
		}
	}
	for _, bad := range []string{"50% off", "%{HTTP_HOST}", "cost $1", `a\b`, `say "hi"`, "two\nlines"} {
		if err := apacheSafePageText("m", "60", bad); err == nil {
			t.Fatalf("%q must be refused", bad)
		}
	}
	for _, retry := range []string{"", "1h", "60\n"} {
		if err := apacheSafePageText("m", retry, "ok"); err == nil {
			t.Fatalf("Retry-After %q must be refused", retry)
		}
	}
	if err := apacheSafePageText("a\nb", "60", "ok"); err == nil {
		t.Fatal("a marker with a line break must be refused")
	}
	saved := apachePages["suspended"]
	t.Cleanup(func() { apachePages["suspended"] = saved })
	apachePages["suspended"] = struct{ marker, retry, html string }{saved.marker, saved.retry, "<p>100%{HTTP_COOKIE}</p>"}
	data := apacheTestData("p.example")
	data.Suspended = true
	gen, err := NewApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gen.Render(data); err == nil || !strings.Contains(err.Error(), "ErrorDocument") {
		t.Fatalf("a page text with %% must refuse the render, got %v", err)
	}
}

func TestApacheWWWChoiceAndForcedHTTPSWithHSTSAndHTTP2(t *testing.T) {
	data := apacheTLS(apacheTestData("w.example"))
	data.RedirectWWW = true
	data.ForceHTTPS = true
	data.HSTSEnabled = true
	data.HSTSMaxAge = 31536000
	text := renderApache(t, data)
	hosts := virtualHosts(text)
	if len(hosts) != 2 {
		t.Fatalf("want HTTP and HTTPS virtual hosts:\n%s", text)
	}
	http, https := hosts[0], hosts[1]
	mustContain(t, http,
		"RewriteCond %{SERVER_NAME} =w.example [NC]\n",
		"RewriteRule ^/(.*)$ https://www.w.example/$1 [R=301,L]\n",
		"RewriteRule ^/(.*)$ https://%{SERVER_NAME}/$1 [R=301,L]\n",
		"IncludeOptional "+ApachePanelManagedDir("w.example")+"/*.conf\n",
	)
	// The block that only redirects serves no content and reads no owner include.
	mustNotContain(t, http, "public_html", "SetHandler", ApacheOwnerIncludeDir("w.example"), "CustomLog")
	mustContain(t, https,
		"<VirtualHost *:443>",
		"SSLEngine on\n",
		"SSLCertificateFile /etc/letsencrypt/live/w.example/fullchain.pem\n",
		"SSLCertificateKeyFile /etc/letsencrypt/live/w.example/privkey.pem\n",
		"SSLProtocol -all +TLSv1.2 +TLSv1.3\n",
		"SSLCipherSuite ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305\n",
		"SSLHonorCipherOrder off\n", "SSLSessionTickets off\n",
		"Protocols h2 http/1.1\n",
		"Header always set Strict-Transport-Security \"max-age=31536000\"\n",
		"RewriteRule ^/(.*)$ https://www.w.example/$1 [R=301,L]\n",
		"SetHandler \"proxy:unix:/run/php/php8.4-fpm-site7.sock|fcgi://localhost\"",
		"IncludeOptional "+ApacheOwnerIncludeDir("w.example")+"/*.conf\n",
	)
	// HSTS off clears a cached decision.
	data.HSTSEnabled, data.HSTSMaxAge = false, 0
	mustContain(t, renderApache(t, data), "Header always set Strict-Transport-Security \"max-age=0\"\n")
	// Without forced HTTPS the HTTP block serves the site and www keeps http.
	data.ForceHTTPS = false
	http = virtualHosts(renderApache(t, data))[0]
	mustContain(t, http, "RewriteRule ^/(.*)$ http://www.w.example/$1 [R=301,L]\n", "public_html", "SetHandler")
}

func TestApacheForwardingOnlySite(t *testing.T) {
	data := apacheTestData("f.example")
	data.ProjectType, data.PHPSocket = "forwarding", ""
	data.ForwardTo, data.ForwardCode = "https://target.example/base", 302
	text := renderApache(t, data)
	mustContain(t, text,
		"RewriteCond %{REQUEST_URI} !^/\\.well-known/acme-challenge/\n    RewriteRule ^(.*)$ https://target.example/base$1 [R=302,L]\n",
		"IncludeOptional "+ApacheOwnerIncludeDir("f.example")+"/*.conf\n",
	)
	mustNotContain(t, text, "public_html", "SetHandler")
	tls := apacheTLS(data)
	tls.ForceHTTPS = true
	hosts := virtualHosts(renderApache(t, tls))
	if len(hosts) != 2 {
		t.Fatal("want two virtual hosts")
	}
	mustContain(t, hosts[0], "RewriteRule ^/(.*)$ https://%{SERVER_NAME}/$1 [R=301,L]\n")
	mustNotContain(t, hosts[0], "target.example", ApacheOwnerIncludeDir("f.example"))
	mustContain(t, hosts[1], "RewriteRule ^(.*)$ https://target.example/base$1 [R=302,L]\n")
}

func TestApachePagesAnswer503WithTheirHeaders(t *testing.T) {
	for _, page := range []struct {
		name   string
		set    func(*VhostData)
		marker string
		retry  string
		text   string
	}{
		{"suspended", func(d *VhostData) { d.Suspended = true; d.Maintenance = true }, "celikpanel-suspended", "86400", "This site is suspended"},
		{"maintenance", func(d *VhostData) { d.Maintenance = true; d.TrafficLimited = true }, "celikpanel-maintenance", "3600", "temporarily under maintenance"},
		{"traffic", func(d *VhostData) { d.TrafficLimited = true }, "celikpanel-traffic-limit", "3600", "used its monthly traffic"},
	} {
		t.Run(page.name, func(t *testing.T) {
			data := apacheTLS(apacheTestData("p.example"))
			page.set(&data)
			text := renderApache(t, data)
			hosts := virtualHosts(text)
			if len(hosts) != 2 {
				t.Fatalf("want HTTP and HTTPS page hosts:\n%s", text)
			}
			for _, host := range hosts {
				mustContain(t, host, "# "+page.marker, "ErrorDocument 503 \"<!doctype html>", page.text,
					"Header always set Retry-After \""+page.retry+"\"\n", "Header always set Cache-Control \"no-store\"\n",
					"RewriteCond %{REQUEST_URI} !^/\\.well-known/acme-challenge/\n    RewriteRule ^ - [R=503,L]\n",
					"IncludeOptional "+ApachePanelManagedDir("p.example")+"/*.conf\n")
				// Nothing of the customer: no document root, no PHP, no owner include.
				mustNotContain(t, host, "public_html", "SetHandler", ApacheOwnerIncludeDir("p.example"))
				line := host[strings.Index(host, "ErrorDocument 503 \""):]
				line = line[:strings.Index(line, "\n")]
				if strings.Count(line, "\"") != 2 {
					t.Fatalf("the page must not carry a double quote: %s", line)
				}
				for _, r := range line {
					if r > 0x7e {
						t.Fatalf("the page must be ASCII: %s", line)
					}
				}
			}
		})
	}
	data := apacheTestData("p.example")
	data.Suspended = true
	mustContain(t, renderApache(t, data), "Bu site ask&#305;ya al&#305;nm&#305;&#351;t&#305;r.")
}

func TestApacheValidationOnlyNamesBlock(t *testing.T) {
	data := apacheTestData("n.example")
	data.ACMEChallengeNames = []string{"mail.n.example", "autoconfig.n.example"}
	text := renderApache(t, data)
	ag, _ := NewApacheGenerator()
	block, err := ag.RenderACMENamesBlock(data)
	if err != nil || block == "" || !strings.Contains(text, block) {
		t.Fatalf("the named block must be what Render writes (%v):\n%s", err, block)
	}
	mustContain(t, block, "<VirtualHost *:80>", "ServerName mail.n.example\n", "ServerAlias autoconfig.n.example\n",
		"IncludeOptional "+ApachePanelManagedDir("n.example")+"/*.conf\n", "RewriteRule ^ - [R=404,L]\n")
	mustNotContain(t, block, "public_html", "SetHandler")
	data.ACMEChallengeNames = nil
	if block, _ := ag.RenderACMENamesBlock(data); block != "" {
		t.Fatal("no names, no block")
	}
}

func TestApacheChallengeFileIsAnAliasToTheRootOwnedRoot(t *testing.T) {
	text := renderApacheChallengeFile("c.example", testACMEChallengeRoot, false)
	mustContain(t, text,
		"Alias /.well-known/acme-challenge/ "+testACMEChallengeRoot+"/.well-known/acme-challenge/\n",
		"<Directory "+testACMEChallengeRoot+"/.well-known/acme-challenge>\n    Options None\n    AllowOverride None\n    Require all granted\n    ForceType text/plain\n</Directory>\n")
	mustNotContain(t, text, "public_html")
}

func TestApacheRefusesEveryFeatureItDoesNotRender(t *testing.T) {
	base := apacheTestData("r.example")
	cases := map[string]func(*VhostData){
		WebFeatureProjectType + " node":        func(d *VhostData) { d.ProjectType = "node"; d.AppPort = 3000 },
		WebFeatureProjectType + " service_app": func(d *VhostData) { d.ProjectType = "service_app" },
		WebFeatureProjectType + " runtime_app": func(d *VhostData) { d.ProjectType = "runtime_app" },
		WebFeatureProxy:                        func(d *VhostData) { d.ProjectType = "proxy"; d.ForwardTo = "http://127.0.0.1:9000" },
		WebFeatureProtectedFolders:             func(d *VhostData) { d.ProtectedDirs = []SiteProtectedDir{{ID: 1, Path: "/admin"}} },
		WebFeatureRedirects:                    func(d *VhostData) { d.Redirects = []SiteRedirect{{Source: "/a", Target: "/b", Code: 301}} },
		WebFeatureWebSettings + " include":     func(d *VhostData) { d.SiteInclude = true },
		WebFeatureWebSettings + " index":       func(d *VhostData) { d.IndexFiles = "start.php" },
		WebFeatureMailAutoconfig:               func(d *VhostData) { d.MailAutoconfig = &MailAutoconfig{MailHost: "mail.r.example"} },
		WebFeatureForwardTarget + " query":     func(d *VhostData) { d.ProjectType = "forwarding"; d.ForwardTo = "https://t.example/?a=b" },
		WebFeatureForwardTarget + " percent":   func(d *VhostData) { d.ProjectType = "forwarding"; d.ForwardTo = "https://t.example/a%20b" },
	}
	ag, _ := NewApacheGenerator()
	for name, set := range cases {
		t.Run(name, func(t *testing.T) {
			data := base
			set(&data)
			_, err := ag.Render(data)
			var refused *WebServerFeatureRefusedError
			if !errors.As(err, &refused) || refused.Feature != strings.Fields(name)[0] || refused.Server != "apache" {
				t.Fatalf("want a coded refusal naming %s, got %v", name, err)
			}
			if !strings.Contains(err.Error(), transport.SiteWebServerFeatureRefused) {
				t.Fatalf("the refusal must carry its code: %v", err)
			}
			if _, err := ag.RenderACMENamesBlock(data); !errors.As(err, &refused) {
				t.Fatalf("the names block must refuse the same data: %v", err)
			}
		})
	}
	// An item that carries a part Apache does not render is refused by the
	// engine as a whole, before anything is read or written.
	h := newApacheHarness(t)
	for name, item := range map[string]ManagedVhostItem{
		WebFeatureTrafficLog:      {Domain: "r.example", Body: "x", TrafficLog: &TrafficLogItem{DomainID: 1}},
		WebFeatureWebSettings:     {Domain: "r.example", Body: "x", SiteParts: []SitePart{}},
		WebFeatureValidationProbe: {Domain: "r.example", Body: "x", Probe: &ValidationProbe{SiteNames: []string{"r.example"}}},
	} {
		_, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{item})
		var refused *WebServerFeatureRefusedError
		if !errors.As(err, &refused) || refused.Feature != name {
			t.Fatalf("%s: want a coded refusal, got %v", name, err)
		}
	}
	if h.validates != 0 || h.reloads != 0 {
		t.Fatal("a refusal must not validate or reload")
	}
	if _, err := os.Lstat(ApacheSiteVhostPath("r.example")); !os.IsNotExist(err) {
		t.Fatal("a refusal must write nothing")
	}
}

type apacheHarness struct {
	t         *testing.T
	ag        *ApacheGenerator
	validates int
	reloads   int
	refuse    error
}

func newApacheHarness(t *testing.T) *apacheHarness {
	t.Helper()
	previous := apacheDir
	apacheDir = t.TempDir()
	t.Cleanup(func() { apacheDir = previous })
	ag, err := NewApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	h := &apacheHarness{t: t, ag: ag}
	ag.SetApacheCommands(func() error {
		h.validates++
		return h.refuse
	}, func() error {
		h.reloads++
		return nil
	}, func() string { return transport.SiteFileServiceActiveTrue })
	return h
}

func (h *apacheHarness) item(data VhostData, trigger string) ManagedVhostItem {
	h.t.Helper()
	body, err := h.ag.Render(data)
	if err != nil {
		h.t.Fatal(err)
	}
	return ManagedVhostItem{Domain: data.Domain, Body: body, Trigger: trigger, ACMEChallengeRoot: data.ACMEChallengeRoot}
}

func TestApacheEngineWritesEnablesAndIsIdempotent(t *testing.T) {
	h := newApacheHarness(t)
	item := h.item(apacheTestData("e.example"), transport.SiteFileTriggerCreate)
	result, err := h.ag.ApplyManagedVhost(item)
	if err != nil || result.Outcome != transport.SiteFileOutcomeWritten || result.Kind != transport.SiteFileKindApacheVhost {
		t.Fatalf("create: %+v %v", result, err)
	}
	if result.Path != filepath.Join(apacheDir, "sites-available", "e.example.conf") || result.Enabled != "link" {
		t.Fatalf("paths: %+v", result)
	}
	if target, err := os.Readlink(filepath.Join(apacheDir, "sites-enabled", "e.example.conf")); err != nil || target != result.Path {
		t.Fatalf("enabled link: %q %v", target, err)
	}
	written, _ := os.ReadFile(result.Path)
	if !SealedUnchanged(written) {
		t.Fatal("the file must carry the render header")
	}
	if info, _ := os.Stat(result.Path); info.Mode().Perm() != managedSiteFileNewMode {
		t.Fatalf("mode %v, want %v", info.Mode().Perm(), managedSiteFileNewMode)
	}
	challenge, _ := os.ReadFile(apacheChallengeFilePath("e.example"))
	if !strings.Contains(string(challenge), "Alias /.well-known/acme-challenge/") {
		t.Fatalf("challenge file: %s", challenge)
	}
	if h.validates != 1 || h.reloads != 1 {
		t.Fatalf("one validation and one reload, got %d %d", h.validates, h.reloads)
	}
	item.Trigger = transport.SiteFileTriggerChange
	again, err := h.ag.ApplyManagedVhost(item)
	if err != nil || again.Outcome != transport.SiteFileOutcomeUnchanged || h.reloads != 1 {
		t.Fatalf("the same render must change nothing: %+v %v reloads=%d", again, err, h.reloads)
	}
	// The pending file's name is not what Apache's includes read.
	if strings.HasSuffix(SiteFilePendingSuffix, ".conf") {
		t.Fatal("the pending suffix must not end in .conf")
	}
}

func TestApacheEnginePutsEveryFileBackWhenApacheRefuses(t *testing.T) {
	h := newApacheHarness(t)
	first := h.item(apacheTestData("one.example"), transport.SiteFileTriggerCreate)
	if _, err := h.ag.ApplyManagedVhost(first); err != nil {
		t.Fatal(err)
	}
	path := ApacheSiteVhostPath("one.example")
	before, _ := os.ReadFile(path)
	changed := apacheTestData("one.example")
	changed.ServerNames = []string{"one.example"}
	second := h.item(apacheTestData("two.example"), transport.SiteFileTriggerCreate)
	h.refuse = &ApacheConfigRefusedError{Output: "AH00526: Syntax error on line 3 of /etc/apache2/celikpanel-sites.d/one.example/bad.conf:\nInvalid command 'Nope'", Cause: errors.New("exit status 1")}
	results, err := h.ag.ApplyManagedVhosts([]ManagedVhostItem{h.item(changed, transport.SiteFileTriggerChange), second})
	var restored *VhostRestoredError
	if !errors.As(err, &restored) || restored.Server != "apache" {
		t.Fatalf("want a confirmed put-back, got %v", err)
	}
	for _, result := range results {
		if result.Outcome != transport.SiteFileOutcomeFailed || result.Reason != transport.SiteFileReasonApacheRefused ||
			!strings.Contains(result.Detail, "AH00526") || result.Restore != transport.SiteFileRestoreConfirmed {
			t.Fatalf("result: %+v", result)
		}
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Fatal("the first site's file must be put back byte for byte")
	}
	if _, err := os.Lstat(ApacheSiteVhostPath("two.example")); !os.IsNotExist(err) {
		t.Fatal("the new site's file must be gone")
	}
	if _, err := os.Lstat(filepath.Join(apacheDir, "sites-enabled", "two.example.conf")); !os.IsNotExist(err) {
		t.Fatal("the new site's link must be gone")
	}
	if !strings.Contains(err.Error(), "apache2 was not reloaded, because apache2ctl -t refuses the configuration elsewhere") {
		t.Fatalf("words: %v", err)
	}
}

func TestApacheEngineKeepsAHandChangedFile(t *testing.T) {
	h := newApacheHarness(t)
	item := h.item(apacheTestData("k.example"), transport.SiteFileTriggerCreate)
	if _, err := h.ag.ApplyManagedVhost(item); err != nil {
		t.Fatal(err)
	}
	path := ApacheSiteVhostPath("k.example")
	edited := []byte("# my own\n<VirtualHost *:80>\n</VirtualHost>\n")
	if err := os.WriteFile(path, edited, 0o640); err != nil {
		t.Fatal(err)
	}
	changed := apacheTestData("k.example")
	changed.ServerNames = []string{"k.example"}
	result, err := h.ag.ApplyManagedVhost(h.item(changed, transport.SiteFileTriggerChange))
	if err != nil || result.Outcome != transport.SiteFileOutcomeKept || result.PendingPath != path+SiteFilePendingSuffix {
		t.Fatalf("kept: %+v %v", result, err)
	}
	if now, _ := os.ReadFile(path); string(now) != string(edited) {
		t.Fatal("the owner's file must stay as it is")
	}
	inspected, diff, _ := h.ag.InspectManagedVhost(h.item(changed, transport.SiteFileTriggerChange))
	if inspected.Kind != transport.SiteFileKindApacheVhost || inspected.State != transport.SiteFileUnknownOrigin || diff == "" {
		t.Fatalf("inspect: %+v", inspected)
	}
}

func TestApacheRemovalPutsBackOnRefusalAndRemovesOtherwise(t *testing.T) {
	h := newApacheHarness(t)
	if _, err := h.ag.ApplyManagedVhost(h.item(apacheTestData("d.example"), transport.SiteFileTriggerCreate)); err != nil {
		t.Fatal(err)
	}
	path := ApacheSiteVhostPath("d.example")
	link := filepath.Join(apacheDir, "sites-enabled", "d.example.conf")
	before, _ := os.ReadFile(path)
	h.refuse = &ApacheConfigRefusedError{Output: "AH00526: Syntax error", Cause: errors.New("exit status 1")}
	if _, err := h.ag.RemoveSiteVhost("d.example"); err == nil {
		t.Fatal("a refused removal must fail")
	}
	if now, _ := os.ReadFile(path); string(now) != string(before) {
		t.Fatal("the file must be put back")
	}
	if target, err := os.Readlink(link); err != nil || target != path {
		t.Fatal("the link must be put back")
	}
	h.refuse = nil
	if _, err := h.ag.RemoveSiteVhost("d.example"); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{path, link, apacheChallengeFilePath("d.example"), ApachePanelManagedDir("d.example"), ApacheOwnerIncludeDir("d.example")} {
		if _, err := os.Lstat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s must be gone", gone)
		}
	}
}
