import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

// alpha.118, the application catalog of a domain. What each application
// needs is said before Install, with the package the administrator installs;
// an application this site cannot take has no enabled Install; a site that
// already holds one shows it with its own actions; the administrator is told
// to offer an application first. Reading only: nothing here is sent.
//
// Uygulama kataloğu: her uygulamanın gereksinimi Kur'dan önce, yöneticinin
// kuracağı paketle söylenir; siteye uymayanın Kur düğmesi kapalıdır.

const source = readFileSync(new URL('../src/components/DomainAppsPanel.tsx', import.meta.url), 'utf8');
const icons = new Set(['AlertTriangle']);
for (const match of source.matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
  for (const item of match[1].split(',')) {
    const icon = item.trim();
    if (icon) icons.add(icon);
  }
}
const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const t = (key, vars) => (vars ? key + JSON.stringify(vars) : key);
  export const useI18n = () => ({ t, locale: globalThis.__appCatalogLocale ?? 'en' });
  export const useNavigate = () => () => true;
  export const showToast = () => {};
  export const AppAccountLine = () => null, IsolationFact = () => null;
  export const BlockingProblems = () => null;
`);
const shared = sharedLayer(stub);
const own = { '/lib/appCatalog': shared.compile('lib/appCatalog.ts') };
const { DomainAppsPanel } = await import(shared.compile('components/DomainAppsPanel.tsx', own));
const { appText, decodeCatalog, decodeDomainApps } = await import(own['/lib/appCatalog']);

const D = '/api/v1/domains/1';
const app = (id, extra) => ({ id, name: id, version: '1', description: '', available: true, php: '8.3+', extensions: [], databases: ['mariadb'], ...extra });
const ok = { state: 'ok', php_ok: true, missing: [], database_ok: true, disk_ok: true };

let tree;
const originalFetch = globalThis.fetch;
const requests = [];
async function mount(body) {
  requests.length = 0;
  globalThis.fetch = async (input, init = {}) => {
    requests.push(`${init.method || 'GET'} ${String(input)}`);
    return new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });
  };
  await act(async () => { tree = Renderer.create(React.createElement(DomainAppsPanel, { domainId: 1, domainName: 'example.com' })); });
  await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  globalThis.fetch = originalFetch;
}
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
const label = (node) => {
  const walk = (n) => (typeof n === 'string' ? n : (n.children || []).map(walk).join(''));
  return walk(node);
};
const installButton = (id) => tree.root.find((node) => node.props['data-catalog-app'] === id).findAll((node) => node.type === 'button').find((b) => label(b).includes('apps.install'));

test('unmet requirements are named, with the package, and Install stays off', async () => {
  await mount({
    apps: [
      app('prestashop', { requirements: { ...ok, state: 'unmet', missing: [{ extension: 'intl', package: 'php8.3-intl' }] } }),
      app('drupal', { requirements: { ...ok, state: 'unmet', php_ok: false, php_reason: 'Drupal 11 needs PHP 8.3 or newer; the site runs PHP 8.2' } }),
      app('joomla', { requirements: ok }),
    ],
    installed: [], site: { php_version: '8.3', occupied: false },
  });
  try {
    const shown = text();
    assert.ok(shown.includes('apps.missingPackages{"packages":"php8.3-intl"}'), shown);
    // 14 Dec 2026: the screen's own words with the range, never the
    // server's English php_reason.
    assert.ok(shown.includes('apps.phpUnsupported{"range":"8.3+"}'), shown);
    assert.ok(!shown.includes('Drupal 11 needs PHP 8.3 or newer'), shown);
    assert.equal(installButton('prestashop').props.disabled, true);
    assert.equal(installButton('drupal').props.disabled, true);
    assert.equal(installButton('joomla').props.disabled, false);
    assert.ok(requests.every((line) => line.startsWith('GET ')), requests.join(', '));
  } finally { await unmount(); }
});

// 13 Dec 2026: a site that holds an application shows no catalogue at all (no
// intro, no cards); the installed application stays with its actions and one
// line under it says a site holds one application.
test('a site that holds an application shows it with Retry, one line, and no catalogue', async () => {
  await mount({
    apps: [app('joomla', { requirements: ok }), app('drupal', { requirements: ok })],
    installed: [{ operation_id: 'a'.repeat(32), app_id: 'nextcloud', name: 'Nextcloud', version: '35.0.2', status: 'setup_failed', site_url: 'https://example.com/', can_retry: true, can_remove: true, last_error: 'occ ended with exit code 1' }],
    site: { php_version: '8.3', occupied: true, administrator: true },
  });
  try {
    const shown = text();
    assert.ok(shown.includes('apps.status.setupFailed') && shown.includes('occ ended with exit code 1'), shown);
    assert.ok(shown.includes('apps.retrySetup') && shown.includes('apps.remove'), shown);
    assert.equal(tree.root.findAll((node) => node.props['data-catalog-app'] !== undefined && typeof node.type === 'string').length, 0, 'no catalogue card');
    assert.ok(!shown.includes('apps.catalogHint'), 'no catalogue intro');
    assert.ok(tree.root.findAll((node) => node.type === 'button').every((b) => label(b).trim() !== 'apps.install'), 'no Install button');
    const lines = tree.root.findAll((node) => node.props['data-site-occupied'] === '' && typeof node.type === 'string');
    assert.equal(lines.length, 1, 'the line is said once');
    assert.equal(shown.split('apps.siteOccupied').length - 1, 1, shown);
    assert.ok(!shown.includes('apps.siteOccupiedKeep'), shown);
  } finally { await unmount(); }
});

// 13 Dec 2026 (review M6): the server's stored text can name a path; a
// customer or a reseller reads the row's own words only, in every state.
test('the server\'s stored text of an installed row is the administrator\'s only', async () => {
  const path = 'document root is unavailable: /var/www/vhosts/example.com/public_html is not a real directory';
  for (const status of ['setup_failed', 'needs_review', 'failed']) {
    await mount({
      apps: [],
      installed: [{ operation_id: 'c'.repeat(32), app_id: 'joomla', name: 'Joomla', version: '5', status, site_url: 'https://example.com/', can_remove: true, last_error: path }],
      site: { php_version: '8.3', occupied: true, administrator: false },
    });
    try {
      const shown = text();
      assert.ok(!shown.includes('/var/www') && !shown.includes('document root'), `${status}: ${shown}`);
    } finally { await unmount(); }
  }
});

// 13 Dec 2026 (review M6): an install followed after a reload ends with the
// screen's words for the stored kind, in the interface language; only the
// administrator also reads the server's stored text (which can name a path).
for (const administrator of [false, true]) {
  test(`an install followed after a reload ends with the screen's words (${administrator ? 'administrator' : 'customer'})`, async () => {
    const path = 'document root is unavailable: /var/www/vhosts/example.com/public_html is not a real directory';
    const row = (status, extra = {}) => ({ operation_id: 'd'.repeat(32), app_id: 'joomla', name: 'Joomla', version: '5', status, site_url: 'https://example.com/', ...extra });
    const answers = [
      { apps: [], installed: [row('files_installing')], site: { php_version: '8.3', occupied: true, administrator } },
      { apps: [], installed: [row('failed', { error_kind: 'unavailable', last_error: path })], site: { php_version: '8.3', occupied: true, administrator } },
    ];
    const store = new Map([['celikpanel.op.app.1', JSON.stringify({ id: 'joomla', at: Date.now(), context: { name: 'Joomla', setup: '1' } })]]);
    const hadWindow = 'window' in globalThis;
    const previousWindow = globalThis.window;
    globalThis.window = { ...(previousWindow ?? {}), sessionStorage: { getItem: (key) => store.get(key) ?? null, setItem: (key, value) => store.set(key, value), removeItem: (key) => store.delete(key) },
      setTimeout, clearTimeout, setInterval, clearInterval };
    globalThis.operationEnds = [];
    globalThis.fetch = async () => new Response(JSON.stringify(answers.length > 1 ? answers.shift() : answers[0]), { status: 200, headers: { 'Content-Type': 'application/json' } });
    try {
      await act(async () => { tree = Renderer.create(React.createElement(DomainAppsPanel, { domainId: 1, domainName: 'example.com' })); });
      await act(async () => { await new Promise((resolve) => setTimeout(resolve, 40)); });
      const end = globalThis.operationEnds.at(-1);
      assert.ok(end, 'the window did not end');
      assert.equal(end.state, 'failed');
      assert.ok(end.reason.startsWith('err.APP_DOCROOT_UNAVAILABLE{"app":"Joomla"}'), end.reason);
      assert.equal(end.reason.includes('/var/www'), administrator, end.reason);
      assert.equal(store.size, 0, 'the followed install is forgotten');
    } finally {
      if (tree) await act(async () => tree.unmount());
      tree = null;
      globalThis.fetch = originalFetch;
      if (hadWindow) globalThis.window = previousWindow; else delete globalThis.window;
    }
  });
}

test('storedFailureWords: the kind\'s sentence only for a failure that left nothing; the row\'s words otherwise', async () => {
  const { storedFailureWords } = await import(shared.compile('components/DomainAppsPanel.tsx', own));
  const t = (key, vars) => (vars ? key + JSON.stringify(vars) : key);
  const row = (status, error_kind) => ({ operation_id: 'e', app_id: 'joomla', name: 'Joomla', status, error_kind, last_error: '/var/www/x' });
  assert.equal(storedFailureWords(row('failed', 'content'), 'Joomla', t), 'err.APP_DOCROOT_NOT_EMPTY{"app":"Joomla"}');
  assert.equal(storedFailureWords(row('failed', 'download'), 'Joomla', t), 'err.APP_DOWNLOAD_FAILED{"app":"Joomla"}');
  // A kind whose sentence needs values the row does not hold, or none.
  assert.equal(storedFailureWords(row('failed', 'prerequisite'), 'Joomla', t), 'apps.status.failed');
  assert.equal(storedFailureWords(row('failed', ''), 'Joomla', t), 'apps.status.failed');
  // Something may be left: never "nothing was changed".
  assert.equal(storedFailureWords(row('needs_review', 'content'), 'Joomla', t), 'apps.status.needsReview');
  assert.equal(storedFailureWords(row('needs_review', 'remove'), 'Joomla', t), 'apps.status.removeIncomplete{"name":"Joomla"}');
  assert.equal(storedFailureWords(row('setup_failed', 'setup'), 'Joomla', t), 'apps.status.setupFailed{"name":"Joomla"}');
  assert.equal(storedFailureWords(row('removed', ''), 'Joomla', t), 'apps.installFailed');
});

test('WordPress installed the earlier way has no Remove here, so its line names only another domain', async () => {
  await mount({
    apps: [app('wordpress', { requirements: ok })],
    installed: [{ operation_id: 'b'.repeat(32), app_id: 'wordpress', name: 'WordPress', version: '', status: 'applied', site_url: 'https://example.com/', admin_url: 'https://example.com/wp-admin/', legacy: true }],
    site: { php_version: '8.3', occupied: true },
  });
  try {
    const shown = text();
    assert.ok(shown.includes('apps.siteOccupiedKeep'), shown);
    assert.ok(!shown.includes('apps.remove'), shown);
    assert.equal(tree.root.findAll((node) => node.props['data-catalog-app'] !== undefined && typeof node.type === 'string').length, 0);
  } finally { await unmount(); }
});

test('a free site keeps its intro and cards and has no occupied line', async () => {
  await mount({ apps: [app('joomla', { requirements: ok })], installed: [], site: { php_version: '8.3', occupied: false } });
  try {
    const shown = text();
    assert.ok(shown.includes('apps.catalogHint'), shown);
    assert.equal(installButton('joomla').props.disabled, false);
    assert.ok(!shown.includes('apps.siteOccupied'), shown);
  } finally { await unmount(); }
});

test('the occupied words in both languages: one application per site, no "catalogue above" anywhere', async () => {
  const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
  const en = read('../src/i18n/screens/appCatalog/en.ts');
  const tr = read('../src/i18n/screens/appCatalog/tr.ts');
  assert.match(en, /'apps\.siteOccupied': 'A site holds one application\. To install another one here, remove this one first, or use another domain or subdomain\.'/);
  assert.match(en, /'apps\.siteOccupiedKeep': 'A site holds one application\. To install another one, use another domain or subdomain\.'/);
  assert.match(tr, /'apps\.siteOccupied': 'Bir sitede tek uygulama olur\. Buraya başka birini kurmak için önce bunu kaldırın ya da başka bir alan adı veya alt alan adı kullanın\.'/);
  assert.match(tr, /'apps\.siteOccupiedKeep': 'Bir sitede tek uygulama olur\. Başka birini kurmak için başka bir alan adı veya alt alan adı kullanın\.'/);
  for (const part of ['appCatalog', 'siteTools', 'sites', 'domainSections']) {
    for (const lang of ['en', 'tr']) {
      const words = read(`../src/i18n/screens/${part}/${lang}.ts`);
      assert.ok(!/catalogue above|catalog above|yukarıdaki katalog/i.test(words), `${part}/${lang}`);
    }
  }
});

// 13 Dec 2026: a public folder that holds files and one that could not be
// read are two reasons with two different people acting.
test('a folder that holds files and a folder that could not be read say different things', async () => {
  await mount({
    apps: [
      app('joomla', { requirements: { ...ok, state: 'unmet', doc_root: 'content' } }),
      app('drupal', { requirements: { ...ok, state: 'unmet', doc_root: 'unavailable' } }),
    ],
    installed: [], site: { php_version: '8.3', occupied: false },
  });
  try {
    const card = (id) => {
      const node = tree.root.find((n) => n.props['data-catalog-app'] === id);
      const walk = (n) => (typeof n === 'string' ? n : (n.children || []).map(walk).join(' '));
      return walk(node);
    };
    assert.ok(card('joomla').includes('apps.docRootNotEmpty') && !card('joomla').includes('apps.docRootUnavailable'));
    assert.ok(card('drupal').includes('apps.docRootUnavailable') && !card('drupal').includes('apps.docRootNotEmpty'));
    assert.equal(installButton('drupal').props.disabled, true);
  } finally { await unmount(); }
  const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
  for (const lang of ['en', 'tr']) {
    const words = read(`../src/i18n/screens/appCatalog/${lang}.ts`);
    assert.match(words, /'err\.APP_DOCROOT_UNAVAILABLE': '[^']*\{app\}[^']*'/, lang);
    assert.match(words, /'apps\.docRootUnavailable': '[^']+'/, lang);
  }
});

test('the administrator is told to offer an application first', async () => {
  await mount({
    apps: [app('nextcloud', { available: false, refused_by: 'administrator', grantor: 'the administrator' })],
    installed: [], site: { php_version: '8.3', occupied: false, administrator: true },
  });
  try {
    assert.ok(text().includes('apps.offerFirst'), text());
    assert.equal(installButton('nextcloud').props.disabled, true);
  } finally { await unmount(); }
});

// alpha.130: the catalog's description, download check and risk note come in
// Turkish from the server (an additive "tr" object); a Turkish screen shows
// them, an English screen or an older panel without them shows English.
const turkish = { description: 'Tartışma forumu.', checked: 'phpBB’nin yayımladığı değerle aynı', risk: 'Forumlar spam çeker.' };

test('the decoder keeps the Turkish texts and drops an empty or malformed object', () => {
  const [withTR, without, empty, malformed] = decodeCatalog({ apps: [
    { id: 'a', name: 'A', description: 'A forum.', checked: 'equal', risk: 'Spam.', tr: turkish },
    { id: 'b', name: 'B', description: 'B.' },
    { id: 'c', name: 'C', tr: { description: '', checked: '', risk: '' } },
    { id: 'd', name: 'D', tr: ['x'] },
  ] });
  assert.deepEqual(withTR.tr, turkish);
  assert.equal(without.tr, undefined);
  assert.equal(empty.tr, undefined);
  assert.equal(malformed.tr, undefined);
  assert.deepEqual(decodeDomainApps({ apps: [{ id: 'a', name: 'A', tr: turkish }], installed: [] }).apps[0].tr, turkish);
});

test('appText: Turkish when the screen is Turkish and the text exists, else the English text', () => {
  const app = { description: 'A forum.', checked: 'equal', risk: 'Spam.', tr: { ...turkish, checked: '' } };
  assert.equal(appText(app, 'description', 'tr'), turkish.description);
  assert.equal(appText(app, 'risk', 'tr'), turkish.risk);
  assert.equal(appText(app, 'checked', 'tr'), 'equal', 'a missing Turkish text falls back to English');
  assert.equal(appText(app, 'description', 'en'), 'A forum.');
  assert.equal(appText({ description: 'A forum.', checked: 'equal', risk: 'Spam.' }, 'risk', 'tr'), 'Spam.', 'an older panel sends no Turkish');
});

test('a Turkish screen shows the Turkish description, check and risk note; English stays English', async () => {
  const entry = app('phpbb', { description: 'A discussion forum.', checked: 'equal to the published digest', risk: 'Forums attract spam.', pinned: true, requirements: ok, tr: turkish });
  const body = { apps: [entry], installed: [], site: { php_version: '8.3', occupied: false } };
  const openDetails = async () => {
    const details = tree.root.findAll((node) => node.type === 'button').find((b) => label(b).includes('apps.details'));
    await act(async () => details.props.onClick());
  };
  globalThis.__appCatalogLocale = 'tr';
  await mount(body);
  try {
    await openDetails();
    const shown = text();
    for (const value of Object.values(turkish)) assert.ok(shown.includes(value), shown);
    assert.ok(!shown.includes('A discussion forum.') && !shown.includes('Forums attract spam.'), shown);
  } finally { await unmount(); delete globalThis.__appCatalogLocale; }
  await mount(body);
  try {
    await openDetails();
    const shown = text();
    assert.ok(shown.includes('A discussion forum.') && shown.includes('equal to the published digest') && shown.includes('Forums attract spam.'), shown);
    assert.ok(!shown.includes(turkish.description), shown);
  } finally { await unmount(); }
});

test('the offered applications screen localizes its texts and names the application being saved', () => {
  const offered = readFileSync(new URL('../src/components/OfferedAppsSection.tsx', import.meta.url), 'utf8');
  // alpha.132: Save asks first, with the risk; a saved or refused application is named by its name.
  assert.match(offered, /t\('appOffer\.confirm', \{ name: app\.name, risk: appText\(app, 'risk', locale\) \}\)/);
  for (const field of ['description', 'checked', 'risk']) assert.ok(offered.includes(`appText(app, '${field}', locale)`), field);
  assert.ok(offered.includes('nameOf: (id) => appOf(id)?.name ?? id'), 'a saved or refused application is named by its name');
  assert.ok(!/\{app\.(description|checked|risk)\}/.test(offered + source), 'no raw English catalog text is shown');
});
