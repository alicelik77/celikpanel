// The Turkish half of the screen catalogue part "mailboxSize"; ./en.ts defines its keys.
// "mailboxSize" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { MailboxSizeScreenKey } from './en';

export const trMailboxSizeScreens: Record<MailboxSizeScreenKey, string> = {
    'mail.size.noLimit': 'Sınır yok',
    'mail.size.noLimitWarn': 'Sınır olmadan posta kutusu, sunucunun diski dolana kadar büyüyebilir; dolu bir disk bütün alan adlarının postasını durdurur.',
    'mail.size.invalid': 'Boyutu GB olarak yazın, örneğin 0,5, 1, 10 ya da 100 (en çok 1024).',
    'mail.size.usedNoLimit': '{used}, sınır yok',
    'err.MAILBOX_SIZE_ABOVE_PLAN': 'Bu barındırma planı en çok {limit} boyutunda posta kutusuna izin veriyor, bu yüzden hiçbir şey değişmedi. {limit} ya da daha küçük bir boyut seçin ya da daha büyük bir plan için sağlayıcınıza veya yöneticiye başvurun.',
    'err.MAILBOX_SIZE_ABOVE_PLAN.no_limit': 'Bu barındırma planı en çok {limit} boyutunda posta kutusuna izin veriyor, bu yüzden sınırı olmayan bir posta kutusu seçilemez ve hiçbir şey değişmedi. {limit} ya da daha küçük bir boyut seçin ya da sağlayıcınıza veya yöneticiye başvurun.',
    'mail.row.copyMail': 'Postasını kopyala…',
    // 23 Dec 2026: a mailbox or a domain is not deleted while mail comes back into it.
    'err.MAIL_BACK_ACTIVE': '{address} kutusuna posta geri getiriliyor, bu yüzden hiçbir şey silinmedi. Önce durdurun (alan adının Posta bölümü, Posta yedekleri, Posta geri getir, Durdur) ya da bitmesini bekleyin, sonra silin.',
};
