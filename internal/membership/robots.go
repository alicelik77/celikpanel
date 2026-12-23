package membership

// Robots at the door of the two forms that make this service write to an address nobody has
// confirmed: register and resend. Each such mail goes to somebody who may never have asked, so
// the page must have run its script (a short silent computation, required), have been open for a
// moment, and carry a ticket of this program for this form and this session that was not used
// before. A field no person sees must stay empty. Behind that stands a total limit
// (Service.strangerMail) whatever a robot is willing to compute.
//
// Model: bioexamine internal/platform/httpserver/proof_of_work.go (order of the checks, a token
// is spent only after everything else passed, a full list refuses) and this repository's support
// form (support/ticket.go and assets/work.js: the ticket's form, several small answers), read
// 22 December 2026.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	ErrRobotCheck Problem = "robot_check"

	ticketLife  = 30 * time.Minute
	ticketLeast = 3 * time.Second // nobody fills in the form sooner; the script waits for it
	workParts   = 8               // several small answers take a steadier time than one large one
	workBits    = 15              // each; together about 260,000 hashes, under a second in a browser
	trapField   = "website"
	robotScript = "check.js" // action= of the script, page and worker in one
)

//go:embed check.js
var checkScript []byte

// guardedForms are the forms that can write to an unconfirmed address.
var guardedForms = map[string]bool{"register": true, "resend": true}

// tickets gives out and takes back tickets. The key lives as long as the process: a restart
// makes the open pages ask once more, and no list of used ones has to survive it.
type tickets struct {
	mu   sync.Mutex
	key  [32]byte
	made bool
	used map[string]time.Time // nonce of a used ticket: when it would have ended
}

const mostUsedTickets = 20000

func (t *tickets) mac(form, session, body string) string {
	t.mu.Lock()
	if !t.made {
		_, _ = rand.Read(t.key[:]) // never fails (crypto/rand)
		t.made = true
	}
	m := hmac.New(sha256.New, t.key[:])
	t.mu.Unlock()
	m.Write([]byte("form-ticket\x00" + form + "\x00" + session + "\x00" + body))
	return hex.EncodeToString(m.Sum(nil))
}

// issue makes a ticket: "nonce.time.signature", the time in milliseconds. Nothing is kept.
func (t *tickets) issue(form, session string, now time.Time) string {
	body := randomHex(16) + "." + strconv.FormatInt(now.UnixMilli(), 10)
	return body + "." + t.mac(form, session, body)
}

// redeem says whether the ticket and its work let one form through, and uses it up if so. A
// wrong answer or a form sent too soon uses up nothing.
func (t *tickets) redeem(form, session, ticket, work string, now time.Time) bool {
	parts := strings.Split(ticket, ".")
	if len(ticket) > 200 || len(parts) != 3 {
		return false
	}
	if !hmac.Equal([]byte(parts[2]), []byte(t.mac(form, session, parts[0]+"."+parts[1]))) {
		return false
	}
	at, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return false
	}
	end := time.UnixMilli(at).Add(ticketLife)
	if now.Sub(time.UnixMilli(at)) < ticketLeast || !now.Before(end) || !workDone(parts[0], work) {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, used := t.used[parts[0]]; used {
		return false
	}
	if len(t.used) >= mostUsedTickets {
		for nonce, end := range t.used {
			if !now.Before(end) {
				delete(t.used, nonce)
			}
		}
		if len(t.used) >= mostUsedTickets {
			return false // forgetting one that still counts would let it be used again
		}
	}
	if t.used == nil {
		t.used = map[string]time.Time{}
	}
	t.used[parts[0]] = end
	return true
}

// workDone checks the answers "n0,n1,...": SHA-256("nonce:i:n") begins with workBits zero bits.
func workDone(nonce, work string) bool {
	if len(work) > workParts*21 {
		return false
	}
	answers := strings.Split(work, ",")
	if len(answers) != workParts {
		return false
	}
	for i, a := range answers {
		n, err := strconv.ParseUint(a, 10, 64)
		if err != nil || strconv.FormatUint(n, 10) != a {
			return false
		}
		sum := sha256.Sum256([]byte(nonce + ":" + strconv.Itoa(i) + ":" + a))
		if binary.BigEndian.Uint32(sum[:4])>>(32-workBits) != 0 {
			return false
		}
	}
	return true
}

// The most mails to unconfirmed addresses, all visitors together. Reached, only signing up
// waits: members' own mails (reset, changed) and everything else go on.
const (
	strangerMailsPerHour = 20
	strangerMailsPerDay  = 60
	unconfirmedLife      = 3 * 86400 // seconds an account waits for its address to be confirmed
)

// strangerMail counts one mail to an address that may be unconfirmed. It is asked for every
// address alike, so that its refusal tells nothing about one.
func (s *Service) strangerMail() error {
	if err := s.Limit("stranger-mail-hour", strangerMailsPerHour, 3600); err != nil {
		return signUpClosed(err)
	}
	return signUpClosed(s.Limit("stranger-mail-day", strangerMailsPerDay, 86400))
}

// ErrSignUpClosed: strangerMail's limit is reached.
const ErrSignUpClosed Problem = "sign_up_closed"

func signUpClosed(err error) error {
	if err == ErrRateLimited {
		return ErrSignUpClosed
	}
	return err
}
