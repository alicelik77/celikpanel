package main

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice C1 (1 December 2026), part 3: a tool being removed closes its windows
// with the door's own page from the moment its removal starts
// (dbtool_removal.go). Test values only.

func TestDBToolsRemovalClosesTheToolAtOnce(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	other := f.open(t, doorAdminID, "phppgadmin")
	_, early := f.mint(t, doorCustomerID, "phpmyadmin")
	end := f.panel.beginDBToolRemoval("phpmyadmin", "")

	// The open window: the door's page, never the tool (nor its web server's 404).
	recorder := f.send(t, "/dbtool/phpmyadmin/index.php", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}})
	if recorder.Code != http.StatusConflict || f.reached != 0 {
		t.Fatalf("window during removal: %d, tool reached %d", recorder.Code, f.reached)
	}
	saysCause(t, recorder, dbToolsReasonRemoving, 0)
	if removed := cookieNamed(recorder, dbToolsCookieName); removed == nil || removed.MaxAge >= 0 {
		t.Fatal("the tools cookie stayed")
	}
	// No new way in meanwhile: no pass, no redemption of an earlier one, no report.
	if recorder, _ := f.mint(t, doorCustomerID, "phpmyadmin"); recorder.Code != http.StatusConflict {
		// Only the status: a pass in the body is never printed.
		t.Fatalf("pass during removal: %d", recorder.Code)
	} else if code := signinErrorCode(t, recorder); code != errCodeDBToolRemoving {
		t.Fatalf("pass during removal: %s", code)
	}
	entered := f.send(t, dbToolsEnterPath+"?t="+url.QueryEscape(early), doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID])}, headers: panelWindowNavigation})
	if entered.Code != http.StatusConflict || cookieNamed(entered, dbToolsCookieName) != nil || doorReason(entered) != string(dbToolsReasonRemoving) {
		t.Fatalf("enter during removal: %d %s", entered.Code, doorReason(entered))
	}
	// The other tool is not touched.
	if recorder := f.send(t, "/dbtool/phppgadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorAdminID]), other}}); recorder.Code != http.StatusOK || f.reached != 1 {
		t.Fatalf("the other tool during removal: %d", recorder.Code)
	}

	// Failed: the mark goes; Open works again.
	end(false)
	end(true) // once only
	if f.panel.dbToolRemoving("phpmyadmin") {
		t.Fatal("the mark outlived a failed removal")
	}
	again := f.open(t, doorCustomerID, "phpmyadmin")
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), again}}); recorder.Code != http.StatusOK {
		t.Fatalf("after a failed removal: %d", recorder.Code)
	}

	// Went through: "not installed" at once, without waiting for the next read.
	end = f.panel.beginDBToolRemoval("phpmyadmin", "")
	end(true)
	if installed, known := f.panel.dbToolInstalled(context.Background(), "phpmyadmin", false); installed || !known {
		t.Fatalf("after the removal: installed %v known %v", installed, known)
	}

	// Not a whole tool: nothing is marked.
	for _, c := range [][2]string{{"mariadb", ""}, {"php-fpm", "php8.3-fpm"}, {"phpmyadmin", "phpmyadmin"}} {
		f.panel.beginDBToolRemoval(c[0], c[1])
		if f.panel.dbToolRemoving(c[0]) {
			t.Fatalf("%v marked", c)
		}
	}
}

// Every path that removes a tool marks it while the Agent removes it: the
// Components page's own removal, a removal together with another component,
// the security emergency's removal. And there is no other caller of
// Agent.UninstallService.
func TestDBToolsEveryRemovalPathMarksTheTool(t *testing.T) {
	watch := func(f serviceOperationTestFixture) (seen func(string) bool) {
		var mu sync.Mutex
		marked := map[string]bool{}
		f.agent.onUninstall = func(id string) {
			mu.Lock()
			defer mu.Unlock()
			marked[id] = f.panel.dbToolRemoving(id)
		}
		return func(id string) bool {
			mu.Lock()
			defer mu.Unlock()
			return marked[id]
		}
	}

	// The Components page: POST /api/v1/service/uninstall for the tool.
	f := newServiceOperationTestFixture(t)
	f.agent.installed["mariadb"] = true
	f.agent.installed["phpmyadmin"] = true
	f.agent.installed["nginx"] = true
	f.agent.installed["php-fpm"] = true
	seen := watch(f)
	recorder := postServiceUninstall(t, f, `{"service_id":"phpmyadmin"}`)
	if recorder.Code != http.StatusOK || !seen("phpmyadmin") || f.panel.dbToolRemoving("phpmyadmin") {
		t.Fatalf("Components removal: %d %s, marked while removing %v", recorder.Code, recorder.Body.String(), seen("phpmyadmin"))
	}

	// Together with PostgreSQL (the server's own operation).
	g := newServiceOperationTestFixture(t)
	for _, id := range []string{"postgresql", "phppgadmin", "nginx", "php-fpm"} {
		g.agent.installed[id] = true
	}
	seen = watch(g)
	requestID := mustServiceOperationRequestID(t)
	recorder = postServiceUninstall(t, g, `{"service_id":"postgresql","remove_together":["phppgadmin"],"request_id":"`+requestID+`"}`)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("together: %d %s", recorder.Code, recorder.Body.String())
	}
	op := decodeServiceOperationEnvelope(t, recorder)
	waitForServiceOperation(t, g.panel, g.userID, op.ID, serviceOperationSucceeded)
	if !seen("phppgadmin") || seen("postgresql") || g.panel.dbToolRemoving("phppgadmin") {
		t.Fatalf("together: phpPgAdmin marked %v, PostgreSQL marked %v", seen("phppgadmin"), seen("postgresql"))
	}

	// The security emergency's removal.
	h := newServiceOperationTestFixture(t)
	h.agent.installed["phpmyadmin"] = true
	seen = watch(h)
	if _, err := (panelEmergencyNative{p: h.panel}).removePackage(context.Background(), "phpmyadmin", ""); err != nil {
		t.Fatalf("emergency removal: %v", err)
	}
	if !seen("phpmyadmin") || h.panel.dbToolRemoving("phpmyadmin") {
		t.Fatal("the emergency removal did not mark the tool while removing it")
	}

	// No other caller of Agent.UninstallService, and each marks the tool.
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	callers := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(source), `"Agent.UninstallService"`) {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, source, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			body := string(source[fn.Body.Pos()-1 : fn.Body.End()-1])
			if strings.Contains(body, `"Agent.UninstallService"`) {
				// The call goes through dbToolRemovalCall, inside the
				// mutation's own function (fix round 1, point 4), and nothing
				// marks a tool before it.
				callers[fn.Name.Name] = strings.Contains(body, "p.dbToolRemovalCall(callCtx,") && !strings.Contains(body, "p.beginDBToolRemoval(")
			}
		}
	}
	want := map[string]bool{"handleServiceUninstall": true, "removeComponentInOperation": true, "removePackage": true}
	if len(callers) != len(want) {
		t.Fatalf("callers of Agent.UninstallService: %v", callers)
	}
	for name := range want {
		if !callers[name] {
			t.Fatalf("%s removes a component without marking a tool: %v", name, callers)
		}
	}
}

// A removal that is refused before the Agent's removal call closes nobody's
// window (fix round 1 after the first review, point 4): on each path, with
// the Agent refusing the mutation's lease (the host busy), a tools session
// of the tool stays, the tool is not marked, and no window is told "being
// removed".
func TestDBToolsRefusedRemovalClosesNoWindow(t *testing.T) {
	openWindow := func(t *testing.T, p *Panel, tool string) string {
		t.Helper()
		value, err := p.dbTools.openSession(dbToolSession{panelSessionHash: dbToolsHash("panel-session"), userID: 1, tool: tool,
			host: doorHost, client: dbToolsClientKey(doorClient)}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	untouched := func(t *testing.T, name string, p *Panel, tool, window string) {
		t.Helper()
		if _, live := p.dbTools.session(window); !live || p.dbToolRemoving(tool) {
			t.Fatalf("%s: the window ended (%v) or the tool is marked (%v)", name, !live, p.dbToolRemoving(tool))
		}
		p.dbTools.mu.Lock()
		defer p.dbTools.mu.Unlock()
		for _, ended := range p.dbTools.ended {
			if ended.cause == dbToolsReasonRemoving {
				t.Fatalf("%s: a window was told the tool is being removed", name)
			}
		}
	}

	t.Run("the Components page", func(t *testing.T) {
		f := newServiceOperationTestFixture(t)
		for _, id := range []string{"mariadb", "phpmyadmin", "nginx", "php-fpm"} {
			f.agent.installed[id] = true
		}
		window := openWindow(t, f.panel, "phpmyadmin")
		f.agent.beginBusyReason = "package manager"
		if recorder := postServiceUninstall(t, f, `{"service_id":"phpmyadmin"}`); recorder.Code < 400 {
			t.Fatalf("Components removal with the host busy: %d", recorder.Code)
		}
		untouched(t, "Components", f.panel, "phpmyadmin", window)
	})

	t.Run("together with PostgreSQL", func(t *testing.T) {
		// The operation's lease is refused.
		g := newServiceOperationTestFixture(t)
		for _, id := range []string{"postgresql", "phppgadmin", "nginx", "php-fpm"} {
			g.agent.installed[id] = true
		}
		window := openWindow(t, g.panel, "phppgadmin")
		g.agent.beginBusyReason = "package manager"
		requestID := mustServiceOperationRequestID(t)
		recorder := postServiceUninstall(t, g, `{"service_id":"postgresql","remove_together":["phppgadmin"],"request_id":"`+requestID+`"}`)
		if recorder.Code == http.StatusAccepted {
			op := decodeServiceOperationEnvelope(t, recorder)
			waitForServiceOperation(t, g.panel, g.userID, op.ID, serviceOperationFailed)
		} else if recorder.Code < 400 {
			t.Fatalf("together with the host busy: %d", recorder.Code)
		}
		untouched(t, "together", g.panel, "phppgadmin", window)
	})

	t.Run("the security emergency", func(t *testing.T) {
		h := newServiceOperationTestFixture(t)
		h.agent.installed["phpmyadmin"] = true
		window := openWindow(t, h.panel, "phpmyadmin")
		h.agent.beginBusyReason = "package manager"
		if _, err := (panelEmergencyNative{p: h.panel}).removePackage(context.Background(), "phpmyadmin", ""); err == nil {
			t.Fatal("the emergency removal went on with the host busy")
		}
		untouched(t, "emergency", h.panel, "phpmyadmin", window)
		// The panel's own lock held by another change: refused before anything.
		h.agent.beginBusyReason = ""
		h.panel.serviceMutationMu.Lock()
		_, err := (panelEmergencyNative{p: h.panel}).removePackage(context.Background(), "phpmyadmin", "")
		h.panel.serviceMutationMu.Unlock()
		if err == nil {
			t.Fatal("the emergency removal went on while another change held the lock")
		}
		untouched(t, "emergency, lock held", h.panel, "phpmyadmin", window)
	})
}

// A request that stops waiting does not end the mark while the Agent may
// still be removing: the mark ends with the removal call itself, whose own
// context does not end with the request's. After the cancel the test waits
// until the stand-in call has either seen its own context end (as it would
// if it were given the request's context: it then returns and the mark
// goes) or answered, still running, that its context is live; only then is
// the mark checked (second fix round, point 5 (d): before, the check raced
// the stand-in's return and passed either way).
func TestDBToolsRemovalMarkOutlivesACancelledRequest(t *testing.T) {
	p := &Panel{}
	ctx, cancel := context.WithCancel(context.Background())
	calling, answer, probe := make(chan struct{}), make(chan struct{}), make(chan struct{})
	ended := make(chan bool, 1) // the stand-in's word: its context ended (true) or is live (false)
	var resp transport.UninstallServiceResponse
	returned := make(chan error, 1)
	go func() {
		returned <- p.dbToolRemovalCall(ctx, "phpmyadmin", "", &resp, func(callCtx context.Context, got *transport.UninstallServiceResponse) error {
			close(calling)
			// As the panel's RPC client does: it stops waiting when its
			// context ends, while the Agent goes on removing.
			for {
				select {
				case <-answer:
					got.Removed = true
					return nil
				case <-callCtx.Done():
					ended <- true
					return callCtx.Err()
				case <-probe:
					ended <- callCtx.Err() != nil
				}
			}
		})
	}()
	<-calling
	if !p.dbToolRemoving("phpmyadmin") {
		t.Fatal("the tool is not marked while the Agent removes it")
	}
	cancel()
	select {
	case err := <-returned:
		if err == nil {
			t.Fatal("a cancelled request was answered as if the removal ended")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the cancelled request kept waiting")
	}
	// The stand-in's own word, without a clock: either it already saw its
	// context end, or it takes the probe and says whether it has.
	var callEnded bool
	select {
	case callEnded = <-ended:
	case probe <- struct{}{}:
		callEnded = <-ended
	}
	if callEnded {
		t.Fatal("the removal call's own context ended with the request: the mark would end while the Agent may still be removing")
	}
	if !p.dbToolRemoving("phpmyadmin") {
		t.Fatal("the mark ended with the request while the Agent may still be removing")
	}
	close(answer)
	deadline := time.Now().Add(10 * time.Second)
	for p.dbToolRemoving("phpmyadmin") {
		if time.Now().After(deadline) {
			t.Fatal("the mark outlived the removal call")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if resp.Removed {
		t.Fatal("the answer of an abandoned call was written into the request's response")
	}
	// Not a whole tool: the call alone, nothing marked.
	if err := p.dbToolRemovalCall(context.Background(), "mariadb", "", &resp, func(context.Context, *transport.UninstallServiceResponse) error {
		if p.dbToolRemoving("mariadb") {
			t.Error("mariadb marked")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A removal the Agent's own call refused (second fix round, point 4): the
// windows it closed say words that are true then too - the removal was
// started; open the tool again if it still opens, otherwise the administrator
// installs it again - and a new Open works at once.
func TestDBToolsRefusedRemovalCallLeavesTrueWords(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorCustomerID, "phpmyadmin")
	var resp transport.UninstallServiceResponse
	if err := f.panel.dbToolRemovalCall(context.Background(), "phpmyadmin", "", &resp, func(_ context.Context, got *transport.UninstallServiceResponse) error {
		got.Error = "the package manager refused the removal"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if f.panel.dbToolRemoving("phpmyadmin") {
		t.Fatal("the mark outlived the refused removal call")
	}
	old := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), tools}})
	saysCause(t, old, dbToolsReasonRemoving, 0)
	for _, words := range []string{
		"The removal of this tool was started on this server, so its window was closed. If the tool still opens from Databases, open it again there; if it does not, the server administrator can install it again under Components.",
		"Bu aracın kaldırılması bu sunucuda başlatıldı; penceresi kapatıldı. Araç Veritabanları bölümünden hâlâ açılıyorsa oradan yeniden açın; açılmıyorsa sunucu yöneticisi onu Bileşenler&#39;de yeniden kurabilir.",
	} {
		if !strings.Contains(old.Body.String(), words) {
			t.Fatalf("the old window does not say %q", words)
		}
	}
	if strings.Contains(old.Body.String(), "is being removed") || strings.Contains(old.Body.String(), "kaldırılıyor") {
		t.Fatal("the old window still says the tool is being removed")
	}
	again := f.open(t, doorCustomerID, "phpmyadmin")
	if recorder := f.send(t, "/dbtool/phpmyadmin/", doorRequest{cookies: []*http.Cookie{panelCookie(f.tokens[doorCustomerID]), again}}); recorder.Code != http.StatusOK || f.reached != 1 {
		t.Fatalf("a new Open after the refused removal: %d, tool reached %d", recorder.Code, f.reached)
	}
}
