// The customer's Programs tab after alpha.160 (6 Dec 2026, the lab's D1, D2
// and review N1/N4). A notice somebody else clears (the administrator offers
// the kind again) stayed until the person pressed Refresh; the Save answer
// named the kind in English and offered "See my plan" for what only the
// administrator can do; a held program's card said it "can still be started";
// the Python path still said "uploaded programs". The real DomainRuntimeApps
// is mounted (shared layer); its slow automatic read is recorded, so the test
// runs it without waiting.
//
// Programlar sekmesi: başkasının kaldıracağı uyarı görünürken sekme yavaşça
// kendiliğinden okur; Kaydet yanıtı türü arayüzün dilinde adlandırır ve
// yalnız yöneticinin yapabileceği işte "Planıma bak" sunmaz.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { apiErrorURL, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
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
  // globalThis.programT: a test that reads the real words sets it.
  const i18n = { t: (key, vars) => (globalThis.programT ? globalThis.programT(key, vars) : vars ? key + JSON.stringify(vars) : key), locale: 'en' };
  export const useI18n = () => i18n;
  export const useNavigate = () => () => true;
  // As the real one: the administrator reads "admin" and its button, anyone else "fallback".
  export const AdminInstallLink = (props) => globalThis.programAdmin
    ? React.createElement(React.Fragment, null, props.admin, props.to ? React.createElement('button', { 'data-admin-step': props.to }, props.label) : null)
    : (props.fallback ?? null);
  export const showToast = () => {};
  export const RuntimeAppRisk = () => null;
  export const formatDateTime = (value) => String(value);
  let n = 0;
  export const newOperationID = () => 'op-test-' + String(++n).padStart(4, '0');
`);
// The automatic reads, recorded: what is read, how often, whether stopped.
const reads = dataModule(`
  export const startVisibleReads = (read, everyMs) => {
    const entry = { read, everyMs, stopped: false };
    (globalThis.programReads ??= []).push(entry);
    return () => { entry.stopped = true; };
  };
`);
const shared = sharedLayer(stub);
const { DomainRuntimeApps } = await import(shared.compile('components/DomainRuntimeApps.tsx', { '/lib/runtimeApps': shared.compile('lib/runtimeApps.ts'), '/visibleReads': reads }));
const apiError = await import(apiErrorURL);

const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: [] };
const limits = { memory_mb: 512, cpu_percent: 100, tasks_max: 256 };
const programKind = (extra = {}) => ({
  kind: 'program', implemented: true, offering_id: 'runtime:program', offered: true, permission_granted: true, held: false, risk, limits,
  accepted_level: 'full', accepted_gaps: [], jit_granted: true, ...extra,
});
const pythonKind = (extra = {}) => ({
  kind: 'python', implemented: true, offering_id: 'component:python:3.12', offered: true, permission_granted: true, held: false, risk, limits,
  accepted_level: 'full', accepted_gaps: [], python: { minor: '3.12', ready: true, max_workers: 4, source_builds: false }, ...extra,
});
const view = (extra = {}) => ({
  domain: 'example.com', suspended: false, has_site: true, project_type: 'runtime_app', certificate: true, disk_full: false,
  sandbox: { known: true, level: 'full', gaps: [] }, kinds: [programKind()], app: null, operation: null, port_range: [30000, 34999], ...extra,
});
const program = (extra = {}) => ({
  id: 7, kind: 'program', entry: 'server', args: [], health_path: '/', port: 30001, state: 'stopped', deployed: true,
  url: 'https://example.com/', folder: '/x/app', upload_dir: 'app/bin', unit: 'celikrt-7.service',
  env: [], status: null, states: [], created_at: '2026-12-05 10:00:00', jit: false, ...extra,
});

let tree;
let answer;
const settle = () => new Promise((resolve) => setTimeout(resolve, 15));
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
const textOf = (node) => (typeof node === 'string' ? node : (node.children ?? []).map(textOf).join(''));
const buttonNamed = (key) => tree.root.findAll((node) => node.type === 'button' && textOf(node).includes(key))[0];
const active = () => (globalThis.programReads ?? []).filter((entry) => !entry.stopped);
let gets = 0;
async function mount(first, isAdmin = false) {
  answer = first;
  gets = 0;
  globalThis.programReads = [];
  globalThis.document = { visibilityState: 'visible', addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = async (input, init) => {
    if (init?.method && init.method !== 'GET') throw new Error('a change was sent: ' + init.method + ' ' + input);
    gets++;
    return Response.json(answer());
  };
  await act(async () => { tree = Renderer.create(React.createElement(DomainRuntimeApps, { domainId: 41, domainName: 'example.com', isAdmin })); });
  await act(async () => { await settle(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  delete globalThis.document;
}

test('C9: while the administrator\'s notice stands the tab reads again slowly by itself; after the offer the notice goes and Deploy opens', async () => {
  const stale = programKind({ offered: false, refused_by: 'administrator', grantor: 'the administrator' });
  await mount(() => view({ kinds: [stale], app: program({ states: ['not_offered'] }) }));
  try {
    assert.ok(text().includes('runtime.state.not_offered{'), text());
    assert.equal(buttonNamed('runtime.redeploy')?.props.disabled, true);
    const slow = active();
    assert.equal(slow.length, 1, 'no slow read while the notice stands');
    assert.ok(slow[0].everyMs >= 15000 && slow[0].everyMs <= 30000, 'not a slow fixed pace: ' + slow[0].everyMs);
    const before = gets;
    // The administrator offers it again; the next slow read sees it.
    answer = () => view({ kinds: [programKind()], app: program({ states: [] }) });
    await act(async () => { await slow[0].read(); await settle(); });
    assert.equal(gets, before + 1, 'the slow read is one read');
    assert.ok(!text().includes('runtime.state.not_offered'), 'the notice stayed: ' + text());
    assert.equal(buttonNamed('runtime.redeploy')?.props.disabled, false, 'Deploy did not open by itself');
    assert.equal(active().length, 0, 'the slow read goes on with nothing to wait for');
  } finally { await unmount(); }
});

test('C9: no slow read where only the person acts, and the waits before a program exists are read again too', async () => {
  // Only the person acts (the program file is missing): nothing to wait for.
  await mount(() => view({ app: program({ states: ['entry_missing'] }) }));
  try {
    assert.equal(active().length, 0);
  } finally { await unmount(); }
  // Before a program exists: Python not installed by the administrator yet.
  await mount(() => view({ kinds: [pythonKind({ python: { minor: '3.12', ready: false, code: 'not_installed', max_workers: 4, source_builds: false } })] }));
  try {
    assert.ok(text().includes('runtime.python.missing{"why":"runtime.python.why.not_installed"}'), text());
    assert.equal(active().length, 1);
    assert.ok(active()[0].everyMs >= 15000);
  } finally { await unmount(); }
});

test('N1: a held program\'s card does not say it can still be started; N4: the Python path names Python apps', async () => {
  const stale = programKind({ offered: false, refused_by: 'administrator', grantor: 'the administrator', held: true });
  await mount(() => view({ kinds: [stale], app: program({ states: ['held', 'not_offered'] }) }));
  try {
    const said = text();
    assert.ok(said.includes('runtime.state.not_offered{') && !said.includes('runtime.state.keeps'), said);
    assert.ok(said.includes('runtime.state.held{') && said.includes('"kind":"runtime.admin.kind.program"'), said);
  } finally { await unmount(); }
  await mount(() => view({ kinds: [pythonKind({ held: true })] }));
  try {
    const said = text();
    assert.ok(said.includes('runtime.block.held{"kind":"runtime.admin.kind.python"}'), said);
    assert.ok(!said.includes('runtime.admin.kind.program'), said);
  } finally { await unmount(); }
  for (const [words, locale] of [[enScreens, 'en'], [trScreens, 'tr']]) {
    for (const key of ['runtime.block.held', 'runtime.block.notGranted', 'runtime.block.sandboxReduced', 'runtime.closed.administrator', 'runtime.closed.reseller',
      'runtime.closed.subscription', 'runtime.closed.add_on', 'runtime.state.held', 'runtime.state.sandbox_reduced', 'adminNext.runtime.held', 'adminNext.runtime.notOffered',
      'adminNext.runtime.notGranted', 'adminNext.runtime.sandboxReduced']) {
      assert.match(words[key], /^\{kind\}/, `${locale} ${key}`);
      assert.doesNotMatch(words[key], /uploaded program|yüklenen program|\{gaps\}/i, `${locale} ${key}`);
    }
  }
});

test('B6: a program waiting for an accepted sandbox names what is missing in words, once, never by its code', async () => {
  const reduced = { known: true, level: 'reduced', gaps: ['bpf_missing'] };
  // alpha.169 lab (S5): the gaps are said in the server's terms, so to the administrator only.
  await mount(() => view({ sandbox: reduced, app: program({ states: ['sandbox_reduced'] }) }), true);
  try {
    const said = text();
    assert.ok(said.includes('runtime.state.sandbox_reduced{'), said);
    assert.equal(said.split('svcapps.sandbox.gap.bpf_missing').length - 1, 1, said);
    assert.ok(!said.includes('svcapps.sandbox.gapMore'), 'the whole warning is repeated: ' + said);
    assert.ok(!/"gaps":|bpf_missing[^.]/.test(said.replace('svcapps.sandbox.gap.bpf_missing', '')), said);
  } finally { await unmount(); }
  // A customer reads the state's own words, no gap (the risk sheet's plain
  // sentence is tested in lab-words-a169.test.mjs).
  await mount(() => view({ sandbox: reduced, app: program({ states: ['sandbox_reduced'] }) }));
  try {
    const said = text();
    assert.ok(said.includes('runtime.state.sandbox_reduced{'), said);
    assert.ok(!said.includes('bpf_missing'), said);
  } finally { await unmount(); }
});

test('C10: the Save answer while the kind is not offered on the server: the kind in the reader\'s language, no plan button, no "choose one"', async () => {
  const { en: enShell } = await import(new URL('../src/i18n/en.ts', import.meta.url).href);
  const { tr: trShell } = await import(new URL('../src/i18n/tr.ts', import.meta.url).href);
  const fill = (s, vars) => String(s).replace(/\{(\w+)\}/g, (all, name) => (vars && vars[name] !== undefined ? String(vars[name]) : all));
  const refusal = { message: 'Nothing was changed: this server does not offer uploaded programs just now.', code: 'NOT_OFFERED', reason: 'server',
    vars: { item: 'runtime:program', name: 'uploaded programs', grantor: 'the administrator' } };
  for (const [catalogue, locale] of [[{ ...enShell, ...enScreens }, 'en'], [{ ...trShell, ...trScreens }, 'tr']]) {
    const t = (key, vars) => (catalogue[key] !== undefined ? fill(catalogue[key], vars) : key);
    const said = apiError.apiErrorText(refusal, t);
    assert.ok(said.includes('“' + catalogue['runtime.admin.kind.program'] + '”'), `${locale}: ${said}`);
    assert.doesNotMatch(said, /Choose one|choose one|uploaded programs”|Sunulan birini seçin/, `${locale}: ${said}`);
    assert.equal(apiError.apiErrorActionLabel(refusal, t), '', `${locale}: a button is offered`);
    // Python apps by their item, too.
    const python = apiError.apiErrorText({ ...refusal, vars: { ...refusal.vars, item: 'component:python:3.12', name: 'Python apps' } }, t);
    assert.ok(python.includes('“' + catalogue['runtime.admin.kind.python'] + '”'), `${locale}: ${python}`);
  }
  // The other layers keep their grammar fixed (a plural kind: "do not include").
  assert.match(enScreens['err.NOT_OFFERED.reseller'], /rights do not include \{name\}/);
  assert.match(enScreens['err.NOT_OFFERED.subscription'], /rights do not include \{name\}/);
});

// 12 (the owner on his server, 6 Dec 2026: what does "offer again" mean?): the
// notice of a kind the server does not offer, or whose offer is stale, says in
// the reader's language why it waits, who acts, the place and the button's own
// words, and that work resumes by itself. A customer passes the words on and
// gets no button; the administrator gets "Open Catalog management" beside them.
test('12: the not-offered notice names the place and the button, once, in EN and TR; only the administrator gets a button', async () => {
  const { en: enShell } = await import(new URL('../src/i18n/en.ts', import.meta.url).href);
  const { tr: trShell } = await import(new URL('../src/i18n/tr.ts', import.meta.url).href);
  const fill = (s, vars) => String(s).replace(/\{(\w+)\}/g, (all, name) => (vars && vars[name] !== undefined ? String(vars[name]) : all));
  const count = (haystack, needle) => haystack.split(needle).length - 1;
  try {
    for (const [catalogue, locale] of [[{ ...enShell, ...enScreens }, 'en'], [{ ...trShell, ...trScreens }, 'tr']]) {
      globalThis.programT = (key, vars) => (catalogue[key] !== undefined ? fill(catalogue[key], vars) : key);
      for (const [kindOf, name] of [[programKind, catalogue['runtime.admin.kind.program']], [pythonKind, catalogue['runtime.admin.kind.python']]]) {
        const closed = kindOf({ offered: false, refused_by: 'administrator', grantor: 'the administrator' });
        const place = `${catalogue['nav.addons']} → ${catalogue['addons.admin.catalogTab']} → ${name}`;
        const button = '“' + catalogue['runtime.admin.offer'] + '”';
        for (const admin of [false, true]) {
          globalThis.programAdmin = admin;
          await mount(() => view({ kinds: [closed], app: program({ kind: closed.kind, states: ['not_offered'] }) }));
          try {
            const said = text();
            const who = `${locale} ${closed.kind} ${admin ? 'administrator' : 'customer'}`;
            assert.equal(count(said, place), 1, `${who}: the place once: ${said}`);
            assert.equal(count(said, button), 1, `${who}: the button's words once: ${said}`);
            assert.ok(said.includes(fill(catalogue['runtime.state.not_offered.resume'], {})), `${who}: ${said}`);
            assert.match(catalogue['runtime.state.not_offered.resume'], locale === 'en' ? /by themselves/ : /kendiliğinden/);
            assert.doesNotMatch(said, /offer this kind again|yeniden sunmasını|yeniden sunun/, `${who}: ${said}`);
            const steps = tree.root.findAll((node) => node.type === 'button' && node.props['data-admin-step']);
            if (admin) {
              assert.equal(steps.length, 1, `${who}: one action`);
              assert.equal(steps[0].props['data-admin-step'], '/addons?view=catalog');
              assert.equal(textOf(steps[0]), catalogue['adminNext.openCatalog']);
            } else {
              assert.equal(steps.length, 0, `${who}: a button for someone who cannot act`);
            }
          } finally { await unmount(); }
        }
      }
    }
  } finally {
    delete globalThis.programT;
    delete globalThis.programAdmin;
  }
});
