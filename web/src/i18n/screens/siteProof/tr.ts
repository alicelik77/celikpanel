// The Turkish half of the screen catalogue part "siteProof"; ./en.ts defines its keys.
// "siteProof" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { SiteProofScreenKey } from './en';

export const trSiteProofScreens: Record<SiteProofScreenKey, string> = {
    'err.SITE_NOT_PROVED': 'Bu yapılmadı; hiçbir şey okunmadı ve yazılmadı: sunucudaki site dosyalarının bu sitenin olduğu doğrulanamadı. Sayfayı yeniden açın; böyle kalırsa sağlayıcınıza başvurun.',
    'err.SITE_NOT_PROVED.absent_admin': 'Hiçbir şey okunmadı ve yazılmadı: {name} sitesinin klasörü ({folder}) bu sunucuda yok. Siteyi silip yeniden ekleyin, yedeği varsa geri yükleyin.',
    'err.SITE_NOT_PROVED.no_mark_admin': 'Hiçbir şey okunmadı ve yazılmadı: {folder} klasörü CelikPanel’in bu siteye ait işaretini taşımıyor (CelikPanel dışında yapılmış ya da değiştirilmiş). Sunucuda denetleyin; yeniden başlamak için klasörü kenara alın, siteyi silip yeniden ekleyin, sonra dosyalarını geri koyun.',
    'err.SITE_NOT_PROVED.other_site_admin': 'Hiçbir şey okunmadı ve yazılmadı: {folder} klasörü {name} adlı önceki bir siteye ait. Onu sunucuda kenara alın, sonra bu siteyi silip yeniden ekleyin.',
    'err.SITE_NOT_PROVED.unreadable_admin': 'Hiçbir şey okunmadı ve yazılmadı: CelikPanel {folder} klasörünün işaretini okuyamadı. Sunucuda klasörü ve dosya sistemini denetleyin, sonra yeniden deneyin.',
    'err.SITE_NOT_PROVED.incomplete_admin': 'Hiçbir şey okunmadı ve yazılmadı: istek {name} sitesini tam adlandırmadı. Bu CelikPanel’den kaynaklanan bir hata: yeniden deneyin; böyle kalırsa bildirin.',
    'err.SITE_CHANGED': 'Bu yapılmadı ve hiçbir şey değişmedi: beklerken site silindi ya da adı başka bir sitenin oldu. Sitenin şimdiki hâlini görmek için sayfayı yeniden açın.',
    'err.WORDPRESS_SITE_CHANGED': 'Hiçbir şey değişmedi: işlem sırasını beklerken site silindi ya da adı başka bir sitenin oldu. Sitenin şimdiki hâlini görmek için sayfayı yeniden açın.',
    'err.RUNTIME_APP.site_not_proved': 'Hiçbir şey değişmedi: sunucudaki site dosyalarının bu sitenin olduğu doğrulanamadı. Sayfayı yeniden açın; böyle kalırsa sunucunun yöneticisi sitenin klasörünü denetler.',
    'err.SERVICE_APP.site_not_proved': 'Hiçbir şey değişmedi: sunucudaki site dosyalarının bu sitenin olduğu doğrulanamadı. Sayfayı yeniden açın; böyle kalırsa sunucunun yöneticisi sitenin klasörünü denetler.',
    'dashboard.audit.action.wordpress.update.site_changed': 'başarısız bir WordPress güncellemesi yedeğinden geri alınmadı, çünkü bu arada site silindi ya da adı başka bir sitenin oldu',
    'myPlan.diskAccessTooLarge': '{sites} sitesinin komut satırı erişiminin geçici klasöründe sayılamayacak kadar çok dosya var, bu yüzden orada gerekmeyenleri silene kadar yüklemeler kısıtlıdır; ardından sonraki ölçüm karar verir.',
    'fileAccess.warn.root_left': 'Giriş, istediğiniz gibi kapatıldı. Erişimin sunucuda bıraktığı bazı dosyalar henüz kaldırılamadı; bunu sağlayıcınız tamamlar. Yeniden kaydetmek kaldırmayı sürdürür.',
    'adminNext.access.rootLeft': '{account} için giriş istendiği gibi kapatıldı, ancak erişim klasörü {folder} henüz kaldırılamadı: hesabın bir işi hâlâ içinde çalışıyor ya da onu değiştiriyor, ya da bir geçişte kaldırılabilenden çok dosya tutuyor. Sunucuda hesabın hâlâ çalışan işlerini sonlandırın (sudo loginctl terminate-user {account}), sonra yeniden kaydedin: kaldırma kaldığı yerden sürer.',
};
