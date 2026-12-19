package main

import (
	"slices"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
)

// D-055 slice S1 (pin): the panel places that ask "which mail server" ask
// core's SMTP-server seat, and its answer is today's on every one of them:
// Postfix, and never a stray Exim.
//
// Panelin "hangi posta sunucusu" sorusunu soran yerleri koltuğun tek
// cevabına sorar; cevap bugünküdür: Postfix, sahipsiz bir Exim asla.
func TestPanelMailSeatQuestionsAskTheOneAnswer(t *testing.T) {
	smtp := core.SMTPServerForSeat(nil)
	if smtp != "postfix" {
		t.Fatalf("SMTPServerForSeat(nil) = %q, want postfix", smtp)
	}

	// Capabilities: the mail server is there only when the seat is held.
	if !hostingMailServerInstalled([]string{"nginx", "postfix", "dovecot"}) {
		t.Error("an installed postfix must report a mail server")
	}
	if hostingMailServerInstalled([]string{"exim", "dovecot"}) || hostingMailServerInstalled(nil) {
		t.Error("exim, or nothing, must not report a mail server")
	}

	// First setup: the web and mail preset, the seat's resolution and the
	// mail profile components all name the seat's SMTP server.
	if preset := serverSetupPresetComponents(serverSetupDraft{Purpose: "web_mail"}); !slices.Contains(preset, smtp) || slices.Contains(preset, "exim") {
		t.Errorf("web_mail preset = %v, want it to hold %s and never exim", preset, smtp)
	}
	if deps := serverSetupComponentDependencies("dovecot"); !slices.Contains(deps, smtp) {
		t.Errorf("dovecot's setup dependencies = %v, want %s", deps, smtp)
	}
	if deps := serverSetupComponentDependencies(smtp); !slices.Contains(deps, "dovecot") {
		t.Errorf("%s's setup dependencies = %v, want dovecot", smtp, deps)
	}
	if deps := serverSetupComponentDependencies("rspamd"); !slices.Contains(deps, smtp) {
		t.Errorf("rspamd's setup dependencies = %v, want the seat resolved to %s", deps, smtp)
	}
	for _, id := range []string{smtp, "dovecot", "rspamd", "roundcube"} {
		if !serverSetupMailProfileComponent(id) || !serverSetupMailComponent(id) {
			t.Errorf("%s must be a component only the mail profile installs", id)
		}
	}
	if serverSetupMailProfileComponent("exim") {
		t.Error("exim must not be a mail profile component")
	}
	for profile, ids := range serverSetupMailProfileComponents {
		if !slices.Contains(ids, smtp) {
			t.Errorf("setup mail profile %s = %v, want %s", profile, ids, smtp)
		}
	}
	if !mailProfileMailComponents[smtp] || mailProfileMailComponents["exim"] {
		t.Error("the mail profile's mail components must hold postfix and never exim")
	}

	// The resolved selection holds the seat only with the seat's server.
	if got := serverSetupResolvedSMTPServer([]string{"nginx", smtp, "dovecot"}); got != smtp {
		t.Errorf("resolved seat holder = %q, want %s", got, smtp)
	}
	if got := serverSetupResolvedSMTPServer([]string{"exim", "dovecot"}); got != "" {
		t.Errorf("resolved seat holder with only exim = %q, want none", got)
	}
}
