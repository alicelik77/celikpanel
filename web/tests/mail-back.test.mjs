// Bringing mail back (23 Dec 2026): the words exist in both languages; every
// reason the server can give has two sentences; what is chosen is counted and
// sent exactly; a look and a return are each sent once and only by a press;
// what a stranger wrote is text; the end says how many came back and never
// "nothing" when some did.
//
// Posta geri getirme: iki dilde metin, her nedenin iki cümlesi, seçimin tam
// gönderilmesi, yalnız basınca tek istek, yabancının yazdığı yalnız metindir.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, remoteBackupURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enMailBack } from '../src/i18n/mailBack/en.ts';
import { trMailBack } from '../src/i18n/mailBack/tr.ts';
import { enMailNights } from '../src/i18n/mailNights/en.ts';
import { enMailRemote } from '../src/i18n/mailRemote/en.ts';

const only = (file, name, url) => (specifier) => { if (specifier === name) return url; throw new Error(`${file} imports ${specifier}`); };
const libURL = compileSource('lib/mailBack.ts', only('lib/mailBack.ts', './mailRemote', compileSource('lib/mailRemote.ts', only('lib/mailRemote.ts', './remoteBackup', remoteBackupURL))));
const lib = await import(libURL);
const values = (text) => [...text.matchAll(/\{\w+\}/g)].map((match) => match[0]).sort();
const source = (name) => readFileSync(new URL(`../../internal/transport/${name}`, import.meta.url), 'utf8');

test('every word exists in English and Turkish with the same values', () => {
  assert.deepEqual(Object.keys(trMailBack).sort(), Object.keys(enMailBack).sort());
  for (const key of Object.keys(enMailBack)) {
    assert.ok(trMailBack[key] !== enMailBack[key], `${key} is not translated`);
    assert.deepEqual(values(trMailBack[key]), values(enMailBack[key]), key);
  }
});

test('every reason the server can give has its own two sentences', () => {
  const own = [...source('mail_back_contracts.go').matchAll(/MailBackCode\w+\s*=\s*"(\w+)"/g)].map((match) => match[1]);
  assert.ok(own.length >= 10, `${own}`);
  for (const code of own) assert.equal(lib.backReasonWords(code).why, `mback.why.${code}`, code);
  const nights = [...source('mail_night_contracts.go').matchAll(/MailNightCode\w+\s*=\s*"(\w+)"/g)].map((match) => match[1]);
  for (const code of [...own, ...nights, 'something_new']) {
    const { why, next } = lib.backReasonWords(code);
    assert.ok((enMailBack[why] ?? enMailNights[why]) && (enMailBack[next] ?? enMailNights[next]), code);
  }
  assert.equal(lib.backReasonOf({ code: 'x', class: 'new' }).class, 'unknown');
  assert.equal(lib.backReasonOf({}), null);
});

const part = (patch = {}) => ({ account_id: 1, address: 'info@example.test', copy_at: '2026-12-22T02:31:00Z', missing: 5, folders: [{ name: '', missing: 3 }, { name: 'Arşiv', missing: 2 }], ...patch });
const job = (patch = {}) => ({ known: true, state: 'ready', parts: [part()], ...patch });
const ID = '0123456789abcdef0123456789abcdef';

test('the decoders fail closed', () => {
  for (const bad of [null, {}, { known: true, parts: [] }, { known: true, state: 'odd', parts: [] }, { known: true, state: 'ready' }, job({ parts: [part({ folders: null })] })]) {
    assert.throws(() => lib.decodeBackJob(bad), JSON.stringify(bad));
  }
  for (const bad of [null, {}, { copies: [{}] }]) assert.throws(() => lib.decodeBackCopies(bad));
  for (const bad of [null, {}, { messages: [{}] }]) assert.throws(() => lib.decodeBackMessages(bad));
  assert.equal(lib.decodeBackJob({ known: false, parts: [] }).known, false);
});

test('what is chosen is counted and named exactly', () => {
  const { parts } = lib.decodeBackJob(job());
  let chosen = new Map();
  assert.deepEqual(lib.choicesOf(chosen, parts), []);
  chosen = lib.chooseRow(lib.chooseRow(chosen, 0, 0, 2, true), 0, 0, 0, true);
  assert.deepEqual(lib.choicesOf(chosen, parts), [{ part: 0, folder: 0, rows: [0, 2] }]);
  chosen = lib.chooseFolders(chosen, [[0, 0], [0, 1]], true);
  assert.equal(lib.chosenCount(chosen, parts), 5);
  chosen = lib.chooseRow(chosen, 0, 0, 1, false);
  assert.equal(lib.isChosen(chosen, 0, 0, 1), false);
  assert.equal(lib.chosenCount(chosen, parts), 4);
  assert.deepEqual(lib.choicesOf(chosen, parts), [{ part: 0, folder: 0, all: true, rows: [1] }, { part: 0, folder: 1, all: true }]);
  chosen = lib.chooseRow(lib.chooseRow(chosen, 0, 1, 0, false), 0, 1, 1, false);
  assert.deepEqual(lib.choicesOf(chosen, parts), [{ part: 0, folder: 0, all: true, rows: [1] }]);
  assert.equal(lib.chosenCount(lib.chooseFolders(chosen, [[0, 0], [0, 1]], false), parts), 0);
});

const say = (key, vars) => Object.entries(vars ?? {}).reduce((text, [name, value]) => text.split(`{${name}}`).join(String(value)), enMailBack[key] ?? enMailNights[key] ?? enMailRemote[key] ?? key);
globalThis.backWords = { locale: 'en', t: say };
const stub = dataModule(`
  import React from '${reactURL}';
  ${['ArrowLeft', 'ChevronDown', 'ChevronRight', 'MailCheck', 'MailSearch', 'Square', 'Undo2', 'ShieldAlert', 'AlertTriangle', 'CheckCircle2', 'HelpCircle', 'Hourglass', 'Loader2', 'XCircle'].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => globalThis.backWords;
  export const useMailBackWords = useI18n;
  export const SameDiskNote = () => React.createElement('p', null, 'disk');
  export const useNavigate = () => () => true;
  export const Link = (props) => React.createElement('a', { href: props.to }, props.children);
  export const showToast = (...args) => globalThis.backTest.toasts.push(args);
`);
const shared = sharedLayer(stub);
const page = (await import(shared.compile('components/MailBack.tsx', { '/i18n/mailBack': stub, '/lib/mailBack': libURL, '/MailNightsParts': stub }))).MailBack;
const words = (node) => (typeof node === 'string' ? node : Array.isArray(node) ? node.map(words).join(' ') : (node?.children ?? []).map(words).join(' '));
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
const marked = (tree, name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
const press = (tree, name) => act(async () => { const button = marked(tree, name).find((node) => node.type === 'button'); void button.props.onClick(); void button.props.onClick(); for (let i = 0; i < 6; i++) await settled(); });
const buttonNamed = (tree, text) => tree.root.findAll((node) => node.type === 'button').find((node) => words(node).includes(text) || node.props['aria-label'] === text);

async function mounted(domainId, answer, body) {
  const kept = { fetch: globalThis.fetch, window: globalThis.window, document: globalThis.document, setInterval: globalThis.setInterval };
  const calls = [];
  const ticks = [];
  globalThis.backTest = { toasts: [] };
  globalThis.window = { addEventListener() {}, removeEventListener() {} };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, body: {} };
  globalThis.setInterval = (run) => { ticks.push(run); return 0; };
  globalThis.fetch = async (url, options = {}) => {
    const path = String(url).split('/mail/restore')[1];
    calls.push({ method: options.method || 'GET', path, body: options.body && JSON.parse(options.body) });
    return Response.json(answer(options.method || 'GET', path));
  };
  let tree;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(page, { domainId, boxes: [{ id: 7, address: 'info@example.test' }, { id: 8, address: 'b@example.test' }], onClose() {} }), { createNodeMock: () => ({ focus() {} }) }); for (let i = 0; i < 6; i++) await settled(); });
    await body(tree, calls, () => act(async () => { for (const run of ticks.splice(0)) run(); for (let i = 0; i < 6; i++) await settled(); }));
  } finally {
    if (tree) await act(async () => tree.unmount());
    Object.assign(globalThis, kept);
    delete globalThis.backTest;
  }
}
const copies = { copies: [{ at: '2026-12-22T02:31:00Z', messages: 9 }, { at: '2026-12-21T02:31:00Z', messages: 8 }] };

test('opening the page starts nothing; a press looks once; the chosen messages are sent once and the end counts them', async () => {
  let state = job();
  await mounted(201, (method, path) => {
    if (method === 'POST' && path === '') return { job: ID, accepted: true };
    if (path.startsWith('/messages')) return { messages: [{ row: 0, at: '2026-12-20T10:00:00Z', from: 'a@example.test', subject: '<b>bold</b>' }, { row: 1, at: '2026-12-19T10:00:00Z' }] };
    if (path === '/put') { state = job({ state: 'putting', done: 1, total: 2 }); return { job: ID, accepted: true, chosen: 2 }; }
    return path.startsWith('/status') ? state : copies;
  }, async (tree, calls, tick) => {
    assert.deepEqual(calls.map((call) => call.method), ['GET']);
    assert.match(words(tree.toJSON()), /not the text\. Each look is written to the activity log/);
    await press(tree, 'data-mail-back-look');
    assert.deepEqual(calls.filter((call) => call.method === 'POST').map((call) => call.body), [{ mailbox: 7, until: '2026-12-22T02:31:00Z' }]);
    assert.equal(marked(tree, 'data-mail-back-put').find((node) => node.type === 'button').props.disabled, true);
    await act(async () => { buttonNamed(tree, 'Show the messages of Inbox').props.onClick(); for (let i = 0; i < 6; i++) await settled(); });
    // Markup in a subject is text on the screen.
    assert.match(words(tree.toJSON()), /<b>bold<\/b>/);
    assert.match(words(tree.toJSON()), /\(no sender\).*\(no subject\)/s);
    const tick1 = tree.root.findAll((node) => node.type === 'input' && node.props['aria-label'] === 'Choose the message “(no subject)”')[0];
    const all = tree.root.findAll((node) => node.type === 'input' && node.props['aria-label'] === 'Choose all messages of Arşiv')[0];
    await act(async () => { tick1.props.onChange({ target: { checked: true } }); });
    await act(async () => { all.props.onChange({ target: { checked: true } }); });
    assert.match(words(tree.toJSON()), /Chosen: 3/);
    await press(tree, 'data-mail-back-put');
    assert.deepEqual(calls.filter((call) => call.path === '/put').map((call) => call.body), [{ job: ID, choices: [{ part: 0, folder: 0, rows: [1] }, { part: 0, folder: 1, all: true }] }]);
    assert.match(words(tree.toJSON()), /Putting back 1 of 2/);
    state = job({ state: 'done', done: 2, total: 2, parts: [part({ chosen: 3, restored: 2, skipped: 1, folders: [] })] });
    await tick();
    assert.match(words(tree.toJSON()), /Done: 2 messages are back.*Not brought back a second time.*: 1\./s);
    // The end is told once: it does not ask the server without end.
    const before = calls.length;
    for (let i = 0; i < 10; i++) await act(async () => { await settled(); });
    assert.equal(calls.length, before);
  });
});

test('a return that ended half way says how many came back and why, and an unknown end is not called a failure', async () => {
  let state = job({ state: 'putting', done: 100, total: 250 });
  await mounted(202, (method, path) => (method === 'POST' && path === '' ? { job: ID, accepted: true } : path.startsWith('/status') ? state : copies), async (tree, calls, tick) => {
    await press(tree, 'data-mail-back-look');
    state = job({ state: 'stopped', done: 250, total: 250, code: 'mailbox_full', class: 'prerequisite',
      parts: [part({ chosen: 250, restored: 200, needed_bytes: 7 << 20, room_bytes: 3 << 20, code: 'mailbox_full', class: 'prerequisite' })] });
    await tick();
    const text = words(tree.toJSON());
    assert.match(text, /Brought back: 200 of 250/);
    assert.match(text, /need 7\.0 MB, and the mailbox has 3\.0 MB left/);
    assert.doesNotMatch(text, /Nothing was brought back/);
    assert.equal(calls.filter((call) => call.method === 'POST').length, 1);
  });
  state = job({ state: 'putting', done: 100, total: 250 });
  await mounted(203, (method, path) => (method === 'POST' && path === '' ? { job: ID, accepted: true } : path.startsWith('/status') ? state : copies), async (tree, calls, tick) => {
    await press(tree, 'data-mail-back-look');
    state = { known: false, parts: [] };
    await tick();
    assert.equal(marked(tree, 'data-mail-back-reason')[0].props['data-mail-back-reason'], 'interrupted');
    assert.equal(marked(tree, 'data-guidance')[0].props['data-guidance'], 'unknown');
  });
});

test('a refusal, no copy, and nothing missing each say what comes next', async () => {
  await mounted(204, (method, path) => (method === 'POST' ? { accepted: false, code: 'server_busy', class: 'prerequisite' } : copies), async (tree) => {
    await press(tree, 'data-mail-back-look');
    assert.match(words(tree.toJSON()), /as many mailboxes as it may.*Try again in a few minutes/s);
  });
  await mounted(205, () => ({ copies: [], running: ID }), async (tree) => {
    assert.match(words(tree.toJSON()), /Mail is being brought back in this domain now.*There is no copy yet/s);
  });
  await mounted(206, (method, path) => (method === 'POST' ? { job: ID, accepted: true } : path.startsWith('/status') ? job({ parts: [part({ missing: 0, folders: [] })] }) : copies), async (tree) => {
    await press(tree, 'data-mail-back-look');
    assert.match(words(tree.toJSON()), /No message is missing.*look in its other folders, such as Trash/s);
    assert.equal(marked(tree, 'data-mail-back-put').length, 0);
  });
  // A list that is full, also with nothing in it, never says "nothing".
  const full = job({ parts: [part({ missing: 2, folders: [{ name: '', missing: 2 }], unlisted: 1500 }), part({ address: 'b@example.test', missing: 0, folders: [], unlisted: 7 })] });
  await mounted(207, (method, path) => (method === 'POST' ? { job: ID, accepted: true } : path.startsWith('/status') ? full : copies), async (tree) => {
    await press(tree, 'data-mail-back-look');
    assert.match(words(tree.toJSON()), /1,507 messages are not in it.*look again for the rest/s);
    assert.match(words(tree.toJSON()), /not in this list: 7/);
    assert.doesNotMatch(words(tree.toJSON()), /No message is missing/);
  });
  await mounted(208, (method, path) => (method === 'POST' ? { job: ID, accepted: true } : path.startsWith('/status') ? job({ parts: [part({ missing: 0, folders: [], unlisted: 7 })] }) : copies), async (tree) => {
    await press(tree, 'data-mail-back-look');
    assert.doesNotMatch(words(tree.toJSON()), /No message is missing/);
  });
});

test('the copies of a remote place are chosen by the place, brought here first, and a refusal of the place is said in its words', async () => {
  let state = job({ state: 'fetching', parts: [], fetch: { mailbox: 1, mailboxes: 2, done: 1 << 20, total: 4 << 20 } });
  await mounted(209, (method, path) => {
    if (method === 'POST' && path === '') return { job: ID, accepted: true };
    if (path.startsWith('/status')) return state;
    // A remote place's copies come without their number of messages.
    return { copies: path.includes('place=3') ? copies.copies.map(({ at }) => ({ at })) : copies.copies, places: [{ id: 3, name: 'Depot' }] };
  }, async (tree, calls, tick) => {
    const place = tree.root.findAll((node) => node.type === 'select' && node.props.id === 'mail-back-place')[0];
    const days = () => words(tree.root.findAll((node) => node.type === 'select' && node.props.id === 'mail-back-day')[0]);
    assert.match(days(), /9 messages/);
    await act(async () => { place.props.onChange({ target: { value: '3' } }); for (let i = 0; i < 6; i++) await settled(); });
    assert.equal(calls.at(-1).path, '?mailbox=7&place=3');
    assert.ok(days() && !/messages/.test(days()), days());
    await press(tree, 'data-mail-back-look');
    assert.deepEqual(calls.filter((call) => call.method === 'POST').map((call) => call.body), [{ mailbox: 7, until: '2026-12-22T02:31:00Z', place: 3 }]);
    assert.match(words(tree.toJSON()), /1\.0 MB/);
    state = job({ state: 'stopped', parts: [], code: 'remote_passphrase', class: 'prerequisite' });
    await tick();
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.why.remote_passphrase']));
    assert.ok(words(tree.toJSON()).includes(enMailRemote['mrem.next.remote_passphrase']));
  });
});

// The domain's mail section with its shipped page and router address; the
// tabs' own screens are stand-ins.
const icons = [...readFileSync(new URL('../src/components/DomainMailManager.tsx', import.meta.url), 'utf8').matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)].flatMap((match) => match[1].split(',').map((name) => name.trim()));
const parts = dataModule(`
  import React from '${reactURL}';
  ${[...new Set([...icons, 'AlertTriangle', 'ShieldAlert', 'CheckCircle2', 'HelpCircle', 'Hourglass', 'Loader2', 'XCircle', 'MailCheck', 'MailSearch', 'Square', 'Undo2', 'ArrowLeft', 'ChevronDown', 'ChevronRight'])].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const OutgoingNotice = () => null; export const OutgoingRowLine = () => null; export const OutgoingPausedRow = () => null; export const OutgoingLimitDialog = () => null; export const MailCopyOpen = () => null; export const MailCopyHint = () => null;
  export const useI18n = () => globalThis.backWords;
  export const useAuth = () => ({ role: 'customer' });
  export const useNavigate = () => () => true;
  export const showToast = () => {};
  export const Link = () => null; export const MailAuthPanel = () => null; export const MailSettingsPanel = () => null; export const rblSentence = () => null;
  export const MailAutoresponderDialog = () => null; export const runBulk = async () => ({ done: [], refused: [], unknown: null, notStarted: [] });
  export const SectionParts = (props) => props.render({ readOnly: false });
  export const useLocation = () => { const [, again] = React.useState(0); globalThis.backAddress.moved = () => again((n) => n + 1); return { pathname: '/domains/example.test', search: globalThis.backAddress.search, hash: '' }; };
  export const replaceCurrentRouterURL = (to) => { globalThis.backAddress.search = new URL(to, 'https://panel.test').search; globalThis.backAddress.moved(); return true; };
  export default () => null;
`);
const nights = dataModule(`import React from '${reactURL}'; export default (props) => React.createElement('button', { 'data-open-back': '', onClick: () => props.onBringBack([{ id: 7, address: 'info@example.test' }]) });`);
const sectionsURL = compileSource('components/domain/sections.ts', () => parts);
const section = sharedLayer(parts);
let managerURL = section.compile('components/DomainMailManager.tsx');
{
  let text = Buffer.from(managerURL.split('base64,')[1], 'base64').toString('utf8');
  text = text.replace(/import\('\.\/(\w+)'\)/g, (_, name) => `import('${name === 'MailBack' ? shared.compile('components/MailBack.tsx', { '/i18n/mailBack': stub, '/lib/mailBack': libURL, '/MailNightsParts': stub }) : name === 'DomainMailBackups' ? nights : parts}')`);
  managerURL = dataModule(text);
}
const { MailSection } = await import(section.compile('components/domain/sections/MailSection.tsx', { '/DomainMailManager': managerURL, '/sections': sectionsURL, '/SectionParts': parts, '/router': parts }));
const { withPlace } = await import(sectionsURL);

test('what came back is still shown after a reload, until another is started or it is left behind', async () => {
  const kept = { fetch: globalThis.fetch, window: globalThis.window, document: globalThis.document };
  const calls = [];
  let status = job({ state: 'done', done: 2, total: 2, parts: [part({ chosen: 2, restored: 2 })] });
  globalThis.backTest = { toasts: [] };
  globalThis.backAddress = { search: '?section=mail' };
  globalThis.window = { addEventListener() {}, removeEventListener() {}, innerWidth: 1200, innerHeight: 800 };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, body: {} };
  globalThis.fetch = async (url, options = {}) => {
    const path = String(url).split('/mail/')[1];
    calls.push(`${options.method || 'GET'} ${path}`);
    if (path === 'accounts') return Response.json({ accounts: [{ id: 7, address: 'info@example.test', quota_mb: 1024 }] });
    if (path === 'forwardings') return Response.json({ forwardings: [] });
    if (path.startsWith('restore/status')) return Response.json(status);
    if (path === 'restore' && options.method === 'POST') return Response.json({ job: ID, accepted: true });
    if (path.startsWith('restore')) return Response.json(copies);
    return Response.json({ error: 'not in this test' }, { status: 404 });
  };
  let tree;
  const wait = async () => { for (let i = 0; i < 12; i++) await settled(); };
  const open = async (domain = 301, canView = () => true) => {
    if (tree) await act(async () => tree.unmount());
    await act(async () => {
      tree = Renderer.create(React.createElement(React.Suspense, { fallback: null }, React.createElement(MailSection, { domain: { id: domain, domain_name: 'example.test' }, parts: [], part: null, go() {}, canView })), { createNodeMock: () => ({ focus() {} }) });
      await wait();
    });
  };
  const click = (find) => act(async () => { find().props.onClick(); await wait(); });
  try {
    await open();
    assert.equal(marked(tree, 'data-mail-back').length, 0);
    await click(() => buttonNamed(tree, 'nav.mailBackups'));
    await click(() => marked(tree, 'data-open-back')[0]);
    await click(() => marked(tree, 'data-mail-back-look').find((node) => node.type === 'button'));
    assert.match(words(tree.toJSON()), /Messages brought back: 2|2 messages/);
    assert.equal(globalThis.backAddress.search, `?section=mail&mailback=${ID}`);
    const posts = () => calls.filter((call) => call.startsWith('POST')).length;
    assert.equal(posts(), 1);
    // The reload: the page is made anew from the address, and starts nothing.
    await open();
    assert.equal(marked(tree, 'data-mail-back-end').length > 0, true, words(tree.toJSON()));
    assert.equal(posts(), 1);
    // Who may not see the backups gets the mailboxes and asks for nothing.
    calls.length = 0;
    await open(302, () => false);
    assert.ok(marked(tree, 'data-mail-back').length === 0 && !calls.some((call) => call.includes('restore')), `${calls}`);
    // The server says it does not know the job (another person's): no result.
    status = { known: false, parts: [] };
    await open(303);
    assert.equal(marked(tree, 'data-mail-back-end').length, 0);
    // Another one: the address is free again and the choice is there.
    await click(() => buttonNamed(tree, say('mback.again')));
    assert.equal(globalThis.backAddress.search, '?section=mail');
    assert.equal(marked(tree, 'data-mail-back-look').length > 0, true);
    await click(() => buttonNamed(tree, say('mback.back')));
    assert.equal(marked(tree, 'data-mail-back').length, 0);
    // An address somebody made up is not asked for.
    globalThis.backAddress.search = '?section=mail&mailback=../../x';
    await open(304);
    assert.equal(marked(tree, 'data-mail-back').length, 0);
  } finally {
    if (tree) await act(async () => tree.unmount());
    Object.assign(globalThis, kept);
    delete globalThis.backTest;
    delete globalThis.backAddress;
  }
  // Going to another section leaves it behind; staying does not.
  const at = new URLSearchParams(`section=mail&mailback=${ID}`);
  assert.equal(withPlace(at, { section: 'mail' }).get('mailback'), ID);
  assert.equal(withPlace(at, { section: 'files' }).get('mailback'), null);
});
