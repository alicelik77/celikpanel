// Applications and the site page, the fix round after the independent review
// (13 Dec 2026). Each test names the finding it pins.
//
// Uygulamalar ve site sayfası: bağımsız incelemeden sonraki düzeltme turu.
import assert from 'node:assert/strict';
import test from 'node:test';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const { apiErrorText } = await import('../src/lib/apiError.ts');
const fill = (text, vars) => String(text).replace(/\{(\w+)\}/g, (all, name) => (vars && vars[name] !== undefined ? String(vars[name]) : all));
const sayIn = (words) => (key, vars) => (Object.prototype.hasOwnProperty.call(words, key) ? fill(words[key], vars) : key);

// M7: a customer or a reseller reads that this server has no database server
// yet and that their provider installs one; only the administrator (the
// server's reason "administrator") reads the engine's name and Components.
test('M7: the missing database server names the engine to the administrator only', () => {
  for (const [locale, words] of [['en', enScreens], ['tr', trScreens]]) {
    const t = sayIn(words);
    const others = apiErrorText({ message: 'x', code: 'APP_NO_DATABASE_SERVER' }, t);
    const admin = apiErrorText({ message: 'x', code: 'APP_NO_DATABASE_SERVER', reason: 'administrator', action: '/components?component=mariadb&install=' }, t);
    assert.doesNotMatch(others, /MariaDB|Components|Bileşenler/, `${locale}: ${others}`);
    assert.match(others, locale === 'en' ? /no database server yet.*Your provider installs one/ : /henüz veritabanı sunucusu yok.*Sağlayıcınız bir tane kurar/, others);
    assert.match(admin, /MariaDB/, admin);
    assert.match(admin, locale === 'en' ? /Components/ : /Bileşenler/, admin);
  }
});
