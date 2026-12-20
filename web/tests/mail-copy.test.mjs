// Copying mail from another server (20 Dec 2026): every reason the server can
// give has its own words in both languages, the word is always "copy", and no
// password reaches browser storage.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const contracts = read('../../internal/transport/mail_copy_contracts.go');
const en = read('../src/i18n/mailCopy/en.ts');
const tr = read('../src/i18n/mailCopy/tr.ts');
const screen = read('../src/components/MailCopy.tsx');

const keysOf = (text) => new Set([...text.matchAll(/'(mcopy\.[A-Za-z0-9_.]+)':/g)].map((m) => m[1]));

test('every reason code of the copy has words in English and Turkish', () => {
  const codes = [...contracts.matchAll(/MailCopyCode\w+\s*=\s*"([A-Z_]+)"/g)].map((m) => m[1]);
  assert.ok(codes.length >= 20, 'the reason codes were not found');
  for (const code of [...codes, 'AGENT_UNREACHABLE']) {
    assert.ok(keysOf(en).has(`mcopy.code.${code}`), `English has no words for ${code}`);
    assert.ok(keysOf(tr).has(`mcopy.code.${code}`), `Turkish has no words for ${code}`);
  }
  assert.deepEqual([...keysOf(tr)].sort(), [...keysOf(en)].sort());
});

test('the texts say copy, never move or bring', () => {
  const values = (text) => [...text.matchAll(/'mcopy\.[^']+':\s*'((?:[^'\\]|\\.)*)'/g)].map((m) => m[1]);
  for (const value of values(en)) {
    assert.doesNotMatch(value, /\b(move|moving|moved|migrat\w*|transfer\w*|bring\w*|import\w*)\b/i, value);
  }
  for (const value of values(tr)) {
    assert.doesNotMatch(value, /(taşı|aktar|getir)/i, value);
  }
  assert.match(en, /'mcopy\.open': 'Copy mail from another server…'/);
  assert.match(tr, /'mcopy\.open': 'Postayı başka sunucudan kopyala…'/);
  assert.match(en, /'mcopy\.again': 'Copy again'/);
  assert.match(tr, /'mcopy\.again': 'Yeniden kopyala'/);
});

test('the window keeps no password in browser storage and asks no browser dialog', () => {
  assert.doesNotMatch(screen, /localStorage|sessionStorage|indexedDB|document\.cookie/);
  assert.doesNotMatch(screen, /window\.(confirm|alert|prompt)\(|\bconfirm\(|\balert\(/);
});
