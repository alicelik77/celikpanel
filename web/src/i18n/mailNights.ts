import { useI18n } from './index';
import type { TranslationKey } from './en';
import { enMailNights, type MailNightsKey } from './mailNights/en';
import { trMailNights } from './mailNights/tr';

// Route-scoped copy (23 Dec 2026, like ./mailCopy.ts): the nightly mail
// copies. It is bundled with the lazy chunk that uses it.
// Sayfaya bağlı metin: önyükleme paketine girmez.
export function mailNightsTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    if ((locale !== 'en' && locale !== 'tr') || !(key in enMailNights)) return null;
    let value: string = (locale === 'tr' ? trMailNights : enMailNights)[key as MailNightsKey];
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}

export type MailNightsWordKey = TranslationKey | MailNightsKey;

/** useI18n whose t also knows the nightly mail copies’ copy. */
export function useMailNightsWords() {
    const i18n = useI18n();
    return {
        ...i18n,
        t: (key: MailNightsWordKey, values?: Record<string, string | number>) =>
            mailNightsTranslation(i18n.locale, key, values) ?? i18n.t(key as TranslationKey, values),
    };
}

export type { MailNightsKey };
