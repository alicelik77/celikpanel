import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, remoteURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enMailOutgoing } from '../src/i18n/mailOutgoing/en.ts';
import { trMailOutgoing } from '../src/i18n/mailOutgoing/tr.ts';

// 24 Dec 2026: right after the outgoing mail limiter was installed its card
// said "not installed" for up to five minutes. What the server answers now
// wins over the last attempt's code, and the card reads again by itself until
// the end state stands; the same after a removal.

const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null;
  export const CheckCircle2 = () => null;
  export const ShieldAlert = () => null;
  export const useMailOutgoingWords = () => ({ t: (key) => key, locale: 'en' });
  export const useNavigate = () => () => {};
  export const confirmAction = async () => false;
  export const sendWithSteps = async () => {};
  export const flowSteps = () => [];
  export const AdminInstallLink = ({ component }) => React.createElement('install', { component });
  export const Button = ({ children }) => React.createElement('button', null, children);
  export const inputClass = '';
  export const RemoteGate = ({ remote, children }) => remote.state === 'known' ? children(remote) : remote.previous ? children(remote.previous) : null;
  export const useDraft = (base) => ({ values: undefined, base, count: 0, saving: false, isChanged: () => false, isMoved: () => false });
  export const useSaveWords = () => (key) => key;
  export const ChangedMark = () => null;
  export const SaveBar = () => null;
  export const ServerMovedNote = () => null;
  export const changedRowClass = '';
`);
const shared = sharedLayer(stub);
const own = Object.fromEntries(['/ui', '/draft', '/SaveBar', '/words', '/confirmAction', '/requestProgress', '/AdminInstallLink', '/mailOutgoing'].map((name) => [name, stub]));
const { OutgoingMailSettings } = await import(shared.compile('components/OutgoingMailSettings.tsx', { ...own, '/lib/remote': remoteURL }));
const { invalidate } = await import(remoteURL);

const settings = { enabled: true, mailbox_per_hour: 500, domain_per_hour: 750, subscription_per_hour: 1000, new_mailbox_per_hour: 50, new_mailbox_hours: 24, spike_factor: 5, spike_minimum: 50, refusal_pause: 0 };
const missing = { state: 'refused', code: 'OUTGOING_MAIL_NOT_INSTALLED', detail: 'postfwd is not installed' };
const view = (installed, apply) => ({ settings, apply, paused: [], server: { postfix: true, installed, service_active: installed } });

test('installed: the card says so at once, reads again by itself, and ends with the limits in force; removed: it says that', async () => {
  let answer = view(false, missing);
  let reads = 0;
  const timers = new Map();
  const saved = { fetch: globalThis.fetch, setInterval: globalThis.setInterval, clearInterval: globalThis.clearInterval, window: globalThis.window, document: globalThis.document };
  globalThis.fetch = async (url) => {
    if (String(url).includes('/report')) return Response.json({ senders: [] });
    reads += 1;
    return Response.json(answer);
  };
  globalThis.setInterval = (run, ms) => { const id = Symbol('timer'); timers.set(id, { run, ms }); return id; };
  globalThis.clearInterval = (id) => { timers.delete(id); };
  const settled = async () => { for (let i = 0; i < 10; i++) await new Promise((resolve) => setImmediate(resolve)); };
  const every = () => [...timers.values()].map((timer) => timer.ms);
  const pass = async () => act(async () => { for (const timer of [...timers.values()]) timer.run(); await settled(); });
  let tree;
  const state = () => tree.root.findAll((node) => node.props['data-outgoing-state'] !== undefined && typeof node.type === 'string')[0].props['data-outgoing-state'];
  const install = () => tree.root.findAll((node) => node.type === 'install').length;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(OutgoingMailSettings)); await settled(); });
    assert.equal(state(), 'mout.state.notInstalled');
    assert.equal(install(), 1);
    assert.deepEqual(every(), [15000]);

    // A component operation ended: the card is read again without a reload.
    answer = view(true, missing);
    const before = reads;
    await act(async () => { invalidate('components'); await settled(); });
    assert.equal(reads, before + 1, 'the end of a component operation did not read the card again');
    assert.equal(state(), 'mout.state.applying', 'the last attempt’s code won over what the server answers');
    assert.equal(install(), 0);
    assert.deepEqual(every(), [5000]);

    // Another mail change is on its way: it keeps reading.
    answer = view(true, { state: 'refused', code: 'OUTGOING_MAIL_BUSY' });
    await pass();
    assert.equal(state(), 'mout.state.busy');
    assert.deepEqual(every(), [5000]);

    // In force: said, and nothing is asked any more.
    answer = view(true, { state: 'applied' });
    await pass();
    assert.equal(state(), 'mout.state.on');
    assert.deepEqual(every(), []);

    // Removed: the stored "applied" does not win either.
    answer = view(false, { state: 'applied' });
    await act(async () => { invalidate('components'); await settled(); });
    assert.equal(state(), 'mout.state.notInstalled');
    assert.equal(install(), 1);
  } finally {
    if (tree) await act(async () => tree.unmount());
    Object.assign(globalThis, saved);
  }
});

test('the new state is said in both languages', () => {
  for (const words of [enMailOutgoing, trMailOutgoing]) assert.ok(words['mout.state.applying']);
});
