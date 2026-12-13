// alpha.159: on the Programs tab, paths on the server and the service's unit
// name are the administrator's. A customer read the app folder's host path
// ("The app folder on the server itself (for the server's administrator): …")
// and "it is the systemd service celikrt-7.service and its files are in
// /var/www/…; the server's owner can stop it with sudo systemctl stop …".
// Now a customer reads that the program runs as a service of its own and
// keeps running without CelikPanel; the administrator reads both as before.
// The SFTP folder (/<domain>/app/bin since 13 Dec 2026) stays for everyone.
// Programlar sekmesinde sunucu yolları ve hizmet adı yalnız yöneticiye gösterilir.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enRuntimeAppsScreens } from '../src/i18n/screens/runtimeApps/en.ts';
import { trRuntimeAppsScreens } from '../src/i18n/screens/runtimeApps/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const icons = new Set(['AlertTriangle', 'Check', 'Info', 'X']);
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

const HOST = '/var/www/celikpanel/subscriptions/3/sites/41/app';
const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: ['mail_apis'] };
const programKind = { kind: 'program', implemented: true, offering_id: 'runtime:program', offered: true, permission_granted: true, held: false, risk, limits: { memory_mb: 512, cpu_percent: 100, tasks_max: 256 }, accepted_level: 'full', accepted_gaps: [] };
const app = {
  id: 7, kind: 'program', entry: 'server', args: [], health_path: '/', port: 30001, state: 'failed', deployed: false,
  url: 'https://example.com/', folder: HOST, upload_dir: 'app/bin', unit: 'celikrt-7.service', env: [], status: null, states: [], created_at: '2026-12-05 10:00:00',
};
const view = { domain: 'example.com', suspended: false, has_site: true, project_type: 'runtime_app', certificate: true, disk_full: false,
  sandbox: { known: true, level: 'full', gaps: [] }, kinds: [programKind], app, operation: null, port_range: [30000, 34999] };

let tree;
const originalFetch = globalThis.fetch;
const settle = () => new Promise((resolve) => setTimeout(resolve, 15));
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
async function mount(props) {
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  // The access answer names the start folder (13 Dec 2026, docs/FILE-ACCESS-VIEW.md).
  globalThis.fetch = async (input) => new Response(JSON.stringify(String(input).includes('/access') ? { connection: { start_dir: '/example.com' } } : view),
    { status: 200, headers: { 'Content-Type': 'application/json' } });
  await act(async () => { tree = Renderer.create(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com', ...props })); });
  await act(async () => { await settle(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
}

test('a customer reads no path on the server and no unit name, and that the program runs without CelikPanel', async () => {
  for (const props of [{}, { isAdmin: false }]) {
    await mount(props);
    try {
      const all = text();
      assert.equal(byData('data-runtime-host-folder').length, 0, 'the host folder line was shown');
      assert.ok(!all.includes(HOST) && !all.includes('celikrt-7.service') && !all.includes('runtime.upload.folder'), all);
      assert.ok(all.includes('runtime.independent.customer'), all);
      assert.equal(byData('data-runtime-sftp-folder')[0].props['data-runtime-sftp-folder'], '/example.com/app/bin', 'the SFTP folder is for everyone');
    } finally { await unmount(); }
  }
});

test('the administrator reads the host folder and the unit as before', async () => {
  await mount({ isAdmin: true });
  try {
    assert.equal(byData('data-runtime-host-folder').length, 1);
    const all = text();
    assert.ok(all.includes('runtime.upload.folder') && all.includes(HOST) && all.includes('celikrt-7.service'), all);
    assert.ok(!all.includes('runtime.independent.customer'));
  } finally { await unmount(); }
});

test('the customer sentence keeps the meaning and names nothing of the server, in both languages; the section passes the role', () => {
  for (const words of [enRuntimeAppsScreens, trRuntimeAppsScreens]) {
    assert.ok(!/[{}/]|systemctl|celikrt/.test(words['runtime.independent.customer']), words['runtime.independent.customer']);
  }
  assert.match(enRuntimeAppsScreens['runtime.independent.customer'], /keeps running even while CelikPanel itself is not running/);
  assert.match(trRuntimeAppsScreens['runtime.independent.customer'], /çalışmazken de çalışmaya devam eder/);
  assert.match(read('../src/components/domain/sections/ProgramsSection.tsx'), /isAdmin=\{role === 'admin'\}/);
});

// The app folder does not belong to the site's account: the next step used to
// say the folder is "named at the bottom of this page", which a customer no
// longer sees. It now says who acts and that the administrator sees the path
// there; the administrator still has the folder's line below the notice.
// Klasör sitenin hesabına ait değil: sonraki adım müşteriyi görmediği bir satıra göndermez.
test('the folder that is not the site’s own: the next step sends nobody to a line they cannot see', async () => {
  const en = enRuntimeAppsScreens['runtime.state.app_folder_not_owned.next'];
  const tr = trRuntimeAppsScreens['runtime.state.app_folder_not_owned.next'];
  assert.ok(!/named at the bottom/.test(en) && !/adı bu sayfanın altında yazar/.test(tr), en + ' | ' + tr);
  assert.match(en, /^The server’s administrator gives the app folder back to the site’s account; the administrator sees the folder’s path at the bottom of this page\.$/);
  assert.match(tr, /^Sunucunun yöneticisi uygulama klasörünü sitenin hesabına geri verir; klasörün yolunu yönetici bu sayfanın altında görür\.$/);
  for (const words of [en, tr]) assert.ok(!/[{}]/.test(words), words);
  const failing = { ...app, states: ['app_folder_not_owned'] };
  const saved = view.app;
  view.app = failing;
  try {
    await mount({ isAdmin: false });
    try {
      const all = text();
      assert.ok(all.includes('runtime.state.app_folder_not_owned.next'), all);
      assert.ok(!all.includes(HOST), 'a customer was shown the folder');
    } finally { await unmount(); }
    await mount({ isAdmin: true });
    try {
      const all = text();
      assert.ok(all.includes('runtime.state.app_folder_not_owned.next'), all);
      assert.equal(byData('data-runtime-host-folder').length, 1, 'the administrator has the folder line below the notice');
      assert.ok(all.indexOf('runtime.state.app_folder_not_owned.next') < all.indexOf('runtime.upload.folder'), 'the folder line is below the notice');
    } finally { await unmount(); }
  } finally { view.app = saved; }
});
