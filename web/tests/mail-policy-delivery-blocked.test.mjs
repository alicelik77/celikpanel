// 19 Dec 2026: a message size above Postfix's limit on one mailbox file stops
// delivery to this server's mailboxes. The mail policy says so on top, in the
// D-024 order, with one button; the button is a save of the values the server
// holds with repair_delivery, under its own request identity and in the
// progress window, and the queue is read again afterwards.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { enScreens as englishCatalogue, trScreens as turkishCatalogue } from './locale-catalogue.mjs';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

const icons = ['Mail', 'Activity', 'Trash2', 'RefreshCw', 'RotateCw', 'AlertTriangle', 'Info', 'Check', 'X'];
const stub = dataModule(`
  import React from '${reactURL}';
  ${icons.map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => ({ t: (key, vars) => vars && vars.names !== undefined ? key + '[' + vars.names + ']' : key });
  export const useNavigate = () => () => true;
  export const showToast = (...args) => globalThis.currentTest.toasts.push(args);
  export const ServiceShell = (props) => React.createElement('main', null, props.children);
  export const PasswordlessMailNotice = () => null;
  export const OutgoingMailSettings = () => null;
  export const MailPlanLimits = () => null;
  export const MailRelaySettings = () => null;
  export const MailServerOptions = () => null;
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

scenario('a blocked delivery is said on top with the names as the detail and one button',
  [['GET', '/mail/policy', () => Response.json(blocked)]], async () => {
    const shown = text();
    for (const key of ['postfix.blocked.title', 'postfix.blocked.action', 'postfix.blocked.detail[virtual_mailbox_limit]']) {
      assert.ok(shown.includes(key), key);
    }
    assert.ok(shown.indexOf('postfix.blocked.title') < shown.indexOf('mailpolicy.maxSize'), 'the notice is above the form');
    const box = tree.root.findAll((node) => node.props['data-delivery-blocked'] === 'mailbox_file_limit');
    assert.equal(box.length, 1);
    assert.equal(box[0].props.role, 'alert');
    assert.ok(fixButton(), 'the one action is a button');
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
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done', message: 'postfix.blocked.done' }]);
    assert.doesNotMatch(text(), /postfix\.blocked\.title/, 'the notice is gone with the answered policy');
    const queueReads = calls.filter((call) => call.method === 'GET' && call.url.includes('/postfix/queue'));
    assert.ok(queueReads.length >= 2, 'the queue was read again after the repair');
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
    'postfix.blocked.progress', 'postfix.blocked.done', 'postfix.blocked.still', 'opstep.mailPolicy.save']) {
    assert.equal(typeof englishCatalogue[key], 'string', `en ${key}`);
    assert.equal(typeof turkishCatalogue[key], 'string', `tr ${key}`);
    assert.notEqual(englishCatalogue[key], turkishCatalogue[key], key);
  }
  assert.match(englishCatalogue['postfix.blocked.detail'], /\{names\}/);
  assert.match(turkishCatalogue['postfix.blocked.detail'], /\{names\}/);
  // The sentence read first names no Postfix parameter; the detail does.
  for (const catalogue of [englishCatalogue, turkishCatalogue]) {
    assert.doesNotMatch(catalogue['postfix.blocked.title'], /_limit/);
    assert.doesNotMatch(catalogue['postfix.blocked.action'], /_limit/);
  }
});
