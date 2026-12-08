// R3a third fix round (3 Dec 2026): what a site whose PHP runs in a service of its own
// says after the second fix round's reviews. M1: the emergency's refusal of Apply names
// both presses (another version, then Apply). M6: an Apply whose service's socket step
// refused has words of its own: who acts, that pressing again does not help, and what to
// do after; no path, unit or command. The new part keeps its keys and placeholders in
// both languages.
import assert from 'node:assert/strict';
import test from 'node:test';
import { enSitePHPChangeScreens } from '../src/i18n/screens/sitePHPChange/en.ts';
import { trSitePHPChangeScreens } from '../src/i18n/screens/sitePHPChange/tr.ts';
import { enSitePHPOwnerSettingsScreens } from '../src/i18n/screens/sitePHPOwnerSettings/en.ts';
import { trSitePHPOwnerSettingsScreens } from '../src/i18n/screens/sitePHPOwnerSettings/tr.ts';

test('the owner-settings part has the same keys and placeholders in both languages', () => {
  assert.deepEqual(Object.keys(trSitePHPOwnerSettingsScreens).sort(), Object.keys(enSitePHPOwnerSettingsScreens).sort());
  for (const [key, en] of Object.entries(enSitePHPOwnerSettingsScreens)) {
    const want = [...en.matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    const got = [...trSitePHPOwnerSettingsScreens[key].matchAll(/\{([a-z_]+)\}/g)].map((m) => m[1]).sort();
    assert.deepEqual(got, want, `${key} keeps its placeholders`);
  }
});

test('M1: the emergency\'s refusal of Apply says both presses, another version and then Apply', () => {
  const key = 'err.SECURITY_EMERGENCY_MAINTENANCE.own_php';
  assert.match(enSitePHPChangeScreens[key], /Choose another PHP version for the site here, then press Apply:/);
  assert.match(trSitePHPChangeScreens[key], /başka bir PHP sürümü seçin, sonra Uygula’ya basın:/);
});

test('M6: a refused socket step says who acts and what to do, and names no path, unit or command', () => {
  const key = 'err.SITE_PHP_OWN_SERVICE.socket_refused';
  const en = enSitePHPOwnerSettingsScreens[key];
  const tr = trSitePHPOwnerSettingsScreens[key];
  assert.match(en, /server administrator/);
  assert.match(en, /Pressing Apply again does not help until/);
  assert.match(en, /then apply the site’s PHP version again\.$/);
  assert.match(tr, /Sunucu yöneticisi/);
  assert.match(tr, /Uygula’ya yeniden basmak işe yaramaz/);
  assert.match(tr, /sonra sitenin PHP sürümünü yeniden uygulayın\.$/);
  for (const words of [en, tr]) {
    assert.ok(!/\{|\/|celikphp|systemctl|journalctl|\.service|php-fpm/i.test(words), words);
  }
});

test('sixth fix round (minor 2): a version turned off on the server, not by a security emergency, is not called withdrawn for security', () => {
  const key = 'err.SITE_PHP_OWN_SERVICE.version_off';
  const en = enSitePHPOwnerSettingsScreens[key];
  const tr = trSitePHPOwnerSettingsScreens[key];
  assert.match(en, /^The chosen PHP version is turned off on this server, so nothing was changed/);
  assert.match(en, /Choose another version, or ask the server administrator to turn it on again/);
  assert.match(tr, /^Seçilen PHP sürümü bu sunucuda kapalı; bu yüzden hiçbir şey değiştirilmedi/);
  assert.match(tr, /Başka bir sürüm seçin ya da sunucu yöneticisinden onu yeniden açmasını isteyin/);
  for (const words of [en, tr]) {
    assert.ok(!/\{|\/|celikphp|systemctl|masked|security|güvenlik|acil/i.test(words), words);
  }
});
