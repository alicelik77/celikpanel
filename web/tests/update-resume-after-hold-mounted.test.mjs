// alpha.133 lab, server B (13 Nov 2026): the update window stayed on step 2
// for more than ten minutes after the update had finished. The access gate
// held the page while the Panel restarted (its decision ran out before the
// tracking had seen the restart), which pauses the update tracking; when the
// Panel answered again the tracking never read the update's status again.
// The browser had updated this server once before, so the followed record
// carried that earlier update's reload, already done in this tab. The resume
// picked that old request instead of the followed one, its guard could never
// settle (the navigation lock had been released by the pause), and nothing
// woke the status reads again.
//
// The real update provider and navigation lease are mounted with in-memory
// stand-ins for storage, locks and router only. The first case fails against
// 455b31173.
//
// Erisim kapisi guncelleme sirasinda sayfayi tuttuktan sonra izleme yeniden
// baslar; sekmede zaten yapilmis eski yeniden yukleme izlenen istegin yerine
// gecmez.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import TestRenderer, { act } from 'react-test-renderer';
import { canonical, MARKER_KEY, Probe, publishSystemUpdateAuthentication, RELOADED_KEY, replaced, SystemUpdateOperationProvider } from './update-provider-harness.mjs';

const target = version => ({ version, commit: (version.endsWith('133') ? 'c' : 'd').repeat(40), sequence: version.split('.').pop(), os: 'linux', arch: 'amd64', archive_sha256: 'e'.repeat(64), archive_size: '123456' });
const NEW_ID = '59ac41ac4fad8d677e990617cb82d2d2';
const OLD_ID = '0b1d2e3f405162738495a6b7c8d9e0f1';
// The update this browser made on this server before (its reload done in this tab).
const OLD = { marker_version: 1, request_id: OLD_ID, current_version: 'v0.1.0-alpha.131', current_commit: 'a'.repeat(40), target: target('v0.1.0-alpha.132'), created_at: Date.now() - 86_400_000 };
const NEW = { marker_version: 1, request_id: NEW_ID, current_version: 'v0.1.0-alpha.132', current_commit: 'b'.repeat(40), target: target('v0.1.0-alpha.133'), created_at: Date.now() - 5_000 };
const fingerprint = marker => JSON.stringify({ state_version: 1, phase: 'active', marker });

const settle = async (ms) => { const end = Date.now() + ms; while (Date.now() < end) await act(async () => { await new Promise(resolve => setTimeout(resolve, 20)); }); };

async function mountFollowing({ carriedReload, authenticated = true, created = NEW.created_at }) {
    NEW.created_at = created;
    localStorage.clear();
    sessionStorage.clear();
    replaced.length = 0;
    const record = { state_version: 1, phase: 'active', marker: NEW, ...(carriedReload ? { required_reload: OLD } : {}) };
    localStorage.setItem(MARKER_KEY, JSON.stringify(record));
    if (carriedReload) sessionStorage.setItem(RELOADED_KEY, fingerprint(OLD));
    canonical.snapshot = { canonical_version: 1, revision: 1, writer_id: 'f'.repeat(32), record };
    const server = { status: 'running', reads: [] };
    globalThis.fetch = async (url, options) => {
        server.reads.push([String(url), options?.method ?? 'GET']);
        if (String(url) === `/api/v1/panel/update/status?request_id=${NEW_ID}`) {
            return { ok: true, status: 200, json: async () => ({ found: true, request_id: NEW_ID, status: server.status, target: NEW.target }) };
        }
        return { ok: false, status: 404, json: async () => ({}) };
    };
    publishSystemUpdateAuthentication(authenticated);
    // Host nodes as a browser gives them, so the update dialogue can take focus.
    const createNodeMock = () => ({ isConnected: true, inert: false, focus() {}, setAttribute() {}, removeAttribute() {} });
    let renderer;
    await act(async () => {
        renderer = TestRenderer.create(React.createElement(SystemUpdateOperationProvider, null, React.createElement('main', null, 'page'), React.createElement(Probe)), { createNodeMock });
    });
    await settle(300);
    return { renderer, server };
}
const statusReads = server => server.reads.filter(([url]) => url.startsWith('/api/v1/panel/update/status?')).length;

for (const carriedReload of [true, false]) {
    test(`a hold during the update's restart pauses the tracking, and access returning resumes it (${carriedReload ? 'after an earlier update from this browser' : 'first update from this browser'})`, async () => {
        const { renderer, server } = await mountFollowing({ carriedReload, created: Date.now() - 5_000 });
        try {
            assert.ok(statusReads(server) >= 1, 'the followed update is read');
            assert.equal(globalThis.__context.tracking?.requestID, NEW_ID);
            // The access gate holds the page (App publishes false), the Panel restarts.
            await act(async () => { publishSystemUpdateAuthentication(false); });
            await settle(2_000);
            const whilePaused = statusReads(server);
            await settle(1_800);
            assert.equal(statusReads(server), whilePaused, 'nothing is read while the tracking is paused');
            // The new Panel answers: the update finished.
            server.status = 'succeeded';
            await act(async () => { publishSystemUpdateAuthentication(true); });
            await settle(3_500);
            assert.ok(statusReads(server) > whilePaused, 'the followed update is read again once access returns');
            assert.equal(canonical.snapshot.record?.phase, 'terminal');
            assert.equal(canonical.snapshot.record?.outcome, 'succeeded');
            assert.equal(canonical.snapshot.record?.marker.request_id, NEW_ID, 'the followed request, never the earlier one');
            assert.equal(replaced.length, 1, 'the page reloads once into the new version');
            assert.ok(replaced[0].includes(`_cp_update=${NEW_ID}`));
            assert.ok(server.reads.every(([, method]) => method === 'GET'), 'resuming reads only; nothing is started');
        } finally { await act(async () => renderer.unmount()); }
    });

    // The lab's second view: the page opened again ten minutes later read
    // "Reading the state of the update…" (the session and licence reads answer
    // after the browser's own record is ready, so the tracking starts paused).
    test(`a page opened after the restart reads the followed update once access is confirmed (${carriedReload ? 'after an earlier update from this browser' : 'first update from this browser'})`, async () => {
        const { renderer, server } = await mountFollowing({ carriedReload, authenticated: false, created: Date.now() - 10 * 60_000 });
        try {
            assert.equal(statusReads(server), 0, 'nothing is read before access is confirmed');
            assert.equal(globalThis.__context.tracking?.phase, 'reading');
            server.status = 'succeeded';
            await act(async () => { publishSystemUpdateAuthentication(true); });
            await settle(3_500);
            assert.ok(statusReads(server) >= 1, 'the followed update is read once access is confirmed');
            assert.equal(canonical.snapshot.record?.outcome, 'succeeded');
            assert.equal(canonical.snapshot.record?.marker.request_id, NEW_ID);
            assert.equal(replaced.length, 1);
            assert.ok(server.reads.every(([, method]) => method === 'GET'));
        } finally { await act(async () => renderer.unmount()); }
    });
}
