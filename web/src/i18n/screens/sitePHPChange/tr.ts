// The Turkish half of the screen catalogue part "sitePHPChange"; ./en.ts defines its keys.
// "sitePHPChange" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { SitePHPChangeScreenKey } from './en';

export const trSitePHPChangeScreens: Record<SitePHPChangeScreenKey, string> = {
    'err.SITE_PHP_OWN_SERVICE.identity': 'CelikPanel, bu sitenin PHP’sinin sistem hesabının bu siteye ait olduğunu sunucuda doğrulayamadı; bu yüzden hiçbir şey değiştirilmedi ve site eskisi gibi çalışıyor. Sunucu yöneticisi o hesabı sunucuda denetler (ayrıntılar hesabın adını ve nerede olması gerektiğini söyler); sonra değişikliği yeniden yapın.',
    'err.SECURITY_EMERGENCY_MAINTENANCE.own_php': 'Bu sitenin PHP’si, PHP sürümünde bir güvenlik sorunu olduğu için durduruldu ve başlaması engellendi; bu yüzden CelikPanel onu yeniden başlatmadı ve hiçbir şey değiştirilmedi. Burada site için başka bir PHP sürümü seçin, sonra Uygula’ya basın: sitenin PHP’si o sürümde yeniden başlar.',
    'php.reappliedKept': 'PHP {version} yeniden uygulandı; sitenin PHP’si yanıt veriyor. Kendi PHP hizmetinin bir dosyası sunucuda değiştirilmiş: CelikPanel o dosyayı korudu ve hizmeti onunla çalıştırıyor. Sitenin Yapılandırma dosyası bölümü onu gösterir.',
    'php.reappliedUnconfirmed': 'PHP {version} yeniden uygulandı ve sitenin PHP’si yanıt veriyor; ama kendi PHP hizmeti sunucuda değiştirilmiş bir dosyayla çalışıyor ve CelikPanel sitenin sınırlarının ve korumasının o dosyada geçerli olduğunu doğrulayamadı.{why} Hizmet durdurulmadı. Ona CelikPanel’in kendi dosyasını vermek için sitenin Yapılandırma dosyası bölümünü açın ve CelikPanel’in metnini alın.',
    'php.reappliedRestarted': 'PHP {version} yeniden uygulandı. Kendi PHP hizmeti çalışıyordu ama web sunucusu ona ulaşamıyordu; bu yüzden CelikPanel o hizmeti bir kez yeniden başlattı. Sitenin PHP’si artık yanıt veriyor.',
    'php.changedStopped':'Site için PHP {version} seçildi. Kendi PHP hizmeti önceden çalışmıyordu ve başlatılmadı; bu yüzden sitenin PHP sayfaları hâlâ hata veriyor. Başlatmak için sürümün yanındaki Uygula’ya basın.',
    'err.DOMAIN_DELETE_STEP_RUNNING': 'Hiçbir şey silinmedi: {domain} üzerinde şu anda bir uygulama kuruluyor ya da kaldırılıyor. Bu iş bitene kadar bekleyin (alan adının Uygulamalar bölümü gösterir), sonra alan adını yeniden silin.',
    'pnow.site_php_owner_file.title': '{domain} sitesinin PHP’si sunucuda değiştirilmiş bir dosyadan çalışıyor',
    'pnow.site_php_owner_file.body': '{domain} sitesinin kendi PHP hizmeti {other}, sunucuda değiştirilmiş bir dosyadan çalışıyor. CelikPanel o dosyayı korudu; bu yüzden sitenin sınırları ve koruması o dosyada yazdığı gibidir. Değişiklik kalacaksa bir şey yapmak gerekmez. Kalmayacaksa yönetici sitenin yapılandırma dosyalarını açar, CelikPanel’in metnini alır ve sitenin PHP sürümünün yanındaki Uygula’ya basar; bu satır bir sonraki okumada kalkar.',
    'pnow.site_php_owner_file.action': 'Yapılandırma dosyalarını aç',
    'pnow.site_php_socket_earlier.title': '{domain} sitesinin PHP hizmeti yeniden uygulanmalı',
    'pnow.site_php_socket_earlier.body': '{domain} sitesinin kendi PHP hizmeti {other}, CelikPanel’in daha önceki bir deneme yapısının verdiği soket yerini kullanıyor. Şu an hizmet veriyor, ama bir durmadan sonra yeniden başlamaz. Yönetici sitenin PHP ayarlarını açıp PHP sürümünün yanındaki Uygula’ya basar: CelikPanel dosyalarını yeniden yazar ve hizmeti bir kez yeniden başlatır; satır bir sonraki okumada kalkar.',
    'pnow.site_php_socket_earlier.action': 'PHP ayarlarını aç',
};
