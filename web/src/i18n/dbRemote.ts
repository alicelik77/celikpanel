import { enDbRemote } from './dbRemote/en';
import { trDbRemote } from './dbRemote/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (alpha.129, like ./dataTools.ts): connections from
// outside to a database. Changing language still reads the same
// I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function dbRemoteTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('dbRemote', locale, key, values, enDbRemote, trDbRemote);
}
