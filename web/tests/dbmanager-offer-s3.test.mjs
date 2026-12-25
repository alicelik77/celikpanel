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

// Every answer here is one the panel gives (integration of slice S3): the states' code, kind, who and next are the
// panel's table (cmd/panel/dbmanager_states.go), and a customer reads "none" where someone else acts (dbmStateOf).
// Only the sentences stand in for the panel's own.
const META = {
  DBM_OFF: ['prerequisite', 'administrator', 'turn_on'],
  DBM_INSTALLING: ['prerequisite', 'nobody', 'wait'],
  DBM_NO_ENGINE: ['prerequisite', 'administrator', 'install_engine'],
  DBM_NO_SCREENS: ['prerequisite', 'administrator', 'install_release'],
  DBM_PORT_IN_USE: ['verified', 'administrator', 'free_port'],
  DBM_PROTECTION_UNKNOWN: ['unknown', 'nobody', 'wait'],
  DBM_UNIT_FAILED: ['verified', 'administrator', 'services_steps'],
  DBM_WORK_OWED: ['unknown', 'nobody', 'wait'],
};
const ACTS_ELSEWHERE = new Set(['administrator', 'server_owner', 'reseller_or_administrator']);
const words = (code) => ({ en: `EN words of ${code}`, tr: `TR sözleri ${code}` });
const state = (code, { admin = true } = {}) => {
  const [kind, who, next] = META[code];
  return { code, kind, who, next: !admin && ACTS_ELSEWHERE.has(who) ? 'none' : next, words: words(code) };
};
const tool = (more = {}) => ({ offered: true, listening: false, turning: '', can_turn_on: false, state: null, idle_hint: false, firewall_note: null, ...more });
const row = (id, more = {}) => ({ database_id: id, engine: 'mariadb', user: `user_${id}`, database_user_id: 100 + id, open: true, state: null, ...more });
const answer = (toolMore, rows = []) => ({ tool: tool(toolMore), databases: rows });
// The panel's own note (cmd/panel/dbmanager_turning.go dbmFirewallOffWords).
const FIREWALL = {
  en: "CelikPanel's firewall is off on this server, so the panel does not open port 1925 for CelikDBManager. If the server has a firewall of its own, the server's owner lets TCP port 1925 in there; otherwise the tool cannot be reached from browsers.",
  tr: "Bu sunucuda CelikPanel'in güvenlik duvarı kapalı; bu yüzden panel CelikDBManager için 1925 portunu açmaz. Sunucunun kendi güvenlik duvarı varsa sunucunun sahibi orada TCP 1925 portuna izin verir; yoksa araca tarayıcılardan ulaşılamaz.",
};
const OFF = state('DBM_OFF');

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
    globalThis.page.toolState = answer({ turning: 'on', state: state('DBM_INSTALLING') }, [row(11, { open: false, state: state('DBM_INSTALLING') })]);
    const before = reads(601);
    op.locked = false;
    await rerender(element);
    assert.equal(phase(), 'listening');
    assert.ok(reads(601) > before, 'read again at once after the install');
    // The panel's own "turning on" sentence is shown while it waits.
    assert.ok(text().includes('EN words of DBM_INSTALLING'));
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
    // No engine: the panel names the refusal and offers no switch (can_turn_on is false whenever an install is refused).
    globalThis.page.toolState = answer({ can_turn_on: false, state: state('DBM_NO_ENGINE') });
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
    // What the panel gives a customer while the tool is off: the state with nothing to do, no switch, no note.
    serve({ toolState: answer({ can_turn_on: false, state: state('DBM_OFF', { admin: false }), firewall_note: null }) });
    await render(React.createElement(Card, { domainId: 604, isAdmin: false }));
    assert.equal(turnOnButtons().length, 0);
    assert.equal(has('data-dbm-firewall-note'), 0);
    assert.ok(text().includes('EN words of DBM_OFF'));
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

// The entry's block as the panel gives it (cmd/panel/dbmanager_card.go dbmComponentBlockFor): the tool off and able
// to be turned on. The listening line and the removal note are always words; the line is the state's words while
// there is a state.
const REMOVAL_NOTE = { en: 'Turning the tool off stops every open CelikDBManager window at once: each keeps its last page, and what is done there next gets no answer.', tr: 'Aracı kapatmak açık olan bütün CelikDBManager pencerelerini hemen durdurur: her biri son sayfasını gösterir, orada yapılan bir sonraki işlem yanıt almaz.' };
const LISTENING = { en: 'Listening on port 1925.', tr: '1925 portunda dinliyor.' };
const entry = (more = {}) => {
  const block = {
    carried_version: '0.1.0-beta.9', carried: true, screens: true, listening: false, turning: '', can_turn_on: true, state: OFF, protection: null,
    findings: [], owed: [], firewall_note: null, removal_note: REMOVAL_NOTE, services_line: LISTENING, ...more,
  };
  if (block.state && !('services_line' in more)) block.services_line = block.state.words;
  return block;
};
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
    // A minute after the press: the wait's own start is stamped during the rerender, so +1 ms raced under load.
    globalThis.page.services = { ...services(entry({ listening: true, can_turn_on: false, state: null, firewall_note: FIREWALL }), Date.now() + 60_000), retry: handle.retry };
    await rerender(React.createElement(DBManagerServerOffer));
    assert.ok(handle.calls >= 1);
    // The ready line says where Open is (S3 fix round 1, MINOR 4; since 20 December 2026 the list's own Open too).
    assert.ok(text().includes(enDbManager['dbm.offer.readyElsewhere']));
    assert.equal(text().includes(enDbManager['dbm.offer.ready']), false);
    assert.ok(text().includes(FIREWALL.en));
  } finally { await cleanup(); }
  for (const [why, block] of [
    ['the tool is on', entry({ listening: true, can_turn_on: false, state: null })],
    ['no entry', undefined],
    // Not an answer the panel gives: the decoder's own guard.
    ['a block that is not the contract', { carried: 'yes' }],
    ['a build without the screens', entry({ screens: false, can_turn_on: false, state: state('DBM_NO_SCREENS') })],
    ['the tool is turning', entry({ turning: 'on', can_turn_on: false, state: state('DBM_INSTALLING') })],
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
  assert.match(page, /\{isAdmin && <Suspense fallback=\{null\}><DBManagerServerOffer onClosesOpen=\{setToolClosed\} \/><\/Suspense>\}/);
});

// 20 December 2026: the left menu's Databases list opens the tool from its rows. The offer tells the page, from the
// read it already has (nothing more is asked), whether that read says Open cannot work here; the page's Open then
// goes to the domain's Databases section without opening a window.
test('the offer tells the page when its read says Open cannot work on this server, from the same read', async () => {
  const cases = [
    ['the tool is off', entry(), true],
    ['the tool is turning', entry({ turning: 'on', can_turn_on: false, state: state('DBM_INSTALLING') }), true],
    ['the port is held', entry({ can_turn_on: false, state: state('DBM_PORT_IN_USE') }), true],
    ['the tool is on', entry({ listening: true, can_turn_on: false, state: null }), false],
    // The entry's own "the agent is not answering" does not close the card's Open, so it does not close the list's.
    ['only the agent did not answer', entry({ listening: true, can_turn_on: false, state: { code: 'DBM_AGENT_NOT_ANSWERING', kind: 'unknown', who: 'nobody', next: 'wait', words: words('DBM_AGENT_NOT_ANSWERING') } }), false],
    ['no entry', undefined, false],
  ];
  for (const [why, block, closes] of cases) {
    try {
      serve();
      globalThis.page.services = services(block);
      const told = [];
      await render(React.createElement(DBManagerServerOffer, { onClosesOpen: (value) => told.push(value) }));
      assert.equal(told.at(-1), closes, why);
      assert.equal(globalThis.page.services.calls, 0, `${why}: nothing more is read for it`);
      assert.equal(globalThis.page.calls.length, 0, `${why}: nothing is asked of the panel`);
    } finally { await cleanup(); }
  }
  // Without a listener the offer is as before.
  try {
    serve();
    globalThis.page.services = services(entry());
    await render(React.createElement(DBManagerServerOffer));
    assert.equal(turnOnButtons().length, 1);
  } finally { await cleanup(); }
});

// Decision c of the integration: the panel's can_turn_on on the entry is the one rule; the web reads it and nothing
// else (no fallback on the state's next step).
test('the offer applies to an entry exactly when the panel’s can_turn_on is true', () => {
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry())), true);
  // The panel's answers that offer nothing: the port is held, no engine, no program, turning, on.
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ can_turn_on: false, state: state('DBM_PORT_IN_USE') }))), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ can_turn_on: false, state: state('DBM_NO_ENGINE') }))), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ can_turn_on: false, carried: false, carried_version: '' }))), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ can_turn_on: false, turning: 'on', state: state('DBM_INSTALLING') }))), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ can_turn_on: false, listening: true, state: null }))), false);
  // The state alone never offers it: "turn it on" with can_turn_on false, or absent, offers nothing.
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(entry({ can_turn_on: false }))), false);
  const absent = entry();
  delete absent.can_turn_on;
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry(absent)), false);
  assert.equal(dbmEntryCanTurnOn(decodeDbmEntry({ ...entry(), can_turn_on: 'true' })), false);
  assert.equal(dbmEntryCanTurnOn(null), false);
  // Decision e: the block says nothing of "comes with the panel"; the decoder keeps no such field.
  assert.equal('comesWithPanel' in decodeDbmEntry(entry()), false);
  // The card read's firewall note: absent (an earlier answer) or null is no note; anything else must be words.
  assert.equal(decodeDbmToolState(answer({})).tool.firewallNote, null);
  const earlier = answer({});
  delete earlier.tool.firewall_note;
  assert.equal(decodeDbmToolState(earlier).tool.firewallNote, null);
  assert.deepEqual(decodeDbmToolState(answer({ firewall_note: FIREWALL })).tool.firewallNote, FIREWALL);
});

// --- Item 4: the tool's lines on its Components entry ----------------------------------------------

test('the Components entry says the version it carries, its line, protection, findings, owed work and the firewall note, in the interface language; "comes with the panel" is the description’s alone', async () => {
  const full = entry({
    state: null, listening: true, can_turn_on: false, services_line: LISTENING,
    protection: state('DBM_PROTECTION_UNKNOWN'),
    findings: [state('DBM_UNIT_FAILED')],
    owed: [state('DBM_WORK_OWED')],
    firewall_note: FIREWALL,
  });
  try {
    serve({ locale: 'tr' });
    await render(React.createElement(DBManagerEntryLines, { entry: full }));
    const said = text();
    for (const needle of ['Sürüm 0.1.0-beta.9', '1925 portunda dinliyor.', 'TR sözleri DBM_PROTECTION_UNKNOWN', 'TR sözleri DBM_UNIT_FAILED', 'TR sözleri DBM_WORK_OWED', FIREWALL.tr]) {
      assert.ok(said.includes(needle), needle);
    }
    assert.ok(!said.includes('EN words') && !said.includes(FIREWALL.en), 'no English on a Turkish page');
    // Decision e: the lines never say "comes with the panel" (the entry's description does, once).
    assert.equal(has('data-dbm-comes-with-panel'), 0);
    assert.doesNotMatch(said, /Panelle gelir|indirilmez/);
    assert.deepEqual(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-entry-state'] !== undefined).map((n) => n.props['data-dbm-entry-state']), ['protection', 'finding', 'owed']);
  } finally { await cleanup(); }
  try {
    // A state replaces the listening line (the panel sends the state's words as the line).
    serve();
    await render(React.createElement(DBManagerEntryLines, { entry: entry() }));
    assert.equal(tree.root.find((n) => typeof n.type === 'string' && n.props['data-dbm-services-line'] !== undefined).props['data-dbm-services-line'], 'DBM_OFF');
    assert.ok(text().includes('EN words of DBM_OFF'));
  } finally { await cleanup(); }
  try {
    // Not an answer the panel gives: a block that is not the contract draws nothing.
    serve();
    await render(React.createElement(DBManagerEntryLines, { entry: { carried: 1 } }));
    assert.equal(tree.toJSON(), null);
  } finally { await cleanup(); }
  // The Components page loads the lines for this entry alone, as their own chunk, and names the entry in both languages.
  const list = readFileSync(new URL('../src/components/ServiceList.tsx', import.meta.url), 'utf8');
  assert.match(list, /lazy\(\(\) => import\('\.\/dbmanager\/DBManagerEntryLines'\)/);
  assert.match(list, /\{s\.dbmanager && <Suspense fallback=\{null\}><DBManagerEntryLines entry=\{s\.dbmanager\} \/><\/Suspense>\}/);
  assert.doesNotMatch(readFileSync(new URL('../src/lib/dbManagerState.ts', import.meta.url), 'utf8'), /comes_with_panel|comesWithPanel/);
  const enComponents = readFileSync(new URL('../src/i18n/screens/components/en.ts', import.meta.url), 'utf8');
  const trComponents = readFileSync(new URL('../src/i18n/screens/components/tr.ts', import.meta.url), 'utf8');
  assert.match(enComponents, /'services\.component\.name\.dbmanager': 'CelikDBManager'/);
  assert.match(trComponents, /'services\.component\.name\.dbmanager': 'CelikDBManager'/);
  assert.match(trComponents, /'services\.component\.description\.dbmanager': '[^']*tarayıcıda[^']*'/);
});

// --- Item 5: the words the web adds -----------------------------------------------------------------

test('every word the web adds exists in English and Turkish, with the same placeholders; the Turkish is Turkish', () => {
  assert.deepEqual(Object.keys(trDbManager).sort(), Object.keys(enDbManager).sort());
  const holes = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
  for (const key of Object.keys(enDbManager)) {
    assert.ok(enDbManager[key].trim() !== '' && trDbManager[key].trim() !== '', key);
    assert.deepEqual(holes(trDbManager[key]), holes(enDbManager[key]), key);
    // The title is the tool's name, CelikDBManager, in both languages (the owner's decision of 18 December 2026);
    // every other word differs between them.
    if (key === 'dbm.title') assert.equal(trDbManager[key], 'CelikDBManager', key);
    else assert.notEqual(trDbManager[key], enDbManager[key], key);
    // No English fragment, path, port number or unit name in a Turkish sentence; no competitor's name anywhere.
    assert.doesNotMatch(trDbManager[key], /\b(the|and|open|database|tool|password|click|press|port 19|\.service|\.socket|celikpanel-|systemd)\b/i, key);
    assert.doesNotMatch(enDbManager[key] + trDbManager[key], /phpMyAdmin|phpPgAdmin|Plesk|cPanel|aaPanel|\/etc\/|\/var\//i, key);
  }
  // The sentences of the Open and its wait are the ones the brief names.
  assert.equal(enDbManager['dbm.signingIn'], 'Signing in as {user}…');
  assert.equal(trDbManager['dbm.signingIn'], '{user} olarak giriş yapılıyor…');
  assert.equal(enDbManager['dbm.idle'], 'CelikDBManager closes after 4 hours without use.');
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

// --- Slice S4 (design G.5): the note while a PHP tool is still installed ----------------------------------------

// The panel's own words (cmd/panel/dbmanager_card.go dbmPHPToolsNote); the panel sends them only while one is installed.
const PHP_NOTE_BOTH = {
  en: 'phpMyAdmin and phpPgAdmin are still installed on this server. CelikDBManager replaces them; remove them in Components when you no longer use them.',
  tr: "phpMyAdmin ve phpPgAdmin bu sunucuda hâlâ kurulu. CelikDBManager onların yerini alır; artık kullanmadığınızda Bileşenler'den kaldırın.",
};
const PHP_NOTE_PG = {
  en: 'phpPgAdmin is still installed on this server. CelikDBManager replaces it; remove it in Components when you no longer use it.',
  tr: "phpPgAdmin bu sunucuda hâlâ kurulu. CelikDBManager onun yerini alır; artık kullanmadığınızda Bileşenler'den kaldırın.",
};
const withPHPTools = (block, installed) => {
  const handle = services(block);
  handle.remote.value.services.push(...['phpmyadmin', 'phppgadmin'].map((id) => ({ id, is_installed: installed.includes(id) })));
  return handle;
};

test('slice S4: the Databases page says, beside the tool, which PHP tool is still installed and leads to its own entry in Components; nothing is removed from here', async () => {
  const note = () => tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-php-tools-note'] !== undefined);
  const way = () => tree.root.findAll((n) => n.type === 'a' && typeof n.props.href === 'string' && n.props.href.startsWith('/components?component='));
  try {
    // The tool is on (no offer), both PHP tools installed: the note in the interface language, with the way.
    serve();
    globalThis.page.services = withPHPTools(entry({ listening: true, can_turn_on: false, state: null, php_tools_note: PHP_NOTE_BOTH }), ['phpmyadmin', 'phppgadmin']);
    await render(React.createElement(DBManagerServerOffer));
    assert.equal(note().length, 1);
    assert.ok(text().includes(PHP_NOTE_BOTH.en) && !text().includes(PHP_NOTE_BOTH.tr));
    // Fix round of 14 December 2026 (A-M10): the note names both, and each has its own way, named.
    assert.deepEqual(way().map((n) => n.props.href), ['/components?component=phpmyadmin', '/components?component=phppgadmin']);
    assert.equal(textOf(way()[0]), `${enDbManager['dbm.fix.components']}: phpMyAdmin`);
    assert.equal(textOf(way()[1]), `${enDbManager['dbm.fix.components']}: phpPgAdmin`);
    assert.equal(tree.root.findAll((n) => n.type === 'button').length, 0, 'no button: the removal is the existing one in Components');
  } finally { await cleanup(); }
  try {
    // Only phpPgAdmin, the tool off: the offer and the note, in Turkish, leading to phpPgAdmin's entry.
    serve({ locale: 'tr' });
    globalThis.page.services = withPHPTools(entry({ php_tools_note: PHP_NOTE_PG }), ['phppgadmin']);
    await render(React.createElement(DBManagerServerOffer));
    assert.equal(turnOnButtons().length, 1);
    assert.ok(text().includes(PHP_NOTE_PG.tr) && !text().includes(PHP_NOTE_PG.en));
    assert.deepEqual(way().map((n) => n.props.href), ['/components?component=phppgadmin']);
    assert.ok(textOf(way()[0]).includes(trDbManager['dbm.fix.components']));
  } finally { await cleanup(); }
  for (const [why, block] of [
    ['no PHP tool installed (the panel sends null)', entry({ listening: true, can_turn_on: false, state: null, php_tools_note: null })],
    ['an earlier answer without the field', entry({ listening: true, can_turn_on: false, state: null })],
    ['not words', entry({ listening: true, can_turn_on: false, state: null, php_tools_note: 'phpMyAdmin' })],
  ]) {
    try {
      serve();
      globalThis.page.services = withPHPTools(block, []);
      await render(React.createElement(DBManagerServerOffer));
      assert.equal(note().length, 0, why);
      assert.equal(way().length, 0, why);
    } finally { await cleanup(); }
  }
});
