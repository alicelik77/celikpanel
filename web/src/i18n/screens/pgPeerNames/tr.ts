// The Turkish half of the screen catalogue part "pgPeerNames"; ./en.ts defines its keys.
// "pgPeerNames" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { PgPeerNamesScreenKey } from './en';

export const trPgPeerNamesScreens: Record<PgPeerNamesScreenKey, string> = {
    'err.HOSTNAME_NOT_AVAILABLE.database_role': '{name} sitesi {account} sistem hesabıyla çalışırdı ve {where} içinde bu adda bir veritabanı kullanıcısı var. PostgreSQL bir sistem hesabının aynı adlı veritabanı kullanıcısı olarak parolasız girmesine izin verir; site o kullanıcının veritabanlarını kullanabilirdi. Hiçbir şey değiştirilmedi. Başka bir ad seçin ya da önce o veritabanı kullanıcısını kaldırın (onu tutan alan adının Veritabanları sayfası).',
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread': '{name} şu an eklenemiyor: CelikPanel bu adı sunucunun veritabanı kullanıcılarıyla karşılaştıramadı. Hiçbir şey değiştirilmedi. Birkaç dakika sonra yeniden deneyin; sürerse sunucunun yöneticisine başvurun.',
    'err.HOSTNAME_NOT_AVAILABLE.database_roles_unread_admin': '{name} şu an eklenemiyor: CelikPanel {account} sistem hesabının bir PostgreSQL kullanıcısının adı olmadığını denetlemek için sunucunun PostgreSQL kullanıcılarını okuyamadı ({why}). Hiçbir şey değiştirilmedi. PostgreSQL’in çalıştığından emin olun (Bileşenler), sonra yeniden deneyin.',
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy': '{name} şu an eklenemiyor: adı şu anda denetlenemedi. Hiçbir şey değiştirilmedi. Biraz sonra yeniden deneyin; sürerse sunucunun yöneticisine başvurun.',
    'err.HOSTNAME_NOT_AVAILABLE.database_name_busy_admin': '{name} şu an eklenemiyor: {name} sitesinin alacağı sistem hesabıyla aynı adı taşıyan {account} adlı bir PostgreSQL kullanıcısı şu anda bu sunucuda oluşturuluyor. Hiçbir şey değiştirilmedi. Biraz sonra yeniden deneyin: o kullanıcı oluşturulursa bu ad siteye verilmez; oluşturulmazsa site eklenebilir.',
    'err.DATABASE_USER_NAME_BUSY': '{name} adı şu anda bir veritabanı kullanıcısı için denetlenemedi. Hiçbir şey değiştirilmedi. Biraz sonra yeniden deneyin.',
    'err.DATABASE_USER_NAME_BUSY.site_account': 'Sistem hesabı {name} olan bir site şu anda bu sunucuya ekleniyor; bu yüzden veritabanı kullanıcısı oluşturulmadı. Hiçbir şey değiştirilmedi. Biraz sonra yeniden deneyin: o site eklenirse bu ad veritabanı kullanıcısına verilmez; eklenmezse ad kullanılabilir.',
    'err.DATABASE_USER_NAME_RESERVED':'{name} adı bu sunucuda bir veritabanı kullanıcısına verilemez. Başka bir ad seçin; hiçbir şey değiştirilmedi.',
    'err.DATABASE_USER_NAME_RESERVED.system_account': '{name} bu sunucuda aynı zamanda bir sistem hesabının adı (bir sitenin hesabı ya da sistemin kendi hesabı). PostgreSQL o hesabın aynı adlı veritabanı kullanıcısı olarak parolasız girmesine izin verir; bu yüzden ad reddedildi. Başka bir ad seçin; hiçbir şey değiştirilmedi.',
    'pnow.source.database_roles': 'PostgreSQL kullanıcıları ve site hesapları',
    'pnow.postgresql_role_account.title': '{domain} sitesi başka bir müşterinin PostgreSQL kullanıcısı olarak girebilir',
    'pnow.postgresql_role_account.body': '{domain} {other} sistem hesabıyla çalışıyor ve {other} aynı zamanda başka bir aboneliğin PostgreSQL kullanıcısının adı. PostgreSQL bir sistem hesabının yerel soket üzerinden aynı adlı kullanıcı olarak parolasız girmesine izin verir; sitenin programları o kullanıcının veritabanlarını okuyup değiştirebilir. Hiçbir şey değiştirilmedi. O veritabanı kullanıcısını kaldırın (verisini taşıdıktan sonra, onu tutan alan adının Veritabanları sayfasından) ya da ona ulaşmak için eklendiyse {domain} sitesini kaldırın. Bu satır bir sonraki saatlik denetimde kalkar.',
    'pnow.postgresql_role_account.action': 'Veritabanlarını aç',
};
