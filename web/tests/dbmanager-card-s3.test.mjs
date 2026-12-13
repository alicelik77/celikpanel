import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import {
  compileSource, dataModule, dbManagerPasswordEnURL, dbManagerPasswordTrURL, reactURL, remoteURL, sharedLayer,
} from './fixtures/shared-layer.mjs';

// Database tool join, slice S3: a database's Open and its states on a domain's Databases section
// (src/components/dbmanager/DBManagerCard.tsx, DBManagerStatus.tsx; the panel side is the card read
// GET /api/v1/domains/{id}/databases/tool-state and the pass POST …/{db}/tool-pass). The card, its
// state lines, the shared read layer (lib/remote.ts), the decoders, the Open's helper and the words are the
// real ones; the router's link, the component operation and the password window are stand-ins. Test values
// only: no pass here looks like a real one.
//
// Bir veritabanının Aç düğmesi ve durumları: kart, durum satırları, okuma katmanı, çözücüler, açma yardımcısı ve
// sözler gerçektir; bağlantı, bileşen işlemi ve parola penceresi vekildir.

// A pass's 30-second bound must not hold the test process open after the last test.
const realSetTimeout = globalThis.setTimeout;
globalThis.setTimeout = (fn, ms, ...rest) => {
  const timer = realSetTimeout(fn, ms, ...rest);
  if (ms >= 10_000) timer.unref?.();
  return timer;
};

const stub = dataModule(`
  import React from '${reactURL}';
  export const ExternalLink = () => null, Power = () => null, AlertTriangle = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: globalThis.page?.locale ?? 'en' });
  export const useNavigate = () => () => {};
  export const Link = (props) => React.createElement('a', { href: props.to, 'data-dbm-fix': props['data-dbm-fix'] }, props.children);
  export const componentName = (id) => 'component:' + id;
  export const useComponentOperation = () => globalThis.page.operation;
  export const DatabaseUserPassword = (props) => {
    globalThis.page.passwordWindows.push(props);
    return React.createElement('div', { 'data-password-window': props.url });
  };
`);
const unexpected = (file) => (specifier) => { throw new Error(`${file} imports ${specifier}`); };
const stateURL = compileSource('lib/dbManagerState.ts', unexpected('lib/dbManagerState.ts'));
const openURL = compileSource('lib/dbManagerOpen.ts', (specifier) => (specifier === './dbManagerState' ? stateURL : unexpected('lib/dbManagerOpen.ts')(specifier)));
const enURL = compileSource('i18n/dbManager/en.ts', unexpected('i18n/dbManager/en.ts'));
const trURL = compileSource('i18n/dbManager/tr.ts', unexpected('i18n/dbManager/tr.ts'));
const wordsURL = compileSource('i18n/dbManager.ts', (specifier) => (specifier === './dbManager/en' ? enURL : specifier === './dbManager/tr' ? trURL : unexpected('i18n/dbManager.ts')(specifier)));
const shared = sharedLayer(stub, { '/lib/dbManagerState': stateURL, '/lib/dbManagerOpen': openURL, '/i18n/dbManager': wordsURL });
const statusURL = shared.compile('components/dbmanager/DBManagerStatus.tsx');
const cardURL = shared.compile('components/dbmanager/DBManagerCard.tsx', { '/DBManagerStatus': statusURL });
const { DBManagerOpen, DBManagerToolBlock, useDbmToolState } = await import(cardURL);
const { invalidate } = await import(remoteURL);
const { enDbManager } = await import(enURL);
const { trDbManager } = await import(trURL);
const { enDbManagerPassword } = await import(dbManagerPasswordEnURL);
const { trDbManagerPassword } = await import(dbManagerPasswordTrURL);

const HOST = 'panel.example.test';
const ACTION = `https://${HOST}:1925/.celikpanel/enter`;
const PASS = 'test-pass-value';

// Every answer here is one the panel gives (integration of slice S3): the states' code, kind, who and next are the
// panel's table (cmd/panel/dbmanager_states.go), and a customer reads "none" where someone else acts (dbmStateOf).
// Only the sentences stand in for the panel's own. A row's own state (a refusal the panel keeps for the card, an
// unusable target) differs from row to row only while the tool itself has none.
const META = {
  DBM_NO_PASSWORD: ['prerequisite', 'person', 'enter_current_password'],
  DBM_ENGINE_SOCKET: ['verified', 'administrator', 'services_steps'],
  DBM_ENGINE_DOWN: ['verified', 'administrator', 'start_engine'],
  DBM_NO_ENGINE: ['prerequisite', 'administrator', 'install_engine'],
  DBM_TEMPLATE_CHANGED: ['verified', 'administrator', 'components'],
  DBM_NOT_LOCAL: ['prerequisite', 'nobody', 'none'],
  DBM_PRIVILEGED_USER: ['verified', 'person', 'give_own_user'],
  DBM_SUSPENDED: ['prerequisite', 'reseller_or_administrator', 'unsuspend'],
  DBM_LIFE_TOO_SHORT: ['prerequisite', 'person', 'sign_in_again'],
  DBM_OFF: ['prerequisite', 'administrator', 'turn_on'],
  DBM_NO_SCREENS: ['prerequisite', 'administrator', 'install_release'],
  DBM_STARTING: ['prerequisite', 'nobody', 'wait'],
};
const ACTS_ELSEWHERE = new Set(['administrator', 'server_owner', 'reseller_or_administrator']);
const words = (code) => ({ en: `EN words of ${code}`, tr: `TR sözleri ${code}` });
const state = (code, { admin = true } = {}) => {
  const [kind, who, next] = META[code];
  return { code, kind, who, next: !admin && ACTS_ELSEWHERE.has(who) ? 'none' : next, words: words(code) };
};
const tool = (more = {}) => ({ offered: true, listening: true, turning: '', can_turn_on: false, state: null, idle_hint: true, firewall_note: null, ...more });
const row = (id, more = {}) => ({ database_id: id, engine: 'mariadb', user: `user_${id}`, database_user_id: 100 + id, open: true, state: null, ...more });
const closed = (id, st, more = {}) => row(id, { open: false, state: st, ...more });
const answer = (toolMore, rows) => ({ tool: tool(toolMore), databases: rows });

// --- Mounting --------------------------------------------------------------------------------
let tree;
const settled = async () => { for (let i = 0; i < 6; i++) await new Promise((resolve) => setImmediate(resolve)); };
const stateURLOf = (domainId) => `/api/v1/domains/${domainId}/databases/tool-state`;

function serve({ locale = 'en', toolState, pass } = {}) {
  globalThis.page = {
    locale, calls: [], passwordWindows: [], currentPasswordWindows: [], toolState, pass,
    operation: { locked: false, checking: false, failure: null, startInstall: async () => true },
    opened: [],
  };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, visibilityState: 'visible' };
  globalThis.window = {
    location: { origin: `https://${HOST}`, hostname: HOST },
    // A blocked window: the pass is still asked, and the card offers its own button.
    open: (url, target) => { globalThis.page.opened.push([url, target]); return null; },
  };
  globalThis.fetch = async (url, init = {}) => {
    const method = init.method || 'GET';
    globalThis.page.calls.push({ method, url, body: init.body });
    if (method === 'GET' && /\/databases\/tool-state$/.test(url)) {
      const value = globalThis.page.toolState;
      return typeof value === 'function' ? value() : Response.json(value);
    }
    if (method === 'POST' && /\/tool-pass$/.test(url)) return globalThis.page.pass();
    return Response.json({ error: 'no such route' }, { status: 404 });
  };
}

function Card({ domainId, isAdmin, enabled = true, ids, readOnly = false }) {
  const read = useDbmToolState(domainId, enabled);
  if (!enabled) return null;
  return React.createElement('div', null,
    React.createElement(DBManagerToolBlock, { domainId, read, isAdmin }),
    ids.map((id) => React.createElement(DBManagerOpen, { key: id, domainId, databaseId: id, name: `db_${id}`, read, isAdmin, readOnly })));
}

async function mount(props, served) {
  serve(served);
  await act(async () => { tree = Renderer.create(React.createElement(Card, props)); await settled(); });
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
const count = (needle) => text().split(needle).length - 1;
const opens = () => tree.root.findAll((node) => node.type === 'button' && node.props['data-dbm-open'] !== undefined);
const rowOf = (id) => tree.root.find((node) => typeof node.type === 'string' && node.props['data-dbm-row'] === id);
const fixesIn = (node) => node.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-fix'] !== undefined)
  .map((n) => (n.type === 'a' ? `link ${n.props.href}` : n.props['data-dbm-fix']));
const press = async (node) => { await act(async () => { await node.props.onClick?.({}); await settled(); }); };
const reads = (domainId) => globalThis.page.calls.filter((call) => call.method === 'GET' && call.url === stateURLOf(domainId)).length;

// --- Item 2: the Open on a database's row ----------------------------------------------------------

test('Open is drawn only for a database the read names, pressable exactly when the panel says so', async () => {
  try {
    await mount({ domainId: 501, isAdmin: false, ids: [11, 12, 13] }, {
      toolState: answer({}, [row(11), closed(12, state('DBM_NO_PASSWORD', { admin: false }))]),
    });
    assert.equal(reads(501), 1, 'one read for the whole section');
    assert.deepEqual(opens().map((b) => [b.props['data-dbm-open'], b.props.disabled]), [['open', false], ['closed', true]]);
    assert.equal(rowOf(11).findAll((n) => n.props['data-dbm-open'] !== undefined && n.type === 'button')[0].props['aria-label'], 'Open db_11 in the database tool');
    assert.equal(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-row'] === 13).length, 0, 'a database the read does not name gets no Open');
    // The 4-hour sentence once, in the tool's line; the hint under each database's Open.
    assert.equal(count(enDbManager['dbm.idle']), 1);
    assert.equal(count(enDbManager['dbm.hint']), 2);
    assert.equal(rowOf(11).findAll((n) => typeof n.type === 'string' && n.props['data-dbm-hint'] !== undefined).length, 1);
    // The closed row says why, beside its Open, and its button points at that sentence.
    assert.equal(count('EN words of DBM_NO_PASSWORD'), 1);
    assert.equal(opens()[1].props['aria-describedby'], 'dbm-row-12 dbm-row-12-hint');
    assert.equal(opens()[0].props['aria-describedby'], 'dbm-row-11-hint');
  } finally { await cleanup(); }
});

test('a build without the tool draws nothing of it; an answer that is not the contract is "could not be read", never a closed Open', async () => {
  // A build without the screens, as the panel answers it: not offered, the "no screens" state on the tool and on
  // every row (the integration's fix: a row's state is null exactly when its Open is pressable), for the
  // administrator and for a customer.
  for (const admin of [true, false]) {
    try {
      const none = state('DBM_NO_SCREENS', { admin });
      await mount({ domainId: 502, isAdmin: admin, ids: [21] }, { toolState: answer({ offered: false, listening: false, idle_hint: false, state: none }, [closed(21, none)]) });
      assert.equal(opens().length, 0);
      assert.equal(text(), '');
    } finally { await cleanup(); }
  }
  try {
    // Not an answer the panel gives: open:false with no state breaks the contract (state is null exactly when Open
    // is pressable), and the decoder says "could not be read".
    await mount({ domainId: 503, isAdmin: true, ids: [21] }, { toolState: answer({}, [row(21, { open: false })]) });
    assert.equal(opens().length, 0);
    assert.ok(text().includes(enDbManager['dbm.unread']));
  } finally { await cleanup(); }
  try {
    // Not an answer the panel gives: a state whose words are missing is not drawn as an empty sentence.
    await mount({ domainId: 504, isAdmin: true, ids: [21] }, { toolState: answer({}, [closed(21, { ...state('DBM_NOT_LOCAL'), words: { en: 'only English' } })]) });
    assert.equal(opens().length, 0);
    assert.ok(text().includes(enDbManager['dbm.unread']));
  } finally { await cleanup(); }
});

test('the tool’s line is drawn only when it has something to say; the hint stays under each Open', async () => {
  try {
    await mount({ domainId: 520, isAdmin: false, ids: [15] }, { toolState: answer({ idle_hint: false }, [row(15)]) });
    assert.equal(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-tool'] !== undefined).length, 0);
    assert.equal(count(enDbManager['dbm.title']), 0);
    assert.equal(count(enDbManager['dbm.hint']), 1);
    assert.deepEqual(opens().map((b) => b.props.disabled), [false]);
  } finally { await cleanup(); }
});

test('a team member reads nothing of the tool and sees nothing of it', async () => {
  try {
    await mount({ domainId: 505, isAdmin: false, enabled: false, ids: [31] }, { toolState: answer({}, [row(31)]) });
    assert.equal(reads(505), 0);
    assert.equal(text(), '');
  } finally { await cleanup(); }
  // The section passes the team member's flag to the read and draws neither part for them.
  const card = readFileSync(new URL('../src/components/DomainDatabaseManager.tsx', import.meta.url), 'utf8');
  assert.match(card, /useDbmToolState\(domainId, !isAdditionalUser\)/);
  assert.match(card, /\{!isAdditionalUser && <DBManagerToolBlock /);
  assert.match(card, /\{!isAdditionalUser && \(\s*<DBManagerOpen /);
});

test('the panel’s sentence is shown in the interface language, the tool’s state once; the administrator gets the offer, a customer only the sentence', async () => {
  const off = state('DBM_OFF');
  try {
    await mount({ domainId: 506, isAdmin: true, ids: [41, 42] }, {
      locale: 'tr', toolState: answer({ listening: false, can_turn_on: true, state: off }, [closed(41, off), closed(42, off)]),
    });
    assert.equal(count('TR sözleri DBM_OFF'), 1, 'said once, in the tool’s line');
    assert.equal(count('EN words of DBM_OFF'), 0);
    // Fix round 4: while the tool is not on, the rows have no Open and no hint; the tool's line says it once.
    assert.deepEqual(opens(), []);
    assert.ok(text().includes(trDbManager['dbm.title']) && !text().includes(trDbManager['dbm.hint']));
    const turnOn = tree.root.findAll((n) => n.type === 'button' && n.props['data-dbm-fix'] === 'turn_on');
    assert.equal(turnOn.length, 1);
    assert.ok(textOf(turnOn[0]).includes(trDbManager['dbm.offer.button']));
  } finally { await cleanup(); }
  try {
    // What the panel gives a customer while the tool is off: nothing to do, no switch.
    const customerOff = state('DBM_OFF', { admin: false });
    assert.equal(customerOff.next, 'none');
    await mount({ domainId: 507, isAdmin: false, ids: [41] }, { toolState: answer({ listening: false, state: customerOff }, [closed(41, customerOff)]) });
    assert.equal(count('EN words of DBM_OFF'), 1);
    assert.equal(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-fix'] !== undefined).length, 0);
  } finally { await cleanup(); }
});

// The rows' own states, as the panel gives them to the administrator (admin) or a customer.
const fixRows = (admin) => [
  closed(51, state('DBM_NO_PASSWORD', { admin })),
  closed(52, state('DBM_ENGINE_SOCKET', { admin })),
  closed(53, state('DBM_ENGINE_DOWN', { admin }), { engine: 'postgresql' }),
  closed(54, state('DBM_NO_ENGINE', { admin })),
  closed(55, state('DBM_TEMPLATE_CHANGED', { admin })),
  closed(56, state('DBM_NOT_LOCAL', { admin })),
  closed(57, state('DBM_PRIVILEGED_USER', { admin })),
  closed(58, state('DBM_SUSPENDED', { admin })),
  closed(59, state('DBM_LIFE_TOO_SHORT', { admin })),
];
const FIX_ROWS = fixRows(true);

test('each action the page has a button for draws it; any other action draws none and the sentence stays', async () => {
  try {
    await mount({ domainId: 509, isAdmin: true, ids: FIX_ROWS.map((r) => r.database_id) }, { toolState: answer({}, FIX_ROWS) });
    const seen = Object.fromEntries(FIX_ROWS.map((r) => [r.database_id, fixesIn(rowOf(r.database_id))]));
    assert.deepEqual(seen, {
      51: ['enter_current_password', 'set_new_password'],
      52: ['link /components?component=dbmanager'],
      53: ['link /components/postgresql'],
      54: ['link /components'],
      55: ['link /components?component=dbmanager'],
      56: [], 57: [], 58: [], 59: [],
    });
    for (const r of FIX_ROWS) assert.equal(count(r.state.words.en), 1, r.state.code);
    assert.ok(textOf(rowOf(53)).includes('Open the PostgreSQL page'));
    assert.ok(textOf(rowOf(52)).includes(enDbManager['dbm.fix.components']));
  } finally { await cleanup(); }
  try {
    // A customer reads the same rows as the panel gives them to a customer: only the password fix is theirs.
    await mount({ domainId: 510, isAdmin: false, ids: FIX_ROWS.map((r) => r.database_id) }, { toolState: answer({}, fixRows(false)) });
    const fixes = FIX_ROWS.flatMap((r) => fixesIn(rowOf(r.database_id)));
    assert.deepEqual(fixes, ['enter_current_password', 'set_new_password']);
  } finally { await cleanup(); }
});

// Design G.3 (13 December 2026): a user whose password the panel does not keep is offered "Enter current password"
// first, and under it, smaller, "set a new password" with its warning; the first opens the panel's own window for the
// row's own user, and a kept password reads the card's state again (Open works without a reload).
test('Enter current password opens its window for the row’s own user; a kept password reads the state again', async () => {
  for (const locale of ['en', 'tr']) {
    try {
      await mount({ domainId: 515, isAdmin: false, ids: [51] }, { locale, toolState: answer({}, [FIX_ROWS[0]]) });
      const words = locale === 'tr' ? trDbManagerPassword : enDbManagerPassword;
      const offer = tree.root.find((n) => n.type === 'button' && n.props['data-dbm-fix'] === 'enter_current_password');
      assert.equal(textOf(offer.children), words['dbmpw.offer']);
      assert.equal(count(words['dbmpw.second']), 1, 'the second offer once, with its warning');
      assert.equal(textOf(tree.root.find((n) => n.type === 'button' && n.props['data-dbm-fix'] === 'set_new_password').children),
        (locale === 'tr' ? trDbManager : enDbManager)['dbm.fix.setNewPassword']);
      await press(offer);
      assert.equal(globalThis.page.currentPasswordWindows.length >= 1, true, 'the window is opened');
      const window = globalThis.page.currentPasswordWindows.at(-1);
      assert.deepEqual([window.domainId, window.databaseId, window.userId, window.user, window.isAdmin], [515, 51, 151, 'user_51', false]);
      assert.equal(globalThis.page.passwordWindows.length, 0, 'the set-new-password form is not opened with it');
      // No request is sent by opening the window.
      assert.equal(globalThis.page.calls.filter((call) => call.method === 'POST').length, 0);
      globalThis.page.toolState = answer({}, [row(51)]);
      const before = reads(515);
      await act(async () => { window.onKept(); await settled(); });
      assert.equal(reads(515), before + 1, 'the state is read again after a kept password');
      assert.deepEqual(opens().map((b) => b.props.disabled), [false]);
      assert.equal(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-offer'] !== undefined).length, 0, 'the offer goes with the state');
    } finally { await cleanup(); }
  }
  try {
    // A read-only view offers neither.
    await mount({ domainId: 516, isAdmin: false, ids: [51], readOnly: true }, { toolState: answer({}, [FIX_ROWS[0]]) });
    assert.equal(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-offer'] !== undefined).length, 0);
  } finally { await cleanup(); }
});

test('Set a new password opens the existing window for the row’s own user; the state is read again after it', async () => {
  try {
    await mount({ domainId: 511, isAdmin: false, ids: [51] }, { toolState: answer({}, [FIX_ROWS[0]]) });
    await press(tree.root.find((n) => n.type === 'button' && n.props['data-dbm-fix'] === 'set_new_password'));
    assert.equal(globalThis.page.passwordWindows.length, 1);
    const window = globalThis.page.passwordWindows[0];
    assert.equal(window.url, '/api/v1/domains/511/databases/51/users/151/password');
    assert.equal(window.user, 'user_51');
    globalThis.page.toolState = answer({}, [row(51)]);
    const before = reads(511);
    await act(async () => { window.onSettled(); await settled(); });
    assert.equal(reads(511), before + 1);
    assert.deepEqual(opens().map((b) => b.props.disabled), [false]);
    assert.equal(count('EN words of DBM_NO_PASSWORD'), 0);
  } finally { await cleanup(); }
  try {
    // A read-only view (a stale list, a closed right) shows the sentence without the button.
    await mount({ domainId: 512, isAdmin: false, ids: [51], readOnly: true }, { toolState: answer({}, [FIX_ROWS[0]]) });
    assert.deepEqual(fixesIn(rowOf(51)), []);
    assert.equal(count('EN words of DBM_NO_PASSWORD'), 1);
  } finally { await cleanup(); }
});

test('the list refreshes by itself after a database or component change; other changes read nothing', async () => {
  try {
    await mount({ domainId: 513, isAdmin: true, ids: [61] }, { toolState: answer({}, [row(61)]) });
    let before = reads(513);
    await act(async () => { invalidate('databases'); await settled(); });
    assert.equal(reads(513), before + 1);
    before = reads(513);
    await act(async () => { invalidate('components'); await settled(); });
    assert.equal(reads(513), before + 1);
    before = reads(513);
    await act(async () => { invalidate('domains'); await settled(); });
    assert.equal(reads(513), before);
    // Reading never sends anything else.
    assert.deepEqual([...new Set(globalThis.page.calls.map((c) => c.method))], ['GET']);
  } finally { await cleanup(); }
});

test('a "wait" state is read again on a bounded clock, then the person reads it once more with a button', async (t) => {
  // Date too (fix round 4): the half-minute follow keeps at most one read per five seconds by the clock.
  t.mock.timers.enable({ apis: ['setInterval', 'setTimeout', 'Date'], now: Date.now() });
  try {
    const waiting = state('DBM_STARTING');
    serve({ toolState: answer({ state: waiting, listening: false }, [closed(71, waiting)]) });
    await act(async () => { tree = Renderer.create(React.createElement(Card, { domainId: 514, isAdmin: true, ids: [71] })); for (let i = 0; i < 6; i++) await new Promise((r) => setImmediate(r)); });
    const tick = async (ms) => { await act(async () => { t.mock.timers.tick(ms); for (let i = 0; i < 6; i++) await new Promise((r) => setImmediate(r)); }); };
    assert.equal(reads(514), 1);
    assert.equal(count('EN words of DBM_STARTING'), 1);
    await tick(4_000);
    assert.equal(reads(514), 2, 'read again after four seconds');
    await tick(4_000);
    assert.equal(reads(514), 3);
    // Two minutes in all, then no more reads by themselves.
    await tick(120_000);
    const atEnd = reads(514);
    assert.ok(atEnd <= 31, `at most one read per four seconds (${atEnd})`);
    // After the bound only the half-minute follow of a visible tab reads (fix round 4): at 150 s and 180 s.
    await tick(30_000);
    await tick(30_000);
    assert.equal(reads(514), atEnd + 2, 'only the half-minute reads after the bound');
    assert.ok(text().includes(enDbManager['dbm.waitOver']));
    const again = tree.root.find((n) => n.type === 'button' && n.props['data-dbm-check-again'] !== undefined);
    assert.ok(textOf(again).includes(enDbManager['dbm.checkAgain']));
    globalThis.page.toolState = answer({}, [row(71)]);
    await press(again);
    for (let i = 0; i < 6; i++) await act(async () => { await new Promise((r) => setImmediate(r)); });
    assert.equal(reads(514), atEnd + 3, 'Check again reads once');
    assert.deepEqual(opens().map((b) => b.props.disabled), [false]);
  } finally {
    await cleanup();
    t.mock.timers.reset();
  }
});

// --- The press -----------------------------------------------------------------------------------

const passAnswer = () => Response.json({ action: ACTION, pass: PASS, expires_in: 60 });

function fakePanelDocument() {
  const doc = {
    submitted: [], visibilityState: 'visible', addEventListener() {}, removeEventListener() {},
    createElement(tag) {
      const node = { tag, children: [], attrs: {}, removed: false, appendChild(child) { node.children.push(child); }, setAttribute(n, v) { node.attrs[n] = v; }, remove() { node.removed = true; } };
      if (tag === 'form') node.submit = () => doc.submitted.push({ method: node.method, action: node.action, target: node.target, rel: node.attrs.rel, fields: node.children.map((f) => [f.type, f.name, f.value]) });
      return node;
    },
  };
  doc.body = { children: [], appendChild(child) { doc.body.children.push(child); } };
  return doc;
}

test('a blocked window: the pass is asked in the panel’s language and the row offers its own button, which posts once and forgets the pass', async () => {
  try {
    await mount({ domainId: 515, isAdmin: false, ids: [81] }, { locale: 'tr', toolState: answer({}, [row(81)]), pass: passAnswer });
    await press(opens()[0]);
    assert.deepEqual(globalThis.page.opened, [['/api/v1/dbmanager/opening', '_blank']]);
    const asked = globalThis.page.calls.filter((c) => c.method === 'POST');
    assert.deepEqual(asked.map((c) => [c.url, c.body]), [['/api/v1/domains/515/databases/81/tool-pass', '{"language":"tr"}']]);
    assert.ok(text().includes(trDbManager['dbm.blocked']));
    assert.ok(!text().includes(PASS), 'the pass is never drawn');
    const button = tree.root.find((n) => n.type === 'button' && n.props['data-dbm-fallback-button'] !== undefined);
    assert.ok(textOf(button).includes(trDbManager['dbm.blockedButton']));
    const doc = fakePanelDocument();
    globalThis.document = doc;
    const before = reads(515);
    await press(button);
    // The watch for the page's policy lasts a moment and a half.
    await act(async () => { await new Promise((r) => realSetTimeout(r, 1_700)); await settled(); });
    assert.deepEqual(doc.submitted, [{ method: 'post', action: ACTION, target: '_blank', rel: 'noopener noreferrer', fields: [['hidden', 't', PASS]] }]);
    assert.equal(tree.root.findAll((n) => n.type === 'button' && n.props['data-dbm-fallback-button'] !== undefined).length, 0, 'the pass is spent');
    assert.equal(reads(515), before + 1);
  } finally { await cleanup(); }
});

test('a refusal says the panel’s state beside the row and reads the state again; known codes and silence have their sentences', async () => {
  try {
    const refusal = state('DBM_ENGINE_DOWN');
    await mount({ domainId: 516, isAdmin: true, ids: [91] }, {
      toolState: answer({}, [row(91)]),
      pass: () => Response.json({ error: refusal.words.en, code: 'DBM_ENGINE_DOWN', state: refusal }, { status: 409 }),
    });
    const before = reads(516);
    await press(opens()[0]);
    assert.equal(count('EN words of DBM_ENGINE_DOWN'), 1);
    assert.deepEqual(fixesIn(rowOf(91)), ['link /components/mariadb']);
    assert.equal(reads(516), before + 1);
    assert.equal(opens()[0].props['aria-describedby'], 'dbm-row-91 dbm-row-91-hint');
  } finally { await cleanup(); }
  for (const [pass, sentence] of [
    [() => Response.json({ error: 'too many', code: 'DBTOOLS_TOO_MANY_PASSES' }, { status: 429 }), 'dbm.tooMany'],
    [() => Response.json({ error: 'host', code: 'DBTOOLS_HOST_INVALID' }, { status: 400 }), 'dbm.hostInvalid'],
    [() => Response.json({ error: 'no' }, { status: 403 }), 'dbm.refused'],
    [() => { throw new TypeError('offline'); }, 'dbm.noAnswer'],
    [() => Response.json({ action: 'https://elsewhere.example.test:1925/.celikpanel/enter', pass: PASS, expires_in: 60 }), 'dbm.badAnswer'],
  ]) {
    try {
      await mount({ domainId: 517, isAdmin: false, ids: [92] }, { toolState: answer({}, [row(92)]), pass });
      await press(opens()[0]);
      assert.ok(text().includes(enDbManager[sentence]), sentence);
      assert.equal(tree.root.findAll((n) => n.props['data-dbm-sentence'] === sentence && typeof n.type === 'string').length, 1, sentence);
      // Open stays pressable: the next press is the person's.
      assert.equal(opens()[0].props.disabled, false, sentence);
    } finally { await cleanup(); }
  }
});

// --- Fix round 4 of S3 (13 December 2026) ------------------------------------------------------------------------------

test('fix round 4: the card follows the tool by itself while the tab is visible; a read that fails keeps the last state; Open appears only while the tool is on', async (t) => {
  t.mock.timers.enable({ apis: ['setInterval', 'setTimeout', 'Date'], now: Date.now() });
  try {
    const off = state('DBM_OFF', { admin: false });
    serve({ toolState: answer({ listening: false, state: off }, [closed(81, off)]) });
    await act(async () => { tree = Renderer.create(React.createElement(Card, { domainId: 518, isAdmin: false, ids: [81] })); await settled(); });
    const tick = async (ms) => { await act(async () => { t.mock.timers.tick(ms); await settled(); }); };
    assert.equal(reads(518), 1);
    assert.deepEqual(opens(), [], 'no Open while the tool is off');
    assert.ok(!text().includes(enDbManager['dbm.hint']), 'no hint while the tool is off');
    assert.equal(count('EN words of DBM_OFF'), 1, 'the tool’s line says it once');
    // The administrator turns the tool on elsewhere: within half a minute the card shows Open, without a reload.
    globalThis.page.toolState = answer({}, [row(81)]);
    await tick(29_000);
    assert.equal(reads(518), 1);
    await tick(1_000);
    assert.equal(reads(518), 2, 'read again after half a minute');
    assert.deepEqual(opens().map((b) => b.props.disabled), [false]);
    assert.equal(count('EN words of DBM_OFF'), 0);
    // A read that fails keeps what is known; nothing flashes.
    globalThis.page.toolState = () => Response.json({ error: 'down' }, { status: 502 });
    await tick(30_000);
    assert.equal(reads(518), 3);
    assert.deepEqual(opens().map((b) => b.props.disabled), [false]);
    assert.ok(!text().includes(enDbManager['dbm.unread']));
    // Turned off again: the Open and the hint go.
    globalThis.page.toolState = answer({ listening: false, state: off }, [closed(81, off)]);
    await tick(30_000);
    assert.deepEqual(opens(), []);
    assert.equal(globalThis.page.calls.filter((call) => call.method !== 'GET').length, 0, 'following starts nothing');
  } finally {
    await cleanup();
    t.mock.timers.reset();
  }
});
