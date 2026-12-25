import assert from 'node:assert/strict';
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, renameSync, rmSync, utimesSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import test, { after } from 'node:test';
import { compare, countForms, fix, gaps, glossary, guideSentences, locked, out, panelSentences, problemsOf, spaced, take, tidy } from '../scripts/translations.mjs';
import { guideLocales, readGuide } from '../scripts/build-guide.mjs';

// The translators' script, the whole way round: an invented language ("qx": every
// sentence with "» " before it) is given out, answered and taken in, in a copy of
// the sources; then every sentence of the panel and the guide is there.
const root = fileURLToPath(new URL('../../', import.meta.url));
const at = mkdtempSync(join(tmpdir(), 'celikpanel-translations-'));
const work = join(at, 'web/translate/qx');
after(() => rmSync(at, { recursive: true, force: true }));
for (const path of ['web/src', 'docs/guide', 'docs/languages', 'internal/languages/texts']) cpSync(join(root, path), join(at, path), { recursive: true });

const file = (name) => join(work, name);
const rows = (name) => readFileSync(file(`${name}.tsv`), 'utf8').split('\n').filter((row) => /^\d/.test(row)).map((row) => row.split('\t'));
// A guide line names buttons as the translated screens do; the note says how.
const named = (en, note = '') => (note.split('on the screen: ')[1] ?? '').split(' | ').filter(Boolean).map((pair) => pair.split(' = '))
    .reduce((line, [shown, own]) => line.replaceAll(`**${shown}**`, `**${own.split(' / ')[0]}**`), en);
const answer = (name, change = (row) => row) => {
    writeFileSync(file(`${name}.txt`), change(rows(name).map(([n, en, , note]) => `${n}\t» ${named(en, note)}`)).join('\r\n'));
    return take('qx', file(`${name}.txt`), { at, work });
};

test('the panel and the guide go out and come back, every sentence', async () => {
    const sentences = await panelSentences(at);
    const { made } = await out('qx', { at, work });
    assert.ok(made.length > 25, `${made.length} portions`);
    for (const { name, words } of made.slice(0, -1)) assert.ok(words >= 4800 && words < 6400, `${name}: ${words} words`);
    // Nothing is asked twice, and asking again asks nothing while the portions are out.
    const asked = made.flatMap(({ name }) => rows(name).map(([, en, tr]) => `${en}\t${tr}`));
    assert.equal(new Set(asked).size, asked.length);
    assert.equal((await out('qx', { at, work })).made.length, 0);

    // A portion with a hole is refused whole, and the hole is named.
    const [first] = made;
    const hole = await answer(first.name, (list) => list.slice(1));
    assert.deepEqual(hole.problems, ['1: is missing']);
    const twice = await answer(first.name, (list) => [...list, list[4], '999999\t» x', 'no tab here']);
    assert.equal(twice.problems.length, 3, twice.problems.join('\n'));
    assert.equal((await gaps('qx', { at, sentences })).length, sentences.length, 'a refused portion writes nothing');

    for (const { name, lines } of made) assert.equal((await answer(name)).taken, lines, name);
    assert.deepEqual(await gaps('qx', { at, sentences }), []);

    // The files are what the provider loads, and hold every key.
    const { moreLanguages } = await import(pathToFileURL(join(at, 'web/src/i18n/more/index.ts')).href);
    const [{ shell }, { screens }, { routes }, { help }] = await Promise.all(Object.values(moreLanguages.qx).map((load) => load()));
    const { moreOffline } = await import(pathToFileURL(join(at, 'web/src/i18n/more/offline.ts')).href);
    const letters = JSON.parse(readFileSync(join(at, 'internal/languages/texts/qx.json'), 'utf8'));
    let translated = 0;
    for (const { file: kind, catalogue, key, en } of sentences) {
        const text = { shell, screens, help, offline: moreOffline.qx }[kind]?.[key] ?? (kind === 'routes' ? routes[catalogue][key] : letters[key][0]);
        if (text !== en) {
            assert.equal(text.trim(), `» ${en.trim()}`, key);
            translated += 1;
        }
    }
    assert.ok(translated > sentences.length * 0.98, `${translated} of ${sentences.length}`);

    // The guide goes the same way, and passes the guide's own check.
    const guide = await out('qx', { at, work, guide: true });
    for (const { name, lines } of guide.made) {
        const result = await answer(name);
        assert.equal(result.taken, lines, result.problems?.join('\n'));
    }
    assert.match(readFileSync(join(at, 'docs/guide/qx/02-reading-states.md'), 'utf8'), /\*\*» Retry\*\*/);
    assert.equal((await compare('qx', guideSentences(at), at)).asks.length, 0);
    // A sentence that was taken in is corrected by its number or its key, with the same checks.
    const correct = async (...list) => {
        writeFileSync(file('corrections.txt'), list.join('\r\n'));
        return fix('qx', file('corrections.txt'), { at, work });
    };
    const screensNow = () => readFileSync(join(at, 'web/src/i18n/more/qx/shell.ts'), 'utf8');
    const chapter = () => readFileSync(join(at, 'docs/guide/qx/02-reading-states.md'), 'utf8');
    const before = [screensNow(), chapter()];
    const portions = () => JSON.parse(readFileSync(file('portions.json'), 'utf8'));
    const numberOf = (address) => Object.keys(portions().taken).find((n) => portions().taken[n] === address);
    const retry = sentences.find(({ key }) => key === 'common.retry');
    const line = guideSentences(at).find(({ catalogue, en }) => catalogue === '02-reading-states.md' && en.includes('**Retry**'));
    const place = `${line.catalogue}:${Number(line.key) + 1}`;
    const refused = await correct('lang.label\t»» Language', 'no.such.key\tx', '999999\tx', 'lang.label\tx', `${place}\t»» ${line.en}`, 'only words');
    assert.equal(refused.problems.length, 5, refused.problems.join('\n'));
    for (const [i, said] of [/no sentence no\.such\.key/, /999999 is not found; give its key/, /lang\.label: is there twice/, /\*\*Retry\*\* is on the screen as » Retry/, /no number, tab/].entries()) assert.match(refused.problems[i], said);
    assert.deepEqual([screensNow(), chapter()], before, 'a refused file writes nothing');
    // Numbers are kept when a portion is taken; without them the answer as it was given names the sentence.
    const label = numberOf('shell//lang.label');
    assert.equal((await correct(`${label}\t»» Language`)).fixed, 1);
    assert.match(screensNow(), /'lang\.label': '»» Language'/);
    writeFileSync(file('portions.json'), JSON.stringify({ ...portions(), taken: undefined }));
    assert.match((await correct(`${label}\t» Language`)).problems[0], /give its key/, 'its text is no longer the answer that was given');
    const long = sentences.find(({ file: kind, en }) => kind === 'shell' && en.length > 80 && !/[{*\n]/.test(en));
    const given = made.map(({ name }) => readFileSync(file(`${name}.txt`), 'utf8').split('\r\n').find((row) => row.split('\t')[1] === `» ${long.en}`)).find(Boolean).split('\t')[0];
    assert.equal((await correct(`${given}\t»» ${long.en}`)).fixed, 1);
    assert.equal(numberOf(`shell//${long.key}`), given);
    // A button's new name and the guide's line that quotes it go in together.
    const both = await correct(`${retry.catalogue}/common.retry\t»» Retry`, `${place}\t${`» ${line.en}`.replaceAll('**Retry**', '**»» Retry**')}`, 'lang.label\t» Language');
    assert.deepEqual([both.problems, both.fixed, both.guide], [undefined, 3, true]);
    assert.match(chapter(), /\*\*»» Retry\*\*/);
    assert.deepEqual(await gaps('qx', { at, sentences }), []);

    // (The check asks the list of languages, so the invented one takes the place of French, which has no guide yet.)
    renameSync(join(at, 'docs/guide/qx'), join(at, 'docs/guide/fr'));
    assert.deepEqual(guideLocales(join(at, 'docs/guide')), ['en', 'tr', 'es', 'de', 'fr']);
    assert.deepEqual(readGuide(join(at, 'docs/guide')).errors, []);

    // A sentence whose English changes is asked again; the old translation stays until then.
    const shellPath = join(at, 'web/src/i18n/en.ts');
    const source = readFileSync(shellPath, 'utf8');
    assert.match(source, /'lang\.label': 'Language',/);
    writeFileSync(shellPath, source.replace("'lang.label': 'Language',", "'lang.label': 'The language of this page',"));
    utimesSync(shellPath, new Date(), new Date(Date.now() + 5000));
    assert.deepEqual(await gaps('qx', { at }), ['shell//lang.label (its English changed)']);
    await tidy('qx', { at });
    assert.match(readFileSync(join(at, 'web/src/i18n/more/qx/shell.ts'), 'utf8'), /'lang\.label': '» Language'/);
    writeFileSync(file('corrections.txt'), 'lang.label\t» x');
    assert.match((await fix('qx', file('corrections.txt'), { at, work })).problems[0], /its English changed; it comes with out/);
    const again = await out('qx', { at, work });
    assert.deepEqual(again.made.map(({ lines }) => lines), [1]);
    assert.equal((await answer(again.made[0].name)).left, 0);
    assert.deepEqual(await gaps('qx', { at }), []);
});

test('a wrong translation is refused, and told why', () => {
    const words = glossary();
    const said = (en, translation, code = 'es', accepted = false) => problemsOf({ en, tr: '' }, translation, code, words, accepted).join('; ');
    assert.equal(said('Delete {name} in 5 minutes?', '¿Eliminar {name} en 5 minutos?'), '');
    for (const [en, translation, problem] of [
        ['Save the changes', '', /empty/],
        ['Save the changes', 'Save the changes', /English sentence/],
        ['Delete {name}?', '¿Eliminar?', /places differ/],
        ['Delete {name}?', '¿Eliminar {nombre}?', /places differ/],
        ['Open `php.ini` now', 'Abra el archivo ahora', /lost: `php\.ini`/],
        ['Read /etc/hosts first', 'Lea antes el archivo', /lost: \/etc\/hosts/],
        ['Wait 5 minutes', 'Espere 15 minutos', /numbers lost: 5; numbers added: 15/],
        ['One\nTwo', 'Uno, dos', /line breaks/],
        ['Restart Postfix', 'Reiniciar el correo', /names that stay as they are: Postfix/],
        ['Open the file', 'Abra el fichero', /"fichero" is not used; write archivo/],
        ['It works.', '¡Funciona!', /exclamation/],
        ['Saving…', 'Guardando', /the … at the end/],
        ['Press **Save**', 'Pulse Guardar', /marks differ/],
    ]) assert.match(said(en, translation), problem);
    assert.equal(said('Up to 1,234 files of 1.5 GB', 'Hasta 1.234 archivos de 1,5 GB'), '', 'a number may be written the language’s way');
    assert.equal(said('Two of 5 sites', 'Dos de cinco sitios', 'es', true), '', 'ok accepts a number written as a word');
    // The root of a site or a zone is not the account.
    assert.equal(said('{size}/mo', '{size}/mes'), '', 'a size and a word, not a path');
    assert.equal(said('Document root', 'Carpeta pública'), '');
    assert.equal(said('@ for root', '@ para el dominio mismo'), '');
    assert.match(said('The document root is not owned by root', 'La carpeta pública no pertenece al administrador'), /names that stay as they are: root/);
    assert.match(said('Your password', 'dein Passwort', 'de'), /"dein"/);
});

test('a count is asked for its forms where the language has more than two', () => {
    const words = glossary();
    const said = (translation, code, accepted) => problemsOf({ en: '{n} files were copied.', tr: '' }, translation, code, words, accepted).join('; ');
    assert.deepEqual(countForms('ru').sort(), ['few', 'many', 'one']);
    assert.deepEqual(countForms('es').sort(), ['one', 'other']);
    assert.match(said('Скопировано файлов: {n}.', 'ru'), /needs its forms \(one, few, many|needs its forms/);
    assert.equal(said('Скопировано файлов: {n}.', 'ru', true), '');
    assert.equal(said('Скопировано {n} {n|one=файл|few=файла|many=файлов}.', 'ru'), '');
    assert.match(said('Скопировано {n} {n|one=файл|few=файла}.', 'ru'), /the form many is missing/);
    assert.match(said('Скопировано {n} {x|one=файл|few=файла|many=файлов}.', 'ru'), /English has no \{x\}/);
    assert.equal(said('Se copiaron {n} archivos.', 'es'), '');
});

test('a right Chinese, Russian or French answer is not refused', () => {
    const words = { names: glossary().names, forbidden: { zh: [{ word: '网域', instead: '域名' }], ru: [{ word: 'пожалуйста', instead: '(leave it out)' }] } };
    const said = (en, translation, code) => problemsOf({ en, tr: '' }, translation, code, words).join('; ');
    // No spaces, full-width punctuation, no forms of counts.
    for (const [en, translation] of [
        ['{n} files were copied to /var/backups in 5 minutes.', '5分钟内已将{n}个文件复制到/var/backups。'],
        ['Open https://example.test/panel, then sign in to example.test.', '打开https://example.test/panel，然后登录example.test。'],
        ['See https://example.test/a. It lists PHP 8.3, 8.4.', '请参阅https://example.test/a。其中列出PHP 8.3、8.4。'],
        ['Mail and DNS (port 1924): {name}', '邮件/DNS（端口1924）：{name}'],
        ['Write to user@example.test: is `php.ini` readable?', '写信到user@example.test：`php.ini`是否可读？'],
        ['Read /etc/php/8.3 first', '请先阅读位于/etc/php/8.3的文件'],
        ['Saving…', '正在保存…'],
        ['{size}/mo', '{size}/月'],
    ]) assert.equal(said(en, translation, 'zh'), '', translation);
    assert.equal(said('Mail and DNS', 'Почта/DNS', 'ru'), '');
    assert.equal(said('1,234 of 1.5 GB', '1\u202f234 из 1,5 ГБ', 'ru'), '');
    // What is wrong is still refused.
    assert.match(said('Open the domain', '打开此网域页面', 'zh'), /"网域" is not used; write 域名/);
    assert.match(said('Wait 5 minutes', '等待15分钟', 'zh'), /numbers lost: 5; numbers added: 15/);
    assert.match(said('It works.', '可以使用！', 'zh'), /exclamation/);
    assert.match(said('Read /etc/hosts', '阅读文件', 'zh'), /lost: \/etc\/hosts/);
    assert.match(said('Open the file', '打开/etc/hosts', 'zh'), /added: \/etc\/hosts/);
    assert.match(said('Restart Postfix', '重启邮件', 'zh'), /Postfix/);
    assert.match(said('Try again', 'Пожалуйста, повторите', 'ru'), /is not used/);
    assert.equal(spaced('Nom : « a » ? `x : y` à 10:30, 5 %', 'fr'), 'Nom\u00a0: «\u00a0a\u00a0»\u00a0? `x : y` à 10:30, 5\u00a0%');
    assert.equal(spaced('a : b', 'es'), 'a : b');
});

test('runs that write go one after the other', async () => {
    const folder = join(at, 'lock');
    const lock = join(folder, '.lock');
    const steps = [];
    const run = (name) => locked(folder, async () => {
        steps.push(name);
        await new Promise((resolve) => setTimeout(resolve, 30));
        steps.push(name);
    });
    await Promise.all(['a', 'b', 'c', 'd'].map(run));
    for (let i = 0; i < 8; i += 2) assert.equal(steps[i], steps[i + 1], steps.join(' '));
    assert.equal(steps.length, 8);
    // It is let go after an error too.
    await assert.rejects(locked(folder, () => { throw new Error('broken off'); }), /broken off/);
    assert.equal(existsSync(lock), false);
    // A held one is waited for and then said; one that was left behind is taken away.
    mkdirSync(lock);
    await assert.rejects(locked(folder, () => assert.fail('must not run'), { wait: 50 }), /Another run holds/);
    assert.equal(existsSync(lock), true);
    utimesSync(lock, new Date(), new Date(Date.now() - 660_000));
    assert.equal(await locked(folder, () => 'done'), 'done');
    assert.equal(existsSync(lock), false);
});
