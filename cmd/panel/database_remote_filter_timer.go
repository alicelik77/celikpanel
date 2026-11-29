package main

import (
	"github.com/alicelik/celikpanel/internal/dbremote"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The remote database filter's guard timer that the server's owner changed
// (alpha.151, boot ordering; cmd/agent/database_remote_boot_order.go). The
// Agent replaces CelikPanel's earlier text by itself; a text the owner
// changed that keeps the timer's default dependencies is left as it is
// (D-022), and this one line says what that means and what to do: in
// Problems now and on the card of connections from outside (Security).
// The state comes from the minute's read of the Agent
// (probeDatabaseRemoteFilter); reading it never changes anything.
//
// Sahibin değiştirdiği süzgeç zamanlayıcısı: dosyaya dokunulmaz, yönetici
// tek satırda ne olduğunu ve ne yapacağını görür.

// databaseRemoteFilterTimerState is the Agent's word at the last read.
func databaseRemoteFilterTimerState() string {
	m := databaseRemoteMemory
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.filterTimer
}

// databaseRemoteFilterTimerKinds are the Agent's words the panel shows a
// line for, each with a kind of its own (fix round, review finding 4c):
// an owner's text that keeps the cycle; CelikPanel's earlier text that the
// Agent could not correct by itself (a write that failed, or still there an
// hour after the Agent first saw it); a file that cannot be read. "earlier"
// alone (the correction is waiting for the update or the boot) and any word
// this panel does not know are no line.
var databaseRemoteFilterTimerKinds = map[string]string{
	transport.DatabaseRemoteFilterTimerOwnerChanged: "database_remote_filter_timer",
	transport.DatabaseRemoteFilterTimerUncorrected:  "database_remote_filter_timer_uncorrected",
	transport.DatabaseRemoteFilterTimerUnreadable:   "database_remote_filter_timer_unreadable",
}

// databaseRemoteFilterTimerView is the word the server view carries: one of
// those with a line, else "".
func databaseRemoteFilterTimerView(state string) string {
	if _, ok := databaseRemoteFilterTimerKinds[state]; ok {
		return state
	}
	return ""
}

// databaseRemoteFilterTimerProblems is the one Problems now line.
func databaseRemoteFilterTimerProblems() []monitoringProblem {
	kind, ok := databaseRemoteFilterTimerKinds[databaseRemoteFilterTimerState()]
	if !ok {
		return nil
	}
	return []monitoringProblem{{
		Key: kind, Kind: kind, Severity: "warning", Actor: "administrator",
		Subject: dbremote.NFTTimerPath,
		Action:  monitoringProblemAction{Kind: "open", To: "/security#outside-connections"},
	}}
}
