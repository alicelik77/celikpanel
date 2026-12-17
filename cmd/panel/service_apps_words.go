package main

import "net/http"

// The reasons of a failed AI-app operation that the domain's "AI &
// automation" tab says in its own sentence (svcapps.reason.<reason>, in the
// interface's language). For them the operation's stored message (the
// Agent's English, a system's error text) is the administrator's only: the
// server leaves it out for anyone else, in the domain's view and in the
// accepted answer (R4a fix round 7, 9 Dec 2026; the screen hid it since round
// 6, and keeps hiding it). Fix round 9 (the lab's H1, the sweep): a reason
// that is not here is the administrator's only as well; anyone else reads
// that the administrator sees why (svcapps.op.askAdmin).
//
// TestServiceAppWordedReasonsAreTheScreens holds this set equal to the
// svcapps.reason.* keys of the web's word files.
//
// Cümlesi olan başarısız işlemde sunucunun iletisi yalnız yöneticiye gider.
var serviceAppWordedReasons = map[string]bool{
	"agent_unreachable": true, "app_folder_not_owned": true, "app_folder_not_real": true,
	"app_folder_unreadable": true, "build_mismatch": true, "busy": true, "download_failed": true,
	"env_edited": true, "exposed": true, "files": true, "install_failed": true, "install_lost": true,
	"install_timeout": true, "interrupted": true, "os_unsupported": true, "port_taken": true,
	"publish": true, "reach_entry": true, "runtime_missing": true, "sandbox_egress": true,
	"sandbox_helper": true, "sandbox_proof": true, "sandbox_render": true, "site_account": true,
	"start_failed": true, "start_timeout": true, "unit_edited": true, "venv_missing": true,
	"withdrawn": true,
	// R4c6 (N3): the server refused to run the step with the site's account.
	"step_refused": true,
}

// serviceAppOperationFor is the operation as the caller may read it: a
// failed operation carries no message for a caller who is not the
// administrator (fix round 9: whatever its reason). The record is never
// changed.
func serviceAppOperationFor(r *http.Request, op serviceAppOperation) serviceAppOperation {
	if op.State == "failed" && !callerIsAdministrator(r) {
		op.Message = ""
	}
	return op
}
