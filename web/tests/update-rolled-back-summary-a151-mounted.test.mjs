// alpha.151 (alpha.150 lab D13, evidence a4-s22-A.txt): the update to
// v0.1.0-alpha.174 was started from this browser, its updater was killed and
// the server's recovery returned the server to the release it ran before
// (rollback_verified). The Panel's real status handler answered with a
// summary longer than 240 characters that carries the product's own paths;
// the page refused the WHOLE answer and said "the state could not be read ...
// do not start another update" for ever, also after a reload, with no Update
// button.
//
// The real update provider is mounted (in-memory stand-ins for storage, locks
// and router only) from the browser's stored record of that request (the
// already stuck browser after a reload), and the status and recovery reads
// are answered with exactly the JSON the Panel's real handlers wrote for the
// lab's case (web/tests/fixtures/real-path/panel-update-rolled-back-a150-lab.json,
// kept by cmd/panel/real_path_update_rolled_back_test.go). At its next read it
// ends by itself on the true state: the update did not complete, the server
// returned by itself, nothing has to be done, the update can be started
// again; the server's raw text with paths is never drawn.
//
// Takılı tarayıcı bir sonraki okumada gerçek duruma kendiliğinden geçer:
// güncelleme tamamlanmadı, sunucu kendiliğinden önceki sürüme döndü.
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

const require = createRequire(import.meta.url);
const moduleURL = source => 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
function compileURL(relativePath, replacements = []) {
    let compiled = ts.transpileModule(readFileSync(new URL(relativePath, import.meta.url), 'utf8'), {
        compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020, jsx: ts.JsxEmit.ReactJSX },
    }).outputText;
    for (const [pattern, replacement] of replacements) compiled = compiled.replace(pattern, replacement);
    return moduleURL(compiled);
}
const from = (path, url) => [new RegExp(`from ['"]${path.replace(/[.*+?^${}()|[\]\\/]/g, '\\$&')}['"]`, 'g'), `from '${url}'`];
const reactURL = pathToFileURL(require.resolve('react')).href;
const jsxRuntimeURL = pathToFileURL(require.resolve('react/jsx-runtime')).href;

class MemoryStorage {
    constructor() { this.map = new Map(); }
    get length() { return this.map.size; }
    key(index) { return [...this.map.keys()][index] ?? null; }
    getItem(key) { return this.map.has(key) ? this.map.get(key) : null; }
    setItem(key, value) { this.map.set(key, String(value)); }
    removeItem(key) { this.map.delete(key); }
    clear() { this.map.clear(); }
}
const noopEvents = { addEventListener() {}, removeEventListener() {} };
globalThis.localStorage = new MemoryStorage();
globalThis.sessionStorage = new MemoryStorage();
globalThis.indexedDB = {};
globalThis.HTMLElement = class {};
globalThis.document = Object.assign(new EventTarget(), { visibilityState: 'visible', activeElement: null, body: { style: { overflow: '' } }, documentElement: null, getElementById: () => null, querySelector: () => null });
globalThis.window = Object.assign(globalThis.window ?? {}, noopEvents, {
    setTimeout: (...args) => setTimeout(...args),
    clearTimeout: id => clearTimeout(id),
    setInterval: (...args) => setInterval(...args),
    clearInterval: id => clearInterval(id),
    location: { href: 'https://panel.example:1923/settings?section=updates', replace() {} },
});

// The IndexedDB stand-in keeps what the real store keeps (fix round, review
// finding 9): the persisted value {canonical_version, revision, writer_id,
// encoded_record} with the record encoded by the page's own codec, decoded by
// it at every transaction; without it, the record is bootstrapped from
// localStorage (the legacy key), and every committed snapshot is mirrored
// there, as transactCanonicalRecord in src/lib/systemUpdateLease.ts does.
const canonical = { persisted: null, snapshot: null };
globalThis.__canonical = canonical;
const leaseURL = moduleURL(`export * from '${compileURL('../src/lib/systemUpdateLease.ts')}';
export function transactCanonicalRecord(options, mutate) {
    const store = globalThis.__canonical;
    let current;
    let bootstrapped = false;
    if (store.persisted) {
        const encoded = store.persisted.encoded_record;
        const record = encoded === null ? null : options.codec.decode(encoded);
        if (encoded !== null && !record) return Promise.resolve({ kind: 'failed' });
        current = { canonical_version: 1, revision: store.persisted.revision, writer_id: store.persisted.writer_id, record };
    } else {
        if (!options.allowLegacyBootstrap) return Promise.resolve({ kind: 'failed' });
        const raw = options.legacyStorage && options.legacyKey ? options.legacyStorage.getItem(options.legacyKey) : null;
        current = { canonical_version: 1, revision: 0, writer_id: options.ownerID, record: raw === null ? null : (options.codec.decode(raw) || null) };
        bootstrapped = true;
    }
    const decision = mutate(current.record, current);
    if (!decision) return Promise.resolve({ kind: 'failed' });
    let snapshot = current;
    if (decision.kind === 'write' || bootstrapped) {
        snapshot = { canonical_version: 1, revision: current.revision + 1, writer_id: options.ownerID, record: decision.kind === 'write' ? decision.record : current.record };
        store.persisted = { canonical_version: 1, revision: snapshot.revision, writer_id: snapshot.writer_id, encoded_record: snapshot.record === null ? null : options.codec.encode(snapshot.record) };
    }
    if (options.mirrorStorage && options.mirrorKey) {
        if (snapshot.record) options.mirrorStorage.setItem(options.mirrorKey, options.codec.encode(snapshot.record));
        else options.mirrorStorage.removeItem(options.mirrorKey);
    }
    store.snapshot = snapshot;
    return Promise.resolve({ kind: 'committed', snapshot, result: decision.result });
}`);
const authURL = compileURL('../src/lib/systemUpdateAuthSignal.ts');
const trackingURL = compileURL('../src/lib/systemUpdateTracking.ts');
const recoveryURL = compileURL('../src/lib/recoveryObservation.ts');
const failureURL = compileURL('../src/lib/systemUpdateFailure.ts');
const watchdogURL = compileURL('../src/lib/systemUpdateWatchdog.ts');
// The real refusal words (apiErrorText), as the page says them.
const apiErrorURL = compileURL('../src/lib/apiError.ts');
const outcomeURL = compileURL('../src/lib/systemUpdateOutcome.ts', [from('./recoveryObservation', recoveryURL), from('./systemUpdateFailure', failureURL)]);
const iconsURL = moduleURL(`import React from '${reactURL}';
const icon = name => props => React.createElement('i', { ...props, 'data-icon': name });
export const AlertTriangle = icon('AlertTriangle'), CheckCircle2 = icon('CheckCircle2'), DownloadCloud = icon('DownloadCloud'),
    Info = icon('Info'), Loader2 = icon('Loader2'), RefreshCw = icon('RefreshCw'), WifiOff = icon('WifiOff'), XCircle = icon('XCircle');`);
const catalogues = { en: { ...en, ...enScreens }, tr: { ...tr, ...trScreens } };
globalThis.__refusalStrings = catalogues.en;
const i18nURL = moduleURL(`const fill = (text, vars) => String(text).replace(/\\{(\\w+)\\}/g, (all, name) => vars && vars[name] !== undefined ? String(vars[name]) : all);
const t = (key, vars) => fill(globalThis.__refusalStrings[key] ?? key, vars);
const value = { t, locale: 'en', screensReady: true, screensFailed: false };
export function useI18n() { return value; }`);
const operationReplacements = (extra = []) => [
    ...extra,
    from('react/jsx-runtime', jsxRuntimeURL),
    from('react', reactURL),
    from('react-dom', moduleURL('export function flushSync(fn) { return fn(); }')),
    from('lucide-react', iconsURL),
    from('./ui', moduleURL(`import React from '${reactURL}'; export function Button({ children, ...props }) { return React.createElement('button', props, children); }`)),
    from('../i18n', i18nURL),
    from('../router', moduleURL('export function replaceCurrentRouterURL() { return true; } export function useNavigationBlocker() {}')),
    from('../lib/apiError', apiErrorURL),
    from('../lib/recoveryShell', moduleURL('export async function prepareRecoveryShell() {}')),
    from('../lib/systemUpdateFailure', failureURL),
    from('../lib/systemUpdateOutcome', outcomeURL),
    from('../lib/recoveryObservation', recoveryURL),
    from('../lib/systemUpdateLease', leaseURL),
    from('../lib/systemUpdateAuthSignal', authURL),
    from('../lib/systemUpdateWatchdog', watchdogURL),
    from('../lib/useSystemUpdateNavigationLease', compileURL('../src/lib/useSystemUpdateNavigationLease.ts', [from('react', reactURL), from('./systemUpdateWatchdog', watchdogURL)])),
    from('../lib/systemUpdateRestartSignal', compileURL('../src/lib/systemUpdateRestartSignal.ts', [from('react', reactURL), from('./systemUpdateTracking', trackingURL)])),
    from('../lib/systemUpdateTracking', trackingURL),
    from('../lib/systemUpdateSteps', compileURL('../src/lib/systemUpdateSteps.ts')),
    from('./SystemUpdateSteps', moduleURL('export function SystemUpdateSteps() { return null; } export function systemUpdateStepsAnnouncement() { return ""; }')),
    from('./BuildCommit', moduleURL('export function BuildCommit() { return null; }')),
];
const operationURL = compileURL('../src/components/SystemUpdateOperation.tsx', operationReplacements());
const { SystemUpdateOperationProvider, useSystemUpdateOperation } = await import(operationURL);
const { publishSystemUpdateAuthentication } = await import(authURL);
function Probe() { globalThis.__context = useSystemUpdateOperation(); return null; }
const sayFrom = (catalogue) => (key, vars) => String(catalogue[key] ?? key).replace(/\{(\w+)\}/g, (all, name) => vars && vars[name] !== undefined ? String(vars[name]) : all);
const say = sayFrom(catalogues.en);
const sayTR = sayFrom(catalogues.tr);

const lab = JSON.parse(readFileSync(new URL('./fixtures/real-path/panel-update-rolled-back-a150-lab.json', import.meta.url), 'utf8'));
const settle = async (ms) => { const end = Date.now() + ms; while (Date.now() < end) await act(async () => { await new Promise(resolve => setTimeout(resolve, 20)); }); };
const MARKER_KEY = 'celikpanel.system-update-operation.v1';
const ID = lab.status.body.request_id;
// The browser's record of the request it started (the lab: v0.1.0-alpha.173 to .174).
const marker = () => ({ marker_version: 1, request_id: ID, current_version: 'v0.1.0-alpha.173', current_commit: '0d97616b3b1e'.padEnd(40, '0'), target: lab.status.body.target, created_at: Date.now() - 100_000 });

const createNodeMock = () => ({ isConnected: true, inert: false, focus() {}, setAttribute() {}, removeAttribute() {} });

// What a browser that got "accepted" holds (fix round, review finding 9),
// produced by the page's own writer on the accepted path: the provider is
// mounted with empty storage, Update is started, the Panel answers 202
// accepted and the request then reads as running. The record kept is the
// IndexedDB value (encoded by the page's codec) and its localStorage mirror,
// each with every field the page wrote (dispatch_owner, dispatch_state
// "authorized", dispatch_attempted_at).
async function recordOfAnAcceptedStart() {
    localStorage.clear();
    sessionStorage.clear();
    canonical.persisted = null;
    canonical.snapshot = null;
    globalThis.fetch = async (url) => {
        if (String(url) === '/api/v1/panel/update/start') {
            return new Response(JSON.stringify({ accepted: true, request_id: ID, status: 'queued', target: lab.status.body.target }), { status: 202 });
        }
        if (String(url) === `/api/v1/panel/update/status?request_id=${ID}`) {
            return new Response(JSON.stringify({ found: true, request_id: ID, status: 'running', target: lab.status.body.target }), { status: 200 });
        }
        return new Response('{}', { status: 404 });
    };
    publishSystemUpdateAuthentication(true);
    let renderer;
    await act(async () => {
        renderer = TestRenderer.create(React.createElement(SystemUpdateOperationProvider, null, React.createElement('main', null, 'page'), React.createElement(Probe)), { createNodeMock });
    });
    await settle(200);
    let started;
    await act(async () => { started = await globalThis.__context.start(marker()); });
    assert.equal(started.kind, 'accepted');
    const kept = { persisted: JSON.parse(JSON.stringify(canonical.persisted)), mirror: localStorage.getItem(MARKER_KEY) };
    await act(async () => renderer.unmount());
    return kept;
}

const accepted = await recordOfAnAcceptedStart();

async function mountStuck(where, answers = lab) {
    localStorage.clear();
    sessionStorage.clear();
    localStorage.setItem(MARKER_KEY, accepted.mirror);
    // In IndexedDB (and its mirror), or in localStorage alone (the page
    // bootstraps the canonical record from it).
    canonical.persisted = where === 'IndexedDB' ? JSON.parse(JSON.stringify(accepted.persisted)) : null;
    canonical.snapshot = null;
    const server = { reads: [] };
    globalThis.fetch = async (url, options) => {
        server.reads.push([String(url), options?.method ?? 'GET']);
        if (String(url) === `/api/v1/panel/update/status?request_id=${ID}`) return new Response(JSON.stringify(answers.status.body), { status: lab.status.status });
        if (String(url) === `/api/v1/recovery/status?request_id=${ID}`) return new Response(JSON.stringify(answers.recovery.body), { status: lab.recovery.status });
        return new Response('{}', { status: 404 });
    };
    publishSystemUpdateAuthentication(true);
    let renderer;
    await act(async () => {
        renderer = TestRenderer.create(React.createElement(SystemUpdateOperationProvider, null, React.createElement('main', null, 'page'), React.createElement(Probe)), { createNodeMock });
    });
    return { renderer, server };
}

test('the stuck browser\'s record is the one the page writes on the accepted path', () => {
    const stored = JSON.parse(accepted.mirror);
    assert.deepEqual(Object.keys(stored).sort(), ['dispatch_attempted_at', 'dispatch_owner', 'dispatch_state', 'marker', 'phase', 'state_version']);
    assert.equal(stored.phase, 'active');
    assert.equal(stored.dispatch_state, 'authorized');
    assert.match(stored.dispatch_owner, /^[a-f0-9]{32}$/);
    assert.ok(Number.isFinite(stored.dispatch_attempted_at) && stored.dispatch_attempted_at > 0);
    assert.equal(stored.marker.request_id, ID);
    assert.equal(accepted.persisted.canonical_version, 1);
    assert.equal(accepted.persisted.encoded_record, accepted.mirror, 'IndexedDB holds the same encoded record');
});

test('the kept answer is the lab\'s: failed, rolled back, a summary the page does not draw', () => {
    assert.equal(lab.status.status, 200);
    assert.equal(lab.status.body.status, 'failed');
    assert.equal(lab.status.body.phase, 'rolled_back');
    assert.ok(lab.status.body.summary.length > 240 && lab.status.body.summary.includes('/var/backups/celikpanel/'), 'the summary that made the page refuse the answer');
    assert.equal(lab.recovery.body.terminal_proof, 'rollback_verified');
});

for (const [where, locale] of [['IndexedDB', 'en'], ['IndexedDB', 'tr'], ['localStorage', 'en'], ['localStorage', 'tr']]) {
    test(`a browser stuck on the lab's answer ends by itself on the true state at its next read (${where}, ${locale})`, async () => {
        globalThis.__refusalStrings = catalogues[locale];
        const sayHere = locale === 'en' ? say : sayTR;
        const { renderer, server } = await mountStuck(where);
        try {
            await settle(6_000);
            assert.ok(server.reads.some(([url]) => url.startsWith('/api/v1/panel/update/status?')), 'the followed request was read');
            const record = canonical.snapshot.record;
            assert.equal(record?.phase, 'terminal', 'the follow ended');
            assert.equal(record?.outcome, 'failed');
            assert.equal(record?.marker.request_id, ID);
            assert.equal(record?.message, sayHere('panelUpdate.failed'), 'the summary was dropped, not stored');
            const shown = JSON.stringify(renderer.toJSON());
            const versions = { target: 'v0.1.0-alpha.174', previous: 'v0.1.0-alpha.173' };
            for (const key of ['panelUpdate.outcome.rolledBackTitle', 'panelUpdate.outcome.rolledBack', 'panelUpdate.outcome.rolledBackNext']) {
                assert.ok(shown.includes(sayHere(key, versions).slice(0, 60)), `says ${key}`);
            }
            assert.ok(!shown.includes(sayHere('panelUpdate.invalidResponse')), 'never "the update request could not be verified"');
            assert.ok(!shown.includes('/var/backups'), 'the server\'s raw text with paths is not drawn');
            assert.ok(!shown.includes('CELIKPANEL_UPDATE_FAILURE'), 'nor its tokens');
            const stopped = globalThis.__context.stopped;
            assert.equal(stopped?.requestID, ID);
            assert.equal(stopped?.rolledBack, true, 'the card is told: returned to the release it ran before');
            // The update can be started again: closing the notice starts nothing and frees the start.
            let closed;
            await act(async () => { closed = await globalThis.__context.acknowledgeStopped(ID); });
            assert.equal(closed, true);
            await settle(300);
            assert.equal(globalThis.__context.active, false, 'nothing is locked any more');
            assert.ok(server.reads.every(([, method]) => method === 'GET'), 'only reads: nothing was started or abandoned');
        } finally {
            await act(async () => renderer.unmount());
            globalThis.__refusalStrings = catalogues.en;
        }
    });
}

// Real-system check of 26 Dec 2026: an updater that had stopped cleanly said
// "recovery_required", the page believed it and stayed locked although the
// server held no transaction. The same page opens at the read that says so,
// and only then.
const lockedAnswers = (open) => {
    const { previous_failure: _before, ...recovery } = lab.recovery.body;
    const { plan: _plan, phase: _phase, ...status } = lab.status.body;
    return {
        status: { body: { ...status, summary: '!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=agent identity changed before freeze detail=', ...(open ? {} : { nothing_open: true }) } },
        recovery: { body: { ...recovery, phase: 'failed', reason: 'update_failed', terminal_proof: 'none' } },
    };
};
for (const locale of ['en', 'tr']) {
    test(`a page locked by such a message opens once the server says no transaction is left (${locale})`, async () => {
        globalThis.__refusalStrings = catalogues[locale];
        const sayHere = locale === 'en' ? say : sayTR;
        const answers = lockedAnswers(true);
        const { renderer, server } = await mountStuck('IndexedDB', answers);
        const button = () => renderer.root.findAll((node) => node.type === 'button' && JSON.stringify(node.props.children ?? '').includes(sayHere('panelUpdate.dismissFailure')));
        const words = sayHere('panelUpdate.outcome.nothingOpen', { target: 'v0.1.0-alpha.174' });
        try {
            await settle(6_000);
            assert.equal(canonical.snapshot.record?.outcome, 'failed');
            assert.equal(button().length, 0, 'locked while the server has not said it');
            assert.ok(!JSON.stringify(renderer.toJSON()).includes(words));
            answers.status = lockedAnswers(false).status;
            await settle(14_000);
            const shown = JSON.stringify(renderer.toJSON());
            assert.ok(shown.includes(words), 'says that nothing is left open');
            assert.ok(!shown.includes(sayHere('panelUpdate.outcome.followsRecovery')), 'no recovery follows');
            assert.equal(button().length, 1, 'and can be closed');
            await act(async () => { button()[0].props.onClick(); });
            await settle(300);
            assert.equal(globalThis.__context.active, false, 'the update can be started again');
            assert.ok(server.reads.every(([, method]) => method === 'GET'), 'only reads');
        } finally {
            await act(async () => renderer.unmount());
            globalThis.__refusalStrings = catalogues.en;
        }
    });
}

test('the words of a returned update say it can be started again, in both languages', () => {
    assert.match(catalogues.en['panelUpdate.outcome.rolledBackNext'], /Nothing needs to be done on the server[\s\S]*can be started again/);
    assert.match(catalogues.tr['panelUpdate.outcome.rolledBackNext'], /yapmanız gereken bir şey yok[\s\S]*yeniden başlatılabilir/);
    assert.match(catalogues.en['panelUpdate.outcome.rolledBack'], /did not complete[\s\S]*returned to \{previous\} automatically/);
    assert.match(catalogues.tr['panelUpdate.outcome.rolledBack'], /tamamlanmadı[\s\S]*otomatik olarak \{previous\}/);
});
