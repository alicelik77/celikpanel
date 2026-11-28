// alpha.150 fourth fix round (review finding 6): with the panel and its agent on different builds
// the start of an update is itself refused (requireSystemUpdateAgent), so no sentence tells the
// administrator to run the panel's update again. What brings the pair back is the update's own
// finish, or its release recovery (celikpanel-release-recovery.service, which verifies both
// units): the words say that it ends by itself when the update finishes and, if it stays, which
// journal to read. The rebuild of a task file is refused with the code "build" like the move and
// the undo (cmd/agent site_tasks_build_refusal_test.go) and words it.
//
// Ajan ile panel farklı derlemedeyken "güncellemeyi yeniden çalıştırın" denmez.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enSiteLimitsLane } from '../src/i18n/siteLimitsLane/en.ts';
import { trSiteLimitsLane } from '../src/i18n/siteLimitsLane/tr.ts';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const words = { en: { ...enScreens, ...enSiteLimitsLane }, tr: { ...trScreens, ...trSiteLimitsLane } };
const keys = ['slim.why.build', 'slim.auto.wait.build', 'slim.auto.why.build', 'slim.tasksOnly.build', 'stasks.rebuild.build'];

test('the build words name what is true and the recovery journal, never the update again', () => {
    for (const key of keys) {
        const en = words.en[key];
        const tr = words.tr[key];
        assert.equal(typeof en, 'string', key);
        assert.equal(typeof tr, 'string', key);
        assert.doesNotMatch(en, /update again|both match|being installed/i, key);
        assert.doesNotMatch(tr, /güncellemesini yeniden çalıştır|eşleşsin/i, key);
        assert.match(en, /ends by itself when the (panel’s )?update finishes/, key);
        assert.match(tr, /güncellemes?i? bitince kendiliğinden geçer/, key);
        for (const text of [en, tr]) assert.match(text, /sudo journalctl -u celikpanel-release-recovery\.service --no-pager -n 50/, key);
    }
});

test('the rebuild of a task file words its build refusal', () => {
    const screen = readFileSync(new URL('../src/components/DomainCronManager.tsx', import.meta.url), 'utf8');
    assert.match(screen, /answer\.refusal === 'build'\) return \{ state: 'blocked', reason: t\('stasks\.rebuild\.build'\) \}/);
});
