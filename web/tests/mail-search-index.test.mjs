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
  for (const step of ['check', 'settings', 'package', 'mailboxes']) assert.ok(enMailConfig[`opstep.mailSearchOn.${step}`]);
  for (const step of ['check', 'stop', 'settings', 'mailboxes']) assert.ok(enMailConfig[`opstep.mailSearchOff.${step}`]);
});

test('while the mailboxes are prepared the sentence counts them, names the one being indexed and says searches work as before', () => {
  const running = view({ enabled: true, state: 'running', done: 12, current: 'info@example.test', server: { state: 'off', package_installed: true } });
  assert.deepEqual(lib.mailSearchWords(running, tr), {
    tone: 'info', mark: 'preparing',
    text: 'Hazırlanıyor: 12 / 40 posta kutusu; şu an: info@example.test. Hazır olana kadar aramalar eskisi gibi çalışır (iletileri okur); bütün kutular bitince arama kendiliğinden açılır. Bir şey yapmanız gerekmiyor.',
  });
  assert.equal(lib.mailSearchWords(running, en).text,
    'Being prepared: 12 / 40 mailboxes; now: info@example.test. Searches work as before (they read the messages) until it is ready; it switches on by itself when every mailbox is done. Nothing needs doing.');
});

test('each state says who acts and what comes next', () => {
  const on = { state: 'on', package_installed: true };
  const off = { state: 'off', package_installed: true };
  const cases = [
    [view(), 'off', /Turn on/],
    [view({ enabled: true, active: true, server: on }), 'on', /once a day.*try again a little later/],
    [view({ enabled: true, server: on }), 'wish-on', /Turn off, then Turn on/],
    [view({ enabled: true, active: true, state: 'running', done: 7, server: on }), 'looking', /7 \/ 40/],
    [view({ enabled: true, state: 'held', reason_code: 'MAIL_SEARCH_STOPPED', done: 5, server: off }), 'stopped', /5 \/ 40.*work as before.*Continue/],
    [view({ enabled: true, state: 'held', reason_code: 'MAIL_SEARCH_DISK_LOW', server: { ...off, free_bytes: 1.5 * 2 ** 30, free_known: true } }), 'disk',
      /nearly full \(1\.5 GB free.*switched off.*index files are kept.*Mail itself is not affected.*free space on that disk, then press Continue; it does not switch on by itself/],
    [view({ enabled: true, state: 'held', reason_code: 'MAIL_SEARCH_NOT_MANAGED', server: off }), 'not-managed', /Turn off, then Turn on/],
    [view({ enabled: true, state: 'held', done: 40, reason_code: 'MAIL_SEARCH_REFUSED', detail: 'unknown setting', server: off }), 'not-switched',
      /could not be switched on: unknown setting.*stay off and mail works as before.*Continue/],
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
  assert.match(lib.mailSearchCodeWords('MAIL_SEARCH_NO_PACKAGE', '', en), /"universe".*Turn on again/);
  assert.match(lib.mailSearchCodeWords('MAIL_SEARCH_DISK_LOW', '', en, '', '1.2'), /1\.2 GB free.*nothing was changed.*free space on that disk/);
  assert.match(lib.mailSearchCodeWords('MAIL_SEARCH_DISK_LOW', '', tr, '', '1.2'), /1\.2 GB boş.*yer açın/);
  assert.match(lib.mailSearchCodeWords('MAIL_SEARCH_STORE_STOPPED', 'x', tr), /çalışmıyor.*Sunucu yöneticisi/);
  // After the package install the mail store's own check failed: nothing
  // was put back, it may not be running, who acts and what to run.
  for (const [dict, words] of [
    [en, /may not be running.*not delivered to the mailboxes until it runs.*server administrator.*doveconf -n.*systemctl start dovecot.*Turn on again/],
    [tr, /çalışmıyor olabilir.*teslim edilmez.*Sunucu yöneticisi.*doveconf -n.*systemctl start dovecot.*Aç'a/],
  ]) {
    const said = lib.mailSearchCodeWords('MAIL_SEARCH_STORE_CHECK_FAILED', 'x', dict);
    assert.match(said, words);
    assert.doesNotMatch(said, /put back|geri kondu|works as before|eskisi gibi çalışıyor/);
  }
  // A mailbox that failed in the pass: other mailboxes are not affected; its
  // own user may fail while the mailbox is indexed; the daily look tries again.
  assert.match(enMailConfig['msearch.state.failed'], /Other mailboxes are not affected.*read the messages as before.*its own user while the mail server indexes.*trying again a little later works.*daily look tries them again/);
  assert.match(trMailConfig['msearch.state.failed'], /Öteki posta kutuları etkilenmez.*iletileri okur.*kendi kullanıcısına sonuç vermeyebilir.*yeniden denemek işe yarar.*günlük bakış onları yeniden dener/);
  assert.equal(lib.mailSearchGB(undefined), '—');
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
  assert.match(source, /\['check!', 'settings', 'package', 'mailboxes'\] : \['check!', 'stop', 'settings', 'mailboxes'\]/);
  // Stop and Continue read their answer and show a refusal in the part.
  assert.match(source, /const res = await fetch\(MAIL_SEARCH_URL, \{ method: 'POST'[^\n]*op \}\) \}\);\s*if \(!res\.ok\) \{\s*const error = await readApiError\(res\);\s*setHoldProblem/);
  assert.match(source, /<Line tone=\{holdProblem\.tone\} mark="hold"/);
  assert.match(source, /sendWithSteps\(report, flowSteps\(t, flow, steps\), t, flow,/);
  assert.match(source, /if \(!running\) return;\s*const timer = window\.setInterval\(\(\) => void retry\(\), 3000\);/);
  assert.equal(source.match(/refreshRemote\(MAIL_SEARCH_URL\)/g)?.length, 2);
  assert.match(read('../src/components/PostfixManagement.tsx'), /<MailServerOptions \/>\s*<MailSearchIndex \/>/);
});

test('the On confirmation says what changes for searches and that the mail server may restart', () => {
  assert.match(enMailConfig['msearch.confirmOn'], /off form, then installs.*restart the mail server.*disconnected for a moment.*searches work as before meanwhile.*middle of a word.*no longer found/);
  assert.match(trMailConfig['msearch.confirmOn'], /kapalı biçimiyle yazar, sonra.*yeniden başlatabilir.*bir an kopar.*eskisi gibi çalışır.*ortasından bir parça.*artık bulunmaz/);
  for (const words of [enMailConfig, trMailConfig]) {
    for (const [key, text] of Object.entries(words)) {
      if (key.startsWith('msearch.')) assert.doesNotMatch(text, /only slowly|yalnız yavaş|as it arrives|geldiğinde/, key);
    }
  }
  assert.match(enMailConfig['msearch.desc'], /a fifth.*several times.*not counted in a mailbox's size limit.*2 GB left.*switches the search off and keeps the index files/);
});

test('the setup step of a new mail server has its progress words', () => {
  assert.match(read('../src/lib/componentOperationGuidance.ts'), /'search-index': 'services\.operation\.phase\.configuring'/);
});
