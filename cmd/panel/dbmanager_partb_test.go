package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S2b, part B (11 December 2026): the target function, the 1925 pass
// route, the registration and the control client (dbmanager_target.go,
// dbmanager_control.go). Test values only: the database password below is an
// obviously fake value, and no test prints a body that carries it.

const (
	dbmTDomain      = 9831 // subscription 9822 (customer 9723, reseller 9722)
	dbmTResDomain   = 9832 // subscription 9821 (reseller 9722)
	dbmTMaria       = 9861 // cust_shop on the local MariaDB, first user cust_maria
	dbmTPG          = 9862 // cust_pg_db on the local PostgreSQL 16/main
	dbmTResDB       = 9863 // the reseller's own database
	dbmTFar         = 9864 // a database on a host that is not this server
	dbmTBlog        = 9865 // a second database cust_maria holds a grant on
	dbmTNoPass      = 9866 // its first user has no stored password
	dbmTCrossUser   = 9867 // its first grant names another subscription's user
	dbmTCrossServer = 9868 // its server row is another subscription's
	dbmTCrossGrant  = 9869 // its first grant names a user of another server
	dbmTCrossDomain = 9870 // its domain is another subscription's
	dbmTMariaUser   = 9851
	dbmTPGUser      = 9852
	dbmTReseller2   = 9726
	// dbmTestPassword is a fake value with characters JSON must escape.
	dbmTestPassword = "fake-db-pass \"quoted\" back\\slash Ω"
)

func seedDBMTargets(t *testing.T, f *dbmFixture) {
	t.Helper()
	db := f.panel.db.GetDB()
	var maria, pg int
	if err := db.QueryRow(`SELECT id FROM database_server_types WHERE name = 'mariadb'`).Scan(&maria); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM database_server_types WHERE name = 'postgresql'`).Scan(&pg); err != nil {
		t.Fatal(err)
	}
	sealed, err := f.panel.secrets.Encrypt(dbmTestPassword)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO users (id, username, password_hash, email, role, parent_id, status)
			VALUES (9726, 'door-reseller2', 'x', 'door-reseller2@example.test', 'reseller', NULL, 'active')`, nil},
		{`INSERT INTO domains (id, subscription_id, name, status) VALUES
			(9831, 9822, 'shop.example.test', 'active'), (9832, 9821, 'reseller.example.test', 'active')`, nil},
		{`INSERT INTO database_servers (id, subscription_id, type_id, name, host, port, cluster) VALUES
			(9841, 9822, ?, 'maria', 'localhost', 3306, NULL),
			(9842, 9822, ?, 'pg', '127.0.0.1', 5432, '16/main'),
			(9843, 9821, ?, 'res-maria', 'localhost', 3306, NULL),
			(9844, 9822, ?, 'far', 'db.example.test', 3306, NULL)`, []any{maria, pg, maria, maria}},
		{`INSERT INTO database_users (id, server_id, subscription_id, username, password) VALUES
			(9851, 9841, 9822, 'cust_maria', ?),
			(9852, 9842, 9822, 'cust_pg', ?),
			(9853, 9843, 9821, 'res_maria', ?),
			(9854, 9844, 9822, 'far_user', ?),
			(9855, 9841, 9822, 'cust_nopass', ''),
			(9856, 9843, 9822, 'cross_srv', ?)`, []any{sealed, sealed, sealed, sealed, sealed}},
		{`INSERT INTO databases_v2 (id, server_id, subscription_id, domain_id, name) VALUES
			(9861, 9841, 9822, 9831, 'cust_shop'),
			(9862, 9842, 9822, 9831, 'cust_pg_db'),
			(9863, 9843, 9821, 9832, 'res_db'),
			(9864, 9844, 9822, 9831, 'far_db'),
			(9865, 9841, 9822, 9831, 'cust_blog'),
			(9866, 9841, 9822, 9831, 'cust_nopass_db'),
			(9867, 9841, 9822, 9831, 'cross_user_db'),
			(9868, 9843, 9822, 9831, 'cross_srv_db'),
			(9869, 9841, 9822, 9831, 'cross_grant_db'),
			(9870, 9841, 9822, 9832, 'cross_domain_db')`, nil},
		// The first grant decides the main user: a crafted grant that comes
		// first refuses the database; one that comes later changes nothing.
		{`INSERT INTO database_user_grants (id, database_id, user_id) VALUES
			(99001, 9861, 9851), (99002, 9862, 9852), (99003, 9863, 9853), (99004, 9864, 9854),
			(99005, 9865, 9851), (99006, 9866, 9855), (99007, 9867, 9853), (99008, 9868, 9856),
			(99009, 9869, 9852), (99010, 9869, 9851), (99011, 9870, 9851), (99012, 9861, 9853)`, nil},
	} {
		if _, err := db.Exec(statement.query, statement.args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
}

func dbmTestCaller(id int, role string) *Caller {
	c := &Caller{ID: id, Role: role, AccountType: core.AccountTypeAccount}
	if role == roleCustomer {
		c.CustomerID = id
	}
	return c
}

func dbmTestMember() *Caller {
	return &Caller{ID: doorMemberID, Role: core.EffectiveRoleAdditionalUser, AccountType: core.AccountTypeAdditionalUser, CustomerID: doorCustomerID}
}

func dbmTestPrepared() transport.DBManagerResponse {
	return transport.DBManagerResponse{OK: true, Engines: []transport.DBManagerEngine{
		{Engine: "mariadb", Socket: "/run/mysqld/mysqld.sock"},
		{Engine: "postgresql", Version: "16", Cluster: "main", Port: 5432, Online: true},
	}}
}

// dbmFakeAgent stands in for the Agent's DBManager calls.
type dbmFakeAgent struct {
	mu      sync.Mutex
	calls   []string
	prepare func() (transport.DBManagerResponse, error)
	state   transport.DBManagerResponse
	// anySubscription: every subscription is answered as the test's own
	// (fix round 2: Prepares of several subscriptions at once).
	anySubscription bool
}

func installDBMFakeAgent(t *testing.T) *dbmFakeAgent {
	t.Helper()
	a := &dbmFakeAgent{state: transport.DBManagerResponse{OK: true}}
	a.prepare = func() (transport.DBManagerResponse, error) { return dbmTestPrepared(), nil }
	old := dbManagerAgentCall
	dbManagerAgentCall = func(_ *Panel, _ context.Context, method string, subscription int64) (transport.DBManagerResponse, error) {
		a.mu.Lock()
		a.calls = append(a.calls, method)
		prepare, state, every := a.prepare, a.state, a.anySubscription
		a.mu.Unlock()
		if subscription != dbmTestSubscription && !every {
			return transport.DBManagerResponse{}, errors.New("another subscription")
		}
		switch method {
		case "DBManager.Prepare":
			return prepare()
		case "DBManager.State":
			return state, nil
		}
		return transport.DBManagerResponse{}, errors.New("no such call")
	}
	t.Cleanup(func() { dbManagerAgentCall = old })
	return a
}

func (a *dbmFakeAgent) count(method string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := 0
	for _, call := range a.calls {
		if call == method {
			n++
		}
	}
	return n
}

func (a *dbmFakeAgent) set(change func(a *dbmFakeAgent)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	change(a)
}

// dbmControlGot is one request the stand-in for the tool's control socket
// read.
type dbmControlGot struct {
	path        string
	host        string
	contentType string
	length      int64
	body        []byte
}

// dbmControlStandIn stands in for an instance's control socket. Its answer
// is raw bytes; "" holds the connection without an answer, "close" closes it.
type dbmControlStandIn struct {
	mu      sync.Mutex
	path    string
	absent  string
	present atomic.Bool
	got     []dbmControlGot
	answer  func(got dbmControlGot) string
}

func newDBMControlStandIn(t *testing.T) *dbmControlStandIn {
	t.Helper()
	dir, err := os.MkdirTemp("", "dbmc")
	if err != nil {
		t.Fatal(err)
	}
	c := &dbmControlStandIn{path: filepath.Join(dir, "c.sock"), absent: filepath.Join(dir, "absent.sock")}
	c.present.Store(true)
	c.answer = func(dbmControlGot) string {
		return dbmRaw("201 Created", "Content-Type: application/json\r\n", `{"connection":"c-1","idle":1920,"life":3600}`)
	}
	listener, err := net.Listen("unix", c.path)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
				request, err := http.ReadRequest(bufio.NewReader(conn))
				if err != nil {
					return
				}
				body, _ := io.ReadAll(request.Body)
				got := dbmControlGot{path: request.URL.Path, host: request.Host, contentType: request.Header.Get("Content-Type"),
					length: request.ContentLength, body: body}
				c.mu.Lock()
				c.got = append(c.got, got)
				answer := c.answer
				c.mu.Unlock()
				switch out := answer(got); out {
				case "":
					_, _ = io.Copy(io.Discard, conn)
				case "close":
				default:
					_, _ = io.WriteString(conn, out)
				}
			}(conn)
		}
	}()
	old := dbManagerControlSocket
	dbManagerControlSocket = func(subscription int64) string {
		if subscription == dbmTestSubscription && c.present.Load() {
			return c.path
		}
		return c.absent
	}
	t.Cleanup(func() {
		dbManagerControlSocket = old
		_ = listener.Close()
		_ = os.RemoveAll(dir)
	})
	return c
}

func (c *dbmControlStandIn) setAnswer(answer func(got dbmControlGot) string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.answer = answer
}

func (c *dbmControlStandIn) received() []dbmControlGot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]dbmControlGot(nil), c.got...)
}

func dbmJSONAnswer(status, body string) string {
	return dbmRaw(status, "Content-Type: application/json\r\n", body)
}

// dbmPartB is the door with part B's own target check and registration, the
// Agent and the control socket stood in for, and the panel's API for the
// pass route. Part C's seams stay the fakes.
type dbmPartB struct {
	*dbmFixture
	agent   *dbmFakeAgent
	control *dbmControlStandIn
	api     http.Handler
}

func newDBMPartB(t *testing.T) *dbmPartB {
	t.Helper()
	f := newDBMFixture(t)
	seedDBMTargets(t, f)
	f.panel.dbManager.seams.target, f.panel.dbManager.seams.registrar = nil, nil
	f.panel.dbmFillPartB()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/domains/", f.panel.handleDomainSubroute)
	return &dbmPartB{dbmFixture: f, agent: installDBMFakeAgent(t), control: newDBMControlStandIn(t), api: provingAuth(f.panel, mux)}
}

// passRequest is a press of Open on the panel's port.
func (b *dbmPartB) passRequest(user int, token string, method string, domain, database int64, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	if token == "" {
		token = b.tokens[user]
	}
	path := fmt.Sprintf("/api/v1/domains/%d/databases/%d/tool-pass", domain, database)
	request := httptest.NewRequest(method, "https://"+doorHost+":1923"+path, reader)
	request.RemoteAddr = doorClient
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	request.AddCookie(panelCookie(token))
	recorder := httptest.NewRecorder()
	b.api.ServeHTTP(recorder, request)
	return recorder
}

func (b *dbmPartB) pass(t *testing.T, user int, domain, database int64) dbmPassAnswer {
	t.Helper()
	recorder := b.passRequest(user, "", http.MethodPost, domain, database, "")
	var answer dbmPassAnswer
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil || answer.Pass == "" {
		t.Fatalf("pass: %d %s", recorder.Code, dbmPassCode(recorder))
	}
	return answer
}

// dbmPassCode is the code of a refused pass (JSON).
func dbmPassCode(recorder *httptest.ResponseRecorder) string {
	var body apiErrorBody
	_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	return body.Code
}

// windowByBinding is the record that holds a binding ("" when none).
func (b *dbmPartB) windowByBinding(binding string) string {
	s := &b.panel.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, window := range s.windows {
		if window.binding == binding {
			return id
		}
	}
	return ""
}

func (b *dbmPartB) liveWindows() int {
	s := &b.panel.dbManager
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, window := range s.windows {
		if window.live {
			n++
		}
	}
	return n
}

// dbmToolRegistration is the registration as the tool at 47879fe reads it
// (celikdbmanager internal/core/control/control.go:237-240 registerMembers,
// :554-604): exactly these members, the first nine required.
type dbmToolRegistration struct {
	Binding      string            `json:"binding"`
	PanelSession string            `json:"panel_session"`
	Account      string            `json:"account"`
	Origin       string            `json:"origin"`
	ReturnLink   string            `json:"return_link"`
	Language     string            `json:"language"`
	Idle         int64             `json:"idle"`
	Life         int64             `json:"life"`
	Driver       string            `json:"driver"`
	Name         string            `json:"name"`
	Values       map[string]string `json:"values"`
	Secrets      map[string]string `json:"secrets"`
	Databases    []string          `json:"databases"`
	Connections  *int              `json:"connections"`
}

func dbmDecodeRegistration(t *testing.T, body []byte) dbmToolRegistration {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	var registration dbmToolRegistration
	if err := decoder.Decode(&registration); err != nil || decoder.More() {
		t.Fatal("the registration body is not the tool's shape")
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(body, &members); err != nil {
		t.Fatal("the registration body is not one JSON object")
	}
	for _, name := range []string{"binding", "panel_session", "account", "origin", "return_link", "language", "idle", "life", "driver", "databases"} {
		if _, ok := members[name]; !ok {
			t.Fatalf("the registration lacks %s", name)
		}
	}
	return registration
}

func dbmTestOpaque(k []byte, label, value string) string {
	mac := hmac.New(sha256.New, k)
	mac.Write([]byte(label + "\x00" + value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// ---- the target function (design C.1) ----

func TestDBManagerTargetFunction(t *testing.T) {
	customer, reseller, admin := dbmTestCaller(doorCustomerID, roleCustomer), dbmTestCaller(doorResellerID, roleReseller), dbmTestCaller(doorAdminID, roleAdmin)
	reseller2 := dbmTestCaller(dbmTReseller2, roleReseller)
	loggedInAs := dbmTestCaller(doorCustomerID, roleCustomer)
	loggedInAs.ImpersonatorID = doorResellerID
	type row struct {
		name     string
		caller   *Caller
		domain   int64
		database int64
		setup    func(t *testing.T, f *dbmFixture)
		// code: the refusal; "" an answer with user.
		code string
		user int64
	}
	suspend := func(status string) func(t *testing.T, f *dbmFixture) {
		return func(t *testing.T, f *dbmFixture) {
			if _, err := f.panel.db.GetDB().Exec(`UPDATE subscriptions SET status = ? WHERE id = 9822`, status); err != nil {
				t.Fatal(err)
			}
		}
	}
	noDatabasesRight := func(t *testing.T, f *dbmFixture) {
		if _, err := f.panel.db.GetDB().Exec(`INSERT INTO rights_sets (owner_kind, owner_id, all_permissions, all_software) VALUES (?, 9822, 0, 1)`,
			rightsOwnerSubscription); err != nil {
			t.Fatal(err)
		}
	}
	rows := []row{
		{"customer", customer, dbmTDomain, dbmTMaria, nil, "", dbmTMariaUser},
		{"customer, PostgreSQL", customer, dbmTDomain, dbmTPG, nil, "", dbmTPGUser},
		{"the customer's reseller", reseller, dbmTDomain, dbmTMaria, nil, "", dbmTMariaUser},
		{"administrator", admin, dbmTDomain, dbmTMaria, nil, "", dbmTMariaUser},
		{"log in as: the customer's own standing", loggedInAs, dbmTDomain, dbmTMaria, nil, "", dbmTMariaUser},
		{"reseller's own database", reseller, dbmTResDomain, dbmTResDB, nil, "", 9853},
		{"team member", dbmTestMember(), dbmTDomain, dbmTMaria, nil, dbmRefuseNotYours, 0},
		{"another reseller", reseller2, dbmTDomain, dbmTMaria, nil, dbmRefuseNotYours, 0},
		{"customer, the reseller's database", customer, dbmTResDomain, dbmTResDB, nil, dbmRefuseNotYours, 0},
		{"database under another domain", customer, dbmTResDomain, dbmTMaria, nil, dbmRefuseNotYours, 0},
		{"domain of another subscription", admin, dbmTResDomain, dbmTCrossDomain, nil, dbmRefuseNotYours, 0},
		{"first grant to another subscription's user", admin, dbmTDomain, dbmTCrossUser, nil, dbmRefuseNotYours, 0},
		{"another subscription's server row", admin, dbmTDomain, dbmTCrossServer, nil, dbmRefuseNotYours, 0},
		{"first grant to a user of another server", admin, dbmTDomain, dbmTCrossGrant, nil, dbmRefuseNotYours, 0},
		{"a database that is gone", customer, dbmTDomain, 9999, nil, dbmRefuseNotYours, 0},
		{"not this server's host", customer, dbmTDomain, dbmTFar, nil, dbmRefuseNotLocal, 0},
		{"main user without a stored password", customer, dbmTDomain, dbmTNoPass, nil, dbmRefuseNoPassword, 0},
		{"suspended", customer, dbmTDomain, dbmTMaria, suspend("suspended"), dbmRefuseSuspended, 0},
		{"expired", reseller, dbmTDomain, dbmTMaria, suspend("expired"), dbmRefuseSuspended, 0},
		{"suspended, administrator", admin, dbmTDomain, dbmTMaria, suspend("suspended"), dbmRefuseSuspended, 0},
		{"suspended, not the caller's", reseller2, dbmTDomain, dbmTMaria, suspend("suspended"), dbmRefuseNotYours, 0},
		{"no databases right, customer", customer, dbmTDomain, dbmTMaria, noDatabasesRight, dbmRefuseNotYours, 0},
		{"no databases right, reseller", reseller, dbmTDomain, dbmTMaria, noDatabasesRight, dbmRefuseNotYours, 0},
		{"no databases right, administrator as itself", admin, dbmTDomain, dbmTMaria, noDatabasesRight, "", dbmTMariaUser},
		{"no caller", nil, dbmTDomain, dbmTMaria, nil, dbmRefuseNotYours, 0},
	}
	for _, x := range rows {
		t.Run(x.name, func(t *testing.T) {
			f := newDBMFixture(t)
			seedDBMTargets(t, f)
			if x.setup != nil {
				x.setup(t, f)
			}
			f.panel.dbManager.keepPrepare(dbmTestSubscription, dbmTestPrepared().Engines, "", time.Now())
			f.panel.dbManager.keepPrepare(9821, dbmTestPrepared().Engines, "", time.Now())
			target, err := f.panel.dbManagerTarget(context.Background(), x.caller, x.domain, x.database)
			if x.code != "" {
				var refusal *dbmSeamRefusal
				if !errors.As(err, &refusal) || refusal.Code != x.code {
					t.Fatalf("got %v, want %s", err, x.code)
				}
				return
			}
			if err != nil || target.DatabaseUserID != x.user || target.DatabaseID != x.database || target.DomainID != x.domain || target.Sealed == "" {
				t.Fatalf("got user %d database %d: %v", target.DatabaseUserID, target.DatabaseID, err)
			}
			switch target.Engine {
			case "mariadb":
				if target.Socket != "/run/mysqld/mysqld.sock" || target.User == "" {
					t.Fatal("MariaDB target without the socket the Agent reported")
				}
			case "postgresql":
				if target.Port != 5432 || target.Cluster != "16/main" || target.Subscription != dbmTestSubscription {
					t.Fatalf("PostgreSQL target %d %s", target.Port, target.Cluster)
				}
			default:
				t.Fatalf("engine %q", target.Engine)
			}
		})
	}
}

// The engine against the last Prepare (design C.1's last step).
func TestDBManagerTargetEngineCheck(t *testing.T) {
	maria := dbmTarget{Engine: "mariadb", DatabaseID: 1}
	pg := dbmTarget{Engine: "postgresql", Port: 5432, Cluster: "16/main", DatabaseID: 1}
	pgNoCluster := dbmTarget{Engine: "postgresql", Port: 5432, DatabaseID: 1}
	engines := func(list ...transport.DBManagerEngine) []transport.DBManagerEngine { return list }
	rows := []struct {
		name    string
		target  dbmTarget
		engines []transport.DBManagerEngine
		code    string
	}{
		{"MariaDB with its socket", maria, dbmTestPrepared().Engines, ""},
		{"MariaDB socket problem", maria, engines(transport.DBManagerEngine{Engine: "mariadb", Socket: "/run/mysqld/mysqld.sock", SocketProblem: "not_a_socket"}), dbmRefuseSocket},
		{"MariaDB without a socket", maria, engines(transport.DBManagerEngine{Engine: "mariadb"}), dbmRefuseSocket},
		{"MariaDB not reported", maria, engines(transport.DBManagerEngine{Engine: "postgresql", Port: 5432, Online: true}), dbmRefuseNotLocal},
		{"PostgreSQL online", pg, dbmTestPrepared().Engines, ""},
		{"PostgreSQL cluster not recorded", pgNoCluster, dbmTestPrepared().Engines, ""},
		{"PostgreSQL offline", pg, engines(transport.DBManagerEngine{Engine: "postgresql", Version: "16", Cluster: "main", Port: 5432}), dbmRefuseEngineDown},
		{"PostgreSQL another port", pg, engines(transport.DBManagerEngine{Engine: "postgresql", Version: "16", Cluster: "main", Port: 5433, Online: true}), dbmRefuseNotLocal},
		{"PostgreSQL another cluster", pg, engines(transport.DBManagerEngine{Engine: "postgresql", Version: "17", Cluster: "main", Port: 5432, Online: true}), dbmRefuseNotLocal},
		{"nothing reported", pg, nil, dbmRefuseNotLocal},
		{"an engine the panel does not record", dbmTarget{Engine: "mysql"}, dbmTestPrepared().Engines, dbmRefuseNotLocal},
	}
	for _, x := range rows {
		got, err := dbmEngineCheck(x.target, x.engines)
		var refusal *dbmSeamRefusal
		switch {
		case x.code == "" && err != nil:
			t.Fatalf("%s: %v", x.name, err)
		case x.code != "" && (!errors.As(err, &refusal) || refusal.Code != x.code):
			t.Fatalf("%s: got %v, want %s", x.name, err, x.code)
		case x.code == "" && x.target.Engine == "mariadb" && got.Socket != "/run/mysqld/mysqld.sock":
			t.Fatalf("%s: socket not kept", x.name)
		}
	}
	// No Prepare kept for the subscription: not this server's, until the
	// pass route prepares.
	f := newDBMFixture(t)
	seedDBMTargets(t, f)
	_, err := f.panel.dbManagerTarget(context.Background(), dbmTestCaller(doorCustomerID, roleCustomer), dbmTDomain, dbmTMaria)
	var refusal *dbmSeamRefusal
	if !errors.As(err, &refusal) || refusal.Code != dbmRefuseNotLocal {
		t.Fatalf("without a Prepare: %v", err)
	}
}

// ---- the pass route (design H, C.3 step 2) ----

func TestDBManagerPassRoute(t *testing.T) {
	t.Run("the pass record alone decides the target", func(t *testing.T) {
		b := newDBMPartB(t)
		// Slice S3: a body naming anything but the language is refused
		// before anything is minted or prepared (decision 3).
		if crafted := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria,
			`{"database":9863,"database_id":9863,"user":"res_maria","host":"other.example.test","subscription":9821}`); crafted.Code != http.StatusBadRequest ||
			dbmPassCode(crafted) != errCodeDBMBadLanguage || b.agent.count("DBManager.Prepare") != 0 {
			t.Fatalf("a body naming a target: %d %s", crafted.Code, dbmPassCode(crafted))
		}
		recorder := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, `{"language":"en"}`)
		var answer dbmPassAnswer
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil {
			t.Fatalf("pass: %d %s", recorder.Code, dbmPassCode(recorder))
		}
		if answer.Action != "https://"+doorHost+":1925"+dbmEnterPath || answer.ExpiresIn != 60 || len(answer.Pass) < 40 {
			t.Fatalf("answer %q %d", answer.Action, answer.ExpiresIn)
		}
		if recorder.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("the pass may be kept by a cache")
		}
		s := &b.panel.dbManager
		s.mu.Lock()
		kept, ok := s.passes[dbToolsHash(answer.Pass)]
		s.mu.Unlock()
		if !ok || kept.databaseID != dbmTMaria || kept.databaseUserID != dbmTMariaUser || kept.domainID != dbmTDomain ||
			kept.userID != doorCustomerID || kept.host != doorHost || kept.sessionHash != dbToolsHash(b.tokens[doorCustomerID]) {
			t.Fatalf("pass record %+v", kept.databaseID)
		}
		if b.agent.count("DBManager.Prepare") != 1 {
			t.Fatal("the pass did not prepare the subscription's sockets once")
		}
		// No pass in an address: the answer carries it only in its body.
		if strings.Contains(answer.Action, answer.Pass) {
			t.Fatal("the pass is in the form's action")
		}
	})
	t.Run("refusals", func(t *testing.T) {
		type row struct {
			name     string
			user     int
			method   string
			domain   int64
			database int64
			setup    func(t *testing.T, b *dbmPartB)
			status   int
			code     string
			prepares bool
		}
		rows := []row{
			{"team member", doorMemberID, http.MethodPost, dbmTDomain, dbmTMaria, nil, 0, "", false},
			{"GET", doorCustomerID, http.MethodGet, dbmTDomain, dbmTMaria, nil, 0, "", false},
			{"another reseller", dbmTReseller2, http.MethodPost, dbmTDomain, dbmTMaria, nil, 0, "", false},
			{"database under another domain", doorResellerID, http.MethodPost, dbmTResDomain, dbmTMaria, nil, http.StatusForbidden, dbmRefuseNotYours, false},
			{"crafted first grant", doorAdminID, http.MethodPost, dbmTDomain, dbmTCrossUser, nil, http.StatusForbidden, dbmRefuseNotYours, false},
			{"no stored password", doorCustomerID, http.MethodPost, dbmTDomain, dbmTNoPass, nil, http.StatusConflict, dbmRefuseNoPassword, false},
			{"not this server's", doorCustomerID, http.MethodPost, dbmTDomain, dbmTFar, nil, http.StatusConflict, dbmRefuseNotLocal, false},
			{"door not listening", doorCustomerID, http.MethodPost, dbmTDomain, dbmTMaria, func(t *testing.T, b *dbmPartB) {
				l := &b.panel.dbManager.listener
				l.mu.Lock()
				l.state, l.code = dbmListenerClosed, string(dbmCodeNotAvailable)
				l.mu.Unlock()
			}, http.StatusConflict, string(dbmCodeNotAvailable), false},
			{"Prepare refused", doorCustomerID, http.MethodPost, dbmTDomain, dbmTMaria, func(t *testing.T, b *dbmPartB) {
				b.agent.set(func(a *dbmFakeAgent) {
					a.prepare = func() (transport.DBManagerResponse, error) {
						return transport.DBManagerResponse{Code: "DBM_ENGINE_SOCKET", Kind: transport.DBManagerKindPrerequisite}, nil
					}
				})
			}, http.StatusConflict, "DBM_ENGINE_SOCKET", true},
			{"Prepare unknown", doorCustomerID, http.MethodPost, dbmTDomain, dbmTMaria, func(t *testing.T, b *dbmPartB) {
				b.agent.set(func(a *dbmFakeAgent) {
					a.prepare = func() (transport.DBManagerResponse, error) {
						return transport.DBManagerResponse{}, errors.New("agent gone")
					}
				})
			}, http.StatusServiceUnavailable, dbmCodeStartUnknownText, true},
			{"engine offline after Prepare", doorCustomerID, http.MethodPost, dbmTDomain, dbmTPG, func(t *testing.T, b *dbmPartB) {
				b.agent.set(func(a *dbmFakeAgent) {
					a.prepare = func() (transport.DBManagerResponse, error) {
						return transport.DBManagerResponse{OK: true, Engines: []transport.DBManagerEngine{{Engine: "postgresql", Version: "16", Cluster: "main", Port: 5432}}}, nil
					}
				})
			}, http.StatusConflict, dbmRefuseEngineDown, true},
			{"subscription suspended", doorCustomerID, http.MethodPost, dbmTDomain, dbmTMaria, func(t *testing.T, b *dbmPartB) {
				_, _ = b.panel.db.GetDB().Exec(`UPDATE subscriptions SET status = 'suspended' WHERE id = 9822`)
			}, 0, "", false},
		}
		for _, x := range rows {
			t.Run(x.name, func(t *testing.T) {
				b := newDBMPartB(t)
				if x.setup != nil {
					x.setup(t, b)
				}
				recorder := b.passRequest(x.user, "", x.method, x.domain, x.database, "")
				if recorder.Code == http.StatusOK || (x.status != 0 && recorder.Code != x.status) || (x.code != "" && dbmPassCode(recorder) != x.code) {
					t.Fatalf("got %d %s, want %d %s", recorder.Code, dbmPassCode(recorder), x.status, x.code)
				}
				if prepared := b.agent.count("DBManager.Prepare") > 0; prepared != x.prepares {
					t.Fatalf("Prepare called: %v", prepared)
				}
				if x.status == http.StatusServiceUnavailable && recorder.Header().Get("Retry-After") == "" {
					t.Fatal("an unknown result without Retry-After")
				}
				s := &b.panel.dbManager
				s.mu.Lock()
				open := len(s.passes)
				s.mu.Unlock()
				if open != 0 {
					t.Fatal("a refused press made a pass")
				}
			})
		}
	})
	t.Run("team member, by the route's own check", func(t *testing.T) {
		b := newDBMPartB(t)
		request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("https://%s:1923/api/v1/domains/%d/databases/%d/tool-pass", doorHost, dbmTDomain, dbmTMaria), nil)
		request = withSessionToken(request.WithContext(context.WithValue(request.Context(), callerKey, dbmTestMember())), b.tokens[doorMemberID])
		recorder := httptest.NewRecorder()
		b.panel.handleDBManagerPass(recorder, request, dbmTDomain)
		if recorder.Code != http.StatusForbidden || dbmPassCode(recorder) != errCodeAdditionalUserScope || b.agent.count("DBManager.Prepare") != 0 {
			t.Fatalf("team member: %d %s", recorder.Code, dbmPassCode(recorder))
		}
	})
	t.Run("log in as: the operator's standing lost", func(t *testing.T) {
		b := newDBMPartB(t)
		token, err := b.panel.sessions.CreateImpersonation(context.Background(), doorCustomerID, doorResellerID)
		if err != nil {
			t.Fatal(err)
		}
		if got := b.passRequest(doorCustomerID, token, http.MethodPost, dbmTDomain, dbmTMaria, ""); got.Code != http.StatusOK {
			t.Fatalf("log in as, with standing: %d %s", got.Code, dbmPassCode(got))
		}
		if _, err := b.panel.db.GetDB().Exec(`UPDATE users SET parent_id = ? WHERE id = ?`, dbmTReseller2, doorCustomerID); err != nil {
			t.Fatal(err)
		}
		if got := b.passRequest(doorCustomerID, token, http.MethodPost, dbmTDomain, dbmTMaria, ""); got.Code == http.StatusOK {
			t.Fatal("a log-in-as session whose operator lost its standing got a pass")
		}
	})
	t.Run("audit of a refused press", func(t *testing.T) {
		b := newDBMPartB(t)
		_ = b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTNoPass, "")
		details := dbmAuditDetails(t, b.dbmFixture)
		if len(details) != 1 || !strings.Contains(details[0], `"outcome":"DBM_NO_PASSWORD"`) {
			t.Fatalf("audit rows %d", len(details))
		}
	})
}

// dbmAuditDetails are the details of every database_tool_open record.
func dbmAuditDetails(t *testing.T, f *dbmFixture) []string {
	t.Helper()
	rows, err := f.panel.db.GetDB().Query(`SELECT COALESCE(details, '') FROM audit_logs WHERE action = 'database_tool_open' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var details []string
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatal(err)
		}
		details = append(details, text)
	}
	return details
}

// ---- the registration (design C.2, C.3 steps 4-5) ----

func TestDBManagerEnterRegistersWithTheTool(t *testing.T) {
	for _, engine := range []string{"mariadb", "postgresql"} {
		t.Run(engine, func(t *testing.T) {
			b := newDBMPartB(t)
			var logged bytes.Buffer
			log.SetOutput(&logged)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })
			database, user := int64(dbmTMaria), "cust_maria"
			if engine == "postgresql" {
				database, user = dbmTPG, "cust_pg"
			}
			answer := b.pass(t, doorCustomerID, dbmTDomain, database)
			headers := map[string]string{"Origin": "https://" + doorHost + ":1923", "Accept-Language": "tr-TR,tr;q=0.9"}
			for name, value := range panelWindowNavigation {
				headers[name] = value
			}
			entered := b.enter(answer.Pass, doorCustomerID, nil, headers)
			dbmStartCodeOf(t, entered)
			got := b.control.received()
			if len(got) != 1 || got[0].path != "/v1/register" || got[0].host != "control" || got[0].contentType != "application/json" ||
				got[0].length != int64(len(got[0].body)) {
				t.Fatalf("the tool received %d requests", len(got))
			}
			registration := dbmDecodeRegistration(t, got[0].body)
			id := b.windowByBinding(registration.Binding)
			if id == "" || len(registration.Binding) != 43 {
				t.Fatal("the registered binding is not the window record's")
			}
			k, _ := b.panel.dbManager.dbmK()
			if registration.PanelSession != dbmTestOpaque(k, "cdm/panel_session", dbToolsHash(b.tokens[doorCustomerID])) ||
				registration.Account != dbmTestOpaque(k, "cdm/account", fmt.Sprint(doorCustomerID)) {
				t.Fatal("panel_session or account is not HMAC-SHA256 under K")
			}
			if registration.Origin != "https://"+doorHost+":1925" || registration.ReturnLink != "https://"+doorHost+":1923/databases" ||
				registration.Language != "tr" || registration.Driver != engine || registration.Name != registration.Databases[0] {
				t.Fatalf("registration %s %s %s %s", registration.Origin, registration.ReturnLink, registration.Language, registration.Driver)
			}
			if registration.Life < 23*3600 || registration.Life > 86400 || registration.Idle < 120 || registration.Idle > registration.Life {
				t.Fatalf("idle %d life %d", registration.Idle, registration.Life)
			}
			if registration.Secrets["password"] != dbmTestPassword || len(registration.Secrets) != 1 {
				t.Fatal("the stored password was not sent as the one secret")
			}
			want := map[string]string{"via": "socket", "socket": "/run/mysqld/mysqld.sock", "user": user}
			// The target's database first, then every database of the same
			// subscription and database server with a grant for this user,
			// by name (design C.2); a database of the user's server whose
			// grants name only other users is not listed. Fix round 1
			// (decision 9): nor is one recorded under a domain of another
			// subscription (the target's own domain condition).
			databases := []string{"cust_shop", "cross_grant_db", "cust_blog"}
			if engine == "postgresql" {
				want = map[string]string{"via": "network", "host": "127.0.0.1", "port": "5432", "tls": "off", "user": user, "database": "cust_pg_db"}
				databases = []string{"cust_pg_db"}
			}
			// Slice S3 (the planner's decision 4): both engines register
			// with connections: 2.
			if registration.Connections == nil || *registration.Connections != 2 {
				t.Fatalf("%s registered without connections: 2", engine)
			}
			if fmt.Sprint(registration.Values) != fmt.Sprint(want) || strings.Join(registration.Databases, ",") != strings.Join(databases, ",") {
				t.Fatalf("values %v databases %v", registration.Values, registration.Databases)
			}
			// Byte for byte: the body is the one dbmRegistrationBody writes.
			var target dbmTarget
			s := &b.panel.dbManager
			s.mu.Lock()
			target = s.windows[id].target
			s.mu.Unlock()
			again := dbmRegistrationBody(k, dbmRegistration{Target: target, Binding: registration.Binding, Origin: registration.Origin,
				ReturnLink: registration.ReturnLink, PanelSessionHash: dbToolsHash(b.tokens[doorCustomerID]), UserID: doorCustomerID,
				Language: registration.Language, Idle: registration.Idle, Life: registration.Life}, dbmTestPassword, databases)
			if !bytes.Equal(again, got[0].body) {
				t.Fatal("the body sent is not the registration body")
			}
			// The password is nowhere but in the body sent.
			details := dbmAuditDetails(t, b.dbmFixture)
			if len(details) != 1 || !strings.Contains(details[0], `"outcome":"opened"`) {
				t.Fatalf("audit rows %d", len(details))
			}
			for where, text := range map[string]string{
				"answer": entered.Body.String() + fmt.Sprint(entered.Header()), "audit": strings.Join(details, ""), "log": logged.String(),
				"window record": fmt.Sprint(target.Database, target.User, target.Sealed),
			} {
				if strings.Contains(text, dbmTestPassword) || strings.Contains(text, "fake-db-pass") {
					t.Fatalf("the password is in the %s", where)
				}
				if where != "window record" && strings.Contains(text, registration.Binding) {
					t.Fatalf("the binding is in the %s", where)
				}
			}
			if b.fakes.endCount() != 0 {
				t.Fatal("an end was sent for a live window")
			}
		})
	}
}

// Every refusal the tool's registration answers has its own door code and
// page; nothing was registered, so no end is sent and the record goes.
// Every other answer is an unknown result: the record ends and its binding
// goes to the end seam.
func TestDBManagerRegistrationAnswers(t *testing.T) {
	refusal := func(status, code, extra string) string {
		return dbmJSONAnswer(status, `{"error":{"code":"`+code+`","message":"words"`+extra+`}}`)
	}
	big := `{"connection":"` + strings.Repeat("x", dbmControlAnswerMax) + `"}`
	rows := []struct {
		name    string
		answer  string
		code    dbmCode
		status  int
		unknown bool
	}{
		{"password refused", refusal("422 Unprocessable Entity", "password_refused", ""), dbmCodePasswordRefused, 409, false},
		{"no password check", refusal("422 Unprocessable Entity", "no_password_check", ""), dbmCodeNoPasswordCheck, 409, false},
		{"privileged user", refusal("422 Unprocessable Entity", "privileged_user", `,"rights":["super","file","Not A Word!"]`), dbmCodePrivilegedUser, 409, false},
		{"database not listed", refusal("422 Unprocessable Entity", "database_not_listed", ""), dbmCodeDatabaseNotListed, 409, false},
		{"sign-in failed, database not listed", refusal("502 Bad Gateway", "sign_in_failed", `,"engine_code":"database_not_listed"`), dbmCodeDatabaseNotListed, 409, false},
		{"connection limit", refusal("503 Service Unavailable", "connection_limit", ""), dbmCodeTooManyConnections, 409, false},
		{"unreachable", refusal("502 Bad Gateway", "unreachable", ""), dbmCodeEngineUnreachable, 409, false},
		{"TLS failed", refusal("502 Bad Gateway", "tls_failed", ""), dbmCodePanelToolDisagree, 409, false},
		{"time limit", refusal("504 Gateway Timeout", "time_limit", ""), dbmCodeSignInSlow, 409, false},
		{"sign-in failed", refusal("502 Bad Gateway", "sign_in_failed", `,"engine_code":"28000"`), dbmCodeSignInFailed, 409, false},
		{"ended while signing in", refusal("409 Conflict", "ended", ""), dbmCodeEndedWhileOpening, 409, false},
		{"cap, account", refusal("409 Conflict", "cap_reached", `,"cap":"account","limit":5`), dbmCodeCapOwn, 409, false},
		{"cap, panel session", refusal("409 Conflict", "cap_reached", `,"cap":"panel_session","limit":5`), dbmCodeCapOwn, 409, false},
		{"cap, all", refusal("409 Conflict", "cap_reached", `,"cap":"all","limit":50`), dbmCodeCapAll, 409, false},
		{"invalid field", refusal("422 Unprocessable Entity", "invalid_field", `,"field":"databases"`), dbmCodePanelToolDisagree, 409, false},
		{"binding in use", refusal("409 Conflict", "binding_in_use", ""), dbmCodePanelToolDisagree, 409, false},
		{"unknown field", refusal("400 Bad Request", "unknown_field", `,"field":"connections"`), dbmCodePanelToolDisagree, 409, false},
		{"internal", refusal("500 Internal Server Error", "internal", ""), dbmCodeInternal, 409, false},
		// Unknown results.
		{"cap without a known cap", refusal("409 Conflict", "cap_reached", `,"cap":"other"`), dbmCodeBadAnswer, 503, true},
		{"a code the door does not know", refusal("409 Conflict", "brand_new", ""), dbmCodeBadAnswer, 503, true},
		{"200, not 201", dbmJSONAnswer("200 OK", `{"connection":"c-1"}`), dbmCodeBadAnswer, 503, true},
		{"201 without a connection", dbmJSONAnswer("201 Created", `{}`), dbmCodeBadAnswer, 503, true},
		{"not JSON", dbmRaw("201 Created", "Content-Type: text/html\r\n", "<p>"), dbmCodeBadAnswer, 503, true},
		{"over 64 KiB", dbmJSONAnswer("201 Created", big), dbmCodeBadAnswer, 503, true},
		{"not HTTP", "SSH-2.0-x\r\n\r\n", dbmCodeBadAnswer, 503, true},
		{"closed without an answer", "close", dbmCodeStartUnknown, 503, true},
	}
	for _, x := range rows {
		t.Run(x.name, func(t *testing.T) {
			b := newDBMPartB(t)
			b.control.setAnswer(func(dbmControlGot) string { return x.answer })
			answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
			entered := b.enter(answer.Pass, doorCustomerID, nil, nil)
			if entered.Code != x.status || dbmAnswerCode(entered) != string(x.code) {
				t.Fatalf("enter: %d %s, want %d %s", entered.Code, dbmAnswerCode(entered), x.status, x.code)
			}
			if entered.Header().Get("X-CelikPanel-Door") != "1" || !strings.Contains(entered.Body.String(), "data-dbm-code") {
				t.Fatal("not the door's page")
			}
			got := b.control.received()
			if len(got) != 1 {
				t.Fatalf("%d registrations sent", len(got))
			}
			binding := dbmDecodeRegistration(t, got[0].body).Binding
			if b.liveWindows() != 0 || b.windowByBinding(binding) != "" {
				t.Fatal("a refused Open left its record")
			}
			if ended := b.fakes.endedBinding(binding); ended != x.unknown {
				t.Fatalf("end sent: %v", ended)
			}
			kept, ok := b.panel.dbManager.lastEnterRefusal(dbToolsHash(b.tokens[doorCustomerID]), dbmTMaria, time.Now())
			if !ok || kept.Code != string(x.code) {
				t.Fatal("the refusal is not kept for the card")
			}
			if x.code == dbmCodePrivilegedUser && strings.Join(kept.Rights, ",") != "super,file" {
				t.Fatalf("rights kept %v", kept.Rights)
			}
			details := dbmAuditDetails(t, b.dbmFixture)
			if len(details) != 1 || !strings.Contains(details[0], `"outcome":"`+string(x.code)+`"`) {
				t.Fatalf("audit rows %d", len(details))
			}
		})
	}
}

func TestDBManagerRegistrationUnknownResults(t *testing.T) {
	enter := func(t *testing.T, b *dbmPartB) *httptest.ResponseRecorder {
		answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
		return b.enter(answer.Pass, doorCustomerID, nil, nil)
	}
	sentBinding := func(t *testing.T, b *dbmPartB) string {
		got := b.control.received()
		if len(got) != 1 {
			t.Fatalf("%d registrations sent", len(got))
		}
		return dbmDecodeRegistration(t, got[0].body).Binding
	}
	deadline := func(t *testing.T) {
		old := dbmRegisterDeadline
		dbmRegisterDeadline = 300 * time.Millisecond
		t.Cleanup(func() { dbmRegisterDeadline = old })
	}
	t.Run("no answer before the deadline", func(t *testing.T) {
		deadline(t)
		b := newDBMPartB(t)
		b.control.setAnswer(func(dbmControlGot) string { return "" })
		entered := enter(t, b)
		if entered.Code != http.StatusServiceUnavailable || dbmAnswerCode(entered) != string(dbmCodeStartUnknown) || entered.Header().Get("Retry-After") == "" {
			t.Fatalf("enter: %d %s", entered.Code, dbmAnswerCode(entered))
		}
		if !b.fakes.endedBinding(sentBinding(t, b)) || b.agent.count("DBManager.State") != 1 {
			t.Fatal("the binding of an unknown result was not ended")
		}
	})
	t.Run("no answer, the units failed", func(t *testing.T) {
		deadline(t)
		b := newDBMPartB(t)
		b.control.setAnswer(func(dbmControlGot) string { return "" })
		b.agent.set(func(a *dbmFakeAgent) {
			a.state = transport.DBManagerResponse{OK: true, Units: []transport.DBManagerUnit{{Unit: "x.service", ActiveState: "failed"}}}
		})
		entered := enter(t, b)
		if entered.Code != http.StatusConflict || dbmAnswerCode(entered) != string(dbmCodeDidNotStart) {
			t.Fatalf("enter: %d %s", entered.Code, dbmAnswerCode(entered))
		}
		if !b.fakes.endedBinding(sentBinding(t, b)) {
			t.Fatal("the binding of an unknown result was not ended")
		}
	})
	t.Run("a late answer after the record ended", func(t *testing.T) {
		b := newDBMPartB(t)
		b.control.setAnswer(func(got dbmControlGot) string {
			var registration dbmToolRegistration
			_ = json.Unmarshal(got.body, &registration)
			// The record ends while the tool signs in (its panel session
			// signed out, its set replaced).
			b.panel.dbManager.endWindow(b.windowByBinding(registration.Binding), dbmCodeSignedOut, 0)
			return dbmJSONAnswer("201 Created", `{"connection":"c-1"}`)
		})
		entered := enter(t, b)
		if entered.Code != http.StatusConflict || dbmAnswerCode(entered) != string(dbmCodeOpenAgain) {
			t.Fatalf("enter: %d %s", entered.Code, dbmAnswerCode(entered))
		}
		if !b.fakes.endedBinding(sentBinding(t, b)) || b.liveWindows() != 0 {
			t.Fatal("the late registration's binding was not ended")
		}
	})
	t.Run("no listener: Prepare again, then it answers", func(t *testing.T) {
		b := newDBMPartB(t)
		b.control.present.Store(false)
		b.agent.set(func(a *dbmFakeAgent) {
			a.prepare = func() (transport.DBManagerResponse, error) {
				if a.count("DBManager.Prepare") >= 2 {
					b.control.present.Store(true)
				}
				return dbmTestPrepared(), nil
			}
		})
		entered := enter(t, b)
		dbmStartCodeOf(t, entered)
		if b.agent.count("DBManager.Prepare") != 2 || len(b.control.received()) != 1 || b.fakes.endCount() != 0 {
			t.Fatal("the registration was not sent once after a second Prepare")
		}
	})
	for _, failed := range []bool{false, true} {
		t.Run(fmt.Sprintf("no listener at all, units failed %v", failed), func(t *testing.T) {
			b := newDBMPartB(t)
			b.control.present.Store(false)
			if failed {
				b.agent.set(func(a *dbmFakeAgent) {
					a.state = transport.DBManagerResponse{OK: true, Units: []transport.DBManagerUnit{{Unit: "x.socket", ActiveState: "failed"}}}
				})
			}
			entered := enter(t, b)
			code, status := dbmCodeStartUnknown, http.StatusServiceUnavailable
			if failed {
				code, status = dbmCodeDidNotStart, http.StatusConflict
			}
			if entered.Code != status || dbmAnswerCode(entered) != string(code) {
				t.Fatalf("enter: %d %s", entered.Code, dbmAnswerCode(entered))
			}
			// Nothing was sent, so nothing is ended.
			if len(b.control.received()) != 0 || b.fakes.endCount() != 0 || b.liveWindows() != 0 {
				t.Fatal("an Open that sent nothing sent an end or kept a window")
			}
		})
	}
	t.Run("the control socket refuses the panel", func(t *testing.T) {
		b := newDBMPartB(t)
		dial := dbmControlDial
		dbmControlDial = func(context.Context, string) (net.Conn, error) {
			return nil, &net.OpError{Op: "dial", Net: "unix", Err: os.NewSyscallError("connect", syscall.EACCES)}
		}
		t.Cleanup(func() { dbmControlDial = dial })
		entered := enter(t, b)
		if entered.Code != http.StatusConflict || dbmAnswerCode(entered) != string(dbmCodeControlRefused) {
			t.Fatalf("enter: %d %s", entered.Code, dbmAnswerCode(entered))
		}
		if len(b.control.received()) != 0 || b.fakes.endCount() != 0 || b.agent.count("DBManager.Prepare") != 1 {
			t.Fatal("a refused connection sent something, ended something or prepared again")
		}
	})
	t.Run("the panel sign-in ends in under two minutes", func(t *testing.T) {
		b := newDBMPartB(t)
		answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
		soon := time.Now().Add(90 * time.Second).UTC().Format(time.RFC3339)
		if _, err := b.panel.db.GetDB().Exec(`UPDATE sessions SET expires_at = ? WHERE token_hash = ?`, soon, dbToolsHash(b.tokens[doorCustomerID])); err != nil {
			t.Fatal(err)
		}
		entered := b.enter(answer.Pass, doorCustomerID, nil, nil)
		if entered.Code != http.StatusConflict || dbmAnswerCode(entered) != string(dbmCodeLifeTooShort) {
			t.Fatalf("enter: %d %s", entered.Code, dbmAnswerCode(entered))
		}
		if len(b.control.received()) != 0 || b.liveWindows() != 0 {
			t.Fatal("a registration was sent for a sign-in that ends in under two minutes")
		}
	})
	t.Run("the registered life follows the panel sign-in", func(t *testing.T) {
		b := newDBMPartB(t)
		answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
		hour := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
		if _, err := b.panel.db.GetDB().Exec(`UPDATE sessions SET expires_at = ? WHERE token_hash = ?`, hour, dbToolsHash(b.tokens[doorCustomerID])); err != nil {
			t.Fatal(err)
		}
		dbmStartCodeOf(t, b.enter(answer.Pass, doorCustomerID, nil, nil))
		registration := dbmDecodeRegistration(t, b.control.received()[0].body)
		if registration.Life < 3590 || registration.Life > 3600 || registration.Idle > registration.Life || registration.Language != "en" {
			t.Fatalf("idle %d life %d", registration.Idle, registration.Life)
		}
	})
	t.Run("the main user changed since the pass", func(t *testing.T) {
		b := newDBMPartB(t)
		answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
		if _, err := b.panel.db.GetDB().Exec(`DELETE FROM database_user_grants WHERE id = 99001`); err != nil {
			t.Fatal(err)
		}
		entered := b.enter(answer.Pass, doorCustomerID, nil, nil)
		if entered.Code == http.StatusSeeOther || len(b.control.received()) != 0 {
			t.Fatalf("enter after the main user changed: %d %s", entered.Code, dbmAnswerCode(entered))
		}
	})
	t.Run("a replayed pass", func(t *testing.T) {
		b := newDBMPartB(t)
		answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
		dbmStartCodeOf(t, b.enter(answer.Pass, doorCustomerID, nil, nil))
		again := b.enter(answer.Pass, doorCustomerID, nil, nil)
		if again.Code != http.StatusForbidden || dbmAnswerCode(again) != string(dbmCodePass) || len(b.control.received()) != 1 {
			t.Fatalf("replay: %d %s", again.Code, dbmAnswerCode(again))
		}
	})
}

// The registration body, byte for byte (design C.2), for each engine.
func TestDBManagerRegistrationBody(t *testing.T) {
	k := bytes.Repeat([]byte{1}, 32)
	reg := dbmRegistration{
		Target: dbmTarget{Subscription: 9822, DatabaseID: 1, DatabaseUserID: 2, Database: "shop", User: "shop_user",
			Engine: "mariadb", Socket: "/run/mysqld/mysqld.sock", Port: 3306},
		Binding: strings.Repeat("A", 43), Origin: "https://panel.example.test:1925", ReturnLink: "https://panel.example.test:1923/databases",
		PanelSessionHash: "session-hash", UserID: 9723, Language: "en", Idle: 1920, Life: 86400,
	}
	password := "fake\"pw\\\x01é\xff"
	session, account := dbmTestOpaque(k, "cdm/panel_session", "session-hash"), dbmTestOpaque(k, "cdm/account", "9723")
	head := `{"binding":"` + strings.Repeat("A", 43) + `","panel_session":"` + session + `","account":"` + account +
		`","origin":"https://panel.example.test:1925","return_link":"https://panel.example.test:1923/databases","language":"en","idle":1920,"life":86400,`
	secret := `"secrets":{"password":"fake\"pw\\\u0001é` + "�" + `"}`
	maria := head + `"driver":"mariadb","name":"shop","values":{"via":"socket","socket":"/run/mysqld/mysqld.sock","user":"shop_user"},` +
		secret + `,"databases":["shop","blog"],"connections":2}`
	if got := dbmRegistrationBody(k, reg, password, []string{"shop", "blog"}); string(got) != maria {
		t.Fatal("the MariaDB registration body differs from the design's")
	}
	pg := reg
	pg.Target.Engine, pg.Target.Port, pg.Target.Socket = "postgresql", 5432, ""
	postgres := head + `"driver":"postgresql","name":"shop","values":{"via":"network","host":"127.0.0.1","port":"5432","tls":"off","user":"shop_user","database":"shop"},` +
		secret + `,"databases":["shop"],"connections":2}`
	if got := dbmRegistrationBody(k, pg, password, []string{"shop"}); string(got) != postgres {
		t.Fatal("the PostgreSQL registration body differs from the design's")
	}
	// The slice is sized once and never grows (a grown slice would leave a
	// copy of the password behind), whatever the values hold.
	worst := pg
	worst.Target.Database, worst.Target.User = strings.Repeat("\"", 63), strings.Repeat("\x01", 63)
	worst.Binding, worst.Language = strings.Repeat("\\", 43), "\x7f\x7f"
	worstPassword := strings.Repeat("\x02\"\xff", 200)
	names := []string{worst.Target.Database, strings.Repeat("\x03", 64)}
	body := dbmRegistrationBody(k, worst, worstPassword, names)
	size := dbmRegistrationBodySize(worst, dbmOpaque(k, "cdm/panel_session", worst.PanelSessionHash), dbmOpaque(k, "cdm/account", "9723"), worstPassword, names)
	if cap(body) != size || !json.Valid(body) {
		t.Fatalf("the body grew (%d of %d) or is not JSON", cap(body), size)
	}
	// K: random per process; the opaque values say nothing of what they hash.
	var one, two dbManagerState
	k1, _ := one.dbmK()
	k1again, _ := one.dbmK()
	k2, _ := two.dbmK()
	if len(k1) != 32 || !bytes.Equal(k1, k1again) || bytes.Equal(k1, k2) {
		t.Fatal("K is not 32 random bytes kept per process")
	}
	if dbmOpaque(k1, "cdm/account", "9723") == dbmOpaque(k2, "cdm/account", "9723") ||
		dbmOpaque(k1, "cdm/account", "9723") == dbmOpaque(k1, "cdm/panel_session", "9723") ||
		strings.Contains(dbmOpaque(k1, "cdm/account", "9723"), "9723") {
		t.Fatal("the opaque values are not keyed and labelled")
	}
}

// ---- the control client (design C.4, C.5) ----

func TestDBManagerControlClient(t *testing.T) {
	c := newDBMControlStandIn(t)
	client := dbmControlClient{}
	ctx := context.Background()
	binding := strings.Repeat("B", 43)
	answers := []struct {
		body      string
		confirmed bool
		bad       bool
	}{
		{`{"ended":1,"remembered":false}`, true, false},
		{`{"ended":0,"remembered":true}`, true, false},
		{`{"ended":0,"remembered":false}`, false, false},
		{`{"ended":2,"remembered":false}`, false, true},
		{`{"ended":1}{"ended":1}`, false, true},
	}
	for _, x := range answers {
		c.setAnswer(func(dbmControlGot) string { return dbmJSONAnswer("200 OK", x.body) })
		answer, err := client.End(ctx, dbmTestSubscription, binding)
		if x.bad {
			if dbmControlFailureOf(err) != dbmControlBadAnswer {
				t.Fatalf("end answer %s: %v", x.body, err)
			}
			continue
		}
		if err != nil || answer.Confirmed() != x.confirmed {
			t.Fatalf("end answer %s: %v %v", x.body, answer.Confirmed(), err)
		}
	}
	got := c.received()
	if got[0].path != "/v1/end" || got[0].host != "control" || string(got[0].body) != `{"binding":"`+binding+`"}` {
		t.Fatalf("end request %s", got[0].path)
	}
	c.setAnswer(func(dbmControlGot) string { return dbmJSONAnswer("200 OK", `{"touched":1,"idle":1800,"life":3000}`) })
	touched, err := client.Touch(ctx, dbmTestSubscription, binding)
	if err != nil || touched.Touched != 1 || touched.Idle == nil || *touched.Idle != 1800 || c.received()[len(c.received())-1].path != "/v1/touch" {
		t.Fatalf("touch: %v", err)
	}
	c.setAnswer(func(dbmControlGot) string { return dbmJSONAnswer("200 OK", `{"touched":0}`) })
	if touched, err := client.Touch(ctx, dbmTestSubscription, binding); err != nil || touched.Touched != 0 {
		t.Fatalf("touch of no sign-in: %v", err)
	}
	// The bounds and the failures.
	failures := []struct {
		name    string
		answer  string
		present bool
		want    dbmControlFailure
	}{
		{"body over 64 KiB", dbmJSONAnswer("200 OK", `{"ended":1,"x":"`+strings.Repeat("x", dbmControlAnswerMax)+`"}`), true, dbmControlBadAnswer},
		{"head over 64 KiB", dbmRaw("200 OK", "Content-Type: application/json\r\nX-Big: "+strings.Repeat("h", dbmControlHeaderMax+10)+"\r\n", `{"ended":1}`), true, dbmControlBadAnswer},
		{"not JSON", dbmRaw("200 OK", "Content-Type: text/plain\r\n", `{"ended":1}`), true, dbmControlBadAnswer},
		{"error status", dbmJSONAnswer("500 Internal Server Error", `{"error":{"code":"internal"}}`), true, dbmControlBadAnswer},
		{"closed without an answer", "close", true, dbmControlUnknown},
		{"no answer before the deadline", "", true, dbmControlUnknown},
		{"no socket", "", false, dbmControlNotConnected},
	}
	for _, x := range failures {
		c.setAnswer(func(dbmControlGot) string { return x.answer })
		c.present.Store(x.present)
		callCtx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		_, err := client.End(callCtx, dbmTestSubscription, binding)
		cancel()
		if dbmControlFailureOf(err) != x.want {
			t.Fatalf("%s: %v", x.name, err)
		}
	}
	c.present.Store(true)
	// A body handed to the client is cleared when the call returns.
	body := []byte(`{"binding":"` + binding + `"}`)
	c.setAnswer(func(dbmControlGot) string { return dbmJSONAnswer("200 OK", `{"ended":1,"remembered":false}`) })
	if _, _, err := client.callCleared(ctx, dbmTestSubscription, "/v1/end", body); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, make([]byte, len(body))) {
		t.Fatal("the body was not cleared")
	}
	c.present.Store(false)
	body = []byte(`{"binding":"` + binding + `"}`)
	_, _, _ = client.callCleared(ctx, dbmTestSubscription, "/v1/end", body)
	if !bytes.Equal(body, make([]byte, len(body))) {
		t.Fatal("the body of a failed call was not cleared")
	}
}

// ---- the last enter refusal (design C.3) ----

func TestDBManagerEnterRefusalMemory(t *testing.T) {
	var s dbManagerState
	now := time.Now()
	target := dbmTarget{DatabaseID: 7, DatabaseUserID: 8, Sealed: "sealed", Engine: "mariadb"}
	s.keepEnterRefusal("session", 7, dbmEnterRefusal{Code: "DBM_PASSWORD_REFUSED", At: now, fingerprint: dbmTargetFingerprint(target)})
	if kept, ok := s.lastEnterRefusal("session", 7, now.Add(9*time.Minute)); !ok || kept.Code != "DBM_PASSWORD_REFUSED" {
		t.Fatal("the refusal is not kept for ten minutes")
	}
	if _, ok := s.lastEnterRefusal("another session", 7, now); ok {
		t.Fatal("another panel session reads the refusal")
	}
	if _, refused := s.dbmPassRefusal("session", target, now); !refused {
		t.Fatal("a refusal a new press cannot fix does not refuse the pass")
	}
	// Fixed: the stored password changed.
	fixed := target
	fixed.Sealed = "sealed again"
	if _, refused := s.dbmPassRefusal("session", fixed, now); refused {
		t.Fatal("a fixed cause still refuses the pass")
	}
	if _, ok := s.lastEnterRefusal("session", 7, now); ok {
		t.Fatal("a fixed refusal is still kept")
	}
	// A refusal a new attempt may clear is kept for the card only.
	s.keepEnterRefusal("session", 7, dbmEnterRefusal{Code: "DBM_CAP_OWN", At: now, fingerprint: dbmTargetFingerprint(target)})
	if _, refused := s.dbmPassRefusal("session", target, now); refused {
		t.Fatal("a cap refuses the next pass")
	}
	// Ten minutes.
	s.keepEnterRefusal("session", 7, dbmEnterRefusal{Code: "DBM_PRIVILEGED_USER", At: now, fingerprint: dbmTargetFingerprint(target)})
	if _, refused := s.dbmPassRefusal("session", target, now.Add(dbmRefusalLife)); refused {
		t.Fatal("a refusal refuses after ten minutes")
	}
	// Success clears it.
	s.keepEnterRefusal("session", 7, dbmEnterRefusal{Code: "DBM_PRIVILEGED_USER", At: now})
	s.clearEnterRefusal("session", 7)
	if _, ok := s.lastEnterRefusal("session", 7, now); ok {
		t.Fatal("a cleared refusal is kept")
	}
	// The memory is bounded; the oldest goes first.
	for i := 0; i < dbmRefusalsMax+5; i++ {
		s.keepEnterRefusal(fmt.Sprint("s", i), int64(i), dbmEnterRefusal{Code: "DBM_CAP_ALL", At: now.Add(time.Duration(i) * time.Millisecond)})
	}
	if len(s.refusals) != dbmRefusalsMax {
		t.Fatalf("%d refusals kept", len(s.refusals))
	}
	if _, ok := s.lastEnterRefusal("s0", 0, now); ok {
		t.Fatal("the oldest refusal was not the one dropped")
	}
}

// A kept refusal the person cannot fix by pressing again refuses the next
// press until it is fixed (the main user's stored password changed).
func TestDBManagerPassRefusedUntilFixed(t *testing.T) {
	b := newDBMPartB(t)
	b.control.setAnswer(func(dbmControlGot) string {
		return dbmJSONAnswer("422 Unprocessable Entity", `{"error":{"code":"password_refused","message":"words"}}`)
	})
	answer := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
	if entered := b.enter(answer.Pass, doorCustomerID, nil, nil); dbmAnswerCode(entered) != string(dbmCodePasswordRefused) {
		t.Fatalf("enter: %d %s", entered.Code, dbmAnswerCode(entered))
	}
	prepares := b.agent.count("DBManager.Prepare")
	again := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, "")
	if again.Code != http.StatusConflict || dbmPassCode(again) != string(dbmCodePasswordRefused) || b.agent.count("DBManager.Prepare") != prepares {
		t.Fatalf("second press: %d %s", again.Code, dbmPassCode(again))
	}
	// Another database of the same session is not refused by it.
	b.pass(t, doorCustomerID, dbmTDomain, dbmTPG)
	sealed, err := b.panel.secrets.Encrypt(dbmTestPassword + " changed")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.panel.db.GetDB().Exec(`UPDATE database_users SET password = ? WHERE id = ?`, sealed, dbmTMariaUser); err != nil {
		t.Fatal(err)
	}
	b.control.setAnswer(func(dbmControlGot) string { return dbmJSONAnswer("201 Created", `{"connection":"c-1"}`) })
	fixed := b.pass(t, doorCustomerID, dbmTDomain, dbmTMaria)
	dbmStartCodeOf(t, b.enter(fixed.Pass, doorCustomerID, nil, nil))
	if _, kept := b.panel.dbManager.lastEnterRefusal(dbToolsHash(b.tokens[doorCustomerID]), dbmTMaria, time.Now()); kept {
		t.Fatal("an Open that succeeded left the refusal")
	}
}
