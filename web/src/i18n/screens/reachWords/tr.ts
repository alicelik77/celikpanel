// The Turkish half of the screen catalogue part "reachWords"; ./en.ts defines its keys.
// "reachWords" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { ReachWordsScreenKey } from './en';

export const trReachWordsScreens: Record<ReachWordsScreenKey, string> = {
    'runtime.risk.inside_services': 'Bu sunucunun kendisindeki hizmetlere bağlantı açmak: web sunucusu, veritabanları, posta giriş portları, DNS, sitenin kendi programları, sunucu sahibinin açtıkları ve hesabının açabildiği yerel soketler; girişi olan her biri kendi girişini ister. Web sitelerinin bu sunucuda erişebildikleri henüz sınırlanmamışsa (sunucunun yöneticisi bunu Şu anki sorunlar’da görür) orada dinleyen her şey de buna dahildir; başka sitelerin programları ve CelikPanel’in kendi portu dahil',
    'err.RUNTIME_APP.port_taken': 'Hiçbir şey değişmedi: bu sunucuda programlar için boş iç port kalmadı. Sunucunun yöneticisi kullanılmayan programları kaldırır; programları kendilerine ait olmayan portları tutan bir site varsa onu Şu anki sorunlar’da görür.',
    'pnow.reach_unsupported.title': 'Web sitelerinin bu sunucuda nelere ulaşabileceği sınırlanmıyor: nftables kurulu değil',
    'pnow.reach_unsupported.body': 'Bu sunucuda nftables (nft programı) yok; bu yüzden CelikPanel erişim tablosunu yerine koyamıyor ve web siteleri bu sunucuda dinleyen her şeye, başka sitelerin programları da dahil, ulaşabiliyor. Siteler çalışmaya devam ediyor. Sunucu sahibi dağıtımın nftables paketini kurar (Debian ve Ubuntu: sudo apt install nftables; Arch: sudo pacman -S nftables). Sonra burada Tekrar dene’ye basın: CelikPanel tabloyu hemen yerine koyar. Panelin bir sonraki açılışından önce bunu başka hiçbir şey yapmaz (sudo systemctl restart celikpanel-panel); panel açıldıktan birkaç dakika sonra tablo yerine konur. nftables kurulunca bu satırın yerini yaklaşık beş dakika içinde, tablonun yerinde olmadığını söyleyen ve tablo yerine konana kadar Tekrar dene’yi sunan bir satır alır.',
    'pnow.reach_unsupported.action': 'Tekrar dene',
    'pnow.reach_not_in_place.title': 'Web sitelerinin bu sunucuda nelere ulaşabileceği sınırlanmıyor: erişim tablosu yerinde değil',
    'pnow.reach_not_in_place.body': 'CelikPanel’in erişim tablosu bu sunucuda yerinde değil; bu yüzden web siteleri burada dinleyen her şeye, başka sitelerin programları da dahil, ulaşabiliyor. Siteler çalışmaya devam ediyor. Panelin bir sonraki açılışından önce onu kendiliğinden hiçbir şey yerine koymaz. Tekrar dene’ye basın; işe yaramazsa nedenini ajanın günlüğü söyler (sudo journalctl -u celikpanel-agent | grep "site reach").',
    'pnow.reach_not_in_place.action': 'Tekrar dene',
    'life.app.reach': 'Olmadı: CelikPanel programa bu sunucuda kendi portunu veremedi; bu yüzden geri kondu ve yine ortak web kullanıcısıyla çalışıyor. Sunucunun yöneticisi nedenini Şu anki sorunlar’da görür; orada düzeltilince yeniden taşıyın.',
};
