// 6 Dec 2026: the local sign-ins of the PostgreSQL cluster CelikPanel made on
// Arch, mounted, in English and Turkish, at the top of the PostgreSQL page.
// Not changed yet: the line, no button (CelikPanel does it by itself). A
// failure CelikPanel tries again by itself: the reason and that it does, no
// button. A failure the administrator can act on: the reason, the action and
// Try again. Other rules, or initdb's rules put back: the line pointing to
// Access rules, no button. Could not be checked: said, never silence. Try
// again is followed in the progress window, asks nothing, sends only its own
// target and reads the page again. Third fix round: programs seen over the
// socket wait for the button, which says it makes the change now; a replaced
// file is never said to be as it was.
// Arch'ta CelikPanel'in PostgreSQL kümesine yerel girişler, bağlanmış olarak.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enDatabaseClustersScreens } from '../src/i18n/screens/databaseClusters/en.ts';
import { trDatabaseClustersScreens } from '../src/i18n/screens/databaseClusters/tr.ts';
import { enPgLeftoversScreens } from '../src/i18n/screens/pgLeftovers/en.ts';
import { trPgLeftoversScreens } from '../src/i18n/screens/pgLeftovers/tr.ts';
import { enDbConfigScreens } from '../src/i18n/screens/dbConfig/en.ts';
import { trDbConfigScreens } from '../src/i18n/screens/dbConfig/tr.ts';

const en = { ...enDatabaseClustersScreens, ...enPgLeftoversScreens, ...enDbConfigScreens, 'common.cancel': 'Cancel', 'common.retry': 'Try again' };
const tr = { ...trDatabaseClustersScreens, ...trPgLeftoversScreens, ...trDbConfigScreens, 'common.cancel': 'Vazgeç', 'common.retry': 'Tekrar dene' };
const fill = (text, vars = {}) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
globalThis.cardWords = en;
const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, CheckCircle2 = () => null, Info = () => null, XCircle = () => null, X = () => null, Loader2 = () => null;
  export const Trash2 = () => null, ArrowRightLeft = () => null, Database = () => null, DownloadCloud = () => null, Layers = () => null, Network = () => null;
  const fill = (text, vars) => Object.entries(vars || {}).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
  export const useI18n = () => ({ t: (key, vars) => (globalThis.cardWords?.[key] !== undefined ? fill(globalThis.cardWords[key], vars) : key), locale: 'en' });
  export const useNavigate = () => () => true;
  export const useComponentOperation = () => globalThis.pgOperation;
`);
const shared = sharedLayer(stub);
const pgClustersLib = shared.compile('lib/pgClusters.ts');
const { PostgreSQLClustersCard, PostgreSQLLocalAuthTop } = await import(shared.compile('components/PostgreSQLClusters.tsx', { '/lib/pgClusters': pgClustersLib }));
const { decodePGClusters } = await import(pgClustersLib);

const PATH = '/var/lib/postgres/data/pg_hba.conf';
const originalFetch = globalThis.fetch;
let tree;
let requests = [];
const answer = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
async function settle() { await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); }); }
// What the Agent answers on Arch: no side-by-side clusters, and the line.
const arch = (localAuth) => ({ state: 'read', supported: false, clusters: [], offers: [], records: {}, unplaced: [], mismatches: [], moves: [], ...(localAuth ? { local_auth: localAuth } : {}) });

async function mount(reads, { words = en, post = () => answer({ target: 'pg_local_auth', running: false, closed: true }), component = PostgreSQLLocalAuthTop } = {}) {
  globalThis.cardWords = words;
  globalThis.document = { addEventListener() {}, removeEventListener() {}, getElementById: () => null, activeElement: null, body: { style: {} } };
  globalThis.operationEnds = [];
  globalThis.confirm = () => { throw new Error('Try again asked a question'); };
  requests = [];
  globalThis.pgOperation = { locked: false, startInstall: async () => true };
  let n = 0;
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    requests.push({ url, method: init.method ?? 'GET', body: init.body });
    if (init.method === 'POST') return post(url, init);
    if (url === '/api/v1/service/postgresql/clusters') return answer(reads[Math.min(n++, reads.length - 1)]);
    return answer({ error: 'no route' }, 404);
  };
  await act(async () => { tree = Renderer.create(React.createElement(component)); });
  await settle();
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
  delete globalThis.confirm;
}
const text = () => { const walk = (n) => (typeof n === 'string' ? n : Array.isArray(n) ? n.map(walk).join('') : (n?.children || []).map(walk).join('')); return walk(tree.toJSON()); };
const attr = (name, value) => tree.root.findAll((node) => typeof node.type === 'string' && node.props && node.props[name] !== undefined && (value === undefined || node.props[name] === value));

test('not changed yet: the line says CelikPanel does it by itself, with no button, in English and Turkish', async () => {
  for (const words of [en, tr]) {
    await mount([arch({ state: 'pending', path: PATH, retry: true })], { words });
    try {
      assert.equal(attr('data-pg-local-auth', 'pending').length, 1);
      assert.ok(text().includes(fill(words['dbconf.localAuth.pending'], { path: PATH })));
      assert.equal(attr('data-pg-local-auth-retry').length, 0, 'nothing for the administrator to do');
    } finally { await unmount(); }
  }
  // Fourth review, M1: it promises no more than is true — what the change
  // will ask of local sign-ins, not that nothing needs to be done.
  assert.ok(!/nothing needs to be done/i.test(en['dbconf.localAuth.pending']) && !/gerekmiyor/.test(tr['dbconf.localAuth.pending']));
  // Fifth review, M1: the administrator is limited over the local socket only.
  assert.match(en['dbconf.localAuth.pending'], /then, over the local socket, its administrator signs in only as its own system account and every other database user with its password\./);
  assert.match(tr['dbconf.localAuth.pending'], /sonra yerel soketten yöneticisi yalnız kendi sistem hesabıyla, diğer her veritabanı kullanıcısı parolasıyla girer\./);
  for (const words of [en, tr]) assert.ok(!/on this server only|here only|bu sunucuda yalnız/.test(words['dbconf.localAuth.pending']));
});

test('fourth review: after the change the line says since when, who the administrator is and what a job that signed in without a password needs; no button', async () => {
  const at = '2026-12-06T03:00:00Z';
  const since = new Date(at).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' });
  for (const words of [en, tr]) {
    await mount([arch({ state: 'changed', path: PATH, at, admin: 'postgres', host_method: 'scram-sha-256' })], { words });
    try {
      assert.equal(attr('data-pg-local-auth', 'changed').length, 1);
      assert.ok(text().includes(fill(words['dbconf.localAuth.changed'], { since, admin: 'postgres' })), text());
      assert.equal(attr('data-pg-local-auth-retry').length, 0, 'nothing to press');
    } finally { await unmount(); }
  }
  // Fifth review, M1: over the local socket only, and the remedy split by
  // job: a job that signed in as the administrator runs as its system
  // account; any other is given its own user's password (never run as the
  // administrator's account).
  assert.match(en['dbconf.localAuth.changed'], /^Since \{since\}.*over the local socket \{admin\}, its administrator, signs in only as the \{admin\} system account \(sudo -u \{admin\} psql\), every other database user with its password\./);
  assert.match(en['dbconf.localAuth.changed'], /The server’s administrator runs a job that signed in as \{admin\} as that system account and gives any other job or program that signed in without a password its user’s password\.$/);
  assert.match(tr['dbconf.localAuth.changed'], /^\{since\} tarihinden beri.*yerel soketten yöneticisi \{admin\} yalnız \{admin\} sistem hesabıyla \(sudo -u \{admin\} psql\), diğer her veritabanı kullanıcısı parolasıyla girer\./);
  assert.match(tr['dbconf.localAuth.changed'], /Sunucunun yöneticisi \{admin\} olarak giren işi o sistem hesabıyla çalıştırır, parolasız giren başka iş ya da programa kullanıcısının parolasını verir\.$/);
  assert.match(en['dashboard.audit.action.postgresql.local_auth.changed'], /over the local socket \{target\}, its administrator, signs in only as the \{target\} system account.*a job that signed in as \{target\} runs as that system account, any other without a password needs its user’s password$/);
  assert.match(tr['dashboard.audit.action.postgresql.local_auth.changed'], /yerel soketten yöneticisi \{target\} yalnız.*\{target\} olarak giren iş o sistem hesabıyla çalıştırılmalı, parolasız giren başka işe kullanıcısının parolası verilmeli$/);
  for (const key of ['dbconf.localAuth.changed', 'dashboard.audit.action.postgresql.local_auth.changed']) {
    for (const words of [en, tr]) assert.ok(!/here only|on this server only|or runs it as|or to run as|burada yalnız|ya da onu|ya da o \{target\}/.test(words[key]), key);
  }
  assert.deepEqual(decodePGClusters(arch({ state: 'changed', path: PATH, at, admin: 'postgres', backup: 'x' })).local_auth, { state: 'changed', path: PATH, at, admin: 'postgres' });
  for (const value of [{ state: 'changed', path: PATH, at }, { state: 'changed', path: PATH, admin: 'postgres' }]) {
    assert.equal(decodePGClusters(arch(value)).local_auth, undefined, JSON.stringify(value));
  }
});

test('a failure the administrator can act on: the reason with the role names, the action and Try again', async () => {
  for (const words of [en, tr]) {
    await mount([arch({ state: 'failed', path: PATH, code: 'nopassword_roles', names: ['app', 'reports', 'shop'], more: 2, detail: 'English detail' })], { words });
    try {
      assert.equal(attr('data-pg-local-auth', 'failed').length, 1);
      const names = 'app, reports, shop' + fill(words['dbconf.localAuth.more'], { count: 2 });
      assert.ok(text().includes(fill(words['dbconf.localAuth.failed'], { path: PATH }) + ' ' + fill(words['dbconf.localAuth.reason.nopassword_roles'], { names })), text());
      assert.ok(!text().includes('English detail'), 'the Agent’s English detail never stands in the line');
      assert.equal(attr('data-pg-local-auth-retry').length, 1);
    } finally { await unmount(); }
  }
  for (const code of ['panel_account', 'record_password', 'record_socket', 'write_failed']) {
    const named = code === 'record_password' || code === 'record_socket';
    await mount([arch({ state: 'failed', path: PATH, code, names: named ? ['postgres (5432)'] : undefined })]);
    try {
      assert.ok(text().includes(fill(en[`dbconf.localAuth.reason.${code}`], { names: 'postgres (5432)' })), code);
      assert.ok(!text().includes(en['dbconf.localAuth.auto']), code);
      assert.equal(attr('data-pg-local-auth-retry').length, 1, code);
      assert.ok(text().includes(en['dbconf.localAuth.retry']), code);
    } finally { await unmount(); }
  }
});

test('third fix round: programs seen over the socket are not tried again by themselves; the button says it makes the change now', async () => {
  for (const words of [en, tr]) {
    const at = '2026-12-05T10:00:00Z';
    await mount([arch({ state: 'failed', path: PATH, code: 'socket_sessions', names: ['shopuser'], retry: false, at })], { words });
    try {
      // Fourth review, L4: programs that were seen, with the day.
      const day = new Date(at).toLocaleDateString('en-US', { dateStyle: 'medium' });
      const reason = fill(words['dbconf.localAuth.reason.socket_sessions'], { names: 'shopuser', day });
      assert.ok(text().includes(fill(words['dbconf.localAuth.failed'], { path: PATH }) + ' ' + reason), text());
      assert.ok(!text().includes(words['dbconf.localAuth.auto']), 'never tried again by itself');
      assert.equal(attr('data-pg-local-auth-retry').length, 1);
      assert.ok(text().includes(words['dbconf.localAuth.changeNow']));
      assert.ok(!text().includes(words['dbconf.localAuth.retry']));
    } finally { await unmount(); }
  }
  // What is true after the change: the password on the local socket too, and
  // open connections are not cut.
  assert.match(en['dbconf.localAuth.reason.socket_sessions'], /^Programs were seen signed in over the local socket as \{names\} \(first on \{day\}\)\. After the change these users must give their password there too/);
  assert.match(en['dbconf.localAuth.reason.socket_sessions'], /Open connections stay connected/);
  assert.match(tr['dbconf.localAuth.reason.socket_sessions'], /bağlandığı görüldü \(ilk kez \{day\}\).*parolalarıyla girmeleri gerekir/);
  assert.match(tr['dbconf.localAuth.reason.socket_sessions'], /Açık bağlantılar kesilmez/);
});

test('fifth review: a cluster whose administrator role is not postgres is left to the server’s administrator, named, with no button and no retry', async () => {
  for (const words of [en, tr]) {
    await mount([arch({ state: 'failed', path: PATH, code: 'admin_role', names: ['pgadmin'], retry: false, at: '2026-12-06T03:00:00Z' })], { words });
    try {
      const reason = fill(words['dbconf.localAuth.reason.admin_role'], { names: 'pgadmin' });
      // Sixth review, M1: the remedy names postgres too, which keeps the
      // Agent's own way in and which the Access rules editor requires.
      const fix = fill(words['dbconf.localAuth.fix'], { admins: 'pgadmin,postgres' });
      assert.ok(text().includes(fill(words['dbconf.localAuth.failed'], { path: PATH }) + ' ' + reason + ' ' + fix), text());
      assert.ok(text().includes('“local all pgadmin,postgres peer”'), text());
      assert.equal(attr('data-pg-local-auth-retry').length, 0, 'a press would only repeat the answer');
      assert.ok(!text().includes(words['dbconf.localAuth.auto']), 'not tried again as a failure');
    } finally { await unmount(); }
  }
  // A name a rules line holds only in quotes is quoted.
  await mount([arch({ state: 'failed', path: PATH, code: 'admin_role', names: ['pg admin'], retry: false, at: '2026-12-06T03:00:00Z' })]);
  try {
    assert.ok(text().includes('“local all "pg admin",postgres peer”'), text());
  } finally { await unmount(); }
  // Sixth review, N1: the role is PostgreSQL's, not the file's.
  assert.match(en['dbconf.localAuth.reason.admin_role'], /^PostgreSQL’s administrator role is \{names\}, not postgres, so CelikPanel does not change this cluster’s local sign-in rules by itself; the server’s administrator sets them\.$/);
  assert.match(tr['dbconf.localAuth.reason.admin_role'], /^PostgreSQL’in yönetici rolü postgres değil, \{names\}; bu yüzden CelikPanel bu kümenin yerel giriş kurallarını kendisi değiştirmez/);
  for (const words of [en, tr]) assert.ok(!/disk|“peer” on the local socket|soketten “peer”/i.test(words['dbconf.localAuth.reason.admin_role']));
});

test('a failure CelikPanel tries again by itself: the reason and that it does, with no button', async () => {
  for (const words of [en, tr]) {
    for (const code of ['pg_down', 'pg_answer', 'not_loaded']) {
      await mount([arch({ state: 'failed', path: PATH, code, retry: true })], { words });
      try {
        const reason = words[`dbconf.localAuth.reason.${code}`];
        assert.ok(text().includes(reason + ' ' + words['dbconf.localAuth.auto']), `${code}: ${text()}`);
        assert.equal(attr('data-pg-local-auth-retry').length, 0, code);
        // not_loaded: CelikPanel's file is in place; the lead never says the
        // file is as it was.
        const lead = code === 'not_loaded' ? 'dbconf.localAuth.replaced' : 'dbconf.localAuth.failed';
        assert.ok(text().includes(fill(words[lead], { path: PATH }) + ' ' + reason), `${code}: ${text()}`);
        if (code === 'not_loaded') assert.ok(!text().includes(fill(words['dbconf.localAuth.failed'], { path: PATH })), text());
      } finally { await unmount(); }
    }
  }
  assert.ok(!/as it was|olduğu gibi/.test(en['dbconf.localAuth.replaced'] + tr['dbconf.localAuth.replaced']));
});

test('other rules, or initdb’s rules put back: the line points to Access rules and has no button', async () => {
  for (const words of [en, tr]) {
    await mount([arch({ state: 'owner', path: PATH, line: 91 })], { words });
    try {
      assert.equal(attr('data-pg-local-auth', 'owner').length, 1);
      const fix = ' ' + fill(words['dbconf.localAuth.fix'], { admins: 'postgres' });
      assert.ok(text().includes(fill(words['dbconf.localAuth.owner'], { path: PATH, line: 91 }) + fix), text());
      assert.equal(attr('data-pg-local-auth-retry').length, 0, 'CelikPanel never rewrites the owner’s file');
    } finally { await unmount(); }
    await mount([arch({ state: 'owner_restored', path: PATH })], { words });
    try {
      assert.ok(text().includes(fill(words['dbconf.localAuth.owner_restored'], { path: PATH }) + ' ' + fill(words['dbconf.localAuth.fix'], { admins: 'postgres' })), text());
      assert.equal(attr('data-pg-local-auth-retry').length, 0, 'the owner’s undo is never changed again');
    } finally { await unmount(); }
  }
  // What is true, and the advice for servers with older passwords.
  assert.match(en['dbconf.localAuth.owner'], /holds other rules than the ones CelikPanel sets, and line \{line\} still lets/);
  assert.match(tr['dbconf.localAuth.owner'], /satır \{line\} yerel girişleri hâlâ denetimsiz/);
  for (const words of [en, tr]) assert.ok(!/elle|by hand/.test(words['dbconf.localAuth.owner']));
  // Lab: one remedy, the rules CelikPanel writes, which the Access rules
  // editor accepts as worded (the Agent's TestPGLocalAuthRemedyIsAcceptedByTheEditor):
  // never a password method on a local line without the postgres peer line
  // above it, never "peer" for every local line.
  assert.match(en['dbconf.localAuth.fix'], /^In Access rules on this page, put the line “local all \{admins\} peer” first, give every “trust” line a password method \(“scram-sha-256”, or “md5” while database users still have older passwords\) and save; this notice then goes away\.$/);
  assert.match(tr['dbconf.localAuth.fix'], /en üste “local all \{admins\} peer” satırını koyun, her “trust” satırına bir parola yöntemi .*eski parolalar varken “md5”.* kaydedin; bu uyarı o zaman kalkar\.$/);
  for (const key of ['dbconf.localAuth.owner', 'dbconf.localAuth.owner_restored', 'dbconf.localAuth.reason.admin_role']) {
    for (const words of [en, tr]) assert.ok(!/“peer” \(|local lines “peer”|yerel satırlara “peer”|Access rules|Erişim kuralları/.test(words[key]), key);
  }
});

test('could not be checked: said, with who acts, never silence; an unknown code says it too', async () => {
  for (const words of [en, tr]) {
    for (const code of ['pg_down', 'unreadable', 'record', 'refused_line']) {
      await mount([arch({ state: 'unknown', path: PATH, code, line: 7 })], { words });
      try {
        assert.equal(attr('data-pg-local-auth', 'unknown').length, 1, code);
        assert.ok(text().includes(fill(words[`dbconf.localAuth.unknown.${code}`], { path: PATH, line: 7 })), code);
        assert.equal(attr('data-pg-local-auth-retry').length, 0, code);
      } finally { await unmount(); }
    }
  }
  await mount([arch({ state: 'failed', path: PATH, code: 'something_new' })]);
  try {
    assert.ok(text().includes(en['dbconf.localAuth.unknown.other']));
  } finally { await unmount(); }
});

test('the line stands at the top of the page, not in the clusters card; the decoder reads only what it knows', async () => {
  await mount([arch(null)]);
  try {
    assert.equal(attr('data-pg-local-auth').length, 0);
  } finally { await unmount(); }
  await mount([arch({ state: 'pending', path: PATH })], { component: PostgreSQLClustersCard });
  try {
    assert.equal(attr('data-pg-local-auth').length, 0, 'the card below does not repeat it');
    assert.ok(text().includes(en['pgc.unsupported']), 'the note that Arch has no side-by-side clusters stays');
  } finally { await unmount(); }
  for (const value of [{ state: 'changed', path: PATH }, { state: 'pending' }, { state: 'owner', path: 7 }, 'pending', null]) {
    assert.equal(decodePGClusters(arch(value)).local_auth, undefined, JSON.stringify(value));
  }
  assert.deepEqual(decodePGClusters(arch({ state: 'owner', path: PATH, line: 3, extra: 'x' })).local_auth, { state: 'owner', path: PATH, line: 3 });
  assert.deepEqual(decodePGClusters(arch({ state: 'failed', path: PATH, code: 'nopassword_roles', names: ['a', 7, 'b', 'c', 'd'], more: 1, detail: 'x' })).local_auth,
    { state: 'failed', path: PATH, code: 'nopassword_roles', names: ['a', 'b', 'c'], more: 1 });
  const page = readFileSync(new URL('../src/components/PostgreSQLManagement.tsx', import.meta.url), 'utf8');
  assert.ok(page.indexOf('<PostgreSQLLocalAuthTop />') > 0 && page.indexOf('<PostgreSQLLocalAuthTop />') < page.indexOf("t('db.tab.visual')"), 'above the tabs, the problem first');
});

test('Try again is followed without a question, sends only its own target and reads the page again', async () => {
  const words = tr;
  await mount([arch({ state: 'failed', path: PATH, code: 'write_failed' }), arch(null)], { words });
  try {
    await act(async () => { attr('data-pg-local-auth-retry')[0].props.onClick(); });
    await settle();
    const posts = requests.filter((request) => request.method === 'POST');
    assert.equal(posts.length, 1);
    assert.equal(posts[0].url, '/api/v1/metrics/side-doors/reclose');
    assert.deepEqual(JSON.parse(posts[0].body), { target: 'pg_local_auth' });
    assert.deepEqual(globalThis.operationEnds.at(-1), { state: 'done', message: words['dbconf.localAuth.done'] });
    assert.equal(attr('data-pg-local-auth').length, 0, 'the page was read again');
  } finally { await unmount(); }

  // Refused: nothing changed, and the line says why.
  await mount([arch({ state: 'failed', path: PATH, code: 'panel_account' })], { post: () => answer({ target: 'pg_local_auth', running: false, closed: false, state: 'failed' }) });
  try {
    await act(async () => { attr('data-pg-local-auth-retry')[0].props.onClick(); });
    await settle();
    assert.deepEqual(globalThis.operationEnds.at(-1), { state: 'failed', reason: en['dbconf.localAuth.notDone'] });
  } finally { await unmount(); }
});

test('the words are complete in both languages, with the same values, and no English in a Turkish line', () => {
  const keys = Object.keys(en).filter((key) => key.startsWith('dbconf.localAuth.') || key.startsWith('dashboard.audit.action.postgresql.local_auth.') || key.startsWith('dashboard.audit.action.mariadb.first_run_defaults.'));
  assert.ok(keys.length >= 24, String(keys.length));
  assert.deepEqual(Object.keys(tr).filter((key) => keys.includes(key)).sort(), [...keys].sort());
  const placeholders = (value) => [...value.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(',');
  for (const key of keys) {
    assert.equal(placeholders(tr[key]), placeholders(en[key]), key);
    assert.ok(!/\b(the|and|is|not|could|with|Try again)\b/.test(tr[key]), `English in ${key}: ${tr[key]}`);
  }
  for (const code of ['pg_down', 'pg_answer', 'socket_sessions', 'not_loaded', 'nopassword_roles', 'record_password', 'record_socket', 'panel_account', 'write_failed', 'admin_role']) {
    assert.ok(en[`dbconf.localAuth.reason.${code}`] && tr[`dbconf.localAuth.reason.${code}`], code);
  }
  assert.equal(en['dbconf.localAuth.reason.accounts_unreadable'], undefined);
  // Third fix round: expired passwords, users CelikPanel does not manage, how
  // a moved-aside record resumes, a refused line, a record's password.
  assert.match(en['dbconf.localAuth.reason.nopassword_roles'], /or with one that has expired/);
  assert.match(en['dbconf.localAuth.reason.nopassword_roles'], /as the postgres system account, ALTER ROLE name PASSWORD '…' VALID UNTIL 'infinity'/);
  assert.match(en['dbconf.localAuth.unknown.record'], /\{path\}.*moves it aside; CelikPanel then judges the file afresh/);
  assert.match(en['dbconf.localAuth.unknown.refused_line'], /refuses line \{line\} of \{path\}, so it still uses the rules it read before/);
  // Fourth review, L4 and L2: the rows as the account block labels them, the
  // menu as it is, what "New password…" does to an administrator's own row;
  // moving the record aside forgets the programs seen.
  assert.match(en['dbconf.localAuth.reason.record_password'], /these accounts .*choose More → “New password…” on each such row \(one whose account is not CelikPanel’s, such as postgres, then uses CelikPanel’s own\), then press Try again/);
  assert.match(tr['dbconf.localAuth.reason.record_password'], /Diğer → “Yeni parola ver…” seçin.*CelikPanel’in kendi hesabını kullanır/);
  assert.match(en['dbconf.localAuth.reason.record_socket'], /as PostgreSQL’s administrator over the local socket, which after the change only its system account may: \{names\}/);
  // Sixth review, L1: the record moved aside forgets nothing while the Agent
  // runs, so the line says only what the person does and how work resumes.
  assert.match(en['dbconf.localAuth.unknown.record'], /moves it aside; CelikPanel then judges the file afresh within the hour\.$/);
  assert.match(tr['dbconf.localAuth.unknown.record'], /başka bir yere taşır; CelikPanel dosyayı bir saat içinde yeniden değerlendirir\.$/);
  for (const words of [en, tr]) assert.ok(!/forgotten|unuttuğu/.test(words['dbconf.localAuth.unknown.record']));
  assert.ok(!/Check that PostgreSQL is running/.test(en['dbconf.localAuth.reason.panel_account']), 'a passing cause never reaches the press-only line');
  assert.ok(!/Nothing was changed/.test(en['dbconf.localAuth.notDone']), 'a press that ends with the file replaced is not "nothing changed"');
  // A customer or a reseller never sees it: the line is on the
  // administrator's PostgreSQL page only.
  const page = readFileSync(new URL('../src/components/PostgreSQLManagement.tsx', import.meta.url), 'utf8');
  assert.match(page, /<PostgreSQLLocalAuthTop \/>/);
});
