package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A step the Agent was to run with a site's account that was never started
// (R4c6, 17 December 2026; the re-read's N3): the run-as-site step refused
// it because a prerequisite of the server is missing (cmd/agent's
// siteAccountRefusal). The Agent's answer is the typed text
// "SITE_STEP_REFUSED: <the step's whole line>" (transport.SiteStepRefused),
// read only when the text begins with it. It is the server's, never the
// customer's file, password or installer: a customer or reseller reads that
// nothing was run and that the provider acts; the administrator reads the
// step's whole line (reason, who acts, next action), in the screen's
// language around it (err.SITE_STEP_REFUSED.admin, its {line}).
//
// Sitenin hesabıyla hiçbir şey çalıştırılmadı: sunucunun önkoşulu eksik.
// Müşteri ve bayi sağlayıcının işlem yapacağını okur; yönetici satırın
// tamamını okur.

const errCodeSiteStepRefused = transport.SiteStepRefused

// siteStepRefusedAdminReason is the administrator's reason (the screen's
// words around the step's line).
const siteStepRefusedAdminReason = "admin"

const siteStepRefusedMessage = "This was not done, and nothing was run with the site's account: the server is missing something " +
	"CelikPanel needs to run it inside the site's protection. The server's administrator corrects it; then start this again. " +
	"Websites that run keep running."

// siteStepRefusedLineLimit bounds the administrator's line (the step's own
// lines are far shorter; the Agent bounds them too).
const siteStepRefusedLineLimit = 4000

// siteStepRefusedFromText is the step's line when text is the Agent's typed
// text.
func siteStepRefusedFromText(text string) (string, bool) {
	line, ok := transport.SiteStepRefusedLine(text)
	if !ok {
		return "", false
	}
	line = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, line))
	if len(line) > siteStepRefusedLineLimit {
		line = strings.ToValidUTF8(line[:siteStepRefusedLineLimit], "")
	}
	return line, line != ""
}

// classifySiteStepRefused is the classification of the Agent's typed text,
// as an RPC error or an answer's error text made into one.
func classifySiteStepRefused(err error) (agentRPCPlatformErrorClassification, bool) {
	if err == nil {
		return agentRPCPlatformErrorClassification{}, false
	}
	line, ok := siteStepRefusedFromText(err.Error())
	if !ok {
		return agentRPCPlatformErrorClassification{}, false
	}
	return siteStepRefusedClassification(line), true
}

func siteStepRefusedClassification(line string) agentRPCPlatformErrorClassification {
	return agentRPCPlatformErrorClassification{
		Status:       http.StatusConflict,
		Code:         errCodeSiteStepRefused,
		Message:      siteStepRefusedMessage,
		AdminReason:  siteStepRefusedAdminReason,
		AdminVars:    map[string]string{"line": line},
		AdminMessage: "Nothing was run with the site's account, and nothing was changed: " + line,
	}
}

// writeSiteStepRefusedText answers an Agent's answer whose error text is the
// typed text (an answer that carries its error as text, not as an RPC
// error); false, and nothing written, for any other text.
func writeSiteStepRefusedText(w http.ResponseWriter, r *http.Request, text string) bool {
	if _, ok := siteStepRefusedFromText(text); !ok {
		return false
	}
	writeServerErrorFor(w, r, errors.New(text))
	return true
}

// writeSiteStepRefusedBody writes the answer with extra vars (a screen's
// own values such as the application's name), for the callers that build
// their own body.
func writeSiteStepRefusedBody(w http.ResponseWriter, r *http.Request, line string, vars map[string]string) {
	classification := siteStepRefusedClassification(line)
	body := apiErrorBody{Error: classification.Message, Code: classification.Code, Vars: vars}
	if callerIsAdministrator(r) {
		body.Error, body.Reason = classification.AdminMessage, classification.AdminReason
		merged := map[string]string{}
		for key, value := range vars {
			merged[key] = value
		}
		for key, value := range classification.AdminVars {
			merged[key] = value
		}
		body.Vars = merged
	}
	log.Printf("[%d] %s: %s", classification.Status, classification.Code, line)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(classification.Status)
	_ = json.NewEncoder(w).Encode(body)
}
