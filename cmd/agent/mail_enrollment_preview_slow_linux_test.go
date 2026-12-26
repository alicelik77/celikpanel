//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

func TestMailEnrollmentPreviewIsAskedOnceMoreAndSaysWhy(t *testing.T) {
	unknown := transport.MailEnrollmentPreviewResponse{MailEnrollmentSourceResponse: transport.MailEnrollmentSourceResponse{State: "unknown", Reason: "mail_enrollment_native_unverified"}}
	verified := transport.MailEnrollmentPreviewResponse{MailEnrollmentSourceResponse: transport.MailEnrollmentSourceResponse{State: "verified"}}
	waiting := transport.MailEnrollmentPreviewResponse{MailEnrollmentSourceResponse: transport.MailEnrollmentSourceResponse{State: "waiting", Reason: "mail_enrollment_native_busy"}}
	refused := errors.New("matching builds are required")
	for name, test := range map[string]struct {
		takes   []time.Duration
		answers []transport.MailEnrollmentPreviewResponse
		err     error
		state   string
		asked   int
		logged  string
	}{
		"a slow try that ends in time":  {takes: []time.Duration{40 * time.Second}, answers: []transport.MailEnrollmentPreviewResponse{verified}, state: "verified", asked: 1},
		"the second try answers":        {takes: []time.Duration{time.Hour, 20 * time.Second}, answers: []transport.MailEnrollmentPreviewResponse{unknown, verified}, state: "verified", asked: 2, logged: "try 1 of 2, 45s): mail_enrollment_native_unverified: context deadline exceeded systemctl show was cut off"},
		"it stays unknown after two":    {takes: []time.Duration{time.Second, time.Second}, answers: []transport.MailEnrollmentPreviewResponse{unknown, unknown}, state: "unknown", asked: 2, logged: "try 2 of 2, 1s)"},
		"a running renewal is answered": {takes: []time.Duration{time.Second}, answers: []transport.MailEnrollmentPreviewResponse{waiting}, state: "waiting", asked: 1},
		"a refused request":             {takes: []time.Duration{0}, answers: []transport.MailEnrollmentPreviewResponse{unknown}, err: refused, state: "unknown", asked: 1},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var out bytes.Buffer
				log.SetOutput(&out)
				defer log.SetOutput(log.Default().Writer())
				var resp transport.MailEnrollmentPreviewResponse
				asked, started := 0, time.Now()
				err := askMailEnrollmentPreviewTwice(&resp, func(ctx context.Context) (error, error) {
					resp = test.answers[asked]
					took := time.NewTimer(test.takes[asked])
					asked++
					select {
					case <-ctx.Done():
						return errors.New("systemctl show\nwas cut off"), nil
					case <-took.C:
						return errors.New("systemctl show\nwas cut off"), test.err
					}
				})
				if !errors.Is(err, test.err) || resp.State != test.state || asked != test.asked || !strings.Contains(out.String(), test.logged) || (test.logged == "") != (out.Len() == 0) {
					t.Fatalf("asked %d, state %s, err %v, log %q", asked, resp.State, err, out.String())
				}
				// The Panel waits two minutes (agentRPCMailEnrollmentPreviewTimeout).
				if whole := 2*mailEnrollmentPreviewTryLimit + mailEnrollmentPreviewPause; whole >= 2*time.Minute || time.Since(started) > whole {
					t.Fatalf("both tries may take %s, took %s", whole, time.Since(started))
				}
			})
		})
	}
	if mailEnrollmentPreviewTryLimit <= 2*mailEnrollmentPreviewUnitLimit || mailEnrollmentPreviewUnitLimit <= 10*time.Second {
		t.Fatal("a try ends before the unit questions it contains")
	}
}
