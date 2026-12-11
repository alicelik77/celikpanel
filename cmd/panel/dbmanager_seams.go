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
// The production value of each REFUSES: it answers errDBManagerNotBuilt and
// the door answers its "not available" code (DBM_NOT_AVAILABLE). None of them
// opens anything, registers anything or counts anything as use. Tests give
// fakes (dbmanager_door_test.go). In a build that carries no screens the door
// is never bound at all (dbmanager_door.go), so none of them is reached.
//
// Veritabanı aracının kapısının dikiş yerleri: B ve C parçaları doldurur;
// üretimdeki her değer reddeder, hiçbir şey açmaz.

// errDBManagerNotBuilt: the part of the join a seam stands for is not in this
// build. The door answers DBM_NOT_AVAILABLE for it.
var errDBManagerNotBuilt = errors.New("this part of the database tool's door is not in this build")

// dbmSeamRefusal is a refusal a seam answers with a code of design C.7
// (DBM_PASSWORD_REFUSED, DBM_CAP_OWN, ...). Status is the door's status for
// the enter page (0: 409).
type dbmSeamRefusal struct {
	Code   string
	Status int
}

func (r *dbmSeamRefusal) Error() string { return "refused: " + r.Code }

// dbmTarget is what the target check found at enter for the pass's database
// (design C.1): the subscription whose instance the window uses, and the
// database and its user. Part B fills it.
type dbmTarget struct {
	Subscription   int64
	DomainID       int64
	DatabaseID     int64
	DatabaseUserID int64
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

// dbmRefusing is the production value of every seam.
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
