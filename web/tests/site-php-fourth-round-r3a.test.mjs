// R3a fourth fix round (3 Dec 2026), minors 4 and 5: the Problems now line about the
// owner's drop-ins of a site's own PHP service names the drop-in files (systemd's
// DropInPaths, wherever they are), shown only while the site's limits are not confirmed
// with them; an earlier build's Agent named the folder. The line's words say that the
// limits could not be confirmed with them and that the server owner moves them away.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSitePHPOwnerSettingsScreens } from '../src/i18n/screens/sitePHPOwnerSettings/en.ts';
import { trSitePHPOwnerSettingsScreens } from '../src/i18n/screens/sitePHPOwnerSettings/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the drop-in line is worded for drop-in files and for an earlier build\'s folder', () => {
  const source = read('../src/components/ProblemsNow.tsx');
  const body = /export function problemBodyKey[\s\S]*?\n}\n/.exec(source)?.[0] ?? '';
  const problemBodyKey = new Function('MAIL_SIGNING_STATES', `return ${body.replace(/^export function problemBodyKey\(problem[^)]*\): TranslationKey/, 'function (problem)').replace(/ as TranslationKey/g, '')}`)([]);
  const dropIn = 'pnow.site_php_owner_file.body_drop_in';
  assert.equal(problemBodyKey({ kind: 'site_php_owner_file', name: '/etc/systemd/system.control/celikphp-12.service.d/50-MemoryMax.conf' }), dropIn);
  assert.equal(problemBodyKey({ kind: 'site_php_owner_file', name: '/etc/systemd/system/celikphp-.service.d/x.conf, /etc/systemd/system/service.d/y.conf' }), dropIn);
  assert.equal(problemBodyKey({ kind: 'site_php_owner_file', name: 'celikphp-12.service.d' }), dropIn);
  // The changed-file line names the unit, never a drop-in.
  assert.equal(problemBodyKey({ kind: 'site_php_owner_file', name: 'celikphp-12' }), 'pnow.site_php_owner_file.body');
});

test('the drop-in line says the limits could not be confirmed and the owner moves them away', () => {
  const key = 'pnow.site_php_owner_file.body_drop_in';
  const en = enSitePHPOwnerSettingsScreens[key];
  const tr = trSitePHPOwnerSettingsScreens[key];
  // Fifth fix round (SF-b): the limits could not be confirmed, what failed, and the
  // files may be the cause (site-php-fifth-round-r3a.test.mjs).
  assert.match(en, /could not be confirmed\.\{why\}/);
  assert.match(en, /the server owner moves them away/);
  assert.doesNotMatch(en, /folder/);
  assert.match(tr, /doğrulanamadı\.\{why\}/);
  assert.match(tr, /onları kaldırır/);
  assert.doesNotMatch(tr, /klasör/);
});
