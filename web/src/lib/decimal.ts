// The decimal mark of the sizes and shares the screens write with a fixed number
// of digits ("1,6 GB" in Spanish and German). English and Turkish keep the point
// these numbers have always had there. The language the page is drawn in sets it
// (i18n/index.tsx), so a size written outside a component follows it too.
//
// Sabit basamaklı sayıların ondalık işareti: İspanyolca ve Almancada virgül;
// İngilizce ve Türkçe ekranlar bugünkü noktayı korur.
let comma = false;

export function setDecimalMark(locale: string): void {
    comma = locale === 'es' || locale === 'de';
}

export function fixed(value: number, digits: number): string {
    const text = value.toFixed(digits);
    return comma ? text.replace('.', ',') : text;
}
