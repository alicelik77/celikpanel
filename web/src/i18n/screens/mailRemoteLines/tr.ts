import type { MailRemoteLinesScreenKey } from './en';

// The Turkish half; ./en.ts defines the keys.
// Türkçe yarısı; anahtarları ./en.ts tanımlar.

export const trMailRemoteLinesScreens: Record<MailRemoteLinesScreenKey, string> = {
    'pnow.source.mail_remote': 'postaların uzak kopyaları',
    'pnow.mail_remote.title': 'Postalar uzak yere ulaşmıyor: {value} posta kutusu',
    'pnow.mail_remote.title_kept': 'Uzak yerdeki eski posta kopyaları temizlenmiyor: {value} posta kutusu',
    'pnow.mail_remote.action': 'Posta yedeklerini aç',
    'pnow.mail_remote.body_program': 'Kopyaları gönderen program bu sunucuda yok ya da kullanılamıyor ({domain}). Kim işlem yapar: yönetici. Sonraki adım: Posta yedekleri, Uzak kopya sayfasını açın; nedeni ve düğmesi oradadır. Gecelik kopyalar ve postanın kendisi sürer.',
    'pnow.mail_remote.body_place': '“{other}” yeri şunlar için kullanılamadı: {domain}. Kim işlem yapar: o yeri yöneten kişi. Sonraki adım: nedeni için Posta yedekleri, Uzak kopya sayfasına bakın, sonra hedefi Ayarlar, Uzak yedekler bölümünde deneyin. Gönderme kendiliğinden yeniden denenir.',
    'pnow.mail_remote.body_passphrase': '“{other}” yerinin parola cümlesi oradaki kopyaları açmıyor ({domain}): orada, CelikPanel dışında değiştirilmiş. Kim işlem yapar: o yeri yöneten kişi. Sonraki adım: Posta yedekleri, Uzak kopya sayfasını açın; yapılabilecekler oradadır.',
    'pnow.mail_remote.body_store': '“{other}” yerindeki kopyalar kayıp, bozuk ya da bu sunucunun yaptıkları değil ({domain}). Kim işlem yapar: postayı yöneten kişi. Sonraki adım: Posta yedekleri, Uzak kopya sayfasını açın; yapılabilecekler oradadır. CelikPanel kendiliğinden yeni bir depo başlatmaz.',
    'pnow.mail_remote.body_foreign': '“{other}” yerinde bu sunucunun göndermediği kopyalar var ({domain}). Bu yüzden eski kopyaların hiçbiri silinmiyor; gönderme sürüyor. Kim işlem yapar: yönetici. Sonraki adım: Posta yedekleri, Uzak kopya sayfasını açın ve orada hangi sunucunun devam edeceğini seçin.',
    'pnow.mail_remote.body_ahead': '“{other}” yerindeki bir kopyanın tarihi, son gönderilenden daha ileri ({domain}). O tarih geçene kadar eski kopyaların hiçbiri silinmez; gönderme sürüyor. Kim işlem yapar: yönetici. Sonraki adım: sunucunun saatini denetleyin, sonra Posta yedekleri, Uzak kopya sayfasını açın.',
    'pnow.mail_remote.body_kept': 'En yeni kopyalar gönderildi, ama “{other}” yerindeki eskileri temizlenemeyen: {domain}. Sonraki adım: Posta yedekleri, Uzak kopya sayfasını açın; nedeni ve kimin işlem yapacağı oradadır.',
    'pnow.mail_remote.body_night': 'Bu sunucuda iki gündür yeni gecelik kopyası alınmayan: {domain}. Bu yüzden “{other}” adlı uzak yere yeni bir şey gönderilmedi. Kim işlem yapar: yönetici. Sonraki adım: gecenin neden alınmadığı Posta yedekleri sayfasında yazar.',
    'pnow.mail_remote.body_slow': '“{other}” adlı uzak yere gönderilmesi iki gündür ya da daha uzun süredir bitmeyen: {domain}. Kimsenin bir şey yapması gerekmiyor; kendiliğinden sürer. Bu satır kalırsa oraya giden hat bu kadar posta için çok yavaş demektir.',
    'pnow.mail_remote.body': 'Kopyaları “{other}” adlı uzak yere gönderilemeyen: {domain}. Kim işlem yapar: yönetici. Sonraki adım: Posta yedekleri, Uzak kopya sayfasını açın; nedeni oradadır. Kendiliğinden yeniden denenir.',
    'audit.resource.mail_remote_engine': 'Postaların uzak kopyası',
    'dashboard.audit.action.backup.remote.passphrase': 'bir uzak yedek hedefinin parola cümlesine baktı',
    'dashboard.audit.action.mail.remote.engine': 'posta kopyalarını uzak yere gönderen programı kurdu',
    'dashboard.audit.action.mail.remote.failed': 'bir posta kopyası uzak yere gönderilemedi',
    'dashboard.audit.action.mail.remote.own': 'uzak yerdeki posta kopyalarıyla bu sunucunun devam edeceğini söyledi',
    'dashboard.audit.action.mail.remote.plan': 'posta kopyalarının nereye gönderileceğini değiştirdi',
    'dashboard.audit.action.mail.remote.remove': 'uzak yerdeki posta kopyalarının silinmesini istedi',
    'dashboard.audit.action.mail.remote.removed': 'uzak yerdeki posta kopyalarını sildi',
    'dashboard.audit.action.mail.remote.renew': 'bir posta kutusunun uzak kopyaları için yeni bir depo başlattı',
    'dashboard.audit.action.mail.remote.send': 'posta kopyalarını uzak yere gönderdi',
    'dashboard.audit.action.mail.remote.unlisted': 'uzak posta kopyalarını listeden çıkardı; uzak yerde hiçbir şey silinmedi',
    'err.REMOTE_DESTINATION_HAS_MAIL': 'Bu hedefe posta kopyaları gönderiliyor ya da orada onlarla çalışılıyor; bu yüzden kaldırılmadı. Önce uzak kopyayı kapatın (Posta yedekleri, Uzak kopya), sonra hedefi kaldırın.',
    'err.MAIL_REMOTE_UNSUPPORTED': 'Hiçbir şey değişmedi: posta kopyalarını gönderen program bu sistemin paketlerinde çok eski ya da hiç yok ({detail}). Debian 13, Ubuntu 26.04 ve sonrasında çalışır.',
    'err.MAIL_REMOTE_NOTHING_TO_SEND': 'Her kutunun en yeni gecelik kopyası zaten orada ya da son bir dakika içinde denendi.',
    'err.MAIL_REMOTE_STILL_USED': 'Bu kutu hâlâ oraya gönderiliyor; bu yüzden hiçbir şey silinmedi. Önce uzak kopyayı kapatın.',
    'err.MAIL_REMOTE_CHANGED': 'Bu uzak kopya artık sayfanın gösterdiği gibi değil. Sayfa yeniden okundu.',
    'err.PASSPHRASE_PASSWORD_WRONG': 'Parola ya da kod doğru değil.',
    'err.PASSPHRASE_TOO_MANY_TRIES': 'Çok fazla deneme yapıldı. Birkaç dakika bekleyip yeniden deneyin.',
};
