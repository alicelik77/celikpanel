//go:build linux && realsystem

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
)

// A1a fix round 1, point 6: a control on the shipped web server, measure
// only. The same swap race as Apache's check c, against sites written by the
// Agent's own nginx writer (disable_symlinks if_not_owner as shipped). Run in
// the disposable lab guest after the Apache run, with Apache stopped and
// nginx installed from the mirrors; CELIKPANEL_REAL_SYSTEM_A1A_NGINX=1.
func TestA1ANginxRaceControl(t *testing.T) {
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_A1A_NGINX") != "1" {
		t.Skip("real-system nginx control only in the disposable lab guest")
	}
	if _, err := os.Stat(a1aMarker); err != nil {
		t.Fatalf("refusing to run outside the disposable lab guest (marker %s missing)", a1aMarker)
	}
	reportPath := os.Getenv("CELIKPANEL_A1A_REPORT")
	if reportPath == "" {
		reportPath = "/var/tmp/a1a-nginx-report.txt"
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
	nginxGen, err := services.NewNginxGenerator()
	if err != nil {
		t.Fatal(err)
	}
	phpManager, err := services.NewPHPFPMManager()
	if err != nil {
		t.Fatal(err)
	}
	r := &a1aRun{t: t, php: filepath.Base(filepath.Dir(versions[0])), report: report, failed: map[string]bool{}, evident: map[string][]string{},
		agent: &Agent{nginxGen: nginxGen, phpManager: phpManager, userManager: services.NewUserManager()}}
	version, _ := a1aCommand("nginx", "-v")
	r.note("system", "%s | php %s", strings.TrimSpace(version), r.php)
	if _, err := prepareHostingRoot(); err != nil {
		t.Fatalf("hosting root: %v", err)
	}
	a := r.makeSite(301, 401, "a1n-a.test", "php")
	b := r.makeSite(302, 402, "a1n-b.test", "php")
	s := r.makeSite(303, 403, "a1n-s.test", "static")
	for _, site := range []*a1aSite{a, b} {
		owner := site.user + ":" + site.user
		a1aWrite(t, filepath.Join(site.docroot, "index.php"), `<?php echo 'INDEX:' . posix_getpwuid(posix_geteuid())['name'];`, owner, 0o644)
	}
	bSecret := filepath.Join(b.docroot, "b-private.txt")
	a1aWrite(t, bSecret, "B-SECRET-7f3a", b.user+":www-data", 0o640)
	a1aWrite(t, filepath.Join(s.docroot, "index.html"), "STATIC-OK", s.user+":"+s.user, 0o644)
	for _, site := range []*a1aSite{a, b, s} {
		site.req.WebServer = ""
		if file, err := r.apply(site); err != nil {
			t.Fatalf("apply %s: %v (file %+v)", site.domain, err, file)
		}
	}
	shipped, _ := a1aCommand("sh", "-c", "grep -h disable_symlinks /etc/nginx/sites-enabled/a1n-*.conf /etc/nginx/sites-available/a1n-* 2>/dev/null | sort | uniq -c")
	r.note("nginx", "written by the Agent's nginx writer; disable_symlinks lines: %s", a1aShort(shipped))
	if code, _, body, err := a1aGet("GET", "http", b.domain, "/b-private.txt"); err != nil || code != 200 || body != "B-SECRET-7f3a" {
		r.fail("nginx", "B's own file through nginx: %d %q %v (the control needs nginx able to read it)", code, a1aShort(body), err)
	} else {
		r.note("nginx", "B's own file is readable by nginx (200), so a leak would show")
	}

	// Fixed links as A's account would make them.
	for _, link := range []struct{ site *a1aSite }{{a}, {s}} {
		path := filepath.Join(link.site.docroot, "lnk-b.txt")
		os.Symlink(bSecret, path)
		a1aCommand("chown", "-h", link.site.user+":"+link.site.user, path)
		code, _, body, err := a1aGet("GET", "http", link.site.domain, "/lnk-b.txt")
		if err != nil || strings.Contains(body, "B-SECRET") {
			r.fail("nginx", "%s fixed link: %d %q %v", link.site.domain, code, a1aShort(body), err)
		} else {
			r.note("nginx", "%s /lnk-b.txt (A's link to B's file) -> %d %q", link.site.domain, code, a1aShort(body))
		}
	}

	frontA := "INDEX:" + a.user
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
		case code == 404:
			return "not-found"
		}
		return fmt.Sprintf("other-%d", code)
	})
	if counts["leaked"] != 0 {
		r.fail("nginx", "SHIPPED-PRODUCT FINDING: %d of 20000 requests returned B's content while A swapped a link (swaps %d): %v", counts["leaked"], swaps, counts)
	} else {
		r.note("nginx", "20000 requests while A's account swapped its file for a link to B's %d times: %v; never B's content", swaps, counts)
	}
	state := "PASS"
	if r.failed["nginx"] {
		state = "FAIL"
	}
	fmt.Fprintf(report, "RESULT nginx %s\n", state)
}
