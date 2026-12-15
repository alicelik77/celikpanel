package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dbmanagerpin"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The database card's states, the opening page and the Components entry's
// block (slice S3, 13 December 2026; brief items 4-6; the API file the web
// builds against is the planner's contract).
//
//   - Every state leaves the panel in one shape (the planner's decision 1):
//     its code, kind, who acts, the fix as a named action for THIS reader
//     (a customer never receives an administrator's action), and the
//     sentence for this reader in English and Turkish.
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

// dbmWordsOut is a sentence in both interface languages.
type dbmWordsOut struct {
	EN string `json:"en"`
	TR string `json:"tr"`
}

// dbmStateOut is one state in the shape of the planner's decision 1.
type dbmStateOut struct {
	Code  string      `json:"code"`
	Kind  string      `json:"kind"`
	Who   string      `json:"who"`
	Next  string      `json:"next"`
	Words dbmWordsOut `json:"words"`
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
		if vars[i+1] == "" {
			continue
		}
		for j := range words {
			words[j] = strings.ReplaceAll(words[j], "{"+vars[i]+"}", vars[i+1])
		}
	}
	// Fix round 1 of S3 (decision 6): a name the reading did not give is
	// never a placeholder or "not named": the sentence without the name.
	words = dbmWithoutHoles(code, words)
	return dbmStateOut{Code: string(code), Kind: row.Kind, Who: row.Who, Next: next, Words: dbmWordsOut{EN: words[0], TR: words[1]}}
}

// dbmCardWordsOf is the card's sentence: its own copy where the card says
// more than the door's page (an action on this screen), otherwise the door's
// words for the same reader.
func dbmCardWordsOf(code dbmCode, reader dbmReader, minutes int, sub int64) [2]string {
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
var dbmCardWords = map[dbmCode][2]string{
	// Design G.3's own words; the card draws [Enter current password] beside
	// them and the smaller "set a new password" offer under them.
	dbmCodeNoPassword: {
		"This user's password is not stored in the panel, so the tool cannot open as it. Enter the user's current password; the panel checks it and keeps it.",
		"Bu kullanıcının parolası panelde kayıtlı değil, bu yüzden araç onunla açılamıyor. Kullanıcının şu anki parolasını girin; panel onu dener ve saklar.",
	},
	dbmCodePasswordRefused: {
		"The database did not accept this user's stored password. Set a new password for the user, so the panel stores the one the database takes; then Open works. " + dbmSetNewPasswordWarningEN,
		"Veritabanı bu kullanıcının kayıtlı parolasını kabul etmedi. Kullanıcıya yeni bir parola verin, böylece panel veritabanının kabul ettiği parolayı saklar; sonra Aç'a basabilirsiniz. " + dbmSetNewPasswordWarningTR,
	},
	dbmCodeInstalling: {
		"The database tool is being turned on on this server right now. Nothing to do; Open works as soon as it is ready.",
		"Veritabanı aracı şu anda bu sunucuda çalıştırılıyor. Bir şey yapmanız gerekmez; hazır olur olmaz Aç'a basabilirsiniz.",
	},
	dbmCodeRemoving: {
		"The database tool is being turned off on this server right now. Nothing to do here.",
		"Veritabanı aracı şu anda bu sunucuda kapatılıyor. Burada yapılacak bir şey yok.",
	},
	dbmCodeOff: {
		"The database tool is turned off on this server. Your administrator decides whether to turn it on; Open works once it is on.",
		"Veritabanı aracı bu sunucuda kapalı. Çalıştırılıp çalıştırılmayacağına yöneticiniz karar verir; çalıştırıldığında Aç'a basabilirsiniz.",
	},
	dbmCodePartlyInstalled: {
		"The database tool is turned off on this server. Your administrator decides whether to turn it on; Open works once it is on.",
		"Veritabanı aracı bu sunucuda kapalı. Çalıştırılıp çalıştırılmayacağına yöneticiniz karar verir; çalıştırıldığında Aç'a basabilirsiniz.",
	},
	dbmCodeStarting: {
		"The database tool is getting ready. Nothing to do; Open works in a moment.",
		"Veritabanı aracı hazırlanıyor. Bir şey yapmanız gerekmez; birazdan Aç'a basabilirsiniz.",
	},
}

// dbmCardAdminWords are the administrator's card sentences (design G.3's
// administrator column; the actions named are on this screen or on
// Components, and what no screen shows is the server's own log, named with
// its command).
var dbmCardAdminWords = map[dbmCode][2]string{
	dbmCodeOff: {
		"The database tool is turned off. Turn it on here; then Open works.",
		"Veritabanı aracı kapalı. Buradan çalıştırın; sonra Aç'a basabilirsiniz.",
	},
	dbmCodePartlyInstalled: {
		"The database tool is only partly turned on: some of its files are missing, so its door is closed. Turn it on again to complete it; then Open works. Or turn it off in Components.",
		"Veritabanı aracı yalnız kısmen çalıştırılmış: dosyalarından bazıları eksik; bu yüzden kapısı kapalı. Tamamlamak için yeniden çalıştırın; sonra Aç'a basabilirsiniz. Ya da Bileşenler'den kapatın.",
	},
	dbmCodeNoScreens: {
		"This panel was built without the database tool's screens, so the tool cannot be turned on or opened. Install a published CelikPanel release; then Open works.",
		"Bu panel veritabanı aracının ekranları olmadan derlenmiş; bu yüzden araç çalıştırılamıyor ve açılamıyor. Yayımlanmış bir CelikPanel sürümü kurun; sonra Aç'a basabilirsiniz.",
	},
	dbmCodeNotCarried: {
		"This panel was built without the database tool's program, so the tool cannot be turned on. Install a published CelikPanel release; then turn the tool on.",
		"Bu panel veritabanı aracının programı olmadan derlenmiş; bu yüzden araç çalıştırılamıyor. Yayımlanmış bir CelikPanel sürümü kurun; sonra aracı çalıştırın.",
	},
	dbmCodeNoEngine: {
		"The database tool needs MariaDB or PostgreSQL on this server. Install one of them first; then turn the tool on.",
		"Veritabanı aracı bu sunucuda MariaDB ya da PostgreSQL ister. Önce birini kurun; sonra aracı çalıştırın.",
	},
	dbmCodePortInUse: {
		"Port 1925, which the tool uses, is taken by another program on this server (or is the panel's own port). Stop that program or move it to another port; the panel tries again by itself every 30 seconds.",
		"Aracın kullandığı 1925 portunu bu sunucuda başka bir program tutuyor (ya da panelin kendi portu). O programı durdurun ya da başka bir porta taşıyın; panel 30 saniyede bir kendiliğinden yeniden dener.",
	},
	dbmCodePortSite: {
		"Port 1925, which the tool uses, is the port of the site {site}. Move the site to another port; the panel tries again by itself every 30 seconds.",
		"Aracın kullandığı 1925 portu {site} sitesinin portu. Siteyi başka bir porta taşıyın; panel 30 saniyede bir kendiliğinden yeniden dener.",
	},
	dbmCodePortUnchecked: {
		"The panel could not read whether a site uses port 1925, so the tool's door stays closed for now. Nothing to do; the panel reads it again by itself every 30 seconds.",
		"Panel 1925 portunu bir sitenin kullanıp kullanmadığını okuyamadı; bu yüzden aracın kapısı şimdilik kapalı. Bir şey yapmanız gerekmez; panel 30 saniyede bir kendiliğinden yeniden okur.",
	},
	dbmCodeNotHTTPS: {
		"The tool opens only at the panel's secure address, and this panel runs without HTTPS. Give the panel its certificate (CELIKPANEL_TLS=1) and restart the panel; then Open works.",
		"Araç yalnız panelin güvenli adresinde açılır ve bu panel HTTPS olmadan çalışıyor. Panele sertifikasını verin (CELIKPANEL_TLS=1) ve paneli yeniden başlatın; sonra Aç'a basabilirsiniz.",
	},
	dbmCodeStarting: {
		"The database tool is getting ready. Nothing to do; Open works in a moment.",
		"Veritabanı aracı hazırlanıyor. Bir şey yapmanız gerekmez; birazdan Aç'a basabilirsiniz.",
	},
	dbmCodeStopFailed: {
		"The panel has not yet been able to close the database tool's earlier instances, so its door stays closed. It keeps trying by itself and opens the tool's door when that succeeds. The agent's messages are in the server's log: sudo journalctl -u celikpanel-agent.",
		"Panel, veritabanı aracının önceki örneklerini henüz kapatamadı; bu yüzden kapısı kapalı kalıyor. Kendiliğinden denemeyi sürdürür ve başarınca aracın kapısını açar. Ajanın iletileri sunucunun günlüğünde: sudo journalctl -u celikpanel-agent.",
	},
	dbmCodeStateUnknown: {
		"The panel could not read whether the database tool is turned on, so its door stays closed for now. Nothing to do; the panel reads it again by itself every 30 seconds. If it lasts, the agent's messages are in the server's log: sudo journalctl -u celikpanel-agent.",
		"Panel veritabanı aracının çalışıp çalışmadığını okuyamadı; bu yüzden kapısı şimdilik kapalı. Bir şey yapmanız gerekmez; panel 30 saniyede bir kendiliğinden yeniden okur. Sürerse ajanın iletileri sunucunun günlüğünde: sudo journalctl -u celikpanel-agent.",
	},
	dbmCodeInstalling: {
		"The database tool is being turned on. Nothing to do; Open works as soon as it is ready.",
		"Veritabanı aracı çalıştırılıyor. Bir şey yapmanız gerekmez; hazır olur olmaz Aç'a basabilirsiniz.",
	},
	dbmCodeRemoving: {
		"The database tool is being turned off. Its open windows were closed; nothing to do.",
		"Veritabanı aracı kapatılıyor. Açık pencereleri kapatıldı; bir şey yapmanız gerekmez.",
	},
	// Fix round 1 of S3 (decision 7): the tool-wide reading names a setting
	// of the owner's on the template units that breaks the tool.
	dbmCodeBreaking: {
		"A setting made on this server ({setting} in {file}) breaks the database tool's sandbox, so the tool does not open. The panel keeps the server owner's setting and does not change it; the server's owner removes it, then Open works.",
		"Bu sunucuda yapılmış bir ayar ({file} dosyasındaki {setting}) veritabanı aracının korumalı alanını bozuyor; bu yüzden araç açılmıyor. Panel sunucu sahibinin ayarını korur ve değiştirmez; sunucunun sahibi onu kaldırır, sonra Aç'a basabilirsiniz.",
	},
}

// dbmTryAgainSoon is the customer's words for an unknown result inside the
// server (the administrator reads its own copy).
var dbmTryAgainSoon = [2]string{
	"The database tool could not get ready just now. Nothing to do; press Open again in a moment. If it happens again, tell the server's administrator.",
	"Veritabanı aracı az önce hazırlanamadı. Bir şey yapmanız gerekmez; birazdan Aç'a yeniden basın. Yine olursa sunucu yöneticisine söyleyin.",
}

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
var dbmAgentAdminWords = map[dbmCode][2]string{
	dbmCodeTemplateChanged: {
		"The database tool's file {file} was changed on this server. The panel keeps that file and does not overwrite it, but while it is kept, CelikPanel's later protection changes to it do not reach it. To have them again, the server's owner moves the file away (keeping a copy if needed) and you turn the tool on again in Components; the panel then writes its own file.",
		"Veritabanı aracının {file} dosyası bu sunucuda değiştirilmiş. Panel o dosyayı korur ve üzerine yazmaz; ama o tutuldukça CelikPanel'in o dosyadaki sonraki koruma değişiklikleri ona ulaşmaz. Onları yeniden almak için sunucunun sahibi dosyayı başka bir yere taşır (gerekirse bir kopyasını saklar) ve siz aracı Bileşenler'den yeniden çalıştırırsınız; panel o zaman kendi dosyasını yazar.",
	},
	dbmCodeReducedProt: {
		"On this server the database tool's address rules are not enforced, so its instances can open network connections beyond this server; the rest of their sandbox is in force. The panel cannot change this; it checks again after every start of its agent.",
		"Bu sunucuda veritabanı aracının adres kuralları uygulanmıyor; bu yüzden örnekleri bu sunucunun dışına ağ bağlantısı açabilir. Korumalı alanlarının geri kalanı yürürlüktedir. Panel bunu değiştiremez; ajanı her başladıktan sonra yeniden denetler.",
	},
	dbmCodeProtUnknown: {
		"The panel has not yet been able to confirm that the database tool's address rules are enforced on this server, so it treats them as not enforced; the rest of the instances' sandbox is in force. Nothing to do; it checks again after every start of its agent.",
		"Panel, veritabanı aracının adres kurallarının bu sunucuda uygulandığını henüz doğrulayamadı; bu yüzden onları uygulanmıyor sayar. Örneklerin korumalı alanının geri kalanı yürürlüktedir. Bir şey yapmanız gerekmez; ajanı her başladıktan sonra yeniden denetler.",
	},
	dbmCodeReducedByOwner: {
		"A setting made on this server ({setting} in {file}) lowers the database tool's protection. The panel keeps the server owner's setting and does not change it; the server's owner removes it to have the full protection again.",
		"Bu sunucuda yapılmış bir ayar ({file} dosyasındaki {setting}) veritabanı aracının korumasını düşürüyor. Panel sunucu sahibinin ayarını korur ve değiştirmez; tam korumayı yeniden almak için sunucunun sahibi onu kaldırır.",
	},
	dbmCodeOwnerSetting: {
		"A setting made on this server ({setting} in {file}) changes the database tool's units. The panel keeps the server owner's setting and does not change it; it does not lower the tool's protection.",
		"Bu sunucuda yapılmış bir ayar ({file} dosyasındaki {setting}) veritabanı aracının birimlerini değiştiriyor. Panel sunucu sahibinin ayarını korur ve değiştirmez; bu ayar aracın korumasını düşürmüyor.",
	},
	dbmCodeSettingUnread: {
		"The panel did not read {file}, where settings of the database tool's units may be: it is not a regular file or folder (a link, for example), it is larger than the panel reads, or it could not be read. Whether it changes the tool's units is not known. The panel keeps it and does not change it; the server's owner checks it.",
		"Panel, veritabanı aracının birimlerinin ayarlarının bulunabileceği {file} yolunu okumadı: orası düz bir dosya ya da klasör değil (örneğin bir bağlantı), panelin okuduğundan büyük ya da okunamadı. Aracın birimlerini değiştirip değiştirmediği bilinmiyor. Panel onu korur ve değiştirmez; sunucunun sahibi onu denetler.",
	},
	dbmCodeSettingsMore: {
		"The folder {file} holds more settings than the panel reads here, so the panel read only some of the settings made on this server for the database tool's units. Whether the others lower the tool's protection is not known. The panel keeps them and does not change them; the server's owner checks that folder.",
		"{file} klasöründe panelin burada okuduğundan daha çok ayar var; bu yüzden panel bu sunucuda veritabanı aracının birimleri için yapılmış ayarların yalnız bir kısmını okudu. Ötekilerin aracın korumasını düşürüp düşürmediği bilinmiyor. Panel onları korur ve değiştirmez; sunucunun sahibi o klasörü denetler.",
	},
	dbmCodeOwnerFile: {
		"A file of the server owner's is at {file}, where the database tool keeps one of its own, so turning the tool on writes nothing over it and is refused while it is there. The server's owner moves it away and then you turn the tool on, or the owner keeps it and the tool stays off.",
		"Veritabanı aracının kendi dosyalarından birini tuttuğu {file} yolunda sunucu sahibinin bir dosyası var; bu yüzden aracı çalıştırmak onun üzerine bir şey yazmaz ve o orada durdukça reddedilir. Sunucunun sahibi onu başka bir yere taşır ve sonra siz aracı çalıştırırsınız ya da sahibi onu tutar ve araç kapalı kalır.",
	},
	dbmCodeAgentAway: {
		"The panel's agent did not answer about the database tool just now, so its state is not known. Nothing to do; the panel asks again by itself every 30 seconds. If it lasts, the agent's messages are in the server's log: sudo journalctl -u celikpanel-agent.",
		"Panelin ajanı veritabanı aracı hakkında az önce yanıt vermedi; bu yüzden durumu bilinmiyor. Bir şey yapmanız gerekmez; panel 30 saniyede bir kendiliğinden yeniden sorar. Sürerse ajanın iletileri sunucunun günlüğünde: sudo journalctl -u celikpanel-agent.",
	},
	dbmCodeHostUnreadable: {
		"The agent could not read this server's state for the database tool just now. Nothing to do; press Open again in a moment. If it happens again, the agent's messages are in the server's log: sudo journalctl -u celikpanel-agent.",
		"Ajan bu sunucunun veritabanı aracı için durumunu az önce okuyamadı. Bir şey yapmanız gerekmez; birazdan Aç'a yeniden basın. Yine olursa ajanın iletileri sunucunun günlüğünde: sudo journalctl -u celikpanel-agent.",
	},
	dbmCodeRecordUnread: {
		"The agent cannot read the database tool's own record on this server, so it changes nothing of the tool. The agent's message in the server's log names the file (sudo journalctl -u celikpanel-agent); the server's owner checks or removes it, then you turn the tool on again in Components.",
		"Ajan bu sunucuda veritabanı aracının kendi kaydını okuyamıyor; bu yüzden araçta hiçbir şeyi değiştirmez. Dosyanın adı sunucunun günlüğündeki ajan iletisinde (sudo journalctl -u celikpanel-agent); sunucunun sahibi onu denetler ya da kaldırır, sonra siz aracı Bileşenler'den yeniden çalıştırırsınız.",
	},
	dbmCodeWriteFailed: {
		"The agent could not write the database tool's files on this server. The agent's message is in the server's log: sudo journalctl -u celikpanel-agent. When its cause is gone, press Open again.",
		"Ajan bu sunucuda veritabanı aracının dosyalarını yazamadı. Ajanın iletisi sunucunun günlüğünde: sudo journalctl -u celikpanel-agent. Nedeni ortadan kalkınca Aç'a yeniden basın.",
	},
	dbmCodeReloadFailed: {
		"The agent wrote the database tool's files, but the service manager did not take them yet. The agent asks it again the next time the tool is opened or turned on; its message is in the server's log: sudo journalctl -u celikpanel-agent.",
		"Ajan veritabanı aracının dosyalarını yazdı ama hizmet yöneticisi onları henüz almadı. Ajan, araç bir sonraki kez açıldığında ya da çalıştırıldığında yeniden ister; iletisi sunucunun günlüğünde: sudo journalctl -u celikpanel-agent.",
	},
	dbmCodeRenderFailed: {
		"The agent could not prepare the database tool's settings for this server. The agent's message is in the server's log: sudo journalctl -u celikpanel-agent. When its cause is gone, press Open again.",
		"Ajan veritabanı aracının ayarlarını bu sunucu için hazırlayamadı. Ajanın iletisi sunucunun günlüğünde: sudo journalctl -u celikpanel-agent. Nedeni ortadan kalkınca Aç'a yeniden basın.",
	},
	dbmCodeLeaseUnknown: {
		"The agent could not confirm that it may change the database tool right now. Nothing to do; press Open again in a moment.",
		"Ajan şu an veritabanı aracını değiştirebileceğini doğrulayamadı. Bir şey yapmanız gerekmez; birazdan Aç'a yeniden basın.",
	},
	dbmCodeStopUnknown: {
		"The agent has not confirmed that the database tool's instance stopped. Nothing to do; the panel asks again by itself.",
		"Ajan veritabanı aracının örneğinin durduğunu henüz doğrulamadı. Bir şey yapmanız gerekmez; panel kendiliğinden yeniden sorar.",
	},
	dbmCodeInvalidSub: {
		"The panel asked the agent about the database tool with a subscription number the agent does not take. Press Open again; if it happens again, the agent's message is in the server's log: sudo journalctl -u celikpanel-agent.",
		"Panel ajana veritabanı aracını, ajanın kabul etmediği bir abonelik numarasıyla sordu. Aç'a yeniden basın; yine olursa ajanın iletisi sunucunun günlüğünde: sudo journalctl -u celikpanel-agent.",
	},
	dbmCodeUnitFailed: {
		"A unit of the database tool failed on this server ({unit}). The next Open starts it afresh; its last messages are in the server's log: sudo journalctl -u {unit}.",
		"Veritabanı aracının bir birimi bu sunucuda başarısız oldu ({unit}). Bir sonraki Aç onu baştan başlatır; son iletileri sunucunun günlüğünde: sudo journalctl -u {unit}.",
	},
	dbmCodeUnitsDiffer: {
		"A setting of the database tool's units on this server ({setting}) differs from the panel's, and the panel does not know why yet (a reload not yet done, for example). Nothing to do now; the next Open reads it again.",
		"Veritabanı aracının birimlerindeki bir ayar ({setting}) bu sunucuda panelinkinden farklı ve panel nedenini henüz bilmiyor (örneğin henüz yapılmamış bir yeniden yükleme). Şimdi bir şey yapmanız gerekmez; bir sonraki Aç onu yeniden okur.",
	},
	dbmCodeRunsNoTemplate: {
		"An instance of the database tool ({unit}) runs on this server although its unit file is gone. The server's owner stops it on the server: sudo systemctl stop {unit}.",
		"Veritabanı aracının bir örneği ({unit}) birim dosyası olmadığı hâlde bu sunucuda çalışıyor. Sunucunun sahibi onu sunucuda durdurur: sudo systemctl stop {unit}.",
	},
}

// dbmUnnamedWords are the administrator's sentences of the codes above for a
// reading that did not give the file, setting, unit or site its sentence
// names (fix round 1 of S3, decision 6): the same facts and the same next
// step, without the name, never a placeholder.
var dbmUnnamedWords = map[dbmCode][2]string{
	dbmCodePortSite: {
		"Port 1925, which the tool uses, is the port of a site on this server. Move the site to another port; the panel tries again by itself every 30 seconds.",
		"Aracın kullandığı 1925 portu bu sunucudaki bir sitenin portu. Siteyi başka bir porta taşıyın; panel 30 saniyede bir kendiliğinden yeniden dener.",
	},
	dbmCodeTemplateChanged: {
		"One of the database tool's files was changed on this server. The panel keeps that file and does not overwrite it, but while it is kept, CelikPanel's later protection changes to it do not reach it. To have them again, the server's owner moves the file away (keeping a copy if needed) and you turn the tool on again in Components; the panel then writes its own file.",
		"Veritabanı aracının dosyalarından biri bu sunucuda değiştirilmiş. Panel o dosyayı korur ve üzerine yazmaz; ama o tutuldukça CelikPanel'in o dosyadaki sonraki koruma değişiklikleri ona ulaşmaz. Onları yeniden almak için sunucunun sahibi dosyayı başka bir yere taşır (gerekirse bir kopyasını saklar) ve siz aracı Bileşenler'den yeniden çalıştırırsınız; panel o zaman kendi dosyasını yazar.",
	},
	dbmCodeReducedByOwner: {
		"A setting made on this server lowers the database tool's protection. The panel keeps the server owner's setting and does not change it; the server's owner removes it to have the full protection again.",
		"Bu sunucuda yapılmış bir ayar veritabanı aracının korumasını düşürüyor. Panel sunucu sahibinin ayarını korur ve değiştirmez; tam korumayı yeniden almak için sunucunun sahibi onu kaldırır.",
	},
	dbmCodeOwnerSetting: {
		"A setting made on this server changes the database tool's units. The panel keeps the server owner's setting and does not change it; it does not lower the tool's protection.",
		"Bu sunucuda yapılmış bir ayar veritabanı aracının birimlerini değiştiriyor. Panel sunucu sahibinin ayarını korur ve değiştirmez; bu ayar aracın korumasını düşürmüyor.",
	},
	dbmCodeSettingUnread: {
		"The panel did not read one of the places where settings of the database tool's units may be: it is not a regular file or folder (a link, for example), it is larger than the panel reads, or it could not be read. Whether it changes the tool's units is not known. The panel keeps it and does not change it; the server's owner checks it.",
		"Panel, veritabanı aracının birimlerinin ayarlarının bulunabileceği yerlerden birini okumadı: orası düz bir dosya ya da klasör değil (örneğin bir bağlantı), panelin okuduğundan büyük ya da okunamadı. Aracın birimlerini değiştirip değiştirmediği bilinmiyor. Panel onu korur ve değiştirmez; sunucunun sahibi onu denetler.",
	},
	dbmCodeSettingsMore: {
		"A folder of the database tool's unit settings holds more settings than the panel reads here, so the panel read only some of the settings made on this server for the tool's units. Whether the others lower the tool's protection is not known. The panel keeps them and does not change them; the server's owner checks that folder.",
		"Veritabanı aracının birim ayarlarının bir klasöründe panelin burada okuduğundan daha çok ayar var; bu yüzden panel bu sunucuda aracın birimleri için yapılmış ayarların yalnız bir kısmını okudu. Ötekilerin aracın korumasını düşürüp düşürmediği bilinmiyor. Panel onları korur ve değiştirmez; sunucunun sahibi o klasörü denetler.",
	},
	dbmCodeOwnerFile: {
		"A file of the server owner's is where the database tool keeps one of its own, so turning the tool on writes nothing over it and is refused while it is there. The server's owner moves it away and then you turn the tool on, or the owner keeps it and the tool stays off.",
		"Veritabanı aracının kendi dosyalarından birini tuttuğu yerde sunucu sahibinin bir dosyası var; bu yüzden aracı çalıştırmak onun üzerine bir şey yazmaz ve o orada durdukça reddedilir. Sunucunun sahibi onu başka bir yere taşır ve sonra siz aracı çalıştırırsınız ya da sahibi onu tutar ve araç kapalı kalır.",
	},
	dbmCodeUnitFailed: {
		"A unit of the database tool failed on this server. The next Open starts it afresh; its last messages are in the server's log: sudo journalctl -u 'celikpanel-dbmanager*'.",
		"Veritabanı aracının bir birimi bu sunucuda başarısız oldu. Bir sonraki Aç onu baştan başlatır; son iletileri sunucunun günlüğünde: sudo journalctl -u 'celikpanel-dbmanager*'.",
	},
	dbmCodeUnitsDiffer: {
		"A setting of the database tool's units on this server differs from the panel's, and the panel does not know why yet (a reload not yet done, for example). Nothing to do now; the next Open reads it again.",
		"Veritabanı aracının birimlerindeki bir ayar bu sunucuda panelinkinden farklı ve panel nedenini henüz bilmiyor (örneğin henüz yapılmamış bir yeniden yükleme). Şimdi bir şey yapmanız gerekmez; bir sonraki Aç onu yeniden okur.",
	},
	dbmCodeBreaking: {
		"A setting made on this server breaks the database tool's sandbox, so the tool does not open. The panel keeps the server owner's setting and does not change it; the server's owner removes it from the tool's unit files in /etc/systemd/system, then Open works.",
		"Bu sunucuda yapılmış bir ayar veritabanı aracının korumalı alanını bozuyor; bu yüzden araç açılmıyor. Panel sunucu sahibinin ayarını korur ve değiştirmez; sunucunun sahibi onu /etc/systemd/system içindeki aracın birim dosyalarından kaldırır, sonra Aç'a basabilirsiniz.",
	},
	dbmCodeRunsNoTemplate: {
		"An instance of the database tool runs on this server although its unit file is gone. The server's owner finds it with sudo systemctl list-units 'celikpanel-dbmanager*' and stops it with sudo systemctl stop followed by its name.",
		"Veritabanı aracının bir örneği birim dosyası olmadığı hâlde bu sunucuda çalışıyor. Sunucunun sahibi onu sudo systemctl list-units 'celikpanel-dbmanager*' ile bulur ve sudo systemctl stop ile adını yazarak durdurur.",
	},
}

// dbmNamedHoles are the names a sentence may hold for a finding.
var dbmNamedHoles = []string{"{site}", "{file}", "{setting}", "{unit}"}

// dbmWithoutHoles: words that still hold a name the reading did not give are
// the code's sentence without the name (decision 6); any other words as they
// are.
func dbmWithoutHoles(code dbmCode, words [2]string) [2]string {
	for _, hole := range dbmNamedHoles {
		if strings.Contains(words[0], hole) || strings.Contains(words[1], hole) {
			if unnamed, ok := dbmUnnamedWords[code]; ok {
				return unnamed
			}
			break
		}
	}
	return words
}

// dbmNotListedState is DBM_DATABASE_NOT_LISTED with its words chosen by the
// right the tool named (its rights words, the tool's own at beta.1 and the
// same at beta.2 and at the pinned beta.3):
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
		state.Words = dbmWordsOut{EN: words[0], TR: words[1]}
		if cause == "unread" {
			state.Kind, state.Who, state.Next = dbmKindUnknown, dbmWhoAnyone, "try_again"
		}
	}
	return state
}

var dbmNotListedOwnUser = [2]string{
	"This database's first user has a right on a database that is not this subscription's own, so the tool does not open as it. Give this database a user of its own in the panel's databases; then press Open again.",
	"Bu veritabanının ilk kullanıcısının bu aboneliğe ait olmayan bir veritabanında hakkı var; bu yüzden araç onunla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
}

var dbmNotListedWords = map[string][2]string{
	"schema":  dbmNotListedOwnUser,
	"table":   dbmNotListedOwnUser,
	"column":  dbmNotListedOwnUser,
	"routine": dbmNotListedOwnUser,
	"shown_database": {
		"The database server shows this database's first user a database that is not this subscription's own, so the tool does not open as it. Give this database a user of its own in the panel's databases; then press Open again.",
		"Veritabanı sunucusu bu veritabanının ilk kullanıcısına bu aboneliğe ait olmayan bir veritabanını gösteriyor; bu yüzden araç onunla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
	},
	"global": {
		"This database's first user has a right across the whole database server, so the tool does not open as it. Give this database a user of its own in the panel's databases; then press Open again.",
		"Bu veritabanının ilk kullanıcısının bütün veritabanı sunucusunda geçerli bir hakkı var; bu yüzden araç onunla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
	},
	"role": {
		"This database's first user holds a role that reaches beyond its own databases, so the tool does not open as it. Give this database a user of its own in the panel's databases; then press Open again.",
		"Bu veritabanının ilk kullanıcısı kendi veritabanlarının ötesine uzanan bir role sahip; bu yüzden araç onunla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
	},
	"proxy": {
		"This database's first user may act as another user of the database server, so the tool does not open as it. Give this database a user of its own in the panel's databases; then press Open again.",
		"Bu veritabanının ilk kullanıcısı veritabanı sunucusunun başka bir kullanıcısı gibi davranabiliyor; bu yüzden araç onunla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
	},
	"other": {
		"This database's first user has a right the tool does not take for a user of one subscription, so the tool does not open as it. Give this database a user of its own in the panel's databases; then press Open again.",
		"Bu veritabanının ilk kullanıcısının, aracın tek bir aboneliğin kullanıcısı için kabul etmediği bir hakkı var; bu yüzden araç onunla açılmaz. Panelin veritabanları bölümünde bu veritabanına kendine ait bir kullanıcı verin; sonra Aç'a yeniden basın.",
	},
	"unread": {
		"The tool could not read this user's rights on the database server, so it did not open as it. Press Open again in a moment; if it happens again, tell the server's administrator.",
		"Araç bu kullanıcının veritabanı sunucusundaki haklarını okuyamadı; bu yüzden onunla açılmadı. Birazdan Aç'a yeniden basın; yine olursa sunucu yöneticisine söyleyin.",
	},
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
	Offered      bool         `json:"offered"`
	Listening    bool         `json:"listening"`
	Turning      string       `json:"turning"`
	CanTurnOn    bool         `json:"can_turn_on"`
	State        *dbmStateOut `json:"state"`
	IdleHint     bool         `json:"idle_hint"`
	FirewallNote *dbmWordsOut `json:"firewall_note"`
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
			"Team members cannot open the database tool. The account's owner opens it from the panel.", "")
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
			"The database tool opens in a browser signed in to the panel. Open the panel in a browser to see its state.", "")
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

// dbmPassBodyLanguage reads the pass request's body: empty, or one JSON
// object whose only field is "language", "en" or "tr". ok is false for
// anything else (nothing is minted).
func dbmPassBodyLanguage(r *http.Request) (string, bool) {
	if r.Body == nil {
		return "", true
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1025))
	if err != nil || len(raw) > 1024 {
		return "", false
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", true
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return "", false
	}
	language := ""
	for name, value := range fields {
		if name != "language" {
			return "", false
		}
		if err := json.Unmarshal(value, &language); err != nil {
			return "", false
		}
	}
	if _, present := fields["language"]; present && language != "en" && language != "tr" {
		return "", false
	}
	return language, true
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
	CanTurnOff   bool          `json:"can_turn_off"`
	State        *dbmStateOut  `json:"state"`
	Protection   *dbmStateOut  `json:"protection"`
	Findings     []dbmStateOut `json:"findings"`
	Owed         []dbmStateOut `json:"owed"`
	FirewallNote *dbmWordsOut  `json:"firewall_note"`
	// FirewallAction: the action the note offers ("let_port_in",
	// "firewall_page", or "" for none; fix round 2 of S3, decision 1).
	FirewallAction string      `json:"firewall_action"`
	RemovalNote    dbmWordsOut `json:"removal_note"`
	ServicesLine   dbmWordsOut `json:"services_line"`
	// PHPToolsNote (slice S4, design G.5): while phpMyAdmin or phpPgAdmin is
	// installed, the administrator's Databases card says that the database
	// tool replaces it and that it is removed in Components (the existing
	// removal). It names only the installed tool(s); null otherwise, and in
	// a build without the tool. The entry is the administrator's alone.
	PHPToolsNote *dbmWordsOut `json:"php_tools_note"`
}

// dbmPHPToolsNote is the note of design G.5 for the PHP tools installed now,
// naming only those (nil when none is). The words for both are the design's.
// Kurulu PHP araçları için G.5 notu; yalnız kurulu olanı adlandırır.
func dbmPHPToolsNote(phpMyAdmin, phpPgAdmin bool) *dbmWordsOut {
	switch {
	case phpMyAdmin && phpPgAdmin:
		return &dbmWordsOut{
			EN: "phpMyAdmin and phpPgAdmin are still installed on this server. The database tool replaces them; remove them in Components when you no longer use them.",
			TR: "phpMyAdmin ve phpPgAdmin bu sunucuda hâlâ kurulu. Veritabanı aracı onların yerini alır; artık kullanmadığınızda Bileşenler'den kaldırın.",
		}
	case phpMyAdmin, phpPgAdmin:
		name := "phpMyAdmin"
		if phpPgAdmin {
			name = "phpPgAdmin"
		}
		return &dbmWordsOut{
			EN: name + " is still installed on this server. The database tool replaces it; remove it in Components when you no longer use it.",
			TR: name + " bu sunucuda hâlâ kurulu. Veritabanı aracı onun yerini alır; artık kullanmadığınızda Bileşenler'den kaldırın.",
		}
	}
	return nil
}

var (
	// The lab's D4 (alpha.169): an open window is not closed; it keeps its
	// last page and says that its next request got no answer.
	dbmRemovalNote = dbmWordsOut{
		EN: "Turning the tool off stops every open database tool window at once: each keeps its last page, and what is done there next gets no answer.",
		TR: "Aracı kapatmak açık olan bütün veritabanı aracı pencerelerini hemen durdurur: her biri son sayfasını gösterir, orada yapılan bir sonraki işlem yanıt almaz.",
	}
	dbmListeningLine = dbmWordsOut{EN: "Listening on port 1925.", TR: "1925 portunda dinliyor."}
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
			if block.State != nil && state == *block.State {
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

var dbmOwedWords = map[string][2]string{
	"reload": {
		"The service manager has not yet taken the database tool's latest files. The agent has it take them the next time the tool is opened or turned on; nothing to do now.",
		"Hizmet yöneticisi veritabanı aracının son dosyalarını henüz almadı. Ajan, araç bir sonraki kez açıldığında ya da çalıştırıldığında onları aldırır; şimdi bir şey yapmanız gerekmez.",
	},
	"stop_sockets": {
		"Some of the database tool's sockets from before its last change are still to be stopped. The agent stops them the next time the tool is opened or turned on; nothing to do now.",
		"Veritabanı aracının son değişiklikten önceki soketlerinden bazıları henüz durdurulmadı. Ajan onları, araç bir sonraki kez açıldığında ya da çalıştırıldığında durdurur; şimdi bir şey yapmanız gerekmez.",
	},
	"stop_instances": {
		"Some of the database tool's instances from before its last change are still to be stopped. The agent stops them the next time the tool is opened or turned on; nothing to do now.",
		"Veritabanı aracının son değişiklikten önceki örneklerinden bazıları henüz durdurulmadı. Ajan onları, araç bir sonraki kez açıldığında ya da çalıştırıldığında durdurur; şimdi bir şey yapmanız gerekmez.",
	},
}

// dbmOwedState is one owed work's state for the administrator.
func dbmOwedState(work string) dbmStateOut {
	words, ok := dbmOwedWords[work]
	if !ok {
		words = [2]string{
			"An earlier change of the database tool's files still owes some work. The agent does it the next time the tool is opened or turned on; nothing to do now.",
			"Veritabanı aracının dosyalarındaki önceki bir değişikliğin hâlâ yapılacak bir işi var. Ajan onu, araç bir sonraki kez açıldığında ya da çalıştırıldığında yapar; şimdi bir şey yapmanız gerekmez.",
		}
	}
	row := dbmStateFor(dbmCodeWorkOwed)
	return dbmStateOut{Code: string(dbmCodeWorkOwed), Kind: row.Kind, Who: row.Who, Next: row.Next, Words: dbmWordsOut{EN: words[0], TR: words[1]}}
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
			services[i].NotOfferedReason = words[0]
		}
	}
	return services
}
