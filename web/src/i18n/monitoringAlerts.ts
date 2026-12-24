import { enMonitoringAlerts } from './monitoringAlerts/en';
import { trMonitoringAlerts } from './monitoringAlerts/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (alpha.127, like ./setupDNS.ts): the Monitoring page's
// alerts, services, website checks and machine detail. Changing language
// still reads the same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function monitoringAlertsTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('monitoringAlerts', locale, key, values, enMonitoringAlerts, trMonitoringAlerts);
}
