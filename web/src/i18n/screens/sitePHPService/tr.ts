// The Turkish half of the screen catalogue part "sitePHPService"; ./en.ts defines its keys.
// "sitePHPService" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { SitePHPServiceScreenKey } from './en';

export const trSitePHPServiceScreens: Record<SitePHPServiceScreenKey, string> = {
    'php.own': 'Bu sitenin PHP’si, sitenin sınırları içinde kendine ait bir PHP hizmetinde çalışır. Burada yapılan değişiklik yalnız bu siteye ulaşır.',
    'php.ownAdmin': 'Sunucuda bu hizmetin adı {unit}: {status} hizmeti, {journal} ise günlüğünü gösterir.',
    'php.ownStopped': 'Bu sitenin kendi PHP hizmeti çalışmıyor; bu yüzden PHP sayfaları hata veriyor. PHP sürümünün yanındaki Uygula’ya basın: CelikPanel hizmeti yeniden başlatır ve yanıt verdiğini denetler.',
    'php.reloadWarningOwn': 'Sürümü değiştirmek bu sitenin kendi PHP hizmetini bir kez yeniden başlatır; sayfaları bir an hata verebilir. Başka hiçbir siteye dokunulmaz.',
    'pnow.site_php_stopped.title': '{domain} sitesinin PHP’si çalışmıyor',
    'pnow.site_php_stopped.body': '{domain} PHP’sini kendine ait bir hizmette, {other} içinde çalıştırır; bu hizmet durdu ve sitenin PHP sayfaları hata veriyor. Yönetici sitenin PHP ayarlarını açar ve PHP sürümünün yanındaki Uygula’ya basar: CelikPanel hizmeti yeniden başlatır, yanıt verdiğini denetler ve bu satır kalkar. Yine durursa sunucuda sudo systemctl status {other} ve sudo journalctl -u {other} nedenini söyler.',
    'pnow.site_php_stopped.action': 'PHP ayarlarını aç',
    'pnow.site_php_socket_unsafe.title': '{domain} sitesinin PHP soketi hizmetin kurduğu gibi değil',
    'pnow.site_php_socket_unsafe.body': '{domain} sitesinin kendi PHP hizmeti {other} çalışıyor, ama web sunucusunun onun için kullandığı soket yok ya da o hizmetin kendi soketi değil. CelikPanel ona bağlanmaz ve hiçbir şeyi değiştirmedi; sitenin PHP sayfaları hata verir ve başka hiçbir sitenin PHP’sine ulaşılmaz. Yönetici sitenin PHP ayarlarını açıp PHP sürümünün yanındaki Uygula’ya basar ya da hizmeti sunucuda sudo systemctl restart {other} ile yeniden başlatır: ikisi de güvenlidir, soket yayımlanmadan önce yeniden denetlenir ve satır bir sonraki okumada kalkar. Yine gelirse klasörüne bir şey koyan sitenin kendi dosyalarıdır: bir sonraki başlatmadan önce onlara bakın.',
    'pnow.site_php_socket_unsafe.action': 'PHP ayarlarını aç',
    'pnow.site_php_socket_earlier.title': '{domain} sitesinin PHP hizmeti yeniden uygulanmalı',
    'pnow.site_php_socket_earlier.body': '{domain} sitesinin kendi PHP hizmeti {other}, CelikPanel’in daha önceki bir deneme yapısının verdiği soket yerini kullanıyor. Şu an hizmet veriyor, ama bir durmadan sonra yeniden başlamaz. Yönetici sitenin PHP ayarlarını açıp PHP sürümünün yanındaki Uygula’ya basar: CelikPanel dosyalarını yeniden yazar ve hizmeti bir kez yeniden başlatır; satır bir sonraki okumada kalkar.',
    'pnow.site_php_socket_earlier.action': 'PHP ayarlarını aç',
    'err.SITE_PHP_SERVICE_FAILED.refused': '{domain} sitesi oluşturulmadı: bu sunucu, sunucunun kendisindeki bir nedenle sitenin kendi PHP hizmetini kurmayı reddetti. Geride hiçbir şey kalmadı ve başka hiçbir siteye dokunulmadı. Sunucu yöneticisi bu nedeni gidermeden yeniden denemek işe yaramaz (ayrıntılar ve panelin günlüğü nedeni söyler); sonra siteyi yeniden oluşturun.',
    'pnow.site_down.body_own_php': 'Site hata veriyor, çünkü kendi PHP hizmeti çalışmıyor (buradaki PHP satırı). Yönetici sitenin PHP ayarlarını açar ve PHP sürümünün yanındaki Uygula’ya basar: CelikPanel hizmeti yeniden başlatır ve bu satır bir sonraki başarılı denetimde kalkar.',
    'life.restarts.interruption.php_site': 'Yeniden başlatmak yalnız bu sitenin PHP’sini yaklaşık bir saniye keser; başka hiçbir siteye dokunulmaz.',
    'emg.effect.sitePHPDisabled': 'Burada adı geçen, sitelere ait PHP hizmetleri durduruldu ve sunucu yeniden başlarsa çalışmazlar. Ortak PHP hizmeti gibi kilitlenmediler: sunucunun sahibi birini elle başlatabilir. Bu sürüm yeniden açılınca önceden çalışanlar yeniden başlar.',
};
