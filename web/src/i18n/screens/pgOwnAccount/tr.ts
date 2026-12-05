// The Turkish half of the screen catalogue part "pgOwnAccount"; ./en.ts defines its keys.
// "pgOwnAccount" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { PgOwnAccountScreenKey } from './en';

export const trPgOwnAccountScreens: Record<PgOwnAccountScreenKey, string> = {
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.site': '{account}, CelikPanel’in kendi PostgreSQL hesabının adı, {domain} sitesinin sistem hesabıdır. PostgreSQL bu sitenin yerel soket üzerinden o hesap olarak parolasız girmesine izin verirdi; bu yüzden CelikPanel o hesabı oluşturmaz ve değiştirmez. Barındırılan veritabanları ve siteler çalışmayı sürdürür; yalnız CelikPanel’in bu PostgreSQL’i yönetmesi bekler.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN': '{account}, CelikPanel’in kendi PostgreSQL hesabının adı, bu sunucuda bir siteye ait olmayan bir sistem hesabıdır. PostgreSQL bu hesapla çalışan her şeyin yerel soket üzerinden o hesap olarak parolasız girmesine izin verirdi; bu yüzden CelikPanel o hesabı oluşturmaz ve değiştirmez. Barındırılan veritabanları ve siteler çalışmayı sürdürür; yalnız CelikPanel’in bu PostgreSQL’i yönetmesi bekler.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next_site': '{domain} sitesinin yedeğini alın, siteyi kaldırın ve başka bir adla yeniden ekleyin.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next': 'Sunucunun sahibi o sistem hesabını sunucuda kaldırır ya da ona başka bir ad verir.',
    'err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.then': 'Sonra “CelikPanel’in hesabını aç”a basın.',
};
