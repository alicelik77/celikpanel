package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice C2, part 4: the orders of events that a test can show.

// The earlier release brought back by hand after the step: its Agent knows
// only the 8306 form and alpha.103's (exactly the two comparisons its
// managedDBToolsConfig makes), so the keyed form reads to it as changed
// outside CelikPanel, with the words below; after the owner deletes the file
// it writes the 8306 form again, and this release keys that one again with a
// NEW key (second fix round, point 1: the key file left behind is not
// reused).
func TestDBToolsOrderTheEarlierReleaseAfterTheStep(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	keyed := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, dbToolsServerLimits{BodyLimit: true, ReadTimeout: true})
	parts, partRoots, partSockets := dbToolsFormParts(keyed)
	earlierRecognises := keyed == renderDBToolsConfig(parts, partRoots, partSockets) || keyed == legacyRenderDBToolsConfig(parts, partRoots, partSockets)
	if earlierRecognises {
		t.Fatalf("the earlier release cannot know the keyed form")
	}
	refusal := (&errPHPToolConfigOwnerEdited{Path: dbToolsConfPath}).Error()
	if !strings.Contains(refusal, "delete this one to let CelikPanel write it again") {
		t.Fatalf("the earlier release's words name the one action: %s", refusal)
	}
	// The earlier release wrote its own form again; the key file was kept.
	key, _ := testDBToolsKeyOps(t)
	if err := os.WriteFile(key.path, []byte(testDBToolsKeyA+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(key.path, 0o640); err != nil {
		t.Fatal(err)
	}
	host := testDBToolsHost(renderDBToolsConfig(tools, roots, sockets), 0o644)
	row := closeDBToolsServerWith(context.Background(), host.ops(t, key))
	now, _, _ := readDBToolsKey(key)
	if row.State != transport.SideDoorsDBToolsWritten || strings.Contains(host.written[0], testDBToolsKeyA) || now == testDBToolsKeyA || !strings.Contains(host.written[0], `"`+now+`"`) {
		t.Fatalf("this release keys it again with a new key: %+v", row)
	}
}

// The owner removes CelikPanel and keeps nginx: the leftover file depends on
// nothing of CelikPanel's. It listens on the loopback address only, includes
// only nginx's own fastcgi_params, and names no CelikPanel path outside its
// comments (the key is in the file itself; the key file, the panel and the
// Agent may all be gone). nginx does not check an alias folder or a FastCGI
// socket when it starts, so a tool package or PHP-FPM removed with
// CelikPanel does not stop nginx either: the tools' locations then answer
// 404 or 502 to the loopback address, and every other request 403.
func TestDBToolsOrderTheLeftoverFileNeedsNothingOfCelikPanels(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	conf := renderDBToolsKeyedConfig(tools, roots, sockets, testDBToolsKeyA, dbToolsServerLimits{BodyLimit: true, ReadTimeout: true})
	statements, ok := nginxStatements("tools", conf)
	if !ok {
		t.Fatal("the keyed form reads as nginx text")
	}
	for _, statement := range statements {
		joined := strings.Join(statement.words, " ")
		switch statement.words[0] {
		case "include":
			if joined != "include fastcgi_params" {
				t.Fatalf("only nginx's own fastcgi_params is included: %s", joined)
			}
		case "listen":
			if joined != "listen 127.0.0.1:8306" {
				t.Fatalf("loopback only: %s", joined)
			}
		}
		if statement.words[0] == "fastcgi_param" {
			// A value handed to PHP per request (the PHP check's script
			// path); nginx opens nothing of it.
			continue
		}
		for _, path := range []string{"/etc/celikpanel", "/run/celikpanel", "/opt/celikpanel", "/var/lib/celikpanel"} {
			if strings.Contains(joined, path) {
				t.Fatalf("a directive depends on CelikPanel's %s: %s", path, joined)
			}
		}
	}
}

// A tool installed, removed or moved after the step: the file stays keyed
// with its key (dbToolsNextForm); the last tool removed deletes the file,
// and the next install writes it keyed again, with a new key (second fix
// round, point 1). A key file made bad in between stops that write rather
// than writing it open.
func TestDBToolsOrderToolsChangedAfterTheStep(t *testing.T) {
	tools, roots, sockets := testDBToolsParts()
	key, _ := testDBToolsKeyOps(t)
	if _, _, err := ensureDBToolsKey(key); err != nil {
		t.Fatal(err)
	}
	made, _, _ := readDBToolsKey(key)
	keyed := renderDBToolsKeyedConfig(tools, roots, sockets, made, dbToolsServerLimits{ReadTimeout: true})
	// One tool removed, its PHP moved: the form, key and lines stay.
	isKeyed, got, limits, err := dbToolsNextForm(keyed, key)
	next := renderDBToolsKeyedConfig(tools[:1], roots, map[string]string{"phpmyadmin": "/run/php/php8.3-fpm-celikpanel-phpmyadmin.sock"}, got, limits)
	if !isKeyed || err != nil || got != made || !managedDBToolsConfig(next) || limits != (dbToolsServerLimits{ReadTimeout: true}) {
		t.Fatalf("a change of tools keeps the keyed form: %v %v", isKeyed, err)
	}
	// Every tool removed (no file), then one installed again.
	isKeyed, got, _, err = dbToolsNextForm("", key)
	if now, _, _ := readDBToolsKey(key); !isKeyed || got == made || got != now || err != nil {
		t.Fatalf("an install after the step is keyed with a new key: %v %v", isKeyed, err)
	}
	if err := os.Chmod(key.path, 0o644); err != nil {
		t.Fatal(err)
	}
	var bad *errDBToolsKey
	if _, _, _, err := dbToolsNextForm("", key); !errors.As(err, &bad) {
		t.Fatalf("no file is written open or keyed without a good key: %v", err)
	}
}
