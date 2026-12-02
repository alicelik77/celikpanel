// The Turkish half of the screen catalogue part "dbtoolsServer"; ./en.ts defines its keys.
// "dbtoolsServer" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { DbtoolsServerScreenKey } from './en';

export const trDbtoolsServerScreens: Record<DbtoolsServerScreenKey, string> = {
    'pnow.dbtools_server_owner_config.title': 'Veritabanı araçlarının yerel sunucu dosyası CelikPanel dışında değiştirildi',
    'pnow.dbtools_server_owner_config.body': '{domain} CelikPanel dışında değiştirildi. CelikPanel bu dosyayı yönetmez ve anahtarını ona koymaz; bu yüzden bu sunucudaki diğer hesapların araçların yerel sunucusuna ulaşıp ulaşamayacağı o dosyanın belirlediği gibidir. O dosya panele izin verdiği sürece araçlar panelden açılmaya devam eder: anahtarsız ya da dosya hâlâ CelikPanel’in anahtarını CelikPanel’in kendi biçimi gibi istiyorsa o anahtarla. Sunucu sahibi iki yoldan birini seçer: dosyayı siler, sonra her aracın PHP sürümünü Yönet penceresinde yeniden seçer (CelikPanel o zaman yalnız paneli yanıtlayan kendi biçimini yazar) ve Tekrar dene’ye basar; ya da dosyayı olduğu gibi bırakır.',
    'pnow.dbtools_server_owner_config.action': 'Tekrar dene',
    'pnow.dbtools_server_owner_config.confirm': 'CelikPanel {domain} dosyasını yeniden okur ve onda hiçbir şeyi değiştirmez. Dosya kalktığında ya da yeniden CelikPanel’in kendi biçiminde olduğunda satır kalkar.',
    'pnow.dbtools_server_key.title': 'Veritabanı araçlarının anahtar dosyası kullanılamıyor',
    'pnow.dbtools_server_key.body': '{domain} CelikPanel’in yazdığı gibi değil; CelikPanel onu kullanmaz ve onunla hiçbir şey yazmaz. CelikPanel’in okuduğu ve bunun araçlar için şu an anlamı: {other}. Sunucu sahibi o dosyayı siler, sonra Tekrar dene’ye basar: CelikPanel yeni bir anahtar üretir ve araçların dosyasını onunla yazar.',
    'pnow.dbtools_server_key.action': 'Tekrar dene',
    'pnow.dbtools_server_key.confirm': 'CelikPanel dosyası yoksa anahtarı üretir, sonra veritabanı araçlarının dosyasını onunla yazar, nginx yapılandırmasını denetler ve nginx’i kesintisiz yeniden yükler (siteler çalışmaya devam eder). Her ret önceki dosyayı geri koyar.',
    'pnow.dbtools_server_key_write.title': 'CelikPanel veritabanı araçlarının anahtar dosyasını yazamadı',
    'pnow.dbtools_server_key_write.body': 'CelikPanel {domain} dosyasını yazamadı. Sistemin söylediği ve bunun araçlar için şu an anlamı: {other}. Sunucu sahibi diskte yer açar ya da /etc/celikpanel klasörünü yazılabilir yapar, sonra Tekrar dene’ye basar.',
    'pnow.dbtools_server_key_write.action': 'Tekrar dene',
    'pnow.dbtools_server_key_write.confirm': 'CelikPanel anahtar dosyasını yeniden yazar, sonra veritabanı araçlarının dosyasını onunla yazar, nginx yapılandırmasını denetler ve nginx’i kesintisiz yeniden yükler (siteler çalışmaya devam eder). Her ret önceki dosyayı geri koyar.',
    'pnow.dbtools_server_nginx_owner.title': 'nginx yapılandırmasını reddediyor; veritabanı araçlarının sunucusu değiştirilmedi',
    'pnow.dbtools_server_nginx_owner.body': 'nginx yapılandırmasını veritabanı araçlarının dosyası dışındaki bir nedenle reddediyor; CelikPanel araçların sunucusunu değiştirmedi: {other}. Sunucunun sahibi o dosyayı düzeltir; sonra Tekrar dene’ye basın.',
    'pnow.dbtools_server_nginx_owner.action': 'Tekrar dene',
    'pnow.dbtools_server_nginx_owner.confirm': 'CelikPanel nginx yapılandırmasını yeniden okur; nginx kabul ederse veritabanı araçlarının dosyası anahtarla yazılır, denetlenir ve nginx kesintisiz yeniden yüklenir (siteler çalışmaya devam eder). Her ret önceki dosyayı geri koyar.',
    'pnow.dbtools_server_failed.title': 'Veritabanı araçlarının yerel sunucusu henüz yalnız paneli yanıtlamıyor',
    'pnow.dbtools_server_failed.body': '{domain} olması gerektiği gibi yalnız panelin anahtarını yanıtlamıyor. CelikPanel’in bulduğu: {other}. Yönetici Tekrar dene’ye basar: CelikPanel dosyayı değişmesi gerekiyorsa anahtarla yeniden yazar, nginx onu henüz yüklemediyse nginx’i bir kez yeniden yükler; başarısız bir yazma önceki dosyayı geri koyar; böyle kalırsa sunucu yöneticisi nginx’i sudo nginx -t ile denetler.',
    'pnow.dbtools_server_failed.action': 'Tekrar dene',
    'pnow.dbtools_server_failed.confirm': 'CelikPanel veritabanı araçlarının dosyasını anahtarla yeniden yazar, nginx yapılandırmasını denetler ve nginx’i kesintisiz yeniden yükler (siteler çalışmaya devam eder); araçlar anahtarla yanıt vermelidir. Her ret önceki dosyayı geri koyar.',
    'dashboard.audit.action.dbtools.server.keyed': 'veritabanı araçlarının yerel sunucusunu yalnız paneli yanıtlayacak biçime getirdi',
    'dashboard.audit.action.dbtools.server.failed': 'veritabanı araçlarının yerel sunucusunu yalnız paneli yanıtlayacak biçime getiremedi',
    'component.phpTool.cause.key_refused': 'araçların yerel web sunucusu, diskteki kendi dosyasının istediği anahtarı reddetti; yani nginx o dosyadan başka bir yapılandırmayla çalışıyor; sunucu yöneticisi onu sudo nginx -t ile denetler ve nginx’i yeniden yükler (sudo systemctl reload nginx), bu da dosyayı yükler',
    'component.phpTool.cause.tools_listener': 'araçların yerel adresi 127.0.0.1:8306’da yanıt veren bu sunucunun kendi nginx’i değil (ya da bu anlaşılamadı); CelikPanel ona araçların anahtarını göndermedi; sunucu yöneticisi 8306 numaralı portta neyin dinlediğine bakar (sudo ss -ltnp), onu durdurur ve nginx’in çalıştığından emin olur',
};
