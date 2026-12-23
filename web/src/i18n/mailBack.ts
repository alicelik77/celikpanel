import { useI18n } from './index';
import type { TranslationKey } from './en';
import type { MailNightsKey } from './mailNights';
import { mailRemoteTranslation, type MailRemoteKey } from './mailRemote';
import { enMailBack, type MailBackKey } from './mailBack/en';
import { trMailBack } from './mailBack/tr';

// Route-scoped copy (23 Dec 2026, like ./mailNights.ts): bringing mail back.
// It is bundled with the lazy chunk that uses it.
// Sayfaya bağlı metin: önyükleme paketine girmez.
export function mailBackTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    if ((locale !== 'en' && locale !== 'tr') || !(key in enMailBack)) return mailRemoteTranslation(locale, key, values);
    let value: string = (locale === 'tr' ? trMailBack : enMailBack)[key as MailBackKey];
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}

export type MailBackWordKey = TranslationKey | MailNightsKey | MailRemoteKey | MailBackKey;

/** useI18n whose t also knows the copy of bringing mail back, of the nightly copies and of the remote ones. */
export function useMailBackWords() {
    const i18n = useI18n();
    return {
        ...i18n,
        t: (key: MailBackWordKey, values?: Record<string, string | number>) =>
            mailBackTranslation(i18n.locale, key, values) ?? i18n.t(key as TranslationKey, values),
    };
}

export type { MailBackKey };
