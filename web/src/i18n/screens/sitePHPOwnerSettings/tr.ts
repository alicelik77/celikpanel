// The Turkish half of the screen catalogue part "sitePHPOwnerSettings"; ./en.ts defines its keys.
// "sitePHPOwnerSettings" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { SitePHPOwnerSettingsScreenKey } from './en';

export const trSitePHPOwnerSettingsScreens: Record<SitePHPOwnerSettingsScreenKey, string> = {
    'php.reappliedDropIn': 'PHP {version} yeniden uygulandı ve sitenin PHP’si yanıt veriyor; ama kendi PHP hizmeti sunucuda ona eklenmiş ayarlarla da çalışıyor. CelikPanel bu ayarları korur ve asla değiştirmez; bu yüzden sitenin sınırlarının ve korumasının onlarla geçerli olduğunu doğrulayamadı. Hizmet durdurulmadı. Sunucu yöneticisi bu ayarlara sunucuda bakar; kalmayacaklarsa onları orada kaldırır ve hizmeti yeniden başlatır.',
    'pnow.site_php_owner_file.body_drop_in': '{domain} sitesinin kendi PHP hizmeti, sunucuda {other} içine eklenmiş ayarlarla çalışıyor (systemd ek dosyaları). CelikPanel onları asla okumaz, yazmaz ya da kaldırmaz; bu yüzden sitenin sınırlarını ve korumasını onlarla doğrulamaz. Kalacaklarsa bir şey yapmak gerekmez. Kalmayacaklarsa sunucu sahibi o klasörü sunucuda kaldırır, sonra sudo systemctl daemon-reload çalıştırır ve hizmeti yeniden başlatır; bu satır bir sonraki okumada kalkar.',
    'err.SITE_PHP_OWN_SERVICE.socket_refused': 'Bu sitenin PHP’si başlatılmadı: sunucu, sitenin PHP’sinin istekleri aldığı yerde CelikPanel’in koymadığı bir şey buldu ve web sunucusunu ona bağlamayı reddetti. Sunucu yöneticisi bunu sunucuda gidermeden Uygula’ya yeniden basmak işe yaramaz (ayrıntılar ne bulunduğunu söyler); sonra sitenin PHP sürümünü yeniden uygulayın.',
};
