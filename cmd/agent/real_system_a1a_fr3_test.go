//go:build linux && realsystem

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A1a fix round 3: real-system checks iv-b, v, v-b, vi and vii.

// a1aMismatchedCertificate writes, where the Agent's validation accepts a
// site's certificate, a certificate made with one key and a private key that
// is another (lab only, no CA): a site's bad key pair.
func a1aMismatchedCertificate(t *testing.T, domain string) (string, string) {
	t.Helper()
	certKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: domain},
		DNSNames: []string{domain, "www." + domain}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &certKey.PublicKey, certKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(otherKey)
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

// badKeyPair (vii, decision 3): an HTTPS site whose certificate and key do
// not match is written through the Agent's own write path while other sites
// serve. It reports what the write answered, what apache2ctl -t says, whether
// the master survives, what the other sites answer and what the error log
// says. With fixed, the write must be refused, Apache must run in its view
// and every other site must answer 200; without it (the measurement before
// decision 3's change) it only reports, then starts Apache again by hand so
// the lab can go on.
func (r *a1aRun) badKeyPair(check string, bad *a1aSite, others []*a1aSite, fixed bool) {
	t := r.t
	masterBefore, _ := apacheMasterPID()
	cert, key := a1aMismatchedCertificate(t, bad.domain)
	bad.req.SSLType, bad.req.SSLCert, bad.req.SSLKey = "letsencrypt", cert, key
	siteFile := services.ApacheSiteVhostPath(bad.domain)
	started := time.Now()
	file, err := r.apply(bad)
	elapsed := time.Since(started).Round(time.Millisecond)
	errText := "none"
	if err != nil {
		errText = a1aShort(err.Error())
		if len(err.Error()) > 120 {
			errText = err.Error()
		}
	}
	r.note(check, "write of %s with a mismatched key pair answered in %s: error %s", bad.domain, elapsed, errText)
	if file != nil {
		r.note(check, "the result: state %s outcome %s reason %s reloaded %v restore %q service %q active %q detail %q",
			file.State, file.Outcome, file.Reason, file.Reloaded, file.Restore, file.Service, file.ServiceActive, a1aShort(file.Detail))
	}
	_, statErr := os.Stat(siteFile)
	r.note(check, "the site's file after the write: present %v", statErr == nil)
	configTest, testErr := a1aCommand("apache2ctl", "-t")
	r.note(check, "apache2ctl -t now: %v %s", testErr, a1aShort(configTest))
	time.Sleep(3 * time.Second)
	masterAfter, masterErr := apacheMasterPID()
	active, _ := a1aCommand("systemctl", "is-active", "apache2")
	inView := apacheLinkViewInForce(hostingpath.SitesRoot()) == nil
	r.note(check, "master before %d, 3 s after the write %d (%v); systemctl is-active %s; in its view %v",
		masterBefore, masterAfter, masterErr, strings.TrimSpace(active), inView)
	served := 0
	for _, site := range others {
		code, _, body, getErr := a1aGet("GET", "http", site.domain, "/")
		r.note(check, "%s / -> %d %q %v", site.domain, code, a1aShort(body), getErr)
		if getErr == nil && code == 200 {
			served++
		}
	}
	logTail, _ := a1aCommand("sh", "-c", "tail -n 6 /var/log/apache2/error.log")
	for _, line := range strings.Split(strings.TrimSpace(logTail), "\n") {
		r.note(check, "error.log: %s", a1aShort(line))
	}
	journal, _ := a1aCommand("sh", "-c", "journalctl -u apache2 --no-pager -n 6 -o short-iso")
	for _, line := range strings.Split(strings.TrimSpace(journal), "\n") {
		r.note(check, "journal: %s", a1aShort(line))
	}
	if fixed {
		switch {
		case err == nil:
			r.fail(check, "the write of a mismatched key pair was not refused")
		case !strings.Contains(err.Error(), transport.SiteWebServerKeyPairRefused) || file == nil || file.Reason != transport.SiteFileReasonKeyPairRefused:
			r.fail(check, "the refusal is not the key pair's: %v", err)
		case masterAfter != masterBefore:
			r.fail(check, "Apache's master changed (%d -> %d): it was reloaded with the pair", masterBefore, masterAfter)
		case statErr == nil:
			r.fail(check, "the refused site's file was left in place")
		case masterErr != nil || strings.TrimSpace(active) != "active" || !inView:
			r.fail(check, "Apache is not running in its view after the refused write")
		case served != len(others):
			r.fail(check, "only %d of %d other sites answered 200", served, len(others))
		default:
			r.note(check, "the write was refused, its file put back, Apache runs in its view and every other site answers 200")
		}
		return
	}
	// Measurement only: leave the lab as it was for the next check.
	available, enabled := siteFile, filepath.Join("/etc/apache2/sites-enabled", filepath.Base(siteFile))
	os.Remove(enabled)
	os.Remove(available)
	out, startErr := a1aCommand("systemctl", "restart", "apache2")
	r.note(check, "lab clean-up: the bad site's file removed, Apache restarted: %v %s", startErr, a1aShort(out))
}

// a1aRemoveApache runs the Agent's own removal of Apache in the lab (its held
// step's body, as a1aInstallApache does for the install).
func a1aRemoveApache(t *testing.T, a *Agent) *UninstallServiceResponse {
	t.Helper()
	row := *core.GetManagedServiceByID(webServerApache)
	row.InstallDisabledReason = ""
	resp := &UninstallServiceResponse{}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	if err := a.uninstallServiceHeld(ctx, &InstallServiceRequest{ID: webServerApache}, &row, resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func a1aRecordText() string {
	record, err := readApacheInstallRecord()
	switch {
	case err != nil:
		return "unreadable: " + err.Error()
	case !record.present:
		return "none"
	case record.identity == "":
		return "begun by " + record.job
	}
	return "job " + record.job + ", " + record.identity
}

// TestA1AApacheFixRound3 runs after TestA1AApacheRealSystem in the same lab
// guest, on CelikPanel's Apache: vi (an owner's vhost and a global php-fpm
// configuration), vii-b (a reload after which Apache is not running), v
// (hard links unprotected, then a retry) and v-b (installed again by hand,
// then the Agent's removal, then an install). CELIKPANEL_REAL_SYSTEM_A1A_FR3=1.
func TestA1AApacheFixRound3(t *testing.T) {
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_A1A_FR3") != "1" {
		t.Skip("real-system A1a fix round 3 checks only in the disposable lab guest")
	}
	if _, err := os.Stat(a1aMarker); err != nil {
		t.Fatalf("refusing to run outside the disposable lab guest (marker %s missing)", a1aMarker)
	}
	reportPath := os.Getenv("CELIKPANEL_A1A_REPORT")
	if reportPath == "" {
		reportPath = "/var/tmp/a1a-fr3-report.txt"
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
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
	ready := func() ([]string, error) {
		return ensureApacheReadyAt(context.Background(), defaultApacheReadyEnv(), run)
	}
	sh := func(script string) (string, error) { return a1aCommand("sh", "-c", script) }
	if _, err := ready(); err != nil {
		t.Fatalf("CelikPanel's Apache must be ready before these checks: %v", err)
	}

	// vi. On CelikPanel's Apache the owner adds his own site and turns on
	// php-fpm's global configuration; the next install job is refused, names
	// the configuration and its command, changes nothing; his .php executes.
	ownerConf := "<VirtualHost *:80>\n    ServerName owner-vi.test\n    DocumentRoot /var/www/owner-vi\n" +
		"    <Directory /var/www/owner-vi>\n        Require all granted\n    </Directory>\n    DirectoryIndex index.php\n</VirtualHost>\n"
	if err := os.MkdirAll("/var/www/owner-vi", 0o755); err != nil {
		t.Fatal(err)
	}
	a1aWrite(t, "/var/www/owner-vi/index.php", `<?php echo "OWNER-PHP-" . (40 + 2);`, "", 0o644)
	a1aWrite(t, "/etc/apache2/sites-available/owner-vi.conf", ownerConf, "", 0o644)
	if out, err := sh("a2ensite owner-vi && a2enconf php" + php + "-fpm && systemctl reload apache2 && sleep 2"); err != nil {
		t.Fatalf("the owner's own change: %v %s", err, out)
	}
	ownerPHP := func() (int, string, error) {
		code, _, body, err := a1aGet("GET", "http", "owner-vi.test", "/index.php")
		return code, body, err
	}
	code, body, err := ownerPHP()
	r.note("vi", "the owner's site with php%s-fpm's global configuration: /index.php -> %d %q %v", php, code, a1aShort(body), err)
	digestBefore := a1aApacheTreeDigest()
	pidBefore, _ := apacheMasterPID()
	install := a1aInstallApache(t, r.agent, "a1a-vi")
	_, readyErr := ready()
	digestAfter := a1aApacheTreeDigest()
	pidAfter, _ := apacheMasterPID()
	code2, body2, err2 := ownerPHP()
	switch {
	case install.Error != "" || a1aRecordText() != "none":
		r.fail("vi", "the install job: %+v record %s", install, a1aRecordText())
	case readyErr == nil || !strings.HasPrefix(readyErr.Error(), transport.ApacheReadyRepairWouldTurnOff+": ") ||
		!strings.Contains(readyErr.Error(), "configuration php"+php+"-fpm (`a2disconf php"+php+"-fpm`)") ||
		!strings.Contains(readyErr.Error(), "CelikPanel's sites on Apache are not kept apart") ||
		!strings.Contains(readyErr.Error(), "sent as text (their source, passwords included)"):
		r.fail("vi", "readiness: %v", readyErr)
	case digestAfter != digestBefore || pidAfter != pidBefore || pidBefore == 0:
		r.fail("vi", "something changed: digest same %v, master %d -> %d", digestAfter == digestBefore, pidBefore, pidAfter)
	case err2 != nil || strings.Contains(body2, "<?php") || code2 != code || body2 != body:
		r.fail("vi", "the owner's .php after the refusal: %d %q %v (before %d %q)", code2, a1aShort(body2), err2, code, a1aShort(body))
	default:
		r.note("vi", "install job: %s; no record", a1aShort(install.Detail))
		r.note("vi", "readiness refused: %s", readyErr.Error())
		r.note("vi", "nothing changed (digest %s before and after), master %d not restarted; the owner's .php still -> %d %q, never its source",
			digestAfter[:16], pidAfter, code2, a1aShort(body2))
	}
	if strings.Contains(fmt.Sprint(readyErr), "owner-vi") {
		r.note("vi", "the refusal names the owner's own site too")
	} else {
		r.note("vi", "the owner's own site is not named: readiness never turns a site of his off, so it is not a reason to refuse")
	}
	if out, err := sh("a2disconf php" + php + "-fpm && systemctl reload apache2 && sleep 2"); err != nil {
		r.fail("vi", "the owner turns the configuration off: %v %s", err, out)
	}
	changes, err := ready()
	code3, body3, _ := ownerPHP()
	if err != nil {
		r.fail("vi", "after the owner turned it off, the repair: %v", err)
	} else {
		r.note("vi", "after the owner ran a2disconf php%s-fpm the repair succeeded in one step (changes %v); his site stays on: /index.php -> %d %q",
			php, changes, code3, a1aShort(body3))
	}
	// The refusal warns of this: with the global configuration off, the
	// owner's own site has no PHP handler, so its .php is sent as text. It
	// is the owner's own step, measured and reported, not CelikPanel's.
	if strings.Contains(body3, "<?php") {
		r.note("vi", "as the refusal warns: with php%s-fpm's global configuration off, the owner's own site (no handler of its own) sends its .php as text", php)
	}
	sh("a2dissite owner-vi && systemctl reload apache2 && sleep 2")

	// vii-b. Decision 3 (2): the owner's own configuration makes Apache's
	// reload fail after apache2ctl -t passed (a Listen on a port sshd holds).
	// A site write is then not applied: its file is put back, Apache is
	// started again; here the start fails too, so the result is unknown and
	// says so. The owner's file is removed afterwards and Apache restarted.
	listen := "/etc/apache2/conf-enabled/zz-owner-listen.conf"
	a1aWrite(t, listen, "Listen 127.0.0.1:22\n", "", 0o644)
	testOut, testErr := a1aCommand("apache2ctl", "-t")
	r.note("vii-b", "the owner's %s (Listen 127.0.0.1:22, held by sshd): apache2ctl -t %v %s", listen, testErr, a1aShort(testOut))
	k := r.makeSite(121, 221, "a1a-rb.test", "static")
	a1aWrite(t, filepath.Join(k.docroot, "index.html"), "RB-OK", k.user+":"+k.user, 0o644)
	// Fix round 4 (review 3B, S1): the unit's words when the restart seam is
	// reached, read just before the Agent's own seam reads them.
	unitWords := ""
	apacheGen.SetApacheRunningProof(apacheReloadProof, func() error {
		active, _ := a1aCommand("systemctl", "is-active", "apache2")
		failed, _ := a1aCommand("systemctl", "is-failed", "apache2")
		unitWords = "is-active " + strings.TrimSpace(active) + ", is-failed " + strings.TrimSpace(failed)
		return apacheRestartIntoView()
	})
	started := time.Now()
	file, writeErr := r.apply(k)
	elapsed := time.Since(started).Round(time.Millisecond)
	_, statErr := os.Stat(services.ApacheSiteVhostPath(k.domain))
	_, masterErr := apacheMasterPID()
	apacheGen.SetApacheRunningProof(apacheReloadProof, apacheRestartIntoView)
	r.note("vii-b", "the write answered in %s: %v", elapsed, writeErr)
	r.note("vii-b", "systemd's words when the restart seam was reached: %s", unitWords)
	if file != nil {
		r.note("vii-b", "result: outcome %s reason %s restore %q service %q", file.Outcome, file.Reason, file.Restore, file.Service)
	}
	switch {
	case writeErr == nil:
		r.fail("vii-b", "the write counted as applied while Apache did not survive its reload")
	case file == nil || file.Reason != transport.SiteFileReasonNotRunningAfterReload:
		r.fail("vii-b", "the reason is not the after-reload proof's: %+v", file)
	case statErr == nil:
		r.fail("vii-b", "the site's file was left in place")
	case !strings.Contains(writeErr.Error(), "is not known") && !strings.Contains(writeErr.Error(), "was started again and is shown running"):
		r.fail("vii-b", "the failure does not say what is shown: %v", writeErr)
	default:
		r.note("vii-b", "the write was not applied, its file put back; Apache's master after: %v", masterErr)
	}
	os.Remove(listen)
	out, err := a1aCommand("systemctl", "restart", "apache2")
	// Fix round 4: `systemctl restart` returns before the new master has
	// written its pid file (Type=forking, no PIDFile=); the first run of
	// this check read the old master's pid there. Up to 10 s.
	inView := apacheLinkViewInForce(hostingpath.SitesRoot())
	for deadline := time.Now().Add(10 * time.Second); inView != nil && time.Now().Before(deadline); {
		time.Sleep(200 * time.Millisecond)
		inView = apacheLinkViewInForce(hostingpath.SitesRoot())
	}
	r.note("vii-b", "the owner's file removed, systemctl restart apache2: %v %s; in its view: %v", err, a1aShort(out), inView)
	if inView != nil {
		r.fail("vii-b", "Apache is not in its view after the owner's restart: %v", inView)
	}

	// v. fs.protected_hardlinks=0 (inside this lab guest only): an install
	// job on an Apache CelikPanel installs is refused, its record kept; with
	// 1 again, the next install job succeeds in one step and the record goes.
	removal := a1aRemoveApache(t, r.agent)
	r.note("v", "the Agent's removal of Apache: removed %v error %q detail %q; record %s", removal.Removed, removal.Error, a1aShort(removal.Detail), a1aRecordText())
	if !removal.Removed || a1aRecordText() != "none" {
		r.fail("v", "the removal: %+v", removal)
	}
	sh("sysctl -w fs.protected_hardlinks=0")
	first := a1aInstallApache(t, r.agent, "a1a-v1")
	recordAfterInstall := a1aRecordText()
	_, refused := ready()
	recordAfterRefusal := a1aRecordText()
	sh("sysctl -w fs.protected_hardlinks=1")
	second := a1aInstallApache(t, r.agent, "a1a-v2")
	recordSecond := a1aRecordText()
	changes, retryErr := ready()
	switch {
	case first.Error != "" || !first.Installed || !strings.HasPrefix(recordAfterInstall, "job a1a-v1, version="):
		r.fail("v", "the first install job: %+v record %s", first, recordAfterInstall)
	case refused == nil || !strings.HasPrefix(refused.Error(), transport.ApacheReadyHardlinksUnprotected+": ") || recordAfterRefusal != recordAfterInstall:
		r.fail("v", "readiness with fs.protected_hardlinks=0: %v; record %s", refused, recordAfterRefusal)
	case second.Error != "" || recordSecond != recordAfterInstall:
		r.fail("v", "the second install job: %+v record %s", second, recordSecond)
	case retryErr != nil || len(changes) == 0 || a1aRecordText() != "none":
		r.fail("v", "the retry: %v changes %d record %s", retryErr, len(changes), a1aRecordText())
	default:
		r.note("v", "install job a1a-v1: record %s; readiness refused: %s", recordAfterInstall, a1aShort(refused.Error()))
		r.note("v", "with fs.protected_hardlinks=1, install job a1a-v2 (%s) wrote no record; readiness succeeded in one step (%d changes); record now none",
			a1aShort(second.Detail), len(changes))
	}

	// v-b. A refused readiness (the owner installed the package again by
	// hand after CelikPanel's install), then the Agent's removal, then an
	// install: it succeeds.
	removal = a1aRemoveApache(t, r.agent)
	third := a1aInstallApache(t, r.agent, "a1a-vb1")
	recordThird := a1aRecordText()
	reinstall, reinstallErr := sh("DEBIAN_FRONTEND=noninteractive apt-get -q -y install --reinstall apache2 >/dev/null 2>&1; echo exit $?")
	_, againErr := ready()
	recordAgain := a1aRecordText()
	removalB := a1aRemoveApache(t, r.agent)
	recordRemoved := a1aRecordText()
	fourth := a1aInstallApache(t, r.agent, "a1a-vb2")
	changes, finalErr := ready()
	switch {
	case !removal.Removed || third.Error != "" || !strings.HasPrefix(recordThird, "job a1a-vb1, version="):
		r.fail("v-b", "removal %+v, install %+v, record %s", removal, third, recordThird)
	case againErr == nil || !strings.HasPrefix(againErr.Error(), transport.ApacheReadyInstalledAgain+": ") || recordAgain != recordThird:
		r.fail("v-b", "after the owner's reinstall (%s %v): readiness %v record %s", strings.TrimSpace(reinstall), reinstallErr, againErr, recordAgain)
	case !removalB.Removed || recordRemoved != "none":
		r.fail("v-b", "the Agent's removal: %+v record %s", removalB, recordRemoved)
	case fourth.Error != "" || finalErr != nil || a1aRecordText() != "none":
		r.fail("v-b", "the install after the removal: %+v readiness %v record %s", fourth, finalErr, a1aRecordText())
	default:
		r.note("v-b", "install job a1a-vb1 recorded %s; the owner ran apt-get install --reinstall apache2 (%s)", recordThird, strings.TrimSpace(reinstall))
		r.note("v-b", "readiness refused: %s", a1aShort(againErr.Error()))
		r.note("v-b", "the Agent's removal (%s) removed the record; install job a1a-vb2 then succeeded in one step (%d changes), record none",
			a1aShort(removalB.Detail), len(changes))
	}
	if err := apacheLinkViewInForce(hostingpath.SitesRoot()); err != nil {
		r.fail("v-b", "Apache is not in its view at the end: %v", err)
	}
	for _, check := range []string{"vi", "vii-b", "v", "v-b"} {
		state := "PASS"
		if r.failed[check] {
			state = "FAIL"
		}
		fmt.Fprintf(report, "RESULT %s %s\n", check, state)
	}
}
