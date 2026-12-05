// alpha.108: PostgreSQL majors side by side, mounted, in English and Turkish.
// Every cluster is shown with CelikPanel's records on it; another major is
// offered with the port its cluster would get and installs through the
// install preview and the component operation; a port change is shown first
// (the line, who connects, the restart) and sent with the file's SHA-256; a
// move's switch is its own confirmed step after the proof.
// PostgreSQL ana sürümleri yan yana, bağlanmış olarak.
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
import { enPgMoveOwnerScreens } from '../src/i18n/screens/pgMoveOwner/en.ts';
import { trPgMoveOwnerScreens } from '../src/i18n/screens/pgMoveOwner/tr.ts';

const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');
const common = { 'common.cancel': 'Cancel', 'common.retry': 'Try again' };
const en = { ...enDatabaseClustersScreens, ...enPgLeftoversScreens, ...enPgMoveOwnerScreens, ...common };
const tr = { ...trDatabaseClustersScreens, ...trPgLeftoversScreens, ...trPgMoveOwnerScreens, 'common.cancel': 'Vazgeç', 'common.retry': 'Tekrar dene' };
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
const { PostgreSQLClustersCard } = await import(shared.compile('components/PostgreSQLClusters.tsx', { '/lib/pgClusters': shared.compile('lib/pgClusters.ts') }));

const originalFetch = globalThis.fetch;
let tree;
let requests = [];
let installs = [];
const answer = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
async function settle() { await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); }); }
const proof = { equal: true, tables_total: 2, tables: [{ schema: 'public', table: 'orders', source: 10, target: 10 }, { schema: 'public', table: 'users', source: 3, target: 3 }], mismatches: 0, source_version: '17', target_version: '18', roles_created: ['shop_user'], roles_kept: [] };
const clusters = (extra = {}) => ({
  state: 'read', supported: true, next_port: 5434, used_ports: [5432, 5433], creates_cluster: true, repository_on: true,
  clusters: [
    { version: '17', name: 'main', port: 5432, configured_port: 5432, status: 'online', online: true, data_directory: '/var/lib/postgresql/17/main', config_path: '/etc/postgresql/17/main/postgresql.conf', databases: ['shop'], databases_known: true },
    { version: '18', name: 'main', port: 5433, configured_port: 5433, status: 'online', online: true, data_directory: '/var/lib/postgresql/18/main', config_path: '/etc/postgresql/18/main/postgresql.conf', databases: [], databases_known: true },
  ],
  offers: [
    { major: '16', package: 'postgresql-16', candidate: '16.10-1.pgdg13+1', origin: 'pgdg', needs_repository: false, port: 5434 },
    { major: '15', package: 'postgresql-15', needs_repository: true, port: 5434 },
  ],
  records: { '17/main': [{ database_id: 3, name: 'shop', domain: 'shop.example.test', subscription_id: 1, server_id: 1, host: 'localhost', port: 5432, users: ['shop_user'] }], '18/main': [] },
  unplaced: [], mismatches: [], moves: [], ...extra,
});
const portPreview = { state: 'read', records: [{ database_id: 3, name: 'shop', domain: 'shop.example.test', subscription_id: 1, server_id: 1, host: 'localhost', port: 5432, users: ['shop_user'] }], preview: {
  config_path: '/etc/postgresql/17/main/postgresql.conf', config_sha256: 'a'.repeat(64), line_before: 'port = 5432', line_after: 'port = 5440', from: 5432, to: 5440,
  sessions: [{ database: 'shop', user: 'shop_user', client: 'local', application: 'psql', count: 2 }], sessions_known: true, phppgadmin_port: 5432,
} };
async function mount(reads, { words = en, post = () => answer({}) } = {}) {
  globalThis.cardWords = words;
  globalThis.document = { addEventListener() {}, removeEventListener() {}, getElementById: () => null, activeElement: null, body: { style: {} } };
  requests = [];
  installs = [];
  globalThis.pgOperation = { locked: false, startInstall: async (request) => { installs.push(request); return true; } };
  let n = 0;
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    requests.push({ url, method: init.method ?? 'GET', body: init.body });
    if (init.method === 'POST') return post(url, init);
    if (url === '/api/v1/service/postgresql/clusters') return answer(reads[Math.min(n++, reads.length - 1)]);
    if (url.startsWith('/api/v1/service/postgresql/clusters/port-preview')) return answer(portPreview);
    if (url.startsWith('/api/v1/service/install-preview')) return answer({ state: 'known', installs: ['postgresql-16'], notable: [], refusals: [] });
    return answer({ error: 'no route' }, 404);
  };
  await act(async () => { tree = Renderer.create(React.createElement(PostgreSQLClustersCard)); });
  await settle();
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.document;
}
const text = () => { const walk = (n) => (typeof n === 'string' ? n : Array.isArray(n) ? n.map(walk).join('') : (n?.children || []).map(walk).join('')); return walk(tree.toJSON()); };
const attr = (name, value) => tree.root.findAll((node) => typeof node.type === 'string' && node.props && node.props[name] !== undefined && (value === undefined || node.props[name] === value));

test('every cluster is shown with its port, databases and CelikPanel’s records; another major says its port', async () => {
  await mount([clusters()]);
  try {
    const all = text();
    assert.ok(all.includes(fill(en['pgc.cluster.name'], { version: '17', cluster: '17/main' })));
    assert.ok(all.includes(fill(en['pgc.cluster.record'], { name: 'shop', domain: 'shop.example.test', host: 'localhost', port: 5432, users: 'shop_user' })));
    assert.ok(all.includes(fill(en['pgc.offers.pgdg'], { major: '16', candidate: '16.10-1.pgdg13+1', port: 5434 })));
    assert.ok(all.includes(fill(en['pgc.offers.needsRepo'], { major: '15' })));
    assert.equal(attr('data-pg-install-offer').length, 1, 'only an offered major has an Install button');
    await act(async () => { attr('data-pg-install-offer', '16')[0].props.onClick(); });
    await settle();
    assert.ok(text().includes(fill(en['pgc.install.port'], { major: '16', port: 5434, used: '5432, 5433' })));
    assert.ok(text().includes(en['pgc.firewall']));
    assert.ok(requests.some((request) => request.url.startsWith('/api/v1/service/install-preview')), 'the install preview is read');
    await act(async () => { attr('data-pg-install-confirm')[0].props.onClick(); });
    await settle();
    assert.equal(installs.length, 1);
    assert.deepEqual({ ...installs[0] }, { serviceId: 'postgresql', name: 'PostgreSQL 16', package: 'postgresql-16', checkInstalls: true, confirmInstalls: [] });
  } finally { await unmount(); }
});

test('a port change is shown first and sent with the file it was shown over', async () => {
  await mount([clusters()], { post: (url) => (url === '/api/v1/service/postgresql/clusters/port' ? answer({ changed: true, proved: true, from: 5432, to: 5440, records: 1 }) : answer({}, 404)) });
  try {
    await act(async () => { attr('data-pg-port-offer')[0].props.onClick(); });
    assert.equal(attr('data-pg-port-confirm')[0].props.disabled, true, 'nothing can be sent before the plan is read');
    await act(async () => { attr('data-pg-port-input')[0].props.onChange({ target: { value: '5440' } }); });
    await act(async () => { attr('data-pg-port-preview')[0].props.onClick(); });
    await settle();
    const shown = text();
    assert.ok(shown.includes(fill(en['pgc.port.line'], { path: '/etc/postgresql/17/main/postgresql.conf', before: 'port = 5432', after: 'port = 5440' })));
    assert.ok(shown.includes(fill(en['pgc.port.restart'], { cluster: '17/main' })));
    assert.ok(shown.includes(fill(en['pgc.port.records'], { list: 'shop (localhost:5432)', to: 5440 })));
    assert.ok(shown.includes(fill(en['pgc.port.tool'], { port: 5432 })));
    await act(async () => { attr('data-pg-port-confirm')[0].props.onClick(); });
    await settle();
    const post = requests.find((request) => request.method === 'POST');
    assert.deepEqual(JSON.parse(post.body), { version: '17', name: 'main', port: 5440, expected_sha256: 'a'.repeat(64) });
    assert.ok(text().includes(fill(en['pgc.port.done'], { cluster: '17/main', from: 5432, to: 5440, records: 1 })));
  } finally { await unmount(); }
});

test('a port that does not answer is said as put back, in Turkish', async () => {
  await mount([clusters()], { words: tr, post: () => answer({ error: 'cluster 17/main did not answer on port 5440', rolled_back: true, restored: true }, 409) });
  try {
    await act(async () => { attr('data-pg-port-offer')[0].props.onClick(); });
    await act(async () => { attr('data-pg-port-input')[0].props.onChange({ target: { value: '5440' } }); });
    await act(async () => { attr('data-pg-port-preview')[0].props.onClick(); });
    await settle();
    await act(async () => { attr('data-pg-port-confirm')[0].props.onClick(); });
    await settle();
    assert.ok(text().includes(fill(tr['pgc.port.rolledBack'], { cluster: '17/main', from: 5432, to: 5440, reason: 'cluster 17/main did not answer on port 5440' })));
  } finally { await unmount(); }
});

test('a copied move shows its proof and switches only as its own step', async () => {
  const move = { id: 7, database_id: 3, database: 'shop', source_cluster: '17/main', target_cluster: '18/main', source_port: 5432, target_port: 5433, state: 'copied', proof, created_at: '2026-10-25 10:00:00', updated_at: '2026-10-25 10:00:00' };
  await mount([clusters({ moves: [move] }), clusters({ moves: [{ ...move, state: 'switched' }] })], { post: (url) => (url === '/api/v1/service/postgresql/moves/7/switch' ? answer({ state: 'switched', port: 5433 }) : answer({}, 404)) });
  try {
    assert.ok(text().includes(fill(en['pgc.proof.equal'], { tables: 2, from: '17', to: '18' })));
    assert.deepEqual(attr('data-pg-move-action').map((node) => node.props['data-pg-move-action']), ['switch', 'drop-copy']);
    await act(async () => { attr('data-pg-move-action', 'switch')[0].props.onClick(); });
    assert.ok(text().includes(fill(en['pgc.moves.dialog.switch.body'], { database: 'shop', from: '17/main (5432)', to: '18/main (5433)', port: 5433 })));
    assert.equal(requests.filter((request) => request.method === 'POST').length, 0, 'opening the dialogue sends nothing');
    await act(async () => { attr('data-pg-move-action-confirm', 'switch')[0].props.onClick(); });
    await settle();
    assert.equal(requests.filter((request) => request.method === 'POST').length, 1);
    assert.ok(text().includes(fill(en['pgc.moves.done.switch'], { database: 'shop', from: '17/main (5432)', to: '18/main (5433)', port: 5433 })));
    assert.deepEqual(attr('data-pg-move-action').map((node) => node.props['data-pg-move-action']), ['switch-back', 'drop-source']);
  } finally { await unmount(); }
});

// R4a third review S1: a move refused because a database user it needs has a
// system account's name is said in words (reason, who acts, the next step),
// in Turkish; any other refusal keeps the Agent's own sentence.
test('a move refused for a database user named like a system account says why and what to do', async () => {
  let refusal = { error: 'the database users celikpanel_admin that shop needs are not on cluster 18/main …', code: 'PG_COPY_ROLE_NAME_IS_ACCOUNT', roles: ['celikpanel_admin'], proof: { ...proof, tables_total: 0, tables: [], roles_created: [] }, cleaned: false };
  await mount([clusters()], { words: tr, post: (url) => (url === '/api/v1/service/postgresql/moves' ? answer(refusal, 409) : answer({}, 404)) });
  try {
    await act(async () => { attr('data-pg-move-offer')[0].props.onClick(); });
    await act(async () => { attr('data-pg-move-confirm')[0].props.onClick(); });
    await settle();
    const said = fill(tr['pgc.move.roleIsAccount'], { database: 'shop', to: '18/main', roles: 'celikpanel_admin' });
    assert.ok(text().includes(said), text());
    assert.match(said, /Sunucunun yöneticisi/);
    assert.match(said, /Şu anki sorunlar/);
    assert.match(fill(en['pgc.move.roleIsAccount'], { database: 'shop', to: '18/main', roles: 'celikpanel_admin' }), /without a password, so nothing was created or copied.*server’s administrator.*Then move the database again\.$/);
    refusal = { error: 'cluster 18/main refused to create the roles shop needs; nothing was copied', code: 'PG_COPY_ROLES_FAILED', proof: { ...proof, tables_total: 0, tables: [] } };
    await act(async () => { attr('data-pg-move-confirm')[0].props.onClick(); });
    await settle();
    assert.ok(text().includes(fill(tr['pgc.failed'], { reason: refusal.error })));
  } finally { await unmount(); }
});

// alpha.158 (security): the copy is made and counted as the database's own
// user. A database without a record or without a user is not sent; a step
// that user cannot do is said in words with what it names; what the copy
// did not carry is shown with the proof.
test('a move is made as the database’s own user: unrecorded is not sent, refusals and what was left out are said', async () => {
  const unrecorded = clusters({ records: { '17/main': [], '18/main': [] } });
  await mount([unrecorded], { words: tr });
  try {
    await act(async () => { attr('data-pg-move-offer')[0].props.onClick(); });
    assert.equal(attr('data-pg-move-confirm')[0].props.disabled, true, 'a database CelikPanel holds no user for is not offered');
    assert.ok(text().includes(fill(tr['pgc.move.unrecorded'], { database: 'shop' })));
    await act(async () => { attr('data-pg-move-confirm')[0].props.onClick(); });
    await settle();
    assert.equal(requests.filter((request) => request.method === 'POST').length, 0, 'nothing is sent for it');
  } finally { await unmount(); }

  const noUser = clusters({ records: { '17/main': [{ database_id: 3, name: 'shop', subscription_id: 1, server_id: 1, host: 'localhost', port: 5432, users: [] }], '18/main': [] } });
  await mount([noUser]);
  try {
    await act(async () => { attr('data-pg-move-offer')[0].props.onClick(); });
    assert.equal(attr('data-pg-move-confirm')[0].props.disabled, true);
    assert.ok(text().includes(fill(en['pgc.move.noUser'], { database: 'shop' })));
  } finally { await unmount(); }

  let refusal = { error: 'database shop holds objects …', code: 'PG_COPY_FOREIGN_OWNED_OBJECTS', refusal: { database: 'shop', user: 'shop_user', owner: 'shop_user', names: ['table public.audit (other_user)'], cluster: '17/main' } };
  await mount([clusters()], { words: tr, post: () => answer(refusal, 409) });
  try {
    await act(async () => { attr('data-pg-move-offer')[0].props.onClick(); });
    assert.ok(text().includes(tr['pgc.move.steps']));
    await act(async () => { attr('data-pg-move-confirm')[0].props.onClick(); });
    await settle();
    assert.deepEqual(JSON.parse(requests.find((request) => request.method === 'POST').body), { database: 'shop', source_port: 5432, target_port: 5433 }, 'the panel adds the account itself; the screen never holds a password');
    assert.ok(text().includes(fill(tr['pgc.refused.FOREIGN_OWNED_OBJECTS'], { database: 'shop', owner: 'shop_user', names: 'table public.audit (other_user)' })), text());
    refusal = { error: 'database shop uses extensions …', code: 'PG_COPY_EXTENSION_MISSING', refusal: { database: 'shop', user: 'shop_user', names: ['postgis'], cluster: '18/main' } };
    await act(async () => { attr('data-pg-move-confirm')[0].props.onClick(); });
    await settle();
    assert.ok(text().includes(fill(tr['pgc.refused.EXTENSION_MISSING'], { database: 'shop', to: '18/main', names: 'postgis' })), text());
    // A code the screen has no words for keeps the Agent's own sentence.
    refusal = { error: 'cluster 18/main refused the new database; nothing was copied', code: 'PG_COPY_TARGET_CREATE_FAILED' };
    await act(async () => { attr('data-pg-move-confirm')[0].props.onClick(); });
    await settle();
    assert.ok(text().includes(fill(tr['pgc.failed'], { reason: refusal.error })));
  } finally { await unmount(); }

  const move = { id: 8, database_id: 3, database: 'shop', source_cluster: '17/main', target_cluster: '18/main', source_port: 5432, target_port: 5433, state: 'copied', created_at: '2026-12-05 10:00:00', updated_at: '2026-12-05 10:00:00',
    proof: { ...proof, left_out: { lines: ["ALTER DATABASE shop SET search_path TO 'app, public';"], rights_objects: 2, rights_users: ['report_reader'] } } };
  await mount([clusters({ moves: [move] })], { post: () => answer({ error: 'the user shop_user of database shop is an administrator role …', code: 'PG_OWNER_IS_ADMINISTRATOR', refusal: { database: 'shop', user: 'shop_user', cluster: '17/main' } }, 409) });
  try {
    assert.ok(text().includes(fill(en['pgc.proof.rightsLeft'], { objects: 2, users: 'report_reader' })));
    assert.ok(text().includes(en['pgc.proof.settingsLeft']));
    assert.ok(text().includes("ALTER DATABASE shop SET search_path TO 'app, public';"));
    await act(async () => { attr('data-pg-move-action', 'switch')[0].props.onClick(); });
    await act(async () => { attr('data-pg-move-action-confirm', 'switch')[0].props.onClick(); });
    await settle();
    assert.ok(text().includes(fill(en['pgc.refused.OWNER_IS_ADMINISTRATOR'], { database: 'shop', user: 'shop_user' })), text());
  } finally { await unmount(); }

  const card = source('components/PostgreSQLClusters.tsx');
  const refusals = [...card.match(/const MOVE_REFUSALS = \[([^\]]+)\]/)[1].matchAll(/'([A-Z_]+)'/g)].map((m) => m[1]);
  assert.equal(refusals.length, 7);
  for (const code of refusals) {
    assert.ok(en[`pgc.refused.${code}`] && tr[`pgc.refused.${code}`], `no words for ${code}`);
    assert.match(en[`pgc.refused.${code}`], /nothing was changed|Nothing was changed/);
    assert.match(en[`pgc.refused.${code}`], /server’s administrator/);
  }
});

test('a server without postgresql-common and a failed read say so', async () => {
  await mount([{ ...clusters(), supported: false, clusters: [], offers: [] }]);
  try {
    assert.ok(text().includes(en['pgc.unsupported']));
  } finally { await unmount(); }
  await mount([{ state: 'unknown' }]);
  try {
    assert.ok(text().includes(en['pgc.unknown']));
    assert.equal(attr('data-pg-port-offer').length, 0);
  } finally { await unmount(); }
});

test('the catalogue part is complete in both languages and every key the card uses exists', () => {
  const card = source('components/PostgreSQLClusters.tsx');
  const used = new Set([...card.matchAll(/'(pgc\.[A-Za-z.]+)'/g)].map((m) => m[1]));
  for (const state of ['copied', 'switched', 'switched_back', 'source_dropped', 'copy_dropped']) used.add(`pgc.moves.state.${state}`);
  for (const state of ['copied', 'switched', 'switched_back']) used.add(`pgc.moves.next.${state}`);
  for (const action of ['switch', 'switch-back', 'drop-source', 'drop-copy']) {
    for (const key of [`pgc.moves.action.${action}`, `pgc.moves.done.${action}`, `pgc.moves.dialog.${action}.title`, `pgc.moves.dialog.${action}.body`]) used.add(key);
  }
  for (const key of used) {
    assert.ok(en[key], `no English for ${key}`);
    assert.ok(tr[key], `no Turkish for ${key}`);
  }
  for (const [enPart, trPart] of [[enDatabaseClustersScreens, trDatabaseClustersScreens], [enPgMoveOwnerScreens, trPgMoveOwnerScreens]]) {
    for (const key of Object.keys(enPart)) {
      assert.ok(trPart[key], `no Turkish for ${key}`);
      const placeholders = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(',');
      assert.equal(placeholders(trPart[key]), placeholders(enPart[key]), `${key}: different values`);
    }
  }
});

test('the PostgreSQL page shows the card, MariaDB says plainly why it has none, a removal names the databases', () => {
  assert.match(source('components/PostgreSQLManagement.tsx'), /<PostgreSQLClustersCard \/>/);
  assert.match(source('components/MariaDBManagement.tsx'), /t\('pgc\.mariadb\.noSideBySide'\)/);
  const list = source('components/ServiceList.tsx');
  assert.match(list, /t\('pgc\.removal\.holds'/);
  assert.match(list, /t\('pgc\.removal\.unknown'/);
  // The install goes through the component operation with the preview's confirmations.
  const card = source('components/PostgreSQLClusters.tsx');
  assert.match(card, /checkInstalls: true,\s*confirmInstalls: confirmed/);
  assert.match(card, /installPreviewURL\(\[\{ id: 'postgresql', package: offer\.package \}\]\)/);
});

// alpha.108 review: the copy proves rows at copy time only; writes after it
// block the switch and the removal of the source, said with the next action.
test('a source written after the copy is said, and the move dialog says the proof is at copy time', () => {
  const card = source('components/PostgreSQLClusters.tsx');
  assert.match(card, /SOURCE_CHANGED\$\/\.test\(code\)/);
  assert.match(card, /SOURCE_UNKNOWN\$\/\.test\(code\)/);
  for (const words of [en, tr]) {
    assert.ok(words['pgc.moves.sourceChanged'] && words['pgc.moves.sourceUnknown']);
  }
  assert.match(en['pgc.move.writes'], /at the time of the copy only/);
  assert.match(tr['pgc.move.writes'], /kopyalandığı andaki/);
});
