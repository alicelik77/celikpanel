package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The server's set of worded reasons is the screen's: every
// svcapps.reason.<reason> key of the web's word files (any part, both
// languages) and nothing else.
func TestServiceAppWordedReasonsAreTheScreens(t *testing.T) {
	key := regexp.MustCompile(`'svcapps\.reason\.([a-z0-9_]+)'\s*:`)
	for _, language := range []string{"en", "tr"} {
		files, err := filepath.Glob(filepath.Join("..", "..", "web", "src", "i18n", "screens", "*", language+".ts"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no word files (%v)", language, err)
		}
		found := map[string]bool{}
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range key.FindAllStringSubmatch(string(raw), -1) {
				found[m[1]] = true
			}
		}
		var missing, extra []string
		for reason := range found {
			if !serviceAppWordedReasons[reason] {
				missing = append(missing, reason)
			}
		}
		for reason := range serviceAppWordedReasons {
			if !found[reason] {
				extra = append(extra, reason)
			}
		}
		sort.Strings(missing)
		sort.Strings(extra)
		if len(missing) > 0 || len(extra) > 0 {
			t.Fatalf("%s: worded on the screen but not in serviceAppWordedReasons: %v; in the set without a sentence: %v",
				language, missing, extra)
		}
	}
}

// A failed AI-app operation's message (the Agent's English) reaches only the
// administrator when its reason has a sentence of its own, in the domain's
// view and in the accepted answer; since fix round 9 (the lab's H1, the
// sweep) an unworded reason's message is the administrator's only as well
// (the screen then says the administrator sees why).
func TestServiceAppFailedMessageIsTheAdministratorsWhereTheReasonIsWorded(t *testing.T) {
	f := newServiceAppFixture(t)
	f.exec(t, `INSERT INTO service_app_installs (id, subscription_id, domain_id, site_id, app_id, version, target_version, port, aux_port, state)
		VALUES (77, 9802, 9902, 9940, 'n8n', '2.40.0', '2.40.0', 21002, 21003, 'failed')`)
	const agentEnglish = "CelikPanel could not give this program its port 21002 on this server: it is held by another account"
	for _, c := range []struct {
		reason string
		worded bool
	}{{"reach_entry", true}, {"unit_edited", true}, {"systemctl", false}} {
		t.Run(c.reason, func(t *testing.T) {
			f.exec(t, `DELETE FROM service_app_operations`)
			opID := "op-words-" + strings.ReplaceAll(c.reason, "_", "-")
			f.exec(t, `INSERT INTO service_app_operations (id, install_id, kind, state, step, class, reason, message)
				VALUES ('`+opID+`', 77, 'install', 'failed', 'activate', 'verified_failure', '`+c.reason+`', '`+agentEnglish+`')`)
			for _, who := range []struct {
				name  string
				id    int
				admin bool
			}{{"customer", 9703, false}, {"reseller", 9702, false}, {"administrator", 9701, true}} {
				// Fix round 9 (the lab's H1, the sweep): the administrator's only,
				// whether or not the reason has its own sentence.
				wantMessage := who.admin

				rec := f.as(t, who.id, http.MethodGet, "/api/v1/domains/9902/service-apps", "")
				wantStatus(t, rec, http.StatusOK, "")
				var view serviceAppsDomainView
				if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
					t.Fatal(err)
				}
				if view.Operation == nil || view.Operation.ID != opID || view.Operation.Reason != c.reason || view.Operation.State != "failed" {
					t.Fatalf("%s: the view's operation: %+v", who.name, view.Operation)
				}
				if got := view.Operation.Message == agentEnglish; got != wantMessage {
					t.Fatalf("%s, %s: the view carries the message %v, want %v (%q)", who.name, c.reason, got, wantMessage, view.Operation.Message)
				}
				if !wantMessage && strings.Contains(rec.Body.String(), "held by another account") {
					t.Fatalf("%s: the Agent's English is in the view: %s", who.name, rec.Body.String())
				}

				// The same request again (a lost answer) answers the operation.
				rec = f.as(t, who.id, http.MethodPost, "/api/v1/domains/9902/service-apps/install",
					`{"app":"n8n","operation_id":"`+opID+`"}`)
				wantStatus(t, rec, http.StatusOK, "")
				var accepted struct {
					Operation serviceAppOperation `json:"operation"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &accepted); err != nil {
					t.Fatal(err)
				}
				if accepted.Operation.ID != opID || accepted.Operation.Reason != c.reason {
					t.Fatalf("%s: the accepted answer: %+v", who.name, accepted.Operation)
				}
				if got := accepted.Operation.Message == agentEnglish; got != wantMessage {
					t.Fatalf("%s, %s: the accepted answer carries the message %v, want %v", who.name, c.reason, got, wantMessage)
				}
			}
			// The record keeps the message.
			if op := f.waitOperation(t, opID); op.Message != agentEnglish {
				t.Fatalf("the stored message changed: %q", op.Message)
			}
		})
	}
}
