import { useI18n } from './index';
import type { TranslationKey } from './en';
import { enProgramVirusScan, type ProgramVirusScanKey } from './programVirusScan/en';
import { trProgramVirusScan } from './programVirusScan/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (24 Dec 2026, like ./mailNights.ts): the switch that lets
// a site's program ask the server's virus scanner. It is bundled with the
// lazy chunk that uses it.
// Sayfaya bağlı metin: önyükleme paketine girmez.
export function programVirusScanTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('programVirusScan', locale, key, values, enProgramVirusScan, trProgramVirusScan);
}

/** useI18n whose t also knows the switch's copy. */
export function useProgramVirusScanWords() {
    const i18n = useI18n();
    return {
        ...i18n,
        t: (key: TranslationKey | ProgramVirusScanKey, values?: Record<string, string | number>) =>
            programVirusScanTranslation(i18n.locale, key, values) ?? i18n.t(key as TranslationKey, values),
    };
}

export type { ProgramVirusScanKey };
