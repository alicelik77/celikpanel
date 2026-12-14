import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

// Database tool join, slice S3, fix round 2 (decision 1): the panel never lets port 1925 in by itself. The
// administrator's firewall note says what is seen and offers the action beside it: "Let port 1925 in" (one POST of
// CelikPanel's firewall sync, busy until the answer, then the state is read again; no reload, no browser dialog) or
// the Firewall page (a link). A customer and a reseller receive neither (the panel sends no note to them).
// Test values only.
//
// Yöneticinin güvenlik duvarı notu ve yanındaki eylem; müşteri ve bayi hiçbirini görmez.

const stub = dataModule(`
  import React from '${reactURL}';
  export const ExternalLink = () => null, Power = () => null, AlertTriangle = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: globalThis.page?.locale ?? 'en' });
  export const useNavigate = () => () => {};
  export const Link = (props) => React.createElement('a', { href: props.to, 'data-dbm-fw-action': props['data-dbm-fw-action'] }, props.children);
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
const { DBManagerToolBlock, useDbmToolState } = await import(shared.compile('components/dbmanager/DBManagerCard.tsx', { '/DBManagerStatus': statusURL }));
const { DBManagerEntryLines } = await import(shared.compile('components/dbmanager/DBManagerEntryLines.tsx', { '/DBManagerStatus': statusURL }));
const { enDbManager } = await import(enURL);
const { trDbManager } = await import(trURL);
const { decodeDbmEntry, decodeDbmToolState } = await import(stateURL);

// The panel's own notes (cmd/panel/dbmanager_turning.go dbmFirewallLetInWords, dbmFirewallLeftInWords).
const LET_IN = {
  en: "The database tool is on, but CelikPanel's firewall does not let port 1925 in, so browsers cannot reach it. Press 'Let port 1925 in'.",
  tr: "Veritabanı aracı çalışıyor, ama CelikPanel'in güvenlik duvarı 1925 portuna izin vermiyor; bu yüzden tarayıcılar araca ulaşamıyor. '1925 portuna izin ver' düğmesine basın.",
};
const LEFT_IN = {
  en: "The database tool's door is closed, but CelikPanel's firewall still lets port 1925 in. The panel does not change the firewall by itself here, so that changes made to it on this server are kept. Apply CelikPanel's rules on the Firewall page; then port 1925 is closed.",
  tr: "Veritabanı aracının kapısı kapalı, ama CelikPanel'in güvenlik duvarı hâlâ 1925 portuna izin veriyor. Bu sunucuda güvenlik duvarında yapılan değişiklikler korunsun diye panel burada onu kendiliğinden değiştirmez. Güvenlik duvarı sayfasında CelikPanel'in kurallarını uygulayın; o zaman 1925 portu kapanır.",
};
const PORT_IN_USE = { code: 'DBM_PORT_IN_USE', kind: 'verified', who: 'administrator', next: 'free_port', words: { en: 'EN words of DBM_PORT_IN_USE', tr: 'TR sözleri DBM_PORT_IN_USE' } };
const tool = (more = {}) => ({ offered: true, listening: true, turning: '', can_turn_on: false, state: null, idle_hint: false, firewall_note: null, firewall_action: '', ...more });
const answer = (toolMore) => ({ tool: tool(toolMore), databases: [] });

let tree;
const settled = async () => { for (let i = 0; i < 6; i++) await new Promise((resolve) => setImmediate(resolve)); };

// postAnswer: what the action's POST answers (a Response, or a promise the test resolves; 'throw' for no answer).
function serve({ locale = 'en', toolState, postAnswer } = {}) {
  globalThis.page = { locale, calls: [], toolState, postAnswer, operation: { requests: [], locked: false, failure: null, startInstall: async () => false }, services: null };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, visibilityState: 'visible' };
  globalThis.window = { location: { origin: 'https://panel.example.test', hostname: 'panel.example.test' }, open: () => null,
    confirm: () => { throw new Error('a browser dialog'); }, alert: () => { throw new Error('a browser dialog'); } };
  globalThis.fetch = async (url, init = {}) => {
    const method = init.method || 'GET';
    globalThis.page.calls.push({ method, url, body: init.body });
    if (method === 'GET' && /\/databases\/tool-state$/.test(url)) return Response.json(globalThis.page.toolState);
    if (method === 'POST' && url === '/api/v1/metrics/dbtools-port') {
      const reply = await globalThis.page.postAnswer;
      if (reply === 'throw') throw new TypeError('network');
      return reply;
    }
    return Response.json({ error: 'no such route' }, { status: 404 });
  };
}

function Card({ domainId, isAdmin }) {
  const read = useDbmToolState(domainId, true);
  return React.createElement(DBManagerToolBlock, { domainId, read, isAdmin });
}

async function render(element) {
  await act(async () => { tree = Renderer.create(element); await settled(); });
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
const actionOf = (kind) => tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-fw-action'] === kind);
const posts = () => globalThis.page.calls.filter((c) => c.method === 'POST');
const reads = (domainId) => globalThis.page.calls.filter((c) => c.url === `/api/v1/domains/${domainId}/databases/tool-state`).length;

test('the door listens and the firewall does not let 1925 in: the administrator reads it beside ready and presses "Let port 1925 in" once', async () => {
  try {
    let release;
    serve({ toolState: answer({ firewall_note: LET_IN, firewall_action: 'let_port_in' }), postAnswer: new Promise((resolve) => { release = resolve; }) });
    await render(React.createElement(Card, { domainId: 701, isAdmin: true }));
    assert.ok(text().includes(LET_IN.en));
    const [button] = actionOf('let_port_in');
    assert.equal(button.type, 'button');
    assert.ok(textOf(button).includes(enDbManager['dbm.fw.letIn']));
    const before = reads(701);
    let pressed;
    await act(async () => { pressed = button.props.onClick({}); await settled(); });
    // Working: one request, the button busy and disabled until the answer.
    assert.equal(posts().length, 1);
    assert.deepEqual(JSON.parse(posts()[0].body), { action: 'dbmanager_firewall' });
    assert.equal(actionOf('let_port_in')[0].props.disabled, true);
    await act(async () => { await actionOf('let_port_in')[0].props.onClick({}); await settled(); });
    assert.equal(posts().length, 1, 'a second press while it works sends nothing');
    // The panel lets it in: the state is read again and the note goes.
    globalThis.page.toolState = answer({});
    release(Response.json({ state: 'listening' }));
    await act(async () => { await pressed; await settled(); });
    assert.ok(reads(701) > before, 'read again after the action');
    assert.equal(text().includes(LET_IN.en), false);
    assert.equal(actionOf('let_port_in').length, 0);
  } finally { await cleanup(); }
});

test('a refused or unanswered "Let port 1925 in" says so in the interface language and reads the state again', async () => {
  for (const [reply, key] of [[Response.json({ code: 'DBMANAGER_FIREWALL_FAILED' }, { status: 502 }), 'dbm.fw.letInFailed'], ['throw', 'dbm.fw.noAnswer']]) {
    try {
      serve({ locale: 'tr', toolState: answer({ firewall_note: LET_IN, firewall_action: 'let_port_in' }), postAnswer: reply });
      await render(React.createElement(Card, { domainId: 702, isAdmin: true }));
      assert.ok(text().includes(LET_IN.tr) && textOf(actionOf('let_port_in')[0]).includes(trDbManager['dbm.fw.letIn']));
      const before = reads(702);
      await act(async () => { await actionOf('let_port_in')[0].props.onClick({}); await settled(); });
      assert.ok(text().includes(trDbManager[key]), key);
      assert.ok(reads(702) > before, key);
      assert.equal(actionOf('let_port_in')[0].props.disabled, false, key);
    } finally { await cleanup(); }
  }
});

test('a closed door with 1925 still let in: the note names the Firewall page, as a link; nothing is sent', async () => {
  try {
    serve({ toolState: answer({ listening: false, state: PORT_IN_USE, firewall_note: LEFT_IN, firewall_action: 'firewall_page' }) });
    await render(React.createElement(Card, { domainId: 703, isAdmin: true }));
    assert.ok(text().includes(LEFT_IN.en));
    const [link] = actionOf('firewall_page');
    assert.equal(link.type, 'a');
    assert.equal(link.props.href, '/security#firewall');
    assert.ok(textOf(link).includes(enDbManager['dbm.fw.firewallPage']));
    assert.equal(actionOf('let_port_in').length, 0);
    assert.equal(posts().length, 0);
  } finally { await cleanup(); }
});

test('a customer or reseller draws neither note nor action, even from an answer that carried them', async () => {
  // The block is drawn for them (a hint, or a state line), so only the note's own gate keeps the note away.
  for (const [more, note] of [
    [{ idle_hint: true, firewall_note: LET_IN, firewall_action: 'let_port_in' }, LET_IN],
    [{ listening: false, state: PORT_IN_USE, firewall_note: LEFT_IN, firewall_action: 'firewall_page' }, LEFT_IN],
  ]) {
    try {
      serve({ toolState: answer(more) });
      await render(React.createElement(Card, { domainId: 704, isAdmin: false }));
      assert.ok(text().length > 0, 'the block is drawn for the reader');
      assert.equal(text().includes(note.en), false);
      assert.equal(actionOf('let_port_in').length + actionOf('firewall_page').length, 0);
    } finally { await cleanup(); }
  }
});

test('the Components entry offers the same action beside its note', async () => {
  const block = {
    carried_version: '0.1.0-beta.2', carried: true, screens: true, listening: true, turning: '', can_turn_on: false, state: null, protection: null,
    findings: [], owed: [], firewall_note: LET_IN, firewall_action: 'let_port_in', removal_note: null, services_line: { en: 'Listening on port 1925.', tr: '1925 portunda dinliyor.' },
  };
  try {
    serve({ postAnswer: Response.json({ state: 'listening' }) });
    await render(React.createElement(DBManagerEntryLines, { entry: block }));
    assert.ok(text().includes(LET_IN.en));
    await act(async () => { await actionOf('let_port_in')[0].props.onClick({}); await settled(); });
    assert.equal(posts().length, 1);
  } finally { await cleanup(); }
  try {
    serve();
    await render(React.createElement(DBManagerEntryLines, { entry: { ...block, firewall_note: LEFT_IN, firewall_action: 'firewall_page' } }));
    assert.equal(actionOf('firewall_page')[0].props.href, '/security#firewall');
  } finally { await cleanup(); }
});

test('the note’s action decodes to the two the panel names; anything else, or none, offers nothing', () => {
  assert.equal(decodeDbmToolState(answer({ firewall_action: 'let_port_in' })).tool.firewallAction, 'let_port_in');
  assert.equal(decodeDbmToolState(answer({ firewall_action: 'firewall_page' })).tool.firewallAction, 'firewall_page');
  assert.equal(decodeDbmToolState(answer({ firewall_action: 'open' })).tool.firewallAction, '');
  const earlier = answer({});
  delete earlier.tool.firewall_action;
  assert.equal(decodeDbmToolState(earlier).tool.firewallAction, '');
  assert.equal(decodeDbmEntry({ carried: true, screens: true, listening: true, turning: '', firewall_action: 'let_port_in' }).firewallAction, 'let_port_in');
  // The button's label is the one the panel's note names, in both languages.
  assert.ok(LET_IN.en.includes(`'${enDbManager['dbm.fw.letIn']}'`));
  assert.ok(LET_IN.tr.includes(`'${trDbManager['dbm.fw.letIn']}'`));
});
