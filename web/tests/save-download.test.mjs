// A system database's snapshot is asked for by the page itself (24 Dec 2026):
// a plain form cannot carry the sign-in proof, so its download was refused.
// Sistem veritabanı anlık görüntüsünü sayfanın kendisi ister.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileSource, dataModule } from './fixtures/shared-layer.mjs';

const errorURL = dataModule("export const readApiError = async (res) => ({ message: await res.text(), code: String(res.status) });");
const { saveDownload } = await import(compileSource('lib/download.ts', () => errorURL));

async function run(answer, ...args) {
  const kept = { fetch: globalThis.fetch, document: globalThis.document, create: URL.createObjectURL, revoke: URL.revokeObjectURL };
  const seen = { requests: [], saved: [] };
  globalThis.fetch = async (...request) => { seen.requests.push(request); return answer(); };
  globalThis.document = { body: { appendChild() {} }, createElement: () => ({ click() { seen.saved.push([this.download, this.href]); }, remove() {} }) };
  URL.createObjectURL = (blob) => `blob:${blob.size}`;
  URL.revokeObjectURL = () => {};
  try {
    return { ...seen, result: await saveDownload(...args) };
  } finally {
    globalThis.fetch = kept.fetch; globalThis.document = kept.document;
    URL.createObjectURL = kept.create; URL.revokeObjectURL = kept.revoke;
  }
}

test('a file asked for with a body is sent as it is and saved under its name', async () => {
  const request = { method: 'POST', body: new URLSearchParams({ download_token: 'a1' }) };
  const { requests, saved, result } = await run(() => new Response('12345'), '/x/snapshot-download', 'x.sqlite3', request);
  assert.equal(result, null);
  assert.deepEqual(requests, [['/x/snapshot-download', request]]);
  assert.deepEqual(saved, [['x.sqlite3', 'blob:5']]);
});

test('a refusal is given back and nothing is saved', async () => {
  const { saved, result } = await run(() => new Response('no', { status: 403 }), '/x', 'x');
  assert.deepEqual(result, { message: 'no', code: '403' });
  assert.deepEqual(saved, []);
});

test('the system databases screen builds no form and puts the token into no address', () => {
  const source = readFileSync(new URL('../src/components/SystemSQLiteManager.tsx', import.meta.url), 'utf8');
  assert.doesNotMatch(source, /createElement\('form'\)|\.submit\(/);
  assert.match(source, /snapshot-download`,[\s\S]{0,200}method: 'POST', body: new URLSearchParams\(\{ download_token: prepared\.download_token \}\)/);
});
