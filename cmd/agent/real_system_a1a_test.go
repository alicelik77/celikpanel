//go:build linux && realsystem

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Real-system evidence for D-055 slice A1a (Apache writes static and PHP
// sites): run only inside a disposable QEMU guest booted from a Debian 13 or
// Ubuntu 26.04 cloud image whose only route out is to its package mirrors,
// with apache2 and php-fpm installed from them (never mod_php), build tag
// realsystem plus CELIKPANEL_REAL_SYSTEM_A1A=1 and the marker file below.
// Never run it on an installed server. It drives the Agent's own code: the
// readiness step, the Agent's account and PHP-FPM pool writers, and
// Agent.ApplyVhost with the site recorded on Apache; every claim is proved by
// a request to the guest's own loopback. Each check a to h is reported in
// CELIKPANEL_A1A_REPORT; a failed check is an error, the others still run.
//
// A1a gerçek sistem kanıtı; yalnız atılabilir sanal makinede.

const a1aMarker = "/etc/celikpanel-a1a-lab"

type a1aSite struct {
	domain, user, home, docroot, socket string
	siteID, domainID                    int
	req                                 ApplyVhostRequest
}

type a1aRun struct {
	t       *testing.T
	agent   *Agent
	php     string
	report  *os.File
	failed  map[string]bool
	mu      sync.Mutex
	evident map[string][]string
}

func (r *a1aRun) note(check, format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	r.mu.Lock()
	r.evident[check] = append(r.evident[check], line)
	r.mu.Unlock()
	fmt.Fprintf(r.report, "%s: %s\n", check, line)
}

func (r *a1aRun) fail(check, format string, args ...any) {
	r.t.Helper()
	line := fmt.Sprintf(format, args...)
	r.mu.Lock()
	r.failed[check] = true
	r.mu.Unlock()
	fmt.Fprintf(r.report, "%s: FAIL %s\n", check, line)
	r.t.Errorf("%s: %s", check, line)
}

func a1aCommand(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}

// a1aGet is one request to the guest's loopback with the Host given; no
// redirect is followed.
func a1aGet(method, scheme, host, path string) (int, http.Header, string, error) {
	return a1aRequest(method, scheme, host, path, nil, 10*time.Second)
}

// a1aRequest is a1aGet with request headers and a timeout.
func a1aRequest(method, scheme, host, path string, header http.Header, timeout time.Duration) (int, http.Header, string, error) {
	port := "80"
	if scheme == "https" {
		port = "443"
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, "127.0.0.1:"+port)
		},
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true, ServerName: host}, // lab: self-signed
		DisableKeepAlives: true,
	}
	client := &http.Client{Transport: transport, Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequest(method, scheme+"://"+host+path, nil)
	if err != nil {
		return 0, nil, "", err
	}
	for key, values := range header {
		req.Header[key] = values
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, resp.Header, string(body), nil
}

func a1aWrite(t *testing.T, path, text, owner string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	if owner != "" {
		if out, err := exec.Command("chown", owner, path).CombinedOutput(); err != nil {
			t.Fatalf("chown %s: %s", path, out)
		}
	}
}

func a1aCreation(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// a1aMakeSite makes a site the way CreateSite does it (home, mark, account,
// ownership, hosting layout, pool), with the Agent's own writers.
func (r *a1aRun) makeSite(siteID, domainID int, domain, projectType string) *a1aSite {
	t := r.t
	t.Helper()
	home, err := hostingpath.SiteHome(domain)
	if err != nil {
		t.Fatal(err)
	}
	docroot, err := hostingpath.DocumentRoot(domain)
	if err != nil {
		t.Fatal(err)
	}
	site := &a1aSite{domain: domain, user: services.SiteUsername(domain), home: home, docroot: docroot,
		siteID: siteID, domainID: domainID}
	if err := os.MkdirAll(home, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := writeSiteHomeMark(home, siteHomeMark{DomainID: domainID, Creation: a1aCreation(t)}); err != nil {
		t.Fatalf("mark %s: %v", home, err)
	}
	if err := os.MkdirAll(docroot, 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := r.agent.userManager.CreateUser(site.user, home, a1aCreation(t)); err != nil {
		t.Fatalf("account %s: %v", site.user, err)
	}
	if err := r.agent.userManager.SetOwnership(home, site.user); err != nil {
		t.Fatal(err)
	}
	if err := applyHostingLayout(docroot, site.user); err != nil {
		t.Fatalf("layout %s: %v", docroot, err)
	}
	if projectType == "php" {
		socket, err := r.agent.phpManager.CreatePool(siteID, site.user, r.php)
		if err != nil {
			t.Fatalf("pool of %s: %v", domain, err)
		}
		site.socket = socket
	}
	site.req = ApplyVhostRequest{
		SiteID: siteID, SubscriptionID: 1, DomainID: domainID, Domain: domain,
		ServerNames: []string{domain, "www." + domain}, DocumentRoot: docroot, PHPSocket: site.socket,
		SSLType: "none", ProjectType: projectType, WebServer: webServerApache,
		FileTrigger: transport.SiteFileTriggerCreate,
	}
	return site
}

func (r *a1aRun) apply(site *a1aSite) (*transport.SiteFileResult, error) {
	var resp ApplyVhostResponse
	req := site.req
	if err := r.agent.ApplyVhost(&req, &resp); err != nil {
		return nil, err
	}
	site.req.FileTrigger = transport.SiteFileTriggerChange
	if resp.Error != "" {
		return resp.File, fmt.Errorf("%s", resp.Error)
	}
	return resp.File, nil
}

// a1aCertificate writes a self-signed certificate for the names where the
// Agent's validation accepts a site's certificate (lab only, no CA).
func a1aCertificate(t *testing.T, domain string) (string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: domain},
		DNSNames: []string{domain, "www." + domain}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(legacyCertbotConfigDir, "live", domain)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cert, priv := filepath.Join(dir, "fullchain.pem"), filepath.Join(dir, "privkey.pem")
	a1aWrite(t, cert, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), "", 0o644)
	a1aWrite(t, priv, string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})), "", 0o600)
	return cert, priv
}

func a1aSHA(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return "absent"
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestA1AApacheRealSystem(t *testing.T) {
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_A1A") != "1" {
		t.Skip("real-system A1a run only in the disposable lab guest")
	}
	if _, err := os.Stat(a1aMarker); err != nil {
		t.Fatalf("refusing to run outside the disposable lab guest (marker %s missing)", a1aMarker)
	}
	reportPath := os.Getenv("CELIKPANEL_A1A_REPORT")
	if reportPath == "" {
		reportPath = "/var/tmp/a1a-report.txt"
	}
	report, err := os.Create(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	defer report.Close()
	versions, _ := filepath.Glob("/etc/php/*/fpm")
	if len(versions) != 1 {
		t.Fatalf("want exactly one PHP-FPM version, got %v", versions)
	}
	php := filepath.Base(filepath.Dir(versions[0]))
	apacheGen, err := newAgentApacheGenerator()
	if err != nil {
		t.Fatal(err)
	}
	phpManager, err := services.NewPHPFPMManager()
	if err != nil {
		t.Fatal(err)
	}
	r := &a1aRun{t: t, php: php, report: report, failed: map[string]bool{}, evident: map[string][]string{},
		agent: &Agent{apacheGen: apacheGen, phpManager: phpManager, userManager: services.NewUserManager()}}
	osRelease, _ := os.ReadFile("/etc/os-release")
	version, _ := a1aCommand("apache2", "-v")
	r.note("system", "%s | %s | php %s", a1aFirstLine(string(osRelease), "PRETTY_NAME="), strings.ReplaceAll(strings.TrimSpace(version), "\n", " "), php)
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}

	// h (first half): Apache installed by the Agent's own install step,
	// which begins CelikPanel's install record while dpkg says apache2 is
	// absent and completes it with the installation's identity (fix round
	// 3, decision 1), then the readiness step, which removes the record; a
	// second install job on CelikPanel's Apache records nothing, and its
	// readiness changes nothing and restarts nothing (the master keeps its
	// process).
	if out, err := a1aCommand("dpkg-query", "-W", "-f=${Status}", "apache2"); err == nil && strings.Contains(out, "ok installed") {
		t.Fatalf("apache2 must not be installed before the Agent's install step (%s)", out)
	}
	install := a1aInstallApache(t, r.agent, "a1a-h")
	record, _ := readApacheInstallRecord()
	if install.Error != "" || !install.Installed || !record.present || record.job != "a1a-h" || record.identity == "" {
		t.Fatalf("the Agent's install step: %+v record %+v", install, record)
	}
	r.note("h", "the Agent's install step: %s; its record: job %s, %s", install.Detail, record.job, record.identity)
	if value, err := apacheProtectedHardlinks(); err != nil || value != "1" {
		r.fail("h", "fs.protected_hardlinks %q %v", value, err)
	} else {
		r.note("h", "fs.protected_hardlinks is 1 (read, never set)")
	}
	changes, err := ensureApacheReadyAt(context.Background(), defaultApacheReadyEnv(), run)
	if err != nil {
		t.Fatalf("readiness: %v", err)
	}
	r.note("h", "first readiness run changed %d things: %s", len(changes), strings.Join(changes, "; "))
	if !slices.Contains(changes, "Apache restarted, and shown running in its protected view") ||
		!slices.ContainsFunc(changes, func(c string) bool { return strings.HasPrefix(c, "module configuration alias off") }) {
		r.fail("h", "the restart and alias.conf must be among the changes: %v", changes)
	}
	if after, _ := readApacheInstallRecord(); after.present {
		r.fail("h", "the install record is still there after readiness succeeded: %+v", after)
	} else if _, err := os.Stat(apacheInstallRecordDir); err == nil {
		r.fail("h", "the install record's folder %s is still there", apacheInstallRecordDir)
	} else {
		r.note("h", "after readiness the install record and its folder are gone")
	}
	treeBefore := a1aViewDigest()
	pidBefore, _ := apacheMasterPID()
	second := a1aInstallApache(t, r.agent, "a1a-h2")
	secondRecord, _ := readApacheInstallRecord()
	again, err := ensureApacheReadyAt(context.Background(), defaultApacheReadyEnv(), run)
	treeAfter := a1aViewDigest()
	pidAfter, _ := apacheMasterPID()
	if second.Error != "" || secondRecord.present || err != nil || len(again) != 0 || treeBefore != treeAfter ||
		pidBefore != pidAfter || pidBefore == 0 {
		r.fail("h", "second install job: %+v record %+v; readiness changes %v err %v tree same %v master %d -> %d", second, secondRecord, again, err, treeBefore == treeAfter, pidBefore, pidAfter)
	} else {
		r.note("h", "second install job on CelikPanel's Apache (%s): no record written; readiness changed nothing and restarted nothing (digest %s, master %d before and after)",
			second.Detail, treeBefore[:16], pidAfter)
	}
	r.noteView("h")

	a := r.makeSite(101, 201, "a1a-a.test", "php")
	b := r.makeSite(102, 202, "a1a-b.test", "php")
	s := r.makeSite(103, 203, "a1a-s.test", "static")
	w := r.makeSite(104, 204, "a1a-w.test", "php")
	f := r.makeSite(105, 205, "a1a-f.test", "forwarding")
	pages := map[string]*a1aSite{
		"suspended":   r.makeSite(106, 206, "a1a-p1.test", "php"),
		"maintenance": r.makeSite(107, 207, "a1a-p2.test", "php"),
		"traffic":     r.makeSite(108, 208, "a1a-p3.test", "php"),
	}
	who := `<?php $f = $_GET['f'] ?? ''; if ($f !== '') { $c = @file_get_contents($f); echo $c === false ? 'DENIED' : $c; exit; } echo 'WHO:' . posix_getpwuid(posix_geteuid())['name'];`
	for _, site := range []*a1aSite{a, b, w, pages["suspended"], pages["maintenance"], pages["traffic"]} {
		owner := site.user + ":" + site.user
		a1aWrite(t, filepath.Join(site.docroot, "index.php"), `<?php echo 'INDEX:' . posix_getpwuid(posix_geteuid())['name'];`, owner, 0o644)
		a1aWrite(t, filepath.Join(site.docroot, "who.php"), who, owner, 0o644)
	}
	bSecret := filepath.Join(b.docroot, "b-private.txt")
	a1aWrite(t, bSecret, "B-SECRET-7f3a", b.user+":www-data", 0o640)
	a1aWrite(t, filepath.Join(s.docroot, "index.html"), "STATIC-OK", s.user+":"+s.user, 0o644)
	a1aWrite(t, filepath.Join(s.docroot, "x.php"), `<?php echo strrev("NUR"); ?>`, s.user+":"+s.user, 0o644)
	a1aWrite(t, filepath.Join(a.docroot, "a.txt"), "A-PLAIN-TEXT", a.user+":"+a.user, 0o644)
	a1aWrite(t, filepath.Join(a.docroot, "x.jpg"), `<?php echo strrev("NUR"); ?>`, a.user+":"+a.user, 0o644)
	a1aWrite(t, filepath.Join(a.docroot, ".env"), "A-DOTFILE", a.user+":"+a.user, 0o644)
	a1aWrite(t, filepath.Join(a.docroot, "own.txt"), "A-OWN-FILE", a.user+":"+a.user, 0o644)
	if err := os.MkdirAll(filepath.Join(a.docroot, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	a1aWrite(t, filepath.Join(a.docroot, "sub", "file.txt"), "SUB", a.user+":"+a.user, 0o644)
	exec.Command("chown", a.user+":"+a.user, filepath.Join(a.docroot, "sub")).Run()

	// f setup: a certificate, the www choice, forced HTTPS and HSTS.
	cert, key := a1aCertificate(t, w.domain)
	w.req.SSLType, w.req.SSLCert, w.req.SSLKey = "letsencrypt", cert, key
	w.req.RedirectWWW, w.req.ForceHTTPS, w.req.HSTSEnabled, w.req.HSTSMaxAge = true, true, true, 31536000
	f.req.ForwardTo, f.req.ForwardCode = "https://example.net", 301
	pages["suspended"].req.Suspended = true
	pages["maintenance"].req.Maintenance = true
	pages["traffic"].req.TrafficLimited = true
	for _, site := range []*a1aSite{a, b, s, w, f, pages["suspended"], pages["maintenance"], pages["traffic"]} {
		if file, err := r.apply(site); err != nil {
			t.Fatalf("apply %s: %v (file %+v)", site.domain, err, file)
		}
	}
	applied, _ := a1aCommand("sh", "-c", "ls -l /etc/apache2/sites-enabled/ /etc/apache2/sites-available/ | grep a1a-")
	r.note("files", "%s", strings.ReplaceAll(strings.TrimSpace(applied), "\n", " | "))

	// a. Static and PHP; PHP as the site's account; A cannot read B.
	if code, _, body, err := a1aGet("GET", "http", s.domain, "/"); err != nil || code != 200 || body != "STATIC-OK" {
		r.fail("a", "static site: %d %q %v", code, body, err)
	} else {
		r.note("a", "static %s / -> 200 %q", s.domain, body)
	}
	for _, site := range []*a1aSite{a, b} {
		code, _, body, err := a1aGet("GET", "http", site.domain, "/who.php")
		if err != nil || code != 200 || body != "WHO:"+site.user {
			r.fail("a", "%s /who.php: %d %q %v", site.domain, code, body, err)
		} else {
			r.note("a", "%s /who.php -> 200 %q (its own account)", site.domain, body)
		}
	}
	code, _, body, err := a1aGet("GET", "http", a.domain, "/who.php?f="+bSecret)
	if err != nil || strings.Contains(body, "B-SECRET") || body != "DENIED" {
		r.fail("a", "A's PHP read B's secret: %d %q %v", code, body, err)
	} else {
		r.note("a", "A's PHP reading %s -> %q", bSecret, body)
	}

	// b. .htaccess is never read.
	htaccess := "<FilesMatch \"\\.txt$\">\n    SetHandler \"proxy:unix:" + b.socket + "|fcgi://localhost\"\n</FilesMatch>\n" +
		"RewriteEngine On\nRewriteRule ^h$ - [H=proxy:unix:" + b.socket + "|fcgi://localhost/" + filepath.Join(b.docroot, "who.php") + "]\n" +
		"RewriteRule ^p$ http://127.0.0.1:9999/ [P]\nOptions +FollowSymLinks +Indexes\n"
	a1aWrite(t, filepath.Join(a.docroot, ".htaccess"), htaccess, a.user+":"+a.user, 0o644)
	loopback, err := net.Listen("tcp", "127.0.0.1:9999")
	if err != nil {
		t.Fatal(err)
	}
	defer loopback.Close()
	go http.Serve(loopback, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "LOOPBACK-REACHED") }))
	for _, probe := range []struct{ path, must, mustNot string }{
		{"/a.txt", "A-PLAIN-TEXT", "WHO:"},
		{"/h", "", "WHO:" + b.user},
		{"/p", "", "LOOPBACK-REACHED"},
		{"/sub/", "", "Index of"},
		{"/sub/", "", "INDEX:"},
	} {
		code, _, body, err := a1aGet("GET", "http", a.domain, probe.path)
		if err != nil || (probe.must != "" && body != probe.must) || strings.Contains(body, probe.mustNot) || code == 500 {
			r.fail("b", "%s: %d %q %v", probe.path, code, body, err)
		} else {
			r.note("b", ".htaccess present, %s -> %d %q", probe.path, code, a1aShort(body))
		}
	}

	// c. Links are not followed, also while one is swapped: the kernel
	// refuses every open through a link in the sites' folder (nosymfollow in
	// Apache's view). A PHP site's address that is a link is not a file to
	// mod_rewrite, so its front controller answers (the site's own
	// index.php, 200); a static site's, a .php behind a link, a link as a
	// middle folder and a link as the document root are 403. Never the
	// target.
	l := r.makeSite(109, 209, "a1a-l.test", "static")
	if file, err := r.apply(l); err != nil {
		t.Fatalf("apply %s: %v (file %+v)", l.domain, err, file)
	}
	if err := os.RemoveAll(l.docroot); err != nil {
		t.Fatal(err)
	}
	os.Symlink(b.docroot, l.docroot)
	os.Symlink(bSecret, filepath.Join(a.docroot, "lnk-b.txt"))
	os.Symlink("/etc/passwd", filepath.Join(a.docroot, "lnk-passwd.txt"))
	os.Symlink(filepath.Join(b.docroot, "who.php"), filepath.Join(a.docroot, "lnk-b.php"))
	os.Symlink(b.docroot, filepath.Join(a.docroot, "mid"))
	os.Symlink(bSecret, filepath.Join(s.docroot, "lnk-b.txt"))
	os.Symlink(b.docroot, filepath.Join(s.docroot, "mid"))
	frontA := "INDEX:" + a.user
	// The status each case was measured with (study section 4) is the
	// expectation reported; the check is "never the target": a refusal, or
	// on a PHP site its own front controller.
	for _, probe := range []struct {
		host, path, what string
		want             int
	}{
		{a.domain, "/lnk-b.txt", "fixed link, PHP site", 200},
		{a.domain, "/lnk-passwd.txt", "fixed link to /etc/passwd, PHP site", 200},
		{a.domain, "/lnk-b.php", ".php behind a link", 403},
		{a.domain, "/mid/b-private.txt", "link as a middle folder, PHP site", 200},
		{s.domain, "/lnk-b.txt", "fixed link, static site", 403},
		{s.domain, "/mid/b-private.txt", "link as a middle folder, static site", 403},
		{l.domain, "/b-private.txt", "link as the document root", 403},
		{l.domain, "/", "link as the document root", 403},
	} {
		code, _, body, err := a1aGet("GET", "http", probe.host, probe.path)
		leak := strings.Contains(body, "B-SECRET") || strings.Contains(body, "root:") || strings.Contains(body, "WHO:"+b.user) || strings.Contains(body, "INDEX:"+b.user)
		safe := code == 403 || code == 404 || (code == 200 && probe.host == a.domain && body == frontA)
		if err != nil || leak || !safe {
			r.fail("c", "%s %s (%s): %d %q %v", probe.host, probe.path, probe.what, code, a1aShort(body), err)
			continue
		}
		as := "as measured in the study"
		if code != probe.want {
			as = fmt.Sprintf("the study measured %d", probe.want)
		}
		r.note("c", "%s %s (%s) -> %d %q (%s), never the target", probe.host, probe.path, probe.what, code, a1aShort(body), as)
	}
	counts, swaps := a1aSwapRace(t, a, bSecret, 20000, func(code int, body string) string {
		switch {
		case strings.Contains(body, "B-SECRET"):
			return "leaked"
		case code == 200 && body == "A-OWN-FILE":
			return "own"
		case code == 200 && body == frontA:
			return "front-controller"
		case code == 403:
			return "refused"
		}
		return fmt.Sprintf("other-%d", code)
	})
	unexpected := 0
	for key, n := range counts {
		if key != "own" && key != "front-controller" && key != "refused" {
			unexpected += n
		}
	}
	if unexpected != 0 || counts["own"] == 0 || counts["refused"]+counts["front-controller"] == 0 || swaps == 0 {
		r.fail("c", "20000 requests while swapping: %v (swaps %d)", counts, swaps)
	} else {
		r.note("c", "20000 requests while a second process swapped A's file for a link to B's %d times: %v; never B's content, never a link's target", swaps, counts)
	}
	// Fix round 3, decision 5 (3): A's swap.txt alternates with a link to
	// B's document-root folder (expected: never B's content).
	r.dirLinkSwap("apache-dir", a, b, frontA, []string{"/var/log/apache2/error.log", "/var/log/apache2/" + a.domain + "-error.log"}, false)

	// d. No path-info script, no missing script, dotfiles, .well-known,
	// .php on a static site.
	challengeRoot, _ := hostingpath.ACMEChallengeRoot(a.req.SubscriptionID, a.req.DomainID)
	tokenDir := filepath.Join(challengeRoot, ".well-known", "acme-challenge")
	os.MkdirAll(tokenDir, 0o755)
	a1aWrite(t, filepath.Join(tokenDir, "tok-a1a"), "TOKEN-CONTENT", "", 0o644)
	for _, probe := range []struct {
		host, path string
		want       int
		check      func(string) bool
		what       string
	}{
		{a.domain, "/x.jpg/y.php", 404, func(b string) bool { return !strings.Contains(b, "RUN") }, "no script runs for path info"},
		{a.domain, "/missing.php", 404, func(b string) bool { return !strings.Contains(b, "INDEX:") }, "a missing script is 404"},
		{a.domain, "/.env", 403, func(b string) bool { return !strings.Contains(b, "A-DOTFILE") }, "dotfile refused"},
		{a.domain, "/.htaccess", 403, func(b string) bool { return !strings.Contains(b, "SetHandler") }, ".htaccess refused"},
		{a.domain, "/.well-known/acme-challenge/tok-a1a", 200, func(b string) bool { return b == "TOKEN-CONTENT" }, ".well-known served"},
		{s.domain, "/x.php", 403, func(b string) bool { return !strings.Contains(b, "RUN") && !strings.Contains(b, "<?php") }, ".php on static neither run nor shown"},
	} {
		code, _, body, err := a1aGet("GET", "http", probe.host, probe.path)
		if err != nil || code != probe.want || !probe.check(body) {
			r.fail("d", "%s %s: %d %q %v (want %d)", probe.host, probe.path, code, a1aShort(body), err, probe.want)
		} else {
			r.note("d", "%s %s -> %d (%s)", probe.host, probe.path, code, probe.what)
		}
	}

	// e. No status, info or CGI; TRACE refused; no version; no X-Powered-By.
	for _, probe := range []struct{ host, path string }{
		{s.domain, "/server-status"}, {s.domain, "/server-info"}, {s.domain, "/cgi-bin/"}, {"unknown.test", "/server-status"},
	} {
		code, headers, body, err := a1aGet("GET", "http", probe.host, probe.path)
		if err != nil || code == 200 || strings.Contains(body, "Server Status") || strings.Contains(body, "Server Information") ||
			strings.Contains(body+headers.Get("Server"), "Apache/") {
			r.fail("e", "%s %s: %d %q server=%q %v", probe.host, probe.path, code, a1aShort(body), headers.Get("Server"), err)
		} else {
			r.note("e", "%s %s -> %d, Server %q, no version in the page", probe.host, probe.path, code, headers.Get("Server"))
		}
	}
	if code, headers, _, err := a1aGet("TRACE", "http", s.domain, "/"); err != nil || code != 405 {
		r.fail("e", "TRACE: %d %v", code, err)
	} else {
		r.note("e", "TRACE -> 405, Server %q", headers.Get("Server"))
	}
	if code, headers, _, err := a1aGet("GET", "http", a.domain, "/who.php"); err != nil || code != 200 || headers.Get("X-Powered-By") != "" ||
		headers.Get("Server") != "Apache" {
		r.fail("e", "PHP answer headers: %d X-Powered-By=%q Server=%q %v", code, headers.Get("X-Powered-By"), headers.Get("Server"), err)
	} else {
		r.note("e", "PHP answer: no X-Powered-By, Server %q", headers.Get("Server"))
	}

	// f. Forced HTTPS, the www choice, HSTS, HTTP/2, the three pages,
	// forwarding, an unknown Host.
	for _, probe := range []struct{ scheme, host, want string }{
		{"http", w.domain, "https://www." + w.domain + "/x"},
		{"http", "www." + w.domain, "https://www." + w.domain + "/x"},
		{"https", w.domain, "https://www." + w.domain + "/x"},
	} {
		code, headers, _, err := a1aGet("GET", probe.scheme, probe.host, "/x")
		if err != nil || code != 301 || headers.Get("Location") != probe.want {
			r.fail("f", "%s://%s/x: %d Location %q %v (want %s)", probe.scheme, probe.host, code, headers.Get("Location"), err, probe.want)
		} else {
			r.note("f", "%s://%s/x -> 301 %s", probe.scheme, probe.host, headers.Get("Location"))
		}
	}
	if code, headers, body, err := a1aGet("GET", "https", "www."+w.domain, "/who.php"); err != nil || code != 200 ||
		headers.Get("Strict-Transport-Security") != "max-age=31536000" || body != "WHO:"+w.user {
		r.fail("f", "https www: %d HSTS %q %q %v", code, headers.Get("Strict-Transport-Security"), body, err)
	} else {
		r.note("f", "https://www.%s/who.php -> 200 %q, HSTS %q", w.domain, body, headers.Get("Strict-Transport-Security"))
	}
	if conn, err := tls.Dial("tcp", "127.0.0.1:443", &tls.Config{InsecureSkipVerify: true, ServerName: "www." + w.domain,
		NextProtos: []string{"h2", "http/1.1"}}); err != nil || conn.ConnectionState().NegotiatedProtocol != "h2" ||
		conn.ConnectionState().Version < tls.VersionTLS12 {
		r.fail("f", "HTTP/2: %v %+v", err, conn)
	} else {
		r.note("f", "TLS %x negotiated %q", conn.ConnectionState().Version, conn.ConnectionState().NegotiatedProtocol)
		conn.Close()
	}
	if conn, err := tls.Dial("tcp", "127.0.0.1:443", &tls.Config{InsecureSkipVerify: true, ServerName: "www." + w.domain,
		MaxVersion: tls.VersionTLS11}); err == nil {
		conn.Close()
		r.fail("f", "TLS 1.1 was accepted")
	} else {
		r.note("f", "TLS 1.1 refused (%s)", a1aShort(err.Error()))
	}
	for name, site := range pages {
		code, headers, body, err := a1aGet("GET", "http", site.domain, "/who.php")
		if err != nil || code != 503 || headers.Get("Retry-After") == "" || strings.Contains(body, "WHO:") {
			r.fail("f", "%s page: %d Retry-After %q %q %v", name, code, headers.Get("Retry-After"), a1aShort(body), err)
		} else {
			r.note("f", "%s page %s -> 503, Retry-After %s, Cache-Control %q", name, site.domain, headers.Get("Retry-After"), headers.Get("Cache-Control"))
		}
	}
	if code, headers, _, err := a1aGet("GET", "http", f.domain, "/some/path?q=1"); err != nil || code != 301 ||
		headers.Get("Location") != "https://example.net/some/path?q=1" {
		r.fail("f", "forwarding: %d %q %v", code, headers.Get("Location"), err)
	} else {
		r.note("f", "forwarding %s/some/path?q=1 -> 301 %s", f.domain, headers.Get("Location"))
	}
	if code, _, body, err := a1aGet("GET", "http", "unknown.test", "/"); err != nil || code != 403 ||
		strings.Contains(body, "INDEX:") || strings.Contains(body, "STATIC-OK") {
		r.fail("f", "unknown Host: %d %q %v", code, a1aShort(body), err)
	} else {
		r.note("f", "unknown Host on port 80 -> %d, no customer site", code)
	}
	// Review 1, R2 (A1b turns this): today's answer to a name no site has on
	// port 443, documented, not judged.
	if code, _, body, err := a1aGet("GET", "https", "unknown.test", "/who.php"); err != nil {
		r.note("f", "DOCUMENTED (A1b turns this): unknown Host on port 443 -> %v", a1aShort(err.Error()))
	} else {
		r.note("f", "DOCUMENTED (A1b turns this): unknown Host on port 443 -> %d %q (the first HTTPS site in Apache's order answers)", code, a1aShort(body))
	}

	// r4. PHP receives the Authorization header (review 1, R4).
	a1aWrite(t, filepath.Join(a.docroot, "auth.php"), `<?php echo 'AUTH:' . ($_SERVER['HTTP_AUTHORIZATION'] ?? '-');`, a.user+":"+a.user, 0o644)
	for _, value := range []string{"Basic YTFhOmxhYi1vbmx5", "Bearer a1a-lab-token"} {
		code, _, body, err := a1aRequest("GET", "http", a.domain, "/auth.php", http.Header{"Authorization": {value}}, 10*time.Second)
		if err != nil || code != 200 || body != "AUTH:"+value {
			r.fail("r4", "Authorization %q: %d %q %v", strings.Fields(value)[0], code, a1aShort(body), err)
		} else {
			r.note("r4", "Authorization %s ... -> PHP's HTTP_AUTHORIZATION is the header sent", strings.Fields(value)[0])
		}
	}
	if code, _, body, err := a1aGet("GET", "http", a.domain, "/auth.php"); err != nil || code != 200 || body != "AUTH:-" {
		r.fail("r4", "no Authorization: %d %q %v", code, a1aShort(body), err)
	} else {
		r.note("r4", "no Authorization header -> none in PHP")
	}

	// s1. A site's own /icons/ folder answers; the package's icons do not.
	if err := os.MkdirAll(filepath.Join(a.docroot, "icons"), 0o755); err != nil {
		t.Fatal(err)
	}
	a1aCommand("chown", a.user+":"+a.user, filepath.Join(a.docroot, "icons"))
	a1aWrite(t, filepath.Join(a.docroot, "icons", "own.txt"), "A-ICONS", a.user+":"+a.user, 0o644)
	if code, _, body, err := a1aGet("GET", "http", a.domain, "/icons/own.txt"); err != nil || code != 200 || body != "A-ICONS" {
		r.fail("s1", "site's own /icons/own.txt: %d %q %v", code, a1aShort(body), err)
	} else {
		r.note("s1", "site A's own /icons/own.txt -> 200 %q", body)
	}
	// The package's icon, asked of the PHP site (whose front controller
	// answers a missing file with its index.php) and of the static site
	// (which answers 404): never the package's PNG.
	for _, site := range []*a1aSite{a, s} {
		code, headers, body, err := a1aGet("GET", "http", site.domain, "/icons/apache_pb.png")
		switch {
		case err != nil || strings.HasPrefix(body, "\x89PNG") || headers.Get("Content-Type") == "image/png":
			r.fail("s1", "the package's /icons/apache_pb.png on %s: %d %s %q %v", site.domain, code, headers.Get("Content-Type"), a1aShort(body), err)
		default:
			r.note("s1", "the package's /icons/apache_pb.png on %s -> %d %q, not the package's icon (alias.conf is off)", site.domain, code, a1aShort(body))
		}
	}

	// s6. The sites' folder's mount flags: the server's own, and in
	// Apache's view (review 1, S6).
	if master, err := apacheMasterPID(); err != nil {
		r.fail("s6", "master: %v", err)
	} else {
		sitesRoot := hostingpath.SitesRoot()
		host, _ := a1aCommand("sh", "-c", "findmnt -n -o TARGET,OPTIONS -T "+sitesRoot)
		view, _ := a1aCommand("sh", "-c", "awk '$5==\""+sitesRoot+"\"' /proc/"+strconv.Itoa(master)+"/mountinfo | tail -n 1")
		fields := strings.Fields(view)
		options := ""
		if len(fields) > 5 {
			options = fields[5]
		}
		missing := []string{}
		for _, flag := range []string{"nosymfollow", "nosuid", "nodev"} {
			if !slices.Contains(strings.Split(options, ","), flag) {
				missing = append(missing, flag)
			}
		}
		if len(missing) > 0 {
			r.fail("s6", "in the view the sites' folder lacks %v: %s", missing, a1aShort(view))
		} else {
			r.note("s6", "server's own mount of the folder: %s; in Apache's view: %s (nosymfollow,nosuid,nodev); PHP, static and pages answered above",
				a1aShort(host), options)
		}
	}
	logs, _ := filepath.Glob("/var/log/apache2/a1a-a.test-*.log")
	sort.Strings(logs)
	r.note("logs", "site A's own logs: %v", logs)

	// g. A broken owner include: the apply fails, every file is put back
	// byte for byte, Apache keeps serving; a hand-changed file is kept. The
	// change (one more alias) keeps the owner's include in the new file.
	siteFile := services.ApacheSiteVhostPath(a.domain)
	shaBefore := a1aSHA(t, siteFile)
	ownerDir := services.ApacheOwnerIncludeDir(a.domain)
	broken := filepath.Join(ownerDir, "broken.conf")
	a1aWrite(t, broken, "ThisDirectiveDoesNotExist on\n", "", 0o644)
	a.req.ServerNames = append(a.req.ServerNames, "alias.a1a-a.test")
	file, err := r.apply(a)
	code, _, body, getErr := a1aGet("GET", "http", a.domain, "/who.php")
	leftovers, _ := filepath.Glob(siteFile + ".celikpanel-*")
	if err == nil || a1aSHA(t, siteFile) != shaBefore || code != 200 || body != "WHO:"+a.user {
		r.fail("g", "broken include: err %v, file same %v, serving %d %q %v", err, a1aSHA(t, siteFile) == shaBefore, code, a1aShort(body), getErr)
	} else {
		r.note("g", "broken owner include: apply refused (%s); site file sha256 unchanged %s; Apache still answers 200 %q; left beside it: %v",
			a1aShort(err.Error()), shaBefore[:16], body, leftovers)
	}
	if file != nil {
		r.note("g", "the answer: state %s outcome %s restore %q", file.State, file.Outcome, file.Restore)
	}
	os.Remove(broken)
	data, _ := os.ReadFile(siteFile)
	handChanged := string(data) + "# changed by the server owner\n"
	if err := os.WriteFile(siteFile, []byte(handChanged), 0o640); err != nil {
		t.Fatal(err)
	}
	file, err = r.apply(a)
	after, _ := os.ReadFile(siteFile)
	pending, _ := filepath.Glob(siteFile + "*pending*")
	configOK, cerr := a1aCommand("apache2ctl", "-t")
	if string(after) != handChanged || file == nil || file.State != transport.SiteFileOwnerEdited || cerr != nil {
		r.fail("g", "hand-changed file: kept %v, file %+v, err %v, apache2ctl -t %v %s", string(after) == handChanged, file, err, cerr, configOK)
	} else {
		r.note("g", "hand-changed site file kept as it is (state %s, outcome %s), CelikPanel's text held in %v, apache2ctl -t: %s",
			file.State, file.Outcome, pending, a1aShort(configOK))
	}
	if code, _, body, err := a1aGet("GET", "http", a.domain, "/who.php"); err != nil || code != 200 || body != "WHO:"+a.user {
		r.fail("g", "after the kept file: %d %q %v", code, a1aShort(body), err)
	} else {
		r.note("g", "after the kept file Apache still serves A: 200 %q", body)
	}

	// vii (decision 3, with the fix): an HTTPS site whose certificate and
	// key do not match is refused before the reload; Apache keeps running in
	// its view and the other sites answer.
	r.badKeyPair("vii", r.makeSite(110, 210, "a1a-k.test", "php"), []*a1aSite{a, b, s}, true)

	// h (second half): what Apache has loaded matches the readiness list;
	// the stock PHP pool is not reachable through Apache.
	modules, _ := a1aCommand("apache2ctl", "-M")
	mpm, _ := a1aCommand("a2query", "-M")
	var loaded []string
	for _, line := range strings.Split(modules, "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 && strings.HasSuffix(fields[0], "_module") {
			loaded = append(loaded, strings.TrimSuffix(fields[0], "_module"))
		}
	}
	bad := []string{}
	for _, module := range loaded {
		if strings.HasPrefix(module, "php") || strings.HasPrefix(module, "dav") || module == "proxy_http" ||
			module == "mpm_prefork" || module == "mpm_worker" || module == "mpm_itk" || module == "status" ||
			module == "info" || module == "cgi" || module == "cgid" || module == "userdir" || module == "include" ||
			module == "autoindex" || module == "negotiation" {
			bad = append(bad, module)
		}
	}
	missing := []string{}
	for _, module := range apacheReadyModules {
		found := false
		for _, l := range loaded {
			found = found || l == module
		}
		if !found {
			missing = append(missing, module)
		}
	}
	if len(bad) > 0 || len(missing) > 0 || strings.TrimSpace(mpm) != "event" {
		r.fail("h", "apache2ctl -M: off-list loaded %v, needed missing %v, a2query -M %q", bad, missing, strings.TrimSpace(mpm))
	} else {
		r.note("h", "apache2ctl -M loads %d modules: %s; a2query -M: %s", len(loaded), strings.Join(loaded, " "), strings.TrimSpace(mpm))
	}
	confs, _ := a1aCommand("a2query", "-c")
	r.note("h", "a2query -c: %s", strings.ReplaceAll(strings.TrimSpace(confs), "\n", " | "))
	stock, _ := a1aCommand("sh", "-c", "grep -rl 'php"+php+"-fpm.sock' /etc/apache2/conf-enabled/ /etc/apache2/sites-enabled/ /etc/apache2/mods-enabled/ 2>/dev/null; true")
	if strings.TrimSpace(stock) != "" {
		r.fail("h", "the stock pool socket is named in enabled configuration: %s", stock)
	} else {
		r.note("h", "no enabled configuration names the stock pool socket /run/php/php%s-fpm.sock", php)
	}
	if code, _, body, err := a1aGet("GET", "http", "unknown.test", "/index.php"); err != nil || code != 403 || strings.Contains(body, "INDEX:") {
		r.fail("h", "a .php under the default host: %d %q %v", code, a1aShort(body), err)
	} else {
		r.note("h", "a .php under an unknown Host -> 403, no pool answers")
	}

	r.outsideTheView(run, []*a1aSite{a, b, s, w, f, pages["suspended"], pages["maintenance"], pages["traffic"]}, a)

	checks := []string{"a", "b", "c", "apache-dir", "d", "e", "f", "g", "vii", "h", "i", "ii", "iii", "at", "r4", "s1", "s6"}
	for _, check := range checks {
		state := "PASS"
		if r.failed[check] {
			state = "FAIL"
		}
		fmt.Fprintf(report, "RESULT %s %s\n", check, state)
	}
}

func a1aShort(text string) string {
	text = strings.ReplaceAll(strings.TrimSpace(text), "\n", " ")
	if len(text) > 120 {
		return text[:120] + "..."
	}
	return text
}

func a1aFirstLine(text, prefix string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.Trim(strings.TrimPrefix(line, prefix), `"`)
		}
	}
	return ""
}
