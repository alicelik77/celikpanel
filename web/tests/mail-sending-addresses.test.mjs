// Every address mail leaves from (23 Dec 2026), mounted with the real words:
// the wrong address, what is there, what it must be, who changes it, the exact
// values with a copy button; the one button adds the shown record and reads
// the check again; a record that is there is only shown.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

const words = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const state = globalThis.__msa = { locale: 'en', confirms: [], refreshed: [], results: [] };
state.t = (key, vars) => (words[state.locale][key] ?? key).replace(/\{(\w+)\}/g, (all, name) => vars?.[name] ?? all);
const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__msa;
  export const AlertTriangle = () => null, useNavigate = () => () => true;
  export const useI18n = () => ({ t: s.t, locale: s.locale });
  export const Link = ({ to, children, ...rest }) => React.createElement('a', { href: to, ...rest }, children);
  export const refreshRemote = (url) => s.refreshed.push(url);
  export const flowSteps = (t, flow, ids) => ids;
  export const sendWithSteps = (report, labels, t, key, send) => send({ 'X-Request': '1' });
  export const confirmAction = async (request) => { s.confirms.push(request); s.results.push(await request.action(() => {})); return true; };
`);
const shared = sharedLayer(stub);
const own = { '/lib/confirmAction': stub, '/lib/remote': stub, '/lib/requestProgress': stub };
const { MailSendingAddresses } = await import(shared.compile('components/MailSendingAddresses.tsx', own));

const host = 'mail.example.test';
const v6 = '2001:db8::15';
const ok4 = { family: 'ipv4', ip: '192.0.2.15', code: 'ok', ptr: host, expected: host };
const missing = { state: 'missing', name: host, type: 'AAAA', content: v6, zone: 'example.test', editor_path: '/domains/infrastructure/example.test', can_add: true };
let tree;
const mount = async (props, locale = 'en') => {
  Object.assign(state, { locale, confirms: [], refreshed: [], results: [] });
  await act(async () => {
    tree = Renderer.create(React.createElement(MailSendingAddresses, { healthURL: '/health', expected: host, addresses: [], hostRecords: [], spf: null, admin: true, ...props }));
  });
};
const text = (node = tree.toJSON()) => (node === null ? '' : typeof node === 'string' ? node : Array.isArray(node) ? node.map((n) => text(n)).join(' ') : text(node.children ?? []));
const copies = () => tree.root.findAll((n) => n.type === 'code' && String(n.props.className).includes('select-all')).map((n) => n.children.join(''));
const press = (label) => tree.root.findAll((n) => n.type === 'button' && n.children.includes(label));

test('nothing is said when every address is right, and nothing by an older server part', async () => {
  await mount({ addresses: [ok4, { ...ok4, family: 'ipv6', ip: v6 }] });
  assert.equal(tree.toJSON(), null);
  await mount({});
  assert.equal(tree.toJSON(), null);
});

test('a wrong reverse name: which address, what is there, what it must be, who changes it, one block to copy', async () => {
  for (const locale of ['en', 'tr']) {
    await mount({ addresses: [ok4, { family: 'ipv6', ip: v6, code: 'wrong_name', ptr: 'old.example.test', expected: host }] }, locale);
    const said = text();
    for (const part of [v6, 'old.example.test', host, 'Gmail', words[locale]['mail.addr.provider']]) assert.ok(said.includes(part), `${locale}: ${part}`);
    assert.ok(!said.includes('192.0.2.15'), 'the right address is not complained about');
    assert.deepEqual(copies(), [v6, host]);
    assert.equal(tree.root.findAll((n) => n.type === 'section').length, 1);
    assert.doesNotMatch(said, /\{\w+\}|mail\.addr\./);
  }
});

test('could not be looked up is not said as missing', async () => {
  await mount({ addresses: [ok4, { family: 'ipv6', ip: v6, code: 'unknown', expected: host }] });
  assert.match(text(), /could not be looked up just now/);
  assert.doesNotMatch(text(), /Gmail|hosting provider/);
  assert.deepEqual(copies(), []);
});

test('the button adds exactly the shown record after a confirmation and reads the check again', async () => {
  const sent = [];
  const original = globalThis.fetch;
  globalThis.fetch = async (url, options) => { sent.push([url, options.method, JSON.parse(options.body)]); return Response.json({ success: true, publication: 'published' }); };
  try {
    await mount({ addresses: [ok4, { family: 'ipv6', ip: v6, code: 'host_record', ptr: host, expected: host }], hostRecords: [missing] });
    const [button] = press('Add the AAAA record');
    await act(async () => { await button.props.onClick(); });
    assert.match(state.confirms[0].message, new RegExp(`example\\.test: ${host} AAAA ${v6}\\.`));
    assert.deepEqual(sent, [['/api/v1/dns/mail-host-address', 'POST', { name: host, content: v6 }]]);
    assert.equal(state.results[0].state, 'done');
    assert.match(state.results[0].message, /may see it a little later/);
    assert.deepEqual(state.refreshed, ['/health']);
    globalThis.fetch = async () => Response.json({ error: 'x', code: 'MAIL_HOST_ADDRESS_OTHER' }, { status: 409 });
    await act(async () => { await button.props.onClick(); });
    assert.deepEqual(state.results[1], { state: 'blocked', reason: words.en['err.MAIL_HOST_ADDRESS_OTHER'] });
  } finally {
    globalThis.fetch = original;
  }
});

test('another AAAA, a zone elsewhere and a record on its way have no button', async () => {
  await mount({ hostRecords: [{ ...missing, state: 'other', can_add: false, present: ['AAAA 2001:db8::99'] }] });
  assert.match(text(), /AAAA 2001:db8::99/);
  assert.match(text(), /does not change a record that is already there/);
  assert.equal(press('Add the AAAA record').length, 0);
  assert.equal(tree.root.findAll((n) => n.type === 'a')[0].props.href, missing.editor_path);
  await mount({ hostRecords: [{ ...missing, zone: '', editor_path: '', can_add: false }] });
  assert.match(text(), /not on this server/);
  assert.deepEqual(copies(), [host, v6]);
  assert.equal(press('Add the AAAA record').length, 0);
  await mount({ hostRecords: [{ ...missing, state: 'pending', can_add: false }] });
  assert.match(text(), /Nothing for you to do/);
  assert.deepEqual(copies(), []);
});

test('someone who cannot change the server gets one sentence, and the SPF record of their own domain', async () => {
  const spf = { name: 'shop.test', ip: v6, current: 'v=spf1 ip4:192.0.2.15 -all', suggested: `v=spf1 ip6:${v6} ip4:192.0.2.15 -all` };
  await mount({ admin: false, addresses: [{ family: 'ipv6', ip: v6, code: 'missing', expected: host }], hostRecords: [missing], spf });
  assert.match(text(), /administrator can fix this/);
  assert.equal(press('Add the AAAA record').length, 0);
  assert.deepEqual(copies(), ['shop.test', spf.suggested]);
});

test('a record that is missing or not seen yet comes before the reverse name', async () => {
  for (const [state_, can_add] of [['missing', true], ['pending', false]]) {
    await mount({ addresses: [ok4, { family: 'ipv6', ip: v6, code: 'missing', expected: host }], hostRecords: [{ ...missing, state: state_, can_add }] });
    const said = text();
    const first = said.indexOf('First the AAAA record above');
    assert.ok(first > said.indexOf(`AAAA record`) && first < said.indexOf('Only the company you rent'), state_);
    const blocks = tree.root.findAll((n) => n.type === 'div' && n.props['data-mail-address-problem']).map((n) => n.props['data-mail-address-problem']);
    assert.deepEqual(blocks, [`host-${state_}`, 'reverse']);
  }
  await mount({ addresses: [ok4, { family: 'ipv6', ip: v6, code: 'missing', expected: host }] });
  assert.doesNotMatch(text(), /First the/);
});

test('the record CelikPanel added by itself is said in one line', async () => {
  await mount({ addresses: [ok4], added: { ...missing, state: 'added' } }, 'tr');
  assert.equal(text(), `${host} için AAAA kaydını (${v6}) CelikPanel kendisi ekledi.`);
});

const setup = await import(shared.compile('components/SetupMailAddresses.tsx', { '/MailSendingAddresses': shared.compile('components/MailSendingAddresses.tsx', own) }));
test('the end of the setup: nothing when both are right, the same block when one is wrong, said as not known otherwise', async () => {
  const original = globalThis.fetch;
  const Probe = () => { const s = setup.useSetupMailAddresses(true); Probe.last = s; return React.createElement(setup.SetupMailAddresses, { state: s }); };
  let answer;
  globalThis.fetch = async () => Response.json(answer);
  const view = (code, more = {}) => ({ expected_ptr: host, addresses: [ok4, { family: 'ipv6', ip: v6, code, expected: host, ...more }], host_records: null, host_added: null });
  state.locale = 'en';
  try {
    answer = view('ok');
    await act(async () => { tree = Renderer.create(React.createElement(Probe)); });
    assert.equal(tree.toJSON(), null);
    assert.equal(Probe.last.answers, true);
    answer = view('wrong_name', { ptr: 'old.example.test' });
    await act(async () => { await Probe.last.retry(); });
    assert.match(text(), /To do for mail/);
    assert.match(text(), /does not wait for this/);
    assert.deepEqual(copies(), [v6, host]);
    answer = view('unknown');
    await act(async () => { await press('Check again')[0].props.onClick(); });
    assert.match(text(), /not known yet/);
    assert.equal(Probe.last.todo, false);
  } finally {
    globalThis.fetch = original;
  }
  assert.throws(() => setup.decodeSetupMailAddresses({ addresses: [] }));
});
