package main

import (
	"context"
	"errors"
	"io"
	"os/user"
	"reflect"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R4a third review S1: a database move recreates on the target the roles the
// database needs that it lacks. A missing role whose name is a system
// account's would let that account sign in as it on the target too (PostgreSQL
// "peer"), so the move is refused before anything is read for the roles or
// sent to the target, under the lock every role-making path takes.

// moveNamesHost is copyHost with the roles the database needs and the roles
// the target already has set by the test; it records whether the account
// names lock was held while the role script ran.
func moveNamesHost(t *testing.T, needed, onTarget string) (*fakePGHost, *bool) {
	t.Helper()
	f, _ := copyHost(t, "public\x1forders\x1f10\npublic\x1fusers\x1f3\n")
	base := f.answers
	heldDuringScript := false
	f.answers = func(owner string, port int, database, statement string) (string, error) {
		switch {
		case statement == pgNeededRolesStatement:
			return needed, nil
		case strings.HasPrefix(statement, "SELECT rolname FROM pg_roles"):
			return onTarget, nil
		case strings.HasPrefix(statement, "BEGIN;"):
			if accountRoleNamesMu.TryLock() {
				accountRoleNamesMu.Unlock()
			} else {
				heldDuringScript = true
			}
			return "", nil
		}
		return base(owner, port, database, statement)
	}
	return f, &heldDuringScript
}

func lockReleased(t *testing.T, when string) {
	t.Helper()
	if !accountRoleNamesMu.TryLock() {
		t.Fatalf("%s: the account names lock was kept", when)
	}
	accountRoleNamesMu.Unlock()
}

func moveCreatedOrCopied(f *fakePGHost) bool {
	for _, statement := range f.statement {
		if strings.HasPrefix(statement, "BEGIN;") || strings.HasPrefix(statement, "DROP ") {
			return true
		}
	}
	return len(f.streams) != 0
}

// The existing pair moved: the database is owned by CelikPanel's account
// name, a system account of that name exists, the target lacks the role. The
// move is refused, typed, naming only that role; nothing is read for the
// roles, sent to the target or copied; the lock is released.
func TestPGMoveRefusesToCreateARoleNamedLikeASystemAccount(t *testing.T) {
	withPGRoleSeams(t)
	asked := []string{}
	pgRoleNameAccountLookup = func(name string) (*user.User, error) {
		asked = append(asked, name)
		if name == transport.DatabaseAdminAccountName {
			return &user.User{Username: name, Uid: "2042"}, nil
		}
		return nil, user.UnknownUserError(name)
	}
	f, _ := moveNamesHost(t, transport.DatabaseAdminAccountName+"\x1f-\nshop_user\x1f-\n", "postgres\n")
	var resp transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), &transport.PostgreSQLCopyRequest{Database: "shop", SourcePort: 5432, TargetPort: 5433}, &resp)
	if resp.Copied || resp.ErrorCode != "ROLE_NAME_IS_ACCOUNT" || !reflect.DeepEqual(resp.RolesNamedLikeAccounts, []string{transport.DatabaseAdminAccountName}) {
		t.Fatalf("refusal = %+v", resp)
	}
	if !strings.Contains(resp.Error, "without a password") || !strings.Contains(resp.Error, "nothing was created or copied") || !strings.Contains(resp.Error, "cluster 18/main") {
		t.Fatalf("words = %q", resp.Error)
	}
	if moveCreatedOrCopied(f) || resp.Cleaned || len(resp.Proof.RolesCreated) != 0 {
		t.Fatalf("something was read for the roles, sent or copied: statements %q streams %v", f.statement, f.streams)
	}
	if !reflect.DeepEqual(asked, []string{transport.DatabaseAdminAccountName, "shop_user"}) {
		t.Fatalf("names looked up = %v", asked)
	}
	lockReleased(t, "refused")

	// Accounts that cannot be read refuse the move too, with nothing sent.
	pgRoleNameAccountLookup = func(string) (*user.User, error) { return nil, errors.New("nsswitch failed") }
	f, _ = moveNamesHost(t, "shop_user\x1f-\n", "postgres\n")
	resp = transport.PostgreSQLCopyResponse{}
	copyPGDatabase(context.Background(), f.host(), &transport.PostgreSQLCopyRequest{Database: "shop", SourcePort: 5432, TargetPort: 5433}, &resp)
	if resp.Copied || resp.ErrorCode != "ROLE_ACCOUNTS_UNREADABLE" || len(resp.RolesNamedLikeAccounts) != 0 || moveCreatedOrCopied(f) {
		t.Fatalf("unreadable accounts = %+v statements %q streams %v", resp, f.statement, f.streams)
	}
	lockReleased(t, "unreadable accounts")
}

// Without such an account the move goes through as before, the roles made
// under the lock; a role the target already has is kept and not this check's
// matter, even with a system account of its name.
func TestPGMoveWithoutSuchAnAccountOrWithTheRoleOnTheTargetGoesThrough(t *testing.T) {
	withPGRoleSeams(t)
	pgRoleNameAccountLookup = func(name string) (*user.User, error) { return nil, user.UnknownUserError(name) }
	f, held := moveNamesHost(t, "shop_user\x1f-\n", "postgres\n")
	var resp transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), &transport.PostgreSQLCopyRequest{Database: "shop", SourcePort: 5432, TargetPort: 5433}, &resp)
	if !resp.Copied || resp.Error != "" || !reflect.DeepEqual(resp.Proof.RolesCreated, []string{"shop_user"}) || !*held {
		t.Fatalf("free name = %+v held %v", resp, *held)
	}
	lockReleased(t, "copied")

	asked := []string{}
	pgRoleNameAccountLookup = func(name string) (*user.User, error) {
		asked = append(asked, name)
		return &user.User{Username: name}, nil
	}
	f, _ = moveNamesHost(t, "shop_user\x1f-\n", "postgres\nshop_user\n")
	resp = transport.PostgreSQLCopyResponse{}
	copyPGDatabase(context.Background(), f.host(), &transport.PostgreSQLCopyRequest{Database: "shop", SourcePort: 5432, TargetPort: 5433}, &resp)
	if !resp.Copied || resp.ErrorCode != "" || !reflect.DeepEqual(resp.Proof.RolesKept, []string{"shop_user"}) || len(resp.Proof.RolesCreated) != 0 || len(asked) != 0 {
		t.Fatalf("role on the target = %+v asked %v", resp, asked)
	}
	for _, statement := range f.statement {
		if strings.HasPrefix(statement, "BEGIN;") {
			t.Fatalf("a role script was sent for a role the target has: %q", statement)
		}
	}
	lockReleased(t, "role kept")
}

// The lock is released when the role definitions cannot be read and when the
// target refuses the role script.
func TestPGMoveReleasesTheAccountNamesLockWhenTheRolesFail(t *testing.T) {
	withPGRoleSeams(t)
	pgRoleNameAccountLookup = func(name string) (*user.User, error) { return nil, user.UnknownUserError(name) }
	f, _ := moveNamesHost(t, "shop_user\x1f-\n", "postgres\n")
	f.streamFn = func(string, io.Reader, io.Writer, []string) error {
		return errors.New("pg_dumpall failed")
	}
	var resp transport.PostgreSQLCopyResponse
	copyPGDatabase(context.Background(), f.host(), &transport.PostgreSQLCopyRequest{Database: "shop", SourcePort: 5432, TargetPort: 5433}, &resp)
	if resp.ErrorCode != "ROLES_UNREADABLE" {
		t.Fatalf("dump failed = %+v", resp)
	}
	lockReleased(t, "dump failed")

	f, _ = moveNamesHost(t, "shop_user\x1f-\n", "postgres\n")
	named := f.answers
	f.answers = func(owner string, port int, database, statement string) (string, error) {
		if strings.HasPrefix(statement, "BEGIN;") {
			return "", errors.New("permission denied")
		}
		return named(owner, port, database, statement)
	}
	resp = transport.PostgreSQLCopyResponse{}
	copyPGDatabase(context.Background(), f.host(), &transport.PostgreSQLCopyRequest{Database: "shop", SourcePort: 5432, TargetPort: 5433}, &resp)
	if resp.ErrorCode != "ROLES_FAILED" {
		t.Fatalf("script refused = %+v", resp)
	}
	lockReleased(t, "script refused")
}
