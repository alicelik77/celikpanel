import { enDbToolsDoor, type DbToolsDoorKey } from './dbToolsDoor/en';
import { trDbToolsDoor } from './dbToolsDoor/tr';

// Route-scoped copy (slice B1, like ./dbRemote.ts): the database tools' card. Changing language still reads the
// same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function dbToolsDoorTranslation(locale: string | undefined, key: DbToolsDoorKey, values?: Record<string, string | number>): string {
    let value: string = (locale === 'tr' ? trDbToolsDoor : enDbToolsDoor)[key];
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}

export type { DbToolsDoorKey };
