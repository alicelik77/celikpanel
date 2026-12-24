import { enNotifications, type NotificationsKey } from './notifications/en';
import { trNotifications } from './notifications/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (alpha.128, like ./monitoringAlerts.ts): the
// notifications list, the email choice and the administrator's settings.
// Changing language still reads the same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function notificationsTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('notifications', locale, key, values, enNotifications, trNotifications);
}

export type { NotificationsKey };
