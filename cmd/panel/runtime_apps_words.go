package main

import (
	"context"
	"database/sql"
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// What the Programs tab needs to word a failed runtime-app operation itself,
// in the interface's language (6 Dec 2026, the owner on his server after
// alpha.160: an English sentence of ours stood inside the Turkish card, and
// it said "the site was not switched to it" of a deploy again whose site
// already answered visitors with the program's HTTP 503).
//
// The stored message stays as it was written (no schema change): the
// English sentence for the log and for an older screen. On every read the
// panel splits it here into
//
//   - vars: the parameters of OUR fixed sentence (the health path and the
//     HTTP status, a package's name, a Python app put back on its previous
//     environment), which the screen words by the reason's code;
//   - output: a part that is not our sentence, and what it is: "system" (an
//     error text of the operating system, systemd or a file operation,
//     shown to the administrator only), "tool" (pip's own lines, which the
//     site's owner reads to fix requirements.txt), or "server" (a reason
//     this panel does not know: the whole message, said as the server's).
//
// Nothing is decided by these words: the operation's state, class and reason
// are the record's own. A status read never writes anything.
//
// Programlar sekmesi, başarısız bir işlemi arayüzün dilinde kendisi söyler:
// kayıtlı İngilizce ileti değişmez; okuma sırasında bizim cümlemizin
// değişkenleri ile bizim olmayan kısım (sistemin iletisi, pip'in satırları)
// ayrılır.

// runtimeSitePointsTo: the site's address goes to this program now (its type
// is the runtime app's and its port is the program's). A deploy again then
// changes what the site's visitors get as soon as the program restarts.
func runtimeSitePointsTo(projectType string, appPort sql.NullInt64, port int) bool {
	return projectType == "runtime_app" && appPort.Valid && int(appPort.Int64) == port
}

// runtimeAppPublished reads the site of an app now ("false" when it cannot be
// read: the sentence then says what it said before this round).
func (p *Panel) runtimeAppPublished(ctx context.Context, a runtimeApp) bool {
	var projectType sql.NullString
	var appPort sql.NullInt64
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT project_type, app_port FROM sites WHERE id = ? AND domain_id = ?`,
		a.SiteID, a.DomainID).Scan(&projectType, &appPort); err != nil {
		return false
	}
	return runtimeSitePointsTo(projectType.String, appPort, a.Port)
}

// runtimeHealthFailingMessage is the health wait's sentence. detail is
// "HTTP <status>" or "no answer". published: the site already points to the
// program (a deploy again), so its visitors get this answer; otherwise the
// site was not switched to it.
func runtimeHealthFailingMessage(path, detail string, published bool) string {
	said := "the program did not answer " + path + " with a success or client status (" + detail + ")"
	if published {
		return said + "; the site already points to it, so its visitors get this answer until a working program is deployed"
	}
	return said + ", so the site was not switched to it"
}

var (
	runtimeHealthFailingPattern = regexp.MustCompile(`^the program did not answer (/\S*) with a success or client status \((?:HTTP (\d{3})|[^)]*)\)`)
	runtimeRollbackDone         = regexp.MustCompile(`\. The app was put back on its previous environment \(venv-(\d+)\) and restarted; .*$`)
	runtimeRollbackNotStarted   = regexp.MustCompile(`\. The unit names the previous environment \(venv-(\d+)\) again, but it did not restart; .*$`)
	runtimeUnitWritePrefix      = regexp.MustCompile(`^the unit could not be written \([^)]*\): `)
	runtimeSandboxProofDetail   = regexp.MustCompile(`\((.+)\); it was stopped and not published$`)
)

const runtimeRollbackFailed = ". Going back to the previous environment failed too: "

// The prefixes of our own words in front of a system's error text (the
// panel's and the Agent's, cmd/agent/runtime_apps.go and runtime_python.go).
// A prefix this list does not know leaves the whole message as the system's
// text: shown, never lost.
var runtimeSystemPrefixes = []string{
	"the server did not answer: ",
	"the offering could not be read: ",
	"the program runs, but the domain could not be switched to it: ",
	"the program runs, but the domain's nginx file could not be written: ",
	"the domain's nginx file could not be written back: ",
	"the app's data and config folders could not be made as the site's account: ",
	"the app folder could not be read: ",
	"a leftover build folder could not be removed as the site's account: ",
	"the app's folders could not be made as the site's account: ",
	"the finished environment could not be moved into place: ",
	"a copy of the changed unit could not be kept, so it was not removed: ",
	"the unit is removed, but the app folder was left: ",
	"the unit is removed, but the app folder could not be removed: ",
	"CelikPanel could not read the deploy's account from its own records: ",
	"CelikPanel could not read the subscription's permissions from its own records: ",
}

// Reasons whose message is a system's error text (behind one of our prefixes
// at most). reach_entry (R4a): the Agent's English sentence of a refused
// reach-table entry (cmd/agent/site_reach.go) is the administrator's only;
// the person reads runtime.reason.reach_entry in the interface's language.
var runtimeSystemReasons = map[string]bool{
	"unit_dir": true, "unit_render": true, "sandbox_helper": true, "sandbox_egress": true, "unit_write": true,
	"unit_remove": true, "env_remove": true, "env_file": true, "build_mismatch": true, "build_record": true,
	"build_files": true, "site_account": true, "site_folder": true, "unit_copy": true, "files": true,
	"systemctl": true, "publish": true, "unpublish": true, "runtime_missing": true, "entry_invalid": true,
	"entry_unreadable": true, "gate_unread": true, "app_folder_unreadable": true, "reach_entry": true,
}

// Reasons whose message is one of our own fixed sentences: the screen words
// them by the code (and the vars read here) and shows no English.
var runtimeOwnReasons = map[string]bool{
	"app_missing": true, "health_failing": true, "not_listening": true, "port_taken": true, "listens_elsewhere": true,
	"oom": true, "restart_loop": true, "start_failed": true, "held": true, "not_offered": true, "suspended": true,
	"sandbox_reduced": true, "jit_not_granted": true, "unit_missing": true, "verify": true, "unit_edited": true,
	"src_missing": true, "venv_missing": true, "requirements_refused": true, "env_edited": true,
}

// Our own fixed sentences of reasons that also carry a system's text.
var runtimeOwnSentences = []string{
	// agent_unreachable without the error behind it.
	"the server did not answer while the program started",
	// invalid_request (the Agent).
	"a request is required", "an app is required", "action must be start, stop or restart", "an operation identity is required",
	"only a Python app has a build", "an app and an operation are required",
	"an app of an implemented kind, its site, subscription and domain are required",
	// build_failed (the panel and the Agent), pypi_unreachable and wheel_unavailable.
	"the server has no finished build of this deploy", "the build did not finish in time", "the server has no build of this deploy",
	"the build ended, but ", "the build stopped without a result", "pip stopped with an error", "the build could not reach pypi.org",
}

// runtimeOperationParts splits a failed operation's stored message (see the
// top of this file). It never changes the record.
func runtimeOperationParts(reason, message string) (vars map[string]string, output, from string) {
	vars = map[string]string{}
	// A Python app that ran before and did not come up: what became of the
	// environment it ran with (runtimePythonRollback's sentence, appended).
	if m := runtimeRollbackDone.FindStringSubmatchIndex(message); m != nil {
		vars["rollback"], vars["previous"] = "restarted", message[m[2]:m[3]]
		message = message[:m[0]]
	} else if m := runtimeRollbackNotStarted.FindStringSubmatchIndex(message); m != nil {
		vars["rollback"], vars["previous"] = "not_restarted", message[m[2]:m[3]]
		message = message[:m[0]]
	} else if i := strings.Index(message, runtimeRollbackFailed); i >= 0 {
		vars["rollback"] = "failed"
		output, from = message[i+len(runtimeRollbackFailed):], "system"
		message = message[:i]
	}
	finish := func(out, kind string) (map[string]string, string, string) {
		if output == "" {
			output, from = out, kind
		}
		if output == "" {
			from = ""
		}
		if len(vars) == 0 {
			vars = nil
		}
		return vars, output, from
	}
	if message == "" {
		return finish("", "")
	}
	switch reason {
	case "health_failing":
		if m := runtimeHealthFailingPattern.FindStringSubmatch(message); m != nil {
			vars["path"] = m[1]
			if m[2] != "" {
				vars["status"] = m[2]
			}
		}
		return finish("", "")
	case "sandbox_proof":
		if m := runtimeSandboxProofDetail.FindStringSubmatch(message); m != nil {
			return finish(m[1], "system")
		}
		return finish("", "")
	case "build_failed", "wheel_unavailable", "pypi_unreachable":
		said, lines, cut := strings.Cut(message, ". pip: ")
		if reason == "wheel_unavailable" {
			if pkg, _, ok := strings.Cut(said, " has no ready-made package"); ok && !strings.ContainsAny(pkg, " ") {
				vars["package"] = pkg
			}
			if !cut {
				lines = ""
			}
			return finish(lines, "tool")
		}
		if cut {
			return finish(lines, "tool")
		}
		if runtimeOwnSentence(said) {
			return finish("", "")
		}
		return finish(said, "system")
	case transport.SiteStepRefusedReason:
		// R4c6 (N3): the refused step's whole line names the server's
		// files and commands: the administrator's (output from the system).
		return finish(message, "system")
	case "agent_unreachable", "invalid_request":
		if runtimeOwnSentence(message) {
			return finish("", "")
		}
	}
	// The entry's and the app folder's own states: the Agent's sentence is
	// ours, and the screen words the state from the status it reads.
	if runtimeOwnReasons[reason] || (strings.HasPrefix(reason, "entry_") && !runtimeSystemReasons[reason]) ||
		(strings.HasPrefix(reason, "app_folder_") && !runtimeSystemReasons[reason]) {
		return finish("", "")
	}
	if runtimeSystemReasons[reason] || reason == "agent_unreachable" || reason == "invalid_request" {
		text := runtimeUnitWritePrefix.ReplaceAllString(message, "")
		for _, prefix := range runtimeSystemPrefixes {
			if rest, ok := strings.CutPrefix(text, prefix); ok {
				text = rest
				break
			}
		}
		return finish(text, "system")
	}
	return finish(message, "server")
}

func runtimeOwnSentence(message string) bool {
	for _, own := range runtimeOwnSentences {
		if strings.HasPrefix(message, own) {
			return true
		}
	}
	return false
}
