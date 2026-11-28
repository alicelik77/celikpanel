// alpha.150 fourth fix round (lab agent 3, D9, 28 Nov 2026): with a kept record of a tasks move
// (crontab emptied, timers off) the card's top part said truthfully that the site's scheduled tasks
// do not run, while its Scheduled tasks part said at the same time "The site's scheduled tasks run
// inside these limits." and "A move of the site's tasks was interrupted; at the agent's start it
// ended as “unknown”".
//
// The real card (SiteLimitsCard) is rendered with exactly the JSON the panel's real handler sent for
// that state (fixtures/real-path/panel-site-limits-kept-tasks.json, kept by cmd/panel
// real_path_kept_tasks_card_test.go), in both languages. The Agent's answers behind that JSON are
// built by hand at the agent seam there, shaped after the lab's state.
//
// Tutulan görev kaydında kart kendisiyle çelişmez.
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
    from('./ui', moduleURL(`import React from '${reactURL}'; export const Button = ({ children }) => React.createElement('button', null, children); export const Checking = () => null, CouldNotCheck = () => null;`)),
]) card = card.replace(pattern, replacement);
const { SiteLimitsCard } = await import(moduleURL(card));

const fill = (text, vars) => String(text).replace(/\{(\w+)\}/g, (all, name) => vars && vars[name] !== undefined ? String(vars[name]) : all);
const words = { en: { ...en, ...enScreens, ...enSiteLimitsLane }, tr: { ...tr, ...trScreens, ...trSiteLimitsLane } };
const sayIn = (locale) => (key, vars) => fill(words[locale][key] ?? key, vars);
const pages = JSON.parse(readFileSync(new URL('./fixtures/real-path/panel-site-limits-kept-tasks.json', import.meta.url), 'utf8'));

function textOf(node) {
    if (node === null || node === undefined) return '';
    if (typeof node === 'string') return node;
    if (Array.isArray(node)) return node.map(textOf).join(' ');
    return textOf(node.children);
}

async function render(locale, body) {
    globalThis.__i18n = { t: sayIn(locale), locale };
    globalThis.__remote = { remote: { state: 'known', value: decodeSiteLimits(body) }, retry: async () => {}, reading: false };
    let renderer;
    await act(async () => { renderer = TestRenderer.create(React.createElement(SiteLimitsCard, { domainId: 9902 })); });
    const text = textOf(renderer.toJSON());
    const part = renderer.root.findAll((n) => n.props?.['data-site-limits-tasks'] !== undefined)[0];
    const tasksText = part ? textOfInstance(part) : '';
    await act(async () => renderer.unmount());
    return { text, tasksText };
}
function textOfInstance(instance) {
    return instance.children.map((c) => (typeof c === 'string' ? c : textOfInstance(c))).join(' ');
}

for (const locale of ['en', 'tr']) {
    test(`a kept tasks record's card does not contradict itself (${locale})`, async () => {
        const body = pages.kept_tasks_none;
        assert.equal(body.move_interrupted.kept, true);
        assert.equal(body.move_interrupted.tasks_running, 'none');
        assert.equal(body.tasks.moved, true, 'the Agent still lists the site as moved');
        const say = sayIn(locale);
        const { text, tasksText } = await render(locale, body);
        // The top part says how the tasks run now (they do not).
        assert.ok(text.includes(say('slim.tasks.running.none')), 'the kept part says the tasks do not run');
        // The Scheduled tasks part: never "run inside these limits", the interrupted move in words.
        assert.ok(!tasksText.includes(say('slim.tasks.moved')), tasksText);
        assert.ok(!text.includes(say('slim.tasks.moved')), 'nowhere on the card');
        assert.match(tasksText, locale === 'en' ? /was interrupted[\s\S]*Its record is kept and the tasks do not run now[\s\S]*Try again above/ : /yarıda kesildi[\s\S]*Kaydı tutuluyor ve görevler şu an çalışmıyor[\s\S]*Tekrar dene/);
        assert.doesNotMatch(tasksText, /unknown/, 'no raw code');
        assert.doesNotMatch(text, /“unknown”/, 'no raw code anywhere on the card');
    });
}

test('the words of a kept tasks record exist in both languages and name no raw code', () => {
    for (const key of ['slim.tasks.recoveryKept', 'slim.tasks.recoveryKeptOther']) {
        for (const locale of ['en', 'tr']) {
            const w = sayIn(locale)(key, { time: 'T' });
            assert.notEqual(w, key);
            assert.doesNotMatch(w, /\{outcome\}|unknown/);
            assert.match(w, /\(T\)/);
        }
    }
});
