import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { englishCatalogue, turkishCatalogue } from './locale-catalogue.mjs';

const vpn = readFileSync(new URL('../src/components/VPNPage.tsx', import.meta.url), 'utf8');
const api = readFileSync(new URL('../src/lib/api.ts', import.meta.url), 'utf8');

test('a non-administrator the server does not offer VPN to gets one plain sentence, in both languages', () => {
  assert.match(vpn, /if \(role !== 'admin' && user\?\.features\?\.vpn !== true\) \{\s+return <VPNNotOffered \/>;/);
  assert.match(vpn, /if \(status && !status\.installed && !isAdmin\) \{\s+return <VPNNotOffered \/>;/);
  assert.match(englishCatalogue, /'vpn\.notOffered': 'VPN is not offered on this server\. Ask your provider if you need it\.'/);
  assert.match(turkishCatalogue, /'vpn\.notOffered': 'Bu sunucuda VPN sunulmuyor\. İhtiyacınız varsa sağlayıcınıza başvurun\.'/);
});

test('the synchronization and the technical details never show before WireGuard is installed, and only to an administrator', () => {
  // Every place that offers the synchronization, or names an address, a
  // network or a key, stands inside one of these two conditions.
  assert.match(vpn, /\{isAdmin && status\.installed && \(\s+<section className="[^"]*">\s+<details data-vpn-details="">/);
  assert.match(vpn, /const listNotApplied = isAdmin && !!status\?\.running && /);
  const details = vpn.slice(vpn.indexOf('{isAdmin && status.installed && ('), vpn.indexOf('{issued && ('));
  for (const key of ['vpn.address', 'vpn.network', 'vpn.publicKey', 'vpn.resyncHint']) {
    assert.equal(vpn.split(`'${key}'`).length, 2, `${key} is shown in more than one place`);
    assert.ok(details.includes(`'${key}'`), `${key} stands outside the administrator's part`);
  }
  assert.equal(vpn.split("t('vpn.resync')").length, 3);
});

test('the synchronization of one device is offered to the administrator only', () => {
  assert.match(vpn, /\{\(removing \|\| \(!settled && isAdmin\)\) && \(/);
  assert.doesNotMatch(vpn, /vpn\.adminInstallRequired|vpn\.releaseManaged/);
});

test('the identity decoder passes the vpn flag only when it is exactly true', () => {
  assert.match(api, /vpn: rawFeatures\.vpn === true,/);
});

test('the strings exist in English and Turkish', () => {
  for (const key of ['vpn.notOffered', 'vpn.details', 'vpn.offline']) {
    assert.ok(englishCatalogue.includes(`'${key}'`), `en ${key}`);
    assert.ok(turkishCatalogue.includes(`'${key}'`), `tr ${key}`);
  }
});
