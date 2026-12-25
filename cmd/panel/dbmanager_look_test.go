package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/dbmanagerrelease"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The panel's look in the database tool (dbmanager_look.go): which words are
// taken from the browser, which tool they are sent to, the registration's
// bytes, and the one retry after unknown_field.

const dbmLookBothBody = `{"language":"en","look":"dark","style":"forest"}`

// dbmLookSent is a registration's look and style as the tool would read them;
// nil: the member is not in the body.
type dbmLookSent struct {
	Binding string  `json:"binding"`
	Look    *string `json:"look"`
	Style   *string `json:"style"`
}

func dbmReadLookSent(t *testing.T, body []byte) dbmLookSent {
	t.Helper()
	var sent dbmLookSent
	if err := json.Unmarshal(body, &sent); err != nil {
		t.Fatal(err)
	}
	return sent
}

func (s dbmLookSent) none() bool { return s.Look == nil && s.Style == nil }

func (s dbmLookSent) is(look, style string) bool {
	return s.Look != nil && *s.Look == look && s.Style != nil && *s.Style == style
}

// dbmPreparedAs makes the fake Agent name the installed tool's release.
func (b *dbmPartB) preparedAs(tool string) {
	b.agent.set(func(a *dbmFakeAgent) {
		a.prepare = func() (transport.DBManagerResponse, error) {
			answer := dbmTestPrepared()
			answer.Tool = tool
			return answer, nil
		}
	})
}

func (b *dbmPartB) enterWith(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := b.passRequest(doorCustomerID, "", http.MethodPost, dbmTDomain, dbmTMaria, body)
	var answer dbmPassAnswer
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &answer) != nil {
		t.Fatalf("pass with %s: %d %s", body, recorder.Code, dbmPassCode(recorder))
	}
	return b.enter(answer.Pass, doorCustomerID, nil, nil)
}

func TestDBManagerPassKeepsOnlyListedLookWords(t *testing.T) {
	read := func(body string) (dbmPassBody, bool) {
		return dbmReadPassBody(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	}
	for _, look := range []string{"light", "dark"} {
		if got, ok := read(`{"look":"` + look + `"}`); !ok || got != (dbmPassBody{look: look}) {
			t.Errorf("look %s: %+v %v", look, got, ok)
		}
	}
	for _, style := range []string{"celik", "sky", "forest", "amber"} {
		if got, ok := read(`{"language":"tr","style":"` + style + `"}`); !ok || got != (dbmPassBody{language: "tr", style: style}) {
			t.Errorf("style %s: %+v %v", style, got, ok)
		}
	}
	// Everything else is left out and is no error: the language still counts,
	// and the other member too.
	for _, value := range []string{`"Dark"`, `"DARK"`, `" dark"`, `"dark "`, `"dark\n"`, `"system"`, `"Sky"`, `"sky "`, `""`, `null`, `true`, `1`,
		`["dark"]`, `["sky"]`, `{"look":"dark"}`, `"dark\",\"idle\":\"1"`, `"dark\u0000"`, `"` + strings.Repeat("dark", 200) + `"`} {
		if got, ok := read(`{"language":"en","look":` + value + `,"style":"sky"}`); !ok || got != (dbmPassBody{language: "en", style: "sky"}) {
			t.Errorf("look %s: %+v %v", value, got, ok)
		}
		if got, ok := read(`{"language":"en","look":"dark","style":` + value + `}`); !ok || got != (dbmPassBody{language: "en", look: "dark"}) {
			t.Errorf("style %s: %+v %v", value, got, ok)
		}
	}
	// A look is no style and a style no look; a member of another name is
	// refused as before.
	if got, ok := read(`{"look":"sky","style":"dark"}`); !ok || got != (dbmPassBody{}) {
		t.Errorf("swapped: %+v %v", got, ok)
	}
	if _, ok := read(`{"look":"dark","theme":"dark"}`); ok {
		t.Error("an unknown member was accepted")
	}
}

func TestDBManagerLookGoesOnlyToAReleaseThatTakesIt(t *testing.T) {
	for version, want := range map[string]bool{
		"v0.1.0-beta.7": true, "v0.1.0-beta.8": true, "v0.1.0-beta.9": true, "v0.1.0-beta.10": true, "v0.1.0": true, "v0.1.1-beta.1": true,
		"v0.2.0-beta.1": true, "v1.0.0": true,
		"": false, "v0.1.0-beta.6": false, "v0.1.0-beta.1": false, "v0.0.9": false, "v0.1.0-alpha.9": false, "v0.1.0-beta": false,
		"v0.1.0-beta.7x": false, "0.1.0-beta.7": false, " v0.1.0-beta.7": false, "v0.1.0-beta.7\n": false, "unknown": false,
	} {
		if dbmTakesLook(version) != want {
			t.Errorf("%q: %v", version, !want)
		}
	}
	// The release this source carries takes it, and its version is one the
	// panel can order.
	raw, err := os.ReadFile(filepath.Join("..", "..", "deploy", "dbmanager", "PIN"))
	if err != nil {
		t.Fatal(err)
	}
	if pin, err := dbmanagerrelease.ParsePin(raw); err != nil || !dbmTakesLook(pin.Version) {
		t.Fatalf("the pinned %s is not known to take the look: %v", pin.Version, err)
	}
}

// Through the pass route, the enter and the control socket.
func TestDBManagerEnterRegistersInThePanelsLook(t *testing.T) {
	for _, c := range []struct {
		name, tool, body string
		look, style      string
	}{
		{"both", "v0.1.0-beta.9", dbmLookBothBody, "dark", "forest"},
		{"look alone", "v0.1.0-beta.7", `{"look":"light"}`, "light", ""},
		{"style alone", "v0.1.0-beta.7", `{"style":"celik","look":"system"}`, "", "celik"},
		{"nothing asked", "v0.1.0-beta.9", `{"language":"en"}`, "", ""},
		{"nothing listed", "v0.1.0-beta.9", `{"look":["dark"],"style":null}`, "", ""},
		{"an older tool", "v0.1.0-beta.6", dbmLookBothBody, "", ""},
		{"an Agent that does not say", "", dbmLookBothBody, "", ""},
		{"a version the panel cannot read", "beta.9", dbmLookBothBody, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := newDBMPartB(t)
			b.preparedAs(c.tool)
			dbmStartCodeOf(t, b.enterWith(t, c.body))
			got := b.control.received()
			if len(got) != 1 {
				t.Fatalf("%d registrations", len(got))
			}
			sent := dbmReadLookSent(t, got[0].body)
			if (sent.Look != nil) != (c.look != "") || (sent.Style != nil) != (c.style != "") ||
				c.look != "" && *sent.Look != c.look || c.style != "" && *sent.Style != c.style {
				t.Fatalf("sent %s", got[0].body[bytes.LastIndex(got[0].body, []byte(`"connections"`)):])
			}
		})
	}
}

// A Prepare that runs again before the send decides anew.
func TestDBManagerLookFollowsTheLastPrepare(t *testing.T) {
	b := newDBMPartB(t)
	b.control.present.Store(false)
	b.agent.set(func(a *dbmFakeAgent) {
		a.prepare = func() (transport.DBManagerResponse, error) {
			answer := dbmTestPrepared()
			answer.Tool = "v0.1.0-beta.9"
			if a.count("DBManager.Prepare") >= 2 {
				b.control.present.Store(true)
				answer.Tool = "v0.1.0-beta.6"
			}
			return answer, nil
		}
	})
	dbmStartCodeOf(t, b.enterWith(t, dbmLookBothBody))
	if got := b.control.received(); len(got) != 1 || !dbmReadLookSent(t, got[0].body).none() {
		t.Fatal("the look went to a tool the last Prepare named as older")
	}
}

func TestDBManagerUnknownFieldIsRetriedOnceWithoutTheLook(t *testing.T) {
	unknown := dbmJSONAnswer("400 Bad Request", `{"error":{"code":"unknown_field","message":"words"}}`)
	t.Run("the tool takes the second", func(t *testing.T) {
		b := newDBMPartB(t)
		b.preparedAs("v0.1.0-beta.9")
		b.control.setAnswer(func(got dbmControlGot) string {
			if !dbmReadLookSent(t, got.body).none() {
				return unknown
			}
			return dbmJSONAnswer("201 Created", `{"connection":"c-1"}`)
		})
		entered := b.enterWith(t, dbmLookBothBody)
		dbmStartCodeOf(t, entered)
		got := b.control.received()
		if len(got) != 2 {
			t.Fatalf("%d registrations", len(got))
		}
		first, second := dbmReadLookSent(t, got[0].body), dbmReadLookSent(t, got[1].body)
		if !first.is("dark", "forest") || !second.none() || first.Binding != second.Binding {
			t.Fatal("the retry is not the same registration without the look")
		}
		// But for the two members the bodies are the same bytes.
		if string(got[0].body) != strings.TrimSuffix(string(got[1].body), "}")+`,"look":"dark","style":"forest"}` {
			t.Fatal("the retry changed more than the two members")
		}
		if b.liveWindows() != 1 || b.fakes.endCount() != 0 || b.agent.count("DBManager.Prepare") != 1 {
			t.Fatal("the window is not simply open")
		}
		if _, kept := b.panel.dbManager.lastEnterRefusal(dbToolsHash(b.tokens[doorCustomerID]), dbmTMaria, time.Now()); kept {
			t.Fatal("the card shows a refusal")
		}
	})
	t.Run("the tool refuses the second too", func(t *testing.T) {
		b := newDBMPartB(t)
		b.preparedAs("v0.1.0-beta.9")
		b.control.setAnswer(func(dbmControlGot) string { return unknown })
		if entered := b.enterWith(t, dbmLookBothBody); dbmAnswerCode(entered) != string(dbmCodePanelToolDisagree) || len(b.control.received()) != 2 {
			t.Fatalf("%s after %d registrations", dbmAnswerCode(entered), len(b.control.received()))
		}
	})
	t.Run("without the look there is no second", func(t *testing.T) {
		b := newDBMPartB(t)
		b.preparedAs("v0.1.0-beta.9")
		b.control.setAnswer(func(dbmControlGot) string { return unknown })
		if entered := b.enterWith(t, `{"language":"en"}`); dbmAnswerCode(entered) != string(dbmCodePanelToolDisagree) || len(b.control.received()) != 1 {
			t.Fatalf("%s after %d registrations", dbmAnswerCode(entered), len(b.control.received()))
		}
	})
	t.Run("another refusal is not retried", func(t *testing.T) {
		b := newDBMPartB(t)
		b.preparedAs("v0.1.0-beta.9")
		b.control.setAnswer(func(dbmControlGot) string {
			return dbmJSONAnswer("422 Unprocessable Entity", `{"error":{"code":"password_refused","message":"words"}}`)
		})
		if entered := b.enterWith(t, dbmLookBothBody); dbmAnswerCode(entered) != string(dbmCodePasswordRefused) || len(b.control.received()) != 1 {
			t.Fatalf("%s after %d registrations", dbmAnswerCode(entered), len(b.control.received()))
		}
	})
	t.Run("the second runs under the first's deadline", func(t *testing.T) {
		old := dbmRegisterDeadline
		dbmRegisterDeadline = 600 * time.Millisecond
		t.Cleanup(func() { dbmRegisterDeadline = old })
		b := newDBMPartB(t)
		b.preparedAs("v0.1.0-beta.9")
		b.control.setAnswer(func(got dbmControlGot) string {
			if dbmReadLookSent(t, got.body).none() {
				return "" // held without an answer
			}
			time.Sleep(400 * time.Millisecond)
			return unknown
		})
		begun := time.Now()
		entered := b.enterWith(t, dbmLookBothBody)
		if took := time.Since(begun); took > 950*time.Millisecond {
			t.Fatalf("two deadlines: %s", took)
		}
		got := b.control.received()
		if dbmAnswerCode(entered) != string(dbmCodeStartUnknown) || len(got) != 2 {
			t.Fatalf("%s after %d registrations", dbmAnswerCode(entered), len(got))
		}
		// Its result is unknown, so its binding is ended.
		if !b.fakes.endedBinding(dbmReadLookSent(t, got[1].body).Binding) {
			t.Fatal("the binding of the unknown second was not ended")
		}
	})
	t.Run("nothing is sent again once a stop is owed", func(t *testing.T) {
		b := newDBMPartB(t)
		b.preparedAs("v0.1.0-beta.9")
		b.control.setAnswer(func(dbmControlGot) string {
			state := &b.panel.dbManager
			state.mu.Lock()
			state.subLocked(dbmTestSubscription).stop = &dbmStopMark{kind: dbmStopSafety, since: time.Now()}
			state.mu.Unlock()
			return unknown
		})
		if entered := b.enterWith(t, dbmLookBothBody); dbmAnswerCode(entered) != string(dbmCodeStopPending) || len(b.control.received()) != 1 {
			t.Fatalf("%s after %d registrations", dbmAnswerCode(entered), len(b.control.received()))
		}
	})
	t.Run("nothing is sent again once the tool is being turned off", func(t *testing.T) {
		b := newDBMPartB(t)
		b.preparedAs("v0.1.0-beta.9")
		b.control.setAnswer(func(dbmControlGot) string {
			b.panel.dbManager.shut.Store(true)
			return unknown
		})
		if entered := b.enterWith(t, dbmLookBothBody); dbmAnswerCode(entered) != string(dbmCodeOpenAgain) || len(b.control.received()) != 1 {
			t.Fatalf("%s after %d registrations", dbmAnswerCode(entered), len(b.control.received()))
		}
	})
}

// The bytes with the members: after "connections", each without the other,
// nothing before them changed, and the slice still never grows.
func TestDBManagerRegistrationBodyWithTheLook(t *testing.T) {
	k := bytes.Repeat([]byte{1}, 32)
	reg := dbmRegistration{
		Target:  dbmTarget{Database: "shop", User: "shop_user", Engine: "postgresql", Port: 5432},
		Binding: strings.Repeat("A", 43), Origin: "https://panel.example.test:1925", ReturnLink: "https://panel.example.test:1923/databases",
		PanelSessionHash: "session-hash", UserID: 9723, Language: "en", Idle: 1920, Life: 86400,
	}
	names := []string{"shop"}
	plain := strings.TrimSuffix(string(dbmRegistrationBody(k, reg, "fake", names)), "}")
	if !strings.HasSuffix(plain, `"connections":2`) {
		t.Fatal("a registration without the look does not end as before")
	}
	for _, c := range []struct{ look, style, tail string }{
		{"dark", "", `,"look":"dark"}`}, {"", "amber", `,"style":"amber"}`}, {"light", "forest", `,"look":"light","style":"forest"}`},
	} {
		with := reg
		with.Look, with.Style = c.look, c.style
		body := dbmRegistrationBody(k, with, "fake", names)
		if string(body) != plain+c.tail {
			t.Errorf("%s %s: another body", c.look, c.style)
		}
		if size := dbmRegistrationBodySize(with, dbmOpaque(k, "cdm/panel_session", "session-hash"), dbmOpaque(k, "cdm/account", "9723"), "fake", names); cap(body) != size {
			t.Errorf("%s %s: the body grew (%d of %d)", c.look, c.style, cap(body), size)
		}
	}
}
