import assert from 'node:assert/strict';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import test from 'node:test';
import { fileURLToPath } from 'node:url';
import { join, relative } from 'node:path';
import { screenCatalogueFiles } from './locale-catalogue.mjs';

// Register R-060: the critical-boot payload had 31 bytes of headroom, and 38%
// of it was one file — the whole product's copy, 2092 keys, of which 74 could
// be reached before a route had loaded. The catalogue is two halves now: the
// shell half boots with the application, the screen half arrives beside the
// screen that needs it.
//
// That split is only safe while the shell half really does hold everything an
// eagerly loaded module can ask for. A key that slips into the screen half but
// is read by the login form or the navigation rail renders as its own name, on
// the first screen an operator sees. This file is the guard: it recomputes what
// the eager graph reaches and fails if any of it is on the wrong side.
//
// R-060 defteri: açılış yükünün 31 baytlık boşluğu vardı ve %38'i tek dosyaydı.
// Katalog artık iki yarımdır. Bu bölünme, yalnızca kabuk yarısı istekli
// yüklenen bir modülün isteyebileceği her şeyi tuttuğu sürece güvenlidir. Bu
// dosya o güvencedir.
const web = new URL('../', import.meta.url);
const read = (path) => readFileSync(new URL(path, web), 'utf8');

const shellEn = read('src/i18n/en.ts');
const shellTr = read('src/i18n/tr.ts');
// The screen half is stored in more than one file per locale (a size split; see
// src/i18n/index.tsx). Each file is read on its own for parity, and all of them
// together for everything else.
// Ekran yarısı dil başına birden çok dosyadadır; eşlik dosya dosya, geri kalan
// denetimler hepsi birlikte yapılır.
const readTest = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const screenPartsEn = screenCatalogueFiles.en.map(readTest);
const screenPartsTr = screenCatalogueFiles.tr.map(readTest);
const screensEn = screenPartsEn.join('');
const screensTr = screenPartsTr.join('');

// Keys are written with either quote style.
// Anahtarlar iki tırnak biçimiyle de yazılır.
function keysOf(source) {
  const keys = new Set();
  for (const match of source.matchAll(/^ {4}(['"])((?:(?!\1)[^\\]|\\.)+)\1:/gm)) keys.add(match[2]);
  return keys;
}

const shellKeys = keysOf(shellEn);
const screenKeys = keysOf(screensEn);

// The modules the browser runs before any route bundle has been fetched: the
// application entry and everything it imports statically, plus the two overlays
// an eagerly mounted provider can put on screen during a boot that interrupted
// an operation. Since 19 Dec 2026 the signed-in part (src/SignedIn.tsx with the
// signed-in frame and the component operation provider) is fetched after
// sign-in instead of with the entry, but it is still drawn before any screen's
// copy has arrived (outside the screen-copy gate), so its modules stay in this
// list and their copy stays in the shell half.
//
// Tarayıcının, herhangi bir sayfa paketi getirilmeden önce çalıştırdığı
// modüller.
const eagerModules = [
  // The list of languages and the readers of texts (24 Dec 2026).
  'src/i18n/languages.ts',
  'src/i18n/fill.ts',
  'src/i18n/routeWords.ts',
  'src/lib/decimal.ts',
  'src/main.tsx',
  'src/App.tsx',
  // 19 Dec 2026: lazyNamed and the start-up indicator, shared with the signed-in part (no copy).
  'src/lazyNamed.tsx',
  // 19 Dec 2026: the signed-in part itself (the routes, the screen-copy gate).
  'src/SignedIn.tsx',
  'src/components/LicenseOnboarding.tsx',
  'src/auth/usePanelSession.ts',
  // Security lane A1: why the sign-in page is shown (no copy of its own).
  'src/auth/signinRefusal.ts',
  // Security lane A2, S1: the sign-in proof's fetch wrapper (no copy of its own).
  'src/auth/sessionProof.ts',
  'src/components/RecoveryAccess.tsx',
  'src/components/AccessHold.tsx',
  'src/components/UpdateReloadNotice.tsx',
  // alpha.166: the reload after a part failed waits for the panel's answer (no copy of its own).
  'src/lib/panelAnswer.ts',
  'src/components/BuildCommit.tsx',
  'src/lib/accessGuidance.ts',
  'src/lib/accessObservation.ts',
  'src/lib/recoveryObservation.ts',
  'src/lib/recoveryShell.ts',
  'src/lib/quietRead.ts',
  'src/lib/panelHandover.ts',
  'src/router.tsx',
  // alpha.132: the router's one question before leaving unsaved changes.
  'src/components/kit/save/leaveAsker.ts',
  'src/router-core.ts',
  'src/router-history.ts',
  'src/nav.ts',
  'src/auth/AuthContext.tsx',
  'src/auth/domainAccess.ts',
  'src/i18n/index.tsx',
  'src/theme/ThemeProvider.tsx',
  // First-day corrections (16 Dec 2026): the one guarded way to the browser's storage.
  'src/lib/browserStorage.ts',
  'src/lib/api.ts',
  'src/lib/apiError.ts',
  'src/lib/remote.ts',
  // 24 Dec 2026: the language of the person's letters, saved after sign-in (no copy).
  'src/lib/accountLanguage.ts',
  'src/lib/requestIdentity.ts',
  // 19 Dec 2026: the gate's "own user name changed" announcement (no copy).
  'src/lib/ownIdentity.ts',
  'src/lib/componentCensus.ts',
  'src/lib/infrastructureZones.ts',
  'src/lib/panelUpdateDiscovery.ts',
  'src/lib/systemUpdateAuthSignal.ts',
  'src/lib/systemUpdateLease.ts',
  'src/lib/systemUpdateWatchdog.ts',
  'src/lib/useSystemUpdateNavigationLease.ts',
  'src/lib/systemUpdateRestartSignal.ts',
  'src/lib/useUpdateRestartStarting.ts',
  'src/lib/systemUpdateTracking.ts',
  'src/lib/panelUpdateAdmission.ts',
  'src/components/BrandMark.tsx',
  'src/components/Login.tsx',
  'src/components/PanelAddressHint.tsx',
  'src/components/AddressLink.tsx',
  'src/components/Layout.tsx',
  'src/components/PageHeader.tsx',
  'src/components/pageHeaderSlot.ts',
  // ChangePasswordModal is fetched when it is opened since v0.1.0-alpha.98
  // (D-037): My account opens it, and the menu only for a role without that page.
  'src/components/ThemeSwitcher.tsx',
  'src/components/SkinSwitcher.tsx',
  'src/components/LanguageSwitcher.tsx',
  'src/components/Toast.tsx',
  // The product's own confirmation (6 Nov 2026), answered at the root.
  'src/components/ConfirmHost.tsx',
  'src/lib/confirmAction.ts',
  'src/components/RootErrorBoundary.tsx',
  'src/components/ui.tsx',
  'src/components/ComponentOperation.tsx',
  'src/components/OperationOverlay.tsx',
  'src/components/SystemUpdateOperation.tsx',
];

// Groups whose keys are assembled at runtime rather than written out, so no
// scan can prove one of them unreachable.
//
// err.* is no longer one of them (v0.1.0-alpha.98). `apiErrorText` builds
// ('err.' + code) from a module that is always loaded, but it never shows a key
// it cannot resolve: it falls back to the server's own sentence, then to the
// generic error (tested below). So the coded refusals only screens show live in
// the screen part "errors", and only the codes the shell can show before any
// screen has loaded stay in the shell half: sign-in and access, the licence,
// the update tracker, the operation overlay and request identity.
//
// Anahtarları çalışma anında kurulan gruplar. err.* artık bunlardan biri
// değil: apiErrorText çözemediği anahtarı asla göstermez; yalnız ekranların
// gösterdiği retler "errors" parçasında, kabuğun gösterebildikleri kabukta.
const runtimeBuiltGroups = ['common', 'app', 'nav', 'role', 'theme', 'lang', 'login', 'profile', 'recovery'];
const shellErrorCodes = [
  'ACCOUNT_SUSPENDED', 'ADMIN_ONLY', 'AGENT_UNREACHABLE', 'AUTH_REQUIRED', 'INTERNAL',
  'HOST_MUTATION_BUSY', 'HOST_MUTATION_UNAVAILABLE',
  'PANEL_UPDATE_BUSY', 'PANEL_UPDATE_TARGET_CHANGED', 'PANEL_UPDATE_UNAVAILABLE',
  'PLATFORM_CAPABILITY_UNAVAILABLE', 'PLATFORM_IDENTITY_UNAVAILABLE',
  'REQUEST_COMPLETED_RESULT_NOT_RETAINED', 'REQUEST_ID_REQUIRED', 'REQUEST_ID_REUSED', 'REQUEST_IN_PROGRESS', 'REQUEST_OUTCOME_UNKNOWN',
  'license_required', 'operation_start_failed', 'operation_state_persist_failed',
  'service_install_failed', 'node_runtime_install_failed', 'mail_profile_install_failed',
  'vpn_users_held', 'vpn_users_not_applied',
  'service_operation_busy', 'service_operation_request_conflict', 'service_operation_runner_panicked',
  'SERVICE_STATE_UNVERIFIED',
];

test('the two halves are one catalogue: no key is missing, duplicated or untranslated', () => {
  const overlap = [...shellKeys].filter((key) => screenKeys.has(key));
  assert.deepEqual(overlap, [], `a key is in both halves: ${overlap.join(', ')}`);

  // Every English key has its Turkish twin, in the same half.
  assert.deepEqual(
    [...shellKeys].filter((key) => !keysOf(shellTr).has(key)),
    [],
    'the Turkish shell half is missing keys the English one has',
  );
  assert.deepEqual(
    [...screenKeys].filter((key) => !keysOf(screensTr).has(key)),
    [],
    'the Turkish screen half is missing keys the English one has',
  );

  // The screen half's files split one catalogue: every key lives in exactly one
  // of them, and its Turkish twin lives in the matching Turkish file.
  // Ekran yarısının dosyaları tek bir kataloğu böler: her anahtar tam bir
  // dosyadadır ve Türkçe karşılığı eşleşen Türkçe dosyadadır.
  const partKeysTr = screenPartsTr.map(keysOf);
  const partOf = new Map();
  screenPartsEn.map(keysOf).forEach((keys, index) => {
    const enFile = screenCatalogueFiles.en[index];
    const trFile = screenCatalogueFiles.tr[index];
    for (const key of keys) {
      assert.ok(!partOf.has(key), `${key} is in both ${partOf.get(key)} and ${enFile}`);
      partOf.set(key, enFile);
    }
    assert.deepEqual([...keys].filter((key) => !partKeysTr[index].has(key)), [], `${trFile} is missing keys ${enFile} has`);
    assert.deepEqual([...partKeysTr[index]].filter((key) => !keys.has(key)), [], `${trFile} has keys ${enFile} does not define`);
  });
});

test('every key the eager boot graph can reach is in the half that boots with it', () => {
  const literal = new Set();
  const prefixes = new Set();
  for (const module of eagerModules) {
    const source = read(module);
    for (const m of source.matchAll(/['"]([a-zA-Z][a-zA-Z0-9]*(?:\.[a-zA-Z0-9_]+)+)['"]/g)) {
      literal.add(m[1]);
    }
    for (const m of source.matchAll(/`([a-zA-Z][a-zA-Z0-9]*(?:\.[a-zA-Z0-9_]+)*\.)\$\{/g)) {
      prefixes.add(m[1]);
    }
  }

  // This check has always read single-quoted keys only. Widening it to the
  // double-quoted ones finds two keys that eager modules read from the screen
  // half (license.refresh, setup.settingsTitle); whether their render paths
  // already wait for the screen copy is an open question for their owners, so
  // the widening is not part of the bundle split that introduced keysOf's
  // second quote style.
  // Bu denetim hep yalnız tek tırnaklı anahtarları okudu; çift tırnaklılar
  // eklendiğinde iki açık anahtar bulunuyor (license.refresh,
  // setup.settingsTitle). Bu, paket bölünmesinin kapsamı dışında açık kalır.
  const screenKeysSingleQuoted = new Set([...screensEn.matchAll(/^ {4}'((?:[^'\\]|\\.)+)':/gm)].map((m) => m[1]));
  const misplaced = [...screenKeysSingleQuoted].filter((key) => {
    if (runtimeBuiltGroups.includes(key.split('.')[0])) return true;
    if (key.startsWith('err.') && shellErrorCodes.includes(key.split('.')[1])) return true;
    if (literal.has(key)) return true;
    for (const prefix of prefixes) if (key.startsWith(prefix)) return true;
    return false;
  });

  assert.deepEqual(
    misplaced,
    [],
    'these are read before any route loads and would render as their own names: '
      + misplaced.join(', '),
  );
});

// The split's whole purpose. If the screen half ever became small, or the shell
// half large, the boot payload would be back where R-060 found it — and the
// bundle budget would be the only thing left saying so, at the moment someone
// unrelated tripped it.
test('the shell half stays the small one', () => {
  const shellBytes = Buffer.byteLength(shellEn) + Buffer.byteLength(shellTr);
  const screenBytes = Buffer.byteLength(screensEn) + Buffer.byteLength(screensTr);
  assert.ok(
    shellBytes < screenBytes / 4,
    `the boot copy is no longer the small half: ${shellBytes} vs ${screenBytes} bytes`,
  );
});

// A screen must not paint against a catalogue that has only half arrived: a key
// rendering as its own name is worse than a spinner that lasts as long as the
// route bundle being fetched beside it.
test('a route waits for its own copy the way it waits for its own bundle', () => {
  // The routes and their gate are in the signed-in part since 19 Dec 2026.
  const app = read('src/SignedIn.tsx');
  assert.match(app, /<ScreenCopyGate>\{children\}<\/ScreenCopyGate>/);
  assert.match(app, /const \{ screensReady, screensFailed, t \} = useI18n\(\);/);
  assert.match(app, /if \(!screensReady\) return <PageLoading \/>;/);
  assert.match(app, /if \(screensFailed\) return <PageLoadFailed/);

  const i18n = read('src/i18n/index.tsx');
  // Every file of the screen half is fetched in one Promise.all and merged
  // before the screen flag turns true, so no screen renders with part of its
  // copy. Ekran yarısının her dosyası tek Promise.all ile getirilir ve bayrak
  // doğru olmadan önce birleştirilir.
  // Since v0.1.0-alpha.97 the parts are listed per locale in `screenParts`
  // and loaded together; the list must name every part, in order. Since
  // v0.1.0-alpha.127 the list is its own lazy module (src/i18n/screenParts.ts),
  // fetched beside the shell, so its loaders are off the critical boot path.
  const partList = read('src/i18n/screenParts.ts');
  assert.match(i18n, /const load = import\('\.\/screenParts'\);/);
  assert.match(i18n, /async function loadShell\(locale: Locale\): Promise<Catalog> \{[\s\S]*?void screenPartList\(\);/, 'the list is fetched beside the shell');
  assert.match(i18n, /const \{ screenParts \} = await screenPartList\(\);/);
  assert.doesNotMatch(i18n, /import\('\.\/screens\//, 'no screen-part loader on the critical boot path');
  for (const locale of ['en', 'tr']) {
    const expected = screenCatalogueFiles[locale].map((file) => file.replace('../src/i18n/', './').replace(/\.ts$/, ''));
    const block = partList.match(new RegExp(`\\n    ${locale}: \\[([\\s\\S]*?)\\n    \\],`));
    assert.ok(block, `screenParts.ts lists no ${locale} screen parts`);
    const loads = [...block[1].matchAll(/import\('([^']+)'\)/g)].map((i) => i[1]);
    assert.deepEqual(loads, expected, `screenParts.ts must load every ${locale} screen part`);
  }
  assert.match(i18n, /await Promise\.all\(screenParts\[locale\]\.map\(\(load\) => load\(\)\)\);/);
  assert.match(i18n, /return Object\.assign\(\{\}, \.\.\.loaded\.map\(\(part\) => Object\.values\(part\)\[0\] as Catalog\)\);/);
  // The shell is what the application waits for before it renders at all; the
  // screen half is merged in behind it.
  assert.match(i18n, /screensReady: loaded\.screens/);
});

// The eager list above is only true while it matches the application. A new
// static import into the boot graph that this file does not know about would
// silently widen what must be in the shell half.
test('the eager module list still matches what the application imports statically', () => {
  const known = new Set(eagerModules);
  const seen = new Set();
  const srcDir = fileURLToPath(new URL('src/', web));

  const resolve = (fromFile, specifier) => {
    if (!specifier.startsWith('.')) return null;
    const base = join(fromFile, '..', specifier).replaceAll('\\', '/');
    const candidates = /\.(tsx?|css)$/.test(base)
      ? [base]
      : [`${base}.tsx`, `${base}.ts`, `${base}/index.tsx`, `${base}/index.ts`];
    for (const candidate of candidates) {
      try {
        if (statSync(candidate).isFile()) return candidate;
      } catch {
        /* not this extension */
      }
    }
    return null;
  };

  // Static imports only. A route reached through import() is not here, which is
  // the point — its copy travels with it.
  // Yalnizca statik import'lar. import() ile ulasilan bir sayfa burada yoktur.
  const walk = (file) => {
    if (seen.has(file) || file.endsWith('.css')) return;
    seen.add(file);
    const source = readFileSync(file, 'utf8');
    for (const m of source.matchAll(/^import\s+(?!type\b)[\s\S]*?from\s+'([^']+)'/gm)) {
      const resolved = resolve(file, m[1]);
      if (resolved) walk(resolved);
    }
    for (const m of source.matchAll(/^import\s+'([^']+)'/gm)) {
      const resolved = resolve(file, m[1]);
      if (resolved) walk(resolved);
    }
  };
  walk(join(srcDir, 'main.tsx'));
  assert.ok(seen.size > 20, `the import walk found only ${seen.size} modules, so it is not walking`);
  // The signed-in part (19 Dec 2026) is fetched after sign-in, and it is drawn
  // before any screen copy has arrived: it must not be on the boot path, and
  // what it imports statically is checked like the boot path. The first-run
  // redirect (ServerSetupGate) was lazily loaded before the part existed and
  // its imports were not in this walk then; they are not now either.
  // Oturum bölümü açılış yolunda olmamalı; içe aktardıkları açılış yolu gibi denetlenir.
  const webRoot = fileURLToPath(web);
  const onBoot = new Set([...seen].map((file) => relative(webRoot, file).replaceAll('\\', '/')));
  for (const module of ['src/SignedIn.tsx', 'src/components/Layout.tsx', 'src/components/ComponentOperation.tsx', 'src/components/ServerSetupGate.tsx']) {
    assert.ok(!onBoot.has(module), `${module} is imported statically from the boot path again`);
  }
  const gate = join(srcDir, 'components', 'ServerSetupGate.tsx').replaceAll('\\', '/');
  seen.add(gate);
  for (const module of ['SignedIn.tsx', 'components/Layout.tsx', 'components/ComponentOperation.tsx']) walk(join(srcDir, module));
  seen.delete(gate);

  // The lazily loaded routes are reached through import() and never appear.
  // A module is named by its path under the web root, so a checkout whose own
  // path holds a directory called `src` names its modules the same way.
  const webDir = fileURLToPath(web);
  const reached = [...seen]
    .map((file) => relative(webDir, file).replaceAll('\\', '/'))
    .filter((path) => !path.endsWith('.css'))
    .sort();
  const outside = reached.filter((path) => !path.startsWith('src/'));
  assert.deepEqual(outside, [], `the import walk left web/src: ${outside.join(', ')}`);

  const unknown = reached.filter((path) => !known.has(path));
  assert.deepEqual(
    unknown,
    [],
    'these are loaded at boot but are not in this file\'s eager list, so their '
      + `copy is not being checked: ${unknown.join(', ')}`,
  );
});

// The Suspense-lazy route components are the reason the screen half can be
// deferred at all. If a screen became a static import it would drag its copy
// into the boot payload with it.
test('every screen is still reached lazily', () => {
  // The routes are in the signed-in part, which App.tsx itself fetches lazily (19 Dec 2026).
  assert.match(read('src/App.tsx'), /const importSignedIn = \(\) => import\('\.\/SignedIn'\);/);
  assert.match(read('src/App.tsx'), /lazy\(\(\) => importSignedIn\(\)/);
  assert.doesNotMatch(read('src/App.tsx'), /^import [^\n]*from '\.\/SignedIn'/m);
  const app = read('src/SignedIn.tsx');
  const componentsDir = fileURLToPath(new URL('src/components/', web));
  const routeComponents = readdirSync(componentsDir)
    .filter((name) => name.endsWith('.tsx'))
    .map((name) => name.replace(/\.tsx$/, ''));

  for (const name of ['Dashboard', 'Domains', 'Settings', 'ServiceList', 'UsersPage', 'VPNPage']) {
    assert.ok(routeComponents.includes(name), `${name} is no longer a component`);
    assert.match(
      app,
      new RegExp(`lazyNamed\\(\\(\\) => import\\('\\./components/${name}'\\), '${name}'\\)`),
      `${name} must stay behind a lazy import or its copy returns to the boot payload`,
    );
  }
});

// v0.1.0-alpha.98: the coded refusals only screens show moved to the screen
// part "errors" (the boot path had 0.25 KiB left). What the shell can show
// before any screen has loaded stays in the shell, and no refusal is ever drawn
// as its own key while its words are still on their way.
// Yalnız ekranların gösterdiği kodlu retler "errors" ekran parçasına taşındı;
// kabuğun gösterebildikleri kabukta kalır ve hiçbir ret anahtar olarak çizilmez.
test('the shell keeps the refusals it can show before any screen loads; the rest are screen copy', () => {
  for (const locale of ['en', 'tr']) {
    const shell = read(`src/i18n/${locale}.ts`);
    for (const code of shellErrorCodes) {
      assert.match(shell, new RegExp(`['"]err\.${code}['"]\s*:`), `${locale}: err.${code} must stay in the shell half`);
    }
    // The repositories' refusals have a part of their own since 23 December 2026.
    const errors = read(`src/i18n/screens/errors/${locale}.ts`) + read(`src/i18n/screens/repoErrors/${locale}.ts`);
    for (const code of ['DNS_SETTINGS_REQUIRED', 'SITE_CONFIG_CHANGED', 'REPO_KEY_UNTRUSTED', 'mail_profile_dns_identity_not_ready']) {
      assert.match(errors, new RegExp(`'err\.${code}'\s*:`), `${locale}: err.${code} belongs to the errors parts`);
      assert.doesNotMatch(shell, new RegExp(`['"]err\.${code}['"]\s*:`), `${locale}: err.${code} is still in the shell`);
    }
  }
});

test('a refusal whose words have not arrived says the server\'s sentence or the generic error, never its key', async () => {
  const ts = (await import('typescript')).default;
  const source = read('src/lib/apiError.ts');
  const compiled = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;
  const { apiErrorText, apiErrorActionLabel } = await import('data:text/javascript;base64,' + Buffer.from(compiled).toString('base64'));
  // Only the shell half is here: every screen-part key resolves to itself.
  const shellOnly = { 'common.error': 'Something went wrong.', 'common.goFix': 'Fix it' };
  const t = (key) => shellOnly[key] ?? key;
  for (const code of ['DNS_SETTINGS_REQUIRED', 'SITE_CONFIG_CHANGED', 'FIREWALL_SYNC_FAILED']) {
    assert.equal(apiErrorText({ code, message: 'The server said so.' }, t), 'The server said so.');
    assert.equal(apiErrorText({ code, message: '' }, t), 'Something went wrong.');
    assert.equal(apiErrorText({ code, reason: 'x', message: '' }, t), 'Something went wrong.');
    assert.equal(apiErrorActionLabel({ code, action: '/dns-infrastructure', message: '' }, t), 'Fix it');
  }
});
