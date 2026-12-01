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
const LOST = 'celikpanel.signin-proof.not-delivered';
const endsOk = answer => ({ url }) => url.endsWith('/auth/logout') ? new Response(null, { status: 204 }) : answer();

test('a sign-in answered without the proof: the session is ended, the reason is kept for every load, and a proof clears it', async () => {
  const storage = memoryStorage();
  storage.setItem('celikpanel.signin-proof', PROOF_A);
  let answer = json({ totp_required: true, pending_token: 'pending' });
  const { window: w, sent, module } = await page({ storage, reply: endsOk(() => answer()) });
  // The first step of a two-factor sign-in gives no session, and a refused sign-in none either: neither is a proof
  // that went missing, and nothing is ended.
  await w.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  answer = () => problem(401, 'INVALID_CREDENTIALS');
  await w.fetch('/api/v1/auth/login/totp', { method: 'POST', body: '{}' });
  assert.equal(module.sessionProofNotDelivered(), false);
  assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_A);
  assert.equal(sent.filter(item => item.url.endsWith('/auth/logout')).length, 0);
  // The second step gives a session and its answer carries no proof.
  answer = json({ username: 'admin' });
  const second = await w.fetch('/api/v1/auth/login/totp', { method: 'POST', body: '{}' });
  assert.equal(second.status, 200, 'a sign-in\'s own answer is returned as it is: its first read lands on the sign-in page with no error line');
  assert.equal(module.sessionProofNotDelivered(), true, 'remembered');
  assert.equal(storage.getItem(LOST), '1', 'kept for every tab and after a reload');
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
  assert.equal(module.sessionProofNotDelivered(), true, 'a sign-out keeps it');
  // The next page on this browser: the reason holds on every load, not once.
  const next = await page({ storage, reply: endsOk(() => answer()) });
  assert.equal(next.module.sessionProofNotDelivered(), true);
  assert.equal(next.module.sessionProofNotDelivered(), true, 'asked again, still true');
  await next.window.fetch('/api/v1/auth/me');
  assert.equal(next.sent.at(-1).proof, 'absent');
  // A plain sign-in without the proof again: ended again, still the reason.
  answer = json({ username: 'admin' });
  await next.window.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(next.sent.at(-1).url, '/api/v1/auth/logout');
  assert.equal(next.module.sessionProofNotDelivered(), true);
  // A sign-in whose answer carries the proof clears it by itself; nothing is ended.
  answer = () => withProofHeader(PROOF_B);
  const before = next.sent.length;
  await next.window.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(next.sent.length, before + 1, 'no sign-out after a sign-in that carried its proof');
  assert.equal(next.module.sessionProofNotDelivered(), false, 'cleared by a stored proof');
  assert.equal(storage.getItem(LOST), null);
  answer = () => new Response(null, { status: 204 });
  await next.window.fetch('/api/v1/domains');
  assert.equal(next.sent.at(-1).proof, PROOF_B);
  // With storage blocked: the mark lives in memory for the tab, the session is ended all the same.
  answer = json({ username: 'admin' });
  const closed = await page({ storage: blockedStorage(), reply: endsOk(() => answer()) });
  await closed.window.fetch('/api/v1/auth/login', { method: 'POST', body: '{}' });
  assert.equal(closed.module.sessionProofNotDelivered(), true);
  assert.equal(closed.sent.at(-1).url, '/api/v1/auth/logout');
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
    assert.equal(module.sessionProofNotDelivered(), true, path);
    assert.equal(storage.getItem('celikpanel.signin-proof'), null, `${path}: the old proof no longer fits the new cookie`);
    assert.deepEqual([sent.at(-1).url, sent.at(-1).proof], ['/api/v1/auth/logout', 'absent'], `${path}: the new session is ended`);
    // The same answer with its proof: kept, nothing ended, the answer passed on.
    answer = () => withProofHeader(PROOF_B);
    const count = sent.length;
    const fine = await w.fetch(path, { method: 'POST', body: '{}' });
    assert.equal(fine.status, 200, path);
    assert.equal(sent.length, count + 1, `${path}: no sign-out`);
    assert.equal(storage.getItem('celikpanel.signin-proof'), PROOF_B, path);
    assert.equal(module.sessionProofNotDelivered(), false, path);
  }
  // Answers that give no session are never read for it: a refused change, new recovery codes, any other path.
  for (const [path, reply] of [['/api/v1/users/12/impersonate', () => problem(409, 'X')], ['/api/v1/auth/2fa/recovery/regenerate', json({ codes: [] })],
    ['/api/v1/auth/password', json({ success: true })], ['/api/v1/users/12', json({ success: true })]]) {
    const { window: w, sent, module } = await page({ reply });
    await w.fetch(path, { method: 'POST', body: '{}' });
    assert.equal(sent.length, 1, `${path}: nothing more is sent`);
    assert.equal(module.sessionProofNotDelivered(), false, path);
  }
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
});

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
  assert.equal(seen, 8, 'the scan sees the eight storage accesses');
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
  for (const key of ['accessHold.signinProofMissing', 'accessHold.signinProofMismatch', 'accessHold.signinProofNotKept', 'accessHold.signinProofNotDelivered']) {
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
  // A sign-in answered without the proof (slice S2, point 4): the reason, read on every render of every load (no
  // useState, no "said once"), in place of any other; EN and TR.
  assert.match(login, /const refusal = sessionProofNotDelivered\(\) \? 'proofNotDelivered' : given;/);
  assert.match(login, /\(sessionEnded \|\| refusal\) && guidance && screensReady && <guidance\.SessionEndedNotice reason=\{refusal\} \/>/);
  assert.doesNotMatch(login, /takeSessionProofNotDeliveredNotice|SigninProofNotDeliveredNotice/);
  assert.doesNotMatch(source('../src/auth/sessionProof.ts'), /takeSessionProofNotDeliveredNotice/);
  assert.equal(value('screens/setup/en', 'accessHold.signinProofNotDelivered'),
    "Something between this browser and the panel removed the panel's sign-in key from the panel's answer, so this browser could not keep it, and the panel cannot be used from here: it requires that key with every request. This browser was signed out again; nothing on the server was changed. The server's administrator lets the header X-CelikPanel-Session-Proof through whatever stands in front of the panel, such as a proxy or a security program, or the panel is opened directly, not through it. Then sign in again; this notice goes away by itself.");
  assert.equal(value('screens/setup/tr', 'accessHold.signinProofNotDelivered'),
    'Bu tarayıcı ile panel arasındaki bir şey, panelin giriş anahtarını panelin yanıtından çıkardı; bu yüzden bu tarayıcı onu saklayamadı ve panel buradan kullanılamıyor: panel bu anahtarı her istekte ister. Bu tarayıcıdaki giriş yeniden kapatıldı; sunucuda hiçbir şey değişmedi. Sunucu yöneticisi, panelin önündeki şeyin (örneğin bir vekil sunucunun ya da bir güvenlik programının) X-CelikPanel-Session-Proof başlığını geçirmesini sağlar ya da panel onun üzerinden değil doğrudan açılır. Sonra yeniden giriş yapın; bu bildirim kendiliğinden kalkar.');
  for (const file of ['screens/setup/en', 'screens/setup/tr']) {
    assert.doesNotMatch(value(file, 'accessHold.signinProofNotDelivered'), /as before for now|şimdilik eskisi gibi/, 'the alpha.152 words are no longer true');
  }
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
