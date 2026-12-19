package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/auth"
	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/repositories"
)

func TestParseAdminCredentialsJSONStrict(t *testing.T) {
	const password = "Never-print-this-password"
	credentials, err := parseAdminCredentialsJSON([]byte(
		`{"username":"first-admin","email":"admin@example.test","password":"` + password + `"}`,
	))
	if err != nil {
		t.Fatalf("parse valid credentials: %v", err)
	}
	if credentials.username != "first-admin" || credentials.email != "admin@example.test" || credentials.password != password {
		t.Fatal("valid credentials were not preserved")
	}

	invalid := map[string][]byte{
		"unknown field":        []byte(`{"username":"first-admin","email":"admin@example.test","password":"` + password + `","extra":"value"}`),
		"duplicate field":      []byte(`{"username":"first-admin","email":"admin@example.test","password":"` + password + `","password":"duplicate-secret"}`),
		"trailing object":      []byte(`{"username":"first-admin","email":"admin@example.test","password":"` + password + `"}{}`),
		"missing field":        []byte(`{"username":"first-admin","password":"` + password + `"}`),
		"non-string field":     []byte(`{"username":"first-admin","email":7,"password":"` + password + `"}`),
		"invalid username":     []byte(`{"username":"x","email":"admin@example.test","password":"` + password + `"}`),
		"padded username":      []byte(`{"username":" first-admin","email":"admin@example.test","password":"` + password + `"}`),
		"empty email":          []byte(`{"username":"first-admin","email":"","password":"` + password + `"}`),
		"email without @":      []byte(`{"username":"first-admin","email":"ali","password":"` + password + `"}`),
		"email without domain": []byte(`{"username":"first-admin","email":"ali@","password":"` + password + `"}`),
		"email without local":  []byte(`{"username":"first-admin","email":"@x.com","password":"` + password + `"}`),
		"email with space":     []byte(`{"username":"first-admin","email":"a b@x.com","password":"` + password + `"}`),
		"email single label":   []byte(`{"username":"first-admin","email":"ali@localhost","password":"` + password + `"}`),
		"padded email":         []byte(`{"username":"first-admin","email":" admin@example.test","password":"` + password + `"}`),
		"short password":       []byte(`{"username":"first-admin","email":"admin@example.test","password":"short"}`),
		"malformed JSON":       []byte(`{"username":"first-admin"`),
		"invalid UTF-8": append(
			[]byte(`{"username":"first-admin","email":"admin@example.test","password":"`+password),
			[]byte{0xff, '"', '}'}...,
		),
	}
	for name, input := range invalid {
		t.Run(name, func(t *testing.T) {
			_, err := parseAdminCredentialsJSON(input)
			if err == nil {
				t.Fatal("invalid credentials were accepted")
			}
			for _, secret := range []string{password, "duplicate-secret"} {
				if strings.Contains(err.Error(), secret) {
					t.Fatal("error exposed a password")
				}
			}
		})
	}
}

func TestCreateOrUpdateAdminUsesSharedValidatedPathWithoutPasswordOutput(t *testing.T) {
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatalf("open panel database: %v", err)
	}
	t.Cleanup(database.Close)

	// A valid password may be identical to the username (one that meets the
	// password rule). Success output must therefore contain no
	// credential-derived field, not merely omit the dedicated password field.
	const firstPassword = "First-admin"
	var output bytes.Buffer
	if err := createOrUpdateAdmin(database, adminCredentials{
		username: "First-admin",
		email:    "first@example.test",
		password: firstPassword,
	}, &output); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	if strings.Contains(output.String(), firstPassword) {
		t.Fatal("create output exposed the password")
	}

	const secondPassword = "Replacement-secret-password"
	output.Reset()
	if err := createOrUpdateAdmin(database, adminCredentials{
		username: "First-admin",
		email:    "updated@example.test",
		password: secondPassword,
	}, &output); err != nil {
		t.Fatalf("update admin: %v", err)
	}
	if strings.Contains(output.String(), secondPassword) {
		t.Fatal("update output exposed the password")
	}

	var count int
	var email, role, passwordHash string
	if err := database.GetDB().QueryRow(`
		SELECT COUNT(*), email, role, password_hash
		FROM users
		WHERE username = 'First-admin'
	`).Scan(&count, &email, &role, &passwordHash); err != nil {
		t.Fatalf("read stored admin: %v", err)
	}
	if count != 1 || email != "updated@example.test" || role != "admin" {
		t.Fatalf("stored admin count/email/role = %d/%q/%q", count, email, role)
	}
	if passwordHash == secondPassword {
		t.Fatal("stored password was not hashed")
	}
	verified, err := auth.VerifyPassword(secondPassword, passwordHash)
	if err != nil || !verified {
		t.Fatalf("stored password hash did not verify: verified=%v err=%v", verified, err)
	}
}

func TestValidateAdminCredentialsFileFlags(t *testing.T) {
	stdinFlag := inheritedAdminCredentialsFileFlag{set: true, value: "-"}
	for name, test := range map[string]struct {
		create     bool
		input      inheritedAdminCredentialsFileFlag
		validation inheritedAdminCredentialsFileFlag
	}{
		"interactive create": {create: true},
		"file create":        {create: true, input: stdinFlag},
		"validation only":    {validation: stdinFlag},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateAdminCredentialsFileFlags(test.create, test.input, test.validation); err != nil {
				t.Fatalf("valid flags rejected: %v", err)
			}
		})
	}

	secretPath := "/tmp/never-print-secret-path"
	invalid := []struct {
		create     bool
		input      inheritedAdminCredentialsFileFlag
		validation inheritedAdminCredentialsFileFlag
	}{
		{input: stdinFlag},
		{create: true, input: inheritedAdminCredentialsFileFlag{set: true, value: ""}},
		{create: true, input: inheritedAdminCredentialsFileFlag{set: true, value: secretPath}},
		{validation: inheritedAdminCredentialsFileFlag{set: true, value: secretPath}},
	}
	for index, test := range invalid {
		err := validateAdminCredentialsFileFlags(test.create, test.input, test.validation)
		if err == nil {
			t.Fatalf("case %d: invalid flags accepted", index)
		}
		if strings.Contains(err.Error(), secretPath) {
			t.Fatalf("case %d: error exposed the rejected value", index)
		}
	}

	var duplicate inheritedAdminCredentialsFileFlag
	if err := duplicate.Set("-"); err != nil {
		t.Fatalf("first flag set failed: %v", err)
	}
	if err := duplicate.Set("-"); err == nil {
		t.Fatal("duplicate flag was accepted")
	}
}

func TestValidateAdminCredentialsFileArgumentSpellings(t *testing.T) {
	for name, arguments := range map[string][]string{
		"absent":           {"--create-admin"},
		"create input":     {"--create-admin", adminCredentialsFileArgument},
		"validation input": {validateAdminCredentialsFileArgument},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateAdminCredentialsFileArgumentSpellings(arguments); err != nil {
				t.Fatalf("exact argument rejected: %v", err)
			}
		})
	}

	const secretPath = "/tmp/never-print-argument-value"
	for _, arguments := range [][]string{
		{"--admin-credentials-file", secretPath},
		{"-admin-credentials-file=-"},
		{"--admin-credentials-file=" + secretPath},
		{"--validate-admin-credentials-file", secretPath},
		{"-validate-admin-credentials-file=-"},
		{"--validate-admin-credentials-file=" + secretPath},
	} {
		err := validateAdminCredentialsFileArgumentSpellings(arguments)
		if err == nil {
			t.Fatal("non-exact argument was accepted")
		}
		if strings.Contains(err.Error(), secretPath) {
			t.Fatal("argument validation error exposed the rejected value")
		}
	}
}

// The credentials file is held to the certificate request's contact rule, the
// refusal names the field but never a value, and nothing is written.
func TestCreateOrUpdateAdminRefusesAnEmailTheCertificateRequestRefuses(t *testing.T) {
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatalf("open panel database: %v", err)
	}
	t.Cleanup(database.Close)
	countUsers := func() int {
		var count int
		if err := database.GetDB().QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
			t.Fatalf("count users: %v", err)
		}
		return count
	}

	const password = "Never-print-this-password"
	for _, typo := range []string{"typo-owner", "typo-owner@", "typo-owner@localhost"} {
		err := createOrUpdateAdmin(database, adminCredentials{
			username: "first-admin", email: typo, password: password,
		}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "email") ||
			strings.Contains(err.Error(), "typo-owner") || strings.Contains(err.Error(), password) {
			t.Fatalf("createOrUpdateAdmin(%q) error = %v", typo, err)
		}
		if countUsers() != 0 {
			t.Fatalf("createOrUpdateAdmin(%q) wrote a user", typo)
		}
	}

	// Stored in the validator's canonical form, as the own-email change stores it.
	if err := createOrUpdateAdmin(database, adminCredentials{
		username: "first-admin", email: "Owner@Example.COM", password: password,
	}, &bytes.Buffer{}); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	var email, hash string
	readStored := func() {
		if err := database.GetDB().QueryRow(
			`SELECT email, password_hash FROM users WHERE username = 'first-admin'`,
		).Scan(&email, &hash); err != nil {
			t.Fatalf("read stored admin: %v", err)
		}
	}
	readStored()
	if email != "Owner@example.com" {
		t.Fatalf("stored email = %q, want Owner@example.com", email)
	}

	// Re-running the command for the existing administrator with a typo
	// changes neither the address nor the password.
	storedHash := hash
	if err := createOrUpdateAdmin(database, adminCredentials{
		username: "first-admin", email: "typo-owner@", password: "Replacement-secret-password",
	}, &bytes.Buffer{}); err == nil {
		t.Fatal("existing administrator was updated with an invalid email")
	}
	readStored()
	if email != "Owner@example.com" || hash != storedHash || countUsers() != 1 {
		t.Fatalf("existing administrator changed: email=%q hashChanged=%v", email, hash != storedHash)
	}
}

// 19 December 2026: a user name can be changed, so an administrator's former
// name can be held by a customer or a reseller. The command line updates an
// existing account only when it is already an administrator; any other holder
// of the name is left exactly as it was, and the command says so in both
// languages and fails.
func TestCreateOrUpdateAdminNeverPromotesAnAccountThatHoldsTheName(t *testing.T) {
	database, err := openTemplatePanelDatabase(filepath.Join(t.TempDir(), "panel.sqlite"))
	if err != nil {
		t.Fatalf("open panel database: %v", err)
	}
	t.Cleanup(database.Close)
	ctx := context.Background()
	repo := repositories.NewPostgresUserRepository(database.GetDB())
	sessions := auth.NewSessionStore(database.GetDB())
	const password = "Owner-recovery-password!"

	type stored struct{ role, email, hash string }
	read := func(name string) stored {
		var row stored
		if err := database.GetDB().QueryRow(`SELECT role, email, password_hash FROM users WHERE username = ?`, name).
			Scan(&row.role, &row.email, &row.hash); err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return row
	}
	for _, role := range []string{"customer", "reseller"} {
		name := "former-admin-" + role
		holder := &core.User{Username: name, Email: role + "@example.test", PasswordHash: "kept-hash-" + role, Role: role}
		if err := repo.Create(ctx, holder); err != nil {
			t.Fatalf("create %s: %v", role, err)
		}
		token, err := sessions.Create(ctx, holder.ID)
		if err != nil {
			t.Fatalf("session for %s: %v", role, err)
		}
		before := read(name)
		var output bytes.Buffer
		err = createOrUpdateAdmin(database, adminCredentials{username: name, email: "owner@example.test", password: password}, &output)
		if err == nil {
			t.Fatalf("%s: the command changed an account that is not an administrator", role)
		}
		for _, want := range []string{"holds this user name, so nothing was changed", "rename that account in the panel first",
			"hiçbir şey değiştirilmedi", "önce o hesabın adını panelde değiştirin"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("%s: the refusal does not say %q: %v", role, want, err)
			}
		}
		wantHeld := map[string]string{"customer": "a customer account", "reseller": "a reseller account"}[role]
		if !strings.Contains(err.Error(), wantHeld) || strings.Contains(err.Error(), password) || strings.Contains(err.Error(), holder.Email) {
			t.Fatalf("%s: the refusal is wrong or names a secret: %v", role, err)
		}
		if output.Len() != 0 {
			t.Fatalf("%s: the command printed success: %q", role, output.String())
		}
		if after := read(name); after != before {
			t.Fatalf("%s: the account changed: %+v -> %+v", role, before, after)
		}
		if _, err := sessions.Validate(ctx, token); err != nil {
			t.Fatalf("%s: the account's session was ended: %v", role, err)
		}
	}

	// The administrator case still updates; a new name still creates.
	if err := createOrUpdateAdmin(database, adminCredentials{username: "owner-admin", email: "first@example.test", password: password}, &bytes.Buffer{}); err != nil {
		t.Fatalf("create admin: %v", err)
	}
	var output bytes.Buffer
	if err := createOrUpdateAdmin(database, adminCredentials{username: "owner-admin", email: "second@example.test", password: "Owner-second-password!"}, &output); err != nil {
		t.Fatalf("update admin: %v", err)
	}
	if got := read("owner-admin"); got.role != "admin" || got.email != "second@example.test" || !strings.Contains(output.String(), "Updated existing administrator") {
		t.Fatalf("administrator not updated: %+v %q", got, output.String())
	}
}
