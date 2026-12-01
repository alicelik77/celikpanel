package main

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice B1, fix round 1, point 4: the firewall step opens only its own port,
// once per installation, and never over the owner's change.
func TestDBToolsFirewallStepOpensOnlyItsPortOnce(t *testing.T) {
	type world struct {
		panel  *Panel
		status transport.FirewallStatusResponse
		syncs  int
		fail   error
	}
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	saved := []any{dbToolsFirewallQuiet, dbToolsFirewallBegin, dbToolsFirewallStatus, dbToolsFirewallSyncLocked, readInstalledServices,
		dbToolsFirewallDesired, dbToolsFirewallRecordOpened, dbToolsFirewallOpenedBefore}
	t.Cleanup(func() {
		dbToolsFirewallQuiet = saved[0].(func(*Panel, context.Context) bool)
		dbToolsFirewallBegin = saved[1].(func(*Panel, context.Context) (func(), bool))
		dbToolsFirewallStatus = saved[2].(func(*Panel, context.Context) (transport.FirewallStatusResponse, error))
		dbToolsFirewallSyncLocked = saved[3].(func(*Panel, context.Context) error)
		readInstalledServices = saved[4].(func(*Panel, context.Context) ([]string, error))
		dbToolsFirewallDesired = saved[5].(func(*Panel, context.Context) ([]int, []int, error))
		dbToolsFirewallRecordOpened = saved[6].(func(*Panel, context.Context, time.Time) (bool, error))
		dbToolsFirewallOpenedBefore = saved[7].(func(*Panel, context.Context) (bool, error))
	})
	w := &world{}
	dbToolsFirewallQuiet = func(*Panel, context.Context) bool { return true }
	dbToolsFirewallBegin = func(*Panel, context.Context) (func(), bool) { return func() {}, true }
	dbToolsFirewallStatus = func(*Panel, context.Context) (transport.FirewallStatusResponse, error) { return w.status, nil }
	dbToolsFirewallSyncLocked = func(*Panel, context.Context) error { w.syncs++; return w.fail }
	readInstalledServices = func(*Panel, context.Context) ([]string, error) { return []string{"nginx", "phpmyadmin"}, nil }
	dbToolsFirewallDesired = func(*Panel, context.Context) ([]int, []int, error) { return []int{80, 443, 1923, 1924}, []int{53}, nil }
	step := func(status transport.FirewallStatusResponse) *Panel {
		t.Helper()
		w.panel, w.status = &Panel{db: database}, status
		if done := w.panel.dbToolsFirewallStepOnce(context.Background(), time.Now().Add(-dbToolsFirewallFirstWait-time.Second)); !done {
			t.Fatal("the step did not come to an outcome")
		}
		return w.panel
	}
	row := func() bool {
		t.Helper()
		opened, err := dbToolsFirewallOpenedBefore(&Panel{db: database}, context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return opened
	}
	line := func(p *Panel) string {
		t.Helper()
		p.dbTools.listener.started, p.dbTools.listener.state = true, dbToolsStateListening
		lines := p.dbToolsProblems([]serviceObservation{{ID: "phpmyadmin", IsInstalled: true}}, true)
		if len(lines) == 0 {
			return ""
		}
		if len(lines) != 1 || lines[0].Kind != "dbtools_firewall" || lines[0].Action.Kind != "open_dbtools_port" {
			t.Fatalf("lines: %+v", lines)
		}
		return lines[0].Reason
	}
	onlyMissing := transport.FirewallStatusResponse{Enabled: true, TCPPorts: []int{22, 80, 443, 1923}, UDPPorts: []int{53}, SSHPorts: []int{22}}

	// (a) The owner changed the firewall: anything else differs - nothing is
	// re-applied, the line says it.
	for name, status := range map[string]transport.FirewallStatusResponse{
		"an owner's extra port":   {Enabled: true, TCPPorts: []int{22, 80, 443, 1923, 8080}, UDPPorts: []int{53}, SSHPorts: []int{22}},
		"an owner's closed port":  {Enabled: true, TCPPorts: []int{22, 443, 1923}, UDPPorts: []int{53}, SSHPorts: []int{22}},
		"a UDP port of the owner": {Enabled: true, TCPPorts: []int{22, 80, 443, 1923}, UDPPorts: []int{53, 51820}, SSHPorts: []int{22}},
	} {
		w.syncs = 0
		if p := step(status); w.syncs != 0 || line(p) != dbToolsFirewallNotOpened || row() {
			t.Fatalf("%s: synced %d times, line %q, row %v", name, w.syncs, line(p), row())
		}
	}
	// (b) Only 1924 missing: synced once, the row written.
	w.syncs = 0
	if p := step(onlyMissing); w.syncs != 1 || line(p) != "" || !row() {
		t.Fatalf("only 1924 missing: synced %d times, line %q, row %v", w.syncs, line(p), row())
	}
	// A later start finds 1924 closed again (the owner may have closed it on
	// purpose): never opened by itself again; the line and its action remain.
	if p := step(onlyMissing); w.syncs != 1 || line(p) != dbToolsFirewallNotOpened {
		t.Fatalf("after the first opening: synced %d times, line %q", w.syncs, line(p))
	}
	// A sync that fails takes the row back (the next start may try once more).
	if _, err := database.GetDB().Exec(`DELETE FROM panel_settings WHERE key = ?`, settingDBToolsFirewallOpened); err != nil {
		t.Fatal(err)
	}
	w.fail = errors.New("forced apply failure")
	if p := step(onlyMissing); w.syncs != 2 || line(p) != dbToolsFirewallFailed || row() {
		t.Fatalf("a failed sync: synced %d times, line %q, row %v", w.syncs, line(p), row())
	}
	w.fail = nil
	// The row cannot be written: not opened by itself, and the line says so
	// in its own words (second fix round, point 4b).
	dbToolsFirewallRecordOpened = func(*Panel, context.Context, time.Time) (bool, error) { return false, errors.New("read-only database") }
	if p := step(onlyMissing); w.syncs != 2 || line(p) != dbToolsFirewallNotRecorded {
		t.Fatalf("an unwritable row: synced %d times, line %q", w.syncs, line(p))
	}
	dbToolsFirewallRecordOpened = saved[6].(func(*Panel, context.Context, time.Time) (bool, error))
	// The row cannot be read: not opened by itself, in the same own words.
	dbToolsFirewallOpenedBefore = func(*Panel, context.Context) (bool, error) { return false, errors.New("locked") }
	if p := step(onlyMissing); w.syncs != 2 || line(p) != dbToolsFirewallNotRecorded {
		t.Fatalf("an unreadable row: synced %d times, line %q", w.syncs, line(p))
	}
	dbToolsFirewallOpenedBefore = saved[7].(func(*Panel, context.Context) (bool, error))
	// Finding 1924 applied records the row too: the step's work is done.
	if _, err := database.GetDB().Exec(`DELETE FROM panel_settings WHERE key = ?`, settingDBToolsFirewallOpened); err != nil {
		t.Fatal(err)
	}
	step(transport.FirewallStatusResponse{Enabled: true, TCPPorts: []int{22, 80, 443, 1923, 1924}, UDPPorts: []int{53}, SSHPorts: []int{22}})
	if !row() || w.syncs != 2 {
		t.Fatalf("1924 found applied: row %v, synced %d times", row(), w.syncs)
	}
}

// An older release ignores the row: the key is a new one under a prefix no
// reader of panel_settings in this package (exact keys and LIKE prefixes,
// which include every older release's) matches, and nothing but the step
// names it.
func TestDBToolsFirewallRowIsIgnoredByOtherReaders(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	named := 0
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			literal, ok := node.(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(literal.Value)
			if err != nil {
				return true
			}
			if value == settingDBToolsFirewallOpened {
				named++
				if path != "dbtool_firewall.go" {
					t.Errorf("%s names the firewall step's row", fset.Position(literal.Pos()))
				}
			} else if len(value) >= 3 && strings.ContainsAny(value[len(value)-1:], ".:_-/") && strings.HasPrefix(settingDBToolsFirewallOpened, value) {
				// A key prefix (the readers' LIKE prefixes end in a separator).
				t.Errorf("%s: %q is a prefix of the step's row key; a reader by that prefix would see it", fset.Position(literal.Pos()), value)
			}
			return true
		})
	}
	if named != 1 {
		t.Fatalf("the row's key is named %d times, want once", named)
	}
}
