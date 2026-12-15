// Catalog management after alpha.160 (6 Dec 2026, the owner's screens and the
// lab's D3). The warning that this server's sandbox is reduced (no BPF) stood
// five times, each time in full; a kind read "accepted: bpf_missing"; the
// Turkish Python line carried the server's English reason; the stale notice of
// Python apps spoke of "programs". The real AdminRuntimeApps and
// RuntimeAppRisk are mounted with the real English and Turkish words.
//
// Katalog yönetimi: eksik koruma uyarısı bir kez ve tam; her tür kısa bir
// satır ve kabul kutusu; ham kod yok; Python satırı arayüzün dilinde bütün;
// eskiyen teklif uyarısı türünü adlandırır.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, mailBlockURL, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const { en: enShell } = await import(new URL('../src/i18n/en.ts', import.meta.url).href);
const { tr: trShell } = await import(new URL('../src/i18n/tr.ts', import.meta.url).href);
const catalogues = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const fill = (text, vars) => String(text).replace(/\{(\w+)\}/g, (all, name) => (vars && vars[name] !== undefined ? String(vars[name]) : all));
const read = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');

const sources = ['AdminRuntimeApps.tsx', 'RuntimeAppRisk.tsx'].map((file) => read('components/' + file)).join('\n');
const icons = new Set(['AlertTriangle']);
for (const match of sources.matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
  for (const name of match[1].split(',')) if (name.trim()) icons.add(name.trim());
}
const stub = dataModule(`import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const fill = ${fill.toString()};
  export const useI18n = () => ({ locale: globalThis.catalogLocale, t: (key, vars) => {
    const text = globalThis.catalogWords[key];
    return text === undefined ? key : fill(text, vars);
  } });
  export const useNavigate = () => () => true;
  export const showToast = () => {};
`);
const shared = sharedLayer(stub);
const own = { '/lib/runtimeApps': shared.compile('lib/runtimeApps.ts') };
own['/RuntimeAppRisk'] = shared.compile('components/RuntimeAppRisk.tsx', own);
const { AdminRuntimeApps } = await import(shared.compile('components/AdminRuntimeApps.tsx', own));
const mailBlock = await import(mailBlockURL);

const risk = { can_do: ['any_code'], blocked: ['mail_ports'], network: ['https_only'], remains: ['reduced_level'] };
const limits = { memory_mb: 512, cpu_percent: 100, tasks_max: 256 };
// The program is offered with the reduced sandbox accepted. Python apps:
// `missing` - the server's Python has no venv module and their offer is
// stale (the lab's D3); otherwise ready and not offered yet, so their block
// shows the acceptance box.
const kinds = (missing) => [
  { kind: 'program', offering_id: 'runtime:program', implemented: true, risk, risk_digest: 'p1', offered: true, offer_stale: false, held: false,
    limits, accepted_level: 'reduced', accepted_gaps: ['bpf_missing'], level_gap: false, apps: 1, running: 1 },
  { kind: 'python', offering_id: 'component:python:3.12', implemented: true, risk, risk_digest: 'y1', offered: missing, offer_stale: missing, held: false,
    limits, accepted_level: 'full', accepted_gaps: [], level_gap: false, apps: 0, running: 0,
    python: missing
      ? { minor: '3.12', ready: false, code: 'venv_module', detail: 'Python’s venv module is not installed (python3.12-venv); the administrator installs Python in Components', packages: ['python3.12-venv'], max_workers: 4, source_builds: false }
      : { minor: '3.12', ready: true, max_workers: 4, source_builds: false } },
];
const page = (sandboxGaps, missing = false) => ({ kinds: kinds(missing), sandbox: { known: true, level: 'reduced', gaps: sandboxGaps }, port_range: [30000, 34999] });

const settle = () => new Promise((resolve) => setTimeout(resolve, 15));
const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
async function mount(locale, answer) {
  globalThis.catalogLocale = locale;
  globalThis.catalogWords = catalogues[locale];
  globalThis.document = { visibilityState: 'visible', addEventListener() {}, removeEventListener() {} };
  globalThis.fetch = async () => Response.json(answer);
  let tree;
  await act(async () => { tree = Renderer.create(React.createElement(AdminRuntimeApps)); });
  await act(async () => { await settle(); });
  return tree;
}
const count = (text, part) => text.split(part).length - 1;

test('B5/B6: the kinds do not repeat the whole warning; each says in one line that it applies; no raw code', async () => {
  for (const locale of ['en', 'tr']) {
    const words = catalogues[locale];
    const tree = await mount(locale, page(['bpf_missing']));
    try {
      const text = walk(tree.toJSON());
      // The rest of the warning (what still holds, who acts) stands once,
      // in the sandbox panel above, never in a kind's block.
      assert.equal(count(text, words['svcapps.sandbox.gapMore.bpf_missing']), 0, `${locale}: a kind repeats the whole warning`);
      assert.equal(count(text, words['runtime.sandbox.reducedAbove']), 2, `${locale}: each kind's short line`);
      assert.equal(count(text, words['runtime.sandbox.reduced']), 0, `${locale}: a kind lists the gaps again`);
      // The acceptance box still names the rule (the program needs no new
      // offer; the Python apps' stale offer shows the box). 10 Dec 2026: the
      // port-bind rule only; the address block holds without BPF.
      const box = words['runtime.admin.acceptGap'].replace('{gap}', words['svcapps.sandbox.gap.bpf_missing']);
      assert.ok(text.includes(box), `${locale}: the acceptance box does not name the rule`);
      assert.match(words['svcapps.sandbox.gap.bpf_missing'], locale === 'en' ? /own inside port\.$/ : /iç portunda dinlemesini sağlayan kural\.$/);
      assert.doesNotMatch(words['svcapps.sandbox.gap.bpf_missing'], /metadata|üst veri/);
      // Plain words for what was accepted; no code anywhere.
      assert.ok(text.includes(words['runtime.admin.acceptedReduced']), `${locale}: the accepted level is not said`);
      assert.doesNotMatch(text, /bpf_missing|nft_cgroup_missing|venv_module|component_state_/, `${locale}: a raw code is shown`);
    } finally {
      await act(async () => tree.unmount());
    }
  }
});

test('B7: the Python line is whole in Turkish, by the server\'s code, with the install action where it cures', async () => {
  const tree = await mount('tr', page(['bpf_missing'], true));
  try {
    const block = tree.root.find((node) => node.props['data-runtime-python-missing'] !== undefined);
    const line = walk(block);
    const words = catalogues.tr;
    assert.ok(line.includes(fill(words['runtime.admin.python.missing'], { why: words['runtime.python.why.venv_module'] })), line);
    assert.ok(line.includes(words['runtime.admin.python.install']), line);
    assert.doesNotMatch(line, /the administrator|is not installed|Components\b/, 'an English sentence inside the Turkish line: ' + line);
  } finally {
    await act(async () => tree.unmount());
  }
  for (const code of ['os_unsupported', 'not_installed', 'other_python', 'binary_missing', 'venv_module', 'no_pins', 'unread']) {
    assert.ok(catalogues.en['runtime.python.why.' + code] && catalogues.tr['runtime.python.why.' + code], code);
    assert.notEqual(catalogues.en['runtime.python.why.' + code], catalogues.tr['runtime.python.why.' + code], code);
  }
  // The Go side names the same seven codes.
  assert.match(readFileSync(new URL('../../internal/siteruntime/python.go', import.meta.url), 'utf8'),
    /PythonWhyCodes = \[\]string\{PythonWhyOS, PythonWhyAbsent, PythonWhyOther, PythonWhyBinary, PythonWhyVenv, PythonWhyNoPins, PythonWhyUnread\}/);
});

test('B8: the stale notice names its kind; Python apps are not called programs', async () => {
  for (const locale of ['en', 'tr']) {
    const words = catalogues[locale];
    const tree = await mount(locale, page([], true));
    try {
      const python = tree.root.find((node) => node.props['data-runtime-kind'] === 'python');
      const text = walk(python);
      assert.ok(text.includes(fill(words['runtime.admin.offerStale'], { kind: words['runtime.admin.kind.python'] })), `${locale}: ${text}`);
      assert.doesNotMatch(words['runtime.admin.offerStale'], /program/, `${locale}: the notice speaks of programs`);
    } finally {
      await act(async () => tree.unmount());
    }
  }
});

test('B5: where the whole warning stands, its text is the first sentence and the rest together', () => {
  const t = (key) => catalogues.en[key] ?? key;
  const whole = mailBlock.sandboxGapText('bpf_missing', t, true);
  assert.equal(whole, catalogues.en['svcapps.sandbox.gap.bpf_missing'] + ' ' + catalogues.en['svcapps.sandbox.gapMore.bpf_missing']);
  assert.equal(mailBlock.sandboxGapText('bpf_missing', t, false), catalogues.en['svcapps.sandbox.gap.bpf_missing']);
  assert.equal(mailBlock.sandboxGapText('nft_cgroup_missing', t, true), catalogues.en['svcapps.sandbox.gap.nft_cgroup_missing']);
  // The sandbox panel above the kinds is the one place with the whole text.
  assert.match(read('components/AdminServiceApps.tsx'), /sandbox\.gaps\.map\(\(gap\) => <li key=\{gap\}>\{sandboxGapText\(gap, t, true\)\}<\/li>\)/);
  // 11 Dec 2026 (fix round 2): the notes stand beside the gaps at either level, with the address
  // and the container manager they name.
  assert.match(read('components/AdminServiceApps.tsx'), /sandboxNoteText\(note, t, sandbox\.resolver_in_block, sandbox\.container\)/);
  assert.match(read('components/AdminRuntimeApps.tsx'), /<RuntimeAppRisk risk=\{risk\} limits=\{kind\.limits\} sandbox=\{sandbox\} sandboxAbove admin \/>/);
});
