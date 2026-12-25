import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import ts from 'typescript';

// alpha.166, an owner's report of 12 December 2026: after an update that ran
// and was verified, the browser showed the recovery page it keeps for a lost
// connection ("The panel connection is unavailable", SSH commands) and stayed
// there, with "The panel is responding. Open it…" under the buttons, until he
// pressed "Open panel". These tests hold the page's three states, one at a
// time, by time and by the update marker, on a controlled clock; the return to
// the panel by itself on an answer, in every state; and the guard that keeps
// that return from repeating; a tab left in the background that keeps asking
// and goes back, and a tab shown again that starts the wait again; and the 30
// minutes during which the wait names an update's restart. The page module, its words and its HTML are the
// real ones, run against a small document built from web/recovery-offline.html.
//
// alpha.166, sahibin 12 Aralik 2026 bildirimi: guncellemeden sonra tarayicida
// kayitli kurtarma sayfasi, panel yanit verdigi halde "Paneli ac"a basilana
// kadar kaldi. Bu testler sayfanin uc durumunu, yanitta kendiliginden donusu ve
// donusun tekrarlanmasini engelleyen siniri sabitler.

const source = path => readFileSync(new URL(path, import.meta.url), 'utf8');
const dataModule = text => 'data:text/javascript;base64,' + Buffer.from(text).toString('base64');
const compile = path => ts.transpileModule(source(path), { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2022 } }).outputText;

const observationURL = dataModule(compile('../src/lib/recoveryObservation.ts'));
const answerURL = dataModule(compile('../src/lib/panelAnswer.ts'));
const languagesURL = dataModule(compile('../src/i18n/languages.ts'));
const moreURL = dataModule(compile('../src/i18n/more/offline.ts'));
const copyURL = dataModule(compile('../src/offline/copy.ts'));
const stateURL = dataModule(compile('../src/offline/state.ts'));
const pageSource = compile('../src/offline/page.ts')
  .replace(/^import '\.\/style\.css';$/m, '')
  .replace(/from ['"]([^'"]+)['"]/g, (_, specifier) => `from '${({ '../lib/recoveryObservation': observationURL, '../lib/panelAnswer': answerURL, './copy': copyURL, '../i18n/languages': languagesURL, '../i18n/more/offline': moreURL, './state': stateURL })[specifier] ?? specifier}'`);
assert.doesNotMatch(pageSource, /from '\.{1,2}\//, 'every import of the page is linked');

const { copy } = await import(copyURL);
const state = await import(stateURL);
const { panelAnswered } = await import(answerURL);
const { UPDATE_MARKER_KEY } = await import(observationURL);
const html = source('../recovery-offline.html');

// A small document: elements with attributes, children, text, `hidden`, listeners.
class Text { constructor(text) { this.text = text; this.parent = null; } get textContent() { return this.text; } }
class Element {
  constructor(tag, attrs) {
    this.tagName = tag.toUpperCase(); this.attrs = attrs; this.children = []; this.parent = null; this.listeners = {};
    this.hidden = 'hidden' in attrs; this.disabled = 'disabled' in attrs;
    this.dataset = Object.fromEntries(Object.entries(attrs).filter(([name]) => name.startsWith('data-')).map(([name, value]) => [name.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase()), value]));
  }
  get id() { return this.attrs.id ?? ''; }
  get className() { return this.attrs.class ?? ''; }
  get textContent() { return this.children.map(child => child.textContent).join(''); }
  set textContent(value) { const text = new Text(String(value)); text.parent = this; this.children = [text]; }
  setAttribute(name, value) { this.attrs[name] = String(value); }
  getAttribute(name) { return this.attrs[name] ?? null; }
  addEventListener(type, listener) { (this.listeners[type] ??= []).push(listener); }
  click() { for (const listener of this.listeners.click ?? []) listener({ type: 'click' }); }
  *walk() { yield this; for (const child of this.children) if (child instanceof Element) yield* child.walk(); }
}
function parse(text) {
  const root = new Element('#document', {});
  let open = root;
  const voids = new Set(['META', 'LINK', 'BR', 'IMG', 'INPUT']);
  for (const m of text.matchAll(/<!--[\s\S]*?-->|<!doctype[^>]*>|<\/([a-zA-Z][\w-]*)\s*>|<([a-zA-Z][\w-]*)((?:\s+[^\s"'>/=]+(?:="[^"]*")?)*)\s*(\/?)>|([^<]+)/gi)) {
    if (m[1]) {
      const tag = m[1].toUpperCase();
      let at = open;
      while (at !== root && at.tagName !== tag) at = at.parent;
      assert.notEqual(at, root, `</${m[1]}> closes nothing`);
      open = at.parent;
    } else if (m[2]) {
      const attrs = {};
      for (const a of m[3].matchAll(/([^\s"'>/=]+)(?:="([^"]*)")?/g)) attrs[a[1].toLowerCase()] = a[2] ?? '';
      const element = new Element(m[2], attrs); element.parent = open; open.children.push(element);
      if (!m[4] && !voids.has(element.tagName)) open = element;
    } else if (m[5]) {
      const node = new Text(m[5]); node.parent = open; open.children.push(node);
    }
  }
  assert.equal(open, root, 'the page closes every element it opens');
  return root;
}
// With scripts on, a browser renders nothing of <noscript> or <head>.
const shown = element => { for (let at = element; at; at = at.parent) if (at.hidden || ['NOSCRIPT', 'HEAD'].includes(at.tagName)) return false; return true; };

const START = 1_800_000_000_000;
// This browser's update record: by default the earlier bare marker of an update
// started a minute before the page appeared (`created_at`, as the update card
// writes it), with a forged result the page must never show.
const markerOf = (createdAt, wrap = false) => {
  const bare = { marker_version: 1, request_id: 'a'.repeat(32), outcome: 'succeeded', message: 'FORGED RESULT MUST NOT APPEAR', ...(createdAt === undefined ? {} : { created_at: createdAt }) };
  return JSON.stringify(wrap ? { state_version: 1, phase: 'terminal', marker: bare, outcome: 'succeeded', message: 'FORGED RESULT MUST NOT APPEAR' } : bare);
};
const answers = {
  ready: () => Response.json({ schema: 'celikpanel-panel-availability/v1', state: 'ready' }),
  starting: () => Response.json({ schema: 'celikpanel-panel-availability/v1', state: 'starting' }),
  signIn: () => Response.json({ error: 'authentication required', code: 'AUTH_REQUIRED' }, { status: 401 }),
  down: () => { throw new TypeError('connection refused'); },
  gateway: () => new Response('Bad gateway', { status: 502 }),
};
const settle = async () => { for (let i = 0; i < 20; i++) await new Promise(done => setImmediate(done)); };
const realNow = Date.now;
let loads = 0;

// Opens the page as the browser would after a failed navigation. `tab` is this
// tab's session storage, shared by the pages one test opens in turn.
async function open({ withMarker = false, marker, lang = 'en', path = '/settings', answer = answers.down, tab = new Map(), storage, clock = { now: START } } = {}) {
  const root = parse(html);
  const timers = [], navigations = [], asked = [];
  const page = { root, timers, navigations, asked, clock, answer, tab };
  const saved = marker ?? (withMarker ? markerOf(clock.now - 60_000) : null);
  const win = { listeners: {},
    setTimeout(fn, ms) { const timer = { fn, ms, at: clock.now + ms, live: true }; timers.push(timer); return timer; },
    clearTimeout(timer) { if (timer) timer.live = false; },
    addEventListener(type, listener) { (this.listeners[type] ??= []).push(listener); } };
  const documentElement = [...root.walk()].find(element => element.tagName === 'HTML');
  globalThis.window = win;
  globalThis.document = page.document = { documentElement, title: '', visibilityState: 'visible', listeners: {},
    addEventListener(type, listener) { (this.listeners[type] ??= []).push(listener); },
    getElementById: id => [...root.walk()].find(element => element.id === id) ?? null,
    querySelectorAll: selector => { assert.equal(selector, '[data-copy]'); return [...root.walk()].filter(element => 'data-copy' in element.attrs); } };
  globalThis.location = { pathname: path, hostname: 'panel.example.test', replace: url => navigations.push(['replace', url]), reload: () => navigations.push(['reload']) };
  const define = (name, value) => Object.defineProperty(globalThis, name, { value, configurable: true, writable: true });
  define('localStorage', { getItem: key => key === UPDATE_MARKER_KEY ? saved : key === 'celikpanel.lang' ? lang : null });
  define('sessionStorage', storage ?? { getItem: key => tab.has(key) ? tab.get(key) : null, setItem: (key, value) => { tab.set(key, String(value)); } });
  define('navigator', { language: 'en-US' });
  globalThis.fetch = async (url, init) => { asked.push([url, init]); return page.answer(); };
  Date.now = () => clock.now;
  await import(dataModule(`${pageSource}\n// page ${++loads}`));
  await settle();
  return page;
}
// Moves the clock, firing the page's timers that fall due, in order.
async function advance(page, ms) {
  const end = page.clock.now + ms;
  for (;;) {
    const due = page.timers.filter(timer => timer.live && timer.at <= end).sort((a, b) => a.at - b.at)[0];
    if (!due) break;
    page.clock.now = Math.max(page.clock.now, due.at); due.live = false; due.fn(); await settle();
  }
  page.clock.now = end;
}
const main = page => [...page.root.walk()].find(element => element.id === 'page');
const visible = (page, tag) => [...main(page).walk()].filter(element => shown(element) && (!tag || element.tagName === tag));
const visibleText = page => visible(page).flatMap(element => element.children.filter(child => child instanceof Text).map(child => child.text)).join(' ').replace(/\s+/g, ' ').trim();
const heading = page => visible(page, 'H1').map(element => element.textContent).join('|');
const next = page => page.timers.filter(timer => timer.live).map(timer => timer.ms);
const spinner = page => [...main(page).walk()].find(element => element.className.includes('spinner'));
// The tab put in the background, or shown again, as the browser tells the page.
async function setShown(page, shownNow) {
  page.document.visibilityState = shownNow ? 'visible' : 'hidden';
  for (const listener of page.document.listeners.visibilitychange ?? []) listener({ type: 'visibilitychange' });
  await settle();
}
test.afterEach(() => { Date.now = realNow; });

test('the first two minutes are a wait that moves: no unavailable heading, no command, no button; every 3 seconds', async () => {
  for (const [withMarker, lang, title, words] of [
    [true, 'en', copy.en.restartingTitle, copy.en.restartingText], [true, 'tr', copy.tr.restartingTitle, copy.tr.restartingText],
    [false, 'en', copy.en.waitingTitle, copy.en.waitingText], [false, 'tr', copy.tr.waitingTitle, copy.tr.waitingText],
  ]) {
    const page = await open({ withMarker, lang });
    const label = `${withMarker ? 'marker' : 'no marker'} ${lang}`;
    assert.equal(main(page).hidden, false, label);
    assert.equal(heading(page), title, label);
    assert.equal(document.title, `${title} | CelikPanel`, label);
    assert.equal(document.documentElement.lang, lang);
    assert.equal(visibleText(page), `${title} ${words}`, `${label}: the heading and its words, nothing else`);
    assert.ok(shown(spinner(page)), `${label}: something on the screen moves`);
    assert.deepEqual(visible(page, 'BUTTON'), [], `${label}: no button`);
    assert.deepEqual([...visible(page, 'PRE'), ...visible(page, 'CODE')], [], `${label}: no command`);
    assert.doesNotMatch(visibleText(page), /sudo|ssh|journalctl|FORGED/i, label);
    assert.deepEqual(next(page), [state.WAITING_CHECK_MS], `${label}: the next question in 3 seconds`);
    await advance(page, 60_000);
    assert.equal(heading(page), title, `${label}: still waiting after a minute`);
    assert.equal(page.asked.length, 21, `${label}: one question at once and one every 3 seconds`);
    for (const [url, init] of page.asked) {
      assert.equal(url, '/api/v1/panel/availability');
      assert.deepEqual({ method: init.method, credentials: init.credentials, redirect: init.redirect }, { method: 'GET', credentials: 'omit', redirect: 'error' });
    }
    assert.deepEqual(page.navigations, [], `${label}: nothing answered, nothing left`);
  }
});

test('a stored language the panel does not offer now shows the page in English', async () => {
  for (const lang of ['de', 'es']) {
    const page = await open({ lang });
    assert.equal(document.documentElement.lang, 'en', lang);
    assert.equal(visibleText(page), `${copy.en.waitingTitle} ${copy.en.waitingText}`, lang);
  }
});

test('after two minutes without an answer the page shows the help and the owner\'s commands, and asks every 15 seconds', async () => {
  const page = await open({ withMarker: true });
  await advance(page, state.WAIT_MS - state.WAITING_CHECK_MS);
  assert.equal(heading(page), copy.en.restartingTitle, 'still the wait just before two minutes');
  await advance(page, state.WAITING_CHECK_MS);
  assert.equal(heading(page), copy.en.unavailableTitle);
  const text = visibleText(page);
  for (const key of ['help', 'next', 'reference', 'owner', 'ownerHelp', 'status', 'view', 'journal']) assert.ok(text.includes(copy.en[key]), key);
  assert.ok(text.includes('sudo /usr/libexec/celikpanel/recovery status --request-id ' + 'a'.repeat(32) + ' --lang en'));
  assert.ok(text.includes('USER@panel.example.test sudo /usr/libexec/celikpanel/recovery view'));
  assert.ok(text.includes(copy.en.noAnswer), 'the status line says no answer and that nothing was started');
  assert.doesNotMatch(text, /FORGED/);
  assert.deepEqual(visible(page, 'BUTTON').map(button => button.id), ['check']);
  assert.equal(shown(spinner(page)), false);
  assert.deepEqual(next(page), [state.LATER_CHECK_MS]);
  const before = page.asked.length;
  await advance(page, 60_000);
  assert.equal(page.asked.length - before, 4, 'every 15 seconds');
  // The person's own check asks at once, and nothing is started by it.
  [...page.root.walk()].find(element => element.id === 'check').click(); await settle();
  assert.equal(page.asked.length - before, 5);
  assert.ok(page.asked.every(([, init]) => init.method === 'GET'));
  // Without a saved operation the page says so and gives only the journal.
  const plain = await open();
  await advance(plain, state.WAIT_MS);
  assert.equal(heading(plain), copy.en.unavailableTitle);
  assert.ok(visibleText(plain).includes(copy.en.noReference));
  assert.doesNotMatch(visibleText(plain), /--request-id/);
});

test('an answer takes the page back to the panel by itself, in the wait and after it', async () => {
  for (const answer of [answers.ready, answers.starting, answers.signIn]) {
    // At once, in the wait: the failed address again.
    let page = await open({ answer });
    assert.deepEqual(page.navigations, [['reload']]);
    assert.deepEqual(next(page), [], 'nothing more is asked');
    // From the page's own address: the panel's start page.
    page = await open({ answer, path: '/recovery-offline.html' });
    assert.deepEqual(page.navigations, [['replace', '/']]);
    // In the wait, after a minute without an answer.
    page = await open({ withMarker: true });
    await advance(page, 60_000);
    page.answer = answer;
    await advance(page, state.WAITING_CHECK_MS);
    assert.deepEqual(page.navigations, [['reload']]);
    // After the wait: the next 15-second question.
    page = await open({ withMarker: true });
    await advance(page, state.WAIT_MS + 1000);
    assert.equal(heading(page), copy.en.unavailableTitle);
    page.answer = answer;
    await advance(page, state.LATER_CHECK_MS);
    assert.deepEqual(page.navigations, [['reload']]);
  }
});

// The owner most likely met the page in a tab left in the background for over an hour.
test('a tab that is not shown keeps asking, and an answer takes it back to the panel', async () => {
  for (const answer of [answers.ready, answers.signIn]) {
    // In the wait: every 3 seconds, hidden or not.
    let page = await open({ withMarker: true });
    await setShown(page, false);
    assert.deepEqual(next(page), [state.WAITING_CHECK_MS], 'hidden, the next question still comes');
    await advance(page, 30_000);
    assert.equal(page.asked.length, 11, 'one at once and one every 3 seconds while hidden');
    page.answer = answer;
    await advance(page, state.WAITING_CHECK_MS);
    assert.deepEqual(page.navigations, [['reload']], 'the hidden tab goes back by itself');
    // Shown while it is on its way back: it stays on its way, with no second question or return.
    const asked = page.asked.length;
    await setShown(page, true);
    assert.deepEqual(page.navigations, [['reload']]);
    assert.equal(page.asked.length, asked);
    assert.equal(page.tab.get(state.RETURN_KEY).split(',').length, 1, 'one return counted');
    // An hour in the background: every 15 seconds after the wait, and back on the answer.
    page = await open({ withMarker: true });
    await setShown(page, false);
    await advance(page, 60 * 60_000);
    assert.equal(page.asked.length, 1 + 40 + (60 * 60_000 - state.WAIT_MS) / state.LATER_CHECK_MS, 'it kept asking for the whole hour');
    assert.deepEqual(page.navigations, []);
    page.answer = answer;
    await advance(page, state.LATER_CHECK_MS);
    assert.deepEqual(page.navigations, [['reload']], 'the hidden tab goes back by itself after an hour');
  }
});

test('a tab shown again starts the wait again and asks at once: the help comes only after two minutes in view', async () => {
  for (const back of ['visibilitychange', 'pageshow']) {
    const page = await open({ withMarker: true });
    if (back === 'visibilitychange') await setShown(page, false);
    await advance(page, 60 * 60_000);
    // An hour without an answer, unseen: the help is what the page holds now.
    assert.equal(heading(page), copy.en.unavailableTitle, back);
    const before = page.asked.length;
    if (back === 'visibilitychange') await setShown(page, true);
    else { page.document.visibilityState = 'visible'; for (const listener of window.listeners.pageshow ?? []) listener({ type: 'pageshow', persisted: true }); await settle(); }
    assert.equal(page.asked.length, before + 1, `${back}: a question at once`);
    // The update started an hour ago now, so the wait is the neutral one.
    assert.equal(heading(page), copy.en.waitingTitle, `${back}: the wait first, not the help`);
    assert.deepEqual(visible(page, 'BUTTON'), [], `${back}: no button`);
    assert.deepEqual([...visible(page, 'PRE'), ...visible(page, 'CODE')], [], `${back}: no command`);
    assert.deepEqual(next(page), [state.WAITING_CHECK_MS], `${back}: every 3 seconds again`);
    await advance(page, state.WAIT_MS - 1000);
    assert.equal(heading(page), copy.en.waitingTitle, `${back}: still the wait just before two minutes in view`);
    await advance(page, 1000 + state.WAITING_CHECK_MS);
    assert.equal(heading(page), copy.en.unavailableTitle, `${back}: the help after two minutes in view without an answer`);
    // Shown again with the panel answering: back at once.
    if (back === 'visibilitychange') { await setShown(page, false); page.answer = answers.ready; await setShown(page, true); }
    else { page.answer = answers.ready; for (const listener of window.listeners.pageshow ?? []) listener({ type: 'pageshow', persisted: true }); await settle(); }
    assert.deepEqual(page.navigations, [['reload']], `${back}: the answer at once takes it back`);
  }
});

test('"The panel is restarting" only for 30 minutes after this browser started an update, never for a time to come', async () => {
  const cases = [
    ['a minute ago', markerOf(START - 60_000), copy.en.restartingTitle],
    ['29 minutes ago', markerOf(START - 29 * 60_000), copy.en.restartingTitle],
    ['the record of a finished update, 5 minutes ago', markerOf(START - 5 * 60_000, true), copy.en.restartingTitle],
    ['31 minutes ago', markerOf(START - 31 * 60_000), copy.en.waitingTitle],
    ['exactly 30 minutes ago', markerOf(START - 30 * 60_000), copy.en.waitingTitle],
    ['a day ago, in the record', markerOf(START - 24 * 60 * 60_000, true), copy.en.waitingTitle],
    ['in a minute', markerOf(START + 60_000), copy.en.waitingTitle],
    ['without a start', markerOf(undefined), copy.en.waitingTitle],
    ['a start that is not a number', markerOf('1800000000000'), copy.en.waitingTitle],
  ];
  for (const [label, marker, title] of cases) {
    const page = await open({ marker });
    assert.equal(heading(page), title, label);
    assert.equal(visibleText(page), `${title} ${title === copy.en.restartingTitle ? copy.en.restartingText : copy.en.waitingText}`, label);
  }
  // The record still gives the reference after the 30 minutes: the help keeps the owner's commands.
  const page = await open({ marker: markerOf(START - 31 * 60_000) });
  await advance(page, state.WAIT_MS);
  assert.ok(visibleText(page).includes('--request-id ' + 'a'.repeat(32)));
  // The rule by the numbers.
  assert.equal(state.RESTART_NAMED_MS, 30 * 60_000);
  assert.equal(state.restartNamed(markerOf(START), START), true);
  assert.equal(state.restartNamed(markerOf(START - state.RESTART_NAMED_MS + 1), START), true);
  assert.equal(state.restartNamed(markerOf(START - state.RESTART_NAMED_MS), START), false);
  assert.equal(state.restartNamed(markerOf(START + 1), START), false);
  for (const raw of [null, '', '{', 'null', JSON.stringify({ created_at: START }), markerOf(0), markerOf(-5), markerOf(Infinity), 'x'.repeat(9000)]) {
    assert.equal(state.restartNamed(raw, START), false, String(raw).slice(0, 40));
  }
});

test('the check\'s rule is unchanged: only the panel\'s own answer counts', async () => {
  const refusals = [
    () => new Response('Service unavailable', { status: 503 }),
    answers.gateway,
    () => Response.json({ schema: 'celikpanel-panel-availability/v1', state: 'stopping' }),
    () => Response.json({ schema: 'another/v1', state: 'ready' }),
    () => Response.json({ schema: 'celikpanel-panel-availability/v1', state: 'ready' }, { status: 500 }),
    () => Response.json({ code: 'LICENSE_REQUIRED' }, { status: 401 }),
    () => Response.json({ code: 'AUTH_REQUIRED' }, { status: 403 }),
    () => new Response('<html>sign in</html>', { status: 401 }),
    answers.down,
  ];
  for (const answer of refusals) {
    const page = await open({ answer });
    await advance(page, state.WAIT_MS + state.LATER_CHECK_MS);
    assert.deepEqual(page.navigations, [], String(answer));
  }
  for (const code of ['AUTH_REQUIRED', 'SIGNIN_COOKIES_DUPLICATE', 'SIGNIN_FROM_BEFORE_UPDATE', 'LOG_IN_AS_ENDED']) {
    assert.equal(panelAnswered(401, false, { code }), true, code);
    assert.equal(panelAnswered(403, false, { code }), false, code);
  }
  assert.equal(panelAnswered(200, true, { schema: 'celikpanel-panel-availability/v1', state: ['ready'] }), false, 'a state is a word, not something that prints as one');
  assert.equal(panelAnswered(200, true, null), false);
  assert.equal(panelAnswered(401, false, null), false);
});

test('the automatic return is tried at most twice in two minutes; then one state with "Open panel" and nothing else', async () => {
  const tab = new Map(), clock = { now: START };
  let page = await open({ answer: answers.ready, tab, clock });
  assert.deepEqual(page.navigations, [['reload']], 'first return');
  clock.now += 5000;
  page = await open({ answer: answers.ready, tab, clock });
  assert.deepEqual(page.navigations, [['reload']], 'second return');
  clock.now += 5000;
  page = await open({ withMarker: true, answer: answers.ready, tab, clock });
  assert.deepEqual(page.navigations, [], 'no third return within two minutes');
  assert.equal(heading(page), copy.en.answeringTitle);
  assert.equal(visibleText(page), `${copy.en.answeringTitle} ${copy.en.answering} ${copy.en.open}`, 'one sentence and the button, nothing else');
  assert.deepEqual(visible(page, 'BUTTON').map(button => button.id), ['open']);
  assert.deepEqual([...visible(page, 'PRE'), ...visible(page, 'CODE')], [], 'no SSH part');
  assert.equal(shown(spinner(page)), false);
  [...page.root.walk()].find(element => element.id === 'open').click();
  assert.deepEqual(page.navigations, [['reload']], 'the button goes back');
  // The page keeps asking; once the panel stops answering the page shows the wait or the help again.
  page = await open({ answer: answers.ready, tab, clock: { now: clock.now } });
  page.answer = answers.down;
  await advance(page, state.LATER_CHECK_MS);
  assert.equal(heading(page), copy.en.waitingTitle);
  // Two minutes after the first return, the return is allowed again.
  clock.now = START + state.RETURN_WINDOW_MS;
  page = await open({ answer: answers.ready, tab, clock });
  assert.deepEqual(page.navigations, [['reload']]);
  // The tab keeps only numbers it can read back.
  assert.match(tab.get(state.RETURN_KEY), /^\d+(,\d+)*$/);
});

test('without session storage the page does not return by itself: it cannot count, so it shows "Open panel"', async () => {
  for (const storage of [
    { getItem() { throw new Error('denied'); }, setItem() { throw new Error('denied'); } },
    { getItem: () => null, setItem() { throw new Error('quota'); } },
    { getItem: () => null, setItem() {} },
  ]) {
    const page = await open({ answer: answers.ready, storage });
    assert.deepEqual(page.navigations, []);
    assert.equal(heading(page), copy.en.answeringTitle);
    assert.deepEqual(visible(page, 'BUTTON').map(button => button.id), ['open']);
  }
});

test('the state and the guard, by the numbers', () => {
  assert.equal(state.offlineState(0, false), 'waiting');
  assert.equal(state.offlineState(state.WAIT_MS - 1, false), 'waiting');
  assert.equal(state.offlineState(state.WAIT_MS, false), 'unavailable');
  assert.equal(state.offlineState(10, true), 'answering');
  assert.equal(state.offlineState(state.WAIT_MS * 5, true), 'answering');
  assert.equal(state.checkDelay('waiting'), 3000);
  assert.equal(state.checkDelay('unavailable'), 15000);
  assert.equal(state.checkDelay('answering'), 15000);
  assert.equal(state.WAIT_MS, 120_000); assert.equal(state.RETURN_LIMIT, 2); assert.equal(state.RETURN_WINDOW_MS, 120_000);
  const tab = new Map();
  const storage = () => ({ getItem: key => tab.get(key) ?? null, setItem: (key, value) => tab.set(key, value) });
  assert.equal(state.takeAutomaticReturn(storage, START), true);
  assert.equal(state.takeAutomaticReturn(storage, START + 1000), true);
  assert.equal(state.takeAutomaticReturn(storage, START + 2000), false, 'a third within two minutes');
  assert.equal(tab.get(state.RETURN_KEY), `${START},${START + 1000}`, 'a refused return is not counted');
  assert.equal(state.takeAutomaticReturn(storage, START + state.RETURN_WINDOW_MS), true, 'the first has left the window');
  assert.equal(state.takeAutomaticReturn(storage, START + state.RETURN_WINDOW_MS + 1), false);
  // Read back only as numbers: words, endless numbers and times to come are dropped.
  for (const kept of ['x,abc', `${START},Infinity`, `1e309,${START + 5}`, `${START + 999999},${START + 999998}`, 'x'.repeat(300), '']) {
    tab.set(state.RETURN_KEY, kept);
    assert.equal(state.takeAutomaticReturn(storage, START + 10), true, kept.slice(0, 40));
  }
  tab.set(state.RETURN_KEY, `${START},${START + 1}`);
  assert.equal(state.takeAutomaticReturn(storage, START + 10), false);
  assert.equal(state.takeAutomaticReturn(() => { throw new Error('no storage'); }, START), false);
});

test('the words: English and Turkish key for key, the Turkish without the English, the noscript line unchanged', () => {
  assert.deepEqual(Object.keys(copy.tr), Object.keys(copy.en));
  for (const key of Object.keys(copy.en)) assert.ok(copy.en[key].trim() && copy.tr[key].trim() && copy.tr[key] !== copy.en[key], key);
  // The new words share no word with their English but "panel", which Turkish uses too
  // (the commands' words, SSH and sudo, are elsewhere).
  for (const key of ['restartingTitle', 'restartingText', 'waitingTitle', 'waitingText', 'answeringTitle', 'answering', 'next']) {
    const english = new Set(copy.en[key].toLowerCase().match(/[a-z]{4,}/g));
    assert.deepEqual((copy.tr[key].toLowerCase().match(/[a-z]{4,}/g) ?? []).filter(word => word !== 'panel' && english.has(word)), [], key);
  }
  // The wait says what usually happens and that nothing is needed; it never claims a result.
  assert.match(copy.en.restartingText, /usually takes less than a minute.*by itself; nothing needs to be done\./);
  assert.match(copy.tr.restartingText, /genellikle bir dakikadan kısa sürer.*kendiliğinden döner; bir şey yapmanız gerekmez\./);
  for (const lang of ['en', 'tr']) {
    for (const key of ['restartingText', 'waitingText', 'answering', 'next']) {
      assert.doesNotMatch(copy[lang][key], /succeeded|failed|finished|completed|başarı|tamamlandı/i, `${lang} ${key}`);
    }
  }
  assert.match(html, /<noscript><main><h1>[^<]+<\/h1><p>JavaScript is unavailable\. Check your connection and reload this address\. Your update has not been restarted by this page\. \/ JavaScript kullanılamıyor\. Bağlantınızı kontrol edip sayfayı yenileyin\. Bu sayfa güncellemenizi yeniden başlatmadı\.<\/p><\/main><\/noscript>/);
  // The worker's policy stays: no inline style or script on the page; the wait moves by its own style sheet.
  assert.doesNotMatch(html, /\sstyle=|<script(?![^>]*\ssrc=)/);
  assert.match(source('../src/offline/style.css'), /\.spinner \{[^}]*animation: offline-wait/);
  assert.match(source('../scripts/recovery-worker.template.js'), /default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'/);
});
