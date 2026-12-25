package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/alicelik/celikpanel/internal/transport"
)

// 25 December 2026: on a slow server the check of the DNS program can run out
// of time. That is an unknown result, never "ready" and never "not
// installed". It has its own error and its own answer, so the person reads
// what happened and what to press instead of "internal server error".

// errDNSReadinessTimedOut: the DNS program's state was not known within the
// time the check has.
var errDNSReadinessTimedOut = errors.New("the DNS program did not answer its readiness check in time")

const (
	errCodeDNSCheckTimedOut = "DNS_CHECK_TIMED_OUT"

	// dnsCheckTimedOutNothingChanged is the reason a request gives when it
	// stopped at this check, before any write of its own.
	dnsCheckTimedOutNothingChanged = "nothing_changed"

	dnsCheckTimedOutMessage = "The DNS program on this server did not answer in time and it is not known now whether it is ready. " +
		"Try again in a minute. If it keeps happening, the server administrator checks the DNS program and the load of the server (Server → DNS and peer servers)."

	dnsCheckTimedOutNothingChangedMessage = "The DNS program on this server did not answer in time and the request stopped before the change: it created, changed and deleted nothing. " +
		"Press the same button again in a minute. If it keeps happening, the server administrator checks the DNS program and the load of the server (Server → DNS and peer servers)."
)

// dnsReadinessReadError keeps a deadline apart from every other failure of
// the call.
func dnsReadinessReadError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) && !agentUnreachable(err) {
		return fmt.Errorf("read DNS backend readiness: %w: %w", errDNSReadinessTimedOut, err)
	}
	return fmt.Errorf("read DNS backend readiness: %w", err)
}

// dnsReadinessAnswerError reads the Agent's refusal: an answer that says the
// check ran out of time, or one that is not usable.
func dnsReadinessAnswerError(response transport.DNSBackendReadinessResponse) error {
	if response.TimedOut {
		return errDNSReadinessTimedOut
	}
	if response.Error != "" || len(response.Engines) != 2 {
		return errors.New("DNS backend readiness is unavailable")
	}
	return nil
}

func writeDNSCheckTimedOut(w http.ResponseWriter, err error, reason, message string) {
	log.Printf("[503] %v", err)
	w.Header().Set("Retry-After", "60")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: message, Code: errCodeDNSCheckTimedOut, Reason: reason})
}

// refusedDNSCheckTimedOut answers a request that stopped at the check before
// it had written anything, and reports whether it did. Every other error is
// left to the caller. A caller uses it only where the code above it proves
// that the request changed nothing.
func refusedDNSCheckTimedOut(w http.ResponseWriter, err error) bool {
	if !errors.Is(err, errDNSReadinessTimedOut) {
		return false
	}
	writeDNSCheckTimedOut(w, err, dnsCheckTimedOutNothingChanged, dnsCheckTimedOutNothingChangedMessage)
	return true
}
