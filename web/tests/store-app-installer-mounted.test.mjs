// The Store's card of the application installer (13 Dec 2026). The owner read
// "Site deployment stays in Domain Apps" and "Open Domain Apps" on it, and a
// customer's granted card showed a disabled "Currently unavailable" button
// with "Only the server administrator can change Store entitlements.". The
// real AddonsPage and StoreCatalog are mounted against a server that answers
// like store_backend.go (buildStoreItem): the card says for which
// subscription the access is given or not, that the administrator installs
// on any site without it, and leads to the domains list; the seeded
// description is replaced by the screen's own sentence, an edited one is
// kept; a card granted to the reader has nothing disabled to press.
//
// Mağaza'daki uygulama kurucu kartı: hangi aboneliğe verildiği, yöneticinin
// onsuz da kurduğu, alan adları listesine bağlantı; okuyana verilmiş kartta
// kapalı düğme ve yönetici cümlesi yok.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import ts from 'typescript';

const require = createRequire(import.meta.url);
const reactURL = pathToFileURL(require.resolve('react')).href;
const dataModule = (text) => 'data:text/javascript;base64,' + Buffer.from(text).toString('base64');
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const compile = (text) => ts.transpileModule(text, { compilerOptions: { jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;

const pageSource = read('../src/components/AddonsPage.tsx');
const catalogSource = read('../src/components/StoreCatalog.tsx');
const icons = new Set();
for (const text of [pageSource, catalogSource]) {
  for (const name of /import \{([^}]+)\} from 'lucide-react'/.exec(text)[1].split(',')) {
    if (name.trim() && !name.trim().startsWith('type ')) icons.add(name.trim());
  }
}
const stub = dataModule(`import React from '${reactURL}';
 const i18n = { locale: 'en', t: (key, vars) => (vars ? key + JSON.stringify(vars) : key) };
 export const planText = (name) => name;
 export const useI18n = () => i18n;
 export const useAuth = () => ({ role: globalThis.storeRole });
 export const useSearchParams = () => [new URLSearchParams(), () => {}];
 export const Link = (props) => React.createElement('a', { href: props.to }, props.children);
 export const showToast = () => {};
 export const Button = (props) => React.createElement('button', { disabled: props.disabled, onClick: props.onClick }, props.children);
 export const Card = (props) => React.createElement('section', null, props.children);
 export const EmptyState = (props) => React.createElement('div', null, props.title, props.action);
 export const ErrorBanner = () => null;
 export const inputClass = '';
 export const PageHeader = (props) => React.createElement('header', null, props.title, props.actions);
 export const StoreCatalogAdmin = () => null;
 export const invalidate = () => {};
 export const confirmAction = async () => true;
 export const STORED_RECORD_CHECK_URL = '/api/v1/managed-services/scan?max_age_seconds=300';
 export const hostBusyNow = async () => false;
 export const readApiError = async () => ({ message: '' });
 export const apiErrorText = (e, t, fallback) => t(fallback);
 export const startVisibleReads = () => () => {};
 ${[...icons].map((name) => `export const ${name} = () => React.createElement('icon-${name}');`).join('\n')}
`);
const rewrite = (text, own = {}) => compile(text).replace(/from ['"]([^'"]+)['"]/g, (_, name) => `from '${name === 'react' ? reactURL : own[name] ?? stub}'`);
const catalogURL = dataModule(`import React from '${reactURL}';\n` + rewrite(catalogSource));
const { AddonsPage } = await import(dataModule(`import React from '${reactURL}';\n` + rewrite(pageSource, { './StoreCatalog': catalogURL })));

const SEED_EN = 'Grant a subscription access to the curated WordPress installer. Site deployment stays in Domain Apps.';
const SEED_TR = 'Bir aboneliğe seçilmiş WordPress kurucusuna erişim verir. Site kurulumu Alan Adı Uygulamaları bölümünde kalır.';
const ADMIN_ONLY = 'Only the server administrator can change Store entitlements.';
// One offering as buildStoreItem answers it (grant mode, components running).
function offering(id, { role, owned, description }) {
  const admin = role === 'admin';
  const action = admin ? { type: owned ? 'remove' : 'acquire', enabled: true } : { type: 'none', enabled: false };
  return {
    id, name: id === 'app_installer' ? 'One-click WordPress install' : 'VPN access', description, category: 'applications', vendor: 'WordPress.org',
    state: 'available', entitlement_state: owned ? 'owned' : 'not_owned', primary_action: action,
    blocker_reason: admin ? '' : 'admin_required', state_reason: admin ? '' : ADMIN_ONLY,
  };
}

function serve(items) {
  globalThis.fetch = async (input) => {
    const url = String(input);
    if (url === '/api/v1/subscriptions') return Response.json({ subscriptions: [{ id: 1, name: 'shop.example', owner: 'customer1' }] });
    if (url.startsWith('/api/v1/store?')) return Response.json({ items });
    if (url.startsWith('/api/v1/managed-services/scan')) return Response.json({ services: [] });
    throw new Error('unexpected request ' + url);
  };
}
const settle = async () => act(async () => { for (let i = 0; i < 12; i++) await new Promise((resolve) => setTimeout(resolve, 2)); });
const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
async function mount(role, items) {
  serve(items);
  globalThis.storeRole = role;
  globalThis.document = { visibilityState: 'visible', addEventListener() {}, removeEventListener() {} };
  let tree;
  await act(async () => { tree = Renderer.create(React.createElement(AddonsPage)); });
  await settle();
  return tree;
}
const card = (tree, name) => tree.root.findAll((node) => node.type === 'article').find((node) => walk(node.children).includes(name));

const cases = [
  { name: 'the administrator, not given', role: 'admin', owned: false, description: SEED_EN, access: 'apps.store.notGiven', button: 'addons.action.grant' },
  { name: 'the administrator, given', role: 'admin', owned: true, description: SEED_TR, access: 'apps.store.given', button: 'addons.action.remove' },
  { name: 'a customer, given', role: 'customer', owned: true, description: SEED_EN, access: 'apps.store.given', button: null },
  { name: 'a reseller, given', role: 'reseller', owned: true, description: SEED_EN, access: 'apps.store.given', button: null },
];

for (const { name, role, owned, description, access, button } of cases) {
  test(`the application installer's card: ${name}`, async () => {
    const tree = await mount(role, [offering('app_installer', { role, owned, description })]);
    try {
      const installer = card(tree, 'One-click WordPress install');
      assert.ok(installer, 'no card');
      const text = walk(installer.children);
      // For which subscription, the administrator's own way (to the
      // administrator only, review M5), and where.
      assert.ok(text.includes(`${access}{"subscription":"shop.example"}`), text);
      assert.equal(text.includes('apps.store.administrator'), role === 'admin', text);
      const links = installer.findAll((node) => node.type === 'a');
      assert.deepEqual(links.map((link) => link.props.href), ['/domains']);
      assert.ok(walk(links[0].children).includes('addons.action.openDomainApps'));
      // The seeded description says the screen's own sentence.
      assert.ok(text.includes('apps.store.description'), text);
      assert.ok(!text.includes('Domain Apps') && !text.includes('Alan Adı Uygulamaları'), text);
      const buttons = installer.findAll((node) => node.type === 'button');
      if (button) {
        assert.equal(buttons.length, 1);
        assert.ok(walk(buttons[0].children).includes(button));
        assert.equal(buttons[0].props.disabled, false);
      } else {
        assert.equal(buttons.length, 0, 'a granted card shows a button: ' + text);
        assert.ok(!text.includes('addons.action.unavailable'), text);
        assert.ok(!text.includes(ADMIN_ONLY), text);
      }
    } finally {
      await act(async () => tree.unmount());
    }
  });
}

test('a description the administrator edited is shown as it is', async () => {
  const edited = 'Our WordPress installer, for paying customers.';
  const tree = await mount('admin', [offering('app_installer', { role: 'admin', owned: false, description: edited })]);
  try {
    const text = walk(card(tree, 'One-click WordPress install').children);
    assert.ok(text.includes(edited), text);
    assert.ok(!text.includes('apps.store.description'), text);
  } finally {
    await act(async () => tree.unmount());
  }
});

test('another offering granted to a customer has no disabled button and no administrator-only sentence', async () => {
  const tree = await mount('customer', [
    offering('vpn', { role: 'customer', owned: true, description: 'Private peers.' }),
  ]);
  try {
    const vpn = card(tree, 'VPN access');
    assert.equal(vpn.findAll((node) => node.type === 'button').length, 0);
    assert.ok(!walk(vpn.children).includes(ADMIN_ONLY));
    assert.equal(vpn.findAll((node) => node.props['data-store-app-installer'] !== undefined).length, 0, 'the installer lines are on another card');
  } finally {
    await act(async () => tree.unmount());
  }
});

// 13 Dec 2026 (piece X's hand-back, decided): a card NOT granted showed a
// customer or a reseller the server's English sentence and a disabled
// "Currently unavailable". Now no disabled button, and one sentence of the
// screen chosen by the blocker's code: who gives it and whom to ask. The
// installer's own lines are the administrator's ("gives it here").
for (const role of ['customer', 'reseller']) {
  test(`a card not granted to a ${role}: no disabled button, the screen's sentence by the blocker's code, never the server's`, async () => {
    const tree = await mount(role, [
      offering('vpn', { role, owned: false, description: 'Private peers.' }),
      offering('app_installer', { role, owned: false, description: SEED_EN }),
    ]);
    try {
      for (const name of ['VPN access', 'One-click WordPress install']) {
        const found = card(tree, name);
        const text = walk(found.children);
        assert.equal(found.findAll((node) => node.type === 'button').length, 0, `${name}: ${text}`);
        assert.ok(!text.includes('addons.action.unavailable'), text);
        assert.ok(!text.includes(ADMIN_ONLY), text);
        const said = found.findAll((node) => node.props['data-store-reason'] === 'admin_required');
        assert.equal(said.length, 1, text);
        assert.equal(walk(said[0].children), 'apps.store.askProvider');
      }
      const installer = card(tree, 'One-click WordPress install');
      assert.equal(installer.findAll((node) => node.props['data-store-app-installer'] !== undefined).length, 0);
      assert.ok(!walk(installer.children).includes('apps.store.notGiven'));
    } finally {
      await act(async () => tree.unmount());
    }
  });
}

test('a card granted earlier but no longer active says the same to a customer; another blocker keeps the server\'s sentence', async () => {
  const expired = { ...offering('vpn', { role: 'customer', owned: true, description: 'Private peers.' }), entitlement_state: 'expired' };
  const coming = { ...offering('app_installer', { role: 'customer', owned: false, description: SEED_EN }), state: 'coming_soon', blocker_reason: 'coming_soon', state_reason: 'Server sentence.' };
  const tree = await mount('customer', [expired, coming]);
  try {
    const vpn = card(tree, 'VPN access');
    assert.equal(vpn.findAll((node) => node.type === 'button').length, 0);
    assert.equal(vpn.findAll((node) => node.props['data-store-reason'] === 'admin_required').length, 1);
    // The installer's card coming later: nobody can give it now, so a
    // customer reads nothing beyond its badge (review M5): not the server's
    // sentence, not "ask your provider", no button.
    const installer = card(tree, 'One-click WordPress install');
    const other = walk(installer.children);
    assert.ok(!other.includes('Server sentence.') && !other.includes('apps.store.askProvider'), other);
    assert.equal(installer.findAll((node) => node.type === 'button').length, 0, other);
    assert.equal(installer.findAll((node) => node.props['data-store-app-installer'] !== undefined).length, 0, other);
  } finally {
    await act(async () => tree.unmount());
  }
});

// 13 Dec 2026 (review M5): on the installer's card a customer or a reseller
// never reads the administrator's sentence, whatever the blocker: not given,
// they read whom to ask; retired or coming, nothing; never a button.
for (const role of ['customer', 'reseller']) {
  test(`the installer's card says no administrator sentence to a ${role} for any blocker`, async () => {
    const blockers = ['platform_unsupported', 'component_install_blocked', 'unknown_component', 'component_state_unknown', 'subscription_required', 'retired', 'coming_soon'];
    for (const blocker of blockers) {
      for (const entitlement of ['not_owned', 'suspended', 'expired']) {
        const item = {
          ...offering('app_installer', { role, owned: false, description: SEED_EN }), entitlement_state: entitlement,
          state: blocker === 'coming_soon' ? 'coming_soon' : 'unsupported', blocker_reason: blocker, state_reason: 'Server sentence for the administrator.',
        };
        const tree = await mount(role, [item]);
        try {
          const found = card(tree, 'One-click WordPress install');
          const text = walk(found.children);
          const where = `${blocker}/${entitlement}: ${text}`;
          assert.ok(!text.includes('Server sentence for the administrator.'), where);
          assert.ok(!/apps\.store\.(notGiven|notActive|administrator)/.test(text), where);
          assert.equal(found.findAll((node) => node.type === 'button').length, 0, where);
          assert.equal(text.includes('apps.store.askProvider'), blocker !== 'retired' && blocker !== 'coming_soon', where);
        } finally {
          await act(async () => tree.unmount());
        }
      }
    }
  });
}

test('the words in both languages; no catalogue names "Domain Apps" any more', () => {
  const en = read('../src/i18n/screens/appCatalog/en.ts');
  const tr = read('../src/i18n/screens/appCatalog/tr.ts');
  for (const key of ['description', 'given', 'notGiven', 'notActive', 'administrator', 'askProvider']) {
    assert.match(en, new RegExp(`'apps\\.store\\.${key}': '[^']+'`), key);
    assert.match(tr, new RegExp(`'apps\\.store\\.${key}': '[^']+'`), key);
  }
  assert.match(read('../src/i18n/screens/settings/en.ts'), /'addons\.action\.openDomainApps': 'Open domains',/);
  assert.match(read('../src/i18n/screens/settings/tr.ts'), /'addons\.action\.openDomainApps': 'Alan adlarını aç',/);
  // The seed the screen replaces is migration 023's, word for word.
  const seed = read('../../internal/db/migrations/023_store_offerings.sql');
  assert.ok(seed.includes(`"en":"${SEED_EN}"`) && seed.includes(`"tr":"${SEED_TR}"`));
  assert.ok(catalogSource.includes(SEED_EN) && catalogSource.includes(SEED_TR));
  for (const part of ['appCatalog', 'settings', 'sites', 'domainSections', 'siteTools', 'sitePHPChange']) {
    for (const lang of ['en', 'tr']) {
      assert.ok(!/Domain Apps|Alan Adı Uygulamaları/.test(read(`../src/i18n/screens/${part}/${lang}.ts`)), `${part}/${lang}`);
    }
  }
});
