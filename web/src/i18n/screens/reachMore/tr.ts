// The Turkish half of the screen catalogue part "reachMore"; ./en.ts defines its keys.
// "reachMore" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { ReachMoreScreenKey } from './en';

export const trReachMoreScreens: Record<ReachMoreScreenKey, string> = {
    'pnow.reach_seen.title_unlisted': '{domain} sitesinin kodu bu sunucuda reddedildi; portları listelenmedi',
    'pnow.reach_seen.unlisted': 'Bu sitenin denemeleri reddedildi; reddedilen denemeler listesi dolu olduğu için portları listelenmedi. Yönetici sitenin kodunu ve programlarını denetler, sürerse siteyi askıya alır.',
    'pnow.reach_seen.leaves_unlisted': 'Bu satır, son reddetmeden 24 saat sonra kendiliğinden kalkar.',
    'pnow.reach_seen_full.title': 'Bu sunucuda web sitelerinin reddedilen denemeler listesi dolmak üzere: 4096 kaydın {other} tanesi dolu',
    'pnow.reach_seen_full.body': 'Bunların {value} tanesi {domain} sitesinin denemeleri. Liste doluyken web sitelerinin denedikleri yine reddedilir, ama yeni denemeler listelenmez: yalnız o sırada reddedilen bir site, portları olmadan bir satır alır. O siteye bakın: açın, kodunu ve programlarını denetleyin, sürerse askıya alın. Listeyi kimsenin boşaltması gerekmez: her kayıt son reddetmeden 24 saat sonra kendiliğinden gider, böylece liste 24 saat içinde boşalır; liste boyutunun %90’ından azını tutunca bu satır kaybolur.',
};
