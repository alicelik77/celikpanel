// alpha.150 fourth fix round (28 Nov 2026): the words of the update start's answers.
//
// Finding 3: PANEL_UPDATE_START_REFUSED is also the answer a second browser gets while another
// browser's update runs (the agent's "another system update request is active" carries no typed
// reason), so its words say to wait for a running update before checking and starting again.
//
// Güncelleme başlatmanın yanıtlarının sözleri.
import assert from 'node:assert/strict';
import test from 'node:test';
import { readFileSync } from 'node:fs';
import { en } from '../src/i18n/en.ts';
import { tr } from '../src/i18n/tr.ts';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const catalogues = { en: { ...en, ...enScreens }, tr: { ...tr, ...trScreens } };

test('a refused start tells to wait for an update that runs before starting again (finding 3)', () => {
    const say = catalogues.en['err.PANEL_UPDATE_START_REFUSED'];
    assert.match(say, /nothing was started[\s\S]*If another update is running[\s\S]*wait until it has finished[\s\S]*Then check for updates again and start the update/);
    assert.match(say, /sudo journalctl -u celikpanel-panel/);
    const tr_ = catalogues.tr['err.PANEL_UPDATE_START_REFUSED'];
    assert.match(tr_, /hiçbir şey başlatılmadı[\s\S]*Başka bir güncelleme sürüyorsa[\s\S]*bitmesini bekleyin[\s\S]*Sonra güncellemeleri yeniden denetleyin/);
    assert.match(tr_, /sudo journalctl -u celikpanel-panel/);
});

// Finding 4: no answer of the start is shown as the server's English in a Turkish page. The list
// is what the panel's handler can answer (cmd/panel real_path_update_start_answers_test.go reads it
// from the handler's source); each code has a sentence in both languages, and the Turkish one is
// not the English one.
const kept = JSON.parse(readFileSync(new URL('./fixtures/real-path/panel-update-start-codes.json', import.meta.url), 'utf8'));
test('every code the update start can answer has its own words in both languages (finding 4)', () => {
    assert.ok(kept.codes.includes('PANEL_UPDATE_STATUS_UNAVAILABLE') && kept.codes.includes('PANEL_UPDATE_INVALID_REQUEST'));
    assert.ok(kept.codes.length >= 16, kept.codes.join(', '));
    for (const code of kept.codes) {
        const keys = [`err.${code}`, ...(kept.refined[code] ?? []).map((reason) => `err.${code}.${reason}`)];
        for (const key of keys) {
            for (const locale of ['en', 'tr']) {
                const words = catalogues[locale][key];
                assert.equal(typeof words, 'string', `${key} has no ${locale} sentence`);
                assert.ok(words.length > 20, `${key} (${locale}) is a sentence`);
            }
            assert.notEqual(catalogues.tr[key], catalogues.en[key], `${key}: the Turkish words are not the English ones`);
        }
    }
});

test('the refusals that started nothing name the next action (finding 4)', () => {
    for (const code of ['PANEL_UPDATE_INVALID_CONFIRMATION', 'PANEL_UPDATE_REQUEST_CONFLICT']) {
        assert.match(catalogues.en[`err.${code}`], /nothing (new )?was started[\s\S]*Check for updates again, then start the update/, code);
        assert.match(catalogues.tr[`err.${code}`], /hiçbir şey başlatılmadı[\s\S]*Güncellemeleri yeniden denetleyin, sonra güncellemeyi başlatın/, code);
    }
    assert.match(catalogues.en['err.PANEL_UPDATE_INVALID_REQUEST'], /nothing was started[\s\S]*check for updates again, then start the update/);
    assert.match(catalogues.tr['err.PANEL_UPDATE_INVALID_REQUEST'], /hiçbir şey başlatılmadı[\s\S]*güncellemeleri yeniden denetleyin, sonra güncellemeyi başlatın/);
});
