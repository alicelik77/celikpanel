// A sentence the server sends in every language the panel offers, by language
// code (internal/languages, Words). English and Turkish are always there; the
// panel of the release before sends only those, so a reader of another
// language then reads English.
//
// Sunucunun, panelin sunduğu her dilde gönderdiği cümle. Okurun dili yoksa
// İngilizcesi gösterilir.

export type ServerWords = { en: string; tr: string } & Record<string, string>;

/** The sentence's languages, or null when English or Turkish is missing. An entry that is not a text is left out. */
export function decodeServerWords(raw: unknown): ServerWords | null {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null;
    const words = Object.fromEntries(Object.entries(raw).filter((entry): entry is [string, string] => typeof entry[1] === 'string' && entry[1] !== ''));
    return words.en && words.tr ? words as ServerWords : null;
}

/** The sentence in the reader's language, else in English. */
export function wordsIn(words: ServerWords, locale: string | undefined): string {
    return (locale && words[locale]) || words.en;
}
