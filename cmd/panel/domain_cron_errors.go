package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/rpc"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/sitecron"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Scheduled tasks are native user crontabs, so they need the server's cron
// service. When the Agent proves it is absent, the answer names the condition,
// who acts, the action and how work resumes (D-024) instead of the masked
// INTERNAL answer upd1 recorded on a fresh Debian 13 server (1 Oct 2026). The
// Agent's raw line stays in the Panel log only.
//
// Zamanlanmış görevler yerel kullanıcı crontab'larıdır; sunucunun cron
// hizmetini gerektirir. Agent onun olmadığını kanıtladığında yanıt; koşulu,
// kimin işlem yapacağını, eylemi ve işin nasıl süreceğini söyler (D-024). Agent
// satırı yalnız Panel günlüğünde kalır.

const (
	// cronReasonRead refines CRON_NOT_INSTALLED for listing: nothing could be
	// read. cronReasonWrite: a create, change or delete was not saved.
	cronReasonRead  = "read"
	cronReasonWrite = "write"
)

const cronNotInstalledWriteMessage = "Scheduled tasks need this server's cron service, and it is not installed, so nothing was changed. " +
	"The server owner installs it once: in CelikPanel open Components and install \"Scheduled tasks (cron)\", " +
	"or on the server run sudo apt-get install cron (Debian/Ubuntu), or sudo pacman -S cronie and then sudo systemctl enable --now cronie (Arch). " +
	"Then create or change the task again; nothing retries by itself."

const cronNotInstalledReadMessage = "Scheduled tasks cannot be shown because this server's cron service is not installed, and no scheduled task runs until it is. " +
	"The server owner installs it once: in CelikPanel open Components and install \"Scheduled tasks (cron)\", " +
	"or on the server run sudo apt-get install cron (Debian/Ubuntu), or sudo pacman -S cronie and then sudo systemctl enable --now cronie (Arch). " +
	"Then open this page again."

const cronJobDuplicateMessage = "A scheduled task with the same schedule and command already exists, so nothing was added. " +
	"Change the existing task instead, or enable it if it is disabled."

// The same task stands on two lines of the crontab (written there by hand: the
// Panel refuses to add a copy). A change or a delete cannot say which of the
// two it means, so nothing is changed (9 Oct 2026).
// Aynı görev crontab'da iki satırda duruyor. Bir değişiklik hangisini
// kastettiğini söyleyemez; hiçbir şey değiştirilmez.
const cronJobAmbiguousMessage = "This task stands twice in the crontab, so CelikPanel cannot tell which line to change and changed nothing. " +
	"The server owner removes one of the two lines on the server (sudo crontab -u <site user> -e), then reloads this list."

// A task that is a line not made in CelikPanel is not edited or enabled
// (S4 R1, second fix round): the administrator keeps it first; anyone may
// delete it.
// CelikPanel'de yapılmamış satır değiştirilmez; yönetici önce tutar.
const cronJobOutsidePanelMessage = "This task was not made in CelikPanel, so it is not changed or enabled here. " +
	"The administrator keeps it first (Keep) if it is meant to stay; anyone may delete it."

// agentReportedCronNotInstalled matches the Agent's exact answer. Older Agents
// returned the same text from AddCronJob, so they are classified too.
// agentReportedCronNotInstalled, Agent'ın tam yanıtını eşler.
func agentReportedCronNotInstalled(err error) bool {
	return agentAnsweredExactly(err, transport.CronNotInstalled)
}

// agentAnsweredExactly reports whether err is the Agent's own RPC answer with
// exactly this text. A text that did not come from the Agent, or that carries
// any extra wording, is not the known condition.
// agentAnsweredExactly, err'in tam bu metinle Agent'ın kendi RPC yanıtı olup
// olmadığını bildirir.
func agentAnsweredExactly(err error, text string) bool {
	var serverErr rpc.ServerError
	if !errors.As(err, &serverErr) {
		return false
	}
	return strings.TrimSpace(string(serverErr)) == text
}

// agentUnreadableEvidence reports whether err is the Agent's own "could not be
// read" answer for this sentence, alone or with the evidence lines the contract
// defines (transport.UnreadableEvidence), and returns that evidence.
// agentUnreadableEvidence, err'in Agent'ın bu cümleyle verdiği "okunamadı"
// yanıtı olup olmadığını bildirir ve varsa kanıtı döndürür.
func agentUnreadableEvidence(err error, sentence string) (known bool, cause, detail string) {
	var serverErr rpc.ServerError
	if !errors.As(err, &serverErr) {
		return false, "", ""
	}
	return transport.UnreadableEvidence(string(serverErr), sentence)
}

// agentMutationBusy is the classified answer for an Agent lock held by another
// CelikPanel change: 409 HOST_MUTATION_BUSY, "wait for it to finish, then try
// again", in both languages already.
// agentMutationBusy, başka bir CelikPanel değişikliğinin tuttuğu Agent kilidi
// için sınıflandırılmış yanıttır.
func agentMutationBusy() error {
	return &hostMutationBusyError{reason: transport.HostMutationReasonAgentMutation}
}

// writeCronAgentError answers a failed cron RPC. The known "cron not
// installed" condition becomes 409 CRON_NOT_INSTALLED with the reason for the
// kind of request; everything else keeps the ordinary classified/INTERNAL
// path.
// writeCronAgentError, başarısız bir cron RPC'sini yanıtlar.
func writeCronAgentError(w http.ResponseWriter, err error, reason string) {
	// The Agent's refusals that protect the owner's crontab (8 Oct 2026): an
	// unreadable crontab is unknown, not empty; a change must say which
	// crontab it was built from and that must still be the one on the server;
	// the same task is not added twice.
	// Sahibin crontab'ını koruyan Agent retleri.
	if known, cause, said := agentUnreadableEvidence(err, transport.CronStateUnreadable); known {
		writeScheduledTasksUnreadable(w, cause, said)
		return
	}
	switch {
	case agentAnsweredExactly(err, transport.CronVersionRequired):
		writeSettingsVersionRequired(w, settingsResourceScheduledTasks)
		return
	case agentAnsweredExactly(err, transport.CronStateChanged):
		writeSettingsChanged(w, settingsResourceScheduledTasks)
		return
	case agentAnsweredExactly(err, transport.CronJobDuplicate):
		log.Printf("[409][cron] duplicate task refused")
		writeCodedError(w, http.StatusConflict, errCodeCronJobDuplicate, cronJobDuplicateMessage, "")
		return
	case agentAnsweredExactly(err, transport.CronJobOutsidePanel):
		log.Printf("[409][cron] a line not made in CelikPanel was not changed")
		writeCodedError(w, http.StatusConflict, errCodeCronJobOutsidePanel, cronJobOutsidePanelMessage, "")
		return
	case agentAnsweredExactly(err, transport.SiteTasksSourceHeld):
		// S4 R2b: the server owner changed the site's task file by hand; it
		// is kept and used, and this change waits beside it.
		log.Printf("[409][cron] the task file was changed on the server; the change waits beside it")
		writeCodedError(w, http.StatusConflict, errCodeSiteTasksSourceHeld, siteTasksSourceHeldMessage, "")
		return
	case agentAnsweredExactly(err, transport.CronJobAmbiguous):
		log.Printf("[409][cron] a task that stands twice in the crontab was not changed")
		writeCodedError(w, http.StatusConflict, errCodeCronJobAmbiguous, cronJobAmbiguousMessage, "")
		return
	// S4 R2b fix round.
	case agentAnsweredExactly(err, transport.SiteTasksSourceGone):
		log.Printf("[409][cron] the site's task file is missing while its timers remain; nothing was changed")
		writeCodedError(w, http.StatusConflict, errCodeSiteTasksSourceMissing, siteTasksSourceMissingMessage, "")
		return
	case agentAnsweredExactly(err, transport.CronCommandTooLong):
		writeCodedError(w, http.StatusBadRequest, errCodeCronCommandTooLong, cronCommandTooLongMessage, "")
		return
	// alpha.164: the Agent's own refusals of such a time or command (an
	// Agent asked by another path) get the same words, never a 500.
	case agentAnsweredWithPrefix(err, "invalid cron schedule:"):
		writeCodedError(w, http.StatusBadRequest, errCodeCronScheduleUnsupported, cronScheduleUnsupportedMessage, "")
		return
	case agentAnsweredExactly(err, transport.CronCommandEmpty):
		writeCodedError(w, http.StatusBadRequest, errCodeCronCommandEmpty, cronCommandEmptyMessage, "")
		return
	case agentRefusedCronLineBreak(err):
		writeCodedError(w, http.StatusBadRequest, errCodeCronTaskLineBreak, cronTaskLineBreakMessage, "")
		return
	case agentAnsweredExactly(err, transport.SiteTasksEnvValue):
		writeCodedError(w, http.StatusConflict, errCodeSiteTasksEnvValue, siteTasksEnvValueMessage, "")
		return
	case agentAnsweredExactly(err, transport.SiteTasksCronSetting):
		// alpha.150 fix round (F5).
		writeCodedError(w, http.StatusConflict, errCodeSiteTasksCronSetting, siteTasksCronSettingMessage, "")
		return
	case agentAnsweredWithPrefix(err, transport.SiteTasksLimitsMissing):
		log.Printf("[409][cron] saved, but the site's limits file is not in place: %s", boundedAgentDiagnostic(err.Error()))
		writeCodedError(w, http.StatusConflict, errCodeSiteTasksLimitsMissing, siteTasksLimitsMissingMessage, "")
		return
	}
	if !agentReportedCronNotInstalled(err) {
		writeServerError(w, err)
		return
	}
	message := cronNotInstalledWriteMessage
	if reason == cronReasonRead {
		message = cronNotInstalledReadMessage
	}
	log.Printf("[409][cron] %s refused: %s", reason, boundedAgentDiagnostic(err.Error()))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(apiErrorBody{Error: message, Code: errCodeCronNotInstalled, Reason: reason})
}

// writeNativeCronRemovalRefused answers a request to uninstall native cron.
// Nothing is changed; the owner decides with the package manager (D-022).
// writeNativeCronRemovalRefused, yerel cron'u kaldırma isteğini yanıtlar.
func writeNativeCronRemovalRefused(w http.ResponseWriter) {
	log.Printf("[409][services] native cron removal refused")
	writeCodedError(w, http.StatusConflict, errCodeNativeCronRemovalRefused, core.NativeCronRemovalRefusal, "")
}

// errCodeSiteTasksSourceHeld and its message (S4 R2b): a change of a moved
// site's tasks when the server owner changed its task file by hand.
const (
	errCodeSiteTasksSourceHeld = "SITE_TASKS_SOURCE_HELD"
	siteTasksSourceHeldMessage = "The server owner changed this site's task file by hand. Their file is kept and its tasks run as it says; your change was saved beside it and does not apply until the server owner takes it in."
)

// S4 R2b fix round: the refusals of a change of a moved site's tasks.
const (
	errCodeSiteTasksSourceMissing = "SITE_TASKS_SOURCE_MISSING"
	siteTasksSourceMissingMessage = "This site's task file is missing on the server while its tasks still run as timers, so nothing was changed: a change now would remove every other task. The administrator rebuilds the file on this screen from what CelikPanel last made the timers from; then change the task again."
	errCodeCronCommandTooLong     = "CRON_COMMAND_TOO_LONG"
	cronCommandTooLongMessage     = "The command is longer than cron runs (998 bytes at most), so nothing was saved. Put the command into a script file and run the script from the task."
	errCodeSiteTasksEnvValue      = "SITE_TASKS_ENV_VALUE"
	siteTasksEnvValueMessage      = "A setting of this site's task file holds a value the server cannot read (not plain UTF-8 text, a quote mark, a backslash or a control character), so nothing was saved. The server owner corrects that line of the task file; then save again."
	errCodeSiteTasksCronSetting   = "SITE_TASKS_CRON_SETTING"
	siteTasksCronSettingMessage   = "A setting of this site's task file (CRON_TZ, RANDOM_DELAY or START_HOURS_RANGE) changes when tasks run for some cron programs, and a timer cannot keep that, so nothing was saved. The server owner removes that line of the task file (and sets the time in each task's schedule instead); then save again."
	errCodeSiteTasksLimitsMissing = "SITE_TASKS_LIMITS_MISSING"
	siteTasksLimitsMissingMessage = "The task was saved, but it does not run yet: this site's limits file is not in place on the server, and no task runs outside the site's limits. The administrator opens the subscription's limits and saves them (or the server owner checks /etc/systemd/system); then save the task again."
)

// A task is one line (alpha.150 lab W2): a schedule, command or description
// with a line break (or a NUL) would write crontab lines nobody asked for, so
// it is refused before the Agent is asked, with words, as the Agent refuses it
// too (cron_rpc.go rejectCrontabInjection, before anything is read or
// written). Its answer was a 500 before. Who acts: whoever writes the task.
// Görev tek satırdır: satır sonu olan alan Agent'a sorulmadan reddedilir.
const (
	errCodeCronTaskLineBreak = "CRON_TASK_LINE_BREAK"
	cronTaskLineBreakMessage = "A task is one line, and its command, schedule or description has a line break, so nothing was saved. " +
		"Write the command on one line, give each further command a task of its own, or put the commands into a script file and run the script from the task."
)

// alpha.164 (the alpha.163 lab): a time the screen cannot run (@reboot or any
// other "@" word, or not five fields of the screen's forms) answered 500, and
// an empty command was written as a line that made no timer and was not
// listed. Both are refused before the Agent is asked, with words; nothing is
// saved. Who acts: whoever writes the task.
const (
	errCodeCronScheduleUnsupported = "CRON_SCHEDULE_UNSUPPORTED"
	cronScheduleUnsupportedMessage = "This time cannot be used here, so nothing was saved. Write the time as five fields (minute, hour, day of the month, month, day of the week), for example 0 3 * * * for every day at 03:00, or choose one from the list. Words such as @reboot or @daily are not accepted here."
	errCodeCronCommandEmpty        = "CRON_COMMAND_EMPTY"
	cronCommandEmptyMessage        = "The task has no command, so nothing was saved. Write the command the task runs, then save again."
)

// refuseCronScheduleOrCommand answers 400 for a time the screen does not
// accept or an empty command; nothing reaches the Agent then.
func refuseCronScheduleOrCommand(w http.ResponseWriter, schedule, command string) bool {
	if !sitecron.ScreenScheduleAccepted(schedule) {
		writeCodedError(w, http.StatusBadRequest, errCodeCronScheduleUnsupported, cronScheduleUnsupportedMessage, "")
		return true
	}
	if !sitecron.ScreenCommandGiven(command) {
		writeCodedError(w, http.StatusBadRequest, errCodeCronCommandEmpty, cronCommandEmptyMessage, "")
		return true
	}
	return false
}

// cronLineBreakFields are the Agent's own refusals of a field with a line
// break (cron_rpc.go rejectCrontabInjection), answered with the same words.
var cronLineBreakFields = []string{"schedule", "command", "comment"}

// refuseCronLineBreak answers 400 CRON_TASK_LINE_BREAK when any value holds a
// line break or a NUL; nothing reaches the Agent then.
func refuseCronLineBreak(w http.ResponseWriter, values ...string) bool {
	for _, value := range values {
		if strings.ContainsAny(value, "\n\r\x00") {
			writeCodedError(w, http.StatusBadRequest, errCodeCronTaskLineBreak, cronTaskLineBreakMessage, "")
			return true
		}
	}
	return false
}

// agentRefusedCronLineBreak: the Agent's own answer for such a field.
func agentRefusedCronLineBreak(err error) bool {
	for _, field := range cronLineBreakFields {
		if agentAnsweredExactly(err, "cron "+field+" must not contain line breaks") {
			return true
		}
	}
	return false
}

// agentAnsweredWithPrefix: err is the Agent's own RPC answer starting with
// this exact code text (the rest names what is wrong on that server).
func agentAnsweredWithPrefix(err error, prefix string) bool {
	var serverErr rpc.ServerError
	if !errors.As(err, &serverErr) {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(string(serverErr)), prefix)
}
