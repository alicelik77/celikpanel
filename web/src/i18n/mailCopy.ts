import { useI18n } from './index';
import type { TranslationKey } from './en';
import { enMailCopy, type MailCopyKey } from './mailCopy/en';
import { trMailCopy } from './mailCopy/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (20 Dec 2026, like ./mailboxRecovery.ts): copying mail
// from another server. It is bundled with the lazy chunk that uses it.
// Sayfaya bağlı metin: önyükleme paketine girmez.
export function mailCopyTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('mailCopy', locale, key, values, enMailCopy, trMailCopy);
}

export type MailCopyWordKey = TranslationKey | MailCopyKey;

/** useI18n whose t also knows the mail copy's copy. */
export function useMailCopyWords() {
    const i18n = useI18n();
    return {
        ...i18n,
        t: (key: MailCopyWordKey, values?: Record<string, string | number>) =>
            mailCopyTranslation(i18n.locale, key, values) ?? i18n.t(key as TranslationKey, values),
    };
}

export type { MailCopyKey };
