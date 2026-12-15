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
		"Veritabanı aracı bu sunucuda kapatıldı. Yeniden çalıştırılıp çalıştırılmayacağına yöneticiniz karar verir.",
	},
	dbmCodeSubSuspended: {
		"This subscription is suspended, so this window was closed. The reseller or the server administrator lifts the suspension in the panel; then open the database again from the panel.",
		"Bu abonelik askıya alındı; bu yüzden bu pencere kapatıldı. Askıyı bayi ya da sunucu yöneticisi panelde kaldırır; sonra veritabanını panelden yeniden açın.",
	},
	dbmCodeStopped: {
		"The panel stopped this subscription's database tool to make sure a closed window cannot be used again, so this window was closed too. Open the database again from the panel.",
		"Panel, kapatılan bir pencerenin yeniden kullanılamayacağından emin olmak için bu aboneliğin veritabanı aracını durdurdu; bu yüzden bu pencere de kapatıldı. Veritabanını panelden yeniden açın.",
	},
	dbmCodeLicence: {
		"The panel's licence is not active, so the database tool is closed like every panel screen. Websites and databases keep running. The server administrator renews the licence in the panel; then open the database again.",
		"Panelin lisansı etkin değil; veritabanı aracı da her panel ekranı gibi kapalı. Web siteleri ve veritabanları çalışmaya devam eder. Sunucu yöneticisi lisansı panelde yeniler; sonra veritabanını yeniden açın.",
	},
	dbmCodeNotReachable: {
		"The panel could not reach the database tool twice in a row, so this window was closed. Open the database again from the panel; if it happens again, tell the server's administrator.",
		"Panel veritabanı aracına art arda iki kez ulaşamadı; bu yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın; yine olursa sunucu yöneticisine söyleyin.",
	},
	dbmCodeToolChanging: {
		"The server's administrator is changing the database tool on this server, so this window was closed. Open the database again from the panel.",
		"Sunucu yöneticisi bu sunucudaki veritabanı aracını değiştiriyor; bu yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın.",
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
		"The database tool could not open this database. Press Open in the panel again in a moment; if it happens again, tell the server administrator.",
		"Veritabanı aracı bu veritabanını açamadı. Birazdan panelde Aç'a yeniden basın; yine olursa sunucu yöneticisine söyleyin.",
	},
	dbmCodeBusy: {
		"The panel is already getting the database tool ready for this subscription, and many Opens are waiting. Nothing to do; press Open again in a moment.",
		"Panel bu abonelik için veritabanı aracını zaten hazırlıyor ve bekleyen çok sayıda açma var. Bir şey yapmanız gerekmez; birazdan Aç'a yeniden basın.",
	},
	dbmCodeBusyOthers: {
		"The database tool is busy getting ready for other accounts. Nothing to do; press Open again in a minute.",
		"Veritabanı aracı başka hesaplar için hazırlanmakla meşgul. Bir şey yapmanız gerekmez; bir dakika sonra Aç'a yeniden basın.",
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
		"The database tool did not answer just now, so nothing was done. Try again in a moment; if it still does not answer, open the database again from the panel.",
		"Veritabanı aracı az önce yanıt vermedi; hiçbir şey yapılmadı. Birazdan yeniden deneyin; yine yanıt vermezse veritabanını panelden yeniden açın.",
	},
	dbmCodeBadAnswer: {
		"The database tool's answer was not one the panel passes on, so it was not shown. Nothing to do; try again in a moment. If it happens again, tell your administrator.",
		"Veritabanı aracının yanıtı panelin ilettiği türden değildi; gösterilmedi. Bir şey yapmanız gerekmez; birazdan yeniden deneyin. Yine olursa yöneticinize söyleyin.",
	},
	// Fix round 1 of S3 (decision 4): the one code every reader but the
	// administrator receives for a cause only the administrator reads, with
	// the general sentence (the administrator's copy: dbmAdminWords).
	dbmCodeNotAvailable: {
		"The database tool cannot open right now. Nothing to do; if it lasts, tell the server's administrator.",
		"Veritabanı aracı şu an açılamıyor. Bir şey yapmanız gerekmez; sürerse sunucu yöneticisine söyleyin.",
	},
	dbmCodeDoorFault: {
		"The panel's door to the database tool met an error, so this request was not done. Nothing to do; try again in a moment. If it happens again, tell your administrator.",
		"Panelin veritabanı aracına açılan kapısı bir hatayla karşılaştı; bu istek yapılmadı. Bir şey yapmanız gerekmez; birazdan yeniden deneyin. Yine olursa yöneticinize söyleyin.",
	},
}

// dbmEnterWords are the words of design G.3 for each state that arises at
// enter (and, for the tool's answers G.3 has no state for, words of the same
// kind). Each page says what happened, who acts and the concrete next step in
// its own sentences (fix round 1: no shared ending that points elsewhere).
var dbmEnterWords = map[dbmCode][2]string{
	dbmCodeNotYours: {
		"This database or its user was deleted, or is no longer yours to open, so the tool did not open it. Nothing to do; the panel's databases list shows the databases you can open.",
		"Bu veritabanı ya da kullanıcısı silindi ya da artık sizin açabileceğiniz bir veritabanı değil; araç onu açmadı. Bir şey yapmanız gerekmez; açabileceğiniz veritabanları panelin veritabanları listesinde görünür.",
	},
	dbmCodeSuspendedSub: {
		"This subscription is suspended, so the database tool does not open. The reseller or the server administrator lifts the suspension in the panel; then press Open again.",
		"Bu abonelik askıya alındı; veritabanı aracı açılmaz. Askıyı bayi ya da sunucu yöneticisi panelde kaldırır; sonra Aç'a yeniden basın.",
	},
	dbmCodeNoPassword: {
		"This user's password is not stored in the panel, so the tool cannot open as it. In the panel's databases, enter the user's current password (or set a new one); then press Open again.",
		"Bu kullanıcının parolası panelde kayıtlı değil, bu yüzden araç onunla açılamıyor. Panelin veritabanları bölümünde kullanıcının şu anki parolasını girin (ya da yeni bir parola verin); sonra Aç'a yeniden basın.",
	},
	dbmCodeNotLocal: {
		"This database is not on this server's own database server, so the tool does not open it. Nothing to do here; this database is managed on the server that holds it.",
		"Bu veritabanı bu sunucunun kendi veritabanı sunucusunda değil; bu yüzden araç onu açmaz. Burada yapılacak bir şey yok; bu veritabanı onu tutan sunucuda yönetilir.",
	},
	dbmCodeEngineDown: {
		"The database server is not running, so the tool does not open. The server administrator starts it on its page under the panel's Components; then press Open again.",
		"Veritabanı sunucusu çalışmıyor; araç açılmaz. Sunucu yöneticisi onu panelin Bileşenler bölümündeki kendi sayfasında başlatır; sonra Aç'a yeniden basın.",
	},
	// The lab's S2: a customer and a reseller read no socket and no
	// Components page; the administrator's copy is in dbmAdminWords.
	dbmCodeEngineSocket: {
		"The database tool cannot reach the database server on this server just now, so it did not open. Your provider (the server's administrator) puts it right; ask them, then press Open again.",
		"Veritabanı aracı şu anda bu sunucudaki veritabanı sunucusuna ulaşamıyor; bu yüzden açılmadı. Bunu sağlayıcınız (sunucunun yöneticisi) düzeltir; ondan isteyin, sonra Aç'a yeniden basın.",
	},
	dbmCodeLifeTooShort: {
		"Your panel sign-in ends in under two minutes, so the tool did not open. Sign in to the panel again; then press Open.",
		"Panel oturumunuz iki dakikadan kısa sürede bitiyor; bu yüzden araç açılmadı. Panele yeniden giriş yapın; sonra Aç'a basın.",
	},
	dbmCodePasswordRefused: {
		"The database did not accept this user's stored password. Set a new password for this user in the panel's databases, so the panel stores the one the database takes; then press Open again.",
		"Veritabanı bu kullanıcının kayıtlı parolasını kabul etmedi. Panelin veritabanları bölümünde bu kullanıcıya yeni bir parola verin, böylece panel veritabanının kabul ettiği parolayı saklar; sonra Aç'a yeniden basın.",
	},
	dbmCodePrivilegedUser: {
		"This database's first user has rights over the whole server, and the tool does not open as such a user. Give this database a user of its own in the panel's databases; then press Open again.",
		"Bu veritabanının ilk kullanıcısı bütün sunucu üzerinde yetkili ve araç böyle bir kullanıcıyla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
	},
	dbmCodeNoPasswordCheck: {
		"The database server lets this user in without checking its password, and the tool opens only as a user whose password is checked. The server administrator makes the database server check this user's password; then press Open again.",
		"Veritabanı sunucusu bu kullanıcıyı parolasını denetlemeden içeri alıyor; araç yalnız parolası denetlenen bir kullanıcıyla açılır. Sunucu yöneticisi veritabanı sunucusunun bu kullanıcının parolasını denetlemesini sağlar; sonra Aç'a yeniden basın.",
	},
	dbmCodeDatabaseNotListed: {
		"This database's first user can reach databases other than this subscription's own on this server, and the tool does not open as such a user. Give this database a user of its own in the panel's databases; then press Open again.",
		"Bu veritabanının ilk kullanıcısı bu sunucuda bu aboneliğin kendi veritabanları dışındaki veritabanlarına da ulaşabiliyor; araç böyle bir kullanıcıyla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
	},
	dbmCodeTooManyConnections: {
		"The database has no free connection for this user right now. Close a program that keeps connections to this database open, or wait a minute; then press Open again.",
		"Veritabanında bu kullanıcı için şu an boş bağlantı yok. Bu veritabanına bağlantıları açık tutan bir programı kapatın ya da bir dakika bekleyin; sonra Aç'a yeniden basın.",
	},
	dbmCodeCapOwn: {
		"You have the database tool open in too many places. Close a database tool window you no longer use, or wait until one closes by itself; then press Open again.",
		"Veritabanı aracını çok fazla yerde açtınız. Artık kullanmadığınız bir veritabanı aracı penceresini kapatın ya da biri kendiliğinden kapanana kadar bekleyin; sonra Aç'a yeniden basın.",
	},
	dbmCodeCapAll: {
		"The database tool has as many sign-ins as it takes at once. Nothing to do; press Open again in a few minutes.",
		"Veritabanı aracı aynı anda alabileceği kadar oturum açmış durumda. Bir şey yapmanız gerekmez; birkaç dakika sonra Aç'a yeniden basın.",
	},
	dbmCodePanelToolDisagree: {
		"The database tool and the panel do not agree about this database right now, so the tool did not open. Press Open again in a minute; if it happens again, tell the server's administrator.",
		"Veritabanı aracı ile panel bu veritabanı hakkında şu an aynı bilgide değil; araç açılmadı. Bir dakika sonra Aç'a yeniden basın; yine olursa sunucu yöneticisine söyleyin.",
	},
	dbmCodeInternal: {
		"The panel could not reach the database tool. Press Open again in a moment; if it happens again, tell the server administrator.",
		"Panel veritabanı aracına ulaşamadı. Birazdan Aç'a yeniden basın; yine olursa sunucu yöneticisine söyleyin.",
	},
	dbmCodeEngineUnreachable: {
		"The database tool could not connect to the database server. Press Open again in a moment; if it happens again, tell the server administrator.",
		"Veritabanı aracı veritabanı sunucusuna bağlanamadı. Birazdan Aç'a yeniden basın; yine olursa sunucu yöneticisine söyleyin.",
	},
	dbmCodeSignInSlow: {
		"The database server did not finish the sign-in in time. Press Open again in a moment; if it happens again, tell the server administrator.",
		"Veritabanı sunucusu girişi zamanında tamamlamadı. Birazdan Aç'a yeniden basın; yine olursa sunucu yöneticisine söyleyin.",
	},
	dbmCodeSignInFailed: {
		"The database server did not let the tool sign in. Press Open again in a moment; if it happens again, tell the server administrator.",
		"Veritabanı sunucusu aracın giriş yapmasına izin vermedi. Birazdan Aç'a yeniden basın; yine olursa sunucu yöneticisine söyleyin.",
	},
	dbmCodeEndedWhileOpening: {
		"This Open was ended while the tool was signing in. Press Open in the panel again.",
		"Bu açma, araç giriş yaparken sonlandırıldı. Panelde Aç'a yeniden basın.",
	},
	dbmCodeDidNotStart: {
		"The database tool did not start, so this database was not opened. Tell the server's administrator; when the tool starts again, open the database again from the panel.",
		"Veritabanı aracı başlamadı; bu yüzden bu veritabanı açılmadı. Sunucu yöneticisine söyleyin; araç yeniden başladığında veritabanını panelden yeniden açın.",
	},
	dbmCodeControlRefused: {
		"The database tool refused the panel's connection, so this database was not opened. Tell the server's administrator; then open the database again from the panel.",
		"Veritabanı aracı panelin bağlantısını reddetti; bu yüzden bu veritabanı açılmadı. Sunucu yöneticisine söyleyin; sonra veritabanını panelden yeniden açın.",
	},
	dbmCodePlatformRefused: {
		"The panel does not start or stop services on this server's operating system, so the database tool does not open here. The server administrator checks CelikPanel's list of supported systems; the tool opens on a server whose system the panel supports.",
		"Panel bu sunucunun işletim sisteminde hizmet başlatıp durdurmaz; bu yüzden veritabanı aracı burada açılmaz. Sunucu yöneticisi CelikPanel'in desteklenen sistemler listesine bakar; araç, sistemi panelce desteklenen bir sunucuda açılır.",
	},
	dbmCodeStartUnknown: {
		"The panel could not tell whether the tool started. Nothing to do; press Open again in a moment.",
		"Panel aracın başlayıp başlamadığını anlayamadı. Bir şey yapmanız gerekmez; birazdan Aç'a yeniden basın.",
	},

	// Part C (design G.3, the customer's words; G.4 for a refusal at enter):
	// a stop owed, the panel's start, and the Agent's states an Open can meet.
	dbmCodeStopPending: {
		"The panel is stopping this subscription's database tool for safety, so it did not open. Nothing to do; open the database again from the panel in a minute.",
		"Panel bu aboneliğin veritabanı aracını güvenlik için durduruyor; bu yüzden açılmadı. Bir şey yapmanız gerekmez; bir dakika sonra veritabanını panelden yeniden açın.",
	},
	dbmCodeStarting: {
		"The database tool is getting ready. Nothing to do; press Open again in a minute.",
		"Veritabanı aracı hazırlanıyor. Bir şey yapmanız gerekmez; bir dakika sonra Aç'a yeniden basın.",
	},
	dbmCodeOff: {
		"The database tool is turned off on this server. The server administrator decides whether to turn it on in the panel; then press Open again.",
		"Veritabanı aracı bu sunucuda kapalı. Çalıştırılıp çalıştırılmayacağına sunucu yöneticisi panelde karar verir; sonra Aç'a yeniden basın.",
	},
	dbmCodeInstalling: dbmBeingTurned,
	dbmCodeRemoving:   dbmBeingTurned,
	dbmCodePreparing: {
		"The database tool is getting ready. Nothing to do; press Open again in a moment.",
		"Veritabanı aracı hazırlanıyor. Bir şey yapmanız gerekmez; birazdan Aç'a yeniden basın.",
	},
	dbmCodeNotHTTPS: {
		"The tool opens only at the panel's secure address, which this server does not have yet. The server administrator gives the panel a secure address; then open the database from that address.",
		"Araç yalnız panelin güvenli adresinde açılır; bu sunucuda henüz yok. Sunucu yöneticisi panele güvenli bir adres verir; sonra veritabanını o adresten açın.",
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

	// Part D fix round 1: the server cannot keep the tool away from the mail
	// ports, so it does not open PostgreSQL databases (the database works).
	dbmCodeNoMailBlock: {
		"The database tool does not open PostgreSQL databases on this server yet. The database itself works as before, and your sites and programs still reach it. Tell the server's administrator; the tool opens it once the server is ready.",
		"Veritabanı aracı bu sunucuda PostgreSQL veritabanlarını henüz açmıyor. Veritabanının kendisi önceki gibi çalışır; siteleriniz ve programlarınız ona ulaşmaya devam eder. Sunucu yöneticisine söyleyin; sunucu hazır olunca araç onu açar.",
	},
}

// dbmBeingTurned and dbmCannotOpenNow are design G.3's words for states the
// customer cannot act on ("as Port in use").
var (
	dbmBeingTurned = [2]string{
		"The database tool is being turned on or off on this server right now. Nothing to do; press Open again in a few minutes.",
		"Veritabanı aracı şu anda bu sunucuda çalıştırılıyor ya da kapatılıyor. Bir şey yapmanız gerekmez; birkaç dakika sonra Aç'a yeniden basın.",
	}
	dbmCannotOpenNow = [2]string{
		"The database tool cannot open right now. Nothing to do; if it lasts, tell the server's administrator.",
		"Veritabanı aracı şu an açılamıyor. Bir şey yapmanız gerekmez; sürerse sunucu yöneticisine söyleyin.",
	}
)

// dbmAdminWords are the administrator's copies (fix round 2): where the
// everyone else's words say "tell the server's administrator", the
// administrator reads where to look on the server, the tool's unit names.
// They are given only to a page or answer of a window, enter or Open whose
// person is the administrator (dbmRefuseAs); every other reader, and the
// /.celikpanel/ended page that is rendered from its address alone, reads
// dbmWords.
var dbmAdminWords = map[dbmCode][2]string{
	dbmCodeEngineSocket: {
		"The database tool cannot reach the database server's socket on this server. The server administrator checks the database server on the panel's Components page; then press Open again.",
		"Veritabanı aracı bu sunucudaki veritabanı sunucusunun soketine ulaşamıyor. Sunucu yöneticisi veritabanı sunucusunu panelin Bileşenler sayfasında denetler; sonra Aç'a yeniden basın.",
	},
	dbmCodeNotAvailable: {
		"This part of the database tool is not available in this panel's build, so nothing was done. Install a published CelikPanel release; then it works.",
		"Veritabanı aracının bu bölümü bu panel derlemesinde yok; hiçbir şey yapılmadı. Yayımlanmış bir CelikPanel sürümü kurun; sonra çalışır.",
	},
	dbmCodeNotReachable: {
		"The panel could not reach the database tool twice in a row, so this window was closed. Open the database again from the panel: the next Open gets the tool ready again. If it happens again, look on the server at the tool's units for this subscription: celikpanel-dbmanager@N.service and its two sockets, celikpanel-dbmanager-http@N.socket and celikpanel-dbmanager-control@N.socket, where N is the subscription's number.",
		"Panel veritabanı aracına art arda iki kez ulaşamadı; bu yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın: sonraki açma aracı yeniden hazırlar. Yine olursa sunucuda aracın bu aboneliğe ait birimlerine bakın: celikpanel-dbmanager@N.service ve iki soketi, celikpanel-dbmanager-http@N.socket ile celikpanel-dbmanager-control@N.socket; N aboneliğin numarasıdır.",
	},
	dbmCodePanelToolDisagree: {
		"The database tool and the panel do not agree about this database right now, so the tool did not open. Press Open again in a minute; if it happens again, look on the server at the tool's unit for this subscription, celikpanel-dbmanager@N.service, where N is the subscription's number.",
		"Veritabanı aracı ile panel bu veritabanı hakkında şu an aynı bilgide değil; araç açılmadı. Bir dakika sonra Aç'a yeniden basın; yine olursa sunucuda aracın bu aboneliğe ait birimine bakın: celikpanel-dbmanager@N.service; N aboneliğin numarasıdır.",
	},
	dbmCodeDidNotStart: {
		"The database tool did not start, so this database was not opened. Look on the server at the tool's unit for this subscription, celikpanel-dbmanager@N.service, where N is the subscription's number; when it starts again, open the database again from the panel.",
		"Veritabanı aracı başlamadı; bu yüzden bu veritabanı açılmadı. Sunucuda aracın bu aboneliğe ait birimine bakın: celikpanel-dbmanager@N.service; N aboneliğin numarasıdır. Araç yeniden başladığında veritabanını panelden yeniden açın.",
	},
	dbmCodeNoMailBlock: {
		"This server cannot keep the database tool away from the mail ports: its firewall program, nftables, cannot match a program's group, or the unified cgroup hierarchy is not mounted. So the tool does not open PostgreSQL databases here; MariaDB databases open as before, and PostgreSQL and its databases run as before. Give the server an nftables that matches a program's group and the unified cgroup hierarchy; the next Open then opens this database by itself.",
		"Bu sunucu veritabanı aracını posta portlarından uzak tutamıyor: güvenlik duvarı programı nftables bir programı grubundan tanıyamıyor ya da birleşik cgroup hiyerarşisi bağlı değil. Bu yüzden araç burada PostgreSQL veritabanlarını açmıyor; MariaDB veritabanları önceki gibi açılır, PostgreSQL ve veritabanları önceki gibi çalışır. Sunucuya bir programı grubundan tanıyan bir nftables ve birleşik cgroup hiyerarşisini sağlayın; sonraki Aç bu veritabanını kendiliğinden açar.",
	},
	dbmCodeControlRefused: {
		"The database tool refused the panel's connection, so this database was not opened. Look on the server at the tool's control socket for this subscription, celikpanel-dbmanager-control@N.socket, and its service, celikpanel-dbmanager@N.service, where N is the subscription's number; then open the database again from the panel.",
		"Veritabanı aracı panelin bağlantısını reddetti; bu yüzden bu veritabanı açılmadı. Sunucuda aracın bu aboneliğe ait denetim soketine, celikpanel-dbmanager-control@N.socket, ve hizmetine, celikpanel-dbmanager@N.service, bakın; N aboneliğin numarasıdır. Sonra veritabanını panelden yeniden açın.",
	},
}

// dbmAdminUnitWords are the administrator's copies of dbmAdminWords where the
// door knows the subscription (fix round 3, D3): they name the real units,
// {sub} being the subscription's number, in place of "@N, where N is the
// subscription's number". Where the door does not know it, dbmAdminWords
// stay; nobody but the administrator reads a unit name.
var dbmAdminUnitWords = map[dbmCode][2]string{
	dbmCodeNotReachable: {
		"The panel could not reach the database tool twice in a row, so this window was closed. Open the database again from the panel: the next Open gets the tool ready again. If it happens again, look on the server at the tool's units for this subscription: celikpanel-dbmanager@{sub}.service and its two sockets, celikpanel-dbmanager-http@{sub}.socket and celikpanel-dbmanager-control@{sub}.socket.",
		"Panel veritabanı aracına art arda iki kez ulaşamadı; bu yüzden bu pencere kapatıldı. Veritabanını panelden yeniden açın: sonraki açma aracı yeniden hazırlar. Yine olursa sunucuda aracın bu aboneliğe ait birimlerine bakın: celikpanel-dbmanager@{sub}.service ve iki soketi, celikpanel-dbmanager-http@{sub}.socket ile celikpanel-dbmanager-control@{sub}.socket.",
	},
	dbmCodePanelToolDisagree: {
		"The database tool and the panel do not agree about this database right now, so the tool did not open. Press Open again in a minute; if it happens again, look on the server at the tool's unit for this subscription, celikpanel-dbmanager@{sub}.service.",
		"Veritabanı aracı ile panel bu veritabanı hakkında şu an aynı bilgide değil; araç açılmadı. Bir dakika sonra Aç'a yeniden basın; yine olursa sunucuda aracın bu aboneliğe ait birimine bakın: celikpanel-dbmanager@{sub}.service.",
	},
	dbmCodeDidNotStart: {
		"The database tool did not start, so this database was not opened. Look on the server at the tool's unit for this subscription, celikpanel-dbmanager@{sub}.service; when it starts again, open the database again from the panel.",
		"Veritabanı aracı başlamadı; bu yüzden bu veritabanı açılmadı. Sunucuda aracın bu aboneliğe ait birimine bakın: celikpanel-dbmanager@{sub}.service. Araç yeniden başladığında veritabanını panelden yeniden açın.",
	},
	dbmCodeControlRefused: {
		"The database tool refused the panel's connection, so this database was not opened. Look on the server at the tool's control socket for this subscription, celikpanel-dbmanager-control@{sub}.socket, and its service, celikpanel-dbmanager@{sub}.service; then open the database again from the panel.",
		"Veritabanı aracı panelin bağlantısını reddetti; bu yüzden bu veritabanı açılmadı. Sunucuda aracın bu aboneliğe ait denetim soketine, celikpanel-dbmanager-control@{sub}.socket, ve hizmetine, celikpanel-dbmanager@{sub}.service, bakın. Sonra veritabanını panelden yeniden açın.",
	},
}

// dbmSentHoldWords are the words of a hold of these codes whose request was,
// or may have been, handed to the tool (X-CelikPanel-Door-Sent: 1; alpha.169
// lab, part 3): the tool's answer did not come back, so whether the request
// was done is not known (D-024: an unknown result is not "nothing
// happened"), and the person looks at the result before sending it again.
// The same words for every reader. A hold with "0" keeps dbmWords.
var dbmSentHoldWords = map[dbmCode][2]string{
	dbmCodeNotAnswering: {
		"The database tool's answer to this request did not come back, so it is not known whether the request was done. Look at the result in the database before you send it again: the change may already have been made. If the tool still does not answer, open the database again from the panel.",
		"Veritabanı aracının bu isteğe yanıtı geri gelmedi; bu yüzden isteğin yapılıp yapılmadığı bilinmiyor. Yeniden göndermeden önce veritabanında sonuca bakın: değişiklik zaten yapılmış olabilir. Araç hâlâ yanıt vermiyorsa veritabanını panelden yeniden açın.",
	},
	dbmCodeBadAnswer: {
		"The database tool's answer to this request was not one the panel passes on, so it did not come back to this window and it is not known whether the request was done. Look at the result in the database before you send it again: the change may already have been made. If it happens again, tell the server's administrator.",
		"Veritabanı aracının bu isteğe yanıtı panelin ilettiği türden değildi; bu yüzden bu pencereye geri gelmedi ve isteğin yapılıp yapılmadığı bilinmiyor. Yeniden göndermeden önce veritabanında sonuca bakın: değişiklik zaten yapılmış olabilir. Yine olursa sunucu yöneticisine söyleyin.",
	},
}

// dbmAnswerWords is the one place the words of the door's refusal or hold
// being written to w are chosen: a hold the door's writer marks "1"
// (dbmAnswerMark, the same reading that writes the header) reads
// dbmSentHoldWords where its code has them; every other answer reads the
// code's words for its reader (dbmWordsOf). Call it once the answer's headers
// (the door's mark, Retry-After) are set.
func dbmAnswerWords(w http.ResponseWriter, status int, code dbmCode, minutes int, admin bool, subscription int64) [2]string {
	if sent, ok := dbmSentHoldWords[code]; ok && dbmAnswerMark(w, status) == "1" {
		return sent
	}
	return dbmWithoutHoles(code, dbmWordsOf(code, minutes, admin, subscription))
}

// dbmCannotOpenNowAdmin is dbmCannotOpenNow's administrator's copy.
var dbmCannotOpenNowAdmin = [2]string{
	"The database tool cannot open on this server right now. Look on the server at the tool's units, celikpanel-dbmanager@.service and its sockets, and at the panel's own log; when the cause is gone, press Open again.",
	"Veritabanı aracı bu sunucuda şu an açılamıyor. Sunucuda aracın birimlerine, celikpanel-dbmanager@.service ve soketlerine, ve panelin kendi günlüğüne bakın; neden ortadan kalkınca Aç'a yeniden basın.",
}

func init() {
	for code, words := range dbmEnterWords {
		dbmWords[code] = words
		if words == dbmCannotOpenNow {
			dbmAdminWords[code] = dbmCannotOpenNowAdmin
		}
	}
}

// dbmWordsFor returns a code's words with {n} filled.
func dbmWordsFor(code dbmCode, minutes int) [2]string {
	return dbmWordsAs(code, minutes, false)
}

// dbmWordsAs returns a code's words with {n} filled: the administrator's
// copy when admin and the code has one.
func dbmWordsAs(code dbmCode, minutes int, admin bool) [2]string {
	return dbmWordsOf(code, minutes, admin, 0)
}

// dbmWordsOf is dbmWordsAs with the subscription the door knows (0 when it
// knows none): the administrator's copy then names the real units
// (dbmAdminUnitWords).
func dbmWordsOf(code dbmCode, minutes int, admin bool, subscription int64) [2]string {
	words, ok := dbmWords[code]
	if !ok {
		words = dbmGeneric
	}
	if own, has := dbmAdminWords[code]; admin && has {
		words = own
	}
	if own, has := dbmAdminUnitWords[code]; admin && has && subscription > 0 {
		words = own
		for i := range words {
			words[i] = strings.ReplaceAll(words[i], "{sub}", strconv.FormatInt(subscription, 10))
		}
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
func writeDBManagerErrorJSON(w http.ResponseWriter, status int, code dbmCode, minutes int, admin bool, subscription int64) {
	var body dbmErrorBody
	code = dbmShownCode(code, admin)
	// The door's mark first, as writeDBManagerJSON sets it: the words read
	// the mark this answer will carry (dbmAnswerWords).
	setDBManagerDoorMark(w.Header())
	words := dbmAnswerWords(w, status, code, minutes, admin, subscription)
	body.Error.Code, body.Error.Message, body.Error.MessageTR = code, words[0], words[1]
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
