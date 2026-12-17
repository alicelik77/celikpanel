//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R4c6 (17 December 2026; the re-read's N3): a step the server refused to
// start with a site's account is handed on by every caller as what it is: a
// prerequisite of the server, the administrator's, with the step's whole
// line, never as the program's own failure, never cut, never retried.

// testStepRefusal is a refusal whose line is longer than every bound a
// caller had (200, 300, 400, 600 characters), its last sentence at the end.
func testStepRefusal() *siteAccountRefusal {
	return newSiteAccountRefusal("celikpanel-sandbox: nothing was run as the site's account: the site account's own copy of the account files is not ready (" +
		strings.Repeat("a long reason ", 60) + "). Who acts: the server's administrator. The operation can be started again from the panel once that is corrected.")
}

func wholeRefusal(t *testing.T, where, got string, refusal *siteAccountRefusal) {
	t.Helper()
	if got != refusal.Error() || !strings.HasPrefix(got, transport.SiteStepRefused+": ") || !strings.HasSuffix(got, "once that is corrected.") {
		t.Errorf("%s: the refusal is not handed on whole and first: %q", where, got)
	}
}

func TestARefusedStepIsHandedOnWholeByEveryAnswer(t *testing.T) {
	refusal := testStepRefusal()
	wrapped := fmt.Errorf("mkdir: %w", refusal)
	other := errors.New("exit status 125")

	// Runtime and service applications: a prerequisite, reason step_refused.
	runtime := &transport.RuntimeAppStepResponse{Done: true}
	if !runtimeStepRefused(runtime, wrapped) || runtime.Done || runtime.Class != transport.RuntimeAppPrerequisite || runtime.Reason != transport.SiteStepRefusedReason {
		t.Fatalf("runtime: %+v", runtime)
	}
	wholeRefusal(t, "runtime", runtime.Error, refusal)
	if runtimeStepRefused(&transport.RuntimeAppStepResponse{}, other) {
		t.Fatal("runtime: another error is read as a refused step")
	}
	service := &transport.ServiceAppStepResponse{Done: true}
	if !serviceAppStepRefused(service, wrapped) || service.Done || service.Class != transport.ServiceAppPrerequisite || service.Reason != transport.SiteStepRefusedReason {
		t.Fatalf("service: %+v", service)
	}
	wholeRefusal(t, "service", service.Error, refusal)
	if serviceAppStepRefused(&transport.ServiceAppStepResponse{}, other) {
		t.Fatal("service: another error is read as a refused step")
	}

	// The catalogue: its own limit word and a prerequisite.
	if catalogStepLimit(wrapped) != transport.AppStepRefused || catalogStepLimit(other) != "" {
		t.Fatal("catalogue: the step's limit word")
	}
	kind, message := "", ""
	if !catalogStepRefusedAnswer(wrapped, &kind, &message) || kind != transport.AppFailPrerequisite {
		t.Fatalf("catalogue: %q", kind)
	}
	wholeRefusal(t, "catalogue", message, refusal)
	if catalogStepRefusedAnswer(other, &kind, &message) {
		t.Fatal("catalogue: another error is read as a refused step")
	}

	// WordPress: its code, the whole line, never "copy x: ..." cut at 200.
	if wordpressToolCode(wrapped) != transport.SiteStepRefused {
		t.Fatal("WordPress: the code")
	}
	code, text := classifyWordPressRunError(wrapped)
	if code != transport.SiteStepRefused {
		t.Fatalf("WordPress: %q", code)
	}
	wholeRefusal(t, "WordPress status", text, refusal)
	wholeRefusal(t, "WordPress step", siteAccountAnswer("copy wp-admin: ", wrapped, 200), refusal)
	if got := siteAccountAnswer("copy wp-admin: ", other, 200); got != "copy wp-admin: exit status 125" {
		t.Fatalf("another error: %q", got)
	}

	// The database loads: the sign-in's and the restore's answer.
	if got := databaseLoadFailure(wrapped); got != error(refusal) {
		t.Fatalf("restore: %v", got)
	}
	wholeRefusal(t, "cPanel import", cpmoveDatabaseCommandError("import", false, wrapped), refusal)

	// PHP: its own code, the whole line.
	if got := perSitePHPStepRefusal(wrapped); got == nil || got.Code != PerSitePHPStepRefused || got.Detail != refusal.Error() {
		t.Fatalf("PHP: %+v", got)
	}
	if perSitePHPStepRefusal(other) != nil {
		t.Fatal("PHP: another error is read as a refused step")
	}
}

// A new PHP site whose sessions folder step is refused: nothing after it
// runs, the code is the step's and the answer keeps the whole line.
func TestANewPHPSiteStopsAtARefusedStep(t *testing.T) {
	refusal := testStepRefusal()
	h := fakePerSitePHPHost(t)
	perSitePHPSessions = func(serviceAppAccount) error { h.order = append(h.order, "sessions"); return refusal }
	err := writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
	var failed *perSitePHPError
	if !errors.As(err, &failed) || failed.Code != PerSitePHPStepRefused || !failed.Undone {
		t.Fatalf("%v", err)
	}
	wholeRefusal(t, "sessions", failed.Detail, refusal)
	if strings.Join(h.order, "|") != "prepare|slice|sessions" {
		t.Fatalf("went on after the refusal: %q", h.order)
	}
	if _, statErr := os.Stat(h.configFile()); statErr == nil {
		t.Fatal("a configuration was written")
	}
	reply := &transport.CreateSiteResponse{}
	refuseCreateSitePHPService(reply, "shop.example.com", "php", err, nil)
	if reply.ErrorCode != transport.SitePHPServiceFailed || reply.ErrorDetail != PerSitePHPStepRefused+": "+refusal.Error() {
		t.Fatalf("the creation's answer cut or lost the line: %q %q", reply.ErrorCode, reply.ErrorDetail)
	}

	// PHP-FPM's own check refused as a step: the step's code, not "the
	// configuration was refused"; what this attempt wrote is taken back.
	h = fakePerSitePHPHost(t)
	perSitePHPConfigTest = func(serviceAppAccount, string, string) error { h.order = append(h.order, "check"); return refusal }
	err = writePerSitePHPService(context.Background(), perSitePHPFixtureRequest())
	if !errors.As(err, &failed) || failed.Code != PerSitePHPStepRefused || !strings.HasPrefix(failed.Detail, refusal.Error()) {
		t.Fatalf("%v", err)
	}
	if _, statErr := os.Stat(h.configFile()); statErr == nil {
		t.Fatal("the refused configuration was kept")
	}
	for _, step := range h.order {
		if strings.HasPrefix(step, "systemctl start") {
			t.Fatalf("started after the refusal: %q", h.order)
		}
	}
}

// The PHP settings and the version switch answer a refused check with the
// step's reason and line; any other result stays as it was.
func TestAPHPChangeAnswersARefusedCheck(t *testing.T) {
	refusal := testStepRefusal()
	refused := perSitePHPStepRefusal(refusal)
	failedResult := transport.SiteFileResult{Outcome: transport.SiteFileOutcomeFailed, Reason: transport.SiteFileReasonConfigRefused, Detail: "PHP 8.4 refuses", Restore: transport.SiteFileRestoreConfirmed}
	got, err := perSitePHPStepRefusedResult(failedResult, nil, refused)
	if err != nil || got.Reason != transport.SiteFileReasonStepRefused || got.Restore != transport.SiteFileRestoreConfirmed {
		t.Fatalf("%+v %v", got, err)
	}
	wholeRefusal(t, "change", got.Detail, refusal)
	for name, c := range map[string]struct {
		result  transport.SiteFileResult
		err     error
		refused *perSitePHPError
	}{
		"no refusal":      {failedResult, nil, nil},
		"written":         {transport.SiteFileResult{Outcome: transport.SiteFileOutcomeWritten}, nil, refused},
		"an error beside": {failedResult, errors.New("lock"), refused},
	} {
		got, err := perSitePHPStepRefusedResult(c.result, c.err, c.refused)
		if !reflect.DeepEqual(got, c.result) || err != c.err {
			t.Errorf("%s: changed: %+v %v", name, got, err)
		}
	}
}
