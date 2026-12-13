// Clear connection details (5 Dec 2026; owner on his own server, signed in as
// an ordinary account, access not opened yet: "burada neden kullanıcı adı net
// değil. bağlantı bilgileri karmakarışık. insanlar kaybolur burada. celikpanel
// açık seçik user friendly olacak. bu her zaman kesin emirdir."). A site's
// FTP, SFTP and SSH part, mounted with the real words: one block of
// connection details at the top, also while access is closed; the password's
// state and never its value; one password sentence at a time; a change list
// in plain sentences without paths for a customer; FTP said once, and nothing
// about FTP as a way in where it is not installed. The database card's
// details block, open, at the top of its body.
// Açık seçik bağlantı bilgileri: en üstte tek kutu, parolanın yalnız durumu,
// tek parola cümlesi, müşteriye yolsuz düz cümleler, FTP yoksa FTP'den söz yok.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, fileAccessChangesURL, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';
import { enDataTools } from '../src/i18n/dataTools/en.ts';
import { trDataTools } from '../src/i18n/dataTools/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const catalogues = {
  en: { ...enShell, ...enScreens, ...enDataTools },
  tr: { ...trShell, ...trScreens, ...trDataTools },
};
const fill = (locale) => (key, vars) => (catalogues[locale][key] === undefined ? key : String(catalogues[locale][key]).replace(/\{(\w+)\}/g, (all, name) => (vars?.[name] ?? all)));
globalThis.__cc = { locale: 'en', toasts: [] };

const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__cc;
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
  export const showToast = (...args) => s.toasts.push(args);
`);
const shared = sharedLayer(stub);
const { DomainFileAccess } = await import(shared.compile('components/DomainFileAccess.tsx'));
const { DatabaseTools } = await import(shared.compile('components/DatabaseTools.tsx'));
const { fileChangeSentence, FILE_CHANGE_KEYS } = await import(fileAccessChangesURL);

const SECRET = 'Zq-Secret.Value_4417';
const view = ({ enabled = false, password = 'none', ftp = true, passwordAuth = 'yes' } = {}) => ({
  domain: 'galatawave.com', available: true, subscription_status: 'active',
  rights: { file_access: true, ssh: false },
  connection: { ftp_host: 'galatawave.com', sftp_host: 'galatawave.com', server_ip: '192.0.2.10', ftp_port: 21, sftp_port: 22, username: 'galatawave', start_dir: '/5', passive_min: 40000, passive_max: 40049 },
  state: {
    account: { enabled, ssh: false, password, exists: true, home_matches: true, keys_file: 'panel', keys: [] },
    server: {
      sshd_present: true, ssh_drop_in: 'panel', password_authentication: passwordAuth, ftp_installed: ftp, ftp_config: ftp ? 'panel' : '', ftp_certificate: '',
      fail2ban_installed: true, site_users_with_shell: 0, jail_missing: [], jail_packages: [], jail_unknown: [],
    },
  },
});

// Every change the Agent can describe (cmd/agent/file_access.go plan.note), with its own targets and words.
const AGENT_CHANGES = [
  { kind: 'account', target: 'oldsite', action: 'remove', detail: 'the account no longer exists; its access is removed' },
  { kind: 'file', target: '/etc/ssh/sshd_config.d/60-celikpanel-file-access.conf', action: 'update', detail: 'OpenSSH: SFTP and SSH confinement' },
  { kind: 'file', target: '/etc/ssh/celikpanel-keys/galatawave', action: 'create', detail: '1 SSH key(s)' },
  { kind: 'file', target: '/etc/ssh/celikpanel-keys/galatawave', action: 'remove', detail: '0 SSH key(s)' },
  { kind: 'account', target: 'galatawave_shop', action: 'keep', detail: 'account home /var/www/x does not match' },
  { kind: 'jail', target: '/var/www/celikpanel/subscriptions/4/sites', action: 'update', detail: 'command-line tools for the SSH accounts of this subscription' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'group celikpanel-site' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'login shell /usr/sbin/nologin' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'login shell /bin/bash' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'new password' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'password locked' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'password unlocked' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'empty password replaced by no password' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'password removed (a new one is set when access is opened again)' },
  { kind: 'account', target: 'galatawave', action: 'set', detail: 'locked account opened for keys only' },
  { kind: 'service', target: 'vsftpd', action: 'keep', detail: 'render vsftpd.conf: template error' },
  { kind: 'file', target: '/etc/vsftpd.conf', action: 'update', detail: 'vsftpd: FTP over TLS' },
  { kind: 'file', target: '/etc/pam.d/celikpanel-vsftpd', action: 'create', detail: 'PAM: FTP sign-in' },
  { kind: 'file', target: '/etc/vsftpd/celikpanel-users.list', action: 'update', detail: 'FTP accounts' },
  { kind: 'file', target: '/etc/vsftpd/celikpanel-users/galatawave', action: 'create', detail: 'FTP folder of galatawave' },
  { kind: 'file', target: '/etc/vsftpd/celikpanel-users/galatawave_dev', action: 'create', detail: 'FTP login galatawave_dev' },
  { kind: 'file', target: '/etc/vsftpd/celikpanel-users/gone', action: 'remove', detail: 'FTP folder of a removed account' },
  { kind: 'file', target: '/etc/fail2ban/jail.d/celikpanel-file-access.conf', action: 'create', detail: 'Fail2ban: ban repeated FTP sign-in failures' },
  { kind: 'jail', target: '/var/www/celikpanel/subscriptions/4/sites', action: 'keep', detail: 'not on this server: rsync, nano' },
  { kind: 'service', target: 'ssh.service', action: 'reload', detail: '' },
  { kind: 'service', target: 'vsftpd', action: 'keep', detail: 'no certificate for FTP over TLS could be prepared' },
  { kind: 'service', target: 'vsftpd.service', action: 'restart', detail: 'answers FTP over TLS' },
  { kind: 'service', target: 'fail2ban', action: 'keep', detail: 'fail2ban refused the jail: bad filter' },
  { kind: 'service', target: 'fail2ban.service', action: 'reload', detail: '' },
  { kind: 'mystery', target: '/etc/unknown.conf', action: 'zap', detail: 'raw agent words' },
];

const originalFetch = globalThis.fetch;
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
let tree;
let calls;
let copied;
async function mount(component, props, body, { locale = 'en', clipboard = true } = {}) {
  globalThis.__cc.locale = locale;
  globalThis.__cc.t = fill(locale);
  globalThis.__cc.toasts = [];
  calls = [];
  copied = [];
  globalThis.__cc.selected = null;
  globalThis.window = {
    location: { hostname: 'panel.example.net' },
    setTimeout, clearTimeout,
    getSelection: () => ({ removeAllRanges() {}, addRange(range) { globalThis.__cc.selected = range.node; } }),
  };
  globalThis.document = { addEventListener() {}, removeEventListener() {}, createRange: () => ({ selectNodeContents(node) { this.node = node; } }) };
  Object.defineProperty(globalThis, 'navigator', {
    configurable: true,
    value: clipboard ? { clipboard: { writeText: async (text) => { copied.push(text); } } } : {},
  });
  globalThis.fetch = (url, options = {}) => {
    const method = options.method || 'GET';
    calls.push({ method, url, body: options.body ? JSON.parse(options.body) : undefined });
    return Promise.resolve(Response.json(typeof body === 'function' ? body(method, url) : body));
  };
  await act(async () => {
    tree = Renderer.create(React.createElement(component, props), { createNodeMock: () => ({ marker: 'node' }) });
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
const all = () => words(tree.toJSON() ? { children: [].concat(tree.toJSON()) } : null);
const byData = (name, value) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined && (value === undefined || node.props[name] === value));
const block = () => byData('data-access-details')[0];
const blockText = () => words(block());
const t = (locale) => fill(locale);

test('access closed, no password: the user name, servers, ports, folder and the password’s state are in one block at the top', async () => {
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view());
  try {
    assert.ok(block(), 'the details block is there while access is closed');
    const text = blockText();
    const say = t('en');
    // With access closed the password's row names the tick first (13 Dec
    // 2026: "Set one below" while no field was below).
    for (const part of [say('conndet.title'), say('conndet.closed'), 'galatawave', 'galatawave.com', '22', '21', '/5',
      say('conndet.passwordNoneClosed'), say('conndet.ftp'), say('conndet.folder'), say('conndet.folderHint'), say('conndet.folderRoot', { folder: '/5' }), say('conndet.ipHint', { ip: '192.0.2.10' })]) {
      assert.ok(text.includes(part), `${part} in the block: ${text}`);
    }
    const rows = byData('data-connection-row').map((node) => node.props['data-connection-row']);
    assert.deepEqual(rows, ['username', 'password', 'sftp', 'ftp', 'folder']);
    // Each value has its own Copy, with server and port apart.
    const copies = byData('data-connection-copy').map((node) => node.props['data-connection-copy']);
    assert.deepEqual(copies, ['User name', 'SFTP server', 'SFTP port', 'FTP server', 'FTP port', 'Start folder']);
    // At the top: before the form's switch.
    const page = all();
    assert.ok(page.indexOf(say('conndet.title')) < page.indexOf(say('fileAccess.enable')), 'the block comes before the form');
    assert.ok(page.indexOf(say('conndet.title')) > page.indexOf(say('fileAccess.desc')), 'and after the part’s description');
  } finally {
    await cleanup();
  }
});

test('no password value is ever in the block, and one password sentence is shown at a time', async () => {
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view());
  try {
    const say = t('en');
    const enable = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox')[0];
    await act(async () => enable.props.onChange({ target: { checked: true } }));
    assert.ok(all().includes(say('conndet.passwordFor', { username: 'galatawave' })), 'the password label names the account');
    assert.equal(byData('data-password-state').length, 1, 'the state sentence while the field is empty');
    assert.ok(all().includes(say('fileAccess.passwordNone')));
    const field = tree.root.findAll((node) => node.type === 'input' && (node.props.type === 'password' || node.props.type === 'text') && node.props.autoComplete === 'new-password')[0];
    await act(async () => field.props.onChange({ target: { value: SECRET } }));
    assert.equal(byData('data-password-state').length, 0, 'while the field holds a password, only the field speaks');
    assert.ok(!all().includes(say('fileAccess.passwordNone')));
    assert.ok(!blockText().includes(SECRET), 'the typed password is not in the block');
    // A generated password: the field’s own sentence, and nothing else.
    const generate = tree.root.findAll((node) => node.type === 'button' && node.props['aria-label'] === say('pw.generate'))[0];
    await act(async () => generate.props.onClick());
    assert.ok(all().includes(say('pw.generated')));
    assert.ok(!all().includes(say('fileAccess.passwordNone')) && !all().includes(say('fileAccess.passwordIsSet')));
    const generated = tree.root.findAll((node) => node.type === 'input' && node.props.autoComplete === 'new-password')[0].props.value;
    assert.ok(generated && !blockText().includes(generated), 'the generated password is not in the block');
  } finally {
    await cleanup();
  }
  // A set password: its state in words, never a value.
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ enabled: true, password: 'set', passwordAuth: 'no' }));
  try {
    const say = t('en');
    assert.ok(blockText().includes(say('conndet.passwordSet')));
    assert.ok(blockText().includes(say('conndet.keysOnly')), 'a keys-only server is named in the password row');
    assert.ok(blockText().includes(say('conndet.open')));
    assert.ok(all().includes(say('conndet.newPasswordFor', { username: 'galatawave' })));
  } finally {
    await cleanup();
  }
});

test('Copy copies the value; a refused clipboard selects it and says so, with no browser dialog', async () => {
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view());
  try {
    const user = byData('data-connection-copy', 'User name')[0];
    await act(async () => { await user.props.onClick(); });
    assert.deepEqual(copied, ['galatawave']);
    assert.equal(byData('data-connection-copy-said')[0].props['data-connection-copy-said'], 'copied');
  } finally {
    await cleanup();
  }
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view(), { clipboard: false });
  try {
    const port = byData('data-connection-copy', 'SFTP port')[0];
    await act(async () => { await port.props.onClick(); });
    assert.equal(byData('data-connection-copy-said')[0].props['data-connection-copy-said'], 'failed');
    assert.deepEqual(globalThis.__cc.selected, { marker: 'node' }, 'the value is selected to copy by hand');
    assert.ok(blockText().includes(t('en')('conndet.copyFailed')));
  } finally {
    await cleanup();
  }
});

async function reviewWith(isAdmin, locale) {
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin }, (method) => (
    method === 'GET' ? view() : { changes: AGENT_CHANGES, warnings: [] }
  ), { locale });
  const say = t(locale);
  const enable = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox')[0];
  await act(async () => enable.props.onChange({ target: { checked: true } }));
  const field = tree.root.findAll((node) => node.type === 'input' && node.props.autoComplete === 'new-password')[0];
  await act(async () => field.props.onChange({ target: { value: SECRET } }));
  const review = tree.root.findAll((node) => node.type === 'button' && words(node).includes(say('fileAccess.review')))[0];
  await act(async () => { review.props.onClick(); for (let i = 0; i < 4; i++) await settled(); });
  return byData('data-change-list')[0];
}

test('a customer reads the change list as plain sentences: never a path and never the Agent’s English', async () => {
  const list = await reviewWith(false, 'tr');
  try {
    const items = list.findAll((node) => node.type === 'li').map(words);
    assert.equal(items.length, AGENT_CHANGES.length);
    for (const [index, item] of items.entries()) {
      assert.ok(!item.includes('/'), `no path: ${item}`);
      const change = AGENT_CHANGES[index];
      if (change.detail) assert.ok(!item.includes(change.detail), `not the Agent’s words: ${item}`);
      for (const english of ['SSH key(s)', 'OpenSSH', 'confinement', 'vsftpd', 'update', 'create', 'remove', 'keep', 'raw agent words']) {
        assert.ok(!item.includes(english), `${english} in ${item}`);
      }
      const { key, vars } = fileChangeSentence(change, 'galatawave', true);
      assert.ok(key.startsWith('filechg.') && trScreens[key], key);
      assert.equal(item, fill('tr')(key, vars), 'the Turkish catalogue’s sentence');
    }
    assert.ok(items.includes(fill('tr')('filechg.sftpOpen', { name: 'galatawave' })));
    assert.ok(items.includes(fill('tr')('filechg.passwordSaved', { name: 'galatawave' })));
    assert.ok(items.includes(fill('tr')('filechg.shellClosed', { name: 'galatawave' })));
    assert.ok(items.at(-1) === fill('tr')('filechg.other'), 'an unknown change gets the one generic sentence');
    assert.ok(!words(list).includes(SECRET));
    // Applying: the success message says where the details are.
    const apply = tree.root.findAll((node) => node.type === 'button' && words(node).includes(fill('tr')('fileAccess.apply')))[0];
    await act(async () => { apply.props.onClick(); for (let i = 0; i < 6; i++) await settled(); });
    assert.deepEqual(globalThis.__cc.toasts.at(-1), ['success', fill('tr')('fileAccess.saved')]);
    assert.match(fill('tr')('fileAccess.saved'), /en üstündeki bilgilerle/);
    assert.match(fill('en')('fileAccess.saved'), /details at the top of this part/);
  } finally {
    await cleanup();
  }
});

test('the administrator reads each sentence with its target after it', async () => {
  const list = await reviewWith(true, 'en');
  try {
    const items = list.findAll((node) => node.type === 'li');
    for (const [index, item] of items.entries()) {
      const change = AGENT_CHANGES[index];
      const { key, vars } = fileChangeSentence(change, 'galatawave', true);
      assert.ok(words(item).startsWith(fill('en')(key, vars)), words(item));
      const target = item.findAll((node) => node.type === 'span' && String(node.props.className).includes('font-mono'));
      assert.equal(words(target[0]), change.target);
    }
  } finally {
    await cleanup();
  }
});

test('every kind/action pair the Agent can send has a sentence in English and Turkish', () => {
  const agent = read('../../cmd/agent/file_access.go');
  const pairs = new Set();
  for (const match of agent.matchAll(/\.note\("(\w+)",\s*[^,]+,\s*(?:"(\w+)"|fileWriteAction\()/g)) {
    if (match[2]) pairs.add(`${match[1]}/${match[2]}`);
    else for (const action of ['create', 'update', 'remove']) pairs.add(`${match[1]}/${action}`);
  }
  assert.ok(pairs.size >= 10, [...pairs].join(' '));
  for (const pair of pairs) {
    const [kind, action] = pair.split('/');
    const { key } = fileChangeSentence({ kind, action, target: '', detail: '' }, 'site', true);
    assert.notEqual(key, 'filechg.other', `${pair} has its own sentence`);
  }
  // Every change of the fixture is named, and each key has both languages with the same holes.
  const holes = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join();
  for (const key of FILE_CHANGE_KEYS) {
    assert.ok(enScreens[key] && trScreens[key], key);
    assert.equal(holes(trScreens[key]), holes(enScreens[key]), key);
  }
  for (const change of AGENT_CHANGES.slice(0, -1)) assert.notEqual(fileChangeSentence(change, 'site', true).key, 'filechg.other', JSON.stringify(change));
  for (const key of Object.keys(enScreens).filter((k) => k.startsWith('conndet.'))) {
    assert.ok(trScreens[key], key);
    assert.equal(holes(trScreens[key]), holes(enScreens[key]), key);
  }
});

test('FTP not installed: said once, and no FTP server, port, step or passive ports anywhere', async () => {
  const say = t('en');
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ enabled: true, password: 'set', ftp: false }));
  try {
    const page = all();
    assert.equal(page.split(say('conndet.ftpMissing')).length - 1, 1, 'the absence of FTP is said once');
    assert.ok(!page.includes(say('fileAccess.block.ftpMissing')), 'not a second time in a notice');
    assert.equal(byData('data-connection-copy', 'FTP server').length + byData('data-connection-copy', 'FTP port').length, 0, 'no FTP value to copy');
    assert.ok(!page.includes(':21') && !/FTP[^.]*\b21\b/.test(page), 'no FTP port');
    assert.ok(!page.includes(say('fileAccess.recipe.step2', { host: 'galatawave.com' })), 'no FTP step');
    assert.ok(!page.includes('40000') && !page.includes(say('fileAccess.recipe.note', { min: 40000, max: 40049 })), 'no passive ports');
    assert.ok(!page.includes(say('fileAccess.recipe.step5', { host: 'galatawave.com', port: 22 })), 'no “for SFTP instead”');
    // The steps are SFTP's, renumbered, and the folder step is required and explains “/”.
    const recipe = byData('data-access-recipe')[0];
    assert.equal(recipe.props['data-access-recipe'], 'sftp');
    const steps = recipe.findAll((node) => node.type === 'li').map(words);
    assert.deepEqual(steps, [
      say('fileAccess.recipe.step1'),
      say('conndet.stepSFTP', { host: 'galatawave.com', port: 22 }),
      say('conndet.stepSFTPLogon', { username: 'galatawave' }),
      `${say('fileAccess.recipe.step4', { folder: '/5' })} ${say('conndet.folderRoot', { folder: '/5' })}`,
    ]);
    assert.match(say('fileAccess.recipe.step4', { folder: '/5' }), /This is needed, so the program opens your folder directly/);
    assert.match(fill('tr')('fileAccess.recipe.step4', { folder: '/5' }), /Bu gereklidir/);
    // Order once open: details, then the form, then the steps.
    assert.ok(page.indexOf(say('conndet.title')) < page.indexOf(say('fileAccess.enable')));
    assert.ok(page.indexOf(say('fileAccess.enable')) < page.indexOf(say('fileAccess.recipe.title')));
  } finally {
    await cleanup();
  }
  // The administrator keeps the notice with its install link.
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: true }, view({ enabled: true, password: 'set', ftp: false }));
  try {
    assert.ok(all().includes(say('fileAccess.block.ftpMissingAdmin')));
    assert.equal(byData('data-install-link', 'vsftpd').length, 1);
  } finally {
    await cleanup();
  }
  // Where FTP is installed, everything FTP stays.
  await mount(DomainFileAccess, { domainId: 5, domainName: 'galatawave.com', isAdmin: false }, view({ enabled: true, password: 'set', ftp: true }));
  try {
    const page = all();
    assert.ok(page.includes(say('fileAccess.recipe.step2', { host: 'galatawave.com' })));
    assert.ok(page.includes(say('fileAccess.recipe.note', { min: 40000, max: 40049 })));
    assert.equal(byData('data-connection-copy', 'FTP port').length, 1);
  } finally {
    await cleanup();
  }
});

test('the start folder says what it is, in both languages, and the site’s folder is the same for every site type', () => {
  assert.match(enScreens['conndet.folderHint'], /public_html inside it; a program site’s program is in app\/bin/);
  assert.match(trScreens['conndet.folderHint'], /public_html klasöründe; program sitesinin programı app\/bin içinde/);
  assert.match(enScreens['conndet.folderRoot'], /The folder above it \(\/\) is closed: if your program shows “Permission denied” for \/, nothing is wrong; open \{folder\}\./);
  assert.match(trScreens['conndet.folderRoot'], /Üstündeki klasör \(\/\) kapalıdır/);
  // The start folder is the site's home inside the subscription's sites folder;
  // the document root is always its public_html and a program site's program its app/bin.
  assert.match(read('../../internal/fileaccess/fileaccess.go'), /func StartDir\(domainID int\) string \{\n\treturn "\/" \+ strconv\.Itoa\(domainID\)/);
  assert.match(read('../../internal/hostingpath/path.go'), /return path\.Join\(home, "public_html"\), nil/);
  assert.match(read('../../internal/siteruntime/siteruntime.go'), /Layout\{Root: path\.Join\(home, "app"\)\}/);
});

test('the database card shows its connection details open, first in its body, with the password’s state only', async () => {
  const info = { known: true, size_bytes: 2048, tables: 12, connections: 1, host: 'localhost', port: 5432, user: 'shop_db', can_repair: false };
  await mount(DatabaseTools, { domainId: 4, db: { id: 9, name: 'shop_db', type: 'postgresql' }, readOnly: false, isAdmin: false, userCount: 2, onRefusal: () => {}, onClear: () => {} }, info);
  try {
    const say = t('en');
    const details = byData('data-database-connection', 9)[0];
    assert.ok(details, 'the block is there');
    assert.equal(details.type, 'section', 'open, not folded');
    const text = words(details);
    for (const part of [say('dbt.connection'), say('dbt.fromSite'), 'localhost', '5432', 'shop_db', say('dbt.otherUsers'), say('dbt.passwordMade')]) {
      assert.ok(text.includes(part), `${part} in ${text}`);
    }
    assert.deepEqual(details.findAll((node) => node.type === 'button' && node.props['data-connection-copy']).map((node) => node.props['data-connection-copy']),
      [say('dbt.host'), say('dbt.port'), say('dbt.database'), say('dbt.user')]);
    const body = all();
    assert.ok(body.indexOf(say('dbt.connection')) < body.indexOf(say('dbt.size')), 'before the numbers');
    // The way from the person's own computer stays folded below.
    const guide = byData('data-database-connection-guide', 9)[0];
    assert.equal(guide.type, 'details');
    assert.ok(words(guide).includes(say('dbt.fromComputer')));
  } finally {
    await cleanup();
  }
});
