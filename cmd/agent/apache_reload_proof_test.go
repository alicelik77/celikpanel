package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
)

// Review 3B, S1: after a reload Apache was not shown running. The unit's
// state decides: failed is restarted and proved; inactive (stopped by
// someone else during the change) is left stopped; any other word is not
// known, without a start.
func TestApacheRestartIntoViewReadsTheUnitFirst(t *testing.T) {
	oldWait, oldPoll := apacheUnitSettleWait, apacheUnitSettlePoll
	apacheUnitSettleWait, apacheUnitSettlePoll = 50*time.Millisecond, time.Millisecond
	t.Cleanup(func() { apacheUnitSettleWait, apacheUnitSettlePoll = oldWait, oldPoll })
	cases := []struct {
		word      string
		restarted bool
		check     func(error) bool
	}{
		{"failed", true, func(err error) bool { return err == nil }},
		{"inactive", false, func(err error) bool {
			var stopped *services.SiteFileServerStoppedError
			return errors.As(err, &stopped) && strings.Contains(err.Error(), "stopped by someone else during the change")
		}},
		{"active", false, func(err error) bool {
			return err != nil && strings.Contains(err.Error(), `said "active", so whether Apache runs is not known; it was not started`)
		}},
		{"activating", false, func(err error) bool { return err != nil && strings.Contains(err.Error(), `said "activating"`) }},
		{"", false, func(err error) bool { return err != nil && strings.Contains(err.Error(), `said "no answer"`) }},
	}
	for _, tc := range cases {
		t.Run(tc.word, func(t *testing.T) {
			var calls []string
			run := func(_ context.Context, name string, args ...string) ([]byte, error) {
				call := strings.Join(append([]string{name}, args...), " ")
				calls = append(calls, call)
				if call == apacheIsActiveCall {
					return []byte(tc.word + "\n"), errors.New("exit status 3")
				}
				return nil, nil
			}
			proofs := 0
			err := apacheRestartIntoViewWith(context.Background(), run, func(context.Context) error { proofs++; return nil })
			if !tc.check(err) {
				t.Fatalf("%q: %v", tc.word, err)
			}
			restarted := false
			for _, call := range calls {
				if call != apacheIsActiveCall {
					if call != "systemctl restart apache2" {
						t.Fatalf("only a restart may run: %v", calls)
					}
					restarted = true
				}
			}
			if restarted != tc.restarted || (proofs == 1) != tc.restarted {
				t.Fatalf("%q: restarted %v proofs %d calls %v", tc.word, restarted, proofs, calls)
			}
		})
	}
	// A transitional word settles: deactivating, then failed, is restarted.
	words := []string{"deactivating", "failed"}
	var calls []string
	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		call := strings.Join(append([]string{name}, args...), " ")
		calls = append(calls, call)
		if call == apacheIsActiveCall {
			word := words[0]
			if len(words) > 1 {
				words = words[1:]
			}
			return []byte(word + "\n"), nil
		}
		return nil, nil
	}
	if err := apacheRestartIntoViewWith(context.Background(), run, func(context.Context) error { return nil }); err != nil ||
		!reflect.DeepEqual(calls, []string{apacheIsActiveCall, apacheIsActiveCall, "systemctl restart apache2"}) {
		t.Fatalf("settled: %v %v", err, calls)
	}
}
