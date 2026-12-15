import { enDbManager, type DbManagerKey } from './dbManager/en';
import { trDbManager } from './dbManager/tr';

// Route-scoped copy of the database tool (slice S3, like ./dbToolsDoor.ts): loaded with the screens that use it.
// Changing language still reads the same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function dbManagerTranslation(locale: string | undefined, key: DbManagerKey, values?: Record<string, string | number>): string {
    let value: string = (locale === 'tr' ? trDbManager : enDbManager)[key];
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}

export type { DbManagerKey };
