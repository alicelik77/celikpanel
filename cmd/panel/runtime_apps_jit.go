package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/siteruntime"
	"github.com/alicelik/celikpanel/internal/transport"
)

// An uploaded program that compiles code while it runs (D-049, the owner's
// decision of 5 December 2026: "Node gibi ortamlar betada olmalı"). The
// program's own setting runtime_apps.jit (migration 082), off by default,
// lets the next deploy render and prove its unit without
// MemoryDenyWriteExecute=yes; every other protection stays. The permission
// program_jit is open by default (082 adds it to every explicit rights set
// that holds program_apps; Unlimited takes it), and the administrator can
// leave it out of a plan or hide it server-wide; a reseller can only narrow.
// An administrator acting on a customer's program is not limited by plans,
// as for every other permission (serviceAppRights), and the deploy handler
// and the deploy operation's own gate decide alike (runtimeJITDeployRight).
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
// deploys). What runs keeps running. Each step has its own reason: a create
// (jit_create_not_granted: nothing was made, so there is nothing running and
// no Settings to clear), a settings save that turns it on
// (jit_settings_not_granted: the record is off and stays off; the other
// settings can be saved with the box left as it was) and a deploy of a
// record that is on (jit_not_granted).
func writeRuntimeJITRefusal(w http.ResponseWriter, view runtimeJITView, step string) {
	grantor := view.Grantor
	if grantor == "" {
		grantor = "the administrator"
	}
	var reason, message string
	switch step {
	case runtimeJITStepCreate:
		reason = "jit_create_not_granted"
		message = "Nothing was made: this subscription does not include \"" + rightPermissionNames[rightProgramJIT] + "\". " +
			"Ask " + grantor + " to include it, or create the program with the setting off."
	case runtimeJITStepDeploy:
		reason = "jit_not_granted"
		message = runtimeJITDeployRefusal(grantor)
	default:
		reason = "jit_settings_not_granted"
		message = "Nothing was changed: this subscription does not include \"" + rightPermissionNames[rightProgramJIT] + "\". " +
			"Ask " + grantor + " to include it. The other settings can be saved with the box left as it was."
	}
	writeRuntimeAppRefusal(w, http.StatusForbidden, reason, message,
		map[string]string{"grantor": grantor, "layer": view.RefusedBy, "right": rightProgramJIT})
}

// runtimeJITDeployRefusal is the deploy's sentence, the same from the
// handler and from the operation's own gate.
func runtimeJITDeployRefusal(grantor string) string {
	return "Nothing was changed: this program is set to compile code while it runs, and that is not included for this subscription. " +
		"Ask " + grantor + " to include \"" + rightPermissionNames[rightProgramJIT] + "\", or clear the setting in the program's Settings and deploy. " +
		"A program that is running keeps running."
}

// runtimeJITDeployRight is the one decision "may this actor deploy a
// program whose record has the setting on" (D-049), used by the deploy
// handler with the request's actor and by the operation's own gate with the
// operation's recorded actor. An administrator is not limited by plans, as
// for the setting itself and every other permission; anyone else (a
// customer, a team member, a reseller acting for a customer, an API token's
// account that is not an administrator, an actor that is gone or is no
// longer an administrator, no actor at all) is decided by the
// subscription's effective rights: the administrator layer, the reseller's
// set and the subscription's own set, read without a request
// (effectiveSubscriptionRights, as the other gates of an operation read the
// offer, the hold and the suspension).
func (p *Panel) runtimeJITDeployRight(ctx context.Context, subID int, actorIsAdministrator bool) (runtimeJITView, error) {
	if actorIsAdministrator {
		return runtimeJITView{Granted: true}, nil
	}
	e, err := p.effectiveSubscriptionRights(ctx, subID)
	if err != nil {
		return runtimeJITView{}, err
	}
	return runtimeJITRight(e), nil
}

// runtimeOperationActorIsAdministrator reads the operation's recorded actor
// (runtime_app_operations.actor_id, written only by the deploy handler from
// the authenticated caller) and that account's role in the accounts table
// now: true only for an active administrator account. A missing actor, an
// account that is gone, suspended or no longer an administrator is not one.
func (p *Panel) runtimeOperationActorIsAdministrator(ctx context.Context, opID string) (bool, error) {
	var actor sql.NullInt64
	if err := p.db.GetDB().QueryRowContext(ctx, `SELECT actor_id FROM runtime_app_operations WHERE id = ?`, opID).Scan(&actor); err != nil {
		return false, err
	}
	if !actor.Valid || actor.Int64 <= 0 || p.users == nil {
		return false, nil
	}
	u, err := p.users.GetByID(ctx, int(actor.Int64))
	if errors.Is(err, repositories.ErrUserNotFound) || (err == nil && u == nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	identity, ok := u.EffectiveIdentity()
	return ok && u.Status == "active" && identity.UserID == int(actor.Int64) && identity.Role == roleAdmin, nil
}

// runtimeJITGateUnread is the operation's reason when its own check of the
// right could not read the Panel's records (the operation's actor or the
// subscription's rights): an unknown result, not the server failing to
// answer. Nothing was rendered or stopped; the person presses Deploy again,
// and the administrator reads the Panel's log if it repeats.
const runtimeJITGateUnread = "gate_unread"

// runtimeDeployJITGate is the deploy operation's own check of the right
// (D-049), made on the record the operation renders from: the same read of
// the program its spec is built from. A record with the setting on that the
// operation's recorded actor may not deploy (runtimeJITDeployRight, the
// actor's role read now) ends the operation refused (jit_not_granted, the
// grantor named) before anything is rendered or stopped, whatever the
// handler decided earlier.
//
// The caller runs it at validate (every kind) and at build (the Python kind,
// which never has the setting), not at render or a later step. A deploy
// resumed at render, restart, proof, health or publish is not checked again,
// and that is sound: the record it renders from cannot have changed since
// the check passed at validate, because the Settings write is conditional on
// no operation of the program running (runtime_apps_handlers.go, the UPDATE
// with NOT EXISTS) and nothing else writes the setting of an existing
// program; so the check made at validate on that same record still holds.
// A refusal after the render would only leave a written unit without the
// line for Start to use, or a stopped program.
func (p *Panel) runtimeDeployJITGate(ctx context.Context, op runtimeAppOperation, a runtimeApp) (string, string) {
	if !a.JIT || a.Kind != siteruntime.KindProgram {
		return "", ""
	}
	admin, err := p.runtimeOperationActorIsAdministrator(ctx, op.ID)
	if err != nil {
		return runtimeJITGateUnread, "CelikPanel could not read the deploy's account from its own records: " + err.Error()
	}
	view, err := p.runtimeJITDeployRight(ctx, a.SubscriptionID, admin)
	if err != nil {
		return runtimeJITGateUnread, "CelikPanel could not read the subscription's permissions from its own records: " + err.Error()
	}
	if !view.Granted {
		grantor := view.Grantor
		if grantor == "" {
			grantor = "the administrator"
		}
		return "jit_not_granted", runtimeJITDeployRefusal(grantor)
	}
	return "", ""
}

// runtimeJITApplied reports whether the loaded unit follows the record: ""
// when it cannot be said (no status, or the unit is not loaded), "yes" when
// it does, "no" when the setting takes effect at the next deploy, and
// "owner" when the record is on and the file CelikPanel wrote leaves the
// line out, yet systemd shows the restriction: the server's owner put it
// back with a setting of their own (a drop-in), and a deploy does not change
// that. "owner_off" is the other way round: the record is off and the file
// CelikPanel wrote has the line, yet systemd shows no restriction: the
// owner turned it off with a setting of their own, and a deploy with the
// setting off would fail its proof (which refuses "no" for such a record)
// and stop the program. Display only: no decision reads it.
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
	if !a.JIT && loadedOn && status.UnitDeniesWriteExecute {
		return "owner_off"
	}
	return "no"
}
