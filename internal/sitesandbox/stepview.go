package sitesandbox

import (
	"fmt"
	"strings"
)

// StepView is a scheduled task's view of the server in the form the sandbox
// helper's run-as-site step builds it in its own mount namespace before it
// changes to the site's account (R4c6, 17 December 2026;
// internal/sandboxbind/runassite.go, docs/SITE-SANDBOX.md §2.3). What the Agent
// runs with a site's account (a database load, an application's install steps,
// a PHP site's sessions folder and configuration check, a service or runtime
// app's folder steps, a WordPress tool of a site in the earlier PHP form) runs
// in it, so the site's own PHP or task that follows that process's
// /proc/<pid>/root or /proc/<pid>/cwd reaches nothing a task of the same site
// could not already reach.
//
// It is read from TaskDirectives, the one source of a task's rules, never
// written a second time: TaskStepView refuses a line it cannot build, so a rule
// added to a task's unit fails the step closed (and its test) until the step
// builds it too.
type StepView struct {
	// PrivateTmp are the folders the step gives an empty copy of their own
	// (PrivateTmp=yes): /tmp and /var/tmp.
	PrivateTmp []string
	// ProcHidePID is the hidepid= of the step's own /proc
	// (ProtectProc=invisible: only the account's own processes).
	ProcHidePID string
	// ReadOnlyBinds are the files bound read-only (BindReadOnlyPaths=): the
	// site account's filtered /etc/passwd and /etc/group. A missing source is
	// a refusal, never the unfiltered file.
	ReadOnlyBinds []StepBind
	// Hidden are made inaccessible where they exist (InaccessiblePaths=, the
	// "-" of each word: a path missing on this system is skipped, as systemd
	// does for a task).
	Hidden []string
}

// StepBind is one read-only bind of the step's view.
type StepBind struct {
	Source, Target string
}

// StepViewNotAView names the task's rules that are no file-system view and so
// no part of a StepView (TestTheStepViewIsTheTasksView): SocketBindDeny=any
// keeps a task from holding a port. A step's command is CelikPanel's own (a
// database client, PHP's configuration check, an application's installer,
// mkdir/rm/mv, cp) with the customer's files as its input; it can bind a port
// while it runs, as alpha.170's did, and that reaches no other site's file,
// process or account (docs/SITE-SANDBOX.md §2.3).
var StepViewNotAView = []string{"SocketBindDeny"}

// TaskStepView is the step's view of account: TaskDirectives(account, true)
// read line by line.
func TaskStepView(account string) (StepView, error) {
	var v StepView
	for _, line := range TaskDirectives(account, true) {
		if err := stepViewLine(&v, line); err != nil {
			return StepView{}, err
		}
	}
	return v, nil
}

// stepViewLine adds one rule of a task's unit to v.
func stepViewLine(v *StepView, line string) error {
	name, value, ok := strings.Cut(line, "=")
	if !ok {
		return fmt.Errorf("a task's rule %q has no value", line)
	}
	switch {
	case name == "PrivateTmp" && value == "yes":
		v.PrivateTmp = []string{"/tmp", "/var/tmp"}
	case name == "ProtectProc" && value == "invisible":
		v.ProcHidePID = "invisible"
	case name == "BindReadOnlyPaths":
		for _, word := range strings.Fields(value) {
			source, target, ok := strings.Cut(word, ":")
			if !ok || strings.HasPrefix(source, "-") || !strings.HasPrefix(source, "/") || !strings.HasPrefix(target, "/") {
				return fmt.Errorf("the step cannot build the bind %q", word)
			}
			v.ReadOnlyBinds = append(v.ReadOnlyBinds, StepBind{Source: source, Target: target})
		}
	case name == "InaccessiblePaths":
		for _, word := range strings.Fields(value) {
			path := strings.TrimPrefix(word, "-")
			if !strings.HasPrefix(path, "/") {
				return fmt.Errorf("the step cannot hide %q", word)
			}
			v.Hidden = append(v.Hidden, path)
		}
	case stepViewNotAView(name):
	default:
		return fmt.Errorf("the step cannot build a task's rule %s", line)
	}
	return nil
}

func stepViewNotAView(name string) bool {
	for _, n := range StepViewNotAView {
		if n == name {
			return true
		}
	}
	return false
}
