// R4b (16 Dec 2026): the site view step's Problems now line (cmd/panel/site_view_problems.go
// siteViewProblems): one known kind, site_view, worded by its group in both languages, each with
// who acts and how it resumes; a program restarted with the new protection that does not run is
// its own title; no line names a domain of its own (the units are the subject).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteViewScreens as en } from '../src/i18n/screens/siteView/en.ts';
import { trSiteViewScreens as tr } from '../src/i18n/screens/siteView/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const groups = ['start_failed', 'waits', 'failed', 'owner', 'older', 'unknown'];

test('the site view line is a known kind, worded by each group the panel sends', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    assert.match(screen, /\| 'site_view';/);
    assert.match(screen, /'site_view',\n\];/);
    assert.match(screen, /problem\.kind === 'site_view' && problem\.reason === 'start_failed'\) return 'pnow\.site_view\.title_start_failed'/);
    const panel = read('../../cmd/panel/site_view_problems.go');
    for (const group of groups) {
        assert.ok(screen.includes(`'${group}'`), `the screen does not know ${group}`);
        assert.ok(panel.includes(`"${group}"`), `the panel sends no group ${group}`);
    }
    for (const [lang, words] of [['en', en], ['tr', tr]]) {
        assert.deepEqual(Object.keys(words).sort(), Object.keys(en).sort(), `${lang}: the keys differ`);
        for (const key of ['title', 'title_start_failed', 'action', ...groups.map((g) => `body_${g}`)]) {
            assert.ok(words[`pnow.site_view.${key}`], `${lang}: pnow.site_view.${key} is missing`);
        }
        for (const group of groups) {
            assert.ok(words[`pnow.site_view.body_${group}`].includes('{domain}'), `${lang}: body_${group} does not name the units`);
        }
    }
});

test('each group says who acts and how it resumes; a program that does not run is the administrator’s', () => {
    assert.match(en['pnow.site_view.body_waits'], /Nobody needs to act/);
    assert.match(tr['pnow.site_view.body_waits'], /Kimsenin bir şey yapması gerekmiyor/);
    for (const group of ['start_failed', 'failed']) {
        assert.match(en[`pnow.site_view.body_${group}`], /Who acts: the administrator/);
        assert.match(tr[`pnow.site_view.body_${group}`], /Kim işlem yapar: yönetici/);
    }
    assert.match(en['pnow.site_view.body_owner'], /Who acts: the server owner/);
    assert.match(tr['pnow.site_view.body_owner'], /Kim işlem yapar: sunucu sahibi/);
    for (const group of ['start_failed', 'waits', 'failed', 'unknown']) {
        assert.match(en[`pnow.site_view.body_${group}`], /next check,? within about an hour/);
        assert.match(tr[`pnow.site_view.body_${group}`], /denetim(in)?de, en geç yaklaşık bir saat içinde/);
    }
    for (const words of [en, tr]) {
        for (const text of Object.values(words)) {
            assert.doesNotMatch(text, /start_failed|account_view_failed|owner_changed|site_view/, 'a raw code is shown');
        }
    }
});

test('the tasks page says, after what differs from cron, that a task sees no other customer and where it holds no port', () => {
    const page = read('../src/components/DomainCronManager.tsx');
    assert.match(page, /\{t\('stasks\.differences'\)\} \{t\('stasks\.view'\)\}/);
    assert.match(en['stasks.view'], /sees no other customer/);
    assert.match(en['stasks.view'], /where the server’s systemd can enforce it, it cannot listen on any port/);
    assert.match(tr['stasks.view'], /başka hiçbir müşterisini görmez/);
    assert.match(tr['stasks.view'], /uygulayabiliyorsa hiçbir portta dinleyemez/);
});
