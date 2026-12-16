// The Turkish half of the screen catalogue part "mailSigningUnsigned"; ./en.ts defines its keys.
// "mailSigningUnsigned" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { MailSigningUnsignedScreenKey } from './en';

export const trMailSigningUnsignedScreens: Record<MailSigningUnsignedScreenKey, string> = {
    "pnow.mail_signing.conf_kept_unsigned_title": "Giden posta DKIM imzası olmadan çıkıyor",
    "pnow.mail_signing.conf_kept_unsigned": "{domain} panelin metni değil ve olduğu gibi korundu. OpenDKIM’i, Postfix’in postayı ona verdiği inet:8891@127.0.0.1 adresinde anahtar tablosu ve imza tablosuyla dinletmiyor; bu yüzden giden posta imzasız çıkıyor. Sunucu sahibi bu ayarları dosyaya ekler (panelin tam metni {domain}.celikpanel-pending dosyasında), OpenDKIM’i ve ardından paneli yeniden başlatır; panel dosyayı yeniden denetler.",
};
