// Nightly mail copies (23 Dec 2026): the words exist in both languages; the
// sentence about the same disk is first; a mailbox that could not be copied says why,
// what comes next and when it is tried again, and is called a failure only
// when it is one; "Back up now" sends once and reads again; the number of
// nights is saved only by Save.
//
// Gecelik posta kopyaları: iki dilde metin, aynı disk cümlesi en üstte,
// kopyalanamayan kutunun nedeni ve sonrası, tek istek, yalnız Kaydet'le kayıt.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, remoteBackupURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enMailNights } from '../src/i18n/mailNights/en.ts';
import { trMailNights } from '../src/i18n/mailNights/tr.ts';

const libURL = compileSource('lib/mailNights.ts', (specifier) => { throw new Error(`lib/mailNights.ts imports ${specifier}`); });
const lib = await import(libURL);
const values = (text) => [...text.matchAll(/\{\w+\}/g)].map((match) => match[0]).sort();
const contracts = readFileSync(new URL('../../internal/transport/mail_night_contracts.go', import.meta.url), 'utf8');

test('every word exists in English and Turkish with the same values', () => {
  for (const key of Object.keys(enMailNights)) {
    assert.ok(trMailNights[key] && trMailNights[key] !== enMailNights[key], `${key} is not translated`);
    assert.deepEqual(values(trMailNights[key]), values(enMailNights[key]), key);
  }
});

test('the disk sentence says what can come back and what is lost', () => {
  assert.equal(enMailNights['mnight.sameDisk'], 'This mail is kept only on this server. A deleted message can be brought back, but if the server’s disk is lost, the mail and these copies are lost together.');
  assert.equal(trMailNights['mnight.sameDisk'], 'Bu postalar yalnız bu sunucuda saklanıyor. Silinen bir ileti geri getirilebilir; ama sunucunun diski kaybolursa postalar da bu kopyalar da birlikte kaybolur.');
});

test('every reason the server can give has its own two sentences', () => {
  const codes = [...contracts.matchAll(/MailNightCode\w+\s*=\s*"(\w+)"/g)].map((match) => match[1]);
  assert.ok(codes.length >= 13, `${codes}`);
  for (const code of codes) {
    assert.deepEqual(lib.nightReason(code), { why: `mnight.why.${code}`, next: `mnight.next.${code}` });
    assert.ok(enMailNights[`mnight.why.${code}`] && enMailNights[`mnight.next.${code}`], code);
  }
  assert.equal(lib.nightReason('something_new').why, 'mnight.why.copy_failed');
  assert.equal(lib.nightStateWord({ state: 'failed', class: 'prerequisite' }), 'mnight.state.prerequisite');
  assert.equal(lib.nightStateWord({ state: 'failed', class: 'unknown' }), 'mnight.state.unknown');
});

const box = (patch = {}) => ({ id: 1, address: 'info@example.test', copies: 3, newest_at: '2026-12-22T02:31:00Z', oldest_at: '2026-12-20T02:31:00Z',
  bytes: 2048, messages: 12, state: 'done', ...patch });
const domainView = (patch = {}) => ({ nights: 14, mailboxes: [box()], paused: null, night_running: false, next_night_at: '2026-12-24T02:30:00Z', may_start: true, ...patch });
const serverView = (patch = {}) => ({ nights: 14, min_nights: 3, max_nights: 60, running: false, finished_at: '2026-12-23T02:40:00Z', next_night_at: '2026-12-24T02:30:00Z',
  paused: null, mailboxes: 2, done: 2, copied: 2, copies: 28, bytes: 4096, problems: [], ...patch });

test('the decoders fail closed', () => {
  for (const bad of [null, {}, { nights: 14 }, domainView({ mailboxes: [box({ state: 'odd' })] }), domainView({ mailboxes: [box({ address: '' })] })]) {
    assert.throws(() => lib.decodeDomainNights(bad));
  }
  for (const bad of [null, {}, serverView({ problems: null }), serverView({ bytes: undefined })]) assert.throws(() => lib.decodeServerNights(bad));
  assert.equal(lib.decodeDomainNights(domainView({ mailboxes: [box({ state: 'failed', reason_code: 'x', class: 'new' })] })).boxes[0].class, 'unknown');
});

const say = (key, vars) => Object.entries(vars ?? {}).reduce((text, [name, value]) => text.split(`{${name}}`).join(String(value)), enMailNights[key] ?? key);
globalThis.nightWords = { locale: 'en', t: say };
const stub = dataModule(`
  import React from '${reactURL}';
  ${['Archive', 'Mail', 'Undo2', 'ShieldAlert', 'ShieldCheck', 'ShieldQuestion', 'UploadCloud', 'AlertTriangle', 'CheckCircle2', 'HelpCircle', 'Hourglass', 'Loader2', 'XCircle', 'Trash2'].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => globalThis.nightWords;
  export const useMailNightsWords = useI18n;
  export const useMailBackWords = useI18n;
  export const useMailRemoteWords = useI18n;
  export const useAuth = () => ({ role: globalThis.nightTest.role });
  export const useNavigate = () => () => true;
  export const Link = (props) => React.createElement('a', { href: props.to }, props.children);
  export const showToast = (...args) => globalThis.nightTest.toasts.push(args);
  export const PageHeader = (props) => React.createElement('h1', null, props.title);
`);
const shared = sharedLayer(stub);
const partsURL = shared.compile('components/MailNightsParts.tsx', { '/i18n/mailNights': stub, '/lib/mailNights': libURL });
const remoteLibURL = compileSource('lib/mailRemote.ts', (specifier) => { if (specifier === './remoteBackup') return remoteBackupURL; throw new Error(`lib/mailRemote.ts imports ${specifier}`); });
// How the remote copy stands has its own test (mail-remote.test.mjs); here nothing is sent anywhere.
const noteURL = shared.compile('components/MailRemoteNote.tsx', { '/i18n/mailRemote': stub, '/lib/mailRemote': remoteLibURL, '/MailNightsParts': partsURL });
const remoteOff = { engine: { state: 'none', program: 'restic' }, destinations: [], may_manage: true, accounts: 1, covered: 0, current: 0, late: 0, mailboxes: [], left: [] };
const tab = (await import(shared.compile('components/DomainMailBackups.tsx', { '/i18n/mailNights': stub, '/i18n/mailBack': stub, '/lib/mailNights': libURL, '/MailNightsParts': partsURL, '/MailRemoteNote': noteURL }))).DomainMailBackups;
const page = (await import(shared.compile('components/MailBackupsPage.tsx', { '/i18n/mailNights': stub, '/lib/mailNights': libURL, '/MailNightsParts': partsURL, '/MailRemoteNote': noteURL }))).MailBackupsPage;

const words = (node) => (typeof node === 'string' ? node : (node?.children ?? []).map(words).join(' '));
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
async function mounted(component, props, { role = 'customer', answers }, body) {
  const kept = { fetch: globalThis.fetch, window: globalThis.window, document: globalThis.document };
  const calls = [];
  globalThis.nightTest = { role, toasts: [] };
  globalThis.window = { addEventListener() {}, removeEventListener() {}, setTimeout: () => 0, clearTimeout() {}, setInterval: () => 0, clearInterval() {} };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, body: {} };
  globalThis.fetch = async (url, options = {}) => {
    const method = options.method || 'GET';
    if (url.endsWith('/mail/remote')) return Response.json(remoteOff);
    calls.push({ method, url, body: options.body });
    return Response.json(answers[method]());
  };
  let tree;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(component, props)); for (let i = 0; i < 5; i++) await settled(); });
    await body(tree, calls);
  } finally {
    if (tree) await act(async () => tree.unmount());
    Object.assign(globalThis, kept);
    delete globalThis.nightTest;
  }
}
const marked = (tree, name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);

test('the tab says the disk sentence first, then each mailbox; Back up now sends once and reads again', async () => {
  let queued = false;
  await mounted(tab, { domainId: 101 }, { answers: { GET: () => domainView({ mailboxes: [box({ state: queued ? 'queued' : 'done' })] }), POST: () => { queued = true; return { queued: 1 }; } } }, async (tree, calls) => {
    const text = words(tree.toJSON());
    assert.ok(text.indexOf('disk is lost') < text.indexOf('info@example.test'));
    assert.match(text, /Copies kept: 3; newest/);
    assert.match(text, /The copies take 2\.0 KB of their own/);
    const button = marked(tree, 'data-mail-night-start').find((node) => node.type === 'button');
    await act(async () => { void button.props.onClick(); void button.props.onClick(); for (let i = 0; i < 6; i++) await settled(); });
    assert.deepEqual(calls.map((call) => call.method), ['GET', 'POST', 'GET']);
    assert.equal(marked(tree, 'data-mail-night-box')[0].props['data-mail-night-state'], 'queued');
    assert.equal(marked(tree, 'data-mail-night-start').find((node) => node.type === 'button').props.disabled, true);
  });
});

test('a mailbox that could not be copied says why and when it is tried again; a pause names who acts', async () => {
  const failed = box({ state: 'failed', reason_code: 'mailbox_busy', class: 'prerequisite', next_try_at: '2026-12-23T11:00:00Z' });
  const paused = { code: 'disk_low', since: '2026-12-23T02:30:00Z', retry_at: '2026-12-23T11:00:00Z' };
  for (const role of ['customer', 'admin']) {
    await mounted(tab, { domainId: role === 'admin' ? 103 : 102 }, { role, answers: { GET: () => domainView({ mailboxes: [failed], paused, may_start: false }) } }, async (tree) => {
      const text = words(tree.toJSON());
      assert.match(text, /The mailbox kept changing.*copied once it comes to rest.*tried again by itself on/s);
      assert.match(text, /Cannot be copied now/);
      assert.doesNotMatch(text, /Last copy failed/);
      assert.match(text, /No mailbox can be copied at the moment/);
      assert.match(text, role === 'admin' ? /kit\.guidance\.who\.you/ : /kit\.guidance\.who\.administrator/);
      // What only the administrator can do is not asked of a customer.
      assert.equal(/Free space on the disk/.test(text), role === 'admin');
      assert.equal(marked(tree, 'data-mail-night-start').length, 0);
    });
  }
});

test('the administrator page changes the number of nights only with Save and refuses a number outside the range', async () => {
  let nights = 14;
  await mounted(page, {}, { role: 'admin', answers: { GET: () => serverView({ nights, problems: [{ address: 'a@example.test', domain: 'example.test', reason_code: 'copy_failed', class: 'failed', detail: 'x' }] }),
    PUT: () => { nights = 30; return serverView({ nights }); } } }, async (tree, calls) => {
    assert.match(words(tree.toJSON()), /Mailboxes with a copy: 2 of 2.*The copy could not be made\..*tried again by itself next night/s);
    // One domain may send its own mail elsewhere: the server's page must not say all of it is only here.
    assert.ok(words(tree.toJSON()).includes(enMailNights['mnight.sameDiskServer']) && !words(tree.toJSON()).includes(enMailNights['mnight.sameDisk']));
    const type = async (value) => act(async () => { tree.root.findByProps({ id: 'mail-nights-kept' }).props.onChange({ target: { value } }); });
    const saveButton = () => marked(tree, 'data-save').find((node) => node.type === 'button');
    await type('2');
    assert.equal(saveButton().props.disabled, true);
    assert.match(words(tree.toJSON()), /Enter a number from 3 to 60/);
    await type('30');
    assert.equal(calls.filter((call) => call.method === 'PUT').length, 0);
    await act(async () => { saveButton().props.onClick(); for (let i = 0; i < 6; i++) await settled(); });
    assert.deepEqual(calls.filter((call) => call.method === 'PUT').map((call) => call.body), ['{"nights":30}']);
    assert.equal(marked(tree, 'data-save').length, 0);
  });
});

test('Back up now is closed for an hour after it copied every mailbox and says until when', async () => {
  await mounted(tab, { domainId: 104 }, { answers: { GET: () => domainView({ press_again_at: '2026-12-23T11:00:00Z' }) } }, async (tree) => {
    assert.equal(marked(tree, 'data-mail-night-start').find((node) => node.type === 'button').props.disabled, true);
    assert.match(words(tree.toJSON()), /was pressed for every mailbox within the last hour\. It can be pressed again after/);
  });
});

test('deleting all copies but the newest is offered only while the disk is nearly full, asks first and follows to the end', async () => {
  const paused = { code: 'disk_low', since: '2026-12-23T02:30:00Z', retry_at: '2026-12-23T11:00:00Z' };
  await mounted(page, {}, { role: 'admin', answers: { GET: () => serverView({ older_copies: 26 }) } }, async (tree) => {
    assert.equal(marked(tree, 'data-mail-night-thin').length, 0);
  });
  let running = true;
  const thin = () => ({ running, removed: running ? 9 : 26, failed: 0 });
  await mounted(page, {}, { role: 'admin', answers: { GET: () => { running = false; return serverView({ paused, older_copies: 26, may_thin: true, thin: thin() }); },
    POST: () => { running = true; return serverView({ paused, older_copies: 26, thin: thin() }); } } }, async (tree, calls) => {
    const button = marked(tree, 'data-mail-night-thin').find((node) => node.type === 'button');
    let question;
    globalThis.confirm = (_, request) => { question = request; return false; };
    await act(async () => { button.props.onClick(); for (let i = 0; i < 4; i++) await settled(); });
    delete globalThis.confirm;
    // The question names what is deleted and the room the copies hold; nothing was sent yet.
    assert.match(question.lost.join(' | '), /Older copies: 26.*hold 4\.0 KB of the disk/);
    assert.deepEqual(calls.map((call) => call.method), ['GET']);
    const steps = [];
    const kept = globalThis.setTimeout;
    globalThis.setTimeout = (run) => kept(run, 0);
    let end;
    try { await act(async () => { end = await question.action({ steps: (list) => steps.push(list[0].label) }); }); } finally { globalThis.setTimeout = kept; }
    assert.deepEqual(steps, ['Copies deleted: 9']);
    assert.deepEqual(end, { state: 'done', title: 'Older copies deleted: 26' });
    assert.equal(calls.find((call) => call.method === 'POST').url, '/api/v1/mail/backups/keep-newest');
  });
});

// 24 Dec 2026: a tab left open while the panel restarted for its update kept
// the old answer until "Try again" was pressed: one failed read ended its polls.
test('the tab asks again by itself after a read that failed', async () => {
  const kept = { set: globalThis.setInterval, clear: globalThis.clearInterval };
  const polls = new Map();
  let made = 0;
  globalThis.setInterval = (run, ms) => { made += 1; polls.set(made, { run, ms }); return made; };
  globalThis.clearInterval = (id) => { polls.delete(id); };
  let down = false;
  try {
    await mounted(tab, { domainId: 101 }, { answers: { GET: () => { if (down) throw new Error('the panel restarts'); return domainView(); } } }, async (tree, calls) => {
      const own = () => [...polls.values()].filter((poll) => poll.ms === 60_000);
      const tick = async () => { const reads = own(); await act(async () => { for (const poll of reads) poll.run(); for (let i = 0; i < 6; i++) await settled(); }); };
      const stale = () => words(tree.toJSON()).includes('common.staleNotice');
      down = true;
      await tick();
      assert.ok(stale(), 'the earlier answer is marked');
      down = false;
      const before = calls.length;
      await tick();
      assert.equal(calls.length, before + 1, 'read again without a press');
      assert.ok(!stale());
    });
  } finally {
    globalThis.setInterval = kept.set;
    globalThis.clearInterval = kept.clear;
  }
});
