import { enDataTools } from './dataTools/en';
import { trDataTools } from './dataTools/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (alpha.128, like ./monitoringAlerts.ts): the data tools.
// Changing language still reads the same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function dataToolsTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('dataTools', locale, key, values, enDataTools, trDataTools);
}
