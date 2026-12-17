package transport

import "strings"

// SiteStepRefused (R4c6, 17 December 2026): the Agent ran nothing with a
// site's account because the run-as-site step refused to start the command
// (cmd/agent/site_account_exec_linux.go; internal/sandboxbind's run-as-site
// step): a prerequisite of the server is missing, such as a kernel that cannot
// give the command a /proc of its own, or the account's own copy of the
// account files. The Agent's answer is the typed text
// "SITE_STEP_REFUSED: <the step's whole line>": the line says the reason,
// who acts (the server's administrator) and the next action. The text is the
// Agent's answer only when it BEGINS with the word: a command's output that
// carries the same words elsewhere (an imported file, an installer's line) is
// never taken for it. A customer or reseller reads that the provider acts; the
// administrator reads the whole line.
//
// Sitenin hesabıyla hiçbir şey çalıştırılmadı: sunucunun bir önkoşulu eksik;
// satırın tamamı yöneticinindir.
const SiteStepRefused = "SITE_STEP_REFUSED"

// SiteStepRefusedReason is the reason word of an answer that carries a class
// and a reason of its own (a runtime or service app's step, a catalogue
// step's StepLimit, a site file's Reason, a PHP service's code).
const SiteStepRefusedReason = "step_refused"

const siteStepRefusedPrefix = SiteStepRefused + ": "

// SiteStepRefusedText is the typed text of a refused step's line.
func SiteStepRefusedText(line string) string { return siteStepRefusedPrefix + line }

// SiteStepRefusedLine returns the step's line when text is the typed text:
// it begins with the word (spaces aside), nothing before it.
func SiteStepRefusedLine(text string) (string, bool) {
	line, ok := strings.CutPrefix(strings.TrimSpace(text), siteStepRefusedPrefix)
	if !ok || strings.TrimSpace(line) == "" {
		return "", false
	}
	return strings.TrimSpace(line), true
}
