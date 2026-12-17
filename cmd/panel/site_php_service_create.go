package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A new PHP site whose own PHP service could not be set up (R3a, 2 Dec 2026).
//
// A new PHP site gets a PHP service of its own (the Agent's CreateSite,
// cmd/agent/site_php_service.go). When that service cannot be written,
// started or proven to answer, the site is not created: the Agent takes back
// what it made, the Panel asks for the site's deletion as after any failed
// creation and removes the records once that is confirmed. Nothing persists,
// so the answer itself says what happened, who acts and how the work resumes
// (D-024): reasons program_missing (the administrator installs the version
// again, or another version is chosen), file_kept (an owner's file is in the
// way; the administrator moves it), failed (try again; the administrator
// reads the reason in the details) and unconfirmed (the clean-up was not
// confirmed: the domain stays listed to be deleted, then created again). The
// Agent's own line, which can name this server's paths, is an
// administrator's only.
//
// Yeni PHP sitesinin kendi PHP hizmeti kurulamazsa site oluşturulmaz; yanıt
// ne olduğunu, kimin ne yapacağını ve işin nasıl süreceğini söyler.

const errCodeSitePHPServiceFailed = "SITE_PHP_SERVICE_FAILED"

const (
	sitePHPServiceProgramMissing = "program_missing"
	sitePHPServiceFileKept       = "file_kept"
	sitePHPServiceFailed         = "failed"
	sitePHPServiceUnconfirmed    = "unconfirmed"
	// sitePHPServiceRefused (R3a fix round, L-M1): a verified refusal of the
	// server (its preparation, the configuration's own check, the site's
	// account or folder, the sandbox's proof, the socket folder): trying
	// again changes nothing until the administrator fixes the named cause.
	sitePHPServiceRefused = "refused"
	// sitePHPServiceStepRefused (R4c6, N3): a step as the site's account
	// (the sessions folder, PHP-FPM's check) was refused before it ran: the
	// server lacks what the site's protection needs; the administrator
	// reads the step's whole line in the details.
	sitePHPServiceStepRefused = transport.SiteStepRefusedReason
	// sitePHPServiceStepRefusedCode is the Agent's code of it.
	sitePHPServiceStepRefusedCode = "php_service_step_refused"
)

// sitePHPServiceRefusedCodes are the Agent's codes of a verified refusal
// (cmd/agent/site_php_service.go, sandboxbind's folder codes); every other
// code (not started, no answer in time, the systemd version unread) is
// "failed": Try again.
var sitePHPServiceRefusedCodes = map[string]bool{
	"php_service_prepare": true, "php_service_config_refused": true, "php_service_account": true,
	"php_service_proof_failed": true, sitePHPServiceSocketUnsafeReason: true,
	"app_folder_not_real": true, "app_folder_not_owned": true, "app_folder_unreadable": true,
	// R3a third fix round (MINOR-2): the site number's unit file is already on
	// the server for another account or home; nothing was written.
	transport.SiteFileReasonPerSitePHPIdentity: true,
	// R3a sixth fix round (SF-1): the security emergency's lock holds the
	// version on the server (taken after the Panel's own check, or by the
	// server's owner: its shared PHP-FPM service is masked); nothing written.
	transport.SiteFileReasonPerSitePHPVersionLocked: true,
}

// The server's own sentences (the screens' are web/src/i18n, err.SITE_PHP_SERVICE_FAILED.<reason>).
var sitePHPServiceFailedMessages = map[string]string{
	sitePHPServiceProgramMissing: "The site {domain} was not created: PHP {version} on this server is missing its PHP-FPM program, which the site's own PHP service runs. Nothing was left behind. " +
		"The server administrator installs PHP {version} again on the Components page, or another PHP version is chosen; then create the site again.",
	sitePHPServiceFileKept: "The site {domain} was not created: a file of its PHP service is already on the server and was not written by CelikPanel, so CelikPanel kept it. Nothing else was left behind. " +
		"The server administrator moves that file away on the server (the details name it); then create the site again.",
	sitePHPServiceFailed: "The site {domain} was not created: its own PHP service did not start or did not answer. Nothing was left behind and no other site was touched. " +
		"Try again. If it fails again, the server administrator reads the reason in the details, fixes it, then creates the site again.",
	sitePHPServiceUnconfirmed: "The site {domain} was not created: its own PHP service could not be set up, and CelikPanel could not confirm that everything made for the site was removed, so the domain stays in the list. " +
		"Delete the domain there, then create the site again. The server administrator reads the reason in the details.",
	sitePHPServiceRefused: "The site {domain} was not created: this server refused to set up its own PHP service, for a reason on the server itself. Nothing was left behind and no other site was touched. " +
		"Trying again will not help until the server administrator fixes that reason (the details and the panel's log name it); then create the site again.",
	sitePHPServiceStepRefused: "The site {domain} was not created, and nothing was run with the site's account: this server is missing something CelikPanel needs to run PHP's own steps inside the site's protection. " +
		"Nothing was left behind and no other site was touched; websites that run keep running. The server administrator corrects what the details name; then create the site again.",
}

// sitePHPServiceFailure finds the refusal in a creation's error; confirmed
// says the clean-up after it was confirmed (the cause was the only error).
func sitePHPServiceFailure(err error) (failed *services.SitePHPServiceFailedError, confirmed, found bool) {
	if !errors.As(err, &failed) || failed == nil {
		return nil, false, false
	}
	joined, ok := err.(interface{ Unwrap() []error })
	return failed, ok && len(joined.Unwrap()) == 1, true
}

// sitePHPServiceFailedReason is the screens' reason of the Agent's code.
func sitePHPServiceFailedReason(failed *services.SitePHPServiceFailedError, confirmed bool) string {
	switch {
	case !confirmed:
		return sitePHPServiceUnconfirmed
	case failed.Reason == "php_service_program_missing":
		return sitePHPServiceProgramMissing
	case failed.Reason == "php_service_file_kept":
		return sitePHPServiceFileKept
	case failed.Reason == sitePHPServiceStepRefusedCode:
		return sitePHPServiceStepRefused
	case sitePHPServiceRefusedCodes[failed.Reason]:
		return sitePHPServiceRefused
	}
	return sitePHPServiceFailed
}

// writeSitePHPServiceFailed answers a creation refused at its PHP service.
func writeSitePHPServiceFailed(w http.ResponseWriter, caller *Caller, domain, version string, failed *services.SitePHPServiceFailedError, confirmed bool) {
	reason := sitePHPServiceFailedReason(failed, confirmed)
	vars := map[string]string{"domain": domain, "version": version}
	message := sitePHPServiceFailedMessages[reason]
	for key, value := range vars {
		message = strings.ReplaceAll(message, "{"+key+"}", value)
	}
	body := apiErrorBody{Error: message, Code: errCodeSitePHPServiceFailed, Reason: reason, Vars: vars}
	status := http.StatusBadGateway
	if reason == sitePHPServiceProgramMissing {
		status, body.Action = http.StatusConflict, "/components"
	}
	detail := boundedAgentDiagnostic(failed.Reason + ": " + failed.Detail)
	if line, ok := siteStepRefusedFromText(failed.Detail); ok && reason == sitePHPServiceStepRefused {
		// R4c6 (N3): the server's prerequisite, the step's whole line, never cut.
		status, detail = http.StatusConflict, line
	}
	if caller != nil && caller.Role == roleAdmin {
		body.Details = []string{detail}
	}
	log.Printf("[%d][domain] %s: %s %s: %s", status, domain, errCodeSitePHPServiceFailed, reason, detail)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
