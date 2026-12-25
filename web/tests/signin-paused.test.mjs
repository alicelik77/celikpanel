// The sign-in's brake on the screen (25 December 2026, cmd/panel/signin_brake.go):
// a sign-in the panel did not check says why and in how many minutes to try
// again, on the first and the second step, and offers the mailed reset only
// where this server can send it.
// Giriş freni ekranda: nedeni, kaç dakika sonra denenebileceği ve yalnız
// gönderilebiliyorsa e-postayla sıfırlama.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, reactURL, remoteURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enAccountAccessScreens as en } from '../src/i18n/screens/accountAccess/en.ts';

globalThis.brakeWords = en;
const shared = sharedLayer(dataModule(`
  import React from '${reactURL}';
  export const Clock = () => null;
  const i18n = { t: (key) => globalThis.brakeWords[key] ?? key, locale: 'en', screensReady: true };
  export const useI18n = () => i18n;
`), { '/lib/accountAccess': compileSource('lib/accountAccess.ts', (specifier) => specifier) });
const { SigninPaused } = await import(shared.compile('components/SigninPaused.tsx'));
const { api, SigninPausedError } = await import(compileSource('lib/api.ts', () => remoteURL));

const originalFetch = globalThis.fetch;
const answer = (status, body, headers = {}) => async () => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json', ...headers } });
const textOf = (node) => typeof node === 'string' ? node : (Array.isArray(node) ? node : node?.children ?? []).map(textOf).join(' ');

async function shown(code, minutes, mail, props = {}) {
  const reads = [];
  globalThis.fetch = async (url, init) => { reads.push(String(url)); return mail(url, init); };
  let tree;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(SigninPaused, { pause: { code, until: Date.now() + minutes * 60_000 }, onReset() {}, ...props })); });
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); });
    return { text: textOf(tree.toJSON()), buttons: tree.root.findAllByType('button').map((button) => button.props), reads };
  } finally {
    globalThis.fetch = originalFetch;
    if (tree) await act(async () => tree.unmount());
  }
}

test('both steps carry the reason and the wait out of a refused sign-in', async () => {
  try {
    for (const send of [() => api.login('a', 'b'), () => api.loginTOTP('p', '000000')]) {
      for (const [status, code] of [[429, 'SIGNIN_BRAKED'], [429, 'SIGNIN_ADDRESS_LIMIT'], [503, 'SIGNIN_BUSY']]) {
        globalThis.fetch = answer(status, { error: 'x', code }, { 'Retry-After': '61' });
        const before = Date.now();
        await assert.rejects(send, (error) => {
          assert.ok(error instanceof SigninPausedError);
          assert.equal(error.pause.code, code);
          assert.ok(error.pause.until >= before + 61_000 && error.pause.until <= Date.now() + 61_000);
          return true;
        });
      }
      globalThis.fetch = answer(429, { error: 'x' });
      await assert.rejects(send, /^Error: too_many$/);
      globalThis.fetch = answer(503, { error: 'x', code: 'AUTH_STATUS_UNAVAILABLE' }, { 'Retry-After': '5' });
      await assert.rejects(send, /^Error: login_failed$/);
    }
  } finally {
    globalThis.fetch = originalFetch;
  }
});

test('the brake says the minutes and offers the reset where it can be sent', async () => {
  let resets = 0;
  const { text, buttons } = await shown('SIGNIN_BRAKED', 14.2, answer(200, { available: true }), { onReset: () => { resets++; } });
  assert.match(text, /Try again in 15 min\./);
  assert.ok(text.includes(en['acct.paused.braked']) && text.includes(en['acct.paused.mail']));
  assert.equal(buttons.length, 1);
  buttons[0].onClick();
  assert.equal(resets, 1);
  assert.doesNotMatch(text, /tries? left|remaining/i);
});

test('without mail, or when that is not known, only the time is said', async () => {
  for (const mail of [answer(200, { available: false, reason: 'no_mail_server' }), answer(500, {}), async () => { throw new Error('offline'); }]) {
    const { text, buttons } = await shown('SIGNIN_BRAKED', 3, mail);
    assert.match(text, /Try again in 3 min\./);
    assert.ok(!text.includes(en['acct.paused.mail']));
    assert.equal(buttons.length, 0);
  }
});

test('the address limit and a busy server do not offer a reset; the second step leads back', async () => {
  const address = await shown('SIGNIN_ADDRESS_LIMIT', 5, answer(200, { available: true }), { onBack() {} });
  assert.match(address.text, /Try again in 5 min\./);
  assert.deepEqual(address.reads, []);
  assert.equal(address.buttons.length, 1);
  assert.ok(address.text.includes(en['acct.forgot.back']));
  const busy = await shown('SIGNIN_BUSY', 0.05, answer(200, { available: true }));
  assert.ok(busy.text.includes(en['acct.paused.busy']) && !/min\./.test(busy.text));
  const over = await shown('SIGNIN_BRAKED', 0, answer(200, { available: false }));
  assert.ok(over.text.includes(en['acct.paused.now']) && !/min\./.test(over.text));
});
