import { useI18n } from '../../../i18n';
import { routeWord } from '../../../i18n/routeWords.ts';
import { enSaveWords as en, type SaveWord } from '../../../i18n/saveWords/en.ts';
import { trSaveWords as tr } from '../../../i18n/saveWords/tr.ts';

export type { SaveWord };

// The words of the shared saving parts (alpha.132): the save bar, the changed
// mark, the note of a setting the server changed under an edit, and the
// question before leaving unsaved changes. Kept beside the parts instead of
// in the shell catalogue, like the route-scoped copy of ../../../i18n/domainOps.ts:
// they arrive with the first screen that saves and cost the boot path nothing.
// Language follows the I18nProvider's locale.
//
// Ortak kaydetme parçalarının sözleri. Kabuk kataloğu yerine parçaların
// yanında durur; kaydeden ilk ekranla gelir ve açılış yükünü büyütmez.

/** Both catalogues, for the parity test. */
export const saveWords = { en, tr };

export function saveWord(locale: string | undefined, key: SaveWord, values?: Record<string, string | number>): string {
    return routeWord('saveWords', locale ?? 'en', key, values, en, tr) ?? key;
}

/** The saving parts' words in the I18nProvider's language. */
export function useSaveWords() {
    const { locale } = useI18n();
    return (key: SaveWord, values?: Record<string, string | number>) => saveWord(locale, key, values);
}
