import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { signedInPartGraph, staticPartModuleReach, SIGNED_IN_PART_MODULES } from '../scripts/signed-in-part.mjs';

// The signed-in part's rule in the bundle budget (19 December 2026): a file is
// counted in the part only when the part's own module imports it statically and
// nothing fetched without the part loads it; a route is measured beyond the part
// only when everything that can fetch it is loaded after the part; the part is
// fetched in one place, the boot path; a part fetched without it must not import
// one of its modules. Manifests below are small fixtures in Vite's shape.
//
// Oturum bölümünün bütçe kuralı; küçük manifest örnekleriyle sınanır.

const entry = (extra = {}) => ({ file: 'assets/app.js', src: 'index.html', isEntry: true, imports: ['_ui.js'], dynamicImports: ['src/SignedIn.tsx'], ...extra });
const chunk = (file, extra = {}) => ({ file, ...extra });
const dynamic = (src, file, extra = {}) => ({ file, src, isDynamicEntry: true, ...extra });

const healthy = () => ({
  'index.html': entry({ dynamicImports: ['src/SignedIn.tsx', 'src/components/SuspendedScreen.tsx'] }),
  '_ui.js': chunk('assets/ui.js'),
  'src/SignedIn.tsx': dynamic('src/SignedIn.tsx', 'assets/SignedIn.js', { imports: ['_ui.js', '_ComponentOperation.js', '_ServerSetupGate.js'], dynamicImports: ['src/components/Dashboard.tsx', 'src/components/ServiceList.tsx'] }),
  '_ComponentOperation.js': chunk('assets/ComponentOperation.js', { imports: ['_ui.js'], dynamicImports: ['src/components/OperationOverlay.tsx'] }),
  '_ServerSetupGate.js': chunk('assets/ServerSetupGate.js', { imports: ['_ui.js', '_PasswordInput.js'] }),
  '_PasswordInput.js': chunk('assets/PasswordInput.js'),
  'src/components/Dashboard.tsx': dynamic('src/components/Dashboard.tsx', 'assets/Dashboard.js', { imports: ['_ComponentOperation.js', '_ServerSetupGate.js', '_ui.js'] }),
  'src/components/ServiceList.tsx': dynamic('src/components/ServiceList.tsx', 'assets/ServiceList.js', { imports: ['_ComponentOperation.js'], dynamicImports: ['src/components/ComponentDetail.tsx'] }),
  'src/components/ComponentDetail.tsx': dynamic('src/components/ComponentDetail.tsx', 'assets/ComponentDetail.js'),
  'src/components/OperationOverlay.tsx': dynamic('src/components/OperationOverlay.tsx', 'assets/OperationOverlay.js'),
  // Fetched without the part (the boot path's suspended screen); it shares a file with the part.
  'src/components/SuspendedScreen.tsx': dynamic('src/components/SuspendedScreen.tsx', 'assets/SuspendedScreen.js', { imports: ['_PasswordInput.js'] }),
});

test('a route fetched from the part is measured beyond it; a file the part shares with a part fetched without it is not counted in it', () => {
  const graph = signedInPartGraph(healthy(), { entryKey: 'index.html' });
  assert.deepEqual(graph.failures, []);
  assert.deepEqual([...graph.partFiles].sort(), ['assets/ComponentOperation.js', 'assets/ServerSetupGate.js', 'assets/SignedIn.js']);
  assert.deepEqual([...graph.afterPart].sort(), [
    'src/components/ComponentDetail.tsx', 'src/components/Dashboard.tsx', 'src/components/OperationOverlay.tsx', 'src/components/ServiceList.tsx',
  ]);
  assert.ok(!graph.afterPart.has('src/components/SuspendedScreen.tsx'), 'a part fetched from the boot path is measured as before');
  assert.ok(!graph.partFiles.has('assets/PasswordInput.js'), 'the suspended screen loads it without the part');
});

test('a route fetched without the part that imports one of its modules fails the check', () => {
  const manifest = healthy();
  manifest['src/components/SuspendedScreen.tsx'].imports.push('_ComponentOperation.js');
  const reached = (source) => (source === 'src/components/SuspendedScreen.tsx' ? ['src/components/ComponentOperation.tsx'] : []);
  const graph = signedInPartGraph(manifest, { entryKey: 'index.html', partModulesReachedBy: reached });
  assert.deepEqual(graph.failures, ['src/components/SuspendedScreen.tsx is fetched without the signed-in part but imports src/components/ComponentOperation.tsx statically']);
  assert.ok(!graph.partFiles.has('assets/ComponentOperation.js'), 'and the file is not counted in the part');
});

test('a route that can also be fetched from outside the part is measured beyond the boot path only', () => {
  const manifest = healthy();
  manifest['index.html'].dynamicImports.push('src/components/Dashboard.tsx');
  const graph = signedInPartGraph(manifest, { entryKey: 'index.html' });
  assert.ok(!graph.afterPart.has('src/components/Dashboard.tsx'));
  // Its static imports now load the provider and the gate outside the part: they are not counted in it.
  assert.deepEqual([...graph.partFiles], ['assets/SignedIn.js']);
  // A route fetched only from a file that something outside the part loads is not after the part either.
  const shared = healthy();
  shared['src/components/SuspendedScreen.tsx'].imports.push('_ServerSetupGate.js');
  shared['_ServerSetupGate.js'].dynamicImports = ['src/components/ComponentDetail.tsx'];
  shared['src/components/ServiceList.tsx'].dynamicImports = [];
  assert.ok(!signedInPartGraph(shared, { entryKey: 'index.html' }).afterPart.has('src/components/ComponentDetail.tsx'));
});

test('the part is fetched in one place, the boot path, and never statically', () => {
  const statically = healthy();
  statically['index.html'].imports.push('src/SignedIn.tsx');
  assert.ok(signedInPartGraph(statically, { entryKey: 'index.html' }).failures.some((line) => /index\.html imports src\/SignedIn\.tsx statically/.test(line)));
  assert.ok(signedInPartGraph(statically, { entryKey: 'index.html' }).failures.includes('src/SignedIn.tsx is on the boot path'));

  const elsewhere = healthy();
  elsewhere['src/components/SuspendedScreen.tsx'].dynamicImports = ['src/SignedIn.tsx'];
  assert.deepEqual(signedInPartGraph(elsewhere, { entryKey: 'index.html' }).failures, ['src/SignedIn.tsx is fetched by assets/SuspendedScreen.js, which is not on the boot path']);

  const missing = healthy();
  delete missing['src/SignedIn.tsx'];
  missing['index.html'].dynamicImports = [];
  assert.deepEqual(signedInPartGraph(missing, { entryKey: 'index.html' }).failures, ['src/SignedIn.tsx is not a lazily loaded part of the build']);
});

test('the source walk names the part modules a file reaches, and the screens fetched without the part reach none', () => {
  const reach = staticPartModuleReach(fileURLToPath(new URL('../', import.meta.url)));
  assert.deepEqual(reach('src/components/ServiceList.tsx'), ['src/components/ComponentOperation.tsx', 'src/components/Layout.tsx', 'src/components/ServerSetupGate.tsx']);
  for (const screen of ['src/components/SuspendedScreen.tsx', 'src/components/LicenseLockScreen.tsx', 'src/components/AccountLinkPage.tsx', 'src/components/SystemUpdateOperation.tsx', 'src/main.tsx']) {
    assert.deepEqual(reach(screen), [], screen);
  }
  assert.deepEqual(SIGNED_IN_PART_MODULES, ['src/SignedIn.tsx', 'src/components/Layout.tsx', 'src/components/ComponentOperation.tsx', 'src/components/ServerSetupGate.tsx']);
});

test('the budget script uses the rule and holds the part to its own ceiling; no other ceiling changed', () => {
  const script = readFileSync(new URL('../scripts/check-bundle-budget.mjs', import.meta.url), 'utf8');
  assert.match(script, /boot: \{ raw: 361 \* 1024, gzip: 112 \* 1024 \}/);
  assert.match(script, /route: \{ raw: 280 \* 1024, gzip: 80 \* 1024 \}/);
  assert.match(script, /signedIn: \{ raw: \d+ \* 1024, gzip: \d+ \* 1024 \}/);
  assert.match(script, /failures\.push\(\.\.\.signedIn\.failures\)/);
  assert.match(script, /if \(signedIn\.afterPart\.has\(key\)\) for \(const partFile of signedInFiles\) files\.delete\(partFile\)/);
  assert.match(script, /The signed-in part \(19 December 2026\)/);
  assert.match(script, /Oturum açılmış bölüm \(19 Aralık 2026\)/);
});
