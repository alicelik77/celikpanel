//go:build linux && realsystem

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/sandboxbind"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Real-system evidence for H1 (19 December 2026: Apache's and Exim's folders
// are hidden from sites; the hidden-paths list can grow): run only inside a
// disposable QEMU guest booted from a Debian 13 or Ubuntu 26.04 cloud image
// whose only route out is to its package mirrors, build tag realsystem plus
// CELIKPANEL_REAL_SYSTEM_H1=1 and the marker file below, as root. Never run
// it on an installed server. It starts from site units written and started by
// the published v0.1.0-beta.2 Agent's own code (made.json, written by the lab
// writer built at that tag): an uploaded program, a site's own PHP service,
// and a second program whose line it changes by hand first, as an owner
// would. With /etc/apache2, /etc/exim4 and /var/spool/exim4 made for the test
// with a file in each, it refreshes the sandbox helper from this build (as
// the Agent's start does after an update) and runs this branch's site view
// step twice. Each check a to f is reported in CELIKPANEL_H1_REPORT; a failed
// check is an error, the others still run.
//
// H1 gerçek sistem kanıtı; yalnız atılabilir sanal makinede.

const h1Marker = "/etc/celikpanel-h1-lab"

// h1Folders are the folders H1 hides (site_view_step_h1_test.go).
var h1Folders = h1HiddenPaths

type h1Unit struct {
	Unit, Kind, Domain, Account string
	SiteID, Port                int
}

type h1Run struct {
	t      *testing.T
	report *os.File
	failed []string
}

func (r *h1Run) note(check, format string, args ...any) {
	fmt.Fprintf(r.report, "%s %s: %s\n", time.Now().UTC().Format("15:04:05Z"), check, fmt.Sprintf(format, args...))
}

func (r *h1Run) expect(check string, ok bool, format string, args ...any) {
	r.t.Helper()
	if ok {
		r.note(check, "PASS "+format, args...)
		return
	}
	r.note(check, "FAIL "+format, args...)
	r.failed = append(r.failed, check)
	r.t.Errorf("%s: "+format, append([]any{check}, args...)...)
}

func h1Sh(script string) string {
	out, _ := exec.Command("/bin/sh", "-c", script).CombinedOutput()
	return strings.TrimSpace(string(out))
}

func h1Prop(unit, prop string) string {
	return h1Sh("systemctl show -p " + prop + " --value " + unit)
}

// h1Inside runs a shell text inside the unit's mount namespace as its account
// (its main process's view of the file system).
func h1Inside(pid, account, script string) string {
	return h1Sh("nsenter -t " + pid + " -m -- setpriv --reuid=" + account + " --regid=" + account + " --clear-groups /bin/sh -c '" + script + "' 2>&1")
}

// h1FastCGI runs one PHP file through a site's own PHP service's socket.
func h1FastCGI(socket, script string) (string, error) {
	conn, err := net.DialTimeout("unix", socket, 3*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	var req, params bytes.Buffer
	writeFastCGIRecord(&req, fcgiBeginRequest, []byte{0, fcgiResponder, 0, 0, 0, 0, 0, 0})
	for _, kv := range [][2]string{{"GATEWAY_INTERFACE", "CGI/1.1"}, {"REQUEST_METHOD", "GET"}, {"SCRIPT_NAME", "/h1probe.php"},
		{"SCRIPT_FILENAME", script}, {"REQUEST_URI", "/h1probe.php"}, {"QUERY_STRING", ""}, {"SERVER_PROTOCOL", "HTTP/1.1"}} {
		writeFastCGIPair(&params, kv[0], kv[1])
	}
	writeFastCGIRecord(&req, fcgiParams, params.Bytes())
	writeFastCGIRecord(&req, fcgiParams, nil)
	writeFastCGIRecord(&req, fcgiStdin, nil)
	if _, err := conn.Write(req.Bytes()); err != nil {
		return "", err
	}
	var stdout bytes.Buffer
	header := make([]byte, 8)
	for {
		if _, err := io.ReadFull(conn, header); err != nil {
			return stdout.String(), err
		}
		length, padding := int(binary.BigEndian.Uint16(header[4:6])), int(header[6])
		body := make([]byte, length+padding)
		if _, err := io.ReadFull(conn, body); err != nil {
			return stdout.String(), err
		}
		switch header[1] {
		case fcgiStdout:
			stdout.Write(body[:length])
		case fcgiEndRequest:
			return stdout.String(), nil
		}
	}
}

func h1Get(port int, path string) string {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + path)
	if err != nil {
		return "ERROR " + err.Error()
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return strings.TrimSpace(string(body))
}

// h1View is what one unit shows of the folders H1 hides, from its own code and
// from its namespace as its account.
func (r *h1Run) h1View(u h1Unit, docroot string) (own, ns string) {
	pid := h1Prop(u.Unit, "MainPID")
	var parts []string
	for _, d := range h1Folders {
		parts = append(parts, d+": ls="+strings.ReplaceAll(h1Inside(pid, u.Account, "ls -A "+d), "\n", ",")+
			" cat="+strings.ReplaceAll(h1Inside(pid, u.Account, "cat "+d+"/h1-secret"), "\n", ","))
	}
	ns = strings.Join(parts, " | ")
	switch u.Kind {
	case "program":
		own = strings.ReplaceAll(h1Get(u.Port, "/probe"), "\n", " | ")
	case "php":
		out, err := h1FastCGI(services.PerSitePHPSocketPath(u.SiteID), filepath.Join(docroot, "h1probe.php"))
		own = strings.ReplaceAll(out, "\r\n", " ")
		own = strings.ReplaceAll(own, "\n", " | ")
		if err != nil {
			own += " (" + err.Error() + ")"
		}
	}
	return own, ns
}

// h1Denied: the unit's own code could neither list nor read each folder, and
// no secret shows anywhere. Where the unit's namespace lets a program be
// started from /usr/bin (a PHP service's does; an uploaded program's does
// not: setpriv is refused there), ls and cat as the account were each refused.
func h1Denied(own, ns string) bool {
	if strings.Contains(own, "H1-SECRET") || strings.Contains(ns, "H1-SECRET") {
		return false
	}
	for _, d := range h1Folders {
		i := strings.Index(own, d+" list=")
		if i < 0 {
			return false
		}
		seg := own[i:]
		if j := strings.Index(seg, " | "); j >= 0 {
			seg = seg[:j]
		}
		if !strings.HasPrefix(seg, d+" list=DENIED") || !strings.Contains(seg, " read=DENIED") {
			return false
		}
	}
	if !strings.Contains(ns, "failed to execute") && strings.Count(ns, "Permission denied") != 2*len(h1Folders) {
		return false
	}
	return true
}

func TestH1HiddenPathsRealSystem(t *testing.T) {
	if os.Getenv("CELIKPANEL_REAL_SYSTEM_H1") != "1" {
		t.Skip("real-system H1 run only in the disposable lab guest")
	}
	if _, err := os.Stat(h1Marker); err != nil || os.Geteuid() != 0 {
		t.Fatalf("refusing to run outside the disposable lab guest as root (marker %s: %v)", h1Marker, err)
	}
	path := os.Getenv("CELIKPANEL_H1_REPORT")
	if path == "" {
		path = "/var/tmp/h1-lab/report.txt"
	}
	report, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer report.Close()
	r := &h1Run{t: t, report: report}
	r.note("system", "%s | %s", h1Sh(". /etc/os-release; echo $PRETTY_NAME"), strings.ReplaceAll(h1Sh("uname -r; systemctl --version | head -1"), "\n", " | "))

	// This build's production places (TestMain points them at a test folder).
	sandboxEgressDir = sitesandbox.EgressDir
	sandboxLedgerPath = filepath.Join(hostingpath.ServiceMutationStateRoot(), "sandbox", "native-files.json")
	sandboxUnitDir = unitDir
	sandboxDaemonReload = hostDaemonReload
	sandboxHelperSelfSum = ""
	sandboxHelperSource = os.Getenv("CP_H1_HELPER")
	// The step run as the site account is the Agent binary itself, as in
	// production (this test binary would use its tests' own account files).
	siteAccountHelperProgram = os.Getenv("CP_H1_HELPER")
	accountViewRoot = sitesandbox.AccountViewRoot
	siteTaskAccountView = prepareSiteAccountView
	siteViewAccountView = prepareSiteAccountView
	sitesandbox.PrepareAccountView = prepareSiteAccountView
	siteViewEnsureRoot = sandboxbind.EnsureRootMount
	fileAccessEnsureRoot = sandboxbind.EnsureRootMount
	siteTaskRenderFailedPath = filepath.Join(hostingpath.ServiceMutationStateRoot(), "sandbox", "site-task-render-failed.json")

	raw, err := os.ReadFile("/var/tmp/h1-lab/made.json")
	if err != nil {
		t.Fatal(err)
	}
	var made []h1Unit
	if err := json.Unmarshal(raw, &made); err != nil || len(made) != 4 {
		t.Fatalf("made.json: %v (%d units)", err, len(made))
	}
	byKind := map[string]h1Unit{}
	for _, u := range made {
		key := u.Kind
		switch u.SiteID {
		case 403:
			key = "hand"
		case 404:
			key = "newer"
		}
		byKind[key] = u
	}
	program, php, hand, newer := byKind["program"], byKind["php"], byKind["hand"], byKind["newer"]
	file := func(u h1Unit) string {
		if u.Kind == "php" {
			return filepath.Join(perSitePHPUnitDir, u.Unit)
		}
		return filepath.Join("/etc/systemd/system", u.Unit)
	}
	read := func(u h1Unit) string {
		b, _ := os.ReadFile(file(u))
		return string(b)
	}
	phpDocroot, _ := hostingpath.DocumentRoot(php.Domain)
	betaLine := betaHiddenLine()

	// a. The units beta.2 wrote, running, with beta's line; the folders made.
	pids := map[string]string{}
	for _, u := range made {
		text := read(u)
		pids[u.Unit] = h1Prop(u.Unit, "MainPID")
		r.expect("a", strings.Count(text, "\n"+betaLine+"\n") == 1 && !strings.Contains(text, "/etc/apache2") && h1Prop(u.Unit, "ActiveState") == "active",
			"%s (%s, written by beta.2) runs (pid %s) and carries beta's line", u.Unit, file(u), pids[u.Unit])
	}
	// A folder a package made (Exim's on Debian) keeps its owner and mode; a
	// missing one is made 0755. Each gets a world-readable file of the test.
	var made1 []string
	for _, d := range h1Folders {
		if _, err := os.Stat(d); err != nil {
			h1Sh("mkdir -p " + d + " && chmod 0755 " + d)
			made1 = append(made1, d)
		}
		h1Sh("echo H1-SECRET-" + filepath.Base(d) + " > " + d + "/h1-secret && chmod 0644 " + d + "/h1-secret")
	}
	r.note("a", "made for the test: %v; the folders now: %s", made1, strings.ReplaceAll(h1Sh("ls -ld "+strings.Join(h1Folders, " ")), "\n", " | "))
	for _, u := range made {
		own, ns := r.h1View(u, phpDocroot)
		r.note("a", "before the step, %s sees: own code: %s ; its namespace as %s: %s", u.Unit, own, u.Account, ns)
	}
	r.note("a", "the program answers: %s; the PHP service answers: %v", h1Get(program.Port, "/"), perSitePHPAnswers(php.SiteID, h1UID(php.Account)))

	// The owner changes the second program's line by hand (and reloads).
	handBefore := read(hand)
	handText := strings.Replace(handBefore, betaLine, betaLine+" -/srv/owner-added", 1)
	if err := os.WriteFile(file(hand), []byte(handText), 0o644); err != nil {
		t.Fatal(err)
	}
	h1Sh("systemctl daemon-reload")
	r.note("a", "%s changed by hand: its line now ends with -/srv/owner-added", hand.Unit)

	// A newer release wrote the fourth program: this release's line and one
	// path more, sealed as CelikPanel's own text; it was started with it.
	newerBody, ours := siteUnitSealedBody(newer.Unit, read(newer))
	newerLine := sitesandbox.SiteHiddenPathsLine() + " -/var/lib/h1-newer"
	newerText := siteUnitSeal(newer.Unit, strings.Replace(newerBody, betaLine, newerLine, 1))
	if !ours || !strings.Contains(newerText, "\n"+newerLine+"\n") {
		t.Fatalf("%s: beta.2's text is not sealed as CelikPanel's or carries no beta line", newer.Unit)
	}
	if err := os.WriteFile(file(newer), []byte(newerText), 0o644); err != nil {
		t.Fatal(err)
	}
	h1Sh("systemctl daemon-reload && systemctl restart " + newer.Unit + " && sleep 1")
	pids[newer.Unit] = h1Prop(newer.Unit, "MainPID")
	r.expect("g", h1Prop(newer.Unit, "ActiveState") == "active" && strings.Contains(h1Prop(newer.Unit, "InaccessiblePaths"), "/var/lib/h1-newer"),
		"%s runs (pid %s) with a newer release's line (this release's and -/var/lib/h1-newer), sealed", newer.Unit, pids[newer.Unit])

	// 6a of the fix round: what a site's unit sees of the PHP pool folders
	// and of the site PHP services' configurations.
	pools := "ls -la /etc/php/*/fpm/pool.d /etc/celikpanel-php; cat /etc/celikpanel-php/*.conf | head -3"
	r.note("pools", "as root on the server: %s", strings.ReplaceAll(h1Sh(pools+" 2>&1"), "\n", " | "))
	r.note("pools", "inside %s as %s: %s", php.Unit, php.Account, strings.ReplaceAll(h1Inside(h1Prop(php.Unit, "MainPID"), php.Account, pools), "\n", " | "))
	r.note("pools", "from %s's own code: %s", program.Unit, strings.ReplaceAll(h1Get(program.Port, "/list"), "\n", " | "))

	// The update: this build's Agent refreshes the helper's copies at its start.
	refreshSandboxHelpersAtStartup()
	r.note("b", "helper copies: %s", strings.ReplaceAll(h1Sh("sha256sum "+sandboxHelperSource+" /usr/lib/celikpanel-sandbox/* 2>&1 | cut -c1-16,65-"), "\n", " | "))

	// b. The step.
	started := time.Now()
	first := bringSiteViewToUnits()
	firstJSON, _ := json.Marshal(first)
	r.note("b", "first run (%s): %s", time.Since(started).Round(time.Millisecond), firstJSON)
	r.expect("b", first.Written == 2 && first.Already == 1 && first.ReloadFailed == "" && first.Run == "", "two units written (%d), the newer one already in the view (%d), the reload done", first.Written, first.Already)
	sort.Strings(first.Restarted)
	r.expect("b", strings.Join(first.Restarted, ",") == php.Unit+","+program.Unit, "the two running units restarted once each: %v", first.Restarted)
	var named []string
	for _, u := range first.Units {
		named = append(named, u.Unit+"="+u.Reason)
	}
	r.expect("e", len(first.Units) == 1 && first.Units[0] == transport.SideDoorsAddressBlockUnit{Unit: hand.Unit, Reason: transport.SiteViewOwnerChanged},
		"only the hand-changed unit is named, as the owner's (%v)", named)
	r.note("b", "roots not in a group of their own: %v", first.MountTable)

	// c. The new line, in the files and in what systemd runs; new processes.
	time.Sleep(2 * time.Second)
	for _, u := range []h1Unit{program, php} {
		text := read(u)
		body, ours := siteUnitSealedBody(u.Unit, text)
		r.expect("c", ours && strings.Count(body, "\n"+sitesandbox.SiteHiddenPathsLine()+"\n") == 1, "%s carries this release's line, sealed again", u.Unit)
		live := h1Prop(u.Unit, "InaccessiblePaths")
		pid := h1Prop(u.Unit, "MainPID")
		ok := h1Prop(u.Unit, "ActiveState") == "active" && pid != pids[u.Unit] && pid != "0"
		for _, d := range h1Folders {
			ok = ok && strings.Contains(live, d)
		}
		r.expect("c", ok, "%s runs again (pid %s -> %s) and systemd hides the folders in it", u.Unit, pids[u.Unit], pid)
	}

	// d. The sites still answer.
	answer := h1Get(program.Port, "/")
	r.expect("d", strings.HasPrefix(answer, "h1-ok "), "the program answers on 127.0.0.1:%d: %q", program.Port, answer)
	phpErr := perSitePHPAnswers(php.SiteID, h1UID(php.Account))
	out, err := h1FastCGI(services.PerSitePHPSocketPath(php.SiteID), filepath.Join(phpDocroot, "h1probe.php"))
	r.expect("d", phpErr == nil && err == nil && strings.Contains(out, "uid="), "the PHP service answers its ping (%v) and runs a page (%v)", phpErr, err)

	// e. From inside each unit the folders cannot be listed or read.
	for _, u := range []h1Unit{program, php} {
		own, ns := r.h1View(u, phpDocroot)
		r.expect("e", h1Denied(own, ns), "%s: own code: %s ; its namespace as %s: %s", u.Unit, own, u.Account, ns)
	}
	r.expect("e", read(hand) == handText && h1Prop(hand.Unit, "MainPID") == pids[hand.Unit],
		"%s is left byte for byte and was not restarted (pid %s)", hand.Unit, h1Prop(hand.Unit, "MainPID"))
	own, _ := r.h1View(hand, phpDocroot)
	r.note("e", "%s (the owner's, left as it is) still sees: %s", hand.Unit, own)
	// g. The newer release's unit is left as it is: not written, not
	// restarted, not named; its own code still sees nothing of the folders.
	newerNamed := false
	for _, u := range first.Units {
		newerNamed = newerNamed || u.Unit == newer.Unit
	}
	newerOwn, _ := r.h1View(newer, phpDocroot)
	r.expect("g", read(newer) == newerText && h1Prop(newer.Unit, "MainPID") == pids[newer.Unit] && !newerNamed && h1Denied(newerOwn, "failed to execute"),
		"%s is left byte for byte, not restarted (pid %s), not named; its own code: %s", newer.Unit, h1Prop(newer.Unit, "MainPID"), newerOwn)

	// f. A second run changes nothing.
	files := map[string]string{}
	for _, u := range made {
		files[u.Unit] = read(u)
		pids[u.Unit] = h1Prop(u.Unit, "MainPID")
	}
	second := bringSiteViewToUnits()
	secondJSON, _ := json.Marshal(second)
	r.note("f", "second run: %s", secondJSON)
	same := true
	for _, u := range made {
		same = same && read(u) == files[u.Unit] && h1Prop(u.Unit, "MainPID") == pids[u.Unit]
	}
	_, recordErr := os.Stat(siteViewRestartRecordPath())
	r.expect("f", second.Written == 0 && second.Already == 3 && len(second.Restarted) == 0 && same && os.IsNotExist(recordErr),
		"nothing written, restarted or changed; the restart record is gone (%v)", recordErr)
	r.note("end", "failed checks: %v", r.failed)
}

func h1UID(account string) int {
	uid, _ := strconv.Atoi(h1Sh("id -u " + account))
	return uid
}
