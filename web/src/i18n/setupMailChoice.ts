import { enSetupMailChoice } from './setupMailChoice/en';
import { trSetupMailChoice } from './setupMailChoice/tr';
import { routeWord } from './routeWords.ts';

// The first setup's mail server question carries its own copy, loaded with
// its lazy module (like ./setupDNS.ts); changing language still reads the
// same I18nProvider locale. Other keys fall back to the shared catalogue.
// İlk kurulumun posta sunucusu sorusu kendi metnini kendi modülüyle yükler.
export function setupMailChoiceTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('setupMailChoice', locale, key, values, enSetupMailChoice, trSetupMailChoice);
}
