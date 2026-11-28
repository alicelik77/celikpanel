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

// databaseRemoteFilterTimerProblems is the one Problems now line.
func databaseRemoteFilterTimerProblems() []monitoringProblem {
	if databaseRemoteFilterTimerState() != transport.DatabaseRemoteFilterTimerOwnerChanged {
		return nil
	}
	return []monitoringProblem{{
		Key: "database_remote_filter_timer", Kind: "database_remote_filter_timer", Severity: "warning", Actor: "administrator",
		Subject: dbremote.NFTTimerPath,
		Action:  monitoringProblemAction{Kind: "open", To: "/security#outside-connections"},
	}}
}
