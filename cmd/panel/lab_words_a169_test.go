package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// The words side of the fix round after the check on real systems of 14
// December 2026 (alpha.169).

// The lab's S2: with the database server's socket out of reach, a customer
// and a reseller read who puts it right in plain words, with no socket and
// no Components page (which they cannot open); the administrator keeps the
// detail.
func TestDBMEngineSocketWordsByReader(t *testing.T) {
	reader := dbmWordsAs(dbmCodeEngineSocket, 0, false)
	for i, words := range bothWords(reader) {
		for _, technical := range []string{"socket", "soket", "Components", "Bileşenler"} {
			if strings.Contains(words, technical) {
				t.Fatalf("a customer's words (%d) name %q: %s", i, technical, words)
			}
		}
	}
	if !strings.Contains(reader["en"], "Your provider (the server's administrator) puts it right") ||
		!strings.Contains(reader["tr"], "Bunu sağlayıcınız (sunucunun yöneticisi) düzeltir") {
		t.Fatalf("a customer is not told who puts it right: %q", reader)
	}
	admin := dbmWordsAs(dbmCodeEngineSocket, 0, true)
	if !strings.Contains(admin["en"], "socket") || !strings.Contains(admin["en"], "Components") || !strings.Contains(admin["tr"], "soketine") {
		t.Fatalf("the administrator lost the detail: %q", admin)
	}
}

// The lab's D4: turning the tool off did not close an open window; the window
// kept its last page and said that its request got no answer. The confirm
// says what is seen.
func TestDBMRemovalNoteSaysWhatAnOpenWindowShows(t *testing.T) {
	if strings.Contains(dbmRemovalNote["en"], "closes") || strings.Contains(dbmRemovalNote["tr"], "kapatır") {
		t.Fatalf("the note says the windows close: %+v", dbmRemovalNote)
	}
	if !strings.Contains(dbmRemovalNote["en"], "keeps its last page") || !strings.Contains(dbmRemovalNote["en"], "gets no answer") ||
		!strings.Contains(dbmRemovalNote["tr"], "son sayfasını") || !strings.Contains(dbmRemovalNote["tr"], "yanıt almaz") {
		t.Fatalf("the note does not say what an open window shows: %+v", dbmRemovalNote)
	}
}

// The lab's F11: a transfer's file access step met a stopped Agent and its
// reason said to finish the panel update. A management service that does not
// answer is said as such, without the dial's own words; the update sentence
// stays for an Agent that lacks file access (a real update not finished).
func TestTransferRotationAgentNotAnsweringIsNotAnUpdate(t *testing.T) {
	for name, c := range map[string]struct {
		err        error
		want, deny []string
	}{
		"not answering": {
			err:  fmt.Errorf("%w (dial unix /run/celikpanel/agent.sock: connect: connection refused)", errRotationAgentSilent),
			want: []string{"management service is not answering", "administrator starts it again", "Retry goes on from this step"},
			deny: []string{"panel update", "dial", "agent.sock", "Agent"},
		},
		"update not finished": {
			err:  errFileAccessAgentUpgrade,
			want: []string{"finish the panel update, then retry"},
			deny: []string{"not answering"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newRotationFixture(t)
			f.native.stateErr = c.err
			f.transfer(t, "rotate-a169-f11", "")
			f.run(t)
			if f.opState(t) != "failed" {
				t.Fatalf("operation %s steps %v", f.opState(t), f.steps(t))
			}
			list := f.do(t, 9706, http.MethodGet, transferRequestsPath, "")
			var body struct {
				Requests []transferRow `json:"requests"`
			}
			if err := json.Unmarshal(list.Body.Bytes(), &body); err != nil || len(body.Requests) != 1 || body.Requests[0].Rotation == nil {
				t.Fatalf("new owner's view: %s %v", list.Body.String(), err)
			}
			g := body.Requests[0].Rotation.Guidance
			if g.Result != "prerequisite" {
				t.Fatalf("result %q", g.Result)
			}
			for _, want := range c.want {
				if !strings.Contains(g.Reason, want) {
					t.Fatalf("reason lacks %q: %s", want, g.Reason)
				}
			}
			for _, deny := range c.deny {
				if strings.Contains(g.Reason, deny) {
					t.Fatalf("reason says %q: %s", deny, g.Reason)
				}
			}
		})
	}
}
