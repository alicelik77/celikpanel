// alpha.150 fourth fix round (28 Nov 2026): the words of the update start's answers.
//
// Finding 3: PANEL_UPDATE_START_REFUSED is also the answer a second browser gets while another
// browser's update runs (the agent's "another system update request is active" carries no typed
// reason), so its words say to wait for a running update before checking and starting again.
//
// Güncelleme başlatmanın yanıtlarının sözleri.
import assert from 'node:assert/strict';
import test from 'node:test';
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
