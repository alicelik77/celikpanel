import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enRuntimeAppsScreens as en } from '../src/i18n/screens/runtimeApps/en.ts';
import { trRuntimeAppsScreens as tr } from '../src/i18n/screens/runtimeApps/tr.ts';
import { enSitesScreens as enSites } from '../src/i18n/screens/sites/en.ts';
import { trSitesScreens as trSites } from '../src/i18n/screens/sites/tr.ts';
import { enServiceAppsAdminScreens as enAdmin } from '../src/i18n/screens/serviceAppsAdmin/en.ts';
import { trServiceAppsAdminScreens as trAdmin } from '../src/i18n/screens/serviceAppsAdmin/tr.ts';

// Programs and the file manager say where a program's files go (5 Dec 2026;
// owner: "celikpanel açık seçik user friendly olacak"). The File manager's
// top level is the site's public_html for every site type; a program's app/
// folder lies next to it and is reached only over SFTP or SSH, at
// /<domain>/app/bin in the SFTP program (the domain's name since 13 Dec 2026,
// docs/FILE-ACCESS-VIEW.md; an account kept in the numbered folder reads its
// number there). The Programs tab and the document
// used to send the customer to the Files section, where following the advice
// would put the program under public_html.
//
// Programlar ve dosya yöneticisi, programın dosyalarının nereye gittiğini
// söyler: app/ klasörü public_html'in yanındadır, yalnız SFTP ya da SSH ile.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('no sentence of the Programs tab sends the person to the File manager for a program’s files', () => {
  for (const [key, value] of Object.entries(en)) {
    assert.doesNotMatch(value, /Files section|file manager or (over )?SFTP|from the Files|in the Files/i, `${key}: ${value}`);
    if (/file manager/i.test(value)) assert.match(value, /reach/, `${key} names the File manager without saying it cannot reach the folder`);
  }
  for (const [key, value] of Object.entries(tr)) {
    assert.doesNotMatch(value, /Dosyalar bölümünden|Dosyalar bölümünde sil|dosya yöneticisiyle|dosya yöneticisi veya SFTP/i, `${key}: ${value}`);
    if (/dosya yöneticisi/i.test(value)) assert.match(value, /ulaşama/, `${key} names the File manager without saying it cannot reach the folder`);
  }
  // The upload steps name SFTP (or SSH), the folder beside public_html and where the login is.
  for (const key of ['runtime.upload.step1', 'runtime.upload.python.step1', 'runtime.state.entry_missing.next']) {
    assert.match(en[key], /SFTP \(or SSH\)/, key);
    assert.match(en[key], /public_html/, key);
    assert.match(en[key], /Files → FTP, SFTP and SSH/, key);
    assert.match(tr[key], /SFTP \(ya da SSH\)/, key);
    assert.match(tr[key], /public_html/, key);
    assert.match(tr[key], /Dosyalar → FTP, SFTP ve SSH/, key);
  }
  // The warning, and the mode the entry check expects (owner execute, no
  // write for others: internal/siteruntime/entry.go).
  assert.match(en['runtime.upload.notPublic'], /never put a program’s files in public_html/i);
  assert.match(tr['runtime.upload.notPublic'], /asla public_html/);
  const entryGo = read('../../internal/siteruntime/entry.go');
  assert.match(entryGo, /case f\.Mode&0o100 == 0:/);
  assert.match(entryGo, /case f\.Mode&0o002 != 0:/);
  for (const words of [en['runtime.upload.step2'], tr['runtime.upload.step2']]) assert.match(words, /755 (or|ya da) 750/);
});

test('the document says the same: SFTP into /<domain>/app/bin, never the File manager', () => {
  const doc = read('../../docs/RUNTIME-APPS.md');
  const docTR = read('../../docs/RUNTIME-APPS.tr.md');
  assert.doesNotMatch(doc, /with the (panel's )?file manager|the file manager or (an )?SFTP/i);
  assert.doesNotMatch(docTR, /dosya yöneticisiyle ya da SFTP|dosya yöneticisi veya SFTP|dosya yöneticisi ya da SFTP/i);
  assert.match(doc, /`\/<domain>\/app\/bin`/);
  assert.match(docTR, /`\/<alan adı>\/app\/bin`/);
  assert.match(doc, /--jitless/);
  assert.match(docTR, /--jitless/);
  assert.match(doc, /Advanced → Scheduled\s+tasks/);
  assert.match(docTR, /Gelişmiş → Zamanlanmış\s+görevler/);
  // The SFTP start folder is the server's own answer (the Agent's state, 13 Dec
  // 2026): the screen reads it from the access answer and never builds it.
  const screen = read('../src/components/DomainRuntimeApps.tsx');
  assert.match(screen, /readRemote\(`\/api\/v1\/domains\/\$\{domainId\}\/access`, decodeStartFolder\)/);
  assert.doesNotMatch(screen, /`\/\$\{(upload\.)?domainId\}\/\$\{dir\}`/);
});

test('the runtimes that compile while they run, and setting a database up, are said in both languages', () => {
  // Only the uploaded program kind has the setting among the kinds a site
  // runs (sitesandbox/directives.go); the database tool's own kind, which is
  // not a site, has it too (docs/DBMANAGER-JOIN-DESIGN.md §D.2).
  const directives = read('../../internal/sitesandbox/directives.go');
  assert.match(directives, /if p\.Kind == KindProgram \{[\s\S]{0,700}"MemoryDenyWriteExecute=yes"/);
  assert.match(directives, /if p\.Kind == KindDBManager \{[\s\S]{0,400}"MemoryDenyWriteExecute=yes"/);
  assert.equal((directives.match(/MemoryDenyWriteExecute=yes/g) ?? []).length, 2, 'another kind got the setting: the Node.js site sentence would be wrong');
  // D-049: the program's own setting first, --jitless and a Node.js site second.
  const setting = en['runtime.upload.jit'].indexOf('“This program compiles code while it runs”');
  assert.ok(setting >= 0 && setting < en['runtime.upload.jit'].indexOf('--jitless'), en['runtime.upload.jit']);
  assert.match(en['runtime.upload.jit'], /Node\.js site \(Site → Site type\)/);
  const ayar = tr['runtime.upload.jit'].indexOf('“Bu program çalışırken kod derler”');
  assert.ok(ayar >= 0 && ayar < tr['runtime.upload.jit'].indexOf('--jitless'), tr['runtime.upload.jit']);
  assert.match(tr['runtime.upload.jit'], /Node\.js sitesi olarak çalıştırın \(Site → Site türü\)/);
  assert.match(en['runtime.upload.database'], /scheduled task \(Advanced → Scheduled tasks\)/);
  assert.match(en['runtime.upload.database'], /does not get the program’s Environment values/);
  assert.match(en['runtime.upload.database'], /Import in the Databases section/);
  assert.match(tr['runtime.upload.database'], /Gelişmiş → Zamanlanmış görevler/);
  assert.match(tr['runtime.upload.database'], /Ortam değişkenlerini \(gizli olanlar dahil\) almaz/);
  assert.match(tr['runtime.upload.database'], /Veritabanları bölümündeki İçe aktar/);
});

test('the BPF warning names what is not enforced, that the rest holds, who acts and the action', () => {
  // What the code leaves out without BPF (directives marked bpf: true): the
  // port-bind rule only. The address block needs the unified hierarchy alone
  // (cgroup: true, 10 Dec 2026), so the BPF warning no longer names it and the
  // cgroup v2 one does.
  const directives = read('../../internal/sitesandbox/directives.go');
  const gated = [...directives.matchAll(/\{line: "([A-Za-z]+)=[^}]*bpf: true\}/g)].map((m) => m[1]);
  assert.deepEqual([...new Set(gated)].sort(), ['SocketBindAllow', 'SocketBindDeny']);
  assert.match(directives, /\{line: AddressBlockLine\(\), cgroup: true\}/);
  // 6 Dec 2026: the first sentence (what an acceptance box says) names the
  // rule; the rest stands where the whole warning is shown once.
  const first = enAdmin['svcapps.sandbox.gap.bpf_missing'];
  const firstTR = trAdmin['svcapps.sandbox.gap.bpf_missing'];
  assert.match(first, /one rule is not enforced: the rule that lets a program listen only on its own inside port\.$/);
  assert.match(firstTR, /bir kural uygulanmıyor: bir programın yalnız kendi iç portunda dinlemesini sağlayan kural\.$/);
  const words = first + ' ' + enAdmin['svcapps.sandbox.gapMore.bpf_missing'];
  const wordsTR = firstTR + ' ' + trAdmin['svcapps.sandbox.gapMore.bpf_missing'];
  assert.match(words, /listen only on its own inside port/);
  assert.doesNotMatch(words, /metadata/);
  assert.match(enAdmin['svcapps.sandbox.gap.cgroup_v2_missing'], /metadata address/);
  assert.match(trAdmin['svcapps.sandbox.gap.cgroup_v2_missing'], /üst veri adresinin/);
  assert.match(words, /Apart from what is listed here, the sandbox is in force/);
  assert.match(words, /Who acts: the server’s administrator/);
  assert.match(words, /accepts this gap under Store → Catalog management/);
  assert.match(wordsTR, /yalnız kendi iç portunda dinlemesini/);
  assert.doesNotMatch(wordsTR, /üst veri/);
  assert.match(wordsTR, /korumalı alan yürürlüktedir/);
  assert.match(wordsTR, /Kim yapar: sunucunun yöneticisi/);
  assert.match(wordsTR, /Mağaza → Katalog yönetimi bölümünde kabul/);
});

test('the file manager names its top level and the upload limit is the binding one', () => {
  // The Agent takes at most 10 MiB of file; the Panel's body cap (16 MiB of
  // JSON with the file in base64) is larger, so the Agent's limit binds.
  const agent = read('../../cmd/agent/site_files_secure_linux.go');
  const panel = read('../../cmd/panel/domain_files_handlers.go');
  assert.match(agent, /const maxSiteFileBytes = 10 << 20/);
  assert.match(panel, /http\.MaxBytesReader\(w, r\.Body, 16<<20\)/);
  assert.match(enSites['files.uploadLimit'], /one file at a time, up to 10 MB/);
  assert.match(trSites['files.uploadLimit'], /tek dosya alır, en çok 10 MB/);
  assert.match(enSites['files.rootNote'], /^public_html is the site’s public folder\. The site’s other folders \(for example a program’s app\) are reached over SFTP\.$/);
  assert.match(trSites['files.rootNote'], /^public_html sitenin herkese açık klasörüdür\./);
  const source = read('../src/components/DomainFileManager.tsx');
  assert.doesNotMatch(source, />~</, 'the top level is shown as "~"');
});

// ---- mounted ----------------------------------------------------------------

const icons = new Set(['AlertTriangle', 'Folder', 'File', 'ChevronRight', 'ChevronUp', 'RefreshCw', 'Trash2', 'Edit', 'Download', 'Upload', 'X',
  'FolderPlus', 'FilePlus', 'Check', 'Save', 'Info']);
for (const match of read('../src/components/DomainRuntimeApps.tsx').matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
  for (const item of match[1].split(',')) if (item.trim()) icons.add(item.trim());
}
const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const i18n = { t: (key, vars) => (vars ? key + JSON.stringify(vars) : key), locale: 'en' };
  export const useI18n = () => i18n;
  export const useNavigate = () => () => true;
  export const AdminInstallLink = (props) => props.fallback ?? null;
  export const showToast = () => {};
  export const RuntimeAppRisk = () => null;
  export const formatDateTime = (value) => String(value);
  let n = 0;
  export const newOperationID = () => 'op-test-' + String(++n).padStart(4, '0');
`);
const shared = sharedLayer(stub);
const { DomainRuntimeApps } = await import(shared.compile('components/DomainRuntimeApps.tsx', { '/lib/runtimeApps': shared.compile('lib/runtimeApps.ts') }));
const { DomainFileManager } = await import(shared.compile('components/DomainFileManager.tsx'));

const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: ['mail_apis'] };
const limits = { memory_mb: 512, cpu_percent: 100, tasks_max: 256 };
const programKind = { kind: 'program', implemented: true, offering_id: 'runtime:program', offered: true, permission_granted: true, held: false, risk, limits, accepted_level: 'full', accepted_gaps: [] };
const view = (extra = {}) => ({
  domain: 'example.com', suspended: false, has_site: true, project_type: 'runtime_app', certificate: true, disk_full: false,
  sandbox: { known: true, level: 'full', gaps: [] }, kinds: [programKind], app: null, operation: null, port_range: [30000, 34999], ...extra,
});
const program = (extra = {}) => ({
  id: 7, kind: 'program', entry: 'server', args: [], health_path: '/', port: 30001, state: 'failed', deployed: false,
  url: 'https://example.com/', folder: '/var/www/celikpanel/subscriptions/3/sites/41/app', upload_dir: 'app/bin', unit: 'celikrt-7.service',
  env: [], status: null, states: [], created_at: '2026-12-05 10:00:00', ...extra,
});

let tree;
const originalFetch = globalThis.fetch;
const settle = () => new Promise((resolve) => setTimeout(resolve, 15));
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
async function mount(element, answer) {
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = async (input) => new Response(JSON.stringify(answer(String(input))), { status: 200, headers: { 'Content-Type': 'application/json' } });
  await act(async () => { tree = Renderer.create(element); });
  await act(async () => { await settle(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
}
// The access answer names the start folder (13 Dec 2026: the site under its
// domain's name, docs/FILE-ACCESS-VIEW.md); every other address answers as before.
const withStart = (start, answer) => (url) => (url.includes('/access') ? { connection: { start_dir: start } } : answer(url));

test('mounted: the SFTP folder follows the start folder the access answer names, and is relative until it is known', async () => {
  // A site still in the numbered folder (an account the move kept).
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' }), withStart('/41', () => view()));
  try {
    assert.equal(byData('data-runtime-sftp-folder')[0].props['data-runtime-sftp-folder'], '/41/app/bin');
  } finally { await unmount(); }
  // No answer: the folder is named relative to the site's folder, never guessed.
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' }), () => view());
  try {
    assert.equal(byData('data-runtime-sftp-folder')[0].props['data-runtime-sftp-folder'], 'app/bin');
  } finally { await unmount(); }
});

test('mounted: the create form shows the SFTP folder with Copy, opens the SFTP login part, warns about public_html and says JIT and database', async () => {
  const went = [];
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com', goTo: (place) => went.push(place) }), withStart('/example.com', () => view()));
  try {
    const folder = byData('data-runtime-sftp-folder');
    assert.equal(folder.length, 1);
    assert.equal(folder[0].props['data-runtime-sftp-folder'], '/example.com/app/bin');
    assert.ok(text().includes('/example.com/app/bin') && text().includes('runtime.upload.sftpFolder') && text().includes('common.copy'), text());
    assert.ok(!text().includes('/41/'), 'the site’s number was shown');
    await act(async () => { byData('data-runtime-open-access')[0].props.onClick(); await settle(); });
    assert.deepEqual(went, [{ section: 'files', part: 'access' }]);
    for (const name of ['data-runtime-not-public', 'data-runtime-jit', 'data-runtime-database']) assert.equal(byData(name).length, 1, name);
    assert.equal(byData('data-runtime-jit-failure').length, 0, 'no failure, no failure note');
  } finally { await unmount(); }
});

test('mounted: a Python app shows its own folder and no JIT sentence; without goTo the words stay and no link is drawn', async () => {
  const python = { ...programKind, kind: 'python', offering_id: 'runtime:python', python: { ready: true, minor: '3.12', max_workers: 4 } };
  const app = program({ kind: 'python', upload_dir: 'app/src', python: { server: 'asgi', callable: 'main:app', workers: 2 } });
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' }), withStart('/example.com', () => view({ kinds: [python], app })));
  try {
    assert.equal(byData('data-runtime-sftp-folder')[0].props['data-runtime-sftp-folder'], '/example.com/app/src');
    assert.equal(byData('data-runtime-jit').length, 0, 'a Python app was told about the program protection');
    assert.equal(byData('data-runtime-open-access').length, 0);
    assert.equal(byData('data-runtime-database').length, 1);
  } finally { await unmount(); }
});

test('mounted: a start failure of an uploaded program names the runtimes that compile while they run', async () => {
  const operation = { id: 'op1', kind: 'deploy', state: 'failed', step: 'proof', class: 'verified_failure', reason: 'start_failed', message: 'the program stopped while starting' };
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' }), () => view({ app: program({ deployed: true }), operation }));
  try {
    assert.equal(byData('data-runtime-jit-failure').length, 1, 'the start failure does not name them');
  } finally { await unmount(); }
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' }), () => view({ app: program({ deployed: true, states: ['restart_loop'] }) }));
  try {
    assert.equal(byData('data-runtime-jit-failure').length, 1, 'the restart loop does not name them');
    assert.ok(text().includes('runtime.state.restart_loop'));
  } finally { await unmount(); }
  // A failed operation whose reason is also the current state says it once.
  const loop = { id: 'op2', kind: 'deploy', state: 'failed', step: 'proof', class: 'verified_failure', reason: 'restart_loop', message: 'again and again' };
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' }), () => view({ app: program({ deployed: true, states: ['restart_loop'] }), operation: loop }));
  try {
    assert.equal(byData('data-runtime-jit-failure').length, 1, 'the same sentence was said twice');
  } finally { await unmount(); }
  // Another failure does not.
  await mount(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' }), () => view({ app: program({ deployed: true, states: ['oom'] }) }));
  try {
    assert.equal(byData('data-runtime-jit-failure').length, 0);
  } finally { await unmount(); }
});

test('mounted: the file manager names public_html at the top and says the upload limit before an upload', async () => {
  await mount(React.createElement(DomainFileManager, { domainId: 1, domainName: 'site.example' }), () => ({ files: [] }));
  try {
    const root = byData('data-files-root');
    assert.equal(root.length, 1);
    assert.deepEqual(root[0].children, ['public_html']);
    const note = text();
    assert.ok(note.includes('files.rootNote') && note.includes('files.uploadLimit'), note);
  } finally { await unmount(); }
  await mount(React.createElement(DomainFileManager, { domainId: 1, domainName: 'site.example', readOnly: true }), () => ({ files: [] }));
  try {
    assert.ok(text().includes('files.rootNote') && !text().includes('files.uploadLimit'), 'a view-only person was told about uploading');
  } finally { await unmount(); }
});
