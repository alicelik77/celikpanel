// The Programs tab's actions and failures (6 Dec 2026, the owner on his server
// right after alpha.160). He pressed "Deploy again": one line moved and the
// page stayed open, he walked away and never saw that it failed; back on the
// tab the same problem stood in two red boxes, with an English server sentence
// inside the Turkish screen that was not even true ("the site was not switched
// to it", while the site answered visitors with the program's HTTP 503).
//
// The real DomainRuntimeApps is mounted (shared layer: the real confirmAction,
// whose fixture host runs a followed action and records its steps and its
// ending); the server is a script of answers.
//
// Programlar sekmesi: eylem kilitli pencerede sunucunun adımlarıyla çalışır
// ve sonucuyla biter; hata tek kutuda, arayüzün dilinde söylenir ve sitenin
// ziyaretçilerinin şimdi ne aldığını söyler.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const icons = new Set();
for (const match of read('../src/components/DomainRuntimeApps.tsx').matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
  for (const item of match[1].split(',')) if (item.trim()) icons.add(item.trim());
}
for (const name of ['AlertTriangle', 'Check', 'Info', 'X', 'Save', 'RotateCcw', 'Copy']) icons.add(name);
const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const i18n = { t: (key, vars) => (globalThis.programT ? globalThis.programT(key, vars) : vars ? key + JSON.stringify(vars) : key), locale: 'en' };
  export const useI18n = () => (globalThis.programLocale ? { ...i18n, locale: globalThis.programLocale } : i18n);
  export const useNavigate = () => () => true;
  export const AdminInstallLink = (props) => globalThis.programAdmin
    ? React.createElement(React.Fragment, null, props.admin, props.to ? React.createElement('button', { 'data-admin-step': props.to }, props.label) : null)
    : (props.fallback ?? null);
  export const showToast = () => {};
  export const RuntimeAppRisk = () => null;
  export const formatDateTime = (value) => String(value);
  let n = 0;
  export const newOperationID = () => 'op-test-' + String(++n).padStart(4, '0');
`);
const reads = dataModule('export const startVisibleReads = () => () => {};');
const shared = sharedLayer(stub);
const { DomainRuntimeApps, RUNTIME_FOLLOW } = await import(shared.compile('components/DomainRuntimeApps.tsx', { '/lib/runtimeApps': shared.compile('lib/runtimeApps.ts'), '/visibleReads': reads }));
if (RUNTIME_FOLLOW) RUNTIME_FOLLOW.everyMs = 1;

const { en: enShell } = await import(new URL('../src/i18n/en.ts', import.meta.url).href);
const { tr: trShell } = await import(new URL('../src/i18n/tr.ts', import.meta.url).href);
const fill = (s, vars) => String(s).replace(/\{(\w+)\}/g, (all, name) => (vars && vars[name] !== undefined ? String(vars[name]) : all));
const catalogues = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const sayIn = (locale) => (key, vars) => (catalogues[locale][key] !== undefined ? fill(catalogues[locale][key], vars) : key);

const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: [] };
const limits = { memory_mb: 512, cpu_percent: 100, tasks_max: 256 };
const programKind = { kind: 'program', implemented: true, offering_id: 'runtime:program', offered: true, permission_granted: true, held: false, risk, limits,
  accepted_level: 'full', accepted_gaps: [], jit_granted: true };
const pythonKind = { kind: 'python', implemented: true, offering_id: 'component:python:3.12', offered: true, permission_granted: true, held: false, risk, limits,
  accepted_level: 'full', accepted_gaps: [], python: { minor: '3.12', ready: true, max_workers: 4, source_builds: false } };
const running = { unit_file: 'managed_unchanged', unit: { present: true, active: true, enabled: true }, serving: true, health: { checked: false, ok: false } };
const program = (extra = {}) => ({
  id: 7, kind: 'program', entry: 'server', args: [], health_path: '/health', port: 30001, state: 'running', deployed: true, published: true,
  url: 'https://example.com/', folder: '/x/app', upload_dir: 'app/bin', unit: 'celikrt-7.service',
  env: [], status: running, states: [], created_at: '2026-12-05 10:00:00', jit: false, ...extra,
});
const view = (extra = {}) => ({
  domain: 'example.com', suspended: false, has_site: true, project_type: 'runtime_app', certificate: true, disk_full: false,
  sandbox: { known: true, level: 'full', gaps: [] }, kinds: [programKind], app: program(), operation: null, port_range: [30000, 34999], ...extra,
});
// The real case's shapes (seen read-only): a deploy again that failed at the health wait.
const HEALTH_MESSAGE = 'the program did not answer /health with a success or client status (HTTP 503); the site already points to it, so its visitors get this answer until a working program is deployed';
// 'SENT' stands for the identity the tab sent with its press (the server answers that same operation).
const operation = (extra = {}) => ({ id: 'SENT', app_id: 7, kind: 'deploy', state: 'running', step: 'validate', created_at: 'x', updated_at: 'x', ...extra });
const failedHealth = (extra = {}) => operation({ state: 'failed', step: 'health', class: 'verified_failure', reason: 'health_failing', message: HEALTH_MESSAGE,
  vars: { path: '/health', status: '503' }, ...extra });

let tree;
let requests = [];
let answers = [];
let last;
const settle = () => new Promise((resolve) => setTimeout(resolve, 5));
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
const textOf = (node) => (typeof node === 'string' ? node : (node.children ?? []).map(textOf).join(''));
const buttonNamed = (label) => tree.root.findAll((node) => node.type === 'button' && textOf(node).includes(label))[0];
// Each GET answers the next scripted view (the last one stays); a POST answers by its route.
async function mount(script, posts = {}, props = {}) {
  answers = [...script];
  requests = [];
  globalThis.operationSteps = [];
  globalThis.operationEnds = [];
  globalThis.document = { visibilityState: 'visible', addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = async (input, init) => {
    const method = init?.method ?? 'GET';
    // The access answer names the SFTP folder (13 Dec 2026); it is not one of
    // the program's own reads, so it takes none of the scripted answers.
    if (String(input).endsWith('/access')) return Response.json({ connection: { start_dir: '/example.com' } });
    requests.push({ method, url: String(input), body: init?.body ? JSON.parse(init.body) : undefined });
    if (method !== 'GET') {
      const route = String(input).split('/').at(-1);
      const answer = posts[route];
      if (!answer) throw new Error('an unexpected change was sent: ' + method + ' ' + input);
      return answer();
    }
    if (answers.length > 0) last = answers.shift();
    const answer = typeof last === 'function' ? last() : last;
    const sent = requests.filter((r) => r.body?.operation_id).at(-1)?.body.operation_id;
    return Response.json(answer.operation?.id === 'SENT' && sent ? { ...answer, operation: { ...answer.operation, id: sent } } : answer);
  };
  await act(async () => { tree = Renderer.create(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com', ...props })); });
  await act(async () => { await settle(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  delete globalThis.document;
}
async function press(label, times = 1) {
  const button = buttonNamed(label);
  assert.ok(button, 'no button ' + label + ': ' + text());
  await act(async () => {
    for (let i = 0; i < times; i++) button.props.onClick();
    for (let i = 0; i < 200 && globalThis.operationEnds.length === 0; i++) await settle();
    await settle();
  });
}
const posts = () => requests.filter((r) => r.method !== 'GET');
const accepted = (op) => () => Response.json({ operation: op }, { status: 202 });

test('A1-A3, A5, B7: Deploy again runs in the locked window with the server\'s steps, is sent once, and ends with the box\'s own words', async () => {
  globalThis.programT = sayIn('en');
  try {
    await mount([
      view(),
      view({ app: program({ state: 'deploying' }), operation: operation({ step: 'restart' }) }),
      view({ app: program({ state: 'deploying' }), operation: operation({ step: 'health' }) }),
      view({ app: program({ state: 'failed' }), operation: failedHealth() }),
    ], { deploy: accepted(operation()) });
    // Pressed twice before anything is drawn again: one deploy is sent.
    await press(catalogues.en['runtime.redeploy'], 2);
    assert.equal(posts().length, 1, JSON.stringify(posts()));
    assert.equal(posts()[0].url, '/api/v1/domains/41/runtime-apps/deploy');
    assert.match(posts()[0].body.operation_id, /^op-test-\d{4}$/);
    // The window only read, without the health check.
    assert.ok(requests.filter((r) => r.method === 'GET').slice(1).every((r) => !r.url.includes('health=1')), JSON.stringify(requests));
    // The server's steps, in order, the step that stopped marked; no question first (globalThis.confirm is not set).
    const shown = globalThis.operationSteps.map((steps) => steps.map((s) => `${s.id}:${s.state}`).join(' '));
    assert.ok(shown.some((line) => line.includes('restart:running')), shown.join('\n'));
    assert.ok(shown.some((line) => line.includes('health:running')), shown.join('\n'));
    assert.equal(shown.at(-1), 'validate:done render:done restart:done proof:done health:failed publish:pending');
    assert.equal(globalThis.operationSteps.at(-1)[4].label, 'Asking the health path');
    // The ending: the failure, with the box's own sentences (one source).
    assert.equal(globalThis.operationEnds.length, 1);
    const end = globalThis.operationEnds[0];
    assert.equal(end.state, 'failed');
    const box = tree.root.findAll((node) => node.props && node.props['data-runtime-op-failed'] !== undefined)[0];
    assert.ok(box, 'the failure box is not on the tab after the window: ' + text());
    const boxText = text();
    for (const line of end.reason.split('\n')) assert.ok(boxText.replace(/\s+/g, ' ').includes(line.replace(/\s+/g, ' ').split(' ').slice(0, 6).join(' ')), `the window says what the box does not: ${line}\n${boxText}`);
    assert.ok(end.reason.includes(fill(catalogues.en['runtime.visitors.answer'], { domain: 'example.com', status: '503' })), end.reason);
    assert.ok(!end.reason.includes('so the site was not switched') && !end.reason.includes(HEALTH_MESSAGE), end.reason);
  } finally { await unmount(); delete globalThis.programT; }
});

test('A3: a running operation found on opening (another browser, a reload) is the moving line, never a window here', async () => {
  await mount([view({ app: program({ state: 'deploying' }), operation: operation({ step: 'health' }) })]);
  try {
    assert.ok(text().includes('runtime.op.running'), text());
    assert.equal(globalThis.operationSteps.length, 0);
    assert.equal(posts().length, 0);
  } finally { await unmount(); }
});

test('A4: a Python app\'s deploy names the build step that can take minutes', async () => {
  globalThis.programT = sayIn('tr');
  globalThis.programLocale = 'tr';
  const pyApp = (extra = {}) => program({ kind: 'python', entry: 'main:app', python: { callable: 'main:app', server: 'asgi', workers: 2 }, upload_dir: 'app/src', ...extra });
  try {
    await mount([
      view({ kinds: [pythonKind], app: pyApp() }),
      view({ kinds: [pythonKind], app: pyApp(), operation: operation({ step: 'build' }) }),
      view({ kinds: [pythonKind], app: pyApp(), operation: operation({ state: 'succeeded', step: 'done' }) }),
    ], { deploy: accepted(operation()) });
    await press(catalogues.tr['runtime.redeploy']);
    const build = globalThis.operationSteps.flat().find((step) => step.id === 'build');
    assert.ok(build && build.label.includes('birkaç dakika'), JSON.stringify(build));
    assert.equal(build.label[0], 'P');
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done' }]);
  } finally { await unmount(); delete globalThis.programT; delete globalThis.programLocale; }
});

test('A1: Start, Stop and Restart run in the window too: Start waits until the program answers, then ends "Completed"', async () => {
  const stopped = program({ state: 'stopped', status: { ...running, unit: { present: true, active: false, enabled: false }, serving: false } });
  await mount([
    view({ app: stopped }),
    view({ app: program({ starting: true }) }),
    view({ app: program() }),
  ], { control: () => Response.json({ state: 'running' }) });
  try {
    await press('runtime.start');
    assert.deepEqual(posts().map((r) => r.body), [{ action: 'start' }]);
    assert.deepEqual(globalThis.operationSteps.at(-1).map((s) => `${s.id}:${s.state}`), ['restart:done', 'listen:done']);
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done' }]);
  } finally { await unmount(); }
  // A Restart after which the program loops ends with that state's words.
  await mount([view(), view({ app: program({ states: ['restart_loop'], status: { ...running, unit: { present: true, active: false, enabled: true }, serving: false } }) })],
    { control: () => Response.json({ state: 'running' }) });
  try {
    await press('runtime.restart');
    const end = globalThis.operationEnds[0];
    assert.equal(end.state, 'failed');
    assert.ok(end.reason.includes('runtime.state.restart_loop') && end.reason.includes('runtime.visitors.down'), end.reason);
  } finally { await unmount(); }
  await mount([view()], { control: () => Response.json({ state: 'stopped' }) });
  try {
    await press('runtime.stop');
    assert.deepEqual(globalThis.operationSteps.at(-1).map((s) => `${s.id}:${s.state}`), ['stop:done']);
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done', message: undefined }]);
  } finally { await unmount(); }
});

test('B6: a failed deploy whose problem the program\'s state also names is ONE box', async () => {
  // The owner's screen: the state's box and the operation's box, with the same four lines.
  await mount([view({ app: program({ state: 'failed', states: ['health_failing'], status: { ...running, health: { checked: true, status: 503, ok: false } } }), operation: failedHealth() })]);
  try {
    const said = text();
    assert.equal(said.split('runtime.state.health_failing{').length - 1, 1, said);
    assert.equal(said.split('runtime.label.who').length - 1, 1, said);
    assert.ok(said.includes('runtime.op.failed.verified_failure'), said);
  } finally { await unmount(); }
  // Another state beside it keeps its own box.
  await mount([view({ app: program({ state: 'failed', states: ['disk_full', 'health_failing'] }), operation: failedHealth() })]);
  try {
    const said = text();
    assert.equal(said.split('runtime.label.who').length - 1, 2, said);
    assert.equal(said.split('runtime.state.health_failing{').length - 1, 1, said);
  } finally { await unmount(); }
});

test('C8, D9: the Turkish card says the health failure in Turkish, names what visitors get now, and shows no English sentence of ours', async () => {
  for (const locale of ['tr', 'en']) {
    globalThis.programT = sayIn(locale);
    const say = sayIn(locale);
    try {
      // Deploy again: the site already points to the program.
      await mount([view({ app: program({ state: 'failed', states: ['health_failing'], status: { ...running, health: { checked: true, status: 503, ok: false } } }), operation: failedHealth() })]);
      try {
        const said = text();
        assert.ok(!said.includes('the program did not answer') && !said.includes('not switched') && !said.includes(say('runtime.serverSaid', { message: '' }).trim()), `${locale}: ${said}`);
        assert.ok(said.includes(say('runtime.state.health_failing', { path: '/health' })), `${locale}: ${said}`);
        assert.ok(said.includes(say('runtime.visitors.answer', { domain: 'example.com', status: '503' })), `${locale}: ${said}`);
        assert.ok(said.includes(say('runtime.state.health_failing.next', { path: '/health' })), `${locale}: ${said}`);
      } finally { await unmount(); }
      // A first deploy: the site still shows what it showed before.
      await mount([view({ project_type: 'php', app: program({ state: 'failed', deployed: false, published: false }), operation: failedHealth({ message: 'the program did not answer /health with a success or client status (HTTP 503), so the site was not switched to it' }) })]);
      try {
        const said = text();
        assert.ok(said.includes(say('runtime.visitors.before', { domain: 'example.com' })), `${locale}: ${said}`);
        assert.ok(!said.includes(say('runtime.visitors.answer', { domain: 'example.com', status: '503' })), `${locale}: ${said}`);
      } finally { await unmount(); }
    } finally { delete globalThis.programT; }
  }
  for (const locale of ['en', 'tr']) {
    for (const key of ['runtime.visitors.before', 'runtime.visitors.answer', 'runtime.visitors.down', 'runtime.visitors.rollback',
      'runtime.out.system', 'runtime.out.tool', 'runtime.op.step.stop', 'runtime.op.step.listen']) {
      assert.ok(catalogues[locale][key], `${locale} ${key}`);
    }
  }
});

test('C8: what is not our sentence is labelled as what it is; the system\'s own message is the administrator\'s', async () => {
  const systemctl = operation({ state: 'failed', step: 'restart', class: 'verified_failure', reason: 'systemctl', message: 'systemctl restart celikrt-7.service: exit status 1: Job failed',
    output: 'systemctl restart celikrt-7.service: exit status 1: Job failed', output_from: 'system' });
  for (const admin of [false, true]) {
    await mount([view({ app: program({ state: 'failed' }), operation: systemctl })], {}, { isAdmin: admin });
    try {
      const said = text();
      assert.ok(said.includes('runtime.reason.systemctl'), said);
      assert.equal(said.includes('runtime.out.system{"message":"systemctl restart'), admin, said);
      assert.ok(!said.includes('runtime.serverSaid'), said);
    } finally { await unmount(); }
  }
  const pip = operation({ state: 'failed', step: 'build', class: 'verified_failure', reason: 'build_failed', message: 'pip stopped with an error (exit-code); the running app was not changed. pip: ERROR: No matching distribution',
    output: 'ERROR: No matching distribution', output_from: 'tool' });
  await mount([view({ kinds: [pythonKind], app: program({ kind: 'python', python: { callable: 'main:app', server: 'asgi', workers: 2 }, state: 'failed' }), operation: pip })]);
  try {
    const said = text();
    assert.ok(said.includes('runtime.out.tool{"message":"ERROR: No matching distribution"}'), said);
    assert.ok(!said.includes('pip stopped with an error'), said);
    // It stopped at the build, before anything that runs was restarted.
    assert.ok(said.includes('runtime.visitors.before'), said);
  } finally { await unmount(); }
});

test('A3: a deploy whose answer was lost is followed by reading, never sent again; Remove follows the removal\'s steps to the end', async () => {
  await mount([
    view(),
    view({ operation: operation({ step: 'proof' }) }),
    view({ operation: operation({ state: 'succeeded', step: 'done' }) }),
  ], { deploy: () => { throw new TypeError('network'); } });
  try {
    await press('runtime.redeploy');
    assert.equal(posts().length, 1);
    assert.deepEqual(globalThis.operationEnds, [{ state: 'done' }]);
  } finally { await unmount(); }
  globalThis.confirm = () => true;
  try {
    await mount([
      view(),
      view({ operation: operation({ kind: 'remove', step: 'unpublish' }) }),
      view({ app: null, operation: null }),
    ], { remove: accepted(operation({ kind: 'remove', step: 'unpublish' })) });
    try {
      await press('runtime.remove');
      assert.equal(posts().length, 1);
      assert.deepEqual(globalThis.operationSteps.at(-1).map((s) => `${s.id}:${s.state}`), ['unpublish:done', 'remove:done']);
      assert.deepEqual(globalThis.operationEnds, [{ state: 'done' }]);
    } finally { await unmount(); }
  } finally { delete globalThis.confirm; }
});
