package main

// The database tool's states as D-024 states (slice S2b, part C; design C.7,
// docs/OPERATION-GUIDANCE.md): for every code the door, its listener, the
// Agent's DBManager calls and the tool's registration answers can give, ONE
// row: its kind (a verified failure, an unmet prerequisite or an unknown
// result), who acts, and the next action, as stable words. The door's pages
// (data-dbm-kind, data-dbm-who, data-dbm-next), the door's JSON errors
// (kind, who, next) and the later database card read this table; reading a
// state never repeats an action.
//
// Veritabanı aracının durumları: her kod için tek satır (tür, kim, sonraki
// eylem); kapının sayfaları, JSON'u ve kart bu tabloyu okur.

const (
	dbmKindVerified     = "verified"
	dbmKindPrerequisite = "prerequisite"
	dbmKindUnknown      = "unknown"

	dbmWhoPerson   = "person"
	dbmWhoAdmin    = "administrator"
	dbmWhoOwner    = "server_owner"
	dbmWhoReseller = "reseller_or_administrator"
	dbmWhoNobody   = "nobody"
	dbmWhoAnyone   = "anyone"
)

// dbmStateRow is one row of design C.7.
type dbmStateRow struct {
	Kind string
	Who  string
	Next string
}

// More codes the table names beside the door's (dbmanager_words.go): the
// listener's, the panel's start, a stop owed, and the Agent's codes an Open
// can meet.
const (
	dbmCodeStopPending     dbmCode = "DBM_STOP_PENDING"
	dbmCodeStarting        dbmCode = "DBM_STARTING"
	dbmCodeStopFailed      dbmCode = "DBM_STOP_FAILED"
	dbmCodeOff             dbmCode = "DBM_OFF"
	dbmCodeNoScreens       dbmCode = "DBM_NO_SCREENS"
	dbmCodeNotHTTPS        dbmCode = "DBM_NOT_HTTPS"
	dbmCodePortInUse       dbmCode = "DBM_PORT_IN_USE"
	dbmCodePortSite        dbmCode = "DBM_PORT_SITE"
	dbmCodePortUnchecked   dbmCode = "DBM_PORT_UNCHECKED"
	dbmCodeStateUnknown    dbmCode = "DBM_STATE_UNKNOWN"
	dbmCodeInstalling      dbmCode = "DBM_INSTALLING"
	dbmCodeRemoving        dbmCode = "DBM_REMOVING"
	dbmCodePreparing       dbmCode = "DBM_PREPARING"
	dbmCodeProgramChanged  dbmCode = "DBM_PROGRAM_CHANGED"
	dbmCodeProgramMissing  dbmCode = "DBM_PROGRAM_MISSING"
	dbmCodeNotCarried      dbmCode = "DBM_NOT_CARRIED"
	dbmCodeNoEngine        dbmCode = "DBM_NO_ENGINE"
	dbmCodePartlyInstalled dbmCode = "DBM_PARTLY_INSTALLED"
	dbmCodeStaticAccount   dbmCode = "DBM_STATIC_ACCOUNT_CONFLICT"
	dbmCodeBreaking        dbmCode = "DBM_BREAKING_SETTING"
	dbmCodeTemplateChanged dbmCode = "DBM_TEMPLATE_CHANGED"
	dbmCodeReducedProt     dbmCode = "DBM_REDUCED_PROTECTION"
	dbmCodeProtUnknown     dbmCode = "DBM_PROTECTION_UNKNOWN"
	dbmCodeHostUnreadable  dbmCode = "DBM_HOST_UNREADABLE"
	dbmCodeRecordUnread    dbmCode = "DBM_RECORD_UNREADABLE"
	dbmCodeWriteFailed     dbmCode = "DBM_WRITE_FAILED"
	dbmCodeReloadFailed    dbmCode = "DBM_RELOAD_FAILED"
	dbmCodeRenderFailed    dbmCode = "DBM_RENDER_FAILED"
	dbmCodeLeaseUnknown    dbmCode = "DBM_LEASE_UNKNOWN"
	dbmCodeStopUnknown     dbmCode = "DBM_STOP_UNKNOWN"
	dbmCodeInvalidSub      dbmCode = "DBM_INVALID_SUBSCRIPTION"
	dbmCodeAgentAway       dbmCode = dbmAgentNotAnswering
	dbmCodeNoMailBlock     dbmCode = "DBM_NO_MAIL_BLOCK"
)

// dbmListenerCodes are the codes the door's listener can hold.
var dbmListenerCodes = []dbmCode{
	dbmCodeNoScreens, dbmCodeNotHTTPS, dbmCodeOff, dbmCodeStateUnknown, dbmCodePortInUse, dbmCodePortSite,
	dbmCodePortUnchecked, dbmCodeStarting, dbmCodeStopFailed, dbmCodePlatformRefused,
}

var (
	rowOpenAgain   = dbmStateRow{dbmKindVerified, dbmWhoPerson, "open_again"}
	rowWait        = dbmStateRow{dbmKindUnknown, dbmWhoNobody, "wait"}
	rowTryAgain    = dbmStateRow{dbmKindUnknown, dbmWhoAnyone, "try_again"}
	rowServices    = dbmStateRow{dbmKindVerified, dbmWhoAdmin, "services_steps"}
	rowServerOwner = dbmStateRow{dbmKindVerified, dbmWhoOwner, "services_steps"}
)

// dbmStates is the one table.
var dbmStates = map[dbmCode]dbmStateRow{
	// The generic page and the start page.
	dbmCodeOpenAgain: rowOpenAgain,
	dbmCodeStart:     {dbmKindPrerequisite, dbmWhoPerson, "open_from_panel"},

	// Ends of a window (verified: the door ended it); the person opens again
	// unless someone else must act first.
	dbmCodeIdle:          rowOpenAgain,
	dbmCodeSignedOut:     {dbmKindVerified, dbmWhoPerson, "sign_in_again"},
	dbmCodeLogInAs:       rowOpenAgain,
	dbmCodeReturn:        rowOpenAgain,
	dbmCodeAddress:       rowOpenAgain,
	dbmCodeReplaced:      {dbmKindVerified, dbmWhoNobody, "none"},
	dbmCodeOldest:        rowOpenAgain,
	dbmCodeDeleted:       {dbmKindVerified, dbmWhoNobody, "none"},
	dbmCodePassword:      rowOpenAgain,
	dbmCodeSuspended:     {dbmKindVerified, dbmWhoReseller, "unsuspend"},
	dbmCodeTurnedOff:     {dbmKindPrerequisite, dbmWhoAdmin, "turn_on"},
	dbmCodeSubSuspended:  {dbmKindVerified, dbmWhoReseller, "unsuspend"},
	dbmCodeStopped:       rowOpenAgain,
	dbmCodeLicence:       {dbmKindPrerequisite, dbmWhoAdmin, "renew_licence"},
	dbmCodeNotReachable:  rowOpenAgain,
	dbmCodeTeamMember:    {dbmKindVerified, dbmWhoOwner, "owner_opens"},
	dbmCodeAddressList:   {dbmKindVerified, dbmWhoPerson, "connect_from_listed_address"},
	dbmCodeRefused:       {dbmKindVerified, dbmWhoPerson, "open_panel"},
	dbmCodeOtherSignin:   rowOpenAgain,
	dbmCodeNoPanelCookie: {dbmKindVerified, dbmWhoPerson, "sign_in_again"},
	dbmCodeTooLarge:      {dbmKindVerified, dbmWhoPerson, "send_smaller"},
	dbmCodeToolChanging:  rowOpenAgain,
	dbmCodeNotFound:      rowOpenAgain,
	dbmCodeMethod:        rowOpenAgain,
	dbmCodeCrossSite:     {dbmKindVerified, dbmWhoPerson, "open_from_panel"},
	dbmCodeServiceWorker: {dbmKindVerified, dbmWhoNobody, "none"},
	dbmCodeUpgrade:       {dbmKindVerified, dbmWhoNobody, "none"},
	dbmCodePresence:      rowOpenAgain,
	dbmCodePass:          {dbmKindVerified, dbmWhoPerson, "press_open_again"},
	dbmCodeEnterRefused:  {dbmKindVerified, dbmWhoPerson, "read_card"},

	// Refusals of an Open (design C.7 and part B's codes).
	dbmCodeNotYours:           {dbmKindVerified, dbmWhoNobody, "none"},
	dbmCodeSuspendedSub:       {dbmKindPrerequisite, dbmWhoReseller, "unsuspend"},
	dbmCodeNoPassword:         {dbmKindPrerequisite, dbmWhoPerson, dbmNextEnterCurrentPassword},
	dbmCodeNotLocal:           {dbmKindPrerequisite, dbmWhoNobody, "none"},
	dbmCodeEngineDown:         {dbmKindVerified, dbmWhoAdmin, "start_engine"},
	dbmCodeEngineSocket:       rowServices,
	dbmCodeLifeTooShort:       {dbmKindPrerequisite, dbmWhoPerson, "sign_in_again"},
	dbmCodePasswordRefused:    {dbmKindVerified, dbmWhoPerson, "set_new_password"},
	dbmCodePrivilegedUser:     {dbmKindVerified, dbmWhoPerson, "give_own_user"},
	dbmCodeNoPasswordCheck:    rowServices,
	dbmCodeDatabaseNotListed:  {dbmKindVerified, dbmWhoPerson, "give_own_user"},
	dbmCodeTooManyConnections: {dbmKindVerified, dbmWhoPerson, "stop_other_program"},
	dbmCodeCapOwn:             {dbmKindVerified, dbmWhoPerson, "sign_out_elsewhere"},
	dbmCodeCapAll:             {dbmKindVerified, dbmWhoPerson, "try_later"},
	dbmCodePanelToolDisagree:  rowServices,
	dbmCodeInternal:           {dbmKindVerified, dbmWhoAnyone, "try_again"},
	dbmCodeEngineUnreachable:  {dbmKindVerified, dbmWhoAnyone, "try_again"},
	dbmCodeSignInSlow:         {dbmKindVerified, dbmWhoAnyone, "try_again"},
	dbmCodeSignInFailed:       {dbmKindVerified, dbmWhoAnyone, "try_again"},
	dbmCodeEndedWhileOpening:  {dbmKindVerified, dbmWhoAnyone, "try_again"},
	dbmCodeDidNotStart:        rowServices,
	dbmCodeControlRefused:     rowServices,
	dbmCodePlatformRefused:    {dbmKindVerified, dbmWhoAdmin, "supported_systems"},
	dbmCodeStopPending:        {dbmKindVerified, dbmWhoNobody, "wait"},

	// Passing answers.
	dbmCodeBusy:             rowWait,
	dbmCodeBusyOthers:       rowWait,
	dbmCodeStartUnknown:     rowTryAgain,
	dbmCodeTooMany:          {dbmKindVerified, dbmWhoNobody, "wait"},
	dbmCodeCheckUnavailable: rowWait,
	dbmCodeNotAnswering:     rowTryAgain,
	dbmCodeBadAnswer:        rowTryAgain,
	dbmCodeNotAvailable:     {dbmKindPrerequisite, dbmWhoAdmin, "install_release"},
	dbmCodeDoorFault:        rowTryAgain,

	// The listener and the panel's start (design C.6, C.7).
	dbmCodeNoScreens:     {dbmKindPrerequisite, dbmWhoAdmin, "install_release"},
	dbmCodeNotHTTPS:      {dbmKindPrerequisite, dbmWhoAdmin, "set_https"},
	dbmCodeOff:           {dbmKindPrerequisite, dbmWhoAdmin, "turn_on"},
	dbmCodeStateUnknown:  rowWait,
	dbmCodePortInUse:     {dbmKindVerified, dbmWhoAdmin, "free_port"},
	dbmCodePortSite:      {dbmKindVerified, dbmWhoAdmin, "move_site"},
	dbmCodePortUnchecked: rowWait,
	dbmCodeStarting:      {dbmKindPrerequisite, dbmWhoNobody, "wait"},
	dbmCodeStopFailed:    {dbmKindVerified, dbmWhoAdmin, "services_steps"},
	dbmCodeAgentAway:     {dbmKindUnknown, dbmWhoNobody, "wait"},

	// The Agent's codes an Open, a stop or the start can meet (design D.5's
	// table of kinds, cmd/agent dbmCodeKind).
	dbmCodeInstalling:      {dbmKindPrerequisite, dbmWhoNobody, "wait"},
	dbmCodeRemoving:        {dbmKindPrerequisite, dbmWhoNobody, "wait"},
	dbmCodePreparing:       {dbmKindPrerequisite, dbmWhoNobody, "wait"},
	dbmCodeNotCarried:      {dbmKindPrerequisite, dbmWhoAdmin, "install_release"},
	dbmCodeNoEngine:        {dbmKindPrerequisite, dbmWhoAdmin, "install_engine"},
	dbmCodePartlyInstalled: {dbmKindPrerequisite, dbmWhoAdmin, "turn_on"},
	dbmCodeProgramChanged:  rowServices,
	dbmCodeProgramMissing:  rowServices,
	dbmCodeStaticAccount:   rowServerOwner,
	dbmCodeBreaking:        rowServerOwner,
	// Slice S3: the Agent has no "take CelikPanel's file" call, so the fix
	// is the owner moving the file away and the tool turned on again in
	// Components (Install writes an absent file).
	dbmCodeTemplateChanged: {dbmKindVerified, dbmWhoAdmin, "components"},
	dbmCodeReducedProt:     {dbmKindVerified, dbmWhoAdmin, "read_only"},
	dbmCodeProtUnknown:     {dbmKindUnknown, dbmWhoNobody, "wait"},
	dbmCodeHostUnreadable:  rowTryAgain,
	dbmCodeRecordUnread:    rowServices,
	dbmCodeWriteFailed:     rowServices,
	dbmCodeReloadFailed:    rowServices,
	dbmCodeRenderFailed:    rowServices,
	dbmCodeLeaseUnknown:    rowTryAgain,
	dbmCodeStopUnknown:     rowWait,
	dbmCodeInvalidSub:      rowServices,
	dbmCodeNoMailBlock:     {dbmKindPrerequisite, dbmWhoAdmin, "give_server_mail_block"},

	// The Agent's findings the Components entry names (slice S3).
	dbmCodeUnitFailed:  rowServices,
	dbmCodeUnitsDiffer: rowWait,
	// Fix round 1 of S3 (decision 8): the server's owner stops it on the
	// server, as its words say.
	dbmCodeRunsNoTemplate: rowServerOwner,
	dbmCodeReducedByOwner: {dbmKindVerified, dbmWhoOwner, "none"},
	dbmCodeOwnerSetting:   {dbmKindVerified, dbmWhoOwner, "none"},
	dbmCodeOwnerFile:      {dbmKindVerified, dbmWhoOwner, "none"},
	dbmCodeWorkOwed:       rowWait,
	// Fix round 2 of S3 (decision 5): drop-ins the tool-wide reading did not
	// read; the server's owner checks them.
	dbmCodeSettingUnread: {dbmKindUnknown, dbmWhoOwner, "none"},
	dbmCodeSettingsMore:  {dbmKindUnknown, dbmWhoOwner, "none"},

	// "Enter current password" (13 December 2026, dbmanager_current_password.go):
	// the answers of the check. A refused password and a limit are the
	// person's; an older Agent is an unmet prerequisite for the administrator
	// (never a refused password); no answer is an unknown result.
	dbmCodePasswordNotAccepted:  {dbmKindVerified, dbmWhoPerson, dbmNextEnterCurrentPassword},
	dbmCodePasswordTries:        {dbmKindVerified, dbmWhoPerson, "try_later"},
	dbmCodePasswordUnfinished:   {dbmKindPrerequisite, dbmWhoAdmin, "finish_update"},
	dbmCodePasswordNoAnswer:     rowTryAgain,
	dbmCodePasswordEngineDown:   {dbmKindPrerequisite, dbmWhoAdmin, "start_engine"},
	dbmCodePasswordNotCheckable: {dbmKindVerified, dbmWhoOwner, "none"},
	dbmCodePasswordAlreadyKept:  {dbmKindVerified, dbmWhoPerson, "set_new_password"},
	// The Agent does not use this user's name in a statement (fix round of
	// 14 December 2026, A-M3): the person sets a new password instead.
	dbmCodePasswordNameUnusable: {dbmKindVerified, dbmWhoPerson, "set_new_password"},
}

// dbmStateFor is a code's row; a code without one reads as an unknown result
// anyone may try again (never a refusal it is not).
func dbmStateFor(code dbmCode) dbmStateRow {
	if row, ok := dbmStates[code]; ok {
		return row
	}
	return rowTryAgain
}
