package support

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"math/bits"
	"strconv"
	"strings"
	"time"
)

// A form ticket lets one report through. The page's script asks for it when the visitor begins to type;
// it is "nonce.time.signature", signed with the program's own key, valid for cfg.TicketLife and accepted
// once (Server.used). Nothing is kept for a ticket that is only given out.
//
// The ticket carries work for the visitor's computer: for each part i, a number n so that
// SHA-256("nonce:i:n") begins with WorkBits zero bits. One visitor does not notice it; a program that
// sends thousands of forms pays for every one.

var b64 = base64.RawURLEncoding

var (
	errTicket = errors.New("ticket")
	errWork   = errors.New("work")
)

func ticketMAC(key []byte, body string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("form-ticket:" + body))
	return m.Sum(nil)
}

func newTicket(key []byte, now time.Time) (ticket, nonce string) {
	raw := make([]byte, 16)
	_, _ = rand.Read(raw) // never fails (crypto/rand)
	nonce = b64.EncodeToString(raw)
	body := nonce + "." + strconv.FormatInt(now.Unix(), 10)
	return body + "." + b64.EncodeToString(ticketMAC(key, body)), nonce
}

// openTicket returns the nonce of a ticket this program signed and that has not expired.
func openTicket(key []byte, ticket string, now time.Time, life time.Duration) (string, error) {
	if len(ticket) > 200 {
		return "", errTicket
	}
	i := strings.LastIndexByte(ticket, '.')
	if i < 0 {
		return "", errTicket
	}
	body := ticket[:i]
	mac, err := b64.DecodeString(ticket[i+1:])
	if err != nil || subtle.ConstantTimeCompare(mac, ticketMAC(key, body)) != 1 {
		return "", errTicket
	}
	nonce, at, ok := strings.Cut(body, ".")
	sec, err := strconv.ParseInt(at, 10, 64)
	if !ok || err != nil {
		return "", errTicket
	}
	age := now.Sub(time.Unix(sec, 0))
	if age < -time.Minute || age >= life {
		return "", errTicket
	}
	return nonce, nil
}

func workHash(nonce string, part int, answer uint64) [32]byte {
	return sha256.Sum256([]byte(nonce + ":" + strconv.Itoa(part) + ":" + strconv.FormatUint(answer, 10)))
}

func zeroBits(sum [32]byte) int {
	n := 0
	for _, b := range sum {
		if b != 0 {
			return n + bits.LeadingZeros8(b)
		}
		n += 8
	}
	return n
}

// checkWork checks the answers "n0,n1,...".
func checkWork(nonce, work string, parts, wantBits int) error {
	if len(work) > parts*21 {
		return errWork
	}
	answers := strings.Split(work, ",")
	if len(answers) != parts {
		return errWork
	}
	for i, a := range answers {
		n, err := strconv.ParseUint(a, 10, 64)
		if err != nil || strconv.FormatUint(n, 10) != a || zeroBits(workHash(nonce, i, n)) < wantBits {
			return errWork
		}
	}
	return nil
}
