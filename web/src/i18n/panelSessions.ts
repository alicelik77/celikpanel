import { enPanelSessions, type PanelSessionsKey } from './panelSessions/en';
import { trPanelSessions } from './panelSessions/tr';
import { routeWord } from './routeWords.ts';

// Route-scoped copy (alpha.128, G4, like ./notifications.ts): panel sessions
// and panel access. Changing language still reads the same I18nProvider locale.
// Sayfaya bağlı metin: dil değişince aynı I18nProvider yerel ayarı okunur.
export function panelSessionsTranslation(locale: string | undefined, key: string, values?: Record<string, string | number>): string | null {
    return routeWord('panelSessions', locale, key, values, enPanelSessions, trPanelSessions);
}

export type { PanelSessionsKey };
