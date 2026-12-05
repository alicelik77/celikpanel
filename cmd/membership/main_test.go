package main

// The entry points as a web server and the owner run them: the test binary re-executes
// itself as the membership program (CELIKPANEL_MEMBERSHIP_RUN_MAIN), so CGI gets its
// request from the environment and standard input exactly as under a web server. Keys
// are throwaway keys made here.

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/membership"
)

func TestMain(m *testing.M) {
	if os.Getenv("CELIKPANEL_MEMBERSHIP_RUN_MAIN") == "1" {
		os.Args = append([]string{"membership"}, strings.Fields(os.Getenv("CELIKPANEL_MEMBERSHIP_ARGS"))...)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type fixture struct {
	dir    string
	public ed25519.PublicKey
	secret ed25519.PrivateKey
	key    string
}

// newFixture writes a private directory with a throwaway key and one verified member
// with one licence.
func newFixture(t *testing.T, origin string) fixture {
	t.Helper()
	public, secret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{dir: t.TempDir(), public: public, secret: secret}
	for _, p := range []string{filepath.Join(f.dir, "sessions"), filepath.Join(f.dir, "mail")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	config, _ := json.Marshal(map[string]string{"origin": origin, "sender": "noreply@celikpanel.net",
		"signing_key": base64.StdEncoding.EncodeToString(secret)})
	if err := os.WriteFile(filepath.Join(f.dir, "config.json"), config, 0o600); err != nil {
		t.Fatal(err)
	}
	var token string
	s, err := membership.Open(filepath.Join(f.dir, "members.sqlite"), secret, func(_, _, tk string) error { token = tk; return nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Register("owner@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := s.ConsumeToken(token, "verify", "entry-point-password-123"); err != nil {
		t.Fatal(err)
	}
	m, err := s.Login("owner@example.com", "entry-point-password-123")
	if err != nil {
		t.Fatal(err)
	}
	issued, err := s.Issue(m.ID)
	if err != nil {
		t.Fatal(err)
	}
	f.key = issued.Key
	if _, err := s.Activate(issued.Key, strings.Repeat("a", 64), "bound.example.com", "8.8.8.8"); err != nil {
		t.Fatal(err)
	}
	return f
}

func run(t *testing.T, env []string, args string, stdin []byte) (int, string, string) {
	t.Helper()
	command := exec.Command(os.Args[0], "-test.run=^$")
	command.Env = append([]string{"CELIKPANEL_MEMBERSHIP_RUN_MAIN=1", "CELIKPANEL_MEMBERSHIP_ARGS=" + args, "PATH=" + os.Getenv("PATH")}, env...)
	command.Stdin = bytes.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, stdout.String(), stderr.String()
}

func cgiEnv(f fixture, method, query, remote string, body []byte) []string {
	return []string{
		"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir, "GATEWAY_INTERFACE=CGI/1.1", "SERVER_PROTOCOL=HTTP/1.1",
		"REQUEST_METHOD=" + method, "QUERY_STRING=" + query, "REQUEST_URI=/account/?" + query, "SCRIPT_NAME=/account/",
		"SERVER_NAME=account.example", "SERVER_PORT=443", "HTTPS=on", "REMOTE_ADDR=" + remote, "REMOTE_PORT=40000",
		"CONTENT_TYPE=application/json", "CONTENT_LENGTH=" + strconv.Itoa(len(body)),
	}
}

func parseCGI(t *testing.T, out string) (int, string) {
	t.Helper()
	reader := bufio.NewReader(strings.NewReader(out))
	status := 200
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("no CGI header end in %q", out)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if value, ok := strings.CutPrefix(line, "Status: "); ok {
			status, _ = strconv.Atoi(strings.Fields(value)[0])
		}
	}
	body, _ := io.ReadAll(reader)
	return status, string(body)
}

func TestCGIActivationUsesTheWebServersAddress(t *testing.T) {
	f := newFixture(t, "https://account.example")
	testKey := "CELIKPANEL_MEMBERSHIP_TEST_SIGNING_PUBLIC_KEY=" + hex.EncodeToString(f.public)
	body := []byte(`{"key":"` + f.key + `","server_id":"` + strings.Repeat("a", 64) + `","hostname":"bound.example.com"}`)

	_, out, _ := run(t, append(cgiEnv(f, http.MethodPost, "action=activate", "8.8.8.8", body), testKey), "", body)
	status, answer := parseCGI(t, out)
	if status != 200 || !strings.Contains(answer, `"activation_token"`) {
		t.Fatalf("activation from the bound address: %d %s", status, answer)
	}
	_, out, _ = run(t, append(cgiEnv(f, http.MethodPost, "action=activate", "10.0.0.1", body), testKey), "", body)
	if status, answer = parseCGI(t, out); status != 400 || answer != `{"error":"invalid_server_ip"}` {
		t.Fatalf("a private REMOTE_ADDR: %d %s", status, answer)
	}
	_, out, _ = run(t, append(cgiEnv(f, http.MethodPost, "action=activate", "9.9.9.9", body), testKey), "", body)
	if status, answer = parseCGI(t, out); status != 400 || answer != `{"error":"license_in_use"}` {
		t.Fatalf("another address: %d %s", status, answer)
	}
}

func TestCGIIgnoresTheCommandLineAndRefusesAnUnpinnedKey(t *testing.T) {
	f := newFixture(t, "https://account.example")
	body := []byte(`{}`)
	// A web server passes an isindex query ("?-test-signing-public-key+<hex>") as argv. The
	// program must not read it: without the environment variable the key stays refused.
	hostile := "-test-signing-public-key " + hex.EncodeToString(f.public)
	_, out, stderr := run(t, cgiEnv(f, http.MethodPost, "action=activate", "8.8.8.8", body), hostile, body)
	status, answer := parseCGI(t, out)
	if status != 503 || answer != `{"error":"service_unavailable"}` {
		t.Fatalf("an unpinned key under CGI: %d %s %s", status, answer, stderr)
	}
	if strings.Contains(stderr, f.key) || strings.Contains(stderr, base64.StdEncoding.EncodeToString(f.secret)) {
		t.Fatal("the log carries a secret")
	}
	// Naming the production key as a "test" key is refused outright.
	production := "CELIKPANEL_MEMBERSHIP_TEST_SIGNING_PUBLIC_KEY=" + hex.EncodeToString(membership.ProductionPublicKey())
	if code, _, _ := run(t, append(cgiEnv(f, http.MethodPost, "action=activate", "8.8.8.8", body), production), "", body); code == 0 {
		t.Fatal("the production key was accepted as a test key")
	}
}

// Review finding 1: the private directory is named explicitly and a missing database
// is never created: CGI answers 503 (panels keep their receipts), serve refuses to
// start.
func TestNoDatabaseIsNeverCreated(t *testing.T) {
	f := newFixture(t, "https://account.example")
	testKey := "CELIKPANEL_MEMBERSHIP_TEST_SIGNING_PUBLIC_KEY=" + hex.EncodeToString(f.public)
	if err := os.Remove(filepath.Join(f.dir, "members.sqlite")); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		_ = os.Remove(filepath.Join(f.dir, "members.sqlite"+suffix))
	}
	body := []byte(`{"key":"` + f.key + `","server_id":"` + strings.Repeat("a", 64) + `","hostname":"bound.example.com"}`)
	_, out, _ := run(t, append(cgiEnv(f, http.MethodPost, "action=activate", "8.8.8.8", body), testKey), "", body)
	if status, answer := parseCGI(t, out); status != 503 || answer != `{"error":"service_unavailable"}` {
		t.Fatalf("CGI without the database: %d %s", status, answer)
	}
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	if code, _, stderr := run(t, env, "serve -listen 127.0.0.1:0 -test-signing-public-key "+hex.EncodeToString(f.public), nil); code != 1 ||
		!strings.Contains(stderr, "nothing was created") {
		t.Fatalf("serve without the database: %d %s", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(f.dir, "members.sqlite")); !os.IsNotExist(err) {
		t.Fatal("a database file was created")
	}
	// No private directory named: CGI answers 503, the other commands refuse; nothing
	// is guessed from the program's own location.
	noDir := cgiEnv(f, http.MethodPost, "action=activate", "8.8.8.8", body)[1:]
	_, out, _ = run(t, append(noDir, testKey), "", body)
	if status, answer := parseCGI(t, out); status != 503 || answer != `{"error":"service_unavailable"}` {
		t.Fatalf("CGI without a private directory: %d %s", status, answer)
	}
	for _, args := range []string{"public-key", "check-db", "serve -listen 127.0.0.1:0"} {
		if code, _, stderr := run(t, []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=relative/dir"}, args, nil); code == 0 ||
			!strings.Contains(stderr, "CELIKPANEL_MEMBERSHIP_PRIVATE") {
			t.Fatalf("%s with a relative directory: %d %s", args, code, stderr)
		}
	}
}

func TestServeRefusesBeforeListening(t *testing.T) {
	f := newFixture(t, "http://127.0.0.1:8379")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	if code, _, stderr := run(t, env, "serve -listen 127.0.0.1:0", nil); code != 1 || !strings.Contains(stderr, "pinned production key") {
		t.Fatalf("serve with an unpinned key: %d %s", code, stderr)
	}
	if code, _, _ := run(t, env, "serve -listen 0.0.0.0:8379 -test-signing-public-key "+hex.EncodeToString(f.public), nil); code != 2 {
		t.Fatalf("serve on a public address: %d", code)
	}
	if code, _, _ := run(t, env, "serve -test-signing-public-key "+hex.EncodeToString(membership.ProductionPublicKey()), nil); code != 2 {
		t.Fatalf("the production key named as a test key: %d", code)
	}
}

func TestPublicKeyAndReadOnlyCheckDB(t *testing.T) {
	f := newFixture(t, "https://account.example")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	code, out, _ := run(t, env, "public-key", nil)
	if code != 1 || strings.TrimSpace(out) != "license_public_key="+hex.EncodeToString(f.public) {
		t.Fatalf("public-key of an unpinned key: %d %q", code, out)
	}
	if code, _, _ = run(t, env, "public-key -test-signing-public-key "+hex.EncodeToString(f.public), nil); code != 0 {
		t.Fatalf("public-key of the named test key: %d", code)
	}
	if code, _, _ = run(t, env, "check-db", nil); code != 1 {
		t.Fatalf("check-db with an unpinned key must refuse: %d", code)
	}
	digest := func() string {
		h := sha256.New()
		for _, name := range []string{"members.sqlite", "members.sqlite-wal"} {
			raw, _ := os.ReadFile(filepath.Join(f.dir, name))
			h.Write(raw)
		}
		return hex.EncodeToString(h.Sum(nil))
	}
	before := digest()
	code, out, stderr := run(t, env, "check-db -test-signing-public-key "+hex.EncodeToString(f.public), nil)
	if code != 0 || !strings.Contains(out, "result: every live licence can be served") || !strings.Contains(out, "receipts made and verified with the configured key: 1 of 1") ||
		!strings.Contains(out, "to compare two copies: events ") || !strings.Contains(out, "database-behind check: on (the default)") {
		t.Fatalf("check-db: %d\n%s\n%s", code, out, stderr)
	}
	if digest() != before {
		t.Fatal("check-db changed the database")
	}
	if strings.Contains(out, "owner@example.com") || strings.Contains(out, f.key) || strings.Contains(out, "8.8.8.8") {
		t.Fatalf("check-db printed a value: %s", out)
	}
	// Third look at #361, 2: the private configuration's database_is_authority is shown.
	raw, err := os.ReadFile(filepath.Join(f.dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	authority := strings.TrimSuffix(strings.TrimSpace(string(raw)), "}") + `,"database_is_authority":true}`
	if err := os.WriteFile(filepath.Join(f.dir, "config.json"), []byte(authority), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out, _ = run(t, env, "check-db -test-signing-public-key "+hex.EncodeToString(f.public), nil); code != 0 ||
		!strings.Contains(out, "database-behind check: OFF (database_is_authority is set)") {
		t.Fatalf("check-db with database_is_authority: %d\n%s", code, out)
	}
	// A stored key that no longer decrypts (another signing key) is reported, by count only.
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	config, _ := json.Marshal(map[string]string{"origin": "https://account.example", "signing_key": base64.StdEncoding.EncodeToString(other)})
	if err := os.WriteFile(filepath.Join(f.dir, "config.json"), config, 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = run(t, env, "check-db -test-signing-public-key "+hex.EncodeToString(other.Public().(ed25519.PublicKey)), nil)
	if code != 1 || !strings.Contains(out, "1 × a stored key does not decrypt to its hash") || !strings.Contains(out, "NOT every live licence") {
		t.Fatalf("check-db with the wrong key: %d\n%s", code, out)
	}
}

// S2: the store is created only by its explicit command, which names the operator.
func TestMigrateStoreCommand(t *testing.T) {
	f := newFixture(t, "https://account.example")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	key := "-test-signing-public-key " + hex.EncodeToString(f.public)
	if code, _, _ := run(t, env, "migrate-store "+key, nil); code != 2 {
		t.Fatalf("without an operator: %d", code)
	}
	if code, _, _ := run(t, env, "migrate-store -operator test", nil); code != 1 {
		t.Fatalf("an unpinned key must refuse: %d", code)
	}
	for i := 0; i < 2; i++ {
		code, out, stderr := run(t, env, "migrate-store -operator test "+key, nil)
		if code != 0 || !strings.Contains(out, "store version 3 is ready") {
			t.Fatalf("migrate-store: %d\n%s\n%s", code, out, stderr)
		}
	}
	if code, out, _ := run(t, env, "check-db "+key, nil); code != 0 || !strings.Contains(out, "result: every live licence can be served") ||
		!strings.Contains(out, "store: version 3; orders 0") || !strings.Contains(out, "charging: off (the default)") || !strings.Contains(out, "payment provider: none set") {
		t.Fatalf("check-db after the store: %d\n%s", code, out)
	}
	// Charging in test mode with the provider's keys: check-db says "set", never a value.
	raw, err := os.ReadFile(filepath.Join(f.dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	secret, signing := "sk_test_"+strings.Repeat("q", 24), "whsec_"+strings.Repeat("r", 24)
	withPayment := strings.TrimSuffix(strings.TrimSpace(string(raw)), "}") + `,"charging":"test","payment":{"provider":"stripe","mode":"test","secret_key":"` +
		secret + `","webhook_secret":"` + signing + `"}}`
	if err := os.WriteFile(filepath.Join(f.dir, "config.json"), []byte(withPayment), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, stderr := run(t, env, "check-db "+key, nil)
	if code != 0 || !strings.Contains(out, "charging: test") || !strings.Contains(out, "payment provider: stripe, keys set") ||
		strings.Contains(out+stderr, secret) || strings.Contains(out+stderr, signing) {
		t.Fatalf("check-db with charging: %d\n%s\n%s", code, out, stderr)
	}
	// Reconciliation with nothing open asks nobody.
	if code, out, stderr := run(t, env, "reconcile -operator test "+key, nil); code != 0 || !strings.Contains(out, "confirmed 0, paid 0") || strings.Contains(out+stderr, secret) {
		t.Fatalf("reconcile: %d\n%s\n%s", code, out, stderr)
	}
}

// S2: the operator's store commands. Acts need the operator's name and a reason; each is in
// the audit log. The exceptional refund is not run here (it would ask the provider); its path
// is tested in internal/membership against a fake provider.
func TestOperatorCommands(t *testing.T) {
	f := newFixture(t, "https://account.example")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	key := " -test-signing-public-key " + hex.EncodeToString(f.public)
	if code, _, _ := run(t, env, "orders"+key, nil); code != 1 {
		t.Fatalf("before the store: %d", code)
	}
	if code, _, _ := run(t, env, "migrate-store -operator test"+key, nil); code != 0 {
		t.Fatal("migrate-store")
	}
	for _, args := range []string{"test-account -email owner@example.com -on", "price -operator test -amount 129.00", "extend -operator test -licence x -days 3", "refund -operator test -order x"} {
		if code, _, _ := run(t, env, args+key, nil); code != 2 {
			t.Fatalf("%s without an operator or a reason: %d", args, code)
		}
	}
	if code, out, stderr := run(t, env, "test-account -operator test -email owner@example.com -on -reason trying"+key, nil); code != 0 || !strings.Contains(out, "test account true") {
		t.Fatalf("test-account: %d %s %s", code, out, stderr)
	}
	if code, out, stderr := run(t, env, "price -operator test -amount 129.00 -from 2030-01-01 -reason later"+key, nil); code != 0 || !strings.Contains(out, "price 129.00 USD from 2030-01-01") {
		t.Fatalf("price: %d %s %s", code, out, stderr)
	}
	s, err := membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	member, _ := s.MemberIDByEmail("owner@example.com")
	licences, _ := s.Licenses(member)
	before := licences[0].Expires.Int64
	s.Close()
	if code, out, stderr := run(t, env, "extend -operator test -licence "+licences[0].ID+" -days 10 -reason gift"+key, nil); code != 0 || !strings.Contains(out, "extended by 10 days") {
		t.Fatalf("extend: %d %s %s", code, out, stderr)
	}
	s, err = membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	licences, _ = s.Licenses(member)
	if licences[0].Expires.Int64 != before+10*86400 {
		t.Fatalf("the extension: %d -> %d", before, licences[0].Expires.Int64)
	}
	if test, _ := s.IsTestAccount(member); !test {
		t.Fatal("the test-account flag")
	}
	lines, _ := s.Audit("")
	acts := map[string]string{}
	for _, l := range lines {
		acts[l.Action] = l.Actor + " " + l.Why
	}
	for _, want := range []string{"test_account", "price_set", "extended_by_hand"} {
		if !strings.HasPrefix(acts[want], "operator:test ") {
			t.Fatalf("%s is not in the log with the operator: %v", want, acts)
		}
	}
	if code, out, _ := run(t, env, "orders -pending"+key, nil); code != 0 || out != "" {
		t.Fatalf("orders: %d %q", code, out)
	}
	if code, _, _ := run(t, env, "order -id CPCnothing"+key, nil); code != 1 {
		t.Fatalf("an unknown order: %d", code)
	}
}

// Fix round after the first test-mode trial, 8: a refused refund says only that it was refused
// and why (the trial, step 15: the second `membership refund` printed "refund attempt 0:  ();
// order refunded" before its refusal). Nothing reaches a provider: the store refuses first.
func TestARefusedRefundSaysOnlyWhatIsTrue(t *testing.T) {
	f := newFixture(t, "https://account.example")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	key := " -test-signing-public-key " + hex.EncodeToString(f.public)
	if code, _, _ := run(t, env, "migrate-store -operator test"+key, nil); code != 0 {
		t.Fatal("migrate-store")
	}
	raw, err := os.ReadFile(filepath.Join(f.dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	withPayment := strings.TrimSuffix(strings.TrimSpace(string(raw)), "}") + `,"charging":"test","payment":{"provider":"stripe","mode":"test","secret_key":"sk_test_` +
		strings.Repeat("q", 24) + `","webhook_secret":"whsec_` + strings.Repeat("r", 24) + `"}}`
	if err := os.WriteFile(filepath.Join(f.dir, "config.json"), []byte(withPayment), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	member, _ := s.MemberIDByEmail("owner@example.com")
	licences, _ := s.Licenses(member)
	order := "CPC" + licences[0].ID + "abcdefabcdef"
	now := time.Now().Unix()
	if _, err := s.DB().Exec("INSERT INTO store_orders(id,member_id,license_id,kind,amount_minor,currency,live,state,provider,provider_ref,created,expires,updated) VALUES(?,?,?,?,?,?,0,'refunded','stripe','cs_test_x',?,?,?)",
		order, member, licences[0].ID, "first_year", 9900, "USD", now, now+3600, now); err != nil {
		t.Fatal(err)
	}
	// Second fix round after the review, 7: paid orders whose earlier refund attempt ended with a
	// final answer from the provider (disputed; partly refunded).
	finals := map[string]string{}
	for i, outcome := range []string{"disputed", "partly refunded"} {
		paidOrder := "CPC" + licences[0].ID + "abcdefabcde" + strconv.Itoa(i)
		if _, err := s.DB().Exec("INSERT INTO store_orders(id,member_id,license_id,kind,amount_minor,currency,live,state,provider,provider_ref,created,expires,updated) VALUES(?,?,?,?,?,?,0,'paid','stripe','cs_test_p',?,?,?)",
			paidOrder, member, licences[0].ID, "first_year", 9900, "USD", now, now+3600, now); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DB().Exec("INSERT INTO store_refunds(order_id,attempt,state,outcome,requested_by,reason,created,updated) VALUES(?,0,'final',?,'operator:test','exceptional',?,?)",
			paidOrder, outcome, now, now); err != nil {
			t.Fatal(err)
		}
		finals[paidOrder] = outcome
	}
	// Third fix round after the review, 7d: an order that could not be granted (mismatch) whose
	// money arrived and is recorded.
	unmatched := "CPC" + licences[0].ID + "abcdefabcdf9"
	if _, err := s.DB().Exec("INSERT INTO store_orders(id,member_id,license_id,kind,amount_minor,currency,live,state,provider,provider_ref,created,expires,updated) VALUES(?,?,?,?,?,?,0,'mismatch','stripe','cs_test_m',?,?,?)",
		unmatched, member, licences[0].ID, "first_year", 9900, "USD", now, now+3600, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB().Exec("INSERT INTO store_payments(provider,payment_id,order_id,outcome,paid_minor,refunded_minor,currency,live,disputed,confirmed,updated) VALUES('stripe','pi_m',?,'paid',9900,0,'USD',0,0,?,?)",
		unmatched, now, now); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if code, out, stderr := run(t, env, "refund -operator test -order "+unmatched+" -reason again"+key, nil); code != 1 || out != "" ||
		// (Fourth fix round, 4a: this account is not flagged for test purchases, so a grant of its
		// test-mode payment cannot work and is not named; TestARefusedRefundNamesGrantOnlyWhenItCanWork.)
		!strings.Contains(stderr, "refund_not_possible: order "+unmatched+" could not be granted (not matched), but its payment arrived at the provider; membership refund works only for a paid order: refund it in the provider's Dashboard, which settles the order; nothing was sent") ||
		strings.Contains(stderr, "has no refund to make") {
		t.Fatalf("a mismatch order whose money arrived: %d\nstdout %q\nstderr %q", code, out, stderr)
	}
	code, out, stderr := run(t, env, "refund -operator test -order "+order+" -reason again"+key, nil)
	if code != 1 || out != "" || !strings.Contains(stderr, "refund_not_possible: order "+order+" is refunded and has no refund to make; nothing was sent") {
		t.Fatalf("a refused refund: %d\nstdout %q\nstderr %q", code, out, stderr)
	}
	for paidOrder, outcome := range finals {
		code, out, stderr := run(t, env, "refund -operator test -order "+paidOrder+" -reason again"+key, nil)
		want := "refund_not_possible: order " + paidOrder + " is paid; its refund attempt 0 got a final answer from the provider (" + outcome + "); nothing was sent"
		if code != 1 || out != "" || !strings.Contains(stderr, want) || strings.Contains(stderr, "has no refund to make") {
			t.Fatalf("a paid order refused after a final answer (%s): %d\nstdout %q\nstderr %q", outcome, code, out, stderr)
		}
	}
}

// S2 review, 9: the move procedure's way back asks check-db -for-php, which refuses a file the
// store has used (the PHP service does not read its "revoked" mark).
func TestCheckDBForPHP(t *testing.T) {
	f := newFixture(t, "https://account.example")
	env := []string{"CELIKPANEL_MEMBERSHIP_PRIVATE=" + f.dir}
	key := " -test-signing-public-key " + hex.EncodeToString(f.public)
	if code, _, _ := run(t, env, "migrate-store -operator test"+key, nil); code != 0 {
		t.Fatal("migrate-store")
	}
	if code, out, _ := run(t, env, "check-db -for-php"+key, nil); code != 0 {
		t.Fatalf("a store without orders: %d\n%s", code, out)
	}
	s, err := membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	member, _ := s.MemberIDByEmail("owner@example.com")
	licences, _ := s.Licenses(member)
	if err := s.SetTestAccount("operator:test", "test", member, true); err != nil {
		t.Fatal(err)
	}
	s.Close()
	// A licence issued to be paid for, and no order yet: the PHP service's free renewal would
	// give it a year, so PHP must not serve this file either.
	later := time.Now().Unix() + 60
	s, err = membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, func() int64 { return later })
	if err != nil {
		t.Fatal(err)
	}
	if issued, _, err := s.IssueCharged(member, membership.ChargingTest); err != nil || issued.ID == "" {
		t.Fatalf("issue: %q %v", issued.ID, err)
	}
	s.Close()
	if code, out, _ := run(t, env, "check-db -for-php"+key, nil); code != 1 || !strings.Contains(out, "the PHP service must not serve this file") {
		t.Fatalf("a store that issued a licence to be paid for, for PHP: %d\n%s", code, out)
	}
	s, err = membership.OpenExisting(filepath.Join(f.dir, "members.sqlite"), f.secret, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateOrder(member, licences[0].ID, membership.ChargingTest); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if code, out, _ := run(t, env, "check-db -for-php"+key, nil); code != 1 || !strings.Contains(out, "the PHP service must not serve this file") {
		t.Fatalf("a store with an order, for PHP: %d\n%s", code, out)
	}
	if code, _, _ := run(t, env, "check-db"+key, nil); code != 0 {
		t.Fatalf("the same file for the Go service: %d", code)
	}
}
