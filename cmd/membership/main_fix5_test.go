package main

// The fifth round (29 November 2026): the operator can always step in.

import (
	"encoding/hex"
	"strings"
	"testing"
)

// 3. freeze and unfreeze by -email with a reason, each in the log; orders -attention and check-db
// list the frozen member (who, since when, why; check-db without the member). Before the fix there
// were no such commands.
func TestFreezeAndUnfreezeCommands(t *testing.T) {
	f := newFixture(t, "https://account.example")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	key := " -test-signing-public-key " + hex.EncodeToString(f.public)
	if code, _, _ := run(t, env, "migrate-store -operator test"+key, nil); code != 0 {
		t.Fatal("migrate-store")
	}
	if code, _, _ := run(t, env, "freeze -operator test -email owner@example.com"+key, nil); code != 2 {
		t.Fatalf("a freeze without a reason: %d", code)
	}
	code, out, stderr := run(t, env, "freeze -operator test -email owner@example.com -reason checking"+key, nil)
	if code != 0 || !strings.Contains(out, "frozen by the operator: every licence of the member is refused to its panel") {
		t.Fatalf("freeze: %d %s %s", code, out, stderr)
	}
	if code, out, _ := run(t, env, "orders -attention"+key, nil); code != 0 || !strings.Contains(out, "for the operator: member 1 (owner@example.com) frozen by the operator (test) since ") || !strings.Contains(out, ": checking; lifted only by membership unfreeze") {
		t.Fatalf("orders -attention: %d %s", code, out)
	}
	if code, out, _ := run(t, env, "check-db"+key, nil); !strings.Contains(out, "members frozen now: 1 (by the system for a disputed payment 0, by the operator 1)") ||
		!strings.Contains(out, "  frozen by the operator since ") || strings.Contains(out, "owner@example.com") || code != 0 {
		t.Fatalf("check-db: %d %s", code, out)
	}
	if code, _, _ := run(t, env, "check-db -for-php"+key, nil); code != 1 {
		t.Fatalf("check-db -for-php with a frozen member: %d", code)
	}
	code, out, stderr = run(t, env, "unfreeze -operator test -email owner@example.com -reason settled"+key, nil)
	if code != 0 || !strings.Contains(out, "unfrozen: each panel gets its licence again at its next check") {
		t.Fatalf("unfreeze: %d %s %s", code, out, stderr)
	}
	if code, _, stderr := run(t, env, "unfreeze -operator test -email owner@example.com -reason again"+key, nil); code != 1 || !strings.Contains(stderr, "this member is not frozen") {
		t.Fatalf("unfreeze again: %d %s", code, stderr)
	}
	if code, out, _ := run(t, env, "check-db"+key, nil); code != 0 || !strings.Contains(out, "members frozen now: 0") {
		t.Fatalf("check-db after: %d %s", code, out)
	}
}
