// Files > FTP, SFTP and SSH, 13 Dec 2026 (owner's review of the site page):
// with access closed and no password, the details said "Not set yet. Set one
// below." while no password field was below, and "Review the change" was off
// with nothing saying why. Now the details name the step in the words of the
// controls (tick File access, then type the password there); the password's
// place is shown, off, under the tick and says it opens with it; and the
// review button says beside it why it is off. A reader who may not change the
// access is not sent below.
//
// Erişim kapalı ve parola yokken: ayrıntılar adımı denetimlerin sözleriyle
// söyler, parolanın yeri kapalı olarak görünür, kapalı düğmenin nedeni yanında.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

const catalogues = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const fill = (locale) => (key, vars) => (catalogues[locale][key] === undefined ? key : String(catalogues[locale][key]).replace(/\{(\w+)\}/g, (all, name) => (vars?.[name] ?? all)));
globalThis.__faPlace = { locale: 'en', t: fill('en') };

const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__faPlace;
  export const AlertTriangle = () => null, Download = () => null, KeyRound = () => null, Plug = () => null, ShieldCheck = () => null, Trash2 = () => null;
  export const CopyPlus = () => null, Upload = () => null, Wrench = () => null;
  export const useI18n = () => ({ t: (key, vars) => s.t(key, vars), locale: s.locale });
  export const useDataToolsWords = () => ({ t: (key, vars) => s.t(key, vars), locale: s.locale });
  export const formatSize = (n) => n + ' B';
  export const useNavigate = () => () => true;
  export const showToast = () => {};
`);
const shared = sharedLayer(stub);
const { DomainFileAccess } = await import(shared.compile('components/DomainFileAccess.tsx'));

const view = ({ enabled = false, password = 'none', fileAccess = true } = {}) => ({
  domain: 'galatawave.com', available: true, subscription_status: 'active',
  rights: { file_access: fileAccess, ssh: false },
  connection: { ftp_host: 'galatawave.com', sftp_host: 'galatawave.com', server_ip: '192.0.2.10', ftp_port: 21, sftp_port: 22, username: 'galatawave', start_dir: '/5', passive_min: 40000, passive_max: 40049 },
  state: {
    account: { enabled, ssh: false, password, exists: true, home_matches: true, keys_file: 'panel', keys: [] },
    server: {
      sshd_present: true, ssh_drop_in: 'panel', password_authentication: 'yes', ftp_installed: true, ftp_config: 'panel', ftp_certificate: '',
      fail2ban_installed: true, site_users_with_shell: 0, jail_missing: [], jail_packages: [], jail_unknown: [],
    },
  },
});

const originalFetch = globalThis.fetch;
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
let tree;
async function mount(locale, state) {
  globalThis.__faPlace.locale = locale;
  globalThis.__faPlace.t = fill(locale);
  globalThis.window = { location: { hostname: 'panel.example.net' }, setTimeout, clearTimeout };
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = () => Promise.resolve(Response.json(view(state)));
  await act(async () => {
    tree = Renderer.create(React.createElement(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com' }), { createNodeMock: () => ({}) });
    await settled();
    await settled();
  });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.window;
  delete globalThis.document;
}
const words = (node) => (typeof node === 'string' ? node : (node?.children ?? []).map(words).join(''));
const text = () => words(tree.toJSON());
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
const passwordFields = () => tree.root.findAll((node) => node.type === 'input' && node.props.autoComplete === 'new-password');
const tick = async (checked) => {
  const box = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox')[0];
  await act(async () => box.props.onChange({ target: { checked } }));
};

for (const locale of ['en', 'tr']) {
  test(`${locale}: closed access with no password names the tick, shows the password's place off, and says why Review is off`, async () => {
    const say = fill(locale);
    await mount(locale, {});
    try {
      assert.ok(text().includes(say('conndet.passwordNoneClosed')), 'the details do not name the step');
      assert.ok(!text().includes(say('conndet.passwordNone')), 'the details still say "Set one below"');
      // The place of the password, off, under the tick.
      assert.equal(byData('data-password-place').length, 1);
      assert.equal(passwordFields().length, 1);
      assert.equal(passwordFields()[0].props.disabled, true, 'the password can be typed while access is closed');
      assert.ok(words(byData('data-password-place')[0]).includes(say('fileAccess.passwordAfterTick')));
      // Why Review is off, beside it.
      assert.equal(byData('data-review-why').length, 1);
      assert.equal(words(byData('data-review-why')[0]), say('fileAccess.reviewNothing'));
      // Ticked: the real field, on; the place and the reason go.
      await tick(true);
      assert.equal(byData('data-password-place').length, 0);
      assert.equal(passwordFields().length, 1);
      assert.notEqual(passwordFields()[0].props.disabled, true);
      assert.equal(byData('data-review-why').length, 0, 'the reason stays while there is a change');
    } finally { await cleanup(); }
  });
}

test('open access with no password keeps "Set one below"; a password set shows no place; a reader who may not change is not sent below', async () => {
  await mount('en', { enabled: true });
  try {
    assert.ok(text().includes(enScreens['conndet.passwordNone']));
    assert.equal(byData('data-password-place').length, 0);
  } finally { await cleanup(); }
  await mount('en', { password: 'locked' });
  try {
    assert.equal(byData('data-password-place').length, 0);
    assert.equal(passwordFields().length, 0);
  } finally { await cleanup(); }
  await mount('en', { fileAccess: false });
  try {
    assert.ok(text().includes(enScreens['conndet.passwordNotYet']));
    assert.ok(!text().includes(enScreens['conndet.passwordNoneClosed']) && !text().includes(enScreens['conndet.passwordNone']));
    assert.equal(byData('data-password-place').length, 0);
    assert.equal(byData('data-review-why').length, 0);
  } finally { await cleanup(); }
});

test('the new sentences are in both languages and the Turkish ones name the Turkish control', () => {
  for (const key of ['conndet.passwordNoneClosed', 'conndet.passwordNotYet', 'fileAccess.reviewNothing', 'fileAccess.passwordAfterTick']) {
    assert.ok(enScreens[key] && trScreens[key], key);
  }
  assert.ok(enScreens['conndet.passwordNoneClosed'].includes('File access'));
  assert.ok(enScreens['fileAccess.enable'].startsWith('File access'));
  assert.ok(trScreens['conndet.passwordNoneClosed'].includes('Dosya erişimi'));
  assert.ok(trScreens['fileAccess.enable'].startsWith('Dosya erişimi'));
  assert.ok(trScreens['fileAccess.passwordAfterTick'].includes('Dosya erişimi'));
});
