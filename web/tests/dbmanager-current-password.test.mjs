import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import {
  compileSource, dataModule, dbManagerPasswordEnURL, dbManagerPasswordTrURL, reactURL, sharedLayer,
} from './fixtures/shared-layer.mjs';

// "Enter current password" (design G.3, 13 December 2026): the panel's own window
// (src/components/dbmanager/DBManagerCurrentPassword.tsx) and its words (src/i18n/dbManagerPassword/). The window, its
// password field, the dialog, the state line and the words are the real ones; the request is a stand-in that answers
// as the panel does (cmd/panel/dbmanager_current_password.go). Test values only: no value here looks like a real
// password, and none is printed.
//
// "Şu anki parolayı gir" penceresi: pencere, alan, diyalog, durum satırı ve sözler gerçektir; istek vekildir.

const stub = dataModule(`
  import React from '${reactURL}';
  export const ExternalLink = () => null, Power = () => null, AlertTriangle = () => null, KeyRound = () => null, Check = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: globalThis.page?.locale ?? 'en' });
  export const useNavigate = () => () => {};
  export const Link = (props) => React.createElement('a', { href: props.to, 'data-dbm-fix': props['data-dbm-fix'] }, props.children);
  export const componentName = (id) => 'component:' + id;
  export const useComponentOperation = () => ({ locked: false });
`);
const unexpected = (file) => (specifier) => { throw new Error(`${file} imports ${specifier}`); };
const stateURL = compileSource('lib/dbManagerState.ts', unexpected('lib/dbManagerState.ts'));
const enURL = compileSource('i18n/dbManager/en.ts', unexpected('i18n/dbManager/en.ts'));
const trURL = compileSource('i18n/dbManager/tr.ts', unexpected('i18n/dbManager/tr.ts'));
const wordsURL = compileSource('i18n/dbManager.ts', (specifier) => (specifier === './dbManager/en' ? enURL : specifier === './dbManager/tr' ? trURL : unexpected('i18n/dbManager.ts')(specifier)));
const shared = sharedLayer(stub, { '/lib/dbManagerState': stateURL, '/i18n/dbManager': wordsURL });
const statusURL = shared.compile('components/dbmanager/DBManagerStatus.tsx');
const { DBManagerCurrentPassword, dbmCurrentPasswordURL } = await import(shared.compile('components/dbmanager/DBManagerCurrentPassword.tsx', { '/DBManagerStatus': statusURL }));
const { enDbManagerPassword } = await import(dbManagerPasswordEnURL);
const { trDbManagerPassword } = await import(dbManagerPasswordTrURL);

const VALUE = 'typed-test-value-1';
const REFUSED = {
  code: 'DBM_PASSWORD_NOT_ACCEPTED', kind: 'verified', who: 'person', next: 'enter_current_password',
  words: {
    en: 'The database did not accept this password. Check it and try again.',
    tr: 'Veritabanı bu parolayı kabul etmedi. Denetleyip yeniden deneyin.',
  },
};

let tree;
const settled = async () => { for (let i = 0; i < 6; i++) await new Promise((resolve) => setImmediate(resolve)); };
const textOf = (node) => (node === null || node === undefined || typeof node === 'boolean' ? ''
  : typeof node === 'string' || typeof node === 'number' ? String(node)
    : Array.isArray(node) ? node.map(textOf).join(' ') : textOf(node.children));
const text = () => textOf(tree.toJSON());
const has = (attribute) => tree.root.findAll((n) => typeof n.type === 'string' && n.props[attribute] !== undefined);
const one = (attribute) => tree.root.find((n) => typeof n.type === 'string' && n.props[attribute] !== undefined);
const input = () => tree.root.find((n) => n.type === 'input');
const phase = () => one('data-dbmpw-phase').props['data-dbmpw-phase'];

async function mount({ locale = 'en', reply, isAdmin = false } = {}) {
  const page = { locale, sent: [], closed: 0, kept: 0, keydown: [] };
  globalThis.page = page;
  globalThis.document = {
    addEventListener: (type, fn) => { if (type === 'keydown') page.keydown.push(fn); },
    removeEventListener: (type, fn) => { if (type === 'keydown') page.keydown = page.keydown.filter((item) => item !== fn); },
  };
  const send = async (url, init) => {
    page.sent.push({ url, init });
    return reply(url, init);
  };
  await act(async () => {
    tree = Renderer.create(React.createElement(DBManagerCurrentPassword, {
      domainId: 7, databaseId: 8, userId: 9, user: 'shop_user', isAdmin, engine: 'mariadb', send,
      onClose: () => { page.closed++; }, onKept: () => { page.kept++; },
    }));
    await settled();
  });
  return page;
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  delete globalThis.page;
}
const type = async (value) => { await act(async () => { input().props.onChange({ target: { value } }); await settled(); }); };
const submit = async () => {
  const form = tree.root.find((n) => n.type === 'form');
  await act(async () => { form.props.onSubmit({ preventDefault() {} }); await settled(); });
};
const button = (attribute) => tree.root.find((n) => n.type === 'button' && n.props[attribute] !== undefined);

test('the words exist in both languages with the same keys, and G.3’s words are used exactly', () => {
  assert.deepEqual(Object.keys(trDbManagerPassword).sort(), Object.keys(enDbManagerPassword).sort());
  for (const [key, value] of Object.entries(enDbManagerPassword)) {
    assert.ok(value.length > 0 && trDbManagerPassword[key].length > 0, key);
    assert.notEqual(trDbManagerPassword[key], value, `${key} is not translated`);
    assert.doesNotMatch(value + trDbManagerPassword[key], /DBM_|journalctl|\{(?!user\})/, key);
  }
  assert.equal(enDbManagerPassword['dbmpw.offer'], 'Enter current password');
  assert.equal(trDbManagerPassword['dbmpw.offer'], 'Şu anki parolayı gir');
  assert.equal(enDbManagerPassword['dbmpw.second'], "Don't know it? Set a new password. Sites and programs that use the old password stop connecting until you give them the new one.");
  assert.equal(trDbManagerPassword['dbmpw.second'], 'Bilmiyor musunuz? Yeni bir parola verin. Eski parolayı kullanan siteler ve programlar, yenisini onlara verene kadar bağlanamaz.');
  assert.equal(enDbManagerPassword['dbmpw.stepCheck'], 'Checking the password with the database');
});

test('the action waits for a typed password, with the reason beside it; the field shows and hides only', async () => {
  try {
    await mount({ reply: async () => Response.json({ kept: true }) });
    assert.equal(button('data-dbmpw-check').props.disabled, true);
    assert.ok(text().includes(enDbManagerPassword['dbmpw.typeFirst']));
    // The database user's password, not the person's own sign-in: the browser must not fill it in with the panel's
    // saved password (fix round of 14 December 2026, A-M2). "new-password" is the value browsers honour for that on a
    // password field; "off" is largely ignored there (the small last round of 14 December 2026).
    assert.equal(input().props.autoComplete, 'new-password');
    assert.equal(input().props.type, 'password');
    // Show and hide only: no generator, no copy, no rule for a current password.
    assert.equal(tree.root.findAll((n) => n.type === 'button' && /generate|copy/i.test(String(n.props['aria-label'] ?? ''))).length, 0);
    await submit();
    assert.equal(globalThis.page.sent.length, 0, 'nothing is sent before a password is typed');
    await type(VALUE);
    assert.equal(button('data-dbmpw-check').props.disabled, false);
    assert.equal(text().includes(enDbManagerPassword['dbmpw.typeFirst']), false);
  } finally { await cleanup(); }
});

test('a kept password: one request with its identity, the window locked while it checks, then said once', async () => {
  let answer;
  const waiting = new Promise((resolve) => { answer = resolve; });
  try {
    const page = await mount({ reply: () => waiting });
    await type(VALUE);
    await submit();
    // While the panel checks: locked, its step said, the field emptied, no second request.
    assert.equal(phase(), 'checking');
    assert.equal(has('data-dbmpw-steps').length, 1);
    assert.ok(text().includes(enDbManagerPassword['dbmpw.stepCheck']));
    assert.equal(input().props.disabled, true);
    assert.equal(input().props.value, '');
    assert.equal(button('data-dbmpw-cancel').props.disabled, true);
    for (const fn of page.keydown) fn({ key: 'Escape' });
    assert.equal(page.closed, 0, 'Escape does not close a window that is checking');
    await submit();
    assert.equal(page.sent.length, 1, 'a second press sends nothing');
    const [{ url, init }] = page.sent;
    assert.equal(url, dbmCurrentPasswordURL(7, 8, 9));
    assert.equal(url, '/api/v1/domains/7/databases/8/users/9/current-password');
    assert.equal(url.includes(VALUE), false, 'the password is never in the address');
    assert.equal(init.method, 'POST');
    assert.deepEqual(JSON.parse(init.body), { password: VALUE });
    assert.match(init.headers['X-CelikPanel-Request-Id'], /^[0-9a-f]{32}$/);
    await act(async () => { answer(Response.json({ kept: true })); await settled(); });
    assert.equal(phase(), 'kept');
    assert.equal(page.kept, 1, 'the card reads its state again');
    assert.equal(text().split(enDbManagerPassword['dbmpw.kept']).length - 1, 1);
    assert.equal(has('data-dbmpw-input').length, 0);
    assert.equal(text().includes(VALUE), false);
    await act(async () => { button('data-dbmpw-close').props.onClick(); });
    assert.equal(page.closed, 1);
  } finally { await cleanup(); }
});

test('a refused password: the panel’s words for this reader in the interface language; the person tries again', async () => {
  for (const locale of ['en', 'tr']) {
    try {
      const page = await mount({ locale, reply: async () => Response.json({ error: REFUSED.words.en, code: REFUSED.code, state: REFUSED }, { status: 409 }) });
      await type(VALUE);
      await submit();
      assert.equal(phase(), 'refused');
      assert.ok(text().includes(REFUSED.words[locale]));
      assert.equal(one('data-dbm-state').props['data-dbm-state'], 'DBM_PASSWORD_NOT_ACCEPTED');
      assert.equal(page.kept, 0, 'nothing kept, nothing read again');
      assert.equal(input().props.value, '', 'the refused password is not kept in the field');
      assert.equal(button('data-dbmpw-check').props.disabled, true);
      await type('another-test-value');
      assert.equal(button('data-dbmpw-check').props.disabled, false);
      await submit();
      assert.equal(page.sent.length, 2);
      assert.notEqual(page.sent[0].init.headers['X-CelikPanel-Request-Id'], page.sent[1].init.headers['X-CelikPanel-Request-Id'], 'each press is its own request');
    } finally { await cleanup(); }
  }
});

test('an older Agent and a limit say who acts; an administrator gets the engine’s page', async () => {
  const unfinished = {
    code: 'DBM_PASSWORD_UPDATE_UNFINISHED', kind: 'prerequisite', who: 'administrator', next: 'none',
    words: { en: 'The panel cannot check this password yet, because the panel’s update on this server is not finished.', tr: 'Panel bu parolayı henüz deneyemiyor.' },
  };
  try {
    await mount({ reply: async () => Response.json({ error: 'x', code: unfinished.code, state: unfinished }, { status: 409 }) });
    await type(VALUE);
    await submit();
    assert.equal(one('data-dbm-state').props['data-dbm-kind'], 'prerequisite');
    assert.ok(text().includes('update on this server is not finished'));
    assert.equal(text().includes(REFUSED.words.en), false, 'never said as a refused password');
  } finally { await cleanup(); }
  const engineDown = {
    code: 'DBM_PASSWORD_ENGINE_DOWN', kind: 'prerequisite', who: 'administrator', next: 'start_engine',
    words: { en: 'The database server is not running.', tr: 'Veritabanı sunucusu çalışmıyor.' },
  };
  try {
    await mount({ isAdmin: true, reply: async () => Response.json({ error: 'x', code: engineDown.code, state: engineDown }, { status: 409 }) });
    await type(VALUE);
    await submit();
    assert.equal(one('data-dbm-fix').props.href, '/components/mariadb');
  } finally { await cleanup(); }
});

test('an answer that did not arrive is said as not known, and the card reads its state again', async () => {
  try {
    const page = await mount({ reply: async () => { throw new TypeError('network'); } });
    await type(VALUE);
    await submit();
    assert.equal(phase(), 'unknown');
    assert.ok(text().includes(enDbManagerPassword['dbmpw.unknown']));
    assert.equal(page.kept, 1);
    assert.equal(has('data-dbmpw-close').length, 1);
  } finally { await cleanup(); }
  try {
    // A refusal without a state (an address that is not the user's any more) says the general sentence.
    await mount({ reply: async () => Response.json({ error: 'database user not found' }, { status: 404 }) });
    await type(VALUE);
    await submit();
    assert.ok(text().includes(enDbManagerPassword['dbmpw.refused']));
    assert.equal(text().includes('database user not found'), false, 'no English or technical line');
  } finally { await cleanup(); }
});

test('Escape and Cancel close the window with nothing sent or kept', async () => {
  try {
    const page = await mount({ reply: async () => Response.json({ kept: true }) });
    await type(VALUE);
    for (const fn of page.keydown) fn({ key: 'Escape' });
    assert.equal(page.closed, 1);
    await act(async () => { button('data-dbmpw-cancel').props.onClick(); });
    assert.equal(page.closed, 2);
    assert.equal(page.sent.length, 0);
    assert.equal(page.kept, 0);
  } finally { await cleanup(); }
});
