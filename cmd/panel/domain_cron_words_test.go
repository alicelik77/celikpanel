package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Lab of 15 December 2026 (scheduled tasks): a limit refusal reached the
// screen as "cron.min_interval_minutes is below the minimum 5", and the
// customer's list answer carried "/etc/celikpanel-cron/3.d/1.sh".

func TestAScheduledTaskLimitRefusalIsSaidInWords(t *testing.T) {
	cases := []struct {
		refusal settingRefusal
		reason  string
		says    []string
	}{
		{settingRefusal{Key: settingCronMinIntervalMin, Value: 1, Limit: 5, SetBy: settingSetByServer},
			settingRefusalCronMinInterval, []string{"Nothing was saved", "every 1 minutes", "at least 5 minutes apart", "the server administrator"}},
		{settingRefusal{Key: settingCronJobs, Value: 4, Limit: 3, SetBy: settingSetByReseller, SetByName: "bayi"},
			settingRefusalCronMaxJobs, []string{"Nothing was saved", "at most 3 scheduled tasks", "your provider (bayi)"}},
	}
	for _, c := range cases {
		recorder := httptest.NewRecorder()
		writeSettingAboveLimit(recorder, []settingRefusal{c.refusal})
		body := decodeAPIError(t, recorder)
		if recorder.Code != http.StatusConflict || body.Code != errCodeSettingAboveLimit || body.Reason != c.reason ||
			body.Vars["limit"] == "" || body.Vars["value"] == "" {
			t.Fatalf("%s: %d %+v", c.refusal.Key, recorder.Code, body)
		}
		if strings.Contains(body.Error, c.refusal.Key) {
			t.Fatalf("%s: the setting's key is in the sentence: %q", c.refusal.Key, body.Error)
		}
		for _, part := range c.says {
			if !strings.Contains(body.Error, part) {
				t.Errorf("%s: %q lacks %q", c.refusal.Key, body.Error, part)
			}
		}
	}
	// Other settings keep their sentence and have no reason.
	recorder := httptest.NewRecorder()
	writeSettingAboveLimit(recorder, []settingRefusal{{Key: settingPHPProcesses, Value: 9, Limit: 4, SetBy: settingSetByServer}})
	if body := decodeAPIError(t, recorder); body.Reason != "" || !strings.Contains(body.Error, "above the limit 4") {
		t.Fatalf("php refusal = %+v", body)
	}
}

func TestATaskListCarriesNoServerPathForACustomer(t *testing.T) {
	lines := []string{
		"/etc/celikpanel-cron/3.d/1.sh: 1: cannot create /run/celikpanel-ftp/x: Permission denied",
		"/etc/celikpanel-cron/3.d/1.sh: line 2: missing: command not found",
		"2026-12-16 backup done",
	}
	agent := &cronMutationTestAgent{listVersion: "ct1-abc", listJobs: []transport.CronJob{{
		ID: "a1", Schedule: "0 5 * * *", Command: "date +%F > out.txt", Enabled: true,
		Run: &transport.SiteTaskRun{State: "failed", Output: append([]string(nil), lines...)},
	}}}
	read := func(caller *Caller) []string {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		if caller != nil {
			request = request.WithContext(context.WithValue(request.Context(), callerKey, caller))
		}
		recorder := httptest.NewRecorder()
		newCronMutationTestPanel(t, agent).handleListCronJobs(recorder, request, testCronTenant)
		var list transport.ListCronJobsResponse
		if err := json.Unmarshal(recorder.Body.Bytes(), &list); err != nil || len(list.Jobs) != 1 || list.Jobs[0].Run == nil {
			t.Fatalf("list %q: %v", recorder.Body.String(), err)
		}
		if list.Jobs[0].Command != "date +%F > out.txt" {
			t.Fatalf("the command changed: %q", list.Jobs[0].Command)
		}
		return list.Jobs[0].Run.Output
	}
	customer := &Caller{ID: 7, Role: roleCustomer, AccountType: core.AccountTypeAccount, CustomerID: 7}
	for _, caller := range []*Caller{customer, {ID: 8, Role: roleReseller, AccountType: core.AccountTypeAccount}, nil} {
		got := read(caller)
		want := []string{"cannot create /run/celikpanel-ftp/x: Permission denied", "missing: command not found", "2026-12-16 backup done"}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Fatalf("customer output = %q", got)
		}
	}
	// The administrator reads the lines as the shell wrote them.
	admin := &Caller{ID: 1, Role: roleAdmin, AccountType: core.AccountTypeAccount}
	if got := read(admin); strings.Join(got, "\n") != strings.Join(lines, "\n") {
		t.Fatalf("administrator output = %q", got)
	}
}
