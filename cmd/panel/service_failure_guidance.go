package main

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/alicelik/celikpanel/internal/hostcmd"
)

// A component install that stops must say which component, which part of the
// install and the host's own reason, where the owner reads it (D-024). Before
// this, a setup wizard on Arch stopped at its mail step with only "The service
// could not be installed and verified." (upd1 finding P2); the reason existed
// only in the Panel journal.
//
// The guidance is derived from the failed operation's last durable phase and
// its in-memory cause. It is stored in the failed row's existing result_json
// under "failure" (no schema migration) and read back only for failed rows. The
// detail is one bounded line with URL credentials, hash-shaped tokens and
// key=value secrets removed; raw command output never leaves the Panel log.
//
// Duran bir bileşen kurulumu hangi bileşen, kurulumun hangi kısmı ve makinenin
// kendi nedenini sahibin okuduğu yerde söylemelidir (D-024). Bilgi, başarısız
// işlemin son kalıcı aşamasından ve bellek içi nedeninden türetilir; mevcut
// result_json alanında "failure" altında saklanır (şema geçişi yok). Ayrıntı,
// URL kimlik bilgileri, hash biçimli ve anahtar=değer gizli bilgiler çıkarılmış,
// sınırlı tek satırdır.

const (
	serviceFailureStepPreflight      = "preflight"
	serviceFailureStepPackageInstall = "package_install"
	serviceFailureStepConfigure      = "configure"
	serviceFailureStepUnitStart      = "unit_start"
	serviceFailureStepVerify         = "verify"
	// serviceFailureStepResultUnknown is not a part of the install: CelikPanel
	// could not confirm the result of one step (serviceFailureResultUnconfirmed).
	serviceFailureStepResultUnknown = "result_unknown"
	// serviceFailureStepSystemdNoAnswer is not a part of the install either:
	// systemd gave no answer for the whole time a change waits for it, before
	// anything was installed. Named so that the screen does not blame the
	// package manager for it.
	serviceFailureStepSystemdNoAnswer = "systemd_no_answer"
	// serviceFailureStepPackageRemove is a removal the package manager refused.
	serviceFailureStepPackageRemove = "package_remove"

	serviceFailureDetailLimit = 180
	serviceFailureResultKey   = "failure"
)

// serviceFailureGuidanceCodes are the install failures whose cause is a host
// fact the owner can act on. Lease, persistence and platform failures keep
// their own specific texts.
var serviceFailureGuidanceCodes = map[string]bool{
	"service_install_failed":      true,
	"mail_profile_install_failed": true,
	"node_runtime_install_failed": true,
	errCodeVPNUsersNotApplied:     true,
	errCodeVPNUsersHeld:           true,
}

// A setup service child keeps its initial "queued" phase until the package
// transaction has returned (runServiceInstall advances only afterwards), so a
// failure there is the package install.
var serviceFailurePhaseSteps = map[string]string{
	"queued":       serviceFailureStepPackageInstall,
	"preflight":    serviceFailureStepPreflight,
	"installing":   serviceFailureStepPackageInstall,
	"downloading":  serviceFailureStepPackageInstall,
	"configuring":  serviceFailureStepConfigure,
	"mail-stack":   serviceFailureStepConfigure,
	"submission":   serviceFailureStepConfigure,
	"dkim-signing": serviceFailureStepConfigure,
	"search-index": serviceFailureStepConfigure,
	"mail-tls":     serviceFailureStepConfigure,
	"syncing":      serviceFailureStepConfigure,
	"syncing_dns":  serviceFailureStepConfigure,
	"starting":     serviceFailureStepUnitStart,
	"scanning":     serviceFailureStepVerify,
	"verifying":    serviceFailureStepVerify,
}

var (
	serviceFailureComponentPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	serviceFailureHashPattern      = regexp.MustCompile(`\{[A-Za-z0-9._-]+\}\S*|\$[0-9a-z]{1,8}\$\S*`)
	serviceFailureKeyValuePattern  = regexp.MustCompile(`(?i)\b(password|passwd|secret|token|api[_-]?key|key|auth)\s*=\s*\S+`)
	serviceFailureProfilePrefix    = regexp.MustCompile(`^install profile service [a-z0-9-]+: `)
)

type serviceOperationFailureGuidance struct {
	Component string `json:"component"`
	Step      string `json:"step"`
	Detail    string `json:"detail,omitempty"`
	// RepairCommand is the one line that lets dpkg go on (package_repair.go).
	RepairCommand string `json:"repair_command,omitempty"`
}

// serviceFailureComponentAndStep names the component and the install step
// from the last phase the runner recorded. Mail profiles record
// profile/<profile>/<service>/<phase> for each service and
// profile/<profile>/<phase> for their own final steps.
func serviceFailureComponentAndStep(serviceID, phase string) (string, string) {
	component := serviceID
	last := phase
	if strings.HasPrefix(phase, "profile/") {
		parts := strings.Split(phase, "/")
		switch len(parts) {
		case 4:
			component, last = parts[2], parts[3]
		case 3:
			last = parts[2]
		}
	}
	if !serviceFailureComponentPattern.MatchString(component) {
		component = ""
	}
	return component, serviceFailurePhaseSteps[last]
}

// serviceFailureDetail is the one line of the cause an owner can act on. A
// package transaction contributes the package manager's own "error:"/"E:"
// line; anything else contributes its first line.
func serviceFailureDetail(step string, cause error) string {
	if cause == nil {
		return ""
	}
	text := strings.TrimSpace(cause.Error())
	line := ""
	if step == serviceFailureStepPackageInstall {
		// The repair's own sentence is shown beside this line, whole; here the
		// package manager's words are wanted.
		if sentence := packageRepairOf(cause).Sentence(); sentence != "" {
			text = strings.TrimSpace(strings.Replace(text, sentence, "", 1))
		}
		line = hostcmd.PackageManagerReason([]byte(text), 0)
	}
	if line == "" {
		line, _, _ = strings.Cut(text, "\n")
	}
	return boundedServiceFailureDetail(serviceFailureProfilePrefix.ReplaceAllString(strings.TrimSpace(line), ""))
}

func boundedServiceFailureDetail(text string) string {
	if index := strings.IndexAny(text, "\r\n"); index >= 0 {
		text = text[:index]
	}
	// On one line this only flattens it and keeps scheme and host of any URL,
	// dropping user part, path and query that may carry tokens.
	text = hostcmd.PackageManagerReason([]byte(text), 0)
	text = serviceFailureHashPattern.ReplaceAllString(text, "[redacted]")
	text = serviceFailureKeyValuePattern.ReplaceAllString(text, "$1=[redacted]")
	text = strings.Map(func(r rune) rune {
		if r == utf8.RuneError || unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > serviceFailureDetailLimit {
		text = strings.TrimSpace(string(runes[:serviceFailureDetailLimit-1])) + "…"
	}
	return text
}

// serviceFailureResultUnconfirmed is the one cause whose guidance is "start
// it again" rather than "check the reason on this server" (finding D4-1, Debian
// 13 first setup, 19 Dec 2026): the mail TLS sub-step's Finish was answered with
// another request's job, so the Panel could not confirm its own result and
// stopped (finishExpectedAgentMutationWithin, the identity check before any
// status read). Nothing on the host needs repair for it: a new run sends the
// whole mail TLS state again under new identities. Only that exact error is
// matched; a lost Finish answer, a status read that failed or disagreed, a job
// still active, a DNS or firewall kind and a recovery that needs privilege keep
// the guidance they had. The Panel rule that produced it is corrected
// separately; this changes no result and no durable rule.
//
// Sonucu doğrulanamayan adım için tek neden budur: posta TLS alt adımının
// bitiş cevabı başka bir isteğin işini getirdi. Sunucuda onarılacak bir şey
// yoktur; yeni çalıştırma bütün durumu yeni kimliklerle yeniden gönderir.
func serviceFailureResultUnconfirmed(cause error) bool {
	var uncertain *agentMutationTerminalUncertainError
	return errors.As(cause, &uncertain) && uncertain.kind == "mail_tls_sync" &&
		uncertain.err == errAgentMutationIdentityMismatch
}

// annotateServiceOperationFailure fills the guidance once, at the only place
// that holds both the final phase and the cause.
func annotateServiceOperationFailure(serviceID, phase string, failure *serviceOperationFailure) {
	if failure == nil || !serviceFailureGuidanceCodes[failure.Code] {
		return
	}
	component, step := serviceFailureComponentAndStep(serviceID, phase)
	if failure.Component == "" {
		failure.Component = component
	}
	if failure.Step == "" && serviceFailureResultUnconfirmed(failure.Cause) {
		failure.Step = serviceFailureStepResultUnknown
	}
	if failure.Step == "" && hostSystemdNoAnswer(failure.Cause) {
		failure.Step = serviceFailureStepSystemdNoAnswer
	}
	if failure.Step == "" {
		failure.Step = step
	}
	if failure.Detail == "" {
		failure.Detail = serviceFailureDetail(failure.Step, failure.Cause)
	}
	if failure.Step == serviceFailureStepPackageInstall && failure.RepairCommand == "" {
		failure.RepairCommand = packageRepairOf(failure.Cause).Command()
	}
}

// withServiceFailureGuidance records the guidance in the failed row's result.
func withServiceFailureGuidance(result serviceOperationResult, failure *serviceOperationFailure) serviceOperationResult {
	if failure == nil || failure.Component == "" || failure.Step == "" {
		return result
	}
	if result == nil {
		result = serviceOperationResult{"success": false}
	}
	result[serviceFailureResultKey] = serviceOperationFailureGuidance{
		Component: failure.Component,
		Step:      failure.Step,
		Detail:    failure.Detail,

		RepairCommand: failure.RepairCommand,
	}
	return result
}

// serviceFailureGuidanceFromResult reads the guidance back from a failed row.
// Anything malformed is ignored: the code and message stay authoritative.
func serviceFailureGuidanceFromResult(raw string) (serviceOperationFailureGuidance, bool) {
	var envelope struct {
		Failure *serviceOperationFailureGuidance `json:"failure"`
	}
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil || envelope.Failure == nil {
		return serviceOperationFailureGuidance{}, false
	}
	guidance := *envelope.Failure
	if !serviceFailureComponentPattern.MatchString(guidance.Component) {
		return serviceOperationFailureGuidance{}, false
	}
	switch guidance.Step {
	case serviceFailureStepPreflight, serviceFailureStepPackageInstall, serviceFailureStepConfigure,
		serviceFailureStepUnitStart, serviceFailureStepVerify, serviceFailureStepResultUnknown,
		serviceFailureStepSystemdNoAnswer, serviceFailureStepPackageRemove:
	default:
		return serviceOperationFailureGuidance{}, false
	}
	guidance.Detail = boundedServiceFailureDetail(guidance.Detail)
	guidance.RepairCommand = packageRepairFromCommand(guidance.RepairCommand).Command()
	return guidance, true
}
