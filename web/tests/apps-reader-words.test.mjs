import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

// 14 Dec 2026, the applications lane's small last round: the Applications
// section shows none of the server's own text to a reseller or a customer.
// (a) A card's unmet database and disk say the server's fixed code in the
//     interface language; the server's English sentence (which named the
//     database program and could carry an error's own text) is the
//     administrator's only, and PHP is always the screen's own words.
// (b) A removal whose database could not be removed says so in the interface
//     language for everyone; the administrator reads the server's note after it.
// (c) An install refused with the installer's output or an uncoded English
//     reason: a reseller or a customer reads the screen's sentence (the kind's
//     where it is known); the administrator keeps them under Details.
// The real component is mounted with the shipped banner and the shipped words.
//
// Uygulamalar bölümü bayiye ve müşteriye sunucunun kendi metnini göstermez.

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
  // A code the catalogue has no words for answers its own key, as the real
  // translator does.
  const t = (key, vars) => (vars && !key.startsWith('err.APP_NEW_REFUSAL') ? key + JSON.stringify(vars) : key);
  export const useI18n = () => ({ t, locale: globalThis.__appsWordsLocale ?? 'en' });
  export const useNavigate = () => () => true;
  export const showToast = (kind, message) => { (globalThis.__appsToasts ??= []).push({ kind, message }); };
  export const AppAccountLine = () => null, IsolationFact = () => null;
  export const BlockingProblems = () => null;
`);
const shared = sharedLayer(stub);
const own = { '/lib/appCatalog': shared.compile('lib/appCatalog.ts') };
const { DomainAppsPanel } = await import(shared.compile('components/DomainAppsPanel.tsx', own));
const { ServerDetailAccess } = await import(shared.uiURL);

const D = '/api/v1/domains/1';
const READERS = [
  { name: 'administrator', administrator: true },
  { name: 'reseller', administrator: false },
  { name: 'customer', administrator: false },
];
const app = (id, extra) => ({ id, name: id, version: '1', description: '', available: true, php: '8.3+', extensions: [], databases: ['mariadb'], ...extra });
const ok = { state: 'ok', php_ok: true, missing: [], database_ok: true, disk_ok: true };

let tree;
const originalFetch = globalThis.fetch;
const json = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
async function mount(list, administrator, answer = () => null) {
  globalThis.fetch = async (input, init = {}) => answer(`${init.method || 'GET'} ${String(input)}`, init) ?? json(list);
  globalThis.__appsToasts = [];
  await act(async () => {
    tree = Renderer.create(React.createElement(ServerDetailAccess.Provider, { value: administrator },
      React.createElement(DomainAppsPanel, { domainId: 1, domainName: 'example.com' })));
  });
  await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = null;
  globalThis.fetch = originalFetch;
}
const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
const text = () => walk(tree.toJSON());
const label = (node) => {
  const inner = (n) => (typeof n === 'string' ? n : (n.children || []).map(inner).join(''));
  return inner(node);
};
const card = (id) => walk(tree.root.find((n) => n.props['data-catalog-app'] === id && typeof n.type === 'string'));
const button = (within, words) => within.findAll((node) => node.type === 'button').find((b) => label(b).includes(words));
const listOf = (requirements, administrator) => ({
  apps: [app('joomla', { requirements: { ...ok, state: 'unmet', ...requirements } })],
  installed: [], site: { php_version: '8.3', occupied: false, administrator },
});

// ---- (a) the requirements list ----

// What the server answers each reader (cmd/panel appRequirements): the codes
// for everyone, the English sentence and the numbers for the administrator.
const serverAnswer = (reader, codes, english) => (reader.administrator ? { ...codes, ...english } : codes);

const CASES = [
  {
    name: 'databases not offered, the reseller includes them',
    codes: { database_ok: false, database_reason_code: 'not_offered', database_grantor: 'reseller', database_grantor_name: 'acme' },
    english: { database_reason: 'MariaDB is not offered to this subscription; ask your provider (acme) to include it' },
    en: 'Databases are not part of this subscription, and this application needs one. Ask rights.grantor.provider{"name":"acme"} to include them.',
    tr: 'Bu aboneliğe veritabanı dahil değil, bu uygulamanın ise bir veritabanına ihtiyacı var. Eklemesini rights.grantor.provider{"name":"acme"} isteyin.',
  },
  {
    name: 'databases not offered, the reader is the reseller who includes them',
    codes: { database_ok: false, database_reason_code: 'not_offered', database_grantor: 'you' },
    english: { database_reason: 'MariaDB is not offered to this subscription; ask your provider (acme) to include it' },
    en: 'You include them for this customer on the Users page.',
    tr: 'Bu müşteri için onu Kullanıcılar sayfasından siz eklersiniz.',
  },
  {
    name: 'databases not offered, the administrator includes them',
    codes: { database_ok: false, database_reason_code: 'not_offered', database_grantor: 'administrator' },
    english: { database_reason: 'MariaDB is not offered to this subscription; ask the administrator to include it' },
    en: 'Ask rights.grantor.administrator to include them.',
    tr: 'Eklemesini rights.grantor.administrator isteyin.',
  },
  {
    name: 'the database limit',
    codes: { database_ok: false, database_reason_code: 'limit' },
    english: { database_reason: 'subscription limit reached: 1 of 1 databases in use. Remove one, or ask your provider for a larger plan (see My plan).' },
    en: 'This subscription’s database limit is reached, and this application needs a database of its own.',
    tr: 'Bu aboneliğin veritabanı sınırına ulaşıldı, bu uygulamanın ise kendine ait bir veritabanına ihtiyacı var.',
    enWho: { administrator: 'or give the subscription a larger plan.', other: 'or ask your provider for a larger plan.' },
    trWho: { administrator: 'ya da aboneliğe daha büyük bir plan verin.', other: 'ya da sağlayıcınızdan daha büyük bir plan isteyin.' },
  },
  {
    name: 'the subscription’s disk',
    codes: { disk_ok: false, disk_reason_code: 'subscription' },
    english: { disk_reason: 'disk quota reached: 400 of 300 MB in use. Free some space, or ask your provider for a larger plan (see My plan).' },
    en: 'This subscription does not have enough disk space left for this application.',
    tr: 'Bu abonelikte bu uygulama için yeterli disk alanı kalmadı.',
    enWho: { administrator: 'or give the subscription a larger plan.', other: 'or ask your provider for a larger plan.' },
    trWho: { administrator: 'ya da aboneliğe daha büyük bir plan verin.', other: 'ya da sağlayıcınızdan daha büyük bir plan isteyin.' },
  },
  {
    name: 'no room on the server',
    codes: { disk_ok: false, disk_reason_code: 'server' },
    english: { free_mb: 120, needed_mb: 300, disk_reason: 'the server has 120 MB free where sites live; joomla needs about 300 MB' },
    enWho: { administrator: 'The server has 120 MB free where sites live, and this application needs about 300 MB. Free room on the server, then install.',
      other: 'The server has no room for this application. The server’s administrator can free room.' },
    trWho: { administrator: 'Sunucuda sitelerin bulunduğu yerde 120 MB boş, bu uygulama ise yaklaşık 300 MB ister. Sunucuda yer açın, sonra kurun.',
      other: 'Sunucuda bu uygulamaya yer yok. Sunucunun yöneticisi yer açabilir.' },
  },
];

for (const reader of READERS) {
  for (const locale of ['en', 'tr']) {
    test(`a card's unmet database and disk in the reader's language (${reader.name}, ${locale})`, async () => {
      globalThis.__appsWordsLocale = locale;
      try {
        for (const tc of CASES) {
          await mount(listOf(serverAnswer(reader, tc.codes, tc.english), reader.administrator), reader.administrator);
          try {
            const shown = card('joomla');
            const who = reader.administrator ? 'administrator' : 'other';
            if (tc[locale]) assert.ok(shown.includes(tc[locale]), `${tc.name}: ${shown}`);
            if (tc[`${locale}Who`]) assert.ok(shown.includes(tc[`${locale}Who`][who]), `${tc.name}: ${shown}`);
            // The server's English sentence is never the line; the database
            // program is never named.
            for (const value of Object.values(tc.english)) {
              if (typeof value === 'string') assert.ok(!shown.includes(value), `${tc.name}: ${shown}`);
            }
            assert.ok(!shown.includes('MariaDB'), `${tc.name}: ${shown}`);
            if (!reader.administrator) assert.ok(!shown.includes('MB'), `${tc.name}: numbers reached the ${reader.name}: ${shown}`);
          } finally { await unmount(); }
        }
      } finally { delete globalThis.__appsWordsLocale; }
    });
  }

  test(`a requirement without a code the screen knows (${reader.name})`, async () => {
    // Even an answer that carried the server's sentence to everyone: only the
    // administrator reads it.
    const english = 'read subscription quota: database is locked';
    for (const field of ['database', 'disk']) {
      await mount(listOf({ [`${field}_ok`]: false, [`${field}_reason`]: english }, reader.administrator), reader.administrator);
      try {
        const shown = card('joomla');
        assert.equal(shown.includes(english), reader.administrator, `${field}: ${shown}`);
        if (!reader.administrator) {
          assert.ok(shown.includes('This site does not meet one of this application’s requirements. Ask your provider which one.'), `${field}: ${shown}`);
        }
      } finally { await unmount(); }
    }
  });

  test(`PHP is the screen's own words with the range (${reader.name})`, async () => {
    await mount(listOf({ php_ok: false, php_reason: 'Joomla 5 needs PHP 8.1 or newer; the site runs PHP 7.4' }, reader.administrator), reader.administrator);
    try {
      const shown = card('joomla');
      assert.ok(shown.includes('apps.phpUnsupported{"range":"8.3+"}') && shown.includes('apps.phpAction'), shown);
      assert.ok(!shown.includes('needs PHP 8.1 or newer'), shown);
    } finally { await unmount(); }
  });
}

test('the words of the requirements, both languages: the same keys and values, no program named', () => {
  const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
  const keys = (words) => [...words.matchAll(/^\s*'(appsw\.[^']+)': '([^']*)'/gm)].map((m) => [m[1], [...m[2].matchAll(/\{\w+\}/g)].map((v) => v[0]).sort().join(',')]);
  const en = keys(read('../src/i18n/appsWords/en.ts'));
  const tr = keys(read('../src/i18n/appsWords/tr.ts'));
  assert.ok(en.length >= 12, 'the words are there');
  assert.deepEqual(tr.map(([key, values]) => `${key} ${values}`).sort(), en.map(([key, values]) => `${key} ${values}`).sort());
  for (const words of [read('../src/i18n/appsWords/en.ts'), read('../src/i18n/appsWords/tr.ts')]) {
    assert.ok(!/MariaDB|MySQL|PostgreSQL/.test(words), 'no database program is named');
  }
  // The section's words ship with its own chunk, not with every screen.
  assert.doesNotMatch(read('../src/i18n/screenParts.ts'), /appsWords/);
  assert.match(source, /import \{ appsWord \} from '\.\.\/i18n\/appsWords';/);
});

// ---- (b) the removal's message ----

const installedRow = { operation_id: 'f'.repeat(32), app_id: 'joomla', name: 'Joomla', version: '5', status: 'applied', site_url: 'https://example.com/', can_remove: true, database_name: 'joomla_db' };
async function removeWithDatabase(reader, answerBody) {
  const list = { apps: [], installed: [installedRow], site: { php_version: '8.3', occupied: true, administrator: reader.administrator } };
  const sent = [];
  await mount(list, reader.administrator, (line) => {
    if (line.startsWith('DELETE ')) {
      sent.push(line);
      return json(answerBody);
    }
    return null;
  });
  const row = tree.root.find((n) => n.props['data-installed-app'] === 'joomla' && typeof n.type === 'string');
  await act(async () => button(row, 'apps.remove').props.onClick());
  const form = tree.root.find((n) => n.props['data-remove-app'] === 'joomla' && typeof n.type === 'string');
  const inputs = form.findAll((n) => n.type === 'input');
  await act(async () => inputs.find((i) => i.props.type === 'checkbox').props.onChange({ target: { checked: true } }));
  await act(async () => inputs.find((i) => i.props.type === 'text').props.onChange({ target: { value: 'example.com' } }));
  await act(async () => { await button(tree.root.find((n) => n.props['data-remove-app'] === 'joomla' && typeof n.type === 'string'), 'apps.removeConfirm').props.onClick(); });
  await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); });
  assert.deepEqual(sent, [`DELETE ${D}/apps/${'f'.repeat(32)}`]);
  return globalThis.__appsToasts;
}

for (const reader of READERS) {
  for (const locale of ['en', 'tr']) {
    test(`a database that could not be removed is said in the reader's language (${reader.name}, ${locale})`, async () => {
      globalThis.__appsWordsLocale = locale;
      const note = 'the files were removed, but the database joomla_db could not be removed (dial unix /run/mysqld/mysqld.sock: connect refused); remove it under Databases';
      try {
        // What the server answers this reader: the note to the administrator only.
        const toasts = await removeWithDatabase(reader, { success: true, database_removed: false, database_remove_failed: true, database: 'joomla_db',
          database_note: reader.administrator ? note : '', kept_entries: [] });
        assert.equal(toasts.length, 1, JSON.stringify(toasts));
        const said = locale === 'tr'
          ? 'Joomla kaldırıldı, ancak joomla_db veritabanı kaldırılamadı. Onu Veritabanları bölümünden kaldırın.'
          : 'Joomla was removed, but its database joomla_db could not be removed. Remove it under Databases.';
        assert.equal(toasts[0].kind, 'warning');
        assert.equal(toasts[0].message, reader.administrator ? `${said} ${note}` : said);
      } finally { await unmount(); delete globalThis.__appsWordsLocale; }
    });
  }

  test(`a removal note that reached the browser is still the administrator's only (${reader.name})`, async () => {
    const note = 'the files were removed, but the database joomla_db could not be removed (injected); remove it under Databases';
    try {
      const toasts = await removeWithDatabase(reader, { success: true, database_removed: false, database_remove_failed: true, database: 'joomla_db', database_note: note });
      assert.equal(toasts[0].message.includes('injected'), reader.administrator, toasts[0].message);
    } finally { await unmount(); }
  });

  test(`a removal whose database went says it was removed (${reader.name})`, async () => {
    try {
      const toasts = await removeWithDatabase(reader, { success: true, database_removed: true, database_remove_failed: false, database: 'joomla_db', database_note: '' });
      assert.deepEqual(toasts, [{ kind: 'success', message: 'apps.removed{"name":"Joomla"}' }]);
    } finally { await unmount(); }
  });
}

// ---- (c) the install refusal's banner ----

const REFUSALS = [
  {
    name: 'a failed setup with the installer\'s own output',
    status: 502,
    body: { error: 'occ maintenance:install ended with exit code 1', code: 'APP_SETUP_FAILED', details: ['PHP Fatal error: Uncaught Error in /var/www/vhosts/example.com/public_html/install.php:12', 'exit status 255'],
      vars: { app: 'Joomla', operation_id: 'a'.repeat(32), kind: 'setup' } },
    server: ['PHP Fatal error', '/var/www', 'exit status 255'],
    reader: 'err.APP_SETUP_FAILED.reader{',
    administrator: 'err.APP_SETUP_FAILED{',
    adminSees: ['PHP Fatal error', 'exit status 255'],
  },
  {
    name: 'an uncoded English reason',
    status: 500,
    body: { error: 'the installer stopped: the database server closed the connection' },
    server: ['the installer stopped'],
    reader: 'apps.installFailed',
    administrator: 'apps.installFailed',
    adminSees: ['the installer stopped'],
  },
  {
    name: 'a code without words of its own whose kind is known',
    status: 502,
    body: { error: 'download of https://downloads.example/joomla.zip failed: 503', code: 'APP_NEW_REFUSAL', vars: { app: 'Joomla', kind: 'download' } },
    server: ['downloads.example', 'failed: 503'],
    reader: 'err.APP_DOWNLOAD_FAILED{"app":"Joomla"',
    administrator: 'apps.installFailed',
    adminSees: ['downloads.example'],
  },
  {
    name: 'a refused check with its English cause',
    status: 503,
    body: { error: 'the agent refused the prerequisite check', code: 'APP_PREREQUISITES_UNKNOWN', reason: 'refused', vars: { app: 'Joomla', cause: '"joomla" is not an application this agent can install' } },
    server: ['is not an application this agent can install'],
    reader: 'err.APP_PREREQUISITES_UNKNOWN.refused{"app":"Joomla"}',
    administrator: 'err.APP_PREREQUISITES_UNKNOWN.refused{',
    adminSees: ['is not an application this agent can install'],
  },
];

for (const reader of READERS) {
  test(`an install refusal shows the server's own text to the administrator only (${reader.name})`, async () => {
    const previousConfirm = globalThis.confirm;
    globalThis.confirm = () => true;
    try {
      for (const refusal of REFUSALS) {
        await mount({ apps: [app('joomla', { requirements: ok })], installed: [], site: { php_version: '8.3', occupied: false, administrator: reader.administrator } },
          reader.administrator, (line) => (line === `POST ${D}/apps/install` ? json(refusal.body, refusal.status) : null));
        try {
          const cardNode = tree.root.find((n) => n.props['data-catalog-app'] === 'joomla' && typeof n.type === 'string');
          await act(async () => { await button(cardNode, 'apps.install').props.onClick(); });
          await act(async () => { await new Promise((resolve) => setTimeout(resolve, 20)); });
          const banner = tree.root.findAll((n) => n.props.role === 'alert' && typeof n.type === 'string');
          assert.equal(banner.length, 1, `${refusal.name}: ${text()}`);
          const said = walk(banner[0]);
          assert.ok(said.includes(reader.administrator ? refusal.administrator : refusal.reader), `${refusal.name}: ${said}`);
          for (const words of refusal.server) {
            if (!reader.administrator) assert.ok(!said.includes(words), `${refusal.name}: ${words} reached the ${reader.name}: ${said}`);
          }
          for (const words of refusal.adminSees) {
            if (reader.administrator) assert.ok(said.includes(words), `${refusal.name}: the administrator lost ${words}: ${said}`);
          }
        } finally { await unmount(); }
      }
    } finally { globalThis.confirm = previousConfirm; }
  });
}

test('a failed setup as a reader reads it: both languages, nothing said to be shown below', () => {
  const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
  const en = read('../src/i18n/screens/siteToolSteps/en.ts');
  const tr = read('../src/i18n/screens/siteToolSteps/tr.ts');
  const sentence = (words) => /'err\.APP_SETUP_FAILED\.reader': '([^']+)'/.exec(words)?.[1] ?? '';
  assert.match(sentence(en), /^\{app\}’s files are in place but its own setup did not finish\..*Press Retry setup in the list; it continues where it stopped\.$/);
  assert.match(sentence(tr), /^\{app\} dosyaları yerinde ama kendi kurulumu bitmedi\..*Listede Kurulumu tekrar dene düğmesine basın; kaldığı yerden devam eder\.$/);
  assert.ok(!/below/.test(sentence(en)) && !/aşağıda/.test(sentence(tr)));
});
