// 6 Dec 2026: the local sign-ins of the PostgreSQL cluster CelikPanel made on
// Arch, mounted, in English and Turkish. Not changed yet: the line with Try
// again; could not be changed: the line with the reason and Try again; edited
// by hand and still unchecked: the line pointing to Access rules, with no
// button. Try again is followed in the progress window, asks nothing, sends
// only its own target and reads the card again.
// Arch'ta CelikPanel'in PostgreSQL kümesine yerel girişler, bağlanmış olarak.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enDatabaseClustersScreens } from '../src/i18n/screens/databaseClusters/en.ts';
import { trDatabaseClustersScreens } from '../src/i18n/screens/databaseClusters/tr.ts';
import { enPgLeftoversScreens } from '../src/i18n/screens/pgLeftovers/en.ts';
import { trPgLeftoversScreens } from '../src/i18n/screens/pgLeftovers/tr.ts';
import { enDbConfigScreens } from '../src/i18n/screens/dbConfig/en.ts';
import { trDbConfigScreens } from '../src/i18n/screens/dbConfig/tr.ts';

const en = { ...enDatabaseClustersScreens, ...enPgLeftoversScreens, ...enDbConfigScreens, 'common.cancel': 'Cancel', 'common.retry': 'Try again' };
const tr = { ...trDatabaseClustersScreens, ...trPgLeftoversScreens, ...trDbConfigScreens, 'common.cancel': 'Vazgeç', 'common.retry': 'Tekrar dene' };
const fill = (text, vars = {}) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
globalThis.cardWords = en;
const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, CheckCircle2 = () => null, Info = () => null, XCircle = () => null, X = () => null, Loader2 = () => null;
  export const Trash2 = () => null, ArrowRightLeft = () => null, Database = () => null, DownloadCloud = () => null, Layers = () => null, Network = () => null;
  const fill = (text, vars) => Object.entries(vars || {}).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
  export const useI18n = () => ({ t: (key, vars) => (globalThis.cardWords?.[key] !== undefined ? fill(globalThis.cardWords[key], vars) : key), locale: 'en' });
  export const useNavigate = () => () => true;
  export const useComponentOperation = () => globalThis.pgOperation;
`);
const shared = sharedLayer(stub);
const pgClustersLib = shared.compile('lib/pgClusters.ts');
const { PostgreSQLClustersCard } = await import(shared.compile('components/PostgreSQLClusters.tsx', { '/lib/pgClusters': pgClustersLib }));
const { decodePGClusters } = await import(pgClustersLib);

const PATH = '/var/lib/postgres/data/pg_hba.conf';
const originalFetch = globalThis.fetch;
let tree;
let requests = [];
const answer = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
async function settle() { await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); }); }
// What the Agent answers on Arch: no side-by-side clusters, and the line.
const arch = (localAuth) => ({ state: 'read', supported: false, clusters: [], offers: [], records: {}, unplaced: [], mismatches: [], moves: [], ...(localAuth ? { local_auth: localAuth } : {}) });

async function mount(reads, { words = en, post = () => answer({ target: 'pg_local_auth', running: false, closed: true }) } = {}) {
  globalThis.cardWords = words;
  globalThis.document = { addEventListener() {}, removeEventListener() {}, getElementById: () => null, activeElement: null, body: { style: {} } };
  globalThis.operationEnds = [];
  globalThis.confirm = () => { throw new Error('Try again asked a question'); };
  requests = [];
  globalThis.pgOperation = { locked: false, startInstall: async () => true };
  let n = 0;
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    requests.push({ url, method: init.method ?? 'GET', body: init.body });
    if (init.method === 'POST') return post(url, init);
    if (url === '/api/v1/service/postgresql/clusters') return answer(reads[Math.min(n++, reads.length - 1)]);
    return answer({ error: 'no route' }, 404);
  };
  await act(async () => { tree = Renderer.create(React.createElement(PostgreSQLClustersCard)); });
  await settle();
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
  delete globalThis.confirm;
}
const text = () => { const walk = (n) => (typeof n === 'string' ? n : Array.isArray(n) ? n.map(walk).join('') : (n?.children || []).map(walk).join('')); return walk(tree.toJSON()); };
const attr = (name, value) => tree.root.findAll((node) => typeof node.type === 'string' && node.props && node.props[name] !== undefined && (value === undefined || node.props[name] === value));

test('not changed yet: the line and Try again, in English and Turkish', async () => {
  for (const words of [en, tr]) {
    await mount([arch({ state: 'pending', path: PATH })], { words });
    try {
      assert.equal(attr('data-pg-local-auth', 'pending').length, 1);
      assert.ok(text().includes(fill(words['dbconf.localAuth.pending'], { path: PATH })));
      assert.ok(text().includes(words['pgc.unsupported']), 'the note that Arch has no side-by-side clusters stays');
      assert.equal(attr('data-pg-local-auth-retry').length, 1);
      assert.ok(text().includes(words['dbconf.localAuth.retry']));
    } finally { await unmount(); }
  }
});

test('could not be changed: the reason and Try again, in English and Turkish', async () => {
  const detail = 'PostgreSQL did not answer, so CelikPanel could not check who signs in before changing the file; nothing was changed. Start PostgreSQL, then Try again';
  for (const words of [en, tr]) {
    await mount([arch({ state: 'failed', path: PATH, detail })], { words });
    try {
      assert.equal(attr('data-pg-local-auth', 'failed').length, 1);
      assert.ok(text().includes(fill(words['dbconf.localAuth.failed'], { path: PATH, reason: detail })));
      assert.equal(attr('data-pg-local-auth-retry').length, 1);
    } finally { await unmount(); }
  }
});

test('edited by hand: the line points to Access rules and has no button, in English and Turkish', async () => {
  for (const words of [en, tr]) {
    await mount([arch({ state: 'owner', path: PATH, line: 91 })], { words });
    try {
      assert.equal(attr('data-pg-local-auth', 'owner').length, 1);
      assert.ok(text().includes(fill(words['dbconf.localAuth.owner'], { path: PATH, line: 91 })));
      assert.equal(attr('data-pg-local-auth-retry').length, 0, 'CelikPanel never rewrites the owner’s file');
    } finally { await unmount(); }
  }
  assert.match(en['dbconf.localAuth.owner'], /In Access rules above, /);
  assert.match(tr['dbconf.localAuth.owner'], /Yukarıdaki Erişim kuralları’nda /);
});

test('no line where there is nothing to say; the decoder reads only what it knows', async () => {
  await mount([arch(null)]);
  try {
    assert.equal(attr('data-pg-local-auth').length, 0);
  } finally { await unmount(); }
  // The decoder reads only a state it knows and a path.
  for (const value of [{ state: 'changed', path: PATH }, { state: 'pending' }, { state: 'owner', path: 7 }, 'pending', null]) {
    assert.equal(decodePGClusters(arch(value)).local_auth, undefined, JSON.stringify(value));
  }
  assert.deepEqual(decodePGClusters(arch({ state: 'owner', path: PATH, line: 3, extra: 'x' })).local_auth, { state: 'owner', path: PATH, line: 3, detail: undefined });
});

test('Try again is followed without a question, sends only its own target and reads the card again', async () => {
  const words = tr;
  await mount([arch({ state: 'failed', path: PATH, detail: 'x' }), arch(null)], { words });
  try {
    await act(async () => { attr('data-pg-local-auth-retry')[0].props.onClick(); });
    await settle();
    const posts = requests.filter((request) => request.method === 'POST');
    assert.equal(posts.length, 1);
    assert.equal(posts[0].url, '/api/v1/metrics/side-doors/reclose');
    assert.deepEqual(JSON.parse(posts[0].body), { target: 'pg_local_auth' });
    assert.deepEqual(globalThis.operationEnds.at(-1), { state: 'done', message: words['dbconf.localAuth.done'] });
    assert.equal(attr('data-pg-local-auth').length, 0, 'the card was read again');
  } finally { await unmount(); }

  // Refused: nothing changed, and the line says why.
  await mount([arch({ state: 'pending', path: PATH })], { post: () => answer({ target: 'pg_local_auth', running: false, closed: false, state: 'failed' }) });
  try {
    await act(async () => { attr('data-pg-local-auth-retry')[0].props.onClick(); });
    await settle();
    assert.deepEqual(globalThis.operationEnds.at(-1), { state: 'failed', reason: en['dbconf.localAuth.notDone'] });
  } finally { await unmount(); }
});

test('the words are complete in both languages, with the same values', () => {
  for (const key of ['pending', 'failed', 'owner', 'retry', 'progress', 'done', 'notDone'].map((name) => `dbconf.localAuth.${name}`)) {
    assert.ok(en[key], `no English for ${key}`);
    assert.ok(tr[key], `no Turkish for ${key}`);
    const placeholders = (value) => [...value.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(',');
    assert.equal(placeholders(tr[key]), placeholders(en[key]), key);
  }
  for (const name of ['changed', 'failed']) {
    const key = `dashboard.audit.action.postgresql.local_auth.${name}`;
    assert.ok(en[key] && tr[key], key);
  }
  // A customer or a reseller never sees it: the card is on the
  // administrator's PostgreSQL page only.
  const page = readFileSync(new URL('../src/components/PostgreSQLManagement.tsx', import.meta.url), 'utf8');
  assert.match(page, /<PostgreSQLClustersCard \/>/);
});
