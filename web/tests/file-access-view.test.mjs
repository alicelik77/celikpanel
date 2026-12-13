// The site under its domain's name (13 Dec 2026; owner: FTP, SFTP and SSH must
// not show the site's number, docs/FILE-ACCESS-VIEW.md). A site's FTP, SFTP
// and SSH part, mounted with the real words: the start folder is the one the
// server reports; in the account's own root the FileZilla folder step is
// optional and the "/ is closed" sentence is gone; the folder not attached
// and an account kept in the earlier folder each have their own sentence; a
// customer reads no unit, no host path and no number of the site.
// Site alan adıyla görünür: başlangıç klasörü sunucunun söylediğidir, klasör
// adımı isteğe bağlıdır, müşteri birim adı, sunucu yolu ya da site numarası okumaz.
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
globalThis.__fv = { locale: 'en' };

const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__fv;
  export const AlertTriangle = () => null;
  export const Download = () => null;
  export const KeyRound = () => null;
  export const Plug = () => null;
  export const ShieldCheck = () => null;
  export const Trash2 = () => null;
  export const CopyPlus = () => null;
  export const Upload = () => null;
  export const Wrench = () => null;
  export const useI18n = () => ({ t: (key, vars) => s.t(key, vars), locale: s.locale });
  export const useDataToolsWords = () => ({ t: (key, vars) => s.t(key, vars), locale: s.locale });
  export const formatSize = (n) => n + ' B';
  export const useNavigate = () => () => true;
  export const showToast = () => {};
`);
const shared = sharedLayer(stub);
const { DomainFileAccess } = await import(shared.compile('components/DomainFileAccess.tsx'));

const view = ({ startDir = '/galatawave.com', layout = 'view', kept = '', enabled = true } = {}) => ({
  domain: 'galatawave.com', available: true, subscription_status: 'active',
  rights: { file_access: true, ssh: false },
  connection: { ftp_host: 'galatawave.com', sftp_host: 'galatawave.com', server_ip: '192.0.2.10', ftp_port: 21, sftp_port: 22, username: 'galatawave', start_dir: startDir, passive_min: 40000, passive_max: 40049 },
  state: {
    account: { enabled, ssh: false, password: 'set', exists: true, home_matches: true, keys_file: 'panel', keys: [], start_dir: startDir, layout, layout_kept: kept },
    server: {
      sshd_present: true, ssh_drop_in: 'panel', password_authentication: 'yes', ftp_installed: true, ftp_config: 'panel', ftp_certificate: '',
      fail2ban_installed: true, site_users_with_shell: 0, jail_missing: [], jail_packages: [], jail_unknown: [],
    },
  },
});

const originalFetch = globalThis.fetch;
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
let tree;
async function mount(props, body, locale = 'en') {
  globalThis.__fv.locale = locale;
  globalThis.__fv.t = fill(locale);
  globalThis.window = { location: { hostname: 'panel.example.net' }, setTimeout, clearTimeout };
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = () => Promise.resolve(Response.json(body));
  await act(async () => {
    tree = Renderer.create(React.createElement(DomainFileAccess, props), { createNodeMock: () => ({ marker: 'node' }) });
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
const all = () => words({ children: [].concat(tree.toJSON() ?? []) });
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);

for (const locale of ['en', 'tr']) {
  const say = fill(locale);
  test(`${locale}: the site under its name: the start folder is the domain, the folder step is optional, and nothing says / is closed`, async () => {
    for (const isAdmin of [false, true]) {
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin }, view(), locale);
      try {
        const page = all();
        const folder = byData('data-connection-row').map((node) => node.props['data-connection-row']);
        assert.ok(folder.includes('folder'), folder.join());
        assert.ok(page.includes('/galatawave.com'), page);
        assert.ok(page.includes(say('conndet.stepFolderOptional', { folder: '/galatawave.com' })), page);
        assert.ok(!page.includes(say('conndet.folderRoot', { folder: '/galatawave.com' })), 'the “/ is closed” sentence was shown');
        assert.ok(!page.includes(say('fileAccess.recipe.step4', { folder: '/galatawave.com' })), 'the folder step was still required');
        assert.ok(!/\/5\b/.test(page), 'the site’s number was shown');
        assert.ok(!page.includes('celikpanel-files-'), 'a unit was named while nothing is wrong');
      } finally { await cleanup(); }
    }
  });

  test(`${locale}: the folder not attached has its own sentence; only the administrator reads the unit and the command`, async () => {
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ layout: 'view_detached' }), locale);
    try {
      const page = all();
      assert.ok(page.includes(say('conndet.viewDetached')), page);
      assert.ok(!page.includes('celikpanel-files-') && !page.includes('systemctl') && !page.includes('/var/www'), page);
    } finally { await cleanup(); }
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: true }, view({ layout: 'view_detached' }), locale);
    try {
      const page = all();
      assert.ok(page.includes(say('conndet.viewDetachedAdmin', { unit: 'celikpanel-files-galatawave' })), page);
      assert.ok(page.includes('sudo systemctl status celikpanel-files-galatawave'), page);
    } finally { await cleanup(); }
  });

  test(`${locale}: an account kept in the earlier folder: the customer is told it works as before; the administrator reads why and what to do`, async () => {
    for (const kept of ['ftp_owner', 'unit_owner', 'group_shared', 'failed']) {
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ startDir: '/5', layout: 'numbered', kept }), locale);
      try {
        const page = all();
        assert.ok(page.includes(say('conndet.layoutKept')), `${kept}: ${page}`);
        assert.ok(!page.includes('celikpanel-files-') && !page.includes('/etc/'), page);
        // The earlier folder keeps its own step: there / is closed.
        assert.ok(page.includes(say('conndet.folderRoot', { folder: '/5' })), page);
      } finally { await cleanup(); }
      await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: true }, view({ startDir: '/5', layout: 'numbered', kept }), locale);
      try {
        const page = all();
        assert.ok(page.includes(say(`conndet.layoutKept.${kept}`, { file: '/etc/systemd/system/celikpanel-files-galatawave.service' })), `${kept}: ${page}`);
      } finally { await cleanup(); }
    }
    // A numbered account nothing keeps (an earlier Agent, or the move still to come): no notice.
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: true }, view({ startDir: '/5', layout: 'numbered' }), locale);
    try {
      assert.ok(!all().includes(say('conndet.layoutKept')), all());
    } finally { await cleanup(); }
  });

  test(`${locale}: without the server’s answer there is no start folder and no folder step, never a guessed one`, async () => {
    await mount({ domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ startDir: '', layout: '' }), locale);
    try {
      const rows = byData('data-connection-row').map((node) => node.props['data-connection-row']);
      assert.ok(!rows.includes('folder'), rows.join());
      assert.ok(!all().includes(say('conndet.stepFolderOptional', { folder: '' })), all());
    } finally { await cleanup(); }
  });
}

test('the new sentences exist in both languages with the same holes, and the subscription’s folder is now the site’s', () => {
  const holes = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join();
  for (const key of ['conndet.stepFolderOptional', 'conndet.viewDetached', 'conndet.viewDetachedAdmin', 'conndet.viewFailedAdmin', 'conndet.layoutKept',
    'conndet.layoutKept.ftp_owner', 'conndet.layoutKept.unit_owner', 'conndet.layoutKept.group_shared', 'conndet.layoutKept.failed',
    'err.FILE_ACCESS_REFUSED.view_failed']) {
    assert.ok(enScreens[key] && trScreens[key], key);
    assert.equal(holes(trScreens[key]), holes(enScreens[key]), key);
  }
  // A customer's sentences name no unit, no host path and no command.
  for (const key of ['conndet.viewDetached', 'conndet.layoutKept', 'err.FILE_ACCESS_REFUSED.view_failed']) {
    for (const text of [enScreens[key], trScreens[key]]) assert.doesNotMatch(text, /systemctl|celikpanel-files|\/var\/|\/etc\//, key);
  }
  assert.match(enScreens['fileAccess.desc'], /only this site’s folder/);
  assert.match(trScreens['fileAccess.desc'], /yalnız bu sitenin klasörünü/);
  assert.doesNotMatch(enScreens['fileAccess.sshHint'], /subscription/);
  assert.doesNotMatch(trScreens['fileAccess.sshHint'], /abonelik/);
});
