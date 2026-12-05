import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';

// 5 Dec 2026: an ordinary account saw "Outside connections could not be read
// right now" on a database's card, with nothing in the panel's log. The part
// now says why (no answer, not found for this account, or the server's coded
// error), who acts and what next; it keeps the last good answer, marked as
// possibly out of date, and keeps reading every 30 seconds, so it recovers by
// itself. A read changes nothing.
// Bölüm neden okunamadığını, kimin ne yapacağını söyler; son iyi yanıtı tutar
// ve 30 saniyede bir kendiliğinden yeniden okur.

const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');

const stub = dataModule(`
  import React from '${reactURL}';
  ${['Globe', 'Plus', 'Trash2', 'AlertTriangle'].map((name) => `export const ${name} = () => null;`).join('\n')}
  // The catalogue's words of a coded refusal stand in as "coded words".
  export const useI18n = () => ({ t: (key, vars) => (key === 'err.INTERNAL' ? 'coded words' : vars ? key + JSON.stringify(vars) : key), locale: 'xx' });
  export const useAuth = () => ({ role: globalThis.currentRole });
  export const useNavigate = () => () => {};
  export const showToast = () => {};
`);
const shared = sharedLayer(stub);
const routeCopy = (name) => compileSource(`i18n/${name}.ts`, (specifier) => (
  specifier === './index' ? stub : compileSource(`i18n/${specifier.slice(2)}.ts`, () => stub)
));
const own = { '/i18n/dbRemote': routeCopy('dbRemote'), '/auth/AuthContext': stub, '/router': stub, '/Toast': stub, '/i18n': stub };
const { DatabaseRemoteAccess } = await import(shared.compile('components/DatabaseRemoteAccess.tsx', own));
const { enDbRemote } = await import(compileSource('i18n/dbRemote/en.ts', () => stub));
const { trDbRemote } = await import(compileSource('i18n/dbRemote/tr.ts', () => stub));

const good = {
  engine: 'mysql', access: { may_edit: true, reason: '', grantor: '' },
  rules: [{ id: 3, user_id: 1, user: 'shop_user', address: '192.0.2.10', status: 'active', created_at: '', expires_at: '2026-12-06T10:00:00Z' }],
  users: [{ id: 1, username: 'shop_user' }], client: { host: 'db.example.test', port: 3306, ssl_mode: 'require' }, max_addresses_user: 10, your_address: '',
};
const json = (value, status = 200) => new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } });

let tree;
let calls = [];
let answer = () => json(good);
const originalFetch = globalThis.fetch;
const originalSetInterval = globalThis.setInterval;
const originalClearInterval = globalThis.clearInterval;
let timers = [];
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
const text = () => {
  const walk = (node) => (typeof node === 'string' ? node : !node ? '' : Array.isArray(node) ? node.map(walk).join(' ') : walk(node.children));
  return walk(tree.toJSON());
};
const byData = (name) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[name] !== undefined);

async function mount(role = 'customer') {
  globalThis.currentRole = role;
  calls = [];
  timers = [];
  // The 30-second refresh is driven by hand: each interval is kept and ticked.
  globalThis.setInterval = (fn, ms) => { const timer = { fn, ms, live: true }; timers.push(timer); return timer; };
  globalThis.clearInterval = (timer) => { if (timer) timer.live = false; };
  globalThis.fetch = async (input, init = {}) => {
    calls.push({ url: String(input), method: (init.method ?? 'GET').toUpperCase() });
    return answer();
  };
  await act(async () => { tree = Renderer.create(React.createElement(DatabaseRemoteAccess, { db: { id: 7, name: 'shop', type: 'mysql' } })); });
  await act(async () => { tree.root.find((node) => node.type === 'details').props.onToggle({ target: { open: true } }); await settled(); await settled(); });
}
async function tick() {
  const live = timers.filter((timer) => timer.live && timer.ms === 30_000);
  assert.equal(live.length, 1, 'the 30-second refresh is not running');
  await act(async () => { live[0].fn(); await settled(); await settled(); });
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  globalThis.setInterval = originalSetInterval;
  globalThis.clearInterval = originalClearInterval;
}

test('the words: the reason, who acts and the next action, in both languages', () => {
  for (const words of [enDbRemote, trDbRemote]) {
    for (const key of ['dbr.unread', 'dbr.unread.noAnswer', 'dbr.unread.noAnswer.next', 'dbr.unread.notFound', 'dbr.unread.notFound.next', 'dbr.unread.notFound.next.admin',
      'dbr.unread.error', 'dbr.unread.error.next', 'dbr.unread.error.next.admin', 'dbr.unread.earlier']) {
      assert.ok(words[key], key);
    }
    assert.match(words['dbr.unread.error'], /\{reason\}/);
  }
  assert.match(enDbRemote['dbr.unread.noAnswer.next'], /tries again by itself every 30 seconds/);
  assert.match(trDbRemote['dbr.unread.noAnswer.next'], /30 saniyede bir kendiliğinden/);
  assert.match(enDbRemote['dbr.unread.notFound.next'], /^You: reload the page\..*your provider acts/);
  assert.match(trDbRemote['dbr.unread.notFound.next'], /^Siz: sayfayı yeniden yükleyin\..*sağlayıcınız ilgilenir/);
  // The administrator's sentence names what the log line says (database_remote_handlers.go).
  assert.match(enDbRemote['dbr.unread.error.next.admin'], /grep "database remote view"/);
  assert.match(enDbRemote['dbr.unread.notFound.next.admin'], /grep "database-remote"/);
  const handler = readFileSync(new URL('../../cmd/panel/database_remote_handlers.go', import.meta.url), 'utf8');
  assert.match(handler, /"database remote view: database %d: %s: %w"/);
  assert.match(handler, /"\[404\]\[database-remote\] database %d: not found for account %d"/);
});

test('mounted: no answer says so, keeps the last good list marked out of date, and recovers by itself', async () => {
  try {
    await mount();
    assert.equal(byData('data-db-remote-rule').length, 1);
    assert.equal(byData('data-db-remote-unread').length, 0);
    // The next read gets no answer.
    answer = () => { throw new TypeError('network'); };
    await tick();
    assert.equal(byData('data-db-remote-unread')[0].props['data-db-remote-unread'], 'noAnswer');
    assert.ok(text().includes('dbr.unread.noAnswer') && text().includes('dbr.unread.noAnswer.next') && text().includes('dbr.retry'), text());
    assert.equal(byData('data-db-remote-rule').length, 1, 'the last good list was dropped');
    assert.equal(byData('data-db-remote-stale').length, 1, 'the earlier list is not marked');
    // Nothing is offered on the earlier answer.
    assert.equal(tree.root.findAll((node) => node.type === 'form').length, 0, 'a change was offered on an earlier answer');
    // It keeps reading every 30 seconds and recovers without a reload.
    answer = () => json(good);
    await tick();
    assert.equal(byData('data-db-remote-unread').length, 0);
    assert.equal(byData('data-db-remote-stale').length, 0);
    assert.equal(tree.root.findAll((node) => node.type === 'form').length, 1);
    assert.ok(calls.every((call) => call.method === 'GET'), 'a read changed something');
  } finally { await unmount(); answer = () => json(good); }
});

test('mounted: a first read that fails also reads again by itself', async () => {
  answer = () => json({ error: 'database not found', code: 'DATABASE_REMOTE_NOT_FOUND' }, 404);
  try {
    await mount();
    assert.equal(byData('data-db-remote-unread')[0].props['data-db-remote-unread'], 'notFound');
    assert.ok(text().includes('dbr.unread.notFound') && text().includes('dbr.unread.notFound.next') && !text().includes('dbr.unread.notFound.next.admin'), text());
    assert.equal(byData('data-db-remote-stale').length, 0, 'there was no earlier list to mark');
    answer = () => json(good);
    await tick();
    assert.equal(byData('data-db-remote-rule').length, 1);
  } finally { await unmount(); answer = () => json(good); }
});

test('mounted: a server error is worded from its code, with the administrator’s own next step', async () => {
  answer = () => json({ error: 'internal server error', code: 'INTERNAL' }, 500);
  try {
    await mount('admin');
    assert.equal(byData('data-db-remote-unread')[0].props['data-db-remote-unread'], 'error');
    assert.ok(text().includes('dbr.unread.error{"reason":"coded words"}'), text());
    assert.ok(!text().includes('internal server error'), 'the server’s English sentence was shown');
    assert.ok(text().includes('dbr.unread.error.next.admin'), text());
  } finally { await unmount(); answer = () => json(good); }
  answer = () => json({ error: 'internal server error', code: 'INTERNAL' }, 500);
  try {
    await mount('customer');
    assert.ok(text().includes('dbr.unread.error.next') && !text().includes('dbr.unread.error.next.admin'), text());
  } finally { await unmount(); answer = () => json(good); }
});

test('the part draws from the last good answer and refreshes after a failed read (source)', () => {
  const card = source('components/DatabaseRemoteAccess.tsx');
  assert.match(card, /const shown = lastKnown\(view\.remote\)\?\.value \?\? null;/);
  assert.match(card, /useRefreshEvery\(view, REFRESH_MS, open && \(live \|\| unread !== null\)\);/);
});
