import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { colon, fixed, setDecimalMark } from '../src/lib/decimal.ts';
import { fill } from '../src/i18n/fill.ts';
import { firstLocale, languageOf, languages, offeredLocale, readyLanguages } from '../src/i18n/languages.ts';
import { moreLanguages } from '../src/i18n/more/index.ts';
import { keepRouteWords, routeWord } from '../src/i18n/routeWords.ts';
import { gaps, panelSentences } from '../scripts/translations.mjs';

// The one list of languages (src/i18n/languages.ts), and what a language must
// have before it is offered.
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the server side has the same list, in the same order', () => {
    const go = [...read('../../internal/languages/languages.go').matchAll(/^\t\{Code: "(\w+)"(, Ready: true)?\},$/gm)].map(([, code, ready]) => [code, Boolean(ready)]);
    assert.deepEqual(go, languages.map(({ code, ready }) => [code, ready]));
});

test('every language is a language: its code and tag are known to Intl, its direction is set', () => {
    for (const { code, name, tag, dir, loading, reload } of languages) {
        assert.equal(Intl.getCanonicalLocales(tag)[0], tag);
        assert.equal(Intl.DateTimeFormat.supportedLocalesOf(code).length, 1, code);
        assert.equal(dir, code === 'ar' ? 'rtl' : 'ltr');
        assert.ok(name && loading && reload, code);
    }
});

// A changed or new English sentence fails here until it is translated again:
// `node scripts/translations.mjs out <language>` gives out what is left.
test('a language that is offered is complete, and made from the English of today', async () => {
    const sentences = await panelSentences();
    for (const { code } of readyLanguages) {
        if (code === 'en' || code === 'tr') continue;
        assert.ok(moreLanguages[code], `${code} has no files`);
        assert.deepEqual(await gaps(code, { sentences }), [], `${code} is marked ready`);
    }
    for (const { en, tr, key } of sentences) assert.ok(en && tr, key);
});

test('a first visit reads the stored choice, then the browser, then English', async () => {
    assert.equal(firstLocale(null, 'tr-TR'), 'tr');
    assert.equal(firstLocale('en', 'tr'), 'en');
    assert.equal(firstLocale('nonsense', undefined), 'en');
    assert.equal(firstLocale(null, 'nl-NL'), 'en');
    for (const { code, ready } of languages) assert.equal(offeredLocale(code), ready ? code : null, 'a language that is not ready is not offered');
    // With Spanish ready, a Mexican browser reads Spanish.
    const source = read('../src/i18n/languages.ts').replace(/(code: 'es'.*?)ready: false/, '$1ready: true');
    const { stripTypeScriptTypes } = await import('node:module');
    const withSpanish = await import('data:text/javascript,' + encodeURIComponent(stripTypeScriptTypes(source)));
    assert.equal(withSpanish.firstLocale(null, 'es-MX'), 'es');
    assert.equal(withSpanish.firstLocale('tr', 'es-MX'), 'tr');
    assert.equal(languageOf('nonsense').code, 'en');
});

test('fill puts values in, and the form a count needs', () => {
    assert.equal(fill('{n} sites on {host}', { n: 3, host: '{n}' }, 'en'), '3 sites on {n}');
    const russian = '{n} {n|one=файл|few=файла|many=файлов}';
    for (const [n, said] of [[1, '1 файл'], [3, '3 файла'], [5, '5 файлов'], [21, '21 файл'], ['1.234', '1.234 файла']]) assert.equal(fill(russian, { n }, 'ru'), said);
    // English and Turkish have no forms, so nothing of them changes on the screen.
    for (const { code } of languages.slice(0, 2)) assert.equal(fill('a | b {x}', { x: 1 }, code), 'a | b 1');
});

test('a screen’s own words follow the language, and stay English where a language has none', () => {
    const [en, tr] = [{ 'a.b': 'Hello {n}' }, { 'a.b': 'Merhaba {n}' }];
    assert.equal(routeWord('x', 'tr', 'a.b', { n: 1 }, en, tr), 'Merhaba 1');
    assert.equal(routeWord('x', 'es', 'a.b', { n: 1 }, en, tr), 'Hello 1');
    keepRouteWords('es', { x: { 'a.b': 'Hola {n}' } });
    assert.equal(routeWord('x', 'es', 'a.b', { n: 1 }, en, tr), 'Hola 1');
    assert.equal(routeWord('x', 'es', 'a.c', undefined, en, tr), null);
    assert.equal(routeWord('x', undefined, 'a.b', undefined, en, tr), null);
});

// Nothing outside the list may know the two languages as "the" languages: a
// tag, a direction or a default written on the spot is a language forgotten.
test('no screen writes a language tag of its own', () => {
    for (const path of ['../src/i18n/index.tsx', '../src/offline/page.ts', '../src/components/LanguageSwitcher.tsx']) {
        assert.doesNotMatch(read(path), /'(tr-TR|en-US)'/, path);
        assert.match(read(path), /i18n\/languages|\.\/languages/, path);
    }
});

test('a size has the decimal mark of its language; English and Turkish keep the point', () => {
    for (const { code } of languages) {
        setDecimalMark(code);
        const own = new Intl.NumberFormat(code, { numberingSystem: 'latn' }).format(1.5)[1];
        assert.equal(fixed(1.52, 1), code === 'tr' ? '1.5' : `1${own}5`, code);
    }
    setDecimalMark('en');
});

test('the colon the code writes itself: a space that never breaks before it in French, its own mark in Chinese', () => {
    const marks = {};
    for (const { code } of languages) {
        setDecimalMark(code);
        marks[code] = colon();
    }
    setDecimalMark('en');
    assert.equal(marks.fr, '\u00a0: ');
    assert.equal(marks.zh, '\uff1a');
    for (const code of ['en', 'tr', 'es', 'de', 'pt', 'ru']) assert.equal(marks[code], ': ', code);
});

test('a share and its percent sign stay on one line, and a log rule says its frequency in the page\'s language', () => {
    assert.match(read('../src/lib/settingLimits.ts'), /limits\.unit\.percent', \{ n \}\)\.replace\(' ', '\\u00a0'\)/);
    assert.match(read('../src/components/LogRetentionCard.tsx'), /t\(`backup\.auto\.\$\{word\}`\)\.toLocaleLowerCase\(locale\)/);
});
