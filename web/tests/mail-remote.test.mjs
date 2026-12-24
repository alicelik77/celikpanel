// The remote copy of the mail (23 Dec 2026): the words exist in both
// languages; every reason the server can give has two sentences; an answer
// that is not understood is not shown as "fine"; reading starts nothing and a
// press sends once; an existing schedule asks and "No" is kept; the passphrase
// is shown only after the person's own password; a new schedule takes the mail
// along only where it can.
//
// Postaların uzak kopyası: iki dilde metin, her nedenin iki cümlesi, okumanın
// hiçbir şey başlatmaması, sorunun "Hayır" yanıtı, parolanın yalnız kişinin
// kendi parolasından sonra gösterilmesi.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, remoteBackupURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enMailRemote } from '../src/i18n/mailRemote/en.ts';
import { trMailRemote } from '../src/i18n/mailRemote/tr.ts';
import { enMailRemoteLinesScreens as enLines } from '../src/i18n/screens/mailRemoteLines/en.ts';
import { trMailRemoteLinesScreens as trLines } from '../src/i18n/screens/mailRemoteLines/tr.ts';
import { enMailNights } from '../src/i18n/mailNights/en.ts';

const libURL = compileSource('lib/mailRemote.ts', (specifier) => { if (specifier === './remoteBackup') return remoteBackupURL; throw new Error(`lib/mailRemote.ts imports ${specifier}`); });
const lib = await import(libURL);
const values = (text) => [...text.matchAll(/\{\w+\}/g)].map((match) => match[0]).sort();
const source = (path) => readFileSync(new URL(`../../${path}`, import.meta.url), 'utf8');

test('every word exists in English and Turkish with the same values', () => {
  for (const [en, tr] of [[enMailRemote, trMailRemote], [enLines, trLines]]) {
    assert.deepEqual(Object.keys(tr).sort(), Object.keys(en).sort());
    for (const key of Object.keys(en)) {
      if (en[key] !== '{done} / {total}') assert.ok(tr[key] !== en[key], `${key} is not translated`);
      assert.deepEqual(values(tr[key]), values(en[key]), key);
    }
  }
});

test('every reason the server can give has its own two sentences', () => {
  const codes = [...source('internal/transport/mail_engine_contracts.go').matchAll(/MailEngineCode\w+\s*=\s*"(\w+)"/g),
    ...source('cmd/panel/mail_remote.go').matchAll(/mailRemoteCode\w+\s*=\s*"(\w+)"/g)].map((match) => match[1]);
  assert.ok(codes.length >= 23, `${codes}`);
  for (const code of codes) {
    assert.deepEqual(lib.remoteReason(code), { why: `mrem.why.${code}`, next: `mrem.next.${code}` });
    assert.ok(lib.isRemoteReason(code) && enMailRemote[`mrem.why.${code}`] && enMailRemote[`mrem.next.${code}`], code);
  }
  assert.equal(lib.remoteReason('something_new').why, 'mrem.why.other');
  assert.match(lib.remoteReason('REMOTE_UNREACHABLE').why, /^rbak\./);
});

const place = (patch = {}) => ({ id: 3, name: 'Depot', manageable: true, ...patch });
const box = (patch = {}) => ({ store: 11, address: 'info@example.test', domain: 'example.test', destination_id: 3, destination: 'Depot', copies: 2, newest_at: '2026-12-22T00:30:00Z', oldest_at: '2026-12-21T00:30:00Z', state: 'current', ...patch });
const plan = { destination_id: 3, destination: 'Depot', keep_daily: 7, keep_weekly: 4, enabled: true };
const view = (patch = {}) => ({ engine: { state: 'ready', program: 'restic', version: '0.18.0' }, plan, destinations: [place()], may_manage: true, accounts: 1, covered: 1, current: 1, late: 0, mailboxes: [box()], left: [], ...patch });
const off = (patch = {}) => view({ engine: { state: 'none', program: 'restic' }, plan: null, covered: 0, current: 0, mailboxes: [], ...patch });

test('the decoder fails closed, and "up to date" needs every mailbox there', () => {
  for (const bad of [null, [], {}, view({ engine: { state: 'odd' } }), view({ covered: undefined }), view({ mailboxes: null }), view({ mailboxes: [box({ state: 'fine' })] }), view({ destinations: [{}] }), view({ plan: {} })]) {
    assert.throws(() => lib.decodeMailRemote(bad), JSON.stringify(bad));
  }
  const stands = (patch) => lib.remoteStands(lib.decodeMailRemote(view(patch)));
  assert.equal(stands({}), 'current');
  assert.equal(stands({ covered: 2 }), 'waiting');
  assert.equal(stands({ late: 1 }), 'late');
  assert.equal(stands({ mailboxes: [box({ state: 'problem', code: 'x' })] }), 'problem');
  assert.equal(stands({ engine: { state: 'missing' } }), 'problem');
  assert.equal(stands({ covered: 0, current: 0 }), 'none');
  assert.equal(stands({ plan: { ...plan, enabled: false } }), 'off');
  const odd = lib.decodeMailRemote(view({ mailboxes: [box({ state: 'problem', code: 'x', class: 'new', who: 'new' })] })).boxes[0];
  assert.deepEqual([odd.class, odd.who], ['unknown', 'administrator']);
});

const say = (key, vars) => Object.entries(vars ?? {}).reduce((text, [name, value]) => text.split(`{${name}}`).join(String(value)), enMailRemote[key] ?? enMailNights[key] ?? enLines[key] ?? key);
globalThis.remoteWords = { locale: 'en', t: say };
const stub = dataModule(`
  import React from '${reactURL}';
  ${['ArrowLeft', 'CheckCheck', 'Copy', 'Download', 'Eye', 'KeyRound', 'Mail', 'MailCheck', 'Plus', 'Send', 'Trash2', 'UploadCloud', 'ShieldAlert', 'ShieldCheck', 'ShieldQuestion', 'AlertTriangle', 'CheckCircle2', 'HelpCircle', 'Hourglass', 'Loader2', 'XCircle'].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => globalThis.remoteWords;
  export const useMailRemoteWords = useI18n;
  export const useAuth = () => ({ role: globalThis.remoteTest.role });
  export const useNavigate = () => () => true;
  export const showToast = (...args) => globalThis.remoteTest.toasts.push(args);
  export const SameDiskNote = (props) => React.createElement('p', null, 'only here ', props.action);
  export const RemoteRefusal = () => React.createElement('p', null, 'refused');
  export const PasswordInput = (props) => React.createElement('input', { id: props.id, type: 'password', value: props.value, onChange: (event) => props.onChange(event.target.value) });
`);
const shared = sharedLayer(stub);
const mine = { '/i18n/mailRemote': stub, '/lib/mailRemote': libURL };
const passURL = shared.compile('components/MailPassphrase.tsx', { ...mine, '/PasswordInput': stub });
const Note = (await import(shared.compile('components/MailRemoteNote.tsx', { ...mine, '/MailNightsParts': stub }))).MailRemoteNote;
const Page = (await import(shared.compile('components/MailRemote.tsx', { ...mine, '/MailPassphrase': passURL, '/RemoteBackupShared': stub }))).MailRemote;
const Along = (await import(shared.compile('components/MailAlong.tsx', { ...mine, '/MailPassphrase': passURL }))).MailAlong;

const words = (node) => (typeof node === 'string' ? node : Array.isArray(node) ? node.map(words).join(' ') : (node?.children ?? []).map(words).join(' '));
const settled = async () => { for (let i = 0; i < 8; i++) await new Promise((resolve) => setTimeout(resolve, 0)); };
const marked = (tree, name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
const press = (tree, name) => act(async () => { const button = marked(tree, name).find((node) => node.type === 'button'); void button.props.onClick(); void button.props.onClick(); await settled(); });

async function mounted(component, props, answer, body, role = 'customer') {
  const kept = { fetch: globalThis.fetch, window: globalThis.window, document: globalThis.document };
  const calls = [];
  globalThis.remoteTest = { role, toasts: [] };
  globalThis.window = { addEventListener() {}, removeEventListener() {}, setTimeout: () => 0, clearTimeout() {}, setInterval: () => 0, clearInterval() {} };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, body: {} };
  globalThis.fetch = async (url, options = {}) => {
    const call = { method: options.method || 'GET', url: String(url), body: options.body && JSON.parse(options.body) };
    calls.push(call);
    if (call.url.endsWith('/2fa/status')) return Response.json({ enabled: false });
    const said = answer(call);
    return said instanceof Response ? said : Response.json(said);
  };
  let tree;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(component, props), { createNodeMock: () => ({ focus() {}, addEventListener() {}, removeEventListener() {}, querySelectorAll: () => [] }) }); await settled(); });
    await body(tree, calls);
  } finally {
    if (tree) await act(async () => tree.unmount());
    Object.assign(globalThis, kept);
    delete globalThis.remoteTest;
  }
}
const sent = (calls) => calls.filter((call) => call.method !== 'GET');

test('an existing schedule asks once, with the size; "No" is kept and sends nothing, "See" only opens the page', async () => {
  const asks = { destination_id: 3, destination: 'Depot', keep_daily: 7, keep_weekly: 4, mailboxes: 3, bytes: 4 << 20 };
  const opened = [];
  let answered = false;
  await mounted(Note, { domainId: 301, onOpen: (on) => opened.push(on) }, (call) => { if (call.method === 'PUT') answered = true; return off(answered ? { plan: { ...plan, enabled: false } } : { asks }); }, async (tree, calls) => {
    assert.match(words(tree.toJSON()), /only here.*Depot.*4\.0 MB in 3 mailboxes/s);
    await press(tree, 'data-mail-remote-yes');
    assert.equal(sent(calls).length, 0);
    assert.equal(opened[0], true);
    await press(tree, 'data-mail-remote-no');
    assert.deepEqual(sent(calls).map((call) => [call.method, call.url, call.body]), [['PUT', '/api/v1/domains/301/mail/remote', { destination_id: 3, keep_daily: 7, keep_weekly: 4, enabled: false }]]);
    assert.equal(marked(tree, 'data-mail-remote-ask').length, 0);
  });
  // Who may only look is not asked.
  await mounted(Note, { domainId: 302, readOnly: true, onOpen() {} }, () => off({ asks }), async (tree) => {
    assert.equal(marked(tree, 'data-mail-remote-no').length + marked(tree, 'data-mail-remote-open').length, 0);
  });
  // A place that lags, and an answer that did not arrive, are not "fine".
  await mounted(Note, { domainId: 303, onOpen() {} }, () => view({ late: 1, current: 0 }), async (tree) => {
    assert.equal(marked(tree, 'data-mail-remote')[0].props['data-mail-remote'], 'late');
  });
  await mounted(Note, { domainId: 304, onOpen() {} }, () => new Response('no', { status: 500 }), async (tree) => {
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.note.unread']));
  });
});

test('opened by "See and turn on" the switch is on and nothing is saved until Save; the passphrase sentence is there before', async () => {
  let saved = false;
  await mounted(Page, { domainId: 311, turnOn: true, onClose() {} }, (call) => { if (call.method === 'PUT') saved = true; return saved ? view({ current: 0, mailboxes: [box({ state: 'waiting', copies: 0 })] }) : off(); }, async (tree, calls) => {
    assert.equal(sent(calls).length, 0);
    assert.equal(marked(tree, 'data-mail-remote-on')[0].props.checked, true);
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.pass.why']));
    const save = tree.root.findAll((node) => node.type === 'button').find((node) => /save/i.test(words(node)) && !/discard/i.test(words(node)));
    await act(async () => { void save.props.onClick(); void save.props.onClick(); await settled(); });
    assert.deepEqual(sent(calls).map((call) => call.body), [{ destination_id: 3, keep_daily: 7, keep_weekly: 4, enabled: true }]);
  });
});

test('the passphrase is read only after the person’s own password, and is gone with the window', async () => {
  const phrase = 'example example example';
  await mounted(Page, { domainId: 321, onClose() {} }, (call) => {
    if (!call.url.endsWith('/passphrase')) return view();
    return call.body.password === 'right' ? { passphrase: phrase } : Response.json({ code: 'PASSPHRASE_PASSWORD_WRONG', message: 'no' }, { status: 403 });
  }, async (tree, calls) => {
    await act(async () => { marked(tree, 'data-mail-passphrase-show')[0].props.onClick(); await settled(); });
    assert.equal(sent(calls).length, 0);
    assert.equal(marked(tree, 'data-mail-passphrase-ask')[0].props.disabled, true);
    const type = (value) => act(async () => { tree.root.findAll((node) => node.type === 'input' && node.props.id === 'mail-passphrase-password')[0].props.onChange({ target: { value } }); });
    await type('wrong');
    await press(tree, 'data-mail-passphrase-ask');
    assert.equal(marked(tree, 'data-mail-passphrase').length, 0);
    assert.equal(tree.root.findAll((node) => node.type === 'input' && node.props.id === 'mail-passphrase-password')[0].props.value, '');
    await type('right');
    await press(tree, 'data-mail-passphrase-ask');
    assert.equal(words(marked(tree, 'data-mail-passphrase')[0]), phrase);
    assert.deepEqual(sent(calls).map((call) => call.url), Array(2).fill('/api/v1/remote-backup/destinations/3/passphrase'));
    await act(async () => { tree.root.findAll((node) => node.type === 'button').find((node) => words(node).trim() === 'Close').props.onClick(); await settled(); });
    assert.ok(!JSON.stringify(tree.toJSON()).includes(phrase));
  });
  // Who does not manage the place reads who holds it.
  await mounted(Page, { domainId: 322, onClose() {} }, () => view({ destinations: [place({ manageable: false })] }), async (tree) => {
    assert.equal(marked(tree, 'data-mail-passphrase-show').length, 0);
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.pass.other']));
  });
});

test('a new store and the deletion of copies left there are asked first and name the one store; nothing else starts', async () => {
  const bad = box({ state: 'problem', code: 'remote_store_missing', class: 'prerequisite', who: 'mail_manager', may_renew: true });
  const left = [box({ store: 21, address: 'old@example.test', state: 'deleted' })];
  const kept = globalThis.confirm;
  await mounted(Page, { domainId: 331, onClose() {} }, (call) => (call.method === 'POST' ? {} : view({ current: 0, mailboxes: [bad], left })), async (tree, calls) => {
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.next.remote_store_missing']));
    globalThis.confirm = () => false;
    await act(async () => { marked(tree, 'data-mail-remote-renew')[0].props.onClick(); marked(tree, 'data-mail-remote-remove')[0].props.onClick(); await settled(); });
    assert.equal(sent(calls).length, 0);
    globalThis.confirm = () => true;
    await act(async () => { marked(tree, 'data-mail-remote-renew')[0].props.onClick(); await settled(); });
    await act(async () => { marked(tree, 'data-mail-remote-remove')[0].props.onClick(); await settled(); });
    await press(tree, 'data-mail-remote-send');
    assert.deepEqual(sent(calls).map((call) => [call.url.split('/mail/remote')[1], call.body]), [['/renew', { store: 11 }], ['/remove', { store: 21 }], ['/send', {}]]);
  });
  globalThis.confirm = kept;
});

test('copies another server sent: sending counts as good, only the administrator says who goes on, and such a line is only taken off the list', async () => {
  const kept = globalThis.confirm;
  const foreign = box({ state: 'problem', code: 'remote_foreign_copies', class: 'prerequisite', who: 'administrator', kept: true, foreign: 2 });
  const answer = view({ mailboxes: [foreign], left: [box({ store: 21, address: 'old@example.test', state: 'deleted', foreign: 1, only_entry: true }), box({ store: 22, address: 'twice@example.test', state: 'off', only_entry: true })] });
  assert.equal(lib.remoteStands(lib.decodeMailRemote(answer)), 'kept');
  assert.equal(lib.boxWord(lib.decodeMailRemote(answer).boxes[0]), 'mrem.state.kept');
  for (const role of ['customer', 'admin']) {
    await mounted(Page, { domainId: role === 'admin' ? 361 : 362, onClose() {} }, (call) => (call.method === 'POST' ? {} : answer), async (tree, calls) => {
      assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.why.remote_foreign_copies']));
      assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.left.foreign']));
      assert.equal(marked(tree, 'data-mail-remote-remove').length, 0);
      assert.equal(marked(tree, 'data-mail-remote-own').length > 0, role === 'admin');
      if (role !== 'admin') return;
      const asked = [];
      globalThis.confirm = (text) => { asked.push(text); return false; };
      await press(tree, 'data-mail-remote-own');
      for (const button of marked(tree, 'data-mail-remote-unlist')) await act(async () => { button.props.onClick(); await settled(); });
      assert.equal(sent(calls).length, 0);
      assert.ok(asked[0].includes(enMailRemote['mrem.own.message']) && asked[0].includes(enMailRemote['mrem.own.first']), asked[0]);
      assert.ok(asked.some((text) => text.includes(enMailRemote['mrem.unlist.foreign'])) && asked.some((text) => text.includes(enMailRemote['mrem.unlist.shared'])));
      globalThis.confirm = () => true;
      await act(async () => { marked(tree, 'data-mail-remote-own')[0].props.onClick(); await settled(); });
      await act(async () => { marked(tree, 'data-mail-remote-unlist')[1].props.onClick(); await settled(); });
      assert.deepEqual(sent(calls).map((call) => [call.url.split('/mail/remote')[1], call.body]), [['/own', {}], ['/remove', { store: 22 }]]);
    }, role);
  }
  globalThis.confirm = kept;
});

test('a place of the earlier owner is said without its name, and what to do stands beside it', async () => {
  const answer = view({ plan: { ...plan, destination_id: 9, destination: '', earlier: true }, covered: 0, current: 0, mailboxes: [] });
  await mounted(Page, { domainId: 371, onClose() {} }, () => answer, async (tree) => {
    assert.ok(tree.root.findAll((node) => node.type === 'option').some((node) => words(node) === enMailRemote['mrem.earlier']));
    assert.equal(marked(tree, 'data-mail-remote-earlier').length, 1);
    assert.ok(!words(tree.toJSON()).includes(enMailNights['mnight.empty']), 'there are mailboxes');
  });
  await mounted(Note, { domainId: 372, onOpen() {} }, () => answer, async (tree) => {
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.note.earlier']));
  });
});

test('a removed program says so; only who may installs it again, and there is no Send', async () => {
  for (const may of [false, true]) {
    await mounted(Page, { domainId: may ? 341 : 342, onClose() {} }, (call) => (call.method === 'POST' ? {} : view({ engine: { state: 'missing', program: 'restic', code: 'engine_missing', may_install: may }, current: 0 })), async (tree, calls) => {
      assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.why.engine_missing']));
      assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.engine.then']));
      assert.equal(marked(tree, 'data-mail-remote-send').length, 0);
      assert.equal(marked(tree, 'data-mail-remote-install').length > 0, may);
      if (!may) return;
      await press(tree, 'data-mail-remote-install');
      assert.deepEqual(sent(calls).map((call) => call.url), ['/api/v1/domains/341/mail/remote/install']);
    }, may ? 'admin' : 'customer');
  }
  // A system that cannot is refused with its reason and offers no switch.
  await mounted(Page, { domainId: 343, onClose() {} }, () => off({ engine: { state: 'unsupported', program: 'restic', code: 'engine_unsupported' } }), async (tree) => {
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.why.engine_unsupported']));
    assert.equal(marked(tree, 'data-mail-remote-on').length, 0);
  });
});

test('a new schedule offers to take the mail along, ticked, only where it can', async () => {
  const told = [];
  const props = (id) => ({ domainId: id, destination: 3, on: null, onChange: (on) => told.push(on), disabled: false });
  await mounted(Along, props(351), () => off(), async (tree, calls) => {
    assert.equal(sent(calls).length, 0);
    assert.deepEqual(told.splice(0), [true]);
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.pass.why']));
  });
  let id = 352;
  for (const answer of [view(), off({ accounts: 0 }), off({ may_manage: false }), off({ engine: { state: 'unsupported' } }), off({ every: plan }), {}]) {
    await mounted(Along, props(id++), () => answer, async (tree) => {
      assert.equal(tree.toJSON(), null);
      assert.deepEqual(told, []);
    });
  }
});

test('what was not checked after a broken connection is not called current, and "sent, not cleared" is told from "not sent"', async () => {
  const locked = (patch) => box({ state: 'problem', code: 'remote_store_locked', class: 'prerequisite', who: 'place_owner', ...patch });
  await mounted(Page, { domainId: 371, onClose() {} }, () => view({ covered: 3, mailboxes: [
    box({ state: 'problem', code: 'remote_unchecked', class: 'unknown', who: 'nobody' }), locked({ store: 12, address: 'kept@example.test', kept: true }), locked({ store: 13, address: 'not@example.test' }),
  ] }), async (tree, calls) => {
    const row = (address) => words(marked(tree, 'data-mail-remote-box').find((node) => node.props['data-mail-remote-box'] === address));
    assert.ok(row('info@example.test').includes(enMailRemote['mrem.state.unknown']) && row('info@example.test').includes(enMailRemote['mrem.next.remote_unchecked']));
    assert.ok(!row('info@example.test').includes(enMailRemote['mrem.state.current']));
    // The heading says that it was sent; what is not cleared is its own line, with the reason.
    assert.ok(row('kept@example.test').includes('The newest copy was sent') && !row('kept@example.test').includes(enMailRemote['mrem.state.prerequisite']));
    assert.deepEqual(marked(tree, 'data-mail-remote-kept').map(words), ['Older copies there are not being cleared.']);
    assert.ok(row('kept@example.test').includes(enMailRemote['mrem.why.remote_store_locked']), row('kept@example.test'));
    assert.ok(row('not@example.test').includes(enMailRemote['mrem.state.prerequisite']) && !row('not@example.test').includes('are not being cleared'));
    assert.equal(sent(calls).length, 0);
  });
});

test('a place that does not answer is said with since when, beside the work that waits for it, and once', async () => {
  const silent = '2026-12-23T03:10:00Z';
  const doing = (since) => box({ state: 'working', work: 'send', done: 1 << 20, total: 4 << 20, silent_since: since });
  const lines = (tree) => marked(tree, 'data-mail-remote-silent').map(words);
  await mounted(Page, { domainId: 372, onClose() {} }, () => view({ mailboxes: [doing(silent)] }), async (tree) => {
    assert.equal(lines(tree).length, 1);
    assert.match(lines(tree)[0], /has not answered since .*2026.*do not need to do anything here: the work goes on by itself/s);
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.work.send']));
  });
  await mounted(Page, { domainId: 373, onClose() {} }, () => view({ mailboxes: [doing(undefined)] }), async (tree) => assert.equal(lines(tree).length, 0));
  const working = { address: 'info@example.test', work: 'send', done: 0, total: 0, silent_since: silent };
  await mounted(Page, { domainId: null, onClose() {} }, () => view({ working, mailboxes: [doing(silent)] }), async (tree) => assert.equal(lines(tree).length, 1), 'admin');
});

test('a store whose settings file is empty is deleted only after the panel’s own question, and only that one', async () => {
  const kept = globalThis.confirm;
  const empty = box({ state: 'problem', code: 'remote_store_empty', class: 'failed', who: 'mail_manager', may_remove: true });
  await mounted(Page, { domainId: 374, onClose() {} }, (call) => (call.method === 'POST' ? {} : view({ current: 0, mailboxes: [empty] })), async (tree, calls) => {
    const asked = [];
    globalThis.confirm = (text) => { asked.push(text); return false; };
    await act(async () => { marked(tree, 'data-mail-remote-over')[0].props.onClick(); await settled(); });
    assert.equal(sent(calls).length, 0);
    assert.ok(asked[0].includes(enMailRemote['mrem.over.message']) && asked[0].includes(enMailRemote['mrem.left.message']), asked[0]);
    globalThis.confirm = () => true;
    await act(async () => { marked(tree, 'data-mail-remote-over')[0].props.onClick(); await settled(); });
    assert.deepEqual(sent(calls).map((call) => [call.url.split('/mail/remote')[1], call.body]), [['/remove', { store: 11 }]]);
  });
  // Not for a wrong passphrase or a place that does not answer, and not for who may only look.
  for (const patch of [{ code: 'remote_passphrase', may_remove: undefined }, { code: 'REMOTE_UNREACHABLE', may_remove: undefined }]) {
    await mounted(Page, { domainId: 375, onClose() {} }, () => view({ mailboxes: [{ ...empty, ...patch }] }), async (tree) => assert.equal(marked(tree, 'data-mail-remote-over').length, 0));
  }
  await mounted(Page, { domainId: 376, readOnly: true, onClose() {} }, () => view({ mailboxes: [empty] }), async (tree) => assert.equal(marked(tree, 'data-mail-remote-over').length, 0));
  globalThis.confirm = kept;
});

test('Problems now tells copies that were sent from mail that does not reach the place', () => {
  const text = source('web/src/components/ProblemsNow.tsx').replace(/\r\n/g, '\n');
  const key = (name, ...given) => {
    const body = new RegExp(`export function ${name}[\\s\\S]*?\\n}\\n`).exec(text)[0];
    return new Function('MAIL_SIGNING_STATES', `return ${body.replace(new RegExp(`^export function ${name}\\(problem[^)]*\\): TranslationKey`), 'function (problem)').replace(/ as TranslationKey/g, '')}`)([])(...given);
  };
  const line = (reason, way) => ['problemTitleKey', 'problemBodyKey'].map((name) => key(name, { kind: 'mail_remote', reason, way }).replace('pnow.mail_remote.', ''));
  assert.deepEqual(line('remote_store_locked', 'kept'), ['title_kept', 'body_kept']);
  assert.deepEqual(line('remote_store_locked'), ['title', 'body_place']);
  assert.deepEqual(line('remote_foreign_copies', 'kept'), ['title_kept', 'body_foreign']);
  assert.deepEqual(line('remote_store_empty'), ['title', 'body_store']);
  for (const words of [enLines, trLines]) assert.match(words['pnow.mail_remote.body_kept'], /\{domain\}/);
});
