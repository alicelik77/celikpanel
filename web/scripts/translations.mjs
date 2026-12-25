// The translators' script: gives the panel's sentences out to be translated and
// takes the translations in.
//
// How a translator works (in web/, after `npm ci`):
//
//   node scripts/translations.mjs status
//       words still to be translated, per language
//   node scripts/translations.mjs out es
//       writes translate/es/es-01.tsv, es-02.tsv, … : about 6,000 words each,
//       a line per sentence: number<TAB>English<TAB>Turkish[<TAB>note]
//   …translate a portion: write a file with a line per sentence,
//       number<TAB>translation
//     and name it after its portion: es-01.txt. Read docs/languages/GLOSSARY.md
//     first; it is short.
//   node scripts/translations.mjs in es translate/es/es-01.txt
//       checks the whole portion and writes it into the catalogues. When a line
//       is wrong, nothing of the portion is written and every wrong line is named.
//
//   node scripts/translations.mjs fix es corrections.txt
//       corrects sentences that were taken in already: a line per sentence,
//       number or key<TAB>translation. The number is the portion's; the key may
//       have its catalogue before it (sites/domains.action.visit), and a line of the
//       guide is named by chapter and line: 12-mail.md:41. The checks are those of
//       `in`, and a wrong line keeps the whole file out. A sentence that stands in
//       several places is corrected in all of them.
//
//   out es --guide      the same for the user guide (docs/guide/en); after `in`,
//                       run `npm run guide`
//   out es --words 3000 smaller portions
//   out es --again      forgets the portions that are still out and makes new ones
//   tidy                writes the generated files again (after an English sentence
//                       went away, moved or came to say what another one says)
//
// Several translators may work in one folder at the same time: a run that writes holds
// web/translate/.lock, and the next one waits for it (two minutes at the most).
//
// In an answer:
// - \n is a line break and \\ a backslash; keep every {name}, every word in
//   backquotes, every path, address, number and program name.
// - `=` instead of a translation means "the same as in English".
// - A third column `ok` accepts a line that the script would refuse for a number
//   written as a word, or for a count without its forms.
// - A count may bring the forms its language needs: {n} {n|one=файл|few=файла|many=файлов}.
//   The names are those of Intl.PluralRules (zero, one, two, few, many, other).
//   Russian and Arabic are asked for them; the note of such a line says so.
// - French: write an ordinary space before : ; ? % and inside « »; the script makes
//   it a space that does not break the line.
//
// What makes it cheap: a sentence that stands in several places is asked once; a
// text without words (addresses, names, code) is not asked at all; and what is
// translated once is found again by itself.
//
// Where the translations live. Each language has its own generated files, never
// edited by hand:
//   web/src/i18n/more/<code>/{shell,screens,routes,help}.ts   the screens
//   web/src/i18n/more/offline.ts                              the recovery page
//   internal/languages/texts/<code>.json                      the server's own texts
//   docs/guide/<code>/                                        the guide
// Every translation carries the fingerprint of the English sentence it was made
// from. When that sentence changes, the fingerprint no longer fits: `status` and
// `out` count the sentence as not translated, and tests/languages.test.mjs fails for
// a language that is marked ready (src/i18n/languages.ts). English and Turkish stay
// written by hand.
//
// A new language: an entry in src/i18n/languages.ts and internal/languages, a column
// and its "Words not to use" in the glossary, `out`, `in` for every portion, then
// `ready`.
//
// Çevirmenin betiği: cümleleri bölümler hâlinde verir, çevirileri denetleyip
// kataloglara yazar. İngilizcesi değişen cümle yeniden sorulur.
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, readFileSync, readdirSync, renameSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { basename, dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { languages } from '../src/i18n/languages.ts';

const root = fileURLToPath(new URL('../../', import.meta.url));
const HAND_WRITTEN = ['en', 'tr'];
const GENERATED = '// Written by scripts/translations.mjs; do not edit by hand.\n';

export const fingerprint = (english) => createHash('sha256').update(english).digest('hex').slice(0, 8);
export const wordCount = (text) => (text.match(/[\p{L}\p{N}’'-]+/gu) ?? []).length;
const oneLine = (text) => text.replace(/\\/g, '\\\\').replace(/\n/g, '\\n').replace(/\t/g, '\\t');
const severalLines = (text) => text.replace(/\\(\\|n|t)/g, (_, c) => (c === 'n' ? '\n' : c === 't' ? '\t' : '\\'));
const quoted = (text) => `'${text.replace(/\\/g, '\\\\').replace(/'/g, "\\'").replace(/\n/g, '\\n').replace(/\r/g, '\\r').replace(/\t/g, '\\t')}'`;
const read = (path) => readFileSync(path, 'utf8').replace(/\r\n/g, '\n');
const write = (path, text) => {
    mkdirSync(dirname(path), { recursive: true });
    writeFileSync(path, text);
};

// ---------------------------------------------------------------------------
// The sentences

/**
 * Every sentence of the panel: { file, catalogue, key, en, tr }. `file` is the
 * generated file it goes to: shell, screens, routes, help, offline or server.
 */
export async function panelSentences(at = root) {
    const i18n = join(at, 'web/src/i18n');
    const module = (path) => import(`${pathToFileURL(path).href}?${statSync(path).mtimeMs}`);
    const load = async (path) => Object.values(await module(path)).find((value) => value && typeof value === 'object');
    const found = [];
    const add = (file, catalogue, en, tr) => {
        for (const key of Object.keys(en)) found.push({ file, catalogue, key, en: en[key], tr: tr[key] });
    };
    const add2 = async (file, catalogue, dir) => add(file, catalogue, await load(join(dir, 'en.ts')), await load(join(dir, 'tr.ts')));
    await add2('shell', 'shell', i18n);
    const screens = join(i18n, 'screens');
    for (const part of readdirSync(screens).sort()) await add2('screens', part, join(screens, part));
    for (const name of readdirSync(i18n).sort()) {
        if (name !== 'screens' && existsSync(join(i18n, name, 'en.ts'))) await add2('routes', name, join(i18n, name));
    }
    const dns = await module(join(i18n, 'dnsEngine.ts'));
    add('routes', 'dnsEngine', dns.dnsEngineEn, dns.dnsEngineTr);
    const { helpTexts } = await module(join(at, 'web/src/help/serviceHelp.ts'));
    add('help', 'help', helpTexts('en'), helpTexts('tr'));
    const { copy } = await module(join(at, 'web/src/offline/copy.ts'));
    add('offline', 'offline', copy.en, copy.tr);
    const letters = (code) => JSON.parse(read(join(at, `internal/languages/texts/${code}.json`)));
    add('server', 'letters', letters('en'), letters('tr'));
    return found;
}

const GUIDE_LINE = /^(\s*(?:#{2,3} |- |\d+\. |\| |title: |keywords: \[)?)(.*?)(\]| \||\s*\{#[a-z0-9-]+\})?$/;

/** The parts of a guide chapter's lines: what stays (`before`, `after`) around the words (`text`, null when there are none). */
export function guideLines(markdown) {
    let code = false;
    let front = 0;
    return markdown.split('\n').map((line) => {
        const fixed = { before: line, text: null, after: '' };
        if (/^---\s*$/.test(line) && front < 2) {
            front += 1;
            return fixed;
        }
        if (/^\s*```/.test(line)) {
            code = !code;
            return fixed;
        }
        if (code || !line.trim() || line.startsWith(':::') || /^\|[\s|:-]+$/.test(line)) return fixed;
        if (front === 1 && !/^(title|keywords): /.test(line)) return fixed;
        const [, before, text, after = ''] = GUIDE_LINE.exec(line);
        return /\p{L}/u.test(text) ? { before, text, after } : fixed;
    });
}

/** The guide's sentences, a line of a chapter each; the Turkish line is given where the chapters run side by side. */
export function guideSentences(at = root) {
    const dir = join(at, 'docs/guide');
    return readdirSync(join(dir, 'en')).filter((name) => name.endsWith('.md')).sort().flatMap((name) => {
        const english = guideLines(read(join(dir, 'en', name)));
        const turkish = guideLines(read(join(dir, 'tr', name)));
        const shape = ({ before, text, after }) => (text === null ? '-' : before.replace(/\d+/, '1') + after);
        return english.flatMap((line, i) => (line.text === null ? [] : [{
            file: 'guide', catalogue: name, key: String(i), en: line.text,
            tr: english.length === turkish.length && shape(line) === shape(turkish[i]) ? turkish[i].text ?? '' : '',
        }]));
    });
}

// ---------------------------------------------------------------------------
// The glossary

/** The names that are never translated and, per language, the words not to use. */
export function glossary(at = root) {
    const text = read(join(at, 'docs/languages/GLOSSARY.md'));
    const section = (title) => text.split(`\n## ${title}\n`)[1].split('\n## ')[0];
    const names = section('Never translated').split('\n\n').find((part) => part.startsWith('CelikPanel,'))
        .replace(/`/g, '').split(/,\s+/).map((name) => name.trim());
    const forbidden = {};
    for (const row of section('Words not to use').split('\n')) {
        const [, code, words, instead] = row.split('|').map((cell) => cell.trim());
        if (/^[a-z]{2}$/.test(code ?? '')) for (const word of words.split(',')) (forbidden[code] ??= []).push({ word: word.trim(), instead });
    }
    return { names, forbidden };
}

// Chinese writes no spaces: a word of it is found inside the sentence, wherever it stands.
const HAN = /\p{Script=Han}/u;
const escaped = (text) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
const wholeWord = (word, flags = 'u') => (HAN.test(word) ? new RegExp(escaped(word), flags) : new RegExp(`(?<![\\p{L}\\p{N}_-])${escaped(word)}(?![\\p{L}\\p{N}_]|-\\p{L})`, flags));

// ---------------------------------------------------------------------------
// What must not change in a translation

const FORMS = /\{(\w+)\|([^{}]*)\}/g;
const CODE = [
    /`[^`]+`/g, // anything in backquotes
    /https?:\/\/[^\s)"'<>\u0080-\uffff]*[\w/}]/g, // ends where Chinese or Russian goes on without a space
    /[\w.+-]+@[\w-]+(?:\.[\w-]+)+/g, // mail addresses
    /(?<![\w}.])(?!(?<=\p{L})\/[\w-]+(?![\w./{}*-]))(?:~|\.{1,2})?\/(?:[\w.{}*-]+\/?)+(?<![.])/gu, // paths; not the "/DNS" of "почта/DNS"
    /(?<![\w-])--[a-z][\w-]+/g, // options
    /(?<![\w.])_?[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*\.[a-zA-Z]{2,}(?![\w])/g, // host and file names
    /\b\w*[a-zA-Z0-9]_\w+\b/g, // names_like_this
];
const MARKS = [/\*\*/g, /\]\([^)]+\)/g];

/** The pieces of code in a text, each once; what is left of the text without them. */
export function codeOf(text) {
    const pieces = new Set();
    // "{size}/mo" is a size and a word, not a path.
    let rest = text.replace(FORMS, ' ').replace(/\{size\}\/(?=\p{L})/gu, ' ').replace(/\{\w+\}/g, ' ');
    for (const pattern of CODE) {
        rest = rest.replace(pattern, (piece) => {
            pieces.add(piece);
            return ' ';
        });
    }
    return { pieces, rest };
}

/** French has a space before : ; ? % and inside « »; there a line must not break. Code in backquotes stays. */
export const spaced = (text, code) => (code !== 'fr' ? text : text.split(/(`[^`]*`)/).map((part, i) => (
    i % 2 ? part : part.replace(/ (?=[:;?%»](?![\w/]))/g, '\u00a0').replace(/« /g, '«\u00a0'))).join(''));

const count = (text, pattern) => text.match(pattern) ?? [];
const same = (a, b) => a.length === b.length && [...a].sort().join('\0') === [...b].sort().join('\0');
const numbersOf = (text) => [...new Set((codeOf(text).rest.match(/\d+(?:[.,:\s\u00a0\u202f’]\d+)*/g) ?? []).map((n) => n.replace(/\D/g, '')))];

/** A text that has nothing to translate: names, addresses, code, places. */
export function hasWords(text, names) {
    const { rest } = codeOf(text);
    const words = names.reduce((left, name) => (left.includes(name) ? left.replace(wholeWord(name, 'gu'), ' ') : left), rest);
    return /\p{L}{2,}/u.test(words) || /\b[AIa]\b/.test(words);
}

/** The forms a language gives to counts of 0 to 200; "one, other" is what English has too. */
export function countForms(code) {
    const rules = new Intl.PluralRules(code);
    return [...new Set(Array.from({ length: 201 }, (_, n) => rules.select(n)))];
}

// A place whose value is a number, before the thing that is counted: "{n} sites".
const COUNTED = /\{(n|count|total|days|hours|minutes|seconds|months|weeks|limit|max|min|value|covered|tables|databases|domains|customers|sites|used|left|files|items|packages|messages|mailboxes)\}(?: (?!(?:is|was|has|does|this|its|unless|as|less)\b)\p{Ll}[\p{L}-]*){0,2}? (?!(?:is|was|has|does|this|its|unless|as|less)\b)\p{Ll}{2,}(?:s|ies)(?:\(s\))?(?!\p{L})|\(s\)/u;
export const countsThings = (english) => COUNTED.test(english);

// Where "root" is the top of a site or of a zone, not the account: it is translated.
const ROOT_PLACES = /\b(?:document|zone|domain) roots?\b|\broot of (?:the|a|this) (?:zone|domain)\b|@ for root\b/giu;

/** What is wrong with a translation; empty when nothing is. */
export function problemsOf({ en, tr }, translation, code, { names, forbidden }, accepted = false) {
    const found = [];
    if (!translation.trim()) return ['it is empty'];
    if (translation === en && tr !== en) return ['it is the English sentence; write = when it really stays the same'];
    const plain = translation.replace(FORMS, ' ');
    const places = [count(en, /\{\w+\}/g), count(plain, /\{\w+\}/g)];
    if (!same(...places)) found.push(`places differ: English has ${places[0].join(' ') || 'none'}, this has ${places[1].join(' ') || 'none'}`);
    const wanted = countForms(code);
    let forms = 0;
    for (const [whole, name, list] of translation.matchAll(FORMS)) {
        forms += 1;
        const given = list.split('|').map((form) => form.slice(0, Math.max(0, form.indexOf('='))));
        if (!en.includes(`{${name}}`)) found.push(`${whole}: English has no {${name}}`);
        const missing = wanted.filter((form) => !given.includes(form) && !given.includes('other'));
        if (missing.length) found.push(`${whole}: the form ${missing.join(', ')} is missing`);
        const unknown = given.filter((form) => !['zero', 'one', 'two', 'few', 'many', 'other'].includes(form));
        if (unknown.length) found.push(`${whole}: "${unknown.join(', ')}" is not the name of a form`);
    }
    if (/[{}]/.test(plain.replace(/\{\w+\}/g, '')) && !/[{}]/.test(en.replace(/\{\w+\}/g, ''))) found.push('a { or } stands alone');
    if (!accepted && !forms && wanted.length > 2 && countsThings(en)) found.push(`the count needs its forms (${wanted.join(', ')}), or ok in a third column`);
    const code1 = codeOf(en).pieces;
    const code2 = codeOf(translation).pieces;
    const lost = [...code1].filter((piece) => !code2.has(piece) && !translation.includes(piece));
    const added = [...code2].filter((piece) => !code1.has(piece) && !en.includes(piece));
    if (lost.length) found.push(`lost: ${lost.join(' ')}`);
    if (added.length) found.push(`added: ${added.join(' ')}`);
    const lostNames = names.filter((name) => wholeWord(name).test(codeOf(en).rest.replace(ROOT_PLACES, ' ')) && !translation.includes(name));
    if (lostNames.length) found.push(`names that stay as they are: ${lostNames.join(', ')}`);
    if (!accepted) {
        const [n1, n2] = [numbersOf(en), numbersOf(translation)];
        const lostNumbers = n1.filter((n) => !n2.includes(n));
        const addedNumbers = n2.filter((n) => !n1.includes(n));
        if (lostNumbers.length) found.push(`numbers lost: ${lostNumbers.join(' ')}`);
        if (addedNumbers.length) found.push(`numbers added: ${addedNumbers.join(' ')}`);
    }
    if (count(en, /\n/g).length !== count(translation, /\n/g).length) found.push(`line breaks: English has ${count(en, /\n/g).length}, this has ${count(translation, /\n/g).length}`);
    for (const mark of MARKS) if (!same(count(en, mark), count(translation, mark))) found.push(`marks differ: ${[...new Set([...count(en, mark), ...count(translation, mark)])].join(' ')}`);
    if (/…$/.test(en) && !/…$/.test(translation)) found.push('the … at the end is missing');
    if (/[!¡！]/.test(translation) && !en.includes('!')) found.push('an exclamation mark');
    // A link's target (guide:backups) is an address, not a word the reader sees.
    const { rest } = codeOf(translation.replace(/\]\([^)\s]+\)/g, ']'));
    for (const { word, instead } of forbidden[code] ?? []) if (wholeWord(word, 'iu').test(rest)) found.push(`"${word}" is not used; write ${instead}`);
    return found;
}

// ---------------------------------------------------------------------------
// What a language has already: the generated files

const FILES = ['shell', 'screens', 'routes', 'help'];

/** The translations of a language: Map of "file/catalogue/key" to { text, of }. The guide's are kept by fingerprint. */
export async function translated(code, at = root) {
    const found = new Map();
    const dir = join(at, 'web/src/i18n/more', code);
    const readBlock = (file, catalogue, body) => {
        for (const line of body.split('\n')) {
            const entry = /^\s+('(?:[^'\\]|\\.)*'): ('(?:[^'\\]|\\.)*'), \/\/ ([0-9a-f]{8})$/.exec(line);
            if (entry) found.set(`${file}/${catalogue}/${unquoted(entry[1])}`, { text: unquoted(entry[2]), of: entry[3] });
        }
    };
    const blocks = (source, indent) => source.split(new RegExp(`^ {${indent}}(\\w+): \\{$`, 'm')).slice(1);
    for (const file of FILES) {
        const path = join(dir, `${file}.ts`);
        if (!existsSync(path)) continue;
        if (file !== 'routes') readBlock(file, '', read(path));
        else {
            const parts = blocks(read(path), 4);
            for (let i = 0; i < parts.length; i += 2) readBlock(file, parts[i], parts[i + 1]);
        }
    }
    const offline = blocks(read(join(at, 'web/src/i18n/more/offline.ts')), 4);
    for (let i = 0; i < offline.length; i += 2) if (offline[i] === code) readBlock('offline', '', offline[i + 1]);
    const letters = join(at, `internal/languages/texts/${code}.json`);
    if (existsSync(letters)) for (const [key, [text, of]] of Object.entries(JSON.parse(read(letters)))) found.set(`server//${key}`, { text, of });
    const guide = join(at, 'docs/guide', code, 'lines.json');
    if (existsSync(guide)) for (const [of, text] of Object.entries(JSON.parse(read(guide)))) found.set(`guide/${of}`, { text, of });
    return found;
}

const unquoted = (literal) => literal.slice(1, -1).replace(/\\(.)/g, (_, c) => (c === 'n' ? '\n' : c === 'r' ? '\r' : c === 't' ? '\t' : c));

const addressOf = ({ file, catalogue, key, en }) => (file === 'guide' ? `guide/${fingerprint(en)}` : `${file}/${file === 'routes' ? catalogue : ''}/${key}`);

// Sentences that are asked once: the same English; a short one only when its
// Turkish is the same too, because "Open" is a button here and a state there.
const askedAs = ({ en, tr }) => (wordCount(en) <= 3 ? `${en}\t${tr}` : en);

/**
 * What a language has and lacks. `texts` is the translation of every sentence
 * that has one now; `asks` the sentences to be translated, each once;
 * `changed` those among them whose English changed after they were translated.
 */
export async function compare(code, sentences, at = root, extra = new Map()) {
    const { names } = glossary(at);
    const have = await translated(code, at);
    const memory = new Map(extra);
    for (const sentence of sentences) {
        const mine = have.get(addressOf(sentence));
        if (mine?.of === fingerprint(sentence.en) && !memory.has(askedAs(sentence))) memory.set(askedAs(sentence), mine.text);
    }
    const texts = new Map();
    const asks = new Map();
    const changed = [];
    const kept = new Map();
    for (const sentence of sentences) {
        const address = addressOf(sentence);
        const text = memory.get(askedAs(sentence)) ?? (hasWords(sentence.en, names) ? undefined : sentence.en);
        if (text !== undefined) texts.set(address, { text, of: fingerprint(sentence.en) });
        else {
            if (have.has(address)) {
                changed.push(sentence);
                // The old translation stays on the screen until the new one is here.
                kept.set(address, have.get(address));
            }
            if (!asks.has(askedAs(sentence))) asks.set(askedAs(sentence), sentence);
        }
    }
    return { texts, kept, asks: [...asks.values()], changed };
}

// ---------------------------------------------------------------------------
// Writing the generated files

const entries = (sentences, texts, indent) => sentences.flatMap((sentence) => {
    const entry = texts.get(addressOf(sentence));
    return entry ? [`${indent}${quoted(sentence.key)}: ${quoted(entry.text)}, // ${entry.of}\n`] : [];
}).join('');

async function writePanel(code, sentences, texts, at) {
    const dir = join(at, 'web/src/i18n/more', code);
    const of = (file) => sentences.filter((sentence) => sentence.file === file);
    for (const file of FILES) {
        const body = file !== 'routes' ? entries(of(file), texts, '    ')
            : [...new Set(of(file).map(({ catalogue }) => catalogue))].map((catalogue) => (
                `    ${catalogue}: {\n${entries(of(file).filter((s) => s.catalogue === catalogue), texts, '        ')}    },\n`)).join('');
        write(join(dir, `${file}.ts`), `${GENERATED}export const ${file}: Record<string, ${file === 'routes' ? 'Record<string, string>' : 'string'}> = {\n${body}};\n`);
    }
    const letters = of('server').flatMap((s) => (texts.has(addressOf(s)) ? [`  ${JSON.stringify(s.key)}: ${JSON.stringify([texts.get(addressOf(s)).text, texts.get(addressOf(s)).of])}`] : []));
    if (letters.length) write(join(at, `internal/languages/texts/${code}.json`), `{\n${letters.join(',\n')}\n}\n`);
    // The recovery page and the list of the files.
    const more = join(at, 'web/src/i18n/more');
    const offlinePath = join(more, 'offline.ts');
    const parts = read(offlinePath).split(/^ {4}(\w+): \{$/m);
    const offline = { };
    for (let i = 1; i < parts.length; i += 2) offline[parts[i]] = parts[i + 1].split('\n    },')[0].slice(1).split('\n').filter(Boolean).map((line) => `${line}\n`).join('');
    offline[code] = entries(of('offline'), texts, '        ');
    write(offlinePath, `${GENERATED}import type { Locale } from '../languages.ts';\n\nexport const moreOffline: Partial<Record<Locale, Record<string, string>>> = {\n${Object.keys(offline).sort().map((name) => `    ${name}: {\n${offline[name]}    },\n`).join('')}};\n`);
    const present = readdirSync(more).filter((name) => statSync(join(more, name)).isDirectory()).sort();
    const index = read(join(more, 'index.ts'));
    write(join(more, 'index.ts'), `${index.slice(0, index.indexOf('export const moreLanguages'))}export const moreLanguages: Partial<Record<Locale, MoreLanguage>> = {\n${present.map((name) => (
        `    ${name}: {\n${FILES.map((file) => `        ${file}: () => import('./${name}/${file}.ts'),\n`).join('')}    },\n`)).join('')}};\n`);
}

/** The guide is written when every line is there; after that a changed line stands in English until it is translated. */
function writeGuide(code, sentences, texts, complete, at) {
    const dir = join(at, 'docs/guide', code);
    const lines = Object.fromEntries(sentences.flatMap((s) => (texts.has(addressOf(s)) ? [[fingerprint(s.en), texts.get(addressOf(s)).text]] : [])).sort(([a], [b]) => (a < b ? -1 : 1)));
    write(join(dir, 'lines.json'), `${JSON.stringify(lines, null, 1)}\n`);
    const names = readdirSync(join(at, 'docs/guide/en')).filter((name) => name.endsWith('.md'));
    if (!complete && !existsSync(join(dir, names[0]))) return;
    for (const name of readdirSync(dir)) if (name.endsWith('.md') && !names.includes(name)) rmSync(join(dir, name));
    for (const name of names) {
        write(join(dir, name), guideLines(read(join(at, 'docs/guide/en', name)))
            .map(({ before, text, after }) => before + (text === null ? '' : lines[fingerprint(text)] ?? text) + after).join('\n'));
    }
}

async function writeAll(code, guide, sentences, extra, at) {
    const result = await compare(code, sentences, at, extra);
    const all = new Map([...result.kept, ...result.texts]);
    if (guide) writeGuide(code, sentences, result.texts, result.asks.length === 0, at);
    else await writePanel(code, sentences, all, at);
    return result;
}

const sentencesOf = async (guide, at) => (guide ? guideSentences(at) : panelSentences(at));

/** Writes the generated files of a language again from what they hold. */
export async function tidy(code, { at = root } = {}) {
    if (existsSync(join(at, 'web/src/i18n/more', code))) await writeAll(code, false, await panelSentences(at), new Map(), at);
    if (existsSync(join(at, 'docs/guide', code))) await writeAll(code, true, guideSentences(at), new Map(), at);
}

// ---------------------------------------------------------------------------
// Portions

const portionsFile = (work) => join(work, 'portions.json');
const readPortions = (work) => (existsSync(portionsFile(work)) ? JSON.parse(read(portionsFile(work))) : { next: 1, portion: 1, out: {} });

// Where a short text stands, from the screen that uses it: the word before its key.
const KINDS = [
    [/<h[1-6]\b/g, 'heading'], [/<th\b/g, 'column of a table'], [/<option\b/g, 'choice in a list'], [/<label\b|label=/g, 'name of a field'],
    [/<[Bb]utton\b|confirmLabel|onClick/g, 'button'], [/placeholder=/g, 'example inside a field'], [/title[=:]/g, 'title'], [/<StateLabel|StatusDot|state[=:]|status[=:]/g, 'state'], [/<Link\b|<a\b/g, 'link'],
];
const KEY_KINDS = [[/audit\.action\./, 'entry of the activity log, after the name of who did it'], [/title|heading/i, 'heading'], [/state|status/i, 'state'], [/button$|\.(save|open|add|remove|delete|cancel|confirm|start|stop)$/i, 'button'], [/\.tab/i, 'tab'], [/label|field/i, 'name of a field'], [/column|\.col/i, 'column of a table']];

function placeFinder(at) {
    const sources = [];
    const walk = (dir) => {
        for (const name of readdirSync(dir)) {
            const path = join(dir, name);
            if (statSync(path).isDirectory()) { if (name !== 'i18n' && name !== 'gen') walk(path); } else if (/\.tsx?$/.test(name)) sources.push(read(path));
        }
    };
    walk(join(at, 'web/src'));
    const places = new Map();
    for (const source of sources) {
        for (const match of source.matchAll(/'([\w-]+(?:\.[\w-]+)+)'/g)) {
            if (places.has(match[1])) continue;
            const before = source.slice(Math.max(0, match.index - 240), match.index);
            let best = null;
            for (const [pattern, kind] of KINDS) for (const hit of before.matchAll(pattern)) if (!best || hit.index > best.index) best = { index: hit.index, kind };
            places.set(match[1], best?.kind ?? null);
        }
    }
    return (key) => places.get(key) ?? KEY_KINDS.find(([pattern]) => pattern.test(key))?.[1] ?? null;
}

const area = ({ file, catalogue }) => ({ shell: 'sign-in, menu and frame', help: 'help of a component', offline: 'recovery page', server: 'said by the server: screens, pages and letters', guide: `guide, ${catalogue}` })[file] ?? catalogue;

/** Writes the portions of what is not translated and not out yet; returns their names and words. */
export async function out(code, { at = root, work, guide = false, words = 6000, again = false } = {}) {
    const state = readPortions(work);
    if (again) {
        for (const name of Object.keys(state.out)) rmSync(join(work, `${name}.tsv`), { force: true });
        state.out = {};
    }
    const sentences = await sentencesOf(guide, at);
    const { asks, texts } = await compare(code, sentences, at);
    const isOut = new Set(Object.values(state.out).flatMap((portion) => portion.lines.map(askedAs)));
    const forms = countForms(code);
    const kindOf = placeFinder(at);
    const screen = guide ? await namesOnScreen(code, at) : new Map();
    const made = [];
    let lines = [];
    let size = 0;
    const close = () => {
        if (!lines.length) return;
        const name = `${code}-${String(state.portion++).padStart(2, '0')}`;
        state.out[name] = { guide, lines };
        let last = '';
        const rows = lines.map((line) => {
            const here = area(line) === last ? '' : `# ${last = area(line)}\n`;
            const notes = [];
            if (line.file !== 'guide' && wordCount(line.en) <= 3) notes.push([kindOf(line.key), line.key].filter(Boolean).join(', '));
            if (forms.length > 2 && countsThings(line.en)) notes.push(`count: forms ${forms.join(', ')}`);
            const bold = [...new Set([...line.en.matchAll(/\*\*([^*]+)\*\*/g)].map((m) => m[1]))].filter((b) => screen.has(b));
            if (bold.length) notes.push(`on the screen: ${bold.map((b) => `${b} = ${[...screen.get(b)].join(' / ')}`).join(' | ')}`);
            return `${here}${line.n}\t${oneLine(line.en.trim())}\t${oneLine((line.tr ?? '').trim())}${notes.length ? `\t${notes.join('; ')}` : ''}\n`;
        });
        write(join(work, `${name}.tsv`), `# Portion ${name}. Columns: number, English, Turkish, note. Answer in ${name}.txt: number<TAB>translation, every number once.\n${rows.join('')}`);
        made.push({ name, words: size, lines: lines.length });
        lines = [];
        size = 0;
    };
    let last = '';
    for (const sentence of asks) {
        if (isOut.has(askedAs(sentence))) continue;
        if (size >= words || (size >= words * 0.8 && area(sentence) !== last)) close();
        last = area(sentence);
        lines.push({ n: state.next++, ...sentence });
        size += wordCount(sentence.en);
    }
    close();
    write(portionsFile(work), `${JSON.stringify(state)}\n`);
    return { made, waiting: Object.keys(state.out), done: texts.size };
}

// The names of buttons and pages as they stand on the translated screens.
async function namesOnScreen(code, at, extra) {
    const sentences = (await panelSentences(at)).filter(({ en }) => en.length < 60);
    const { texts } = await compare(code, sentences, at, extra);
    const names = new Map();
    for (const sentence of sentences) {
        const entry = texts.get(addressOf(sentence));
        if (entry) names.set(sentence.en, (names.get(sentence.en) ?? new Set()).add(entry.text));
    }
    return names;
}

/**
 * Reads and checks a file of translations. `find` gives the sentence a line's first
 * column names, or says what is wrong with it. `answers` is by askedAs.
 */
function readAnswers(code, path, find, words, screen) {
    const problems = [];
    const answers = new Map();
    read(path).replace(/^\ufeff/, '').split('\n').forEach((row, i) => {
        if (!row.trim() || row.startsWith('#') || row.startsWith('```')) return;
        const [first, text, mark] = row.split('\t');
        const name = first.trim();
        if (text === undefined) {
            problems.push(`line ${i + 1}: no number, tab and translation`);
            return;
        }
        const line = find(name);
        if (typeof line === 'string') problems.push(`line ${i + 1}: ${line}`);
        else if (answers.has(askedAs(line))) problems.push(`${name}: is there twice`);
        else {
            const edges = [/^\s*/.exec(line.en)[0], /\s*$/.exec(line.en)[0]];
            const stays = text.trim() === '=';
            const translation = stays ? line.en : edges[0] + spaced(severalLines(text.trim()), code) + edges[1];
            answers.set(askedAs(line), translation);
            const wrong = stays ? [] : problemsOf(line, translation, code, words, mark?.trim() === 'ok');
            if (line.file === 'guide') {
                for (const bold of new Set([...line.en.matchAll(/\*\*([^*]+)\*\*/g)].map((m) => m[1]))) {
                    const known = screen.get(bold);
                    if (known && ![...known].some((shown) => translation.includes(`**${shown}**`))) wrong.push(`**${bold}** is on the screen as ${[...known].join(' or ')}`);
                }
                if (count(line.en, /(?<!\\)\|/g).length !== count(translation, /(?<!\\)\|/g).length) wrong.push('the cells of the table differ');
            }
            for (const problem of wrong) problems.push(`${name}: ${problem}`);
        }
    });
    return { problems, answers };
}

/** Takes the answer to a portion in: { problems } when it is refused, { taken } when it is written. */
export async function take(code, path, { at = root, work } = {}) {
    const state = readPortions(work);
    const name = Object.keys(state.out).find((portion) => basename(path).startsWith(portion));
    if (!name) return { problems: [`${basename(path)}: no such portion is out; name the file after its portion (${Object.keys(state.out).join(', ') || 'none is out'})`] };
    const { guide, lines } = state.out[name];
    const byNumber = new Map(lines.map((line) => [String(line.n), line]));
    const { problems, answers } = readAnswers(code, path, (number) => byNumber.get(number) ?? `${number} is not in ${name}`,
        glossary(at), guide ? await namesOnScreen(code, at) : new Map());
    for (const line of lines) if (!answers.has(askedAs(line))) problems.push(`${line.n}: is missing`);
    if (problems.length) return { problems };
    const { asks } = await writeAll(code, guide, await sentencesOf(guide, at), answers, at);
    delete state.out[name];
    // The numbers stay known, for a later correction.
    state.taken = { ...state.taken, ...Object.fromEntries(lines.map((line) => [line.n, addressOf(line)])) };
    write(portionsFile(work), `${JSON.stringify(state)}\n`);
    rmSync(join(work, `${name}.tsv`), { force: true });
    return { taken: lines.length, left: asks.length, guide };
}

/** The answers to the portions as they were given, by number: they name the sentences of portions taken before numbers were kept. */
function givenAnswers(code, work) {
    const given = new Map();
    if (!existsSync(work)) return given;
    for (const name of readdirSync(work).filter((file) => new RegExp(`^${code}-\\d+\\.txt$`).test(file))) {
        for (const row of read(join(work, name)).replace(/^\ufeff/, '').split('\n')) {
            const [number, text] = row.split('\t');
            if (text !== undefined && /^\s*\d+\s*$/.test(number)) given.set(number.trim(), severalLines(text.trim()));
        }
    }
    return given;
}

/** Corrects sentences that were taken in: { problems } when the file is refused, { fixed, places, guide } when it is written. */
export async function fix(code, path, { at = root, work } = {}) {
    const state = readPortions(work);
    const taken = { ...state.taken };
    const have = await translated(code, at);
    const [panel, book] = [await panelSentences(at), guideSentences(at)];
    const sentences = [...panel, ...book];
    const nameOf = ({ file, catalogue, key }) => (file === 'guide' ? `${catalogue}:${Number(key) + 1}` : `${catalogue}/${key}`);
    const given = givenAnswers(code, work);
    const byNumber = (number) => {
        const portion = Object.keys(state.out).find((name) => state.out[name].lines.some(({ n }) => String(n) === number));
        if (portion) return `${number} is still out in ${portion}; answer that portion`;
        if (taken[number]) return sentences.filter((sentence) => addressOf(sentence) === taken[number]).slice(0, 1);
        if (!given.has(number)) return [];
        const found = sentences.filter((sentence) => have.get(addressOf(sentence))?.text.trim() === given.get(number));
        return [...new Map(found.map((sentence) => [askedAs(sentence), sentence])).values()];
    };
    const find = (name) => {
        const number = /^\d+$/.test(name);
        const found = number ? byNumber(name) : sentences.filter((sentence) => nameOf(sentence) === name || (sentence.file !== 'guide' && sentence.key === name));
        if (typeof found === 'string') return found;
        if (!found.length) return number ? `the sentence of ${name} is not found; give its key` : `there is no sentence ${name}`;
        if (found.length > 1) return `${name} is not one sentence; give one of ${found.slice(0, 5).map(nameOf).join(', ')}`;
        const [sentence] = found;
        if (have.get(addressOf(sentence))?.of !== fingerprint(sentence.en)) return `${name} is not translated, or its English changed; it comes with out`;
        if (number) taken[name] = addressOf(sentence);
        return sentence;
    };
    const words = glossary(at);
    let { problems, answers } = readAnswers(code, path, find, words, new Map());
    const places = sentences.filter((sentence) => answers.has(askedAs(sentence)) && have.has(addressOf(sentence)));
    const guide = places.some(({ file }) => file === 'guide');
    // A line of the guide names the buttons as the screens do once this file is in.
    if (guide) ({ problems, answers } = readAnswers(code, path, find, words, await namesOnScreen(code, at, answers)));
    if (!answers.size && !problems.length) problems.push(`${basename(path)}: has no line`);
    if (problems.length) return { problems };
    if (places.some(({ file }) => file !== 'guide')) await writeAll(code, false, panel, answers, at);
    if (guide) await writeAll(code, true, book, answers, at);
    write(portionsFile(work), `${JSON.stringify({ ...state, taken })}\n`);
    return { fixed: answers.size, places: places.length, guide };
}

/** The keys a language lacks or has from an older English sentence; a ready language has none. */
export async function gaps(code, { at = root, sentences } = {}) {
    const all = sentences ?? await panelSentences(at);
    const have = await translated(code, at);
    return all.filter((sentence) => have.get(addressOf(sentence))?.of !== fingerprint(sentence.en))
        .map((sentence) => `${addressOf(sentence)}${have.has(addressOf(sentence)) ? ' (its English changed)' : ''}`);
}

// ---------------------------------------------------------------------------
// One run at a time

/**
 * Runs `run` while no other run of this script writes. The languages share files
 * (more/index.ts, more/offline.ts) and two translators of one language share all of
 * them, so a run reads and writes behind a lock: a folder, which only one can make.
 * It is waited for up to `wait`; one older than `stale` was left by a run that broke off.
 */
export async function locked(folder, run, { wait = 120_000, stale = 600_000 } = {}) {
    const lock = join(folder, '.lock');
    mkdirSync(folder, { recursive: true });
    for (const until = Date.now() + wait; ;) {
        try {
            mkdirSync(lock);
            break;
        } catch (error) {
            // Windows says EPERM for a moment while the folder is being removed.
            if (!['EEXIST', 'EPERM'].includes(error.code)) throw error;
        }
        let since;
        try { since = statSync(lock).mtimeMs; } catch { /* let go in the meantime */ }
        if (since && Date.now() - since > stale) {
            // Renamed first: of two that find it stale, one gets it.
            const old = `${lock}-${process.pid}-${Date.now()}`;
            try { renameSync(lock, old); } catch { continue; }
            rmSync(old, { recursive: true, force: true });
            continue;
        }
        if (Date.now() > until) throw new Error(`Another run holds ${lock}. Nothing was written; run the command again.`);
        await new Promise((resolve) => setTimeout(resolve, 100 + Math.random() * 200));
    }
    try {
        return await run();
    } finally {
        rmSync(lock, { recursive: true, force: true, maxRetries: 5 });
    }
}

// ---------------------------------------------------------------------------

const wordsIn = (sentences) => sentences.reduce((sum, { en }) => sum + wordCount(en), 0);

async function main([command, code, ...rest]) {
    const option = (name) => (rest.includes(name) ? rest[rest.indexOf(name) + 1] : undefined);
    const guide = rest.includes('--guide');
    if (command === 'status' || command === 'tidy') {
        const [panel, book] = [await panelSentences(), guideSentences()];
        for (const { code: each, name, ready } of languages) {
            if (HAND_WRITTEN.includes(each)) continue;
            if (command === 'tidy') await tidy(each);
            const [left, chapters] = [await compare(each, panel), await compare(each, book)];
            console.log(`${each}  ${name}${ready ? ' (offered)' : ''}: ${left.asks.length} sentences, ${wordsIn(left.asks)} words to translate (${left.changed.length} changed in English); guide ${chapters.asks.length} lines, ${wordsIn(chapters.asks)} words`);
        }
        return 0;
    }
    if (!['out', 'in', 'fix'].includes(command) || !languages.some((language) => language.code === code) || HAND_WRITTEN.includes(code)) {
        console.error('Usage: node scripts/translations.mjs status | tidy | out <language> [--guide] [--words 6000] [--again] | in <language> <file> | fix <language> <file>');
        return 2;
    }
    const work = join(root, 'web/translate', code);
    if (command === 'out') {
        const { made, waiting } = await out(code, { work, guide, words: Number(option('--words') ?? 6000), again: rest.includes('--again') });
        for (const portion of made) console.log(`translate/${code}/${portion.name}.tsv: ${portion.lines} lines, ${portion.words} words`);
        console.log(`${made.length} new portions; ${waiting.length} are out.`);
        return 0;
    }
    const result = await (command === 'fix' ? fix : take)(code, rest[0], { work });
    if (result.problems) {
        for (const problem of result.problems) console.error(problem);
        console.error(`Refused: ${result.problems.length} problems. Nothing was written.`);
        return 1;
    }
    if (command === 'fix') console.log(`Corrected: ${result.fixed} sentences, in ${result.places} places.${result.guide ? ' Now run: npm run guide' : ''}`);
    else console.log(`Taken: ${result.taken} lines. ${result.left} sentences are still to be translated.${result.guide ? ' Now run: npm run guide' : ''}`);
    return 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
    const args = process.argv.slice(2);
    try {
        process.exitCode = await (args[0] === 'status' ? main(args) : locked(join(root, 'web/translate'), () => main(args)));
    } catch (error) {
        console.error(/^Another run holds/.test(error.message) ? error.message : error);
        process.exitCode = 1;
    }
}
