// R3a parts 5 and 6 (2 Dec 2026): what the screens say of a site whose PHP runs
// in a PHP service of its own once this release writes them - the security
// emergency's note (stopped and kept from starting at boot), the Problems now
// line of such a service that does not run, and the site's PHP page. Everyone's
// words name no unit, file or command; the administrator's carry the service's
// name and the commands that show it.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSitePHPServiceScreens } from '../src/i18n/screens/sitePHPService/en.ts';
import { trSitePHPServiceScreens } from '../src/i18n/screens/sitePHPService/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const both = [enSitePHPServiceScreens, trSitePHPServiceScreens];

test('the part has the same keys and placeholders in both languages and names no other product', () => {
  assert.deepEqual(Object.keys(trSitePHPServiceScreens).sort(), Object.keys(enSitePHPServiceScreens).sort());
  for (const [key, en] of Object.entries(enSitePHPServiceScreens)) {
    const want = [...en.matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    const got = [...trSitePHPServiceScreens[key].matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    assert.deepEqual(got, want, `${key} keeps its placeholders`);
    for (const text of [en, trSitePHPServiceScreens[key]]) {
      assert.ok(!/cPanel|Plesk|aaPanel|DirectAdmin|CyberPanel|Virtualmin|Webmin/.test(text), `${key}: ${text}`);
    }
  }
});

test('the emergency says its lock stopped the sites\' own PHP services and keeps them from starting at boot', () => {
  const screen = read('../src/components/SecurityEmergency.tsx');
  assert.ok(screen.includes("effect.note === 'site_php_disabled' && ") && screen.includes("t('emg.effect.sitePHPDisabled')"));
  assert.match(enSitePHPServiceScreens['emg.effect.sitePHPDisabled'], /stopped and do not start when the server restarts/);
  assert.match(trSitePHPServiceScreens['emg.effect.sitePHPDisabled'], /durduruldu ve sunucu yeniden başlarsa çalışmazlar/);
  for (const words of both) {
    // Never "they start again after a restart": that was alpha.155's lock.
    assert.ok(!/start again if the server restarts|yeniden başlarsa yeniden çalışırlar/.test(words['emg.effect.sitePHPDisabled']));
  }
});

test('a site\'s own PHP service that does not run is a Problems now line with its fix, for the administrator', () => {
  const problems = read('../src/components/ProblemsNow.tsx');
  assert.ok(problems.includes("| 'site_php_stopped'") && problems.includes("'site_php_stopped',"));
  for (const words of both) {
    assert.ok(words['pnow.site_php_stopped.title'].includes('{domain}'));
    const body = words['pnow.site_php_stopped.body'];
    for (const value of ['{domain}', '{other}', 'systemctl status {other}', 'journalctl -u {other}']) assert.ok(body.includes(value), value);
    assert.ok(words['pnow.site_php_stopped.action']);
  }
  assert.match(enSitePHPServiceScreens['pnow.site_php_stopped.body'], /presses Apply beside its PHP version/);
  assert.match(trSitePHPServiceScreens['pnow.site_php_stopped.body'], /Uygula’ya basar/);
});

test('everyone\'s words on the PHP page name no unit, file or command; the administrator\'s name the service', () => {
  for (const words of both) {
    for (const key of ['php.own', 'php.ownStopped', 'php.reloadWarningOwn']) {
      assert.ok(!/\{|celikphp|systemctl|journalctl|\/etc\/|\/run\//.test(words[key]), `${key}: ${words[key]}`);
    }
    for (const value of ['{unit}', '{status}', '{journal}']) assert.ok(words['php.ownAdmin'].includes(value), value);
  }
});
