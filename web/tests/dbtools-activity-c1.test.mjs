import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

// Slice C1 (1 December 2026): the database tools' door adds ONE constant script to the tools' pages
// (cmd/panel/dbtool_activity.js, served by the door at /.celikpanel/activity.js). It reports the person's own
// pointer, key, wheel and touch events at most once a minute, like the panel's own pages
// (src/lib/sessionActivity.ts). The real file is run here in a fake window with a fake clock and network.
//
// Kapının etkinlik betiği: gerçek dosya sahte pencere, saat ve ağ ile çalıştırılır.

const source = readFileSync(new URL('../../cmd/panel/dbtool_activity.js', import.meta.url), 'utf8');

function run({ fetchImpl, addEventListener } = {}) {
  const listeners = {};
  const sent = [];
  let now = 1_000_000;
  const window = {
    addEventListener: addEventListener || ((name, fn, options) => { listeners[name] = { fn, options }; }),
  };
  const fetch = fetchImpl || ((url, init) => { sent.push({ url, init }); return Promise.resolve({ status: 204 }); });
  const clock = { now: () => now };
  new Function('window', 'fetch', 'Date', source)(window, fetch, clock);
  return {
    listeners,
    sent,
    advance: (ms) => { now += ms; },
    fire: (name, trusted = true) => listeners[name].fn({ isTrusted: trusted, type: name }),
  };
}

test('it listens for the person\'s own pointer, key, wheel and touch events, passive and in the capture phase', () => {
  const page = run();
  assert.deepEqual(Object.keys(page.listeners).sort(), ['keydown', 'pointerdown', 'touchstart', 'wheel']);
  for (const { options } of Object.values(page.listeners)) assert.deepEqual(options, { passive: true, capture: true });
  assert.equal(page.sent.length, 0, 'nothing is sent before an event');
});

test('it reports only after an event, at most once a minute, to the door\'s own path', () => {
  const page = run();
  page.fire('pointerdown');
  assert.equal(page.sent.length, 1);
  assert.equal(page.sent[0].url, '/.celikpanel/activity');
  assert.deepEqual(page.sent[0].init, { method: 'POST', credentials: 'same-origin', keepalive: true, cache: 'no-store' });
  for (const name of ['keydown', 'wheel', 'touchstart', 'pointerdown']) page.fire(name);
  page.advance(59_999);
  page.fire('keydown');
  assert.equal(page.sent.length, 1, 'a second report within the minute');
  page.advance(1);
  page.fire('wheel');
  assert.equal(page.sent.length, 2);
  page.advance(10 * 60_000);
  assert.equal(page.sent.length, 2, 'nothing is sent without an event, however long');
});

// Fix round 1 after the first review, point 5 (c): a report that fails (no network, an answer other than 204 that is
// not a definite refusal) does not start the minute; the next real event may report again after ten seconds. A 204
// starts the minute.
test('a report that fails does not start the minute: the next event may report again after ten seconds', async () => {
  const settle = () => new Promise((resolve) => setTimeout(resolve, 0));
  const failures = {
    'no network': () => Promise.reject(new TypeError('Failed to fetch')),
    'too many (429)': () => Promise.resolve({ status: 429 }),
    'the door could not check (503)': () => Promise.resolve({ status: 503 }),
    'misdirected (421)': () => Promise.resolve({ status: 421 }),
    'an answer without a status': () => Promise.resolve(undefined),
    'a fetch that throws': () => { throw new Error('blocked'); },
  };
  for (const [name, failure] of Object.entries(failures)) {
    const calls = [];
    const page = run({ fetchImpl: (url) => { calls.push(url); return failure(); } });
    page.fire('pointerdown');
    await settle();
    page.advance(9_999);
    page.fire('keydown');
    assert.equal(calls.length, 1, `${name}: again within ten seconds`);
    page.advance(1);
    page.fire('keydown');
    assert.equal(calls.length, 2, `${name}: not again after ten seconds`);
  }
  const page = run();
  page.fire('pointerdown');
  await settle();
  page.advance(10_000);
  page.fire('keydown');
  assert.equal(page.sent.length, 1, 'a 204 did not start the minute');
});

// Second fix round, point 5 (c): a definite refusal (401: the window's sign-in ended; 403: not this browser's,
// another address, another sign-in; 409: the tool is being removed or no longer installed) stops the reports for
// good in that page, however long and however many events follow.
test('after a definite refusal (401, 403, 409) the page reports no more', async () => {
  const settle = () => new Promise((resolve) => setTimeout(resolve, 0));
  for (const status of [401, 403, 409]) {
    const calls = [];
    const page = run({ fetchImpl: (url) => { calls.push(url); return Promise.resolve({ status }); } });
    page.fire('pointerdown');
    await settle();
    for (const wait of [10_000, 60_000, 60 * 60_000]) {
      page.advance(wait);
      for (const name of ['pointerdown', 'keydown', 'wheel', 'touchstart']) page.fire(name);
      await settle();
    }
    assert.equal(calls.length, 1, `${status}: reported again after a definite refusal`);
  }
});

test('an event a page\'s script makes (not trusted) is not reported', () => {
  const page = run();
  page.fire('pointerdown', false);
  page.fire('keydown', null);
  page.listeners.wheel.fn(undefined);
  assert.equal(page.sent.length, 0);
  page.fire('keydown', true);
  assert.equal(page.sent.length, 1);
});

test('it never throws into the tool\'s page', () => {
  // A network that throws, a fetch that answers something odd, no fetch at all, a window without listeners.
  let page = run({ fetchImpl: () => { throw new Error('blocked'); } });
  assert.doesNotThrow(() => page.fire('pointerdown'));
  page = run({ fetchImpl: () => 'not a promise' });
  assert.doesNotThrow(() => page.fire('pointerdown'));
  page = run({ fetchImpl: () => Promise.reject(new Error('offline')) });
  assert.doesNotThrow(() => page.fire('pointerdown'));
  assert.doesNotThrow(() => new Function('window', 'fetch', 'Date', source)({ addEventListener: () => { throw new Error('no'); } }, undefined, Date));
  assert.doesNotThrow(() => new Function('window', 'fetch', 'Date', source)({}, undefined, Date));
});

test('it touches nothing of the page: no document, no storage, no cookie, no global of its own', () => {
  for (const word of ['document', 'localStorage', 'sessionStorage', 'indexedDB', 'cookie', 'innerHTML', 'eval(', 'XMLHttpRequest']) {
    assert.ok(!source.replace(/^\s*\/\/.*$/gm, '').includes(word), `the script uses ${word}`);
  }
  const window = { addEventListener: () => {} };
  new Function('window', 'fetch', 'Date', source)(window, () => Promise.resolve(), Date);
  assert.deepEqual(Object.keys(window), ['addEventListener']);
});
