package main

import (
	"encoding/json"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/languages"
)

// The database tool door's codes and words (slice S2b, part A; design B.10,
// B.11, G.4). Every code is either PASSING (sent only as 429, or as 503 with
// Retry-After: the screens show it in place and the window lives) or OVER
// (any other status: the door ended the window the request named before it
// wrote the answer). dbmCodePassing is the one list of the passing codes; a
// test holds every answer the door writes to it (dbmanager_door_test.go).
//
// Each page says what happened, who acts and the next step, in English and
// Turkish saying the same, or in the one further language the browser asks
// for (writePageLanguages). The cause is named only to the screens' own
// navigation (Sec-Fetch-Site: same-origin); any other request reads the
// generic sentence.

type dbmCode string

const (
	// The generic page: no window, an unknown or spent start code, a key the
	// door does not know, a request that is not the screens' own navigation.
	dbmCodeOpenAgain dbmCode = "DBM_OPEN_AGAIN"
	dbmCodeStart     dbmCode = "DBM_START"

	// Ends (OVER).
	dbmCodeIdle          dbmCode = "DBM_ENDED_IDLE"
	dbmCodeSignedOut     dbmCode = "DBM_ENDED_SIGNED_OUT"
	dbmCodeLogInAs       dbmCode = "DBM_ENDED_LOG_IN_AS"
	dbmCodeReturn        dbmCode = "DBM_ENDED_RETURN"
	dbmCodeAddress       dbmCode = "DBM_ENDED_ADDRESS"
	dbmCodeReplaced      dbmCode = "DBM_ENDED_REPLACED"
	dbmCodeOldest        dbmCode = "DBM_ENDED_OLDEST"
	dbmCodeDeleted       dbmCode = "DBM_ENDED_DELETED"
	dbmCodePassword      dbmCode = "DBM_ENDED_PASSWORD"
	dbmCodeSuspended     dbmCode = "DBM_ENDED_SUSPENDED"
	dbmCodeTurnedOff     dbmCode = "DBM_ENDED_TURNED_OFF"
	dbmCodeSubSuspended  dbmCode = "DBM_ENDED_SUBSCRIPTION_SUSPENDED"
	dbmCodeStopped       dbmCode = "DBM_ENDED_STOPPED"
	dbmCodeLicence       dbmCode = "DBM_ENDED_LICENCE"
	dbmCodeNotReachable  dbmCode = "DBM_ENDED_NOT_REACHABLE"
	dbmCodeTeamMember    dbmCode = "DBM_ENDED_TEAM_MEMBER"
	dbmCodeAddressList   dbmCode = "DBM_ENDED_ADDRESS_LIST"
	dbmCodeRefused       dbmCode = "DBM_ENDED_REFUSED"
	dbmCodeOtherSignin   dbmCode = "DBM_ENDED_OTHER_SIGNIN"
	dbmCodeNoPanelCookie dbmCode = "DBM_ENDED_NO_PANEL_COOKIE"
	dbmCodeTooLarge      dbmCode = "DBM_ENDED_TOO_LARGE"
	dbmCodeNotFound      dbmCode = "DBM_NOT_FOUND"
	dbmCodeMethod        dbmCode = "DBM_METHOD"
	dbmCodeCrossSite     dbmCode = "DBM_CROSS_SITE"
	dbmCodeServiceWorker dbmCode = "DBM_SERVICE_WORKER"
	dbmCodeUpgrade       dbmCode = "DBM_UPGRADE"
	dbmCodePresence      dbmCode = "DBM_PRESENCE"
	dbmCodePass          dbmCode = "DBM_PASS"
	dbmCodeEnterRefused  dbmCode = "DBM_ENTER_REFUSED"

	// dbmCodeToolChanging: a window ended when a removal of the tool began
	// (fix round 2: true also when the removal then fails and the tool
	// stays). OVER.
	dbmCodeToolChanging dbmCode = "DBM_ENDED_TOOL_CHANGING"

	// Refusals of an Open at enter (slice S2b part B; design C.7, G.3, G.4):
	// the target function, the limits and the tool's registration answers.
	// Each is OVER for the page that met it (no window was made live).
	dbmCodeNotYours           dbmCode = "DBM_NOT_YOURS"
	dbmCodeSuspendedSub       dbmCode = "DBM_SUSPENDED"
	dbmCodeNoPassword         dbmCode = "DBM_NO_PASSWORD"
	dbmCodeNotLocal           dbmCode = "DBM_NOT_LOCAL"
	dbmCodeEngineDown         dbmCode = "DBM_ENGINE_DOWN"
	dbmCodeEngineSocket       dbmCode = "DBM_ENGINE_SOCKET"
	dbmCodeLifeTooShort       dbmCode = "DBM_LIFE_TOO_SHORT"
	dbmCodePasswordRefused    dbmCode = "DBM_PASSWORD_REFUSED"
	dbmCodePrivilegedUser     dbmCode = "DBM_PRIVILEGED_USER"
	dbmCodeNoPasswordCheck    dbmCode = "DBM_NO_PASSWORD_CHECK"
	dbmCodeDatabaseNotListed  dbmCode = "DBM_DATABASE_NOT_LISTED"
	dbmCodeTooManyConnections dbmCode = "DBM_TOO_MANY_CONNECTIONS"
	dbmCodeCapOwn             dbmCode = "DBM_CAP_OWN"
	dbmCodeCapAll             dbmCode = "DBM_CAP_ALL"
	dbmCodePanelToolDisagree  dbmCode = "DBM_PANEL_TOOL_DISAGREE"
	dbmCodeInternal           dbmCode = "DBM_INTERNAL"
	dbmCodeEngineUnreachable  dbmCode = "DBM_ENGINE_UNREACHABLE"
	dbmCodeSignInSlow         dbmCode = "DBM_SIGN_IN_SLOW"
	dbmCodeSignInFailed       dbmCode = "DBM_SIGN_IN_FAILED"
	dbmCodeEndedWhileOpening  dbmCode = "DBM_ENDED_WHILE_OPENING"
	dbmCodeDidNotStart        dbmCode = "DBM_DID_NOT_START"
	dbmCodeControlRefused     dbmCode = "DBM_CONTROL_REFUSED"

	// dbmCodePlatformRefused: the panel's own call policy does not let it
	// start or stop services on this server's system (fix round 1).
	dbmCodePlatformRefused dbmCode = "DBM_PLATFORM_REFUSED"

	// Passing. DBM_BUSY: the Opens waiting for one subscription's preparation
	// are at their bound; DBM_BUSY_OTHERS: the tool is being prepared for as
	// many other subscriptions as it prepares at once (fix round 2: its own
	// code, so each has its one row and its own true words).
	dbmCodeBusy             dbmCode = "DBM_BUSY"
	dbmCodeBusyOthers       dbmCode = "DBM_BUSY_OTHERS"
	dbmCodeStartUnknown     dbmCode = "DBM_START_UNKNOWN"
	dbmCodeTooMany          dbmCode = "DBM_TOO_MANY"
	dbmCodeCheckUnavailable dbmCode = "DBM_CHECK_UNAVAILABLE"
	dbmCodeNotAnswering     dbmCode = "DBM_NOT_ANSWERING"
	dbmCodeBadAnswer        dbmCode = "DBM_BAD_ANSWER"
	dbmCodeNotAvailable     dbmCode = "DBM_NOT_AVAILABLE"
	dbmCodeDoorFault        dbmCode = "DBM_DOOR_FAULT"
)

// dbmCodePassing are the passing codes and their one status each.
var dbmCodePassing = map[dbmCode]int{
	dbmCodeBusy:             http.StatusServiceUnavailable,
	dbmCodeBusyOthers:       http.StatusServiceUnavailable,
	dbmCodeStartUnknown:     http.StatusServiceUnavailable,
	dbmCodeTooMany:          http.StatusTooManyRequests,
	dbmCodeCheckUnavailable: http.StatusServiceUnavailable,
	dbmCodeNotAnswering:     http.StatusServiceUnavailable,
	dbmCodeBadAnswer:        http.StatusServiceUnavailable,
	dbmCodeNotAvailable:     http.StatusServiceUnavailable,
	dbmCodeDoorFault:        http.StatusServiceUnavailable,
}

// dbmGeneralStatus is the one status of the general code for a reader who is
// not the administrator, whatever the cause behind it (fix round 2 of S3,
// decision 4): a refusal, sent without Retry-After, so neither the status nor
// the headers tell one cause from another.
const dbmGeneralStatus = http.StatusConflict

// dbmStatusPassing: the status lets the window live (the one rule).
func dbmStatusPassing(status int, retryAfter string) bool {
	return status == http.StatusTooManyRequests || (status == http.StatusServiceUnavailable && retryAfter != "")
}

var dbmGeneric = languages.In("dbm.generic")

// dbmWords are the page's sentences ({n}: minutes).
var dbmWords = map[dbmCode]languages.Words{
	dbmCodeOpenAgain:        dbmGeneric,
	dbmCodeStart:            languages.In("dbm.page.start"),
	dbmCodeIdle:             languages.In("dbm.page.idle"),
	dbmCodeSignedOut:        dbToolsWords[dbToolsReasonSignedOut],
	dbmCodeLogInAs:          dbToolsWords[dbToolsReasonEndedLogInAs],
	dbmCodeReturn:           dbToolsWords[dbToolsReasonEndedReturn],
	dbmCodeAddress:          languages.In("dbm.page.address"),
	dbmCodeReplaced:         languages.In("dbm.page.replaced"),
	dbmCodeOldest:           languages.In("dbm.page.oldest"),
	dbmCodeDeleted:          languages.In("dbm.page.deleted"),
	dbmCodePassword:         languages.In("dbm.page.password"),
	dbmCodeSuspended:        languages.In("dbm.page.suspended"),
	dbmCodeTurnedOff:        languages.In("dbm.page.turnedOff"),
	dbmCodeSubSuspended:     languages.In("dbm.page.subSuspended"),
	dbmCodeStopped:          languages.In("dbm.page.stopped"),
	dbmCodeLicence:          languages.In("dbm.page.licence"),
	dbmCodeNotReachable:     languages.In("dbm.page.notReachable"),
	dbmCodeToolChanging:     languages.In("dbm.page.toolChanging"),
	dbmCodeTeamMember:       languages.In("dbm.page.teamMember"),
	dbmCodeAddressList:      languages.In("dbm.page.addressList"),
	dbmCodeRefused:          languages.In("dbm.page.refused"),
	dbmCodeOtherSignin:      languages.In("dbm.page.otherSignin"),
	dbmCodeNoPanelCookie:    languages.In("dbm.page.noPanelCookie"),
	dbmCodeTooLarge:         languages.In("dbm.page.tooLarge"),
	dbmCodeNotFound:         languages.In("dbm.page.notFound"),
	dbmCodeMethod:           languages.In("dbm.page.method"),
	dbmCodeCrossSite:        languages.In("dbm.page.crossSite"),
	dbmCodeServiceWorker:    languages.In("dbm.page.serviceWorker"),
	dbmCodeUpgrade:          languages.In("dbm.page.upgrade"),
	dbmCodePresence:         languages.In("dbm.page.presence"),
	dbmCodePass:             languages.In("dbm.page.pass"),
	dbmCodeEnterRefused:     languages.In("dbm.page.enterRefused"),
	dbmCodeBusy:             languages.In("dbm.page.busy"),
	dbmCodeBusyOthers:       languages.In("dbm.page.busyOthers"),
	dbmCodeTooMany:          languages.In("dbm.page.tooMany"),
	dbmCodeCheckUnavailable: languages.In("dbm.page.checkUnavailable"),
	dbmCodeNotAnswering:     languages.In("dbm.page.notAnswering"),
	dbmCodeBadAnswer:        languages.In("dbm.page.badAnswer"),
	// Fix round 1 of S3 (decision 4): the one code every reader but the
	// administrator receives for a cause only the administrator reads, with
	// the general sentence (the administrator's copy: dbmAdminWords).
	dbmCodeNotAvailable: languages.In("dbm.page.notAvailable"),
	dbmCodeDoorFault:    languages.In("dbm.page.doorFault"),
}

// dbmEnterWords are the words of design G.3 for each state that arises at
// enter (and, for the tool's answers G.3 has no state for, words of the same
// kind). Each page says what happened, who acts and the concrete next step in
// its own sentences (fix round 1: no shared ending that points elsewhere).
var dbmEnterWords = map[dbmCode]languages.Words{
	dbmCodeNotYours:     languages.In("dbm.enter.notYours"),
	dbmCodeSuspendedSub: languages.In("dbm.enter.suspendedSub"),
	dbmCodeNoPassword:   languages.In("dbm.enter.noPassword"),
	dbmCodeNotLocal:     languages.In("dbm.enter.notLocal"),
	dbmCodeEngineDown:   languages.In("dbm.enter.engineDown"),
	// The lab's S2: a customer and a reseller read no socket and no
	// Components page; the administrator's copy is in dbmAdminWords.
	dbmCodeEngineSocket:       languages.In("dbm.enter.engineSocket"),
	dbmCodeLifeTooShort:       languages.In("dbm.enter.lifeTooShort"),
	dbmCodePasswordRefused:    languages.In("dbm.enter.passwordRefused"),
	dbmCodePrivilegedUser:     languages.In("dbm.enter.privilegedUser"),
	dbmCodeNoPasswordCheck:    languages.In("dbm.enter.noPasswordCheck"),
	dbmCodeDatabaseNotListed:  languages.In("dbm.enter.databaseNotListed"),
	dbmCodeTooManyConnections: languages.In("dbm.enter.tooManyConnections"),
	dbmCodeCapOwn:             languages.In("dbm.enter.capOwn"),
	dbmCodeCapAll:             languages.In("dbm.enter.capAll"),
	dbmCodePanelToolDisagree:  languages.In("dbm.enter.panelToolDisagree"),
	dbmCodeInternal:           languages.In("dbm.enter.internal"),
	dbmCodeEngineUnreachable:  languages.In("dbm.enter.engineUnreachable"),
	dbmCodeSignInSlow:         languages.In("dbm.enter.signInSlow"),
	dbmCodeSignInFailed:       languages.In("dbm.enter.signInFailed"),
	dbmCodeEndedWhileOpening:  languages.In("dbm.enter.endedWhileOpening"),
	dbmCodeDidNotStart:        languages.In("dbm.enter.didNotStart"),
	dbmCodeControlRefused:     languages.In("dbm.enter.controlRefused"),
	dbmCodePlatformRefused:    languages.In("dbm.enter.platformRefused"),
	dbmCodeStartUnknown:       languages.In("dbm.enter.startUnknown"),

	// Part C (design G.3, the customer's words; G.4 for a refusal at enter):
	// a stop owed, the panel's start, and the Agent's states an Open can meet.
	dbmCodeStopPending:     languages.In("dbm.enter.stopPending"),
	dbmCodeStarting:        languages.In("dbm.enter.starting"),
	dbmCodeOff:             languages.In("dbm.enter.off"),
	dbmCodeInstalling:      dbmBeingTurned,
	dbmCodeRemoving:        dbmBeingTurned,
	dbmCodePreparing:       languages.In("dbm.enter.preparing"),
	dbmCodeNotHTTPS:        languages.In("dbm.enter.notHTTPS"),
	dbmCodeStopFailed:      dbmCannotOpenNow,
	dbmCodeNoScreens:       dbmCannotOpenNow,
	dbmCodePortInUse:       dbmCannotOpenNow,
	dbmCodePortSite:        dbmCannotOpenNow,
	dbmCodePortUnchecked:   dbmCannotOpenNow,
	dbmCodeStateUnknown:    dbmCannotOpenNow,
	dbmCodeProgramChanged:  dbmCannotOpenNow,
	dbmCodeProgramMissing:  dbmCannotOpenNow,
	dbmCodeNotCarried:      dbmCannotOpenNow,
	dbmCodeNoEngine:        dbmCannotOpenNow,
	dbmCodePartlyInstalled: dbmCannotOpenNow,
	dbmCodeStaticAccount:   dbmCannotOpenNow,
	dbmCodeBreaking:        dbmCannotOpenNow,

	// Part D fix round 1: the server cannot keep the tool away from the mail
	// ports, so it does not open PostgreSQL databases (the database works).
	dbmCodeNoMailBlock: languages.In("dbm.enter.noMailBlock"),
}

// dbmBeingTurned and dbmCannotOpenNow are design G.3's words for states the
// customer cannot act on ("as Port in use").
var (
	dbmBeingTurned   = languages.In("dbm.beingTurned")
	dbmCannotOpenNow = languages.In("dbm.cannotOpenNow")
)

// dbmAdminWords are the administrator's copies (fix round 2): where the
// everyone else's words say "tell the server's administrator", the
// administrator reads where to look on the server, the tool's unit names.
// They are given only to a page or answer of a window, enter or Open whose
// person is the administrator (dbmRefuseAs); every other reader, and the
// /.celikpanel/ended page that is rendered from its address alone, reads
// dbmWords.
var dbmAdminWords = map[dbmCode]languages.Words{
	dbmCodeEngineSocket:      languages.In("dbm.admin.engineSocket"),
	dbmCodeNotAvailable:      languages.In("dbm.admin.notAvailable"),
	dbmCodeNotReachable:      languages.In("dbm.admin.notReachable"),
	dbmCodePanelToolDisagree: languages.In("dbm.admin.panelToolDisagree"),
	dbmCodeDidNotStart:       languages.In("dbm.admin.didNotStart"),
	dbmCodeNoMailBlock:       languages.In("dbm.admin.noMailBlock"),
	dbmCodeControlRefused:    languages.In("dbm.admin.controlRefused"),
}

// dbmAdminUnitWords are the administrator's copies of dbmAdminWords where the
// door knows the subscription (fix round 3, D3): they name the real units,
// {sub} being the subscription's number, in place of "@N, where N is the
// subscription's number". Where the door does not know it, dbmAdminWords
// stay; nobody but the administrator reads a unit name.
var dbmAdminUnitWords = map[dbmCode]languages.Words{
	dbmCodeNotReachable:      languages.In("dbm.adminUnit.notReachable"),
	dbmCodePanelToolDisagree: languages.In("dbm.adminUnit.panelToolDisagree"),
	dbmCodeDidNotStart:       languages.In("dbm.adminUnit.didNotStart"),
	dbmCodeControlRefused:    languages.In("dbm.adminUnit.controlRefused"),
}

// dbmSentHoldWords are the words of a hold of these codes whose request was,
// or may have been, handed to the tool (X-CelikPanel-Door-Sent: 1; alpha.169
// lab, part 3): the tool's answer did not come back, so whether the request
// was done is not known (D-024: an unknown result is not "nothing
// happened"), and the person looks at the result before sending it again.
// The same words for every reader. A hold with "0" keeps dbmWords.
var dbmSentHoldWords = map[dbmCode]languages.Words{
	dbmCodeNotAnswering: languages.In("dbm.sentHold.notAnswering"),
	dbmCodeBadAnswer:    languages.In("dbm.sentHold.badAnswer"),
}

// dbmAnswerWords is the one place the words of the door's refusal or hold
// being written to w are chosen: a hold the door's writer marks "1"
// (dbmAnswerMark, the same reading that writes the header) reads
// dbmSentHoldWords where its code has them; every other answer reads the
// code's words for its reader (dbmWordsOf). Call it once the answer's headers
// (the door's mark, Retry-After) are set.
func dbmAnswerWords(w http.ResponseWriter, status int, code dbmCode, minutes int, admin bool, subscription int64) languages.Words {
	if sent, ok := dbmSentHoldWords[code]; ok && dbmAnswerMark(w, status) == "1" {
		return sent
	}
	return dbmWithoutHoles(code, dbmWordsOf(code, minutes, admin, subscription))
}

// dbmCannotOpenNowAdmin is dbmCannotOpenNow's administrator's copy.
var dbmCannotOpenNowAdmin = languages.In("dbm.cannotOpenNowAdmin")

func init() {
	for code, words := range dbmEnterWords {
		dbmWords[code] = words
		if words["en"] == dbmCannotOpenNow["en"] {
			dbmAdminWords[code] = dbmCannotOpenNowAdmin
		}
	}
}

// dbmWordsFor returns a code's words with {n} filled.
func dbmWordsFor(code dbmCode, minutes int) languages.Words {
	return dbmWordsAs(code, minutes, false)
}

// dbmWordsAs returns a code's words with {n} filled: the administrator's
// copy when admin and the code has one.
func dbmWordsAs(code dbmCode, minutes int, admin bool) languages.Words {
	return dbmWordsOf(code, minutes, admin, 0)
}

// dbmWordsOf is dbmWordsAs with the subscription the door knows (0 when it
// knows none): the administrator's copy then names the real units
// (dbmAdminUnitWords).
func dbmWordsOf(code dbmCode, minutes int, admin bool, subscription int64) languages.Words {
	words, ok := dbmWords[code]
	if !ok {
		words = dbmGeneric
	}
	if own, has := dbmAdminWords[code]; admin && has {
		words = own
	}
	if own, has := dbmAdminUnitWords[code]; admin && has && subscription > 0 {
		words = own.Fill("sub", strconv.FormatInt(subscription, 10))
	}
	if minutes <= 0 {
		minutes = sessionIdleDefault
	}
	return words.Fill("n", strconv.Itoa(minutes))
}

// dbmScreensNavigation: the request is the screens' own navigation, the only
// one told a cause (design B.10).
func dbmScreensNavigation(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "same-origin") &&
		strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Mode")), "navigate")
}

// setDBManagerDoorMark marks an answer as the door's own (design B.3).
func setDBManagerDoorMark(h http.Header) { h.Set("X-CelikPanel-Door", "1") }

// writeDBManagerPage writes the door's page for code: what happened, who
// acts, the next step, English and Turkish, and the link back (design G.4).
// No script, no tool content, nothing from the address.
func writeDBManagerPage(w http.ResponseWriter, status int, code dbmCode, minutes int) {
	writeDBManagerPageAs(w, status, code, minutes, false, 0)
}

// writeDBManagerPageAs is writeDBManagerPage with the administrator's copy of
// the words when admin (dbmAdminWords), naming the real units when the
// subscription is known (dbmWordsOf).
func writeDBManagerPageAs(w http.ResponseWriter, status int, code dbmCode, minutes int, admin bool, subscription int64) {
	// Fix round 1 of S3 (decision 4): a cause only the administrator reads
	// is DBM_NOT_AVAILABLE for everyone else, with no action of his.
	code = dbmShownCode(code, admin)
	setDBToolsOwnHeaders(w.Header())
	setDBManagerDoorMark(w.Header())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	words := dbmAnswerWords(w, status, code, minutes, admin, subscription)
	w.WriteHeader(status)
	var page strings.Builder
	row := dbmRowFor(code, admin)
	one := ""
	if door := dbmDoorWriter(w); door != nil {
		one = door.language
	}
	page.WriteString(`<!doctype html>
<html ` + languages.HTML(one) + `><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>CelikDBManager</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:36rem;margin:3rem auto;padding:0 1rem;color:#1f2328;background:#fff}h1{font-size:1.25rem}p{margin:.5rem 0}a{color:#0969da}hr{border:0;border-top:1px solid #d0d7de;margin:1.5rem 0}@media (prefers-color-scheme:dark){body{color:#e6edf3;background:#0d1117}a{color:#58a6ff}hr{border-top-color:#30363d}}</style>
</head><body data-dbm-code="`)
	page.WriteString(html.EscapeString(string(code)))
	page.WriteString(`" data-dbm-kind="` + html.EscapeString(row.Kind) + `" data-dbm-who="` + html.EscapeString(row.Who) +
		`" data-dbm-next="` + html.EscapeString(row.Next))
	page.WriteString("\">\n")
	writePageLanguages(&page, one, func(language, mark string) {
		page.WriteString("<h1" + mark + ">CelikDBManager</h1>\n<p" + mark + ">" + html.EscapeString(words.Of(language)) + "</p>\n" +
			"<p" + mark + "><a href=\"" + dbmBackPath + "\">" + html.EscapeString(languages.Text(language, "dbm.page.back")) + "</a></p>\n")
	})
	page.WriteString("</body></html>\n")
	_, _ = w.Write([]byte(page.String()))
}

// dbmErrorBody is the door's JSON error, in the shape the screens read
// (an "error" object with a code and words).
type dbmErrorBody struct {
	Error struct {
		Code      dbmCode `json:"code"`
		Message   string  `json:"message"`
		MessageTR string  `json:"message_tr"`
		// Kind, Who and Next are the code's row of design C.7
		// (dbmanager_states.go).
		Kind string `json:"kind"`
		Who  string `json:"who"`
		Next string `json:"next"`
	} `json:"error"`
}

// writeDBManagerJSON writes one of the door's JSON answers (marked, never
// kept by a cache, nothing loads from it).
func writeDBManagerJSON(w http.ResponseWriter, status int, value any) {
	setDBToolsOwnHeaders(w.Header())
	setDBManagerDoorMark(w.Header())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// writeDBManagerErrorJSON writes a door error as JSON. Callers go through
// dbmRefuse, which keeps the one rule.
func writeDBManagerErrorJSON(w http.ResponseWriter, status int, code dbmCode, minutes int, admin bool, subscription int64) {
	var body dbmErrorBody
	code = dbmShownCode(code, admin)
	// The door's mark first, as writeDBManagerJSON sets it: the words read
	// the mark this answer will carry (dbmAnswerWords).
	setDBManagerDoorMark(w.Header())
	words := dbmAnswerWords(w, status, code, minutes, admin, subscription)
	body.Error.Code, body.Error.Message, body.Error.MessageTR = code, words["en"], words["tr"]
	row := dbmRowFor(code, admin)
	body.Error.Kind, body.Error.Who, body.Error.Next = row.Kind, row.Who, row.Next
	writeDBManagerJSON(w, status, body)
}

// dbmRowFor is a code's row for the door's page or answer: a reader who is
// not the administrator never receives an action only the administrator, the
// server's owner or a reseller takes (fix round 1 of S3, decision 4).
func dbmRowFor(code dbmCode, admin bool) dbmStateRow {
	row := dbmStateFor(code)
	if !admin && dbmAdminActs[row.Who] {
		row.Next = dbmNextNone
	}
	return row
}
