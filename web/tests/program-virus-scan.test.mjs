// 24 Dec 2026 (D-058): the switch "This program may have uploaded files
// checked for viruses". Nothing is sent before Save; the page says before it
// that the program restarts; each state of the scanner has its own sentence;
// the server's commands are the administrator's only. Test values only.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enProgramVirusScan } from '../src/i18n/programVirusScan/en.ts';
import { trProgramVirusScan } from '../src/i18n/programVirusScan/tr.ts';

const values = (text) => [...text.matchAll(/\{\w+\}/g)].map((match) => match[0]).sort();

test('every word exists in English and Turkish with the same values', () => {
  for (const key of Object.keys(enProgramVirusScan)) {
    assert.ok(trProgramVirusScan[key] && trProgramVirusScan[key] !== enProgramVirusScan[key], `${key} is not translated`);
    assert.deepEqual(values(trProgramVirusScan[key]), values(enProgramVirusScan[key]), key);
  }
});

test('the three program pages show the one switch', () => {
  for (const page of ['NodeSiteTools', 'DomainRuntimeApps', 'DomainServiceApps']) {
    assert.match(readFileSync(new URL(`../src/components/${page}.tsx`, import.meta.url), 'utf8'), /<ProgramVirusScan domainId=/, page);
  }
});

const stub = dataModule(`
  import React from '${reactURL}';
  ${['AlertTriangle', 'Bug', 'Info', 'Loader2', 'ShieldCheck', 'Check', 'X'].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => ({ locale: 'en', t: (key, vars) => vars && Object.keys(vars).length ? key + '[' + Object.values(vars).join('|') + ']' : key });
  export const useProgramVirusScanWords = useI18n;
  export const useAuth = () => ({ role: globalThis.scanTest.role });
  export const useNavigate = () => (to) => { globalThis.scanTest.visited.push(to); return true; };
  export const showToast = () => {};
`);
const shared = sharedLayer(stub);
const { ProgramVirusScan, decodeProgramVirusScan } = await import(shared.compile('components/ProgramVirusScan.tsx', { '/i18n/programVirusScan': stub }));

const off = { program: true, allowed: false, may_change: true, known: true, applied: true, own_variable: false, socket: '/run/door.sock', variable: 'CLAMD_SOCKET',
  file_limit_bytes: 25 * 1048576, door: 'none', scanner: 'scanning', scanner_program: 'ClamAV', scanner_component: 'clamav' };
const on = { ...off, allowed: true, door: 'open' };
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
let site = 0;

async function mounted(answer, body, { role = 'customer', put } = {}) {
  const original = globalThis.fetch;
  const calls = [];
  const state = { answer };
  globalThis.scanTest = { visited: [], role };
  globalThis.operationEnds = [];
  globalThis.fetch = async (url, options = {}) => {
    if (!String(url).includes('/program/virus-scan')) return Response.json({ state: 'running' });
    if ((options.method || 'GET') === 'GET') return state.answer instanceof Response ? state.answer.clone() : Response.json(state.answer);
    const sent = JSON.parse(options.body);
    calls.push(sent);
    if (put) return put(state, sent);
    state.answer = { ...on, allowed: sent.allowed, door: sent.allowed ? 'open' : 'none' };
    return Response.json({ ...state.answer, restarted: true });
  };
  let tree;
  try {
    site += 1;
    await act(async () => { tree = Renderer.create(React.createElement(ProgramVirusScan, { domainId: site, domainName: 'shop.example.test' })); for (let i = 0; i < 6; i++) await settled(); });
    const text = () => JSON.stringify(tree.toJSON());
    const find = (attribute) => tree.root.findAll((node) => typeof node.type === 'string' && node.props[attribute] !== undefined)[0];
    const pick = (value) => act(async () => { find('data-program-virus-scan-switch').props.onChange({ target: { checked: value } }); await settled(); });
    const press = (attribute) => act(async () => { find(attribute).props.onClick({}); for (let i = 0; i < 20; i++) await settled(); });
    await body({ text, find, pick, press, calls });
  } finally {
    if (tree) await act(async () => tree.unmount());
    globalThis.fetch = original;
    delete globalThis.scanTest;
  }
}

test('off says what it means, a tick sends nothing, and Save says the restart first', async () => {
  await mounted(off, async ({ text, find, pick, press, calls }) => {
    assert.ok(text().includes('progscan.off') && !text().includes('/run/door.sock') && !text().includes('progscan.restart'), text());
    await pick(true);
    assert.deepEqual(calls, []);
    assert.ok(text().includes('progscan.restart') && text().includes('progscan.on') && text().includes('progscan.account'), text());
    assert.ok(find('data-save-bar'));
    await press('data-save');
    assert.deepEqual(calls, [{ allowed: true }]);
    assert.ok(text().includes('/run/door.sock') && text().includes('progscan.variable[CLAMD_SOCKET]') && text().includes('progscan.answers[ClamAV]') && text().includes('progscan.protocol[25]'), text());
    assert.ok(!find('data-save-bar'));
  });
});

test('each state of the scanner has its own sentence; commands and buttons are the administrator’s', async () => {
  for (const [extra, sentence, forAdmin] of [
    [{}, 'progscan.answers[ClamAV]', null],
    [{ scanner: 'no_antivirus', door: 'closed' }, 'progscan.none[ClamAV]', 'progscan.install[ClamAV]'],
    [{ scanner: 'signatures', door: 'closed' }, 'progscan.getsReady[ClamAV]', null],
    [{ scanner: 'starting', door: 'closed' }, 'progscan.getsReady[ClamAV]', null],
    [{ scanner: 'stopped', door: 'closed' }, 'progscan.stopped[ClamAV]', 'progscan.openScanner[ClamAV]'],
    [{ scanner: 'unknown', door: 'closed' }, 'progscan.scannerUnknown', null],
    [{ door: 'closed' }, 'progscan.doorClosed', 'systemctl status'],
    [{ door: 'switched_off' }, 'progscan.doorOff', 'systemctl enable --now'],
  ]) {
    for (const role of ['customer', 'admin']) {
      await mounted({ ...on, ...extra }, ({ text }) => {
        assert.ok(text().includes(sentence), `${JSON.stringify(extra)}: ${text()}`);
        if (forAdmin) assert.equal(text().includes(forAdmin), role === 'admin', `${role}: ${forAdmin}`);
      }, { role });
    }
  }
});

test('a choice the server has not taken yet is said, and only a press sends it again', async () => {
  await mounted({ ...on, applied: false }, async ({ text, press, calls }) => {
    assert.ok(text().includes('progscan.notApplied') && !text().includes('progscan.answers'), text());
    assert.deepEqual(calls, []);
    await press('data-program-virus-scan-apply');
    assert.deepEqual(calls, [{ allowed: true }]);
    assert.ok(text().includes('progscan.answers[ClamAV]'), text());
  });
});

test('a refusal after the choice was saved shows the saved choice, not an unsaved one', async () => {
  const refuse = (reason, status) => (state) => {
    if (reason === 'server_unknown') state.answer = { program: true, allowed: true, may_change: true, known: false, applied: false, own_variable: false };
    return Response.json({ code: 'PROGRAM_VIRUS_SCAN', reason }, { status });
  };
  await mounted(off, async ({ text, find, pick, press }) => {
    await pick(true);
    await press('data-save');
    assert.ok(!find('data-save-bar') && text().includes('progscan.serverUnread'), text());
  }, { put: refuse('server_unknown', 409) });
  await mounted(off, async ({ find, pick, press }) => {
    await pick(true);
    await press('data-save');
    assert.ok(find('data-save-bar'), 'a refused choice stays unsaved');
  }, { put: refuse('busy', 409) });
});

test('an account the owner listed by hand is said, and switching off is not called done', async () => {
  const listed = { ...off, applied: false, allowed_by_owner: true };
  for (const role of ['customer', 'admin']) {
    await mounted(listed, ({ text, find }) => {
      assert.ok(text().includes('progscan.byOwner') && !text().includes('progscan.off') && !text().includes('progscan.notApplied') && !find('data-program-virus-scan-apply'), text());
      assert.equal(text().includes('/etc/celikpanel-virus-door/list/accounts'), role === 'admin');
    }, { role });
  }
  for (const [answer, state, reason] of [
    [listed, 'failed', 'progscan.byOwner'],
    [{ ...off, applied: false }, 'failed', 'progscan.notApplied'],
    [{ ...off, known: false, applied: false }, 'unknown', 'progscan.serverUnread'],
    [off, 'done', undefined],
  ]) {
    await mounted(on, async ({ pick, press }) => {
      await pick(false);
      await press('data-save');
      const end = globalThis.operationEnds.at(-1);
      assert.equal(end.state, state);
      if (reason) assert.equal(end.reason, reason);
    }, { put: (kept) => { kept.answer = answer; return Response.json({ ...answer, restarted: false }); } });
  }
});

test('a value of the program’s own is said and announces no restart', async () => {
  await mounted({ ...on, own_variable: true }, async ({ text, pick }) => {
    assert.ok(text().includes('progscan.ownVariable[CLAMD_SOCKET]') && !text().includes('progscan.variable['), text());
    await pick(false);
    assert.ok(!text().includes('progscan.restart'), text());
  });
});

test('nothing is shown without a program or to someone who may not see it; an unread state is said', async () => {
  await mounted({ ...off, program: false }, ({ text }) => assert.equal(text(), 'null'));
  await mounted(Response.json({ error: 'forbidden' }, { status: 403 }), ({ text }) => assert.equal(text(), 'null'));
  await mounted(Response.json({ error: 'x' }, { status: 500 }), ({ text }) => assert.ok(text().includes('progscan.unread'), text()));
  assert.throws(() => decodeProgramVirusScan({ allowed: true }));
});
