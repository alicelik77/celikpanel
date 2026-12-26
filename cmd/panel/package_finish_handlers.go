package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Finishing a package installation that was cut off, from the panel (owner's
// decision of 26 December 2026). GET says what is unfinished and changes
// nothing. POST is the administrator's one confirmation: it carries only its
// request id, never a command or a package name; the Agent reads again what is
// unfinished right before it acts (cmd/agent/package_finish.go).
//
// The work is a durable service operation like an install: recorded, answered
// with 202 at once, one at a time with every other, audited. A run the panel
// lost sight of is read again, never started again by itself; the same button
// continues it. Admin-only through the /api/v1/service/ prefix.
//
// Yarıda kesilen paket kurulumunu panelden tamamlama. GET yalnız okur; POST
// yöneticinin tek onayıdır, komut ya da paket adı taşımaz. Yarım kalan bir
// tamamlama kendiliğinden yeniden başlatılmaz; aynı düğme kaldığı yerden sürer.

const (
	packageFinishPath      = "/api/v1/service/packages/finish"
	packageFinishReadBound = 25 * time.Second

	serviceOperationKindPackageFinish = "package_finish"
	packageFinishTarget               = "packages"

	errCodePackageFinishUnfinished  = "package_finish_unfinished"
	errCodePackageFinishNeedsMore   = "package_finish_needs_more"
	errCodePackageFinishBusy        = "package_finish_busy"
	errCodePackageFinishNotStarted  = "package_finish_not_started"
	errCodePackageFinishUnknown     = "package_finish_unknown"
	errCodePackageFinishUnsupported = "package_finish_unsupported"
)

var readUnfinishedPackagesFromAgent = func(p *Panel, ctx context.Context) (transport.UnfinishedPackagesResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, packageFinishReadBound)
	defer cancel()
	var response transport.UnfinishedPackagesResponse
	err := p.callAgentContext(callCtx, "Agent.UnfinishedPackagesV1", &transport.Empty{}, &response)
	return response, err
}

// finishPackagesThroughAgent runs inside the durable operation, whose context
// carries the operation's lease binding.
var finishPackagesThroughAgent = func(p *Panel, ctx context.Context) (transport.FinishPackagesResponse, error) {
	var response transport.FinishPackagesResponse
	binding, err := panelMutationBinding(ctx)
	if err != nil {
		return response, err
	}
	request := transport.FinishPackagesRequest{ServiceMutationBinding: binding}
	err = p.callAgentContext(ctx, "Agent.FinishPackagesV1", &request, &response)
	return response, err
}

// packageFinishResult is what the row keeps and the screens read.
func packageFinishResult(response transport.FinishPackagesResponse) serviceOperationResult {
	list := func(names []string) []string { return append([]string{}, names...) }
	result := serviceOperationResult{
		"success":   response.Outcome == transport.FinishPackagesFinished || response.Outcome == transport.FinishPackagesNothing,
		"outcome":   response.Outcome,
		"packages":  list(response.Packages),
		"remaining": list(response.Remaining),
		"removes":   list(response.Removes),
		"changes":   list(response.Changes),
		"added":     list(response.Added),
		"held":      list(response.Held),
		"reason":    strings.TrimSpace(strings.ReplaceAll(response.Reason, "\n", " ")),
	}
	if transport.ValidPackageManagerHolder(response.Holder) {
		result["holder"] = response.Holder
	}
	return result
}

// packageFinishFailure is the recorded end of every outcome that is not good.
func packageFinishFailure(response transport.FinishPackagesResponse) *serviceOperationFailure {
	cause := errors.New(response.Outcome + ": " + response.Reason)
	switch response.Outcome {
	case transport.FinishPackagesFinished, transport.FinishPackagesNothing:
		return nil
	case transport.FinishPackagesUnfinished:
		return operationFailure(errCodePackageFinishUnfinished,
			"The server's package manager worked, but something is still unfinished. The server owner corrects what the reason names, then starts the same work again.", cause)
	case transport.FinishPackagesNeedsMore:
		return operationFailure(errCodePackageFinishNeedsMore,
			"Finishing would have removed or changed other installed packages too, so it was stopped before that. The server owner decides this on the server.", cause)
	case transport.FinishPackagesBusy:
		return operationFailure(errCodePackageFinishBusy,
			"Another package task is running on this server, so nothing was started. When it has ended, the administrator starts the same work again.", cause)
	case transport.FinishPackagesUnsupported:
		return operationFailure(errCodePackageFinishUnsupported,
			"This server's package manager is not finished from the panel; nothing was changed.", cause)
	case transport.FinishPackagesNotStarted:
		return operationFailure(errCodePackageFinishNotStarted,
			"Finishing did not begin and nothing was changed. The server owner corrects what the reason names, then starts the same work again.", cause)
	}
	return operationFailure(errCodePackageFinishUnknown,
		"Whether everything is finished now is not known. The administrator starts the same work again: it reads first and does only what is left.", cause)
}

func (p *Panel) runPackageFinish(ctx context.Context, advance func(string) error, answered *transport.FinishPackagesResponse) (serviceOperationResult, *serviceOperationFailure) {
	response, err := finishPackagesThroughAgent(p, ctx)
	if err != nil {
		// The Agent's answer did not arrive: what it did is not known here.
		response = transport.FinishPackagesResponse{Outcome: transport.FinishPackagesUnknown}
		*answered = response
		if failure := platformServiceOperationFailure(err); failure != nil {
			return packageFinishResult(response), failure
		}
		failure := packageFinishFailure(response)
		failure.Cause = err
		return packageFinishResult(response), failure
	}
	*answered = response
	switch response.Outcome {
	case transport.FinishPackagesFinished, transport.FinishPackagesUnfinished, transport.FinishPackagesNeedsMore, transport.FinishPackagesUnknown:
		// What is installed may have changed: the lists read it again.
		if err := advance("scanning"); err != nil {
			return packageFinishResult(response), operationAdvanceFailure(err)
		}
		if _, err := p.scanManagedServices(ctx); err != nil {
			log.Printf("package finish: the scan afterwards: %v", err)
		}
	}
	return packageFinishResult(response), packageFinishFailure(response)
}

// reconcileInterruptedPackageFinish says, by reading only, what a run the panel
// lost sight of left: nothing unfinished, still something, or not known.
func (p *Panel) reconcileInterruptedPackageFinish(ctx context.Context) (serviceOperationResult, *serviceOperationFailure) {
	response := transport.FinishPackagesResponse{Outcome: transport.FinishPackagesUnknown}
	state, err := readUnfinishedPackagesFromAgent(p, ctx)
	switch {
	case err != nil:
		log.Printf("package finish: reading what an interrupted run left: %v", err)
	case state.State == transport.UnfinishedPackagesNone:
		response.Outcome = transport.FinishPackagesFinished
	case state.State == transport.UnfinishedPackagesFound:
		response.Outcome, response.Packages, response.Remaining = transport.FinishPackagesUnfinished, state.Packages, state.Packages
	}
	result := packageFinishResult(response)
	result["recovered"] = true
	return result, packageFinishFailure(response)
}

func (p *Panel) packageFinishAuditWriter(answered *transport.FinishPackagesResponse) serviceOperationAuditWriter {
	return func(ctx context.Context, actor serviceOperationActor, action string) {
		details := map[string]any{"operation": serviceOperationKindPackageFinish, "outcome": answered.Outcome,
			"packages": answered.Packages, "remaining": answered.Remaining, "added": answered.Added, "held": answered.Held}
		if code, failed := strings.CutPrefix(action, "packages.finish.failed — "); failed && answered.Reason != "" {
			action = "packages.finish.failed — " + code + " — " + auditReason(answered.Reason)
		}
		p.auditServiceOperation(withAuditDetails(ctx, details), actor, action)
	}
}

func (p *Panel) handlePackageFinish(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		answer := map[string]any{"state": transport.UnfinishedPackagesUnknown, "packages": []string{}, "reinstall": []string{}}
		// A run that is still going on is followed, not read around.
		if active, err := p.activeServiceOperation(r.Context()); err != nil {
			log.Printf("package finish: active operation: %v", err)
		} else if active != nil && active.Kind == serviceOperationKindPackageFinish {
			answer["operation"] = p.markServerSetupChildPtr(r.Context(), active)
		}
		state, err := readUnfinishedPackagesFromAgent(p, r.Context())
		if err != nil {
			log.Printf("package finish: reading what is unfinished: %v", err)
		} else {
			answer["state"] = state.State
			answer["packages"], answer["reinstall"] = append([]string{}, state.Packages...), append([]string{}, state.Reinstall...)
			if transport.ValidPackageManagerHolder(state.Holder) {
				answer["holder"] = state.Holder
			}
		}
		_ = json.NewEncoder(w).Encode(answer)
	case http.MethodPost:
		p.startPackageFinish(w, r)
	default:
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (p *Panel) startPackageFinish(w http.ResponseWriter, r *http.Request) {
	if !p.packageFinishAdmitted(w, r) {
		return
	}
	var req struct {
		RequestID string `json:"request_id"`
	}
	// An unknown field (a command, a package name) refuses the whole request.
	if err := decodeServiceOperationJSON(w, r, &req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !validServiceOperationID(req.RequestID) {
		writeClientError(w, http.StatusBadRequest, "invalid request_id")
		return
	}
	existing, found, err := p.idempotentServiceOperation(r.Context(), req.RequestID, serviceOperationKindPackageFinish, packageFinishTarget, "")
	if err != nil {
		if errors.Is(err, errServiceOperationRequestConflict) {
			writeServiceOperationRequestConflict(w)
			return
		}
		writeServerError(w, err)
		return
	}
	if found {
		writeAcceptedServiceOperation(w, existing)
		return
	}
	release, busy := p.beginServiceMutation(w, r)
	if busy {
		return
	}
	releaseInHandler := true
	defer func() {
		if releaseInHandler {
			release()
		}
	}()
	actor := captureServiceOperationActor(r)
	op, err := p.createServiceOperationRequest(r.Context(), serviceOperationKindPackageFinish, packageFinishTarget, "", req.RequestID, actor)
	switch {
	case errors.Is(err, errServiceOperationBusy):
		writeServiceOperationBusy(w)
		return
	case errors.Is(err, errServiceOperationReplay):
		writeAcceptedServiceOperation(w, op)
		return
	case errors.Is(err, errServiceOperationRequestConflict):
		writeServiceOperationRequestConflict(w)
		return
	case err != nil:
		writeServerError(w, err)
		return
	}
	answered := &transport.FinishPackagesResponse{}
	p.launchServiceOperationWithAudit(
		op, actor, "finishing",
		"packages.finish", "packages.finish.failed",
		release,
		func(ctx context.Context, advance func(string) error) (serviceOperationResult, *serviceOperationFailure) {
			// A start that waits for these packages asks again at once; its
			// reconciliation waits for this operation's lock.
			defer p.askStartupPackages(false)
			return p.runPackageFinish(ctx, advance, answered)
		},
		p.packageFinishAuditWriter(answered),
	)
	releaseInHandler = false
	writeAcceptedServiceOperation(w, op)
}
