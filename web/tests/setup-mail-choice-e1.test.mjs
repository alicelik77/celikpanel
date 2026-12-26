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
import { enSetupDNS } from '../src/i18n/setupDNS/en.ts';
import { trSetupDNS } from '../src/i18n/setupDNS/tr.ts';

// The question's own words load with its module; the test's catalogue holds them too, for say().
// The setup wizard's route words (its loading line and failed load) are setupDNS's.
const words = { ...enShell, ...enScreens, ...enSetupDNS, ...enPart };
const trWords = { ...trShell, ...trScreens, ...trSetupDNS, ...trPart };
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
// The same steps module whose question loads through globalThis.loadChoice(): a load can hang or fail (review should-fix 4).
const loadingSteps = (() => {
  const source = Buffer.from(stepsURL.slice(stepsURL.indexOf(',') + 1), 'base64').toString();
  const replaced = source.split(`import('${choiceURL}')`).join('globalThis.loadChoice()');
  assert.notEqual(replaced, source, 'the question is not loaded lazily');
  return 'data:text/javascript;base64,' + Buffer.from(replaced).toString('base64');
})();
const { SetupBlockers: LoadingBlockers } = await import(loadingSteps);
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
  // A scan that failed is unread too (one another change holds is "held": its own test).
  await mount({ scan: () => answer({ error: 'scan failed' }, 500) });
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

test('a busy package manager is read again a few times; still busy, it is said as busy and Confirm stays closed', async () => {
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
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'busy');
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

const confirmNow = async () => {
  await press('data-setup-mail-remove');
  await settle();
  await act(async () => { confirmButton().props.onClick(); });
  await settle(30);
};
const sentRemovals = () => requests.filter((request) => request.path === '/api/v1/service/uninstall');

test('a refusal that changed nothing is an unmet prerequisite; a failure before the change says so; each says who acts and how the setup resumes', async () => {
  for (const [step, state, next, code, status] of [['check', 'blocked', 'setup.mailChoice.blockedNext', 'REMOVAL_NEEDS_TOGETHER', 409],
    // Failed before anything changed (the check step): a verified failure, with what to do next.
    ['check', 'failed', 'setup.mailChoice.failedBeforeChange', 'SERVICE_UNINSTALL_FAILED', 500],
    // Refused by the package manager's check inside the removal step, before anything changed: the owner decides.
    ['remove', 'blocked', 'setup.mailChoice.refusedOthers', 'REMOVAL_WOULD_REMOVE_OTHERS', 409],
    // The package manager could not show what it takes, or the request named a package the Agent never takes: nothing changed.
    ['remove', 'blocked', 'setup.mailChoice.simFailed', 'REMOVAL_SIMULATION_FAILED', 409],
    ['check', 'blocked', 'setup.mailChoice.notConfirmable', 'REMOVAL_NOT_CONFIRMABLE', 409]]) {
    await mount({ uninstall: () => answer({ error: 'refused', code, details: ['bsd-mailx'] }, status, { 'X-CelikPanel-Operation-Step': step }) });
    try {
      await confirmNow();
      const end = globalThis.operationEnds.at(-1);
      assert.equal(end.state, state, code);
      assert.ok(end.reason.includes(say(next)), code);
      if (state === 'blocked') assert.equal(end.actor, 'administrator', code);
      if (code === 'REMOVAL_WOULD_REMOVE_OTHERS') assert.ok(end.reason.includes('bsd-mailx'), end.reason);
      assert.deepEqual(removals, [false], code);
      assert.equal(sentRemovals().length, 1);
      assert.equal(byData('data-setup-mail-pending').length, 0, `${code}: told as not known`);
      // A package the window had not shown means what the removal takes changed: the window reads again (never sends again).
      await settle(30);
      assert.equal(byData('data-setup-mail-preview').length, code === 'REMOVAL_WOULD_REMOVE_OTHERS' ? 1 : 0, `${code}: the window opened again or did not`);
      assert.equal(sentRemovals().length, 1);
    } finally { await unmount(); }
  }
});

// Review M2: after Exim really was removed, a later step's failure (502 with
// mutation_applied) is never "Exim was not removed": each code its own
// sentence, the catalogue is read again, and the server's English stays off
// the Turkish screen.
test('after the removal changed the server, a later step\'s failure says so in its own words and the catalogue is read again', async () => {
  const cases = [['FIREWALL_SYNC_FAILED', 'setup.mailChoice.after.firewall', 'failed', 'firewall'], ['MAIL_FILTER_SYNC_FAILED', 'setup.mailChoice.after.mailFilter', 'failed', 'firewall'],
    ['SERVICE_STATE_REFRESH_FAILED', 'setup.mailChoice.after.refresh', 'unknown', 'refresh'], ['SERVICE_UNINSTALL_PARTIAL', 'setup.mailChoice.after.partial', 'failed', 'remove'],
    ['SOMETHING_NEW_FAILED', 'setup.mailChoice.after.other', 'failed', 'refresh']];
  for (const catalogue of [words, trWords]) {
    for (const [code, key, state, step] of cases) {
      const raw = 'firewall apply: nft exited 1 after the service mutation';
      await mount({ uninstall: () => answer({ error: raw, code, mutation_applied: true }, 502, { 'X-CelikPanel-Operation-Step': step }) }, { catalogue });
      try {
        await confirmNow();
        const end = globalThis.operationEnds.at(-1);
        assert.equal(end.state, state, code);
        assert.equal(end.reason, catalogue[key], `${code}: ${end.reason}`);
        assert.ok(!end.reason.includes(catalogue['setup.mailChoice.refusedNow']), `${code}: told as not removed`);
        if (state === 'failed') assert.equal(end.actor, 'administrator');
        assert.ok(!end.reason.includes(raw), `${code}: the server's English was shown`);
        assert.deepEqual(removals, [true], `${code}: the catalogue was not read again`);
        assert.equal(sentRemovals().length, 1);
      } finally { await unmount(); }
    }
  }
  for (const [code, key] of cases.map(([code, key]) => [code, key])) assert.ok(trPart[key] && trPart[key] !== enPart[key], `${code}: no Turkish sentence`);
});

// dpkg refuses the removal until the owner has run one command: the window
// names it in the reader's language in place of the general sentence.
test('a removal dpkg refuses names the one command the owner runs', async () => {
  const code = 'SERVICE_UNINSTALL_PARTIAL', command = 'sudo dpkg --configure -a';
  for (const [catalogue, pattern] of [[words, /package removal did not finish.*stopped before it was finished.*run this command on the server.*sudo dpkg --configure -a$/], [trWords, /paket kaldırma tamamlanmadı.*bitmeden durmuş.*bu komutu sunucuda çalıştırın.*sudo dpkg --configure -a$/]]) {
    await mount({ uninstall: () => answer({ error: 'English', code, reason: 'package_manager_interrupted', vars: { command }, mutation_applied: true }, 502, { 'X-CelikPanel-Operation-Step': 'remove' }) }, { catalogue });
    try {
      await confirmNow();
      const end = globalThis.operationEnds.at(-1);
      assert.equal(end.state, 'failed');
      assert.equal(end.actor, 'administrator');
      assert.match(end.reason, pattern);
      assert.equal(end.fix?.label, catalogue['services.operation.finishPackages']);
    } finally { await unmount(); }
  }
  // Refused before anything changed: the same button, and Exim is still there.
  await mount({ uninstall: () => answer({ error: 'English', code: 'SERVICE_UNINSTALL_REFUSED', reason: 'package_dependencies_missing', vars: { command: 'sudo apt-get install --fix-broken' } }, 409, { 'X-CelikPanel-Operation-Step': 'remove' }) });
  try {
    await confirmNow();
    const end = globalThis.operationEnds.at(-1);
    assert.equal(end.state, 'blocked');
    assert.match(end.reason, /sudo apt-get install --fix-broken$/);
    assert.equal(end.fix?.label, words['services.operation.finishPackages']);
    assert.deepEqual(removals, [false], 'Exim was said to be gone');
  } finally { await unmount(); }
  // The question itself could not be answered for that reason: it says so, and Confirm stays closed.
  await mount({ impact: preview({ simulation: { ...preview().simulation, state: 'unknown', package_repair: { reason: 'package_dependencies_missing', command: 'sudo apt-get install --fix-broken' } } }) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'repair');
    assert.ok(label(tree.root).includes(say('services.operation.packageMissing')));
    assert.ok(label(tree.root).includes('sudo apt-get install --fix-broken'));
    assert.ok(confirmButton().props.disabled);
  } finally { await unmount(); }
});

test('a late or failed answer after the check is not known: Remove stays closed, the request is followed, and nothing is sent again', async () => {
  for (const status of [500, 502, 503, 504]) {
    await mount({ uninstall: () => answer({ error: 'agent: context deadline exceeded', code: 'AGENT_UNAVAILABLE' }, status, { 'X-CelikPanel-Operation-Step': 'remove' }),
      progress: () => answer({ state: 'running', step: 'remove' }) });
    try {
      await confirmNow();
      const end = globalThis.operationEnds.at(-1);
      assert.equal(end.state, 'unknown', String(status));
      assert.equal(end.reason, say('setup.mailChoice.unknownAnswer'));
      assert.equal(byData('data-setup-mail-pending').length, 1, `${status}: not followed`);
      assert.ok(byData('data-setup-mail-remove')[0].props.disabled, `${status}: a second removal was offered`);
      assert.ok(globalThis.sessionStorage.getItem('celikpanel.op.setup.mailRemoval'), `${status}: a reload would not follow it`);
      assert.deepEqual(removals, [true]);
      assert.equal(sentRemovals().length, 1);
    } finally { await unmount(); }
  }
  // Followed until that request ended; then the catalogue is read again and Remove opens.
  let done = false;
  await mount({ uninstall: () => answer({ error: 'late', code: 'AGENT_UNAVAILABLE' }, 504, { 'X-CelikPanel-Operation-Step': 'remove' }),
    progress: () => answer(done ? { state: 'done', response_status: 200, step: 'refresh', answer: { removed: true } } : { state: 'running', step: 'remove' }) });
  try {
    await confirmNow();
    assert.equal(byData('data-setup-mail-pending').length, 1);
    done = true;
    await settle(5300);
    assert.equal(byData('data-setup-mail-pending').length, 0, 'still pending after the request ended');
    assert.ok(!byData('data-setup-mail-remove')[0].props.disabled);
    assert.deepEqual(removals, [true, true]);
    assert.equal(globalThis.sessionStorage.getItem('celikpanel.op.setup.mailRemoval'), null);
    assert.equal(sentRemovals().length, 1);
  } finally { await unmount(); }
});

test('what the removal takes changed after it was shown: nothing changed, the window reads again by itself and nothing is sent again', async () => {
  let reads = 0;
  await mount({ impact: () => { reads += 1; return preview(); },
    uninstall: () => answer({ error: 'what removing exim takes with it changed', code: 'REMOVAL_PLAN_CHANGED' }, 409, { 'X-CelikPanel-Operation-Step': 'remove' }) });
  try {
    await confirmNow();
    const end = globalThis.operationEnds.at(-1);
    assert.equal(end.state, 'blocked');
    assert.equal(end.reason, say('setup.mailChoice.changed'));
    await settle(30);
    assert.equal(byData('data-setup-mail-preview').length, 1, 'the window did not open again');
    assert.equal(reads, 2, 'the window did not read again');
    assert.equal(sentRemovals().length, 1, 'the removal was sent again');
    assert.deepEqual(removals, [false]);
  } finally { await unmount(); }
});

// The ruling of 19 December 2026: Debian's bsd-mailx goes with Exim on the
// same confirmation, named first; anything else keeps Confirm closed.
const withMailx = (extra = {}) => preview({ simulation: { ...preview().simulation, remove: [...EXIM_LIGHT, 'bsd-mailx'],
  collateral: [{ package: 'bsd-mailx', reason: 'reverse_dependency' }], refuses: true, refuses_confirmed: false, confirm_removals: ['bsd-mailx'], ...extra } });

test('bsd-mailx: named as going with Exim, explained with its reinstall command, Confirm opens and the confirmed set is sent as shown', async () => {
  await mount({ impact: withMailx(), uninstall: () => answer({ removed: true, success: true, removed_with_confirmation: ['bsd-mailx'] }, 200, { 'X-CelikPanel-Operation-Step': 'refresh' }) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'known');
    assert.equal(byData('data-setup-mail-refused').length, 0, 'bsd-mailx was told as a refusal');
    assert.deepEqual(byData('data-setup-mail-packages')[0].findAll((node) => node.type === 'span').map(label), [...EXIM_LIGHT, 'bsd-mailx']);
    const [also] = byData('data-setup-mail-also');
    assert.ok(also, 'bsd-mailx is not explained');
    assert.ok(label(also).includes(say('setup.mailChoice.alsoBsdMailx')) && label(also).includes('sudo apt install bsd-mailx'));
    assert.ok(!confirmButton().props.disabled, 'Confirm stayed closed for bsd-mailx');
    await act(async () => { confirmButton().props.onClick(); });
    await settle(30);
    assert.deepEqual(JSON.parse(sentRemovals()[0].body), { service_id: 'exim', confirmed_removals: ['bsd-mailx'] });
    const end = globalThis.operationEnds.at(-1);
    assert.equal(end.state, 'done');
    assert.equal(end.message, `${say('setup.mailChoice.done')} ${say('setup.mailChoice.doneAlso', { packages: 'bsd-mailx' })}`);
    assert.deepEqual(removals, [true]);
  } finally { await unmount(); }
  // Without bsd-mailx going along, nothing extra is sent.
  await mount();
  try {
    await confirmNow();
    assert.deepEqual(JSON.parse(sentRemovals()[0].body), { service_id: 'exim' });
  } finally { await unmount(); }
  // Anything else keeps Confirm closed and is named: another package, a second one beside bsd-mailx, a name the screen has no words for,
  // the Panel's refusal of the confirmed set, or bsd-mailx offered without being in what the package manager takes.
  for (const impact of [
    withMailx({ collateral: [{ package: 'bsd-mailx', reason: 'reverse_dependency' }, { package: 'mutt', reason: 'reverse_dependency' }], refuses_confirmed: true }),
    withMailx({ collateral: [{ package: 's-nail', reason: 'reverse_dependency' }], confirm_removals: ['s-nail'], refuses_confirmed: false }),
    withMailx({ refuses_confirmed: true }),
    withMailx({ refuses_confirmed: undefined }),
    withMailx({ collateral: [{ package: 'mutt', reason: 'reverse_dependency' }] }),
  ]) {
    await mount({ impact });
    try {
      await press('data-setup-mail-remove');
      await settle();
      assert.ok(confirmButton().props.disabled, JSON.stringify(impact.simulation));
      assert.equal(byData('data-setup-mail-refused').length, 1, JSON.stringify(impact.simulation));
      assert.equal(byData('data-setup-mail-also').length, 0);
      assert.equal(changes().length, 0);
    } finally { await unmount(); }
  }
  // The decoder takes along only what the Panel names, the package manager takes, and the screen has words for.
  assert.deepEqual(decodeSetupMailRemovalPreview(withMailx()).also, ['bsd-mailx']);
  assert.deepEqual(decodeSetupMailRemovalPreview(withMailx({ confirm_removals: ['bsd-mailx', 'mutt'] })).also, ['bsd-mailx']);
  assert.deepEqual(decodeSetupMailRemovalPreview(withMailx({ confirm_removals: undefined })).others, ['bsd-mailx']);
});

// Review of fix round 1, R1: the dialog lists exactly what the package manager's checked simulation removes,
// the automatically installed packages the removal leaves unused too, every name; one sentence says what those are.
test('what the purge removes is listed exactly as the simulation names it, orphans included and said, in English and Turkish', async () => {
  const everything = [...EXIM_LIGHT, 'bsd-mailx', 'liblockfile1', 'liblockfile-bin'];
  const withOrphans = withMailx({ remove: everything });
  for (const catalogue of [words, trWords]) {
    const copy = catalogue === trWords ? trPart : enPart;
    await mount({ impact: withOrphans, uninstall: () => answer({ removed: true, success: true, removed_with_confirmation: ['bsd-mailx'], removed_packages: everything }, 200, { 'X-CelikPanel-Operation-Step': 'refresh' }) }, { catalogue });
    try {
      await press('data-setup-mail-remove');
      await settle();
      assert.deepEqual(byData('data-setup-mail-packages')[0].findAll((node) => node.type === 'span').map(label), everything);
      const [unused] = byData('data-setup-mail-unused');
      assert.ok(unused, 'the packages left unused are not said');
      assert.equal(label(unused), fill(copy['setup.mailChoice.alsoUnused'], { packages: 'liblockfile1, liblockfile-bin' }));
      assert.ok(!/\d+ (more|daha)/.test(label(byData('data-setup-mail-preview')[0])), 'a name was hidden behind a count');
      assert.equal(byData('data-setup-mail-also').length, 1, 'the bsd-mailx sentence went away');
      assert.ok(!confirmButton().props.disabled);
      await act(async () => { confirmButton().props.onClick(); });
      await settle(30);
      // The end names every package the Agent says it removed.
      const end = globalThis.operationEnds.at(-1);
      assert.equal(end.state, 'done');
      assert.equal(end.message, [copy['setup.mailChoice.done'], fill(copy['setup.mailChoice.doneRemoved'], { packages: everything.join(', ') }),
        fill(copy['setup.mailChoice.doneAlso'], { packages: 'bsd-mailx' })].join(' '));
    } finally { await unmount(); }
  }
  // The list holds only Exim's own packages and bsd-mailx: no extra sentence.
  await mount({ impact: withMailx() });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.deepEqual(byData('data-setup-mail-packages')[0].findAll((node) => node.type === 'span').map(label), [...EXIM_LIGHT, 'bsd-mailx']);
    assert.equal(byData('data-setup-mail-unused').length, 0);
  } finally { await unmount(); }
  // No list, a malformed one or an empty one: no answer, and Confirm stays closed with nothing named.
  for (const remove of [undefined, 'exim4-base', [], [...EXIM_LIGHT, 7], [...EXIM_LIGHT, '']]) {
    assert.equal(decodeSetupMailRemovalPreview(withMailx({ remove })), null, JSON.stringify(remove));
    await mount({ impact: withMailx({ remove }) });
    try {
      await press('data-setup-mail-remove');
      await settle();
      assert.ok(confirmButton().props.disabled, JSON.stringify(remove));
      assert.equal(byData('data-setup-mail-packages').length, 0, JSON.stringify(remove));
      assert.equal(changes().length, 0);
    } finally { await unmount(); }
  }
});

test('the package manager busy and the server held each have their own sentence; opening again starts at the first frame', async () => {
  const busy = preview({ simulation: { ...preview().simulation, state: 'busy', remove: [], refuses: false } });
  let reads = 0;
  await mount({ impact: () => { reads += 1; return busy; } });
  try {
    await press('data-setup-mail-remove');
    await settle(6500);
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'busy');
    assert.ok(label(byData('data-setup-mail-busy')[0]).includes(say('setup.mailChoice.busy')));
    assert.ok(confirmButton().props.disabled);
    // The window reads again by itself while it is open, the sentence staying meanwhile.
    await settle(4200);
    assert.ok(reads > 4, 'the busy window did not read again');
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'busy');
    assert.equal(changes().length, 0);
  } finally { await unmount(); }
  // Another change holds the server and the stored record has no preview: held, with Retry.
  await mount({ scan: () => answer({ error: 'busy', code: 'server_setup_busy' }, 409), impact: { __status: 409, body: { error: 'held' } } });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'held');
    assert.ok(label(tree.root).includes(say('setup.mailChoice.held')));
    assert.ok(confirmButton().props.disabled);
  } finally { await unmount(); }
  // Held scan but the stored record answers: the preview is still shown.
  await mount({ scan: () => answer({ error: 'busy', code: 'server_setup_busy' }, 409) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'known');
  } finally { await unmount(); }
  // Cancel, then open again while the read hangs: the first frame, not the earlier answer.
  let hang = false;
  await mount({ impact: () => (hang ? new Promise(() => {}) : preview()) });
  try {
    await press('data-setup-mail-remove');
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'known');
    const cancel = tree.root.findAll((node) => node.type === 'button' && label(node) === say('common.cancel'))[0];
    await act(async () => { cancel.props.onClick(); });
    hang = true;
    await press('data-setup-mail-remove');
    assert.equal(byData('data-setup-mail-preview')[0].props['data-setup-mail-preview'], 'checking');
    assert.ok(confirmButton().props.disabled);
    assert.equal(changes().length, 0);
  } finally { await unmount(); }
});

test('after a reload in the middle of the removal the locked window follows it to its end and the setup reads the catalogue again', async () => {
  const id = 'a'.repeat(32);
  for (const [record, state, removed] of [[{ state: 'done', response_status: 200, step: 'refresh', answer: { removed: true, success: true } }, 'done', [true]],
    [{ state: 'done', response_status: 502, step: 'firewall', answer: { error: 'x', code: 'FIREWALL_SYNC_FAILED', mutation_applied: true } }, 'failed', [true]],
    [{ state: 'done', response_status: 409, step: 'check', answer: { error: 'x', code: 'REMOVAL_NEEDS_TOGETHER' } }, 'blocked', [false]]]) {
    let reads = 0;
    const server = { progress: () => { reads += 1; return answer(reads < 2 ? { state: 'running', step: 'remove' } : record); } };
    globalThis.bundleWords = words;
    globalThis.bundleLocale = 'en';
    globalThis.operationEnds = [];
    globalThis.operationSteps = [];
    globalThis.window = globalThis;
    globalThis.sessionStorage = storage();
    globalThis.sessionStorage.setItem('celikpanel.op.setup.mailRemoval', JSON.stringify({ id, at: Date.now() }));
    globalThis.document = { addEventListener() {}, removeEventListener() {}, getElementById: () => null, activeElement: null, body: { style: {} } };
    removals = [];
    serve(server);
    await act(async () => { tree = Renderer.create(React.createElement(SetupMailChoice, { row: eximRow(), onRemoved: (value) => removals.push(value) })); });
    try {
      await settle(2000);
      assert.ok(reads >= 2, 'the request was not followed');
      assert.equal(globalThis.operationEnds.at(-1)?.state, state, JSON.stringify(record));
      assert.deepEqual(removals, removed);
      assert.equal(sentRemovals().length, 0, 'a reload sent the removal');
      assert.ok(globalThis.operationSteps.length > 0, 'the window showed no steps');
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

test('the question loads on its own: its place shows a loading line, a failed load says so there with Retry and the owner\'s command, and the page stays', async () => {
  const catalog = { version: 1, inventory_state: 'ready', presets: { web: [], web_mail: ['postfix'], application: [], dns: [], custom: [] }, required_components: [],
    components: [eximRow(), { id: 'postfix', name: 'Postfix', category: 'email', dependencies: [], conflicts: ['exim'], supported: false, installed: false, wizard: 'choice' },
      { id: 'roundcube', name: 'Roundcube', category: 'email', dependencies: [], conflicts: [], supported: true, installed: false },
      { id: 'rspamd', name: 'Rspamd', category: 'email', dependencies: [], conflicts: [], supported: true, installed: false }] };
  const choice = await import(choiceURL);
  const errors = console.error;
  console.error = () => {};
  globalThis.bundleWords = words;
  serve();
  try {
    // A load still under way: the usual loading line, nothing else.
    globalThis.loadChoice = () => new Promise(() => {});
    await act(async () => { tree = Renderer.create(React.createElement(LoadingBlockers, { catalog, onRemoved: () => {} })); });
    await settle();
    assert.equal(byData('data-setup-mail-loading').length, 1, 'no loading line');
    assert.ok(label(tree.root).includes(say('setup.mailChoice.loading')));
    await act(async () => tree.unmount());
    // A failed load: said in its place, with Retry and today's block (the owner's command); the page did not fall.
    let loads = 0;
    let fail = true;
    globalThis.loadChoice = () => { loads += 1; return fail ? Promise.reject(new TypeError('Failed to fetch dynamically imported module')) : Promise.resolve(choice); };
    await act(async () => { tree = Renderer.create(React.createElement(LoadingBlockers, { catalog, onRemoved: () => {} })); });
    await settle();
    const [failed] = byData('data-setup-mail-load-failed');
    assert.ok(failed, 'the failed load is not said in its place');
    assert.ok(label(failed).includes(say('setup.mailChoice.loadFailed')));
    assert.ok(label(failed).includes(COMMAND), 'the owner\'s command is not beside it');
    assert.equal(byData('data-setup-blocker').length, 1);
    assert.ok(!/setup\.mailChoice\./.test(label(tree.root)), 'a key rendered as its name');
    // Retry loads again (a new load, not the failed one kept) and the question appears.
    fail = false;
    const retry = failed.findAll((node) => node.type === 'button' && label(node) === say('common.retry'))[0];
    await act(async () => { retry.props.onClick(); });
    await settle(30);
    assert.equal(loads, 2, 'Retry did not load again');
    assert.equal(byData('data-setup-mail-load-failed').length, 0);
    assert.equal(byData('data-setup-mail-choice').length, 1, 'the question did not appear after Retry');
    assert.equal(requests.length, 0, 'loading the question read or sent something');
    await act(async () => tree.unmount());
    // Turkish: the loading line and the failure are Turkish.
    globalThis.bundleWords = trWords;
    fail = true;
    await act(async () => { tree = Renderer.create(React.createElement(LoadingBlockers, { catalog, onRemoved: () => {} })); });
    await settle();
    assert.ok(label(tree.root).includes(trSetupDNS['setup.mailChoice.loadFailed']));
    assert.ok(!label(tree.root).includes(enSetupDNS['setup.mailChoice.loadFailed']));
    assert.notEqual(trSetupDNS['setup.mailChoice.loading'], enSetupDNS['setup.mailChoice.loading']);
  } finally {
    console.error = errors;
    if (tree) await act(async () => tree.unmount());
    tree = undefined;
    globalThis.bundleWords = words;
    delete globalThis.loadChoice;
  }
});

// The beta.3 check (19 Dec 2026, findings F-1 and F-2): Ubuntu 26.04 with Exim installed the usual way
// (`apt-get install exim4`). The removal names exim4 and bsd-mailx itself, so the package manager installs
// nothing and the owner confirms as on Debian; an answer that would INSTALL a mail server is said as an
// install, naming the installed package it is for and the owner's own command, never as packages it
// "would also remove".
const UBUNTU_EXIM = ['exim4', 'exim4-base', 'exim4-config', 'exim4-daemon-light'];
const UBUNTU_LIBS = ['libevent-2.1-7t64', 'libfile-fcntllock-perl', 'libgnutls-dane0t64', 'libidn12', 'libunbound8'];
const ubuntu = (extra = {}) => preview({ packages: UBUNTU_EXIM, mail_server_removal: facts({ packages: UBUNTU_EXIM }),
  simulation: { ...preview().simulation, remove: [...UBUNTU_EXIM, 'bsd-mailx', ...UBUNTU_LIBS], collateral: [{ package: 'bsd-mailx', reason: 'reverse_dependency' }],
    refuses: true, refuses_confirmed: false, confirm_removals: ['bsd-mailx'], ...extra } });
const installing = (neededBy) => [{ package: 'bsd-mailx', reason: 'reverse_dependency' },
  { package: 'postfix', reason: 'would_install', ...(neededBy ? { needed_by: neededBy } : {}) },
  { package: 'ssl-cert', reason: 'would_install', ...(neededBy ? { needed_by: neededBy } : {}) }];

test('Ubuntu\'s usual install: exim4 and bsd-mailx are named, the libraries said, Confirm opens and sends bsd-mailx', async () => {
  await mount({ impact: ubuntu(),
    uninstall: () => answer({ removed: true, success: true, removed_with_confirmation: ['bsd-mailx'], removed_packages: [...UBUNTU_EXIM, 'bsd-mailx', ...UBUNTU_LIBS] }, 200, { 'X-CelikPanel-Operation-Step': 'refresh' }) },
  { row: eximRow({ remove_command: 'apt-get purge exim4 exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy bsd-mailx' }) });
  try {
    // The command under the question names what the button names.
    assert.ok(label(byData('data-setup-mail-terminal')[0]).includes('apt-get purge exim4 exim4-base exim4-config exim4-daemon-light exim4-daemon-heavy bsd-mailx'));
    await press('data-setup-mail-remove');
    await settle();
    assert.equal(byData('data-setup-mail-refused').length, 0);
    assert.equal(byData('data-setup-mail-installs').length, 0);
    assert.deepEqual(byData('data-setup-mail-packages')[0].findAll((node) => node.type === 'span').map(label), [...UBUNTU_EXIM, 'bsd-mailx', ...UBUNTU_LIBS]);
    assert.ok(label(byData('data-setup-mail-unused')[0]).includes(UBUNTU_LIBS.join(', ')));
    assert.ok(label(byData('data-setup-mail-also')[0]).includes(say('setup.mailChoice.alsoBsdMailx')));
    assert.ok(!confirmButton().props.disabled);
    await act(async () => { confirmButton().props.onClick(); });
    await settle(30);
    assert.deepEqual(JSON.parse(sentRemovals()[0].body), { service_id: 'exim', confirmed_removals: ['bsd-mailx'] });
  } finally { await unmount(); }
  // bsd-mailx's sentence is true on both systems: it goes with Exim, never "the package manager removes it".
  assert.doesNotMatch(enPart['setup.mailChoice.alsoBsdMailx'], /so the package manager removes it with Exim/);
  assert.match(enPart['setup.mailChoice.alsoBsdMailx'], /so it goes with Exim \(otherwise the package manager would keep it by installing another mail server\)/);
  assert.match(trPart['setup.mailChoice.alsoBsdMailx'], /bu yüzden Exim ile birlikte gider \(yoksa paket yöneticisi onu tutmak için başka bir posta sunucusu kurardı\)/);
});

test('an answer that would install a mail server is said as an install, names the package it keeps and its command; Confirm stays closed', async () => {
  for (const [catalogue, part] of [[words, enPart], [trWords, trPart]]) {
    await mount({ impact: ubuntu({ collateral: installing(['mailutils']), refuses_confirmed: true }) }, { catalogue });
    try {
      await press('data-setup-mail-remove');
      await settle();
      const [refused] = byData('data-setup-mail-refused');
      assert.ok(refused, 'the refusal is not shown');
      const [installs] = byData('data-setup-mail-installs');
      const text = label(installs);
      assert.ok(text.includes(fill(part['setup.mailChoice.refusedInstalls'], { packages: 'postfix, ssl-cert', needers: 'mailutils' })), text);
      assert.ok(text.includes(fill(part['setup.mailChoice.refusedInstallsNext'], { needers: 'mailutils' })), text);
      assert.ok(text.includes('sudo apt-get remove mailutils'), text);
      // Never said as packages it would remove.
      assert.equal(byData('data-setup-mail-others').length, 0);
      assert.ok(!label(refused).includes(fill(part['setup.mailChoice.refusedOthers'] ?? '')));
      assert.ok(!label(refused).includes(catalogue['services.removal.sim.refused']));
      assert.ok(confirmButton().props.disabled);
      assert.equal(changes().length, 0);
    } finally { await unmount(); }
  }
  // Its reason not in the answer: said without a guess, with what the owner can do.
  await mount({ impact: ubuntu({ collateral: installing(undefined), refuses_confirmed: true }) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.ok(label(byData('data-setup-mail-installs')[0]).includes(say('setup.mailChoice.refusedInstallsUnknown', { packages: 'postfix, ssl-cert' })));
    assert.ok(confirmButton().props.disabled);
  } finally { await unmount(); }
  // An install and a package it would remove: both said, each as what it is.
  await mount({ impact: ubuntu({ collateral: [...installing(['mailutils']), { package: 'mutt', reason: 'reverse_dependency' }], refuses_confirmed: true }) });
  try {
    await press('data-setup-mail-remove');
    await settle();
    assert.equal(byData('data-setup-mail-installs').length, 1);
    assert.deepEqual(byData('data-setup-mail-others')[0].findAll((node) => node.type === 'span').map(label), ['mutt']);
  } finally { await unmount(); }
  const decoded = decodeSetupMailRemovalPreview(ubuntu({ collateral: [...installing(['mailutils', 'x;rm']), { package: 'mutt', reason: 'reverse_dependency' }], refuses_confirmed: true }));
  assert.deepEqual([decoded.installs, decoded.neededBy, decoded.others, decoded.also, decoded.refused], [['postfix', 'ssl-cert'], ['mailutils'], ['mutt'], ['bsd-mailx'], true]);
  // An install refuses even where the Panel's flags would not (the screen never confirms an install).
  assert.equal(decodeSetupMailRemovalPreview(ubuntu({ collateral: installing(['mailutils']), refuses_confirmed: false })).refused, true);
  // Every new sentence in both languages, Turkish not English.
  for (const key of ['setup.mailChoice.refusedInstalls', 'setup.mailChoice.refusedInstallsNext', 'setup.mailChoice.refusedInstallsUnknown', 'setup.mailChoice.refusedInstallsNow']) {
    assert.equal(typeof trPart[key], 'string', key);
    assert.notEqual(trPart[key], enPart[key], key);
  }
});

test('a removal refused as an install after the window: nothing changed, it says the install, and the window reads again', async () => {
  await mount({ uninstall: () => answer({ error: 'refused', code: 'REMOVAL_WOULD_INSTALL', details: ['postfix', 'ssl-cert'] }, 409, { 'X-CelikPanel-Operation-Step': 'remove' }) });
  try {
    await confirmNow();
    const end = globalThis.operationEnds.at(-1);
    assert.equal(end.state, 'blocked');
    assert.equal(end.actor, 'administrator');
    assert.equal(end.reason, `${say('setup.mailChoice.refusedNow')} ${say('setup.mailChoice.refusedInstallsNow', { packages: 'postfix, ssl-cert' })}`);
    assert.deepEqual(removals, [false]);
    await settle(30);
    assert.equal(byData('data-setup-mail-preview').length, 1, 'the window did not open again');
    assert.equal(sentRemovals().length, 1);
  } finally { await unmount(); }
});
