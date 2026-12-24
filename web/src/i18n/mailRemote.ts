import { useI18n } from './index';
import type { TranslationKey } from './en';
import { mailNightsTranslation, type MailNightsKey } from './mailNights';
import { enMailRemote, type MailRemoteKey } from './mailRemote/en';
import { trMailRemote } from './mailRemote/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (23 Dec 2026, like ./mailNights.ts): the remote copy of
// the mail. It is bundled with the lazy chunks that use it.
// Sayfaya bağlı metin: önyükleme paketine girmez.
export function mailRemoteTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('mailRemote', locale, key, values, enMailRemote, trMailRemote) ?? mailNightsTranslation(locale, key, values);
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
