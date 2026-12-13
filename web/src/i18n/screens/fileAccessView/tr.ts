// The Turkish half of the screen catalogue part "fileAccessView"; ./en.ts defines its keys.
// "fileAccessView" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { FileAccessViewScreenKey } from './en';

export const trFileAccessViewScreens: Record<FileAccessViewScreenKey, string> = {
    'conndet.stepFolderOptional': 'İsterseniz Gelişmiş sekmesinde Varsayılan uzak dizini {folder} yapın; program böylece doğrudan sitenizin klasörünü açar. Sitenizin dosyaları oradaki public_html içinde. Bu isteğe bağlıdır; oraya daha önce kaydedilmiş bir klasör de çalışmaya devam eder.',
    'conndet.viewDetached': 'Sitenizin klasörü şu anda erişiminize olması gerektiği gibi bağlı değil; programınız onu açamayabilir. Dosyalarınız güvende. Sağlayıcınız (sunucunun yöneticisi) bunu düzeltir; ondan isteyin.',
    'conndet.viewDetachedAdmin': 'Bu sitenin klasörü hesabın dosya erişimine olması gerektiği gibi bağlı değil; bağlanan bir program onu açamayabilir. Site ve dosyaları sağlam. Sunucuda sudo systemctl restart {unit} çalıştırın, sonra bu sayfayı yeniden açın. Neden bağlanmadığını sudo systemctl status {unit} gösterir.',
    'conndet.viewFailedAdmin': 'Klasörün neden bağlanmadığını sunucuda sudo systemctl status {unit} gösterir.',
    'conndet.layoutKept': 'Erişiminiz eskisi gibi çalışır: programınız sitenin klasörünü eski adıyla gösterir. Sağlayıcınız bunu sunucuda değiştirebilir.',
    'conndet.layoutKept.ftp_owner': 'Bu hesap sitenin klasörünü hâlâ numarasıyla görür, çünkü bu sunucuda FTP (vsftpd) elle ayarlanmış ve CelikPanel ona dokunmaz. Klasörün sitenin adıyla görünmesi için CelikPanel’in FTP ayarlarını geri koyun, sonra panelin bir sonraki başlangıcını bekleyin ya da bu erişimi kapatıp yeniden açın.',
    'conndet.layoutKept.unit_owner': 'Bu hesap sitenin klasörünü hâlâ numarasıyla görür, çünkü {file} elle değiştirilmiş ve CelikPanel ona dokunmaz. Dosyayı kaldırın ya da CelikPanel’in sürümünü geri koyun, sonra panelin bir sonraki başlangıcını bekleyin.',
    'conndet.layoutKept.group_shared': 'Bu hesap sitenin klasörünü hâlâ numarasıyla görür, çünkü grubunu başka hesaplar da paylaşıyor; yalnız grubunun okuyabildiği bir klasör yalnız onun olmazdı. Öteki hesapları gruptan çıkarın, sonra panelin bir sonraki başlangıcını bekleyin.',
    'conndet.layoutKept.failed': 'Sitenin klasörünü adıyla göstermek burada olmadı; bu hesap elindeki klasörü korur ve eskisi gibi çalışır. Panel bir sonraki başlangıcında yeniden dener; neyin ters gittiğini Son etkinlik söyler.',
    'filechg.jailUpdateOwn': 'Komut satırının araçları bu hesabın kendi klasöründe hazırlanır.',
    'filechg.jailRemoved': 'Komut satırının araçları bu hesabın klasöründen çıkarılır.',
    'filechg.viewMade': '{name} kendine ait bir klasör alır; orada sitenin klasörü sitenin adını taşır.',
    'filechg.viewChecked': '{name} hesabının siteyi adıyla gösteren klasörü denetlenir.',
    'filechg.viewRemoved': '{name} hesabının siteyi adıyla gösteren klasörü kaldırılır; sitenin dosyaları kalır.',
    'filechg.viewKept': '{name} hesabının klasörü sunucuda elle değiştirilmiş; olduğu gibi bırakılır.',
};
