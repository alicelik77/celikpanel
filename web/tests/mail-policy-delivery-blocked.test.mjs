// 19 Dec 2026: a message size above Postfix's limit on one mailbox file stops
// delivery to this server's mailboxes. The page says so at its top, above the
// queue, in the D-024 order, with one button; the button is a save of the
// values the server holds with repair_delivery, under its own request
// identity, its own step and the progress window, and the queue is read again
// afterwards. Fix round 1: a value Postfix refuses as a number has its own
// notice without the button, and a save that raised a limit says so.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { enScreens as englishCatalogue, trScreens as turkishCatalogue } from './locale-catalogue.mjs';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

const icons = ['Mail', 'Activity', 'Trash2', 'RefreshCw', 'RotateCw', 'AlertTriangle', 'Info', 'Check', 'X'];
const stub = dataModule(`
  import React from '${reactURL}';
  ${icons.map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => ({ locale: 'en', t: (key, vars) => vars && Object.keys(vars).length ? key + '[' + Object.values(vars).join('|') + ']' : key });
  export const useNavigate = () => () => true;
  export const showToast = (...args) => globalThis.currentTest.toasts.push(args);
  export const ServiceShell = (props) => React.createElement('main', null, props.children);
  export const PasswordlessMailNotice = () => null;
  export const MailVirusNotice = () => null;
  export const OutgoingMailSettings = () => null;
  export const MailPlanLimits = () => null;
  export const MailRelaySettings = () => null;
  export const MailServerOptions = () => null;
  export const MailSearchIndex = () => null;
`);
const shared = sharedLayer(stub);
const currentURL = shared.compile('components/CurrentSettings.tsx');
const { PostfixManagement } = await import(shared.compile('components/PostfixManagement.tsx', { '/CurrentSettings': currentURL }));

const originalFetch = globalThis.fetch;
let tree, calls;
function fixture(routes) {
  calls = [];
  globalThis.currentTest = { toasts: [] };
  globalThis.operationEnds = [];
  globalThis.fetch = (url, options = {}) => {
    const method = options.method || 'GET';
    const body = options.body ? JSON.parse(options.body) : undefined;
    calls.push({ method, url, body, headers: options.headers ?? {} });
    const route = routes.find(([m, fragment]) => m === method && url.includes(fragment));
    if (!route) return Promise.resolve(Response.json([]));
    return Promise.resolve(route[2]({ method, url, body }));
  };
}
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
const text = () => JSON.stringify(tree.toJSON());
const fixButton = () => tree.root.findAllByType('button').find((node) => [].concat(node.props.children).includes('postfix.blocked.fix'));
async function scenario(name, routes, body) {
  test(name, async () => {
    fixture(routes);
    try {
      await act(async () => {
        tree = Renderer.create(React.createElement(PostfixManagement, { onBack() {} }));
        await settled();
      });
      await body();
    } finally {
      if (tree) await act(async () => tree.unmount());
      tree = undefined;
      globalThis.fetch = originalFetch;
      delete globalThis.currentTest;
    }
  });
}
const press = async (node) => act(async () => {
  node.props.onClick({});
  for (let i = 0; i < 10; i++) await settled();
});

const blocked = {
  message_size_mb: 60, dnsbl_zones: [], outbound_rate_limit: 0, connection_limit: 50, version: 'mp1-a',
  delivery_blocked: 'mailbox_file_limit', blocked_by: ['virtual_mailbox_limit'],
};
const healthy = { message_size_mb: 60, dnsbl_zones: [], outbound_rate_limit: 0, connection_limit: 50, version: 'mp1-b' };

scenario('a blocked delivery is said once, at the top of the page above the queue, with the names as the detail and one button',
  [['GET', '/mail/policy', () => Response.json(blocked)]], async () => {
    const shown = text();
    for (const key of ['postfix.blocked.title', 'postfix.blocked.action', 'postfix.blocked.detail[virtual_mailbox_limit]']) {
      assert.ok(shown.includes(key), key);
      assert.equal(shown.split(key).length, 2, `${key} is said once`);
    }
    assert.ok(shown.indexOf('postfix.blocked.title') < shown.indexOf('postfix.tab.queue'), 'the notice is above the queue tabs');
    assert.ok(shown.indexOf('postfix.blocked.title') < shown.indexOf('mailpolicy.maxSize'), 'the notice is above the form');
    const box = tree.root.findAll((node) => node.props['data-delivery-blocked'] === 'mailbox_file_limit');
    assert.equal(box.length, 1);
    assert.equal(box[0].props.role, 'alert');
    assert.equal(tree.root.findAllByType('button').filter((node) => [].concat(node.props.children).includes('postfix.blocked.fix')).length, 1);
    assert.equal(calls.filter((call) => call.url.includes('/mail/policy')).length, 1, 'the policy is read once for the page');
  });

scenario('a value Postfix refuses as a number has its own notice for the server owner and no button',
  [['GET', '/mail/policy', () => Response.json({ ...blocked, delivery_blocked: 'mailbox_file_limit_invalid' })]], async () => {
    const shown = text();
    assert.ok(shown.includes('postfix.blocked.invalidTitle'));
    assert.ok(shown.includes('postfix.blocked.invalidAction[virtual_mailbox_limit]'));
    assert.ok(shown.indexOf('postfix.blocked.invalidTitle') < shown.indexOf('postfix.tab.queue'));
    assert.doesNotMatch(shown, /postfix\.blocked\.(title|action|detail)\b/);
    assert.equal(fixButton(), undefined);
  });

scenario('a healthy server shows no notice',
  [['GET', '/mail/policy', () => Response.json(healthy)]], async () => {
    assert.doesNotMatch(text(), /postfix\.blocked\./);
    assert.equal(fixButton(), undefined);
  });

scenario('the repair saves the server values with repair_delivery under its own identity, then reads the queue',
  [['GET', '/mail/policy', () => Response.json(blocked)],
    ['PUT', '/mail/policy', () => Response.json({ success: true, policy: healthy, applied: 'reloaded' })]], async () => {
    await press(fixButton());
    const writes = calls.filter((call) => call.method === 'PUT');
    assert.equal(writes.length, 1, 'one save');
    assert.deepEqual(writes[0].body, {
      message_size_mb: 60, dnsbl_zones: [], outbound_rate_limit: 0, connection_limit: 50, version: 'mp1-a', repair_delivery: true,
    });
    assert.match(writes[0].headers['X-CelikPanel-Request-Id'] ?? '', /^[0-9a-f]{32}$/, 'the save carries its own request identity');
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done', message: 'postfix.blocked.done' }], 'nothing raised: nothing more is said');
    assert.doesNotMatch(text(), /postfix\.blocked\.title/, 'the notice is gone with the answered policy');
    const queueReads = calls.filter((call) => call.method === 'GET' && call.url.includes('/postfix/queue'));
    assert.ok(queueReads.length >= 2, 'the queue was read again after the repair');
  });

scenario('a repair that raised a limit names it, from what to what, an expression with its value',
  [['GET', '/mail/policy', () => Response.json(blocked)],
    ['PUT', '/mail/policy', () => Response.json({ success: true, policy: healthy, applied: 'reloaded', raised: [
      { name: 'virtual_mailbox_limit', from: '51200000', from_bytes: 51200000, to: 62914560 },
      { name: 'mailbox_size_limit', from: '$my_limit', from_bytes: 40000000, to: 62914560 },
    ] })]], async () => {
    await press(fixButton());
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done', message: 'postfix.blocked.done '
      + 'postfix.raised.virtual_mailbox_limit[48.8 MB|60 MB] postfix.raised.mailbox_size_limit[$my_limit (38.1 MB)|60 MB]' }]);
  });

scenario('a limit set to 0 with a message size of 0 is said as no limit, never "to 0"',
  [['GET', '/mail/policy', () => Response.json(blocked)],
    ['PUT', '/mail/policy', () => Response.json({ success: true, policy: healthy, applied: 'reloaded', raised: [
      { name: 'virtual_mailbox_limit', from: '51200000', from_bytes: 51200000, to: 0 },
    ] })]], async () => {
    await press(fixButton());
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done', message: 'postfix.blocked.done '
      + 'postfix.unlimited.virtual_mailbox_limit[48.8 MB|0]' }]);
  });

scenario('a repair after which only a value Postfix refuses is left ends blocked with the owner\'s words',
  [['GET', '/mail/policy', () => Response.json(blocked)],
    ['PUT', '/mail/policy', () => Response.json({ success: true, policy: { ...healthy, delivery_blocked: 'mailbox_file_limit_invalid', blocked_by: ['mailbox_size_limit'] }, applied: 'reloaded' })]], async () => {
    await press(fixButton());
    assert.deepEqual(globalThis.operationEnds, [{ state: 'blocked', reason: 'postfix.blocked.invalidTitle postfix.blocked.invalidAction[mailbox_size_limit]' }]);
    assert.match(text(), /postfix\.blocked\.invalidTitle/);
  });

scenario('a repair whose answer still reports the block ends as a failure that says so',
  [['GET', '/mail/policy', () => Response.json(blocked)],
    ['PUT', '/mail/policy', () => Response.json({ success: true, policy: { ...blocked, version: 'mp1-c' }, applied: 'reloaded' })]], async () => {
    await press(fixButton());
    assert.deepEqual(globalThis.operationEnds, [{ state: 'failed', reason: 'postfix.blocked.still' }]);
    assert.match(text(), /postfix\.blocked\.title/);
  });

scenario('a stale repair says so and writes nothing more',
  [['GET', '/mail/policy', () => Response.json(blocked)],
    ['PUT', '/mail/policy', () => Response.json({ error: 'x', code: 'SETTINGS_CHANGED' }, { status: 409 })]], async () => {
    await press(fixButton());
    assert.deepEqual(globalThis.operationEnds, [{ state: 'blocked', reason: 'mailpolicy.stale' }]);
    assert.equal(calls.filter((call) => call.method === 'PUT').length, 1);
  });

test('the notice, its button, its progress and its endings exist in English and Turkish', () => {
  for (const key of ['postfix.blocked.title', 'postfix.blocked.action', 'postfix.blocked.detail', 'postfix.blocked.fix',
    'postfix.blocked.progress', 'postfix.blocked.done', 'postfix.blocked.still', 'postfix.blocked.invalidTitle', 'postfix.blocked.invalidAction',
    'postfix.raised.virtual_mailbox_limit', 'postfix.raised.mailbox_size_limit', 'opstep.mailPolicy.repair',
    'pnow.mail_delivery_blocked.title', 'pnow.mail_delivery_blocked.body', 'pnow.mail_delivery_blocked.body_invalid',
    'pnow.mail_delivery_blocked.action', 'pnow.source.mail_policy',
    'life.audit.key.mailbox_file_limit_raised', 'life.audit.key.local_mailbox_file_limit_raised',
    'postfix.unlimited.virtual_mailbox_limit', 'postfix.unlimited.mailbox_size_limit',
    'life.audit.key.mailbox_file_limit_unlimited', 'life.audit.key.local_mailbox_file_limit_unlimited']) {
    assert.equal(typeof englishCatalogue[key], 'string', `en ${key}`);
    assert.equal(typeof turkishCatalogue[key], 'string', `tr ${key}`);
    assert.notEqual(englishCatalogue[key], turkishCatalogue[key], key);
  }
  // The repair's words are its own step's, never an ordinary save's.
  assert.equal(englishCatalogue['opstep.mailPolicy.save'], undefined);
  for (const catalogue of [englishCatalogue, turkishCatalogue]) {
    for (const key of ['postfix.raised.virtual_mailbox_limit', 'postfix.raised.mailbox_size_limit']) {
      assert.match(catalogue[key], /\{from\}/);
      assert.match(catalogue[key], /\{to\}/);
    }
    // "No limit" says what it was and never a number it was "raised" to.
    for (const key of ['postfix.unlimited.virtual_mailbox_limit', 'postfix.unlimited.mailbox_size_limit']) {
      assert.match(catalogue[key], /\{from\}/);
      assert.doesNotMatch(catalogue[key], /\{to\}/);
    }
    // The notice says what the read knows: delivery cannot happen, and mail that arrives waits.
    assert.doesNotMatch(catalogue['postfix.blocked.title'], /is waiting|bekliyor ve/);
  }
  for (const name of ['virtual_mailbox_limit', 'mailbox_size_limit']) {
    assert.match(englishCatalogue[`postfix.unlimited.${name}`], /has no limit/);
    assert.match(turkishCatalogue[`postfix.unlimited.${name}`], /sınırı yok/);
  }
  assert.match(englishCatalogue['postfix.blocked.title'], /cannot deliver/);
  assert.match(englishCatalogue['postfix.blocked.title'], /Mail that arrives waits in the queue until/);
  assert.match(turkishCatalogue['postfix.blocked.title'], /teslim edemez/);
  assert.match(turkishCatalogue['postfix.blocked.title'], /Gelen posta, bu düzeltilene kadar kuyrukta bekler/);
  // The Turkish sentence that names the button quotes it.
  assert.ok(turkishCatalogue['postfix.blocked.action'].includes(`“${turkishCatalogue['postfix.blocked.fix']}”`));
  assert.ok(englishCatalogue['postfix.blocked.action'].includes(`“${englishCatalogue['postfix.blocked.fix']}”`));
  assert.match(englishCatalogue['postfix.blocked.detail'], /\{names\}/);
  assert.match(turkishCatalogue['postfix.blocked.detail'], /\{names\}/);
  // The sentence read first names no Postfix parameter; the detail does.
  for (const catalogue of [englishCatalogue, turkishCatalogue]) {
    assert.doesNotMatch(catalogue['postfix.blocked.title'], /_limit/);
    assert.doesNotMatch(catalogue['postfix.blocked.action'], /_limit/);
  }
});

// Fix round 1: Problems now names the state without opening the Postfix page;
// its line opens that page, where the button is.
test('Problems now knows the line, its source and its two bodies', () => {
  const source = readFileSync(new URL('../src/components/ProblemsNow.tsx', import.meta.url), 'utf8');
  const kinds = /const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\n\];/.exec(source)?.[1] ?? '';
  assert.match(kinds, /'mail_delivery_blocked'/);
  assert.match(/const SOURCES = \[([^\]]*)\]/.exec(source)?.[1] ?? '', /'mail_policy'/);
  const body = /export function problemBodyKey[\s\S]*?\n}\n/.exec(source.replace(/\r\n/g, '\n'))?.[0] ?? '';
  // eslint-disable-next-line no-new-func
  const problemBodyKey = new Function('MAIL_SIGNING_STATES', `return ${body.replace(/^export function problemBodyKey\(problem[^)]*\): TranslationKey/, 'function (problem)').replace(/ as TranslationKey/g, '')}`)([]);
  assert.equal(problemBodyKey({ kind: 'mail_delivery_blocked', reason: 'mailbox_file_limit' }), 'pnow.mail_delivery_blocked.body');
  assert.equal(problemBodyKey({ kind: 'mail_delivery_blocked', reason: 'mailbox_file_limit_invalid' }), 'pnow.mail_delivery_blocked.body_invalid');
  for (const catalogue of [englishCatalogue, turkishCatalogue]) {
    assert.match(catalogue['pnow.mail_delivery_blocked.body'], /\{other\}/);
    assert.match(catalogue['pnow.mail_delivery_blocked.body_invalid'], /\{other\}/);
  }
  assert.ok(turkishCatalogue['pnow.mail_delivery_blocked.body'].includes(`“${turkishCatalogue['postfix.blocked.fix']}”`));
  const go = readFileSync(new URL('../../cmd/panel/monitoring_problems.go', import.meta.url), 'utf8');
  assert.match(go, /"mail_delivery_blocked":\s+\d+/);
  assert.match(go, /Action: monitoringProblemAction\{Kind: "open", To: "\/components\/postfix"\}/);
});
