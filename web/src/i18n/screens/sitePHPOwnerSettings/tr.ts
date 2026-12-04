// The Turkish half of the screen catalogue part "sitePHPOwnerSettings"; ./en.ts defines its keys.
// "sitePHPOwnerSettings" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { SitePHPOwnerSettingsScreenKey } from './en';

export const trSitePHPOwnerSettingsScreens: Record<SitePHPOwnerSettingsScreenKey, string> = {
    'php.reappliedDropIn': 'PHP {version} yeniden uygulandı ve sitenin PHP’si yanıt veriyor; ama sitenin sınırları ve koruması doğrulanamadı.{why} Sunucuda kendi PHP hizmetine eklenmiş ayarlar var ve neden onlar olabilir; CelikPanel onları asla değiştirmez. Hizmet durdurulmadı. Sunucu yöneticisi başarısız olana bakar; neden bu ayarlarsa ve kalmayacaklarsa onları sunucuda kaldırır ve hizmeti yeniden başlatır.',
    'pnow.site_php_owner_file.body_drop_in': '{domain} sitesinin kendi PHP hizmeti çalışıyor, ama sitenin sınırları ve koruması doğrulanamadı.{why} Sunucuda {other} içine eklenmiş ayarlar var (systemd ek dosyaları) ve neden onlar olabilir; CelikPanel onları asla okumaz, yazmaz ya da kaldırmaz. Sunucu sahibi başarısız olana bakar; neden bu ayarlarsa ve kalmayacaklarsa onları kaldırır, sudo systemctl daemon-reload çalıştırır ve hizmeti yeniden başlatır. Sınırlar doğrulanınca satır kalkar.',
    'php.limitsWhy': 'Başarısız olan: {reason}.',
    'err.SITE_PHP_OWN_SERVICE.socket_refused': 'Bu sitenin PHP’si başlatılmadı: sunucu, sitenin PHP’sinin istekleri aldığı yerde CelikPanel’in koymadığı bir şey buldu ve web sunucusunu ona bağlamayı reddetti. Sunucu yöneticisi bunu sunucuda gidermeden Uygula’ya yeniden basmak işe yaramaz (ayrıntılar ne bulunduğunu söyler); sonra sitenin PHP sürümünü yeniden uygulayın.',
    'err.SITE_PHP_OWN_SERVICE.version_off': 'Seçilen PHP sürümü bu sunucuda kapalı; bu yüzden hiçbir şey değiştirilmedi ve site kendi PHP sürümünde kalıyor. Başka bir sürüm seçin ya da sunucu yöneticisinden onu yeniden açmasını isteyin (ayrıntılar sunucunun ne bildirdiğini söyler).',
};
