import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, fileAccessChangesURL, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

// alpha.159, after its lab run (5 Dec 2026): the list a site's file access
// shows before saving. Opening access with a new password listed every change
// but the password: the Panel reads the preview without the password
// (cmd/panel/file_access_handlers.go), so the Agent's list cannot name it; the
// page names it from what the request carries. And closing access read "The
// FTP settings of a removed account are deleted." for an account that is only
// closed.
// Kaydetmeden önceki liste yeni parolayı söyler; erişimi yalnız kapatılan
// hesap için "kaldırılmış hesap" denmez.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const catalogues = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const fill = (locale) => (key, vars) => (catalogues[locale][key] === undefined ? key : String(catalogues[locale][key]).replace(/\{(\w+)\}/g, (all, name) => (vars?.[name] ?? all)));
globalThis.__fa159 = { locale: 'en', t: fill('en') };

const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__fa159;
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
const { withNewPassword, fileChangeSentence } = await import(fileAccessChangesURL);

const PASSWORD = 'Lab-Only.Password_0159';
const view = ({ enabled = false, password = 'none' } = {}) => ({
  domain: 'galatawave.com', available: true, subscription_status: 'active',
  rights: { file_access: true, ssh: false },
  connection: { ftp_host: 'galatawave.com', sftp_host: 'galatawave.com', server_ip: '192.0.2.10', ftp_port: 21, sftp_port: 22, username: 'galatawave', start_dir: '/galatawave.com', passive_min: 40000, passive_max: 40049 },
  state: {
    account: { enabled, ssh: false, password, exists: true, home_matches: true, keys_file: 'panel', keys: [] },
    server: {
      sshd_present: true, ssh_drop_in: 'panel', password_authentication: 'no', ftp_installed: true, ftp_config: 'panel', ftp_certificate: '',
      fail2ban_installed: true, site_users_with_shell: 0, jail_missing: [], jail_packages: [], jail_unknown: [],
    },
  },
});
// What the Agent lists for opening access when the preview carries no password
// (the lab's list on a server whose SSH takes keys only).
const OPEN_WITHOUT_PASSWORD = [
  { kind: 'file', target: '/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf', action: 'update', detail: 'OpenSSH: SFTP and SSH confinement' },
  { kind: 'file', target: '/etc/ssh/celikpanel-keys/galatawave', action: 'create', detail: '1 SSH key(s)' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'locked account opened for keys only' },
  { kind: 'file', target: '/etc/vsftpd/celikpanel-users.list', action: 'update', detail: 'FTP accounts' },
  { kind: 'file', target: '/etc/vsftpd/celikpanel-users/galatawave', action: 'create', detail: 'FTP folder of galatawave' },
];

const originalFetch = globalThis.fetch;
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
let tree;
let calls;
async function mount(isAdmin, locale, state, changes) {
  globalThis.__fa159.locale = locale;
  globalThis.__fa159.t = fill(locale);
  calls = [];
  globalThis.window = { location: { hostname: 'panel.example.net' }, setTimeout, clearTimeout };
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = (url, options = {}) => {
    const method = options.method || 'GET';
    calls.push({ method, url, body: options.body ? JSON.parse(options.body) : undefined });
    return Promise.resolve(Response.json(method === 'GET' ? view(state) : { changes, warnings: [] }));
  };
  await act(async () => {
    tree = Renderer.create(React.createElement(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin }), { createNodeMock: () => ({}) });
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
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
async function review({ enable = true, password = PASSWORD } = {}) {
  const say = globalThis.__fa159.t;
  if (enable) {
    const box = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox')[0];
    await act(async () => box.props.onChange({ target: { checked: true } }));
  }
  if (password) {
    const field = tree.root.findAll((node) => node.type === 'input' && node.props.autoComplete === 'new-password')[0];
    await act(async () => field.props.onChange({ target: { value: password } }));
  }
  const button = tree.root.findAll((node) => node.type === 'button' && words(node).includes(say('fileAccess.review')))[0];
  await act(async () => { button.props.onClick(); for (let i = 0; i < 4; i++) await settled(); });
  return byData('data-change-list')[0];
}

test('opening access with a new password: the list names it once, in place of “can sign in with its SSH keys”, never the password', async () => {
  for (const locale of ['en', 'tr']) {
    await mount(false, locale, {}, OPEN_WITHOUT_PASSWORD);
    try {
      const say = fill(locale);
      const items = (await review()).findAll((node) => node.type === 'li').map(words);
      assert.deepEqual(items, [
        say('filechg.sftpOpen', { name: 'galatawave' }),
        say('filechg.keysSaved', { name: 'galatawave', count: '1' }),
        say('filechg.passwordSaved', { name: 'galatawave' }),
        say('filechg.ftpList'),
        say('filechg.ftpFolder', { name: 'galatawave' }),
      ]);
      assert.ok(!words(byData('data-change-list')[0]).includes(PASSWORD), 'the password is in the list');
      assert.ok(!words(byData('data-change-list')[0]).includes(String(PASSWORD.length)), 'the password’s length is in the list');
      // The preview request carried the password to the Panel, which reads the preview without it.
      assert.equal(calls.find((call) => call.method === 'POST').body.password, PASSWORD);
    } finally { await cleanup(); }
  }
  assert.match(read('../../cmd/panel/file_access_handlers.go'), /if preview \{\n\t\tchange\.Password = ""/);
  assert.match(read('../../cmd/agent/file_access.go'), /case !req\.Enabled:\n\tcase req\.Password != "":\n\t\tchange\.grant = "set"/);
});

test('the administrator reads the account’s name after the password sentence, as after the other lines', async () => {
  await mount(true, 'en', {}, OPEN_WITHOUT_PASSWORD);
  try {
    const list = await review();
    const line = list.findAll((node) => node.type === 'li').find((li) => words(li).startsWith(fill('en')('filechg.passwordSaved', { name: 'galatawave' })));
    assert.ok(line, words(list));
    const target = line.findAll((node) => node.type === 'span' && String(node.props.className).includes('font-mono'));
    assert.equal(words(target[0]), 'galatawave');
  } finally { await cleanup(); }
});

test('only a new password on open access: one sentence for it, not “nothing changes”; without a password the list is the Agent’s', async () => {
  await mount(false, 'en', { enabled: true, password: 'set' }, []);
  try {
    const items = (await review({ enable: false })).findAll((node) => node.type === 'li').map(words);
    assert.deepEqual(items, [fill('en')('filechg.passwordSaved', { name: 'galatawave' })]);
  } finally { await cleanup(); }
  await mount(false, 'en', {}, OPEN_WITHOUT_PASSWORD);
  try {
    const items = (await review({ password: '' })).findAll((node) => node.type === 'li').map(words);
    assert.equal(items.length, OPEN_WITHOUT_PASSWORD.length);
    assert.ok(items.includes(fill('en')('filechg.keysOnly', { name: 'galatawave' })));
    assert.ok(!items.includes(fill('en')('filechg.passwordSaved', { name: 'galatawave' })));
  } finally { await cleanup(); }
});

test('the list function: a list that already names the password is left as it is; an unlocked password is replaced; otherwise after the account’s lines', () => {
  const named = [{ kind: 'account', target: 'site', action: 'set', detail: 'new password' }];
  assert.deepEqual(withNewPassword(named, 'site', true), named);
  assert.deepEqual(withNewPassword(OPEN_WITHOUT_PASSWORD, 'galatawave', false), OPEN_WITHOUT_PASSWORD);
  const unlocked = [
    { kind: 'account', target: 'site', action: 'set', detail: 'password unlocked' },
    { kind: 'account', target: 'other', action: 'set', detail: 'password unlocked' },
  ];
  assert.deepEqual(withNewPassword(unlocked, 'site', true).map((c) => `${c.target}:${c.detail}`), ['site:new password', 'other:password unlocked']);
  const empty = [
    { kind: 'account', target: 'site', action: 'set', detail: 'empty password replaced by no password' },
    { kind: 'service', target: 'ssh.service', action: 'reload', detail: '' },
  ];
  assert.deepEqual(withNewPassword(empty, 'site', true).map((c) => c.detail), ['empty password replaced by no password', 'new password', '']);
  assert.equal(fileChangeSentence(withNewPassword([], 'site', true)[0], 'site', true).key, 'filechg.passwordSaved');
});

test('closing access: the FTP settings sentence is true for a closed account and for one that is gone, in both languages', () => {
  const en = catalogues.en['filechg.ftpRemoved'];
  const tr = catalogues.tr['filechg.ftpRemoved'];
  assert.equal(en, 'The FTP settings kept for an account without access are deleted; they are written again when its access is opened.');
  assert.equal(tr, 'Erişimi olmayan bir hesap için tutulan FTP ayarları silinir; erişimi açılınca yeniden yazılır.');
  assert.doesNotMatch(en, /removed account/);
  assert.doesNotMatch(tr, /Kaldırılmış/);
  // The Agent deletes a settings file under the FTP folder for every account
  // the record no longer holds (closed: MergeEntry leaves it out; gone: the
  // record drops it), and writes it for every account it holds.
  const agent = read('../../cmd/agent/file_access.go');
  assert.match(agent, /for _, e := range plan\.entries \{\n\t\tpath := filepath\.Join\(fileaccess\.VsftpdUserConfDir, e\.Username\)/);
  assert.match(agent, /if wanted\[path\] \{\n\t\t\t\tcontinue\n\t\t\t\}\n\t\t\tif write, err := planFileRemove\(path\)/);
  assert.match(read('../../internal/fileaccess/fileaccess.go'), /if enabled \{\n\t\tout = append\(out, change\)\n\t\}/);
});
