// The first setup asks which mail server to use when the server came with
// Exim (D-055's amendment, 19 December 2026). Mounted from source with the
// shipped confirmation, progress and refusal layers: the question is shown
// only for a row the Panel offers to remove; Keep Exim changes nothing; the
// confirmation shows what is deleted first and opens only once that was read;
// the removal is sent once, followed by the server's steps, and a lost answer
// is reconciled from the same request's record, never sent again.
// İlk kurulumun, sunucu Exim ile geldiğinde sorduğu posta sunucusu sorusu.
import assert from 'node:assert/strict';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, mailServerRemovalURL, phpToolsURL, reactURL, replaceLazyImport, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';
import { enSetupMailChoice as enPart } from '../src/i18n/setupMailChoice/en.ts';
import { trSetupMailChoice as trPart } from '../src/i18n/setupMailChoice/tr.ts';

// The question's own words load with its module; the test's catalogue holds them too, for say().
const words = { ...enShell, ...enScreens, ...enPart };
const trWords = { ...trShell, ...trScreens, ...trPart };
globalThis.bundleWords = words;
const fill = (text, vars = {}) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
const say = (key, vars = {}) => fill(globalThis.bundleWords[key] ?? key, vars);

const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null;
  const fill = (text, vars) => Object.entries(vars || {}).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
  const i18n = { t: (key, vars) => (globalThis.bundleWords?.[key] !== undefined ? fill(globalThis.bundleWords[key], vars) : key), get locale() { return globalThis.bundleLocale ?? 'en'; } };
  export const useI18n = () => i18n;
  export const useNavigate = () => () => true;
  export const setupDNSTranslation = () => undefined;
`);
const componentNameURL = compileSource('lib/componentName.ts', () => { throw new Error('componentName imports nothing'); });
const setupLibURL = compileSource('lib/serverSetup.ts', () => { throw new Error('serverSetup imports nothing'); });
const setupComponentsURL = compileSource('lib/serverSetupComponents.ts', () => setupLibURL);
// The question's own copy, the shipped module: its words come from it, not from the test's catalogue.
const copyEnURL = compileSource('i18n/setupMailChoice/en.ts', () => { throw new Error('the English copy imports nothing'); });
const copyTrURL = compileSource('i18n/setupMailChoice/tr.ts', () => copyEnURL);
const copyURL = compileSource('i18n/setupMailChoice.ts', (specifier) => (specifier.endsWith('/en') ? copyEnURL : copyTrURL));
const shared = sharedLayer(stub, { '/lib/componentName': componentNameURL, '/lib/serverSetupComponents': setupComponentsURL, '/lib/serverSetup': setupLibURL, '/i18n/setupMailChoice': copyURL });
// The dialog takes the removal facts' decoding and sentences from the Components module when it opens; that module
// re-exports them from lib/mailServerRemoval.ts and lib/phpTools.ts unchanged (so that they stay inside its chunk): the
// test gives those libs.
const componentsReExportsURL = dataModule(`export * from '${mailServerRemovalURL}'; export { answerBody } from '${phpToolsURL}';`);
const choiceURL = replaceLazyImport(shared.compile('components/SetupMailChoice.tsx'), './ServiceList', componentsReExportsURL);
const { SetupMailChoice } = await import(choiceURL);
const stepsURL = replaceLazyImport(shared.compile('components/ServerSetupWizardSteps.tsx'), './SetupMailChoice', choiceURL);
const { SetupBlockers } = await import(stepsURL);
const { decodeSetupComponentCatalog } = await import(setupComponentsURL);
const { decodeSetupMailRemovalPreview } = await import(shared.compile('lib/mailServerRemoval.ts'));

// --- What the Panel answers ---------------------------------------------------------
const COMMAND = 'apt-get purge exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy';
const EXIM_LIGHT = ['exim4-base', 'exim4-config', 'exim4-daemon-light'];
const eximRow = (extra = {}) => ({ id: 'exim', name: 'Exim', category: 'email', dependencies: [], conflicts: ['postfix'], supported: false, installed: true,
  wizard: 'unavailable', blocks: ['postfix', 'roundcube', 'rspamd'], remove_command: COMMAND, remove_deletes: '/etc/exim4', remove_offer: true, ...extra });
const facts = (extra = {}) => ({ server: 'exim', packages: EXIM_LIGHT, config_dir: '/etc/exim4', kept_files_dir: '/var/backups/celikpanel/kept',
  queue_dir: '/var/spool/exim4', queue_known: true, queued_messages: 1, ...extra });
const preview = (extra = {}) => ({ service_id: 'exim', removal: 'packages', has_units: true, setup_required: false, package_family: 'apt', packages: EXIM_LIGHT,
  all_versions: false, firewall_ports: ['25/tcp'], mail_filter_rewired: false, database_tools_reconfigured: false, required_by: [], bundles: [], hosted: null,
  simulation: { state: 'checked', remove: EXIM_LIGHT, collateral: [], bound_tools: [], default_runtime: false, refuses: false },
  plan: { blockers: [], together: [], stops: [], withdraws: [], withdraw_sets: 0, notes: [] }, mail_server_removal: facts(), ...extra });

const answer = (body, status = 200, headers = {}) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json', ...headers } });
let requests = [];
let tree;
let removals = [];
// server: { impact, uninstall, progress } - each a value or a function of the request.
function serve(server = {}) {
  requests = [];
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    const path = url.split('?')[0];
    const headers = init.headers ?? {};
    requests.push({ path, url, method: init.method ?? 'GET', headers, body: init.body });
    if (path === '/api/v1/managed-services/scan') return server.scan ? server.scan() : answer({ services: [] });
    if (path === '/api/v1/service/removal-impact') {
      const found = typeof server.impact === 'function' ? server.impact() : server.impact ?? preview();
      return found instanceof Promise ? found : (found.__status ? answer(found.body, found.__status) : answer(found));
    }
    if (path === '/api/v1/service/uninstall') return server.uninstall ? server.uninstall(headers) : answer({ removed: true, success: true });
    if (path.startsWith('/api/v1/operation-progress/')) return server.progress ? server.progress() : answer({ state: 'running', step: 'remove' });
    return answer({ error: 'no route' }, 404);
  };
}
const storage = () => { const kept = {}; return { getItem: (key) => kept[key] ?? null, setItem(key, value) { kept[key] = String(value); }, removeItem(key) { delete kept[key]; } }; };
async function settle(ms = 15) { await act(async () => { await new Promise((resolve) => setTimeout(resolve, ms)); }); }
async function mount(server, { catalogue = words, row = eximRow() } = {}) {
  globalThis.bundleWords = catalogue;
  globalThis.bundleLocale = catalogue === trWords ? 'tr' : 'en';
  globalThis.operationEnds = [];
  globalThis.operationSteps = [];
  globalThis.window = globalThis;
  globalThis.sessionStorage = storage();
  globalThis.document = { addEventListener() {}, removeEventListener() {}, getElementById: () => null, activeElement: null, body: { style: {} } };
  removals = [];
  serve(server);
  await act(async () => { tree = Renderer.create(React.createElement(SetupMailChoice, { row, onRemoved: (removed) => removals.push(removed) })); });
  await settle();
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.bundleWords = words;
  globalThis.bundleLocale = 'en';
}
const label = (node) => { const walk = (n) => (typeof n === 'string' ? n : (n.children || []).map(walk).join('')); return walk(node); };
const byData = (name) => tree.root.findAll((node) => node.props && node.props[name] !== undefined);
const press = async (name) => { const [button] = byData(name); assert.ok(button, `no ${name}`); await act(async () => { button.props.onClick(); }); await settle(); };
const confirmButton = () => byData('data-setup-mail-confirm').find((node) => typeof node.type !== 'string') ?? byData('data-setup-mail-confirm')[0];
const changes = () => requests.filter((request) => request.method !== 'GET' && request.path !== '/api/v1/managed-services/scan');

test('the question: Postfix recommended with Remove Exim…, Keep Exim, and the terminal command closed below; nothing is sent', async () => {
  await mount();
  try {
    const text = label(tree.root);
    for (const key of ['setup.mailChoice.title', 'setup.mailChoice.postfix', 'setup.mailChoice.postfixHelp', 'setup.mailChoice.remove',
      'setup.mailChoice.keep', 'setup.mailChoice.keepHelp', 'setup.mailChoice.terminal', 'setup.seat.resume']) assert.ok(text.includes(say(key)), key);
    assert.ok(text.includes(say('setup.seat.deletes', { program: 'Exim', path: '/etc/exim4' })));
    const [details] = byData('data-setup-mail-terminal');
    assert.equal(details.type, 'details');
    assert.equal(details.props.open, undefined, 'the terminal path is open by default');
    assert.ok(label(details).includes(COMMAND));
    assert.equal(requests.length, 0, 'the question read or sent something');
    assert.equal(byData('data-setup-mail-option').map((node) => node.props['data-setup-mail-option']).join(' '), 'postfix keep');
    // Keep Exim is a sentence, not an action.
    assert.equal(byData('data-setup-mail-option').find((node) => node.props['data-setup-mail-option'] === 'keep').findAll((node) => node.type === 'button').length, 0);
  } finally { await unmount(); }
});

test('the confirmation reads first and then names the packages, the folder, the kept place, "1 message" and what stays', async () => {
  await mount();
  try {
    await press('data-setup-mail-remove');
    await settle();
    const [body] = byData('data-setup-mail-preview');
    assert.equal(body.props['data-setup-mail-preview'], 'known');
    const text = label(body);
    assert.ok(text.includes(say('services.removal.removed.mailConfigFolder', { folder: '/etc/exim4', kept: '/var/backups/celikpanel/kept' })));
    assert.ok(text.includes(say('services.removal.removed.mailQueueOne', { queue: '/var/spool/exim4' })));
    assert.ok(text.includes(say('setup.mailChoice.stays')) && text.includes('Debian-exim'));
    assert.deepEqual(byData('data-setup-mail-packages')[0].findAll((node) => node.type === 'span').map(label), EXIM_LIGHT);
    assert.deepEqual(requests.map((request) => `${request.method} ${request.path}`), ['POST /api/v1/managed-services/scan', 'GET /api/v1/service/removal-impact']);
    assert.ok(!confirmButton().props.disabled);
    assert.equal(changes().length, 0, 'opening the confirmation changed something');
  } finally { await unmount(); }
});

test('an unread or refused preview keeps Confirm closed, says why, and Try again only reads again', async () => {
  for (const impact of [{ __status: 503, body: { error: 'unverified', code: 'SERVICE_STATE_UNVERIFIED' } }, preview({ mail_server_removal: undefined }),
    preview({ mail_server_removal: facts({ queued_messages: -1 }) }),
    // The package manager's own simulation was not checked (busy, unknown, missing): nothing is shown as known.
    preview({ simulation: { ...preview().simulation, state: 'unknown' } }),
    preview({ simulation: undefined })]) {
    await mount({ impact });
    try {
      await press('data-setup-mail-remove');
      await settle();
      assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'unknown', JSON.stringify(impact));
      assert.ok(label(tree.root).includes(say('services.removal.factsUnread', { name: 'Exim' })));
      assert.ok(confirmButton().props.disabled, 'Confirm opened without the facts');
      assert.equal(byData('data-setup-mail-packages').length, 0, 'a package was named before the facts');
      const retry = tree.root.findAll((node) => node.type === 'button' && label(node) === say('common.retry'))[0];
      await act(async () => { retry.props.onClick(); });
      await settle();
      assert.equal(requests.filter((request) => request.path === '/api/v1/service/removal-impact').length, 2);
      assert.equal(changes().length, 0);
    } finally { await unmount(); }
  }
  // A scan the server refuses is unread too.
  await mount({ scan: () => answer({ error: 'busy', code: 'server_setup_busy' }, 409) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'unknown');
  } finally { await unmount(); }
  for (const refused of [preview({ simulation: { ...preview().simulation, refuses: true } }), preview({ hosted: { kind: 'mail_addresses', count: 1, names: ['a@b'], blocks_removal: true } }),
    preview({ plan: { ...preview().plan, together: ['roundcube'] } })]) {
    await mount({ impact: refused });
    try {
      await press('data-setup-mail-remove');
      await settle();
      assert.equal(byData('data-setup-mail-refused').length, 1);
      assert.ok(label(byData('data-setup-mail-refused')[0]).includes(say('setup.mailChoice.refused')));
      assert.ok(confirmButton().props.disabled);
      assert.equal(changes().length, 0);
    } finally { await unmount(); }
  }
  // Debian's bsd-mailx needs a mail server: the package manager would take it too. The setup names it,
  // keeps Confirm closed and says who decides and what to do (the real check on Debian 13 found this case).
  await mount({ impact: preview({ simulation: { ...preview().simulation, collateral: [{ package: 'bsd-mailx', reason: 'reverse_dependency' }], refuses: true } }) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    const [refused] = byData('data-setup-mail-refused');
    assert.ok(refused, 'the refusal is not shown');
    assert.deepEqual(byData('data-setup-mail-others')[0].findAll((node) => node.type === 'span').map(label), ['bsd-mailx']);
    assert.ok(label(refused).includes(say('services.removal.sim.refused')) && label(refused).includes(say('setup.mailChoice.refusedOthers')));
    assert.equal(byData('data-setup-mail-packages').length, 0, 'what it deletes was shown as if the removal could run');
    assert.ok(confirmButton().props.disabled);
    assert.equal(changes().length, 0);
  } finally { await unmount(); }
});

test('a busy package manager is read again a few times; still busy, the preview is unread and Confirm stays closed', async () => {
  let reads = 0;
  const busy = preview({ simulation: { ...preview().simulation, state: 'busy', remove: [], refuses: false } });
  await mount({ impact: () => { reads += 1; return reads === 1 ? busy : preview(); } });
  try {
    await press('data-setup-mail-remove');
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'checking');
    assert.ok(confirmButton().props.disabled, 'Confirm opened on a busy answer');
    await settle(2300);
    assert.equal(reads, 2);
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'known');
    assert.ok(!confirmButton().props.disabled);
  } finally { await unmount(); }
  reads = 0;
  await mount({ impact: () => { reads += 1; return busy; } });
  try {
    await press('data-setup-mail-remove');
    await settle(6500);
    assert.equal(reads, 4, 'the busy answer was not read again, or read without end');
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'unknown');
    assert.ok(confirmButton().props.disabled);
    assert.equal(byData('data-setup-mail-packages').length, 0);
    assert.equal(changes().length, 0);
  } finally { await unmount(); }
});

test('Confirm sends one removal with its request identity, follows the steps and ends "Exim was removed"', async () => {
  await mount({ uninstall: () => answer({ removed: true, success: true, owner_files_copied: ['update-exim4.conf.conf'], owner_files_copy_dir: '/var/backups/celikpanel/kept/exim-1' }, 200, { 'X-CelikPanel-Operation-Step': 'refresh' }) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    await act(async () => { confirmButton().props.onClick(); });
    await settle(30);
    const sent = requests.filter((request) => request.path === '/api/v1/service/uninstall');
    assert.equal(sent.length, 1, 'the removal was sent more than once');
    assert.match(sent[0].headers['X-CelikPanel-Request-Id'] ?? '', /^[0-9a-f]{32}$/);
    assert.deepEqual(JSON.parse(sent[0].body), { service_id: 'exim' });
    const end = globalThis.operationEnds.at(-1);
    assert.equal(end.state, 'done');
    assert.equal(end.message, say('setup.mailChoice.done'));
    assert.deepEqual(end.kept.rows, [say('setup.mailChoice.doneKept', { n: 1, dir: '/var/backups/celikpanel/kept/exim-1' })]);
    assert.ok(globalThis.operationSteps.length > 0, 'no steps were shown');
    assert.deepEqual(globalThis.operationSteps[0].map((step) => step.id), ['check', 'remove', 'firewall', 'refresh']);
    assert.deepEqual(removals, [true], 'the setup was not told to read the catalogue again');
    assert.equal(byData('data-setup-mail-preview').length, 0, 'the confirmation stayed open');
  } finally { await unmount(); }
});

test('a refusal at the check is an unmet prerequisite; after it a verified failure; each says who acts and how the setup resumes', async () => {
  for (const [step, state, next, code, status] of [['check', 'blocked', 'setup.mailChoice.blockedNext', 'REMOVAL_NEEDS_TOGETHER', 409],
    ['remove', 'failed', 'setup.mailChoice.failedNext', 'SERVICE_UNINSTALL_FAILED', 500],
    // Refused by the package manager's check inside the removal step, before anything changed: the owner decides.
    ['remove', 'blocked', 'setup.mailChoice.refusedOthers', 'REMOVAL_WOULD_REMOVE_OTHERS', 409]]) {
    await mount({ uninstall: () => answer({ error: 'refused', code, details: ['bsd-mailx'] }, status, { 'X-CelikPanel-Operation-Step': step }) });
    try {
      await press('data-setup-mail-remove');
      await settle();
      await act(async () => { confirmButton().props.onClick(); });
      await settle(30);
      const end = globalThis.operationEnds.at(-1);
      assert.equal(end.state, state, step);
      assert.ok(end.reason.includes(say(next)), step);
      if (code === 'REMOVAL_WOULD_REMOVE_OTHERS') assert.ok(end.reason.includes('bsd-mailx') && end.actor === 'administrator', end.reason);
      assert.deepEqual(removals, [false]);
      assert.equal(requests.filter((request) => request.path === '/api/v1/service/uninstall').length, 1);
    } finally { await unmount(); }
  }
});

test('a lost answer is reconciled from the same request: never sent again; an unknown end offers no new removal', async () => {
  let progressReads = 0;
  await mount({
    uninstall: () => { throw new TypeError('network'); },
    progress: () => { progressReads += 1; return answer({ state: 'done', response_status: 200, step: 'refresh', answer: { removed: true, success: true } }); },
  });
  try {
    await press('data-setup-mail-remove');
    await settle();
    await act(async () => { confirmButton().props.onClick(); });
    await settle(40);
    assert.equal(requests.filter((request) => request.path === '/api/v1/service/uninstall').length, 1);
    assert.ok(progressReads > 0, 'the request\'s record was not read');
    assert.equal(globalThis.operationEnds.at(-1).state, 'done');
    assert.deepEqual(removals, [true]);
  } finally { await unmount(); }
  await mount({ uninstall: () => { throw new TypeError('network'); }, progress: () => answer({ error: 'gone' }, 404) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    await act(async () => { confirmButton().props.onClick(); });
    await settle(40);
    const end = globalThis.operationEnds.at(-1);
    assert.equal(end.state, 'unknown');
    assert.equal(end.reason, say('setup.mailChoice.unknown'));
    assert.equal(byData('data-setup-mail-pending').length, 1, 'the page does not say the end is not known yet');
    assert.ok(byData('data-setup-mail-remove')[0].props.disabled, 'a new removal was offered before the end was known');
    assert.equal(requests.filter((request) => request.path === '/api/v1/service/uninstall').length, 1);
    assert.ok(globalThis.sessionStorage.getItem('celikpanel.op.setup.mailRemoval'), 'a reload would not follow the removal');
  } finally { await unmount(); }
});

test('Turkish: every sentence is Turkish, no key or English left', async () => {
  await mount({}, { catalogue: trWords });
  try {
    await press('data-setup-mail-remove');
    await settle();
    const text = label(tree.root);
    assert.ok(text.includes(trPart['setup.mailChoice.title']) && text.includes(trPart['setup.mailChoice.stays']));
    assert.ok(!/setup\.(mailChoice|seat)\.|services\.removal\./.test(text), 'a key rendered as its name');
    for (const english of Object.values(enPart)) assert.ok(!text.includes(english), english);
    assert.ok(!/\{(program|path|folder|kept|queue|count|n|dir)\}/.test(text), 'a word left unfilled');
  } finally { await unmount(); }
  assert.deepEqual(Object.keys(trPart).sort(), Object.keys(enPart).sort());
});

test('the setup blocks: a row the Panel offers becomes the question; every other row, and an older answer, keep today\'s block', async () => {
  const catalog = (exim) => ({ version: 1, inventory_state: 'ready', presets: { web: [], web_mail: ['postfix'], application: [], dns: [], custom: [] }, required_components: [],
    components: [exim, { id: 'postfix', name: 'Postfix', category: 'email', dependencies: [], conflicts: ['exim'], supported: false, installed: false, wizard: 'choice' },
      { id: 'roundcube', name: 'Roundcube', category: 'email', dependencies: [], conflicts: [], supported: true, installed: false },
      { id: 'rspamd', name: 'Rspamd', category: 'email', dependencies: [], conflicts: [], supported: true, installed: false }] });
  globalThis.bundleWords = words;
  serve();
  const draw = async (props) => { await act(async () => { tree = Renderer.create(React.createElement(SetupBlockers, props)); }); await settle(); };
  try {
    await draw({ catalog: catalog(eximRow()), onRemoved: () => {} });
    assert.equal(byData('data-setup-mail-choice').length, 1);
    assert.equal(byData('data-setup-blockers').length, 0, 'today\'s block shown beside the question');
    await act(async () => tree.unmount());
    for (const [row, props] of [[eximRow({ remove_offer: undefined }), { onRemoved: () => {} }], [eximRow(), {}]]) {
      await draw({ catalog: catalog(row), ...props });
      assert.equal(byData('data-setup-mail-choice').length, 0);
      assert.equal(byData('data-setup-blocker').length, 1);
      assert.ok(label(tree.root).includes(say('setup.seat.owner')));
      await act(async () => tree.unmount());
    }
    assert.equal(requests.length, 0);
  } finally { tree = undefined; }
  // The decoder keeps the offer only as true, beside a checked command.
  const decoded = (row) => decodeSetupComponentCatalog(JSON.parse(JSON.stringify(catalog(row)))).components.find((item) => item.id === 'exim');
  assert.equal(decoded(eximRow()).remove_offer, true);
  for (const bad of [eximRow({ remove_offer: 'yes' }), eximRow({ remove_offer: false }), eximRow({ remove_command: 'rm -rf /' }), eximRow({ installed: false })]) {
    assert.equal(decoded(bad).remove_offer, undefined, JSON.stringify(bad));
  }
  // The preview decoder: facts or nothing.
  assert.equal(decodeSetupMailRemovalPreview(preview()).refused, false);
  assert.equal(decodeSetupMailRemovalPreview(preview({ mail_server_removal: undefined })), null);
  assert.equal(decodeSetupMailRemovalPreview({ removal: 'everything', mail_server_removal: facts() }), null);
});
