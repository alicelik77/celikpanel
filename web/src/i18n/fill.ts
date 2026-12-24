// Puts the values into a text. Every catalogue's text goes through here.
//
// A text may hold the forms a count needs: `{n} {n|one=файл|few=файла|many=файлов}`
// writes the form that the language's own rule (Intl.PluralRules) picks for n.
// English and Turkish have no such text: they say "1 site" with a key of its
// own. The other languages use it where scripts/translations.mjs asks for it.
//
// Değerleri metne koyar. Bir metin, sayının gerektirdiği biçimleri de
// taşıyabilir; doğru biçimi dilin kendi kuralı seçer.
export type Values = Record<string, string | number>;

const FORMS = /\{(\w+)\|([^{}]*)\}/g;

/** The number a value holds: 3, "3", or as a screen writes it, "1.234". */
function countOf(value: string | number | undefined): number {
    if (typeof value === 'number') return value;
    const text = String(value ?? '');
    return Number(/^\d{1,3}(?:[.,\s’']\d{3})+$/.test(text) ? text.replace(/\D/g, '') : text.replace(',', '.'));
}

export function fill(text: string, values: Values | undefined, locale: string | undefined): string {
    if (!values) return text;
    let said = text;
    if (said.includes('|')) {
        said = said.replace(FORMS, (_whole, name: string, list: string) => {
            const forms = Object.fromEntries(list.split('|').map((form) => [form.slice(0, form.indexOf('=')), form.slice(form.indexOf('=') + 1)]));
            const count = countOf(values[name]);
            const form = Number.isNaN(count) ? 'other' : new Intl.PluralRules(locale).select(count);
            return forms[form] ?? forms.other ?? forms.many ?? '';
        });
    }
    for (const [name, value] of Object.entries(values)) said = said.split(`{${name}}`).join(String(value));
    return said;
}
