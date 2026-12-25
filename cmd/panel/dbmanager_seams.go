package main

import (
	"context"
	"errors"
	"net/http"
)

// The seams of the database tool's door on port 1925 (slice S2b, part A,
// 11 December 2026; design docs/DBMANAGER-JOIN-DESIGN.md B and C).
//
// Part A builds the door's HTTP surface. What the door asks of the rest of
// the join is behind one small interface each, filled by parts B and C:
//
//   - part B (design C.1-C.3): the target check at enter (dbmTargetCheck)
//     and the registration (dbmRegistrar);
//   - part C (design C.4-C.7): the end call (dbmEnder), the touch call
//     (dbmToucher), the admission of a proxied request as use or not
//     (dbmUseRule) and the stop of an instance (dbmStopper).
//
// A seam that is not filled REFUSES: it answers errDBManagerNotBuilt and the
// door answers its "not available" code (DBM_NOT_AVAILABLE). None of them
// opens anything, registers anything or counts anything as use. Part B's two
// (the target check, dbmanager_target.go, and the registration,
// dbmanager_control.go) and part C's four (the end worker, the touch, the
// use rule and the stop, dbmanager_ends.go) are filled when the door starts
// (dbmFillPartB, dbmFillPartC). Tests give fakes (dbmanager_door_test.go). In
// a build that carries no screens the door is never started at all
// (dbmanager_door.go), so the zero seams stay and none of them is reached.
//
// Veritabanı aracının kapısının dikiş yerleri: B ve C parçaları doldurur;
// üretimdeki her değer reddeder, hiçbir şey açmaz.

// errDBManagerNotBuilt: the part of the join a seam stands for is not in this
// build. The door answers DBM_NOT_AVAILABLE for it.
var errDBManagerNotBuilt = errors.New("this part of the database tool's door is not in this build")

// dbmSeamRefusal is a refusal a seam answers with a code of design C.7
// (DBM_PASSWORD_REFUSED, DBM_CAP_OWN, ...): nothing was registered. Status is
// the door's status for the enter page (0: 409). Rights are the kinds of
// right a privileged user holds, as the tool names them (stable words only);
// Field the member a disagreeing tool named. Neither is ever a value.
type dbmSeamRefusal struct {
	Code   string
	Status int
	Rights []string
	Field  string
}

func (r *dbmSeamRefusal) Error() string { return "refused: " + r.Code }

// dbmUnknownResult is a registration whose result is unknown (a deadline, a
// reset, an answer the door cannot read) or that the Agent read as a failed
// start after its binding may have been sent: the door ends the record and
// hands its binding to the end seam (design C.3 step 5). Code is the door's
// code for the enter page (DBM_START_UNKNOWN, DBM_BAD_ANSWER,
// DBM_DID_NOT_START).
type dbmUnknownResult struct {
	Code string
}

func (r *dbmUnknownResult) Error() string { return "result unknown: " + r.Code }

// dbmTarget is what the target function found for a database (design C.1):
// the subscription whose instance the window uses, the database and its main
// user, and the engine as the panel records it and as the Agent reported it
// at the last Prepare. Sealed is the user's stored password as the panel's
// database holds it (ciphertext, never decrypted by the target function; the
// registration decrypts it for its one call). Socket is MariaDB's configured
// socket from that Prepare. Nothing of it is logged or sent to a browser.
type dbmTarget struct {
	Subscription   int64
	DomainID       int64
	DatabaseID     int64
	DatabaseUserID int64
	ServerID       int64
	Database       string
	User           string
	Sealed         string
	Engine         string
	Port           int
	Cluster        string
	Socket         string
}

// dbmTargetCheck re-runs the target function at enter (design C.1, C.3 step
// 4) for the caller the admission rebuilt and the pass's record.
type dbmTargetCheck interface {
	CheckAtEnter(ctx context.Context, caller *Caller, pass dbmPass) (dbmTarget, error)
}

// dbmRegistration is what the door hands the registration (design C.2, C.3):
// the window's binding (never logged, never sent to a browser) and the values
// only the door knows. Part B builds the control call's body from it.
type dbmRegistration struct {
	Target           dbmTarget
	Binding          string
	Origin           string
	ReturnLink       string
	PanelSessionHash string
	UserID           int
	// Language is "en" or "tr"; Idle and Life are the registered limits in
	// whole seconds (design C.4: the window's idle plus 120 s, at most the
	// life; the life at most 24 h and the panel session's remaining life).
	Language string
	Idle     int64
	Life     int64
	// Look ("light" or "dark") and Style (dbmStyles) are how the panel looked
	// to the person at the Open; each "" when it is not known. They are left
	// out for a tool that is not known to take them (dbmanager_look.go).
	Look  string
	Style string
	// Databases is the list registered with the window (the door reads it at
	// enter; nil: the registration reads it). Connected, when set, is called
	// once the control socket took the registration's connection (the
	// window's epoch, dbmanager_ends.go). Fix round 1.
	Databases []string
	Connected func()
}

// dbmRegistrar sends /v1/register for a window whose record is already made
// (design C.3 steps 4-5). An error that is not a *dbmSeamRefusal is an
// unknown result: the door ends the record and queues the end call.
type dbmRegistrar interface {
	Register(ctx context.Context, registration dbmRegistration) error
}

// dbmEnder queues the confirmed end call for a binding of a subscription's
// instance (design C.5). It never blocks the request that ended the window.
type dbmEnder interface {
	End(subscription int64, binding string) error
}

// dbmToucher sends /v1/touch for a window's binding (design C.4).
type dbmToucher interface {
	Touch(ctx context.Context, subscription int64, binding string) error
}

// dbmUseRule decides whether a proxied /api/v1/ request is the person's use
// (design B.3, "admitted (use only when the door says so)"; C.4). The
// door's activity route is always use and does not ask it.
type dbmUseRule interface {
	IsUse(r *http.Request) bool
}

// dbmStopper asks the Agent to stop one subscription's instance (design C.5,
// D.4): after an end that was not confirmed, or a hung instance.
type dbmStopper interface {
	Stop(ctx context.Context, subscription int64) error
}

// dbmSeams holds the seams; a nil field is the refusing production value.
type dbmSeams struct {
	target    dbmTargetCheck
	registrar dbmRegistrar
	ender     dbmEnder
	toucher   dbmToucher
	use       dbmUseRule
	stopper   dbmStopper
}

// dbmFillPartB installs part B's target check and registration (design
// C.1-C.3) when the door starts in a build that carries the screens, on
// HTTPS; a seam a test set is kept. In every other build the door is never
// bound and the zero seams refuse. End, touch, use rule and stop are part
// C's (dbmFillPartC).
func (p *Panel) dbmFillPartB() {
	s := &p.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seams.target == nil {
		s.seams.target = dbmPanelTarget{p: p}
	}
	if s.seams.registrar == nil {
		s.seams.registrar = dbmControlRegistrar{p: p}
	}
}

// dbmRefusing is the value of every seam that is not filled.
type dbmRefusing struct{}

func (dbmRefusing) CheckAtEnter(context.Context, *Caller, dbmPass) (dbmTarget, error) {
	return dbmTarget{}, errDBManagerNotBuilt
}
func (dbmRefusing) Register(context.Context, dbmRegistration) error { return errDBManagerNotBuilt }
func (dbmRefusing) End(int64, string) error                         { return errDBManagerNotBuilt }
func (dbmRefusing) Touch(context.Context, int64, string) error      { return errDBManagerNotBuilt }

// IsUse: nothing proxied counts as use in a build without part C.
func (dbmRefusing) IsUse(*http.Request) bool          { return false }
func (dbmRefusing) Stop(context.Context, int64) error { return errDBManagerNotBuilt }

func (s *dbmSeams) targetCheck() dbmTargetCheck {
	if s.target != nil {
		return s.target
	}
	return dbmRefusing{}
}

func (s *dbmSeams) registration() dbmRegistrar {
	if s.registrar != nil {
		return s.registrar
	}
	return dbmRefusing{}
}

func (s *dbmSeams) end() dbmEnder {
	if s.ender != nil {
		return s.ender
	}
	return dbmRefusing{}
}

func (s *dbmSeams) touch() dbmToucher {
	if s.toucher != nil {
		return s.toucher
	}
	return dbmRefusing{}
}

func (s *dbmSeams) useRule() dbmUseRule {
	if s.use != nil {
		return s.use
	}
	return dbmRefusing{}
}

func (s *dbmSeams) stop() dbmStopper {
	if s.stopper != nil {
		return s.stopper
	}
	return dbmRefusing{}
}
