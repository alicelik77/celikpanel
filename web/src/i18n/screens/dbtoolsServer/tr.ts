// The Turkish half of the screen catalogue part "dbtoolsServer"; ./en.ts defines its keys.
// "dbtoolsServer" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { DbtoolsServerScreenKey } from './en';

export const trDbtoolsServerScreens: Record<DbtoolsServerScreenKey, string> = {
    'pnow.dbtools_server_owner_config.title': 'Veritabanı araçlarının yerel sunucusu hâlâ bu sunucudaki her hesabı yanıtlıyor',
    'pnow.dbtools_server_owner_config.body': '{domain} sunucuda değiştirildiği için CelikPanel onu yeniden yazmaz. Panelin anahtar denetimini taşıyana kadar bu sunucudaki herhangi bir sitenin programı, araçların giriş sayfalarını panel olmadan açabilir. CelikPanel’in bulduğu: {other}. Sunucu sahibi dosyanın her sunucu bloğuna, oradaki başka her if, return, rewrite, break ya da set satırından önce, if ($http_x_celikpanel_tools != "</etc/celikpanel/dbtools-upstream.key dosyasındaki anahtar>") { return 403 "celikpanel-dbtools-key-refused\\n"; } satırlarını (ret metni tam böyle olmalı: panel anahtarını yalnız bu metinden sonra gönderir) ve add_header X-CelikPanel-Tools-Keyed 1 always; satırını ekler (kendi add_header satırı olan her blokta da: o olmadan panel anahtarını göndermeyi bırakır), fastcgi_pass içeren her bloğa fastcgi_param HTTP_X_CELIKPANEL_TOOLS ""; satırını ekler, dosyayı root’a ait ve yalnız root’un okuyabileceği hâle getirir (chown root:root ve chmod 600) ve Tekrar dene’ye basar. Ya da dosyayı siler ve aracın PHP sürümünü Yönet penceresinde yeniden seçer: CelikPanel o zaman anahtarı taşıyan kendi biçimini yazar.',
    'pnow.dbtools_server_owner_config.action': 'Tekrar dene',
    'pnow.dbtools_server_owner_config.confirm': 'CelikPanel {domain} dosyasını yeniden okur. Sunucu sahibinin değiştirdiği dosya olduğu gibi kalır; anahtarı taşıdığında, PHP’yi ondan uzak tuttuğunda ve yalnız root okuyabildiğinde satır kalkar.',
    'pnow.dbtools_server_key.title': 'Veritabanı araçlarının anahtar dosyası kullanılamıyor',
    'pnow.dbtools_server_key.body': '{domain} CelikPanel’in yazdığı gibi değil; CelikPanel onu kullanmaz ve onunla hiçbir şey yazmaz. CelikPanel’in okuduğu ve bunun araçlar için şu an anlamı: {other}. Sunucu sahibi o dosyayı siler, sonra Tekrar dene’ye basar: CelikPanel yeni bir anahtar üretir ve araçların dosyasını onunla yazar.',
    'pnow.dbtools_server_key.action': 'Tekrar dene',
    'pnow.dbtools_server_key.confirm': 'CelikPanel dosyası yoksa anahtarı üretir, sonra veritabanı araçlarının dosyasını onunla yazar, nginx yapılandırmasını denetler ve nginx’i kesintisiz yeniden yükler (siteler çalışmaya devam eder). Her ret önceki dosyayı geri koyar.',
    'pnow.dbtools_server_nginx_owner.title': 'nginx yapılandırmasını reddediyor; veritabanı araçlarının sunucusu değiştirilmedi',
    'pnow.dbtools_server_nginx_owner.body': 'nginx yapılandırmasını veritabanı araçlarının dosyası dışındaki bir nedenle reddediyor; CelikPanel araçların sunucusunu değiştirmedi: {other}. Sunucunun sahibi o dosyayı düzeltir; sonra Tekrar dene’ye basın.',
    'pnow.dbtools_server_nginx_owner.action': 'Tekrar dene',
    'pnow.dbtools_server_nginx_owner.confirm': 'CelikPanel nginx yapılandırmasını yeniden okur; nginx kabul ederse veritabanı araçlarının dosyası anahtarla yazılır, denetlenir ve nginx kesintisiz yeniden yüklenir (siteler çalışmaya devam eder). Her ret önceki dosyayı geri koyar.',
    'pnow.dbtools_server_failed.title': 'Veritabanı araçlarının yerel sunucusu henüz yalnız paneli yanıtlamıyor',
    'pnow.dbtools_server_failed.body': '{domain} olması gerektiği gibi yalnız panelin anahtarını yanıtlamıyor. CelikPanel’in bulduğu: {other}. Yönetici Tekrar dene’ye basar: CelikPanel dosyayı anahtarla yeniden yazar, başarısız bir yazma önceki dosyayı geri koyar; böyle kalırsa sunucu yöneticisi nginx’i sudo nginx -t ile denetler.',
    'pnow.dbtools_server_failed.action': 'Tekrar dene',
    'pnow.dbtools_server_failed.confirm': 'CelikPanel veritabanı araçlarının dosyasını anahtarla yeniden yazar, nginx yapılandırmasını denetler ve nginx’i kesintisiz yeniden yükler (siteler çalışmaya devam eder); araçlar anahtarla yanıt vermelidir. Her ret önceki dosyayı geri koyar.',
    'dashboard.audit.action.dbtools.server.keyed': 'veritabanı araçlarının yerel sunucusunu yalnız paneli yanıtlayacak biçime getirdi',
    'dashboard.audit.action.dbtools.server.failed': 'veritabanı araçlarının yerel sunucusunu yalnız paneli yanıtlayacak biçime getiremedi',
    'component.phpTool.cause.key_refused': 'araçların yerel web sunucusu, diskteki kendi dosyasının istediği anahtarı reddetti; yani nginx o dosyadan başka bir yapılandırmayla çalışıyor; sunucu yöneticisi onu sudo nginx -t ile denetler ve nginx’i yeniden yükler (sudo systemctl reload nginx), bu da dosyayı yükler',
    'component.phpTool.cause.tools_listener': 'araçların yerel adresi 127.0.0.1:8306’da yanıt veren bu sunucunun kendi nginx’i değil (ya da bu anlaşılamadı); CelikPanel ona araçların anahtarını göndermedi; sunucu yöneticisi 8306 numaralı portta neyin dinlediğine bakar (sudo ss -ltnp), onu durdurur ve nginx’in çalıştığından emin olur',
};
