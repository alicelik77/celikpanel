// Search inside messages (21 Dec 2026): the words exist in both languages,
// one sentence says the state with who acts and what next, turning off asks
// first in the panel's own window, both presses run with the server's steps,
// and the progress reads again by itself only while the pass runs.
//
// İleti içinde arama: iki dilde metin, tek durum cümlesi, kapatma önce
// panelin penceresinde sorulur, ilerleme yalnız geçiş sürerken okunur.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileSource } from './fixtures/shared-layer.mjs';
import { enMailConfig } from '../src/i18n/mailConfig/en.ts';
import { trMailConfig } from '../src/i18n/mailConfig/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const lib = await import(compileSource('lib/mailSearch.ts', (specifier) => {
  throw new Error(`lib/mailSearch.ts imports ${specifier}`);
}));

const say = (words) => (key, values = {}) => {
  let text = words[key];
  assert.ok(text, `no words for ${key}`);
  for (const [name, value] of Object.entries(values)) text = text.split(`{${name}}`).join(String(value));
  assert.doesNotMatch(text, /\{\w+\}/, `${key} kept a value unfilled`);
  return text;
};
const en = say(enMailConfig);
const tr = say(trMailConfig);

const view = (patch = {}) => ({
  enabled: false, mode: 'index', state: 'idle', done: 0, total: 40, failed: 0, apply: {},
  server: { state: 'off', package_installed: false, store: 'Dovecot 2.4.1' }, ...patch,
});

test('every search word exists in English and Turkish with the same values', () => {
  const keys = Object.keys(enMailConfig).filter((key) => key.startsWith('msearch.') || key.startsWith('opstep.mailSearch'));
  assert.ok(keys.length >= 50);
  for (const key of keys) assert.ok(trMailConfig[key] && trMailConfig[key] !== enMailConfig[key], `${key} is not translated`);
  for (const step of ['check', 'package', 'settings', 'mailboxes']) assert.ok(enMailConfig[`opstep.mailSearchOn.${step}`]);
  for (const step of ['check', 'stop', 'settings', 'mailboxes']) assert.ok(enMailConfig[`opstep.mailSearchOff.${step}`]);
});

test('the progress sentence counts mailboxes and names the one being indexed', () => {
  const running = view({ enabled: true, state: 'running', done: 12, current: 'info@example.test', server: { state: 'on', package_installed: true } });
  assert.deepEqual(lib.mailSearchWords(running, tr), {
    tone: 'ok', mark: 'indexing',
    text: 'İleti içinde arama açık. Mevcut posta dizine ekleniyor: 12 / 40 posta kutusu; şu an: info@example.test.',
  });
  assert.equal(lib.mailSearchWords(running, en).text,
    'Search inside messages is on. Existing mail is being indexed: 12 / 40 mailboxes; now: info@example.test.');
});

test('each state says who acts and what comes next', () => {
  const on = { state: 'on', package_installed: true };
  const cases = [
    [view(), 'off', /Turn on/],
    [view({ enabled: true, server: on }), 'on', /once a day/],
    [view({ enabled: true, state: 'held', reason_code: 'MAIL_SEARCH_STOPPED', done: 5, server: on }), 'stopped', /5 \/ 40.*Continue/],
    [view({ enabled: true, state: 'held', reason_code: 'MAIL_SEARCH_DISK_LOW', server: on }), 'disk', /Free space on the disk, then press Continue/],
    [view({ enabled: true, state: 'held', reason_code: 'MAIL_SEARCH_NOT_ON', server: on }), 'not-on', /Turn off, then on again/],
    [view({ mode: 'remove', state: 'running', done: 3 }), 'removing', /No message is touched/],
    [view({ server: { state: 'edited', detail: 'move it aside', package_installed: true } }), 'edited', /keeps it and changes nothing\. move it aside/],
    [view({ server: { state: 'unsupported', code: 'MAIL_SEARCH_NO_PACKAGE', package_installed: false } }), 'unsupported', /no package/],
    [view({ server: { state: 'unsupported', code: 'MAIL_SEARCH_OLD_MAIL_STORE', store: 'Dovecot 2.3.21', package_installed: false } }), 'unsupported', /\(Dovecot 2\.3\.21\)/],
    [view({ server: { state: 'outside', detail: 'package file', package_installed: true } }), 'outside', /package file/],
    [view({ server: undefined, server_unknown: 'x' }), 'unknown', /reads them again by itself/],
  ];
  for (const [value, mark, text] of cases) {
    const said = lib.mailSearchWords(value, en);
    assert.equal(said.mark, mark, JSON.stringify(value));
    assert.match(said.text, text);
    assert.equal(lib.mailSearchWords(value, tr).mark, mark);
  }
  assert.match(lib.mailSearchCodeWords('MAIL_SEARCH_UPDATE_FIRST', '', en), /pending updates first/);
  assert.match(lib.mailSearchCodeWords('MAIL_SEARCH_UPDATE_FIRST', '', tr), /bekleyen güncellemelerini/);
  assert.equal(lib.mailSearchCodeWords('SOMETHING_ELSE', '', en), null);
});

test('the decoder fails closed', () => {
  for (const bad of [null, {}, { enabled: true, done: 0, total: 0, state: 'paused', apply: {} }, { enabled: 'yes', done: 0, total: 0, state: 'idle', apply: {} }]) {
    assert.throws(() => lib.decodeMailSearchView(bad));
  }
  assert.equal(lib.decodeMailSearchView(view()).total, 40);
});

test('turning off asks first, both presses show the server steps, the progress reads by itself only while running', () => {
  const source = read('../src/components/MailSearchIndex.tsx');
  assert.doesNotMatch(source, /window\.(confirm|alert)|\balert\(/);
  assert.match(source, /await confirmAction\(\{/);
  assert.match(source, /tone: on \? 'default' : 'danger'/);
  assert.match(source, /\['check!', 'package', 'settings', 'mailboxes'\] : \['check!', 'stop', 'settings', 'mailboxes'\]/);
  assert.match(source, /sendWithSteps\(report, flowSteps\(t, flow, steps\), t, flow,/);
  assert.match(source, /if \(!running\) return;\s*const timer = window\.setInterval\(\(\) => void retry\(\), 3000\);/);
  assert.equal(source.match(/refreshRemote\(MAIL_SEARCH_URL\)/g)?.length, 2);
  assert.match(read('../src/components/PostfixManagement.tsx'), /<MailServerOptions \/>\s*<MailSearchIndex \/>/);
});

test('the setup step of a new mail server has its progress words', () => {
  assert.match(read('../src/lib/componentOperationGuidance.ts'), /'search-index': 'services\.operation\.phase\.configuring'/);
});
