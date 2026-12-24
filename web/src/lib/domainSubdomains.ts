import type { TranslationKey } from '../i18n/en';
import type { ApiError } from './apiError';

// A domain that has subdomains is not deleted (24 December 2026): their
// addresses are kept in its DNS zone, so they would stop working too. The
// server refuses it before anything changes (cmd/panel/domain_subdomains.go,
// DOMAIN_HAS_SUBDOMAINS); the list knows the subdomains, so the page says it
// in place of the delete question and nobody types a name for nothing. One
// source of the words for that window and for the server's own refusal.
//
// Alt alan adı olan alan adı silinmez; silme sorusu yerine nedeni söylenir.

type Translate = (key: TranslationKey, vars?: Record<string, string | number>) => string;

/** What the list knows of a row. */
export interface ListedDomain {
    id: number;
    domain_name: string;
    status: string;
    parent_id?: number | null;
    subdomains_keep_dns?: boolean;
}

/** How many names a sentence holds; the rest are counted. */
const SAID = 5;

export function subdomainsOf<T extends ListedDomain>(domains: readonly T[], id: number): T[] {
    return domains.filter((domain) => domain.parent_id === id).sort((a, b) => a.domain_name.localeCompare(b.domain_name));
}

function sentence(t: Translate, domain: string, names: string[], count: number, dns: boolean): string {
    if (names.length === 0) return t('err.DOMAIN_HAS_SUBDOMAINS.hidden', { domain, count });
    const said = names.slice(0, SAID).join(', ');
    const all = count > Math.min(names.length, SAID) ? t('domains.subdomains.more', { names: said, n: count - Math.min(names.length, SAID) }) : said;
    return count === 1
        ? t(dns ? 'err.DOMAIN_HAS_SUBDOMAINS.dns' : 'err.DOMAIN_HAS_SUBDOMAINS.linked', { domain, names: all })
        : t(dns ? 'err.DOMAIN_HAS_SUBDOMAINS.dns_many' : 'err.DOMAIN_HAS_SUBDOMAINS.linked_many', { domain, names: all, count });
}

/** The window shown in place of the delete question; its one action shows the subdomains in the list. */
export function subdomainsWindow(t: Translate, domain: ListedDomain, subdomains: readonly ListedDomain[]) {
    return {
        title: t('domains.subdomains.title', { name: domain.domain_name }),
        // A deletion already begun took the domain out of DNS before; then
        // only the link between the two is left to say.
        message: sentence(t, domain.domain_name, subdomains.map((item) => item.domain_name), subdomains.length,
            !domain.subdomains_keep_dns && domain.status !== 'pending'),
        confirmLabel: t('domains.subdomains.show'),
        cancelLabel: t('common.close'),
    };
}

/** The same words for the server's refusal (a subdomain the list did not hold); null for any other refusal. */
export function subdomainsRefusal(t: Translate, domain: string, error: ApiError): { text: string; named: boolean } | null {
    if (error.code !== 'DOMAIN_HAS_SUBDOMAINS') return null;
    const names = error.details ?? [];
    const count = Number(error.vars?.count);
    return {
        text: sentence(t, domain, names, Number.isInteger(count) && count > 0 ? count : names.length, (error.reason ?? '').startsWith('dns')),
        named: names.length > 0,
    };
}
