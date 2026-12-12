// alpha.165: the VPN rules guard puts the VPN's rules back by itself after
// the server's firewall rules were cleared. The "not loaded" line is worded
// by the guard's state of the latest read (screen part vpnGuardLines): only
// "on" says the rules come back by themselves within about half a minute and
// that nothing needs to be done; every other state says which it is and what
// the administrator runs; no state, or one this screen does not know, makes
// no claim about a guard. Both languages, no button for what happens by
// itself.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enVpnFilterLinesScreens as enLines } from '../src/i18n/screens/vpnFilterLines/en.ts';
import { trVpnFilterLinesScreens as trLines } from '../src/i18n/screens/vpnFilterLines/tr.ts';
import { enVpnGuardLinesScreens as enGuard } from '../src/i18n/screens/vpnGuardLines/en.ts';
import { trVpnGuardLinesScreens as trGuard } from '../src/i18n/screens/vpnGuardLines/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const body = 'pnow.vpn_forward_unloaded.body';
const states = ['on', 'could_not', 'left', 'not_placed', 'placing', 'off', 'removed', 'changed', 'record_lost'];
const key = (state) => `${body}_guard_${state}`;
const en = { ...enLines, ...enGuard };
const tr = { ...trLines, ...trGuard };

test('the line follows the guard’s state; none or an unknown one makes no claim', () => {
  const source = read('../src/components/ProblemsNow.tsx');
  const fn = /export function problemBodyKey[\s\S]*?\n}\n/.exec(source)?.[0] ?? '';
  // eslint-disable-next-line no-new-func
  const problemBodyKey = new Function('MAIL_SIGNING_STATES', `return ${fn.replace(/^export function problemBodyKey\(problem[^)]*\): TranslationKey/, 'function (problem)').replace(/ as TranslationKey/g, '')}`)([]);
  assert.equal(problemBodyKey({ kind: 'vpn_forward_unloaded' }), body);
  for (const state of states) assert.equal(problemBodyKey({ kind: 'vpn_forward_unloaded', name: `guard_${state}` }), key(state));
  for (const name of ['guard_a_later_state', 'anything else', 'on']) assert.equal(problemBodyKey({ kind: 'vpn_forward_unloaded', name }), body);
  // The states are the Agent's (internal/transport/vpn_contracts.go).
  const contract = read('../../internal/transport/vpn_contracts.go');
  for (const state of states) assert.match(contract, new RegExp(`= "${state}"`), state);
  assert.deepEqual(Object.keys(enGuard).sort(), states.map(key).sort());
  assert.deepEqual(Object.keys(trGuard).sort(), Object.keys(enGuard).sort());
  assert.ok(!(`${body}_guard_off` in enLines), 'the guard’s words are in their own part');
  assert.match(read('../src/i18n/screenParts.ts'), /screens\/vpnGuardLines\/tr/, 'the part is loaded');
});

test('only "on" says the rules come back by themselves', () => {
  assert.match(en[key('on')], /puts them back by itself within about half a minute, from the lines of that file; nothing needs to be done/);
  assert.match(en[key('on')], /If this line is still here after a few minutes, the administrator restarts the VPN/);
  assert.match(tr[key('on')], /yaklaşık yarım dakika içinde kendiliğinden geri koyar; bir şey yapmanız gerekmez/);
  assert.match(tr[key('on')], /birkaç dakika sonra hâlâ buradaysa yönetici VPN’i yeniden başlatır/);
  for (const k of [body, ...states.filter((state) => state !== 'on').map(key)]) {
    assert.ok(!/half a minute|nothing needs to be done|puts them back by itself within/.test(en[k]), `${k}: promises nothing`);
    assert.ok(!/yarım dakika|gerekmez/.test(tr[k]), `${k}: promises nothing (Turkish)`);
  }
  // No state and "not in place yet": no claim about a guard at all, except
  // that CelikPanel puts it in place after its start.
  assert.ok(!/\bguard\b/.test(en[body]) && !/koruyucu/.test(tr[body]), 'no claim about a guard');
  assert.match(en[body], /The administrator restarts the VPN to load them now: /);
  assert.match(en[key('not_placed')], /CelikPanel puts its guard, which puts these rules back by itself, in place usually within about ten minutes of the panel’s start/);
  assert.match(tr[key('not_placed')], /panelin açılışından sonra çoğunlukla on dakika içinde yerine koyar/);
});

test('each state says which it is and the commands it needs', () => {
  const enable = 'sudo systemctl enable --now celikpanel-vpn-guard.timer';
  const journal = 'sudo journalctl -u celikpanel-vpn-guard';
  const commands = {
    on: [], could_not: [journal], left: [journal], not_placed: [], placing: [enable], off: [enable],
    removed: [], changed: [enable], record_lost: [],
  };
  for (const words of [en, tr]) {
    for (const [state, wanted] of Object.entries(commands)) {
      const text = words[key(state)];
      assert.equal((text.match(/sudo /g) ?? []).length, 1 + wanted.length, `${state}: its commands`);
      assert.match(text, /sudo systemctl restart wg-quick@wg0[;: ]/, state);
      for (const command of wanted) assert.ok(text.includes(command), `${state}: ${command}`);
      assert.match(text, /\/etc\/wireguard\/wg0\.conf/, state);
      assert.ok(!/\{[a-z]+\}/.test(text), `${state}: no placeholder`);
    }
    assert.equal((words[body].match(/sudo /g) ?? []).length, 1, 'no state: one command');
  }
  assert.match(en[key('could_not')], /tried to put them back and could not, or could not read them/);
  assert.match(en[key('left')], /leaves them as they are: the lines in that file are not exactly the ones CelikPanel wrote for this server’s internet interface/);
  assert.match(en[key('left')], /Restarting the VPN runs the file as it is/);
  assert.match(en[key('placing')], /did not finish putting in place its guard/);
  assert.match(en[key('off')], /\(celikpanel-vpn-guard\.timer\), is turned off or stopped on this server/);
  assert.match(en[key('removed')], /is no longer on this server, and CelikPanel does not make it again/);
  assert.match(en[key('changed')], /was changed on this server; CelikPanel keeps it as it was left/);
  assert.match(en[key('record_lost')], /CelikPanel’s record of the guard is missing, so CelikPanel wrote and turned on nothing of it/);
  assert.match(tr[key('off')], /\(celikpanel-vpn-guard\.timer\) bu sunucuda kapalı ya da durdurulmuş;/);
  assert.match(tr[key('removed')], /artık bu sunucuda yok ve CelikPanel onu yeniden yazmaz/);
  for (const k of [body, ...states.map(key)]) {
    // Nobody is blamed for what CelikPanel did not finish; "changed" is the
    // only state that says a file was changed.
    if (k !== key('changed')) assert.ok(!/changed/.test(en[k]), `${k}: not called a change`);
    assert.ok(!/owner/.test(en[k]), `${k}: blames no owner`);
    assert.match(en[k], /lose the tunnel for a few seconds and reconnect by themselves/, k);
    assert.match(tr[k], /tüneli birkaç saniye kesilir ve cihazlar kendiliğinden yeniden bağlanır/, k);
    assert.match(en[k], /goes away by itself once the limit is both running and in the file/, k);
    assert.match(tr[k], /sınır hem çalışırken hem dosyada görüldüğünde kendiliğinden kalkar/, k);
  }
});
