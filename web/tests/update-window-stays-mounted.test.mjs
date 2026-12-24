// Owner report of 24 Dec 2026: in a real update the full-page window was gone at
// T+2:36 while the panel was still restarting, and the page behind went on. The
// lock was a two-minute lease that only a lost read seen inside it made longer,
// and that the next answered read ended. While the update is known to be active
// the window now stays until the update has ended, at most six minutes.
//
// The real provider and lease, a controlled clock and a server that goes away and
// comes back. In a hidden tab the timers run once a minute, as browsers do.
//
// Guncelleme penceresi, guncellemenin surdugu bilindigi surece kalir.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import TestRenderer, { act } from 'react-test-renderer';
import { canonical, MARKER_KEY, Probe, publishSystemUpdateAuthentication, replaced, SystemUpdateOperationProvider } from './update-provider-harness.mjs';

const ID = '59ac41ac4fad8d677e990617cb82d2d2';
const target = { version: 'v0.1.0-beta.8', commit: 'c'.repeat(40), sequence: '8', os: 'linux', arch: 'amd64', archive_sha256: 'e'.repeat(64), archive_size: '123456' };
const settle = async () => { for (let i = 0; i < 12; i++) await new Promise((done) => setImmediate(done)); };
const createNodeMock = () => ({ isConnected: true, inert: false, focus() {}, setAttribute() {}, removeAttribute() {}, contains: () => true });

/** `answers(second)` is what the server says at that second of the update: a status, 'down', 'not found' or a number (an HTTP status). */
async function follow(answers, run) {
    const saved = { setTimeout, clearTimeout, setInterval, clearInterval, now: Date.now, fetch: globalThis.fetch, performanceNow: performance.now };
    const start = 1_800_000_000_000;
    let now = start;
    let next = 1;
    let hidden = false;
    const tasks = new Map();
    const add = (every) => (fn, delay = 0) => { tasks.set(next, { at: now + Math.max(1, Number(delay) || 0), fn, every: every ? Math.max(1, delay) : 0 }); return next++; };
    globalThis.setTimeout = add(false);
    globalThis.setInterval = add(true);
    globalThis.clearTimeout = globalThis.clearInterval = (id) => { tasks.delete(id); };
    Date.now = () => now;
    performance.now = () => now - start;
    globalThis.fetch = async () => {
        const said = answers((now - start) / 1000);
        if (said === 'down') throw new TypeError('Failed to fetch');
        if (typeof said === 'number') return { ok: false, status: said, json: async () => ({}) };
        return { ok: true, status: 200, json: async () => (said === 'not found' ? { found: false, request_id: ID } : { found: true, request_id: ID, status: said, target }) };
    };
    // Once a minute in a hidden tab.
    const due = (task) => (hidden ? Math.ceil(task.at / 60_000) * 60_000 : task.at);
    localStorage.clear();
    sessionStorage.clear();
    replaced.length = 0;
    const marker = { marker_version: 1, request_id: ID, current_version: 'v0.1.0-beta.7', current_commit: 'b'.repeat(40), target, created_at: start };
    const record = { state_version: 1, phase: 'active', marker };
    localStorage.setItem(MARKER_KEY, JSON.stringify(record));
    canonical.snapshot = { canonical_version: 1, revision: 1, writer_id: 'f'.repeat(32), record };
    let renderer;
    const mount = () => act(async () => {
        renderer = TestRenderer.create(React.createElement(SystemUpdateOperationProvider, null, React.createElement('main', null, 'page'), React.createElement(Probe)), { createNodeMock, unstable_isConcurrent: true }); // as main.tsx: one state change, one render
        await settle();
    });
    const page = {
        window: () => renderer.root.findAll((node) => node.type === 'div' && node.props.role === 'dialog').length === 1,
        corner: () => renderer.root.findAllByType('aside').length === 1,
        async to(second) {
            for (;;) {
                const [id, task] = [...tasks].sort(([, a], [, b]) => due(a) - due(b))[0] ?? [];
                if (!task || due(task) > start + second * 1000) break;
                now = Math.max(now, due(task));
                if (task.every) task.at = now + task.every; else tasks.delete(id);
                await act(async () => { task.fn(); await settle(); });
            }
            now = start + second * 1000;
        },
        async hide() { hidden = true; document.visibilityState = 'hidden'; await act(async () => { document.dispatchEvent(new Event('visibilitychange')); await settle(); }); },
        async show() { hidden = false; document.visibilityState = 'visible'; await act(async () => { document.dispatchEvent(new Event('visibilitychange')); await settle(); }); },
        async reload() { await act(async () => renderer.unmount()); tasks.clear(); await mount(); },
    };
    try {
        publishSystemUpdateAuthentication(true);
        await mount();
        await run(page);
    } finally {
        await act(async () => renderer.unmount());
        document.visibilityState = 'visible';
        Object.assign(globalThis, { setTimeout: saved.setTimeout, clearTimeout: saved.clearTimeout, setInterval: saved.setInterval, clearInterval: saved.clearInterval, fetch: saved.fetch });
        Date.now = saved.now;
        performance.now = saved.performanceNow;
    }
}
const between = (from, to) => (second) => (second >= to ? 'succeeded' : second >= from ? 'down' : 'running');

test('the restart begins after two minutes: the window stays to the update’s end', () => follow(between(130, 170), async (page) => {
    for (const second of [5, 119, 121, 135, 156, 169]) {
        await page.to(second);
        assert.equal(page.window(), true, `T+${second} s`);
    }
    await page.to(174);
    assert.equal(page.window(), true, 'the window says the result until the page loads again');
    await page.to(180);
    assert.equal(replaced.length, 1, 'the page loads into the new version once');
}));

test('the restart begins just before two minutes and its first lost read comes after them', () => follow(between(119, 160), async (page) => {
    await page.to(156);
    assert.equal(page.window(), true);
}));

test('an answer between two restarts, and answers that establish nothing, do not end the window', () => follow(
    (second) => (second < 60 ? 'running' : second < 125 ? 'down' : second < 135 ? 'running' : second < 150 ? 503 : second < 165 ? 404 : second < 200 ? 'down' : 'succeeded'),
    async (page) => {
        for (const second of [124, 131, 145, 160, 199]) {
            await page.to(second);
            assert.equal(page.window(), true, `T+${second} s`);
        }
    },
));

test('a hidden tab: the window is there when the owner comes back', () => follow(between(100, 170), async (page) => {
    await page.to(10);
    await page.hide();
    await page.to(156);
    assert.equal(page.window(), true, 'in the background');
    await page.show();
    assert.equal(page.window(), true, 'T+2:36, back in front, the panel still restarting');
    await page.to(175);
    assert.equal(replaced.length, 1, 'and the update ends by itself');
}));

test('no answer at all: two minutes; none after the server knew it: six', async () => {
    await follow(() => 'down', async (page) => {
        await page.to(119);
        assert.equal(page.window(), true);
        await page.to(121);
        assert.equal(page.window(), false, 'the page is not locked by an update nobody knows');
        assert.equal(page.corner(), true);
    });
    await follow((second) => (second < 30 ? 'running' : 'down'), async (page) => {
        await page.to(359);
        assert.equal(page.window(), true);
        await page.to(361);
        assert.equal(page.window(), false);
        assert.equal(page.corner(), true, 'the update is still followed in the corner');
        await page.to(400);
        assert.equal(page.window(), false);
    });
});

test('the server does not know the update, or it failed: the window goes as before', async () => {
    await follow((second) => (second < 60 ? 'running' : 'not found'), async (page) => {
        await page.to(125);
        assert.equal(page.window(), false);
    });
    await follow((second) => (second < 150 ? 'running' : 'failed'), async (page) => {
        await page.to(149);
        assert.equal(page.window(), true);
        await page.to(170);
        assert.equal(page.window(), false);
        assert.equal(page.corner(), true, 'the failure is said in the corner notice, as today after two minutes');
    });
});

test('a reload in the middle keeps the window; a released one does not come back', async () => {
    await follow(between(130, 200), async (page) => {
        await page.to(140);
        await page.reload();
        assert.equal(page.window(), true, 'T+2:20, the panel does not answer the new page either');
        await page.to(195);
        assert.equal(page.window(), true);
        await page.to(210);
        assert.equal(replaced.length, 1);
    });
    await follow((second) => (second < 125 ? 'down' : 'running'), async (page) => {
        await page.to(130);
        assert.equal(page.window(), false);
        await page.reload();
        await page.to(150);
        assert.equal(page.window(), false);
    });
});

test('the sign-in screen takes the window away, for good', () => follow((second) => (second < 140 ? 'running' : 401), async (page) => {
    await page.to(139);
    assert.equal(page.window(), true);
    await page.to(160);
    assert.equal(page.window(), false);
}));
