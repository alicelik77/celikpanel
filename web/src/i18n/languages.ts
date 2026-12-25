// The one list of the panel's languages. Everything that depends on the
// language asks it: the provider and its loading labels, the choice on the
// screen, the browser's language on a first visit, <html lang> and dir, dates,
// numbers and sorting, the guide, and links to celikpanel.net. The panel's
// server side has the same list (internal/languages/languages.go); a test holds
// the two together (tests/languages.test.mjs).
//
// `code` is also a language tag of its own, so `toLocaleString(locale)` is
// right wherever a screen writes it. `ready` offers the language: a language is
// marked ready when every one of its strings is translated, and the same test
// refuses a ready language that is not complete. English and Turkish are
// written by hand; the others come from scripts/translations.mjs. Spanish and
// German were offered in beta.9 to beta.11 and wait since 25 December 2026; their
// files stay, so `ready` here and on the server offers them again.
//
// Panelin dillerinin tek listesi. Dile bağlı her şey buraya sorar. Hazır
// olmayan dil sunulmaz; hazır denilen dilin eksiksiz olduğunu test denetler.
export const languages = [
    { code: 'tr', name: 'Türkçe', tag: 'tr-TR', dir: 'ltr', ready: true, loading: 'Yükleniyor…', reload: 'CelikPanel’i yeniden yükle' },
    { code: 'en', name: 'English', tag: 'en-US', dir: 'ltr', ready: true, loading: 'Loading…', reload: 'Reload CelikPanel' },
    { code: 'es', name: 'Español', tag: 'es', dir: 'ltr', ready: false, loading: 'Cargando…', reload: 'Volver a cargar CelikPanel' },
    { code: 'de', name: 'Deutsch', tag: 'de', dir: 'ltr', ready: false, loading: 'Wird geladen…', reload: 'CelikPanel neu laden' },
    { code: 'fr', name: 'Français', tag: 'fr', dir: 'ltr', ready: false, loading: 'Chargement…', reload: 'Recharger CelikPanel' },
    { code: 'pt', name: 'Português', tag: 'pt', dir: 'ltr', ready: false, loading: 'Carregando…', reload: 'Recarregar o CelikPanel' },
    { code: 'ru', name: 'Русский', tag: 'ru', dir: 'ltr', ready: false, loading: 'Загрузка…', reload: 'Перезагрузить CelikPanel' },
    { code: 'zh', name: '简体中文', tag: 'zh', dir: 'ltr', ready: false, loading: '正在加载…', reload: '重新加载 CelikPanel' },
    { code: 'ar', name: 'العربية', tag: 'ar', dir: 'rtl', ready: false, loading: 'جارٍ التحميل…', reload: 'إعادة تحميل CelikPanel' },
] as const;

/** Holds the language a person picked in the menu until the server has kept it for their letters (lib/accountLanguage.ts). */
export const PICKED_LANGUAGE_KEY = 'celikpanel.lang-picked';

export type Locale = (typeof languages)[number]['code'];
export type Language = (typeof languages)[number];

/** The languages offered to the reader. */
export const readyLanguages: readonly Language[] = languages.filter((language) => language.ready);

/** The language's entry; English for a code the panel does not know. */
export function languageOf(locale: string | undefined): Language {
    return languages.find((language) => language.code === locale) ?? languages[1];
}

/**
 * The offered language that a stored choice or a browser's tag names ("es-MX"
 * is Spanish), or null when there is none.
 */
export function offeredLocale(tag: string | null | undefined): Locale | null {
    const code = tag?.toLowerCase().split(/[-_]/)[0];
    return readyLanguages.find((language) => language.code === code)?.code ?? null;
}

/**
 * A stored choice the panel knows and does not offer now. It is read as English
 * and stays stored as it is, so that it counts again when the language returns.
 */
export function waitingChoice(stored: string | null): boolean {
    return languages.some((language) => language.code === stored && !language.ready);
}

/** The language of a first page: the stored choice, else the browser's; English when neither is offered. */
export function firstLocale(stored: string | null, browser: string | undefined): Locale {
    if (waitingChoice(stored)) return 'en';
    return offeredLocale(stored) ?? offeredLocale(browser) ?? 'en';
}
