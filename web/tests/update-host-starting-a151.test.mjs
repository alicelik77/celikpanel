// alpha.151 (boot ordering): the update check on a server that has not
// finished starting says so in the page's words, and, when systemd broke an
// ordering cycle at this boot, names the dropped start and the one command
// that lets the boot finish (cmd/panel/panel_update_host_starting.go).
// Açılışı bitmemiş sunucuda denetim: neden ve açılışı tamamlayan komut.
import assert from 'node:assert/strict';
import test from 'node:test';
import { en } from '../src/i18n/en.ts';
import { tr } from '../src/i18n/tr.ts';
import { apiErrorText } from '../src/lib/apiError.ts';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const sayFrom = (catalogue) => (key, vars) => String(catalogue[key] ?? key).replace(/\{(\w+)\}/g, (all, name) => vars && vars[name] !== undefined ? String(vars[name]) : all);
const say = { en: sayFrom({ ...en, ...enScreens }), tr: sayFrom({ ...tr, ...trScreens }) };
// The answers the Panel's handler writes (panel_update_host_starting_test.go).
const cycle = { code: 'PANEL_UPDATE_UNAVAILABLE', reason: 'host_boot_cycle', message: 'this server has not finished starting: …', vars: { units: 'cloud-init-network.service', command: 'sudo systemctl start cloud-init-network.service' } };
const starting = { code: 'PANEL_UPDATE_UNAVAILABLE', reason: 'host_starting', message: 'this server has not finished starting …' };

for (const locale of ['en', 'tr']) {
    test(`the check's refusal names a boot that cannot end and its command (${locale})`, () => {
        const words = apiErrorText(cycle, say[locale]);
        assert.ok(words.includes('sudo systemctl start cloud-init-network.service'), words);
        assert.ok(words.includes('cloud-init-network.service'));
        assert.doesNotMatch(words, /\{\w+\}/, 'every value is filled');
        assert.notEqual(words, apiErrorText({ code: 'PANEL_UPDATE_UNAVAILABLE', message: '' }, say[locale]), 'not the signed-update trust sentence');
        assert.match(words, locale === 'en' ? /has not finished starting[\s\S]*ordering loop[\s\S]*administrator runs this on the server/ : /açılışını tamamlamadı[\s\S]*sıralama döngüsü[\s\S]*yöneticisi sunucuda şunu çalıştırır/);
    });
    test(`the check's refusal says the server is still starting (${locale})`, () => {
        const words = apiErrorText(starting, say[locale]);
        assert.match(words, locale === 'en' ? /has not finished starting[\s\S]*nothing was changed[\s\S]*Check for updates again/ : /açılışını tamamlamadı[\s\S]*hiçbir şey değişmedi[\s\S]*Güncellemeleri denetle/);
        assert.doesNotMatch(words, /systemctl start/, 'no command without a cycle in the journal');
    });
}
