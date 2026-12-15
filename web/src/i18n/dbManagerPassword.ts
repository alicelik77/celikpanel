import { enDbManagerPassword, type DbManagerPasswordKey } from './dbManagerPassword/en';
import { trDbManagerPassword } from './dbManagerPassword/tr';

// Route-scoped copy of "Enter current password" (like ./dbManager.ts): loaded with the database card that uses it.
// Changing language still reads the same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function dbManagerPasswordTranslation(locale: string | undefined, key: DbManagerPasswordKey, values?: Record<string, string | number>): string {
    let value: string = (locale === 'tr' ? trDbManagerPassword : enDbManagerPassword)[key];
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}

export type { DbManagerPasswordKey };
