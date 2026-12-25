// The decimal mark of the sizes and shares the screens write with a fixed number
// of digits ("1,6 GB" in Spanish, German, French, Portuguese and Russian). English
// and Turkish keep the point these numbers have always had there; Chinese and
// Arabic write a point too. The language the page is drawn in sets it
// (i18n/index.tsx), so a size written outside a component follows it too.
//
// Sabit basamaklı sayıların ondalık işareti: İspanyolca, Almanca, Fransızca,
// Portekizce ve Rusçada virgül; öteki dillerde nokta.
const COMMA = ['es', 'de', 'fr', 'pt', 'ru'];
let comma = false;
let mark = ': ';

export function setDecimalMark(locale: string): void {
    comma = COMMA.includes(locale);
    mark = locale === 'fr' ? '\u00a0: ' : locale === 'zh' ? '：' : ': ';
}

export function fixed(value: number, digits: number): string {
    const text = value.toFixed(digits);
    return comma ? text.replace('.', ',') : text;
}

/**
 * The colon the code itself writes between a word and what follows it. French
 * puts a space before it that never breaks; Chinese has its own mark.
 * Kodun kendi yazdığı iki nokta: Fransızcada önünde bölünmeyen boşluk vardır.
 */
export const colon = (): string => mark;
