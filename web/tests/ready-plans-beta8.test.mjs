// The ready plans and the plan form's hints (beta.8, 23 December 2026).
//
// - A ready plan is stored under a fixed English name and shown in the
//   reader's language until it gets another name; the shown name typed back
//   is the stored one.
// - Until its first save its rights are the rule the server works out; the
//   form shows what that is today and sends rights only when a tick changed.
// - An empty limit says "no limit" alone, or, under the field and in full,
//   what applies instead.
//
// Hazır planlar okuyanın dilinde görünür; boş sınır alanının anlamı alanın
// altında tam okunur.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { apiErrorURL, compileSource, dataModule, reactURL, readyPlansURL, remoteURL, replaceLazyImport, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const { en: enShell } = await import(new URL('../src/i18n/en.ts', import.meta.url).href);
const { tr: trShell } = await import(new URL('../src/i18n/tr.ts', import.meta.url).href);
globalThis.readyPlansPage = { locale: 'tr', words: { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } } };
const say = (locale) => (key, vars) => String(globalThis.readyPlansPage.words[locale][key] ?? key)
  .replace(/\{(\w+)\}/g, (all, name) => (vars && vars[name] !== undefined ? String(vars[name]) : all));
globalThis.readyPlansPage.say = say;

const icons = ['AlertTriangle', 'Check', 'Info', 'X', 'Lock', 'Copy', 'Layers', 'Pencil', 'Plus', 'Trash2', 'Save', 'XCircle', 'Loader2'];
const stub = dataModule(`
  import React from '${reactURL}';
  ${icons.map((name) => `export const ${name} = () => null;`).join('\n')}
  export const useI18n = () => ({ locale: globalThis.readyPlansPage.locale, t: globalThis.readyPlansPage.say(globalThis.readyPlansPage.locale) });
  export const useNavigate = () => () => true;
  export const showToast = () => {};
`);
const shared = sharedLayer(stub);
const rightsURL = compileSource('lib/rights.ts', () => apiErrorURL);
const rights = await import(rightsURL);
const { planText, planChoice, plannedName } = await import(readyPlansURL());
const own = {
  '/lib/rights': rightsURL,
  '/lib/settingLimits': compileSource('lib/settingLimits.ts', (specifier) => { throw new Error(specifier); }),
  '/lib/accounts': compileSource('lib/accounts.ts', (specifier) => (specifier.endsWith('/remote') ? remoteURL : shared.resolve(specifier))),
  '/lib/appCatalog': compileSource('lib/appCatalog.ts', (specifier) => shared.resolve(specifier)),
};
own['/BlockingProblems'] = shared.compile('components/BlockingProblems.tsx', own);
own['/RightsSetEditor'] = shared.compile('components/RightsSetEditor.tsx', own);
const quietLimits = dataModule('export const PlanLimitsSection = () => null; export const CustomLimitsSection = () => null;');
const limitsURL = shared.compile('components/PlanLimitsSection.tsx', own);
own['/AccountRights'] = replaceLazyImport(shared.compile('components/AccountRights.tsx', own), quietLimits, limitsURL);
const { PlanEditor, ResellerPlansTab } = await import(replaceLazyImport(shared.compile('components/PlanRights.tsx', own), quietLimits, limitsURL));

const except = ['app:n8n', 'permission:program_apps', 'permission:service_apps', 'permission:ssh', 'permission:vpn', 'runtime:program'];
const readyRights = { all_permissions: false, all_software: false, permissions: [], software: [], ready: true, except };
const starter = { id: 1, name: 'Ready plan: Starter', max_domains: 1, max_databases: 2, max_email_accounts: 10, disk_quota_mb: 5120, bandwidth_quota_mb: 0, rights: readyRights, ceilings: { 'mail.outgoing.mailbox': 100 } };
const grantor = {
  subscription_id: 0, state: 'unlimited', unrestricted: false, own: { all_permissions: true, all_software: true, permissions: [], software: [] },
  permissions: rights.PERMISSION_IDS.map((id) => ({ id, granted: id !== 'nginx_directives' })),
  software: [{ id: 'component:php-fpm:8.4', granted: true }, { id: 'component:php-fpm:8.3', granted: false }, { id: 'app:n8n', granted: true }, { id: 'runtime:program', granted: true }],
};
const limits = { scope: 'administrator', limits: [
  { key: 'ftp.max_logins', unit: 'count', ceiling: null, min: 0, max: 1000 },
  { key: 'php.memory_limit_mb', unit: 'mb', ceiling: 512, min: 32, max: 4096 },
  { key: 'cron.min_interval_minutes', unit: 'min', floor: true, ceiling: 5, min: 1, max: 1440 },
  { key: 'site.memory_mb', unit: 'mb', ceiling: null, default: 3072, min: 64, max: 1048576 },
] };

const answer = (status, body) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const settle = async () => { for (let i = 0; i < 8; i++) await act(async () => { await new Promise((resolve) => setTimeout(resolve, 0)); }); };
const textOf = (node) => (node === null || node === undefined || typeof node === 'boolean' ? '' : typeof node === 'string' || typeof node === 'number' ? String(node) : Array.isArray(node) ? node.map(textOf).join(' ') : textOf(node.children));

async function mount(element, locale = 'tr', plans = []) {
  globalThis.readyPlansPage.locale = locale;
  const calls = [];
  const original = globalThis.fetch;
  globalThis.fetch = async (url, init = {}) => {
    const call = { url: String(url), method: init.method ?? 'GET', body: init.body ? JSON.parse(init.body) : undefined };
    calls.push(call);
    if (call.url.startsWith('/api/v1/rights/setting-limits')) return answer(200, limits);
    if (call.url.startsWith('/api/v1/rights/catalog')) return answer(200, { rights: grantor });
    if (call.url.startsWith(rights.RESELLER_PLANS_URL) && call.method === 'GET') return answer(200, { plans });
    return answer(200, { success: true });
  };
  let tree;
  await act(async () => { tree = Renderer.create(element); });
  await settle();
  return {
    tree, text: () => textOf(tree.toJSON()),
    input: (id) => tree.root.find((node) => node.type === 'input' && node.props.id === id),
    type: async (id, value) => { await act(async () => tree.root.find((node) => node.type === 'input' && node.props.id === id).props.onChange({ target: { value } })); await settle(); },
    press: async (node) => { await act(async () => { await node.props.onClick({}); }); await settle(); },
    save: () => tree.root.findAll((node) => node.type === 'button' && node.props['data-save'] !== undefined)[0],
    writes: () => calls.filter((call) => call.method !== 'GET'),
    done: async () => { await act(async () => tree.unmount()); globalThis.fetch = original; },
  };
}

test('ready plans are worded in the reader\'s language; the owner\'s own names never are', () => {
  const [en, tr] = [say('en'), say('tr')];
  const words = ['Starter', 'Standard', 'Pro', 'Reseller Starter', 'Reseller Standard', 'Reseller Pro'].map((name) => `Ready plan: ${name}`);
  assert.deepEqual(words.map((name) => planText(name, en)), ['Starter', 'Standard', 'Pro', 'Reseller Starter', 'Reseller Standard', 'Reseller Pro']);
  assert.deepEqual(words.map((name) => planText(name, tr)), ['Başlangıç', 'Standart', 'Pro', 'Bayi Başlangıç', 'Bayi Standart', 'Bayi Pro']);
  assert.equal(planText('Starter', tr), 'Starter');
  assert.equal(planText('constructor', tr), 'constructor');
  assert.equal(planText(undefined, tr), '');
  assert.equal(planChoice(starter, tr), 'Başlangıç (hazır plan)');
  assert.equal(planChoice({ name: 'Başlangıç' }, tr), 'Başlangıç');
  assert.equal(plannedName('Başlangıç', starter.name, tr), starter.name);
  assert.equal(plannedName('Başlangıç 2', starter.name, tr), 'Başlangıç 2');
  assert.equal(rights.stateName('plan', starter.name, tr), 'Plan: Başlangıç');
});

test('a ready plan reads as what is offered today without the closed list, and says so in its row', () => {
  const selection = rights.selectionOf(readyRights, grantor);
  assert.deepEqual(selection.software, ['component:php-fpm:8.4']);
  for (const id of ['ssh', 'vpn', 'service_apps', 'program_apps', 'nginx_directives']) assert.ok(!selection.permissions.includes(id), id);
  assert.ok(selection.permissions.includes('mail'));
  assert.equal(rights.rightsSummary(readyRights, say('en')), 'Everything offered, with exceptions');
  const view = rights.decodeRightsView({ ...grantor, state: 'plan', plan_id: 1, plan_name: starter.name, own: readyRights });
  assert.deepEqual([view.own.ready, view.own.except], [true, except]);
});

test('editing a ready plan: the shown name, the note, and only what was changed', async () => {
  const view = await mount(React.createElement(PlanEditor, { kind: 'customer', initial: rights.editedFromCustomerPlan(starter), grantor, grantorIsReseller: false, onClose: () => {} }));
  try {
    assert.equal(view.input('plan-customer-1-name').props.value, 'Başlangıç');
    const note = textOf(view.tree.root.find((node) => node.props['data-ready-plan-note'] !== undefined && typeof node.type === 'string'));
    assert.match(note, /hazır bir plandır/);
    for (const id of ['ssh', 'vpn', 'service_apps', 'program_apps']) assert.ok(note.includes(say('tr')(`rights.perm.${id}`)), note);
    // The name typed away and back is no change.
    await view.type('plan-customer-1-name', 'Başlangı');
    await view.type('plan-customer-1-name', 'Başlangıç');
    assert.equal(view.writes().length, 0);
    await view.type('plan-customer-1-ceiling-ftp-max_logins', '7');
    await view.press(view.save());
    assert.equal(view.writes().length, 1);
    const { body } = view.writes()[0];
    assert.equal(body.name, 'Ready plan: Starter', 'the stored name was replaced by its translation');
    assert.equal(body.rights, undefined, 'the server writes the rights out');
    assert.deepEqual(body.ceilings, { 'mail.outgoing.mailbox': 100, 'ftp.max_logins': 7 });
  } finally {
    await view.done();
  }
});

test('an empty limit: "no limit" alone inside, anything longer in full under the field', async () => {
  for (const [locale, none, lines] of [
    ['tr', 'sınır yok', ['Boşsa: en çok 512 MB', 'Boşsa: en az 5 dk', 'Boşsa: varsayılan değer, 3 GB']],
    ['en', 'no limit', ['Empty: up to 512 MB', 'Empty: at least 5 min', 'Empty: the default, 3 GB']],
  ]) {
    const view = await mount(React.createElement(PlanEditor, { kind: 'customer', initial: { ...rights.NEW_PLAN }, grantor, grantorIsReseller: false, onClose: () => {} }), locale);
    try {
      assert.equal(view.input('plan-customer-0-ceiling-ftp-max_logins').props.placeholder, none);
      const under = view.tree.root.findAll((node) => node.props['data-plan-limit-above'] !== undefined && typeof node.type === 'string');
      assert.deepEqual(under.map(textOf), lines);
      for (const line of under) {
        const input = view.tree.root.find((node) => node.type === 'input' && node.props['aria-describedby'] === line.props.id);
        assert.equal(input.props.placeholder, undefined, 'a longer hint is inside a field it does not fit');
      }
    } finally {
      await view.done();
    }
  }
});

test('the reseller plans: the ready mark, and a new plan starts with the numbers of Standard', async () => {
  const plan = (id, name, extra) => ({ id, name, max_customers: 10, max_domains: 20, max_databases: 40, max_email_accounts: 100, disk_quota_mb: 51200, ...extra });
  const view = await mount(React.createElement(ResellerPlansTab), 'tr', [plan(1, 'Bayi Başlangıç'), plan(2, 'Ready plan: Reseller Starter', { rights: readyRights })]);
  try {
    const rows = view.tree.root.findAll((node) => node.type === 'tr').slice(1).map((row) => textOf(row.findAllByType('td')[0]));
    assert.deepEqual(rows.map((row) => row.replace(/\s+/g, ' ')), ['Bayi Başlangıç', 'Bayi Başlangıç Hazır'], 'the owner\'s plan and the ready one cannot be told apart');
    await view.press(view.tree.root.find((node) => node.type === 'button' && node.props['data-plan-add'] !== undefined));
    await settle();
    await view.type('plan-reseller-0-name', 'Yeni');
    await view.press(view.save());
    const { name, max_customers, max_domains, max_databases, max_email_accounts, disk_quota_mb, traffic_quota_mb } = view.writes()[0].body;
    assert.deepEqual([name, max_customers, max_domains, max_databases, max_email_accounts, disk_quota_mb, traffic_quota_mb], ['Yeni', 25, 50, 100, 250, 102400, 0]);
    // A new service plan keeps the numbers it had.
    assert.deepEqual(rights.NEW_PLAN.numbers, { max_customers: 0, max_domains: 5, max_databases: 10, max_email_accounts: 50, disk_quota_mb: 10240, traffic_quota_mb: 0 });
  } finally {
    await view.done();
  }
});
