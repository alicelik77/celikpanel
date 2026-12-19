//go:build realsystem

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
)

// a1aEnabledNames lists the enabled links of Apache's modules, configurations
// and sites, to show that a repair turned nothing off.
func a1aEnabledNames() []string {
	var names []string
	for _, dir := range []string{"mods-enabled", "conf-enabled", "sites-enabled"} {
		entries, _ := os.ReadDir(filepath.Join("/etc/apache2", dir))
		for _, entry := range entries {
			names = append(names, dir+"/"+entry.Name())
		}
	}
	return names
}

// TestA1AApacheFixRound5 runs in a fresh disposable lab guest (review 3A
// round 4, N1): CelikPanel's Apache installed by the Agent's own install step
// with one site serving; the owner removes one of CelikPanel's two enabled
// links (`a2disconf zz-celikpanel`, then `a2disconf zz-celikpanel-view`) and
// reloads; a repair (the install job, then readiness) puts the link back in
// one step, says so, turns nothing off, and the site answers before, during
// and after. CELIKPANEL_REAL_SYSTEM_A1A_FR5=1.
func TestA1AApacheFixRound5(t *testing.T) {
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_A1A_FR5") != "1" {
		t.Skip("real-system A1a fix round 5 checks only in the disposable lab guest")
	}
	if _, err := os.Stat(a1aMarker); err != nil {
		t.Fatalf("refusing to run outside the disposable lab guest (marker %s missing)", a1aMarker)
	}
	reportPath := os.Getenv("CELIKPANEL_A1A_REPORT")
	if reportPath == "" {
		reportPath = "/var/tmp/a1a-fr5-report.txt"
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
	ready := func() ([]string, error) {
		return ensureApacheReadyAt(context.Background(), defaultApacheReadyEnv(), run)
	}
	sh := func(script string) (string, error) { return a1aCommand("sh", "-c", script) }

	install := a1aInstallApache(t, r.agent, "a1a-fr5")
	if install.Error != "" || !install.Installed {
		t.Fatalf("the Agent's install step: %+v", install)
	}
	changes, err := ready()
	if err != nil {
		t.Fatalf("first readiness: %v", err)
	}
	r.note("setup", "the Agent's install step: %s; first readiness changed %d things", a1aShort(install.Detail), len(changes))
	site := r.makeSite(151, 251, "a1a-fr5.test", "static")
	a1aWrite(t, filepath.Join(site.docroot, "index.html"), "FR5-OK", site.user+":"+site.user, 0o644)
	if _, err := r.apply(site); err != nil {
		t.Fatalf("the site's file: %v", err)
	}
	probe := func() (int, string, error) {
		code, _, body, err := a1aRequest("GET", "http", site.domain, "/index.html", nil, 3*time.Second)
		return code, body, err
	}
	if code, body, err := probe(); err != nil || code != 200 || body != "FR5-OK" {
		t.Fatalf("the site must serve before the checks: %d %q %v", code, a1aShort(body), err)
	}
	r.note("setup", "site %s serves: /index.html -> 200 FR5-OK", site.domain)

	for _, name := range []string{strings.TrimSuffix(apacheReadyConfName, ".conf"), strings.TrimSuffix(apacheLinkViewConfName, ".conf")} {
		check := "link " + name
		link := filepath.Join("/etc/apache2/conf-enabled", name+".conf")
		enabledBefore := a1aEnabledNames()
		code, body, err := probe()
		r.note(check, "before: /index.html -> %d %q %v; %d enabled links", code, a1aShort(body), err, len(enabledBefore))
		out, err := sh("a2disconf " + name + " && systemctl reload apache2 && sleep 2")
		if err != nil {
			r.fail(check, "the owner's a2disconf %s and reload: %v %s", name, err, a1aShort(out))
			continue
		}
		_, lerr := os.Lstat(link)
		code, body, err = probe()
		r.note(check, "after `a2disconf %s` and a reload: link there %v; /index.html -> %d %q %v", name, lerr == nil, code, a1aShort(body), err)

		// The repair, with the site asked every 50 ms while it runs.
		var mu sync.Mutex
		var asked, answered int
		var misses []string
		stop := make(chan struct{})
		done := make(chan struct{})
		go func() {
			defer close(done)
			for {
				select {
				case <-stop:
					return
				default:
				}
				c, b, e := probe()
				mu.Lock()
				asked++
				if e == nil && c == 200 && b == "FR5-OK" {
					answered++
				} else if len(misses) < 5 {
					misses = append(misses, fmt.Sprintf("%s %d %q %v", time.Now().UTC().Format("15:04:05.000"), c, a1aShort(b), e))
				}
				mu.Unlock()
				time.Sleep(50 * time.Millisecond)
			}
		}()
		time.Sleep(300 * time.Millisecond)
		pidBefore, _ := apacheMasterPID()
		job := a1aInstallApache(t, r.agent, "a1a-fr5-"+name)
		repair, repairErr := ready()
		pidAfter, _ := apacheMasterPID()
		time.Sleep(time.Second)
		close(stop)
		<-done
		target, lerr := os.Readlink(link)
		enabledAfter := a1aEnabledNames()
		again, againErr := ready()
		code, body, err = probe()
		var off []string
		for _, c := range repair {
			if strings.Contains(c, " off") {
				off = append(off, c)
			}
		}
		switch {
		case job.Error != "" || a1aRecordText() != "none":
			r.fail(check, "the install job: %+v record %s", job, a1aRecordText())
		case repairErr != nil:
			r.fail(check, "the repair: %v", repairErr)
		case !slices.Contains(repair, "configuration "+name+" on"):
			r.fail(check, "the answer must say the link was put back: %v", repair)
		case len(off) > 0:
			r.fail(check, "the repair turned something off: %v", off)
		case lerr != nil || target != "../conf-available/"+name+".conf":
			r.fail(check, "the link after the repair: %q %v", target, lerr)
		case !slices.Equal(enabledBefore, enabledAfter):
			r.fail(check, "enabled links differ: before %v after %v", enabledBefore, enabledAfter)
		case againErr != nil || len(again) != 0:
			r.fail(check, "a second readiness run must change nothing (one step): %v %v", again, againErr)
		case err != nil || code != 200 || body != "FR5-OK":
			r.fail(check, "after: /index.html -> %d %q %v", code, a1aShort(body), err)
		default:
			r.note(check, "the install job: %s; no record", a1aShort(job.Detail))
			r.note(check, "the repair in one step, its answer: %s", strings.Join(repair, "; "))
			r.note(check, "link back -> %s; enabled links the same as before (%d); a second run changes nothing; master %d -> %d",
				target, len(enabledAfter), pidBefore, pidAfter)
			r.note(check, "after: /index.html -> 200 FR5-OK")
		}
		mu.Lock()
		if answered == asked && asked > 0 {
			r.note(check, "during the repair the site was asked %d times and answered 200 FR5-OK every time", asked)
		} else {
			r.fail(check, "during the repair the site answered %d of %d times; first misses: %v", answered, asked, misses)
		}
		mu.Unlock()
	}

	result := "PASS"
	if len(r.failed) > 0 {
		result = "FAIL"
	}
	fmt.Fprintf(report, "RESULT: %s (%d checks failed)\n", result, len(r.failed))
}
