// The sentences the server sends in every language the panel offers, and the
// language of the person's letters (24 December 2026): a screen shows the
// reader's language, else English; a panel of the release before sends English
// and Turkish; the language is saved quietly and only when it differs.
//
// Sunucunun cümleleri okurun dilinde, yoksa İngilizce gösterilir; dil yalnız
// farklıysa sessizce kaydedilir.
import assert from 'node:assert/strict';
import test from 'node:test';
import { compileSource, remoteURL, serverWordsURL } from './fixtures/shared-layer.mjs';

const words = await import(serverWordsURL());
const none = (path) => (specifier) => { throw new Error(`${path} imports ${specifier}`); };
const usageURL = compileSource('lib/usage.ts', none('lib/usage.ts'));
const notifications = await import(compileSource('lib/notifications.ts', (specifier) => (specifier.endsWith('/usage') ? usageURL : none('lib/notifications.ts')(specifier))));
const catalog = await import(compileSource('lib/appCatalog.ts', none('lib/appCatalog.ts')));
const account = await import(compileSource('lib/accountLanguage.ts', (specifier) => (specifier.endsWith('/remote') ? remoteURL : specifier.endsWith('/languages.ts') ? new URL('../src/i18n/languages.ts', import.meta.url).href : none('lib/accountLanguage.ts')(specifier))));

test('a sentence is in the reader’s language, else in English', () => {
  const said = words.decodeServerWords({ en: 'Off', tr: 'Kapalı', es: 'Apagado', de: '', fr: 7 });
  assert.deepEqual(['en', 'tr', 'es', 'de', 'fr', undefined].map((locale) => words.wordsIn(said, locale)), ['Off', 'Kapalı', 'Apagado', 'Off', 'Off', 'Off']);
  for (const raw of [null, 'x', [], {}, { tr: 'Kapalı' }, { en: 'Off' }, { en: '', tr: 'Kapalı' }]) assert.equal(words.decodeServerWords(raw), null);
});

test('a notice has its title and text in every language the server sent', () => {
  const read = (sent) => notifications.decodeNotifications({ items: [{ source: 'account', id: 1, kind: 'k', words: sent }] }).items[0]?.words;
  const further = read({ title_en: 'T', text_en: 't', title_tr: 'B', text_tr: 'b', title_es: 'E', text_es: 'e' });
  assert.equal(words.wordsIn(further.title, 'es') + words.wordsIn(further.text, 'es'), 'Ee');
  const before = read({ title_en: 'T', text_en: 't', title_tr: 'B', text_tr: 'b' });
  assert.equal(words.wordsIn(before.title, 'es') + words.wordsIn(before.text, 'tr'), 'Tb');
  assert.equal(read({ title_tr: 'B', text_tr: 'b' }), undefined);
});

test('an application says itself in a further language, else in English', () => {
  const app = catalog.decodeCatalog({ apps: [{ id: 'a', name: 'A', description: 'E', risk: 'r', tr: { description: 'T' }, texts: { es: { description: 'S' } } }] });
  const [entry] = Array.isArray(app) ? app : app.apps;
  assert.deepEqual(['en', 'tr', 'es', 'de'].map((locale) => catalog.appText(entry, 'description', locale)), ['E', 'T', 'S', 'E']);
  assert.equal(catalog.appText(entry, 'risk', 'es'), 'r');
});

async function kept(stored, locale, marks = new Map()) {
  const sent = [];
  globalThis.window = { localStorage: { getItem: (key) => marks.get(key) ?? null, removeItem: (key) => marks.delete(key) } };
  const before = globalThis.fetch;
  globalThis.fetch = async (url, init = {}) => {
    assert.equal(url, '/api/v1/me/language');
    if (init.method === 'PUT') sent.push(JSON.parse(init.body));
    return stored(init.method ?? 'GET');
  };
  try { await account.keepAccountLanguage(locale); } finally { globalThis.fetch = before; }
  return sent;
}
const answer = (body, status = 200) => () => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

test('the language is saved when there is none or the person picked it, and only then', async () => {
  assert.deepEqual(await kept(answer({ language: '' }), 'tr'), [{ language: 'tr' }]);
  assert.deepEqual(await kept(answer({ language: 'en' }), 'tr'), [], 'a borrowed browser changes nothing');
  const marks = new Map([['celikpanel.lang-picked', 'tr']]);
  assert.deepEqual(await kept(answer({ language: 'en' }), 'tr', marks), [{ language: 'tr' }]);
  assert.equal(marks.size, 0, 'kept once: another computer’s later choice is not taken back');
  assert.deepEqual(await kept(answer({ language: 'tr' }), 'tr'), []);
});

test('a stored language the panel does not offer now is not replaced by English, only by a choice', async () => {
  for (const stored of ['es', 'de']) {
    assert.deepEqual(await kept(answer({ language: stored }), 'en'), [], stored);
    assert.deepEqual(await kept(answer({ language: stored }), 'tr', new Map([['celikpanel.lang-picked', 'tr']])), [{ language: 'tr' }], stored);
  }
});

test('a panel that cannot say or save it is left alone, without an error', async () => {
  assert.deepEqual(await kept(answer({ error: 'not found' }, 404), 'tr'), []);
  assert.deepEqual(await kept(answer({}), 'tr'), []);
  assert.deepEqual(await kept(() => { throw new Error('offline'); }, 'tr'), []);
  assert.deepEqual(await kept((method) => { if (method === 'PUT') throw new Error('offline'); return answer({ language: '' })(); }, 'tr'), [{ language: 'tr' }]);
});
