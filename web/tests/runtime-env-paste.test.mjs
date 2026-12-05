import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enRuntimeAppsScreens as en } from '../src/i18n/screens/runtimeApps/en.ts';
import { trRuntimeAppsScreens as tr } from '../src/i18n/screens/runtimeApps/tr.ts';

// 5 Dec 2026, the owner on his own server, entering thirteen environment
// values one by one: "giriş şekli çok kötü"; and, after Restart on a healthy
// program, a red "does not listen" notice for one second. The Environment
// window takes one compact row per value and a "Paste several" box of
// NAME=value lines (a .env file), nothing sent before Save; a program that has
// just been started reads as starting, not as a problem.
// Ortam penceresi: değer başına tek satır ve "Birkaç tane yapıştır"; yeni
// başlatılan program sorun sayılmaz.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const lib = await import(compileSource('lib/runtimeApps.ts', () => { throw new Error('runtimeApps.ts imports nothing'); }));
const { parseEnvPaste, envLooksSecret } = lib;

test('the paste reader takes a .env file: comments, blank lines, export, quotes, CRLF and the first =', () => {
  const text = [
    '# database',
    '',
    'export DATABASE_URL="postgres://shop:pa=ss@127.0.0.1:5432/shop"',
    "MODE='prod'",
    '  LOG_LEVEL = warn  ',
    'QUERY=a=b=c',
    'EMPTY_QUOTES=""',
    'HALF="open',
  ].join('\r\n');
  const { entries, problems } = parseEnvPaste(text);
  assert.deepEqual(entries, [
    { line: 3, key: 'DATABASE_URL', value: 'postgres://shop:pa=ss@127.0.0.1:5432/shop' },
    { line: 4, key: 'MODE', value: 'prod' },
    { line: 5, key: 'LOG_LEVEL', value: 'warn' },
    { line: 6, key: 'QUERY', value: 'a=b=c' },
    { line: 8, key: 'HALF', value: '"open' },
  ]);
  // An empty value is not a usable value, as for a typed row.
  assert.deepEqual(problems, [{ line: 7, why: 'value', key: 'EMPTY_QUOTES' }]);
  // LF and CR alone are line ends too.
  assert.equal(parseEnvPaste('A=1\nB=2\rC=3').entries.map((e) => e.key).join(','), 'A,B,C');
});

test('a line that cannot be used is named with its line number and its reason, never its value', () => {
  const { entries, problems } = parseEnvPaste('just text\nlower_case=1\nPATH=/bin\nLD_PRELOAD=x\nCELIKPANEL_X=1\nOK=1\nOK=2\n1ST=x');
  assert.deepEqual(entries, [{ line: 7, key: 'OK', value: '2' }]);
  assert.deepEqual(problems, [
    { line: 1, why: 'no_equals', key: '' },
    { line: 2, why: 'format', key: 'lower_case' },
    { line: 3, why: 'reserved', key: 'PATH' },
    { line: 4, why: 'reserved', key: 'LD_PRELOAD' },
    { line: 5, why: 'reserved', key: 'CELIKPANEL_X' },
    { line: 6, why: 'twice', key: 'OK' },
    { line: 8, why: 'format', key: '1ST' },
  ]);
  assert.ok(!JSON.stringify(problems).includes('/bin'), 'a value was kept in a problem');
  for (const why of ['no_equals', 'format', 'reserved', 'value', 'twice', 'limit']) {
    assert.ok(en['runtime.env.pasteLine.' + why]?.startsWith('Line {line}'), why);
    assert.ok(tr['runtime.env.pasteLine.' + why]?.startsWith('Satır {line}'), why);
  }
});

test('a pasted value is ticked Secret by its name or by a password in its address', () => {
  for (const key of ['DB_PASSWORD', 'CLIENT_SECRET', 'API_TOKEN', 'STRIPE_KEY', 'KEYRING']) assert.equal(envLooksSecret(key, 'x'), true, key);
  for (const key of ['MODE', 'PORT_HINT', 'LOG_LEVEL']) assert.equal(envLooksSecret(key, 'plain'), false, key);
  assert.equal(envLooksSecret('DATABASE_URL', 'postgres://shop:pa55@127.0.0.1/shop'), true);
  assert.equal(envLooksSecret('REDIS_URL', 'redis://:only-a-password@127.0.0.1:6379'), true);
  assert.equal(envLooksSecret('SITE_URL', 'https://example.com/a@b'), false);
  assert.equal(envLooksSecret('MAIL_FROM', 'shop@example.com'), false);
});

test('the window’s words: two short sentences, the refused names where a refused name is, both languages', () => {
  assert.equal(en['runtime.env.hint'], 'Values the program reads from its environment. A secret value is never shown again; leave its field empty to keep it.');
  assert.equal(tr['runtime.env.hint'], 'Programın ortamından okuduğu değerler. Gizli bir değer bir daha gösterilmez; korumak için alanını boş bırakın.');
  assert.doesNotMatch(en['runtime.env.hint'], /PATH|CELIKPANEL_/);
  for (const words of [en, tr]) assert.match(words['runtime.env.refusedNames'], /\{names\}.*\{prefixes\}/);
  assert.equal(en['runtime.starting'], 'The program is starting; CelikPanel is checking again.');
  assert.equal(tr['runtime.starting'], 'Program başlıyor; CelikPanel yeniden bakıyor.');
});

// ---- mounted ----------------------------------------------------------------

const icons = new Set(['AlertTriangle', 'Check', 'Copy', 'Eye', 'EyeOff', 'Wand2']);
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
  let n = 0;
  export const newOperationID = () => 'op-test-' + String(++n).padStart(4, '0');
`);
const shared = sharedLayer(stub);
const { DomainRuntimeApps } = await import(shared.compile('components/DomainRuntimeApps.tsx', { '/lib/runtimeApps': shared.compile('lib/runtimeApps.ts') }));

const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: ['mail_apis'] };
const limits = { memory_mb: 512, cpu_percent: 100, tasks_max: 256 };
const SECRET = 'KEPT-SECRET-0001';
const app = (extra = {}) => ({
  id: 7, kind: 'program', entry: 'server', args: [], health_path: '/', port: 30001, state: 'running', deployed: true,
  url: 'https://example.com/', folder: '/srv/app', upload_dir: 'app/bin', unit: 'celikrt-7.service',
  env: [{ key: 'API_TOKEN', value: SECRET, secret: true }, { key: 'MODE', value: 'prod', secret: false }],
  status: { unit_file: 'x', unit: { present: true, active: true, enabled: true }, serving: true, health: { checked: false, ok: false } },
  states: [], created_at: '2026-12-05 10:00:00', ...extra,
});
const view = (extra = {}) => ({
  domain: 'example.com', suspended: false, has_site: true, project_type: 'runtime_app', certificate: true, disk_full: false,
  sandbox: { known: true, level: 'full', gaps: [] },
  kinds: [{ kind: 'program', implemented: true, offering_id: 'runtime:program', offered: true, permission_granted: true, held: false, risk, limits, accepted_level: 'full', accepted_gaps: [] }],
  app: app(), operation: null, port_range: [30000, 34999], ...extra,
});

let tree;
const requests = [];
const originalFetch = globalThis.fetch;
const settle = () => new Promise((resolve) => setTimeout(resolve, 15));
const label = (node) => (typeof node === 'string' ? node : (node.children || []).map(label).join(''));
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
const button = (key) => tree.root.findAll((node) => node.type === 'button').find((b) => label(b).includes(key));
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);
async function mount(answer) {
  requests.length = 0;
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = async (input, init = {}) => {
    requests.push({ method: init.method || 'GET', url: String(input), body: init.body ? JSON.parse(init.body) : undefined });
    return new Response(JSON.stringify(answer(String(input), init)), { status: 200, headers: { 'Content-Type': 'application/json' } });
  };
  await act(async () => { tree = Renderer.create(React.createElement(DomainRuntimeApps, { domainId: 1, domainName: 'example.com' })); });
  await act(async () => { await settle(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
}
const rowOf = (key) => byData('data-runtime-env-row').find((n) => n.props['data-runtime-env-row'] === key);

test('mounted: one compact row per value: name, value, Secret and remove on one line, stacked only on a narrow screen', async () => {
  await mount(() => view());
  try {
    await act(async () => { button('runtime.env').props.onClick(); await settle(); });
    for (const key of ['API_TOKEN', 'MODE']) {
      const line = rowOf(key).findAll((n) => n.props['data-runtime-env-line'] !== undefined)[0];
      // One flex line from the sm breakpoint; a column below it.
      assert.match(line.props.className, /\bflex flex-col\b/);
      assert.match(line.props.className, /\bsm:flex-row\b/);
      assert.match(line.props.className, /\bsm:items-center\b/);
      const inputs = line.findAll((n) => n.type === 'input');
      const [name, value, secret] = inputs;
      assert.equal(inputs.length, 3, key);
      assert.match(name.props.className, /font-mono/);
      // alpha.159: its own narrower size, the full row on a phone (programs-after-lab-alpha159).
      assert.match(name.props.className, /field-key/, 'a name is short');
      assert.match(value.props.className, /font-mono/);
      assert.match(value.props.className, /field-full/, 'a value takes the rest');
      assert.equal(secret.props.type, 'checkbox');
      assert.equal(line.findAll((n) => n.type === 'button' && String(n.props['aria-label'] ?? '').startsWith('runtime.env.removeRow')).length, 1);
    }
    assert.ok(!JSON.stringify(tree.toJSON()).includes(SECRET), 'the kept secret reached the screen');
  } finally { await unmount(); }
});

test('mounted: Paste several adds, replaces and ticks Secret; refused lines are listed; nothing is sent before Save', async () => {
  await mount((url, init) => (init.method === 'PUT' ? { keys: [] } : view()));
  try {
    await act(async () => { button('runtime.env').props.onClick(); await settle(); });
    await act(async () => { byData('data-runtime-env-paste-toggle')[0].props.onClick(); await settle(); });
    const box = tree.root.find((n) => n.type === 'textarea');
    const pasted = [
      '# from the old server',
      'MODE=staging',
      'DATABASE_URL=postgres://shop:pa55@127.0.0.1:5432/shop',
      'SESSION_SECRET=abcdefgh12345',
      'PATH=/usr/bin',
      'no equals here',
    ].join('\r\n');
    await act(async () => { box.props.onChange({ target: { value: pasted } }); await settle(); });
    await act(async () => { byData('data-runtime-env-paste-add')[0].props.onClick(); await settle(); });
    assert.equal(requests.filter((r) => r.method !== 'GET').length, 0, 'pasting sent something');
    // Replaced, added, untouched: the kept secret stays as it is.
    const rows = byData('data-runtime-env-row').map((n) => n.props['data-runtime-env-row']);
    assert.deepEqual(rows, ['API_TOKEN', 'MODE', 'DATABASE_URL', 'SESSION_SECRET']);
    assert.equal(rowOf('MODE').findAll((n) => n.props['data-changed-mark'] !== undefined).length, 1, 'the replaced row is not marked changed');
    const checkbox = (key) => rowOf(key).findAll((n) => n.type === 'input' && n.props.type === 'checkbox')[0];
    assert.equal(checkbox('MODE').props.checked, false);
    assert.equal(checkbox('DATABASE_URL').props.checked, true, 'an address with a password is not ticked Secret');
    assert.equal(checkbox('SESSION_SECRET').props.checked, true);
    assert.equal(checkbox('API_TOKEN').props.checked, true);
    assert.equal(rowOf('API_TOKEN').findAll((n) => n.type === 'input' && n.props.type === 'password')[0].props.value, '');
    // The two refused lines, by number, and the refused names beside them.
    const listed = byData('data-runtime-env-paste-line').map((n) => n.props['data-runtime-env-paste-line']);
    assert.deepEqual(listed, [5, 6]);
    assert.ok(text().includes('runtime.env.pasteLine.reserved{"line":5,"key":"PATH"'), text());
    assert.ok(text().includes('runtime.env.pasteLine.no_equals{"line":6'), text());
    assert.ok(text().includes('runtime.env.refusedNames'), 'the refused names are not where the refused name was pasted');
    assert.ok(text().includes('runtime.env.pasteDone{"added":2,"replaced":1}'), text());
    // The person unticks one before Save; then Save sends the list once.
    await act(async () => { checkbox('SESSION_SECRET').props.onChange({ target: { checked: false } }); await settle(); });
    const form = tree.root.findAll((n) => n.type === 'form' && typeof n.props.onSubmit === 'function').at(-1);
    await act(async () => { form.props.onSubmit({ preventDefault() {} }); await settle(); });
    const puts = requests.filter((r) => r.method === 'PUT');
    assert.equal(puts.length, 1);
    assert.deepEqual(puts[0].body, { entries: [
      { key: 'API_TOKEN', secret: true },
      { key: 'MODE', value: 'staging', secret: false },
      { key: 'DATABASE_URL', value: 'postgres://shop:pa55@127.0.0.1:5432/shop', secret: true },
      { key: 'SESSION_SECRET', value: 'abcdefgh12345', secret: false },
    ] });
  } finally { await unmount(); }
});

test('mounted: a refused name typed in a row says why beside it, with the refused names', async () => {
  await mount(() => view({ app: app({ env: [] }) }));
  try {
    await act(async () => { button('runtime.env').props.onClick(); await settle(); });
    await act(async () => { button('runtime.env.add').props.onClick(); await settle(); });
    const name = tree.root.findAll((n) => n.type === 'input' && n.props['aria-label'] === 'runtime.env.key')[0];
    await act(async () => { name.props.onChange({ target: { value: 'home' } }); await settle(); });
    const problem = byData('data-runtime-env-problem');
    assert.equal(problem.length, 1);
    const said = label(problem[0]);
    assert.ok(said.includes('runtime.env.problem.reserved') && said.includes('runtime.env.refusedNames') && said.includes('PYTHONSTARTUP') && said.includes('SYSTEMD_'), said);
  } finally { await unmount(); }
});

test('mounted: a program that has just been started reads as starting, without a notice, and the tab reads again by itself', async () => {
  let answer = view({ app: app({ starting: true, states: [] }) });
  await mount(() => answer);
  try {
    assert.equal(byData('data-runtime-starting').length, 1);
    assert.ok(text().includes('runtime.starting'));
    assert.ok(!text().includes('runtime.label.who'), 'a starting program was given someone to act');
    assert.equal(byData('data-runtime-states').length, 0);
    const reads = () => requests.filter((r) => r.method === 'GET').length;
    const before = reads();
    // The poll asks again every 4 seconds while it starts; it only reads.
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 4300)); });
    assert.ok(reads() > before, 'the tab did not read again while the program started');
    assert.ok(requests.every((r) => r.method === 'GET' && !r.url.includes('health=1') || r === requests[0]), 'the poll asked the health path or changed something');
    // It listens now: the line goes and the polling stops.
    answer = view();
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 4300)); });
    assert.equal(byData('data-runtime-starting').length, 0);
    const settled = reads();
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 4300)); });
    assert.equal(reads(), settled, 'the tab kept reading after the program listened');
  } finally { await unmount(); }
});
