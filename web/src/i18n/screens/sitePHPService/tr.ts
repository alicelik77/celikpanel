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
    'pnow.site_down.body_own_php': 'Site hata veriyor, çünkü kendi PHP hizmeti çalışmıyor (buradaki PHP satırı). Yönetici sitenin PHP ayarlarını açar ve PHP sürümünün yanındaki Uygula’ya basar: CelikPanel hizmeti yeniden başlatır ve bu satır bir sonraki başarılı denetimde kalkar.',
    'life.restarts.interruption.php_site': 'Yeniden başlatmak yalnız bu sitenin PHP’sini yaklaşık bir saniye keser; başka hiçbir siteye dokunulmaz.',
    'emg.effect.sitePHPDisabled': 'Burada adı geçen, sitelere ait PHP hizmetleri durduruldu ve sunucu yeniden başlarsa çalışmazlar. Ortak PHP hizmeti gibi kilitlenmediler: sunucunun sahibi birini elle başlatabilir. Bu sürüm yeniden açılınca önceden çalışanlar yeniden başlar.',
};
