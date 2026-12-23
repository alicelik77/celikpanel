import { useI18n } from './index';
import type { TranslationKey } from './en';
import { mailNightsTranslation, type MailNightsKey } from './mailNights';
import { enMailRemote, type MailRemoteKey } from './mailRemote/en';
import { trMailRemote } from './mailRemote/tr';

// Route-scoped copy (23 Dec 2026, like ./mailNights.ts): the remote copy of
// the mail. It is bundled with the lazy chunks that use it.
// Sayfaya bağlı metin: önyükleme paketine girmez.
export function mailRemoteTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    if ((locale !== 'en' && locale !== 'tr') || !(key in enMailRemote)) return mailNightsTranslation(locale, key, values);
    let value: string = (locale === 'tr' ? trMailRemote : enMailRemote)[key as MailRemoteKey];
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}

export type MailRemoteWordKey = TranslationKey | MailNightsKey | MailRemoteKey;

/** useI18n whose t also knows the copy of the remote mail copies and of the nightly ones. */
export function useMailRemoteWords() {
    const i18n = useI18n();
    return {
        ...i18n,
        t: (key: MailRemoteWordKey, values?: Record<string, string | number>) =>
            mailRemoteTranslation(i18n.locale, key, values) ?? i18n.t(key as TranslationKey, values),
    };
}

export type { MailRemoteKey };
