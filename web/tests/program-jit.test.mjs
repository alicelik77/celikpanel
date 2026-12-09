import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enRuntimeAppsScreens as en } from '../src/i18n/screens/runtimeApps/en.ts';
import { trRuntimeAppsScreens as tr } from '../src/i18n/screens/runtimeApps/tr.ts';
import { enReachWordsScreens as enReach } from '../src/i18n/screens/reachWords/en.ts';
import { trReachWordsScreens as trReach } from '../src/i18n/screens/reachWords/tr.ts';
import { enRightsScreens as enRights } from '../src/i18n/screens/rights/en.ts';
import { trRightsScreens as trRights } from '../src/i18n/screens/rights/tr.ts';
import { enTransfersScreens as enTransfers } from '../src/i18n/screens/transfers/en.ts';
import { trTransfersScreens as trTransfers } from '../src/i18n/screens/transfers/tr.ts';

// An uploaded program that compiles code while it runs (D-049, the owner's
// decision of 5 Dec 2026: "Node gibi ortamlar betada olmalı"). One box per
// program in its Settings, program kind only and only where the right is
// granted (or already on, so it can be cleared); the card says its state and,
// while the running unit differs, that it applies at the next Deploy; the
// start-failure note offers the one action or names who opens the right, and
// is absent with the setting on.
//
// Çalışırken kod derleyen yüklenmiş program: program başına tek kutu, kartta
// durumu, başlama hatasının yanında tek eylem.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

const NEW_KEYS = [
  'runtime.jit.label', 'runtime.jit.hint', 'runtime.jit.clearing', 'runtime.jit.notGranted', 'runtime.jit.summary',
  'runtime.jit.on', 'runtime.jit.off', 'runtime.jit.pending', 'runtime.jit.cause', 'runtime.jit.turnOn', 'runtime.jit.askGrantor',
  'runtime.risk.jit_memory', 'err.RUNTIME_APP.jit_not_granted', 'err.RUNTIME_APP.jit_kind',
  // Fix round 1.
  'runtime.upload.jitAsk', 'runtime.jit.turnOnHint', 'runtime.jit.owner', 'runtime.jit.ownerCause', 'err.RUNTIME_APP.jit_create_not_granted',
];

test('every new sentence exists in English and Turkish, plain, without the directive’s name', () => {
  for (const key of NEW_KEYS) {
    assert.ok(en[key], `en ${key}`);
    assert.ok(tr[key], `tr ${key}`);
    for (const words of [en[key], tr[key]]) assert.doesNotMatch(words, /MemoryDenyWriteExecute|W\^X|mprotect/, key);
  }
  for (const words of [en['runtime.upload.jit'], tr['runtime.upload.jit']]) assert.doesNotMatch(words, /MemoryDenyWriteExecute/);
  // What the setting gives up, for the customer (the planner's words).
  assert.match(en['runtime.jit.hint'], /The program may then create memory that is both writable and executable, which the protection otherwise forbids\. Everything else of the protection stays\./);
  assert.match(en['runtime.jit.hint'], /applies when you press Deploy/);
  assert.match(tr['runtime.jit.hint'], /Korumanın geri kalanı olduğu gibi kalır\./);
  assert.match(tr['runtime.jit.hint'], /Yayına al’a bastığınızda uygulanır/);
  assert.match(en['runtime.jit.label'], /^This program compiles code while it runs \(Node\.js, Java and similar\)$/);
  assert.match(tr['runtime.jit.label'], /^Bu program çalışırken kod derler \(Node\.js, Java ve benzerleri\)$/);
  // The grantor is named where the right is closed, and what runs keeps running.
  for (const key of ['runtime.jit.notGranted', 'runtime.jit.askGrantor', 'err.RUNTIME_APP.jit_not_granted']) {
    assert.match(en[key], /\{grantor\}/, key);
    assert.match(tr[key], /\{grantor\}/, key);
  }
  assert.match(en['err.RUNTIME_APP.jit_not_granted'], /A program that is running keeps running\./);
  assert.match(tr['err.RUNTIME_APP.jit_not_granted'], /Çalışan bir program çalışmaya devam eder\./);
});

test('fix round 2: each step has its own true words, and the rights editor says where the permission counts', () => {
  for (const key of ['err.RUNTIME_APP.jit_settings_not_granted', 'err.RUNTIME_APP.settings_changed', 'runtime.reason.jit_not_granted', 'runtime.jit.ownerOff']) {
    assert.ok(en[key], `en ${key}`);
    assert.ok(tr[key], `tr ${key}`);
    for (const words of [en[key], tr[key]]) assert.doesNotMatch(words, /MemoryDenyWriteExecute|W\^X|mprotect/, key);
  }
  // True for every state: never "the program keeps running as it is meanwhile".
  for (const key of ['runtime.jit.notGranted', 'err.RUNTIME_APP.jit_not_granted', 'runtime.reason.jit_not_granted']) {
    assert.match(en[key], /A program that is running keeps running\.$/, key);
    assert.match(tr[key], /Çalışan bir program çalışmaya devam eder\.$/, key);
    assert.doesNotMatch(en[key], /as it is meanwhile/, key);
    assert.doesNotMatch(tr[key], /bu arada olduğu gibi/, key);
  }
  // Turning the box on in Settings without the right: nothing was changed, the
  // subscription does not include it, who includes it, the rest can be saved;
  // not the Deploy's next action.
  assert.equal(en['err.RUNTIME_APP.jit_settings_not_granted'], 'Nothing was changed: this subscription does not include “Uploaded programs that compile code while they run”. Ask {grantor} to include it. The other settings can be saved with the box left as it was.');
  assert.match(tr['err.RUNTIME_APP.jit_settings_not_granted'], /^Hiçbir şey değişmedi: bu abonelikte .* \{grantor\} .* Diğer ayarlar, kutu olduğu gibi bırakılarak kaydedilebilir\.$/);
  for (const words of [en['err.RUNTIME_APP.jit_settings_not_granted'], tr['err.RUNTIME_APP.jit_settings_not_granted']]) assert.doesNotMatch(words, /deploy|yayına al/i);
  // The operation's own refusal names who opens the right.
  for (const words of [en['runtime.reason.jit_not_granted'], tr['runtime.reason.jit_not_granted']]) assert.match(words, /\{grantor\}/);
  // The owner's own setting turned the restriction off: who acts, and what a Deploy with the setting off does.
  assert.match(en['runtime.jit.ownerOff'], /turned the restriction off for this program with their own setting/);
  assert.match(en['runtime.jit.ownerOff'], /While this setting is off, Deploy stops the program at its protection check/);
  assert.doesNotMatch(en['runtime.jit.ownerOff'], /Applies at the next Deploy/);
  assert.match(tr['runtime.jit.ownerOff'], /koruma denetiminde durdurur/);
  // The rights editor's one hint line (no "depends on" in the editor).
  assert.equal(enRights['rights.permHint.program_jit'], 'Counts only where uploaded programs are included.');
  assert.equal(trRights['rights.permHint.program_jit'], 'Yalnız yüklenen programların dahil olduğu yerde geçerlidir.');
  assert.match(read('../src/components/RightsSetEditor.tsx'), /id === 'program_jit' && <span [^>]*data-rights-permission-hint=\{id\}>\{t\('rights\.permHint\.program_jit'\)\}/);
  const lib = read('../src/lib/runtimeApps.ts');
  assert.match(lib, /'jit_settings_not_granted',/);
  assert.match(lib, /'settings_changed',/);
  assert.match(read('../src/lib/apiError.ts'), /e\.reason === 'jit_settings_not_granted'/);
  // The server's own: the settings step's reason, the conditional write and the operation's gate.
  const panel = read('../../cmd/panel/runtime_apps_jit.go');
  assert.match(panel, /reason = "jit_settings_not_granted"/);
  assert.match(panel, /func \(p \*Panel\) runtimeDeployJITGate\(/);
  assert.match(read('../../cmd/panel/runtime_apps_handlers.go'), /WHERE id = \? AND \(kind <> 'program' OR jit = \?\)\s+AND NOT EXISTS \(SELECT 1 FROM runtime_app_operations o WHERE o\.app_id = runtime_apps\.id AND o\.state = 'running'\)/);
});

test('fix round 3: no "press Refresh", and the owner\'s own setting in three plain sentences', () => {
  // settings_changed: nothing was saved, the settings changed meanwhile, the
  // current ones are shown now in place of the unsaved input; make the change
  // again and save. Never "Refresh".
  assert.equal(en['err.RUNTIME_APP.settings_changed'], 'Nothing was saved: this program’s settings were changed meanwhile (for example in another window). The current settings are shown now, in place of your unsaved changes. Make your change again and save.');
  assert.equal(tr['err.RUNTIME_APP.settings_changed'], 'Hiçbir şey kaydedilmedi: bu programın ayarları bu arada değişti (örneğin başka bir pencerede). Kaydedilmemiş değişikliklerinizin yerine şimdi geçerli ayarlar gösteriliyor. Değişikliğinizi yeniden yapıp kaydedin.');
  assert.doesNotMatch(en['err.RUNTIME_APP.settings_changed'], /Refresh/);
  assert.doesNotMatch(tr['err.RUNTIME_APP.settings_changed'], /Yenile/);
  const handlers = read('../../cmd/panel/runtime_apps_handlers.go');
  assert.match(handlers, /"settings_changed",\s+"Nothing was saved: this program's settings were changed meanwhile \(for example in another window\)\. The current settings are shown now, in place of your unsaved changes\. Make your change again and save\."/);
  // The owner's own setting turned the restriction off: what is so, what
  // follows, what to do; no parenthesis about memory. Turning this setting on
  // is offered only where the right is granted; otherwise the grantor is named.
  for (const key of ['runtime.jit.ownerOff', 'runtime.jit.ownerOffTurnOn', 'runtime.jit.ownerOffAsk']) {
    assert.ok(en[key] && tr[key], key);
    for (const words of [en[key], tr[key]]) assert.doesNotMatch(words, /\(|MemoryDenyWriteExecute|memory|bellek/, key);
  }
  assert.equal(en['runtime.jit.ownerOff'], 'This server’s owner has turned the restriction off for this program with their own setting. While this setting is off, Deploy stops the program at its protection check and does not open it.');
  assert.equal(tr['runtime.jit.ownerOff'], 'Bu sunucunun sahibi kendi ayarıyla bu program için kısıtı kapattı. Bu ayar kapalıyken Yayına al programı koruma denetiminde durdurur ve açmaz.');
  assert.equal(en['runtime.jit.ownerOffTurnOn'], 'Turn this setting on, or ask the server’s administrator to remove theirs.');
  assert.equal(tr['runtime.jit.ownerOffTurnOn'], 'Bu ayarı açın ya da sunucunun yöneticisinden kendi ayarını kaldırmasını isteyin.');
  assert.match(en['runtime.jit.ownerOffAsk'], /^Ask the server’s administrator to remove theirs, or ask \{grantor\} to include /);
  assert.match(tr['runtime.jit.ownerOffAsk'], /^Sunucunun yöneticisinden kendi ayarını kaldırmasını isteyin ya da .* \{grantor\} isteyin\.$/);
  for (const words of [en['runtime.jit.ownerOffAsk'], tr['runtime.jit.ownerOffAsk']]) assert.doesNotMatch(words, /Turn this setting on|ayarı açın/);
});

test('fix round 1: the words say what is true', () => {
  // The refusal at create: nothing was made, who includes it; no program to clear or keep running.
  for (const key of ['err.RUNTIME_APP.jit_create_not_granted', 'runtime.upload.jitAsk']) {
    assert.match(en[key], /\{grantor\}/, key);
    assert.match(tr[key], /\{grantor\}/, key);
  }
  assert.match(en['err.RUNTIME_APP.jit_create_not_granted'], /^Nothing was made: this subscription does not include “Uploaded programs that compile code while they run”\./);
  assert.match(tr['err.RUNTIME_APP.jit_create_not_granted'], /^Hiçbir şey oluşturulmadı: /);
  for (const words of [en['err.RUNTIME_APP.jit_create_not_granted'], tr['err.RUNTIME_APP.jit_create_not_granted']]) {
    assert.doesNotMatch(words, /keeps running|devam eder|deploy|yayına al/i);
  }
  // Without the right the help names the permission and who includes it, never the box.
  assert.doesNotMatch(en['runtime.upload.jitAsk'], /Settings|box/);
  assert.doesNotMatch(tr['runtime.upload.jitAsk'], /Ayarlar|kutu/);
  for (const words of [en['runtime.upload.jitAsk'], tr['runtime.upload.jitAsk']]) assert.match(words, /--jitless/);
  // The action says what it does; the hint says what follows.
  assert.equal(en['runtime.jit.turnOn'], 'Turn it on in Settings');
  assert.equal(tr['runtime.jit.turnOn'], 'Ayarlar’da aç');
  assert.match(en['runtime.jit.turnOnHint'], /nothing is saved yet\. Then press Save, and Deploy\./);
  assert.match(tr['runtime.jit.turnOnHint'], /henüz hiçbir şey kaydedilmez\. Sonra Kaydet’e, ardından Yayına al’a basın\./);
  // The owner's own setting: who acts, and that a deploy does not change it.
  assert.match(en['runtime.jit.owner'], /server’s administrator/);
  assert.match(tr['runtime.jit.owner'], /sunucunun yöneticisine/);
  // The administrator: what waits, what does not, and that a plan can leave the permission out.
  assert.match(en['runtime.admin.offerStale'], /save its settings/);
  assert.match(en['runtime.admin.offerStale'], /Start is not affected/);
  assert.match(tr['runtime.admin.offerStale'], /ayarlarını kaydedemez/);
  assert.match(tr['runtime.admin.offerStale'], /Başlat da etkilenmez/);
  assert.match(en['runtime.risk.jit_memory'], /A plan can leave out the permission/);
  assert.match(tr['runtime.risk.jit_memory'], /Bir plan .* iznini dışarıda bırakabilir\./);
  assert.match(read('../src/lib/runtimeApps.ts'), /'jit_not_granted', 'jit_kind', 'jit_create_not_granted',/);
  assert.match(read('../src/lib/apiError.ts'), /e\.reason === 'jit_not_granted' \|\| e\.reason === 'jit_create_not_granted'/);
  assert.match(read('../../cmd/panel/runtime_apps_jit.go'), /reason = "jit_create_not_granted"/);
});

test('the refusal reasons, the risk code and the rights list name the new permission', () => {
  const lib = read('../src/lib/runtimeApps.ts');
  assert.match(lib, /'jit_not_granted', 'jit_kind',/);
  assert.match(lib, /remains: \[[^\]]*'jit_memory'/);
  const rights = read('../src/lib/rights.ts');
  assert.match(rights, /'database_remote',\s*(?:\/\/[^\n]*\n\s*)*'program_jit',\s*\] as const;/);
  assert.match(rights, /program_jit: 'apps'/);
  assert.equal(enRights['rights.perm.program_jit'], 'Uploaded programs that compile code while they run');
  assert.equal(trRights['rights.perm.program_jit'], 'Çalışırken kod derleyen yüklenmiş programlar');
  assert.equal(enTransfers['transfer.permission.program_jit'], enRights['rights.perm.program_jit']);
  assert.equal(trTransfers['transfer.permission.program_jit'], trRights['rights.perm.program_jit']);
  // The server's own: the same id and name, the risk code, and migration 082 opening it for explicit sets.
  const panel = read('../../cmd/panel/runtime_apps_jit.go');
  assert.match(panel, /const rightProgramJIT = "program_jit"/);
  assert.match(panel, /rightPermissionNames\[rightProgramJIT\] = "Uploaded programs that compile code while they run"/);
  assert.match(read('../../internal/siteruntime/siteruntime.go'), /"customer_code", "jit_memory"\}/);
  const migration = read('../../internal/db/migrations/082_runtime_app_jit.sql');
  // Fix round 2: only into explicit sets that hold uploaded programs.
  assert.match(migration, /SELECT s\.id, 'permission:program_jit' FROM rights_sets s\s+WHERE s\.all_permissions = 0\s+AND EXISTS \(SELECT 1 FROM rights_set_items i WHERE i\.set_id = s\.id AND i\.item = 'permission:program_apps'\);/);
  // The Programs tab's refusal names its grantor in the reader's language.
  assert.match(read('../src/lib/apiError.ts'), /e\.code === 'RUNTIME_APP' && \(e\.reason === 'jit_not_granted'/);
});

// ---- mounted ----------------------------------------------------------------

const icons = new Set();
for (const match of read('../src/components/DomainRuntimeApps.tsx').matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
  for (const item of match[1].split(',')) if (item.trim()) icons.add(item.trim());
}
for (const name of ['AlertTriangle', 'Check', 'Info', 'X', 'Save', 'RotateCcw', 'Copy']) icons.add(name);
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

const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: ['jit_memory'] };
const limits = { memory_mb: 512, cpu_percent: 100, tasks_max: 256 };
const programKind = (extra = {}) => ({
  kind: 'program', implemented: true, offering_id: 'runtime:program', offered: true, permission_granted: true, held: false, risk, limits,
  accepted_level: 'full', accepted_gaps: [], jit_granted: true, ...extra,
});
const view = (extra = {}) => ({
  domain: 'example.com', suspended: false, has_site: true, project_type: 'runtime_app', certificate: true, disk_full: false,
  sandbox: { known: true, level: 'full', gaps: [] }, kinds: [programKind()], app: null, operation: null, port_range: [30000, 34999], ...extra,
});
const program = (extra = {}) => ({
  id: 7, kind: 'program', entry: 'server', args: [], health_path: '/', port: 30001, state: 'running', deployed: true,
  url: 'https://example.com/', folder: '/var/www/celikpanel/subscriptions/3/sites/41/app', upload_dir: 'app/bin', unit: 'celikrt-7.service',
  env: [], status: null, states: [], created_at: '2026-12-05 10:00:00', jit: false, ...extra,
});

let tree;
const originalFetch = globalThis.fetch;
const settle = () => new Promise((resolve) => setTimeout(resolve, 15));
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
const sent = [];
async function mount(answer) {
  sent.length = 0;
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = async (input, init) => {
    if (init?.method && init.method !== 'GET') sent.push({ url: String(input), method: init.method, body: JSON.parse(init.body ?? 'null') });
    // An answer may carry its own status ({ status, body }); otherwise it is a 200 body.
    const reply = answer(String(input), init?.method ?? 'GET');
    const wrapped = !!reply && typeof reply.status === 'number' && 'body' in reply;
    return new Response(JSON.stringify(wrapped ? reply.body : reply), { status: wrapped ? reply.status : 200, headers: { 'Content-Type': 'application/json' } });
  };
  await act(async () => { tree = Renderer.create(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com' })); });
  await act(async () => { await settle(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
}
const press = async (node) => act(async () => { node.props.onClick(); await settle(); });
const textOf = (node) => (typeof node === 'string' ? node : (node.children ?? []).map(textOf).join(''));
const buttonNamed = (key) => tree.root.findAll((node) => node.type === 'button' && textOf(node).includes(key))[0];
const pressSave = async () => {
  const save = tree.root.findAll((node) => node.type === 'button' && node.props['data-save'] !== undefined)[0];
  assert.ok(save && !save.props.disabled, 'Save is not offered');
  await act(async () => { save.props.onClick({ preventDefault() {} }); await settle(); });
};

test('mounted: the box is offered only for an uploaded program and only with the right, off by default', async () => {
  assert.match(read('../src/components/DomainRuntimeApps.tsx'), /kind: 'program', entry: form\.entry\.trim\(\), args: argsFromText\(form\.argsText\), health_path: form\.health\.trim\(\) \|\| '\/', \.\.\.\(jitShown \? \{ jit: form\.jit \} : \{\}\) \}/,
    'the program\'s create and settings requests do not carry the box where it is shown');
  await mount(() => view());
  try {
    assert.equal(byData('data-runtime-jit-setting').length, 1, 'the box is missing where the right is granted');
    const box = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox')[0];
    assert.equal(box.props.checked, false, 'the box is on by default');
    assert.ok(text().includes('runtime.jit.label') && text().includes('runtime.jit.hint'));
  } finally { await unmount(); }
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'subscription', jit_grantor: 'the administrator' })] }));
  try {
    assert.equal(byData('data-runtime-jit-setting').length, 0, 'the box was offered without the right');
  } finally { await unmount(); }
  const python = programKind({ kind: 'python', offering_id: 'component:python:3.13', python: { ready: true, minor: '3.13', max_workers: 4, source_builds: false } });
  await mount(() => view({ kinds: [python] }));
  try {
    assert.equal(byData('data-runtime-jit-setting').length, 0, 'a Python app was offered the box');
  } finally { await unmount(); }
});

test('mounted: the card says the state and "Applies at the next Deploy" while the running unit differs', async () => {
  await mount(() => view({ app: program({ jit: true, jit_applied: 'no' }) }));
  try {
    assert.equal(byData('data-runtime-jit-summary')[0].props['data-runtime-jit-summary'], 'on');
    assert.equal(byData('data-runtime-jit-pending').length, 1);
    assert.ok(text().includes('runtime.jit.pending'));
  } finally { await unmount(); }
  await mount(() => view({ app: program({ jit: true, jit_applied: 'yes' }) }));
  try {
    assert.equal(byData('data-runtime-jit-pending').length, 0, 'applied, yet said to wait for a deploy');
  } finally { await unmount(); }
  await mount(() => view({ app: program({ jit: false }) }));
  try {
    assert.equal(byData('data-runtime-jit-summary')[0].props['data-runtime-jit-summary'], 'off');
  } finally { await unmount(); }
});

test('mounted: clearing the box on a deployed program warns before Save; a closed right keeps the box to clear it', async () => {
  await mount(() => view({ app: program({ jit: true }) }));
  try {
    await press(buttonNamed('runtime.settings.edit'));
    assert.equal(byData('data-runtime-jit-setting').length, 1, 'Settings has no box');
    assert.equal(byData('data-runtime-jit-clearing').length, 0, 'warned before anything changed');
    const box = byData('data-runtime-jit-setting')[0].findAll((node) => node.type === 'input')[0];
    await act(async () => { box.props.onChange({ target: { checked: false } }); await settle(); });
    assert.equal(byData('data-runtime-jit-clearing').length, 1, 'clearing the box was not warned about');
    assert.equal(sent.length, 0, 'clearing the box sent something before Save');
    await pressSave();
    assert.equal(sent.length, 1, 'Save sent nothing');
    assert.equal(sent[0].body.jit, false, 'Save did not carry the cleared box');
  } finally { await unmount(); }
  // A program kind without the right and a program whose box is off: the box
  // is not shown, and Save leaves the record as it is (no "jit" sent).
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'plan', jit_grantor: 'the administrator' })], app: program({ jit: false }) }));
  try {
    await press(buttonNamed('runtime.settings.edit'));
    const health = tree.root.findAll((node) => node.type === 'input' && node.props.id === 'runtime-edit-health')[0];
    await act(async () => { health.props.onChange({ target: { value: '/ready' } }); await settle(); });
    await pressSave();
    assert.equal(sent.length, 1, 'Save sent nothing');
    assert.equal('jit' in sent[0].body, false, 'a hidden box was sent');
  } finally { await unmount(); }
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'subscription', jit_grantor: 'the administrator' })], app: program({ jit: true }) }));
  try {
    await press(buttonNamed('runtime.settings.edit'));
    assert.equal(byData('data-runtime-jit-setting').length, 1, 'the box to clear is gone with the right');
    assert.equal(byData('data-runtime-jit-not-granted').length, 1, 'the grantor is not named');
    const box = byData('data-runtime-jit-setting')[0].findAll((node) => node.type === 'input')[0];
    assert.equal(box.props.disabled, false, 'the box cannot be cleared');
  } finally { await unmount(); }
});

test('mounted: a start failure offers the one action with the right, names the grantor without it, and says nothing with the setting on', async () => {
  const failed = { id: 'op1', kind: 'deploy', state: 'failed', step: 'proof', class: 'verified_failure', reason: 'start_failed', message: 'the program stopped while starting' };
  await mount(() => view({ app: program({ state: 'failed' }), operation: failed }));
  try {
    assert.equal(byData('data-runtime-jit-failure').length, 1);
    const action = byData('data-runtime-jit-turn-on');
    assert.equal(action.length, 1, 'no action beside the failure');
    assert.equal(byData('data-runtime-jit-grantor').length, 0);
    assert.equal(byData('data-runtime-jit-setting').length, 0, 'Settings open before the press');
    assert.ok(text().includes('runtime.jit.turnOn') && byData('data-runtime-jit-turn-on-hint').length === 1, 'the action or what follows it is not said');
    await press(action[0]);
    assert.equal(byData('data-runtime-jit-setting').length, 1, 'the action did not open Settings with the box');
    // The box is ticked as an unsaved change: marked as changed, Save lit; nothing was sent.
    const box = byData('data-runtime-jit-setting')[0].findAll((node) => node.type === 'input')[0];
    assert.equal(box.props.checked, true, 'the action did not tick the box');
    const save = tree.root.findAll((node) => node.type === 'button' && node.props['data-save'] !== undefined)[0];
    assert.ok(save && !save.props.disabled, 'Save is not lit after the action');
    assert.equal(sent.length, 0, 'the action changed something by itself');
    await pressSave();
    assert.equal(sent.length, 1, 'Save sent nothing');
    assert.equal(sent[0].body.jit, true, 'Save did not carry the ticked box');
    assert.ok(!sent.some((s) => s.url.endsWith('/deploy')), 'the action deployed by itself');
    // Save closed Settings; opened again by hand it starts from the saved
    // values (this fake server still answers "off"), not ticked again.
    assert.equal(byData('data-runtime-jit-setting').length, 0, 'Save did not close Settings');
    await press(buttonNamed('runtime.settings.edit'));
    const again = byData('data-runtime-jit-setting')[0].findAll((node) => node.type === 'input')[0];
    assert.equal(again.props.checked, false, 'Settings opened by hand ticked the box again');
  } finally { await unmount(); }
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'reseller', jit_grantor: 'your provider (Acme)' })], app: program({ state: 'failed', states: ['restart_loop'] }) }));
  try {
    assert.equal(byData('data-runtime-jit-turn-on').length, 0, 'the action was offered without the right');
    assert.equal(byData('data-runtime-jit-grantor').length, 1);
    assert.ok(text().includes('rights.grantor.provider'), text());
  } finally { await unmount(); }
  await mount(() => view({ app: program({ state: 'failed', jit: true, states: ['restart_loop'] }), operation: failed }));
  try {
    assert.equal(byData('data-runtime-jit-failure').length, 0, 'the note was shown with the setting on');
  } finally { await unmount(); }
});

test('mounted: the server owner\'s own restriction is said as such, never "Applies at the next Deploy", and the failure keeps its reason', async () => {
  const failed = { id: 'op1', kind: 'deploy', state: 'failed', step: 'proof', class: 'verified_failure', reason: 'start_failed', message: 'the program stopped while starting' };
  await mount(() => view({ app: program({ state: 'failed', jit: true, jit_applied: 'owner', states: ['restart_loop'] }), operation: failed }));
  try {
    assert.equal(byData('data-runtime-jit-summary')[0].props['data-runtime-jit-summary'], 'on');
    assert.equal(byData('data-runtime-jit-pending').length, 0, 'said to wait for a deploy that changes nothing');
    assert.equal(byData('data-runtime-jit-owner').length, 1, 'the owner\'s own setting is not named');
    assert.ok(byData('data-runtime-jit-owner-cause').length >= 1, 'the start failure hides its likely cause');
    assert.equal(byData('data-runtime-jit-turn-on').length, 0, 'an action that cannot help was offered');
  } finally { await unmount(); }
});

test('mounted: a Deploy that would stop a running program is warned about beside "Off · Applies at the next Deploy"', async () => {
  await mount(() => view({ app: program({ jit: false, jit_applied: 'no' }) }));
  try {
    assert.equal(byData('data-runtime-jit-pending').length, 1);
    assert.equal(byData('data-runtime-jit-stops').length, 1, 'no warning before the Deploy');
    assert.ok(text().includes('runtime.jit.clearing'));
    const action = byData('data-runtime-jit-turn-on');
    assert.equal(action.length, 1, 'no action beside the warning');
    await press(action[0]);
    const box = byData('data-runtime-jit-setting')[0].findAll((node) => node.type === 'input')[0];
    assert.equal(box.props.checked, true, 'the action did not tick the box');
    assert.equal(sent.length, 0, 'the action changed something by itself');
  } finally { await unmount(); }
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'subscription', jit_grantor: 'the administrator' })], app: program({ jit: false, jit_applied: 'no' }) }));
  try {
    assert.equal(byData('data-runtime-jit-stops').length, 1);
    assert.equal(byData('data-runtime-jit-turn-on').length, 0, 'the action was offered without the right');
    assert.ok(byData('data-runtime-jit-grantor').length >= 1, 'the grantor is not named');
  } finally { await unmount(); }
  for (const applied of ['yes', undefined]) {
    await mount(() => view({ app: program({ jit: false, jit_applied: applied }) }));
    try {
      assert.equal(byData('data-runtime-jit-stops').length, 0, `warned with applied=${applied}`);
    } finally { await unmount(); }
  }
});

test('mounted (fix round 2): the owner\'s own setting turning the restriction off is said as such, never "Applies at the next Deploy"', async () => {
  await mount(() => view({ app: program({ jit: false, jit_applied: 'owner_off' }) }));
  try {
    assert.equal(byData('data-runtime-jit-summary')[0].props['data-runtime-jit-summary'], 'off');
    assert.equal(byData('data-runtime-jit-pending').length, 0, 'said to apply at a deploy that would stop the program');
    assert.equal(byData('data-runtime-jit-stops').length, 0, 'the ordinary warning instead of the owner\'s setting');
    assert.equal(byData('data-runtime-jit-owner-off').length, 1, 'the owner\'s own setting is not named');
    assert.ok(text().includes('runtime.jit.ownerOff'));
    assert.equal(byData('data-runtime-jit-turn-on').length, 1, 'the person\'s own way out is not offered');
    // Fix round 3: with the right, "turn this setting on" is said; the grantor is not asked.
    assert.ok(text().includes('runtime.jit.ownerOffTurnOn') && !text().includes('runtime.jit.ownerOffAsk'), text());
  } finally { await unmount(); }
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'subscription', jit_grantor: 'the administrator' })], app: program({ jit: false, jit_applied: 'owner_off' }) }));
  try {
    assert.equal(byData('data-runtime-jit-owner-off').length, 1);
    assert.equal(byData('data-runtime-jit-turn-on').length, 0, 'the action was offered without the right');
    assert.ok(byData('data-runtime-jit-grantor').length >= 1, 'the grantor is not named');
    // Fix round 3: without the right, "turn this setting on" is not offered; the grantor is named in the owner's sentence.
    assert.ok(!text().includes('runtime.jit.ownerOffTurnOn'), 'turning the setting on was offered without the right');
    assert.ok(text().includes('runtime.jit.ownerOffAsk') && text().includes('rights.grantor.administrator'), text());
    assert.ok(!text().includes('runtime.jit.askGrantor'), 'the start failure\'s sentence stood in for the owner\'s');
  } finally { await unmount(); }
  // With the record on, the case does not arise ("yes": applied).
  await mount(() => view({ app: program({ jit: true, jit_applied: 'yes' }) }));
  try {
    assert.equal(byData('data-runtime-jit-owner-off').length, 0);
  } finally { await unmount(); }
});

test('mounted (fix round 3): a save refused because the settings changed meanwhile shows the current settings by itself', async () => {
  // The server's record changes under the open form (another window); the
  // save is refused settings_changed. The page reads the program again without
  // a press of Refresh, the form shows the current settings in place of the
  // unsaved input, and Save is not lit until the person changes something.
  let current = program({ args: ['--first'] });
  let reads = 0;
  await mount((url, method) => {
    if (method === 'PUT') {
      current = program({ args: ['--from-elsewhere'] });
      return { status: 409, body: { error: 'Nothing was saved', code: 'RUNTIME_APP', reason: 'settings_changed' } };
    }
    reads++;
    return view({ app: current });
  });
  try {
    await press(buttonNamed('runtime.settings.edit'));
    const args = () => tree.root.findAll((node) => node.type === 'textarea' && node.props.id === 'runtime-edit-args')[0];
    assert.equal(args().props.value, '--first');
    await act(async () => { args().props.onChange({ target: { value: '--mine' } }); await settle(); });
    const readsBefore = reads;
    await pressSave();
    assert.equal(sent.length, 1, 'Save sent nothing');
    assert.ok(reads > readsBefore, 'the page did not read the program again by itself');
    assert.equal(args().props.value, '--from-elsewhere', 'the form kept the unsaved input instead of the current settings');
    const save = tree.root.findAll((node) => node.type === 'button' && node.props['data-save'] !== undefined)[0];
    assert.ok(!save || save.props.disabled, 'Save is lit with nothing changed');
    assert.equal(byData('data-runtime-jit-setting').length, 1, 'Settings closed');
  } finally { await unmount(); }
});

test('mounted (fix round 2): a deploy refused by the operation\'s own gate names who opens the right', async () => {
  const refused = { id: 'op2', kind: 'deploy', state: 'failed', step: 'validate', class: 'prerequisite', reason: 'jit_not_granted', message: 'Nothing was changed' };
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'reseller', jit_grantor: 'your provider (Acme)' })], app: program({ state: 'failed', jit: true }), operation: refused }));
  try {
    assert.ok(text().includes('runtime.reason.jit_not_granted'), text());
    assert.ok(!text().includes('runtime.reason.other'), 'the refusal fell back to "no further reason"');
    assert.ok(text().includes('rights.grantor.provider'), 'the grantor is not named');
  } finally { await unmount(); }
});

test('round 4: "is not included" (never "no longer"), one claim with the server\'s; the read failure of the gate has its own words', () => {
  // F2: an administrator may turn the setting on for a plan that never included the permission.
  assert.equal(en['runtime.jit.notGranted'], '“Compiles code while it runs” is not included for this subscription, so Deploy is refused while this setting is on. Ask {grantor} to include it, or turn this setting off, save and deploy. A program that is running keeps running.');
  assert.equal(tr['runtime.jit.notGranted'], '“Çalışırken kod derler” bu abonelikte yok; bu yüzden bu ayar açıkken Yayına al reddedilir. Eklemesini {grantor} isteyin ya da bu ayarı kapatıp kaydedin ve yayına alın. Çalışan bir program çalışmaya devam eder.');
  for (const key of Object.keys(en).filter((k) => /jit/i.test(k))) assert.doesNotMatch(en[key], /no longer included|any more/, key);
  for (const key of Object.keys(tr).filter((k) => /jit/i.test(k))) assert.doesNotMatch(tr[key], /artık/, key);
  assert.match(read('../../cmd/panel/runtime_apps_jit.go'), /and that is not included for this subscription\. /);
  for (const doc of ['../../docs/RUNTIME-APPS.md', '../../docs/RUNTIME-APPS.tr.md']) assert.doesNotMatch(read(doc), /\(any more\)|\(artık\)/, doc);
  // F3: CelikPanel's own records could not be read by the operation's gate: its own reason, an unknown result,
  // never the words of a server that did not answer.
  const lib = read('../src/lib/runtimeApps.ts');
  assert.match(lib, /export const RUNTIME_OPERATION_REASONS = \[[^\]]*'jit_not_granted', 'gate_unread',\s*\] as const;/);
  assert.doesNotMatch(lib, /^\s+gate_unread: \{ class:/m, 'the reason borrowed a state\'s words');
  assert.equal(en['runtime.reason.gate_unread'], 'CelikPanel could not read its own records (who pressed Deploy, or this subscription’s permissions), so the deploy stopped before anything was changed. Press Deploy again. If it happens again, the server’s administrator looks in CelikPanel’s log for why its database could not be read. A program that is running keeps running.');
  assert.match(tr['runtime.reason.gate_unread'], /^CelikPanel kendi kayıtlarını .* okuyamadı; bu yüzden yayına alma hiçbir şey değişmeden durdu\. Yayına al’a yeniden basın\. .* Çalışan bir program çalışmaya devam eder\.$/);
  for (const words of [en['runtime.reason.gate_unread'], tr['runtime.reason.gate_unread']]) assert.doesNotMatch(words, /did not answer|agent|yanıt vermedi|Ajan/i);
  const panel = read('../../cmd/panel/runtime_apps_jit.go');
  assert.match(panel, /const runtimeJITGateUnread = "gate_unread"/);
  assert.doesNotMatch(panel, /return "agent_unreachable"/);
  assert.match(read('../../cmd/panel/runtime_apps_run.go'), /if reason == runtimeJITGateUnread \{\s+class = transport\.RuntimeAppUnknown\s+\}/);
});

test('mounted (round 4): the setting on and the right not granted: the card says Deploy is refused and who acts, whatever the loaded value', async () => {
  const closed = programKind({ jit_granted: false, jit_refused_by: 'reseller', jit_grantor: 'your provider (Acme)' });
  for (const applied of ['no', 'yes', 'owner', undefined]) {
    await mount(() => view({ kinds: [closed], app: program({ jit: true, jit_applied: applied }) }));
    try {
      assert.equal(byData('data-runtime-jit-pending').length, 0, `"Applies at the next Deploy" for a Deploy that is refused (applied=${applied})`);
      assert.equal(byData('data-runtime-jit-closed').length, 1, `the card does not say the Deploy is refused (applied=${applied})`);
      assert.ok(text().includes('runtime.jit.notGranted') && text().includes('rights.grantor.provider'), text());
    } finally { await unmount(); }
  }
  // Granted: the ordinary summary, no such line.
  await mount(() => view({ app: program({ jit: true, jit_applied: 'no' }) }));
  try {
    assert.equal(byData('data-runtime-jit-closed').length, 0);
    assert.equal(byData('data-runtime-jit-pending').length, 1);
  } finally { await unmount(); }
  // Off and not granted: nothing to refuse, no such line.
  await mount(() => view({ kinds: [closed], app: program({ jit: false }) }));
  try {
    assert.equal(byData('data-runtime-jit-closed').length, 0);
  } finally { await unmount(); }
  // No sentence says that a running program stops.
  for (const words of [en['runtime.jit.notGranted'], tr['runtime.jit.notGranted']]) assert.doesNotMatch(words, /stops|durur|durdurulur/);
});

test('mounted (round 4): the upload help keeps the setting\'s sentence while the program\'s record has it on', async () => {
  const closed = programKind({ jit_granted: false, jit_refused_by: 'reseller', jit_grantor: 'your provider (Acme)' });
  await mount(() => view({ kinds: [closed], app: program({ jit: true }) }));
  try {
    assert.equal(byData('data-runtime-jit-ask').length, 0, 'the help says such a program stops at start here, yet it runs with the setting on');
    assert.ok(text().includes('runtime.upload.jit'), text());
  } finally { await unmount(); }
  await mount(() => view({ kinds: [closed], app: program({ jit: false }) }));
  try {
    assert.equal(byData('data-runtime-jit-ask').length, 1, 'without the right and with the setting off the help names the permission');
  } finally { await unmount(); }
});

test('mounted (round 4): a gate that could not read CelikPanel\'s records is said with its own words', async () => {
  const unread = { id: 'op3', kind: 'deploy', state: 'failed', step: 'validate', class: 'unknown', reason: 'gate_unread', message: 'CelikPanel could not read the subscription’s permissions from its own records: no such table' };
  await mount(() => view({ app: program({ jit: true }), operation: unread }));
  try {
    assert.ok(text().includes('runtime.reason.gate_unread'), text());
    assert.ok(text().includes('runtime.op.failed.unknown'), 'not shown as an unknown result');
    assert.ok(!text().includes('runtime.state.agent_unreachable') && !text().includes('runtime.reason.other'), text());
  } finally { await unmount(); }
});

test('mounted: the upload help speaks of the box only where the right is granted', async () => {
  await mount(() => view());
  try {
    assert.ok(text().includes('runtime.upload.jit') && !text().includes('runtime.upload.jitAsk'), text());
  } finally { await unmount(); }
  await mount(() => view({ kinds: [programKind({ jit_granted: false, jit_refused_by: 'reseller', jit_grantor: 'your provider (Acme)' })] }));
  try {
    assert.equal(byData('data-runtime-jit-ask').length, 1, 'the box was spoken of without the right');
    assert.ok(text().includes('runtime.upload.jitAsk') && text().includes('rights.grantor.provider'), text());
  } finally { await unmount(); }
});

// ---- round 5: after the lab of 6 Dec 2026 ----------------------------------

test('round 5 (D3): the risk summary says only what this release enforces, with new codes where the meaning changed', () => {
  const lib = read('../src/lib/runtimeApps.ts');
  assert.match(lib, /can_do: \['any_code', 'own_folder', 'own_port', 'inside_services', 'own_outbound', 'pypi_packages'\]/);
  assert.match(lib, /blocked: \['other_sites', 'panel_files', 'privileges', 'mail_ports', 'metadata', 'other_listen', 'system_interpreters'\]/);
  for (const gone of ['loopback_port', 'other_ports']) {
    assert.ok(!(`runtime.risk.${gone}` in en) && !(`runtime.risk.${gone}` in tr), `a code whose words claimed more is kept: ${gone}`);
    assert.doesNotMatch(lib, new RegExp(`'${gone}'`), gone);
  }
  // "The sandbox blocks" keeps only what is enforced; the words of own_port and inside_services are round 6's (below).
  assert.equal(en['runtime.risk.other_listen'], 'Listening on any port but its own');
  assert.equal(tr['runtime.risk.other_listen'], 'Kendi portu dışında dinlemek');
  for (const words of Object.entries(en).filter(([k]) => k.startsWith('runtime.risk.')).map(([, v]) => v)) assert.doesNotMatch(words, /reaching other inside services|reached only through/);
  // The server's lists, for both kinds.
  const go = read('../../internal/siteruntime/siteruntime.go');
  assert.match(go, /CanDo: {3}\[\]string\{"any_code", "own_folder", "own_port", "inside_services", "own_outbound"\}/);
  assert.match(go, /CanDo: {3}\[\]string\{"any_code", "own_folder", "own_port", "inside_services", "own_outbound", "pypi_packages"\}/);
  assert.equal((go.match(/"other_listen"/g) ?? []).length, 2);
  // The documents say the same.
  for (const doc of ['../../docs/RUNTIME-APPS.md', '../../docs/RUNTIME-APPS.tr.md']) assert.doesNotMatch(read(doc), /, other ports\.|diğer portlar\./, doc);
});

test('round 5 (D1): a closed offer closes new use only; the words say who acts and that the program can be started', () => {
  const lib = read('../src/lib/runtimeApps.ts');
  assert.match(lib, /not_offered: \{ class: 'prerequisite', who: 'administrator' \}/);
  const source = read('../src/components/DomainRuntimeApps.tsx');
  // The card disables Start and Restart exactly where the server refuses them: the start gate refuses a hold, a
  // suspension and a sandbox level not accepted (runtimeStartRefusal); the deploy gate also a closed offer and a full disk.
  assert.match(source, /const BLOCKS_START = \['suspended', 'held', 'sandbox_reduced'\];/);
  const panel = read('../../cmd/panel/runtime_apps_handlers.go');
  const startGate = panel.slice(panel.indexOf('func (p *Panel) runtimeStartRefusal('), panel.indexOf('func (p *Panel) handleRuntimeAppEnv('));
  assert.deepEqual([...startGate.matchAll(/return "([a-z_]+)"/g)].map((m) => m[1]).sort(), ['held', 'sandbox_reduced', 'suspended']);
  for (const words of [en['runtime.state.not_offered'], en['runtime.state.not_included'], en['runtime.state.keeps']]) assert.doesNotMatch(words, /cannot be deployed or started|any more/);
  // The words of keeps and of the kind are round 6's (below).
  assert.match(en['runtime.state.not_included.next'], /\{grantor\}/);
  assert.match(tr['runtime.state.not_included.next'], /\{grantor\} isteyin: /);
  for (const key of ['runtime.state.not_offered.resume', 'runtime.state.not_included.resume']) {
    assert.doesNotMatch(en[key], /Start/, key);
    assert.doesNotMatch(tr[key], /Başlat/, key);
  }
  assert.equal(en['runtime.who.provider'], 'your provider ({name})');
  assert.equal(tr['runtime.who.provider'], 'hizmet sağlayıcınız ({name})');
  // The administrator's notice says the same: Start is not affected.
  assert.match(en['runtime.admin.offerStale'], /Start is not affected/);
});

test('mounted (round 5, D1): with the offer closed, Start, Stop and Restart stay; Deploy waits; the administrator is named', async () => {
  const stale = programKind({ offered: false, refused_by: 'administrator', grantor: 'the administrator' });
  // Round 6 (finding 1): the sentence added to the notice is the same for a stopped program and for one never
  // deployed, and its words claim nothing that either is not (see the round 6 words test).
  await mount(() => view({ kinds: [stale], app: program({ state: 'stopped', states: ['not_offered'] }) }));
  try {
    for (const key of ['runtime.start', 'runtime.stop', 'runtime.restart']) assert.equal(buttonNamed(key)?.props.disabled, false, `${key} is disabled for a closed offer`);
    assert.equal(buttonNamed('runtime.redeploy')?.props.disabled, true, 'Deploy is offered while the server refuses it');
    const said = text();
    assert.ok(said.includes('runtime.state.not_offered{') && said.includes('"kind":"runtime.admin.kind.program"') && said.includes('runtime.state.keeps'), said);
    assert.ok(said.includes('runtime.who.administrator') && !said.includes('runtime.who.grantor'), 'the provider is sent for what only the administrator can do');
    assert.equal(textOf(byData('data-runtime-deploy-blocked')[0]), 'runtime.deployBlocked.deploy', 'the line under the buttons says Start waits');
  } finally { await unmount(); }
  await mount(() => view({ kinds: [stale], app: program({ state: 'created', deployed: false, states: ['not_offered'] }) }));
  try {
    for (const key of ['runtime.start', 'runtime.stop', 'runtime.restart']) assert.equal(buttonNamed(key), undefined, `${key} is offered for a program never deployed`);
    assert.equal(buttonNamed('runtime.deploy')?.props.disabled, true, 'Deploy is offered while the server refuses it');
    const said = text();
    assert.ok(said.includes('runtime.state.not_offered{') && said.includes('runtime.state.keeps'), said);
    assert.doesNotMatch(en['runtime.state.keeps'], /^The program keeps running|and can be started/, 'the sentence tells a never-deployed program it runs or can be started');
  } finally { await unmount(); }
  // The plan leaves uploaded programs out (a reseller's customer): the provider is named.
  const plan = programKind({ offered: true, permission_granted: false, permission_refused_by: 'subscription', refused_by: 'subscription', grantor: 'your provider (Acme)' });
  await mount(() => view({ kinds: [plan], app: program({ state: 'running', states: ['not_offered'] }) }));
  try {
    for (const key of ['runtime.start', 'runtime.stop', 'runtime.restart']) assert.equal(buttonNamed(key)?.props.disabled, false, key);
    const said = text();
    assert.ok(said.includes('runtime.state.not_included') && said.includes('runtime.who.provider{"name":"Acme"}'), said);
    assert.ok(said.includes('rights.grantor.provider'), 'the next step does not name the provider');
  } finally { await unmount(); }
  // A full disk refuses Deploy only; a hold refuses Start too, as the server does.
  await mount(() => view({ disk_full: true, app: program({ state: 'stopped', states: ['disk_full'] }) }));
  try {
    assert.equal(buttonNamed('runtime.start')?.props.disabled, false, 'Start is disabled for a full disk');
    assert.equal(buttonNamed('runtime.redeploy')?.props.disabled, true);
  } finally { await unmount(); }
  await mount(() => view({ kinds: [programKind({ held: true })], app: program({ state: 'stopped', states: ['held'] }) }));
  try {
    assert.equal(buttonNamed('runtime.start')?.props.disabled, true, 'Start is offered while held');
    assert.equal(textOf(byData('data-runtime-deploy-blocked')[0]), 'runtime.deployBlocked');
  } finally { await unmount(); }
});

test('mounted (round 5, D5): a save refused because the right closed counts no change the person can no longer see', async () => {
  let granted = true;
  await mount((url, method) => {
    if (method === 'PUT') {
      granted = false;
      return { status: 403, body: { error: 'Nothing was changed: this subscription does not include it.', code: 'RUNTIME_APP', reason: 'jit_settings_not_granted', vars: { grantor: 'the administrator' } } };
    }
    return view({ kinds: [programKind(granted ? {} : { jit_granted: false, jit_refused_by: 'subscription', jit_grantor: 'the administrator' })], app: program({ jit: false }) });
  });
  try {
    await press(buttonNamed('runtime.settings.edit'));
    const box = byData('data-runtime-jit-setting')[0].findAll((node) => node.type === 'input')[0];
    await act(async () => { box.props.onChange({ target: { checked: true } }); await settle(); });
    await pressSave();
    assert.equal(sent.length, 1, 'Save sent nothing');
    assert.equal(byData('data-runtime-jit-setting').length, 0, 'the box is still shown without the right');
    const save = tree.root.findAll((node) => node.type === 'button' && node.props['data-save'] !== undefined)[0];
    assert.ok(!save, 'a change of a box no longer shown is still counted');
    // Round 6 (finding 8): the notice of this refusal itself, not any refusal.
    assert.ok(text().includes('err.RUNTIME_APP.jit_settings_not_granted'), `the refusal is gone: ${text()}`);
  } finally { await unmount(); }
});

test('round 5 (D6): the server owner\'s own restriction is said from the program\'s next start', () => {
  assert.match(en['runtime.jit.owner'], /From the program’s next start, memory that is both writable and executable is forbidden again/);
  assert.match(tr['runtime.jit.owner'], /Programın bir sonraki başlangıcından itibaren hem yazılabilen hem çalıştırılabilen bellek yine yasaktır/);
  for (const words of [en['runtime.jit.owner'], tr['runtime.jit.owner']]) assert.doesNotMatch(words, /\(/);
});

// ---- round 6: after the fourth review -------------------------------------

test('round 6 (1): the sentence of every closed-offer notice is true whatever the program\'s state', () => {
  assert.equal(en['runtime.state.keeps'], 'What runs keeps running, and a deployed program can still be started, stopped and restarted; the log, environment and removal keep working. Deploy and saving the settings wait.');
  assert.equal(tr['runtime.state.keeps'], 'Çalışan çalışmaya devam eder ve yayına alınmış bir program yine başlatılabilir, durdurulabilir, yeniden başlatılabilir; günlük, ortam değişkenleri ve kaldırma çalışır. Yayına al ve ayarları kaydetmek bekler.');
  const source = read('../src/components/DomainRuntimeApps.tsx');
  // 6 Dec 2026 (review N1): not where the same card says Start is closed.
  assert.match(source, /\(code === 'not_offered' && !startClosed \? ' ' \+ t\('runtime\.state\.keeps'\) : ''\)/, 'the sentence is not the one shown with every closed offer');
});

test('round 6 (2): the risk summary\'s words claim no more than the code enforces; the codes stay', () => {
  assert.equal(en['runtime.risk.own_port'], 'Listen on its own port, which CelikPanel publishes through the site’s HTTPS address; a program found listening on an address other than 127.0.0.1 is refused at Deploy and reported on its card afterwards');
  assert.equal(tr['runtime.risk.own_port'], 'CelikPanel’in sitenin HTTPS adresinden yayımladığı kendi portunda dinlemek; 127.0.0.1 dışında bir adreste dinlediği görülen program Yayına al’da reddedilir, sonra kartında bildirilir');
  assert.equal(en['runtime.risk.https_only'], 'CelikPanel publishes it to visitors over HTTPS at the domain’s address, through the web server');
  assert.equal(tr['runtime.risk.https_only'], 'CelikPanel onu ziyaretçilere alan adının adresinden, web sunucusu üzerinden HTTPS ile yayımlar');
  // R4a: what a program reaches on its own server is what the reach table lets a site's account
  // reach (docs/SITE-SANDBOX.md §11); everything else only where the table is not in force.
  // Fix round 7 (2b): the sentence moved to the part "reachWords" (runtimeApps had no room), and
  // its clause says who sees Problems now: the person reading the Programs tab may not.
  assert.equal(en['runtime.risk.inside_services'], undefined, 'the sentence lives in reachWords only');
  assert.equal(tr['runtime.risk.inside_services'], undefined, 'the sentence lives in reachWords only');
  assert.equal(enReach['runtime.risk.inside_services'], 'Open connections to services on this server itself: the web server, the databases, the mail sign-in ports, DNS, the site’s own programs, what the server’s owner has opened and local sockets its account may open, each asking for its own sign-in where it has one. While websites are not yet limited in what they may reach on this server (the server’s administrator sees this in Problems now), also everything else that listens there, other sites’ programs and CelikPanel’s own port included');
  assert.equal(trReach['runtime.risk.inside_services'], 'Bu sunucunun kendisindeki hizmetlere bağlantı açmak: web sunucusu, veritabanları, posta giriş portları, DNS, sitenin kendi programları, sunucu sahibinin açtıkları ve hesabının açabildiği yerel soketler; girişi olan her biri kendi girişini ister. Web sitelerinin bu sunucuda erişebildikleri henüz sınırlanmamışsa (sunucunun yöneticisi bunu Şu anki sorunlar’da görür) orada dinleyen her şey de buna dahildir; başka sitelerin programları ve CelikPanel’in kendi portu dahil');
  for (const key of ['runtime.risk.own_port', 'runtime.risk.https_only']) {
    assert.doesNotMatch(en[key], /\bonly\b/, key);
    assert.doesNotMatch(tr[key], /\byalnız\b/, key);
  }
  // The codes, and so the digest, are round 5's.
  assert.match(read('../src/lib/runtimeApps.ts'), /network: \['https_only', 'outbound_open'\]/);
  for (const doc of ['../../docs/RUNTIME-APPS.md', '../../docs/RUNTIME-APPS.tr.md']) {
    assert.doesNotMatch(read(doc), /visitors reach it only through|yalnız sitenin HTTPS adresinden ulaşır|Visitors reach it only over HTTPS|ona yalnız HTTPS ile/, doc);
  }
  assert.match(read('../../docs/RUNTIME-APPS.md'), /other sites' programs and CelikPanel's own port/);
  assert.match(read('../../docs/RUNTIME-APPS.tr.md'), /başka\s+sitelerin programları ve CelikPanel'in kendi portu/);
});

test('round 6 (6): a closed kind is named, uploaded programs or Python apps, for the server-wide and the plan case', async () => {
  for (const key of ['runtime.state.not_offered', 'runtime.state.not_offered.next', 'runtime.state.not_included', 'runtime.state.not_included.next']) {
    assert.match(en[key], /\{kind\}/, key);
    assert.match(tr[key], /\{kind\}/, key);
    for (const words of [en[key], tr[key]]) assert.doesNotMatch(words, /[Uu]ploaded programs|[Yy]üklenen program/, key);
  }
  const enNext = read('../src/i18n/screens/adminNext/en.ts');
  const trNext = read('../src/i18n/screens/adminNext/tr.ts');
  // 6 Dec 2026: the place and the button's own words (store-clarity-programs-mounted, point 12).
  assert.match(enNext, /'adminNext\.runtime\.next\.not_offered': 'In Store → Catalog management → \{kind\}, read the risk summary, tick the boxes and press “Offer to customers”\.'/);
  assert.match(enNext, /'adminNext\.runtime\.next\.not_included': 'Include this kind in this subscription’s plan under Users: \{kind\}\.'/);
  assert.match(trNext, /'adminNext\.runtime\.next\.not_offered': 'Mağaza → Katalog yönetimi → \{kind\} bölümünde risk özetini okuyun, kutuları işaretleyin ve “Müşterilere sun” düğmesine basın\.'/);
  assert.match(trNext, /'adminNext\.runtime\.next\.not_included': 'Bu türü Kullanıcılar altında bu aboneliğin planına ekleyin: \{kind\}\.'/);
  const python = (extra) => programKind({ kind: 'python', offering_id: 'component:python:3.13', jit_granted: false, python: { ready: true, minor: '3.13', max_workers: 4, source_builds: false }, ...extra });
  const app = program({ id: 3, kind: 'python', entry: 'main:app', upload_dir: 'app/src', state: 'running', python: { server: 'asgi', callable: 'main:app', workers: 2 }, states: ['not_offered'] });
  await mount(() => view({ kinds: [python({ offered: false, refused_by: 'administrator', grantor: 'the administrator' })], app }));
  try {
    const said = text();
    assert.ok(said.includes('runtime.state.not_offered{') && said.includes('"kind":"runtime.admin.kind.python"'), said);
    assert.ok(!said.includes('runtime.admin.kind.program'), 'a Python app is told that uploaded programs are closed');
  } finally { await unmount(); }
  await mount(() => view({ kinds: [python({ permission_granted: false, permission_refused_by: 'subscription', refused_by: 'subscription', grantor: 'your provider (Acme)' })], app }));
  try {
    const said = text();
    assert.ok(said.includes('runtime.state.not_included{') && said.includes('"kind":"runtime.admin.kind.python"') && said.includes('runtime.who.provider{"name":"Acme"}'), said);
  } finally { await unmount(); }
});

test('round 6 (5, 7): the comments and the documents say what is so', () => {
  const source = read('../src/components/DomainRuntimeApps.tsx');
  assert.doesNotMatch(source, /A button is disabled exactly where the server would refuse it/);
  assert.match(source, /Start and Restart are disabled exactly where\n\/\/ the server refuses them\./);
  // §18.9: the paragraph about the codes comes after the list, which is whole.
  for (const [doc, last, para] of [['../../docs/RUNTIME-APPS.md', '- **Remains a risk:**', 'The uploaded program\'s summary says the same about ports'],
    ['../../docs/RUNTIME-APPS.tr.md', '- **Risk olarak kalır:**', 'Yüklenen programın özeti portlar için aynısını söyler']]) {
    const text = read(doc);
    assert.ok(text.indexOf(last) > 0 && text.indexOf(para) > text.indexOf(last), `${doc}: the paragraph splits the list`);
  }
  // The public test names no service a program reached.
  assert.doesNotMatch(read('../../internal/siteruntime/program_jit_test.go'), /the panel, the databases, SSH/);
});
