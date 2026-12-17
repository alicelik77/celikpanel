// Beta-1 lab, 17 Dec 2026 (Ubuntu 26.04): another PHP version from Sury
// needs Sury's libpcre2-8-0. Its confirmation says plainly that it is a
// system library other programs on the server use too, and that from now on
// it is updated from the vendor's repository. Other shared packages read as
// before.
// Sistem kitaplığı onayda öyle söylenir ve güncellemelerin üreticiden
// geleceği yazar.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, installPreviewLibURL, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';
import { enComponentsScreens } from '../src/i18n/screens/components/en.ts';
import { trComponentsScreens } from '../src/i18n/screens/components/tr.ts';
import { enComponentInstallScreens } from '../src/i18n/screens/componentInstall/en.ts';
import { trComponentInstallScreens } from '../src/i18n/screens/componentInstall/tr.ts';

const words = { en: { ...enShell, ...enComponentsScreens, ...enComponentInstallScreens }, tr: { ...trShell, ...trComponentsScreens, ...trComponentInstallScreens } };
const fill = (text, vars = {}) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
const sayIn = (locale) => (key, vars) => (words[locale][key] !== undefined ? fill(words[locale][key], vars) : key);
globalThis.libraryLocale = 'en';
const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, Loader2 = () => null, RotateCw = () => null, X = () => null;
  export const useI18n = () => ({ t: globalThis.librarySay(globalThis.libraryLocale), locale: globalThis.libraryLocale });
  export const useNavigate = () => () => true;
`);
globalThis.librarySay = sayIn;
const shared = sharedLayer(stub);
const preview = await import(installPreviewLibURL);
const { InstallPreviewNotes } = await import(shared.compile('components/InstallPreviewNotes.tsx'));

const COMMON = { package: 'php-common', reason: 'vendor_shared', component: 'sury', from: '2:96ubuntu1', to: '2:101+ubuntu26.04.1+deb.sury.org+1' };
const PCRE = { package: 'libpcre2-8-0', reason: 'vendor_shared', component: 'sury', from: '10.46-1ubuntu0.1', to: '10.49-1+debsuryorg26.04.1+1', system_library: true };
const known = (notable) => ({
  remote: { state: 'known', value: preview.decodeInstallPreview({ state: 'known', installs: [], notable, refusals: [], distribution: 'ubuntu' }), observedAt: 0 },
  reading: false,
  retry() {},
});
const text = (node) => (typeof node === 'string' ? node : (node.children || []).map(text).join(''));
function render(locale, notable) {
  globalThis.libraryLocale = locale;
  let tree;
  act(() => {
    tree = Renderer.create(React.createElement(InstallPreviewNotes, {
      handle: known(notable), acknowledged: false, onAcknowledge() {}, componentLabel: (id) => id, avoidable: false, selected: 'PHP-FPM 8.3',
    }));
  });
  return tree;
}

test('the server’s mark is read only as true', () => {
  const decoded = preview.decodeInstallPreview({ state: 'known', installs: [], refusals: [], notable: [PCRE, { ...COMMON, system_library: 'yes' }] });
  assert.equal(decoded.notable[0].system_library, true);
  assert.equal('system_library' in decoded.notable[1], false);
});

test('English: the system library is said as one, with where its updates come from', () => {
  const body = text(render('en', [COMMON, PCRE]).toJSON());
  assert.ok(body.includes('libpcre2-8-0: Ubuntu’s version (10.46) will be replaced by the Sury PHP repository’s version (10.49).'), body);
  assert.ok(body.includes('libpcre2-8-0 is a system library other programs here use too; from now on it is updated from the Sury PHP repository.'), body);
  assert.ok(!body.includes('php-common is a system library'), body);
});

test('Turkish: the same, in Turkish', () => {
  const body = text(render('tr', [COMMON, PCRE]).toJSON());
  assert.ok(body.includes('libpcre2-8-0, buradaki başka programların da kullandığı bir sistem kitaplığıdır; artık Sury PHP deposundan güncellenir.'), body);
});

test('without a system library the confirmation reads as before', () => {
  assert.ok(!text(render('en', [COMMON]).toJSON()).includes('system library'));
  assert.ok(!text(render('tr', [COMMON]).toJSON()).includes('sistem kitaplığı'));
});

test('the sentence exists in English and Turkish', () => {
  for (const key of ['services.installPreview.systemLibrary']) {
    assert.equal(typeof words.en[key], 'string', `en ${key}`);
    assert.equal(typeof words.tr[key], 'string', `tr ${key}`);
  }
});
