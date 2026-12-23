import type { RepoErrorsScreenKey } from './en';

// The Turkish half; ./en.ts defines the keys.
// Türkçe yarısı; anahtarları ./en.ts tanımlar.

export const trRepoErrorsScreens: Record<RepoErrorsScreenKey, string> = {
    'err.REPO_STATUS_UNAVAILABLE': 'Sunucu agentına ulaşılamadığı için depo durumu denetlenemedi. Yeniden deneyin.',
    'err.REPO_PACKAGES_UNAVAILABLE': 'Depo etkin ancak paket listesi yüklenemedi. Depo isteğe bağlıysa dağıtımın varsayılan paketi kullanılabilir.',
    'err.REPO_AGENT_UNAVAILABLE': 'Sunucu agentı depo işlemini tamamlayamadı. Yeniden deneyin; sürerse denetim günlüğüne bakın.',
    'err.REPO_INVALID_REQUEST': 'Depo isteği geçersiz.',
    'err.REPO_UNSUPPORTED_SYSTEM': 'Yönetilen depolar bu işletim sisteminde desteklenmiyor.',
    'err.REPO_UNSUPPORTED_DISTRIBUTION': 'Bu yönetilen depo, algılanan dağıtım veya sürüm için sunulmuyor.',
    'err.REPO_KEY_UNTRUSTED': 'Depo imzalama anahtarı sabitlenmiş yayıncı parmak iziyle eşleşmedi. Hiçbir şey değiştirilmedi.',
    'err.REPO_ENABLE_FAILED': 'Depo etkinleştirilemedi. Önceki kaynak ve anahtar korundu.',
    'err.REPO_DISABLE_FAILED': 'Depo devre dışı bırakılamadı.',
    'err.REPO_CONFIGURATION_INVALID': 'Depo yapılandırması beklenen tariften sapmış. Güvenilir tarifi yeniden doğrulayıp yayımlamak için Etkinleştir/Onar işlemini kullanın.',
    'err.REPO_STATUS_FAILED': 'Depo yapılandırması doğrulanamadı.',
    'err.REPO_PACKAGES_FAILED': 'Depo paket listesi okunamadı.',
};
