import { fill, type Values } from './fill.ts';
import { languageOf } from './languages.ts';

// The words a screen brings with its own chunk (./apiTokens, ./mailCopy, …).
// English and Turkish are part of that chunk. Every other language's words of
// all these catalogues arrive together, beside its screen copy: the provider
// keeps them here before any screen is drawn (./index.tsx), so a chunk never
// carries nine languages.
//
// Sayfanın kendi paketiyle gelen sözler. İngilizce ve Türkçe paketin
// içindedir; öteki dillerin sözlerini sağlayıcı buraya koyar.
type Words = Readonly<Record<string, string>>;

let kept: { locale: string; words: Readonly<Record<string, Words>> } | null = null;

export function keepRouteWords(locale: string, words: Readonly<Record<string, Words>>): void {
    kept = { locale, words };
}

/** One catalogue's words in a language that is not English or Turkish, once they are here. */
export function keptRouteWords(catalogue: string, locale: string): Words | undefined {
    return kept?.locale === locale ? kept.words[catalogue] : undefined;
}

/** The text of a key of one catalogue, or null when the catalogue does not have the key or the panel the language. */
export function routeWord(catalogue: string, locale: string | undefined, key: string, values: Values | undefined, en: Words, tr: Words): string | null {
    if (languageOf(locale).code !== locale || !(key in en)) return null;
    const words = locale === 'tr' ? tr : locale === 'en' ? en : keptRouteWords(catalogue, locale);
    return fill(words?.[key] ?? en[key], values, locale);
}
