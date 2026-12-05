package main

import (
	"net/http"

	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/transport"
)

// An uploaded program that compiles code while it runs (D-049, the owner's
// decision of 5 December 2026: "Node gibi ortamlar betada olmalı"). The
// program's own setting runtime_apps.jit (migration 082), off by default,
// lets the next deploy render and prove its unit without
// MemoryDenyWriteExecute=yes; every other protection stays. The permission
// program_jit is open by default (082 adds it to every explicit rights set;
// Unlimited takes it), and the administrator can leave it out of a plan or
// hide it server-wide; a reseller can only narrow.
//
// The right is checked on new use only: turning the setting on (create,
// settings) and a deploy of a program whose record has it on. A right closed
// later never stops what runs, and Start, Stop, Restart, the environment,
// the log and removal stay open (D-042 P5). A deploy never quietly renders
// the restriction back onto a program whose record has the setting on: it is
// refused with jit_not_granted and names who opens the right; the person may
// instead clear the setting and deploy.
//
// Çalışırken kod derleyen yüklenmiş program: program başına ayar, kapalı
// gelir; izin varsayılan olarak açıktır. Sonradan kapanan izin çalışanı
// durdurmaz; yalnız yeni yayına almayı, adı verilen yetkiliyle reddeder.

const rightProgramJIT = "program_jit"

func init() {
	if knownPermission(rightProgramJIT) {
		return
	}
	rightPermissionIDs = append(rightPermissionIDs, rightProgramJIT)
	rightPermissionNames[rightProgramJIT] = "Uploaded programs that compile code while they run"
}

// runtimeJITView is what the screen needs to show the setting: whether the
// right is granted and, when not, the layer and the grantor who opens it.
type runtimeJITView struct {
	Granted   bool   `json:"jit_granted"`
	RefusedBy string `json:"jit_refused_by,omitempty"`
	Grantor   string `json:"jit_grantor,omitempty"`
}

func runtimeJITRight(e *effectiveRights) runtimeJITView {
	if layer := e.permissionRefusal(rightProgramJIT); layer != "" {
		return runtimeJITView{RefusedBy: layer, Grantor: e.grantor(layer)}
	}
	return runtimeJITView{Granted: true}
}

// The steps a refusal of the setting comes from: a create (nothing exists
// yet), a settings save that turns it on, and a deploy of a program whose
// record has it on.
const (
	runtimeJITStepCreate   = "create"
	runtimeJITStepSettings = "settings"
	runtimeJITStepDeploy   = "deploy"
)

// writeRuntimeJITRefusal: the setting is on (or being turned on) and the
// right is not granted. The reason, who acts and the next action: the
// grantor opens the right, or the person leaves or clears the setting (and
// deploys). What runs keeps running. A create has its own reason
// (jit_create_not_granted): nothing was made, so there is nothing running
// and no Settings to clear.
func writeRuntimeJITRefusal(w http.ResponseWriter, view runtimeJITView, step string) {
	grantor := view.Grantor
	if grantor == "" {
		grantor = "the administrator"
	}
	reason := "jit_not_granted"
	var message string
	switch step {
	case runtimeJITStepCreate:
		reason = "jit_create_not_granted"
		message = "Nothing was made: this subscription does not include \"" + rightPermissionNames[rightProgramJIT] + "\". " +
			"Ask " + grantor + " to include it, or create the program with the setting off."
	case runtimeJITStepDeploy:
		message = "Nothing was changed: this program is set to compile code while it runs, and that is no longer included for this subscription. " +
			"Ask " + grantor + " to include \"" + rightPermissionNames[rightProgramJIT] + "\", or clear the setting in the program's Settings and deploy. " +
			"The program keeps running as it is meanwhile."
	default:
		message = "Nothing was changed: \"compiles code while it runs\" is not included for this subscription. Ask " + grantor +
			" to include \"" + rightPermissionNames[rightProgramJIT] + "\", or leave the setting off."
	}
	writeRuntimeAppRefusal(w, http.StatusForbidden, reason, message,
		map[string]string{"grantor": grantor, "layer": view.RefusedBy, "right": rightProgramJIT})
}

// runtimeJITApplied reports whether the loaded unit follows the record: ""
// when it cannot be said (no status, or the unit is not loaded), "yes" when
// it does, "no" when the setting takes effect at the next deploy, and
// "owner" when the record is on and the file CelikPanel wrote leaves the
// line out, yet systemd shows the restriction: the server's owner put it
// back with a setting of their own (a drop-in), and a deploy does not change
// that. Display only: no decision reads it.
func runtimeJITApplied(a runtimeApp, status *transport.RuntimeAppStatusResponse) string {
	if a.Kind != siteruntime.KindProgram || !a.Deployed || status == nil || status.MemoryDenyWriteExecute == "" {
		return ""
	}
	loadedOn := status.MemoryDenyWriteExecute == "no"
	if loadedOn == a.JIT {
		return "yes"
	}
	if a.JIT && status.MemoryDenyWriteExecute == "yes" && status.UnitWriteExecute {
		return "owner"
	}
	return "no"
}
