package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/languages"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The database card's states, the opening page and the Components entry's
// block (slice S3, 13 December 2026; brief items 4-6; the API file the web
// builds against is the planner's contract).
//
//   - Every state leaves the panel in one shape (the planner's decision 1):
//     its code, kind, who acts, the fix as a named action for THIS reader
//     (a customer never receives an administrator's action), and the
//     sentence for this reader in every language of the panel.
//   - GET .../databases/tool-state (the list, one request per domain) and
//     GET .../databases/{id}/tool-state (one row) read the card's states:
//     the target function's query and the door's memory only. Reading never
//     prepares, starts or stops anything and never calls the Agent (the
//     administrator's firewall note reads only what the door's timer last
//     read of CelikPanel's firewall; fix round 1 of S3, decision 5).
//   - GET /api/v1/dbmanager/opening is the new window's first document: a
//     page of the panel's own origin with nothing of the person in it, so
//     the panel page writes its sentences and the form into a document the
//     panel's page policy governs (the planner's decision 5). Since fix
//     round 4 of S3 (13 December 2026) it is a public path served without
//     reading any session (isPublicPath): a navigation cannot carry the
//     sign-in proof, and the page holds nothing of anyone. The pass that
//     opens the tool is still asked by the panel page with the proof.
//
// Veritabanı kartının durumları, açılış sayfası ve Bileşenler bloğu: her durum
// tek biçimde (kod, tür, kim, bu okuyucu için düzeltme, iki dilde cümle);
// okumak hiçbir şeyi hazırlamaz, başlatmaz, durdurmaz.

const (
	errCodeDBMBadLanguage = "DBM_BAD_LANGUAGE"

	// dbmOpeningPath is the opening page's fixed path.
	dbmOpeningPath = "/api/v1/dbmanager/opening"
)

// The Agent's finding codes the card and Components name (cmd/agent
// dbmanager_units.go, internal/sitesandbox), beside dbmanager_states.go's.
const (
	dbmCodeUnitFailed     dbmCode = "DBM_UNIT_FAILED"
	dbmCodeUnitsDiffer    dbmCode = "DBM_UNITS_DIFFER"
	dbmCodeRunsNoTemplate dbmCode = "DBM_RUNS_WITHOUT_TEMPLATE"
	dbmCodeReducedByOwner dbmCode = "DBM_PROTECTION_REDUCED_BY_OWNER"
	dbmCodeOwnerSetting   dbmCode = "DBM_OWNER_SETTING"
	dbmCodeOwnerFile      dbmCode = "DBM_OWNER_FILE"
	// Fix round 2 of S3 (decision 5): what the tool-wide reading of the
	// owner's drop-ins did not read, with its path.
	dbmCodeSettingUnread  dbmCode = "DBM_SETTING_UNREAD"
	dbmCodeSettingsMore   dbmCode = "DBM_SETTINGS_MORE"
	dbmNextSetNewPassword         = "set_new_password"
	dbmNextNone                   = "none"
)

// dbmReader is who reads a state: the server's administrator, or everyone
// else (a customer, a reseller).
type dbmReader int

const (
	dbmReaderCustomer dbmReader = iota
	dbmReaderAdmin
)

func dbmReaderOf(caller *Caller) dbmReader {
	if caller != nil && caller.hasAccountRole(roleAdmin) {
		return dbmReaderAdmin
	}
	return dbmReaderCustomer
}

// dbmStateOut is one state in the shape of the planner's decision 1.
type dbmStateOut struct {
	Code  string          `json:"code"`
	Kind  string          `json:"kind"`
	Who   string          `json:"who"`
	Next  string          `json:"next"`
	Words languages.Words `json:"words"`
}

// dbmAdminActs: the rows whose action only the administrator (or the
// server's owner, or a reseller) takes; any other reader gets "none".
var dbmAdminActs = map[string]bool{dbmWhoAdmin: true, dbmWhoOwner: true, dbmWhoReseller: true}

// dbmAdminOnly are the causes only the administrator reads (fix round 1 of
// S3, decision 4): the door's own reasons (a site or another program on 1925,
// HTTPS, the screens, the program, the engines, the installation, the
// record, the state read, the stop, the platform) and the Agent's findings
// about the tool's files, units and protection. Every other reader receives
// DBM_NOT_AVAILABLE with the general sentence instead, never the code, a
// reason or a field that tells one cause from another. "Off", "being turned
// on or off", "getting ready" and the reader's own row's states keep their
// codes.
var dbmAdminOnly = map[dbmCode]bool{
	dbmCodePortSite: true, dbmCodePortInUse: true, dbmCodePortUnchecked: true, dbmCodeNotHTTPS: true, dbmCodeNoScreens: true,
	dbmCodeNotCarried: true, dbmCodeNoEngine: true, dbmCodePartlyInstalled: true, dbmCodeRecordUnread: true,
	dbmCodeStateUnknown: true, dbmCodeStopFailed: true, dbmCodePlatformRefused: true,
	dbmCodeProgramChanged: true, dbmCodeProgramMissing: true, dbmCodeStaticAccount: true, dbmCodeBreaking: true,
	dbmCodeTemplateChanged: true, dbmCodeReducedProt: true, dbmCodeReducedByOwner: true, dbmCodeProtUnknown: true,
	dbmCodeWriteFailed: true, dbmCodeReloadFailed: true, dbmCodeRenderFailed: true, dbmCodeInvalidSub: true,
	dbmCodeUnitFailed: true, dbmCodeRunsNoTemplate: true, dbmCodeOwnerSetting: true, dbmCodeOwnerFile: true,
	dbmCodeHostUnreadable: true, dbmCodeLeaseUnknown: true, dbmCodeStopUnknown: true, dbmCodeAgentAway: true,
	dbmCodeUnitsDiffer: true, dbmCodeWorkOwed: true, dbmCodeSettingUnread: true, dbmCodeSettingsMore: true,
}

// dbmShownCode is the code this reader receives (decision 4).
func dbmShownCode(code dbmCode, admin bool) dbmCode {
	if !admin && dbmAdminOnly[code] {
		return dbmCodeNotAvailable
	}
	return code
}

// dbmStateOf is a code's state for a reader ({n}: minutes; sub: the
// subscription the administrator's unit names carry). vars fill the
// administrator's {site}, {file}, {setting}, {unit} and {reason}; a
// customer's words have none of them.
func dbmStateOf(code dbmCode, reader dbmReader, minutes int, sub int64, vars ...string) dbmStateOut {
	code = dbmShownCode(code, reader == dbmReaderAdmin)
	row := dbmStateFor(code)
	next := row.Next
	if reader != dbmReaderAdmin && dbmAdminActs[row.Who] {
		next = dbmNextNone
	}
	words := dbmCardWordsOf(code, reader, minutes, sub)
	for i := 0; i+1 < len(vars); i += 2 {
		if vars[i+1] != "" {
			words = words.Fill(vars[i], vars[i+1])
		}
	}
	// Fix round 1 of S3 (decision 6): a name the reading did not give is
	// never a placeholder or "not named": the sentence without the name.
	words = dbmWithoutHoles(code, words)
	return dbmStateOut{Code: string(code), Kind: row.Kind, Who: row.Who, Next: next, Words: words}
}

// dbmCardWordsOf is the card's sentence: its own copy where the card says
// more than the door's page (an action on this screen), otherwise the door's
// words for the same reader.
func dbmCardWordsOf(code dbmCode, reader dbmReader, minutes int, sub int64) languages.Words {
	if reader == dbmReaderAdmin {
		if words, ok := dbmCardAdminWords[code]; ok {
			return words
		}
	}
	if words, ok := dbmCardWords[code]; ok {
		return words
	}
	return dbmWordsOf(code, minutes, reader == dbmReaderAdmin, sub)
}

// dbmSetNewPasswordWarning is the honest warning beside "set a new password"
// (the planner's decision 2 of slice S3). Since 13 December 2026 a user
// whose password is not kept is offered "Enter current password" first
// (design G.3); the card draws the smaller "set a new password" offer with
// this warning under it.
const (
	dbmSetNewPasswordWarningEN = "Sites and programs that use the old password stop connecting until you give them the new one."
	dbmSetNewPasswordWarningTR = "Eski parolayı kullanan siteler ve programlar, yenisini onlara verene kadar bağlanamaz."
)

// dbmCardWords are the card's sentences for every reader (design G.3).
var dbmCardWords = map[dbmCode]languages.Words{
	// Design G.3's own words; the card draws [Enter current password] beside
	// them and the smaller "set a new password" offer under them.
	dbmCodeNoPassword:      languages.In("dbm.card.noPassword"),
	dbmCodePasswordRefused: languages.In("dbm.card.passwordRefused"),
	dbmCodeInstalling:      languages.In("dbm.card.installing"),
	dbmCodeRemoving:        languages.In("dbm.card.removing"),
	dbmCodeOff:             languages.In("dbm.card.off"),
	dbmCodePartlyInstalled: languages.In("dbm.card.partlyInstalled"),
	dbmCodeStarting:        languages.In("dbm.card.starting"),
}

// dbmCardAdminWords are the administrator's card sentences (design G.3's
// administrator column; the actions named are on this screen or on
// Components, and what no screen shows is the server's own log, named with
// its command).
var dbmCardAdminWords = map[dbmCode]languages.Words{
	dbmCodeOff:             languages.In("dbm.cardAdmin.off"),
	dbmCodePartlyInstalled: languages.In("dbm.cardAdmin.partlyInstalled"),
	dbmCodeNoScreens:       languages.In("dbm.cardAdmin.noScreens"),
	dbmCodeNotCarried:      languages.In("dbm.cardAdmin.notCarried"),
	dbmCodeNoEngine:        languages.In("dbm.cardAdmin.noEngine"),
	dbmCodePortInUse:       languages.In("dbm.cardAdmin.portInUse"),
	dbmCodePortSite:        languages.In("dbm.cardAdmin.portSite"),
	dbmCodePortUnchecked:   languages.In("dbm.cardAdmin.portUnchecked"),
	dbmCodeNotHTTPS:        languages.In("dbm.cardAdmin.notHTTPS"),
	dbmCodeStarting:        languages.In("dbm.cardAdmin.starting"),
	dbmCodeStopFailed:      languages.In("dbm.cardAdmin.stopFailed"),
	dbmCodeStateUnknown:    languages.In("dbm.cardAdmin.stateUnknown"),
	dbmCodeInstalling:      languages.In("dbm.cardAdmin.installing"),
	dbmCodeRemoving:        languages.In("dbm.cardAdmin.removing"),
	// Fix round 1 of S3 (decision 7): the tool-wide reading names a setting
	// of the owner's on the template units that breaks the tool.
	dbmCodeBreaking: languages.In("dbm.cardAdmin.breaking"),
}

// dbmTryAgainSoon is the customer's words for an unknown result inside the
// server (the administrator reads its own copy).
var dbmTryAgainSoon = languages.In("dbm.tryAgainSoon")

// Slice S3 (brief item 6): the Agent's states and findings that had no
// words. The customer reads "cannot open now" or "try again soon" (no path,
// no unit, no code); the administrator reads what is true and what to do.
func init() {
	for _, code := range []dbmCode{
		dbmCodeTemplateChanged, dbmCodeReducedProt, dbmCodeReducedByOwner, dbmCodeRecordUnread, dbmCodeWriteFailed,
		dbmCodeReloadFailed, dbmCodeRenderFailed, dbmCodeInvalidSub, dbmCodeUnitFailed, dbmCodeRunsNoTemplate,
		dbmCodeOwnerSetting, dbmCodeOwnerFile, dbmCodeSettingUnread, dbmCodeSettingsMore,
	} {
		dbmWords[code] = dbmCannotOpenNow
	}
	for _, code := range []dbmCode{
		dbmCodeProtUnknown, dbmCodeHostUnreadable, dbmCodeLeaseUnknown, dbmCodeStopUnknown, dbmCodeAgentAway, dbmCodeUnitsDiffer,
		dbmCodeWorkOwed,
	} {
		dbmWords[code] = dbmTryAgainSoon
	}
	for code, words := range dbmAgentAdminWords {
		dbmAdminWords[code] = words
	}
}

// dbmAgentAdminWords are the administrator's words for the Agent's states and
// findings ({file}, {setting}, {unit}: the finding's own; never a secret).
var dbmAgentAdminWords = map[dbmCode]languages.Words{
	dbmCodeTemplateChanged: languages.In("dbm.agentAdmin.templateChanged"),
	dbmCodeReducedProt:     languages.In("dbm.agentAdmin.reducedProt"),
	dbmCodeProtUnknown:     languages.In("dbm.agentAdmin.protUnknown"),
	dbmCodeReducedByOwner:  languages.In("dbm.agentAdmin.reducedByOwner"),
	dbmCodeOwnerSetting:    languages.In("dbm.agentAdmin.ownerSetting"),
	dbmCodeSettingUnread:   languages.In("dbm.agentAdmin.settingUnread"),
	dbmCodeSettingsMore:    languages.In("dbm.agentAdmin.settingsMore"),
	dbmCodeOwnerFile:       languages.In("dbm.agentAdmin.ownerFile"),
	dbmCodeAgentAway:       languages.In("dbm.agentAdmin.agentAway"),
	dbmCodeHostUnreadable:  languages.In("dbm.agentAdmin.hostUnreadable"),
	dbmCodeRecordUnread:    languages.In("dbm.agentAdmin.recordUnread"),
	dbmCodeWriteFailed:     languages.In("dbm.agentAdmin.writeFailed"),
	dbmCodeReloadFailed:    languages.In("dbm.agentAdmin.reloadFailed"),
	dbmCodeRenderFailed:    languages.In("dbm.agentAdmin.renderFailed"),
	dbmCodeLeaseUnknown:    languages.In("dbm.agentAdmin.leaseUnknown"),
	dbmCodeStopUnknown:     languages.In("dbm.agentAdmin.stopUnknown"),
	dbmCodeInvalidSub:      languages.In("dbm.agentAdmin.invalidSub"),
	dbmCodeUnitFailed:      languages.In("dbm.agentAdmin.unitFailed"),
	dbmCodeUnitsDiffer:     languages.In("dbm.agentAdmin.unitsDiffer"),
	dbmCodeRunsNoTemplate:  languages.In("dbm.agentAdmin.runsNoTemplate"),
}

// dbmUnnamedWords are the administrator's sentences of the codes above for a
// reading that did not give the file, setting, unit or site its sentence
// names (fix round 1 of S3, decision 6): the same facts and the same next
// step, without the name, never a placeholder.
var dbmUnnamedWords = map[dbmCode]languages.Words{
	dbmCodePortSite:        languages.In("dbm.unnamed.portSite"),
	dbmCodeTemplateChanged: languages.In("dbm.unnamed.templateChanged"),
	dbmCodeReducedByOwner:  languages.In("dbm.unnamed.reducedByOwner"),
	dbmCodeOwnerSetting:    languages.In("dbm.unnamed.ownerSetting"),
	dbmCodeSettingUnread:   languages.In("dbm.unnamed.settingUnread"),
	dbmCodeSettingsMore:    languages.In("dbm.unnamed.settingsMore"),
	dbmCodeOwnerFile:       languages.In("dbm.unnamed.ownerFile"),
	dbmCodeUnitFailed:      languages.In("dbm.unnamed.unitFailed"),
	dbmCodeUnitsDiffer:     languages.In("dbm.unnamed.unitsDiffer"),
	dbmCodeBreaking:        languages.In("dbm.unnamed.breaking"),
	dbmCodeRunsNoTemplate:  languages.In("dbm.unnamed.runsNoTemplate"),
}

// dbmNamedHoles are the names a sentence may hold for a finding.
var dbmNamedHoles = []string{"{site}", "{file}", "{setting}", "{unit}"}

// dbmWithoutHoles: words that still hold a name the reading did not give are
// the code's sentence without the name (decision 6); any other words as they
// are.
func dbmWithoutHoles(code dbmCode, words languages.Words) languages.Words {
	for _, hole := range dbmNamedHoles {
		for _, text := range words {
			if !strings.Contains(text, hole) {
				continue
			}
			if unnamed, ok := dbmUnnamedWords[code]; ok {
				return unnamed
			}
			return words
		}
	}
	return words
}

// dbmNotListedState is DBM_DATABASE_NOT_LISTED with its words chosen by the
// right the tool named (its rights words, the tool's own at beta.1 and the
// same up to the pinned beta.9):
// a right on another database, a database the server shows the user, a
// right across the server, or rights the tool could not read.
func dbmNotListedState(reader dbmReader, rights []string) dbmStateOut {
	state := dbmStateOf(dbmCodeDatabaseNotListed, reader, 0, 0)
	cause := ""
	for _, word := range rights {
		if _, ok := dbmNotListedWords[word]; ok {
			cause = word
			break
		}
	}
	if words, ok := dbmNotListedWords[cause]; ok {
		state.Words = words
		if cause == "unread" {
			state.Kind, state.Who, state.Next = dbmKindUnknown, dbmWhoAnyone, "try_again"
		}
	}
	return state
}

var dbmNotListedOwnUser = languages.In("dbm.notListedOwnUser")

var dbmNotListedWords = map[string]languages.Words{
	"schema":         dbmNotListedOwnUser,
	"table":          dbmNotListedOwnUser,
	"column":         dbmNotListedOwnUser,
	"routine":        dbmNotListedOwnUser,
	"shown_database": languages.In("dbm.notListed.shown_database"),
	"global":         languages.In("dbm.notListed.global"),
	"role":           languages.In("dbm.notListed.role"),
	"proxy":          languages.In("dbm.notListed.proxy"),
	"other":          languages.In("dbm.notListed.other"),
	"unread":         languages.In("dbm.notListed.unread"),
}

// ---- the tool's state for the card (no Agent call) ----

// dbmToolStateFor is why the tool cannot open now for anyone, for this
// reader, or nil when it listens and nothing is turning: being turned on or
// off first, then the listener's reason. turning is the read's one reading
// of dbmTurning (fix round 1 of S3, decision 5: read once per read).
func (p *Panel) dbmToolStateFor(ctx context.Context, reader dbmReader, turning string) *dbmStateOut {
	switch turning {
	case dbmTurningOn:
		state := dbmStateOf(dbmCodeInstalling, reader, 0, 0)
		return &state
	case dbmTurningOff:
		state := dbmStateOf(dbmCodeRemoving, reader, 0, 0)
		return &state
	}
	view := p.dbManagerListenerView()
	if view.State == dbmListenerListening {
		return nil
	}
	code := dbmCode(view.Code)
	if code == "" {
		code = dbmCodeStateUnknown
	}
	if dbManagerScreens == nil {
		code = dbmCodeNoScreens
	}
	// Integration of slice S3 (13 December 2026): while the tool is off and
	// cannot be turned on here (no program carried, no database engine), the
	// administrator reads why and its fix instead of "turn it on here" with
	// no button beside it. Everyone else still reads that the tool is off.
	if reader == dbmReaderAdmin && (code == dbmCodeOff || code == dbmCodePartlyInstalled) {
		if refusal := p.dbmInstallRefusal(ctx); refusal != "" {
			code = refusal
		} else if owner, ok := p.dbmOwnerFileStanding(); ok {
			// Fix round 2 of S3 (decision 3): a file of the server owner's in
			// the tool's place is what stands in the way; the server's owner
			// acts, and turning the tool on is not offered while it is there.
			state := dbmStateOf(dbmCodeOwnerFile, reader, 0, 0, "file", owner.File)
			return &state
		}
	}
	site := ""
	if reader == dbmReaderAdmin {
		site = view.Site
	}
	state := dbmStateOf(code, reader, 0, 0, "site", site)
	return &state
}

// dbmOwnerFileStanding is the first file of the server owner's in the tool's
// place that the Agent's last reading names (DBM_OWNER_FILE, read where
// the tool is off or partly installed; fix round 2 of S3, decision 3). It
// reads the timer's last reading only; when the latest read failed, the
// reading before it is kept (D-024: a known state stays while it is read
// again); a reading of an installed tool names none.
func (p *Panel) dbmOwnerFileStanding() (transport.DBManagerFinding, bool) {
	answer, read, _ := p.dbManager.agentState.view()
	if !read || answer.OK {
		return transport.DBManagerFinding{}, false
	}
	for _, finding := range answer.Findings {
		if finding.Code == string(dbmCodeOwnerFile) {
			return finding, true
		}
	}
	return transport.DBManagerFinding{}, false
}

// ---- the card-state routes ----

// dbmCardTool is the answer's "tool".
type dbmCardTool struct {
	Offered      bool            `json:"offered"`
	Listening    bool            `json:"listening"`
	Turning      string          `json:"turning"`
	CanTurnOn    bool            `json:"can_turn_on"`
	State        *dbmStateOut    `json:"state"`
	IdleHint     bool            `json:"idle_hint"`
	FirewallNote languages.Words `json:"firewall_note"`
	// FirewallAction: the action the note offers ("let_port_in",
	// "firewall_page", or "" for none; administrator only; fix round 2 of
	// S3, decision 1).
	FirewallAction string `json:"firewall_action"`
}

// dbmCardRow is one database's row.
type dbmCardRow struct {
	DatabaseID     int64        `json:"database_id"`
	Engine         string       `json:"engine"`
	User           string       `json:"user"`
	DatabaseUserID int64        `json:"database_user_id"`
	Open           bool         `json:"open"`
	State          *dbmStateOut `json:"state"`
}

type dbmCardList struct {
	Tool      dbmCardTool  `json:"tool"`
	Databases []dbmCardRow `json:"databases"`
}

type dbmCardOne struct {
	Tool     dbmCardTool `json:"tool"`
	Database dbmCardRow  `json:"database"`
}

// dbmCardListQuery names the domain's databases with their main user (the
// first grant, as the target query); who may see each is decided per row by
// the target function itself, never here.
const dbmCardListQuery = `
SELECT d.id, COALESCE(dst.name, ''), COALESCE(u.id, 0), COALESCE(u.username, '')
  FROM databases_v2 d
  LEFT JOIN database_servers ds       ON ds.id = d.server_id
  LEFT JOIN database_server_types dst ON dst.id = ds.type_id
  LEFT JOIN database_user_grants g    ON g.database_id = d.id
       AND g.id = (SELECT MIN(g2.id) FROM database_user_grants g2 WHERE g2.database_id = d.id)
  LEFT JOIN database_users u          ON u.id = g.user_id
 WHERE d.domain_id = ?
 ORDER BY d.id`

// handleDBManagerToolStates is GET /api/v1/domains/{id}/databases/tool-state
// (list) and GET /api/v1/domains/{id}/databases/{id}/tool-state (one row).
// The dispatcher has proven the caller may act on the domain and holds the
// databases right; team members are refused here by an explicit check, API
// tokens too (the kept refusals belong to a browser sign-in).
func (p *Panel) handleDBManagerToolStates(w http.ResponseWriter, r *http.Request, domainID int, one bool) {
	w.Header().Set("Cache-Control", "no-store")
	caller := currentCaller(r)
	if caller == nil || caller.isAdditionalUser() {
		writeCodedError(w, http.StatusForbidden, errCodeAdditionalUserScope,
			"Team members cannot open CelikDBManager. The account's owner opens it from the panel.", "")
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	token := currentSessionToken(r)
	if token == "" || caller.APIToken != nil {
		writeCodedError(w, http.StatusForbidden, errCodeDBToolsBrowserOnly,
			"CelikDBManager opens in a browser signed in to the panel. Open the panel in a browser to see its state.", "")
		return
	}
	var databaseID int64
	if one {
		segments, ok := strictRouteSegments(r, "/api/v1/domains/")
		id := 0
		if ok && len(segments) >= 3 {
			id, ok = strictPositiveID(segments[2])
		}
		if !ok || id <= 0 {
			writeClientError(w, http.StatusNotFound, "database not found")
			return
		}
		databaseID = int64(id)
	}
	now := time.Now()
	reader := dbmReaderOf(caller)
	tool := p.dbmCardToolFor(r.Context(), reader, now)
	rows, err := p.dbmCardRows(r.Context(), caller, int64(domainID), databaseID, dbToolsHash(token), tool, now)
	if err != nil {
		writeServerError(w, err)
		return
	}
	if one {
		if len(rows) == 0 {
			writeCodedError(w, http.StatusForbidden, dbmRefuseNotYours,
				"This database or its user was deleted, or is no longer yours to open.", "")
			return
		}
		writeDBToolsJSON(w, http.StatusOK, dbmCardOne{Tool: tool, Database: rows[0]})
		return
	}
	writeDBToolsJSON(w, http.StatusOK, dbmCardList{Tool: tool, Databases: rows})
}

// dbmCardToolFor is the answer's "tool" for a reader.
func (p *Panel) dbmCardToolFor(ctx context.Context, reader dbmReader, now time.Time) dbmCardTool {
	tool := dbmCardTool{Offered: dbManagerScreens != nil}
	turning := p.dbmTurning(ctx, now)
	if !tool.Offered {
		// A build without the screens: the state is "no screens" for every
		// row, so a row's state is null exactly when its Open is pressable
		// (the API file's rule; the web draws nothing when not offered).
		tool.State = p.dbmToolStateFor(ctx, reader, turning)
		return tool
	}
	tool.Turning = turning
	tool.Listening = p.dbmDoorListening()
	tool.State = p.dbmToolStateFor(ctx, reader, turning)
	tool.IdleHint = p.panelAccess(ctx).idle > dbmWindowIdleMax
	tool.CanTurnOn = reader == dbmReaderAdmin && p.dbmCanTurnOn(ctx, tool.Listening, tool.Turning)
	tool.FirewallNote, tool.FirewallAction = p.dbmFirewallNote(ctx, reader == dbmReaderAdmin, p.dbmReadInstalled(tool.Listening))
	return tool
}

// dbmCanTurnOn is the one rule of the administrator's one-action offer, for
// the card's tool and the Components entry alike: the door does not listen,
// nothing is turning, the tool reads off (or partly installed), and nothing
// refuses its install here (screens, carried program, a database engine), and
// no file of the server owner's stands in the tool's place (fix round 2 of S3,
// decision 3: the Agent would refuse the turn-on while it is there).
func (p *Panel) dbmCanTurnOn(ctx context.Context, listening bool, turning string) bool {
	if listening || turning != "" {
		return false
	}
	view := p.dbManagerListenerView()
	off := view.Code == string(dbmCodeOff) || view.Code == string(dbmCodePartlyInstalled)
	if !off || p.dbmInstallRefusal(ctx) != "" {
		return false
	}
	_, owner := p.dbmOwnerFileStanding()
	return !owner
}

// dbmReadInstalled: the tool is turned on as far as the door knows (its door
// listens, or the Agent's last reading answered installed).
func (p *Panel) dbmReadInstalled(listening bool) bool {
	if listening {
		return true
	}
	answer, read, failed := p.dbManager.agentState.view()
	return read && !failed && answer.OK
}

// dbmCardRows reads the domain's rows (one row when databaseID > 0) this
// caller may open, each with its state: the tool's, then the row's own.
func (p *Panel) dbmCardRows(ctx context.Context, caller *Caller, domainID, databaseID int64, sessionHash string, tool dbmCardTool, now time.Time) ([]dbmCardRow, error) {
	rows := []dbmCardRow{}
	if p.db == nil {
		return nil, errors.New("the panel's database is not open")
	}
	// Fix round 1 of S3 (decision 5): a subscription's rights are computed
	// once in this read, however many of its rows it lists.
	ctx = withDBMRightsMemo(ctx)
	query := dbmCardListQuery
	args := []any{domainID}
	if databaseID > 0 {
		query = strings.Replace(query, "WHERE d.domain_id = ?", "WHERE d.domain_id = ? AND d.id = ?", 1)
		args = append(args, databaseID)
	}
	listed, err := p.db.GetDB().QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	type listedRow struct {
		id, userID   int64
		engine, user string
	}
	var all []listedRow
	for listed.Next() {
		var row listedRow
		if err := listed.Scan(&row.id, &row.engine, &row.userID, &row.user); err != nil {
			listed.Close()
			return nil, err
		}
		all = append(all, row)
	}
	listed.Close()
	if err := listed.Err(); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	reader := dbmReaderOf(caller)
	for _, item := range all {
		t, err := p.dbmTargetRead(ctx, caller, domainID, item.id)
		row := dbmCardRow{DatabaseID: item.id, Engine: dbmEngineName(item.engine), User: item.user, DatabaseUserID: item.userID}
		// own is the row's own state; it closes Open. A kept refusal a new
		// click may clear by itself (a limit, a slow engine...) is not a
		// state of the row: the next press says it again if it holds.
		var own *dbmStateOut
		var refusal *dbmSeamRefusal
		switch {
		case err == nil:
			row.Engine, row.User, row.DatabaseUserID = dbmEngineName(t.Engine), t.User, t.DatabaseUserID
			if p.dbManager.stopOwed(t.Subscription) {
				state := dbmStateOf(dbmCodeStopPending, reader, 0, t.Subscription)
				own = &state
			} else if kept, refused := p.dbManager.dbmPassRefusal(sessionHash, t, now); refused {
				state := dbmKeptState(kept, reader, t.Subscription)
				own = &state
			}
		case errors.As(err, &refusal) && refusal.Code == dbmRefuseNotYours:
			continue
		case errors.As(err, &refusal):
			state := dbmStateOf(dbmCode(refusal.Code), reader, 0, 0)
			own = &state
		default:
			return nil, err
		}
		switch {
		case tool.State != nil:
			row.State = tool.State
		case own != nil:
			row.State = own
		default:
			row.Open = tool.Offered
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// dbmKeptState is a kept enter refusal's state for a reader.
func dbmKeptState(kept dbmEnterRefusal, reader dbmReader, subscription int64) dbmStateOut {
	if kept.Code == string(dbmCodeDatabaseNotListed) {
		return dbmNotListedState(reader, kept.Rights)
	}
	return dbmStateOf(dbmCode(kept.Code), reader, 0, subscription)
}

// dbmEngineName is the engine's name as the card gives it.
func dbmEngineName(name string) string {
	switch strings.ToLower(name) {
	case "mariadb", "mysql":
		return "mariadb"
	case "postgresql", "postgres":
		return "postgresql"
	}
	return strings.ToLower(name)
}

// ---- the pass body (the planner's decision 3) ----

// dbmPassBody is what the panel page says of the person's screen when it asks
// for a pass: the interface language, and how the panel looks.
type dbmPassBody struct {
	language, look, style string
}

// dbmReadPassBody reads the pass request's body: empty, or one JSON object
// whose only fields are "language", "look" and "style". CelikDBManager speaks
// English and Turkish: for a person who reads the panel in another of its
// languages it opens in English. A look or a style that is not a listed word
// is left out (dbmanager_look.go). ok is false for anything else (nothing is
// minted).
func dbmReadPassBody(r *http.Request) (dbmPassBody, bool) {
	none := dbmPassBody{}
	if r.Body == nil {
		return none, true
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1025))
	if err != nil || len(raw) > 1024 {
		return none, false
	}
	if strings.TrimSpace(string(raw)) == "" {
		return none, true
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return none, false
	}
	body, language := none, ""
	for name, value := range fields {
		switch name {
		case "language":
			if err := json.Unmarshal(value, &language); err != nil {
				return none, false
			}
		case "look":
			body.look = dbmListedWord(value, dbmLooks)
		case "style":
			body.style = dbmListedWord(value, dbmStyles)
		default:
			return none, false
		}
	}
	if _, present := fields["language"]; !present || language == "en" || language == "tr" {
		body.language = language
		return body, true
	}
	for _, known := range languages.All {
		if known.Code == language {
			body.language = "en"
			return body, true
		}
	}
	return none, false
}

// ---- the opening page (the planner's decision 5) ----

// dbmOpeningPage is the new window's first document: no script, no secret,
// nothing of the person, no language. The panel page waits for its load and
// writes into #dbm-opening.
const dbmOpeningPage = `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>CelikPanel</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>html,body{margin:0;height:100%;font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:#f6f7f9;color:#1f2937}
main{display:flex;align-items:center;justify-content:center;min-height:100%;padding:24px;box-sizing:border-box;text-align:center;font-size:16px;line-height:1.5}</style></head>
<body><main id="dbm-opening" aria-live="polite"></main></body>
</html>
`

// handleDBManagerOpening serves the opening page, the same bytes to every
// browser. It reads no caller and no session (fix round 4 of S3, 13 December
// 2026): the new window's first document is a navigation, which cannot carry
// the sign-in proof the panel's door requires with the session cookie, so
// GET and HEAD of exactly dbmOpeningPath are a public path (isPublicPath).
// The page holds no script, no secret and nothing of the person; the pass
// that opens the tool is asked by the panel page itself (POST .../tool-pass,
// with the proof). The panel's ordinary security headers apply
// (securityHeaders): while the door listens the page policy's form-action
// names exactly the door's origin, otherwise only 'self'.
func (p *Panel) handleDBManagerOpening(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = io.WriteString(w, dbmOpeningPage)
}

// ---- the Components entry's block and the Services line ----

// dbmComponentBlock is the extra block of the "dbmanager" entry. "It comes
// with the panel" is said once, by the entry's description (integration of
// slice S3); the block does not say it again.
type dbmComponentBlock struct {
	CarriedVersion string `json:"carried_version"`
	Carried        bool   `json:"carried"`
	Screens        bool   `json:"screens"`
	Listening      bool   `json:"listening"`
	Turning        string `json:"turning"`
	// CanTurnOn is the card's tool.can_turn_on rule (dbmCanTurnOn); the
	// Components page is the administrator's.
	CanTurnOn bool `json:"can_turn_on"`
	// CanTurnOff (fix round 1 of S3, decision 2): the tool is verified partly
	// installed and nothing is turning, so its entry offers Turn off beside
	// Turn on (the entry of an installed tool always offers it).
	CanTurnOff   bool            `json:"can_turn_off"`
	State        *dbmStateOut    `json:"state"`
	Protection   *dbmStateOut    `json:"protection"`
	Findings     []dbmStateOut   `json:"findings"`
	Owed         []dbmStateOut   `json:"owed"`
	FirewallNote languages.Words `json:"firewall_note"`
	// FirewallAction: the action the note offers ("let_port_in",
	// "firewall_page", or "" for none; fix round 2 of S3, decision 1).
	FirewallAction string          `json:"firewall_action"`
	RemovalNote    languages.Words `json:"removal_note"`
	ServicesLine   languages.Words `json:"services_line"`
	// PHPToolsNote (slice S4, design G.5): while phpMyAdmin or phpPgAdmin is
	// installed, the administrator's Databases card says that the database
	// tool replaces it and that it is removed in Components (the existing
	// removal). It names only the installed tool(s); null otherwise, and in
	// a build without the tool. The entry is the administrator's alone.
	PHPToolsNote languages.Words `json:"php_tools_note"`
}

// dbmPHPToolsNote is the note of design G.5 for the PHP tools installed now,
// naming only those (nil when none is). The words for both are the design's.
// Kurulu PHP araçları için G.5 notu; yalnız kurulu olanı adlandırır.
func dbmPHPToolsNote(phpMyAdmin, phpPgAdmin bool) languages.Words {
	switch {
	case phpMyAdmin && phpPgAdmin:
		return languages.In("dbm.phpTools.both")
	case phpMyAdmin, phpPgAdmin:
		name := "phpMyAdmin"
		if phpPgAdmin {
			name = "phpPgAdmin"
		}
		return languages.In("dbm.phpTools.one", "name", name)
	}
	return nil
}

var (
	// The lab's D4 (alpha.169): an open window is not closed; it keeps its
	// last page and says that its next request got no answer.
	dbmRemovalNote   = languages.In("dbm.removalNote")
	dbmListeningLine = languages.In("dbm.listeningLine")
)

// dbmComponentBlockFor builds the block for the administrator's Components
// and Services pages: the carried release, the door, and the Agent's last
// reading from the timer (no Agent call here).
func (p *Panel) dbmComponentBlockFor(ctx context.Context, installed bool) *dbmComponentBlock {
	now := time.Now()
	carried, carries := dbmCarriedPin()
	carries = carries && carried.Valid()
	block := &dbmComponentBlock{
		Carried: carries, Screens: dbManagerScreens != nil,
		Findings: []dbmStateOut{}, Owed: []dbmStateOut{}, RemovalNote: dbmRemovalNote, ServicesLine: dbmListeningLine,
	}
	if carries {
		block.CarriedVersion = dbmanagerpin.Version()
	}
	block.Turning = p.dbmTurning(ctx, now)
	block.Listening = p.dbmDoorListening()
	block.CanTurnOn = block.Screens && p.dbmCanTurnOn(ctx, block.Listening, block.Turning)
	block.State = p.dbmToolStateFor(ctx, dbmReaderAdmin, block.Turning)
	answer, read, failed := p.dbManager.agentState.view()
	block.CanTurnOff = !installed && !block.Listening && block.Turning == "" &&
		(p.dbManagerListenerView().Code == string(dbmCodePartlyInstalled) ||
			(read && !failed && answer.Code == string(dbmCodePartlyInstalled)))
	// Fix round 1 of S3 (MINOR 3): when the last reading failed, the entry says
	// so; the findings of the reading before it stay below it (D-024: a known
	// failure is kept while the state is read again).
	away := failed && (installed || read)
	if away {
		state := dbmStateOf(dbmCodeAgentAway, dbmReaderAdmin, 0, 0)
		if block.State == nil {
			block.State = &state
		} else {
			block.Findings = append(block.Findings, state)
		}
	}
	if read {
		for _, finding := range answer.Findings {
			state := dbmStateOf(dbmCode(finding.Code), dbmReaderAdmin, 0, 0,
				"file", finding.File, "setting", finding.Setting, "unit", finding.Unit)
			switch dbmCode(finding.Code) {
			case dbmCodeReducedProt, dbmCodeProtUnknown, dbmCodeReducedByOwner:
				// One protection line; a second protection finding is not
				// dropped but read among the findings (fix round 1, MINOR 2).
				// A verified finding takes the line from an unknown one.
				switch {
				case block.Protection == nil:
					protection := state
					block.Protection = &protection
				case block.Protection.Code == string(dbmCodeProtUnknown) && state.Code != string(dbmCodeProtUnknown):
					block.Findings = append(block.Findings, *block.Protection)
					protection := state
					block.Protection = &protection
				default:
					block.Findings = append(block.Findings, state)
				}
				continue
			}
			if block.State != nil && reflect.DeepEqual(state, *block.State) {
				// The entry's state already says it (decision 3 of fix round 2:
				// an owner's file in the tool's place); not said twice.
				continue
			}
			block.Findings = append(block.Findings, state)
		}
		for _, work := range answer.Owed {
			// Owed work (a reload, a stop) the Agent retries: one state each.
			block.Owed = append(block.Owed, dbmOwedState(work))
		}
	}
	block.FirewallNote, block.FirewallAction = p.dbmFirewallNote(ctx, true, installed || block.Listening)
	if block.State != nil {
		block.ServicesLine = block.State.Words
	}
	return block
}

// dbmCodeWorkOwed is work an earlier change of the tool's files still owes
// (the Agent's Owed: "reload", "stop_sockets", "stop_instances"); the Agent
// does it first the next time the tool is opened, turned on or turned off
// (cmd/agent dbmOwedWork), so nobody acts now (fix round 1 of S3, decision 8:
// the words no longer say "by itself").
const dbmCodeWorkOwed dbmCode = "DBM_WORK_OWED"

var dbmOwedWords = map[string]languages.Words{
	"reload":         languages.In("dbm.owed.reload"),
	"stop_sockets":   languages.In("dbm.owed.stop_sockets"),
	"stop_instances": languages.In("dbm.owed.stop_instances"),
}

// dbmOwedState is one owed work's state for the administrator.
func dbmOwedState(work string) dbmStateOut {
	words, ok := dbmOwedWords[work]
	if !ok {
		words = languages.In("dbm.owed.other")
	}
	row := dbmStateFor(dbmCodeWorkOwed)
	return dbmStateOut{Code: string(dbmCodeWorkOwed), Kind: row.Kind, Who: row.Who, Next: row.Next, Words: words}
}

// dbmDecorateServices adds the block to the "dbmanager" entry, and closes its
// Install in a build without the tool's screens or program (with the
// administrator's words as the reason).
func (p *Panel) dbmDecorateServices(ctx context.Context, services []ManagedServiceResponse) []ManagedServiceResponse {
	phpTools := map[string]bool{}
	for _, service := range services {
		if (service.ID == "phpmyadmin" || service.ID == "phppgadmin") && service.Installed() {
			phpTools[service.ID] = true
		}
	}
	for i := range services {
		if services[i].ID != core.DBManagerServiceID {
			continue
		}
		installed := services[i].IsInstalled != nil && *services[i].IsInstalled
		services[i].DBManager = p.dbmComponentBlockFor(ctx, installed)
		if block := services[i].DBManager; block.Carried && block.Screens {
			// Slice S4 (G.5): said only where the database tool is there to
			// replace them.
			block.PHPToolsNote = dbmPHPToolsNote(phpTools["phpmyadmin"], phpTools["phppgadmin"])
		}
		if refusal := p.dbmInstallRefusal(ctx); (refusal == dbmCodeNoScreens || refusal == dbmCodeNotCarried) && !installed {
			words := dbmCardAdminWords[refusal]
			services[i].NotOffered = true
			services[i].NotOfferedKind = core.ManagedServiceInstallBlockIntegration
			services[i].NotOfferedReason = words["en"]
		}
	}
	return services
}
