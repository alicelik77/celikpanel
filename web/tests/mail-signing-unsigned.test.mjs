// Bag 1 (16 Dec 2026): an OpenDKIM configuration the panel kept that does not
// have OpenDKIM listen where Postfix hands it mail is its own Problems now
// line. It says mail leaves unsigned, who acts and how it resumes, and never
// says the file was changed by hand or that mail may be signed for another
// customer's domain.
// Bag 1: Postfix'in postayı verdiği yerde dinlemeyen, korunan OpenDKIM dosyası
// kendi satırıdır; posta imzasız çıkar, kimin ne yapacağı söylenir.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enMailSigningUnsignedScreens } from '../src/i18n/screens/mailSigningUnsigned/en.ts';
import { trMailSigningUnsignedScreens } from '../src/i18n/screens/mailSigningUnsigned/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const placeholders = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

test('the unsigned kept file has its own title and words in both languages', () => {
    for (const key of ['pnow.mail_signing.conf_kept_unsigned', 'pnow.mail_signing.conf_kept_unsigned_title']) {
        const en = enMailSigningUnsignedScreens[key];
        const tr = trMailSigningUnsignedScreens[key];
        assert.ok(en && tr, `${key} has no words`);
        assert.notEqual(en, tr, `${key} is not translated`);
        assert.deepEqual(placeholders(tr), placeholders(en), `${key}: different values`);
    }
    const en = enMailSigningUnsignedScreens['pnow.mail_signing.conf_kept_unsigned'];
    const tr = trMailSigningUnsignedScreens['pnow.mail_signing.conf_kept_unsigned'];
    assert.match(en, /unsigned/);
    assert.match(en, /inet:8891@127\.0\.0\.1/);
    assert.match(en, /\{domain\}\.celikpanel-pending/);
    assert.match(en, /restarts OpenDKIM and then restarts the panel/);
    assert.doesNotMatch(en, /another customer|changed by hand|\blog\b/i);
    assert.match(tr, /imzasız/);
    assert.match(tr, /inet:8891@127\.0\.0\.1/);
    // Correction round (review S2): true also for a file that listens there
    // but has no tables to sign with.
    assert.match(en, /Postfix hands mail to OpenDKIM at inet:8891@127\.0\.0\.1/);
    assert.match(en, /or does not give it both a key table and a signing table to sign with/);
    assert.match(tr, /ya da ona imzalamak için hem anahtar tablosu hem imza tablosu vermiyor/);
    assert.doesNotMatch(tr, /başka bir müşteri|elle değiştir/i);
    assert.match(enMailSigningUnsignedScreens['pnow.mail_signing.conf_kept_unsigned_title'], /without a DKIM signature/);
});

test('the list shows the unsigned title and body for that state', () => {
    const source = read('../src/components/ProblemsNow.tsx');
    const states = /const MAIL_SIGNING_STATES = (\[[^\]]*\])/.exec(source)?.[1] ?? '[]';
    // eslint-disable-next-line no-new-func
    const list = new Function(`return ${states}`)();
    assert.ok(list.includes('conf_kept_unsigned'), 'the state is not one the list knows');
    const body = /export function problemBodyKey[\s\S]*?\n}\n/.exec(source)?.[0] ?? '';
    // eslint-disable-next-line no-new-func
    const problemBodyKey = new Function('MAIL_SIGNING_STATES', `return ${body.replace(/^export function problemBodyKey\(problem[^)]*\): TranslationKey/, 'function (problem)').replace(/ as TranslationKey/g, '')}`)(list);
    assert.equal(problemBodyKey({ kind: 'mail_signing', name: 'conf_kept_unsigned' }), 'pnow.mail_signing.conf_kept_unsigned');
    assert.equal(problemBodyKey({ kind: 'mail_signing', name: 'conf_kept' }), 'pnow.mail_signing.conf_kept');
    assert.match(source, /problem\.kind === 'mail_signing' && problem\.name === 'conf_kept_unsigned'\) return 'pnow\.mail_signing\.conf_kept_unsigned_title'/);
});
