// Imported with their extensions so that the web tests can load this module as it is.
import { enAppsWords, type AppsWordKey } from './appsWords/en.ts';
import { trAppsWords } from './appsWords/tr.ts';

// The Applications section's own words (14 Dec 2026, like ./siteLimitsLane.ts):
// imported by the section's component, so they load with its chunk and the
// screen part every screen fetches does not grow. The locale is the
// I18nProvider's; changing language reads it again.
// Uygulamalar bölümünün metni bölümün paketiyle gelir; dil I18nProvider'ınkidir.
export function appsWord(locale: string | undefined, key: AppsWordKey, values?: Record<string, string | number>): string {
    let value: string = (locale === 'tr' ? trAppsWords : enAppsWords)[key] ?? enAppsWords[key] ?? key;
    for (const [name, replacement] of Object.entries(values || {})) value = value.split(`{${name}}`).join(String(replacement));
    return value;
}

export type { AppsWordKey };
