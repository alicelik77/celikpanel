package membership

// A database that is missing, empty or somebody else's must never become this service's
// empty one: an empty database would answer "invalid" to every panel that checks in. The
// service answers 503 (panels keep their receipts and retry) and creates nothing. Then what
// a single-writer file used to give for nothing: changes that race, counted exactly.

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// emptyDatabase makes a database of its own for one test on the PostgreSQL that PGHOST,
// PGUSER and the rest name, and drops it afterwards. deploy/test-membership-go.sh starts one
// and requires it; without it these tests are skipped. options is CREATE DATABASE's.
func emptyDatabase(t *testing.T, options string) *sql.DB {
	t.Helper()
	if os.Getenv("MEMBERSHIP_TEST_POSTGRESQL") != "1" {
		t.Skip("needs a PostgreSQL of its own: deploy/test-membership-go.sh")
	}
	connect := func(name string) *sql.DB {
		config, err := pgx.ParseConfig("dbname=" + name)
		if err != nil {
			t.Fatal(err)
		}
		db, err := openDatabase(config)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	name := "membership_test_" + randomHex(8)
	admin := connect("postgres")
	if _, err := admin.Exec("CREATE DATABASE " + name + " TEMPLATE template0 " + options); err != nil {
		t.Fatal(err)
	}
	db := connect(name)
	t.Cleanup(func() {
		db.Close()
		if _, err := admin.Exec("DROP DATABASE " + name + " WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	return db
}

// testDatabase is emptyDatabase with the service's tables. It is a Turkish one: lower() there
// makes a dotless letter of "I", which must not reach the e-mail rule.
func testDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db := emptyDatabase(t, "ENCODING 'UTF8' LOCALE_PROVIDER icu ICU_LOCALE 'tr-TR' LOCALE 'C'")
	if created, err := CreateTables(db); err != nil || !created {
		t.Fatalf("tables: %v %v", created, err)
	}
	return db
}

func answer(t *testing.T, server *httptest.Server, method, action, contentType, body string) (int, string) {
	t.Helper()
	request, _ := http.NewRequest(method, server.URL+"/account/?action="+action, strings.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(raw)
}

func tableCount(t *testing.T, db *sql.DB) (n int) {
	t.Helper()
	if err := db.QueryRow("SELECT COUNT(*) FROM pg_tables WHERE schemaname='public'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

const panelRefresh = `{"license_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","server_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","activation_token":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"}`

func TestAWrongDatabaseAnswers503AndStaysAsItIs(t *testing.T) {
	_, secret, _ := ed25519.GenerateKey(rand.Reader)
	ask := func(t *testing.T, db *sql.DB) *httptest.Server {
		server := httptest.NewServer(handlerOn(t, db, secret, "http://127.0.0.1:1", func() string { return "8.8.8.8" }))
		t.Cleanup(server.Close)
		if status, body := answer(t, server, http.MethodPost, "refresh", "application/json", panelRefresh); status != 503 || body != `{"error":"service_unavailable"}` {
			t.Fatalf("a panel's refresh: %d %s (a 400 here would lock every panel)", status, body)
		}
		if status, _ := answer(t, server, http.MethodGet, "login", "", ""); status != 503 {
			t.Fatalf("the sign-in page: %d", status)
		}
		return server
	}
	t.Run("empty, then its tables are made", func(t *testing.T) {
		db := emptyDatabase(t, "")
		server := ask(t, db)
		if n := tableCount(t, db); n != 0 {
			t.Fatalf("%d tables were created by a request", n)
		}
		if created, err := CreateTables(db); err != nil || !created {
			t.Fatalf("first: %v %v", created, err)
		}
		// The running service finds them; the pages open, the panels still hear 503.
		if status, _ := answer(t, server, http.MethodGet, "login", "", ""); status != 200 {
			t.Fatalf("the sign-in page after the tables: %d", status)
		}
		if status, _ := answer(t, server, http.MethodPost, "refresh", "application/json", panelRefresh); status != 503 {
			t.Fatalf("a refresh while no licence exists: %d", status)
		}
		// Asked again, it changes nothing that is there.
		if _, err := db.Exec("INSERT INTO members(email,password,created,accepted_terms) VALUES('kept@example.test','x',1,'t')"); err != nil {
			t.Fatal(err)
		}
		if created, err := CreateTables(db); err != nil || created {
			t.Fatalf("again: %v %v", created, err)
		}
		var kept int
		if err := db.QueryRow("SELECT COUNT(*) FROM members").Scan(&kept); err != nil || kept != 1 {
			t.Fatalf("the member is gone: %d %v", kept, err)
		}
	})
	t.Run("another program's tables", func(t *testing.T) {
		db := emptyDatabase(t, "")
		if _, err := db.Exec("CREATE SCHEMA shop; CREATE TABLE shop.orders (x INTEGER)"); err != nil {
			t.Fatal(err)
		}
		ask(t, db)
		if created, err := CreateTables(db); !errors.Is(err, ErrOtherTables) || created {
			t.Fatalf("%v %v", created, err)
		}
		if n := tableCount(t, db); n != 0 {
			t.Fatalf("%d tables were left behind", n)
		}
	})
	t.Run("a later version's tables", func(t *testing.T) {
		db := testDatabase(t)
		if _, err := db.Exec("UPDATE membership_schema SET version=2"); err != nil {
			t.Fatal(err)
		}
		ask(t, db)
		if _, err := CreateTables(db); !errors.Is(err, ErrNoDatabase) {
			t.Fatal(err)
		}
	})
	t.Run("a server that does not answer", func(t *testing.T) {
		config, err := pgx.ParseConfig("host=127.0.0.1 port=1 dbname=x user=x")
		if err != nil {
			t.Fatal(err)
		}
		db, err := openDatabase(config)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		ask(t, db)
	})
}

func TestDatabaseOfAnotherMachineNeedsVerifiedTLS(t *testing.T) {
	for text, want := range map[string]error{
		"host=127.0.0.1 sslmode=disable":              nil,
		"host=localhost":                              nil,
		"host=/run/postgresql":                        nil,
		"host=db.example.test":                        ErrDatabaseInClear,
		"host=db.example.test sslmode=require":        ErrDatabaseInClear,
		"host=127.0.0.1,db.example.test":              ErrDatabaseInClear,
		"host=192.0.2.4 sslmode=disable":              ErrDatabaseInClear,
		"host=db.example.test sslmode=verify-full":    nil,
		"host=127.0.0.1.example.test sslmode=disable": ErrDatabaseInClear,
		"host=localhost.example.test sslmode=disable": ErrDatabaseInClear,
	} {
		config, err := pgx.ParseConfig(text + " dbname=x user=x")
		if err != nil {
			t.Fatal(err)
		}
		db, err := openDatabase(config)
		if !errors.Is(err, want) || (want == nil && err != nil) {
			t.Errorf("%s: %v, want %v", text, err, want)
		}
		if db != nil {
			db.Close()
		}
	}
	for _, unset := range []string{"PGDATABASE", "PGUSER"} {
		t.Setenv("PGDATABASE", "x")
		t.Setenv("PGUSER", "x")
		t.Setenv(unset, "")
		if _, err := OpenDatabase(); !errors.Is(err, ErrDatabaseSettings) {
			t.Errorf("without %s: %v", unset, err)
		}
	}
}

// atOnce runs n calls that start together and gives their results.
func atOnce(n int, call func(i int) error) []error {
	results, start := make([]error, n), make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			results[i] = call(i)
		}()
	}
	close(start)
	wg.Wait()
	return results
}

// tally counts how each call ended: "" is success.
func tally(results []error) map[string]int {
	out := map[string]int{}
	for _, err := range results {
		if err == nil {
			out[""]++
		} else {
			out[err.Error()]++
		}
	}
	return out
}

func (h *serviceHarness) member(email, password string) Member {
	h.t.Helper()
	if err := h.s.Register(email, "tr"); err != nil {
		h.t.Fatal(err)
	}
	if err := h.s.ConsumeToken(h.lastMail().Token, "verify", password, "8.8.8.8", "tr"); err != nil {
		h.t.Fatal(err)
	}
	return must(h.s.Login(email, password, "8.8.8.8"))
}

func (h *serviceHarness) count(query string, args ...any) (n int64) {
	h.t.Helper()
	if err := h.s.DB().QueryRow(query, args...).Scan(&n); err != nil {
		h.t.Fatal(err)
	}
	return n
}

func (h *serviceHarness) want(what string, results []error, want map[string]int) {
	h.t.Helper()
	if got := tally(results); fmt.Sprint(got) != fmt.Sprint(want) {
		h.t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// Requests at the same moment, on several connections: each decision is made once.
func TestChangesThatRace(t *testing.T) {
	h := newHarness(t)
	const n = 12
	password := "racing-password-1234"

	// Registration: one account whatever the letters' case, and exactly one usable link.
	h.want("the same address registered at once", atOnce(3, func(i int) error {
		return h.s.Register([]string{"Ilk@Example.com", "ilk@example.com", "ILK@EXAMPLE.COM"}[i], "tr")
	}), map[string]int{"": 3})
	if got := h.count("SELECT COUNT(*) FROM members"); got != 1 {
		t.Fatalf("%d accounts for one address", got)
	}
	if got := h.count("SELECT COUNT(*) FROM mail_outbox"); got != 1 {
		t.Fatalf("%d mails are owed for one address", got)
	}
	if err := h.s.ConsumeToken(h.lastMail().Token, "verify", password, "8.8.8.8", "tr"); err != nil || len(h.mail) != 1 {
		t.Fatalf("%v after %d mails", err, len(h.mail))
	}
	m := must(h.s.Login("ilk@example.com", password, "8.8.8.8"))

	// One link used by several requests changes the password once.
	h.now += 3601 // three mails an hour to one address
	if err := h.s.RequestToken("ilk@example.com", "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	token := h.lastMail().Token
	h.want("one reset link used at once", atOnce(4, func(i int) error {
		return h.s.ConsumeToken(token, "reset", fmt.Sprintf("new-password-of-%d-12", i), "8.8.8.8", "tr")
	}), map[string]int{"": 1, "invalid_token": 3})
	if got := h.count("SELECT epoch FROM members WHERE id=$1", m.ID); got != m.Epoch+1 {
		t.Fatalf("epoch %d, want %d", got, m.Epoch+1)
	}
	if err := h.s.RequestToken("ilk@example.com", "reset", "tr"); err != nil {
		t.Fatal(err)
	}
	if err := h.s.ConsumeToken(h.lastMail().Token, "reset", password, "8.8.8.8", "tr"); err != nil {
		t.Fatal(err)
	}

	// The one-server rule: many servers with one key, one wins.
	l := must(h.s.Issue(m.ID))
	h.want("one key on many servers", atOnce(n, func(i int) error {
		_, err := h.s.Activate(l.Key, fmt.Sprintf("%064x", i+1), "race.example.com", fmt.Sprintf("8.8.8.%d", i+1))
		return err
	}), map[string]int{"": 1, "license_in_use": n - 1})
	if got := h.count("SELECT COUNT(*) FROM events WHERE license_id=$1 AND kind='activated'", l.ID); got != 1 {
		t.Fatalf("%d activations are recorded", got)
	}

	// The same address with new server ids (reinstalls): every one is taken in turn, each
	// raises the generation, and only the last one's token still works.
	r := must(h.s.Issue(m.ID))
	var mu sync.Mutex
	tokens := map[string]string{}
	h.want("reinstalls at one address", atOnce(n, func(i int) error {
		server := fmt.Sprintf("%064x", i+1)
		e, err := h.s.Activate(r.Key, server, "race.example.com", "9.9.9.9")
		mu.Lock()
		tokens[server] = e.ActivationToken
		mu.Unlock()
		return err
	}), map[string]int{"": n})
	if got := h.count("SELECT generation FROM licenses WHERE id=$1", r.ID); got != n {
		t.Fatalf("generation %d after %d servers", got, n)
	}
	works := []error{}
	for server, token := range tokens {
		_, err := h.s.Refresh(r.ID, server, token, "9.9.9.9")
		works = append(works, err)
	}
	h.want("the tokens afterwards", works, map[string]int{"": 1, "invalid_activation": n - 1})

	// Release against refresh and activation: whatever the order, the row never keeps a
	// server whose token was ended, and a renewal is granted once.
	h.want("a renewal pressed at once", func() []error {
		h.exec("UPDATE licenses SET expires=$1 WHERE id=$2", h.now+86400, l.ID)
		return atOnce(4, func(int) error { return h.s.Renew(m.ID, l.ID, password) })
	}(), map[string]int{"": 1, "renewal_not_due": 3})
	h.want("a removal pressed at once", atOnce(4, func(int) error { return h.s.Remove(m.ID, r.ID, password) }),
		map[string]int{"": 1, "license_not_found": 3})

	// The limits count every request, also the ones of the same moment.
	h.want("a limit of 20 with 60 requests at once", atOnce(60, func(int) error { return h.s.Limit("burst", 20, 60) }),
		map[string]int{"": 20, "rate_limited": 40})
	h.now += 61
	h.want("the next window", atOnce(30, func(int) error { return h.s.Limit("burst", 20, 60) }), map[string]int{"": 20, "rate_limited": 10})
	issued := h.count("SELECT COUNT(*) FROM licenses")
	h.want("ten licences a day", atOnce(20, func(int) error { _, err := h.s.Issue(m.ID); return err }),
		map[string]int{"": 8, "rate_limited": 12})
	if got := h.count("SELECT COUNT(*) FROM licenses"); got != issued+8 {
		t.Fatalf("%d licences were made", got-issued)
	}
}

// A change that waits longer than its limit for another one is refused as "unavailable",
// and a failed change leaves nothing of itself.
func TestAWaitingChangeGivesUpAndAFailedOneLeavesNothing(t *testing.T) {
	h := newHarness(t)
	m := h.member("waiting@example.com", "waiting-password-1234")
	tx, err := h.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("SELECT pg_advisory_xact_lock($1)", int64(writeLock)); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	_, err = h.s.Issue(m.ID)
	var problem Problem
	if took := time.Since(started); err == nil || errors.As(err, &problem) || took < 4*time.Second || took > 9*time.Second {
		t.Fatalf("a change behind a held lock: %v after %v", err, took)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("stop")
	if err := h.s.atomic(func(ctx context.Context, tx *sql.Tx) error {
		if _, err := h.s.insertForTest(ctx, tx, m.ID); err != nil {
			return err
		}
		return failed
	}); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if got := h.count("SELECT COUNT(*) FROM licenses") + h.count("SELECT COUNT(*) FROM events"); got != 0 {
		t.Fatalf("%d rows of undone changes", got)
	}
	must(h.s.Issue(m.ID)) // the lock is free again
}

func (s *Service) insertForTest(ctx context.Context, tx *sql.Tx, member int64) (sql.Result, error) {
	return tx.ExecContext(ctx, "INSERT INTO licenses(id,member_id,key_hash,key_suffix,created,expires) VALUES($1,$2,$3,'x',1,2)",
		randomHex(16), member, randomHex(32))
}

// The tables refuse what the program must never write.
func TestTheTablesRefuseWhatMustNeverBe(t *testing.T) {
	h := newHarness(t)
	m := h.member("rules@example.com", "rules-password-12345")
	l := must(h.s.Issue(m.ID))
	for what, statement := range map[string]string{
		"a second account with other letters": "INSERT INTO members(email,password,created,accepted_terms) VALUES('RULES@example.com','x',1,'t')",
		"a licence of nobody":                 "UPDATE licenses SET member_id=999",
		"a second licence with the same key":  "INSERT INTO licenses(id,member_id,key_hash,key_suffix,created,expires) SELECT '" + strings.Repeat("d", 32) + "',member_id,key_hash,'x',1,2 FROM licenses",
		"a server on an unused licence":       "UPDATE licenses SET server_id='" + strings.Repeat("a", 64) + "'",
		"a removed licence with its key":      "UPDATE licenses SET removed=1",
		"deleting a licence":                  "DELETE FROM licenses WHERE id='" + l.ID + "'",
	} {
		if _, err := h.s.DB().Exec(statement); err == nil {
			t.Errorf("%s was accepted", what)
		}
	}
}

// Text that is no id or name never becomes a database error.
func TestOddTextIsARefusalNotAnError(t *testing.T) {
	h := newHarness(t)
	m := h.member("odd@example.com", "odd-password-123456")
	for _, id := range []string{"", "\x00", "a\x00b", "\xff\xfe", "'; DROP TABLE licenses; --", strings.Repeat("A", 32), strings.Repeat("a", 4000)} {
		if _, err := h.s.Reveal(m.ID, id, "odd-password-123456"); !errors.Is(err, ErrLicenseNotFound) {
			t.Errorf("reveal %q: %v", id, err)
		}
		if _, err := h.s.Refresh(id, id, id, "8.8.8.8"); !errors.Is(err, ErrInvalidActivation) {
			t.Errorf("refresh %q: %v", id, err)
		}
		if _, err := h.s.Activate(id, id, id, "8.8.8.8"); !errors.Is(err, ErrInvalidActivation) {
			t.Errorf("activate %q: %v", id, err)
		}
		if _, err := h.s.Login(id, id, "8.8.8.8"); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("sign in %q: %v", id, err)
		}
	}
}
