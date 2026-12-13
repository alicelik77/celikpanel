import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

// Database tool join, slice S3: the administrator's one-action offer (the domain's tool line and the server's
// Databases page), the tool's lines on its Components entry, and the words the web adds
// (src/components/dbmanager/DBManagerStatus.tsx, DBManagerServerOffer.tsx, DBManagerEntryLines.tsx,
// src/i18n/dbManager/). The offer starts the Components install of the entry through the existing component
// operation (a stand-in here that records the request), then waits, visibly and bounded, until the panel says the
// door listens. Test values only.
//
// Yöneticinin tek eylemli önerisi, aracın Bileşenler satırları ve web'in eklediği sözler.

const stub = dataModule(`
  import React from '${reactURL}';
  export const ExternalLink = () => null, Power = () => null, AlertTriangle = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: globalThis.page?.locale ?? 'en' });
  export const useNavigate = () => () => {};
  export const Link = (props) => React.createElement('a', { href: props.to, 'data-dbm-fix': props['data-dbm-fix'] }, props.children);
  export const componentName = (id) => 'component:' + id;
  export const useComponentOperation = () => globalThis.page.operation;
  export const DatabaseUserPassword = () => null;
  export const useManagedServices = () => globalThis.page.services;
`);
const unexpected = (file) => (specifier) => { throw new Error(`${file} imports ${specifier}`); };
const stateURL = compileSource('lib/dbManagerState.ts', unexpected('lib/dbManagerState.ts'));
const openURL = compileSource('lib/dbManagerOpen.ts', (specifier) => (specifier === './dbManagerState' ? stateURL : unexpected('lib/dbManagerOpen.ts')(specifier)));
const enURL = compileSource('i18n/dbManager/en.ts', unexpected('i18n/dbManager/en.ts'));
const trURL = compileSource('i18n/dbManager/tr.ts', unexpected('i18n/dbManager/tr.ts'));
const wordsURL = compileSource('i18n/dbManager.ts', (specifier) => (specifier === './dbManager/en' ? enURL : specifier === './dbManager/tr' ? trURL : unexpected('i18n/dbManager.ts')(specifier)));
const shared = sharedLayer(stub, { '/lib/dbManagerState': stateURL, '/lib/dbManagerOpen': openURL, '/i18n/dbManager': wordsURL });
const statusURL = shared.compile('components/dbmanager/DBManagerStatus.tsx');
const { DBManagerOpen, DBManagerToolBlock, useDbmToolState } = await import(shared.compile('components/dbmanager/DBManagerCard.tsx', { '/DBManagerStatus': statusURL }));
const { DBManagerServerOffer } = await import(shared.compile('components/dbmanager/DBManagerServerOffer.tsx', { '/DBManagerStatus': statusURL }));
const { DBManagerEntryLines } = await import(shared.compile('components/dbmanager/DBManagerEntryLines.tsx', { '/DBManagerStatus': statusURL }));
const { enDbManager } = await import(enURL);
const { trDbManager } = await import(trURL);
const { dbmEntryCanTurnOn, decodeDbmEntry, decodeDbmToolState } = await import(stateURL);

const words = (code) => ({ en: `EN words of ${code}`, tr: `TR sözleri ${code}` });
const state = (code, next, more = {}) => ({ code, kind: 'prerequisite', who: 'administrator', next, words: words(code), ...more });
const tool = (more = {}) => ({ offered: true, listening: false, turning: '', can_turn_on: false, state: null, idle_hint: false, firewall_note: null, ...more });
const row = (id, more = {}) => ({ database_id: id, engine: 'mariadb', user: `user_${id}`, database_user_id: 100 + id, open: true, state: null, ...more });
const answer = (toolMore, rows = []) => ({ tool: tool(toolMore), databases: rows });
const FIREWALL = { en: 'Your server’s own firewall may still close port 1925; open it there if Open does not reach the tool.', tr: 'Sunucunuzun kendi güvenlik duvarı 1925 portunu kapalı tutuyor olabilir; Aç araca ulaşmazsa orada açın.' };
const OFF = state('DBM_OFF', 'turn_on');

// --- Mounting --------------------------------------------------------------------------------
let tree;
const settled = async () => { for (let i = 0; i < 6; i++) await new Promise((resolve) => setImmediate(resolve)); };

// The component operation as the provider gives it: install starts, the page is locked while it runs, then it
// ends with or without a failure.
function operation() {
  const op = {
    requests: [], locked: false, checking: false, failure: null, answer: true,
    startInstall: async (request) => { op.requests.push(request); if (!op.answer) return false; op.locked = true; return true; },
  };
  return op;
}

function serve({ locale = 'en', toolState } = {}) {
  globalThis.page = { locale, calls: [], toolState, operation: operation(), services: null };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, visibilityState: 'visible' };
  globalThis.window = { location: { origin: 'https://panel.example.test', hostname: 'panel.example.test' }, open: () => null };
  globalThis.fetch = async (url, init = {}) => {
    const method = init.method || 'GET';
    globalThis.page.calls.push({ method, url });
    if (method === 'GET' && /\/databases\/tool-state$/.test(url)) return Response.json(globalThis.page.toolState);
    return Response.json({ error: 'no such route' }, { status: 404 });
  };
}

function Card({ domainId, isAdmin, ids = [] }) {
  const read = useDbmToolState(domainId, true);
  return React.createElement('div', null,
    React.createElement(DBManagerToolBlock, { domainId, read, isAdmin }),
    ids.map((id) => React.createElement(DBManagerOpen, { key: id, domainId, databaseId: id, name: `db_${id}`, read, isAdmin, readOnly: false })));
}

async function render(element) {
  await act(async () => { tree = Renderer.create(element); await settled(); });
}
// A new element each time, as the operation's provider re-renders its readers when its value changes.
async function rerender(element) {
  await act(async () => { tree.update(React.createElement(element.type, { ...element.props })); await settled(); });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  delete globalThis.page;
}
const textOf = (node) => (node === null || node === undefined || typeof node === 'boolean' ? ''
  : typeof node === 'string' || typeof node === 'number' ? String(node)
    : Array.isArray(node) ? node.map(textOf).join(' ') : textOf(node.children));
const text = () => textOf(tree.toJSON());
const turnOnButtons = () => tree.root.findAll((n) => n.type === 'button' && n.props['data-dbm-fix'] === 'turn_on');
const phase = () => tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-tool-status'] !== undefined).map((n) => n.props['data-dbm-tool-status'])[0];
const reads = (domainId) => globalThis.page.calls.filter((c) => c.url === `/api/v1/domains/${domainId}/databases/tool-state`).length;
const press = async (node) => { await act(async () => { await node.props.onClick?.({}); await settled(); }); };
const has = (attribute) => tree.root.findAll((n) => typeof n.type === 'string' && n.props[attribute] !== undefined).length;

// --- Item 3: the administrator's one-action offer ---------------------------------------------------

test('the administrator turns the tool on with one action: the Components install of the entry, then a visible wait until the door listens', async () => {
  try {
    serve({ toolState: answer({ can_turn_on: true, state: OFF }, [row(11, { open: false, state: OFF })]) });
    const element = React.createElement(Card, { domainId: 601, isAdmin: true, ids: [11] });
    await render(element);
    assert.equal(turnOnButtons().length, 1);
    assert.ok(textOf(turnOnButtons()[0]).includes(enDbManager['dbm.offer.button']));
    const op = globalThis.page.operation;
    await press(turnOnButtons()[0]);
    assert.deepEqual(op.requests, [{ serviceId: 'dbmanager', name: 'component:dbmanager' }]);
    assert.equal(phase(), 'installing');
    assert.equal(turnOnButtons()[0].props.disabled, true, 'a second press cannot start a second install');
    // The install ends well; the door is not listening yet.
    globalThis.page.toolState = answer({ turning: 'on', state: state('DBM_TURNING_ON', 'wait', { kind: 'unknown', who: 'nobody' }) }, [row(11, { open: false, state: state('DBM_TURNING_ON', 'wait', { kind: 'unknown', who: 'nobody' }) })]);
    const before = reads(601);
    op.locked = false;
    await rerender(element);
    assert.equal(phase(), 'listening');
    assert.ok(reads(601) > before, 'read again at once after the install');
    // The panel's own "turning on" sentence is shown while it waits.
    assert.ok(text().includes('EN words of DBM_TURNING_ON'));
    // Then the door listens: ready, Open works, and the firewall note stands beside it as information.
    globalThis.page.toolState = answer({ listening: true, firewall_note: FIREWALL }, [row(11)]);
    await act(async () => { await new Promise((r) => setTimeout(r, 2_200)); await settled(); });
    assert.equal(phase(), 'ready');
    assert.ok(text().includes(enDbManager['dbm.offer.ready']));
    assert.equal(has('data-dbm-firewall-note'), 1);
    assert.ok(text().includes(FIREWALL.en));
    const open = tree.root.find((n) => n.type === 'button' && n.props['data-dbm-open'] !== undefined);
    assert.equal(open.props.disabled, false, 'the firewall note never closes Open');
    // Reading never sent anything itself: the only change was the operation's install.
    assert.deepEqual([...new Set(globalThis.page.calls.map((c) => c.method))], ['GET']);
  } finally { await cleanup(); }
});

test('an install that fails or is refused before it starts goes back to the state line, read again; nothing is retried by itself', async () => {
  try {
    serve({ toolState: answer({ can_turn_on: true, state: OFF }) });
    const element = React.createElement(Card, { domainId: 602, isAdmin: true });
    await render(element);
    const op = globalThis.page.operation;
    await press(turnOnButtons()[0]);
    const before = reads(602);
    op.locked = false;
    op.failure = { message: 'the operation’s own failure window says why' };
    globalThis.page.toolState = answer({ can_turn_on: true, state: state('DBM_NO_ENGINE', 'install_engine') });
    await rerender(element);
    assert.equal(phase(), 'idle');
    assert.equal(reads(602), before + 1);
    assert.ok(text().includes('EN words of DBM_NO_ENGINE'));
    assert.deepEqual(tree.root.findAll((n) => n.type === 'a' && n.props['data-dbm-fix'] !== undefined).map((n) => n.props.href), ['/components']);
    assert.equal(op.requests.length, 1);
  } finally { await cleanup(); }
  try {
    serve({ toolState: answer({ can_turn_on: true, state: OFF }) });
    globalThis.page.operation.answer = false;
    await render(React.createElement(Card, { domainId: 603, isAdmin: true }));
    const before = reads(603);
    await press(turnOnButtons()[0]);
    assert.equal(phase(), 'idle');
    assert.equal(reads(603), before + 1);
    assert.equal(turnOnButtons()[0].props.disabled, false);
  } finally { await cleanup(); }
});

test('a customer is never offered the tool’s switch nor shown the firewall note', async () => {
  try {
    serve({ toolState: answer({ can_turn_on: true, state: OFF, firewall_note: FIREWALL }) });
    await render(React.createElement(Card, { domainId: 604, isAdmin: false }));
    assert.equal(turnOnButtons().length, 0);
    assert.equal(has('data-dbm-firewall-note'), 0);
    assert.ok(text().includes('EN words of DBM_OFF'));
  } finally { await cleanup(); }
  try {
    // Not even when the answer names no state (it never says can_turn_on to a customer).
    serve({ toolState: answer({ can_turn_on: true }) });
    await render(React.createElement(Card, { domainId: 606, isAdmin: false }));
    assert.equal(turnOnButtons().length, 0);
  } finally { await cleanup(); }
  try {
    // The administrator reads the note at the tool's line while the tool is on, in the interface language.
    serve({ locale: 'tr', toolState: answer({ listening: true, firewall_note: FIREWALL }, [row(12)]) });
    await render(React.createElement(Card, { domainId: 605, isAdmin: true, ids: [12] }));
    assert.equal(has('data-dbm-firewall-note'), 1);
    assert.ok(text().includes(FIREWALL.tr) && !text().includes(FIREWALL.en));
    assert.equal(tree.root.find((n) => n.type === 'button' && n.props['data-dbm-open'] !== undefined).props.disabled, false);
  } finally { await cleanup(); }
});

const entry = (more = {}) => ({
  comes_with_panel: { en: 'Comes with the panel; nothing is downloaded.', tr: 'Panelle gelir; hiçbir şey indirilmez.' },
  carried_version: '0.1.0-beta.1', carried: true, screens: true, listening: false, turning: '', state: OFF, protection: null,
  findings: [], owed: [], firewall_note: null, removal_note: null, services_line: null, ...more,
});
const services = (block, observedAt = Date.now()) => {
  const handle = { calls: 0, reading: false };
  handle.retry = async () => { handle.calls++; };
  handle.remote = { state: 'known', observedAt, value: { services: block === undefined ? [] : [{ id: 'dbmanager', dbmanager: block }] } };
  return handle;
};

test('the server’s Databases page: the administrator’s offer from the tool’s Components entry, and nothing when it does not apply', async () => {
  try {
    serve();
    globalThis.page.services = services(entry());
    await render(React.createElement(DBManagerServerOffer));
    assert.equal(has('data-dbm-server-offer'), 1);
    assert.ok(text().includes(enDbManager['dbm.title']) && text().includes('EN words of DBM_OFF'));
    assert.equal(turnOnButtons().length, 1);
    await press(turnOnButtons()[0]);
    assert.deepEqual(globalThis.page.operation.requests, [{ serviceId: 'dbmanager', name: 'component:dbmanager' }]);
    globalThis.page.operation.locked = false;
    const handle = globalThis.page.services;
    // The read after the install is the Components read (it never probes the server).
    globalThis.page.services = { ...services(entry({ listening: true, state: null, firewall_note: FIREWALL }), Date.now() + 1), retry: handle.retry };
    await rerender(React.createElement(DBManagerServerOffer));
    assert.ok(handle.calls >= 1);
    assert.ok(text().includes(enDbManager['dbm.offer.ready']));
    assert.ok(text().includes(FIREWALL.en));
  } finally { await cleanup(); }
  for (const [why, block] of [
    ['the tool is on', entry({ listening: true, state: null })],
    ['no entry', undefined],
    ['a block that is not the contract', { carried: 'yes' }],
    ['a build without the screens', entry({ screens: false, state: state('DBM_NO_SCREENS', 'install_release') })],
    ['the tool is turning', entry({ turning: 'on', state: state('DBM_TURNING_ON', 'wait', { kind: 'unknown', who: 'nobody' }) })],
  ]) {
    try {
      serve();
      globalThis.page.services = services(block);
      await render(React.createElement(DBManagerServerOffer));
      assert.equal(turnOnButtons().length, 0, why);
      assert.equal(text().includes(enDbManager['dbm.title']), false, why);
    } finally { await cleanup(); }
  }
  // The page loads it for the administrator only, as its own chunk.
  const page = readFileSync(new URL('../src/components/databases/DatabasesPage.tsx', import.meta.url), 'utf8');
  assert.match(page, /lazy\(\(\) => import\('\.\.\/dbmanager\/DBManagerServerOffer'\)/);
  assert.match(page, /\{isAdmin && <Suspense fallback=\{null\}><DBManagerServerOffer \/><\/Suspense>\}/);
});

test('the offer applies to an entry by its own can_turn_on when the panel sends one, else by its "turn it on" state', () => {
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry())), true);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ can_turn_on: false }))), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ state: state('DBM_PORT_IN_USE', 'free_port') }))), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ carried: false }))), false);
  // Never while the tool is being turned on or off, nor in a build without its screens, whatever else is said.
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ turning: 'on', can_turn_on: true }))), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ screens: false }))), false);
  assert.equal(dbmEntryCanTurnOn(null), false);
  // The card read's firewall note: absent (an earlier answer) or null is no note; anything else must be words.
  assert.equal(decodeDbmToolState(answer({})).tool.firewallNote, null);
  const earlier = answer({});
  delete earlier.tool.firewall_note;
  assert.equal(decodeDbmToolState(earlier).tool.firewallNote, null);
  assert.deepEqual(decodeDbmToolState(answer({ firewall_note: FIREWALL })).tool.firewallNote, FIREWALL);
});

// --- Item 4: the tool's lines on its Components entry ----------------------------------------------

test('the Components entry says it comes with the panel, the version it carries, its line, protection, findings, owed work and the firewall note, in the interface language', async () => {
  const full = entry({
    state: null, listening: true, services_line: { en: 'Listening on port 1925.', tr: '1925 portunda dinliyor.' },
    protection: state('DBM_PROTECTION_FULL', 'none', { kind: 'unknown', who: 'nobody' }),
    findings: [state('DBM_UNIT_CHANGED', 'components', { kind: 'verified' })],
    owed: [state('DBM_WORK_OWED', 'wait', { kind: 'unknown', who: 'nobody' }), { code: 'not a state' }],
    firewall_note: FIREWALL,
  });
  try {
    serve({ locale: 'tr' });
    await render(React.createElement(DBManagerEntryLines, { entry: full }));
    const said = text();
    for (const needle of ['Panelle gelir; hiçbir şey indirilmez.', 'Sürüm 0.1.0-beta.1', '1925 portunda dinliyor.', 'TR sözleri DBM_PROTECTION_FULL', 'TR sözleri DBM_UNIT_CHANGED', 'TR sözleri DBM_WORK_OWED', FIREWALL.tr]) {
      assert.ok(said.includes(needle), needle);
    }
    assert.ok(!said.includes('EN words'), 'no English on a Turkish page');
    assert.deepEqual(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-entry-state'] !== undefined).map((n) => n.props['data-dbm-entry-state']), ['protection', 'finding', 'owed']);
  } finally { await cleanup(); }
  try {
    // A state replaces the listening line; a block that is not the contract draws nothing.
    serve();
    await render(React.createElement(DBManagerEntryLines, { entry: entry() }));
    assert.equal(tree.root.find((n) => typeof n.type === 'string' && n.props['data-dbm-services-line'] !== undefined).props['data-dbm-services-line'], 'DBM_OFF');
    assert.ok(text().includes('EN words of DBM_OFF'));
  } finally { await cleanup(); }
  try {
    // Said once: the entry's description above already says it comes with the panel.
    serve({ locale: 'tr' });
    await render(React.createElement(DBManagerEntryLines, { entry: full, description: 'MariaDB ve PostgreSQL veritabanlarını tarayıcıda görün ve değiştirin. Panelle gelir; hiçbir şey indirilmez.' }));
    assert.equal(has('data-dbm-comes-with-panel'), 0);
    assert.ok(text().includes('Sürüm 0.1.0-beta.1'));
  } finally { await cleanup(); }
  try {
    serve();
    await render(React.createElement(DBManagerEntryLines, { entry: { carried: 1 } }));
    assert.equal(tree.toJSON(), null);
  } finally { await cleanup(); }
  // The Components page loads the lines for this entry alone, as their own chunk, and names the entry in both languages.
  const list = readFileSync(new URL('../src/components/ServiceList.tsx', import.meta.url), 'utf8');
  assert.match(list, /lazy\(\(\) => import\('\.\/dbmanager\/DBManagerEntryLines'\)/);
  assert.match(list, /\{s\.dbmanager && <Suspense fallback=\{null\}><DBManagerEntryLines entry=\{s\.dbmanager\} description=\{componentDescription\(s, t\)\} \/><\/Suspense>\}/);
  const enComponents = readFileSync(new URL('../src/i18n/screens/components/en.ts', import.meta.url), 'utf8');
  const trComponents = readFileSync(new URL('../src/i18n/screens/components/tr.ts', import.meta.url), 'utf8');
  assert.match(enComponents, /'services\.component\.name\.dbmanager': 'Database tool'/);
  assert.match(trComponents, /'services\.component\.name\.dbmanager': 'Veritabanı aracı'/);
  assert.match(trComponents, /'services\.component\.description\.dbmanager': '[^']*tarayıcıda[^']*'/);
});

// --- Item 5: the words the web adds -----------------------------------------------------------------

test('every word the web adds exists in English and Turkish, with the same placeholders; the Turkish is Turkish', () => {
  assert.deepEqual(Object.keys(trDbManager).sort(), Object.keys(enDbManager).sort());
  const holes = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
  for (const key of Object.keys(enDbManager)) {
    assert.ok(enDbManager[key].trim() !== '' && trDbManager[key].trim() !== '', key);
    assert.deepEqual(holes(trDbManager[key]), holes(enDbManager[key]), key);
    assert.notEqual(trDbManager[key], enDbManager[key], key);
    // No English fragment, path, port number or unit name in a Turkish sentence; no competitor's name anywhere.
    assert.doesNotMatch(trDbManager[key], /\b(the|and|open|database|tool|password|click|press|port 19|\.service|\.socket|celikpanel-|systemd)\b/i, key);
    assert.doesNotMatch(enDbManager[key] + trDbManager[key], /phpMyAdmin|phpPgAdmin|Plesk|cPanel|aaPanel|\/etc\/|\/var\//i, key);
  }
  // The sentences of the Open and its wait are the ones the brief names.
  assert.equal(enDbManager['dbm.signingIn'], 'Signing in as {user}…');
  assert.equal(trDbManager['dbm.signingIn'], '{user} olarak giriş yapılıyor…');
  assert.equal(enDbManager['dbm.idle'], 'The database tool closes after 4 hours without use.');
  // "Turn it on" never reads as "Open" (both are "aç" in everyday Turkish).
  assert.notEqual(trDbManager['dbm.offer.button'], trDbManager['dbm.blockedButton']);
  assert.doesNotMatch(trDbManager['dbm.offer.button'], /(^|\s)aç($|\s)/i);
  // The catalogue is route-scoped: nothing from the boot path imports it.
  for (const boot of ['App.tsx', 'nav.ts', 'i18n/index.tsx', 'i18n/en.ts', 'i18n/tr.ts']) {
    let source = '';
    try { source = readFileSync(new URL(`../src/${boot}`, import.meta.url), 'utf8'); } catch { continue; }
    assert.doesNotMatch(source, /dbManager|dbmanager\//, boot);
  }
});
