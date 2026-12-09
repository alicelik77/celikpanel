// 8 Dec 2026: the VPN's forward filter. The VPN page says in one plain
// sentence what a device reaches; the Problems now lines of a server where
// the filter could not be brought by itself say what is not limited, why
// CelikPanel did not change it, the line to add (the panel gives it) and that
// the line leaves by itself; both languages, in their own part.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enVpnFilterScreens as en } from '../src/i18n/screens/vpnFilter/en.ts';
import { trVpnFilterScreens as tr } from '../src/i18n/screens/vpnFilter/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the two languages have the same keys', () => {
  assert.deepEqual(Object.keys(tr).sort(), Object.keys(en).sort());
});

test('the VPN page says in plain words what a device reaches', () => {
  assert.match(en['vpn.reach'], /internet through this server/);
  assert.match(en['vpn.reach'], /private network/);
  assert.match(en['vpn.reach'], /internal services/);
  assert.match(en['vpn.reach'], /other accounts’ VPN devices/);
  // No English or technical fragment in the Turkish sentence.
  assert.ok(!/[a-z]+\.[a-z]+|\d+\.\d+|nft|wg0|WireGuard|private|internet traffic/i.test(tr['vpn.reach'].replace('VPN', '')), tr['vpn.reach']);
  assert.match(tr['vpn.reach'], /internet trafiğini bu sunucu üzerinden/);
  const page = read('../src/components/VPNPage.tsx');
  assert.match(page, /t\('vpn\.reach'\)/, 'the VPN page shows the sentence');
});

test('the Problems now lines name the line to add, who acts and that they leave by themselves', () => {
  for (const kind of ['vpn_forward_owner_changed', 'vpn_forward_failed']) {
    for (const words of [en, tr]) {
      for (const part of ['title', 'body', 'action']) assert.ok(words[`pnow.${kind}.${part}`], `${kind}.${part}`);
      const body = words[`pnow.${kind}.body`];
      assert.match(body, /\{domain\}/, `${kind} gives the exact line`);
      assert.match(body, /\{other\}/, `${kind} names what was found`);
      assert.match(body, /\/etc\/wireguard\/wg0\.conf/);
      assert.match(body, /sudo systemctl restart wg-quick@wg0/);
    }
    assert.match(en[`pnow.${kind}.body`], /goes away by itself once the limit is seen/);
    assert.match(tr[`pnow.${kind}.body`], /kendiliğinden kalkar/);
  }
  assert.match(en['pnow.vpn_forward_owner_changed.body'], /was changed on the server, so CelikPanel did not change it/);
  assert.match(en['pnow.vpn_forward_owner_changed.body'], /server owner/);
  assert.match(en['pnow.vpn_forward_failed.body'], /keeps running and no device was disconnected/);
  assert.match(en['pnow.vpn_forward_failed.body'], /tries again at its next start/);
  const list = read('../src/components/ProblemsNow.tsx').match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  assert.ok(list && list[1].includes("'vpn_forward_owner_changed'") && list[1].includes("'vpn_forward_failed'"), 'the kinds are listed');
  assert.match(read('../src/i18n/screenParts.ts'), /screens\/vpnFilter\/tr/, 'the part is loaded');
});
