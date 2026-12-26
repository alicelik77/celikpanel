import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import test, { afterEach, beforeEach } from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, replaceLazyImport, sharedLayer } from './fixtures/shared-layer.mjs';
import { enVpnPageScreens as en } from '../src/i18n/screens/vpnPage/en.ts';
import { trVpnPageScreens as tr } from '../src/i18n/screens/vpnPage/tr.ts';

// The one VPN page (owner, 26 Dec 2026), mounted with the shipped window,
// refusal reader, lost-answer handling and confirmation, against a stand-in
// server that records every request. No real key: the settings here say so.
// Tek VPN sayfası, isteklerini kaydeden bir vekil sunucuya karşı bağlanır.

const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');
const icons = new Set(['AlertTriangle']);
for (const file of ['VPNPage', 'VPNDeviceWindow']) {
  for (const match of source(`components/${file}.tsx`).matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
    for (const item of match[1].split(',')) icons.add(item.trim());
  }
}
const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const i18n = { locale: 'en', t: (key, vars) => (vars ? key + JSON.stringify(vars) : key) };
  export const useI18n = () => i18n;
  export const useNavigate = () => (to) => { globalThis.page.went.push(to); };
  export const useAuth = () => globalThis.page.auth;
  export const showToast = (...said) => { globalThis.page.toasts.push(said); };
  export const HelpButton = () => null;
  export const PageHeader = ({ title, badge, actions }) => React.createElement('header', null, title, badge, actions);
`);
const shared = sharedLayer(stub);
const require = createRequire(import.meta.url);
const own = {
  '/lib/vpnReach': shared.compile('lib/vpnReach.ts'),
  '/lib/vpnRight': shared.compile('lib/vpnRight.ts'),
  '/OnceOnlyNotice': shared.compile('components/OnceOnlyNotice.tsx'),
};
own['/VPNDeviceWindow'] = replaceLazyImport(shared.compile('components/VPNDeviceWindow.tsx', own), 'qrcode', pathToFileURL(require.resolve('qrcode')).href);
const { VPNPage } = await import(shared.compile('components/VPNPage.tsx', own));

const SETTINGS = '[Interface]\nPrivateKey = NOT-A-REAL-KEY\nAddress = 10.8.0.9/32\n';
const TOKEN = 't'.repeat(32);
const answer = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const admin = { role: 'admin', user: { username: 'admin', features: { vpn: true } } };
const customer = (vpn) => ({ role: 'customer', user: { username: 'ayse', features: { vpn } } });
const running = { installed: true, configured: true, running: true, server_public_key: 'PUBLIC', port: 51820, endpoint: 'vpn.example.test', sync: { in_sync: true }, policy: { network: '10.8.0.0/24', listen_protocol: 'UDP', listen_port: 51820 } };
const device = (over = {}) => ({ id: 1, subscription_id: 1, name: 'phone', last_handshake: 0, rx_bytes: 0, tx_bytes: 0, desired_state: 'active', sync_state: 'applied', ...over });

let server;
let tree;
let intervals;
const real = { fetch: globalThis.fetch, setInterval: globalThis.setInterval, clearInterval: globalThis.clearInterval, now: Date.now, error: console.error };

beforeEach(() => {
  globalThis.window ??= globalThis;
  globalThis.page = { auth: admin, toasts: [], went: [], said: [] };
  globalThis.confirm = () => { throw new Error('a question was asked that the test does not expect'); };
  globalThis.operationEnds = [];
  globalThis.operationSteps = [];
  intervals = new Map();
  let next = 1;
  globalThis.setInterval = (run, ms) => { const id = next++; intervals.set(id, { run, ms }); return id; };
  globalThis.clearInterval = (id) => { intervals.delete(id); };
  console.error = (...args) => { page.said.push(args); };
  server = {
    log: [], bodies: [], status: running, peers: [],
    subscriptions: [{ id: 1, name: 'Unlimited', owner: 'admin' }],
    rights: { 1: [{ product_id: 'vpn', status: 'active' }] },
    // One reply per path, in place of the ordinary one.
    replies: {},
  };
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    const method = init.method ?? 'GET';
    const key = `${method} ${url}`;
    server.log.push(key);
    if (init.body) server.bodies.push([key, JSON.parse(init.body)]);
    const reply = server.replies[key];
    if (reply) return typeof reply === 'function' ? reply(init) : reply;
    const grant = /^POST \/api\/v1\/subscriptions\/(\d+)\/entitlements$/.exec(key);
    if (grant) { server.rights[grant[1]] = [{ product_id: 'vpn', status: 'active' }]; return answer({ success: true }); }
    if (key === 'POST /api/v1/vpn/peers') {
      server.peers = [...server.peers, device({ id: 9, name: JSON.parse(init.body).name, subscription_id: JSON.parse(init.body).subscription_id })];
      return answer({ success: true, id: 9, client_config: SETTINGS, delivery_token: TOKEN });
    }
    if (method === 'POST') return answer({ success: true });
    if (method === 'DELETE') { server.peers = server.peers.filter((peer) => !url.endsWith(`/${peer.id}`)); return answer({ success: true }); }
    if (url === '/api/v1/vpn/status') return answer(server.status);
    if (url === '/api/v1/vpn/peers') return answer({ peers: server.peers });
    if (url === '/api/v1/subscriptions') return answer({ subscriptions: server.subscriptions });
    const rights = /^\/api\/v1\/subscriptions\/(\d+)\/entitlements$/.exec(url);
    if (rights) return answer({ entitlements: server.rights[rights[1]] ?? [] });
    return answer({ error: 'no route' }, 404);
  };
});
afterEach(async () => {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  Object.assign(globalThis, { fetch: real.fetch, setInterval: real.setInterval, clearInterval: real.clearInterval });
  Date.now = real.now;
  console.error = real.error;
  // The private key reached no log and no notice.
  assert.doesNotMatch(JSON.stringify([page.said, page.toasts, page.went, server.log, server.bodies]), /NOT-A-REAL-KEY/);
});

const settle = () => act(async () => { for (let i = 0; i < 4; i++) await new Promise((resolve) => setTimeout(resolve, 5)); });
async function open() {
  await act(async () => { tree = Renderer.create(React.createElement(VPNPage)); });
  await settle();
}
const text = (node = tree.root) => node.children.map((child) => (typeof child === 'string' ? child : text(child))).join(' ');
const has = (part) => text().includes(part);
const buttons = (label) => tree.root.findAll((node) => node.type === 'button' && text(node).includes(label));
const press = async (label, at = 0) => {
  const [found] = buttons(label).slice(at);
  assert.ok(found, `no button "${label}" in: ${text()}`);
  assert.ok(!found.props.disabled, `"${label}" is closed`);
  await act(async () => { found.props.onClick({}); });
  await settle();
};
const nameField = () => tree.root.findAll((node) => node.type === 'input')[0];
const typeName = (name) => act(async () => { nameField().props.onChange({ target: { value: name } }); });
const submit = () => tree.root.findByType('form').props.onSubmit({ preventDefault() {} });
const add = async (name = 'laptop') => {
  await typeName(name);
  await act(async () => { submit(); });
  await settle();
};
const changes = () => server.log.filter((line) => !line.startsWith('GET '));
const GRANT = 'POST /api/v1/subscriptions/1/entitlements';
const CREATE = 'POST /api/v1/vpn/peers';
const ACK = 'POST /api/v1/vpn/peers/9/ack';
const SCAN = 'POST /api/v1/managed-services/scan';
const inWindow = () => tree.root.findAll((node) => node.type === 'div' && node.props.role === 'dialog').length === 1;

test('one subscription without the right: one press gives the right, then adds the device, each once', async () => {
  server.rights = {};
  await open();
  assert.equal(tree.root.findAll((node) => node.type === 'select').length, 0, 'a choice of one is shown');
  assert.ok(has('vpn.rightComesAlong'), 'the page does not say before the press that the right comes along');
  await add();
  assert.deepEqual(changes(), [GRANT, CREATE, ACK]);
  assert.deepEqual(server.bodies.slice(0, 2), [[GRANT, { product_id: 'vpn' }], [CREATE, { name: 'laptop', subscription_id: 1 }]]);
  assert.ok(inWindow() && has('vpn.ready{"name":"laptop"}'), 'the steps are not shown');
  assert.ok(!has('vpn.rightComesAlong'), 'the page still says the right is missing');
});

test('a subscription that has the right is not given it again', async () => {
  await open();
  assert.ok(!has('vpn.rightComesAlong') && !has('vpn.rightEnded'));
  await add();
  assert.deepEqual(changes(), [CREATE, ACK]);
});

test('two quick presses, and Enter after them, add one device', async () => {
  server.rights = {};
  await open();
  await typeName('laptop');
  await act(async () => { submit(); submit(); submit(); });
  await settle();
  assert.deepEqual(changes(), [GRANT, CREATE, ACK]);
});

test('a device without a name is not sent; the page says what is missing', async () => {
  await open();
  await add('   ');
  assert.deepEqual(changes(), []);
  assert.ok(has('vpn.nameMissing'));
});

for (const [name, right, said] of [
  ['ran out', { status: 'active', expires_at: '2020-03-01T00:00:00Z' }, /vpn\.again\.ranOut\{"name":"Unlimited \(admin\)","date":"Mar 1, 2020"\}/],
  ['was stopped', { status: 'suspended' }, /vpn\.again\.stopped\{/],
  ['was stopped before its end', { status: 'suspended', expires_at: '2030-03-01T00:00:00Z' }, /vpn\.again\.stoppedUntil\{.*Mar 1, 2030/],
]) {
  test(`a right that ${name} is given again only after the panel's own question`, async () => {
    server.rights = { 1: [{ product_id: 'vpn', ...right }] };
    const asked = [];
    let reply = false;
    globalThis.confirm = (message, request) => { asked.push([message, request.title, request.confirmLabel]); return reply; };
    await open();
    assert.ok(has('vpn.rightEnded'));
    await add();
    assert.equal(asked.length, 1);
    assert.match(asked[0][0], said);
    assert.deepEqual(asked[0].slice(1), ['vpn.again.title', 'vpn.again.confirm']);
    assert.deepEqual(changes(), [], 'something was sent although the answer was no');
    assert.equal(nameField().props.value, 'laptop', 'the name was lost');
    reply = true;
    await add();
    assert.deepEqual(changes(), [GRANT, CREATE, ACK]);
    // The confirmed work ran in the panel's locked progress window, step by step.
    assert.deepEqual(operationSteps.map((steps) => steps.map((step) => `${step.id} ${step.state}`)), [
      ['right running', 'device pending'], ['right done', 'device running'],
    ]);
    assert.ok(inWindow(), 'the steps for the device are not shown');
  });
}

test('a refused grant adds no device and says so', async () => {
  server.rights = {};
  server.replies[GRANT] = () => answer({ error: 'administrator access required' }, 403);
  await open();
  await add();
  assert.deepEqual(changes(), [GRANT]);
  assert.ok(has('vpn.rightRefused'), text());
  assert.ok(!has('vpn.rightGiven') && !inWindow());
  assert.equal(nameField().props.value, 'laptop');
  // No answer at all is said as that.
  server.replies[GRANT] = () => { throw new TypeError('network'); };
  await add();
  assert.deepEqual(changes(), [GRANT, GRANT]);
  assert.ok(has('vpn.rightNoAnswer') && !has('vpn.rightRefused'));
});

test('a grant refused for an old record of the server\'s programs looks at them once and is sent once more', async () => {
  server.rights = {};
  let sent = 0;
  const ordinary = globalThis.fetch;
  globalThis.fetch = (input, init = {}) => {
    if (`${init.method} ${input}` === GRANT && sent++ === 0) {
      server.log.push(GRANT);
      return Promise.resolve(answer({ error: 'required components are not freshly verified and usable' }, 409));
    }
    return ordinary(input, init);
  };
  await open();
  await add();
  assert.deepEqual(changes(), [GRANT, SCAN, GRANT, CREATE, ACK]);
  // Refused again after the look: said, and nothing repeats by itself.
  await act(async () => tree.unmount());
  server.log.length = 0;
  server.rights = {};
  globalThis.fetch = ordinary;
  server.replies[GRANT] = () => answer({ error: 'required components are not freshly verified and usable' }, 409);
  await open();
  await add();
  assert.deepEqual(changes(), [GRANT, SCAN, GRANT]);
  assert.ok(has('vpn.rightRefused'));
});

test('the right was given and the device failed: both are said, and the next press only adds the device', async () => {
  server.rights = {};
  // The read that follows fails too: the page still knows what it gave.
  server.replies[CREATE] = () => {
    server.replies['GET /api/v1/subscriptions'] = () => answer({ error: 'x' }, 500);
    return answer({ error: 'the VPN server is not ready' }, 409);
  };
  await open();
  await add();
  assert.deepEqual(changes(), [GRANT, CREATE]);
  assert.ok(has('vpn.addFailed') && has('vpn.rightGiven'), text());
  delete server.replies[CREATE];
  delete server.replies['GET /api/v1/subscriptions'];
  await add();
  assert.deepEqual(changes(), [GRANT, CREATE, CREATE, ACK]);
  assert.ok(!has('vpn.addFailed') && !has('vpn.rightGiven'), 'an old failure stayed');
});

test('several subscriptions: the person\'s own is first and chosen, and the right goes to the chosen one', async () => {
  server.subscriptions = [{ id: 5, name: 'Mini', owner: 'ayse' }, { id: 1, name: 'Unlimited', owner: 'admin' }];
  server.rights = { 1: [{ product_id: 'vpn', status: 'active' }] };
  server.peers = [device({ subscription_id: 5 })];
  await open();
  const choice = tree.root.findByType('select');
  assert.equal(choice.props.value, 1);
  assert.deepEqual(choice.findAllByType('option').map((option) => text(option)), ['vpn.myself', 'ayse']);
  assert.ok(has('vpn.whoOnly{"who":"ayse"}'), 'the list does not say whose device it is');
  await act(async () => { choice.props.onChange({ target: { value: '5' } }); });
  assert.ok(has('vpn.rightComesAlong'));
  await add();
  assert.deepEqual(changes(), ['POST /api/v1/subscriptions/5/entitlements', CREATE, ACK]);
  assert.equal(server.bodies[1][1].subscription_id, 5);
});

test('a customer with the right adds without a grant; without it the page says VPN is not offered', async () => {
  page.auth = customer(true);
  server.subscriptions = [{ id: 1, name: 'Mini', owner: 'ayse' }, { id: 2, name: 'Second', owner: 'ayse' }];
  await open();
  // Only the subscription with the right is offered, so there is no choice.
  assert.equal(tree.root.findAll((node) => node.type === 'select').length, 0);
  assert.ok(!has('vpn.details') && !has('vpn.resync') && !has('vpn.rightComesAlong'), 'the administrator\'s part is shown to a customer');
  await add();
  assert.deepEqual(changes(), [CREATE, ACK]);
  await act(async () => tree.unmount());

  // The right ended while the page was open: nothing is sent for it.
  server.log.length = 0;
  server.rights = { 1: [{ product_id: 'vpn', status: 'suspended' }] };
  await open();
  assert.equal(tree.root.findAll((node) => node.type === 'form').length, 0);
  assert.ok(has('vpn.notOffered'));
  await act(async () => tree.unmount());

  server.log.length = 0;
  page.auth = customer(false);
  await open();
  assert.ok(has('vpn.notOffered'));
  assert.deepEqual(server.log, [], 'the page asked the server for somebody it does not serve');
});

test('the settings did not arrive: the device was made, that is said, and nothing is added a second time', async () => {
  for (const reply of [
    () => answer({ error: 'x', code: 'REQUEST_COMPLETED_RESULT_NOT_RETAINED' }, 409),
    () => new Response('{"success":true,"id":9,"client_con', { status: 200 }),
  ]) {
    server.log.length = 0;
    server.replies[CREATE] = reply;
    await open();
    await add();
    assert.deepEqual(changes(), [CREATE]);
    assert.ok(has('vpn.configNotShown{"name":"laptop"}'), text());
    assert.ok(!inWindow());
    assert.equal(nameField().props.value, '', 'the same device is one press away from being added twice');
    await act(async () => tree.unmount());
  }
});

test('no answer to the adding: nothing is sent again, and the re-read list says that the device was made', async () => {
  server.replies[CREATE] = () => { server.peers = [device({ id: 9, name: 'laptop' })]; throw new TypeError('network'); };
  await open();
  await add();
  assert.deepEqual(changes(), [CREATE]);
  assert.ok(has('vpn.configNotShown{"name":"laptop"}'), text());
});

test('a failed confirmation keeps the settings, and the same confirmation is sent again', async () => {
  server.replies[ACK] = () => answer({ error: 'x' }, 500);
  await open();
  await add();
  assert.ok(inWindow() && has('vpn.deliveryAckFailed') && has('vpn.deliveryAckNext'), text());
  assert.equal(buttons('vpn.savedClose').length, 0, 'the window says it is done');
  assert.ok(has('NOT-A-REAL-KEY'), 'the settings are gone');
  delete server.replies[ACK];
  await press('vpn.retryDeliveryAck');
  assert.deepEqual(changes(), [CREATE, ACK, ACK]);
  assert.deepEqual(server.bodies.filter(([key]) => key === ACK).map(([, body]) => body), [{ delivery_token: TOKEN }, { delivery_token: TOKEN }]);
  assert.ok(!has('vpn.deliveryAckFailed'));
  await press('vpn.savedClose');
  assert.ok(!inWindow() && !has('NOT-A-REAL-KEY'), 'the settings outlived the window');
});

test('"Connected" appears when the server has seen the device; the reads only read and stop with the window', async () => {
  let clock = real.now();
  Date.now = () => clock;
  await open();
  await add();
  assert.ok(has('vpn.waiting'));
  assert.equal(intervals.size, 1);
  const [{ run, ms }] = intervals.values();
  assert.ok(ms >= 5000, 'the page asks too often');
  const before = server.log.length;
  await act(async () => { run(); }); await settle();
  assert.deepEqual(server.log.slice(before), ['GET /api/v1/vpn/peers']);
  assert.ok(!has('vpn.late'));
  // After some minutes the page says so, and keeps reading.
  clock += 4 * 60 * 1000;
  await act(async () => { run(); }); await settle();
  assert.ok(has('vpn.late') && has('vpn.lateAdmin{"port":"51820"}') && has('vpn.waiting'), text());
  // A read that fails is not "not connected".
  server.replies['GET /api/v1/vpn/peers'] = () => { throw new TypeError('network'); };
  await act(async () => { run(); }); await settle();
  assert.ok(has('vpn.waitingUnread') && !has('vpn.late'));
  delete server.replies['GET /api/v1/vpn/peers'];
  server.peers = [device({ id: 9, name: 'laptop', last_handshake: Math.floor(clock / 1000) })];
  await act(async () => { run(); }); await settle();
  assert.ok(has('vpn.connected') && !has('vpn.waiting'), text());
  assert.equal(intervals.size, 0, 'the page goes on asking after it connected');
  await press('vpn.savedClose');
  assert.ok(has('vpn.onlineNow'), 'the list was not read again');
});

test('closing the window while it waits stops the reads', async () => {
  await open();
  await add();
  assert.equal(intervals.size, 1);
  await press('vpn.savedClose');
  assert.equal(intervals.size, 0);
});

test('the phone gets a code drawn on the page, the computer a file; the text stays closed', async () => {
  await open();
  await add();
  // Opened on a computer: the computer's steps first.
  assert.ok(has('vpn.computer1') && !has('vpn.phone1'));
  const details = tree.root.findAll((node) => node.type === 'details' && text(node).includes('vpn.asText'))[0];
  assert.equal(details.props.open, undefined, 'the settings are printed on the page');
  await press('vpn.onPhone');
  for (let i = 0; i < 50 && tree.root.findAll((node) => node.type === 'svg').length === 0; i++) await settle();
  const [code] = tree.root.findAll((node) => node.type === 'svg');
  assert.ok(code && code.findByType('path').props.d.length > 500, 'no code is drawn');
  assert.equal(tree.root.findAll((node) => node.type === 'img').length, 0, 'the settings are in an image address');
  assert.ok(has('vpn.phone1') && !has('vpn.computer1'));
});

test('a device whose removal failed says so, and its button sends the same removal again', async () => {
  server.status = { ...running, sync: { in_sync: false } };
  server.peers = [device({ id: 3, name: 'old phone', desired_state: 'revoked', sync_state: 'error', sync_error: 'VPN synchronization timed out' })];
  await open();
  assert.ok(has('vpn.removeStuck vpn.reason.timeout vpn.triesItself') && has('vpn.tag.notRemoved'), text());
  assert.ok(!has('vpn.listNotApplied'), 'the same problem is said twice');
  assert.equal(buttons('common.remove').length, 0);
  await press('common.retry');
  assert.deepEqual(changes(), ['DELETE /api/v1/vpn/peers/3']);
  assert.ok(has('vpn.noPeers'), 'the list was not read again');
});

test('a device that could not be added is tried again by the administrator; others are told whom to ask', async () => {
  server.peers = [device({ id: 3, sync_state: 'error', sync_error: 'VPN peer synchronization failed' })];
  await open();
  assert.ok(has('vpn.addStuck') && has('vpn.tag.notAdded'));
  await press('common.retry');
  assert.deepEqual(changes(), ['POST /api/v1/vpn/sync']);
  await act(async () => tree.unmount());
  page.auth = customer(true);
  server.subscriptions = [{ id: 1, name: 'Mini', owner: 'ayse' }];
  await open();
  assert.ok(has('vpn.askProvider'));
  assert.equal(buttons('common.retry').length, 0, 'a customer is offered the administrator\'s action');
});

test('removing asks first, and a refusal is said in the same window', async () => {
  server.peers = [device({ id: 3 })];
  let title;
  globalThis.confirm = (_, request) => { title = request.title; return true; };
  server.replies['DELETE /api/v1/vpn/peers/3'] = () => {
    server.peers = [device({ id: 3, desired_state: 'revoked', sync_state: 'error' })];
    return answer({ error: 'x' }, 500);
  };
  await open();
  await press('common.remove');
  assert.equal(title, 'vpn.deleteTitle{"name":"phone"}');
  assert.equal(operationEnds.at(-1).state, 'failed');
  assert.ok(has('vpn.removeStuck'), 'the list does not show the failed removal');
});

test('a problem no device explains stands on top with its button; all well shows no such box', async () => {
  server.peers = [device()];
  await open();
  assert.ok(!has('vpn.listNotApplied'));
  await act(async () => tree.unmount());
  server.status = { ...running, sync: { in_sync: false } };
  await open();
  assert.ok(has('vpn.listNotApplied'));
  await press('vpn.resync');
  assert.deepEqual(changes(), ['POST /api/v1/vpn/sync']);
});

test('not installed and stopped come first, with one button and no form', async () => {
  server.status = { installed: false, configured: false, running: false };
  await open();
  assert.equal(tree.root.findAll((node) => node.type === 'form').length, 0);
  assert.ok(has('vpn.notInstalled') && !has('vpn.addPeer') && !has('vpn.details'));
  await press('vpn.installWireGuard');
  assert.deepEqual(page.went, ['/components?component=wireguard&install=']);
  await act(async () => tree.unmount());
  server.status = { ...running, running: false };
  server.peers = [device({ last_handshake: Math.floor(Date.now() / 1000) - 30 })];
  server.replies['POST /api/v1/vpn/setup'] = () => { server.status = running; return answer({ success: true }); };
  await open();
  assert.equal(tree.root.findAll((node) => node.type === 'form').length, 0);
  assert.ok(has('vpn.offline') && !has('vpn.onlineNow'), 'a device is called connected while the VPN is stopped');
  await press('vpn.setup');
  assert.equal(tree.root.findAll((node) => node.type === 'form').length, 1, 'the page did not follow the start');
});

test('a VPN on another port closes the button and says why', async () => {
  server.status = { ...running, port: 443 };
  await open();
  assert.ok(has('vpn.otherPort{"port":"443","wanted":"51820"}'));
  await typeName('laptop');
  assert.equal(buttons('vpn.addDevice')[0].props.disabled, true);
  await act(async () => { submit(); });
  await settle();
  assert.deepEqual(changes(), []);
});

test('the words: no technical ones, and nothing the page no longer uses', () => {
  const code = source('components/VPNPage.tsx') + source('components/VPNDeviceWindow.tsx');
  const elsewhere = source('components/DomainDNSManager.tsx');
  const keys = Object.keys(en).filter((key) => key.startsWith('vpn.'));
  assert.deepEqual(Object.keys(tr).filter((key) => key.startsWith('vpn.')), keys);
  for (const key of keys) {
    assert.ok(new RegExp(`['"]${key.replaceAll('.', '\\.')}['"]`).test(code + elsewhere), `nothing uses ${key}`);
    assert.doesNotMatch(tr[key], /config|istenen durum|el sıkışma|AllowedIPs|uç nokta|\bagent\b|SQLite|defter|peer/i, key);
    assert.doesNotMatch(en[key], /\bconfig\b|desired|handshake|AllowedIPs|endpoint|\bagent\b|SQLite|ledger|peer/i, key);
  }
});
