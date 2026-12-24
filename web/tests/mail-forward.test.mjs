// A forwarded address goes to several addresses, and a mailbox's mail can be
// forwarded while it stays in the mailbox too (20 December 2026).
//
//   - the rules the form checks before Save are the Panel's (lib/mailForward.ts);
//   - each list row and each forwarded mailbox says in a sentence where the mail
//     goes and whether the mailbox keeps it;
//   - a mailbox's "Forward…" opens the one form with that address; "Keep it in
//     the mailbox too" is on for a new forwarder, and turning it off is said
//     before Save; the form sends the addresses as a list;
//   - every sentence exists in English and Turkish.
//
// Mounted with the shipped list, form, kit and shared layer.
//
// Yönlendirme birden çok adrese gider, posta kutusunda da kalabilir: form,
// liste cümleleri ve iki dilin tamlığı.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import ts from 'typescript';
import { dataModule, mailForwardLibURL, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const source = (path) => read('../src/' + path);
const lib = await import(mailForwardLibURL);

// --- The rules and sentences --------------------------------------------------

test('typed or pasted addresses are split at lines, spaces, commas and semicolons', () => {
  assert.deepEqual(lib.splitForwardDestinations('a@example.net\nb@example.net, c@example.net;d@example.net  e@example.net\r\n'),
    ['a@example.net', 'b@example.net', 'c@example.net', 'd@example.net', 'e@example.net']);
  assert.deepEqual(lib.splitForwardDestinations(' ,; \n'), []);
  // A row from an earlier release has only the joined field.
  assert.deepEqual(lib.forwardDestinations({ id: 1, source: 's@example.com', destination: 'x@example.net,y@example.net' }), ['x@example.net', 'y@example.net']);
});

test('the form refuses what the Panel refuses, each with its own sentence', () => {
  const many = (n) => Array.from({ length: n }, (_, i) => `p${i}@example.net`);
  const cases = [
    [[], false, 'mfwd.problem.none'],
    [many(21), false, 'mfwd.problem.tooMany'],
    [['not-an-address'], false, 'mfwd.problem.invalid'],
    [['a@b@example.net'], false, 'mfwd.problem.invalid'],
    [['a@example.net', 'A@Example.net'], false, 'mfwd.problem.twice'],
    [['box@example.com'], true, 'mfwd.problem.self'],
    [['BOX@example.com'], false, 'mfwd.problem.loop'],
  ];
  for (const [items, mailbox, key] of cases) assert.equal(lib.forwardProblem('box@example.com', items, mailbox)?.key, key, items.join(' '));
  assert.deepEqual(lib.forwardProblem('box@example.com', many(21), false).vars, { count: 21, max: 20 });
  assert.equal(lib.forwardProblem('box@example.com', many(20), true), null, 'the cap itself is accepted');
  assert.equal(lib.forwardProblem('box@example.com', ['x@example.net'], true), null);
});

test('the cap and the refusal codes are the Panel\'s', () => {
  const contracts = read('../../internal/transport/mail_contracts.go');
  assert.match(contracts, new RegExp(`const MaxForwardDestinations = ${lib.maxForwardDestinations}\\b`));
  const handlers = read('../../cmd/panel/mail_forwarding_handlers.go');
  const codes = [...handlers.matchAll(/= "(MAIL_FORWARD_[A-Z_]+)"/g)].map((m) => m[1]);
  assert.ok(codes.length >= 9, 'the codes were not found');
  assert.deepEqual(codes.sort(), Object.keys(lib.forwardRefusalKeys).filter((code) => code.startsWith('MAIL_FORWARD_')).sort());
  // A change built from an earlier state is refused like the catch-all's.
  assert.match(handlers, /errCodeSettingsChanged/);
  assert.equal(lib.forwardRefusalKeys.SETTINGS_CHANGED, 'mfwd.problem.changed');
  assert.equal(lib.forwardRefusalKeys.SETTINGS_VERSION_REQUIRED, 'mfwd.problem.changed');
});

test('each row says where the mail goes and whether the mailbox keeps it', () => {
  const row = (extra) => lib.forwardRowSay({ id: 1, source: 'box@example.com', destination: 'x@example.net,y@example.net', destinations: ['x@example.net', 'y@example.net'], ...extra });
  assert.deepEqual(row({ keep_in_mailbox: true, source_is_mailbox: true }), { key: 'mfwd.row.keep', vars: { list: 'x@example.net, y@example.net' } });
  assert.equal(row({ keep_in_mailbox: false, source_is_mailbox: true }).key, 'mfwd.row.only');
  assert.equal(row({ keep_in_mailbox: false, source_is_mailbox: false }).key, 'mfwd.row.plain');
  // An earlier release's row that forwarded a mailbox only to itself.
  assert.equal(row({ keep_in_mailbox: true, source_is_mailbox: true, destinations: [] }).key, 'mfwd.row.self');
  const list = [{ id: 1, source: 'Box@example.com', destination: 'x@example.net', destinations: ['x@example.net'], keep_in_mailbox: false }];
  assert.deepEqual(lib.mailboxForwardSay(list, 'box@example.com'), { key: 'mfwd.box.only', vars: { list: 'x@example.net' } });
  assert.equal(lib.mailboxForwardSay(list, 'other@example.com'), null);
});

test('every sentence is in English and Turkish, with the same values', () => {
  const keys = Object.keys(enScreens).filter((key) => key.startsWith('mfwd.') || key === 'mail.row.forward' || key.startsWith('mail.delete.forward'));
  assert.ok(keys.length >= 35, `read ${keys.length} keys`);
  const values = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
  for (const key of keys) {
    assert.ok(trScreens[key], `no Turkish for ${key}`);
    assert.notEqual(trScreens[key], enScreens[key], `${key} is not translated`);
    assert.deepEqual(values(trScreens[key]), values(enScreens[key]), key);
  }
  assert.equal(trScreens['mfwd.keep'], 'Posta kutusunda da kalsın');
  assert.equal(trScreens['mail.row.forward'], 'Yönlendir…');
  assert.equal(trScreens['mfwd.box.only'], 'Yalnız şunlara gider: {list}. Bu kutuya düşmez.');
  assert.equal(trScreens['mfwd.says.only'], '{source} adresine gelen posta yalnız şunlara gider: {list}. {source} posta kutusuna artık posta düşmez.');
  // No competitor's name, no browser dialog, one form.
  const words = keys.map((key) => enScreens[key] + trScreens[key]).join(' ');
  assert.doesNotMatch(words, /cpanel|plesk|directadmin|polo/i);
  const form = source('components/MailForwarding.tsx');
  assert.doesNotMatch(form, /window\.(confirm|alert|prompt)\(|\bconfirm\(|\balert\(/);
  const manager = source('components/DomainMailManager.tsx');
  assert.doesNotMatch(manager, /method: 'POST',\s*headers: \{ 'Content-Type': 'application\/json' \},\s*body: JSON\.stringify\(\{ source/, 'a second forwarding form');
});

// --- Mounted: the list, the mailbox rows and the form --------------------------

const icons = new Set(['AlertTriangle', 'Check']);
for (const file of ['DomainMailManager', 'MailForwarding']) {
  for (const match of source(`components/${file}.tsx`).matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
    for (const item of match[1].split(',')) if (item.trim()) icons.add(item.trim());
  }
}
const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const i18n = { t: (key, vars) => (vars ? key + JSON.stringify(vars) : key), locale: 'en' };
  export const useI18n = () => i18n;
  export const useMailOutgoingWords = () => i18n;
  export const useNavigate = () => () => true;
  export const useAuth = () => ({ role: 'customer' });
  export const showToast = (...args) => globalThis.currentTest.toasts.push(args);
  export const MailAuthPanel = () => null;
  export const MailSettingsPanel = () => null;
  export const rblSentence = () => null;
  export const MailAutoresponderDialog = () => null;
  export const runBulk = async () => ({ done: [], refused: [], unknown: null, notStarted: [] });
  export const confirmAction = async (request) => { globalThis.currentTest.confirms.push(request); return false; };
`);
const shared = sharedLayer(stub);
const formURL = shared.compile('components/MailForwarding.tsx', { '/lib/confirmAction': stub });
const none = 'data:text/javascript,export default () => null';
const quiet = "data:text/javascript,export const OutgoingNotice = () => null; export const OutgoingRowLine = () => null; export const OutgoingPausedRow = () => null; export const OutgoingLimitDialog = () => null;";
const managerText = source('components/DomainMailManager.tsx')
  .replace("import('./WebmailAccess')", `import('${none}')`)
  .replaceAll("import('./OutgoingMailboxLimits')", `import('${quiet}')`)
  .replace("import('./MailDeliveryLookup')", `import('${none}')`)
  .replace("import('./DomainMailOptions')", `import('${none}')`)
  .replaceAll("import('./MailCopy')", "import('data:text/javascript,export default () => null; export const MailCopyOpen = () => null; export const MailCopyHint = () => null;')")
  .replace("import('./MailboxRecoveryDialog')", `import('${none}')`)
  .replace("import('./MailForwarding')", `import('${formURL}')`);
assert.ok(managerText.includes(formURL), 'the form is no longer loaded lazily');
const compiled = ts.transpileModule(managerText, {
  compilerOptions: { jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
}).outputText.replace(/from ['"]([^'"]+)['"]/g, (_, specifier) => `from '${specifier === 'react' ? reactURL : specifier.endsWith('/confirmAction') ? stub : shared.resolve(specifier)}'`);
const Inner = (await import(dataModule(`import React from '${reactURL}';\n${compiled}`))).DomainMailManager;
const DomainMailManager = (props) => React.createElement(React.Suspense, { fallback: null }, React.createElement(Inner, props));

const accounts = [{ id: 5, address: 'info@example.com', quota_mb: 1024 }, { id: 6, address: 'sales@example.com', quota_mb: 512 }, { id: 7, address: 'plain@example.com', quota_mb: 512 }];
const forwardings = [
  { id: 11, source: 'info@example.com', destination: 'x@example.net,y@example.net', destinations: ['x@example.net', 'y@example.net'], keep_in_mailbox: true, source_is_mailbox: true, version: 'fw1-11' },
  { id: 12, source: 'sales@example.com', destination: 'z@example.net', destinations: ['z@example.net'], keep_in_mailbox: false, source_is_mailbox: true, version: 'fw1-12' },
  { id: 13, source: 'team@example.com', destination: 'info@example.com,w@example.net', destinations: ['info@example.com', 'w@example.net'], keep_in_mailbox: false, source_is_mailbox: false, version: 'fw1-13' },
];
let served = forwardings;

const originalFetch = globalThis.fetch;
let tree;
let calls;
let answerWrite;
function serve(write = () => Response.json({ success: true, id: 99 })) {
  calls = [];
  served = forwardings;
  answerWrite = write;
  globalThis.currentTest = { toasts: [], confirms: [] };
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.window = { innerHeight: 800, innerWidth: 1200, addEventListener() {}, removeEventListener() {} };
  const table = {
    '/api/v1/domains/1/mail/setup': { webmail_available: false },
    '/api/v1/domains/1/mail/outgoing': { enforced: false, state: 'off' },
    '/api/v1/domains/1/mail/accounts': { accounts },
    '/api/v1/domains/1/mail/forwardings': () => ({ forwardings: served, max_destinations: 20 }),
    '/api/v1/domains/1/mail/quota': { plugin_enabled: true, usages: [] },
  };
  globalThis.fetch = (url, options = {}) => {
    const method = options.method || 'GET';
    calls.push({ method, url, body: options.body ? JSON.parse(options.body) : undefined });
    if (method !== 'GET') return Promise.resolve(answerWrite());
    const answer = table[url.split('?')[0]];
    if (!answer) return Promise.resolve(Response.json({ error: 'no such route in this test' }, { status: 404 }));
    return Promise.resolve(Response.json(typeof answer === 'function' ? answer() : answer));
  };
}
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
async function mount() {
  await act(async () => {
    tree = Renderer.create(React.createElement(DomainMailManager, { domainId: 1, domainName: 'example.com' }));
    for (let i = 0; i < 6; i++) await settled();
  });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.currentTest;
  delete globalThis.document;
  delete globalThis.window;
}
const scenario = (name, body) => test(name, async () => {
  try {
    await body();
  } finally {
    await cleanup();
  }
});
const words = (node) => (typeof node === 'string' ? node : (node?.children ?? []).map(words).join(' '));
const attr = (name, value) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined && (value === undefined || node.props[name] === value));
const settle = async (run) => {
  await act(async () => {
    await run();
    for (let i = 0; i < 6; i++) await settled();
  });
};
const press = (node) => settle(() => node.props.onClick({ stopPropagation() {}, preventDefault() {} }));
const menuItem = async (address, id) => {
  await press(attr('data-row-more', address)[0]);
  await press(attr('data-row-menu', address)[0].findAll((node) => node.props['data-row-action'] === id)[0]);
};
const form = () => attr('data-mail-forward-form')[0];
const textarea = () => form().findAll((node) => node.type === 'textarea')[0];
const keepBox = () => attr('data-forward-keep');
const type = (node, value) => settle(() => node.props.onChange({ target: { value } }));
const saveButton = () => form().findAll((node) => node.type === 'button' && words(node).includes('mfwd.save'))[0];

scenario('a forwarded mailbox says in one line where its mail goes', async () => {
  serve();
  await mount();
  assert.equal(words(attr('data-mail-forwarded', 'info@example.com')[0]), 'mfwd.box.also{"list":"x@example.net, y@example.net"}');
  assert.equal(words(attr('data-mail-forwarded', 'sales@example.com')[0]), 'mfwd.box.only{"list":"z@example.net"}');
  assert.equal(attr('data-mail-forwarded', 'plain@example.com').length, 0);
  // The alias line still reads the joined field and the list (unchanged feature).
  assert.match(words(attr('data-mail-aliases', 'info@example.com')[0]), /mail\.aliases\.label\s+team@example\.com/);
});

scenario('a deleted mailbox\'s forwarding is said to stay, before the deletion', async () => {
  serve();
  await mount();
  await menuItem('info@example.com', 'delete');
  const asked = globalThis.currentTest.confirms.at(-1);
  assert.ok(asked.kept.includes('mail.delete.forwardStays{"address":"info@example.com","list":"x@example.net, y@example.net"}'), JSON.stringify(asked.kept));
});

scenario('the Forwarding list says each forwarder in a sentence, with Change…', async () => {
  serve();
  await mount();
  await press(tree.root.findAll((node) => node.type === 'button' && words(node).includes('mail.tab.forwarding'))[0]);
  assert.equal(words(attr('data-forward-row', 11)[0]).trim(), 'mfwd.row.keep{"list":"x@example.net, y@example.net"}');
  assert.equal(words(attr('data-forward-row', 12)[0]).trim(), 'mfwd.row.only{"list":"z@example.net"}');
  assert.equal(words(attr('data-forward-row', 13)[0]).trim(), 'mfwd.row.plain{"list":"info@example.com, w@example.net"}');
  const change = tree.root.findAll((node) => node.type === 'button' && node.props['aria-label'] === 'mfwd.changeNamed{"name":"sales@example.com"}');
  assert.equal(change.length, 1);
  await press(change[0]);
  assert.equal(form().props['data-mail-forward-form'], 12);
  assert.equal(textarea().props.value, 'z@example.net');
  assert.equal(keepBox()[0].props.checked, false, 'a forwarder that sends only elsewhere stays so until changed');
  assert.equal(attr('data-forward-says')[0].props['data-forward-says'], 'mfwd.says.only');
});

scenario('Forward… on a mailbox opens the one form: keep is on, several addresses are sent as a list', async () => {
  serve();
  await mount();
  await menuItem('plain@example.com', 'forward');
  assert.equal(form().props['data-mail-forward-form'], 'new');
  assert.match(words(form()), /mfwd\.editTitle\{"source":"plain@example\.com"\}/);
  assert.equal(keepBox()[0].props.checked, true, '"Keep it in the mailbox too" is not on by default');
  assert.ok(saveButton().props.disabled, 'Save is on with no address');
  assert.match(words(form()), /mfwd\.problem\.none/);
  await type(textarea(), 'a@example.net\nb@example.net, c@example.net;d@example.net');
  assert.equal(attr('data-forward-says')[0].props['data-forward-says'], 'mfwd.says.keep');
  // Turning keep off is said before Save, as a warning.
  await settle(() => keepBox()[0].props.onChange({ target: { checked: false } }));
  const says = attr('data-forward-says')[0];
  assert.equal(says.props['data-forward-says'], 'mfwd.says.only');
  assert.match(says.props.className, /warning/);
  await settle(() => keepBox()[0].props.onChange({ target: { checked: true } }));
  await press(saveButton());
  const write = calls.find((call) => call.method !== 'GET');
  assert.deepEqual(write, { method: 'POST', url: '/api/v1/domains/1/mail/forwardings',
    body: { source: 'plain@example.com', destinations: ['a@example.net', 'b@example.net', 'c@example.net', 'd@example.net'], keep_in_mailbox: true } });
  assert.deepEqual(globalThis.currentTest.toasts.at(-1).slice(0, 2), ['success', 'mail.forwarderCreated']);
  assert.equal(attr('data-mail-forward-form').length, 0, 'the form stays open after Save');
});

scenario('Forward… on a forwarded mailbox changes its forwarder; the address itself in the list is refused', async () => {
  serve();
  await mount();
  await menuItem('info@example.com', 'forward');
  assert.equal(form().props['data-mail-forward-form'], 11);
  assert.equal(textarea().props.value, 'x@example.net\ny@example.net');
  await type(textarea(), 'x@example.net\ninfo@example.com');
  assert.match(words(form()), /mfwd\.problem\.self\{"address":"info@example\.com"\}/);
  assert.ok(saveButton().props.disabled);
  const many = Array.from({ length: 20 }, (_, i) => `p${i}@example.net`);
  await type(textarea(), many.join('\n'));
  assert.equal(attr('data-forward-at-max').length, 1, 'the cap is not said when reached');
  await type(textarea(), [...many, 'q@example.net'].join(','));
  assert.match(words(form()), /mfwd\.problem\.tooMany\{"count":21,"max":20\}/);
  await type(textarea(), 'x@example.net, v@example.net');
  await press(saveButton());
  const write = calls.find((call) => call.method !== 'GET');
  assert.deepEqual(write.body, { id: 11, version: 'fw1-11', destinations: ['x@example.net', 'v@example.net'], keep_in_mailbox: true });
  assert.equal(write.method, 'PUT');
});

scenario('a second forwarder for a forwarded address is not made: that one is changed', async () => {
  serve();
  await mount();
  await press(tree.root.findAll((node) => node.type === 'button' && words(node).includes('mail.tab.forwarding'))[0]);
  await press(tree.root.findAll((node) => node.type === 'button' && words(node).includes('mail.addForwarder'))[0]);
  const sourceInput = form().findAll((node) => node.type === 'input' && node.props.placeholder === 'info')[0];
  await type(sourceInput, 'team');
  await type(textarea(), 'n@example.net');
  assert.match(words(form()), /mfwd\.problem\.exists\{"address":"team@example\.com"\}/);
  assert.ok(saveButton().props.disabled);
  assert.equal(keepBox().length, 0, 'keep is offered for an address that is not a mailbox');
  await press(form().findAll((node) => node.type === 'button' && words(node).includes('mfwd.changeExisting'))[0]);
  assert.equal(form().props['data-mail-forward-form'], 13);
  assert.equal(textarea().props.value, 'info@example.com\nw@example.net\nn@example.net');
  assert.equal(attr('data-forward-says')[0].props['data-forward-says'], 'mfwd.says.plain');
});

scenario('a refusal of the Panel is said in the form\'s words and nothing closes', async () => {
  serve(() => Response.json({ error: 'x', code: 'MAIL_FORWARD_TOO_MANY', vars: { count: '25', max: '20' } }, { status: 400 }));
  await mount();
  await menuItem('plain@example.com', 'forward');
  await type(textarea(), 'a@example.net');
  await press(saveButton());
  const refused = attr('data-forward-refused', 'MAIL_FORWARD_TOO_MANY');
  assert.equal(refused.length, 1);
  assert.equal(words(refused[0]), 'mfwd.problem.tooMany{"address":"plain@example.com","count":"25","max":"20"}');
  assert.equal(attr('data-mail-forward-form').length, 1);
});

scenario('a change built from an earlier state is refused: the form shows what is saved now, and nothing is saved', async () => {
  let refused = false;
  serve(() => {
    if (refused) return Response.json({ success: true });
    refused = true;
    // Someone else changed it meanwhile.
    served = forwardings.map((f) => (f.id === 11 ? { ...f, destination: 'other@example.net', destinations: ['other@example.net'], version: 'fw1-11b' } : f));
    return Response.json({ error: 'x', code: 'SETTINGS_CHANGED', reason: 'email_forwarding' }, { status: 409 });
  });
  await mount();
  await menuItem('info@example.com', 'forward');
  await type(textarea(), 'mine@example.net');
  await press(saveButton());
  assert.equal(words(attr('data-forward-refused', 'SETTINGS_CHANGED')[0]).trim().split('{')[0], 'mfwd.problem.changed');
  assert.equal(textarea().props.value, 'mine@example.net', 'what was typed is thrown away');
  const reread = form().findAll((node) => node.type === 'button' && words(node).includes('mfwd.reread'));
  assert.equal(reread.length, 1, 'no way to see what is saved now');
  await press(reread[0]);
  assert.equal(textarea().props.value, 'other@example.net');
  await press(saveButton());
  const writes = calls.filter((call) => call.method === 'PUT');
  assert.equal(writes.length, 2);
  assert.equal(writes[0].body.version, 'fw1-11');
  assert.equal(writes[1].body.version, 'fw1-11b');
});
