// The SPF, DKIM and DMARC cards (24 Dec 2026), mounted with the real words:
// what stands there and what would stand there are both shown before the
// press; a record that must not be completed has no button and says why, who
// acts and what this server needs; the press sends the value that was shown;
// changing the DMARC policy says that the rest stays.
//
// SPF, DKIM ve DMARC kartları: basmadan önce şu anki ve yeni değer görünür;
// tamamlanamayan kaydın düğmesi yoktur, nedeni ve gereken değer yazılıdır.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

const words = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const state = globalThis.__mrc = { locale: 'en', toasts: [] };
const say = (key, vars, locale = state.locale) => (words[locale][key] ?? key).replace(/\{(\w+)\}/g, (all, name) => vars?.[name] ?? all);
state.t = (key, vars) => say(key, vars);
const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__mrc;
  ${['AlertTriangle', 'ShieldCheck', 'KeyRound', 'FileCheck2', 'Copy', 'Plus', 'Info', 'RefreshCw'].map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => ({ t: s.t, locale: s.locale });
  export const useNavigate = () => () => true;
  export const useAuth = () => ({ role: 'customer' });
  export const showToast = (...args) => s.toasts.push(args);
`);
const { MailAuthPanel } = await import(sharedLayer(stub).compile('components/MailAuthPanel.tsx'));

const AUTH = '/api/v1/domains/1/mail/auth';
const domain = 'shop.test';
const spf = (extra) => ({ name: domain, recommended: '', zone_value: '', dns_value: '', resolved: true, status: 'ok', ...extra });
const present = 'v=spf1 include:_spf.mailer.test ip4:192.0.2.15 -all';
const completed = 'v=spf1 include:_spf.mailer.test ip4:192.0.2.15 ip6:2001:db8::15 -all';
const theirs = 'v=DMARC1; p=none; rua=mailto:reports@shop.test; pct=50';
const choice = (policy) => theirs.replace('p=none', `p=${policy}`);
const answer = (extra = {}) => ({
  domain, zone_exists: true, dns_management_mode: 'local', dkim_selector: 'celik', signing_installed: true, dkim_signed: true,
  spf: spf({ current: [present], recommended: present }),
  dkim: spf({ name: `celik._domainkey.${domain}`, recommended: 'v=DKIM1; k=rsa; p=AAA' }),
  dmarc: spf({ name: `_dmarc.${domain}`, recommended: theirs, current: [theirs], policy: 'none', choices: { none: theirs, quarantine: choice('quarantine'), reject: choice('reject') } }),
  ...extra,
});

const originalFetch = globalThis.fetch;
globalThis.window ??= globalThis;
const textOf = (node) => (typeof node === 'string' ? node : (node.children ?? []).map(textOf).join(' '));
async function mounted(view, body, { locale = 'en', refuse } = {}) {
  Object.assign(state, { locale, toasts: [] });
  const calls = [];
  globalThis.fetch = async (path, options = {}) => {
    calls.push({ path: String(path), method: options.method ?? 'GET', body: options.body ? JSON.parse(options.body) : null });
    if (options.method === 'POST') return refuse ? Response.json({ code: refuse, message: 'the server’s words' }, { status: 409 }) : Response.json({ success: true });
    return Response.json(view);
  };
  let tree;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(MailAuthPanel, { domainId: 1 })); });
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 0)); });
    const card = (title) => tree.root.findByProps({ 'data-mail-record': title });
    const buttons = (title, label) => card(title).findAll((node) => node.type === 'button' && textOf(node).includes(label));
    await body({ calls, tree, card, buttons, text: (title) => textOf(card(title)) });
  } finally {
    if (tree) await act(async () => tree.unmount());
    globalThis.fetch = originalFetch;
  }
}

test('an SPF record without an address of the server shows both values and sends the one shown', async () => {
  for (const locale of ['en', 'tr']) {
    await mounted(answer({ spf: spf({ status: 'incomplete', current: [present], new: completed, recommended: completed, needs: 'ip6:2001:db8::15', missing: ['2001:db8::15'] }) }), async ({ calls, buttons, text }) => {
      const shown = text('SPF');
      for (const part of [present, completed, say('mailauth.value.now'), say('mailauth.value.new'), say('mailauth.spf.incomplete', { ips: '2001:db8::15' }), say('mailauth.spf.incompleteHere')]) assert.ok(shown.includes(part), `${locale}: ${part}\n${shown}`);
      assert.equal(buttons('SPF', say('mailauth.apply')).length, 0);
      const [press] = buttons('SPF', say('mailauth.update'));
      await act(async () => press.props.onClick());
      assert.deepEqual(calls.filter((call) => call.method === 'POST').map((call) => call.body), [{ record: 'spf', value: completed }]);
      assert.deepEqual(state.toasts.map(([tone, message]) => [tone, message]), [['success', say('mailauth.updated')]]);
    }, { locale });
  }
});

test('a right SPF record is shown as it is, without a button', async () => {
  for (const status of ['ok', 'served']) {
    await mounted(answer({ spf: spf({ status, current: [present], recommended: present }) }), async ({ card, text }) => {
      assert.ok(text('SPF').includes(present), text('SPF'));
      assert.equal(card('SPF').findAll((node) => node.type === 'button').length, 1, 'only Copy');
    });
  }
});

test('a record that cannot be completed says why and what is needed, and has no button', async () => {
  for (const locale of ['en', 'tr']) {
    for (const problem of ['several', 'redirect', 'lookups', 'unreadable']) {
      const current = problem === 'several' ? [present, 'v=spf1 mx -all'] : [present];
      await mounted(answer({ spf: spf({ status: 'review', current, problem, needs: problem === 'several' ? '' : 'ip4:192.0.2.15', missing: ['192.0.2.15'], recommended: present }) }), async ({ buttons, text }) => {
        const shown = text('SPF');
        assert.ok(shown.includes(say(`mailauth.spf.${problem}`, { name: domain, ips: '192.0.2.15' })), shown);
        assert.ok(shown.includes(say('mailauth.status.review')));
        for (const value of current) assert.ok(shown.includes(value));
        if (problem !== 'several') assert.ok(shown.includes(say('mailauth.value.needs')) && shown.includes('ip4:192.0.2.15'));
        assert.equal(buttons('SPF', say('mailauth.update')).length + buttons('SPF', say('mailauth.apply')).length, 0);
      }, { locale });
    }
  }
});

test('with external DNS the card gives the new value and no button', async () => {
  await mounted(answer({ dns_management_mode: 'external', zone_exists: false, spf: spf({ status: 'incomplete', current: [present], new: completed, missing: ['2001:db8::15'], recommended: completed }) }), async ({ buttons, text }) => {
    assert.ok(text('SPF').includes(completed) && text('SPF').includes(say('mailauth.spf.incompleteElsewhere')));
    assert.equal(buttons('SPF', say('mailauth.update')).length, 0);
  });
});

test('the DMARC policy starts at the present one; another one shows the new record and keeps the rest', async () => {
  const quarantined = { ...answer().dmarc, recommended: choice('quarantine'), current: [choice('quarantine')], policy: 'quarantine' };
  await mounted(answer({ dmarc: quarantined }), async ({ calls, card, buttons, text }) => {
    const select = card('DMARC').findByType('select');
    assert.equal(select.props.value, 'quarantine');
    assert.equal(buttons('DMARC', say('mailauth.update')).length, 0, 'nothing would change');
    await act(async () => select.props.onChange({ target: { value: 'reject' } }));
    for (const part of [choice('quarantine'), choice('reject'), say('mailauth.dmarc.keeps')]) assert.ok(text('DMARC').includes(part), part);
    await act(async () => buttons('DMARC', say('mailauth.update'))[0].props.onClick());
    assert.deepEqual(calls.filter((call) => call.method === 'POST').map((call) => call.body), [{ record: 'dmarc', value: choice('reject'), dmarc_policy: 'reject' }]);
  });
  await mounted(answer({ dmarc: { ...answer().dmarc, status: 'ok', choices: undefined, problem: 'several', current: [theirs, choice('reject')] } }), async ({ card, text }) => {
    assert.ok(text('DMARC').includes(say('mailauth.dmarc.several', { name: `_dmarc.${domain}` })));
    assert.equal(card('DMARC').findAllByType('select').length, 0);
  });
});

test('another DKIM record at the name is kept: both are shown and there is no button', async () => {
  const dkim = { ...answer().dkim, status: 'missing', zone_value: 'v=DKIM1; k=rsa; p=THEIRS' };
  await mounted(answer({ dkim, dkim_owner_record: true }), async ({ buttons, text }) => {
    for (const part of ['p=THEIRS', 'p=AAA', say('mailauth.ownerRecord', { name: dkim.name })]) assert.ok(text('DKIM').includes(part), part);
    assert.equal(buttons('DKIM', say('mailauth.apply')).length, 0);
  });
});

test('a record that changed meanwhile: the reason is said once and the card is read again', async () => {
  await mounted(answer({ spf: spf({ status: 'incomplete', current: [present], new: completed, missing: ['2001:db8::15'], recommended: completed }) }), async ({ calls, buttons, tree }) => {
    await act(async () => buttons('SPF', say('mailauth.update'))[0].props.onClick());
    await act(async () => { await new Promise((resolve) => setTimeout(resolve, 0)); });
    const all = textOf(tree.root);
    assert.ok(all.includes(say('mailauth.refused.changed')), all);
    assert.ok(!all.includes('the server’s words'));
    assert.equal(calls.filter((call) => call.method === 'GET').length, 2);
  }, { refuse: 'MAIL_RECORD_CHANGED' });
});
