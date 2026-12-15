package main

import (
	"net/http"
)

// The codes of the remote backup routes that the screens say in their own
// sentence (rbak.code.<CODE>.what and .todo, in both languages). For them the
// server's English reason, next action and resume line, the operation's
// stored detail and a coded refusal's message are the administrator's only:
// anyone else (a reseller, a customer, a team member, the administrator in
// "Log in as") reads the sentence of the code in their own language, and the
// screen shows "Technical details" only when the answer carries a detail
// (9 Dec 2026, fix round 1 of the backup destination correction). The
// stored records are never changed.
//
// TestRemoteBackupCodesHaveWords holds this set equal to the codes the
// remote backup code can answer and to the rbak.code.* keys of the web's word
// files.
//
// Uzak yedek kodlarının iki dilde kendi cümlesi vardır; sunucunun İngilizce
// ayrıntısı yalnız yöneticiye gider.
var remoteWordedCodes = map[string]bool{
	"CONFIRM_REQUIRED": true, "DATABASE_ACCOUNT": true, "DATABASE_CLIENT_UNSAFE": true, "DATABASE_GONE": true,
	"DATABASE_NEEDS_ADMINISTRATOR": true, "DECRYPT_FAILED": true, "DESTINATION_NOT_AVAILABLE": true,
	"DESTINATION_REMOVED": true, "DISK_QUOTA": true, "LEGACY_BACKUP": true, "LOCAL_BACKUP_FAILED": true,
	"LOCAL_BACKUP_MISSING": true, "LOCAL_BACKUP_UNREADABLE": true, "LOCAL_IMPORT_FAILED": true,
	"LOCAL_IMPORT_REFUSED": true, "LOCAL_READ_FAILED": true, "NOT_RESTORABLE": true, "PANEL_RESTARTED": true,
	"PG_CLUSTER_NONE": true, "PG_CLUSTER_REMOVED": true, "PG_CLUSTER_STOPPED": true, "PG_CLUSTER_UNPLACED": true,
	"PG_MAJOR_MISMATCH": true, "REMOTE_ADDRESS_UNCHECKED": true, "REMOTE_CREDENTIALS": true,
	"REMOTE_DESTINATION_BUSY": true, "REMOTE_DESTINATION_NOT_ALLOWED": true, "REMOTE_FULL": true,
	"REMOTE_HOST_KEY": true, "REMOTE_HOST_KEY_CONFIRM": true, "REMOTE_INTEGRITY": true, "REMOTE_KEY": true,
	"REMOTE_NOT_FOUND": true, "REMOTE_PASSPHRASE": true, "REMOTE_PASSPHRASE_FIXED": true,
	"REMOTE_PERMISSION": true, "REMOTE_SCHEDULE": true, "REMOTE_SCHEDULE_ADMINISTRATOR": true,
	"REMOTE_SETTINGS": true, "REMOTE_TIMED_OUT": true, "REMOTE_UNREACHABLE": true, "RESTORE_FAILED": true,
	"RESTORE_IN_PROGRESS": true, "RESTORE_RESULT_UNKNOWN": true, "SERVER_CLOCK": true, "SITE_CHANGED": true, "SITE_REMOVED": true, "SITE_UNCHECKED": true,
	"SUBSCRIPTION_SUSPENDED": true, "UNKNOWN_OPERATION": true, "WRONG_SITE": true,
}

// remoteSharedRefusalCodes are the product's shared refusals these routes can
// answer (a right that is not granted, the restore's quota check). Their
// sentences are err.<CODE> in the web's word files.
var remoteSharedRefusalCodes = []string{
	errCodeRightNotGranted, errCodeQuotaDisk, errCodeSubscriptionSuspended, errCodeNoSubscription,
}

// remoteGuidanceWorded: the screen says this guidance in its own words. A
// guidance without a code is a state the screen always words (waiting,
// running, done); a failure without a code keeps the server's text for
// everyone, as an unworded code does.
func remoteGuidanceWorded(g remoteGuidance) bool {
	if g.Code != "" {
		return remoteWordedCodes[g.Code]
	}
	switch g.Result {
	case "waiting", "in_progress", "done":
		return true
	}
	return false
}

// remoteGuidanceFor is a guidance as the reader may read it: without the
// server's English for anyone but the administrator when the screen words it.
func remoteGuidanceFor(admin bool, g remoteGuidance) remoteGuidance {
	if !admin && remoteGuidanceWorded(g) {
		g.Reason, g.NextAction, g.Resumes = "", "", ""
	}
	return g
}

// remoteMessageFor is a coded refusal's English message as the reader may
// read it.
func remoteMessageFor(r *http.Request, code, message string) string {
	if callerIsAdministrator(r) || (!remoteWordedCodes[code] && code != errCodeRightNotGranted) {
		return message
	}
	return ""
}

// writeRemoteCodedError answers a coded refusal of the remote backup routes.
func writeRemoteCodedError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeCodedError(w, status, code, remoteMessageFor(r, code, message), "")
}
