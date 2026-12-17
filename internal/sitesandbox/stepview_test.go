package sitesandbox

import (
	"reflect"
	"strings"
	"testing"
)

// The run-as-site step's view is a scheduled task's view of the same site, read
// from TaskDirectives (R4c6): every rule of a task's unit is either built by the
// step or named as no view at all (SocketBindDeny); the hidden paths are the
// one list, the account files the site account's own, /tmp and /var/tmp its
// own, /proc with only the account's processes.
func TestTheStepViewIsTheTasksView(t *testing.T) {
	v, err := TaskStepView("shopacct")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v.PrivateTmp, []string{"/tmp", "/var/tmp"}) {
		t.Errorf("private temporary folders %q", v.PrivateTmp)
	}
	if v.ProcHidePID != "invisible" {
		t.Errorf("hidepid %q", v.ProcHidePID)
	}
	want := []StepBind{{AccountViewPasswd("shopacct"), "/etc/passwd"}, {AccountViewGroup("shopacct"), "/etc/group"}}
	if !reflect.DeepEqual(v.ReadOnlyBinds, want) {
		t.Errorf("binds %+v", v.ReadOnlyBinds)
	}
	if !reflect.DeepEqual(v.Hidden, SiteHiddenPaths()) {
		t.Errorf("hidden %q\nwant %q", v.Hidden, SiteHiddenPaths())
	}
	// Each line of a task's unit is accounted for: a part of the view, or a
	// rule that is no view.
	for _, line := range TaskDirectives("shopacct", true) {
		name, _, _ := strings.Cut(line, "=")
		switch name {
		case "PrivateTmp", "ProtectProc", "BindReadOnlyPaths", "InaccessiblePaths":
		default:
			if !stepViewNotAView(name) {
				t.Errorf("the step's view lacks a task's rule %s", line)
			}
		}
	}
	if !reflect.DeepEqual(StepViewNotAView, []string{"SocketBindDeny"}) {
		t.Errorf("rules left out of the step's view: %q", StepViewNotAView)
	}
}

// A rule the step cannot build fails it closed.
func TestTheStepViewRefusesWhatItCannotBuild(t *testing.T) {
	for _, line := range []string{"PrivateTmp=no", "ProtectProc=noaccess", "BindReadOnlyPaths=-/a:/b", "BindReadOnlyPaths=/a", "InaccessiblePaths=-rel", "ProtectHome=yes", "novalue"} {
		v := StepView{}
		err := stepViewLine(&v, line)
		if err == nil {
			t.Errorf("%s was accepted", line)
		}
	}
}
