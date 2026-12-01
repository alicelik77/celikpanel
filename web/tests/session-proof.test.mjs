import assert from 'node:assert/strict';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import ts from 'typescript';

// Security lane A2, slice S1 (29 November 2026), required since slice S2 (1 December 2026): the sign-in proof on the
// page (src/auth/sessionProof.ts; the panel side is cmd/panel/signin_proof.go). The
// wrapper is the real module, loaded fresh for each case with a fake window.
//
// Giriş kanıtı, sayfa tarafı: sarmalayıcı gerçek modüldür, her durumda sahte bir
// pencereyle yeniden yüklenir.

const source = path => readFileSync(new URL(path, import.meta.url), 'utf8');
const compiled = ts.transpileModule(source('../src/auth/sessionProof.ts'), {
  compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
}).outputText;
let instance = 0;
const dataModule = text => 'data:text/javascript;base64,' + Buffer.from(text).toString('base64');

const ORIGIN = 'https://panel.example.test:1923';
const PROOF_A = 'a'.repeat(64);
const PROOF_B = 'b'.repeat(64);
const HEADER = 'X-CelikPanel-Session-Proof';

function memoryStorage() {
  const items = new Map();
  return {
    items,
    getItem: key => (items.has(key) ? items.get(key) : null),
    setItem: (key, value) => { items.set(key, String(value)); },
    removeItem: key => { items.delete(key); },
  };
}

function blockedStorage() {
  return {
    getItem: () => { throw new Error('blocked'); },
    setItem: () => { throw new Error('blocked'); },
    removeItem: () => { throw new Error('blocked'); },
  };
}

// One page: a fake window whose fetch records what it was given and answers
// from `reply`, then the real module loaded into it.
async function page({ storage = memoryStorage(), storageThrows = false, reply } = {}) {
  const sent = [];
  const network = async (input, init) => {
    const headers = new Headers(init?.headers ?? (input instanceof Request ? input.headers : undefined));
    const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    sent.push({ url, proof: headers.get(HEADER), init, input });
    return reply ? reply({ url, proof: headers.get(HEADER), count: sent.length, init, input }) : new Response(null, { status: 204 });
  };
  const fakeWindow = {
    location: { href: ORIGIN + '/settings', origin: ORIGIN, hostname: 'panel.example.test' },
    fetch: network,
  };
  const getStorage = () => { if (storageThrows) throw new Error('SecurityError'); return storage; };
  Object.defineProperty(fakeWindow, 'localStorage', { get: getStorage });
  Object.defineProperty(globalThis, 'localStorage', { get: getStorage, configurable: true });
  globalThis.window = fakeWindow;
  globalThis.location = fakeWindow.location;
  instance += 1;
  const module = await import(dataModule(compiled + `\n// page ${instance}\n`));
  return { module, sent, window: fakeWindow, storage, network };
}

const problem = (status, code) => new Response(JSON.stringify({ error: 'refused', code }), { status, headers: { 'Content-Type': 'application/json' } });
const withProofHeader = (proof, status = 200) => new Response('{}', { status, headers: { [HEADER]: proof, 'Content-Type': 'application/json' } });

test('the wrapper is installed at module load, once', async () => {
  const { window: w, network, module } = await page();
  assert.notEqual(w.fetch, network, 'window.fetch is wrapped when the module loads');
  const wrapped = w.fetch;
  module.installSessionProof(w);
  assert.equal(w.fetch, wrapped, 'a second install does not wrap twice');
  // main.tsx imports it before anything else, so no read of the page runs before it.
  const entry = source('../src/main.tsx');
  const firstImport = entry.match(/^import\s+[^\n]+$/m)?.[0];
  assert.equal(firstImport, "import './auth/sessionProof'");
});

test('the header goes only to this page\'s own /api/, with "absent" when nothing is held', async () => {
  const { window: w, sent } = await page();
  await w.fetch('/api/v1/auth/me');
  await w.fetch(new URL(ORIGIN + '/api/v1/domains'));
  await w.fetch(new Request(ORIGIN + '/api/v1/system/stats'));
  await w.fetch('/assets/index.js');
  await w.fetch('https://other.example.test/api/v1/auth/me');
  await w.fetch('https://panel.example.test:1924/api/v1/auth/me');
  await w.fetch('http://panel.example.test:1923/api/v1/auth/me');
  assert.deepEqual(sent.map(item => item.proof), ['absent', 'absent', 'absent', null, null, null, null]);
});

test('a proof in a same-origin /api/ answer is kept and sent; a wrong form or another origin is not', async () => {
  let answer = () => withProofHeader(PROOF_A);
  const { window: w, sent, storage } = await page({ reply: () => answer() });
  await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A);
  answer = () => new Response(null, { status: 204 });
  await w.fetch('/api/v1/domains', { headers: { 'X-Other': '1' } });
  assert.equal(sent.at(-1).proof, PROOF_A);
  assert.equal(new Headers(sent.at(-1).init.headers).get('X-Other'), '1', 'the request\'s own headers are kept');
  // Not a proof's form: not kept.
  answer = () => withProofHeader('not-a-proof');
  await w.fetch('/api/v1/domains');
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A);
  // An answer that ended at another origin never hands the page a proof.
  answer = () => { const response = withProofHeader(PROOF_B); Object.defineProperty(response, 'url', { value: 'https://other.example.test/api/v1/x' }); return response; };
  await w.fetch('/api/v1/domains');
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A);
  // A request to another origin is never read for a proof.
  answer = () => withProofHeader(PROOF_B);
  await w.fetch('https://other.example.test/api/v1/auth/login');
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A);
});

// The page stores only proofs of its FORM; the panel's form is pinned on the Go
// side (signinProofPageForm in cmd/panel/signin_proof_test.go, which checks every
// proof the server issues). The two are read from their sources here, so they
// cannot drift apart silently.
test('the page accepts exactly the form of proof the panel issues', () => {
  const page = source('../src/auth/sessionProof.ts').match(/^const FORM = \/(.+)\/;$/m)?.[1];
  const panel = source('../../cmd/panel/signin_proof_test.go').match(/^const signinProofPageForm = `([^`]+)`$/m)?.[1];
  assert.ok(page, 'FORM is found in sessionProof.ts');
  assert.ok(panel, 'signinProofPageForm is found in signin_proof_test.go');
  assert.equal(page, panel, 'the page\'s FORM and the form the panel\'s test pins are the same');
});

test('a 401 never deletes the proof; this page\'s own sign-out does', async () => {
  let answer = () => problem(401, 'SIGNIN_PROOF_MISMATCH');
  const storage = memoryStorage();
  storage.setItem('celikpanel.signin-proof', PROOF_A);
  const { window: w, sent } = await page({ storage, reply: () => answer() });
  await w.fetch('/api/v1/domains');
  await w.fetch('/api/v1/auth/me');
  answer = () => problem(401, 'AUTH_REQUIRED');
  await w.fetch('/api/v1/auth/me');
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A, 'kept after 401s');
  assert.equal(sent.length, 3, 'nothing was sent twice: the proof did not change');
  answer = () => new Response(null, { status: 204 });
  await w.fetch('/api/v1/auth/logout', { method: 'POST' });
  assert.equal(sent.at(-1).proof, PROOF_A, 'the sign-out itself carries the proof');
  assert.equal(storage.getItem('celikpanel.signin-proof'), null, 'deleted by the sign-out');
  await w.fetch('/api/v1/auth/me');
  assert.equal(sent.at(-1).proof, 'absent');
});

test('a refusal for the proof while another tab replaced it is sent once more with the new proof', async () => {
  const storage = memoryStorage();
  storage.setItem('celikpanel.signin-proof', PROOF_A);
  const { window: w, sent } = await page({
    storage,
    reply: ({ count }) => {
      // Another tab signs in while the first request is away.
      if (count === 1) { storage.setItem('celikpanel.signin-proof', PROOF_B); return problem(401, 'SIGNIN_PROOF_MISMATCH'); }
      return problem(401, 'SIGNIN_PROOF_MISMATCH');
    },
  });
  const response = await w.fetch('/api/v1/domains', { method: 'PUT', body: '{"a":1}' });
  assert.deepEqual(sent.map(item => item.proof), [PROOF_A, PROOF_B], 'one retry, with the new proof');
  assert.equal(sent[1].init.body, '{"a":1}', 'the same body');
  assert.equal(response.status, 401, 'still refused: the second answer is the page\'s');
  // Any other 401 is not repeated, even when the proof changed.
  sent.length = 0;
  const second = await page({
    storage,
    reply: ({ count }) => {
      if (count === 1) { storage.setItem('celikpanel.signin-proof', PROOF_A); return problem(401, 'AUTH_REQUIRED'); }
      return new Response(null, { status: 204 });
    },
  });
  await second.window.fetch('/api/v1/domains', { method: 'POST', body: '{}' });
  assert.equal(second.sent.length, 1);
  // A body that cannot be sent twice is not repeated.
  const third = await page({
    storage,
    reply: ({ count }) => {
      if (count === 1) { storage.setItem('celikpanel.signin-proof', PROOF_B); return problem(401, 'SIGNIN_PROOF_MISMATCH'); }
      return new Response(null, { status: 204 });
    },
  });
  await third.window.fetch('/api/v1/domains', { method: 'POST', body: new ReadableStream(), duplex: 'half' });
  assert.equal(third.sent.length, 1);
});

test('storage blocked: the proof lives in memory for the tab and the sign-in page is told once', async () => {
  for (const options of [{ storage: blockedStorage() }, { storageThrows: true }]) {
    let answer = () => withProofHeader(PROOF_A);
    const { window: w, sent, module } = await page({ ...options, reply: () => answer() });
    assert.equal(module.sessionProofKeptInMemory(), true);
    assert.equal(module.takeSessionProofStorageNotice(), true);
    assert.equal(module.takeSessionProofStorageNotice(), false, 'said once');
    await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
    answer = () => new Response(null, { status: 204 });
    await w.fetch('/api/v1/domains');
    assert.equal(sent.at(-1).proof, PROOF_A, 'kept in memory');
    // A reload, a second tab and the update page's own reload are a new page: it holds nothing, sends "absent"
    // (with the proof required: one sign-in each) and its sign-in page says why again.
    const reloaded = await page({ ...options });
    await reloaded.window.fetch('/api/v1/auth/me');
    assert.equal(reloaded.sent.at(-1).proof, 'absent');
    assert.equal(reloaded.module.takeSessionProofStorageNotice(), true, 'said again on the new load');
    await w.fetch('/api/v1/auth/logout', { method: 'POST' });
    await w.fetch('/api/v1/auth/me');
    assert.equal(sent.at(-1).proof, 'absent');
  }
  const working = await page();
  assert.equal(working.module.sessionProofKeptInMemory(), false);
  assert.equal(working.module.takeSessionProofStorageNotice(), false);
});

// Slice S2 (1 December 2026): the proof is required. Something between the browser and the panel that drops unknown
// response headers lets the cookie through and not the proof; every request of that session is then refused. The page
// must not enter the panel, be refused and sign in again for ever: it ends that session with its own sign-out (which
// needs no proof), stays on the sign-in page and says why on every load while it lasts.
const json = body => () => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } });
const LOST = 'celikpanel.signin-proof.lost';
const endsOk = answer => ({ url }) => url.endsWith('/auth/logout') ? new Response(null, { status: 204 }) : answer();

const NOT_DELIVERED = 'proofNotDelivered';
const TWO_FACTOR_ON = 'proofTwoFactorOn';
const available = () => new Response(JSON.stringify({ schema: 'celikpanel-panel-availability/v1', state: 'ready' }), { status: 200, headers: { 'Content-Type': 'application/json' } });

// Fix round 1, point 1: the reason is cleared only when the panel's own access check (auth/me, panel/availability)
// answers a request that carried the stored proof, not by a sign-in's answer alone (it can carry the proof while the
// page's requests lose it). The two earlier assertions "a stored proof clears it" changed for that.
test('a sign-in answered without the proof: the session is ended, the reason is kept for every load, and a working sign-in clears it', async () => {
  const storage = memoryStorage();
  storage.setItem('celikpanel.signin-proof', PROOF_A);
  let answer = json({ totp_required: true, pending_token: 'pending' });
  const { window: w, sent, module } = await page({ storage, reply: endsOk(() => answer()) });
  // The first step of a two-factor sign-in gives no session, and a refused sign-in none either: neither is a proof
  // that went missing, and nothing is ended.
  await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  answer = () => problem(401, 'INVALID_CREDENTIALS');
  await w.fetch('/api/v1/auth/login/totp', { method: 'POST', body: '{}' });
  assert.equal(module.sessionProofNotDelivered(), null);
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A);
  assert.equal(sent.filter(item => item.url.endsWith('/auth/logout')).length, 0);
  // The second step gives a session and its answer carries no proof.
  answer = json({ username: 'admin' });
  const second = await w.fetch('/api/v1/auth/login/totp', { method: 'POST', body: '{}' });
  assert.equal(second.status, 200, 'a sign-in\'s own answer is returned as it is: its first read lands on the sign-in page with no error line');
  assert.equal(module.sessionProofNotDelivered(), NOT_DELIVERED, 'remembered');
  assert.equal(storage.getItem(LOST), NOT_DELIVERED, 'kept for every tab and after a reload');
  assert.equal(storage.getItem('celikpanel.signin-proof'), null, 'the proof of the earlier sign-in is dropped');
  const end = sent.at(-1);
  assert.equal(end.url, '/api/v1/auth/logout', 'the session that sign-in opened is ended at once');
  assert.equal(end.init.method, 'POST');
  assert.equal(end.proof, 'absent', 'the sign-out is accepted without the proof');
  // The page never falls back to sending no header: the panel requires it.
  answer = () => problem(401, 'AUTH_REQUIRED');
  await w.fetch('/api/v1/auth/me');
  assert.equal(sent.at(-1).proof, 'absent');
  await w.fetch('/api/v1/auth/logout', { method: 'POST' });
  assert.equal(module.sessionProofNotDelivered(), NOT_DELIVERED, 'a sign-out keeps it');
  // The next page on this browser: the reason holds on every load, not once.
  const next = await page({ storage, reply: endsOk(() => answer()) });
  assert.equal(next.module.sessionProofNotDelivered(), NOT_DELIVERED);
  assert.equal(next.module.sessionProofNotDelivered(), NOT_DELIVERED, 'asked again, still there');
  await next.window.fetch('/api/v1/auth/me');
  assert.equal(next.sent.at(-1).proof, 'absent');
  // A plain sign-in without the proof again: ended again, still the reason.
  answer = json({ username: 'admin' });
  await next.window.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(next.sent.at(-1).url, '/api/v1/auth/logout');
  assert.equal(next.module.sessionProofNotDelivered(), NOT_DELIVERED);
  // A sign-in whose answer carries the proof: kept, nothing ended; the reason stays until the access check answers.
  answer = () => withProofHeader(PROOF_B);
  const before = next.sent.length;
  await next.window.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(next.sent.length, before + 1, 'no sign-out after a sign-in that carried its proof');
  assert.equal(next.module.sessionProofNotDelivered(), NOT_DELIVERED, 'not cleared by the sign-in\'s answer alone');
  // A read that is not the access check does not clear it either; the access check with the proof does.
  answer = () => new Response(null, { status: 204 });
  await next.window.fetch('/api/v1/domains');
  assert.equal(next.sent.at(-1).proof, PROOF_B);
  assert.equal(next.module.sessionProofNotDelivered(), NOT_DELIVERED);
  answer = available;
  await next.window.fetch('/api/v1/panel/availability');
  assert.equal(next.module.sessionProofNotDelivered(), null, 'cleared: the proof got through both ways');
  assert.equal(storage.getItem(LOST), null);
  // With storage blocked: the mark lives in memory for the tab, the session is ended all the same.
  answer = json({ username: 'admin' });
  const closed = await page({ storage: blockedStorage(), reply: endsOk(() => answer()) });
  await closed.window.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(closed.module.sessionProofNotDelivered(), NOT_DELIVERED);
  assert.equal(closed.sent.at(-1).url, '/api/v1/auth/logout');
});

// Fix round 1, point 1: something on the way removes the header from the page's REQUESTS and lets it through in the
// panel's answers. The fake panel below keeps one session per sign-in and answers as cmd/panel does: the right proof
// passes, a missing header or "absent" is SIGNIN_PROOF_MISSING; the sign-out needs no proof. `dropping` is the thing on
// the way.
function panelBehind() {
  const state = { dropping: true, session: null, issued: 0, signedOut: 0 };
  const reply = ({ url, proof, init }) => {
    const arriving = state.dropping ? null : proof;
    if (url.endsWith('/auth/login')) {
      state.issued += 1;
      state.session = (state.issued % 2 ? 'c' : 'd').repeat(64);
      return new Response(JSON.stringify({ username: 'admin' }), { status: 200, headers: { [HEADER]: state.session, 'Content-Type': 'application/json' } });
    }
    if (url.endsWith('/auth/logout') && init?.method === 'POST') {
      state.signedOut += 1;
      state.session = null;
      return new Response(null, { status: 204 });
    }
    if (!state.session) return problem(401, 'AUTH_REQUIRED');
    if (arriving === state.session) return url.endsWith('/panel/availability') ? available() : new Response('{}', { status: 200 });
    return problem(401, arriving === null || arriving === 'absent' ? 'SIGNIN_PROOF_MISSING' : 'SIGNIN_PROOF_MISMATCH');
  };
  return { state, reply };
}

test('a proof removed from the page\'s requests ends in the reason, not in a loop', async () => {
  const storage = memoryStorage();
  const panel = panelBehind();
  const { window: w, sent, module } = await page({ storage, reply: panel.reply });
  // The sign-in works and its answer carries the proof: the page keeps it, nothing is ended.
  await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(storage.getItem('celikpanel.signin-proof'), 'c'.repeat(64));
  assert.equal(module.sessionProofNotDelivered(), null);
  // The first read carries the stored proof; it is removed on the way and the panel answers SIGNIN_PROOF_MISSING.
  const first = await w.fetch('/api/v1/panel/availability');
  assert.equal(sent.at(-2).proof, 'c'.repeat(64), 'the read left with the stored proof');
  assert.equal(first.status, 401, 'the refusal is passed on: the sign-in page is drawn at once');
  assert.equal(module.sessionProofNotDelivered(), NOT_DELIVERED, 'the reason, not "site data cleared"');
  assert.equal(storage.getItem(LOST), NOT_DELIVERED, 'for every load');
  assert.equal(storage.getItem('celikpanel.signin-proof'), null, 'the proof of a session this browser cannot use is dropped');
  assert.deepEqual([sent.at(-1).url, sent.at(-1).proof], ['/api/v1/auth/logout', 'absent'], 'the session is signed out by the page');
  assert.equal(panel.state.signedOut, 1);
  assert.equal(panel.state.session, null, 'the session is ended on the panel');
  // No loop: further reads (other parts of the page) send nothing more and do not sign out again.
  const count = sent.length;
  await w.fetch('/api/v1/auth/me');
  assert.equal(sent.length, count + 1, 'one read, no second sign-out');
  assert.equal(panel.state.signedOut, 1);
  // The next sign-in does not hide the reason (its answer alone proves nothing); two reads that leave with the same
  // proof at once end that session once.
  await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(module.sessionProofNotDelivered(), NOT_DELIVERED, 'the reason stays readable across the sign-in');
  await Promise.all([w.fetch('/api/v1/auth/me'), w.fetch('/api/v1/panel/availability')]);
  assert.equal(panel.state.signedOut, 2, 'one sign-out for both');
  assert.equal(module.sessionProofNotDelivered(), NOT_DELIVERED);
  // A new load of the page: the reason is there before anything is sent.
  const reloaded = await page({ storage, reply: panel.reply });
  assert.equal(reloaded.module.sessionProofNotDelivered(), NOT_DELIVERED);
  // The cause is gone: one sign-in works and the reason goes.
  panel.state.dropping = false;
  await reloaded.window.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  const ok = await reloaded.window.fetch('/api/v1/panel/availability');
  assert.equal(ok.status, 200);
  assert.equal(reloaded.module.sessionProofNotDelivered(), null, 'the reason goes once a sign-in works');
  assert.equal(storage.getItem(LOST), null);
  assert.equal(panel.state.signedOut, 2, 'nothing more was signed out');
  assert.equal((await reloaded.window.fetch('/api/v1/domains')).status, 200);
});

// "From before the update" with no proof held is this browser's own state; with a stored proof see the next test.
test('only a stored proof answered "missing" is a proof lost on the way', async () => {
  // No proof held ("absent" sent): SIGNIN_PROOF_MISSING is this browser's own state (site data cleared, another
  // address), not something on the way: no mark, no sign-out. A mismatch, a sign-in from before the update with no
  // proof held, or no session neither.
  for (const [stored, code] of [[null, 'SIGNIN_PROOF_MISSING'], [null, 'SIGNIN_FROM_BEFORE_UPDATE'], [PROOF_A, 'SIGNIN_PROOF_MISMATCH'], [PROOF_A, 'AUTH_REQUIRED']]) {
    const storage = memoryStorage();
    if (stored) storage.setItem('celikpanel.signin-proof', stored);
    const { window: w, sent, module } = await page({ storage, reply: () => problem(401, code) });
    await w.fetch('/api/v1/auth/me');
    assert.equal(sent.length, 1, `${code}: nothing more is sent`);
    assert.equal(module.sessionProofNotDelivered(), null, code);
    assert.equal(storage.getItem('celikpanel.signin-proof'), stored, `${code}: the proof is kept`);
  }
});

// Third fix round: the panel also answers SIGNIN_FROM_BEFORE_UPDATE once the proof was accepted (the cookie-names
// transition, cmd/panel/middleware.go and signin_cookies.go), and earlier releases give it for a wrong value, so a
// stored proof answered that way is not a proof lost on the way: the person reads "updated" once.
test('a stored proof answered "from before the update" is not a proof lost on the way', async () => {
  const storage = memoryStorage();
  storage.setItem('celikpanel.signin-proof', PROOF_A);
  const answer = problem(401, 'SIGNIN_FROM_BEFORE_UPDATE');
  const { window: w, sent, module } = await page({ storage, reply: endsOk(() => answer) });
  const first = await w.fetch('/api/v1/auth/me');
  assert.equal(sent[0].proof, PROOF_A, 'the read left with the stored proof');
  assert.equal(first, answer, 'the answer goes on to the page unchanged');
  assert.equal(sent.length, 1, 'no sign-out by the page, nothing sent again');
  assert.equal(module.sessionProofNotDelivered(), null, 'no "lost" mark');
  assert.equal(storage.getItem(LOST), null);
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A, 'the proof is kept');
  const refusal = await import(dataModule(ts.transpileModule(source('../src/auth/signinRefusal.ts'), {
    compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
  }).outputText));
  assert.equal(await refusal.refusalOf(first), 'beforeUpdate', 'the sign-in page shows the "updated" words');
});

// Second fix round, point 2 (a): a request that left with the stored proof while another one took the not-delivered
// branch (which ends the session and drops the proof) is not sent once more with "absent": its refusal goes on.
test('a request that left with the proof is not sent again once the page ended its session', async () => {
  const storage = memoryStorage();
  storage.setItem('celikpanel.signin-proof', PROOF_A);
  let release;
  const late = new Promise(resolve => { release = resolve; });
  const { window: w, sent, module } = await page({
    storage,
    reply: ({ url }) => url.endsWith('/auth/logout') ? new Response(null, { status: 204 })
      : url.endsWith('/domains') ? late.then(() => problem(401, 'SIGNIN_PROOF_MISSING')) : problem(401, 'SIGNIN_PROOF_MISSING'),
  });
  const slow = w.fetch('/api/v1/domains', { method: 'PUT', body: '{}' });
  await w.fetch('/api/v1/auth/me');
  assert.equal(module.sessionProofNotDelivered(), NOT_DELIVERED);
  assert.equal(storage.getItem('celikpanel.signin-proof'), null, 'the page ended its session');
  release();
  assert.equal((await slow).status, 401, 'the refusal goes on to the page');
  assert.deepEqual(sent.filter(item => item.url.endsWith('/domains')).map(item => item.proof), [PROOF_A], 'sent once, never again with "absent"');
  assert.equal(sent.filter(item => item.url.endsWith('/auth/logout')).length, 1, 'one sign-out');
});

// Second fix round, point 2 (b): the page's own sign-out in the not-delivered branch that fails at the network level
// does not make the request fail: the answer the page was going to get is returned.
test('a sign-out that cannot be sent does not fail the request that lost its proof', async () => {
  for (const [path, answer, status] of [['/api/v1/auth/me', () => problem(401, 'SIGNIN_PROOF_MISSING'), 401],
    ['/api/v1/auth/login', json({ username: 'admin' }), 200], ['/api/v1/auth/2fa/disable', json({ success: true }), 401]]) {
    const storage = memoryStorage();
    storage.setItem('celikpanel.signin-proof', PROOF_A);
    const { window: w, sent, module } = await page({
      storage,
      reply: ({ url }) => { if (url.endsWith('/auth/logout')) throw new TypeError('Failed to fetch'); return answer(); },
    });
    const response = await w.fetch(path, { method: 'POST', body: '{}' });
    assert.equal(response.status, status, `${path}: the answer, not "cannot reach"`);
    assert.equal(module.sessionProofNotDelivered(), NOT_DELIVERED, path);
    assert.equal(sent.at(-1).url, '/api/v1/auth/logout', `${path}: the sign-out was tried`);
  }
});

test('"Log in as", Return and the two-factor changes answered without the proof end in the reason, not in a half-signed-in page', async () => {
  for (const path of ['/api/v1/users/12/impersonate', '/api/v1/auth/unimpersonate', '/api/v1/auth/2fa/setup', '/api/v1/auth/2fa/enable', '/api/v1/auth/2fa/disable']) {
    const storage = memoryStorage();
    storage.setItem('celikpanel.signin-proof', PROOF_A);
    let answer = json({ success: true });
    const { window: w, sent, module } = await page({ storage, reply: endsOk(() => answer()) });
    const response = await w.fetch(path, { method: 'POST', body: '{}' });
    assert.equal(sent[0].proof, PROOF_A, `${path}: the request itself carries the session's proof`);
    assert.equal(response.status, 401, `${path}: refused for the page, so the global watch draws the sign-in page at once`);
    // Fix round 1, point 6 (a): turning two-factor on says that the change was applied.
    assert.equal(module.sessionProofNotDelivered(), path.endsWith('/2fa/enable') ? TWO_FACTOR_ON : NOT_DELIVERED, path);
    assert.equal(storage.getItem('celikpanel.signin-proof'), null, `${path}: the old proof no longer fits the new cookie`);
    assert.deepEqual([sent.at(-1).url, sent.at(-1).proof], ['/api/v1/auth/logout', 'absent'], `${path}: the new session is ended`);
    // The same answer with its proof: kept, nothing ended, the answer passed on; the access check then clears the
    // reason (fix round 1, point 1: not the answer alone).
    answer = () => withProofHeader(PROOF_B);
    const count = sent.length;
    const fine = await w.fetch(path, { method: 'POST', body: '{}' });
    assert.equal(fine.status, 200, path);
    assert.equal(sent.length, count + 1, `${path}: no sign-out`);
    assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_B, path);
    answer = available;
    await w.fetch('/api/v1/auth/me');
    assert.equal(module.sessionProofNotDelivered(), null, path);
  }
  // Answers that give no session are never read for it: a refused change, new recovery codes, any other path.
  for (const [path, reply] of [['/api/v1/users/12/impersonate', () => problem(409, 'X')], ['/api/v1/auth/2fa/recovery/regenerate', json({ codes: [] })],
    ['/api/v1/auth/password', json({ success: true })], ['/api/v1/users/12', json({ success: true })]]) {
    const { window: w, sent, module } = await page({ reply });
    await w.fetch(path, { method: 'POST', body: '{}' });
    assert.equal(sent.length, 1, `${path}: nothing more is sent`);
    assert.equal(module.sessionProofNotDelivered(), null, path);
  }
});

// Fix round 1, point 6 (a): the two-factor reason is not replaced by the plain one before a sign-in works (the person
// still has to read that two-factor is on and how to make new recovery codes).
test('the two-factor reason stays until a sign-in works', async () => {
  const storage = memoryStorage();
  storage.setItem('celikpanel.signin-proof', PROOF_A);
  const panel = panelBehind();
  const { window: w, module } = await page({ storage, reply: args => args.url.endsWith('/2fa/enable') ? json({ success: true })() : panel.reply(args) });
  await w.fetch('/api/v1/auth/2fa/enable', { method: 'POST', body: '{}' });
  assert.equal(module.sessionProofNotDelivered(), TWO_FACTOR_ON);
  // The next sign-in loses its proof on the way too: still the two-factor reason.
  await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  await w.fetch('/api/v1/panel/availability');
  assert.equal(module.sessionProofNotDelivered(), TWO_FACTOR_ON);
  panel.state.dropping = false;
  await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  await w.fetch('/api/v1/panel/availability');
  assert.equal(module.sessionProofNotDelivered(), null);
});

// The answers the page treats as giving a session are exactly the ones the panel hands a proof with
// (signinProofSessionAnswers in cmd/panel/signin_proof_test.go: each handler the Go side's source scan finds giving a
// session, with its path; a new one fails there until it is named, and here until SESSION matches its path).
test('the page knows every answer that gives a session', () => {
  const pattern = new RegExp(source('../src/auth/sessionProof.ts').match(/^const SESSION = \/(.+)\/;$/m)?.[1]);
  const block = source('../../cmd/panel/signin_proof_test.go').match(/^var signinProofSessionAnswers = map\[string\]string\{([\s\S]+?)\n\}/m)?.[1];
  assert.ok(block, 'signinProofSessionAnswers is found in signin_proof_test.go');
  const paths = [...block.matchAll(/"handle\w+":\s*"([^"]+)"/g)].map(match => match[1].replace('{id}', '12'));
  assert.equal(paths.length, block.trim().split('\n').length, 'every line of the list is read');
  assert.ok(paths.length >= 7);
  for (const path of paths) assert.match(path, pattern, path);
  for (const path of ['/api/v1/auth/me', '/api/v1/auth/logout', '/api/v1/auth/password', '/api/v1/auth/2fa/recovery/regenerate', '/api/v1/auth/2fa/status',
    '/api/v1/users/12', '/api/v1/users/12/impersonate/x', '/api/v1/auth/login/totp/x', '/api/v1/auth/loginx']) {
    assert.doesNotMatch(path, pattern, path);
  }
  // The other direction (second fix round, point 3): SESSION matches no other path of the panel's API. The corpus is
  // every /api/ path the page's own source requests (SESSION only ever sees the page's own requests: the wrapper
  // wraps this page's fetch), with the file's path constants resolved and any other ${…} read as an id, together with
  // every /api/ path the panel's Go source names (its routes and sub-routes; a route ending in / also with an id).
  const corpus = apiPathCorpus();
  const listed = new Set(paths);
  for (const path of listed) assert.ok(corpus.has(path), `the corpus holds the listed ${path}: the scan resolves the page's own paths`);
  assert.ok(corpus.size > 300, `the corpus has only ${corpus.size} paths`);
  const beyond = regexp => [...corpus].filter(path => regexp.test(path) && !listed.has(path));
  assert.deepEqual(beyond(pattern), [], 'SESSION matches a path that the panel\'s list of session-giving answers does not name');
  // The check sees a path added to SESSION alone (a read of the page, a route of the panel).
  for (const added of ['auth\\/password', 'users\\/\\d+\\/suspension', 'auth\\/sessions']) {
    const widened = new RegExp(pattern.source.replace('^\\/api\\/v1\\/(', `^\\/api\\/v1\\/(${added}|`));
    assert.notEqual(widened.source, pattern.source);
    assert.ok(beyond(widened).length > 0, `the corpus would not show ${added} added to SESSION alone`);
  }
});

// Every /api/ path the page's source (web/src) and the panel's Go source (cmd/panel, no tests) spell.
function apiPathCorpus() {
  const corpus = new Set();
  const files = [];
  const walk = (dir, keep) => {
    for (const name of readdirSync(dir)) {
      const path = join(dir, name);
      if (statSync(path).isDirectory()) walk(path, keep);
      else if (keep(name)) files.push(path);
    }
  };
  walk(fileURLToPath(new URL('../src/', import.meta.url)), name => /\.(ts|tsx)$/.test(name) && !/\.test\./.test(name));
  const pageFiles = files.length;
  walk(fileURLToPath(new URL('../../cmd/panel/', import.meta.url)), name => name.endsWith('.go') && !name.endsWith('_test.go'));
  const constant = /const\s+([A-Z][A-Z0-9_]*)\s*=\s*(['"`])(\/api\/[^'"`]*)\2/g;
  const global = new Map();
  const texts = files.map(file => readFileSync(file, 'utf8'));
  texts.slice(0, pageFiles).forEach(text => { for (const [, name, , value] of text.matchAll(constant)) if (!global.has(name)) global.set(name, value); });
  texts.forEach((text, index) => {
    if (index < pageFiles) {
      const own = new Map([...text.matchAll(constant)].map(([, name, , value]) => [name, value]));
      text = text.replace(/\$\{([A-Za-z_][A-Za-z0-9_]*)\}/g, (all, name) => own.get(name) ?? global.get(name) ?? all).replace(/\$\{[^}]*\}/g, '12');
    }
    for (const [, path] of text.matchAll(/['"`](\/api\/[^'"`\s?#]*)/g)) {
      corpus.add(path);
      if (path.endsWith('/')) corpus.add(path + '12');
    }
  });
  return corpus;
}

test('every access to storage is inside try/catch', () => {
  const text = source('../src/auth/sessionProof.ts');
  // Every line that names localStorage stands inside a try block: the nearest
  // try/catch above it is still open.
  const lines = text.split('\n');
  let seen = 0;
  lines.forEach((line, index) => {
    if (!/\blocalStorage\b/.test(line) || /^\s*(\*|\/\/)/.test(line)) return;
    seen += 1;
    const above = lines.slice(0, index).join('\n');
    assert.ok(above.lastIndexOf('try {') > above.lastIndexOf('} catch'), `line ${index + 1} is outside try: ${line.trim()}`);
  });
  assert.equal(seen, 3, 'the scan sees the three storage accesses (fix round 1: one reader and one writer for the proof, the reason and the check at load)');
});

test('the refusals are the sign-in page\'s reasons, in English and Turkish', async () => {
  const refusal = await import(dataModule(ts.transpileModule(source('../src/auth/signinRefusal.ts'), {
    compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
  }).outputText));
  assert.equal(await refusal.refusalOf(problem(401, 'SIGNIN_PROOF_MISSING')), 'proofMissing');
  assert.equal(await refusal.refusalOf(problem(401, 'SIGNIN_PROOF_MISMATCH')), 'proofMismatch');
  assert.equal(await refusal.refusalOf(problem(401, 'SIGNIN_FROM_BEFORE_UPDATE')), 'beforeUpdate');
  const guidance = source('../src/components/AccessGuidance.tsx');
  assert.match(guidance, /proofMissing: 'accessHold\.signinProofMissing'/);
  assert.match(guidance, /proofMismatch: 'accessHold\.signinProofMismatch'/);
  assert.match(guidance, /proofNotDelivered: 'accessHold\.signinProofNotDelivered'/);
  const value = (file, key) => source(`../src/i18n/${file}.ts`).match(new RegExp(`'${key.replace('.', '\\.')}': "([^"]+)",`))?.[1];
  for (const key of ['accessHold.signinProofMissing', 'accessHold.signinProofMismatch', 'accessHold.signinProofNotKept', 'accessHold.signinProofNotDelivered',
    'accessHold.signinProofTwoFactorOn']) {
    for (const shell of ['en', 'tr']) assert.equal(value(shell, key), undefined, `${key} must not grow the boot payload`);
  }
  // Slice S2: a sign-in made by a page of an earlier release holds no proof either (point 3).
  assert.equal(value('screens/setup/en', 'accessHold.signinProofMissing'),
    "This browser does not hold the panel's sign-in key for this sign-in: its site data was cleared, the panel was opened at another address or port, or the sign-in was made by a page of an earlier panel release. Sign in again; nothing on the server was changed.");
  assert.equal(value('screens/setup/tr', 'accessHold.signinProofMissing'),
    'Bu tarayıcıda bu girişin anahtarı yok: site verileri silinmiş, panel başka bir adreste veya bağlantı noktasında açılmış ya da giriş panelin önceki bir sürümünün sayfasından yapılmış. Yeniden giriş yapın; sunucuda hiçbir şey değişmedi.');
  assert.match(value('screens/setup/en', 'accessHold.signinProofMismatch'), /does not belong to this page's sign-in.*another website or service on \{host\} is replacing the panel's cookie/);
  assert.match(value('screens/setup/tr', 'accessHold.signinProofMismatch'), /bu sayfanın girişine ait değil.*\{host\} üzerindeki başka bir site ya da hizmet panelin çerezini değiştiriyor/);
  assert.equal(value('screens/setup/en', 'accessHold.signinProofNotKept'),
    'This browser does not let the panel keep its sign-in key, so you will have to sign in again when this tab closes, when the page reloads, and in every new tab.');
  assert.equal(value('screens/setup/tr', 'accessHold.signinProofNotKept'),
    'Bu tarayıcı panelin giriş anahtarını saklamasına izin vermiyor; bu yüzden bu sekme kapanınca, sayfa yeniden yüklenince ve her yeni sekmede yeniden giriş yapmanız gerekir.');
  // The sign-in page draws the storage line once per load through the guidance part.
  const login = source('../src/components/Login.tsx');
  assert.match(login, /useState\(takeSessionProofStorageNotice\)/);
  assert.match(login, /proofInMemory && guidance && screensReady && <guidance\.SigninProofStorageNotice \/>/);
  // The proof not getting through (slice S2, point 4; fix round 1, point 1: in either direction): the reason, read on
  // every render of every load (no useState, no "said once"), in place of any other; EN and TR.
  assert.match(login, /const refusal = sessionProofNotDelivered\(\) \?\? given;/);
  assert.match(login, /\(sessionEnded \|\| refusal\) && guidance && screensReady && <guidance\.SessionEndedNotice reason=\{refusal\} \/>/);
  assert.doesNotMatch(login, /takeSessionProofNotDeliveredNotice|SigninProofNotDeliveredNotice/);
  assert.doesNotMatch(source('../src/auth/sessionProof.ts'), /takeSessionProofNotDeliveredNotice/);
  // Second fix round, point 4: whoever runs what stands in the way acts (it can be on the person's own side), and the
  // browser was signed out (not "again").
  assert.equal(value('screens/setup/en', 'accessHold.signinProofNotDelivered'),
    "Something on the way between this browser and the panel removed the panel's sign-in key, so the panel cannot be used from here: it requires that key with every request. This browser was signed out; nothing on the server was changed. Whoever runs what stands between this browser and the panel (a proxy or a security program in front of the server, or one on your own network or computer) lets the header X-CelikPanel-Session-Proof through in both directions, or the panel is opened directly, not through it. Then sign in again; this notice goes away by itself once a sign-in works.");
  assert.equal(value('screens/setup/tr', 'accessHold.signinProofNotDelivered'),
    'Bu tarayıcı ile panel arasındaki yolda bir şey panelin giriş anahtarını çıkardı; bu yüzden panel buradan kullanılamıyor: panel bu anahtarı her istekte ister. Bu tarayıcıdaki giriş kapatıldı; sunucuda hiçbir şey değişmedi. Bu tarayıcı ile panel arasında duran şeyi (sunucunun önündeki bir vekil sunucu ya da güvenlik programı, ya da sizin ağınızdaki ya da bilgisayarınızdaki bir program) kim yönetiyorsa X-CelikPanel-Session-Proof başlığının iki yönde de geçmesini sağlar; ya da panel onun üzerinden değil doğrudan açılır. Sonra yeniden giriş yapın; bir giriş çalışınca bu bildirim kendiliğinden kalkar.');
  for (const file of ['screens/setup/en', 'screens/setup/tr']) {
    assert.doesNotMatch(value(file, 'accessHold.signinProofNotDelivered'), /as before for now|şimdilik eskisi gibi|answer|yanıtından/, 'neither the alpha.152 words nor "from the answer" alone');
  }
  // Fix round 1, point 6 (a): two-factor turned on by the answer that lost the proof: the same reason and one line
  // more, saying the change was applied and where new recovery codes are made.
  assert.match(guidance, /proofTwoFactorOn: 'accessHold\.signinProofNotDelivered'/);
  assert.match(guidance, /reason === 'proofTwoFactorOn' \? ' ' \+ t\('accessHold\.signinProofTwoFactorOn'\) : ''/);
  assert.equal(value('screens/setup/en', 'accessHold.signinProofTwoFactorOn'),
    'Two-factor authentication was being turned on when this happened, and that change was applied: two-factor is now on, and the authenticator entry you had just set up gives the code at your next sign-in. Its recovery codes could not be shown; once you are signed in, make new ones under My account, Recovery codes, Make new codes.');
  assert.equal(value('screens/setup/tr', 'accessHold.signinProofTwoFactorOn'),
    'Bu olduğunda iki faktörlü doğrulama açılıyordu ve bu değişiklik uygulandı: iki faktör artık açık ve az önce kurduğunuz doğrulayıcı kaydı bir sonraki girişte kodu verir. Kurtarma kodları gösterilemedi; giriş yaptıktan sonra Hesabım, Kurtarma kodları, Yeni kodlar üret ile yenilerini üretin.');
});

test('the offline page\'s check sends no credentials', () => {
  const offline = source('../src/offline/page.ts');
  assert.match(offline, /fetch\('\/api\/v1\/panel\/availability', \{[^}]*credentials: 'omit'/);
  assert.doesNotMatch(offline, /credentials: 'same-origin'|credentials: 'include'/);
});

// Every request of the page that carries the session goes through fetch, so
// the wrapper reaches all of them. Nothing may call the panel another way.
test('the page has no request path the wrapper does not see', () => {
  const root = fileURLToPath(new URL('../src/', import.meta.url));
  const files = [];
  const walk = dir => {
    for (const name of readdirSync(dir)) {
      const path = join(dir, name);
      if (statSync(path).isDirectory()) walk(path);
      else if (/\.(ts|tsx)$/.test(name) && !/\.test\./.test(name)) files.push(path);
    }
  };
  walk(root);
  assert.ok(files.length > 100);
  const forbidden = [/\bEventSource\b/, /\bXMLHttpRequest\b/, /\bsendBeacon\b/, /\bWebSocket\b/, /<img\b[^>]*\bsrc=\{?["'`]\/api/];
  for (const file of files) {
    const text = readFileSync(file, 'utf8');
    for (const pattern of forbidden) assert.doesNotMatch(text, pattern, `${file} uses ${pattern}`);
  }
});
