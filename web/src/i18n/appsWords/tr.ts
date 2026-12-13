// The Turkish half of the Applications section's own words; ./en.ts defines its keys.
// Uygulamalar bölümünün kendi metninin Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { AppsWordKey } from './en.ts';

export const trAppsWords: Record<AppsWordKey, string> = {
    'appsw.db.notOffered': 'Bu aboneliğe veritabanı dahil değil, bu uygulamanın ise bir veritabanına ihtiyacı var. Eklemesini {grantor} isteyin.',
    'appsw.db.notOffered.you': 'Bu aboneliğe veritabanı dahil değil, bu uygulamanın ise bir veritabanına ihtiyacı var. Bu müşteri için onu Kullanıcılar sayfasından siz eklersiniz.',
    'appsw.db.limit': 'Bu aboneliğin veritabanı sınırına ulaşıldı, bu uygulamanın ise kendine ait bir veritabanına ihtiyacı var. Artık kullanılmayan bir veritabanını silin ya da sağlayıcınızdan daha büyük bir plan isteyin.',
    'appsw.db.limit.administrator': 'Bu aboneliğin veritabanı sınırına ulaşıldı, bu uygulamanın ise kendine ait bir veritabanına ihtiyacı var. Artık kullanılmayan bir veritabanını silin ya da aboneliğe daha büyük bir plan verin.',
    'appsw.disk.subscription': 'Bu abonelikte bu uygulama için yeterli disk alanı kalmadı. Biraz yer açın ya da sağlayıcınızdan daha büyük bir plan isteyin.',
    'appsw.disk.subscription.administrator': 'Bu abonelikte bu uygulama için yeterli disk alanı kalmadı. Biraz yer açın ya da aboneliğe daha büyük bir plan verin.',
    'appsw.disk.server': 'Sunucuda bu uygulamaya yer yok. Sunucunun yöneticisi yer açabilir.',
    'appsw.disk.server.administrator': 'Sunucuda sitelerin bulunduğu yerde {free} MB boş, bu uygulama ise yaklaşık {needed} MB ister. Sunucuda yer açın, sonra kurun.',
    'appsw.unmet': 'Bu site, bu uygulamanın gereksinimlerinden birini karşılamıyor. Hangisi olduğunu sağlayıcınıza sorun.',
    'appsw.unmet.administrator': 'Bu site, bu uygulamanın gereksinimlerinden birini karşılamıyor ve sunucu hangisi olduğunu söylemedi.',
    'appsw.removedDatabaseKept': '{name} kaldırıldı, ancak {database} veritabanı kaldırılamadı. Onu Veritabanları bölümünden kaldırın.',
    'appsw.removedDatabaseKept.unnamed': '{name} kaldırıldı, ancak veritabanı kaldırılamadı. Onu Veritabanları bölümünden kaldırın.',
};
