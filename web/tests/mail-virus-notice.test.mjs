// 23 Dec 2026: whether mail is scanned for viruses is said at the top of the
// mail server's page, in the words of its state, with the one next step where
// there is one. There is no switch. Test values only.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

const icons = ['AlertTriangle', 'Info', 'Loader2', 'ShieldCheck', 'RefreshCw', 'Check', 'X'];
const stub = dataModule(`
  import React from '${reactURL}';
  ${icons.map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => ({ locale: 'en', t: (key, vars) => vars && Object.keys(vars).length ? key + '[' + Object.values(vars).join('|') + ']' : key });
  export const useNavigate = () => (to) => { globalThis.virusTest.visited.push(to); return true; };
  export const showToast = () => {};
  export const useComponentOperation = () => ({ locked: false, operation: null, startInstall: async (request) => { globalThis.virusTest.installs.push(request); return true; } });
`);
const shared = sharedLayer(stub);
const lib = await import(shared.compile('lib/mailVirus.ts'));
const { MailVirusNotice } = await import(shared.compile('components/MailVirusNotice.tsx', { '/mailVirus': shared.compile('lib/mailVirus.ts') }));

const MB = 1048576;
const view = (extra) => ({ mail_server: true, scan_limit_bytes: 25 * MB, message_limit_bytes: 25 * MB, message_limit_known: true, memory_mb: 7936, memory_low: false, ...extra });
const clamav = { component: 'clamav', program: 'ClamAV', unit: 'clamav-daemon', program_running: true };
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));

async function mounted(answer, body) {
  const original = globalThis.fetch;
  const calls = [];
  globalThis.virusTest = { visited: [], installs: [] };
  globalThis.operationEnds = [];
  globalThis.fetch = async (url, options = {}) => {
    calls.push({ url: String(url), method: options.method || 'GET', body: options.body ? JSON.parse(options.body) : undefined });
    return String(url).includes('/mail/virus-scan') ? Response.json(answer) : Response.json({ success: true });
  };
  let tree;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(MailVirusNotice)); for (let i = 0; i < 5; i++) await settled(); });
    const act1 = (name) => tree.root.findAll((node) => node.type === 'button' && node.props['data-mail-virus-act'] === name)[0];
    const press = async (node) => act(async () => { node.props.onClick({}); for (let i = 0; i < 10; i++) await settled(); });
    await body({ text: JSON.stringify(tree.toJSON()), act: act1, press, calls, tree });
  } finally {
    if (tree) await act(async () => tree.unmount());
    globalThis.fetch = original;
    delete globalThis.virusTest;
  }
}

test('each state says its own sentence, and a button only where there is something to do', async () => {
  for (const [answer, sentence, button] of [
    [{ state: 'scanning', ...clamav }, 'mailvirus.scanning[ClamAV]', null],
    [{ state: 'owner', ...clamav }, 'mailvirus.owner', null],
    [{ state: 'signatures', ...clamav }, 'mailvirus.signatures[ClamAV]', null],
    [{ state: 'starting', ...clamav }, 'mailvirus.starting[ClamAV]', null],
    [{ state: 'no_antivirus' }, 'mailvirus.none[7.8]', 'install'],
    [{ state: 'bridge_missing', ...clamav, missing_packages: ['clamav-milter'] }, 'mailvirus.bridge_missing[ClamAV|clamav-milter]', 'connect'],
    [{ state: 'not_connected', ...clamav }, 'mailvirus.not_connected[ClamAV|]', 'connect'],
    [{ state: 'switched_off', ...clamav }, 'mailvirus.switched_off[ClamAV|]', 'connect'],
    [{ state: 'stopped', ...clamav }, 'mailvirus.stopped[ClamAV]', 'start'],
    [{ state: 'stopped', reason: 'memory', ...clamav }, 'mailvirus.stopped.memory[ClamAV]', 'start'],
    [{ state: 'stopped', reason: 'repeated', ...clamav }, 'mailvirus.stopped.repeated[ClamAV]', 'start'],
    [{ state: 'stopped', reason: 'silent', ...clamav }, 'mailvirus.stopped.silent[ClamAV]', 'restart'],
    // A reason a newer Agent names is still a stopped antivirus.
    [{ state: 'stopped', reason: 'later', ...clamav }, 'mailvirus.stopped[ClamAV]', 'start'],
  ]) {
    await mounted(view(answer), ({ text, act: find }) => {
      assert.ok(text.includes(sentence), `${answer.state}/${answer.reason ?? ''}: ${text}`);
      for (const name of ['install', 'connect', 'start', 'restart']) assert.equal(!!find(name), name === button, `${answer.state}: ${name}`);
    });
  }
});

test('a signature updater that is switched off is said beside "scanned"', async () => {
  await mounted(view({ state: 'scanning', ...clamav, updater_off: 'clamav-freshclam' }), ({ text }) => assert.ok(text.includes('mailvirus.updater_off[ClamAV|clamav-freshclam]'), text));
  await mounted(view({ state: 'scanning', ...clamav }), ({ text }) => assert.ok(!text.includes('updater_off')));
});

test('a server without mail shows nothing; an unread state is not called scanned or unscanned', async () => {
  await mounted(view({ state: 'no_mail_server' }), ({ text }) => assert.equal(text, 'null'));
  await mounted(view({ state: 'unknown', detail: 'systemctl show: x' }), ({ text }) => {
    assert.ok(text.includes('mailvirus.unread') && text.includes('systemctl show: x'));
    assert.doesNotMatch(text, /mailvirus\.(scanning|none|stopped)/);
  });
  assert.throws(() => lib.decodeMailVirus({ state: 'something' }));
});

test('install opens the ordinary install window, connect is the ordinary install, start names the unit', async () => {
  await mounted(view({ state: 'no_antivirus', memory_mb: 1900, memory_low: true }), async ({ text, act: find, press }) => {
    assert.ok(text.includes('mailvirus.none.low'));
    await press(find('install'));
    assert.deepEqual(globalThis.virusTest.visited, ['/components?component=clamav&install=']);
  });
  for (const answer of [{ state: 'bridge_missing', missing_packages: ['clamav-milter'] }, { state: 'switched_off' }]) {
    await mounted(view({ ...clamav, ...answer }), async ({ act: find, press }) => {
      await press(find('connect'));
      assert.deepEqual(globalThis.virusTest.installs, [{ serviceId: 'clamav', name: 'ClamAV', checkInstalls: true }]);
    });
  }
  await mounted(view({ state: 'stopped', reason: 'silent', ...clamav }), async ({ act: find, press, calls }) => {
    await press(find('restart'));
    const sent = calls.filter((call) => call.method === 'POST');
    assert.deepEqual(sent.map((call) => [call.url, call.body]), [['/api/v1/service/action', { name: 'clamav-daemon', action: 'restart' }]]);
    assert.ok(calls.filter((call) => call.url.includes('/mail/virus-scan')).length >= 2, 'the state was read again');
  });
});

test('the limit is said by the mail server’s own largest message', () => {
  const limit = (bytes, known = true) => lib.mailVirusLimit(view({ state: 'scanning', message_limit_bytes: bytes, message_limit_known: known }));
  assert.deepEqual(limit(25 * MB), { key: 'mailvirus.limit.all', vars: { limit: 25 } });
  assert.deepEqual(limit(60 * MB), { key: 'mailvirus.limit.over', vars: { scan: 25, limit: 60 } });
  assert.deepEqual(limit(0), { key: 'mailvirus.limit.unknown', vars: { scan: 25 } });
  assert.deepEqual(limit(0, false), { key: 'mailvirus.limit.unknown', vars: { scan: 25 } });
});

test('Problems now has a body for each state the server sends, and names no unit or file', () => {
  const go = readFileSync(new URL('../../cmd/panel/mail_virus_scan.go', import.meta.url), 'utf8');
  assert.match(go, /Kind: "mail_virus_scan"/);
  for (const words of [enScreens, trScreens]) {
    for (const state of ['bridge_missing', 'not_connected', 'switched_off', 'silent', 'no_antivirus']) assert.ok(words[`pnow.mail_virus_scan.body_${state}`], state);
    for (const [key, value] of Object.entries(words)) if (key.startsWith('mailvirus.') || key.startsWith('pnow.mail_virus_scan.')) assert.doesNotMatch(value, /clamd|milter_default|\.service/, key);
  }
});
