// R4a third fix round (second lifecycle review, N-B1, 3 Dec 2026): the panel sent `reach_mail` to
// every reader of the site card, but the card showed it only in the administrator's part, and a
// customer whose site runs no program got no card at all - while contact forms are usually PHP
// sites, and Problems told the administrator "the site's card tells them".
//
// The real card (SiteLimitsCard) is rendered here as a customer of a site with programs, as a
// customer of a PHP-only site (the card the Overview mounts quietly there) and as the
// administrator, in both languages: each sees the block, in words with no table, path, unit or
// command; a PHP-only site without the block shows nothing to its customer.
//
// Posta engeli müşteriye de, programı olmayan (PHP) sitenin müşterisine de görünür.
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import TestRenderer, { act } from 'react-test-renderer';
import ts from 'typescript';
import { en } from '../src/i18n/en.ts';
import { tr } from '../src/i18n/tr.ts';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { decodeSiteLimits } from '../src/lib/siteLimits.ts';
import { enSiteLimitsLane } from '../src/i18n/siteLimitsLane/en.ts';
import { trSiteLimitsLane } from '../src/i18n/siteLimitsLane/tr.ts';

const require = createRequire(import.meta.url);
const moduleURL = source => 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
const fileURL = relativePath => new URL(relativePath, import.meta.url).href;
const from = (path, url) => [new RegExp(`from ['"]${path.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&')}['"]`, 'g'), `from '${url}'`];
const reactURL = pathToFileURL(require.resolve('react')).href;
const jsxRuntimeURL = pathToFileURL(require.resolve('react/jsx-runtime')).href;
let card = ts.transpileModule(readFileSync(new URL('../src/components/SiteLimitsCard.tsx', import.meta.url), 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020, jsx: ts.JsxEmit.ReactJSX },
}).outputText;
for (const [pattern, replacement] of [
    from('react/jsx-runtime', jsxRuntimeURL),
    from('react', reactURL),
    from('lucide-react', moduleURL('const icon = () => null; export const AlertTriangle = icon, ArrowRightLeft = icon, CheckCircle2 = icon, Gauge = icon, Undo2 = icon;')),
    from('../i18n', moduleURL('export function useI18n() { return globalThis.__i18n; }')),
    from('../i18n/siteLimitsLane', fileURL('../src/i18n/siteLimitsLane.ts')),
    from('../lib/dateFormat', fileURL('../src/lib/dateFormat.ts')),
    from('../lib/apiError', fileURL('../src/lib/apiError.ts')),
    from('../lib/confirmAction', moduleURL('export async function confirmAction() { return false; } export async function followOperation() { return false; }')),
    from('../lib/remote', moduleURL('export async function readRemote() { return { state: "unread" }; } export function useRemote() { return globalThis.__remote; }')),
    from('../lib/visibleReads', moduleURL('export function startVisibleReads() { return () => {}; }')),
    from('../lib/settingLimits', fileURL('../src/lib/settingLimits.ts')),
    from('../lib/siteLimits', fileURL('../src/lib/siteLimits.ts')),
    from('../lib/siteTasks', fileURL('../src/lib/siteTasks.ts')),
    from('./ui', moduleURL(`import React from '${reactURL}'; export const Button = ({ children }) => React.createElement('button', null, children); export const Checking = () => React.createElement('p', null, 'checking'), CouldNotCheck = () => React.createElement('p', null, 'could not check');`)),
]) card = card.replace(pattern, replacement);
const { SiteLimitsCard } = await import(moduleURL(card));

const fill = (text, vars) => String(text).replace(/\{(\w+)\}/g, (all, name) => vars && vars[name] !== undefined ? String(vars[name]) : all);
const words = { en: { ...en, ...enScreens, ...enSiteLimitsLane }, tr: { ...tr, ...trScreens, ...trSiteLimitsLane } };
const sayIn = (locale) => (key, vars) => fill(words[locale][key] ?? key, vars);

// What the panel's handler sends (cmd/panel/site_limits_view.go): every reader gets reach_mail; the
// administrator also gets admin and the tasks part.
const answer = ({ admin, reachMail }) => ({
    domain: 'shop.test', admin, known: true, applies: admin ? 'yes' : 'not_yet',
    limits: [{ key: 'site.memory_mb', value: 512, set_by: 'default' }, { key: 'site.tasks', value: 128, set_by: 'default' }, { key: 'site.cpu_percent', value: 100, set_by: 'default' }],
    events: [], ...(admin ? { tasks: { moved: true } } : {}), ...(reachMail ? { reach_mail: true } : {}),
});

function textOf(node) {
    if (node === null || node === undefined) return '';
    if (typeof node === 'string') return node;
    if (Array.isArray(node)) return node.map(textOf).join(' ');
    return textOf(node.children);
}

async function render(locale, remote, props) {
    globalThis.__i18n = { t: sayIn(locale), locale };
    globalThis.__remote = { remote, retry: async () => {}, reading: false };
    let renderer;
    await act(async () => { renderer = TestRenderer.create(React.createElement(SiteLimitsCard, { domainId: 7, ...props })); });
    const tree = renderer.toJSON();
    const blocks = renderer.root.findAll((n) => n.props?.['data-site-limits-reach-mail'] !== undefined && typeof n.type === 'string');
    const adminPart = renderer.root.findAll((n) => n.props?.['data-site-limits-admin'] !== undefined && typeof n.type === 'string');
    const result = { tree, text: textOf(tree), blocks: blocks.length, insideAdmin: adminPart.some((p) => p.findAll((n) => n.props?.['data-site-limits-reach-mail'] !== undefined).length > 0) };
    await act(async () => renderer.unmount());
    return result;
}
const known = (body) => ({ state: 'known', value: decodeSiteLimits(body) });

for (const locale of ['en', 'tr']) {
    const say = sayIn(locale);
    test(`a customer refused on port 25 sees the block on the card (${locale})`, async () => {
        const seen = await render(locale, known(answer({ admin: false, reachMail: true })), { runsPrograms: true });
        assert.equal(seen.blocks, 1);
        assert.ok(seen.text.includes(say('slim.reachMail.title')) && seen.text.includes(say('slim.reachMail.body')), seen.text);
    });
    test(`a customer of a PHP-only site refused on port 25 sees the block, and only it (${locale})`, async () => {
        const seen = await render(locale, known(answer({ admin: false, reachMail: true })), { runsPrograms: false, quiet: true });
        assert.equal(seen.blocks, 1);
        assert.ok(seen.text.includes(say('slim.reachMail.title')) && seen.text.includes(say('slim.reachMail.body')), seen.text);
        assert.ok(!seen.text.includes(say('slim.title')), 'no limits of programs the site does not run');
    });
    test(`a customer of a PHP-only site without the block sees nothing, also while it is read (${locale})`, async () => {
        assert.equal((await render(locale, known(answer({ admin: false, reachMail: false })), { runsPrograms: false, quiet: true })).tree, null);
        assert.equal((await render(locale, { state: 'loading' }, { runsPrograms: false, quiet: true })).tree, null);
        assert.equal((await render(locale, { state: 'unknown' }, { runsPrograms: false, quiet: true })).tree, null);
    });
    test(`the administrator sees the block outside the administrator's part (${locale})`, async () => {
        for (const runsPrograms of [true, false]) {
            const seen = await render(locale, known(answer({ admin: true, reachMail: true })), { runsPrograms });
            assert.equal(seen.blocks, 1, String(runsPrograms));
            assert.equal(seen.insideAdmin, false);
            assert.ok(seen.text.includes(say('slim.reachMail.body')));
        }
    });
    test(`the block's words name no table, path, unit or command (${locale})`, () => {
        for (const key of ['slim.reachMail.title', 'slim.reachMail.body']) {
            assert.doesNotMatch(say(key), /\/|nft|sudo|systemctl|celikpanel_reach|reach table|erişim tablosu|journal|günlü/i, key);
        }
    });
}

test('the Overview mounts the card for a customer of a site without programs, quietly', () => {
    const overview = readFileSync(new URL('../src/components/domain/sections/OverviewSection.tsx', import.meta.url), 'utf8');
    assert.match(overview, /const quietLimits = !runsPrograms && role !== 'admin';/);
    assert.match(overview, /<SiteLimitsCard domainId=\{domain\.id\} runsPrograms=\{runsPrograms\} quiet=\{quietLimits\} \/>/);
    assert.doesNotMatch(overview, /showLimits &&/);
    // The panel sends the block before anything the server may fail to answer.
    const file = readFileSync(new URL('../../cmd/panel/site_limits_view.go', import.meta.url), 'utf8');
    const view = file.slice(file.indexOf('func (p *Panel) handleDomainSiteLimits('));
    assert.ok(view.includes('view.ReachMail = siteReachMailRefused(site.Domain)'));
    assert.ok(view.indexOf('view.ReachMail = siteReachMailRefused(site.Domain)') < view.indexOf('resp, err := readSiteSlicesCall('));
});
