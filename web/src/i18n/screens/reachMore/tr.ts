// The Turkish half of the screen catalogue part "reachMore"; ./en.ts defines its keys.
// "reachMore" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { ReachMoreScreenKey } from './en';

export const trReachMoreScreens: Record<ReachMoreScreenKey, string> = {
    'pnow.reach_seen.title_unlisted': '{domain} sitesinin kodu bu sunucuda reddedildi; portları listelenmedi',
    'pnow.reach_seen.unlisted': 'Bu sitenin denemeleri reddedildi; reddedilen denemeler listesi dolu olduğu için portları listelenmedi. Yönetici sitenin kodunu ve programlarını denetler, sürerse siteyi askıya alır.',
    'pnow.reach_seen.leaves_unlisted': 'Bu satır, son reddetmeden 24 saat sonra kendiliğinden kalkar.',
    'pnow.reach_seen_full.title': 'Bu sunucuda web sitelerinin reddedilen denemeler listesi dolmak üzere: 4096 kaydın {other} tanesi dolu',
    'pnow.reach_seen_full.body': 'Bunların {value} tanesi {domain} sitesinin denemeleri. Liste doluyken web sitelerinin denedikleri yine reddedilir, ama yeni denemeler listelenmez: yalnız o sırada reddedilen bir site, portları olmadan bir satır alır. O siteye bakın: açın, kodunu ve programlarını denetleyin, sürerse askıya alın. Listeyi kimsenin boşaltması gerekmez: her kayıt son reddetmeden 24 saat sonra kendiliğinden gider, böylece liste 24 saat içinde boşalır; liste boyutunun %90’ından azını tutunca bu satır kaybolur.',
    'pnow.reach_local_range_low.title': 'Bu sunucunun yerel port aralığı {value} numaralı porttan, web sitelerine kapalı portların altından başlıyor',
    'pnow.reach_local_range_low.body': 'net.ipv4.ip_local_port_range {value} numaralı porttan başlayacak biçimde değiştirildi. Çekirdeğin sıradan bağlantılara verebileceği portlar her durumda web sitelerine kapatılamaz; bu yüzden {list} portlarındaki hizmetler web sitelerine yalnız olağan durumlarda kapalıdır. CelikPanel çekirdek ayarlarını değiştirmez. Sunucu sahibi aralığı, /etc/sysctl.d/ altındaki kendi dosyasında {other} numaralı portun üstünden başlayacak biçimde ayarlar; çekirdeğin varsayılanı bunu sağlar: sudo sysctl -w net.ipv4.ip_local_port_range="32768 60999"; /etc/sysctl.d/99-local-port-range.conf dosyasındaki net.ipv4.ip_local_port_range = 32768 60999 satırı bunu yeniden başlatmadan sonra da korur. CelikPanel bunu en çok beş buçuk dakika içinde fark eder ve bu satır kaybolur.',
};
