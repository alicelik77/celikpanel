package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// First-day corrections: on Ubuntu 26.04 /usr/bin/timeout is a link, the
// Agent's host detection refused it, and the setup's plan request answered a
// bare 500 "internal server error". The plan answer now says the Agent's own
// reason, that nothing was changed and what to do.
func TestServerSetupPlanSaysAHostDetectionRefusal(t *testing.T) {
	agentErr := errors.New("detect host platform: inspect bounded-command executable: untrusted present timeout executable: timeout fixed executable must not be symbolic: /usr/bin/timeout")
	for _, err := range []error{agentErr, fmt.Errorf("%w: %w", errAgentRPCPlatformIdentityUnavailable, agentErr)} {
		recorder := httptest.NewRecorder()
		writeServerSetupPlanFailure(recorder, err)
		if recorder.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d (body %s)", recorder.Code, http.StatusConflict, recorder.Body.String())
		}
		var body apiErrorBody
		if decodeErr := json.Unmarshal(recorder.Body.Bytes(), &body); decodeErr != nil {
			t.Fatal(decodeErr)
		}
		cause := "inspect bounded-command executable: untrusted present timeout executable: timeout fixed executable must not be symbolic: /usr/bin/timeout"
		if body.Code != serverSetupHostUnidentifiedCode || len(body.Details) != 1 || body.Details[0] != cause {
			t.Fatalf("body = %+v, want code %q and the Agent's cause", body, serverSetupHostUnidentifiedCode)
		}
		for _, want := range []string{"/usr/bin/timeout", "Nothing was changed", "correct this on the server itself"} {
			if !strings.Contains(body.Error, want) {
				t.Fatalf("message %q lacks %q", body.Error, want)
			}
		}
	}
}

func TestServerSetupPlanOtherFailuresStayServerErrors(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeServerSetupPlanFailure(recorder, errors.New("database is locked"))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), serverSetupHostUnidentifiedCode) {
		t.Fatalf("an ordinary failure was named a host detection refusal: %s", recorder.Body.String())
	}
}

func TestServerSetupHostDetectionCauseIsPrintableAndBounded(t *testing.T) {
	cause, ok := serverSetupHostDetectionCause(errors.New("detect host platform: bad\x1b[31m\n" + strings.Repeat("x", 400)))
	if !ok || strings.ContainsAny(cause, "\x1b\n") || len([]rune(cause)) > 300 {
		t.Fatalf("cause = %q, %v", cause, ok)
	}
	if _, ok := serverSetupHostDetectionCause(errors.New("detect host platform: ")); ok {
		t.Fatal("an empty cause was accepted")
	}
}
