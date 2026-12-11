package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestATimeTheScreenCannotRunOrAnEmptyCommandIsRefusedWithWords (alpha.164,
// the alpha.163 lab): @reboot answered 500 "internal server error" and an
// empty command was written as a line that made no timer and was not listed.
// Both are now 400 with a plain sentence, for a new task and a changed one,
// before the Agent is asked; nothing is saved. The Agent's own refusals of
// the same (an Agent asked by another path) get the same words.
func TestATimeTheScreenCannotRunOrAnEmptyCommandIsRefusedWithWords(t *testing.T) {
	agent := &cronMutationTestAgent{success: true}
	panel := newCronMutationTestPanel(t, agent)
	send := func(method string, fields map[string]string) (int, apiErrorBody) {
		body, _ := json.Marshal(fields)
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(method, "/api/v1/domains/34/cron", strings.NewReader(string(body)))
		if method == http.MethodPost {
			panel.handleAddCronJob(recorder, request, testCronTenant)
		} else {
			panel.handleUpdateCronJob(recorder, request, testCronTenant)
		}
		var answer apiErrorBody
		_ = json.Unmarshal(recorder.Body.Bytes(), &answer)
		return recorder.Code, answer
	}
	for _, schedule := range []string{"@reboot", "@daily", "@hourly", "@yearly", "@every", "61x * * * *", "* * * *", "0 3 * * * *", ""} {
		for _, method := range []string{http.MethodPost, http.MethodPut} {
			code, answer := send(method, map[string]string{"id": "x", "schedule": schedule, "command": "/usr/bin/backup", "version": "ct1-test"})
			if code != http.StatusBadRequest || answer.Code != errCodeCronScheduleUnsupported || answer.Error != cronScheduleUnsupportedMessage {
				t.Fatalf("%s %q: %d %+v", method, schedule, code, answer)
			}
		}
	}
	for _, command := range []string{"", " ", "\t", "  \t "} {
		for _, method := range []string{http.MethodPost, http.MethodPut} {
			code, answer := send(method, map[string]string{"id": "x", "schedule": "* * * * *", "command": command, "version": "ct1-test"})
			if code != http.StatusBadRequest || answer.Code != errCodeCronCommandEmpty || answer.Error != cronCommandEmptyMessage {
				t.Fatalf("%s %q: %d %+v", method, command, code, answer)
			}
		}
	}
	if agent.calls != 0 {
		t.Fatalf("a refused task reached the Agent %d times", agent.calls)
	}
	if !strings.Contains(cronScheduleUnsupportedMessage, "five fields") || !strings.Contains(cronScheduleUnsupportedMessage, "@reboot") {
		t.Fatalf("the sentence does not say which times are accepted: %s", cronScheduleUnsupportedMessage)
	}

	// The Agent's own words for the same refusals.
	for _, tc := range []struct {
		agentErr string
		code     string
	}{
		{"invalid cron schedule: @reboot", errCodeCronScheduleUnsupported},
		{transport.CronCommandEmpty, errCodeCronCommandEmpty},
	} {
		agent.err = errors.New(tc.agentErr)
		code, answer := send(http.MethodPost, map[string]string{"schedule": "0 3 * * *", "command": "true", "version": "ct1-test"})
		if code != http.StatusBadRequest || answer.Code != tc.code {
			t.Fatalf("the Agent's %q: %d %+v", tc.agentErr, code, answer)
		}
	}

	// An ordinary task still goes through.
	agent.err = nil
	if code, answer := send(http.MethodPost, map[string]string{"schedule": "*/15 2-22 * * 1,3,5", "command": "php -q cron.php", "version": "ct1-test"}); code != http.StatusOK {
		t.Fatalf("an ordinary task: %d %+v", code, answer)
	}
}
