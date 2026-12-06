import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enRuntimeAppsScreens as en } from '../src/i18n/screens/runtimeApps/en.ts';
import { trRuntimeAppsScreens as tr } from '../src/i18n/screens/runtimeApps/tr.ts';

// alpha.159, after its lab run on two servers (5 Dec 2026). The Programs tab:
// the Environment window's layout (the owner asked for it by name; the lab's
// shots showed a value box of about 135 px that cut `example-value-1` off and
// shrank when a row became changed, and a name box narrower than the value
// box on a phone); "Then: Then deploy again."; the upload steps' title said
// twice on a created program's card; and a paste that repeats the list's
// values counted as "replaced".
// alpha.159 laboratuvarından sonra Programlar sekmesinin düzeltmeleri.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const { RUNTIME_STATE_GUIDANCE } = await import(compileSource('lib/runtimeApps.ts', () => { throw new Error('runtimeApps.ts imports nothing'); }));

const icons = new Set(['AlertTriangle', 'Check', 'Copy', 'Eye', 'EyeOff', 'Info', 'Wand2', 'X']);
for (const match of read('../src/components/DomainRuntimeApps.tsx').matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
  for (const item of match[1].split(',')) if (item.trim()) icons.add(item.trim());
}
// The words: the key itself by default; the real catalogue where a test sets one.
const keys = (key, vars) => (vars ? key + JSON.stringify(vars) : key);
globalThis.__p159 = { t: keys };
const fill = (words) => (key, vars) => (words[key] === undefined ? key : String(words[key]).replace(/\{(\w+)\}/g, (all, name) => (vars?.[name] ?? all)));
const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const s = globalThis.__p159;
  export const useI18n = () => ({ t: (key, vars) => s.t(key, vars), locale: 'en' });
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

const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: ['mail_apis'] };
const limits = { memory_mb: 512, cpu_percent: 100, tasks_max: 256 };
const SECRET = 'KEPT-SECRET-0159';
const app = (extra = {}) => ({
  id: 7, kind: 'program', entry: 'server', args: [], health_path: '/', port: 30001, state: 'running', deployed: true,
  url: 'https://example.com/', folder: '/srv/app', upload_dir: 'app/bin', unit: 'celikrt-7.service',
  env: [{ key: 'API_TOKEN', value: SECRET, secret: true }, { key: 'MODE', value: 'prod', secret: false }, { key: 'API_URL', value: 'https://api.example.invalid/v1', secret: false }],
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
const rowOf = (key) => byData('data-runtime-env-row').find((n) => n.props['data-runtime-env-row'] === key);
async function mount(answer, words = keys) {
  requests.length = 0;
  globalThis.__p159.t = words;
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
  globalThis.__p159.t = keys;
  delete globalThis.document;
}
async function openEnv() {
  await act(async () => { button('runtime.env').props.onClick(); await settle(); });
}
async function paste(lines) {
  if (byData('data-runtime-env-paste').length === 0) await act(async () => { byData('data-runtime-env-paste-toggle')[0].props.onClick(); await settle(); });
  const box = tree.root.find((n) => n.type === 'textarea');
  await act(async () => { box.props.onChange({ target: { value: lines.join('\n') } }); await settle(); });
  await act(async () => { byData('data-runtime-env-paste-add')[0].props.onClick(); await settle(); });
  return byData('data-runtime-env-paste-result')[0];
}

// ---- Part A: the Environment window's layout -------------------------------

test('the name box has its own narrower size, the full row on a phone; the window is the wider dialog', async () => {
  const css = read('../src/index.css');
  // 14rem holds a 22-character name in the code font; below sm the full row.
  assert.match(css, /--field-key: 14rem;/);
  assert.match(css, /\.field-key \{ --field-width: 100%; \}\n@media \(min-width: 640px\) \{\n\s*\.field-key \{ --field-width: var\(--field-key\); \}/);
  assert.match(read('../src/components/ui.tsx'), /'2xl': 'max-w-4xl',/);
  assert.match(read('../src/components/DomainRuntimeApps.tsx'), /<Dialog id="runtime-env" [^>]*width="2xl"/);
  await mount(() => view());
  try {
    await openEnv();
    for (const key of ['API_TOKEN', 'MODE', 'API_URL']) {
      const line = rowOf(key).findAll((n) => n.props['data-runtime-env-line'] !== undefined)[0];
      const [name, value] = line.findAll((n) => n.type === 'input');
      assert.match(name.props.className, /\bfield-key\b/, key);
      assert.doesNotMatch(name.props.className, /\bfield-md\b/, key);
      assert.match(name.props.className, /\bshrink-0\b/, key);
      assert.match(value.props.className, /\bfield-full\b/, key);
    }
  } finally { await unmount(); }
});

test('the Changed mark keeps its place: unread and invisible on an unchanged row, shown and read on a changed one; the edge is always 2px', async () => {
  await mount(() => view());
  try {
    await openEnv();
    for (const key of ['API_TOKEN', 'MODE', 'API_URL']) {
      const row = rowOf(key);
      assert.match(row.props.className, /\bborder-l-2\b/, 'the leading edge would widen when the row changes');
      assert.equal(row.findAll((n) => n.props['data-changed-mark'] !== undefined).length, 0, key);
      const place = row.findAll((n) => typeof n.type === 'string' && n.props['data-changed-place'] !== undefined);
      assert.equal(place.length, 1, `${key}: the mark's place is not kept`);
      assert.match(place[0].props.className, /\binvisible\b/);
      assert.equal(place[0].props['aria-hidden'], true, 'a screen reader would read a mark that is not there');
    }
    const mode = tree.root.find((n) => n.type === 'input' && n.props.value === 'prod');
    await act(async () => { mode.props.onChange({ target: { value: 'staging' } }); await settle(); });
    const changed = rowOf('MODE');
    const mark = changed.findAll((n) => typeof n.type === 'string' && n.props['data-changed-mark'] !== undefined);
    assert.equal(mark.length, 1);
    assert.doesNotMatch(mark[0].props.className, /\binvisible\b/);
    assert.equal(mark[0].props['aria-hidden'], undefined);
    assert.equal(changed.findAll((n) => typeof n.type === 'string' && n.props['data-changed-place'] !== undefined).length, 0);
    // The same element, the same classes but one: the row's width does not move.
    const strip = (cls) => cls.replace(/\s*\binvisible\b/, '');
    const kept = rowOf('API_URL').findAll((n) => typeof n.type === 'string' && n.props['data-changed-place'] !== undefined)[0];
    assert.equal(strip(kept.props.className), mark[0].props.className);
    assert.equal(label(kept), label(mark[0]));
  } finally { await unmount(); }
});

// ---- B1: "Then: Then deploy again." ----------------------------------------

test('mounted, real words: no sentence in the "Then:" line starts with the label’s own word, in English and Turkish', async () => {
  const codes = Object.keys(RUNTIME_STATE_GUIDANCE);
  assert.ok(codes.length > 20, codes.join());
  for (const [words, first] of [[en, /^(Then|then)\b/], [tr, /^(Sonra|sonra)/]]) {
    const say = fill(words);
    await mount(() => view({ app: app({ states: codes }) }), say);
    try {
      const resume = say('runtime.label.resume');
      const lines = tree.root.findAll((n) => n.type === 'p' && n.children.length > 0 && typeof n.children[0] !== 'string' && n.children[0].type === 'span' && label(n.children[0]) === resume);
      assert.equal(lines.length, codes.length, 'one "Then:" line per state');
      for (const line of lines) {
        const sentence = label(line).slice(resume.length).trim();
        assert.ok(sentence.length > 0);
        assert.doesNotMatch(sentence, first, `${resume} ${sentence}`);
      }
      assert.ok(lines.some((line) => label(line).endsWith(say('runtime.state.not_listening.resume'))));
    } finally { await unmount(); }
  }
  assert.equal(en['runtime.state.not_listening.resume'], 'Deploy again.');
  assert.equal(tr['runtime.state.not_listening.resume'], 'Yeniden yayına alın.');
  // Only the screen's own words fill that line: no server sentence lands there.
  // 6 Dec 2026: the box and the progress window's ending say it, both from
  // the state's own words (guideWords).
  const source = read('../src/components/DomainRuntimeApps.tsx');
  assert.equal((source.match(/runtime\.label\.resume/g) ?? []).length, 2);
  assert.match(source, /\{t\('runtime\.label\.resume'\)\}<\/span> \{words\.resume\}/);
  assert.match(source, /`\$\{t\('runtime\.label\.resume'\)\} \$\{words\.resume\}`/);
});

// ---- B2: the upload steps' title once -------------------------------------

test('a created program’s card says “How to upload your program” once: the part’s own title, not again inside it', async () => {
  await mount(() => view({ app: app({ deployed: false, state: 'created', status: null }) }));
  try {
    const said = text().split('runtime.upload.title').length - 1;
    assert.equal(said, 1, text());
    const summary = tree.root.findAll((n) => n.type === 'summary').map(label);
    assert.ok(summary.includes('runtime.upload.title'), summary.join(' | '));
    assert.ok(text().includes('runtime.upload.step1'), 'the steps are still there');
  } finally { await unmount(); }
  // Before a program exists, the create form keeps its title above the steps.
  await mount(() => view({ app: null }));
  try {
    assert.equal(text().split('runtime.upload.title').length - 1, 1, text());
  } finally { await unmount(); }
});

// ---- B5: a paste that repeats the list ---------------------------------------

test('a paste of values already in the list: neither added nor replaced, and the sentence says how many were the same', async () => {
  await mount(() => view());
  try {
    await openEnv();
    // All the same.
    let result = await paste(['MODE=prod', 'API_URL=https://api.example.invalid/v1']);
    assert.ok(label(result).includes('runtime.env.pasteAllSame{"same":2}'), label(result));
    assert.equal(byData('data-changed-mark').length, 0, 'a row that did not change was marked changed');
    // Some the same: one new, one replaced, one the same.
    result = await paste(['MODE=staging', 'API_URL=https://api.example.invalid/v1', 'LOG_LEVEL=warn']);
    assert.ok(label(result).includes('runtime.env.pasteDoneSame{"added":1,"replaced":1,"same":1}'), label(result));
    assert.equal(rowOf('API_URL').findAll((n) => n.props['data-changed-mark'] !== undefined).length, 0);
    // None the same: the sentence of before, without the part.
    result = await paste(['MODE=prod']);
    assert.ok(label(result).includes('runtime.env.pasteDone{"added":0,"replaced":1}'), label(result));
    assert.equal(requests.filter((r) => r.method !== 'GET').length, 0, 'pasting sent something');
  } finally { await unmount(); }
});

test('a kept secret whose value the page does not hold counts as replaced when a value is pasted for it', async () => {
  await mount(() => view());
  try {
    await openEnv();
    const result = await paste([`API_TOKEN=${SECRET}`]);
    assert.ok(label(result).includes('runtime.env.pasteDone{"added":0,"replaced":1}'), label(result));
    assert.equal(rowOf('API_TOKEN').findAll((n) => n.props['data-changed-mark'] !== undefined).length, 1);
  } finally { await unmount(); }
});

test('the paste sentences, in both languages, with the same holes', () => {
  assert.equal(en['runtime.env.pasteDoneSame'], '{added} added, {replaced} replaced, {same} already the same. Check them, then press Save.');
  assert.equal(tr['runtime.env.pasteDoneSame'], '{added} eklendi, {replaced} değiştirildi, {same} zaten aynıydı. Kontrol edin, sonra Kaydet’e basın.');
  assert.equal(en['runtime.env.pasteAllSame'], 'All {same} were already in the list with the same value; nothing was changed.');
  assert.equal(tr['runtime.env.pasteAllSame'], '{same} değerin hepsi listede zaten aynı değerle vardı; hiçbir şey değiştirilmedi.');
});
