import { enDbToolsDoor, type DbToolsDoorKey } from './dbToolsDoor/en';
import { trDbToolsDoor } from './dbToolsDoor/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (slice B1, like ./dbRemote.ts): the database tools' card. Changing language still reads the
// same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function dbToolsDoorTranslation(locale: string | undefined, key: DbToolsDoorKey, values?: Record<string, string | number>): string {
    return routeWord('dbToolsDoor', locale ?? 'en', key, values, enDbToolsDoor, trDbToolsDoor) ?? key;
}

export type { DbToolsDoorKey };
