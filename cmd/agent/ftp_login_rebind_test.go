package main

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// F3 (alpha.169 fix round): after a restore the login's bind held the removed
// folder while its line said Ready. A stale bind is not Ready, the line says
// it is being put right, and the login's unit is started again (its start is
// the one way a login is bound), for that site only.

func annaUpState(t *testing.T) transport.FTPLoginState {
	t.Helper()
	for _, l := range readFTPLoginsState(context.Background(), exampleSite).Logins {
		if l.Login == "anna-up" {
			return l
		}
	}
	t.Fatal("anna-up is not in the state")
	return transport.FTPLoginState{}
}

func TestAStaleLoginBindIsNotReadyAndIsBoundAgain(t *testing.T) {
	host := installFileAccessFakeHost(t)
	installFTPLoginSeams(t, host)
	saved := ftpLoginBindStale
	t.Cleanup(func() { ftpLoginBindStale = saved })
	stale := false
	ftpLoginBindStale = func(login, folder string) bool {
		return stale && login == "anna-up" && folder == "/var/www/celikpanel/sites/example.com/public_html/uploads"
	}
	if response := ftpLoginApply(t, transport.ApplyFTPLoginRequest{Site: exampleSite, Action: transport.FTPLoginAdd,
		Login: "anna-up", Folder: "public_html/uploads", Password: "a long secret"}); !response.Applied {
		t.Fatalf("add: %+v", response)
	}
	if state := annaUpState(t); !state.JailActive || state.JailRepairing {
		t.Fatalf("a current bind: %+v", state)
	}

	stale = true
	if state := annaUpState(t); state.JailActive || !state.JailRepairing || state.JailProblem != "" {
		t.Fatalf("a bind of a folder that is gone was read as %+v", state)
	}
	host.mu.Lock()
	host.commands = nil
	host.mu.Unlock()
	if n := refreshStaleFTPLoginBinds("other.test"); n != 0 || host.index("systemctl restart") >= 0 {
		t.Fatalf("another site's step started %d units: %v", n, host.commands)
	}
	n := refreshStaleFTPLoginBinds("example.com")
	kill, restart := host.index("kill-sessions anna-up"), host.index("systemctl restart celikpanel-ftp-anna-up.service")
	if n != 1 || kill < 0 || restart < kill {
		t.Fatalf("refresh: %d started; kill %d, restart %d: %v", n, kill, restart, host.commands)
	}

	stale = false
	host.mu.Lock()
	host.commands = nil
	host.mu.Unlock()
	if n := refreshStaleFTPLoginBinds(""); n != 0 || host.index("systemctl restart") >= 0 || host.index("kill-sessions") >= 0 {
		t.Fatalf("a current bind was started again (%d): %v", n, host.commands)
	}
}

// Every step that puts another folder in the place of one in a site's folder
// refreshes the site's logins: the list is the hand-back's list (F3).
func TestEveryStepThatExchangesASiteFolderRefreshesItsLogins(t *testing.T) {
	steps := map[string]string{
		"backup_restore.go":   "restoreBackup",
		"apps_rpc.go":         "InstallWordPress",
		"apps_catalog_rpc.go": "InstallCatalogAppV1 RemoveCatalogAppV1",
		"site_copy.go":        "SiteCopyV1",
		"wordpress_tools.go":  "WordPressCloneV1",
		"cpmove_rpc.go":       "ExtractCpmoveFiles",
	}
	for file, names := range steps {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]bool{}
		for _, name := range strings.Fields(names) {
			want[name] = false
		}
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if _, listed := want[fn.Name.Name]; !listed {
				continue
			}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				if d, ok := node.(*ast.DeferStmt); ok {
					if id, ok := d.Call.Fun.(*ast.Ident); ok && id.Name == "ftpLoginRefreshAfterExchange" {
						want[fn.Name.Name] = true
					}
				}
				return true
			})
		}
		for name, found := range want {
			if !found {
				t.Errorf("%s (%s) does not refresh the site's logins after its exchange", name, file)
			}
		}
	}
}
