// The Turkish half of the screen catalogue part "reachAnswers"; ./en.ts defines its keys.
// "reachAnswers" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { ReachAnswersScreenKey } from './en';

export const trReachAnswersScreens: Record<ReachAnswersScreenKey, string> = {
    'life.app.notRestored': 'Olmadı ve geri koyma tamamlanmadı; bu yüzden uygulama şu anda çalışmıyor olabilir. Sunucunun yöneticisi nedenini Denetim günlüğü’nde görür ve siteyi düzeltir; sonra yeniden deneyin.',
    'pnow.reach_not_installed.title_loaded': 'Erişim tablosu bu sunucuda web sitelerini sınırlıyor, ama CelikPanel’in bunun kaydı yok',
    'pnow.reach_not_installed.body_loaded': 'CelikPanel’in erişim tablosu bu sunucuda yüklü ve web sitelerini sınırlıyor, ama panelin onu yerine koyduğuna dair kaydı yok (bunu yapan adım yarıda kesildi). Tekrar dene’ye basın: kaydı yazar. Bu olmazsa nedenini bu satır söyler.',
    'pnow.reach_not_installed.body_loaded_why': 'CelikPanel’in erişim tablosu bu sunucuda yüklü ve web sitelerini sınırlıyor, ama panel onun yerinde olduğunu kaydedemedi: {domain}. Bu düzeltilince Tekrar dene’ye basın: kaydı yazar.',
    'pnow.reach_seen.kind_closed_cache': '{port} portu bu sunucunun ortak önbelleğidir (Redis ya da Memcached) ve bilerek web sitelerine kapalıdır: oraya alınan her site ötekilerin tuttuğunu okuyup değiştirebilir. Onu bir siteye yalnız sunucunun sahibi, {file} dosyasına o sitenin hesabı için bir kayıt ekleyerek açabilir.',
    'pnow.reach_seen.leaves_dropped': 'Bu satır, porta izin verilince ya da son reddetmeden 24 saat sonra kendiliğinden kalkar. Programının yanıtlarıyla ilgili bir satır, port çekirdeğin sıradan bağlantılara verebileceği portlardansa (varsayılan olarak 32768 ve üstü), program o portu dinlemeyi bırakınca da kalkar.',
    'err.APP_REACH_ENTRY.held_admin': '{port} portunu bu sunucuda {holder} kullanıyor; bu yüzden port bu programa verilmedi ve hiçbir şey değiştirilmedi. O portu sunucuda boşaltın (sudo ss -ltnp onu neyin dinlediğini gösterir); sonra programı yeniden başlatın.',
    'err.HOSTING_REACH_ENTRY.held_admin': '{port} portunu bu sunucuda {holder} kullanıyor; bu yüzden port sitenin programına verilmedi, değişiklik kaydedilmedi ve önceki ayar geçerli kaldı. O portu sunucuda boşaltın (sudo ss -ltnp onu neyin dinlediğini gösterir); sonra yeniden kaydedin.',
    'reach.holder.root': 'sistem yöneticisinin hesabı (root)',
    'reach.holder.service': 'bir sistem hizmeti',
    'reach.holder.site': 'başka bir web sitesinin programı',
    'reach.holder.account': 'başka bir hesabın programı',
    'svcapps.op.askAdmin': 'Sunucunun yöneticisi nedenini bu sayfada görür; ona başvurun ve düzeltilince yeniden deneyin.',
    'err.NODE_ENV_REFUSED.not_node': 'Bu site bir Node.js sitesi değil; bu yüzden uygulama ortamı yok. Hiçbir şey değiştirilmedi.',
    'err.NODE_ENV_REFUSED.no_site': 'Bu site bulunamadı; kaldırılmış olabilir. Hiçbir şey değiştirilmedi. Alan adlarının listesini yeniden açın.',
    'err.NODE_ENV_REFUSED.invalid_request': 'Değerler bu sayfadan okunamadı; bu yüzden hiçbir şey değiştirilmedi. Sayfayı yeniden yükleyip yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_too_many': 'En çok {max} değer girilebilir; bu yüzden hiçbir şey değiştirilmedi. Bazılarını kaldırıp yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_name': '{name} adı kullanılamaz: ad büyük harf, rakam ve _ içerir, bir harfle başlar ve en çok 64 karakterdir. Hiçbir şey değiştirilmedi. Düzeltip yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_reserved': '{name} adını CelikPanel belirler ya da o ad programın nasıl yüklendiğini değiştirir; bu yüzden burada girilemez. Hiçbir şey değiştirilmedi. Onu kaldırıp yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_twice': '{name} adı iki kez girilmiş; hiçbir şey değiştirilmedi. Birini kaldırıp yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_secret_new': '{name} gizli değeri ilk kaydedilişinde bir değer ister. Hiçbir şey değiştirilmedi. Değerini girip yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_secret_short': '{name} gizli değeri {min} karakterden kısa; daha kısası günlüklerde gizlenemezdi. Hiçbir şey değiştirilmedi. Daha uzun bir değer girip yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_value': '{name} değeri 1 ile 4096 karakter arasında tek satır metin olmalıdır. Hiçbir şey değiştirilmedi. Düzeltip yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_values': 'Değerlerden biri kullanılamıyor; bu yüzden hiçbir şey değiştirilmedi. Adları ve değerleri denetleyip yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.agent_unreachable': 'Sunucu yanıt vermedi; bu yüzden değerlerin kaydedilip kaydedilmediği bilinmiyor. Yeniden okunuyorlar: yalnız eksikse yeniden girin.',
    'err.NODE_ENV_REFUSED.build_mismatch': 'Panel ile bu sunucudaki ajanı aynı sürümde değil; bu yüzden hiçbir şey değiştirilmedi. Sunucunun yöneticisi panelin güncellemesini tamamlar; sonra yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_file': 'Uygulamanın sunucudaki ortam dosyası okunamadı ya da yazılamadı; bu yüzden değerlerin kaydedilip kaydedilmediği bilinmiyor. Sunucunun yöneticisi o dosyayı denetler; sonra yeniden kaydedin.',
    'err.NODE_ENV_REFUSED.env_edited': 'Uygulamanın sunucudaki ortam dosyasında burada girilmemiş değerler var (sunucunun kendisinde eklenmişler); bu yüzden hiçbir şey değiştirilmedi. Sunucunun yöneticisi onları korumak için buraya ekler ya da o dosyadan kaldırır; sonra yeniden kaydedin.',
};
