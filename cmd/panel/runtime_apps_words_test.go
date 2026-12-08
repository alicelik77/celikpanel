package main

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// A failed deploy again of a program the site already points to (the owner's
// server, 6 Dec 2026): the health wait's sentence says that the site's
// visitors get the program's answer, never "the site was not switched to it";
// the view says that the site points to the program (a field) and gives the
// page the health path and the HTTP status by name, so the page words them in
// its own language. A first deploy that fails keeps "not switched".
func TestRuntimeHealthFailureSaysWhatTheSiteAnswers(t *testing.T) {
	f := newRuntimeFixture(t)
	f.offerRuntime(t, "")
	f.create(t)
	// The first deploy fails at the health wait: the site was not switched.
	f.rt.healthBad = true
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-runtime-words-1"}`), http.StatusAccepted, "")
	op := f.waitRuntimeOperation(t, "op-runtime-words-1")
	if op.Reason != "health_failing" || !strings.HasSuffix(op.Message, ", so the site was not switched to it") {
		t.Fatalf("first deploy: %+v", op)
	}
	v := f.view(t, 9703)
	if v.App == nil || v.App.Published || v.Operation == nil {
		t.Fatalf("first deploy view: %+v", v.App)
	}
	if want := map[string]string{"path": "/", "status": "502"}; !reflect.DeepEqual(v.Operation.Vars, want) || v.Operation.Output != "" || v.Operation.OutputFrom != "" {
		t.Fatalf("first deploy parts: %+v %q %q", v.Operation.Vars, v.Operation.Output, v.Operation.OutputFrom)
	}
	// A healthy deploy switches the site to the program.
	f.rt.healthBad = false
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-runtime-words-2"}`), http.StatusAccepted, "")
	if op := f.waitRuntimeOperation(t, "op-runtime-words-2"); op.State != "succeeded" {
		t.Fatalf("healthy deploy: %+v", op)
	}
	if v := f.view(t, 9703); !v.App.Published {
		t.Fatal("the site points to the program, and the view does not say so")
	}
	// The deploy again fails at the health wait: the site already points to it.
	f.rt.healthBad = true
	wantStatus(t, f.as(t, 9703, http.MethodPost, runtimePath+"/deploy", `{"operation_id":"op-runtime-words-3"}`), http.StatusAccepted, "")
	op = f.waitRuntimeOperation(t, "op-runtime-words-3")
	if op.Reason != "health_failing" || strings.Contains(op.Message, "not switched") || !strings.Contains(op.Message, "the site already points to it, so its visitors get this answer") {
		t.Fatalf("deploy again: %+v", op)
	}
	v = f.view(t, 9703)
	if !v.App.Published || v.Operation.Vars["status"] != "502" || v.Operation.Vars["path"] != "/" || v.Operation.Output != "" {
		t.Fatalf("deploy again view: published=%v %+v", v.App.Published, v.Operation)
	}
	// What the server does is unchanged: the program keeps running.
	a, _, _ := f.panel.runtimeAppForDomain(context.Background(), 9902)
	if !f.rt.units[a.ID].Active {
		t.Fatal("the program was stopped")
	}
}

// Every message a runtime-app operation stores, split into our sentence's
// parameters and the part that is not ours (the system's text, pip's lines),
// with what it is. Our own fixed sentences give no output: the page words
// them by the reason and shows no English.
func TestRuntimeOperationPartsSeparateOurSentenceFromOthers(t *testing.T) {
	type want struct {
		vars   map[string]string
		output string
		from   string
	}
	cases := []struct {
		reason, message string
		want            want
	}{
		// The health wait: the alpha.160 sentence, and both of this round's.
		{"health_failing", "the program did not answer /health with a success or client status (HTTP 503), so the site was not switched to it",
			want{map[string]string{"path": "/health", "status": "503"}, "", ""}},
		{"health_failing", runtimeHealthFailingMessage("/up", "HTTP 503", true), want{map[string]string{"path": "/up", "status": "503"}, "", ""}},
		{"health_failing", runtimeHealthFailingMessage("/", "no answer", false), want{map[string]string{"path": "/"}, "", ""}},
		// A Python app that ran before: its previous environment.
		{"health_failing", runtimeHealthFailingMessage("/", "HTTP 500", true) + ". The app was put back on its previous environment (venv-3) and restarted; the code in app/src is what you uploaded",
			want{map[string]string{"path": "/", "status": "500", "rollback": "restarted", "previous": "3"}, "", ""}},
		{"start_failed", "the program stopped while starting (exit-code); its log shows why. The unit names the previous environment (venv-2) again, but it did not restart; start it on this page",
			want{map[string]string{"rollback": "not_restarted", "previous": "2"}, "", ""}},
		{"not_listening", "the program runs but did not listen on 127.0.0.1:30001 in time. Going back to the previous environment failed too: unit_write: disk full",
			want{map[string]string{"rollback": "failed"}, "unit_write: disk full", "system"}},
		// Ours, whole.
		{"not_listening", "the program runs but did not listen on 127.0.0.1:30001 in time; it must read PORT and HOST from its environment (or use {port} in its arguments)", want{}},
		{"port_taken", "another program already listens on 127.0.0.1:30001, so this one was stopped", want{}},
		{"listens_elsewhere", "the program listened on 0.0.0.0:30001, not only on 127.0.0.1; it was stopped. Read HOST and PORT from the environment and listen on 127.0.0.1", want{}},
		{"oom", "the program used more memory than its limit and was stopped by the kernel", want{}},
		{"restart_loop", "the program stopped again and again right after starting, so systemd stopped restarting it; its log shows why", want{}},
		{"start_failed", "the program stopped while starting (exit-code); its log shows why", want{}},
		{"held", "the administrator put uploaded programs on a security hold", want{}},
		{"not_offered", "the administrator no longer offers uploaded programs", want{}},
		{"suspended", "the subscription is suspended", want{}},
		{"app_missing", "the app record is gone", want{}},
		{"unit_missing", "the app's unit is not on the server; deploy the app again", want{}},
		{"verify", "the unit's final state could not be confirmed", want{}},
		{"entry_missing", "app/bin/server is not on the server; upload it over SFTP (or SSH) into app/bin, next to public_html", want{}},
		{"app_folder_not_owned", "app is not owned by the site's account", want{}},
		{"agent_unreachable", "the server did not answer while the program started", want{}},
		{"invalid_request", "a request is required", want{}},
		{"build_failed", "the server has no finished build of this deploy; deploy again", want{}},
		{"build_failed", "the build did not finish in time (the server did not say it ended); the running app was not changed. Deploy again", want{}},
		{"pypi_unreachable", "the build could not reach pypi.org; the running app was not changed", want{}},
		// The system's text behind our words.
		{"agent_unreachable", "the server did not answer: dial unix /run/celikpanel/agent.sock: connect: no such file or directory",
			want{nil, "dial unix /run/celikpanel/agent.sock: connect: no such file or directory", "system"}},
		{"agent_unreachable", "the offering could not be read: database is locked", want{nil, "database is locked", "system"}},
		{"publish", "the program runs, but the domain's nginx file could not be written: nginx -t failed", want{nil, "nginx -t failed", "system"}},
		{"systemctl", "systemctl restart celikrt-7.service: exit status 1: Job failed", want{nil, "systemctl restart celikrt-7.service: exit status 1: Job failed", "system"}},
		{"unit_write", "the unit could not be written (failed write): read-only file system", want{nil, "read-only file system", "system"}},
		{"files", "the unit is removed, but the app folder could not be removed: permission denied", want{nil, "permission denied", "system"}},
		{"gate_unread", "CelikPanel could not read the subscription's permissions from its own records: database is locked", want{nil, "database is locked", "system"}},
		{"sandbox_proof", "the running program's sandbox differs from its profile (property_mismatch: NoNewPrivileges=no); it was stopped and not published",
			want{nil, "property_mismatch: NoNewPrivileges=no", "system"}},
		{"build_failed", "next environment: too many environments", want{nil, "next environment: too many environments", "system"}},
		// R4a: a refused reach-table entry, both of the Agent's sentences
		// (cmd/agent/site_reach.go): the administrator's only, never "server".
		{"reach_entry", "CelikPanel could not give this program its port on this server, so it was not started; the server's administrator has been shown why in Monitoring",
			want{nil, "CelikPanel could not give this program its port on this server, so it was not started; the server's administrator has been shown why in Monitoring", "system"}},
		{"reach_entry", "port 30001 is in use by another website's program on this server, so it was not given to this program; the site's owner chooses another port, or the administrator frees that one",
			want{nil, "port 30001 is in use by another website's program on this server, so it was not given to this program; the site's owner chooses another port, or the administrator frees that one", "system"}},
		// pip's own lines.
		{"build_failed", "pip stopped with an error (exit-code); the running app was not changed. pip: ERROR: Could not find a version | ERROR: No matching distribution",
			want{nil, "ERROR: Could not find a version | ERROR: No matching distribution", "tool"}},
		{"wheel_unavailable", "numpy has no ready-made package (wheel) for Python 3.13 on PyPI, or no such package exists; the running app was not changed. pip: ERROR: numpy",
			want{map[string]string{"package": "numpy"}, "ERROR: numpy", "tool"}},
		// A reason this panel does not know: the server's whole message.
		{"something_new", "a sentence from a newer agent", want{nil, "a sentence from a newer agent", "server"}},
		{"health_failing", "", want{}},
	}
	for _, c := range cases {
		vars, output, from := runtimeOperationParts(c.reason, c.message)
		if !reflect.DeepEqual(vars, c.want.vars) || output != c.want.output || from != c.want.from {
			t.Errorf("%s %q:\n got %v %q %q\nwant %v %q %q", c.reason, c.message, vars, output, from, c.want.vars, c.want.output, c.want.from)
		}
	}
}
