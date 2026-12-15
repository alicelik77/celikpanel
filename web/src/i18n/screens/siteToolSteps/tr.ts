// The Turkish half of the screen catalogue part "siteToolSteps"; ./en.ts defines its keys.
// "siteToolSteps" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { SiteToolStepsScreenKey } from './en';

export const trSiteToolStepsScreens: Record<SiteToolStepsScreenKey, string> = {
    'err.APP_STEP_NOT_STARTED': '{app} için bu adım çalışmadı: sunucu onu sitenin koruması içinde başlatamadı. Sunucunun yöneticisi nedenini sunucunun günlüğünde okur ve düzeltir; sonra aynı işlemi yeniden başlatın, kaldığı yerden devam eder.',
    'err.APP_STEP_NOT_STARTED.administrator': '{app} için bu adım çalışmadı: sunucu onu sitenin koruması içinde başlatamadı. Nedenini sudo journalctl -u {unit} -n 50 ile okuyup düzeltin; sonra aynı işlemi yeniden başlatın, kaldığı yerden devam eder.',
    'err.APP_STEP_SITE_MEMORY': '{app} için bu adım, site paketinin verdiği belleğin sonuna geldiği için durduruldu. Başka hiçbir şey durdurulmadı. Site daha az bellek kullanırken aynı işlemi yeniden başlatın ya da daha çok bellekli bir paket isteyin; kaldığı yerden devam eder.',
    'err.APP_STEP_SITE_TASKS': '{app} için bu adım, site paketinin verdiği işlem sayısına ulaştığı için durdu. Site daha az işlem çalıştırırken aynı işlemi yeniden başlatın ya da daha büyük bir paket isteyin; kaldığı yerden devam eder.',
    'err.APP_SETUP_FAILED.reader': '{app} dosyaları yerinde ama kendi kurulumu bitmedi. Başkası bitiremesin diye site “kuruluyor” gösteriyor. Listede Kurulumu tekrar dene düğmesine basın; kaldığı yerden devam eder.',
    'err.WORDPRESS_TOOL_NOT_STARTED': 'Sunucu bu WordPress adımını sitenin koruması içinde başlatamadı, bu yüzden adım çalışmadı. Sunucunun yöneticisi nedenini sunucunun günlüğünde okur; düzeltildikten sonra yeniden denetleyin ya da başlatın.',
    'err.WORDPRESS_SITE_MEMORY_LIMIT': 'WordPress adımı, site paketinin verdiği belleğin sonuna geldiği için durduruldu. Site daha az bellek kullanırken yeniden başlatın ya da daha çok bellekli bir paket isteyin.',
    'err.WORDPRESS_SITE_TASK_LIMIT': 'WordPress adımı, site paketinin verdiği işlem sayısına ulaştığı için durdu. Site daha az işlem çalıştırırken yeniden başlatın ya da daha büyük bir paket isteyin.',
    'wpt.toolNotStartedAdmin': 'Yönetici için: nedenini sudo journalctl -u {unit} -n 50 gösterir.',
    'wpt.toolLimitNext': 'Yeniden denetle',
};
