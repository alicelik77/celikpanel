// R7 second fix round (17 Dec 2026): the Problems now lines of the repair of the sites' own account
// files (cmd/panel/site_view_problems.go): the net's two critical lines and a unit whose repair keeps
// failing, worded by group in both languages, each with who acts, the next action and how it ends.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteStepScreens } from '../src/i18n/screens/siteStep/en.ts';
import { trSiteStepScreens } from '../src/i18n/screens/siteStep/tr.ts';
import { enWaitingWordsScreens } from '../src/i18n/screens/waitingWords/en.ts';
import { trWaitingWordsScreens } from '../src/i18n/screens/waitingWords/tr.ts';
import { enSiteTasksProblemsScreens } from '../src/i18n/screens/siteTasksProblems/en.ts';
import { trSiteTasksProblemsScreens } from '../src/i18n/screens/siteTasksProblems/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const groups = ['server_files_put_right', 'server_files_covered', 'repair_failed'];
// The six lines are placed in three existing parts by size only.
const only = (words) => Object.fromEntries(Object.entries(words).filter(([key]) => groups.some((group) => key.endsWith(`_${group}`))));
const en = only({ ...enSiteStepScreens, ...enWaitingWordsScreens, ...enSiteTasksProblemsScreens });
const tr = only({ ...trSiteStepScreens, ...trWaitingWordsScreens, ...trSiteTasksProblemsScreens });

test('each group the panel sends has its own title and body in both languages', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    const panel = read('../../cmd/panel/site_view_problems.go');
    for (const group of groups) {
        assert.ok(screen.includes(`'${group}'`), `the screen does not know ${group}`);
        assert.ok(panel.includes(`"${group}"`), `the panel sends no group ${group}`);
    }
    for (const [lang, words] of [['en', en], ['tr', tr]]) {
        assert.deepEqual(Object.keys(words).sort(), Object.keys(en).sort(), `${lang}: the keys differ`);
        for (const group of groups) {
            assert.ok(words[`pnow.site_view.title_${group}`], `${lang}: title_${group} is missing`);
            assert.ok(words[`pnow.site_view.body_${group}`].includes('{domain}'), `${lang}: body_${group} does not name what it is about`);
        }
    }
});

test('who acts, the next action, and what the sites read meanwhile', () => {
    assert.match(en['pnow.site_view.body_server_files_put_right'], /Who acts: the administrator\. Next: .*systemctl restart celikpanel-agent/);
    assert.match(tr['pnow.site_view.body_server_files_put_right'], /Kim işlem yapar: yönetici\. Sonraki adım: .*systemctl restart celikpanel-agent/);
    assert.match(en['pnow.site_view.body_server_files_put_right'], /read every account’s name .* until they are restarted/);
    assert.match(tr['pnow.site_view.body_server_files_put_right'], /yeniden başlatılana dek her hesabın adını okur/);
    assert.match(en['pnow.site_view.body_server_files_covered'], /Who acts: the server’s owner\. Next: restart the server \(sudo reboot\)/);
    assert.match(tr['pnow.site_view.body_server_files_covered'], /Kim işlem yapar: sunucu sahibi\. Sonraki adım: sunucuyu yeniden başlatın \(sudo reboot\)/);
    assert.match(en['pnow.site_view.body_repair_failed'], /Who acts: the administrator/);
    assert.match(tr['pnow.site_view.body_repair_failed'], /Kim işlem yapar: yönetici/);
    for (const words of [en, tr]) {
        for (const text of Object.values(words)) {
            assert.doesNotMatch(text, /server_files_|repair_failed|account_view_repair_failed|site_view/, 'a raw code is shown');
        }
    }
});
