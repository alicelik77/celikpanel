import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import TestRenderer, { act } from 'react-test-renderer';
import ts from 'typescript';
import { panelUpdateDiscoveryStubSource } from './panelUpdateDiscoveryStub.mjs';

const require = createRequire(import.meta.url);
// The card re-reads readiness by itself while it says the server is busy; these
// tests do not fire that timer (panel-update-readiness-poll-mounted.test.mjs does).
globalThis.document ??= Object.assign(new EventTarget(), { visibilityState: 'visible' });
globalThis.window ??= { setTimeout: () => 0, clearTimeout: () => {} };

function moduleURL(source) {
    return 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
}

function compileURL(relativePath, replacements = []) {
    const source = readFileSync(new URL(relativePath, import.meta.url), 'utf8');
    let compiled = ts.transpileModule(source, {
        compilerOptions: {
            module: ts.ModuleKind.ES2022,
            target: ts.ScriptTarget.ES2020,
            jsx: ts.JsxEmit.ReactJSX,
        },
    }).outputText;
    for (const [pattern, replacement] of replacements) compiled = compiled.replace(pattern, replacement);
    return moduleURL(compiled);
}

const reactURL = pathToFileURL(require.resolve('react')).href;
const jsxRuntimeURL = pathToFileURL(require.resolve('react/jsx-runtime')).href;
const iconsURL = moduleURL(`
    import React from '${reactURL}';
    const Icon = (props) => React.createElement('i', props);
    export const AlertTriangle = Icon;
    export const CheckCircle2 = Icon;
    export const DownloadCloud = Icon;
    export const Loader2 = Icon;
    export const RefreshCw = Icon, Info = Icon;
`);
const uiURL = moduleURL(`
    import React from '${reactURL}';
    export function Button({ children, ...props }) {
        return React.createElement('button', props, children);
    }
`);
const i18nURL = moduleURL(`
    export function useI18n() {
        return {
            t: (key, params) => params?.version && Object.keys(params).length === 1
                ? key + ':' + params.version
                : params ? key + ' ' + JSON.stringify(params) : key,
            locale: 'en',
        };
    }
`);
const apiErrorURL = moduleURL(`
    export async function readApiError() { return {}; }
    export function apiErrorText() { return 'api-error'; }
`);
const operationURL = moduleURL(`
    export function createSystemUpdateRequestID() { return 'mounted-request-id'; }
    export function systemUpdateResponseHint() { return 'response-error'; }
    export function useSystemUpdateOperation() { return globalThis.__panelUpdateOperation; }
    export function validUpdateTarget() { return true; }
    export function validUpdateVersion() { return true; }
`);
const admissionURL = moduleURL(`
    export const PACKAGE_HOLDER_NAMED_AFTER_SECONDS = 300;
    export function sameHostMutationReadiness(a, b) { if (a.ready || b.ready) return a.ready === b.ready; if (a.reason !== b.reason) return false; const key = r => r.holder ? [r.holder.kind, r.holder.unit ?? '', r.holder.command ?? '', Math.floor(r.holder.runningSeconds / 60)].join('/') : ''; return key(a) === key(b); }
    export function unverifiedHostMutationReadiness() {
        return { ready: false, code: 'HOST_MUTATION_UNAVAILABLE', reason: 'state_unverified' };
    }
    export function fetchHostMutationReadiness(_runtime, signal) {
        return globalThis.__nextPanelReadiness(signal);
    }
    export async function runHostMutationAdmission(readReadiness, onReady) {
        const readiness = await readReadiness();
        if (readiness.ready) await onReady();
        return readiness;
    }
`);
const recoveryObservationURL = compileURL('../src/lib/recoveryObservation.ts');
const systemUpdateFailureURL = compileURL('../src/lib/systemUpdateFailure.ts');
const outcomeURL = compileURL('../src/lib/systemUpdateOutcome.ts', [
    [/from ['"]\.\/recoveryObservation['"]/g, `from '${recoveryObservationURL}'`],
    [/from ['"]\.\/systemUpdateFailure['"]/g, `from '${systemUpdateFailureURL}'`],
]);
const panelURL = compileURL('../src/components/PanelUpdateCard.tsx', [
    [/from ['"]\.\.\/lib\/systemUpdateOutcome['"]/g, `from '${outcomeURL}'`],
    [/from ['"]react['"]/g, `from '${reactURL}'`],
    [/from ['"]react\/jsx-runtime['"]/g, `from '${jsxRuntimeURL}'`],
    [/from ['"]lucide-react['"]/g, `from '${iconsURL}'`],
    [/from ['"]\.\.\/lib\/panelUpdateDiscovery['"]/g, `from '${moduleURL(panelUpdateDiscoveryStubSource())}'`],
    // alpha.132: the automatic-check switch has its own mounted test (panel-update-discovery-mounted).
    [/import\(['"]\.\/PanelUpdateAutoCheck['"]\)/g, `import('data:text/javascript,export function PanelUpdateAutoCheck() { return null; }')`],
    [/from ['"]\.\/ui['"]/g, `from '${uiURL}'`],
    [/from ['"]\.\.\/i18n['"]/g, `from '${i18nURL}'`],
    [/from ['"]\.\.\/lib\/apiError['"]/g, `from '${apiErrorURL}'`],
    [/from ['"]\.\.\/lib\/panelUpdateAdmission['"]/g, `from '${admissionURL}'`],
    [/from ['"]\.\/SystemUpdateOperation['"]/g, `from '${operationURL}'`],
    // The step bars (2026-10-16) are drawn only from the context's steps,
    // which this harness does not provide; tests/update-steps-mounted.test.mjs mounts them.
    [/from ['"]\.\.\/lib\/systemUpdateSteps['"]/g, `from '${compileURL('../src/lib/systemUpdateSteps.ts')}'`],
    [/from ['"]\.\/SystemUpdateSteps['"]/g, `from 'data:text/javascript,export function SystemUpdateSteps() { return null; } export function systemUpdateStepsAnnouncement() { return ""; }'`],
    [/from ['"]\.\/BuildCommit['"]/g, `from '${compileURL('../src/components/BuildCommit.tsx', [[/from ['"]react\/jsx-runtime['"]/g, `from '${jsxRuntimeURL}'`], [/from ['"]\.\.\/i18n['"]/g, `from '${i18nURL}'`]])}'`],
]);
const { PANEL_UPDATE_CHECK_TIMEOUT_MS, PanelUpdateCard, fetchPanelUpdateCheck } = await import(panelURL);

const updateCheck = {
    supported: true,
    available: true,
    current_version: 'v0.1.0-alpha.51',
    current_commit: 'a'.repeat(40),
    target: {
        version: 'v0.1.0-alpha.52',
        commit: 'b'.repeat(40),
        sequence: '52',
        os: 'linux',
        arch: 'amd64',
        archive_sha256: 'c'.repeat(64),
        archive_size: '22500000',
    },
};

async function flushMicrotasks() {
    await Promise.resolve();
    await Promise.resolve();
    await Promise.resolve();
}

async function mountCheckedCard(nextReadiness, start, check = updateCheck, operation = {}) {
    globalThis.__nextPanelReadiness = nextReadiness;
    globalThis.__panelUpdateOperation = { active: false, start, ...operation };
    globalThis.fetch = async (input) => {
        const path = String(input);
        if (path === '/api/v1/panel/version') {
            return { ok: true, json: async () => ({ version: updateCheck.current_version, commit: updateCheck.current_commit }) };
        }
        if (path === '/api/v1/panel/update/check') {
            return { ok: true, json: async () => check };
        }
        throw new Error('unexpected fetch: ' + path);
    };
    let renderer;
    await act(async () => {
        renderer = TestRenderer.create(React.createElement(PanelUpdateCard));
        await flushMicrotasks();
    });
    const checkButton = renderer.root.findAllByType('button')[0];
    await act(async () => {
        checkButton.props.onClick();
        await flushMicrotasks();
    });
    return renderer;
}

test('the complete update-check fetch and decode have one hard eight-second deadline', async () => {
    let fireDeadline;
    let cleared = false;
    const pending = fetchPanelUpdateCheck((key) => key, {
        fetch: () => new Promise(() => undefined),
        setTimeout: (callback, delay) => {
            assert.equal(delay, PANEL_UPDATE_CHECK_TIMEOUT_MS);
            fireDeadline = callback;
            return 41;
        },
        clearTimeout: (timer) => {
            assert.equal(timer, 41);
            cleared = true;
        },
    });
    assert.equal(typeof fireDeadline, 'function');
    fireDeadline();
    await assert.rejects(pending, /panelUpdate\.checkFailed/);
    assert.equal(cleared, true);
});

test('unmount aborts an unresolved update check and suppresses its stale continuation', async () => {
    const originalFetch = globalThis.fetch;
    let resolveCheck;
    let readinessCalls = 0;
    let starts = 0;
    let renderer;
    try {
        globalThis.__nextPanelReadiness = async () => {
            readinessCalls += 1;
            return { ready: true };
        };
        globalThis.__panelUpdateOperation = {
            active: false,
            start: async () => { starts += 1; return { kind: 'accepted' }; },
        };
        globalThis.fetch = async (input) => {
            const path = String(input);
            if (path === '/api/v1/panel/version') {
                return { ok: true, json: async () => ({ version: updateCheck.current_version, commit: updateCheck.current_commit }) };
            }
            if (path === '/api/v1/panel/update/check') {
                return new Promise((resolve) => { resolveCheck = resolve; });
            }
            throw new Error('unexpected fetch: ' + path);
        };
        await act(async () => {
            renderer = TestRenderer.create(React.createElement(PanelUpdateCard));
            await flushMicrotasks();
        });
        const checkButton = renderer.root.findAllByType('button')[0];
        act(() => checkButton.props.onClick());
        await act(flushMicrotasks);
        assert.equal(typeof resolveCheck, 'function');
        act(() => renderer.unmount());
        renderer = null;
        await act(async () => {
            resolveCheck({ ok: true, json: async () => updateCheck });
            await flushMicrotasks();
        });
        assert.equal(readinessCalls, 0);
        assert.equal(starts, 0);
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});

test('unmount before a late ready result never creates a marker or starts the update', async () => {
    const originalFetch = globalThis.fetch;
    let readinessCalls = 0;
    let resolveLate;
    let starts = 0;
    let renderer;
    try {
        renderer = await mountCheckedCard(
            () => {
                readinessCalls += 1;
                if (readinessCalls === 1) return Promise.resolve({ ready: true });
                return new Promise((resolve) => { resolveLate = resolve; });
            },
            async () => {
                starts += 1;
                return { kind: 'accepted' };
            },
        );
        const startButton = renderer.root.findByProps({ id: 'panel-update-start-button' });
        act(() => startButton.props.onClick());
        await act(flushMicrotasks);
        assert.equal(readinessCalls, 2);
        assert.equal(typeof resolveLate, 'function');

        act(() => renderer.unmount());
        renderer = null;
        await act(async () => {
            resolveLate({ ready: true });
            await flushMicrotasks();
        });
        assert.equal(starts, 0);
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});

test('a fresh mounted busy preflight remains actionable and never starts the update', async () => {
    const originalFetch = globalThis.fetch;
    let readinessCalls = 0;
    let starts = 0;
    let renderer;
    try {
        renderer = await mountCheckedCard(
            async () => {
                readinessCalls += 1;
                return readinessCalls === 1
                    ? { ready: true }
                    : { ready: false, code: 'HOST_MUTATION_BUSY', reason: 'host_lock_busy' };
            },
            async () => {
                starts += 1;
                return { kind: 'accepted' };
            },
        );
        const startButton = renderer.root.findByProps({ id: 'panel-update-start-button' });
        await act(async () => {
            startButton.props.onClick();
            await flushMicrotasks();
        });
        assert.equal(readinessCalls, 2);
        assert.equal(starts, 0);
        assert.equal(renderer.root.findByProps({ id: 'panel-update-start-button' }).props.disabled, true);
        assert.ok(renderer.root.findAllByType('button').length >= 3, 'busy readiness exposes the retry action');
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});

function textOf(node) {
    if (typeof node === 'string') return node;
    return (node.children ?? []).map(textOf).join('');
}

test('a previously failed target is named before Start, and Start stays with the owner', async () => {
    const originalFetch = globalThis.fetch;
    let starts = 0;
    let renderer;
    const attempt = { request_id: 'e'.repeat(32), phase: 'recovered', failure_code: 'candidate_panel_startup_check_failed', finished_at: '2026-09-30T15:53:24Z' };
    try {
        renderer = await mountCheckedCard(
            async () => ({ ready: true }),
            async () => { starts += 1; return { kind: 'accepted' }; },
            { ...updateCheck, previous_attempt: attempt },
        );
        const notes = renderer.root.findAll((node) => node.type === 'div' && node.props.role === 'note');
        // 12 Oct 2026: a version that was tried here and rolled back says so in
        // its heading, names what the server runs now, the recorded cause, and
        // what starting it again does.
        const notice = notes.find((node) => textOf(node).includes('panelUpdate.previousAttempt.rolledBackTitle'));
        assert.ok(notice, 'previous-attempt notice is shown');
        const text = textOf(notice);
        assert.doesNotMatch(text, /panelUpdate\.previousAttempt\.title/);
        assert.match(text, /panelUpdate\.previousAttempt\.recovered/);
        assert.match(text, /v0\.1\.0-alpha\.52/);
        assert.match(text, /"current":"v0\.1\.0-alpha\.51"/);
        assert.match(text, /panelUpdate\.previousAttempt\.cause .*recovery\.reason\.candidate_panel_startup_check_failed/);
        assert.doesNotMatch(text, /previousAttempt\.noCause/);
        assert.match(text, /panelUpdate\.previousAttempt\.again:v0\.1\.0-alpha\.52/);
        const order = ['rolledBackTitle', 'recovered', 'cause', 'again'].map((part) => text.indexOf(`panelUpdate.previousAttempt.${part}`));
        assert.deepEqual(order, [...order].sort((a, b) => a - b), 'what happened, the cause, then what starting again does');
        const all = renderer.root.findAll(() => true);
        const noticeIndex = all.indexOf(notice);
        const startIndex = all.indexOf(renderer.root.findByProps({ id: 'panel-update-start-button' }));
        assert.ok(noticeIndex >= 0 && noticeIndex < startIndex, 'the notice precedes the Start button');
        const startButton = renderer.root.findByProps({ id: 'panel-update-start-button' });
        assert.equal(startButton.props.disabled, false);
        await act(async () => { startButton.props.onClick(); await flushMicrotasks(); });
        assert.equal(starts, 1);
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
    // A return for which the server recorded no typed cause (the measured
    // case: the candidate's migration failed) says that, instead of nothing.
    try {
        renderer = await mountCheckedCard(async () => ({ ready: true }), async () => ({ kind: 'accepted' }),
            { ...updateCheck, previous_attempt: { request_id: 'e'.repeat(32), phase: 'recovered', finished_at: '2026-10-09T07:52:52Z' } });
        const text = textOf(renderer.root);
        assert.match(text, /panelUpdate\.previousAttempt\.rolledBackTitle/);
        assert.match(text, /panelUpdate\.previousAttempt\.noCause/);
        assert.match(text, /panelUpdate\.previousAttempt\.again/);
        assert.doesNotMatch(text, /previousAttempt\.cause/);
        assert.equal(renderer.root.findByProps({ id: 'panel-update-start-button' }).props.disabled, false);
    } finally {
        if (renderer) act(() => renderer.unmount());
        renderer = null;
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
    for (const [previous, expected] of [
        [undefined, null],
        [{ request_id: 'e'.repeat(32), phase: 'failed', failure_code: 'private_detail', finished_at: '2026-09-30T15:53:24Z' }, 'failed'],
        [{ request_id: 'e'.repeat(32), phase: 'recovering', finished_at: '2026-09-30T15:53:24Z' }, null],
        [{ request_id: '../x', phase: 'recovered', finished_at: '2026-09-30T15:53:24Z' }, null],
    ]) {
        try {
            renderer = await mountCheckedCard(async () => ({ ready: true }), async () => ({ kind: 'accepted' }),
                previous ? { ...updateCheck, previous_attempt: previous } : updateCheck);
            const text = textOf(renderer.root);
            if (expected === null) {
                assert.doesNotMatch(text, /previousAttempt/);
            } else {
                assert.match(text, /panelUpdate\.previousAttempt\.failed/);
                assert.match(text, /"current":"v0\.1\.0-alpha\.51"/);
                assert.doesNotMatch(text, /previousAttempt\.cause|private_detail/);
                // No rollback was recorded for it, so none is claimed.
                assert.match(text, /panelUpdate\.previousAttempt\.title/);
                assert.match(text, /panelUpdate\.previousAttempt\.noCause/);
                assert.doesNotMatch(text, /previousAttempt\.rolledBackTitle|previousAttempt\.again/);
            }
            assert.equal(renderer.root.findByProps({ id: 'panel-update-start-button' }).props.disabled, false);
        } finally {
            if (renderer) act(() => renderer.unmount());
            renderer = null;
            globalThis.fetch = originalFetch;
            delete globalThis.__nextPanelReadiness;
            delete globalThis.__panelUpdateOperation;
        }
    }
});

// upd3 F1: an earlier attempt that stopped in its preflight changed nothing;
// the notice says so, repeats no cause line and Start stays available.
// upd4 F4: a refused update check reads the same.
for (const code of ['recovery_runtime_preflight_failed', 'update_preflight_refused'])
test(`an earlier preflight stop (${code}) is named as unchanged before Start`, async () => {
    const originalFetch = globalThis.fetch;
    let renderer;
    const attempt = { request_id: 'e'.repeat(32), phase: 'failed', failure_code: code, finished_at: '2026-09-30T17:54:30Z' };
    try {
        renderer = await mountCheckedCard(async () => ({ ready: true }), async () => ({ kind: 'accepted' }),
            { ...updateCheck, previous_attempt: attempt });
        const notes = renderer.root.findAll((node) => node.type === 'div' && node.props.role === 'note');
        const notice = notes.find((node) => textOf(node).includes('panelUpdate.previousAttempt.stoppedTitle'));
        assert.ok(notice, 'preflight notice is shown');
        const text = textOf(notice);
        assert.match(text, /panelUpdate\.previousAttempt\.stopped/);
        assert.match(text, /"current":"v0\.1\.0-alpha\.51"/);
        assert.doesNotMatch(text, /previousAttempt\.title|previousAttempt\.failed|previousAttempt\.recovered|previousAttempt\.cause/);
        assert.equal(renderer.root.findByProps({ id: 'panel-update-start-button' }).props.disabled, false);
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});

// alpha.97, Frankfurt 2026-10-17: the update to alpha.95 stopped because
// Debian's automatic package updates held the package manager; the recovery
// record keeps no cause for that, so the card read it as a failure with no
// cause. The card now reads that attempt's own summary once (a GET), names the
// busy package manager calmly, and its readiness read says when the package
// manager is free; Start stays with the owner.
test('an earlier stop because the package manager was busy is named calmly, and the card says when it is free', async () => {
    const originalFetch = globalThis.fetch;
    const id = 'f'.repeat(32);
    const attempt = { request_id: id, phase: 'failed', finished_at: '2026-10-17T12:25:23Z' };
    const statusReads = [];
    let summary = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=package_manager_busy state=unchanged reason=the host package manager is active detail=';
    globalThis.__panelUpdateAttemptSummary = (requestID) => {
        statusReads.push(requestID);
        return requestID === id ? summary : null;
    };
    let renderer;
    let starts = 0;
    try {
        // Frankfurt's record names a recovery runtime preflight stop beside the
        // busy summary; a record with no cause reads the same way.
        const frankfurt = { ...attempt, failure_code: 'recovery_runtime_preflight_failed' };
        for (const [readiness, line, earlier] of [
            [{ ready: true }, 'free', attempt],
            [{ ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' }, 'busy', attempt],
            [{ ready: true }, 'free', frankfurt],
            [{ ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' }, 'busy', frankfurt],
        ]) {
            statusReads.length = 0;
            renderer = await mountCheckedCard(async () => readiness, async () => { starts += 1; return { kind: 'accepted' }; },
                { ...updateCheck, previous_attempt: earlier });
            await act(async () => { await flushMicrotasks(); await flushMicrotasks(); });
            const notice = renderer.root.find((node) => node.type === 'div' && node.props.role === 'note');
            const text = textOf(notice);
            assert.equal(notice.props['data-previous-attempt'], 'stopped', 'calm, not the attention mark');
            assert.match(text, /panelUpdate\.previousAttempt\.stoppedTitle/);
            assert.match(text, /panelUpdate\.previousAttempt\.packageManagerBusy/);
            assert.doesNotMatch(text, /previousAttempt\.title|previousAttempt\.failed|previousAttempt\.noCause/);
            const said = renderer.root.findAll((node) => node.props?.['data-previous-attempt-package-manager'] !== undefined);
            assert.deepEqual(said.map((node) => node.props['data-previous-attempt-package-manager']), [line]);
            assert.match(textOf(said[0]), line === 'free' ? /packageManagerFree/ : /packageManagerStillBusy/);
            assert.equal(statusReads.length, 1, 'the attempt summary is read once');
            assert.equal(starts, 0, 'nothing starts by itself');
            act(() => renderer.unmount());
            renderer = null;
        }
        // Another cause keeps the general words, with the updater's own reason
        // as the cause line (26 Dec 2026: it said none was recorded).
        summary = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=unchanged reason=offline panel database migration failed detail=';
        renderer = await mountCheckedCard(async () => ({ ready: true }), async () => ({ kind: 'accepted' }), { ...updateCheck, previous_attempt: attempt });
        await act(async () => { await flushMicrotasks(); await flushMicrotasks(); });
        const text = textOf(renderer.root);
        assert.match(text, /panelUpdate\.previousAttempt\.title/);
        assert.match(text, /panelUpdate\.outcome\.serverMessage .*offline panel database migration failed/);
        assert.doesNotMatch(text, /packageManager|previousAttempt\.noCause/);
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__panelUpdateAttemptSummary;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});

// Real-system check of 26 Dec 2026, a power cut during the database's move: the
// update's window gave the reason and this card said that none was recorded.
// Both now read the same stored summary of the attempt.
// Kart ile pencere aynı nedeni söyler.
test('a server that was returned: the card gives the reason the window gives, and says "none" only when none is stored', async () => {
    const originalFetch = globalThis.fetch;
    const id = 'c'.repeat(32), reason = 'offline panel database migration failed; its original database and work evidence are preserved';
    const line = (words) => `reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=${words} detail=`;
    let renderer, summary, reads = [];
    globalThis.__panelUpdateAttemptSummary = (requestID) => { reads.push(requestID); return summary; };
    try {
        for (const [shape, stored, attempt, said] of [
            ['the updater named it', line(reason), {}, 'reason'],
            ['only the general sentence', line('updater command failed; inspect the update worker log'), {}, 'none'],
            ['nothing stored', null, {}, 'none'],
            ['a typed cause needs no read', line(reason), { failure_code: 'candidate_panel_startup_check_failed' }, 'typed'],
        ]) {
            summary = stored; reads = [];
            renderer = await mountCheckedCard(async () => ({ ready: true }), async () => ({ kind: 'accepted' }),
                { ...updateCheck, previous_attempt: { request_id: id, phase: 'recovered', finished_at: '2026-12-26T03:53:24Z', ...attempt } });
            await act(async () => { await flushMicrotasks(); await flushMicrotasks(); });
            const notice = renderer.root.find((node) => node.type === 'div' && node.props.role === 'note');
            const text = textOf(notice);
            assert.equal(notice.props['data-previous-attempt'], 'recovered', shape);
            assert.match(text, /previousAttempt\.rolledBackTitle.*previousAttempt\.recovered.*previousAttempt\.again/s, shape);
            assert.equal(text.includes(reason), said === 'reason', `${shape}: ${text}`);
            assert.equal(/previousAttempt\.noCause/.test(text), said === 'none', `${shape}: ${text}`);
            assert.equal(/previousAttempt\.cause/.test(text), said === 'typed', `${shape}: ${text}`);
            assert.deepEqual(reads, said === 'typed' ? [] : [id], shape);
            act(() => renderer.unmount());
            renderer = null;
        }
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__panelUpdateAttemptSummary;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});

// alpha.137 review: once the stopped update's window was closed, the card said
// "This version already failed on this server ... did not complete" for the
// recovery tool's unconfirmed preparation and for typed stops whose record kept
// no cause. Each is an earlier stop before any change; the unconfirmed
// preparation also gives the read-only command and what its answers mean.
test('an earlier unconfirmed preparation or typed stop is named as stopped unchanged after the window is closed', async () => {
    const originalFetch = globalThis.fetch;
    const id = 'a'.repeat(32);
    const attempt = { request_id: id, phase: 'failed', finished_at: '2026-11-15T15:33:06Z' };
    let summary = '';
    globalThis.__panelUpdateAttemptSummary = (requestID) => (requestID === id ? summary : null);
    let renderer;
    let starts = 0;
    try {
        for (const [shape, line, preparation] of [
            ['cut off before any change', '!! CELIKPANEL_UPDATE_FAILURE code=update_interrupted state=unchanged reason=the update was interrupted before anything was changed detail=', false],
            ['unconfirmed preparation', 'reviewed updater failed: exit status 1: !! independent recovery runtime preparation is unconfirmed; panel services have not been stopped; inspect the same update and retained recovery evidence', true],
            ['refused check before any change', 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_preflight_refused state=unchanged reason=update preflight step=agent_idle class=check_failed: an existing server operation requires completion detail=x', false],
            ['recovery tool preflight', 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=recovery_runtime_preflight_failed state=unchanged reason=recovery runtime preflight step=agent_ledger_check: another server operation is still running (runtime_operation_active) detail=', false],
        ]) {
            summary = line;
            renderer = await mountCheckedCard(async () => ({ ready: true }), async () => { starts += 1; return { kind: 'accepted' }; },
                { ...updateCheck, previous_attempt: attempt });
            await act(async () => { await flushMicrotasks(); await flushMicrotasks(); });
            const notice = renderer.root.find((node) => node.type === 'div' && node.props.role === 'note');
            const text = textOf(notice);
            assert.equal(notice.props['data-previous-attempt'], 'stopped', `${shape}: calm, not the attention mark`);
            assert.match(text, /panelUpdate\.previousAttempt\.stoppedTitle/, shape);
            assert.doesNotMatch(text, /previousAttempt\.title|previousAttempt\.failed|previousAttempt\.noCause|previousAttempt\.cause/, shape);
            const commands = renderer.root.findAll((node) => node.props?.['data-previous-attempt-command'] !== undefined);
            if (preparation) {
                assert.match(text, /panelUpdate\.previousAttempt\.preparationUnconfirmed/);
                assert.equal(commands.length, 1, 'the read-only command is shown once');
                assert.match(textOf(commands[0]), /sudo \/usr\/libexec\/celikpanel\/recovery runtime-status --lang en/);
                assert.match(textOf(commands[0]), /preparationUnconfirmedCommandNote/);
                assert.match(textOf(commands[0]), /preparationUnconfirmedAnswers/);
            } else {
                assert.match(text, /panelUpdate\.previousAttempt\.stopped/, shape);
                assert.doesNotMatch(text, /preparationUnconfirmed/, shape);
                assert.equal(commands.length, 0, shape);
            }
            assert.equal(renderer.root.findByProps({ id: 'panel-update-start-button' }).props.disabled, false, `${shape}: Start stays with the owner`);
            assert.equal(starts, 0, 'nothing starts by itself');
            act(() => renderer.unmount());
            renderer = null;
        }
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__panelUpdateAttemptSummary;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});

// alpha.121 (Frankfurt, 4 Nov): after an update stopped on a busy package
// manager, the owner no longer closes the notice first. The one explicit
// press runs the read-only check again, then closes that notice, then starts.
// Nothing starts by itself; a verified return keeps its own notice to close.
test('Start closes a stopped update’s notice and starts in one press, after the read-only check', async () => {
    const originalFetch = globalThis.fetch;
    const order = [];
    let ready = true;
    let renderer;
    const stopped = { requestID: 'f'.repeat(32), version: updateCheck.target.version, commit: updateCheck.target.commit, at: Date.now(), packageManagerBusy: true, rolledBack: false };
    try {
        renderer = await mountCheckedCard(
            async () => { order.push('check'); return ready ? { ready: true } : { ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' }; },
            async () => { order.push('start'); return { kind: 'accepted' }; },
            updateCheck,
        );
        // The stopped attempt's notice is open (the update lock is held).
        globalThis.__panelUpdateOperation = {
            ...globalThis.__panelUpdateOperation, active: true, stopped, acknowledgeStopped: async (id) => { order.push('close:' + id); return true; },
        };
        await act(async () => { renderer.update(React.createElement(PanelUpdateCard)); await flushMicrotasks(); });
        assert.match(textOf(renderer.root), /panelUpdate\.stoppedNoticeStart/);
        assert.doesNotMatch(textOf(renderer.root), /panelUpdate\.stoppedNoticeOpen/);
        const startButton = renderer.root.findByProps({ id: 'panel-update-start-button' });
        assert.equal(startButton.props.disabled, false);
        // Nothing was closed or started by reading.
        assert.ok(!order.some((step) => step === 'start' || step.startsWith('close')), order.join());
        order.length = 0;
        await act(async () => { startButton.props.onClick(); await flushMicrotasks(); await flushMicrotasks(); });
        assert.deepEqual(order, ['check', 'close:' + 'f'.repeat(32), 'start']);
        // The server is busy at the press: the notice stays open, nothing starts.
        order.length = 0;
        ready = false;
        await act(async () => { renderer.root.findByProps({ id: 'panel-update-start-button' }).props.onClick(); await flushMicrotasks(); });
        assert.deepEqual(order, ['check']);
    } finally {
        if (renderer) act(() => renderer.unmount());
        renderer = null;
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
    // A verified return to the previous version keeps its notice: Start waits for it.
    try {
        renderer = await mountCheckedCard(async () => ({ ready: true }), async () => ({ kind: 'accepted' }), updateCheck);
        globalThis.__panelUpdateOperation = { ...globalThis.__panelUpdateOperation, active: true, stopped: { ...stopped, rolledBack: true }, acknowledgeStopped: async () => true };
        await act(async () => { renderer.update(React.createElement(PanelUpdateCard)); await flushMicrotasks(); });
        assert.equal(renderer.root.findByProps({ id: 'panel-update-start-button' }).props.disabled, true);
        assert.match(textOf(renderer.root), /panelUpdate\.stoppedNoticeOpen/);
    } finally {
        if (renderer) act(() => renderer.unmount());
        globalThis.fetch = originalFetch;
        delete globalThis.__nextPanelReadiness;
        delete globalThis.__panelUpdateOperation;
    }
});
