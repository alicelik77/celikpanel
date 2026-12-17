// Beta bag (alpha.171 pre-candidate): with the release server unreachable the Updates card said
// "Signed-update trust is unavailable". The check now says the true cause the agent named, in
// both languages: what happened, that nothing was changed, what to check, and that the check runs
// again by itself or with the button (cmd/panel writePanelUpdateReleaseUnreachable). The trust
// sentence stays for the trust cause only.
// Sürüm sunucusuna ulaşılamayınca güven cümlesi değil, gerçek neden söylenir.
import assert from 'node:assert/strict';
import test from 'node:test';
import { en } from '../src/i18n/en.ts';
import { tr } from '../src/i18n/tr.ts';
import { apiErrorText } from '../src/lib/apiError.ts';
import { discoveryReasons } from '../src/lib/panelUpdateDiscovery.ts';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const sayFrom = (catalogue) => (key, vars) => String(catalogue[key] ?? key).replace(/\{(\w+)\}/g, (all, name) => vars && vars[name] !== undefined ? String(vars[name]) : all);
const say = { en: sayFrom({ ...en, ...enScreens }), tr: sayFrom({ ...tr, ...trScreens }) };
const server = 'this server could not get an answer from the release server (celikpanel.net) …';
// The agent's closed causes the panel turns into this answer (system_update_discovery.go).
const causes = ['name_not_resolved', 'unreachable', 'tls_failed', 'server_error'];

for (const locale of ['en', 'tr']) {
    const trust = apiErrorText({ code: 'PANEL_UPDATE_UNAVAILABLE', message: '' }, say[locale]);
    const nothingChanged = locale === 'en' ? /[Nn]othing was changed/ : /[Hh]içbir şey değişmedi/;
    const resumes = locale === 'en' ? /the check runs again by itself, or press Check for updates/ : /denetim kendiliğinden yeniden çalışır ya da (düzelince |daha sonra )?Güncellemeleri denetle’ye basın/;
    test(`each cause has its own true sentence, never the trust sentence (${locale})`, () => {
        const seen = new Set();
        for (const reason of [...causes, '']) {
            const words = apiErrorText({ code: 'PANEL_UPDATE_RELEASE_UNREACHABLE', reason, message: server }, say[locale]);
            assert.notEqual(words, server, `a catalogue sentence for "${reason}"`);
            assert.notEqual(words, trust, `not the signed-update trust sentence for "${reason}"`);
            assert.doesNotMatch(words, locale === 'en' ? /Signed-update trust is unavailable/ : /imzalı güncelleme güveni kullanılamıyor/);
            assert.match(words, /celikpanel\.net/);
            assert.match(words, nothingChanged, words);
            assert.match(words, resumes, words);
            seen.add(words);
        }
        assert.equal(seen.size, causes.length + 1, 'one sentence per cause');
        const say1 = (reason) => apiErrorText({ code: 'PANEL_UPDATE_RELEASE_UNREACHABLE', reason, message: server }, say[locale]);
        assert.match(say1('name_not_resolved'), locale === 'en' ? /could not look up the name[\s\S]*name resolution \(DNS\)/ : /adını[\s\S]*çözümleyemedi[\s\S]*ad çözümlemesini \(DNS\)/);
        assert.match(say1('unreachable'), locale === 'en' ? /could not reach[\s\S]*network connection/ : /ulaşamadı[\s\S]*ağ bağlantısını/);
        assert.match(say1('tls_failed'), locale === 'en' ? /secure connection[\s\S]*date and time/ : /güvenli bağlantı[\s\S]*tarih ve saatinin/);
        assert.match(say1('server_error'), locale === 'en' ? /answered with an error[\s\S]*nothing needs to be done on this server/ : /hatayla[\s\S]*bir şey yapmanız gerekmiyor/);
    });
    test(`the stored reasons of the automatic check have words too (${locale})`, () => {
        for (const reason of ['release_name_unresolved', 'release_unreachable', 'release_tls_failed', 'release_server_error']) {
            assert.ok(discoveryReasons.includes(reason), `${reason} is a known stored reason`);
            const key = `panelUpdate.discoveryReason.${reason}`;
            assert.notEqual(say[locale](key), key, `${key} has words`);
            assert.match(say[locale](key), /celikpanel\.net/);
        }
    });
}
