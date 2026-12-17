// 17 Dec 2026: a database import or restore whose load the site's own memory limit stopped
// (DB_IMPORT_SITE_MEMORY, BACKUP_RESTORE_SITE_MEMORY; cmd/panel/database_load_memory.go) is one plain
// sentence in English and Turkish, in D-024's order: the reason, what became of the database, who
// acts, the next action, how it goes on. A customer or reseller is told to ask the provider; the
// administrator (reason "admin") raises the limit. The words live in their own screen part, never
// on the boot path.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { apiErrorText } from '../src/lib/apiError.ts';
import { enDbLoadMemoryScreens as en } from '../src/i18n/screens/dbLoadMemory/en.ts';
import { trDbLoadMemoryScreens as tr } from '../src/i18n/screens/dbLoadMemory/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const translate = (catalog) => (key) => catalog[key] ?? key;

test('a load the site’s memory limit stopped is worded in both languages, in D-024’s order', () => {
    assert.deepEqual(Object.keys(tr).sort(), Object.keys(en).sort());
    const languages = [
        ['en', en, /memory limit/, /safety copy taken just before/, /Who acts: your provider/, /Who acts: you, the administrator/, /Next: /, / again/],
        ['tr', tr, /bellek sınırına/, /hemen önce alınan güvenlik kopyası/, /Kim işlem yapar: bu sitenin sınırlarını belirleyen sağlayıcınız/, /Kim işlem yapar: siz, yönetici/, /Sonraki adım: /, /yeniden/],
    ];
    for (const [lang, words, reason, safety, customer, admin, next, again] of languages) {
        for (const code of ['DB_IMPORT_SITE_MEMORY', 'BACKUP_RESTORE_SITE_MEMORY']) {
            for (const [key, who] of [[`err.${code}`, customer], [`err.${code}.admin`, admin]]) {
                const text = words[key];
                assert.ok(text, `${lang}: ${key} is missing`);
                for (const pattern of [reason, safety, who, next, again]) {
                    assert.match(text, pattern, `${lang}: ${key} lacks ${pattern}`);
                }
                assert.ok(text.search(reason) < text.search(safety), `${lang}: ${key}: the reason does not come first`);
                assert.ok(text.search(safety) < text.search(who), `${lang}: ${key}: what became of the database does not come before who acts`);
                assert.ok(text.search(who) < text.search(next), `${lang}: ${key}: who acts does not come before the next action`);
                for (const wrong of [/signal/, /killed/, /exit status/, /MariaDB/, /\{/]) {
                    assert.doesNotMatch(text, wrong, `${lang}: ${key} shows a technical line`);
                }
            }
        }
    }
    assert.match(en['err.DB_IMPORT_SITE_MEMORY'], /split the file into smaller statements/);
    assert.match(tr['err.DB_IMPORT_SITE_MEMORY'], /dosyayı daha küçük ifadelere bölün/);
    assert.match(en['err.DB_IMPORT_SITE_MEMORY.admin'], /raise the memory limit on the site’s page or in its plan/);
    assert.match(tr['err.DB_IMPORT_SITE_MEMORY.admin'], /sitenin sayfasında ya da paketinde bellek sınırını yükseltin/);
});

test('the screens’ coded refusal picks the customer’s or the administrator’s sentence', () => {
    for (const [words, lang] of [[en, 'en'], [tr, 'tr']]) {
        const t = translate(words);
        for (const code of ['DB_IMPORT_SITE_MEMORY', 'BACKUP_RESTORE_SITE_MEMORY']) {
            assert.equal(apiErrorText({ code, message: 'server words' }, t), words[`err.${code}`], `${lang}: ${code}`);
            assert.equal(apiErrorText({ code, reason: 'admin', message: 'server words' }, t), words[`err.${code}.admin`], `${lang}: ${code} admin`);
        }
    }
});

test('the words are a screen part of their own, off the boot path', () => {
    const parts = read('../src/i18n/screenParts.ts');
    assert.match(parts, /import\('\.\/screens\/dbLoadMemory\/en'\)/);
    assert.match(parts, /import\('\.\/screens\/dbLoadMemory\/tr'\)/);
    for (const shell of ['../src/i18n/en.ts', '../src/i18n/tr.ts']) {
        assert.doesNotMatch(read(shell), /SITE_MEMORY/, `${shell} carries the sentence`);
    }
    assert.match(read('../scripts/check-bundle-budget.mjs'), /dbLoadMemory: kib\(/);
});
