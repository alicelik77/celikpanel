import { enSetupDNS } from './setupDNS/en';
import { trSetupDNS } from './setupDNS/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy: changing language still reads the same I18nProvider locale.
export function setupDNSTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('setupDNS', locale, key, values, enSetupDNS, trSetupDNS);
}
