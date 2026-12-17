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
// could not already reach, and whatever the step's command starts sees what a
// scheduled task of the site sees.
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

// TaskAddressFamilies is a scheduled task's RestrictAddressFamilies=
// (internal/sitecron writes it in the task's unit) and the one list the
// run-as-site step's command may open a socket of (R4c10, 17 December 2026;
// internal/sandboxbind/runassite_families_linux.go): one list for both, so
// the step is never wider than a task.
const TaskAddressFamilies = "AF_INET AF_INET6 AF_UNIX AF_NETLINK"

// TaskSystemCallArchitectures is a scheduled task's SystemCallArchitectures=
// (internal/sitecron writes it in the task's unit) and the one call form the
// run-as-site step's filter lets through (R4c12, 17 December 2026;
// internal/sandboxbind/runassite_families_linux.go). "native" is the server's
// own form: a call in another form (on amd64 a 32-bit x86 or an x32 call) ends
// the thread that makes it with SIGSYS, in the task and in the step alike, so
// neither form can go around TaskAddressFamilies (systemd filters the families
// of the native and x32 calls only; measured on systemd 257). The step knows
// only "native" and refuses to run with any other value.
const TaskSystemCallArchitectures = "native"

// NoIOURingCalls are the io_uring calls a site's code is refused (R5a,
// 17 December 2026): an io_uring socket request (IORING_OP_SOCKET, kernels 5.19
// and newer) is no socket() call, so RestrictAddressFamilies= and the step's
// family rule never see it, and through it a task, the step's command and a
// site's programs opened AF_ALG, AF_VSOCK, AF_BLUETOOTH and AF_PPPOX sockets
// (measured). With io_uring closed that way round is closed too. The one list
// for every kind of unit that runs a site's code (NoIOURingLine, through render
// and sitecron.ServiceText) and for the run-as-site step's filter
// (internal/sandboxbind/runassite_families_linux.go), which knows each name's
// number and refuses to run with a name it does not know. The database tool's
// own instance runs CelikPanel's program, not a site's code, and keeps its lines.
const NoIOURingCalls = "io_uring_setup io_uring_enter io_uring_register"

// NoIOURingLine is the unit line that refuses NoIOURingCalls.
const NoIOURingLine = "SystemCallFilter=~" + NoIOURingCalls

// DeniedCallErrorNumber is how a refused call is answered in every unit that
// runs a site's code (SystemCallErrorNumber=) and in the step: the call fails
// with "Operation not permitted" and the program goes on without it (libuv,
// and so Node.js, uses io_uring only when io_uring_setup succeeds, measured
// with UV_USE_IO_URING=1).
const DeniedCallErrorNumber = "EPERM"

// StepViewNotAView names the task's rules that are no file-system view and so
// no part of a StepView (TestTheStepViewIsTheTasksView): SocketBindDeny=any
// keeps a task from holding a port. The step holds it another way (R4c8,
// 17 December 2026): on a server that holds a site's limits it joins a
// transient scope of its own, in the site's slice, whose SocketBindDeny=any
// (where systemd enforces it, as for a task) and IPAddressDeny=any systemd
// sets before the step's process is in it (internal/sandboxbind/
// runassite_scope_linux.go). What a step runs is not only CelikPanel's own
// command: the customer's file is its input, and a file can make a program
// start (a database client's "\e" started an editor before R4c8), so the
// step's rules are written for whatever runs inside it
// (docs/SITE-SANDBOX.md §2.3).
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
