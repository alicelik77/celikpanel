package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Review SF5 (14 December 2026): a refused revocation of the earlier owner's
// password and keys gives every reader of the transfer (the new owner, the
// new owner's reseller and the administrator) a fixed sentence for the
// refusal's code: why, who acts, how it goes on. The Agent's own line (here
// one naming another customer's site folder) reaches only the audit record,
// which the administrator reads in the Audit log.
func TestTransferRotationRefusalGivesNoReaderTheAgentsLine(t *testing.T) {
	const agentLine = "the account customer_matrix_test is not this site's hosting account (its home is /var/www/celikpanel/sites/other.customer.test)"
	for name, refusal := range map[string]string{
		"known code":   transport.FileAccessRefusedAccountMismatch,
		"unknown code": "a_code_this_panel_does_not_know",
	} {
		t.Run(name, func(t *testing.T) {
			f := newRotationFixture(t)
			f.native.siteRefusal, f.native.siteRefusalDetail = refusal, agentLine
			f.transfer(t, "rotate-0012", "")
			f.run(t)
			if steps := f.steps(t); f.opState(t) != "failed" || steps["site_account customer.matrix.test"] != rotationStepFailed {
				t.Fatalf("operation %s steps %v", f.opState(t), steps)
			}
			for _, reader := range []int{9706, authzMatrixResellerID, authzMatrixAdminID} {
				list := f.do(t, reader, http.MethodGet, transferRequestsPath, "")
				wantStatus(t, list, http.StatusOK, "")
				var body struct {
					Requests []transferRow `json:"requests"`
				}
				if err := json.Unmarshal(list.Body.Bytes(), &body); err != nil || len(body.Requests) != 1 || body.Requests[0].Rotation == nil {
					t.Fatalf("reader %d: %s %v", reader, list.Body.String(), err)
				}
				for _, word := range []string{"other.customer.test", "/var/", "hosting account", refusal} {
					if strings.Contains(list.Body.String(), word) {
						t.Fatalf("reader %d reads %q: %s", reader, word, list.Body.String())
					}
				}
				g := body.Requests[0].Rotation.Guidance
				if !strings.Contains(g.Reason, "still work") || !strings.Contains(g.Reason, "nothing was changed") ||
					!strings.Contains(g.Reason, "administrator puts it right") {
					t.Fatalf("reader %d: guidance %+v", reader, g)
				}
				if refusal == transport.FileAccessRefusedAccountMismatch && !strings.Contains(g.Reason, "is not this site's account") {
					t.Fatalf("reader %d: the code's own cause is missing: %+v", reader, g)
				}
			}
			// The Agent's line is in the audit record's details, which only the
			// administrator's Audit log shows (/api/v1/audit-logs is the
			// administrator's alone; Recent activity shows no details).
			if f.count(t, `SELECT COUNT(*) FROM audit_logs WHERE action = 'subscription.transfer_rotate_refused' AND details LIKE '%other.customer.test%'`) != 1 {
				t.Fatal("the Agent's line was not kept in the audit record")
			}
		})
	}
}
