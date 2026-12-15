// The Turkish half of the screen catalogue part "fileAccessView"; ./en.ts defines its keys.
// "fileAccessView" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { FileAccessViewScreenKey } from './en';

export const trFileAccessViewScreens: Record<FileAccessViewScreenKey, string> = {
    'conndet.stepFolderOptional': 'İsteğe bağlı: Gelişmiş sekmesinde Varsayılan uzak dizini {folder} yapın; program böylece doğrudan sitenizin klasörünü açar. Sitenizin dosyaları oradaki public_html klasöründe.',
    'conndet.folderShellHint': 'Sitenizin kendi klasörü burada, komut satırının ihtiyaç duyduğu klasörlerin yanında: {folder}. Web sunucusunun gösterdiği dosyalar onun içindeki public_html klasöründe.',
    'conndet.viewDetached': 'Sitenizin klasörü şu anda erişiminize olması gerektiği gibi bağlı değil; programınız onu açamayabilir. Dosyalarınız güvende. Sağlayıcınız (sunucunun yöneticisi) bunu düzeltir; ondan isteyin.',
    'conndet.viewDetachedAdmin': 'Bu sitenin klasörü hesabın dosya erişimine olması gerektiği gibi bağlı değil; bağlanan bir program onu açamayabilir. Site ve dosyaları sağlam. Sunucuda sudo systemctl restart {unit} çalıştırın, sonra bu sayfayı yeniden açın. Neden bağlanmadığını sudo systemctl status {unit} gösterir.',
    'conndet.viewRefused': 'Bu site için dosya erişimi şu anda açılamadı. Hiçbir şey değişmedi, siteniz eskisi gibi çalışır. Bunu sağlayıcınız (sunucunun yöneticisi) düzeltir; ondan isteyin, sonra yeniden deneyin.',
    'conndet.askProvider': 'Bunu sağlayıcınız (sunucunun yöneticisi) düzeltir; ondan isteyin, sonra yeniden deneyin.',
    'conndet.viewRefusedAdmin.view_failed': 'Dosya erişimi açılmadı ve geride hiçbir şey kalmadı; site eskisi gibi çalışır. Sunucunun aşağıda bildirdiğini düzeltin, sonra yeniden kaydedin; sitenin klasörü bağlanamadıysa sudo systemctl status {unit} daha fazlasını gösterir. Sunucunun bildirdiği:',
    'conndet.viewRefusedAdmin.view_group_shared': 'Dosya erişimi açılmadı: {name} hesabının grubunda başka hesaplar da var; yalnız bu grubun okuyabildiği bir klasör bu yüzden yalnız bu sitenin olmazdı. Hiçbir şey değişmedi. Sunucuda öteki hesapları bu gruptan çıkarın, sonra yeniden kaydedin.',
    'conndet.viewRefusedAdmin.view_unit_owner': 'Dosya erişimi açılmadı: {file} sunucuda elle değiştirilmiş ve CelikPanel onun üzerine hiçbir zaman yazmaz. Hiçbir şey değişmedi. Bu dosyayı kaldırın ya da CelikPanel’in sürümünü geri koyun, sonra yeniden kaydedin.',
    'conndet.viewRefusedAdmin.view_name_invalid': 'Dosya erişimi açılmadı: bu sitenin alan adı klasör adı olarak kullanılamıyor. Hiçbir şey değişmedi, site eskisi gibi çalışır. Bu, ayarlarınızdan değil CelikPanel’den kaynaklanan bir hatadır; sitenin adıyla birlikte bildirin.',
    'filechg.jailRemoved': 'Komut satırının araçları bu hesabın klasöründen çıkarılır.',
    'filechg.viewMade': '{name} kendine ait bir klasör alır; orada sitenin klasörü sitenin adını taşır.',
    'filechg.viewChecked': '{name} hesabının siteyi adıyla gösteren klasörü denetlenir.',
    'filechg.viewRemoved': '{name} hesabının siteyi adıyla gösteren klasörü kaldırılır; sitenin dosyaları kalır.',
    'filechg.viewKept': '{name} hesabının klasörü henüz tamamen kaldırılamadı; sitenin dosyaları bundan etkilenmez.',
};
