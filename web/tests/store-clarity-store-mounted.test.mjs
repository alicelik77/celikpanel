// The Store while this server's component state is not known (6 Dec 2026, the
// owner's server after alpha.160). Every card said "State not known yet", each
// with the same note sending him to the Dashboard or Components and back, and
// a disabled button "Not supported on this server". The real AddonsPage and
// StoreCatalog are mounted against a server that answers like the Go
// handlers: the Store asks for the existing conditional check itself (once,
// however many times it is open), says so in ONE moving line, reads the list
// again by itself, and a failed check says why, who acts and offers a retry.
//
// Mağaza, bu sunucunun bileşen durumu bilinmezken: denetimi kendisi ister
// (kaç kez açılırsa açılsın bir kez), bunu tek satırda söyler, listeyi
// kendiliğinden yeniden okur; başarısız denetim neden, kim ve yeniden dene der.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import ts from 'typescript';

const require = createRequire(import.meta.url);
const reactURL = pathToFileURL(require.resolve('react')).href;
const dataModule = (text) => 'data:text/javascript;base64,' + Buffer.from(text).toString('base64');
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const compile = (text) => ts.transpileModule(text, { compilerOptions: { jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;

const pageSource = read('../src/components/AddonsPage.tsx');
const catalogSource = read('../src/components/StoreCatalog.tsx');
const icons = new Set();
for (const text of [pageSource, catalogSource]) {
  for (const name of /import \{([^}]+)\} from 'lucide-react'/.exec(text)[1].split(',')) {
    if (name.trim() && !name.trim().startsWith('type ')) icons.add(name.trim());
  }
}

// Everything the page imports besides React and the catalogue: a stand-in
// that records what the page asks. The automatic reads are recorded in
// globalThis.storeReads (what is read, how often, whether it was stopped) so
// a test runs them without waiting.
const stub = dataModule(`import React from '${reactURL}';
 // One value for every render, as the provider gives while the page renders.
 const i18n = { locale: 'en', t: (key, vars) => (vars ? key + JSON.stringify(vars) : key) };
 export const planText = (name) => name;
 export const useI18n = () => i18n;
 export const useAuth = () => ({ role: globalThis.storeRole });
 export const useSearchParams = () => [new URLSearchParams(), () => {}];
 export const Link = (props) => React.createElement('a', { href: props.to }, props.children);
 export const showToast = (kind, text) => { (globalThis.storeToasts ??= []).push([kind, text]); };
 export const Button = (props) => React.createElement('button', { disabled: props.disabled, onClick: props.onClick }, props.children);
 export const Card = (props) => React.createElement('section', null, props.children);
 export const EmptyState = (props) => React.createElement('div', null, props.title, props.action);
 export const ErrorBanner = () => null;
 export const inputClass = '';
 export const PageHeader = (props) => React.createElement('header', null, props.title, props.actions);
 export const StoreCatalogAdmin = () => null;
 export const invalidate = () => {};
 export const confirmAction = async () => true;
 export const STORED_RECORD_CHECK_URL = '/api/v1/managed-services/scan?max_age_seconds=300';
 export const hostBusyNow = async () => globalThis.storeHostBusy ?? false;
 export const readApiError = async (res) => { let d = {}; try { d = await res.json(); } catch {} return { message: d.error || '', code: d.code }; };
 export const apiErrorText = (e, t, fallback) => (e.code ? 'err.' + e.code : t(fallback));
 export const startVisibleReads = (read, everyMs) => {
   const entry = { read, everyMs, stopped: false };
   (globalThis.storeReads ??= []).push(entry);
   return () => { entry.stopped = true; };
 };
 ${[...icons].map((name) => `export const ${name} = () => React.createElement('icon-${name}');`).join('\n')}
`);
const rewrite = (text, own = {}) => compile(text).replace(/from ['"]([^'"]+)['"]/g, (_, name) => `from '${name === 'react' ? reactURL : own[name] ?? stub}'`);
const catalogURL = dataModule(`import React from '${reactURL}';\n` + rewrite(catalogSource));
const { AddonsPage } = await import(dataModule(`import React from '${reactURL}';\n` + rewrite(pageSource, { './StoreCatalog': catalogURL })));

const STALE = 'component_state_stale';
const item = (id, blocker) => ({
  id, name: id, description: id + ' for sites', category: 'applications', vendor: 'CelikPanel', state: blocker ? 'unsupported' : 'available',
  state_reason: blocker ? 'CelikPanel checks the components by itself (the server sentence).' : '', blocker_reason: blocker,
  entitlement_state: 'included', primary_action: blocker ? { type: 'none', enabled: false } : { type: 'open_components', path: '/components', enabled: true },
});
const notKnown = { items: [item('cache', STALE), item('webmail', STALE)] };
const known = { items: [item('cache', ''), item('webmail', '')] };

// The server: the Store's list, the conditional check and their counts. A
// check answer can be held back (`gate`) to look at the page while it runs.
let server;
function serve({ store, scan }) {
  server = { storeReads: 0, scans: 0, store, scan };
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    const method = init.method || 'GET';
    if (url === '/api/v1/subscriptions') return Response.json({ subscriptions: [{ id: 1, name: 'example.com', owner: 'customer1' }] });
    if (url.startsWith('/api/v1/store?')) {
      server.storeReads++;
      return Response.json(server.store(server.storeReads));
    }
    if (method === 'POST' && url === '/api/v1/managed-services/scan?max_age_seconds=300') {
      server.scans++;
      return server.scan(server.scans);
    }
    throw new Error('unexpected request ' + method + ' ' + url);
  };
}

const settle = async () => act(async () => { for (let i = 0; i < 12; i++) await new Promise((resolve) => setTimeout(resolve, 2)); });
const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
async function mount(role) {
  globalThis.storeRole = role;
  globalThis.storeReads = [];
  globalThis.document = { visibilityState: 'visible', addEventListener() {}, removeEventListener() {} };
  let tree;
  await act(async () => { tree = Renderer.create(React.createElement(AddonsPage)); });
  await settle();
  return tree;
}
const lines = (tree) => tree.root.findAll((node) => node.type === 'div' && node.props['data-store-check'] !== undefined);
const said = (tree) => walk(tree.toJSON());
const activeReads = () => (globalThis.storeReads ?? []).filter((entry) => !entry.stopped);

test('A1-A3: the administrator\'s Store asks for the check once, says so in one moving line, never "not supported", and reads again by itself', async () => {
  let release;
  const gate = new Promise((resolve) => { release = resolve; });
  serve({ store: (n) => (n <= 2 ? notKnown : known), scan: async () => { await gate; return Response.json({ services: [] }); } });
  // Opened twice (two pages of the same tab): one check.
  const first = await mount('admin');
  const second = await mount('admin');
  try {
    assert.equal(server.scans, 1, 'opening the Store twice started two checks');
    for (const tree of [first, second]) {
      const shown = lines(tree);
      assert.equal(shown.length, 1, 'not one top line');
      assert.equal(shown[0].props['data-store-check'], 'running');
      assert.equal(shown[0].findAll((node) => node.type === 'icon-Loader2').length, 1, 'the line does not move');
      const text = said(tree);
      assert.equal(text.split('addons.check.running').length - 1, 1, 'the waiting note is not said once');
      const cards = tree.root.findAll((node) => node.type === 'article');
      assert.equal(cards.length, 2);
      // The status filter keeps its own "not supported" choice; no card says it.
      const cardText = cards.map((card) => walk(card.children)).join(' ');
      assert.ok(!cardText.includes('addons.action.unsupported') && !cardText.includes('addons.state.unsupported'), 'a card says "not supported": ' + cardText);
      assert.equal(cards.filter((card) => card.findAll((node) => node.type === 'button').length > 0).length, 0, 'a card whose state is not known has a button');
      assert.ok(!text.includes('the server sentence'), 'the note is repeated on every card');
      assert.equal(text.split('addons.state.notKnownYet').length - 1, 3, 'each card\'s badge (and the filter) says "not known yet"');
    }
    release();
    await settle();
    assert.equal(server.scans, 1);
    assert.ok(server.storeReads >= 3, 'the list was not read again after the check');
    for (const tree of [first, second]) {
      assert.equal(lines(tree).length, 0, 'the line stays after the state is known');
      assert.ok(said(tree).includes('addons.action.openComponents'));
    }
  } finally {
    release();
    await settle();
    await act(async () => { first.unmount(); second.unmount(); });
  }
});

test('A4: a check that cannot finish says why, who acts and offers the retry, once; the retry asks again', async () => {
  serve({
    store: (n) => (n === 1 ? notKnown : known),
    scan: async (n) => (n === 1 ? Response.json({ error: 'the agent did not answer', code: 'AGENT_UNREACHABLE' }, { status: 502 }) : Response.json({ services: [] })),
  });
  const tree = await mount('admin');
  try {
    const shown = lines(tree);
    assert.equal(shown.length, 1);
    assert.equal(shown[0].props['data-store-check'], 'failed');
    const text = said(tree);
    assert.ok(text.includes('addons.check.failed{"reason":"err.AGENT_UNREACHABLE"}'), text);
    assert.ok(!text.includes('addons.action.unsupported'), text);
    assert.equal(activeReads().length, 0, 'a failed check repeats by itself');
    const retry = shown[0].findAll((node) => node.type === 'button');
    assert.equal(retry.length, 1);
    assert.ok(walk(retry[0]).includes('addons.check.retry'));
    await act(async () => { retry[0].props.onClick(); });
    await settle();
    assert.equal(server.scans, 2);
    assert.equal(lines(tree).length, 0);
  } finally {
    await act(async () => tree.unmount());
  }
});

test('A1: a check held by a change waits with slow reads only, then asks once more when the host is ready', async () => {
  globalThis.storeHostBusy = true;
  serve({
    // Read 1: the page; 2: the first slow read (host busy); 3: the second
    // (host ready, still not known); 4: after the check.
    store: (n) => (n <= 3 ? notKnown : known),
    scan: async (n) => (n === 1 ? Response.json({ error: 'busy', code: 'service_operation_busy' }, { status: 409 }) : Response.json({ services: [] })),
  });
  const tree = await mount('admin');
  try {
    assert.equal(lines(tree)[0].props['data-store-check'], 'held');
    const reads = activeReads();
    assert.equal(reads.length, 1);
    assert.ok(reads[0].everyMs >= 15000, 'faster than every 15 seconds');
    await act(async () => { await reads[0].read(); });
    await settle();
    assert.equal(server.scans, 1, 'asked again while the host is still busy');
    globalThis.storeHostBusy = false;
    await act(async () => { await reads[0].read(); });
    await settle();
    assert.equal(server.scans, 2);
    assert.equal(lines(tree).length, 0);
    assert.equal(activeReads().length, 0, 'the slow read did not stop');
  } finally {
    delete globalThis.storeHostBusy;
    await act(async () => tree.unmount());
  }
});

test('A1: a follow-up check held again does not wait by itself once more: it says so and offers the retry', async () => {
  serve({ store: () => notKnown, scan: async () => Response.json({ error: 'busy', code: 'service_operation_busy' }, { status: 409 }) });
  const tree = await mount('admin');
  try {
    assert.equal(lines(tree)[0].props['data-store-check'], 'held');
    await act(async () => { await activeReads()[0].read(); });
    await settle();
    assert.equal(server.scans, 2, 'the host read ready, but no follow-up check');
    const shown = lines(tree);
    assert.equal(shown[0].props['data-store-check'], 'failed');
    assert.ok(said(tree).includes('addons.check.failed{"reason":"err.service_operation_busy"}'), said(tree));
    assert.equal(activeReads().length, 0, 'it goes on reading by itself');
    assert.equal(shown[0].findAll((node) => node.type === 'button').length, 1);
  } finally {
    await act(async () => tree.unmount());
  }
});

test('A1: anyone else never asks for the check; the line says who checks and the list is read again until it is known', async () => {
  serve({ store: (n) => (n === 1 ? notKnown : known), scan: async () => { throw new Error('a customer asked for the check'); } });
  const tree = await mount('customer');
  try {
    assert.equal(server.scans, 0);
    assert.equal(lines(tree)[0].props['data-store-check'], 'others');
    assert.ok(!said(tree).includes('addons.action.unsupported'));
    const reads = activeReads();
    assert.equal(reads.length, 1);
    assert.ok(reads[0].everyMs >= 15000);
    await act(async () => { await reads[0].read(); });
    await settle();
    assert.equal(lines(tree).length, 0);
    assert.equal(activeReads().length, 0);
  } finally {
    await act(async () => tree.unmount());
  }
});

test('the Store\'s sentences no longer send anyone to open the Store again, and the typed code is never shown as words', () => {
  const panel = read('../../cmd/panel/store_backend.go');
  assert.doesNotMatch(panel, /open the Store again|Mağaza'yı yeniden açın/);
  assert.match(pageSource, /stateReason: value\.state_reason\?\.trim\(\) \|\| undefined,/);
});
