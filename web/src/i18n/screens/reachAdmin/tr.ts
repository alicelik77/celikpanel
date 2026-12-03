// The Turkish half of the screen catalogue part "reachAdmin"; ./en.ts defines its keys.
// "reachAdmin" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { ReachAdminScreenKey } from './en';

export const trReachAdminScreens: Record<ReachAdminScreenKey, string> = {
    'pnow.reach_syncookies_always.title': 'Erişim tablosu bir denetimi dışarıda bırakıyor: bu sunucu her bağlantıyı bir SYN çereziyle yanıtlıyor',
    'pnow.reach_syncookies_always.body': 'Bu sunucuda net.ipv4.tcp_syncookies 2; bu yüzden tablo yeni bir TCP bağlantısını hangi programın yanıtladığını ayırt edemez ve o denetimi dışarıda bırakır: bir sitenin, kendisine ait olmayan boş bir portu dinleyen programı bu sunucudaki diğer programlara yanıt verebilir. Tablonun geri kalanı geçerlidir. Sunucu sahibi değeri çekirdeğin varsayılanı olan 1’e geri çeker: sudo sysctl -w net.ipv4.tcp_syncookies=1; yeniden başlatmadan sonra da kalması için net.ipv4.tcp_syncookies=1 satırını /etc/sysctl.d/99-tcp-syncookies.conf dosyasına yazar. CelikPanel bunu birkaç dakika içinde fark eder, denetimi kendiliğinden geri koyar ve bu satır kaybolur.',
    'err.REACH_SITE_REFUSED': 'Yeni web sitesi oluşturulmadı: CelikPanel onun hesabını, bu sunucudaki her web sitesinin içinde çalıştığı sınırların içine koyamadı. Bir dakika sonra yeniden deneyin; yine reddedilirse sunucunun yöneticisi nedenini sunucudaki ajan günlüğünde bulur.',
};
