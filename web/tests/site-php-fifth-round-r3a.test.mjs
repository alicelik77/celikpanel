// R3a fifth fix round (3 Dec 2026), SF-b: where a site's own PHP service runs and was
// not stopped while its limits could not be confirmed, the words say that the limits
// could not be confirmed, what failed (the Agent's reason, when it is given) and that the
// owner's settings are present and may be the cause; they no longer say that the limits
// could not be confirmed because of them. The Problems now line's name carries what
// failed before a line break, the drop-in files after it.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSitePHPOwnerSettingsScreens } from '../src/i18n/screens/sitePHPOwnerSettings/en.ts';
import { trSitePHPOwnerSettingsScreens } from '../src/i18n/screens/sitePHPOwnerSettings/tr.ts';
import { enSitePHPChangeScreens } from '../src/i18n/screens/sitePHPChange/en.ts';
import { trSitePHPChangeScreens } from '../src/i18n/screens/sitePHPChange/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the words say the limits could not be confirmed, what failed, and that the settings may be the cause', () => {
  for (const key of ['php.reappliedDropIn', 'pnow.site_php_owner_file.body_drop_in']) {
    const en = enSitePHPOwnerSettingsScreens[key];
    const tr = trSitePHPOwnerSettingsScreens[key];
    assert.match(en, /limits and protection could not be confirmed\.\{why\} /, key);
    assert.match(en, /may be the cause/, key);
    assert.doesNotMatch(en, /with them in place|so it could not confirm|hold with them/, key);
    assert.match(tr, /doğrulanamadı\.\{why\} /, key);
    assert.match(tr, /neden onlar olabilir/, key);
    assert.doesNotMatch(tr, /onlar varken|bu yüzden/, key);
  }
  assert.equal(enSitePHPOwnerSettingsScreens['php.limitsWhy'], 'What failed: {reason}.');
  assert.equal(trSitePHPOwnerSettingsScreens['php.limitsWhy'], 'Başarısız olan: {reason}.');
  assert.match(enSitePHPChangeScreens['php.reappliedUnconfirmed'], /hold in it\.\{why\} The service was not stopped\./);
  assert.match(trSitePHPChangeScreens['php.reappliedUnconfirmed'], /doğrulayamadı\.\{why\} Hizmet durdurulmadı\./);
  // Apply's words are everyone's: no path, unit or command of their own.
  for (const words of [enSitePHPOwnerSettingsScreens['php.reappliedDropIn'], trSitePHPOwnerSettingsScreens['php.reappliedDropIn']]) {
    assert.ok(!/\/|celikphp|systemctl|journalctl|\.service|php-fpm/i.test(words), words);
  }
});

test('the Problems now line splits what failed from the drop-in files', () => {
  const source = read('../src/components/ProblemsNow.tsx');
  const body = /export function problemVars\([\s\S]*?\n}\n/.exec(source)?.[0] ?? '';
  const plain = body
    .replace(/^export function problemVars\([\s\S]*?\): Record<string, string \| number> \{/, 'function (problem, t) {')
    .replace('const vars: Record<string, string | number> = {', 'const vars = {')
    .replace(/t as \(key: string, values\?: Record<string, string \| number>\) => string/g, 't');
  const problemVars = new Function('componentName', 'unappliedVars', `return ${plain}`)(() => '', () => ({}));
  const t = (key, vars) => (key === 'php.limitsWhy' ? `What failed: ${vars.reason}.` : key);
  const files = '/etc/systemd/system/celikphp-12.service.d/override.conf';
  const withWhy = problemVars({ kind: 'site_php_owner_file', subject: 'shop.example.com', name: `unreadable: table inet celikpanel_mail not found\n${files}`, value: 0 }, t);
  assert.equal(withWhy.other, files);
  assert.equal(withWhy.why, ' What failed: unreadable: table inet celikpanel_mail not found.');
  const without = problemVars({ kind: 'site_php_owner_file', subject: 'shop.example.com', name: files, value: 0 }, t);
  assert.equal(without.other, files);
  assert.equal(without.why, '');
});

test('Apply tells what failed only from the panel\'s own_service_why', () => {
  const source = read('../src/components/DomainPHPSettings.tsx');
  assert.match(source, /own_service_why/);
  assert.match(source, /t\('php\.limitsWhy', \{ reason: ownBody\.own_service_why \}\)/);
  assert.match(source, /\{ version: selectedVersion, why \}/);
});
