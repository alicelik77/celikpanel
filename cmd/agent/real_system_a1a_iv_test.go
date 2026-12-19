//go:build linux && realsystem

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// a1aInstallApache runs the Agent's own install step for Apache in the lab,
// as job requestID. Apache's catalogue row stays closed in the code; the lab
// passes the step a copy of the row without its closing reason, exactly as
// the row will be once it opens.
func a1aInstallApache(t *testing.T, a *Agent, requestID string) *InstallServiceResponse {
	t.Helper()
	row := *core.GetManagedServiceByID(webServerApache)
	row.InstallDisabledReason = ""
	req := &InstallServiceRequest{ID: webServerApache}
	req.MutationRequestID = requestID
	resp := &InstallServiceResponse{}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := a.installServiceWith(ctx, req, &row, nil, "", "", resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// a1aApacheTreeDigest is every file and link under /etc/apache2, the unit's
// drop-in folder and whether the hosting folder exists: "no file or link
// changed" is this digest before and after.
func a1aApacheTreeDigest() string {
	out, _ := exec.Command("sh", "-c", "cd /etc/apache2 && find . -printf '%p %y %l %m\\n' | sort && find . -type f -exec sha256sum {} + | sort; "+
		"ls -la "+apacheLinkViewDropInDir+" 2>&1; ls -ld /var/www/celikpanel 2>&1").CombinedOutput()
	sum := sha256.Sum256(out)
	return hex.EncodeToString(sum[:])
}

// Review 1, M1, real check iv: the server's owner installed Apache by hand
// (apt-get install apache2) and enabled a module and a site of his own; then
// the Agent's install step for Apache runs. Readiness refuses with the code;
// no file or link changes; Apache keeps serving the owner's site. Run in the
// disposable lab guest after the lab script set that up;
// CELIKPANEL_REAL_SYSTEM_A1A_IV=1.
//
// Fix round 4 (review 3A, M2): the install step itself refuses with the
// code, and the unit's enablement and activity (`systemctl is-enabled`,
// `is-active`) are part of "nothing changed". With
// CELIKPANEL_A1A_IV_STOPPED=1 the owner's Apache is stopped and disabled
// before the check (iv-c): after the refused job it is still stopped and
// disabled.
func TestA1AApacheThereBeforeIsNotTakenOver(t *testing.T) {
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_A1A_IV") != "1" {
		t.Skip("real-system A1a check iv only in the disposable lab guest")
	}
	if _, err := os.Stat(a1aMarker); err != nil {
		t.Fatalf("refusing to run outside the disposable lab guest (marker %s missing)", a1aMarker)
	}
	reportPath := os.Getenv("CELIKPANEL_A1A_REPORT")
	if reportPath == "" {
		reportPath = "/var/tmp/a1a-iv-report.txt"
	}
	report, err := os.Create(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	defer report.Close()
	r := &a1aRun{t: t, report: report, failed: map[string]bool{}, evident: map[string][]string{}, agent: &Agent{}}
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
	// iv (review 1): the owner's module and site; iv-b (review 2, M1): the
	// owner's stock Apache serving /var/www/html with `apt-mark hold
	// apache2`. The lab names the check and the host.
	check, ownerSite := "iv", "owner-iv.test"
	if name := os.Getenv("CELIKPANEL_A1A_IV_NAME"); name != "" {
		check, ownerSite = name, os.Getenv("CELIKPANEL_A1A_IV_HOST")
	}
	stopped := os.Getenv("CELIKPANEL_A1A_IV_STOPPED") == "1"
	words, _ := a1aCommand("dpkg-query", "-W", "-f=${db:Status-Want} ${db:Status-Eflag} ${db:Status-Status}", "apache2")
	r.note(check, "dpkg says apache2 is %q", words)
	unitState := func() string {
		enabledWord, _ := a1aCommand("systemctl", "is-enabled", "apache2")
		activeWord, _ := a1aCommand("systemctl", "is-active", "apache2")
		return "is-enabled " + strings.TrimSpace(enabledWord) + ", is-active " + strings.TrimSpace(activeWord)
	}
	unitBefore := unitState()
	r.note(check, "the unit before: %s", unitBefore)
	if stopped {
		if unitBefore != "is-enabled disabled, is-active inactive" {
			t.Fatalf("the owner's Apache must be stopped and disabled before iv-c: %s", unitBefore)
		}
	} else if code, _, body, err := a1aGet("GET", "http", ownerSite, "/"); err != nil || code != 200 || body != "OWNER-SITE\n" {
		t.Fatalf("the owner's own site must answer before the check: %d %q %v", code, body, err)
	}
	enabled, _ := a1aCommand("sh", "-c", "ls /etc/apache2/mods-enabled/ /etc/apache2/sites-enabled/ | tr '\\n' ' '")
	r.note(check, "set up by hand: apache2 installed with apt-get; enabled: %s", a1aShort(enabled))
	digestBefore := a1aApacheTreeDigest()
	pidBefore, _ := apacheMasterPID()

	install := a1aInstallApache(t, r.agent, "a1a-"+check)
	digestAfterInstall := a1aApacheTreeDigest()
	unitAfterInstall := unitState()
	record, _ := readApacheInstallRecord()
	r.note(check, "the Agent's install step: installed=%v code=%q error=%q detail=%q; install record written: %v; tree unchanged by it: %v; unit after it: %s",
		install.Installed, install.ErrorCode, a1aShort(install.Error), install.Detail, record.present, digestAfterInstall == digestBefore, unitAfterInstall)
	if record.present || install.Installed || digestAfterInstall != digestBefore {
		r.fail(check, "the install step must neither install nor record an Apache that was there")
	}
	if install.ErrorCode != transport.ApacheReadyNotTakenOver || strings.Contains(install.Detail, "verified and repaired") {
		r.fail(check, "the install step must end with the refusal's code: code %q detail %q", install.ErrorCode, install.Detail)
	}
	if unitAfterInstall != unitBefore {
		r.fail(check, "the install step changed the unit: %s -> %s", unitBefore, unitAfterInstall)
	}

	_, readyErr := ensureApacheReadyAt(context.Background(), defaultApacheReadyEnv(), run)
	digestAfter := a1aApacheTreeDigest()
	pidAfter, _ := apacheMasterPID()
	switch {
	case readyErr == nil || !strings.HasPrefix(readyErr.Error(), transport.ApacheReadyNotTakenOver+": "):
		r.fail(check, "readiness on an Apache that was there: %v", readyErr)
	case digestAfter != digestBefore:
		r.fail(check, "a file or link changed (digest %s -> %s)", digestBefore[:16], digestAfter[:16])
	case !stopped && (pidAfter != pidBefore || pidBefore == 0):
		r.fail(check, "Apache's master changed: %d -> %d", pidBefore, pidAfter)
	case stopped && pidAfter != 0:
		r.fail(check, "a stopped Apache has a master now: %d", pidAfter)
	default:
		r.note(check, "readiness refused: %s", a1aShort(readyErr.Error()))
		r.note(check, "no file or link changed (digest %s before and after), master %d not restarted", digestAfter[:16], pidAfter)
	}
	if _, err := os.Stat(hostingpath.SitesRoot()); err == nil {
		r.fail(check, "the sites' folder %s was made", hostingpath.SitesRoot())
	}
	if _, err := os.Stat(apacheLinkViewDropInDir); err == nil {
		r.fail(check, "the drop-in folder %s was made", apacheLinkViewDropInDir)
	}
	if unitAfter := unitState(); unitAfter != unitBefore {
		r.fail(check, "the unit changed: %s -> %s", unitBefore, unitAfter)
	} else {
		r.note(check, "the unit is as before after the job and readiness: %s", unitAfter)
	}
	if stopped {
		// Nothing listens: the owner's stopped Apache was not started.
		if code, _, _, err := a1aGet("GET", "http", "localhost", "/"); err == nil {
			r.fail(check, "something answers on port 80 after the refusal: %d", code)
		} else {
			r.note(check, "nothing answers on port 80: the owner's stopped Apache stays stopped (%s)", a1aShort(err.Error()))
		}
	} else if code, _, body, err := a1aGet("GET", "http", ownerSite, "/"); err != nil || code != 200 || body != "OWNER-SITE\n" {
		r.fail(check, "the owner's site after the refusal: %d %q %v", code, a1aShort(body), err)
	} else {
		r.note(check, "Apache still serves the owner's site: 200 %q", strings.TrimSpace(body))
	}
	if code, _, _, err := a1aGet("GET", "http", ownerSite, "/server-info"); !stopped && err == nil {
		r.note(check, "the owner's own module (info) still answers on his site: /server-info -> %d", code)
	}
	state := "PASS"
	if r.failed[check] {
		state = "FAIL"
	}
	fmt.Fprintf(report, "RESULT %s %s\n", check, state)
}
