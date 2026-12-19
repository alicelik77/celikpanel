import { enSetupMailChoice, type SetupMailChoiceKey } from './setupMailChoice/en';
import { trSetupMailChoice } from './setupMailChoice/tr';

// The first setup's mail server question carries its own copy, loaded with
// its lazy module (like ./setupDNS.ts); changing language still reads the
// same I18nProvider locale. Other keys fall back to the shared catalogue.
// İlk kurulumun posta sunucusu sorusu kendi metnini kendi modülüyle yükler.
export function setupMailChoiceTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    if ((locale !== 'en' && locale !== 'tr') || !(key in enSetupMailChoice)) return null;
    let value: string = (locale === 'tr' ? trSetupMailChoice : enSetupMailChoice)[key as SetupMailChoiceKey];
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}
