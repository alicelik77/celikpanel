// alpha.107 (D-038 §6): which account a Node.js application runs as,
// mounted, in English and Turkish: an application made before runs as the
// shared web user and says so, with the move asked first; a move that did
// not work says it was put back.
// Uygulamanın hesabı, bağlanmış olarak.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enLifecycleScreens } from '../src/i18n/screens/lifecycle/en.ts';
import { trLifecycleScreens } from '../src/i18n/screens/lifecycle/tr.ts';
import { enReachWordsScreens } from '../src/i18n/screens/reachWords/en.ts';
import { trReachWordsScreens } from '../src/i18n/screens/reachWords/tr.ts';
import { enReachAnswersScreens } from '../src/i18n/screens/reachAnswers/en.ts';
import { trReachAnswersScreens } from '../src/i18n/screens/reachAnswers/tr.ts';

const en = { ...enLifecycleScreens, 'common.cancel': 'Cancel', 'common.retry': 'Try again' };
const tr = { ...trLifecycleScreens, 'common.cancel': 'Vazgeç', 'common.retry': 'Tekrar dene' };
const fill = (text, vars = {}) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
globalThis.cardWords = en;
const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, CheckCircle2 = () => null, Info = () => null, XCircle = () => null, X = () => null, Loader2 = () => null;
  const fill = (text, vars) => Object.entries(vars || {}).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
  export const useI18n = () => ({ t: (key, vars) => (globalThis.cardWords?.[key] !== undefined ? fill(globalThis.cardWords[key], vars) : key), locale: 'en' });
  export const useNavigate = () => () => true;
  export const useAuth = () => ({ role: globalThis.appAccountRole ?? 'admin' });
`);
const shared = sharedLayer(stub);
const { AppAccountLine, IsolationFact } = await import(shared.compile('components/AppAccountLine.tsx', { '/LifeLine': shared.compile('components/LifeLine.tsx') }));

const originalFetch = globalThis.fetch;
let tree;
let requests = [];
const answer = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
async function settle() { await act(async () => { await new Promise((resolve) => setTimeout(resolve, 10)); }); }
async function mount(reads, { words = en, post } = {}) {
  globalThis.cardWords = words;
  globalThis.document = { addEventListener() {}, removeEventListener() {}, getElementById: () => null, activeElement: null, body: { style: {} } };
  requests = [];
  let n = 0;
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    requests.push({ url, method: init.method ?? 'GET' });
    if (url === '/api/v1/domains/4/app/account' && init.method === 'POST') return post();
    if (url === '/api/v1/domains/4/app/account') return answer(reads[Math.min(n++, reads.length - 1)]);
    return answer({ error: 'no route' }, 404);
  };
  await act(async () => { tree = Renderer.create(React.createElement(AppAccountLine, { domainId: 4 })); });
  await settle();
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
}
const text = () => { const walk = (n) => (typeof n === 'string' ? n : Array.isArray(n) ? n.map(walk).join('') : (n?.children || []).map(walk).join('')); return walk(tree.toJSON()); };
const attr = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props && node.props[name] !== undefined);
const web = { runs_as: 'web', site_user: 'app_example', web_user: 'www-data' };

test('an application on the shared web user says so and moves only after the question', async () => {
  await mount([web, { ...web, runs_as: 'site' }], { post: () => answer({ ...web, runs_as: 'site' }) });
  try {
    assert.equal(attr('data-app-account')[0].props['data-app-account'], 'web');
    assert.ok(text().includes(fill(en['life.app.web'], { user: 'www-data' })));
    await act(async () => { attr('data-app-account-offer')[0].props.onClick(); });
    assert.ok(text().includes(fill(en['life.app.dialogBody'], { user: 'app_example', web: 'www-data' })));
    assert.equal(requests.filter((request) => request.method === 'POST').length, 0, 'nothing is sent before the confirmation');
    await act(async () => { attr('data-app-account-confirm')[0].props.onClick(); });
    await settle();
    assert.ok(text().includes(fill(en['life.app.moved'], { user: 'app_example' })));
    assert.equal(attr('data-app-account')[0].props['data-app-account'], 'site');
  } finally { await unmount(); }
});

// R4a fix round 7: the server's English is the administrator's only, marked
// as the server's answer (the server sends it to no one else); a move refused
// because the program could not be given its port is worded for every reader.
test('a move that did not work says it was put back, in Turkish too; its English is the administrator’s only', async () => {
  const said = { en: 'The server said: {message}', tr: 'Sunucunun yanıtı: {message}' };
  for (const [role, locale] of [['admin', 'tr'], ['customer', 'tr'], ['reseller', 'en']]) {
    globalThis.appAccountRole = role;
    const words = locale === 'tr' ? { ...tr, 'runtime.serverSaid': said.tr } : { ...en, 'runtime.serverSaid': said.en };
    // A customer's answer carries no English: the server leaves it out.
    const error = role === 'admin' ? 'connection refused' : '';
    await mount([web], { words, post: () => answer({ error, rolled_back: true }, 409) });
    try {
      await act(async () => { attr('data-app-account-offer')[0].props.onClick(); });
      await act(async () => { attr('data-app-account-confirm')[0].props.onClick(); });
      await settle();
      assert.ok(text().includes(words['life.app.rolledBack']), role);
      assert.ok(!/\{reason\}/.test(words['life.app.rolledBack']), 'no English is filled into the sentence');
      assert.equal(attr('data-app-account-server-said').length, role === 'admin' ? 1 : 0, role);
      if (role === 'admin') assert.ok(text().includes(fill(said.tr, { message: 'connection refused' })));
    } finally { await unmount(); delete globalThis.appAccountRole; }
  }
});

test('a move refused because the program could not be given its port is worded, the English only for the administrator', async () => {
  const agent = 'CelikPanel could not give this program its port on this server, so it was not started and nothing else was changed';
  for (const role of ['customer', 'admin']) {
    for (const words of [{ ...en, 'life.app.reach': enReachWordsScreens['life.app.reach'], 'runtime.serverSaid': 'The server said: {message}' }, { ...tr, 'life.app.reach': trReachWordsScreens['life.app.reach'], 'runtime.serverSaid': 'Sunucunun yanıtı: {message}' }]) {
      globalThis.appAccountRole = role;
      await mount([web], { words, post: () => answer({ error: role === 'admin' ? agent : '', reason: 'reach_entry', rolled_back: true }, 409) });
      try {
        await act(async () => { attr('data-app-account-offer')[0].props.onClick(); });
        await act(async () => { attr('data-app-account-confirm')[0].props.onClick(); });
        await settle();
        assert.ok(text().includes(words['life.app.reach']), role);
        assert.ok(!text().includes(words['life.app.rolledBack']), role);
        assert.equal(text().includes(agent), role === 'admin', role);
      } finally { await unmount(); delete globalThis.appAccountRole; }
    }
  }
});

// R4a fix round 9 (re-check S1): the move failed and putting it back did not complete. Its own
// sentence for every reader, never "not moved" (the move changed the files) or "put back".
test('a move that could not be put back says so, never that nothing moved; the English only for the administrator', async () => {
  const agent = 'the application did not work as app_example (connection refused), and putting it back did not complete';
  for (const role of ['customer', 'reseller', 'admin']) {
    for (const words of [{ ...en, 'life.app.notRestored': enReachAnswersScreens['life.app.notRestored'], 'runtime.serverSaid': 'The server said: {message}' }, { ...tr, 'life.app.notRestored': trReachAnswersScreens['life.app.notRestored'], 'runtime.serverSaid': 'Sunucunun yanıtı: {message}' }]) {
      globalThis.appAccountRole = role;
      await mount([web], { words, post: () => answer({ error: role === 'admin' ? agent : '', code: 'APP_ACCOUNT_MOVE_FAILED', reason: 'not_restored', rolled_back: false }, 409) });
      try {
        await act(async () => { attr('data-app-account-offer')[0].props.onClick(); });
        await act(async () => { attr('data-app-account-confirm')[0].props.onClick(); });
        await settle();
        assert.ok(text().includes(words['life.app.notRestored']), role);
        for (const other of ['life.app.failed', 'life.app.rolledBack']) assert.ok(!text().includes(words[other]), `${role}: ${other}`);
        assert.equal(text().includes(agent), role === 'admin', role);
      } finally { await unmount(); delete globalThis.appAccountRole; }
    }
  }
  assert.match(enReachAnswersScreens['life.app.notRestored'], /may not be running now/);
  assert.match(trReachAnswersScreens['life.app.notRestored'], /şu anda çalışmıyor olabilir/);
});

test('shared isolation is said as a fact', async () => {
  await act(async () => { tree = Renderer.create(React.createElement(IsolationFact, { kind: 'mail' })); });
  try {
    assert.ok(text().includes('vmail'));
  } finally { await act(async () => tree.unmount()); tree = undefined; }
});
