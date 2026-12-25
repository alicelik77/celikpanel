// The Turkish half of the screen catalogue part "domainSubdomains"; ./en.ts defines its keys.
// "domainSubdomains" ekran parçasının Türkçe yarısı; anahtarlarını ./en.ts tanımlar.
import type { DomainSubdomainsScreenKey } from './en';

export const trDomainSubdomainsScreens: Record<DomainSubdomainsScreenKey, string> = {
    'domains.subdomainOf': '{name} alt alanı',
    'domains.ssl.active': 'SSL sertifikası etkin',
    'domains.ssl.none': 'SSL sertifikası yok',
    'domains.ssl.activeUntil': 'SSL sertifikası etkin · son günü {date}',
    'domains.ssl.activeRenews': 'SSL sertifikası etkin · son günü {date}, kendiliğinden yenilenir',
    'domains.ssl.expiredOn': 'SSL sertifikasının süresi doldu · son günü {date}',
    'domains.ssl.notUsed': 'SSL sertifikası var, ama site onu kullanmıyor',
    'domains.ssl.ends': 'SSL {n} gün sonra bitiyor',
    'domains.ssl.endsOne': 'SSL 1 gün sonra bitiyor',
    'domains.ssl.endsToday': 'SSL bir günden az sürede bitiyor',
    'domains.ssl.expired': 'SSL süresi doldu',
    'domains.ssl.notRenewed': '{text}, yenilenemedi',
    'domains.subdomains.title': '{name} şimdi silinemez',
    'domains.subdomains.show': 'Listede göster',
    'domains.subdomains.more': '{names} ve {n} tane daha',
    'err.DOMAIN_HAS_SUBDOMAINS.dns': '{names} adresi bu alan adının DNS’inde duruyor; {domain} silinirse o da açılmaz. Önce {names} alan adını silin.',
    'err.DOMAIN_HAS_SUBDOMAINS.dns_many': 'Bu alan adının {count} alt alan adı var: {names}. Adresleri bu alan adının DNS’inde duruyor; {domain} silinirse onlar da açılmaz. Önce onları silin.',
    'err.DOMAIN_HAS_SUBDOMAINS.linked': '{names} bu alan adının alt alan adıdır; {domain} ancak ondan sonra silinebilir. Önce {names} alan adını silin.',
    'err.DOMAIN_HAS_SUBDOMAINS.linked_many': 'Bu alan adının {count} alt alan adı var: {names}. {domain} ancak onlardan sonra silinebilir. Önce onları silin.',
    'err.DOMAIN_HAS_SUBDOMAINS.hidden': 'Hiçbir şey silinmedi: {domain} altında başka bir hesabın alt alan adları var ({count}). Önce onların silinmesi gerekir; sunucu yöneticisine başvurun.',
    'err.PARENT_DOMAIN_UNAVAILABLE': 'Hiçbir şey oluşturulmadı: {domain} adının üstündeki alan adı siliniyor ya da henüz hazır değil. Alan adları sayfasında durumuna bakın, sonra yeniden deneyin.',
    'domains.deletionReason.deletion_waits_for_subdomains': 'Bu silme işlemi başladı, ama alan adının alt alan adı durdukça bitemez: {names}. Önce alt alan adını silin; ardından bu silme işlemi kendiliğinden sürer. Alan adı birkaç dakika sonra hâlâ listedeyse “Bu silme işlemini tekrar dene” düğmesini kullanın.',
    'domains.deletionReason.deletion_waits_for_subdomains.hidden': 'Bu silme işlemi başladı, ama alan adının altında başka bir hesabın alt alan adı durdukça bitemez. Önce onu sunucu yöneticisi siler; ardından bu silme işlemi kendiliğinden sürer.',
};
