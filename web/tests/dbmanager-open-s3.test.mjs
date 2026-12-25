import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { compileSource } from './fixtures/shared-layer.mjs';

// Database tool join, slice S3: the Open's helper (src/lib/dbManagerOpen.ts; design C.3 with the planner's decision
// 5; the panel side is cmd/panel/dbmanager_target.go and the opening page). The module is the real one, with fake
// windows, documents, clock and network. Test values only: no pass here looks like a real one.
//
// Veritabanı aracını açma yardımcısı: gerçek modül, sahte pencere, belge, saat ve ağ ile.

const unexpected = (file) => (specifier) => { throw new Error(`${file} imports ${specifier}`); };
const stateURL = compileSource('lib/dbManagerState.ts', unexpected('lib/dbManagerState.ts'));
const openURL = compileSource('lib/dbManagerOpen.ts', (specifier) => (specifier === './dbManagerState' ? stateURL : unexpected('lib/dbManagerOpen.ts')(specifier)));
const {
  openDbManager, submitDbmFallback, watchDbmWindow, dbmDoorAction, dbmShownLook, DBM_OPENING_PATH,
} = await import(openURL);

const HOST = 'panel.example.test';
const ACTION = `https://${HOST}:1925/.celikpanel/enter`;
const PASS = 'test-pass-value';
const ORIGIN = `https://${HOST}`;

// A document of the fake browser. Its form's submit() is recorded; `onSubmit` may answer with a policy violation.
function fakeDoc(url, { element = true, readyState = 'complete' } = {}) {
  const listeners = new Set();
  const doc = {
    URL: url, readyState, documentElement: { lang: '' }, listeners, submitted: [], created: [], onSubmit: null,
    element: element ? { id: 'dbm-opening', textContent: null, writes: [] } : null,
    body: null,
    getElementById: (id) => (id === 'dbm-opening' ? doc.element : null),
    createElement(tag) {
      const node = {
        tag, textContent: null, children: [], attrs: {}, removed: false,
        appendChild(child) { node.children.push(child); },
        setAttribute(name, value) { node.attrs[name] = value; },
        remove() { node.removed = true; },
      };
      if (tag === 'form') {
        node.submit = () => {
          doc.submitted.push({
            method: node.method, action: node.action, target: node.target ?? '', rel: node.attrs.rel ?? '',
            inBody: doc.body.children.includes(node),
            fields: node.children.map((field) => ({ type: field.type, name: field.name, value: field.value })),
          });
          doc.onSubmit?.(node);
        };
      }
      doc.created.push(node);
      return node;
    },
    addEventListener: (type, listener) => { if (type === 'securitypolicyviolation') listeners.add(listener); },
    removeEventListener: (type, listener) => { listeners.delete(listener); },
    violate(event) { for (const listener of [...listeners]) listener(event); },
  };
  doc.body = { children: [], appendChild(child) { doc.body.children.push(child); } };
  if (doc.element) {
    // Every write into the element is recorded with the document's address at that moment.
    let text = null;
    Object.defineProperty(doc.element, 'textContent', {
      get: () => text,
      set: (value) => { text = value; doc.element.writes.push({ url: doc.URL, text: value }); },
    });
  }
  return doc;
}

// A window that starts on about:blank and shows the opening page after `loadAfter` polls.
function fakeWindow({ loadAfter = 2, page = () => fakeDoc(`${ORIGIN}${DBM_OPENING_PATH}`) } = {}) {
  // about:blank has an element of the same id here, so a write into it would be seen.
  const blank = fakeDoc('about:blank');
  const win = { opener: 'the panel page', closed: false, closes: 0, polls: 0, current: blank, blank, loaded: null };
  win.close = () => { win.closes++; win.closed = true; };
  Object.defineProperty(win, 'document', { get: () => win.current });
  win.poll = () => {
    win.polls++;
    if (!win.loaded && win.polls >= loadAfter) {
      win.loaded = page();
      win.current = win.loaded;
    }
  };
  return win;
}

function harness({ win = fakeWindow(), reply = () => json(200, { action: ACTION, pass: PASS, expires_in: 60 }), language = 'tr', ...more } = {}) {
  const events = [];
  const sent = [];
  let clock = 1_000_000;
  const deps = {
    open: (url, target) => { events.push(`open ${url} ${target}`); return win; },
    send: async (url, init) => { sent.push({ url, init }); events.push(`send ${init.method} ${url}`); return reply(url, init); },
    hostname: HOST,
    language,
    sentences: { opening: 'OPENING-SENTENCE', signingIn: 'SIGNING-IN-AS-shop_main' },
    onSentence: (step) => events.push(`card ${step}`),
    // The fake clock moves at once; a long bound (the pass's) also lets a real moment pass, so an answer that is
    // there is read before the bound ends, as in a browser.
    wait: async (ms) => { clock += ms; win?.poll?.(); await new Promise((resolve) => setTimeout(resolve, ms >= 10_000 ? 30 : 0)); },
    now: () => clock,
    ...more,
  };
  return { deps, events, sent, win, clock: () => clock };
}

const json = (status, body, headers = {}) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json', ...headers } });
const target = { domainId: 7, databaseId: 12, user: 'shop_main' };

test('Open opens the panel’s opening page in the click, cuts the opener, writes only after that page loaded, then asks the pass and posts it in the new window', async () => {
  const h = harness();
  const pending = openDbManager(target, h.deps);
  // Synchronously, before any await: the window is open on the opening page and cut from this page.
  assert.deepEqual(h.events, [`open ${DBM_OPENING_PATH} _blank`]);
  assert.equal(h.win.opener, null);
  const outcome = await pending;
  assert.equal(outcome.kind, 'opened');
  assert.equal(outcome.window, h.win);
  // Nothing was ever written into the window's first, empty document.
  assert.deepEqual(h.win.blank.element.writes, []);
  assert.deepEqual(h.win.blank.submitted, []);
  // Order: the opening sentence in the loaded page, then the pass, then the sign-in sentence.
  const page = h.win.loaded;
  assert.deepEqual(page.element.writes.map((w) => w.text), ['OPENING-SENTENCE', 'SIGNING-IN-AS-shop_main']);
  assert.ok(page.element.writes.every((w) => w.url.endsWith(DBM_OPENING_PATH)));
  assert.equal(page.documentElement.lang, 'tr');
  assert.deepEqual(h.events.slice(1), ['card opening', 'send POST /api/v1/domains/7/databases/12/tool-pass', 'card signing_in']);
  // The pass is asked with the interface language, and nothing else.
  assert.equal(h.sent.length, 1);
  assert.deepEqual(JSON.parse(h.sent[0].init.body), { language: 'tr' });
  assert.equal(h.sent[0].init.headers['Content-Type'], 'application/json');
  // One form, in the NEW window's own document: POST, the door's address, one hidden field t.
  assert.deepEqual(page.submitted, [{
    method: 'post', action: ACTION, target: '', rel: '', inBody: true,
    fields: [{ type: 'hidden', name: 't', value: PASS }],
  }]);
  // The pass is in no address that was requested, and the window was never navigated by an address.
  for (const request of h.sent) assert.ok(!request.url.includes(PASS));
  assert.ok(!('location' in h.win) || h.win.location === undefined);
  assert.equal(h.win.closes, 0);
});

test('the pass is asked with the look the panel has at the click; what is not known is left out', async () => {
  const page = (dark, theme) => ({ classList: { contains: (name) => name === 'dark' && dark }, dataset: theme === undefined ? {} : { theme } });
  assert.deepEqual(dbmShownLook(page(true, 'forest')), { look: 'dark', style: 'forest' });
  // The default style carries no attribute (theme/ThemeProvider.tsx).
  assert.deepEqual(dbmShownLook(page(false)), { look: 'light', style: 'celik' });
  assert.deepEqual(dbmShownLook({ dataset: { theme: 'sky' } }), { style: 'sky' });
  assert.deepEqual(dbmShownLook({ classList: { contains: () => true } }), { look: 'dark' });
  for (const nothing of [undefined, null, {}]) assert.deepEqual(dbmShownLook(nothing), {});
  for (const look of [{ look: 'dark', style: 'forest' }, { look: 'light' }, { style: 'amber' }, {}]) {
    const h = harness({ look });
    assert.equal((await openDbManager(target, h.deps)).kind, 'opened');
    assert.deepEqual(JSON.parse(h.sent[0].init.body), { language: 'tr', ...look });
  }
});

test('the look is where the theme provider puts it, and both Open buttons send it', () => {
  const source = (path) => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8');
  const provider = source('theme/ThemeProvider.tsx');
  assert.match(provider, /document\.documentElement\.classList\.toggle\('dark', dark\)/);
  assert.match(provider, /if \(skin === 'celik'\) delete document\.documentElement\.dataset\.theme;\s+else document\.documentElement\.dataset\.theme = skin;/);
  for (const path of ['components/dbmanager/DBManagerCard.tsx', 'components/databases/DatabasesPage.tsx']) {
    assert.match(source(path), /look: dbmShownLook\(document\.documentElement\)/, path);
  }
  // The styles the panel has are the ones its server takes (cmd/panel/dbmanager_look.go).
  const styles = [...provider.matchAll(/\{ id: '(\w+)', nameKey/g)].map((found) => found[1]);
  const taken = readFileSync(new URL('../../cmd/panel/dbmanager_look.go', import.meta.url), 'utf8').match(/dbmStyles = \[\]string\{([^}]*)\}/)[1];
  assert.deepEqual([...taken.matchAll(/"(\w+)"/g)].map((found) => found[1]), styles);
});

test('the pass is asked in English for an English panel', async () => {
  const h = harness({ language: 'en' });
  await openDbManager(target, h.deps);
  assert.deepEqual(JSON.parse(h.sent[0].init.body), { language: 'en' });
  assert.equal(h.win.loaded.documentElement.lang, 'en');
});

test('only the door’s enter address on this host name is ever submitted', async () => {
  for (const action of [
    `http://${HOST}:1925/.celikpanel/enter`,          // scheme
    `https://evil.example:1925/.celikpanel/enter`,    // host
    `https://${HOST}:1924/.celikpanel/enter`,         // port (the PHP tools' door)
    `https://${HOST}/.celikpanel/enter`,              // no port
    `https://${HOST}:1925/.celikpanel/back`,          // path
    `https://${HOST}:1925/.celikpanel/enter?t=x`,     // a pass in the address
    `https://${HOST}:1925/.celikpanel/enter#t`,       // a fragment
    `https://user:pw@${HOST}:1925/.celikpanel/enter`, // credentials
    'javascript:alert(1)',
    42,
  ]) {
    assert.equal(dbmDoorAction(action, HOST), null, String(action));
    const h = harness({ reply: () => json(200, { action, pass: PASS, expires_in: 60 }) });
    const outcome = await openDbManager(target, h.deps);
    assert.equal(outcome.kind, 'bad_answer', String(action));
    assert.deepEqual(h.win.loaded.submitted, [], String(action));
    assert.equal(h.win.closes, 1, String(action));
  }
  assert.equal(dbmDoorAction(ACTION, HOST), ACTION);
  // A pass that is missing is not submitted either.
  const h = harness({ reply: () => json(200, { action: ACTION, expires_in: 60 }) });
  assert.equal((await openDbManager(target, h.deps)).kind, 'bad_answer');
});

test('a blocked window still asks the pass and hands it to the fallback button; the button posts a form with target _blank and removes it', async () => {
  const h = harness({ win: null });
  h.deps.open = (url, target) => { h.events.push(`open ${url} ${target}`); return null; };
  const outcome = await openDbManager(target, h.deps);
  assert.equal(outcome.kind, 'fallback');
  assert.equal(outcome.why, 'blocked');
  assert.equal(outcome.held.action, ACTION);
  // The button gives way ten seconds before the pass's own minute ends.
  assert.equal(outcome.held.giveWayAt, h.clock() + 50_000);
  // A window that throws while opening is a blocked one too.
  const thrown = harness({ win: null });
  thrown.deps.open = () => { throw new Error('blocked'); };
  assert.equal((await openDbManager(target, thrown.deps)).kind, 'fallback');

  const panel = fakeDoc(`${ORIGIN}/domains/shop.example`, { element: false });
  const sent = await submitDbmFallback(panel, outcome.held, { wait: async () => {}, now: (() => { let t = 0; return () => (t += 1000); })() }, 1_500);
  assert.equal(sent, 'sent');
  assert.deepEqual(panel.submitted, [{
    method: 'post', action: ACTION, target: '_blank', rel: 'noopener noreferrer', inBody: true,
    fields: [{ type: 'hidden', name: 't', value: PASS }],
  }]);
  // The form left the panel page at once.
  assert.ok(panel.created.find((node) => node.tag === 'form').removed);
});

test('a form the page policy refuses gives way to the fallback button; on the panel page a refused fallback asks for a reload', async () => {
  const win = fakeWindow({ page: () => {
    const doc = fakeDoc(`${ORIGIN}${DBM_OPENING_PATH}`);
    doc.onSubmit = () => doc.violate({ effectiveDirective: 'form-action', blockedURI: ACTION });
    return doc;
  } });
  const h = harness({ win });
  const outcome = await openDbManager(target, h.deps);
  assert.equal(outcome.kind, 'fallback');
  assert.equal(outcome.why, 'policy');
  assert.equal(win.closes, 1);
  // The fallback on a page whose own policy refuses the door too.
  const panel = fakeDoc(`${ORIGIN}/domains/shop.example`, { element: false });
  panel.onSubmit = () => panel.violate({ violatedDirective: 'form-action', blockedURI: ACTION });
  assert.equal(await submitDbmFallback(panel, outcome.held, { wait: async () => {}, now: (() => { let t = 0; return () => (t += 100); })() }, 1_500), 'refused');
  // A violation about something else is not the door's.
  const other = fakeDoc(`${ORIGIN}/domains/shop.example`, { element: false });
  other.onSubmit = () => other.violate({ effectiveDirective: 'img-src', blockedURI: 'https://cdn.example/x.png' });
  assert.equal(await submitDbmFallback(other, outcome.held, { wait: async () => {}, now: (() => { let t = 0; return () => (t += 1000); })() }, 1_500), 'sent');
});

test('every wait is bounded: a page that never loads, a page that is not the panel’s, a pass that never comes', async () => {
  // The opening page never arrives: the window is closed after the bound and no pass is asked.
  const never = harness({ win: fakeWindow({ loadAfter: Number.POSITIVE_INFINITY }), pageLoadMs: 5_000 });
  assert.equal((await openDbManager(target, never.deps)).kind, 'page_failed');
  assert.equal(never.win.closes, 1);
  assert.equal(never.sent.length, 0);
  assert.ok(never.clock() - 1_000_000 <= 5_200, 'bounded by pageLoadMs');
  // The address loaded but it is not the opening page's document (no element): closed at once, nothing asked.
  const wrong = harness({ win: fakeWindow({ page: () => fakeDoc(`${ORIGIN}${DBM_OPENING_PATH}`, { element: false }) }) });
  assert.equal((await openDbManager(target, wrong.deps)).kind, 'page_failed');
  assert.equal(wrong.sent.length, 0);
  // Still loading: not written into until it is complete.
  const loading = harness({ win: fakeWindow({ page: () => fakeDoc(`${ORIGIN}${DBM_OPENING_PATH}`, { readyState: 'interactive' }) }), pageLoadMs: 2_000 });
  assert.equal((await openDbManager(target, loading.deps)).kind, 'page_failed');
  assert.deepEqual(loading.win.loaded.element.writes, []);
  // The pass never comes: unanswered after its bound, the window closed, nothing submitted.
  const silent = harness({ reply: () => new Promise(() => {}), passMs: 30_000 });
  assert.equal((await openDbManager(target, silent.deps)).kind, 'unanswered');
  assert.equal(silent.win.closes, 1);
  assert.deepEqual(silent.win.loaded.submitted, []);
  // The network fails.
  const offline = harness({ reply: () => { throw new TypeError('offline'); } });
  assert.equal((await openDbManager(target, offline.deps)).kind, 'unanswered');
  assert.equal(offline.win.closes, 1);
  // The window is watched for a bounded time only.
  let clock = 0;
  const open = { closed: false };
  await watchDbmWindow(open, { wait: async (ms) => { clock += ms; }, now: () => clock }, 30_000, 500);
  assert.equal(clock, 30_000);
});

test('a refusal closes the window and carries the panel’s state; one without a state carries its code', async () => {
  const state = { code: 'DBM_NO_PASSWORD', kind: 'prerequisite', who: 'person', next: 'set_new_password', words: { en: 'EN words', tr: 'TR words' } };
  const h = harness({ reply: () => json(409, { error: 'x', code: 'DBM_NO_PASSWORD', state }) });
  const outcome = await openDbManager(target, h.deps);
  assert.deepEqual(outcome, { kind: 'refused', status: 409, code: 'DBM_NO_PASSWORD', state });
  assert.equal(h.win.closes, 1);
  assert.deepEqual(h.win.loaded.submitted, []);
  const limit = harness({ reply: () => json(429, { error: 'x', code: 'DBTOOLS_TOO_MANY_PASSES' }, { 'Retry-After': '60' }) });
  assert.deepEqual(await openDbManager(target, limit.deps), { kind: 'refused', status: 429, code: 'DBTOOLS_TOO_MANY_PASSES', state: null });
  // A malformed state is not shown as one.
  const bad = harness({ reply: () => json(409, { code: 'DBM_X', state: { code: 'DBM_X', words: { en: 'only English' } } }) });
  assert.equal((await openDbManager(target, bad.deps)).state, null);
});

test('a window the person closed before the pass was asked asks nothing', async () => {
  const win = fakeWindow({ loadAfter: 3 });
  const h = harness({ win });
  const pending = openDbManager(target, h.deps);
  win.close();
  assert.equal((await pending).kind, 'closed');
  assert.equal(h.sent.length, 0);
});
