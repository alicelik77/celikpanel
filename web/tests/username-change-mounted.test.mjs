import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, replaceLazyImport, requestIdentityURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { screenParts, screenPartExport } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

// 19 December 2026: an account's user name can be changed. My account → User
// name and its window, and the manager's window on Users, mounted with the real
// shared layer (lib/remote.ts, lib/apiError.ts, components/ui.tsx), the real
// request identity (D-029), the real announcement (lib/ownIdentity.ts) and the
// real catalogue in both languages.
//
// Bir hesabın kullanıcı adı değiştirilir: Hesabım → Kullanıcı adı ve penceresi,
// Kullanıcılar sayfasındaki yönetici penceresi; gerçek paylaşılan katman, gerçek
// istek kimliği ve iki dildeki gerçek katalogla bağlanır.

const catalogue = { en: { ...enShell }, tr: { ...trShell } };
for (const part of screenParts) {
  for (const locale of ['en', 'tr']) {
    const module = await import(`../src/i18n/screens/${part}/${locale}.ts`);
    Object.assign(catalogue[locale], module[screenPartExport(part, locale)]);
  }
}

const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');
const icons = new Set(['AlertTriangle', 'XCircle']);
for (const file of ['components/AccountPage.tsx', 'components/ChangeUsernameModal.tsx', 'components/ui.tsx']) {
  for (const match of source(file).matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
    for (const item of match[1].split(',')) {
      const icon = item.replace(/\btype\b/, '').trim().split(/\s+as\s+/)[0];
      if (icon && icon !== 'LucideIcon') icons.add(icon);
    }
  }
}

const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => globalThis.currentTest.i18n;
  export const useNavigate = () => () => {};
  export const useLocation = () => ({ pathname: '/account', search: '', hash: '' });
  export const Link = ({ to, children, ...props }) => React.createElement('a', { ...props, href: to }, children);
  export const showToast = (...args) => globalThis.currentTest.toasts.push(args);
  export const PageHeader = (props) => React.createElement('header', null, props.title, props.subtitle);
  export const ChangePasswordModal = () => null;
  export const ChangeEmailModal = () => null;
  export const MyPlanCard = () => null;
  export const NotificationsCenter = () => null, NotificationPreferencesCard = () => null, NotificationSettingsCard = () => null;
  export const OwnSessionsCard = () => null, CustomerSessionsCard = () => null;
  export const TransferRequestCard = () => null;
  // The card's name is the identity the sign-in gate verified (AuthContext).
  export const useAuth = () => ({ role: 'admin', user: globalThis.currentTest.user });
  export const EmailVerificationCard = () => null;
`);
const ownIdentityURL = compileSource('lib/ownIdentity.ts', () => stub);
const shared = sharedLayer(stub, { '/lib/requestIdentity': requestIdentityURL, '/lib/ownIdentity': ownIdentityURL });
const modalURL = shared.compile('components/ChangeUsernameModal.tsx');
const { ChangeUsernameModal, ManagedUsernameModal, USERNAME_WAIT_MS } = await import(modalURL);
const { OWN_IDENTITY_CHANGED_EVENT } = await import(ownIdentityURL);
// The page's lazily loaded cards are the stub's; they have their own tests.
let accountURL = shared.compile('components/AccountPage.tsx', { '/ChangeUsernameModal': modalURL });
for (const part of ['./Notifications', './PanelSessions', './RemoteBackupDestinations']) accountURL = replaceLazyImport(accountURL, part, stub);
const { AccountPage } = await import(accountURL);

const settled = () => new Promise((resolve) => setImmediate(resolve));
const flush = async () => { for (let i = 0; i < 4; i += 1) await settled(); };
let tree;
let calls;

// `user` is the identity the gate verified; `me` answers each read of
// /api/v1/auth/me in turn (the last one repeats); `change` answers the PUT.
function serve({ user = { username: 'ayse' }, me = [() => Response.json({ username: 'ayse', email: 'a@example.com' })], change, locale = 'en' } = {}) {
  calls = [];
  const t = (key, params = {}) => {
    let text = key in catalogue[locale] ? catalogue[locale][key] : key;
    for (const [name, value] of Object.entries(params)) text = text.split(`{${name}}`).join(String(value));
    return text;
  };
  const events = [];
  globalThis.currentTest = { user, toasts: [], events, i18n: { t, locale, screensReady: true, screensFailed: false } };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, getElementById: () => null };
  globalThis.window = {
    location: { origin: 'http://panel.test', hostname: 'panel.test' },
    addEventListener() {}, removeEventListener() {},
    dispatchEvent: (event) => { events.push(event.type); return true; },
  };
  globalThis.location = globalThis.window.location;
  let reads = 0;
  globalThis.fetch = (url, options = {}) => {
    const method = options.method || 'GET';
    calls.push({ method, url, options });
    if (method === 'GET' && url === '/api/v1/auth/me') {
      const answer = me[Math.min(reads, me.length - 1)];
      reads += 1;
      return Promise.resolve().then(() => answer());
    }
    if (method === 'GET' && url === '/api/v1/auth/2fa/status') return Promise.resolve(Response.json({ enabled: false }));
    if (method === 'PUT' && change) return Promise.resolve().then(() => change(options, url));
    return Promise.resolve(Response.json({ error: 'no such route in this test' }, { status: 404 }));
  };
}
const originalFetch = globalThis.fetch;
async function mount(Component = AccountPage, props = {}) {
  await act(async () => {
    tree = Renderer.create(React.createElement(Component, props));
    await flush();
  });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.currentTest;
  delete globalThis.document;
  delete globalThis.window;
  delete globalThis.location;
}
const text = () => JSON.stringify(tree.toJSON());
const t = (key, locale = 'en') => catalogue[locale][key];
const labelOf = (node) => node.findAll(() => true)
  .flatMap((child) => child.children ?? []).filter((part) => typeof part === 'string').join(' ');
const buttonNamed = (label) => tree.root.findAll((node) => node.type === 'button' && labelOf(node).includes(label));
const card = () => tree.root.find((node) => node.props.id === 'username' && node.type === 'section');
const dialog = () => tree.root.findAll((node) => node.props.role === 'dialog');
const fields = (name) => tree.root.findAll((node) => node.type === 'input' && node.props.name === name);
const field = (name) => fields(name)[0];
const type = async (name, value) => act(async () => { field(name).props.onChange({ target: { value } }); await flush(); });
const submit = async () => act(async () => {
  tree.root.find((node) => node.type === 'form').props.onSubmit({ preventDefault() {} });
  await flush();
});
const here = (key) => globalThis.currentTest.i18n.t(key);
const openDialog = async () => act(async () => { buttonNamed(here('account.username.change'))[0].props.onClick({}); await flush(); });
const puts = () => calls.filter((call) => call.method === 'PUT');

test('User name: the card shows the signed-in name and is the first card of My account', async () => {
  serve();
  try {
    await mount();
    assert.equal(card().findAll((node) => node.props['data-own-username'] === '').length, 1);
    assert.ok(JSON.stringify(card().findAll((node) => node.props['data-own-username'] === '')[0].children).includes('ayse'));
    assert.ok(text().includes(t('account.username.title')));
    assert.equal(buttonNamed(t('account.username.change'))[0].props.disabled, false);
    const sections = tree.root.findAll((node) => node.type === 'section').map((node) => node.props.id ?? '');
    assert.equal(sections.indexOf('username'), 0, 'the user name card is not above Password');
    assert.equal(dialog().length, 0, 'the window is open before it is asked for');
  } finally { await cleanup(); }
});

test('User name: without a verified name nothing is offered', async () => {
  serve({ user: null });
  try {
    await mount();
    assert.equal(buttonNamed(t('account.username.change'))[0].props.disabled, true);
  } finally { await cleanup(); }
});

test('The window: Save only for a different name with the password; Cancel sends nothing', async () => {
  serve({ change: () => Response.json({ success: true }) });
  try {
    await mount();
    await openDialog();
    assert.equal(dialog().length, 1);
    assert.ok(text().includes(t('account.username.dialogTitle')));
    assert.ok(text().includes(t('account.username.rule')), 'the rule is not said');
    assert.equal(field('username').props.maxLength, 32);
    assert.ok(field('username').props.className.includes('field-md'), 'the field is not sized for a name');
    const save = () => buttonNamed(t('account.username.save'))[0];
    assert.equal(save().props.disabled, true, 'an empty form can be saved');
    await type('current-password', 'secret password');
    await type('username', '  ayse ');
    assert.equal(save().props.disabled, true, 'the same name can be saved');
    await type('username', 'ayse2');
    assert.equal(save().props.disabled, false);
    await type('current-password', '');
    assert.equal(save().props.disabled, true, 'saving without the password is offered');
    await act(async () => { buttonNamed(t('common.cancel'))[0].props.onClick({}); await flush(); });
    assert.equal(dialog().length, 0);
    assert.equal(puts().length, 0, 'Cancel sent a change');
  } finally { await cleanup(); }
});

test('The window sends one identity, visibly waits, then the card and the whole page show the new name without a reload', async () => {
  let answer;
  serve({
    change: () => new Promise((resolve) => { answer = resolve; }),
  });
  try {
    await mount();
    await openDialog();
    await type('username', ' ayse.k ');
    await type('current-password', 'secret password');
    await submit();
    assert.equal(puts().length, 1);
    const sent = puts()[0];
    assert.equal(sent.url, '/api/v1/auth/username');
    assert.match(new Headers(sent.options.headers).get('X-CelikPanel-Request-Id'), /^[0-9a-f]{32}$/);
    assert.deepEqual(JSON.parse(sent.options.body), { username: 'ayse.k', current_password: 'secret password' });
    assert.ok(text().includes(t('account.username.saving')));
    assert.equal(field('username').props.disabled, true);
    assert.equal(buttonNamed(t('common.cancel'))[0].props.disabled, true);
    await submit();
    assert.equal(puts().length, 1, 'a press while saving sent a second change');

    await act(async () => { answer(Response.json({ success: true })); await flush(); });
    assert.equal(dialog().length, 0, 'the window stayed open after success');
    assert.deepEqual(globalThis.currentTest.toasts, [['success', 'Your user name was changed. From now on you sign in with ayse.k.']]);
    // The sign-in gate (App.tsx) reads who is signed in again on this event, a read and never the change again
    // (tests/access-hold-runtime.test.mjs mounts the gate); the pages are then drawn for the name it answers.
    assert.deepEqual(globalThis.currentTest.events, [OWN_IDENTITY_CHANGED_EVENT]);
    assert.equal(puts().length, 1, 'the change was sent again');
    globalThis.currentTest.user = { username: 'ayse.k' };
    await act(async () => { tree.update(React.createElement(AccountPage)); await flush(); });
    assert.ok(JSON.stringify(card().findAll((node) => node.props['data-own-username'] === '')[0].children).includes('ayse.k'), 'the card does not show the new name');
  } finally { await cleanup(); }
});

test('The sign-in gate reads who is signed in again when the name changes (no reload, no rebuilt page)', () => {
  const app = source('App.tsx');
  assert.ok(app.includes("import { OWN_IDENTITY_CHANGED_EVENT } from './lib/ownIdentity';"));
  assert.ok(app.includes('window.addEventListener(OWN_IDENTITY_CHANGED_EVENT, reread);'));
  // A read that is already running is followed by one more (auth/usePanelSession.ts), and the pages are keyed by the
  // account, not by its name, so they are not drawn again (both mounted in tests/access-hold-runtime.test.mjs).
  assert.ok(app.includes('const reread = () => { rereadIdentity(); };'));
  assert.ok(app.includes('<AuthProvider key={shown.account_id ?? shown.username}'), 'the pages are drawn again for the new name');
  assert.ok(!app.includes('key={shown.username}'));
  assert.ok(!source('components/AccountPage.tsx').includes('location.reload'));
  assert.ok(!source('components/ChangeUsernameModal.tsx').includes('location.reload'));
});

const ownRefusals = [
  ['account_username_invalid', 400],
  ['account_username_reserved', 400],
  ['account_username_unchanged', 409],
  ['account_username_taken', 409],
  ['account_username_wrong_password', 403],
  ['account_username_too_many_attempts', 429],
  ['account_username_changed_elsewhere', 409],
  ['account_username_request_invalid', 400],
];

for (const locale of ['en', 'tr']) {
  test(`Every refusal of the own change is shown in its own words (${locale}), and the window stays usable`, async () => {
    for (const [code, status] of ownRefusals) {
      serve({ locale, change: () => Response.json({ error: 'server sentence', code }, { status }) });
      try {
        await mount();
        await openDialog();
        await type('username', 'other.name');
        await type('current-password', 'secret password');
        await submit();
        const alert = tree.root.find((node) => node.props.role === 'alert' && node.props['data-username-refusal'] !== undefined);
        assert.equal(alert.props['data-username-refusal'], code);
        const sentence = catalogue[locale][`err.${code}`];
        assert.ok(sentence, `no ${locale} words for ${code}`);
        assert.ok(text().includes(sentence), `${code}: its words are not shown`);
        assert.ok(!text().includes('server sentence'), `${code}: the server's sentence was shown instead`);
        assert.equal(dialog().length, 1, `${code}: the window closed`);
        assert.equal(globalThis.currentTest.toasts.length, 0, `${code}: a toast was shown`);
        assert.equal(globalThis.currentTest.events.length, 0, `${code}: a change was announced`);
        // A wrong password is cleared; the name stays for the next try.
        assert.equal(field('current-password').props.value, code === 'account_username_wrong_password' ? '' : 'secret password', code);
        assert.equal(field('username').props.value, 'other.name');
        assert.equal(field('username').props.disabled, false);
      } finally { await cleanup(); }
    }
  });
}

test('A lost answer says the result is not known, has who is signed in read again, and the same name keeps its identity', async () => {
  const answers = [
    () => Promise.reject(new TypeError('fetch failed')),
    () => new Response('<html>bad gateway</html>', { status: 502, headers: { 'Content-Type': 'text/html' } }),
    () => Response.json({ success: true }),
  ];
  let sent = 0;
  serve({ change: () => answers[sent++]() });
  try {
    await mount();
    await openDialog();
    await type('username', 'other.name');
    await type('current-password', 'secret password');
    await submit();
    assert.ok(text().includes(t('account.username.outcomeUnknown')));
    assert.equal(tree.root.findAll((node) => node.props['data-username-refusal'] !== undefined).length, 0, 'called a failure');
    assert.deepEqual(globalThis.currentTest.events, [OWN_IDENTITY_CHANGED_EVENT]);
    await submit();
    await submit();
    const ids = puts().map((call) => new Headers(call.options.headers).get('X-CelikPanel-Request-Id'));
    assert.equal(ids.length, 3);
    assert.equal(ids[1], ids[0]);
    assert.equal(ids[2], ids[0]);
    assert.equal(dialog().length, 0);
  } finally { await cleanup(); }
});

test('An answer that never comes is given up after the bound', async (context) => {
  context.mock.timers.enable({ apis: ['setTimeout'] });
  serve({ change: (options) => new Promise((_resolve, reject) => {
    options.signal.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')));
  }) });
  try {
    await mount();
    await openDialog();
    await type('username', 'other.name');
    await type('current-password', 'secret password');
    await submit();
    assert.ok(text().includes(t('account.username.saving')));
    assert.equal(USERNAME_WAIT_MS, 20_000);
    await act(async () => { context.mock.timers.tick(USERNAME_WAIT_MS); await flush(); });
    assert.ok(text().includes(t('account.username.outcomeUnknown')));
  } finally {
    await cleanup();
    context.mock.timers.reset();
  }
});

test('A lost answer on the own user name change is asked again once under the same identity (D-029)', async () => {
  const { isReaskRoute } = await import(requestIdentityURL);
  assert.equal(isReaskRoute('PUT', '/api/v1/auth/username'), true);
  assert.equal(isReaskRoute('POST', '/api/v1/auth/username'), false);
  assert.equal(isReaskRoute('PUT', '/api/v1/users/7/username'), false);
});

// The manager's window on Users.
async function mountManaged(changed) {
  await mount(ManagedUsernameModal, { account: { id: 7, username: 'bora' }, onClose: () => changed.push('closed'), onChanged: () => changed.push('changed') });
}

test('The manager\'s window asks no password, sends the name to the account\'s address, and reloads the list', async () => {
  for (const locale of ['en', 'tr']) {
    const changed = [];
    serve({ locale, change: () => Response.json({ success: true }) });
    try {
      await mountManaged(changed);
      assert.ok(text().includes(catalogue[locale]['users.rename.dialogTitle'].split('{name}').join('bora')));
      assert.ok(text().includes(catalogue[locale]['users.rename.desc']));
      assert.equal(fields('current-password').length, 0, 'the manager is asked a password');
      const save = () => buttonNamed(catalogue[locale]['users.rename.save'])[0];
      assert.equal(save().props.disabled, true);
      await type('username', 'bora');
      assert.equal(save().props.disabled, true, 'the same name can be saved');
      await type('username', 'bora.y');
      assert.equal(save().props.disabled, false);
      await submit();
      assert.equal(puts().length, 1);
      assert.equal(puts()[0].url, '/api/v1/users/7/username');
      assert.deepEqual(JSON.parse(puts()[0].options.body), { username: 'bora.y' });
      assert.deepEqual(changed, ['changed', 'closed']);
      assert.deepEqual(globalThis.currentTest.toasts, [['success', catalogue[locale]['users.renamed'].split('{name}').join('bora.y')]]);
    } finally { await cleanup(); }
  }
});

const managedRefusals = [
  ['account_username_invalid', 400],
  ['account_username_reserved', 400],
  ['account_username_unchanged', 409],
  ['account_username_taken', 409],
  ['account_username_changed_elsewhere', 409],
  ['account_username_request_invalid', 400],
];

for (const locale of ['en', 'tr']) {
  test(`Every refusal of the manager's change is shown in its own words (${locale})`, async () => {
    for (const [code, status] of managedRefusals) {
      const changed = [];
      serve({ locale, change: () => Response.json({ error: 'server sentence', code }, { status }) });
      try {
        await mountManaged(changed);
        await type('username', 'bora.y');
        await submit();
        const alert = tree.root.find((node) => node.props['data-username-refusal'] !== undefined);
        assert.equal(alert.props['data-username-refusal'], code);
        assert.ok(text().includes(catalogue[locale][`err.${code}`]), `${code}: its words are not shown`);
        assert.ok(!text().includes('server sentence'));
        assert.deepEqual(changed, [], `${code}: the list was told of a change`);
        assert.equal(dialog().length, 1);
        assert.equal(field('username').props.disabled, false);
      } finally { await cleanup(); }
    }
  });
}

// Review of PR #498, S3: an answer that carries no code this window knows (a refusal from before the handler runs,
// such as 403 or 404, or a server error) says the panel's own sentence in the reader's language: what happened, that
// nothing was changed, what to do. The server's own line is never the sentence; it may only sit under Details.
const uncoded = [
  [404, () => Response.json({ error: 'user not found' }, { status: 404 }), 'account.username.refusedNotFound', 'user not found'],
  [403, () => Response.json({ error: 'forbidden' }, { status: 403 }), 'account.username.refusedForbidden', 'forbidden'],
  [500, () => new Response('internal error', { status: 500 }), 'account.username.refusedOther', 'internal error'],
];
const bannerSentence = () => {
  const alert = tree.root.find((node) => node.props['data-username-refusal'] !== undefined);
  const banner = alert.find((node) => node.props.role === 'alert');
  return { alert, sentence: labelOf(banner.findByType('span')), details: banner.findAllByType('details').map(labelOf).join(' ') };
};
for (const [status, answer, key, raw] of uncoded) {
  test(`An uncoded ${status} in either window says the panel's own Turkish sentence, never the server's line`, async () => {
    const sentence = catalogue.tr[key];
    assert.ok(sentence && catalogue.en[key], `no words for ${key}`);
    assert.match(sentence, /hiçbir şey değiştirilmedi/);
    assert.match(catalogue.en[key], /nothing was changed/);
    for (const managed of [true, false]) {
      const changed = [];
      serve({ locale: 'tr', change: answer });
      try {
        if (managed) { await mountManaged(changed); await type('username', 'bora.y'); }
        else { await mount(); await openDialog(); await type('username', 'other.name'); await type('current-password', 'secret password'); }
        await submit();
        const shown = bannerSentence();
        assert.equal(shown.alert.props['data-username-refusal'], '', `${status}: called a coded refusal`);
        assert.ok(shown.sentence.includes(sentence), `${status} (${managed ? 'managed' : 'own'}): the Turkish sentence is not shown: ${shown.sentence}`);
        assert.ok(!shown.sentence.includes(raw), `${status}: the server's line is the sentence`);
        // The server's line, when shown at all, is under Details.
        assert.equal(text().split(raw).length - 1, shown.details.split(raw).length - 1, `${status}: the server's line is outside Details`);
        assert.equal(dialog().length, 1, `${status}: the window closed`);
        assert.deepEqual(changed, [], `${status}: the list was told of a change`);
        assert.equal(globalThis.currentTest.events.length, 0, `${status}: a change was announced`);
        assert.equal(globalThis.currentTest.toasts.length, 0);
      } finally { await cleanup(); }
    }
  });
}

test('The manager\'s lost answer says the result is not known and reads the list again', async () => {
  const changed = [];
  serve({ change: () => Promise.reject(new TypeError('fetch failed')) });
  try {
    await mountManaged(changed);
    await type('username', 'bora.y');
    await submit();
    assert.ok(text().includes(t('users.rename.outcomeUnknown')));
    assert.deepEqual(changed, ['changed'], 'the list was not read again');
    assert.equal(dialog().length, 1);
  } finally { await cleanup(); }
});

test('Users offers the change on each account it may manage, never on an administrator', () => {
  const users = source('components/UsersPage.tsx');
  const adminBlock = users.indexOf("u.role !== 'admin'");
  const button = users.indexOf("title={t('users.rename')}");
  assert.ok(adminBlock > 0 && button > adminBlock, 'the change is not inside the non-administrator row actions');
  assert.ok(users.includes('{renaming && <ManagedUsernameModal account={renaming} onClose={() => setRenaming(null)} onChanged={load} />}'));
  for (const locale of ['en', 'tr']) {
    for (const key of ['users.rename', 'users.rename.dialogTitle', 'users.rename.desc', 'users.rename.save', 'users.rename.saving', 'users.rename.outcomeUnknown', 'users.renamed',
      'account.username.title', 'account.username.desc', 'account.username.rule', 'account.username.changed', 'dashboard.audit.action.user.rename']) {
      assert.ok(catalogue[locale][key], `no ${locale} words for ${key}`);
    }
  }
});
