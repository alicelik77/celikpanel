// 10 Dec 2026: the address block step's Problems now line (cmd/panel/side_doors.go
// addressBlockProblems): one known kind, worded by its reason in both languages, with
// who acts and how it resumes; no sentence asks anyone to restart a program.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteTasksProblemsScreens as en } from '../src/i18n/screens/siteTasksProblems/en.ts';
import { trSiteTasksProblemsScreens as tr } from '../src/i18n/screens/siteTasksProblems/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const reasons = ['owner_changed', 'failed', 'not_run', 'reload'];

test('the address block line is a known kind, worded by each reason the panel sends', () => {
    const screen = read('../src/components/ProblemsNow.tsx');
    assert.match(screen, /\| 'site_address_block';/);
    assert.match(screen, /'site_address_block',\n\];/);
    assert.match(screen, /\['owner_changed', 'failed', 'not_run', 'reload'\]\.includes\(problem\.reason/);
    const panel = read('../../cmd/panel/side_doors.go');
    for (const reason of reasons) {
        assert.ok(panel.includes(`"${reason}"`), `the panel does not send ${reason}`);
    }
    for (const [lang, words] of [['en', en], ['tr', tr]]) {
        for (const key of ['title', 'action', ...reasons.map((r) => `body_${r}`)]) {
            assert.ok(words[`pnow.site_address_block.${key}`], `${lang}: pnow.site_address_block.${key} is missing`);
        }
    }
});

test('the words say who acts and how it resumes, and never ask for a restart of a program', () => {
    assert.match(en['pnow.site_address_block.body_owner_changed'], /The server owner adds this line/);
    assert.match(tr['pnow.site_address_block.body_owner_changed'], /Sunucu sahibi bu satırı/);
    for (const reason of ['failed', 'not_run']) {
        assert.match(en[`pnow.site_address_block.body_${reason}`], /tries again at the panel’s next start/);
        assert.match(tr[`pnow.site_address_block.body_${reason}`], /bir sonraki başlangıcında yeniden dener/);
    }
    assert.match(en['pnow.site_address_block.body_reload'], /sudo systemctl daemon-reload, which restarts nothing/);
    assert.match(tr['pnow.site_address_block.body_reload'], /hiçbir programı yeniden başlatmaz/);
    for (const reason of reasons) {
        assert.doesNotMatch(en[`pnow.site_address_block.body_${reason}`], /restart (it|them|the program)|systemctl restart/i);
        assert.doesNotMatch(tr[`pnow.site_address_block.body_${reason}`], /yeniden başlatın|systemctl restart/i);
    }
});
