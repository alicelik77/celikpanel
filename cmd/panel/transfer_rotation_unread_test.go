package main

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Review SF4 (14 December 2026): the transfer's step that removes the
// earlier owner's password and keys never ends "done" on an account list the
// server could not read. At the state read and at the change itself it is an
// unknown result, tried again, and done only once the server reads it.
func TestTransferRotationNeverEndsOnAnAccountListItCouldNotRead(t *testing.T) {
	for name, set := range map[string]func(*fakeRotationNative){
		"state read": func(n *fakeRotationNative) { n.stateUnreadable = true },
		"change":     func(n *fakeRotationNative) { n.siteRefusal = transport.FileAccessRefusedAccountUnreadable },
	} {
		t.Run(name, func(t *testing.T) {
			f := newRotationFixture(t)
			set(f.native)
			f.transfer(t, "rotate-0011", "")
			f.run(t)
			if steps := f.steps(t); steps["site_account customer.matrix.test"] == rotationStepDone || f.opState(t) == "completed" {
				t.Fatalf("operation %s steps %v", f.opState(t), steps)
			}
			var kind, last sql.NullString
			if err := f.panel.db.GetDB().QueryRow(`SELECT error_kind, last_error FROM transfer_rotations`).Scan(&kind, &last); err != nil {
				t.Fatal(err)
			}
			if kind.String != "unknown" || !strings.Contains(last.String, "is not known") || strings.Contains(last.String, "input/output") {
				t.Fatalf("error kind %q, last error %q", kind.String, last.String)
			}
			f.native.stateUnreadable, f.native.siteRefusal = false, ""
			f.run(t)
			if steps := f.steps(t); steps["site_account customer.matrix.test"] != rotationStepDone || f.opState(t) != "completed" {
				t.Fatalf("after the server reads it again: operation %s steps %v", f.opState(t), steps)
			}
		})
	}
}
