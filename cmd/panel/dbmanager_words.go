package main

import (
	"encoding/json"
	"html"
	"net/http"
	"strconv"
	"strings"
)

// The database tool door's codes and words (slice S2b, part A; design B.10,
// B.11, G.4). Every code is either PASSING (sent only as 429, or as 503 with
// Retry-After: the screens show it in place and the window lives) or OVER
// (any other status: the door ended the window the request named before it
// wrote the answer). dbmCodePassing is the one list of the passing codes; a
// test holds every answer the door writes to it (dbmanager_door_test.go).
//
// Each page says what happened, who acts and the next step, in English and
// Turkish saying the same. The cause is named only to the screens' own
// navigation (Sec-Fetch-Site: same-origin); any other request reads the
// generic sentence.

type dbmCode string

const (
	// The generic page: no window, an unknown or spent start code, a key the
	// door does not know, a request that is not the screens' own navigation.
	dbmCodeOpenAgain dbmCode = "DBM_OPEN_AGAIN"
	dbmCodeStart     dbmCode = "DBM_START"

	// Ends (OVER).
	dbmCodeIdle           dbmCode = "DBM_ENDED_IDLE"
	dbmCodeSignedOut      dbmCode = "DBM_ENDED_SIGNED_OUT"
	dbmCodeLogInAs        dbmCode = "DBM_ENDED_LOG_IN_AS"
	dbmCodeReturn         dbmCode = "DBM_ENDED_RETURN"
	dbmCodeAddress        dbmCode = "DBM_ENDED_ADDRESS"
	dbmCodeReplaced       dbmCode = "DBM_ENDED_REPLACED"
	dbmCodeOldest         dbmCode = "DBM_ENDED_OLDEST"
	dbmCodeDeleted        dbmCode = "DBM_ENDED_DELETED"
	dbmCodePassword       dbmCode = "DBM_ENDED_PASSWORD"
	dbmCodeSuspended      dbmCode = "DBM_ENDED_SUSPENDED"
	dbmCodeTurnedOff      dbmCode = "DBM_ENDED_TURNED_OFF"
	dbmCodeToolRestarted  dbmCode = "DBM_ENDED_TOOL_RESTARTED"
	dbmCodeStopped        dbmCode = "DBM_ENDED_STOPPED"
	dbmCodeLicence        dbmCode = "DBM_ENDED_LICENCE"
	dbmCodePanelRestarted dbmCode = "DBM_ENDED_PANEL_RESTARTED"
	dbmCodeNotReachable   dbmCode = "DBM_ENDED_NOT_REACHABLE"
	dbmCodeTeamMember     dbmCode = "DBM_ENDED_TEAM_MEMBER"
	dbmCodeAddressList    dbmCode = "DBM_ENDED_ADDRESS_LIST"
	dbmCodeRefused        dbmCode = "DBM_ENDED_REFUSED"
	dbmCodeOtherSignin    dbmCode = "DBM_ENDED_OTHER_SIGNIN"
	dbmCodeNoPanelCookie  dbmCode = "DBM_ENDED_NO_PANEL_COOKIE"
	dbmCodeTooLarge       dbmCode = "DBM_ENDED_TOO_LARGE"
	dbmCodeNotFound       dbmCode = "DBM_NOT_FOUND"
	dbmCodeMethod         dbmCode = "DBM_METHOD"
	dbmCodeCrossSite      dbmCode = "DBM_CROSS_SITE"
	dbmCodeServiceWorker  dbmCode = "DBM_SERVICE_WORKER"
	dbmCodeUpgrade        dbmCode = "DBM_UPGRADE"
	dbmCodePresence       dbmCode = "DBM_PRESENCE"
	dbmCodePass           dbmCode = "DBM_PASS"
	dbmCodeEnterRefused   dbmCode = "DBM_ENTER_REFUSED"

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

	// Passing.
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
	dbmCodeStartUnknown:     http.StatusServiceUnavailable,
	dbmCodeTooMany:          http.StatusTooManyRequests,
	dbmCodeCheckUnavailable: http.StatusServiceUnavailable,
	dbmCodeNotAnswering:     http.StatusServiceUnavailable,
	dbmCodeBadAnswer:        http.StatusServiceUnavailable,
	dbmCodeNotAvailable:     http.StatusServiceUnavailable,
	dbmCodeDoorFault:        http.StatusServiceUnavailable,
}

// dbmStatusPassing: the status lets the window live (the one rule).
func dbmStatusPassing(status int, retryAfter string) bool {
	return status == http.StatusTooManyRequests || (status == http.StatusServiceUnavailable && retryAfter != "")
}

const dbmBackEN, dbmBackTR = "Back to the panel's databases", "Panelin veritabanlarına dön"

var dbmGeneric = [2]string{
	"Open the database again from the panel.",
	"Veritabanını panelden yeniden açın.",
}

// dbmWords are the page's sentences, English and Turkish ({n}: minutes).
var dbmWords = map[dbmCode][2]string{
	dbmCodeOpenAgain: dbmGeneric,
	dbmCodeStart: {
		"The database tool opens from the panel. In the panel, open a domain's Databases and press Open beside a database; the tool then opens here, in its own window.",
		"Veritabanı aracı panelden açılır. Panelde bir alan adının Veritabanları bölümünü açın ve bir veritabanının yanındaki Aç düğmesine basın; araç burada, kendi penceresinde açılır.",
	},
	dbmCodeIdle: {
		"This window was closed after {n} minutes without use. Open the database again from the panel.",
		"Bu pencere {n} dakika kullanılmadığı için kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeSignedOut: dbToolsWords[dbToolsReasonSignedOut],
	dbmCodeLogInAs:   dbToolsWords[dbToolsReasonEndedLogInAs],
	dbmCodeReturn:    dbToolsWords[dbToolsReasonEndedReturn],
	dbmCodeAddress: {
		"This browser now reaches the server from another network address than when this window was opened, so the window was closed. Open the database again from the panel.",
		"Bu tarayıcı sunucuya artık bu pencere açıldığındakinden başka bir ağ adresinden ulaşıyor; bu yüzden pencere kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeReplaced: {
		"This database was opened in another window, so this one was closed.",
		"Bu veritabanı başka bir pencerede açıldı, bu yüzden bu pencere kapatıldı.",
	},
	dbmCodeOldest: {
		"You opened more databases than the panel keeps open at once, so the oldest window was closed. Open it again from the panel if you need it.",
		"Panelin aynı anda açık tuttuğundan fazla veritabanı açtınız, bu yüzden en eski pencere kapatıldı. Gerekirse panelden yeniden açın.",
	},
	dbmCodeDeleted: {
		"This database or its user was deleted, or is no longer yours to open, so this window was closed.",
		"Bu veritabanı ya da kullanıcısı silindi ya da artık sizin açabileceğiniz bir veritabanı değil, bu yüzden bu pencere kapatıldı.",
	},
	dbmCodePassword: {
		"The user's password was changed, so this window was closed. Open the database again from the panel.",
		"Kullanıcının parolası değiştirildi, bu yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeSuspended: {
		"This account is suspended, so the database tool is closed. The reseller or administrator named in the panel can lift the suspension.",
		"Bu hesap askıya alındı; veritabanı aracı kapalı. Askıyı paneldeki bayi ya da yönetici kaldırabilir.",
	},
	dbmCodeTurnedOff: {
		"The database tool was turned off on this server. Your administrator decides whether to turn it on again.",
		"Veritabanı aracı bu sunucuda kapatıldı. Yeniden açılıp açılmayacağına yöneticiniz karar verir.",
	},
	dbmCodeToolRestarted: {
		"The database tool was restarted, so this window was closed. Open the database again from the panel; it works again.",
		"Veritabanı aracı yeniden başlatıldı, bu yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın; yeniden çalışır.",
	},
	dbmCodeStopped: {
		"The panel stopped this subscription's database tool to make sure a closed window cannot be used again, so this window was closed too. Open the database again from the panel.",
		"Panel, kapatılan bir pencerenin yeniden kullanılamayacağından emin olmak için bu aboneliğin veritabanı aracını durdurdu; bu yüzden bu pencere de kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeLicence: {
		"The panel's licence is not active, so the database tool is closed like every panel screen. Websites and databases keep running. The server administrator renews the licence in the panel; then open the database again.",
		"Panelin lisansı etkin değil; veritabanı aracı da her panel ekranı gibi kapalı. Web siteleri ve veritabanları çalışmaya devam eder. Sunucu yöneticisi lisansı panelde yeniler; sonra veritabanını yeniden açın.",
	},
	dbmCodePanelRestarted: {
		"The panel was restarted, so this window was closed. Open the database again from the panel.",
		"Panel yeniden başlatıldı, bu yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeNotReachable: {
		"The database tool stopped answering. Open the database again from the panel; if it happens again, tell your administrator.",
		"Veritabanı aracı yanıt vermeyi bıraktı. Veritabanını panelden yeniden açın; yine olursa yöneticinize söyleyin.",
	},
	dbmCodeTeamMember: {
		"Team members cannot open the database tool. The account's owner opens it from the panel.",
		"Ekip üyeleri veritabanı aracını açamaz. Hesabın sahibi onu panelden açar.",
	},
	dbmCodeAddressList: {
		"Administrator sign-in is accepted only from the listed addresses, and this address is not one of them, so this window was closed. Connect from a listed address and open the database again from the panel.",
		"Yönetici girişi yalnız listelenen adreslerden kabul edilir ve bu adres onlardan biri değil; bu yüzden bu pencere kapatıldı. Listelenen bir adresten bağlanın ve veritabanını panelden yeniden açın.",
	},
	dbmCodeRefused: {
		"The panel refused this window's request for your sign-in, so the window was closed. Open the panel: it says why and what to do.",
		"Panel, girişiniz için bu pencerenin isteğini reddetti; bu yüzden pencere kapatıldı. Paneli açın: nedenini ve ne yapılacağını orada söyler.",
	},
	dbmCodeOtherSignin: {
		"This window belongs to another sign-in to the panel than this browser's, so it was closed. Open the database again from the panel.",
		"Bu pencere bu tarayıcınınkine değil, panele yapılmış başka bir girişe ait; bu yüzden kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeNoPanelCookie: {
		"This window's request came without the panel's sign-in cookie, so the window was closed. If you are still signed in to the panel, open the database again from it; if not, sign in to the panel first.",
		"Bu pencerenin isteği panelin giriş çerezi olmadan geldi; bu yüzden pencere kapatıldı. Panele girişiniz sürüyorsa veritabanını oradan yeniden açın; sürmüyorsa önce panele giriş yapın.",
	},
	dbmCodeTooLarge: {
		"What this window sent is larger than the database tool takes (1 MiB), so nothing was changed and the window was closed. Open the database again from the panel and send it in smaller parts, or use the panel's own Import for a large file.",
		"Bu pencerenin gönderdiği veri veritabanı aracının aldığından (1 MiB) büyük; hiçbir şey değişmedi ve pencere kapatıldı. Veritabanını panelden yeniden açın ve daha küçük parçalar hâlinde gönderin ya da büyük bir dosya için panelin kendi İçe aktar düğmesini kullanın.",
	},
	dbmCodeNotFound: {
		"This is not an address of the database tool, so nothing was opened. Open the database again from the panel.",
		"Bu, veritabanı aracının bir adresi değil; hiçbir şey açılmadı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeMethod: {
		"The database tool does not take this kind of request, so nothing was changed. Open the database again from the panel.",
		"Veritabanı aracı bu tür bir isteği almaz; hiçbir şey değişmedi. Veritabanını panelden yeniden açın.",
	},
	dbmCodeCrossSite: {
		"This request came from another website or another page of this server, not from the panel's Open button or the database tool's own screens, so it was refused and nothing was changed. Open the database from the panel.",
		"Bu istek panelin Aç düğmesinden ya da veritabanı aracının kendi ekranlarından değil, başka bir web sitesinden ya da bu sunucunun başka bir sayfasından geldi; reddedildi ve hiçbir şey değişmedi. Veritabanını panelden açın.",
	},
	dbmCodeServiceWorker: {
		"The database tool's address does not allow background scripts, so this request was refused. The tool works without it.",
		"Veritabanı aracının adresi arka plan betiklerine izin vermez; bu istek reddedildi. Araç onsuz çalışır.",
	},
	dbmCodeUpgrade: {
		"The database tool does not take connections of this kind, so this request was refused and nothing was changed.",
		"Veritabanı aracı bu türde bağlantı almaz; bu istek reddedildi ve hiçbir şey değişmedi.",
	},
	dbmCodePresence: {
		"The database tool's screens report use to the panel's door only, so this request was refused and the window was closed. Open the database again from the panel.",
		"Veritabanı aracının ekranları kullanımı yalnız panelin kapısına bildirir; bu istek reddedildi ve pencere kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodePass: {
		"This Open was already used, is more than a minute old, or belongs to another sign-in, so it was not used. Press Open in the panel again; every press makes a new one.",
		"Bu Aç zaten kullanılmış, bir dakikadan eski ya da başka bir girişe ait; kullanılmadı. Panelde Aç'a yeniden basın; her basış yenisini oluşturur.",
	},
	dbmCodeEnterRefused: {
		"The database tool could not open this database. The panel's Databases page shows what to do.",
		"Veritabanı aracı bu veritabanını açamadı. Ne yapılacağı panelin Veritabanları sayfasında görünür.",
	},
	dbmCodeTooMany: {
		"Too many requests came from this window or address in a short time. Nothing to do; wait a moment and it works again.",
		"Bu pencereden ya da adresten kısa sürede çok fazla istek geldi. Bir şey yapmanız gerekmez; biraz bekleyin, yeniden çalışır.",
	},
	dbmCodeCheckUnavailable: {
		"The panel cannot check your sign-in right now, so this window waits. Nothing to do; it works again as soon as the panel can check.",
		"Panel şu an oturumunuzu denetleyemiyor; bu yüzden bu pencere bekliyor. Bir şey yapmanız gerekmez; panel denetleyebildiği anda yeniden çalışır.",
	},
	dbmCodeNotAnswering: {
		"The database tool did not answer just now, so nothing was done. Nothing to do; try again in a moment.",
		"Veritabanı aracı az önce yanıt vermedi; hiçbir şey yapılmadı. Bir şey yapmanız gerekmez; birazdan yeniden deneyin.",
	},
	dbmCodeBadAnswer: {
		"The database tool's answer was not one the panel passes on, so it was not shown. Nothing to do; try again in a moment. If it happens again, tell your administrator.",
		"Veritabanı aracının yanıtı panelin ilettiği türden değildi; gösterilmedi. Bir şey yapmanız gerekmez; birazdan yeniden deneyin. Yine olursa yöneticinize söyleyin.",
	},
	dbmCodeNotAvailable: {
		"This part of the database tool is not available in this panel's build, so nothing was done. Your administrator installs a published CelikPanel release; then it works.",
		"Veritabanı aracının bu bölümü bu panel derlemesinde yok; hiçbir şey yapılmadı. Yöneticiniz yayımlanmış bir CelikPanel sürümü kurar; sonra çalışır.",
	},
	dbmCodeDoorFault: {
		"The panel's door to the database tool met an error, so this request was not done. Nothing to do; try again in a moment. If it happens again, tell your administrator.",
		"Panelin veritabanı aracına açılan kapısı bir hatayla karşılaştı; bu istek yapılmadı. Bir şey yapmanız gerekmez; birazdan yeniden deneyin. Yine olursa yöneticinize söyleyin.",
	},
}

// dbmEnterSuffix ends every page of a refusal at enter: the card shows the
// state with its fix (design C.3, G.4).
var dbmEnterSuffix = [2]string{
	" The panel's Databases page shows what to do.",
	" Ne yapılacağı panelin Veritabanları sayfasında görünür.",
}

// dbmEnterWords are the first sentences of design G.3 for each state that
// arises at enter (and, for the tool's answers G.3 has no state for, words of
// the same kind); the page adds dbmEnterSuffix.
var dbmEnterWords = map[dbmCode][2]string{
	dbmCodeNotYours: {
		"This database or its user was deleted, or is no longer yours to open, so the tool did not open it.",
		"Bu veritabanı ya da kullanıcısı silindi ya da artık sizin açabileceğiniz bir veritabanı değil; araç onu açmadı.",
	},
	dbmCodeSuspendedSub: {"This subscription is suspended, so the database tool does not open.", "Bu abonelik askıya alındı; veritabanı aracı açılmaz."},
	dbmCodeNoPassword: {
		"This user's password is not stored in the panel, so the tool cannot open as it.",
		"Bu kullanıcının parolası panelde kayıtlı değil, bu yüzden araç onunla açılamıyor.",
	},
	dbmCodeNotLocal: {
		"This database is not on this server's own database server, so the tool does not open it.",
		"Bu veritabanı bu sunucunun kendi veritabanı sunucusunda değil; bu yüzden araç onu açmaz.",
	},
	dbmCodeEngineDown: {"The database server is not running, so the tool does not open.", "Veritabanı sunucusu çalışmıyor; araç açılmaz."},
	dbmCodeEngineSocket: {
		"The database tool cannot reach the database server's socket on this server.",
		"Veritabanı aracı bu sunucudaki veritabanı sunucusunun soketine ulaşamıyor.",
	},
	dbmCodeLifeTooShort: {"Your panel sign-in ends in under two minutes.", "Panel oturumunuz iki dakikadan kısa sürede bitiyor."},
	dbmCodePasswordRefused: {
		"The database did not accept this user's stored password.",
		"Veritabanı bu kullanıcının kayıtlı parolasını kabul etmedi.",
	},
	dbmCodePrivilegedUser: {
		"This database's first user has rights over the whole server, and the tool does not open as such a user.",
		"Bu veritabanının ilk kullanıcısı bütün sunucu üzerinde yetkili ve araç böyle bir kullanıcıyla açılmaz.",
	},
	dbmCodeNoPasswordCheck: {
		"The database server lets this user in without checking its password, and the tool opens only as a user whose password is checked.",
		"Veritabanı sunucusu bu kullanıcıyı parolasını denetlemeden içeri alıyor; araç yalnız parolası denetlenen bir kullanıcıyla açılır.",
	},
	dbmCodeDatabaseNotListed: {
		"This database's first user can reach databases other than this subscription's own on this server, and the tool does not open as such a user.",
		"Bu veritabanının ilk kullanıcısı bu sunucuda bu aboneliğin kendi veritabanları dışındaki veritabanlarına da ulaşabiliyor; araç böyle bir kullanıcıyla açılmaz.",
	},
	dbmCodeTooManyConnections: {
		"The database has no free connection for this user right now.",
		"Veritabanında bu kullanıcı için şu an boş bağlantı yok.",
	},
	dbmCodeCapOwn:            {"You have the database tool open in too many places.", "Veritabanı aracını çok fazla yerde açtınız."},
	dbmCodeCapAll:            {"The database tool has as many sign-ins as it takes at once.", "Veritabanı aracı aynı anda alabileceği kadar oturum açmış durumda."},
	dbmCodePanelToolDisagree: {"The database tool cannot open right now.", "Veritabanı aracı şu an açılamıyor."},
	dbmCodeInternal:          {"The panel could not reach the database tool.", "Panel veritabanı aracına ulaşamadı."},
	dbmCodeEngineUnreachable: {"The database tool could not connect to the database server.", "Veritabanı aracı veritabanı sunucusuna bağlanamadı."},
	dbmCodeSignInSlow:        {"The database server did not finish the sign-in in time.", "Veritabanı sunucusu girişi zamanında tamamlamadı."},
	dbmCodeSignInFailed:      {"The database server did not let the tool sign in.", "Veritabanı sunucusu aracın giriş yapmasına izin vermedi."},
	dbmCodeEndedWhileOpening: {"This Open was ended while the tool was signing in.", "Bu açma, araç giriş yaparken sonlandırıldı."},
	dbmCodeDidNotStart:       {"The database tool did not start.", "Veritabanı aracı başlamadı."},
	dbmCodeControlRefused:    {"The database tool refused the panel's connection.", "Veritabanı aracı panelin bağlantısını reddetti."},
	dbmCodeStartUnknown:      {"The panel could not tell whether the tool started.", "Panel aracın başlayıp başlamadığını anlayamadı."},

	// Part C (design G.3, the customer's words; G.4 for a refusal at enter):
	// a stop owed, the panel's start, and the Agent's states an Open can meet.
	dbmCodeStopPending: {
		"The database tool of this subscription is being restarted, so it did not open.",
		"Bu aboneliğin veritabanı aracı yeniden başlatılıyor; bu yüzden açılmadı.",
	},
	dbmCodeStarting: {
		"The database tool is getting ready after the panel started.",
		"Veritabanı aracı panel başladıktan sonra hazırlanıyor.",
	},
	dbmCodeOff: {
		"The database tool is turned off on this server.",
		"Veritabanı aracı bu sunucuda kapalı.",
	},
	dbmCodeInstalling: dbmBeingTurned,
	dbmCodeRemoving:   dbmBeingTurned,
	dbmCodePreparing: {
		"The database tool is getting ready.",
		"Veritabanı aracı hazırlanıyor.",
	},
	dbmCodeNotHTTPS: {
		"The tool opens only at the panel's secure address, which this server does not have yet.",
		"Araç yalnız panelin güvenli adresinde açılır; bu sunucuda henüz yok.",
	},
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
}

// dbmBeingTurned and dbmCannotOpenNow are the first sentences of design
// G.3's words for states the customer cannot act on ("as Port in use").
var (
	dbmBeingTurned = [2]string{
		"The database tool is being turned on or off on this server right now.",
		"Veritabanı aracı şu anda bu sunucuda açılıyor ya da kapatılıyor.",
	}
	dbmCannotOpenNow = [2]string{
		"The database tool cannot open right now.",
		"Veritabanı aracı şu an açılamıyor.",
	}
)

func init() {
	for code, words := range dbmEnterWords {
		dbmWords[code] = [2]string{words[0] + dbmEnterSuffix[0], words[1] + dbmEnterSuffix[1]}
	}
}

// dbmWordsFor returns a code's words with {n} filled.
func dbmWordsFor(code dbmCode, minutes int) [2]string {
	words, ok := dbmWords[code]
	if !ok {
		words = dbmGeneric
	}
	if minutes <= 0 {
		minutes = sessionIdleDefault
	}
	for i := range words {
		words[i] = strings.ReplaceAll(words[i], "{n}", strconv.Itoa(minutes))
	}
	return words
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
	words := dbmWordsFor(code, minutes)
	setDBToolsOwnHeaders(w.Header())
	setDBManagerDoorMark(w.Header())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	var page strings.Builder
	row := dbmStateFor(code)
	page.WriteString(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Database tool</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:36rem;margin:3rem auto;padding:0 1rem;color:#1f2328;background:#fff}h1{font-size:1.25rem}p{margin:.5rem 0}a{color:#0969da}hr{border:0;border-top:1px solid #d0d7de;margin:1.5rem 0}@media (prefers-color-scheme:dark){body{color:#e6edf3;background:#0d1117}a{color:#58a6ff}hr{border-top-color:#30363d}}</style>
</head><body data-dbm-code="`)
	page.WriteString(html.EscapeString(string(code)))
	page.WriteString(`" data-dbm-kind="` + html.EscapeString(row.Kind) + `" data-dbm-who="` + html.EscapeString(row.Who) +
		`" data-dbm-next="` + html.EscapeString(row.Next))
	page.WriteString("\">\n<h1>Database tool</h1>\n<p>")
	page.WriteString(html.EscapeString(words[0]))
	page.WriteString("</p>\n<p><a href=\"" + dbmBackPath + "\">" + html.EscapeString(dbmBackEN) + "</a></p>\n")
	page.WriteString("<hr>\n<h1 lang=\"tr\">Veritabanı aracı</h1>\n<p lang=\"tr\">")
	page.WriteString(html.EscapeString(words[1]))
	page.WriteString("</p>\n<p lang=\"tr\"><a href=\"" + dbmBackPath + "\">" + html.EscapeString(dbmBackTR) + "</a></p>\n</body></html>\n")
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
func writeDBManagerErrorJSON(w http.ResponseWriter, status int, code dbmCode, minutes int) {
	var body dbmErrorBody
	words := dbmWordsFor(code, minutes)
	body.Error.Code, body.Error.Message, body.Error.MessageTR = code, words[0], words[1]
	row := dbmStateFor(code)
	body.Error.Kind, body.Error.Who, body.Error.Next = row.Kind, row.Who, row.Next
	writeDBManagerJSON(w, status, body)
}
