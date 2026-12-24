import type { TranslationKey } from '../i18n/en';
import { itemLabel, limitWords, rightsSummary, type RightsPayload } from './rights';

// The labels of an audit row's details, and the values that have words of their
// own (24 December 2026: a plan's rights stood there as "[object Object]"): a
// set of rights by the summary the plans page gives it, a limit by its number
// or "Unlimited", a right by its name.
//
// Denetim satırının ayrıntılarının etiketleri ve kendi sözü olan değerler.

type Translate = (key: TranslationKey, vars?: Record<string, string | number>) => string;

const QUANTITIES: Record<string, { label: TranslationKey; unit?: string }> = {
    max_customers: { label: 'rights.qty.customers' },
    max_domains: { label: 'rights.qty.domains' },
    max_databases: { label: 'rights.qty.databases' },
    max_email_accounts: { label: 'rights.qty.mailboxes' },
    disk_quota_mb: { label: 'rights.qty.disk', unit: 'MB' },
    traffic_quota_mb: { label: 'rights.qty.traffic', unit: 'MB' },
};

// The server's rows name the same thing differently.
const SAME: Record<string, string> = { pool: 'limits_to', pool_to: 'limits_to', added: 'rights_added', removed: 'rights_removed' };

export const auditDetailLabel = (t: Translate) => (key: string): string => {
    if (QUANTITIES[key]) return t(QUANTITIES[key].label);
    for (const name of [`life.audit.key.${SAME[key] ?? key}`, `limits.key.${key}`] as TranslationKey[]) {
        const said = t(name);
        if (said !== name) return said;
    }
    return key;
};

export const auditDetailWords = (t: Translate) => (key: string, value: unknown): string | null => {
    if (typeof value === 'number' && QUANTITIES[key]) return limitWords(value, t, QUANTITIES[key].unit);
    if (typeof value === 'string' && (SAME[key] ?? key).startsWith('rights_')) return itemLabel(value, t);
    if (value && typeof value === 'object' && typeof (value as RightsPayload).all_permissions === 'boolean') {
        const rights = value as RightsPayload;
        return rightsSummary({ ...rights, permissions: rights.permissions ?? [], software: rights.software ?? [] }, t);
    }
    return null;
};
