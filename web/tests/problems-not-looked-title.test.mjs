// Lab of 17 Dec 2026: right after the update from alpha.170, Problems now said "Some site
// programs lack the block of cloud metadata addresses" while every line's body said CelikPanel
// had not looked at them yet (the panel's update was running). A line whose reason is that
// CelikPanel did not look carries a title that says so; only a verified lack keeps "lack".
// The site view's "waits" group had the same fault ("do not yet hide") and is put right too.
//
// Mutations this test catches: dropping a reason from the not-looked list in problemTitleKey
// (that reason's title goes back to "lack"); putting the not-looked branch first for every
// reason (a verified failure loses "lack"); moving it after the "off" branch for the run-level
// reasons (an off server's line would no longer say "not checked"); dropping the site view
// "waits" branch; deleting a key from one language.
import assert from 'node:assert/strict';
import test from 'node:test';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enAddressBlockScreens as abEn } from '../src/i18n/screens/addressBlock/en.ts';
import { trAddressBlockScreens as abTr } from '../src/i18n/screens/addressBlock/tr.ts';
import { enSiteViewScreens as svEn } from '../src/i18n/screens/siteView/en.ts';
import { trSiteViewScreens as svTr } from '../src/i18n/screens/siteView/tr.ts';

// Problems now's helpers, with the pieces drawn beside the list stubbed (as reach-fix9).
const problemsStub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, Bell = () => null, CheckCircle2 = () => null, XCircle = () => null, Loader2 = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: 'en' });
  export const Link = ({ to, children, ...rest }) => React.createElement('a', { href: to, ...rest }, children);
  export const componentName = ({ id, name }) => name || id;
  export const ServiceActionNotice = () => null, isServiceActionOutcome = () => false, showToast = () => {};
  export const useNavigate = () => () => true, X = () => null, Info = () => null, RotateCw = () => null;
`);
const { problemBodyKey, problemTitleKey } = await import(sharedLayer(problemsStub).compile('components/ProblemsNow.tsx'));

const notLooked = ['busy', 'in_move', 'move_running', 'update_running', 'update_unknown', 'not_read_now',
    'folder_unreadable', 'journal_unreadable'];
const verifiedLack = ['write_failed', 'read_failed', 'unexpected_form', 'owner_changed', 'older', 'no_header'];

test('an address block line CelikPanel did not look at says so in its title', () => {
    for (const reason of notLooked) {
        assert.equal(problemTitleKey({ kind: 'site_address_block', reason }),
            'pnow.site_address_block.title_not_checked', reason);
    }
    // The run-level reasons also on a server where the block is off.
    for (const reason of ['folder_unreadable', 'journal_unreadable']) {
        assert.equal(problemTitleKey({ kind: 'site_address_block', name: 'off', reason }),
            'pnow.site_address_block.title_not_checked', `off ${reason}`);
    }
});

test('a verified lack and the off server keep their own titles', () => {
    for (const reason of verifiedLack) {
        assert.equal(problemTitleKey({ kind: 'site_address_block', reason }), 'pnow.site_address_block.title', reason);
    }
    assert.equal(problemTitleKey({ kind: 'site_address_block', name: 'off', reason: 'off_waits' }),
        'pnow.site_address_block.title_off');
    assert.equal(problemTitleKey({ kind: 'site_address_block', name: 'off', reason: 'still_carries' }),
        'pnow.site_address_block.title_off');
    // An alert carries no reason: its title stays the kind's own.
    assert.equal(problemTitleKey({ kind: 'site_address_block' }), 'pnow.site_address_block.title');
});

test('the site view group whose units were not looked at says so in its title', () => {
    assert.equal(problemTitleKey({ kind: 'site_view', reason: 'waits' }), 'pnow.site_view.title_waits');
    assert.equal(problemTitleKey({ kind: 'site_view', reason: 'start_failed' }), 'pnow.site_view.title_start_failed');
    assert.equal(problemTitleKey({ kind: 'site_view', reason: 'missing' }), 'pnow.site_view.title');
});

test('the not-looked titles exist in both languages and claim no lack', () => {
    for (const [lang, ab, sv] of [['en', abEn, svEn], ['tr', abTr, svTr]]) {
        const block = ab['pnow.site_address_block.title_not_checked'];
        const view = sv['pnow.site_view.title_waits'];
        assert.ok(block, `${lang}: pnow.site_address_block.title_not_checked is missing`);
        assert.ok(view, `${lang}: pnow.site_view.title_waits is missing`);
        assert.notEqual(block, ab['pnow.site_address_block.title']);
        assert.notEqual(view, sv['pnow.site_view.title']);
    }
    assert.match(abEn['pnow.site_address_block.title_not_checked'], /has not checked/);
    assert.doesNotMatch(abEn['pnow.site_address_block.title_not_checked'], /lack/);
    assert.match(svEn['pnow.site_view.title_waits'], /has not checked/);
    assert.match(abTr['pnow.site_address_block.title_not_checked'], /henüz denetlemedi/);
    assert.match(svTr['pnow.site_view.title_waits'], /henüz denetlemedi/);
});

// Real-system check of 27 Dec 2026: right after an update the line ended "did not change them now: ."
// A reason of the whole check (the panel's update, a move, a folder that could not be read) names no
// unit, so its sentence must not end in a colon with nothing behind it.
test('a line without a name has a sentence of its own, without a colon before nothing', () => {
    const bodies = [
        ['site_address_block', 'busy'], ['site_address_block', 'a_newer_code'],
        ['site_view', 'waits'], ['site_view', 'failed'], ['site_view', 'unknown'], ['site_view', 'a_newer_code'],
    ];
    for (const [kind, reason] of bodies) {
        const without = problemBodyKey({ kind, reason });
        const named = problemBodyKey({ kind, reason, subject: 'celikpanel-node-1.service' });
        for (const [lang, words] of [['en', { ...abEn, ...svEn }], ['tr', { ...abTr, ...svTr }]]) {
            assert.ok(words[without], `${lang}: ${without} is missing`);
            assert.doesNotMatch(words[without], /\{domain\}|:\s*\./, `${lang}: ${without}`);
            assert.match(words[named], /\{domain\}/, `${lang}: ${named} no longer names the units`);
        }
    }
});
