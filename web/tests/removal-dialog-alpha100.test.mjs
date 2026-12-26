// The removal dialog and the first Components visit, mounted (alpha.100, owner
// decision 2026-10-22). The page is drawn with the real shared layer from what
// the Panel answers. The dialog reads GET /api/v1/service/removal-impact once
// when it opens and says, by name, what the removal affects on this server, what
// the uninstall path removes and what it keeps; a read that fails says so and the
// removal stays allowed. The first visit opens the installed view; only a
// remembered "catalog" opens the catalogue.
// Kaldırma penceresi ve Bileşenler'in ilk ziyareti, bağlanmış olarak.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { en as enShellHalf } from '../src/i18n/en.ts';
import { enErrorsScreens as enErrorsPart } from '../src/i18n/screens/errors/en.ts';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { tr as trShellHalf } from '../src/i18n/tr.ts';
import { trErrorsScreens as trErrorsPart } from '../src/i18n/screens/errors/tr.ts';
import { enComponentsScreens as enComponents } from '../src/i18n/screens/components/en.ts';
import { trComponentsScreens as trComponents } from '../src/i18n/screens/components/tr.ts';

const words = { ...enShellHalf, ...enErrorsPart, ...enScreens };
const trWords = { ...trShellHalf, ...trErrorsPart, ...trScreens };
globalThis.bundleWords = words;
const fill = (text, vars = {}) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
const say = (key, vars = {}) => fill(words[key] ?? key, vars);

const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');
const icons = new Set(['AlertTriangle']);
for (const path of ['components/ServiceList.tsx', 'components/FirewallPanel.tsx', 'components/ReadyBundleStrip.tsx', 'components/LifeLine.tsx', 'lib/componentIcons.tsx']) {
  for (const match of source(path).matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
    for (const item of match[1].split(',')) {
      const icon = item.replace(/\btype\b/, '').trim().split(/\s+as\s+/)[0];
      if (icon && icon !== 'LucideIcon') icons.add(icon);
    }
  }
}

const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const fill = (text, vars) => Object.entries(vars || {}).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
  const i18n = { t: (key, vars) => (globalThis.bundleWords?.[key] !== undefined ? fill(globalThis.bundleWords[key], vars) : key), locale: 'en' };
  export const useI18n = () => i18n;
  export const useNavigate = () => () => true;
  export const useLocation = () => ({ hash: '', pathname: '/components', search: '' });
  export const useNavigationBlocker = () => {};
  export const Link = (props) => React.createElement('a', null, props.children);
  export const showToast = (...args) => globalThis.bundleToasts.push(args);
  export const PageHeader = () => null;
  export const ServiceActionNotice = () => null, isServiceActionOutcome = () => false;
  export const FirewallNoSSHAcknowledgement = () => null, readFirewallSSHReason = () => null, FirewallSSHReasonLine = () => null;
  export const useAuth = () => ({ role: 'admin', user: { username: 'admin', role: 'admin' } });
  export const useServerSetup = () => null;
  // alpha.114: the in-place mail dialog has its own mounted tests (batch3).
  export const MailSetupDialog = () => null;
  export const createPortal = (node) => node;
  export const scanRefusedBySetup = () => false;
`);
const shared = sharedLayer(stub);
const lib = (path, more = {}) => shared.compile(path, more);
const operationURL = lib('components/ComponentOperation.tsx');
const trackerURL = dataModule(`
  import React from '${reactURL}';
  export * from '${operationURL}';
  const store = globalThis.bundleTracker = { listeners: new Set(), calls: [], state: null,
    set(next) { store.state = { ...store.state, ...next }; for (const listener of store.listeners) listener(); } };
  store.state = { operation: null, failure: null, catalogSnapshot: null, locked: false, checking: false, startInstall: async () => true };
  export const useComponentOperation = () => React.useSyncExternalStore(
    (listener) => { store.listeners.add(listener); return () => store.listeners.delete(listener); },
    () => store.state,
  );
`);
const pieces = {
  '/lib/mailProfileText': lib('lib/mailProfileText.ts'),
  '/lib/componentName': lib('lib/componentName.ts'),
  '/lib/readyBundles': lib('lib/readyBundles.ts', { '/mailProfileText': lib('lib/mailProfileText.ts') }),
  '/lib/componentIcons': lib('lib/componentIcons.tsx'),
};
const page = await import(lib('components/ServiceList.tsx', {
  '/ComponentOperation': trackerURL,
  '/lib/serverSetup': lib('lib/serverSetup.ts'),
  '/WebmailRepairButton': lib('components/WebmailRepairButton.tsx'),
  '/ReadyBundleStrip': lib('components/ReadyBundleStrip.tsx', pieces),
  ...pieces,
}));
const { ServiceList, decodeRemovalImpact, removalSentences } = page;
globalThis.window ??= globalThis;

// --- What the Panel answers ---------------------------------------------------------
const component = (id, category, installed, extra = {}) => ({
  id, name: id, description: `${id} on this server`, icon: '', category,
  status: installed ? 'active (running)' : 'not_installed', is_installed: installed, versions: [], packages: [id], ...extra,
});
const profile = (id) => ({ id, name: id, description: `${id} profile`, status: 'available', available: true, verified: false, latest_attempt_status: 'none', services: ['postfix'] });
const SERVER = [
  component('nginx', 'web', true),
  component('php-fpm', 'web', true, { kind: 'runtime', versions: ['8.4'] }),
  component('phpmyadmin', 'database', true, { kind: 'tool' }),
  component('mariadb', 'database', true, { packages: ['mariadb-server'] }),
  component('postgresql', 'database', true),
  component('postfix', 'email', true),
  component('rspamd', 'email', true),
  component('roundcube', 'email', true, { kind: 'tool', packages: [] }),
  component('certbot', 'security', true, { kind: 'tool' }),
  component('cron', 'system', true),
  component('fail2ban', 'security', true),
  component('nftables', 'security', true, { kind: 'tool' }),
  component('valkey', 'cache', true),
  component('spamassassin', 'email', true),
  component('wireguard', 'security', true),
  component('redis', 'cache', false),
];
const payload = (services = SERVER) => ({
  scanned_at: new Date().toISOString(),
  dns_identity_ready: true,
  mail_hostname: { current: 'server1', hostname: '', source: '', current_usable: true, will_set_hostname: false },
  profiles: [profile('core-mail'), profile('webmail'), profile('protected-mail')],
  services,
  bundles: [],
});
const impact = (extra = {}) => ({
  service_id: 'x', removal: 'packages', has_units: true, setup_required: false, package_family: 'apt', packages: [], all_versions: false, firewall_ports: [],
  mail_filter_rewired: false, database_tools_reconfigured: false, required_by: [], bundles: [], hosted: null, ...extra,
});
const sites = ['a.example (ali)', 'b.example (ali)', 'c.example (veli)', 'd.example (veli)', 'e.example (ali)', 'f.example (ali)', 'g.example (ali)'];
const IMPACTS = {
  nginx: impact({ packages: ['nginx'], firewall_ports: ['80/tcp', '443/tcp'], required_by: ['phpmyadmin', 'roundcube'],
    bundles: [{ id: 'web.nginx_php', name_code: 'web_nginx_php' }, { id: 'mail.webmail', name_code: 'mail_webmail' }],
    hosted: { kind: 'sites', count: 7, names: sites, blocks_removal: true } }),
  postgresql: impact({ packages: ['postgresql'], all_versions: true, bundles: [{ id: 'db.postgresql', name_code: 'db_postgresql_dbtool' }],
    hosted: { kind: 'databases', count: 2, names: ['shop', 'blog'], blocks_removal: true } }),
  postfix: impact({ packages: ['postfix'], firewall_ports: ['25/tcp', '587/tcp'], required_by: ['rspamd', 'roundcube'],
    bundles: [{ id: 'mail.core', name_code: 'mail_core' }],
    hosted: { kind: 'mail_addresses', count: 1, names: ['info@a.example'], blocks_removal: true } }),
  rspamd: impact({ packages: ['rspamd'], mail_filter_rewired: true, hosted: { kind: 'mail_domains', count: 1, names: ['a.example'], blocks_removal: false } }),
  roundcube: impact({ removal: 'webmail_tree', hosted: { kind: 'mailboxes', count: 0, names: [], blocks_removal: false } }),
  certbot: impact({ packages: ['certbot'], package_family: 'pacman', has_units: false, setup_required: true,
    hosted: { kind: 'certificates', count: 3, names: ['panel.example.com', 'mail.example.com', 'a.example'], blocks_removal: false } }),
  fail2ban: impact({ packages: ['fail2ban'], package_family: 'pacman' }),
  nftables: impact({ packages: ['nftables'], has_units: false, setup_required: true,
    hosted: { kind: 'firewall', count: 0, names: [], blocks_removal: false, firewall: { known: true, enabled: true, open_ports: 4 } } }),
  valkey: impact({ packages: ['valkey-server'], hosted: { kind: 'unrecorded', count: 0, names: [], blocks_removal: false } }),
  spamassassin: impact({ removal: 'unsupported', package_family: 'pacman', mail_filter_rewired: true }),
  wireguard: impact({ packages: ['wireguard'], hosted: { kind: 'vpn_peers', count: 7, names: ['p1', 'p2', 'p3', 'p4', 'p5', 'p6', 'p7'], blocks_removal: false } }),
  cron: { __status: 409, body: { error: 'CelikPanel does not remove this server’s cron service.', code: 'NATIVE_CRON_REMOVAL_REFUSED' } },
};

const originalFetch = globalThis.fetch;
let tree;
let requests = [];
const answer = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
function serve(managed, impacts = IMPACTS) {
  requests = [];
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    const path = url.split('?')[0];
    requests.push({ path, url, method: init.method ?? 'GET' });
    if (path === '/api/v1/managed-services' || path === '/api/v1/managed-services/scan') return answer(managed);
    if (path === '/api/v1/host-mutation-readiness') return answer(globalThis.readinessAnswer ?? { ready: true });
    if (path === '/api/v1/firewall') return answer({ enabled: true, engine_available: true, tcp_ports: [22, 80, 443], udp_ports: [], ssh_ports: [22], persistence_state: 'ready' });
    if (path === '/api/v1/service/removal-impact') {
      const id = new URLSearchParams(url.split('?')[1]).get('service_id');
      const found = typeof impacts === 'function' ? impacts(id) : impacts[id];
      if (found instanceof Promise) return found;
      if (found === undefined) return answer({ error: 'no' }, 500);
      if (found.__status) return answer(found.body, found.__status);
      return answer({ ...found, service_id: id });
    }
    return answer({ error: 'no route' }, 404);
  };
}
async function settle() { await act(async () => { await new Promise((resolve) => setTimeout(resolve, 15)); }); }
async function mount({ managed = payload(), impacts, catalogue = words, stored, doc } = {}) {
  globalThis.bundleWords = catalogue;
  globalThis.bundleToasts = [];
  globalThis.document = doc ?? { addEventListener() {}, removeEventListener() {}, getElementById: () => null, activeElement: null, body: { style: {} } };
  if (stored !== undefined) {
    globalThis.localStorage = { getItem: (key) => stored[key] ?? null, setItem(key, value) { stored[key] = value; }, removeItem() {} };
  }
  serve(managed, impacts);
  await act(async () => { tree = Renderer.create(React.createElement(ServiceList, {})); });
  for (let i = 0; i < 3; i += 1) await settle();
}
async function unmount() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  globalThis.bundleWords = words;
  delete globalThis.document;
  delete globalThis.localStorage;
}
const label = (node) => { const walk = (n) => (typeof n === 'string' ? n : (n.children || []).map(walk).join('')); return walk(node); };
const rowOf = (id) => {
  let node = tree.root.findAll((child) => child.props && child.props.id === id && child.props.category !== undefined && child.props.installed !== undefined)[0];
  while (node && node.type !== 'li') node = node.parent;
  return node;
};
const dialog = () => tree.root.findAll((node) => node.props && node.props['data-removal-impact'] !== undefined)[0];
const lines = () => Object.fromEntries(tree.root.findAll((node) => node.props && node.props['data-removal-line'] !== undefined)
  .map((node) => [node.props['data-removal-line'], label(node)]));
const sentenceKeys = () => tree.root.findAll((node) => node.props && node.props['data-removal-sentence'] !== undefined).map((node) => node.props['data-removal-sentence']);
const removeButton = () => tree.root.findAll((node) => node.type === 'button' && label(node).includes(say('services.uninstall')) && node.props.title === undefined)[0];
async function openRemoval(id, title = globalThis.bundleWords['services.uninstall']) {
  const trash = rowOf(id).findAll((node) => node.type === 'button' && node.props.title === title)[0];
  assert.ok(trash, `${id} has no remove button`);
  await act(async () => { trash.props.onClick(); });
  await settle();
}
const nameOf = (id) => words[`services.component.name.${id}`] ?? id;

// --- The dialog -------------------------------------------------------------------------
test('Nginx: sites by name with "+N more", the refusal they cause, who needs it, the bundles, the ports, and what is removed and kept', async () => {
  await mount();
  try {
    await openRemoval('nginx');
    assert.equal(dialog().props['data-removal-impact'], 'known');
    const said = lines();
    assert.equal(said.hosted, say('services.removal.hosted.sites', { name: 'Nginx', count: 7, names: sites.slice(0, 5).join(', ') + ' ' + say('services.removal.more', { n: 2 }) }));
    assert.equal(said.blocks, say('services.removal.blocks', { name: 'Nginx' }));
    assert.equal(said.required, say('services.removal.requiredBy', { name: 'Nginx', names: `${nameOf('phpmyadmin')}, ${nameOf('roundcube')}` }));
    assert.equal(said['bundle-web.nginx_php'], say('services.removal.bundle', { bundle: words['services.bundles.name.web_nginx_php'] }));
    // Slice S4: Nginx left the database bundles; Webmail still holds it.
    assert.equal(said['bundle-mail.webmail'], say('services.removal.bundle', { bundle: words['services.bundles.name.mail_webmail'] }));
    assert.equal(said.ports, say('services.removal.ports', { ports: '80/tcp, 443/tcp' }));
    assert.deepEqual(sentenceKeys(), ['services.removal.removed.stopUnits', 'services.removal.removed.apt', 'services.removal.kept.packages']);
    assert.ok(label(tree.root).includes('apt-get purge'));
    assert.ok(!label(tree.root).includes('--auto-remove'), 'the dialog claims the old system-wide autoremove');
    // alpha.104: apt takes only what this removal leaves unused; packages unused before stay.
    assert.match(say('services.removal.removed.apt', { name: 'Nginx' }), /packages that were unused before stay/);
    // What the server loses comes first; red stays on the Remove button only.
    const sections = tree.root.findAll((node) => node.props && (node.props['data-removal-affected'] !== undefined || node.props['data-removal-removed'] !== undefined || node.props['data-removal-kept'] !== undefined))
      .map((node) => Object.keys(node.props).find((key) => key.startsWith('data-removal-')));
    assert.deepEqual(sections, ['data-removal-affected', 'data-removal-removed', 'data-removal-kept']);
    const blocks = tree.root.findAll((node) => node.props && node.props['data-removal-line'] === 'blocks')[0];
    assert.doesNotMatch(blocks.props.className ?? '', /danger/);
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-nothing'] !== undefined).length, 0);
    // One read, no change started by it.
    const reads = requests.filter((request) => request.path === '/api/v1/service/removal-impact');
    assert.equal(reads.length, 1);
    assert.equal(reads[0].method, 'GET');
    assert.equal(requests.filter((request) => request.method !== 'GET').length, 0, 'opening the dialog changed something');
    // alpha.106: the sites refuse the removal (SERVICE_HAS_DEPENDENTS), so the
    // answer leads, Close is the action and the danger button cannot be pressed.
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-verdict'] !== undefined)[0].props['data-removal-verdict'], 'blocked');
    assert.equal(removeButton(), undefined);
    const button = tree.root.findAll((node) => node.type === 'button' && node.props['data-removal-cant'] !== undefined)[0];
    assert.ok(button && button.props.disabled && label(button) === say('services.removal.cantButton'));
    assert.match(button.props.className, /disabled:border-dashed/);
  } finally { await unmount(); }
});

test('PostgreSQL: databases by name, every version removed, and the database-file sentence says who decides', async () => {
  await mount();
  try {
    await openRemoval('postgresql');
    const said = lines();
    assert.equal(said.hosted, say('services.removal.hosted.databases', { name: 'PostgreSQL', count: 2, names: 'shop, blog' }));
    assert.equal(said['bundle-db.postgresql'], say('services.removal.bundle', { bundle: words['services.bundles.name.db_postgresql_dbtool'] }));
    assert.deepEqual(sentenceKeys(), ['services.removal.removed.stopUnits', 'services.removal.removed.apt', 'services.removal.removed.allVersions',
      'services.removal.kept.packages']);
    // The database files' warning is its own line, not "what stays".
    const warning = tree.root.findAll((node) => node.props && node.props['data-removal-warning'] !== undefined);
    assert.deepEqual(warning.map((node) => node.props['data-removal-warning']), ['services.removal.warn.databaseFiles']);
    const kept = tree.root.findAll((node) => node.props && node.props['data-removal-kept'] !== undefined)[0];
    assert.ok(!label(kept).includes(say('services.removal.warn.databaseFiles')));
  } finally { await unmount(); }
});

test('Postfix: mail addresses, the components that need it, and the mail bundle', async () => {
  await mount();
  try {
    await openRemoval('postfix');
    const said = lines();
    assert.equal(said.hosted, say('services.removal.hosted.mail_addresses', { count: 1, names: 'info@a.example' }));
    assert.equal(said.required, say('services.removal.requiredBy', { name: 'Postfix', names: `${nameOf('rspamd')}, ${nameOf('roundcube')}` }));
    assert.ok(said['bundle-mail.core']);
    assert.ok(said.blocks);
  } finally { await unmount(); }
});

test('Rspamd: mail domains whose mail is no longer checked, never a refusal, and Postfix is rewired', async () => {
  await mount();
  try {
    await openRemoval('rspamd');
    const said = lines();
    assert.equal(said.hosted, say('services.removal.hosted.mail_domains', { count: 1, names: 'a.example' }));
    assert.equal(said.blocks, undefined);
    assert.ok(sentenceKeys().includes('services.removal.removed.mailFilter'));
  } finally { await unmount(); }
});

const nothingLine = () => tree.root.findAll((node) => node.props && node.props['data-removal-nothing'] !== undefined);

test('certbot: the certificates whose renewal stops and server setup\'s requirement, never "nothing depends"; no units to stop; pacman names its own command', async () => {
  await mount();
  try {
    await openRemoval('certbot');
    const said = lines();
    assert.equal(said.hosted, say('services.removal.hosted.certificates', { count: 3, names: 'panel.example.com, mail.example.com, a.example' }));
    assert.equal(said.setup, say('services.removal.setupRequired', { name: nameOf('certbot') }));
    assert.equal(nothingLine().length, 0, 'certbot was said to have nothing depending on it');
    assert.deepEqual(sentenceKeys(), ['services.removal.removed.pacman', 'services.removal.kept.packages']);
    assert.ok(label(tree.root).includes('pacman -Rns'));
    assert.ok(!label(tree.root).includes('apt-get'));
  } finally { await unmount(); }
});

test('the firewall engine: the panel firewall it enforces (on, off, not known) and server setup\'s requirement', async () => {
  for (const [firewall, key, vars] of [
    [{ known: true, enabled: true, open_ports: 4 }, 'services.removal.hosted.firewall.on', { n: 4 }],
    [{ known: true, enabled: false, open_ports: 0 }, 'services.removal.hosted.firewall.off', {}],
    [{ known: false, enabled: false, open_ports: 0 }, 'services.removal.hosted.firewall.unknown', {}],
  ]) {
    await mount({ impacts: { ...IMPACTS, nftables: { ...IMPACTS.nftables, hosted: { ...IMPACTS.nftables.hosted, firewall } } } });
    try {
      await openRemoval('nftables');
      const said = lines();
      assert.equal(said.firewall, say(key, { name: nameOf('nftables'), ...vars }));
      assert.ok(said.setup);
      assert.equal(nothingLine().length, 0);
      assert.ok(!sentenceKeys().includes('services.removal.removed.stopUnits'), 'a tool without units has nothing to stop');
    } finally { await unmount(); }
  }
});

test('WireGuard: the VPN peers that can no longer connect, by name with "+N more"; never "nothing depends"', async () => {
  await mount();
  try {
    await openRemoval('wireguard');
    assert.equal(lines().hosted, say('services.removal.hosted.vpn_peers', { count: 7, names: 'p1, p2, p3, p4, p5 ' + say('services.removal.more', { n: 2 }) }));
    assert.equal(nothingLine().length, 0);
  } finally { await unmount(); }
});

test('a cache: CelikPanel does not record which sites use it, never "nothing depends on it"', async () => {
  await mount();
  try {
    await openRemoval('valkey');
    assert.equal(lines().unrecorded, say('services.removal.hosted.unrecorded', { name: nameOf('valkey') }));
    assert.equal(nothingLine().length, 0);
  } finally { await unmount(); }
});

test('without packages for this package manager the dialog says the removal is refused, with no purge and no command', async () => {
  await mount();
  try {
    await openRemoval('spamassassin');
    assert.deepEqual(sentenceKeys(), ['services.removal.removed.unsupported']);
    assert.ok(!label(tree.root).includes(say('services.removal.command')));
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-kept'] !== undefined).length, 0);
  } finally { await unmount(); }
});

test('Fail2ban: nothing the Panel records depends on it', async () => {
  await mount();
  try {
    await openRemoval('fail2ban');
    assert.deepEqual(lines(), {});
    assert.equal(label(nothingLine()[0]), say('services.removal.nothing', { name: nameOf('fail2ban') }));
  } finally { await unmount(); }
});

test('Roundcube: the webmail tree, not packages; no mailbox yet is "nothing else depends on it"', async () => {
  await mount();
  try {
    await openRemoval('roundcube');
    assert.deepEqual(sentenceKeys(), ['services.removal.removed.webmailTree', 'services.removal.kept.webmailTree']);
    assert.ok(!label(tree.root).includes(say('services.removal.command')));
    // The /webmail/ entry goes; the Nginx and PHP-FPM packages stay.
    assert.match(say('services.removal.kept.webmailTree'), /Nginx and PHP-FPM packages/);
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-packages'] !== undefined).length, 0);
    assert.ok(tree.root.findAll((node) => node.props && node.props['data-removal-nothing'] !== undefined).length === 1);
  } finally { await unmount(); }
});

test('a component the Panel never removes answers with its own refusal, said as a refusal and not as "could not be read"', async () => {
  await mount();
  try {
    await openRemoval('cron');
    assert.equal(dialog().props['data-removal-impact'], 'refused');
    const text = label(tree.root);
    assert.ok(text.includes(say('err.NATIVE_CRON_REMOVAL_REFUSED')), text.slice(0, 400));
    assert.ok(!text.includes(say('services.removal.unknown', { name: nameOf('cron') })));
  } finally { await unmount(); }
});

test('a failed read for Roundcube says what its removal deletes, never the package purge', async () => {
  await mount({ impacts: {} });
  try {
    await openRemoval('roundcube');
    assert.equal(dialog().props['data-removal-impact'], 'unknown');
    const text = label(tree.root);
    assert.ok(text.includes(say('services.removal.removed.webmailTree')));
    assert.ok(!text.includes(say('services.uninstallWarn')));
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-packages'] !== undefined)
      .flatMap((node) => node.findAll((child) => child.type === 'span')).length, 0, 'a package chip for Roundcube');
  } finally { await unmount(); }
});

// 26 Dec 2026: an earlier installation that was cut off refuses every removal. The window says so and shows the
// command, both when apt's simulation could not be read and when the removal itself was refused.
test('a removal the package manager refuses names the reason and the command in the window', async () => {
  const command = 'sudo apt-get install --fix-broken', reason = 'package_dependencies_missing';
  const said = (text) => text.includes(say('services.operation.packageMissing')) && text.includes(command);
  const simulation = { state: 'unknown', remove: [], collateral: [], bound_tools: [], default_runtime: false, refuses: false, confirm_removals: [], refuses_confirmed: false };
  await mount({ impacts: { fail2ban: impact({ packages: ['fail2ban'], simulation: { ...simulation, package_repair: { reason, command } } }) } });
  try {
    await openRemoval('fail2ban'); await settle();
    assert.ok(said(label(tree.root)), label(tree.root));
    assert.ok(!label(tree.root).includes(say('services.removal.sim.unknown')), 'two reasons for one state');
  } finally { await unmount(); }
  // A note without a reason this page knows is no answer: the ordinary sentence stays.
  await mount({ impacts: { fail2ban: impact({ packages: ['fail2ban'], simulation: { ...simulation, package_repair: { reason: 'other', command } } }) } });
  try {
    await openRemoval('fail2ban'); await settle();
    assert.ok(!label(tree.root).includes(command));
    assert.ok(label(tree.root).includes(say('services.removal.sim.unknown')));
  } finally { await unmount(); }
  await mount();
  try {
    const inner = globalThis.fetch;
    globalThis.fetch = async (input, init) => (String(input) === '/api/v1/service/uninstall'
      ? answer({ error: 'x', code: 'SERVICE_UNINSTALL_REFUSED', reason, vars: { command } }, 409) : inner(input, init));
    await openRemoval('fail2ban');
    assert.ok(!said(label(tree.root)));
    await act(async () => { removeButton().props.onClick(); });
    await settle(); await settle();
    assert.ok(said(label(tree.root)), label(tree.root));
  } finally { await unmount(); }
});

test('a read that fails says it could not read, keeps removal allowed, and Retry only reads again', async () => {
  await mount({ impacts: {} });
  try {
    await openRemoval('nginx');
    assert.equal(dialog().props['data-removal-impact'], 'unknown');
    assert.ok(label(tree.root).includes(say('services.removal.unknown', { name: 'Nginx' })));
    assert.ok(removeButton() && !removeButton().props.disabled, 'a failed read blocked the removal');
    const retry = tree.root.findAll((node) => node.type === 'button' && label(node) === say('common.retry'))[0];
    await act(async () => { retry.props.onClick(); });
    await settle();
    assert.equal(requests.filter((request) => request.path === '/api/v1/service/removal-impact').length, 2);
    assert.equal(requests.filter((request) => request.method !== 'GET').length, 0);
  } finally { await unmount(); }
});

test('while the read runs the dialog shows that it reads, with removal still allowed; an answer outside the contract is unknown', async () => {
  await mount({ impacts: () => new Promise(() => {}) });
  try {
    await openRemoval('nginx');
    assert.equal(dialog().props['data-removal-impact'], 'checking');
    assert.ok(label(tree.root).includes(say('services.removal.checking', { name: 'Nginx' })));
    assert.ok(removeButton() && !removeButton().props.disabled);
  } finally { await unmount(); }
  await mount({ impacts: { nginx: { removal: 'everything' } } });
  try {
    await openRemoval('nginx');
    assert.equal(dialog().props['data-removal-impact'], 'unknown');
  } finally { await unmount(); }
});

test('the read is bounded and a late answer is not shown after the bound', () => {
  const list = source('components/ServiceList.tsx');
  // alpha.104: the read includes the package manager's simulation (the Panel bounds it at 30 s).
  assert.match(list, /export const REMOVAL_IMPACT_READ_BOUND_MS = 40_000;/);
  assert.match(list, /setTimeout\(\(\) => \{\s*controller\?\.abort\(\);\s*finish\(\{ state: 'unknown' \}\);\s*\}, REMOVAL_IMPACT_READ_BOUND_MS\)/);
  assert.match(list, /if \(settled\) return;/);
  assert.match(list, /const query = `service_id=\$\{encodeURIComponent\(serviceId\)\}\$\{packageName \? `&package=\$\{encodeURIComponent\(packageName\)\}` : ''\}\$\{nodeVersion \? `&version=\$\{encodeURIComponent\(nodeVersion\)\}` : ''\}`;/);
  assert.match(list, /fetch\(`\/api\/v1\/service\/removal-impact\?\$\{query\}`, \{\s*cache: 'no-store'/);
});

test('Turkish: the dialog speaks Turkish with no raw key', async () => {
  await mount({ catalogue: trWords });
  try {
    await openRemoval('nginx');
    const text = label(tree.root);
    assert.ok(text.includes(trWords['services.removal.alsoTitle']));
    assert.ok(text.includes(fill(trWords['services.removal.verdict.blocked'], { name: 'Nginx' })));
    assert.ok(text.includes(trWords['services.removal.cantButton']));
    assert.ok(text.includes(fill(trWords['services.removal.more'], { n: 2 })));
    assert.ok(!/services\.removal\./.test(text), 'a key rendered as its name');
  } finally { await unmount(); }
});

test('the sentence chooser follows the uninstall path for each class', () => {
  const base = decodeRemovalImpact(impact({ packages: ['x'] }));
  assert.deepEqual(removalSentences(base), { removed: ['services.removal.removed.stopUnits', 'services.removal.removed.apt'], kept: ['services.removal.kept.packages'], warnings: [], command: 'apt-get purge' });
  assert.deepEqual(removalSentences({ ...base, package_family: 'pacman', has_units: false }).removed, ['services.removal.removed.pacman']);
  const dnf = removalSentences({ ...base, package_family: 'dnf' });
  assert.equal(dnf.command, null, 'no command is claimed where the uninstall does not run');
  assert.deepEqual(dnf.removed, ['services.removal.removed.stopUnits', 'services.removal.removed.packages']);
  assert.deepEqual(removalSentences({ ...base, has_units: false, database_tools_reconfigured: true }).removed, ['services.removal.removed.apt', 'services.removal.removed.databaseTools']);
  const db = removalSentences({ ...base, hosted: { kind: 'databases', count: 0, names: [], blocks_removal: false } });
  assert.deepEqual(db.kept, ['services.removal.kept.packages']);
  assert.deepEqual(db.warnings, ['services.removal.warn.databaseFiles']);
  assert.deepEqual(removalSentences({ ...base, removal: 'unsupported' }), { removed: ['services.removal.removed.unsupported'], kept: [], warnings: [], command: null });
  assert.deepEqual(removalSentences(decodeRemovalImpact(impact({ removal: 'webmail_tree' }))).removed, ['services.removal.removed.webmailTree']);
  // alpha.107 (D-038 §8): a database engine is removed, not purged; the data stays and the dialogue says where.
  const engine = { ...base, simulation: { state: 'checked', remove: ['postgresql-17'], collateral: [], bound_tools: [], default_runtime: false, refuses: false, keeps_data: true, data_paths: ['/var/lib/postgresql/17'] } };
  assert.deepEqual(removalSentences(engine), { removed: ['services.removal.removed.stopUnits', 'services.removal.removed.aptKeepData'], kept: ['services.removal.kept.engineData'], warnings: [], command: 'apt-get remove' });
  assert.equal(page.removalDataPathsText(engine), '/var/lib/postgresql/17');
  assert.match(enComponents['services.removal.kept.engineData'], /\{paths\}/);
  for (const bad of [null, {}, impact({ hosted: { kind: 'planets', count: 1, names: [], blocks_removal: false } }), impact({ required_by: [1] }), impact({ hosted: { kind: 'sites', count: -1, names: [], blocks_removal: true } }),
    impact({ has_units: 'yes' }), impact({ setup_required: undefined }), impact({ removal: 'maybe' }),
    impact({ hosted: { kind: 'firewall', count: 0, names: [], blocks_removal: false, firewall: { known: true, enabled: true, open_ports: -1 } } })]) {
    assert.equal(decodeRemovalImpact(bad), null);
  }
});

test('every removal text exists in English and Turkish in the components part, Turkish not English', () => {
  const keys = Object.keys(enComponents).filter((key) => key.startsWith('services.removal.'));
  assert.ok(keys.length >= 28);
  for (const key of keys) {
    assert.equal(typeof trComponents[key], 'string', key);
    if (!['services.removal.hosted.php_sites'].includes(key)) assert.notEqual(trComponents[key], enComponents[key], key);
  }
  for (const key of Object.keys(trComponents).filter((key) => key.startsWith('services.removal.'))) assert.ok(key in enComponents, key);
  // The texts say what the code does: no mockup sentence about kept
  // configuration files survives, and the kept text names who decides.
  assert.ok(!/configuration (files|backups) (stay|are not)/i.test(Object.values(enComponents).join('\n')));
  // alpha.104: apt purges exactly what its own simulation showed; nothing else.
  assert.match(enComponents['services.removal.removed.apt'], /configuration files, and the automatically installed packages that only this removal leaves unused/);
  assert.match(enComponents['services.removal.removed.apt'], /if it would remove anything else, the removal is refused and nothing changes/);
  assert.match(enComponents['services.removal.removed.pacman'], /dependencies that nothing else needs/);
  assert.ok(!('services.removal.kept.databaseFiles' in enComponents), 'the database warning is no longer a kept sentence');
  // nftables has no units: the loaded ruleset is not said to vanish, and
  // "nothing" is narrowed to what CelikPanel records.
  for (const key of ['services.removal.hosted.firewall.on', 'services.removal.hosted.firewall.unknown']) {
    assert.match(enComponents[key], /can no longer apply, change or restore/);
    assert.match(enComponents[key], /rules already loaded may stay until the server restarts/);
  }
  assert.doesNotMatch(Object.values(enComponents).join('\n'), /no longer enforced/);
  // alpha.107 (D-038 §13): "nothing CelikPanel knows of", never "nothing".
  assert.match(enComponents['services.removal.nothing'], /^Nothing CelikPanel knows of on this server depends on \{name\}\. Something installed outside CelikPanel may still use it\.$/);
  assert.match(enComponents['services.removal.kept.packages'], /decided by your distribution/);
});

// --- The first visit ------------------------------------------------------------------
// alpha.122 (owner decision): one list with every component and every
// category open on the first visit; only a category the viewer folded is
// remembered, and the old view choice no longer hides anything.
// Tek liste; ilk ziyarette her bölüm açık, yalnız katlanan bölüm hatırlanır.
test('every component is listed on the first visit; a folded category is remembered; an old view choice or unreadable memory hides nothing', async () => {
  for (const [stored, shown] of [
    [undefined, true],
    [{}, true],
    [{ 'celikpanel.components.view': 'installed' }, true],
    [{ 'celikpanel.components.collapsed': 'not json' }, true],
    [{ 'celikpanel.components.collapsed': '["cache"]' }, false],
  ]) {
    await mount({ stored });
    try {
      assert.equal(rowOf('redis') !== undefined, shown, `stored ${JSON.stringify(stored)}: the not-installed row`);
      assert.ok(rowOf('nginx'), `stored ${JSON.stringify(stored)}: an installed row`);
    } finally { await unmount(); }
  }
  // Folding a category is remembered for this viewer.
  const stored = {};
  await mount({ stored });
  try {
    const header = tree.root.findAll((node) => node.type === 'button' && label(node).includes(words['services.cat.cache']))[0];
    await act(async () => { header.props.onClick(); });
    assert.equal(rowOf('redis'), undefined, 'the folded category hides its rows');
    assert.equal(stored['celikpanel.components.collapsed'], '["cache"]');
  } finally { await unmount(); }
});

// alpha.130: removing PostgreSQL purges its clusters too (configuration, data
// directory, logs), so none stays behind claiming a port; the dialogue names them.
test('a PostgreSQL removal names the clusters it removes with it', async () => {
  const simulation = (removes) => ({ state: 'checked', remove: ['postgresql-16'], collateral: [], bound_tools: [], default_runtime: false, refuses: false, ...(removes ? { removes_clusters: removes } : {}) });
  const withClusters = decodeRemovalImpact(impact({ packages: ['postgresql-16'], simulation: simulation(['16/main', '16/shop']) }));
  assert.deepEqual(withClusters.simulation.removes_clusters, ['16/main', '16/shop']);
  assert.deepEqual(removalSentences(withClusters).removed, ['services.removal.removed.stopUnits', 'services.removal.removed.apt', 'services.removal.removed.pgClusters']);
  for (const none of [undefined, []]) {
    const plain = decodeRemovalImpact(impact({ packages: ['postgresql-16'], simulation: simulation(none) }));
    assert.equal(plain.simulation.removes_clusters, undefined);
    assert.ok(!removalSentences(plain).removed.includes('services.removal.removed.pgClusters'));
  }
  for (const catalogue of [enComponents, trComponents]) assert.match(catalogue['services.removal.removed.pgClusters'], /\{clusters\}.*\/var\/backups\/celikpanel/s);
  await mount({ impacts: { ...IMPACTS, postgresql: impact({ packages: ['postgresql-16'], simulation: simulation(['16/main', '16/shop']) }) } });
  try {
    await openRemoval('postgresql');
    const sentence = dialog().findAll((node) => node.props && node.props['data-removal-sentence'] === 'services.removal.removed.pgClusters')[0];
    assert.ok(sentence, 'the clusters sentence is shown');
    assert.equal(label(sentence), fill(words['services.removal.removed.pgClusters'], { clusters: '16/main, 16/shop' }));
    assert.ok(dialog().findAll((node) => node.props && node.props['data-removal-sentence'] === 'services.removal.removed.apt').length === 1, 'the purge sentence stays');
  } finally { await unmount(); }
});

// Slice S3: the database tool comes with the panel; its removal turns it off and removes no package. The answer's
// "carried" is a removal of its own; the window shows the entry's own sentence and no package list.
// The entry's block as the panel gives it (cmd/panel/dbmanager_card.go dbmComponentBlockFor), on and off.
const DBM_NOTE = { en: 'Turning the tool off stops every open CelikDBManager window at once: each keeps its last page, and what is done there next gets no answer.', tr: 'Aracı kapatmak açık olan bütün CelikDBManager pencerelerini hemen durdurur: her biri son sayfasını gösterir, orada yapılan bir sonraki işlem yanıt almaz.' };
const DBM_OFF_STATE = { code: 'DBM_OFF', kind: 'prerequisite', who: 'administrator', next: 'turn_on', words: { en: 'The database tool is off. Turn it on here; then Open works.', tr: 'Veritabanı aracı kapalı. Buradan çalıştırın; sonra Aç’a basabilirsiniz.' } };
const dbmBlock = (on, more = {}) => ({
  carried_version: '0.1.0-beta.9', carried: true, screens: true, listening: on, turning: '', can_turn_on: !on,
  state: on ? null : DBM_OFF_STATE, protection: null, findings: [], owed: [], firewall_note: null, removal_note: DBM_NOTE,
  services_line: on ? { en: 'Listening on port 1925.', tr: '1925 portunda dinliyor.' } : DBM_OFF_STATE.words, ...more,
});
const dbmTool = (on, more = {}) => component('dbmanager', 'database', on, {
  kind: 'tool', packages: [], installed_evidence: 'carried', status: on ? 'installed' : 'not_installed', dbmanager: dbmBlock(on, more),
});
const DBM_IMPACT = impact({ removal: 'carried', packages: [], has_units: false, firewall_ports: ['1925/tcp'] });
// Decision f: the tool's row and windows say Turn on and Turn off, never install, remove, packages or downloading.
const NOT_FOR_THE_TOOL = /install|package|download|remove|\bkur|kaldır|paket|indir/i;
const dbmStateWord = () => label(rowOf('dbmanager').findAll((node) => typeof node.type === 'string' && node.props['data-row-state'] !== undefined)[0]).trim();

test('the database tool: "carried" removes no package; the window turns the tool off in its own words and shows no purge', async () => {
  const tool = dbmTool(true);
  const carried = decodeRemovalImpact(DBM_IMPACT);
  assert.equal(carried.removal, 'carried');
  assert.deepEqual(removalSentences(carried), { removed: [], kept: [], warnings: [], command: null });
  assert.equal(decodeRemovalImpact(impact({ removal: 'carried_later' })), null);
  await mount({ managed: payload([...SERVER, tool]), impacts: { ...IMPACTS, dbmanager: DBM_IMPACT } });
  try {
    // The row: "On" and a Turn off control; no Uninstall.
    assert.equal(dbmStateWord(), say('services.carried.on'));
    assert.equal(rowOf('dbmanager').findAll((node) => node.type === 'button' && node.props.title === say('services.uninstall')).length, 0);
    for (const node of rowOf('dbmanager').findAll((child) => child.type === 'button')) {
      assert.doesNotMatch(`${label(node)} ${node.props.title ?? ''}`, NOT_FOR_THE_TOOL);
    }
    await openRemoval('dbmanager', say('services.carried.turnOff'));
    assert.equal(dialog().props['data-removal-impact'], 'known');
    const shown = tree.root.findAll((node) => node.props && node.props['data-removal-note'] !== undefined && typeof node.type === 'string');
    assert.deepEqual(shown.map(label), [DBM_NOTE.en]);
    assert.deepEqual(sentenceKeys(), []);
    const text = label(tree.root);
    const name = nameOf('dbmanager');
    assert.ok(!text.includes(say('services.removal.command')));
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-packages'] !== undefined)
      .flatMap((node) => node.findAll((child) => child.type === 'span')).length, 0, 'no package chip for the database tool');
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-removed'] !== undefined).length, 0);
    // The window's title, answer, port line and button say "turn off".
    // Fix round 4: the tool's name reads as a part of the sentence in English.
    assert.ok(text.includes('Turn off CelikDBManager?'));
    assert.ok(text.includes('This turns off CelikDBManager.'));
    // From 18 December 2026 the component's name and the tool's name in the sentence are both
    // "CelikDBManager", so the plain title and the tool's own title are the same words.
    assert.equal(say('services.carried.turnOffTitle', { name }), 'Turn off CelikDBManager?');
    assert.ok(text.includes(say('services.carried.ports', { ports: '1925/tcp' })));
    assert.ok(!text.includes(say('services.removal.verdict.allowed', { name })));
    assert.ok(!text.includes(say('services.removal.nothing', { name })));
    assert.ok(!text.includes(say('services.removal.ports', { ports: '1925/tcp' })));
    assert.ok(!text.includes(say('services.uninstallTitle', { name })));
    const turnOff = tree.root.findAll((node) => node.type === 'button' && label(node) === say('services.carried.turnOff') && node.props.title === undefined);
    assert.equal(turnOff.length, 1);
    assert.equal(removeButton(), undefined, 'no Uninstall button');
    // Turned off: the panel's answer to the removal (removed, detail, success), and the end says "is off".
    const inner = globalThis.fetch;
    globalThis.fetch = async (input, init = {}) => (String(input).split('?')[0] === '/api/v1/service/uninstall'
      ? answer({ removed: [], detail: '', success: true }) : inner(input, init));
    await act(async () => { turnOff[0].props.onClick(); });
    await settle();
    assert.deepEqual(globalThis.bundleToasts.filter(([kind]) => kind === 'success'), [['success', say('services.carried.turnedOff', { name })]]);
  } finally { await unmount(); }
  // A read that fails says the entry's sentence instead of "the packages are removed".
  await mount({ managed: payload([...SERVER, tool]), impacts: {} });
  try {
    await openRemoval('dbmanager', say('services.carried.turnOff'));
    assert.equal(dialog().props['data-removal-impact'], 'unknown');
    const text = label(tree.root);
    assert.ok(text.includes(DBM_NOTE.en));
    assert.ok(!text.includes(say('services.uninstallWarn', { name: nameOf('dbmanager') })));
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-removal-packages'] !== undefined)
      .flatMap((node) => node.findAll((child) => child.type === 'span')).length, 0, 'no package chip for the database tool');
  } finally { await unmount(); }
});

test('the database tool off: "Off", and Turn on starts the tool at once exactly when the panel says it can; Turkish too', async () => {
  for (const locale of ['en', 'tr']) {
    const catalogue = locale === 'tr' ? trWords : words;
    const sayIn = (key, vars) => fill(catalogue[key] ?? key, vars);
    const calls = [];
    globalThis.bundleTracker.set({ startInstall: async (request) => { calls.push(request); return true; } });
    await mount({ managed: payload([...SERVER, dbmTool(false)]), catalogue });
    try {
      const row = rowOf('dbmanager');
      assert.equal(dbmStateWord(), sayIn('services.carried.off'), locale);
      const turnOn = row.findAll((node) => node.type === 'button' && node.props['data-row-turn-on'] !== undefined);
      assert.equal(turnOn.length, 1, locale);
      assert.equal(label(turnOn[0]).trim(), sayIn('services.carried.turnOn'));
      assert.equal(row.findAll((node) => node.type === 'button' && label(node).trim() === sayIn('services.install')).length, 0, 'no Install');
      // The row's own words say nothing of installing, removing, packages or downloading.
      for (const node of row.findAll((child) => child.type === 'button')) assert.doesNotMatch(`${label(node)} ${node.props.title ?? ''}`, NOT_FOR_THE_TOOL, locale);
      // One action, as on the card: the operation starts with no install window and no package check.
      await act(async () => { turnOn[0].props.onClick(); });
      assert.deepEqual(calls.splice(0), [{ serviceId: 'dbmanager', name: sayIn('services.component.name.dbmanager') }]);
      assert.equal(tree.root.findAll((node) => node.props && node.props.id === 'service-install').length, 0);
    } finally {
      globalThis.bundleTracker.set({ startInstall: async () => true });
      await unmount();
    }
  }
  // Decision c: no switch when the panel says it cannot be turned on here (no engine), even though the tool is off.
  const noEngine = { code: 'DBM_NO_ENGINE', kind: 'prerequisite', who: 'administrator', next: 'install_engine', words: { en: 'No engine.', tr: 'Motor yok.' } };
  await mount({ managed: payload([...SERVER, dbmTool(false, { can_turn_on: false, state: noEngine, services_line: noEngine.words })]) });
  try {
    assert.equal(rowOf('dbmanager').findAll((node) => node.type === 'button' && node.props['data-row-turn-on'] !== undefined).length, 0);
    assert.equal(rowOf('dbmanager').findAll((node) => node.type === 'button' && label(node).trim() === say('services.install')).length, 0);
  } finally { await unmount(); }
});

// --- Fix round 4 of S3 (13 December 2026) ---------------------------------------------------------------------------

const readinessBanner = () => tree.root.findAll((node) => node.type === 'section' && node.props.role === 'status'
  && label(node).includes(say('services.mutationReadiness.title')));
const BUSY = { ready: false, code: 'HOST_MUTATION_BUSY', reason: 'panel_operation_active' };
const readinessReads = () => requests.filter((request) => request.path === '/api/v1/host-mutation-readiness').length;

test('fix round 4: the person’s own operation is shown by its window only; the readiness banner waits for a read after it, and a real second operation is still said', async () => {
  // While the person's own operation is on screen the server says "busy": no banner calls it another operation.
  globalThis.readinessAnswer = BUSY;
  globalThis.bundleTracker.set({ locked: true, checking: false });
  await mount({ managed: payload([...SERVER, dbmTool(false)]) });
  try {
    assert.ok(readinessReads() >= 1);
    assert.equal(readinessBanner().length, 0, 'no banner during the person’s own operation');
    // It ends; the server is ready by the next read: no banner at any moment.
    globalThis.readinessAnswer = { ready: true };
    const before = readinessReads();
    await act(async () => { globalThis.bundleTracker.set({ locked: false }); });
    assert.equal(readinessBanner().length, 0, 'no banner before the read after the operation');
    await settle();
    assert.equal(readinessReads(), before + 1, 'one readiness read after the operation');
    assert.equal(readinessBanner().length, 0);
    // Another operation really holds the server after the person's own one: the read after it says so.
    globalThis.readinessAnswer = BUSY;
    await act(async () => { globalThis.bundleTracker.set({ locked: true }); });
    await act(async () => { globalThis.bundleTracker.set({ locked: false }); });
    await settle();
    assert.equal(readinessBanner().length, 1, 'a real second operation is still said');
    assert.ok(label(readinessBanner()[0]).includes(say('services.mutationReadiness.panel_operation_active')));
  } finally {
    delete globalThis.readinessAnswer;
    globalThis.bundleTracker.set({ locked: false, checking: false });
    await unmount();
  }
  // A background check (not an operation on screen) keeps the banner as before.
  globalThis.readinessAnswer = BUSY;
  globalThis.bundleTracker.set({ locked: true, checking: true });
  await mount({ managed: payload([...SERVER, dbmTool(false)]) });
  try {
    assert.equal(readinessBanner().length, 1);
  } finally {
    delete globalThis.readinessAnswer;
    globalThis.bundleTracker.set({ locked: false, checking: false });
    await unmount();
  }
});

test('fix round 4: the database tool’s entry follows by itself when the tab comes back, even from the same stored scan', async () => {
  const doc = new EventTarget();
  Object.assign(doc, { visibilityState: 'visible', getElementById: () => null, activeElement: null, body: { style: {} } });
  const stored = payload([...SERVER, dbmTool(false, { can_turn_on: false, turning: 'off' })]);
  await mount({ managed: stored, doc });
  try {
    const turnOns = () => rowOf('dbmanager').findAll((node) => node.type === 'button' && node.props['data-row-turn-on'] !== undefined).length;
    assert.equal(turnOns(), 0);
    // The door's state changes on the server; the stored scan is the same one.
    stored.services = [...SERVER, dbmTool(false)];
    const reads = () => requests.filter((request) => request.path === '/api/v1/managed-services' && request.method === 'GET').length;
    const before = reads();
    doc.visibilityState = 'hidden';
    doc.dispatchEvent(new Event('visibilitychange'));
    await settle();
    assert.equal(reads(), before, 'nothing is read while the tab is hidden');
    doc.visibilityState = 'visible';
    doc.dispatchEvent(new Event('visibilitychange'));
    await settle();
    await settle();
    assert.equal(reads(), before + 1, 'one read when the tab comes back');
    assert.equal(turnOns(), 1, 'the entry follows without a reload');
    assert.equal(requests.filter((request) => request.method !== 'GET').length, 0, 'following starts nothing');
  } finally { await unmount(); }
});

// --- D-055 slice S2, fix round 1: what removing Exim deletes ------------------------------
// The confirmation names, before the owner confirms, the packages, Exim's
// configuration folder, where the files he added there are kept, and how
// many messages wait in its queue; a count that could not be read is said
// as unknown, never as none.
// Exim'i kaldırmanın sildikleri, sahip onaylamadan önce söylenir.
const EXIM_ALL = ['exim4-base', 'exim4-config', 'exim4-daemon-light', 'exim4-daemon-heavy'];
const EXIM_LIGHT = ['exim4-base', 'exim4-config', 'exim4-daemon-light'];
// What the Panel really sends for Exim on apt (managed_service_handlers.go:
// Packages is the catalogue's install list, the heavy daemon alone) and its
// facts-first mark (D-055's amendment, R1).
const eximRow = (extra = {}) => component('exim', 'email', true, {
  packages: ['exim4-daemon-heavy'], removal_facts_first: true, package_version: '4.98.2-1', package_version_short: '4.98.2',
  package_versions: EXIM_LIGHT.map((pkg) => ({ package: pkg, version: '4.98.2-1' })), ...extra,
});
const mailFacts = (extra = {}) => ({
  server: 'exim', packages: EXIM_LIGHT, config_dir: '/etc/exim4', kept_files_dir: '/var/backups/celikpanel/kept',
  queue_dir: '/var/spool/exim4', queue_known: true, queued_messages: 3, ...extra,
});
// The Panel reads Exim's removal with the package manager's own simulation (D-055 R1).
const eximSimulation = (extra = {}) => ({ state: 'checked', remove: EXIM_LIGHT, collateral: [], bound_tools: [], default_runtime: false, refuses: false, ...extra });
const eximImpact = (facts, simulation = eximSimulation()) => impact({ packages: EXIM_ALL, firewall_ports: ['25/tcp'], mail_server_removal: facts, simulation });
// The packages named: the package manager's checked list when there is one, else the mail facts' installed members.
const chipsShown = () => tree.root.findAll((node) => node.props && (node.props['data-removal-packages'] !== undefined || node.props['data-removal-exact'] !== undefined))
  .flatMap((node) => node.findAll((child) => child.type === 'span')).map(label);

test('Exim: the folder, the kept copy and the queue are said before the owner confirms; the chips are the installed members', async () => {
  await mount({ managed: payload([...SERVER, eximRow()]), impacts: { exim: eximImpact(mailFacts()) } });
  try {
    await openRemoval('exim');
    assert.equal(dialog().props['data-removal-impact'], 'known');
    assert.deepEqual(sentenceKeys(), ['services.removal.removed.stopUnits', 'services.removal.removed.apt', 'services.removal.removed.mailConfigFolder',
      'services.removal.removed.mailQueueCount', 'services.removal.kept.packages']);
    const text = label(tree.root);
    assert.ok(text.includes(say('services.removal.removed.mailConfigFolder', { folder: '/etc/exim4', kept: '/var/backups/celikpanel/kept' })));
    assert.ok(text.includes(say('services.removal.removed.mailQueueCount', { count: 3, queue: '/var/spool/exim4' })));
    assert.deepEqual(chipsShown(), EXIM_LIGHT, 'the heavy daemon is named on a server with the light one');
    assert.equal(requests.filter((request) => request.method !== 'GET').length, 0, 'opening the dialog changed something');
  } finally { await unmount(); }
});

test('Exim: one, none and an unread queue are each said in their own words; Turkish too', async () => {
  for (const [facts, key] of [[mailFacts({ queued_messages: 1 }), 'services.removal.removed.mailQueueOne'],
    [mailFacts({ queued_messages: 0 }), 'services.removal.removed.mailQueueEmpty'],
    [mailFacts({ queue_known: false, queued_messages: 0, queue_unread: 'permission denied' }), 'services.removal.removed.mailQueueUnknown']]) {
    assert.equal(page.mailQueueSentence(decodeRemovalImpact(eximImpact(facts)).mail_server_removal), key);
  }
  await mount({ managed: payload([...SERVER, eximRow()]), impacts: { exim: eximImpact(mailFacts({ queue_known: false })) }, catalogue: trWords });
  try {
    await openRemoval('exim', trWords['services.uninstall']);
    const text = label(tree.root);
    assert.ok(text.includes(fill(trWords['services.removal.removed.mailQueueUnknown'], { queue: '/var/spool/exim4' })));
    assert.ok(text.includes(fill(trWords['services.removal.removed.mailConfigFolder'], { folder: '/etc/exim4', kept: '/var/backups/celikpanel/kept' })));
    assert.ok(!/services\.removal\./.test(text), 'a key rendered as its name');
    assert.ok(!/\{(folder|kept|queue|count)\}/.test(text), 'a word left unfilled');
  } finally { await unmount(); }
});

// R1 (D-055's amendment): while Exim's facts are not read, nothing is named
// (no package, no generic warning) and Remove stays closed with the reason
// and Try again beside it; other components keep their behaviour.
test('Exim: a malformed, failed or pending read names nothing and keeps Remove closed until the facts were shown', async () => {
  for (const bad of [mailFacts({ server: 'sendmail' }), mailFacts({ config_dir: 'etc/exim4' }), mailFacts({ queue_known: 'yes' }),
    mailFacts({ queued_messages: -1 }), mailFacts({ queued_messages: 1.5 }), mailFacts({ packages: [] }), 'exim']) {
    assert.equal(decodeRemovalImpact(eximImpact(bad)), null, JSON.stringify(bad));
  }
  assert.equal(decodeRemovalImpact(impact({ packages: ['postfix'] })).mail_server_removal, undefined, 'another removal carries no mail facts');
  for (const answer of [eximImpact(mailFacts({ queued_messages: -1 })), undefined, impact({ packages: EXIM_ALL })]) {
    await mount({ managed: payload([...SERVER, eximRow()]), impacts: answer === undefined ? {} : { exim: answer } });
    try {
      await openRemoval('exim');
      assert.equal(dialog().props['data-removal-impact'], 'unknown', JSON.stringify(answer));
      assert.ok(dialog().props['data-removal-facts-unread'] !== undefined);
      assert.deepEqual(chipsShown(), [], 'a package was named before the facts were read');
      const text = label(dialog());
      assert.ok(text.includes(say('services.removal.factsUnread', { name: 'Exim' })));
      assert.ok(!text.includes(say('services.uninstallWarn')) && !text.includes('exim4-daemon-heavy'));
      assert.ok(removeButton() && removeButton().props.disabled, 'Remove opened before the facts were shown');
      const retry = tree.root.findAll((node) => node.type === 'button' && label(node) === say('common.retry'))[0];
      assert.ok(retry, 'no Try again beside the reason');
      await act(async () => { retry.props.onClick(); });
      await settle();
      assert.equal(requests.filter((request) => request.method !== 'GET').length, 0, 'Try again changed something');
    } finally { await unmount(); }
  }
  // Review should-fix 6: the package manager busy, or its simulation not read, keeps Remove closed too, with its own reason.
  for (const answer of [eximImpact(mailFacts(), eximSimulation({ state: 'busy', remove: [] })), eximImpact(mailFacts(), eximSimulation({ state: 'unknown', remove: [] })),
    impact({ packages: EXIM_ALL, firewall_ports: ['25/tcp'], mail_server_removal: mailFacts() })]) {
    await mount({ managed: payload([...SERVER, eximRow()]), impacts: { exim: answer } });
    try {
      await openRemoval('exim');
      assert.equal(dialog().props['data-removal-impact'], 'unknown', JSON.stringify(answer.simulation));
      assert.ok(dialog().props['data-removal-sim-waiting'] !== undefined);
      assert.ok(label(dialog()).includes(say('services.removal.factsWaiting', { name: 'Exim' })));
      assert.ok(!label(dialog()).includes(say('services.removal.sim.busy')), 'told that Remove can still be pressed');
      assert.deepEqual(chipsShown(), []);
      assert.ok(removeButton() && removeButton().props.disabled, 'Remove opened on an unchecked simulation');
      const retry = tree.root.findAll((node) => node.type === 'button' && label(node) === say('common.retry'))[0];
      await act(async () => { retry.props.onClick(); });
      await settle();
      assert.equal(requests.filter((request) => request.method !== 'GET').length, 0);
    } finally { await unmount(); }
  }
  // Another component keeps its behaviour on a busy simulation: Remove stays open, checked again on the server.
  await mount({ managed: payload([...SERVER, eximRow({ removal_facts_first: undefined })]), impacts: { exim: eximImpact(mailFacts(), eximSimulation({ state: 'busy', remove: [] })) } });
  try {
    await openRemoval('exim');
    assert.equal(dialog().props['data-removal-impact'], 'known');
    assert.ok(removeButton() && !removeButton().props.disabled);
  } finally { await unmount(); }
  await mount({ managed: payload([...SERVER, eximRow()]), impacts: () => new Promise(() => {}) });
  try {
    await openRemoval('exim');
    assert.equal(dialog().props['data-removal-impact'], 'checking');
    assert.deepEqual(chipsShown(), []);
    assert.ok(removeButton() && removeButton().props.disabled, 'Remove opened while the facts were read');
  } finally { await unmount(); }
  // Read and shown: Remove opens.
  await mount({ managed: payload([...SERVER, eximRow()]), impacts: { exim: eximImpact(mailFacts()) } });
  try {
    await openRemoval('exim');
    assert.ok(removeButton() && !removeButton().props.disabled);
  } finally { await unmount(); }
  assert.deepEqual(page.removalFallbackPackages(eximRow()), [], 'Exim names no package before its facts');
  assert.deepEqual(page.removalFallbackPackages(component('mariadb', 'database', true, { packages: ['mariadb-server'] })), ['mariadb-server']);
});

test('the mail removal sentences live in the components part, not on the boot path', async () => {
  const keys = ['mailConfigFolder', 'mailQueueCount', 'mailQueueOne', 'mailQueueEmpty', 'mailQueueUnknown'].map((name) => `services.removal.removed.${name}`);
  const shell = { ...enShellHalf, ...trShellHalf };
  for (const key of keys) {
    assert.equal(typeof enComponents[key], 'string', key);
    assert.equal(typeof trComponents[key], 'string', key);
    assert.ok(!(key in shell), `${key} is on the boot path`);
  }
  assert.match(enComponents['services.removal.removed.mailQueueUnknown'], /could not be read/);
  assert.match(enComponents['services.removal.removed.mailConfigFolder'], /\{folder\}.*\{kept\}/);
});
