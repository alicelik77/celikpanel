package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
)

// The panel's look in the database tool (25 December 2026; design
// docs/DBMANAGER-JOIN-DESIGN.md C.2, the amendment of that day).
//
// The panel page sends two words with the pass request: "look" (light or
// dark, already resolved when the person's choice follows the device) and
// "style". Both come from a browser, so they are untrusted text: the pass
// keeps one of the words listed here, written by this file, or nothing. What
// is not a listed word is left out and is never an error of the Open.
//
// CelikDBManager takes the two members from v0.1.0-beta.7 on; an earlier one
// refuses the whole registration that carries them. They are sent only when
// the Agent's last Prepare for the subscription named such a release (it
// names the release whose program it had just compared the installed file
// with). If the tool still answers unknown_field, the registration is sent
// once more without them.
//
// Panelin görünümü: tarayıcıdan gelen iki söz denetlenir, listede olmayan
// atlanır; yalnız onları tanıyan sürüme gönderilir.

var (
	dbmLooks  = []string{"light", "dark"}
	dbmStyles = []string{"celik", "sky", "forest", "amber"}
)

// dbmListedWord is the word of words that raw, a JSON value from a browser,
// spells exactly; "" for anything else (no value, null, another type, another
// case, spaces, a longer text). The answer is the list's own string, never
// the browser's.
func dbmListedWord(raw json.RawMessage, words []string) string {
	var sent string
	if json.Unmarshal(raw, &sent) != nil {
		return ""
	}
	for _, word := range words {
		if sent == word {
			return word
		}
	}
	return ""
}

// dbmToolVersion is a release of the tool this file can order: a final one or
// a beta. Any other version is not known to take the look.
var dbmToolVersion = regexp.MustCompile(`^v([0-9]{1,6})\.([0-9]{1,6})\.([0-9]{1,6})(?:-beta\.([0-9]{1,6}))?$`)

// dbmTakesLook: this release of the tool is known to be v0.1.0-beta.7 or
// later, the first that takes "look" and "style".
func dbmTakesLook(version string) bool {
	parts := dbmToolVersion.FindStringSubmatch(version)
	if parts == nil {
		return false
	}
	number := func(i int) int {
		n, _ := strconv.Atoi(parts[i])
		return n
	}
	if major, minor, patch := number(1), number(2), number(3); major != 0 || minor != 1 || patch != 0 {
		return major > 0 || minor > 0
	}
	return parts[4] == "" || number(4) >= 7
}

// lookForTool is the registration as it may be sent now: without the two
// members unless the subscription's last Prepare named a release that takes
// them.
func (s *dbManagerState) lookForTool(reg dbmRegistration) dbmRegistration {
	s.mu.Lock()
	tool := s.prepared[reg.Target.Subscription].tool
	s.mu.Unlock()
	if !dbmTakesLook(tool) {
		reg.Look, reg.Style = "", ""
	}
	return reg
}

// dbmUnknownField: the tool refused the registration for a member it does not
// take. It answers that before it reads any member's value, so nothing was
// registered and the binding is not used.
func dbmUnknownField(status int, data []byte) bool {
	var refused dbmControlErrorBody
	return status == http.StatusBadRequest && json.Unmarshal(data, &refused) == nil && refused.Error.Code == "unknown_field"
}
