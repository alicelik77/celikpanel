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
				callers[fn.Name.Name] = strings.Contains(body, "p.beginDBToolRemoval(")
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
