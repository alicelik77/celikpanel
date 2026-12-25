import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test, { mock } from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { apiErrorURL, compileSource, dataModule, domainDeletionQuestionURL, domainListURL, domainSubdomainsURL, reactURL, remoteURL, replaceLazyImport, sharedLayer } from './fixtures/shared-layer.mjs';
import { englishCatalogue, englishScreens, turkishCatalogue, turkishScreens } from './locale-catalogue.mjs';

// NO NEGATIVE UI UNLESS KNOWN, on the mounted screens (9 Oct 2026, D-024).
//
// Every screen of the first batch is mounted with the real shared layer and one
// of its reads is made to hang, to drop, to be refused or to answer with
// something that is not the contract. In each of those cases the screen must
// not say that something is missing, empty or not ready, and it must not offer
// an enabled control that submits or removes anything. The same read is then
// answered with a real negative, to show that the absence above is not an
// accident of the fixture: the text does appear once the server has said so.
//
// The report this comes from (8 Oct 2026): opening "Add domain" on a server
// that has DNS showed "an active, panel-managed DNS server is required…
// [Choose a DNS engine]" with the form disabled for the seconds the read took.

const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');
const screenFiles = [
  'AddDomainModal', 'Domains', 'databases/DatabasesPage', 'DomainDatabaseManager',
  'DomainConnection', 'DomainDNSManager', 'DomainPHPSettings', 'HostingTypePanel',
  // The second batch.
  'Settings', 'UsersPage', 'DomainFileManager', 'DomainSSLSettings', 'domain/CertificateCoverage', 'ImportPage', 'LicenseNotice', 'MonitoringPage',
  'ComponentDetail', 'ServiceRecordLookup', 'ServiceShell', 'DomainDetail',
  // The infrastructure zone's page (2026-10-16).
  'InfrastructureZone',
  // The Dashboard's "no website yet" cards (alpha.114, lab run 2).
  'NoWebsiteCards',
  // My account, whose two-factor panel was a Settings section until
  // v0.1.0-alpha.98 (D-037).
  'AccountPage',
  // alpha.126: "Problems now" on Monitoring and the Dashboard.
  'ProblemsNow',
];
// alpha.132: the domain page's row of sections and its parts draw these.
const icons = new Set(['AlertTriangle', 'XCircle', 'Lock', 'Eye', 'ChevronDown', 'LayoutGrid', 'AppWindow', 'Cpu', 'Folder', 'Mail', 'Database', 'Network', 'ShieldCheck', 'Archive', 'Wrench', 'Package']);
// Children of the screens under test that are not under test themselves.
const stubbedComponents = [
  'Link', 'PHPToolVersion', 'PanelPortCard', 'RepoCard', 'SecurityUpdatesCard', 'RoundcubeUpdateCard', 'WebmailAddressCard', 'RestartsCard', 'AppAccountLine', 'IsolationFact', 'TeamMembersPage', 'DNSServerSettings', 'SecurityAuditCard', 'ServerSetupSettings',
  'DomainGeneralSettings', 'DomainSSLOverviewCard', 'DomainMailManager', 'ChangePasswordModal', 'ChangeEmailModal',
  // 19 Dec 2026: the user name windows have their own test (username-change-mounted).
  'ChangeUsernameModal', 'ManagedUsernameModal',
  // alpha.114: My plan reads its own address.
  'MyPlanCard',
  'PendingInvitations', 'EmailVerificationCard',
  // 2 Nov 2026: the suspension dialogue and the Deletable list are their own screens.
  'SuspensionDialog', 'DeletableAccounts',
  // alpha.117: transfers read their own addresses (SubscriptionTransfer).
  'TransferRowAction', 'TransferRequestsList', 'TransferRequestCard',
  // alpha.117 (D-042): the rights panels and tabs of the Accounts page read
  // their own addresses; the Accounts list and the plans list are under test.
  'AccountRightsPanel', 'NewAccountRightsSection', 'BuiltinPlanRow', 'ReadyMark', 'OfferedItemsTab', 'PlanEditorGate', 'ResellerPlansTab', 'AdminRightsNotices',
  // alpha.120: the security emergency on the component pages reads its own address.
  'SecurityEmergencySection',
  // alpha.126: Monitoring's "Problems now" reads its own address
  // (tests/problems-now-mounted.test.mjs).
  'ProblemsNow',
  // alpha.126: the backup DNS check tool notice on Domains reads its own address.
  'DNSCheckToolNotice',
  // alpha.128: each database's tools read their own address (DatabaseTools).
  'DatabaseTools',
  // Slice B1: the web tools' card reads its own address (tests/dbtools-door-b1.test.mjs).
  'DBToolsCard',
  // alpha.129: a database's users and a user's new password are their own
  // parts (tests/database-users-alpha129.test.mjs).
  'DatabaseUsers', 'DatabaseUserPassword', 'EngineMark',
  // alpha.129: connections from outside read their own address when opened.
  'DatabaseRemoteAccess',
  // 20 Nov 2026: a database's encoding warning (tests/database-encoding-pg-utf8.test.mjs).
  'DatabaseEncodingWarning',
  // alpha.128: the visitor statistics above the logs read their own address.
  'VisitorStats',
  // alpha.128: the server's IP addresses on Settings read their own address.
  'IPAddressesSection',
  // alpha.128: the notifications list and cards read their own addresses
  // (tests/notifications-alpha128.test.mjs); My account loads them lazily.
  'NotificationsCenter', 'NotificationPreferencesCard', 'NotificationSettingsCard',
  // alpha.128 (G4): the sessions and panel access cards read their own
  // addresses; My account and Security load them lazily.
  'OwnSessionsCard', 'CustomerSessionsCard', 'PanelAccessCard', 'AllSessionsCard',
  // Slice S3: the database tool's block and each database's Open read their own address
  // (tests/dbmanager-card-s3.test.mjs).
  'DBManagerToolBlock', 'DBManagerOpen',
];
for (const name of screenFiles) {
  for (const match of source(`components/${name}.tsx`).matchAll(/import\s*\{([^}]+)\}\s*from 'lucide-react'/g)) {
    for (const item of match[1].split(',')) {
      const icon = item.replace(/\btype\b/, '').trim().split(/\s+as\s+/)[0];
      if (icon && icon !== 'LucideIcon') icons.add(icon);
    }
  }
}

const stub = dataModule(`
  import React from '${reactURL}';
  ${[...icons].map((name) => `export const ${name} = () => null;`).join('\n')}
  const i18n = { t: (key) => key, locale: 'en' };
  export const useI18n = () => i18n;
  export const useNavigate = () => (path) => { globalThis.currentTest.navigated.push(path); };
  // alpha.127: the administrator's install link; others see the sentence it carries.
  export const AdminInstallLink = (props) => props.fallback ?? null;
  export const useLocation = () => ({ pathname: '/', search: '', hash: '' });
  // alpha.133: a domain's Databases section drops ?create=1 from the address.
  export const replaceCurrentRouterURL = () => true;
  export const useAuth = () => ({ role: globalThis.currentTest.role });
  export const showToast = (...args) => globalThis.currentTest.toasts.push(args);
  export const PageHeader = (props) => React.createElement('header', null, props.title, props.subtitle, props.actions);
  export const HelpButton = () => null;
  export const useSearchParams = () => [new URLSearchParams(globalThis.currentTest.search ?? 'section=' + (globalThis.currentTest.section ?? 'panel')), () => {}];
  // The fail-closed decoder is ComponentOperation's; here it is the same test
  // on the one field these screens read. The operation tracker is not mounted.
  export const decodeManagedServicesSnapshot = (value) => (value && typeof value === 'object' && Array.isArray(value.services) ? value : null);
  export const decodeComponentRecords = decodeManagedServicesSnapshot;
  export const useComponentOperation = () => globalThis.currentTest.operation ?? { startInstall: async () => true, locked: false, checking: false, catalogSnapshot: null };
  export const publishComponentCensus = () => {};
  // The Panel's stored update check (alpha.96): nothing found here.
  export const availablePanelUpdate = () => null;
  export const wholeVersion = (text) => text;
  export const usePanelUpdateDiscovery = () => ({ status: 'idle', value: null, readAt: 0 });
  // alpha.114: invitations on the Users page and the address confirmation on My account.
  export const usePendingInvitations = () => ({ retry: async () => ({ state: 'loading' }) });
  export const useInvitationOutcome = () => ({ report: () => {}, dialog: null });
  export const useInvitationActions = () => ({ act: async () => {}, busy: null, dialog: null });
  export const InvitedStatus = () => null;
  // alpha.127: Monitoring's alerts, services and website checks read their own
  // addresses (tests/monitoring-alerts-alpha127.test.mjs); the charts are under test.
  export const AlertsSection = () => null, ServicesSection = () => null, SitesSection = () => null, SpikeNote = () => null;
  export const useMonitoringWords = () => i18n;
  export const decodeSnapshots = () => [], spikeMarks = () => [], formatBytes = (n) => String(n);
  export const announceOwnIdentityChanged = () => {};
  export const useDbmToolState = () => ({ loading: false, value: null, waitOver: false, checkAgain: () => {}, reread: () => {} });
  ${stubbedComponents.filter((name) => !icons.has(name)).map((name) => `export const ${name} = (props) => props.children ?? null;`).join('\n')}
`);
const shared = sharedLayer(stub);
const domainAccessURL = compileSource('auth/domainAccess.ts', () => stub);
const deletionURL = compileSource('lib/domainDeletionPending.ts', () => stub);
// The small readers beside lib/remote.ts are the real ones too.
const besideRemote = (specifier) => (specifier.endsWith('/remote') ? remoteURL : shared.resolve(specifier));
const subscriptionsURL = compileSource('lib/subscriptions.ts', besideRemote);
const accountsURL = compileSource('lib/accounts.ts', besideRemote);
const managedServicesURL = compileSource('lib/managedServices.ts', besideRemote);
const sslTierURL = compileSource('lib/sslTier.ts', () => stub);
const hstsRemainingURL = compileSource('lib/hstsRemaining.ts', () => stub);
// The identity a state-changing request carries is the real one (D-029).
const requestIdentityURL = compileSource('lib/requestIdentity.ts', () => stub);
const own = {
  '/auth/domainAccess': domainAccessURL, '/lib/domainDeletionPending': deletionURL,
  // alpha.134: the delete question and the words of its result, shipped.
  '/lib/domainDeletionQuestion': domainDeletionQuestionURL, '/lib/domainSubdomains': domainSubdomainsURL, '/lib/domainList': domainListURL, '/lib/subscriptions': subscriptionsURL,
  '/lib/accounts': accountsURL, '/lib/suspension': compileSource('lib/suspension.ts', besideRemote), '/lib/managedServices': managedServicesURL, '/lib/sslTier': sslTierURL, '/lib/hstsRemaining': hstsRemainingURL,
  '/lib/requestIdentity': requestIdentityURL,
  // alpha.132: the keys of a row of section tabs (Settings, a domain's page).
  '/lib/tablist': compileSource('lib/tablist.ts', () => stub),
  // alpha.119: the topic a domain's tab names for the guide's "?" (the real one).
  '/help/guide/context': compileSource('help/guide/context.ts', () => stub),
  // Who renews a website certificate and what the administrator does (D-040).
  '/lib/sslRenewal': compileSource('lib/sslRenewal.ts', () => stub),
  // Reads that run only while the page is visible are the real ones (2026-10-15).
  '/lib/visibleReads': compileSource('lib/visibleReads.ts', () => stub),
  // Component names in the interface language (2026-10-15).
  '/lib/componentName': compileSource('lib/componentName.ts', () => stub),
  // The infrastructure DNS zones beside the domains (2026-10-16).
  '/lib/infrastructureZones': compileSource('lib/infrastructureZones.ts', besideRemote),
  // The panel's certificate name (alpha.114 screens round).
  '/lib/panelCertificate': compileSource('lib/panelCertificate.ts', () => stub),
  // What the license check itself says (D-039, 2026-10-30).
  '/lib/licenseOffline': compileSource('lib/licenseOffline.ts', () => stub),
  // Plans and rights (alpha.117): the shipped decoders and helpers.
  '/lib/rights': compileSource('lib/rights.ts', (specifier) => (specifier.endsWith('/apiError') ? apiErrorURL : stub)),
  // alpha.133 round 5: what deleting a database does to its users, the shipped words.
  '/lib/databaseDeleteWords': compileSource('lib/databaseDeleteWords.ts', () => stub),
  // 14 Dec 2026: whether the database tool counts as on or off for the tools card, the shipped mapping.
  '/lib/dbManagerState': compileSource('lib/dbManagerState.ts', () => stub),
};
// The two notices of 10 Oct 2026 are the shipped ones: what a service action
// ended with, and a change whose one-time result is not kept.
own['/ServiceActionNotice'] = shared.compile('components/ServiceActionNotice.tsx', own);
own['/OnceOnlyNotice'] = shared.compile('components/OnceOnlyNotice.tsx', own);
// The shared problem pattern is the shipped one too (2026-10-31).
own['/BlockingProblems'] = shared.compile('components/BlockingProblems.tsx', own);
// So is the notice of a certificate request certbot did not fulfil (11 Oct 2026).
own['/CertificateIssueNotice'] = shared.compile('components/CertificateIssueNotice.tsx', own);
// Get certificate is off for a name that does not point here (2 Nov 2026): the shipped gate and notice.
own['/lib/certificateNames'] = compileSource('lib/certificateNames.ts', () => stub);
own['/CertificateReachNotice'] = shared.compile('components/CertificateReachNotice.tsx', own);
// alpha.114: the names a new site found pointing elsewhere, the shipped card.
own['/KeptSiteRecords'] = shared.compile('components/KeptSiteRecords.tsx', own);
// alpha.133: the guide of a deletion waiting for its DNS step is the shipped one.
own['/lib/deletionGuide'] = compileSource('lib/deletionGuide.ts', (specifier) => (specifier.endsWith('/domainDeletionPending') ? deletionURL : shared.resolve(specifier.replace(/^\.\//, '../lib/'))));
own['/DeletionWaitingGuide'] = shared.compile('components/DeletionWaitingGuide.tsx', own);
const modalURL = shared.compile('components/AddDomainModal.tsx', own);
const { COMPONENT_RECORDS_URL, fetchJoined, invalidate } = await import(remoteURL);
const load = async (name, more = {}) => (await import(shared.compile(`components/${name}.tsx`, { ...own, ...more })))[name];
const AddDomainModal = (await import(modalURL)).AddDomainModal;
const Domains = await load('Domains', { '/AddDomainModal': modalURL });
// alpha.133: the left menu's Databases page and its one decoder (lib/visibleDatabases.ts).
const DatabasesPage = (await import(shared.compile('components/databases/DatabasesPage.tsx', { ...own, '/lib/visibleDatabases': compileSource('lib/visibleDatabases.ts', () => stub) }))).DatabasesPage;
const DomainDatabaseManager = await load('DomainDatabaseManager');
// alpha.135: Maintenance → What deletions left, the shipped card and decoder.
const DeletionHoldingCard = await load('DeletionHoldingCard', { '/lib/deletionHolding': compileSource('lib/deletionHolding.ts', () => stub) });
const DomainConnection = await load('DomainConnection');
const DomainDNSManager = await load('DomainDNSManager');
const DomainPHPSettings = await load('DomainPHPSettings');
const HostingTypePanel = await load('HostingTypePanel');
// The second batch. A screen that mounts another screen under test gets the
// real one; everything else it mounts is the stub.
const Settings = await load('Settings');
const AccountPage = (await import(replaceLazyImport(replaceLazyImport(shared.compile('components/AccountPage.tsx', own), './Notifications', stub), './PanelSessions', stub))).AccountPage;
const UsersPage = await load('UsersPage');
const fileManagerURL = shared.compile('components/DomainFileManager.tsx', own);
const DomainFileManager = (await import(fileManagerURL)).DomainFileManager;
// alpha.134: the certificate screen's list of what is protected, the shipped modules.
own['/coverageLines'] = compileSource('components/domain/coverageLines.ts', (specifier) => (specifier.endsWith('/dateFormat') ? shared.resolve('/lib/dateFormat') : stub));
own['/CertificateCoverage'] = shared.compile('components/domain/CertificateCoverage.tsx', own);
const sslSettingsURL = shared.compile('components/DomainSSLSettings.tsx', own);
const DomainSSLSettings = (await import(sslSettingsURL)).DomainSSLSettings;
const ImportPage = await load('ImportPage');
const LicenseNotice = await load('LicenseNotice');
const NoWebsiteCards = await load('NoWebsiteCards');
const MonitoringPage = await load('MonitoringPage');
const ServiceShell = await load('ServiceShell');
const ComponentDetail = await load('ComponentDetail', { '/ServiceShell': dataModule(`export const ServiceShell = (props) => props.children;`), '/SecurityEmergency': stub });
const ServiceRecordLookup = await load('ServiceRecordLookup');
// alpha.132: the domain page is a row of sections, each its own lazy file.
// The Security section is the shipped one (its certificate part is the
// shipped SSL/TLS screen, under test below); every other section, the health
// strip (its own test: domain-health-alpha128) and Security's two other parts
// stand aside. The page writes its place to the address, so it gets an
// address that answers like the router's.
const domainRouterURL = dataModule(`
  import React from '${reactURL}';
  const listeners = new Set();
  const subscribe = (listener) => { listeners.add(listener); return () => listeners.delete(listener); };
  export const useSearchParams = () => {
    const search = React.useSyncExternalStore(subscribe, () => globalThis.currentTest.search ?? '');
    const params = React.useMemo(() => new URLSearchParams(search), [search]);
    const set = React.useCallback((next) => { globalThis.currentTest.search = next.toString(); listeners.forEach((listener) => listener()); }, []);
    return [params, set];
  };
  // alpha.132: another part of the open section moves the address in place.
  export const useLocation = () => ({ pathname: '/domains/example.com', search: '', hash: '' });
  export const replaceCurrentRouterURL = (to) => { globalThis.currentTest.search = new URL(to, 'https://panel.test').search.slice(1); listeners.forEach((listener) => listener()); return true; };
`);
const domainSectionsURL = compileSource('components/domain/sections.ts', () => stub);
const domainOwn = {
  ...own,
  '/router': domainRouterURL,
  '/sections': domainSectionsURL,
  '/lib/domainSectionIcons': compileSource('lib/domainSectionIcons.ts', (specifier) => (specifier.endsWith('/sections') ? domainSectionsURL : stub)),
  '/DomainSSLSettings': sslSettingsURL,
  '/DomainConnection': shared.compile('components/DomainConnection.tsx', own),
};
domainOwn['/domain/SectionRow'] = shared.compile('components/domain/SectionRow.tsx', domainOwn);
domainOwn['/SectionParts'] = shared.compile('components/domain/SectionParts.tsx', domainOwn);
const quietSection = (name) => dataModule(`export const ${name} = () => null;`);
let securitySectionURL = shared.compile('components/domain/sections/SecuritySection.tsx', domainOwn);
securitySectionURL = replaceLazyImport(securitySectionURL, '../../DomainSiteFeatures', dataModule('export const DomainSiteProtect = () => null;'));
securitySectionURL = replaceLazyImport(securitySectionURL, '../../DomainMalwareScan', dataModule('export const DomainMalwareScan = () => null;'));
let domainDetailURL = shared.compile('components/DomainDetail.tsx', domainOwn);
for (const name of ['OverviewSection', 'SiteSection', 'AppsSection', 'ProgramsSection', 'FilesSection', 'MailSection', 'DatabasesSection', 'DnsSection', 'BackupsSection', 'AdvancedSection']) {
  domainDetailURL = replaceLazyImport(domainDetailURL, `./domain/sections/${name}`, quietSection(name));
}
domainDetailURL = replaceLazyImport(domainDetailURL, './domain/sections/SecuritySection', securitySectionURL);
domainDetailURL = replaceLazyImport(domainDetailURL, './DomainHealthStrip', dataModule(`export const DomainHealthStrip = () => null;`));
const DomainDetailByName = (await import(domainDetailURL)).DomainDetailByName;

// --- What the server answers when nothing is wrong ----------------------------
const caps = (overrides = {}) => ({
  web_server: 'nginx', php_versions: ['8.3'], dns_server: 'bind', dns_identity_ready: true,
  dns_management_mode: 'local', dns_management_ready: true, mail_server: true,
  database_servers: ['mariadb'], db_tools: [], ...overrides,
});
const domainRow = { id: 1, domain_name: 'example.com', status: 'active', created_at: '2026-01-01T00:00:00Z', project_type: 'php', php_version: '8.3' };
// alpha.133: what GET /api/v1/databases/visible answers (one visibility rule).
const visibleDatabase = {
  id: 5, name: 'shop', engine: 'mariadb', owner: { id: 3, username: 'customer1', role: 'customer', parent: null, self: false },
  domain: { id: 1, name: 'example.com' }, size_bytes: 14_900_000, created_at: '2026-11-11T10:00:00Z', users: [{ id: 7, username: 'shop' }],
};
const visibleAnswer = (overrides = {}) => ({ databases: [visibleDatabase], engines: [{ engine: 'mariadb', installed: true, running: true }], may_create: true, ...overrides });
const connection = (overrides = {}) => ({
  domain: 'example.com', server_ip: '192.0.2.4', nameservers: ['ns1.example.net', 'ns2.example.net'],
  live_nameservers: ['ns1.example.net', 'ns2.example.net'], live_ips: ['192.0.2.4'], status: 'delegated', ssl_ready: true,
  glue_needed: false, nameservers_usable: true, checked_at: '2026-10-09T00:00:00Z', dns_management_mode: 'local', ...overrides,
});
const json = (body, status = 200) => () => Response.json(body, { status });
const healthy = {
  '/api/v1/hosting/capabilities': json(caps()),
  '/api/v1/domains': json([domainRow]),
  '/api/v1/subscriptions': json({ subscriptions: [] }),
  // An administrator's Domains page also reads the infrastructure zones (2026-10-16).
  '/api/v1/dns/infrastructure-zones': json({ zones: [] }),
  '/api/v1/databases/visible': json(visibleAnswer()),
  '/api/v1/domains/1/databases': json({ databases: [{ id: 3, name: 'example_com_app', type: 'mysql', user: 'app', created_at: '2026-01-01T00:00:00Z' }], available_types: ['mysql'] }),
  '/api/v1/domains/1/connection': json(connection()),
  '/api/v1/domains/1/dns/zone': json({ type: 'NATIVE', management: 'local' }),
  '/api/v1/domains/1/dns/records': json({ records: [{ id: 1, name: 'example.com', type: 'A', content: '192.0.2.4', ttl: 3600, disabled: false }] }),
  // What the handler writes (cmd/panel/dnssec_handlers.go): `secured` and `ds`.
  // This was `{ enabled: false }`, which the panel read as "not signed"; since
  // the fourth batch an answer without `secured` is "could not check".
  '/api/v1/domains/1/dnssec': json({ secured: false, ds: null }),
  '/api/v1/domains/1/php': json({ domain_id: 1, domain_name: 'example.com', php_version: '8.3', pool_name: 'example', pool_config: { pm: 'dynamic' } }),
  '/api/v1/domains/1/hosting': json({ project_type: 'static' }),
  '/api/v1/runtimes/node': json({ installed: [] }),
  // The second batch.
  '/api/v1/auth/2fa/status': json({ enabled: true }),
  // My account's email card (alpha.99).
  '/api/v1/auth/me': json({ username: 'ada', role: 'admin', effective_role: 'admin', account_type: 'account', email: 'ada@example.com', impersonating: false, features: {} }),
  '/api/v1/panel/certificate': json({ https_enabled: true, self_signed: false, issuer: 'R11', expires_at: '2027-01-01T00:00:00Z' }),
  '/api/v1/users': json({ users: [{ id: 7, username: 'ada', email: 'ada@example.com', role: 'customer', status: 'active', subscriptions: 1, domains: 1, created_at: '' }] }),
  '/api/v1/plans': json({ plans: [{ id: 2, name: 'Basic', max_domains: 5, max_databases: 5, max_email_accounts: 5, disk_quota_mb: 1024, bandwidth_quota_mb: 1024 }] }),
  '/api/v1/domains/1/files': json({ files: [{ name: 'index.php', path: '/index.php', is_dir: false, size: 12, permissions: '-rw-r--r--', mod_time: '2026-10-01T00:00:00Z' }] }),
  '/api/v1/domains/1/ssl': json({
    domain_id: 1, domain_name: 'example.com', has_certificate: true, managed_names: ['example.com'],
    settings: { force_https: true, hsts_enabled: false, hsts_max_age: 300 },
    certificate: {
      id: 4, type: 'letsencrypt', provider_id: 'letsencrypt', issuer: 'R11', subject: 'example.com', issued_at: '2026-09-01T00:00:00Z',
      expires_at: '2026-12-01T00:00:00Z', days_until_expiry: 60, auto_renew: true, renewal_status: 'ok', status: 'active',
      dns_names: ['example.com'], activated: true, usable: true, trust_status: 'trusted', activation_pending: false, dependents_pending: false,
    },
  }),
  '/api/v1/domains/1/ssl/mail': json({ secure_mail: false }),
  '/api/v1/domains/1/usage': json({ disk_usage: 1024, bandwidth: 2048 }),
  '/api/v1/ssl/providers': json({ providers: [{ id: 'letsencrypt', name: 'Let’s Encrypt', note: '', needs_eab: false }] }),
  // alpha.134: what the certificate protects, read beside it.
  '/api/v1/domains/1/ssl/coverage': json({ mail_name: 'mail.example.com', lines: [] }),
  '/api/v1/metrics/history': json({ samples: [1, 2, 3].map((n) => ({ ts: `2026-10-09T00:0${n}:00Z`, cpu: 10 * n, mem_used: n, mem_total: 8, disk_used: n, disk_total: 80, load1: n / 10 })) }),
  '/api/v1/metrics/problems': json({ checked_at: '2026-10-09T00:04:00Z', problems: [], unknown: [] }),
  '/api/v1/managed-services': json({ services: [{ id: 'redis', name: 'Redis', kind: 'service', is_installed: true, status: 'active (running)', unit: 'redis-server', versions: [], ports: ['6379/tcp'], config_files: [{ path: '/etc/redis/redis.conf', is_managed: false }] }] }),
  '/api/v1/service/logs': json({ lines: ['Ready to accept connections'] }),
  '/api/v1/panel/license': json({ state: 'active', can_provision: true }),
};

// --- The ways a read can fail to produce a known answer -----------------------
const failures = {
  'still on its way': () => new Promise(() => {}),
  'dropped connection': () => Promise.reject(new TypeError('fetch failed')),
  'refused by the server': json({ error: 'server sentence', code: 'INTERNAL' }, 502),
  'an answer that is not the contract': json('not the contract'),
};

const originalFetch = globalThis.fetch;
let tree, calls;
// `changes` answers what a screen sends (anything but GET), by path; a change
// with no entry is accepted. The browser's own objects a screen touches are
// the least that lets it run: an address, and a storage that keeps what is put
// in it. An attempt to move the page is recorded, never followed.
function serve(overrides = {}, role = 'admin', changes = {}) {
  calls = [];
  globalThis.currentTest = { toasts: [], navigated: [], navigatedTo: [], role };
  globalThis.confirm = () => true;
  globalThis.document = { addEventListener() {}, removeEventListener() {} };
  const stored = new Map();
  globalThis.localStorage = {
    getItem: (key) => (stored.has(key) ? stored.get(key) : null),
    setItem: (key, value) => { stored.set(key, String(value)); },
    removeItem: (key) => { stored.delete(key); },
  };
  const moved = globalThis.currentTest.navigatedTo;
  globalThis.window = {
    location: {
      hostname: 'panel.example.com', port: '2083', origin: 'http://panel.example.com:2083',
      set href(address) { moved.push(address); },
      assign(address) { moved.push(address); },
    },
    open() {},
    // A page's own timers (for example the list reading a waiting deletion
    // again) are recorded by the tests that follow them; here they never fire.
    setTimeout: () => 0,
    clearTimeout() {},
  };
  const table = { ...healthy, ...overrides };
  globalThis.fetch = (url, options = {}) => {
    const method = options.method || 'GET';
    calls.push({ method, url, body: options.body });
    if (method !== 'GET') {
      const change = changes[url.split('?')[0]];
      return Promise.resolve().then(() => (change ? change(options) : Response.json({ success: true })));
    }
    const answer = table[url.split('?')[0]];
    if (!answer) return Promise.resolve(Response.json({ error: 'no such route in this test' }, { status: 404 }));
    return Promise.resolve().then(() => answer({ url }));
  };
}
const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
async function mount(Component, props = {}) {
  await act(async () => {
    tree = Renderer.create(React.createElement(Component, props));
    await settled();
    await settled();
  });
}
async function cleanup() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined;
  globalThis.fetch = originalFetch;
  delete globalThis.currentTest;
  delete globalThis.document;
  delete globalThis.localStorage;
  delete globalThis.window;
}
const text = () => JSON.stringify(tree.toJSON());
const has = (key) => text().includes(`"${key}"`) || text().includes(key);
const hostButtons = () => tree.root.findAll((node) => node.type === 'button');
const labelOf = (node) => [node.props['aria-label'], node.props.title, ...[].concat(node.props.children ?? [])]
  .filter((part) => typeof part === 'string').join(' ');
const buttons = (label) => hostButtons().filter((node) => labelOf(node).includes(label));
const press = async (node) => {
  await act(async () => {
    await node.props.onClick({});
    await settled();
    await settled();
  });
};
const reads = (path) => calls.filter((call) => call.method === 'GET' && call.url.split('?')[0] === path).length;

// A control that submits a form or removes something. None of these may be
// enabled while what it acts on is not known: none at all on a screen none of
// whose reads has answered, and none that depends on the one read withheld.
const destructiveWords = /delete|remove|\bsil\b|kaldır|rotate/i;
const submits = (node) => node.props.type === 'submit';
const removes = (node) => destructiveWords.test(labelOf(node)) || /text-danger|hover:text-danger/.test(node.props.className ?? '');
const enabled = (which) => hostButtons().filter((node) => !node.props.disabled && which(node)).map(labelOf);
const enabledDangerousControls = () => enabled((node) => submits(node) || removes(node));
// alpha.132: a row's rare actions are words in its "More" menu (components/kit/rows/RowActions.tsx);
// Delete is the menu's last item. A menu item that cannot be used now is aria-disabled
// (it stays readable with its reason) and does nothing when pressed.
const openRowMenu = async (name) => {
  const more = hostButtons().find((node) => node.props['data-row-more'] === name);
  assert.ok(more, `no More menu on the row ${name}`);
  if (more.props['aria-expanded']) return;
  await act(async () => { more.props.onClick({}); });
};
const rowItem = (id) => hostButtons().find((node) => node.props.role === 'menuitem' && node.props['data-row-action'] === id);
const rowButton = (id) => hostButtons().filter((node) => node.props.role !== 'menuitem' && node.props['data-row-action'] === id);

// --- The table -----------------------------------------------------------------
// screen:   what is mounted, with which props and role
// read:     the address whose answer is withheld
// negative: text keys that claim something about the server; none may be drawn
// checking / unknown: what the screen says instead ('' = it says nothing itself)
// known:    an answer that makes one of the negative keys true, and that key
const domain = { domainId: 1, domainName: 'example.com' };
const table = [
  {
    screen: 'Add domain dialogue', Component: AddDomainModal, props: { onClose() {}, onSuccess() {} },
    read: '/api/v1/hosting/capabilities',
    negative: ['domains.add.needsDns', 'err.DNS_SETTINGS_REQUIRED', 'err.DNS_SERVER_REQUIRED.action', 'err.DNS_SETTINGS_REQUIRED.action', 'domains.add.needsWebServer'],
    checking: 'dns.checkingServer', unknown: 'domains.add.dnsUnknown',
    known: [json(caps({ dns_server: '', dns_identity_ready: false, dns_management_ready: false })), 'domains.add.needsDns'],
    alsoDisabled: 'domains.add.create',
  },
  {
    screen: 'Domains page (DNS readiness, with domains)', Component: Domains,
    read: '/api/v1/hosting/capabilities',
    negative: ['domains.add.needsDns', 'err.DNS_SETTINGS_REQUIRED', 'err.DNS_SERVER_REQUIRED.action', 'err.DNS_SETTINGS_REQUIRED.action'],
    checking: '', unknown: '',
    known: [json(caps({ dns_server: 'bind', dns_identity_ready: false, dns_management_ready: false })), 'err.DNS_SETTINGS_REQUIRED'],
  },
  {
    screen: 'Domains page (DNS readiness, no domains yet)', Component: Domains,
    with: { '/api/v1/domains': json([]) },
    read: '/api/v1/hosting/capabilities',
    negative: ['domains.add.needsDns', 'err.DNS_SETTINGS_REQUIRED', 'err.DNS_SERVER_REQUIRED.action', 'err.DNS_SETTINGS_REQUIRED.action'],
    checking: '', unknown: '',
    known: [json(caps({ dns_server: '', dns_identity_ready: false, dns_management_ready: false })), 'err.DNS_SERVER_REQUIRED.action'],
  },
  {
    screen: 'Domains page (the list)', Component: Domains,
    read: '/api/v1/domains',
    negative: ['domains.empty', 'domains.emptyHint'],
    checking: 'domains.checking', unknown: 'domains.unknown',
    known: [json([]), 'domains.empty'],
  },
  {
    screen: 'Domains page (subscription usage)', Component: Domains,
    read: '/api/v1/subscriptions',
    negative: ['quota.unlimited'],
    checking: '', unknown: 'quota.unknown',
    known: [json({ subscriptions: [{ id: 1, name: 'Main', owner: 'admin', usage: { disk_used_bytes: 1, disk_limit_bytes: 0, domains: 1, domains_limit: 1, databases: 0, databases_limit: 1, mail_accounts: 0, mail_limit: 1 } }] }), 'quota.unlimited'],
  },
  {
    screen: 'Databases page (the databases one may see)', Component: DatabasesPage,
    read: '/api/v1/databases/visible',
    // "Add database" is not drawn until the answer says one may be added.
    negative: ['databases.empty.admin', 'databases.noEngine.title', 'databases.openComponents', 'databases.noMatch', 'databases.addDatabase'],
    checking: 'databases.checking', unknown: 'databases.unknown',
    known: [json(visibleAnswer({ databases: [] })), 'databases.empty.admin'],
  },
  {
    screen: 'Domain databases (the list)', Component: DomainDatabaseManager, props: domain,
    read: '/api/v1/domains/1/databases',
    negative: ['databases.empty.databases', 'No databases created yet', 'db.teamEngineUnavailable'],
    checking: 'db.checking', unknown: 'db.unknown',
    known: [json({ databases: [], available_types: ['mysql'] }), 'databases.empty.databases'],
  },
  {
    screen: 'Domain databases (engines, administrator)', Component: DomainDatabaseManager, props: domain,
    read: '/api/v1/hosting/capabilities',
    negative: ['databases.noServersHint', 'db.teamEngineUnavailable', 'dbtools.install'],
    checking: 'db.checkingEngines', unknown: 'db.enginesUnknown',
    known: [json(caps({ database_servers: [] })), 'databases.noServersHint'],
    alsoDisabled: 'ddb.create',
  },
  {
    screen: 'Domain databases (team member)', Component: DomainDatabaseManager, props: { ...domain, isAdditionalUser: true }, role: 'additional_user',
    read: '/api/v1/domains/1/databases',
    negative: ['db.teamEngineUnavailable', 'databases.empty.databases'],
    checking: 'db.checking', unknown: 'db.unknown',
    known: [json({ databases: [], available_types: [] }), 'db.teamEngineUnavailable'],
    alsoDisabled: 'ddb.create',
  },
  {
    screen: 'Domain connection card', Component: DomainConnection, props: domain,
    read: '/api/v1/domains/1/connection',
    negative: ['conn.intro', 'conn.sslBlocked', 'conn.none', 'conn.status.unresolved', 'conn.status.elsewhere', 'conn.nsBroken.title'],
    checking: 'conn.checking', unknown: 'conn.readFailed',
    known: [json(connection({ status: 'unresolved', live_nameservers: [], live_ips: [], ssl_ready: false })), 'conn.intro'],
  },
  {
    screen: 'Domain DNS records (is the zone served)', Component: DomainDNSManager, props: domain,
    read: '/api/v1/hosting/capabilities',
    negative: ['dns.notServed'],
    checking: 'dns.checkingServer', unknown: 'server sentence|dns.statusUnavailable',
    known: [json(caps({ dns_server: '', dns_identity_ready: false })), 'dns.notServed'],
  },
  {
    screen: 'Domain PHP settings (installed versions)', Component: DomainPHPSettings, props: { ...domain, currentVersion: '8.3', onVersionChange() {} },
    read: '/api/v1/hosting/capabilities',
    negative: [],
    checking: 'php.checkingVersions', unknown: 'php.versionsUnknown',
    known: null,
  },
  {
    screen: 'Hosting type (is PHP installed)', Component: HostingTypePanel, props: domain,
    read: '/api/v1/hosting/capabilities',
    negative: ['hosting.phpMissing'],
    checking: '', unknown: 'hosting.phpUnknown',
    known: [json(caps({ php_versions: [] })), 'hosting.phpMissing'],
  },
  // --- The second batch ------------------------------------------------------
  {
    screen: 'My account (two-factor sign-in)', Component: AccountPage,
    read: '/api/v1/auth/2fa/status',
    // "Off" is the setup form; before this it was offered on a failed read.
    negative: ['settings.2fa.reauthHint', 'settings.2fa.setup'],
    checking: 'settings.2fa.checking', unknown: 'settings.2fa.unknown',
    known: [json({ enabled: false }), 'settings.2fa.setup'],
  },
  {
    screen: 'Settings (the certificate the Panel serves)', Component: Settings,
    read: '/api/v1/panel/certificate',
    negative: ['panelCert.selfSigned', 'panelCert.notReadable'],
    checking: 'panelCert.checking', unknown: 'panelCert.unknown',
    known: [json({ https_enabled: true, self_signed: true }), 'panelCert.selfSigned'],
    alsoDisabled: 'panelCert.issue',
  },
  {
    screen: 'Accounts (the list)', Component: UsersPage,
    read: '/api/v1/users',
    negative: ['users.empty', 'users.emptyHint'],
    checking: 'users.checking', unknown: 'users.unknown',
    known: [json({ users: [] }), 'users.empty'],
    alsoDisabled: 'users.add',
  },
  {
    screen: 'Accounts (the plans an account is created with)', Component: UsersPage,
    read: '/api/v1/plans',
    negative: [],
    checking: '', unknown: 'users.plansUnknown',
    known: null,
    alsoDisabled: 'users.add',
  },
  {
    screen: 'Domain files (a folder)', Component: DomainFileManager, props: domain,
    read: '/api/v1/domains/1/files',
    negative: ['files.empty'],
    checking: 'files.checking', unknown: 'files.unknown',
    known: [json({ files: [] }), 'files.empty'],
    alsoDisabled: 'files.newFolder',
  },
  {
    screen: 'Domain certificate', Component: DomainSSLSettings, props: { ...domain, mailAvailable: true },
    read: '/api/v1/domains/1/ssl',
    negative: ['ssl.noCert', 'ssl.status.none', 'ssl.httpsCertificateRequired'],
    checking: 'ssl.checking', unknown: 'ssl.unknown',
    known: [json({ domain_id: 1, domain_name: 'example.com', has_certificate: false, settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } }), 'ssl.noCert'],
  },
  {
    screen: 'Domain certificate (the authorities a certificate can be requested from)', Component: DomainSSLSettings, props: { ...domain, mailAvailable: true },
    with: { '/api/v1/domains/1/ssl': json({ domain_id: 1, domain_name: 'example.com', has_certificate: false, settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } }) },
    read: '/api/v1/ssl/providers',
    negative: [],
    checking: 'ssl.checkingProviders', unknown: 'ssl.providersUnknown',
    known: null,
    alsoDisabled: 'ssl.issue',
  },
  {
    screen: 'Monitoring', Component: MonitoringPage,
    read: '/api/v1/metrics/history',
    negative: ['monitoring.empty'],
    checking: 'monitoring.checking', unknown: 'monitoring.unknown',
    known: [json({ samples: [] }), 'monitoring.empty'],
  },
  {
    screen: 'A component (its record)', Component: ComponentDetail, props: { serviceId: 'redis', onBack() {} },
    read: '/api/v1/managed-services',
    negative: ['component.configNone', 'component.portsNone', 'component.logsEmpty'],
    checking: 'component.checking', unknown: 'component.unknown',
    known: [json({ services: [{ id: 'redis', name: 'Redis', kind: 'service', is_installed: true, status: 'active (running)', unit: 'redis-server', versions: [] }] }), 'component.configNone'],
  },
  {
    screen: 'A component (its log)', Component: ComponentDetail, props: { serviceId: 'redis', onBack() {} },
    read: '/api/v1/service/logs',
    negative: ['component.logsEmpty'],
    checking: 'component.logsChecking', unknown: 'component.logsUnknown',
    known: [json({ lines: [] }), 'component.logsEmpty'],
  },
  {
    screen: 'A component page after a reload', Component: ServiceRecordLookup, props: { serviceId: 'redis', onBack() {}, children: () => 'component-page' },
    read: '/api/v1/managed-services',
    negative: ['component.absent'],
    checking: 'component.checking', unknown: 'component.unknown',
    // The catalogue always has rows; this one does not have the component asked for.
    known: [json({ services: [{ id: 'bind', name: 'BIND', is_installed: false, status: 'not_installed' }] }), 'component.absent'],
  },
  {
    screen: 'A domain page (looked up by name)', Component: DomainDetailByName, props: { domainName: 'example.com', onBack() {} },
    read: '/api/v1/domains',
    negative: ['domain.absent', 'domain.noAccess'],
    checking: 'domain.checking', unknown: 'domain.unknown',
    known: [json([]), 'domain.absent'],
  },
];

for (const row of table) {
  for (const [failure, answer] of Object.entries(failures)) {
    test(`${row.screen}: ${failure} → nothing negative, nothing that depends on it enabled`, async () => {
      serve({ ...row.with, [row.read]: answer }, row.role);
      try {
        await mount(row.Component, row.props);
        for (const key of row.negative) assert.ok(!has(key), `${key} is drawn although ${row.read} is not known`);
        if (row.alsoDisabled) {
          const controls = buttons(row.alsoDisabled);
          assert.ok(controls.length > 0, `${row.alsoDisabled} is not drawn`);
          assert.ok(controls.every((node) => node.props.disabled), `${row.alsoDisabled} is enabled`);
        }
        const pending = failure === 'still on its way';
        const expected = pending ? row.checking : row.unknown;
        if (expected) assert.match(text(), new RegExp(expected.replaceAll('.', '\\.')), `the screen does not say "${expected}"`);
        if (pending) {
          if (row.unknown) assert.doesNotMatch(text(), new RegExp(row.unknown.replaceAll('.', '\\.')), 'a read that has not failed is shown as failed');
          assert.equal(buttons('common.retry').length, 0, 'Retry is offered for a read that has not failed');
        } else if (row.unknown) {
          assert.ok(buttons('common.retry').length >= 1, 'a failed read offers no Retry');
          if (row.checking) assert.doesNotMatch(text(), new RegExp(row.checking.replaceAll('.', '\\.')), 'a failed read is still shown as checking');
        }
        assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'the screen changed something');
      } finally {
        await cleanup();
      }
    });
  }

  if (row.known) {
    test(`${row.screen}: the negative text does appear once the server has said so`, async () => {
      serve({ ...row.with, [row.read]: row.known[0] }, row.role);
      try {
        await mount(row.Component, row.props);
        assert.ok(has(row.known[1]), `${row.known[1]} is not drawn for a known negative answer`);
        assert.equal(buttons('common.retry').length, 0);
      } finally {
        await cleanup();
      }
    });
  }

  if (row.unknown) test(`${row.screen}: Retry reads again and the answer replaces the notice`, async () => {
    let attempt = 0;
    serve({ ...row.with, [row.read]: (request) => (attempt++ === 0 ? failures['refused by the server']() : healthy[row.read](request)) }, row.role);
    try {
      await mount(row.Component, row.props);
      const before = reads(row.read);
      assert.equal(buttons('common.retry').length, 1);
      await press(buttons('common.retry')[0]);
      assert.equal(reads(row.read), before + 1, 'Retry did not read exactly once');
      assert.equal(buttons('common.retry').length, 0, 'the notice stayed after a good answer');
      assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'Retry changed something');
    } finally {
      await cleanup();
    }
  });
}

// --- Every read of a screen withheld at once ------------------------------------
// The whole screen, with nothing answered or with nothing reachable: no claim
// about the server anywhere on it, and not one enabled control that submits or
// removes.
const mounts = new Map();
for (const row of table) {
  const key = `${row.Component.name}/${row.role ?? 'admin'}`;
  if (!mounts.has(key)) mounts.set(key, { ...row, negative: [] });
  mounts.get(key).negative.push(...row.negative);
}
for (const row of mounts.values()) {
  for (const failure of ['still on its way', 'dropped connection']) {
    test(`${row.Component.name} (${row.role ?? 'administrator'}): every read ${failure} → no negative text, no enabled submit or remove`, async () => {
      serve(Object.fromEntries(Object.keys(healthy).map((path) => [path, failures[failure]])), row.role);
      try {
        await mount(row.Component, row.props);
        for (const key of new Set(row.negative)) assert.ok(!has(key), `${key} is drawn although nothing is known`);
        assert.deepEqual(enabledDangerousControls(), [], 'a submitting or removing control is enabled');
        assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
      } finally {
        await cleanup();
      }
    });
  }
}

// --- The owner's incident, step by step ----------------------------------------

test('Add domain: checking shows the form and one quiet line; the blocker never appears on the way to a good answer', async () => {
  let release;
  serve({ '/api/v1/hosting/capabilities': () => new Promise((resolve) => { release = () => resolve(Response.json(caps())); }) });
  try {
    await mount(AddDomainModal, { onClose() {}, onSuccess() {} });
    const submit = () => tree.root.findAll((node) => node.type === 'button' && node.props.type === 'submit')[0];
    assert.ok(has('dns.checkingServer'));
    assert.ok(has('domains.add.domainName'), 'the form is not shown while checking');
    assert.equal(tree.root.findAllByProps({ type: 'text' })[0].props.disabled, undefined, 'the name cannot be typed while checking');
    assert.deepEqual(tree.root.findAllByProps({ name: 'purpose' }).map((radio) => radio.props.disabled), [false, false, false]);
    assert.equal(submit().props.disabled, true);
    assert.ok(!has('domains.add.needsDns') && !has('err.DNS_SERVER_REQUIRED.action'));

    await act(async () => { release(); await settled(); await settled(); });
    assert.ok(!has('dns.checkingServer'), 'the checking line stayed');
    assert.ok(has('domains.add.dnsServed'));
    assert.ok(!has('domains.add.needsDns') && !has('err.DNS_SERVER_REQUIRED.action'));
    assert.equal(submit().props.disabled, false);
  } finally {
    await cleanup();
  }
});

test('Add domain: a purpose chosen while checking is kept; the default follows a known answer only until then', async () => {
  let release;
  serve({ '/api/v1/hosting/capabilities': () => new Promise((resolve) => { release = (body) => resolve(Response.json(body)); }) });
  try {
    await mount(AddDomainModal, { onClose() {}, onSuccess() {} });
    const radios = () => tree.root.findAllByProps({ name: 'purpose' });
    assert.deepEqual(radios().map((radio) => radio.props.checked), [true, false, false]);
    await act(async () => { radios()[2].props.onChange(); await settled(); });
    await act(async () => { release(caps()); await settled(); await settled(); });
    assert.deepEqual(radios().map((radio) => radio.props.checked), [false, false, true], 'the choice made while checking was replaced');
  } finally {
    await cleanup();
  }

  serve({ '/api/v1/hosting/capabilities': json(caps({ web_server: '' })) });
  try {
    await mount(AddDomainModal, { onClose() {}, onSuccess() {} });
    const radios = tree.root.findAllByProps({ name: 'purpose' });
    assert.deepEqual(radios.map((radio) => radio.props.checked), [false, false, true], 'no web server is known: only the DNS zone is possible');
    assert.equal(radios[0].props.disabled, true);
    assert.equal(radios[1].props.disabled, true, 'forwarding also needs a web server');
    assert.ok(has('domains.add.needsWebServer'));
  } finally {
    await cleanup();
  }
});

test('Add domain: nothing is submitted while DNS is not known, even through the form itself', async () => {
  for (const answer of [failures['still on its way'], failures['dropped connection']]) {
    serve({ '/api/v1/hosting/capabilities': answer });
    try {
      await mount(AddDomainModal, { onClose() {}, onSuccess() {} });
      const form = tree.root.findAll((node) => node.type === 'form')[0];
      await act(async () => { await form.props.onSubmit({ preventDefault() {} }); await settled(); });
      assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
    } finally {
      await cleanup();
    }
  }
});

test('the dialogue uses the answer the page already has: one request for both', async () => {
  serve();
  try {
    await mount(Domains);
    assert.equal(reads('/api/v1/hosting/capabilities'), 1);
    await press(buttons('domains.add')[0]);
    assert.ok(has('domains.add.title'), 'the dialogue did not open');
    assert.equal(reads('/api/v1/hosting/capabilities'), 1, 'the dialogue asked again for what the page has');
    assert.ok(!has('dns.checkingServer'), 'the dialogue showed a checking line for an answer the page has');
    assert.ok(has('domains.add.dnsServed'));
    assert.deepEqual(tree.root.findAll((node) => node.type === 'button' && node.props.type === 'submit').map((node) => node.props.disabled), [false]);
  } finally {
    await cleanup();
  }
});

// 25 December 2026: opened in the second the DNS program read a new zone, the
// page said it does not run and closed the form until it was loaded again.
test('Add domain: a DNS program that is not serving is asked about again by itself, and the form opens when it serves', async () => {
  for (const [name, first] of [
    ['not running', json(caps({ dns_server: '', dns_server_state: 'not_running', dns_server_engine: 'bind' }))],
    ['could not be read', failures['refused by the server']],
  ]) {
    let serving = false;
    serve({ '/api/v1/hosting/capabilities': (request) => (serving ? json(caps()) : first)(request) });
    mock.timers.enable({ apis: ['setInterval'] });
    try {
      await mount(AddDomainModal, { onClose() {}, onSuccess() {} });
      const submit = () => tree.root.findAll((node) => node.type === 'button' && node.props.type === 'submit')[0];
      assert.equal(submit().props.disabled, true, name);
      const tick = () => act(async () => { mock.timers.tick(10_000); await settled(); await settled(); });
      await tick();
      assert.equal(reads('/api/v1/hosting/capabilities'), 2, name);
      assert.equal(submit().props.disabled, true, `${name}: still so`);
      serving = true;
      await tick();
      assert.equal(submit().props.disabled, false, `${name}: nobody pressed anything`);
      await tick();
      assert.equal(reads('/api/v1/hosting/capabilities'), 3, `${name}: a program that serves is not asked about again`);
      assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
    } finally {
      mock.timers.reset();
      await cleanup();
    }
  }
});

test('two panels mounted together cause one request; a later visit reads again', async () => {
  serve();
  try {
    await act(async () => {
      tree = Renderer.create(React.createElement(React.Fragment, null,
        React.createElement(DomainDatabaseManager, domain),
        React.createElement(HostingTypePanel, domain),
        React.createElement(DomainPHPSettings, { ...domain, currentVersion: '8.3', onVersionChange() {} })));
      await settled();
      await settled();
    });
    assert.equal(reads('/api/v1/hosting/capabilities'), 1);
    await act(async () => tree.unmount());
    tree = undefined;
    await mount(HostingTypePanel, domain);
    assert.equal(reads('/api/v1/hosting/capabilities'), 2, 'an answer nobody was showing any more was reused');
  } finally {
    await cleanup();
  }
});

test('a team member is never asked for the server-wide inventory', async () => {
  for (const [Component, props] of [
    [Domains, {}],
    [DomainDatabaseManager, { ...domain, isAdditionalUser: true }],
    [DomainDNSManager, { ...domain, isAdditionalUser: true }],
    [DomainPHPSettings, { ...domain, currentVersion: '8.3', onVersionChange() {}, isAdditionalUser: true }],
  ]) {
    serve({ '/api/v1/domains': json([{ ...domainRow, access: { dns: 'manage' } }]) }, 'additional_user');
    try {
      await mount(Component, props);
      assert.equal(reads('/api/v1/hosting/capabilities'), 0, `${Component.name} read the capabilities for a team member`);
      for (const key of ['dns.checkingServer', 'php.checkingVersions', 'db.checkingEngines']) assert.ok(!has(key), `${Component.name} waits for a read it never makes`);
    } finally {
      await cleanup();
    }
  }
});

// --- A list that was known, then could not be read again -----------------------

test('Domains: after a failed refresh the earlier list stays, marked, and nothing that removes a domain is enabled', async () => {
  let fail = false;
  serve({ '/api/v1/domains': (request) => (fail ? failures['refused by the server']() : healthy['/api/v1/domains'](request)) });
  try {
    await mount(Domains);
    const remove = async () => { await openRowMenu('example.com'); return rowItem('delete'); };
    assert.ok(await remove());
    assert.equal(Boolean((await remove()).props['aria-disabled']), false);
    fail = true;
    globalThis.confirm = () => true;
    await press(await remove());
    assert.ok(has('example.com'), 'the earlier list was dropped');
    assert.ok(has('common.staleNotice'), 'the earlier list is not marked as the earlier list');
    assert.ok(!has('domains.empty'));
    assert.equal((await remove()).props['aria-disabled'], true, 'a domain can be removed from a list that is not current');
    assert.deepEqual(enabledDangerousControls(), []);
    assert.equal(buttons('common.retry').length, 1);
    fail = false;
    await press(buttons('common.retry')[0]);
    assert.ok(!has('common.staleNotice'));
    assert.equal(Boolean((await remove()).props['aria-disabled']), false);
  } finally {
    await cleanup();
  }
});

test('Domains: a pending row whose saved deletion could not be read says exactly that', async () => {
  const pendingRow = { ...domainRow, id: 9, domain_name: 'leaving.example', status: 'pending' };
  serve({ '/api/v1/domains': json([pendingRow]), '/api/v1/domains/9/deletion-status': failures['refused by the server'] });
  try {
    await mount(Domains);
    assert.ok(has('domains.pendingUnknown'));
    assert.ok(!has('domains.deletionWaiting'), 'an unread marker is announced as a waiting deletion');
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
  } finally {
    await cleanup();
  }
  serve({ '/api/v1/domains': json([pendingRow]), '/api/v1/domains/9/deletion-status': () => new Response(null, { status: 204 }) });
  try {
    await mount(Domains);
    assert.ok(!has('domains.pendingUnknown') && !has('domains.deletionWaiting'), 'the server said there is no marker');
  } finally {
    await cleanup();
  }
  serve({ '/api/v1/domains': json([pendingRow]), '/api/v1/domains/9/deletion-status': json({ status: 'deletion_pending', stage: 'dns_cleanup', reason: 'dns_peer_proof_timeout' }) });
  // While CelikPanel re-checks it by itself the page reads again on its own
  // (alpha.133): its 15 s timer, never a change.
  const rereads = [];
  Object.assign(globalThis.window, { setTimeout: (fn, ms) => { rereads.push(ms); return rereads.length; }, clearTimeout: () => {} });
  try {
    await mount(Domains);
    assert.ok(rereads.includes(15000), 'the page does not read again by itself');
    // alpha.133: a reason CelikPanel re-checks by itself is said as the guide:
    // why, nobody needs to act, how it continues, the one button of the page.
    assert.ok(has('domains.deletionWaiting') && has('domains.deletionGuide.proofTimeout.why') &&
      has('domains.deletionGuide.who.nobody') && has('domains.deletionGuide.then.soon') &&
      has('domains.checkDeletionStatus') && !has('domains.pendingUnknown'));
    assert.ok(!has('domains.retryDeletion'), 'a button that is not on the page is named');
  } finally {
    await cleanup();
  }
  // The check record this server cannot sort out: the administrator acts,
  // with the one next step; the commands sit under the closed Details.
  const unresolved = { status: 'deletion_pending', stage: 'dns_cleanup', reason: 'dns_peer_journal_unresolved', follow_up: 'person' };
  for (const role of ['admin', 'customer']) {
    serve({ '/api/v1/domains': json([pendingRow]), '/api/v1/domains/9/deletion-status': json(unresolved) }, role);
    try {
      await mount(Domains);
      assert.ok(has('domains.deletionGuide.journalUnresolved.why') && has(role === 'admin' ? 'domains.deletionGuide.then.person' : 'domains.deletionGuide.then.personOther'), role);
      assert.ok(!has('domains.deletionGuide.who.nobody'), `${role}: told that nobody needs to act`);
      if (role === 'admin') {
        assert.ok(has('domains.deletionGuide.who.youAdministrator') && has('domains.deletionGuide.journalUnresolved.next'));
        assert.ok(has('sudo journalctl -u celikpanel-agent | grep peer') && has('sudo ls -la /var/lib/celikpanel-agent-private'));
        const details = tree.root.findAll((node) => node.type === 'details');
        assert.equal(details.length, 1);
        assert.ok(!details[0].props.open, 'the details are open');
      } else {
        assert.ok(has('domains.deletionGuide.who.administrator') && has('domains.deletionGuide.journalUnresolved.nextOther'));
        assert.ok(!has('journalctl') && !has('/var/lib/celikpanel-agent-private'), 'a customer is shown a command');
      }
      assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
    } finally {
      await cleanup();
    }
  }
});

// alpha.133 round 5 (lab w9): a second open Domains tab kept a deletion that
// waited for a person after it was finished from another tab (still listed
// 20 minutes later): only deletions CelikPanel re-checks by itself were read
// again. Every waiting deletion is now read again by itself (15 s while
// CelikPanel re-checks, otherwise every minute); reads only, never a change.
test('Domains: a waiting deletion finished from another tab leaves this tab by itself, in every state', async () => {
  const pendingRow = { ...domainRow, id: 9, domain_name: 'leaving.example', status: 'pending' };
  for (const [state, body, wait] of [
    ['the backup does not answer', { reason: 'dns_peer_proof_timeout', detail: 'peer_exchange', follow_up: 'automatic' }, 15000],
    ['the backup refuses, stuck', { reason: 'dns_peer_inspection_unknown', follow_up: 'stuck' }, 60000],
    ['a person must act', { reason: 'dns_peer_journal_unresolved', follow_up: 'person' }, 60000],
    ['automatic checks ended', { reason: 'dns_peer_owner_edit_unknown', follow_up: 'stopped' }, 60000],
  ]) {
    let finished = false;
    serve({
      '/api/v1/domains': (request) => json(finished ? [] : [pendingRow])(request),
      '/api/v1/domains/9/deletion-status': (request) => (finished
        ? new Response(null, { status: 204 })
        : json({ status: 'deletion_pending', stage: 'dns_cleanup', ...body })(request)),
    });
    const timers = [];
    Object.assign(globalThis.window, { setTimeout: (fn, ms) => { timers.push({ fn, ms }); return timers.length; }, clearTimeout: () => {} });
    try {
      await mount(Domains);
      assert.ok(has('domains.deletionWaiting') && has('leaving.example'), `${state}: not shown as waiting`);
      const reread = timers.find((timer) => timer.ms === wait);
      assert.ok(reread, `${state}: no read again after ${wait} ms (timers ${timers.map((timer) => timer.ms)})`);
      // Another tab finished it.
      finished = true;
      await act(async () => { reread.fn(); await settled(); await settled(); await settled(); });
      assert.ok(!has('domains.deletionWaiting') && !has('leaving.example'), `${state}: the finished deletion is still listed`);
      assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, `${state}: reading again sent a change`);
    } finally {
      await cleanup();
    }
  }
});

// Review of round 5 (N2): a read of the list that fails does not end the
// re-reading; the next one comes at the same pace and the finished deletion
// still leaves by itself. Reads only.
test('Domains: a failed re-read of a waiting deletion keeps the list reading by itself', async () => {
  const pendingRow = { ...domainRow, id: 9, domain_name: 'leaving.example', status: 'pending' };
  let phase = 'pending';
  serve({
    '/api/v1/domains': (request) => (phase === 'fail'
      ? json({ error: 'server sentence', code: 'INTERNAL' }, 502)(request)
      : json(phase === 'done' ? [] : [pendingRow])(request)),
    '/api/v1/domains/9/deletion-status': (request) => (phase === 'done'
      ? new Response(null, { status: 204 })
      : json({ status: 'deletion_pending', stage: 'dns_cleanup', reason: 'dns_peer_journal_unresolved', follow_up: 'person' })(request)),
  });
  const timers = [];
  Object.assign(globalThis.window, { setTimeout: (fn, ms) => { timers.push({ fn, ms }); return timers.length; }, clearTimeout: () => {} });
  const fire = async () => {
    const timer = timers.filter((item) => item.ms === 60000).pop();
    assert.ok(timer, `no read again armed (timers ${timers.map((item) => item.ms)})`);
    timers.length = 0;
    await act(async () => { timer.fn(); await settled(); await settled(); await settled(); });
  };
  try {
    await mount(Domains);
    assert.ok(has('leaving.example') && has('domains.deletionWaiting'));
    phase = 'fail';
    await fire();
    phase = 'done';
    await fire();
    assert.ok(!has('leaving.example') && !has('domains.deletionWaiting'), 'the list stopped reading after one failed read');
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
  } finally {
    await cleanup();
  }
});

// alpha.133 round 5: every DNS proof reason on the waiting notice has why,
// who acts, the next step when a person has one and how it continues; a
// backup that does not answer needs nobody; one that refuses names who acts.
// A customer sees no command and no Details.
test('Domains: the backup that does not answer and the backup that refuses, as administrator and customer', async () => {
  const pendingRow = { ...domainRow, id: 9, domain_name: 'leaving.example', status: 'pending' };
  for (const role of ['admin', 'customer']) {
    for (const [body, guide, nobody] of [
      [{ reason: 'dns_peer_proof_timeout', detail: 'peer_exchange', follow_up: 'automatic', next_check_at: '2099-01-01T00:00:00Z' }, 'peerNoAnswer', true],
      [{ reason: 'dns_peer_inspection_unknown', detail: 'named_unavailable', follow_up: 'automatic', next_check_at: '2099-01-01T00:00:00Z' }, 'peerRefused', false],
    ]) {
      serve({ '/api/v1/domains': json([pendingRow]), '/api/v1/domains/9/deletion-status': json({ status: 'deletion_pending', stage: 'dns_cleanup', ...body }) }, role);
      const label = `${role} ${guide}`;
      try {
        await mount(Domains);
        assert.ok(has(`domains.deletionGuide.${guide}.why`), `${label}: why`);
        assert.equal(has('domains.deletionGuide.who.nobody'), nobody, `${label}: nobody-acts`);
        assert.ok(has(nobody ? 'domains.deletionGuide.then.answer.at' : 'domains.deletionGuide.then.fix.at'), `${label}: how it continues`);
        if (!nobody) {
          assert.ok(has(role === 'admin' ? `domains.deletionGuide.${guide}.next` : 'domains.deletionGuide.journalUnresolved.nextOther'), `${label}: next step`);
          assert.ok(has(role === 'admin' ? `domains.deletionGuide.${guide}.who` : 'domains.deletionGuide.who.administrator'), `${label}: who`);
        }
        assert.ok(has('domains.checkDeletionStatus') && !has('domains.retryDeletion'), `${label}: buttons`);
        const details = tree.root.findAll((node) => node.type === 'details');
        if (role === 'admin') {
          assert.equal(details.length, 1, `${label}: details`);
          assert.ok(!details[0].props.open && has('sudo journalctl -u celikpanel-agent | grep peer'), `${label}: closed details with the command`);
          assert.ok(has(`domains.deletionGuide.${guide}.details`), `${label}: the explanation under Details`);
        } else {
          assert.equal(details.length, 0, `${label}: a customer has Details`);
          assert.ok(!has('journalctl') && !has('domains.peerInspectorDetail.'), `${label}: a customer is shown technical text`);
        }
        assert.ok(!has('dns_peer_'), `${label}: a reason code on screen`);
        assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
      } finally {
        await cleanup();
      }
    }
  }
});

// --- Databases: a list that could not be read again -------------------------------

test('Databases: after a refused delete the list that could not be read again keeps its rows and withdraws every change', async () => {
  let fail = false;
  serve({ '/api/v1/databases/visible': (request) => (fail ? failures['dropped connection']() : healthy['/api/v1/databases/visible'](request)) }, 'admin', {
    '/api/v1/databases/5': () => { fail = true; return Response.json({ error: 'busy', code: 'INTERNAL' }, { status: 409 }); },
  });
  try {
    await mount(DatabasesPage);
    assert.ok(has('shop') && has('customer1'));
    assert.equal(buttons('databases.addDatabase').length, 1);
    await openRowMenu('shop');
    assert.equal(Boolean(rowItem('delete').props['aria-disabled']), false);
    await press(rowItem('delete'));
    await act(async () => { await settled(); await settled(); });
    assert.equal(calls.filter((call) => call.method === 'DELETE' && call.url === '/api/v1/databases/5').length, 1);
    assert.ok(has('databases.deleteDbFailed'), 'the refusal is not on the page');
    assert.ok(has('shop') && has('common.staleNotice'), 'the rows are gone, or not marked as the earlier answer');
    await openRowMenu('shop');
    assert.equal(rowItem('delete').props['aria-disabled'], true, 'delete is offered on an answer that could not be read again');
    assert.equal(rowItem('password').props['aria-disabled'], true);
    assert.equal(buttons('databases.addDatabase').length, 0);
  } finally {
    await cleanup();
  }
});

// --- Domain databases: no default engine ----------------------------------------

test('Domain databases: nothing is created on an engine the server did not name', async () => {
  for (const answer of [failures['still on its way'], failures['refused by the server'], json(caps({ database_servers: [] }))]) {
    serve({ '/api/v1/hosting/capabilities': answer });
    try {
      await mount(DomainDatabaseManager, domain);
      assert.equal(tree.root.findAll((node) => node.type === 'form').length, 0, 'the create form is shown without a known engine');
      for (const node of buttons('ddb.create')) assert.equal(node.props.disabled, true);
      assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
    } finally {
      await cleanup();
    }
  }
  serve();
  try {
    await mount(DomainDatabaseManager, domain);
    await press(buttons('ddb.create')[0]);
    assert.deepEqual(tree.root.findAll((node) => node.type === 'option').map((node) => node.props.value), ['mysql']);
  } finally {
    await cleanup();
  }
});

// --- Domain databases: the name the server will make (alpha.134 fix round) ---

test('Domain databases: the full name comes from the server, and a name it would refuse is stopped in the field', async () => {
  const list = (extra) => json({ databases: [], available_types: ['mysql'], ...extra });
  const type = async (value) => {
    const input = tree.root.findAll((node) => node.type === 'input' && node.props.placeholder === 'myapp')[0];
    await act(async () => { input.props.onChange({ target: { value } }); await settled(); });
  };
  const field = () => tree.root.findAll((node) => node.type === 'input' && node.props.placeholder === 'myapp')[0];
  const problem = () => tree.root.findAll((node) => node.props && node.props['data-name-problem'] === true);
  // Without the server's prefix no name is guessed (alpha.133 showed k-1_dr_test_... for k_1_dr_test_...).
  serve({ '/api/v1/domains/1/databases': list({}) });
  try {
    await mount(DomainDatabaseManager, domain);
    await press(buttons('ddb.create')[0]);
    await type('myapp');
    assert.equal(has('ddb.prefix'), false, 'a full name was shown that the server did not give');
  } finally {
    await cleanup();
  }
  serve({ '/api/v1/domains/1/databases': list({ name_prefix: 'k_1_dr_test_' }) });
  try {
    await mount(DomainDatabaseManager, domain);
    await press(buttons('ddb.create')[0]);
    await type('myapp');
    assert.ok(has('ddb.prefix'));
    assert.equal(problem().length, 0);
    assert.equal(field().props['aria-invalid'], undefined);
    // The lab's name: on MariaDB its exact form is 22 over (fewer underscores help).
    await type('a_b_c_d_e_f_g_h_i_j_k_l_m_n_o_p_q_r_s_t_u_v_w_x');
    assert.ok(has('ddb.tooLongUnderscores'), 'a name the server refuses is not stopped in the field');
    assert.equal(field().props['aria-invalid'], true);
    assert.equal(has('ddb.prefix'), false, '"its full name will be" was said of a name the server will not make');
    // Only the user would be too long (64): the plain words.
    await type('a'.repeat(47));
    assert.ok(has('ddb.tooLong') && !has('ddb.tooLongUnderscores'));
    await type('my-app');
    assert.ok(has('ddb.nameCharacters'));
    await type('my_app');
    assert.equal(problem().length, 0);
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'typing sent a request');
  } finally {
    await cleanup();
  }
});

// --- Domain databases: the delete question and an unknown result (alpha.133 round 5)

test('Domain databases: the delete question names the users that go and those that stay, and an unknown result reads the list again', async () => {
  const list = json({ databases: [{ id: 3, name: 'example_com_app', type: 'mysql', user: 'app', created_at: '2026-01-01T00:00:00Z',
    users: [{ id: 7, username: 'example_com_app_user', access: 'owner' }, { id: 8, username: 'shared_reader', access: 'read', stays: 'shared' }] }], available_types: ['mysql'] });
  serve({ '/api/v1/domains/1/databases': list }, 'admin', {
    '/api/v1/domains/1/databases/3': () => Response.json({ error: 'No answer came back', code: 'DATABASE_DELETE_UNCONFIRMED', vars: { name: 'example_com_app' } }, { status: 502 }),
  });
  const asked = [];
  globalThis.confirm = (message, request) => { asked.push(request); return true; };
  try {
    await mount(DomainDatabaseManager, domain);
    const before = reads('/api/v1/domains/1/databases');
    await press(buttons('databases.deleteDatabase')[0]);
    assert.equal(asked.length, 1);
    // (This harness's words are the bare keys.)
    assert.deepEqual(asked[0].lost, ['databases.delete.lostUsers']);
    assert.deepEqual(asked[0].kept, ['databases.delete.keptShared']);
    assert.equal(calls.filter((call) => call.method === 'DELETE').length, 1);
    assert.ok(reads('/api/v1/domains/1/databases') > before, 'an unknown result did not read the list again');
  } finally {
    await cleanup();
  }
});

// --- Domain connection: "unknown" is not "does not point here" -------------------

test('Domain connection: an answer of status unknown with null lists is drawn, and reads as not checked', async () => {
  serve({ '/api/v1/domains/1/connection': json(connection({
    status: 'unknown', ssl_ready: false, nameservers_usable: false,
    nameservers: null, live_nameservers: null, live_ips: null, resolver_observations: null, nameserver_facts: null,
  })) });
  try {
    await mount(DomainConnection, domain);
    assert.ok(has('conn.status.unknown') && has('conn.unknownHelp') && has('conn.notChecked') && has('conn.sslUnknown'));
    for (const key of ['conn.intro', 'conn.sslBlocked', 'conn.none', 'conn.nsBroken.title', 'conn.routeA.title', 'conn.status.unresolved']) {
      assert.ok(!has(key), `${key} is drawn for a domain whose public DNS could not be checked`);
    }
    assert.ok(has('conn.routeAUnknown') && has('conn.routeB.title'));
    assert.doesNotMatch(text(), /text-warning"|text-danger/);
  } finally {
    await cleanup();
  }
});

test('Domain connection: null lists never crash the card, whatever the status', async () => {
  for (const status of ['delegated', 'delegated_mismatch', 'a_record', 'elsewhere', 'unresolved', 'unknown']) {
    serve({ '/api/v1/domains/1/connection': json(connection({
      status, nameservers: null, live_nameservers: null, live_ips: null, glue_needed: true, propagation_pending: true,
      resolver_observations: [{ resolver: 'one', nameservers: null, ips: null, status, ssl_ready: false }],
      nameserver_facts: [{ host: 'ns1', ips: null, points_here: false }],
    })) });
    try {
      await mount(DomainConnection, domain);
      assert.ok(has('conn.title'), status);
    } finally {
      await cleanup();
    }
  }
  serve({ '/api/v1/domains/1/connection': json(connection({ status: 'somewhere_new' })) });
  try {
    await mount(DomainConnection, domain);
    assert.ok(has('conn.readFailed'), 'a status this card has no words for is guessed at');
  } finally {
    await cleanup();
  }
});

test('Domain connection: "Check again" keeps the card and reads once; a failed re-check keeps the earlier answer, marked', async () => {
  let fail = false;
  serve({ '/api/v1/domains/1/connection': (request) => (fail ? failures['dropped connection']() : healthy['/api/v1/domains/1/connection'](request)) });
  try {
    await mount(DomainConnection, domain);
    assert.ok(has('conn.okDelegated'));
    fail = true;
    await press(buttons('conn.recheck')[0]);
    assert.equal(reads('/api/v1/domains/1/connection'), 2);
    assert.ok(has('conn.okDelegated') && has('common.staleNotice'));
  } finally {
    await cleanup();
  }
});

// --- The second batch (9 Oct 2026): what each screen does around its own change ---

test('Settings: a certificate request from another tab is followed here, and this page is never moved for it', async () => {
  const requestID = 'c'.repeat(32);
  serve({
    '/api/v1/service/operation': json({ operation: { id: 'd'.repeat(32), request_id: requestID, kind: 'panel_certificate_issue', service_id: 'panel.example.com', status: 'succeeded' } }),
  });
  // The marker another tab left in storage.
  globalThis.localStorage.setItem('celikpanel.panel-certificate-operation.v1', JSON.stringify({ version: 1, request_id: requestID, domain: 'panel.example.com', created_at: Date.now() }));
  try {
    await mount(Settings);
    await act(async () => { await settled(); await settled(); });
    assert.ok(has('panelCert.reopen.title'), 'the issued certificate is not announced');
    assert.ok(has('panelCert.reopen.stayed') && has('panelCert.openSecure'), 'the secure address is not offered as a link');
    assert.ok(!has('panelCert.reopen.body') && buttons('panelCert.reopen.stay').length === 0, 'a countdown runs in a tab that did not ask');
    assert.deepEqual(globalThis.currentTest.navigatedTo, [], 'the page was moved');
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
  } finally {
    await cleanup();
  }
});

test('Settings: the page that asked says where it will reopen and why, and "Stay here" keeps it', async () => {
  let requestID = '';
  serve({
    '/api/v1/panel/certificate': json({ https_enabled: true, self_signed: true }),
    // The poll names the exact request; the answer is about that request.
    '/api/v1/service/operation': ({ url }) => Response.json({ operation: { id: 'd'.repeat(32), request_id: new URL(url, 'http://panel.test').searchParams.get('request_id'), kind: 'panel_certificate_issue', service_id: 'panel.example.com', status: 'succeeded' } }),
  }, 'admin', {
    '/api/v1/panel/certificate': (options) => {
      requestID = JSON.parse(options.body).request_id;
      return Response.json({ operation: { id: 'd'.repeat(32), request_id: requestID, kind: 'panel_certificate_issue', service_id: 'panel.example.com', status: 'queued' } });
    },
  });
  globalThis.currentTest.section = 'panel';
  try {
    await mount(Settings);
    await press(buttons('panelCert.issue')[0]);
    await act(async () => { await settled(); await settled(); });
    assert.equal(calls.filter((call) => call.method === 'POST').length, 1);
    assert.ok(has('panelCert.reopen.body'), 'the reason and the address are not said before the page moves');
    assert.equal(buttons('panelCert.reopen.stay').length, 1, '"Stay here" is not offered');
    await press(buttons('panelCert.reopen.stay')[0]);
    assert.ok(has('panelCert.reopen.stayed') && !has('panelCert.reopen.body'));
    assert.deepEqual(globalThis.currentTest.navigatedTo, [], 'the page was moved after "Stay here"');
  } finally {
    await cleanup();
  }
});

test('Settings: a certificate request whose poll gets no answer is never called failed, and no second request is offered', async () => {
  const requestID = 'c'.repeat(32);
  serve({ '/api/v1/service/operation': failures['dropped connection'] });
  globalThis.localStorage.setItem('celikpanel.panel-certificate-operation.v1', JSON.stringify({ version: 1, request_id: requestID, domain: 'panel.example.com', created_at: Date.now() }));
  try {
    await mount(Settings);
    await act(async () => { await settled(); await settled(); });
    assert.ok(!has('panelCert.failed') && !has('panelCert.failedPlain') && !has('panelCert.failedTechnical'));
    assert.deepEqual(globalThis.currentTest.toasts.filter(([kind]) => kind === 'error'), []);
    assert.ok(buttons('panelCert.issu').every((node) => node.props.disabled), 'a second request is offered while the first is not known');
    assert.ok(globalThis.localStorage.getItem('celikpanel.panel-certificate-operation.v1'), 'the exact request was forgotten');
  } finally {
    await cleanup();
  }
});

test('Accounts: the plans tab has its own three states', async () => {
  for (const [failure, answer] of Object.entries(failures)) {
    serve({ '/api/v1/plans': answer });
    try {
      await mount(UsersPage);
      await press(buttons('users.tab.plans')[0]);
      assert.ok(!has('plans.empty'), `"no plans" is drawn (${failure})`);
      assert.ok(buttons('plans.add').every((node) => node.props.disabled), `a plan can be added (${failure})`);
      assert.ok(has(failure === 'still on its way' ? 'plans.checking' : 'plans.unknown'));
    } finally {
      await cleanup();
    }
  }
  serve({ '/api/v1/plans': json({ plans: [] }) });
  try {
    await mount(UsersPage);
    await press(buttons('users.tab.plans')[0]);
    assert.ok(has('plans.empty'));
  } finally {
    await cleanup();
  }
});

test('Accounts: a change whose answer is lost is not repeated; the list is read again', async () => {
  serve({}, 'admin', { '/api/v1/users/7': () => Promise.reject(new TypeError('fetch failed')) });
  try {
    await mount(UsersPage);
    const before = reads('/api/v1/users');
    await press(buttons('users.delete')[0]);
    assert.equal(calls.filter((call) => call.method === 'DELETE').length, 1, 'the change was sent again');
    assert.equal(reads('/api/v1/users'), before + 1, 'the list was not read again');
    assert.ok(globalThis.currentTest.toasts.some(([, text]) => text === 'common.resultUnknown'));
  } finally {
    await cleanup();
  }
});

test('Files: the rows of the folder just left are never shown under the new path', async () => {
  let release;
  serve({
    '/api/v1/domains/1/files': ({ url }) => (url.includes(encodeURIComponent('/logs'))
      ? new Promise((resolve) => { release = () => resolve(Response.json({ files: [] })); })
      : Response.json({ files: [{ name: 'logs', path: '/logs', is_dir: true, size: 0, permissions: 'drwxr-xr-x', mod_time: '2026-10-01T00:00:00Z' }, { name: 'index.php', path: '/index.php', is_dir: false, size: 12, permissions: '-rw-r--r--', mod_time: '2026-10-01T00:00:00Z' }] })),
  });
  try {
    await mount(DomainFileManager, domain);
    assert.ok(has('index.php'));
    await press(tree.root.findAll((node) => node.type === 'button' && [].concat(node.props.children ?? []).some((child) => child?.props?.children === 'logs'))[0]);
    assert.ok(!has('index.php'), 'the rows of / are drawn under /logs');
    assert.ok(has('files.checking') && !has('files.empty'));
    assert.ok(buttons('files.newFolder').every((node) => node.props.disabled));
    await act(async () => { release(); await settled(); await settled(); });
    assert.ok(has('files.empty'), 'an answered empty folder is not said to be empty');
  } finally {
    await cleanup();
  }
});

test('Domain certificate: after a successful request the screen shows the new answer; if that could not be read, the earlier one is marked and nothing is offered', async () => {
  const none = { domain_id: 1, domain_name: 'example.com', has_certificate: false, settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } };
  for (const reread of ['answers', 'fails']) {
    let issued = false;
    serve({
      '/api/v1/domains/1/ssl': () => {
        if (!issued) return Response.json(none);
        return reread === 'answers' ? healthy['/api/v1/domains/1/ssl']() : failures['refused by the server']();
      },
    }, 'admin', { '/api/v1/domains/1/ssl/letsencrypt': () => { issued = true; return Response.json({ success: true }); } });
    try {
      await mount(DomainSSLSettings, { ...domain, mailAvailable: true });
      assert.ok(has('ssl.noCert'));
      await act(async () => { tree.root.findAllByProps({ type: 'email' })[0].props.onChange({ target: { value: 'owner@example.com' } }); await settled(); });
      await press(buttons('ssl.issue').find((node) => !node.props.disabled));
      assert.equal(calls.filter((call) => call.method === 'POST').length, 1);
      if (reread === 'answers') {
        assert.ok(!has('ssl.noCert'), '"No certificate" is still drawn after the certificate was issued');
        assert.ok(has('ssl.status.valid'));
      } else {
        assert.ok(has('common.staleNotice'), 'the earlier answer is not marked as the earlier answer');
        assert.deepEqual(enabledDangerousControls(), []);
        assert.ok(buttons('ssl.issue').every((node) => node.props.disabled), 'the request is offered again on an answer that is not the latest');
      }
    } finally {
      await cleanup();
    }
  }
});

test('Import: an apply whose answer is lost says the result is unknown, starts nothing again and offers a check that only reads', async () => {
  const preview = { username: 'old', main_domain: 'old.example', domains: ['old.example'], public_html: true, site_bytes: 10, mail_accounts: [], forwarders: [], dns_zones: {}, databases: [] };
  for (const [listed, expected] of [[[{ id: 9, domain_name: 'old.example' }], 'import.unknown.present'], [[], 'import.unknown.absent']]) {
    // The identity each apply request carried (D-029). The third arrival is
    // answered: the server found the first one's result under that identity.
    const identities = [];
    serve({ '/api/v1/domains': json(listed), '/api/v1/subscriptions': json({ subscriptions: [{ id: 3, name: 'Main', owner: 'admin' }] }) }, 'admin', {
      '/api/v1/import/cpanel/inspect': () => Response.json(preview),
      '/api/v1/import/cpanel/apply': (options) => {
        identities.push(new Headers(options.headers).get('X-CelikPanel-Request-Id'));
        return identities.length < 2 ? Promise.reject(new TypeError('fetch failed')) : Response.json({ steps: [{ step: 'domain', ok: true, detail: 'created' }] });
      },
    });
    try {
      await mount(ImportPage);
      await act(async () => { tree.root.findAllByProps({ placeholder: '/var/lib/celikpanel-imports/cpmove-user.tar.gz' })[0].props.onChange({ target: { value: '/var/lib/celikpanel-imports/a.tar.gz' } }); await settled(); });
      await press(buttons('import.inspect')[0]);
      await act(async () => { tree.root.findAll((node) => node.type === 'select')[1].props.onChange({ target: { value: '3' } }); await settled(); });
      await press(buttons('import.run')[0]);
      const applies = () => calls.filter((call) => call.url === '/api/v1/import/cpanel/apply').length;
      assert.equal(applies(), 1);
      assert.ok(has('import.unknown.title') && has('import.unknown.body'), 'a lost answer shows nothing');
      assert.equal(buttons('import.run').length, 0, '"Start import" came back by itself');
      assert.ok(tree.root.findAll((node) => node.type === 'select').every((node) => node.props.disabled), 'the choices that made the request can be changed');
      const before = calls.length;
      await press(buttons('import.unknown.check')[0]);
      assert.deepEqual(calls.slice(before).map((call) => [call.method, call.url.split('?')[0]]), [['GET', '/api/v1/domains']], 'the check did more than read the domain list');
      assert.ok(has(expected));
      assert.equal(applies(), 1, 'the import was sent again');
      assert.equal(buttons('import.runAgain').filter((node) => !node.props.disabled).length, expected === 'import.unknown.absent' ? 1 : 0);
      assert.match(identities[0], /^[0-9a-f]{32}$/, 'the apply request carried no identity');
      if (expected === 'import.unknown.absent') {
        // Starting again after the check is the same request under the same
        // identity, so the server answers it from the first run and cannot
        // import twice. Its answer is the result that is shown.
        await press(buttons('import.runAgain')[0]);
        const sent = calls.filter((call) => call.url === '/api/v1/import/cpanel/apply');
        assert.equal(sent.length, 2);
        assert.equal(identities[1], identities[0], 'the start after a lost answer was sent as a new request');
        assert.equal(sent[1].body, sent[0].body, 'the start after a lost answer sent a different request under the same identity');
        assert.ok(has('import.resultTitle'), 'the answer to the same request was not shown as the result');
        assert.ok(!has('import.unknown.title'));
      }
    } finally {
      await cleanup();
    }
  }
});

// alpha.114 lab run 2 (S-new-1, Dashboard): the main domain's website lives on
// the first server, so the card is never drawn on a server that joined it, nor
// while the link state is unread; a first or standalone server still gets it.
test('Dashboard "no website yet" card: not on a joined server, not while unread, yes on a first or standalone server', async () => {
  const cardCount = () => tree.root.findAll((node) => node.props && node.props['data-dashboard-no-website'] !== undefined && typeof node.type === 'string').length;
  for (const [answer, drawn] of [
    [json({ role: 'second', peer_setup: 'reporting' }), 0],
    [json({ role: 'first' }), 1],
    [json({ role: 'none' }), 1],
    ...Object.values(failures).map((answer) => [answer, 0]),
  ]) {
    serve({ '/api/v1/setup/peer': answer });
    try {
      await mount(NoWebsiteCards, { zones: ['celikhost.com'] });
      assert.equal(cardCount(), drawn);
    } finally {
      await cleanup();
    }
  }
  serve({ '/api/v1/setup/peer': json({ role: 'second' }) });
  try {
    await mount(NoWebsiteCards, { zones: [] });
    assert.equal(tree.toJSON(), null);
    assert.equal(calls.filter((call) => call.url.includes('/setup/peer')).length, 0, 'the link state is read for nothing');
  } finally {
    await cleanup();
  }
});

test('Dashboard license notice: it speaks only about an answer, and "could not be verified" is not "a license is required"', async () => {
  for (const answer of Object.values(failures)) {
    serve({ '/api/v1/panel/license': answer });
    try {
      await mount(LicenseNotice);
      assert.equal(tree.toJSON(), null, 'something is drawn about a license that is not known');
    } finally {
      await cleanup();
    }
  }
  for (const [state, drawn, absent] of [
    ['verification_unavailable', 'license.noticeUnverified', 'license.restricted'],
    ['status_unavailable', 'license.noticeUnverified', 'license.restricted'],
    ['missing', 'license.restricted', 'license.noticeUnverified'],
    ['expired', 'license.restricted', 'license.noticeUnverified'],
  ]) {
    serve({ '/api/v1/panel/license': json({ state, can_provision: false }) });
    try {
      await mount(LicenseNotice);
      assert.ok(has(drawn) && !has(absent), `${state} is drawn as ${absent}`);
    } finally {
      await cleanup();
    }
  }
  serve();
  try {
    await mount(LicenseNotice);
    assert.equal(tree.toJSON(), null);
  } finally {
    await cleanup();
  }
});

test('Dashboard license notice (D-039): an unreachable license service inside the offline window is calm, its last 48 hours say who acts, a lapse names its cause', async () => {
  const day = 86400;
  for (const [answer, drawn, role] of [
    [{ state: 'active', can_provision: true }, null],
    [{ state: 'active', can_provision: true, offline_for_seconds: 6 * day, verified_seconds_ago: day }, null],
    [{ state: 'active', can_provision: true, check: 'unreachable', offline_for_seconds: 5 * day, verified_seconds_ago: 2 * day }, ['license.offline.title', 'license.noticeOffline'], 'status'],
    [{ state: 'active', can_provision: true, check: 'unreachable', offline_for_seconds: day, verified_seconds_ago: 6 * day }, ['license.offline.soonTitle', 'license.noticeOfflineSoon'], 'alert'],
    [{ state: 'active', can_provision: true, check: 'clock_behind', offline_for_seconds: 5 * day }, ['license.clock.title', 'license.clock.help'], 'alert'],
    [{ state: 'active', can_provision: true, check: 'something-new', offline_for_seconds: 5 * day }, null],
    [{ state: 'verification_unavailable', can_provision: false, reason: 'offline_ended' }, ['license.offlineEnded.title', 'license.offlineEnded.help']],
    [{ state: 'verification_unavailable', can_provision: false, reason: 'clock_behind' }, ['license.clockBehind.title', 'license.clockBehind.help']],
  ]) {
    serve({ '/api/v1/panel/license': json(answer) });
    try {
      await mount(LicenseNotice);
      if (!drawn) {
        assert.equal(tree.toJSON(), null, `${JSON.stringify(answer)} drew a notice`);
        continue;
      }
      for (const key of drawn) assert.ok(has(key), `${JSON.stringify(answer)} lacks ${key}`);
      assert.ok(!has('license.restricted') && !has('license.noticeUnverified'), 'a known check cause fell back to the generic copy');
      if (role) assert.equal(tree.root.findByProps({ 'aria-label': 'license.title' }).props.role, role);
    } finally {
      await cleanup();
    }
  }
});

test('Dashboard license notice (D-047, 15 Dec 2026): an operator licence speaks only in its last 30 days, and never about the licence service', async () => {
  const day = 86400;
  for (const [answer, drawn] of [
    [{ state: 'active', can_provision: true, kind: 'operator', offline_for_seconds: 100 * day }, null],
    // Never checked online: an operator answer never reads as "the service could not be reached".
    [{ state: 'active', can_provision: true, kind: 'operator', check: 'unreachable', offline_for_seconds: 31 * day }, null],
    [{ state: 'active', can_provision: true, kind: 'operator', offline_for_seconds: 30 * day }, ['license.operator.soonTitle', 'license.operator.soonHelp']],
    [{ state: 'active', can_provision: true, kind: 'operator', check: 'unreachable', offline_for_seconds: day }, ['license.operator.soonTitle', 'license.operator.soonHelp']],
    // The same window without the operator kind says nothing.
    [{ state: 'active', can_provision: true, offline_for_seconds: 30 * day }, null],
  ]) {
    serve({ '/api/v1/panel/license': json(answer) });
    try {
      await mount(LicenseNotice);
      if (!drawn) {
        assert.equal(tree.toJSON(), null, `${JSON.stringify(answer)} drew a notice`);
        continue;
      }
      for (const key of drawn) assert.ok(has(key), `${JSON.stringify(answer)} lacks ${key}`);
      assert.ok(!has('license.offline.') && !has('license.noticeOffline'), 'an operator licence was described as a service check');
      assert.equal(tree.root.findByProps({ 'aria-label': 'license.title' }).props.role, 'alert');
    } finally {
      await cleanup();
    }
  }
});

test('Monitoring: a poll that fails keeps the charts, marked, instead of "no samples yet"', async (t) => {
  t.mock.timers.enable({ apis: ['setInterval'] });
  let polls = 0;
  serve({ '/api/v1/metrics/history': () => (polls++ === 0 ? healthy['/api/v1/metrics/history']() : failures['dropped connection']()) });
  try {
    await mount(MonitoringPage);
    assert.ok(has('monitoring.cpu') && !has('monitoring.empty'));
    await act(async () => { t.mock.timers.tick(60_000); await settled(); await settled(); });
    assert.equal(reads('/api/v1/metrics/history'), 2, 'the page did not read again after a minute');
    assert.ok(has('monitoring.cpu'), 'a failed poll wiped the charts');
    assert.ok(has('common.staleNotice') && !has('monitoring.empty'));
  } finally {
    await cleanup();
    t.mock.timers.reset();
  }
});

test('A domain page: neither a failed lookup nor an unknown name sends the person back to the list', async () => {
  for (const answer of [failures['refused by the server'], json([])]) {
    const back = [];
    serve({ '/api/v1/domains': answer });
    try {
      await mount(DomainDetailByName, { domainName: 'example.com', onBack: () => back.push(1) });
      assert.deepEqual([back, globalThis.currentTest.navigated], [[], []], 'the page left its address');
      assert.ok(buttons('nav.domains').length >= 1, 'the way back is not offered as a choice');
    } finally {
      await cleanup();
    }
  }
});

// The certificate line of the strip under a domain's name (10 Oct 2026). It
// waited for the overview card or the SSL/TLS tab to report, so after a read
// that failed, and on every tab that mounts neither, it said "checking status"
// without end. It reads the certificate itself now, at their address.
test('A domain page: the certificate line under the title is being checked, could not be checked (with the read again), or what the server said', async () => {
  const fact = (state) => tree.root.findAll((node) => node.props['data-ssl-fact'] === state);
  const noCertificate = json({ domain_id: 1, domain_name: 'example.com', has_certificate: false, settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } });
  // On the overview, and in Domain & DNS (opened by an older ?tab=dns link),
  // where nothing else on the page reads it.
  for (const search of [undefined, 'tab=dns']) {
    const open = async (overrides) => {
      serve(overrides);
          if (search) globalThis.currentTest.search = search;
      await mount(DomainDetailByName, { domainName: 'example.com', onBack() {} });
    };
    const where = search ?? 'overview';

    await open({ '/api/v1/domains/1/ssl': failures['still on its way'] });
    try {
      assert.equal(fact('checking').length, 1, `${where}: the line does not say it is checking`);
      assert.equal(fact('unknown').length, 0);
      for (const key of ['domain.info.on', 'domain.info.off', 'domain.info.sslIssue', 'domain.info.sslUnknown']) assert.ok(!has(key), `${where}: ${key} before the answer`);
    } finally { await cleanup(); }

    for (const failure of ['dropped connection', 'refused by the server', 'an answer that is not the contract']) {
      let fail = true;
      await open({ '/api/v1/domains/1/ssl': (request) => (fail ? failures[failure]() : healthy['/api/v1/domains/1/ssl'](request)) });
      try {
        assert.equal(fact('checking').length, 0, `${where}, ${failure}: the line still says it is checking after the read failed`);
        assert.equal(fact('unknown').length, 1, `${where}, ${failure}`);
        assert.ok(has('domain.info.sslUnknown'));
        for (const key of ['domain.info.on', 'domain.info.off', 'domain.info.sslIssue']) assert.ok(!has(key), `${where}, ${failure}: ${key} for a certificate that was not read`);
        assert.equal(reads('/api/v1/domains/1/ssl'), 1, `${where}: the certificate was asked for more than once`);
        // The read again is beside the words, and it only reads.
        fail = false;
        await press(fact('unknown')[0].findByType('button'));
        assert.equal(reads('/api/v1/domains/1/ssl'), 2);
        assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'Retry changed something');
        assert.equal(fact('unknown').length + fact('checking').length, 0);
        assert.ok(has('domain.info.on'));
      } finally { await cleanup(); }
    }

    await open({ '/api/v1/domains/1/ssl': noCertificate });
    try {
      assert.ok(has('domain.info.off') && !has('domain.info.sslUnknown'), `${where}: a domain the server says has no certificate is not "off"`);
      assert.equal(fact('unknown').length + fact('checking').length, 0);
    } finally { await cleanup(); }
  }
});

// What the strip's read does to the SSL/TLS tab (10 Oct 2026, found in the
// browser run). The strip is on screen on every tab, so the certificate's
// answer is never dropped while the domain's page is open and the tab no
// longer starts from nothing. Opened while the page's first read is on its
// way, it shares that read. Opened later, it shows the answer the page has as
// the earlier answer, says it is reading again, keeps its controls off, and
// sends one more read.
test('A domain page: the certificate part of Security shares the page’s first read, and over an answer the page already has it reads once more with its controls off', async () => {
  const noCertificate = { domain_id: 1, domain_name: 'example.com', has_certificate: false, settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } };
  const openTab = async () => {
    await press(buttons('domain.section.security')[0]);
  };
  const issue = () => buttons('ssl.issue').filter((node) => !node.props.disabled);
  const typeEmail = async () => {
    const field = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'email')[0];
    assert.ok(field, 'the issue form has no address field');
    await act(async () => { field.props.onChange({ target: { value: 'owner@example.com' } }); await settled(); });
  };

  // The tab is opened before the page's read of the certificate has answered.
  let release = [];
  serve({ '/api/v1/domains/1/ssl': () => new Promise((resolve) => { release.push(() => resolve(Response.json(noCertificate))); }) });
  try {
    await mount(DomainDetailByName, { domainName: 'example.com', onBack() {} });
    await openTab();
    assert.ok(has('ssl.checking') && !has('ssl.noCert') && !has('ssl.rereading'), 'the tab does not show its first-read line while the shared read is on its way');
    assert.equal(reads('/api/v1/domains/1/ssl'), 1, 'the tab asked again for a read that is already on its way');
    await act(async () => { release.forEach((answer) => answer()); await settled(); await settled(); });
    assert.ok(has('ssl.noCert') && !has('ssl.checking'));
    assert.equal(reads('/api/v1/domains/1/ssl'), 1);
  } finally { await cleanup(); }

  // The tab is opened after the page has the answer: the read behind it is held open.
  release = [];
  let asked = 0;
  serve({ '/api/v1/domains/1/ssl': () => {
    asked += 1;
    if (asked === 1) return Response.json(noCertificate);
    return new Promise((resolve) => { release.push(() => resolve(Response.json(noCertificate))); });
  } });
  try {
    await mount(DomainDetailByName, { domainName: 'example.com', onBack() {} });
    assert.equal(reads('/api/v1/domains/1/ssl'), 1);
    await openTab();
    assert.ok(has('ssl.noCert'), 'the answer the page already has is not shown');
    assert.ok(has('ssl.rereading') && !has('ssl.checking'), 'the tab does not say that it is reading the earlier answer again');
    assert.equal(reads('/api/v1/domains/1/ssl'), 2, 'the tab did not read again, or read more than once');
    // With the address typed, the only thing that still holds the button is
    // the read behind the screen.
    await typeEmail();
    assert.equal(issue().length, 0, 'a certificate can be requested while the earlier answer is being read again');
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0);
    await act(async () => { release.forEach((answer) => answer()); await settled(); await settled(); });
    assert.ok(!has('ssl.rereading'), 'the re-read line stays after the answer');
    assert.equal(issue().length, 1, 'the request stays off after the read has answered');
    assert.equal(reads('/api/v1/domains/1/ssl'), 2);
  } finally { await cleanup(); }
});

// --- A component's page (ServiceShell) ---------------------------------------------
const record = (overrides = {}) => ({ id: 'redis', name: 'Redis', is_installed: true, status: 'active (running)', unit: 'redis-server', ...overrides });
const shell = { serviceId: 'redis', name: 'Redis', icon: () => null, onBack() {}, children: 'component-panels' };

// 25 December 2026: the lookup, the page under it and the sidebar's count asked
// for the whole list one after the other, and on a slow server each answer
// waited 5 to 11 seconds for the DNS program.
test('A component page opened by its address asks once, with the sidebar count, and never for the whole list', async () => {
  let answerRecords;
  serve({ '/api/v1/managed-services': () => new Promise((resolve) => { answerRecords = () => resolve(Response.json({ scanned_at: '2026-12-24T21:00:00Z', services: [record({ versions: [] })] })); }) });
  try {
    const count = fetchJoined(COMPONENT_RECORDS_URL);
    await mount(ServiceRecordLookup, { serviceId: 'redis', onBack() {}, children: () => React.createElement(ServiceShell, shell) });
    const asked = () => calls.filter((call) => call.url.startsWith('/api/v1/managed-services')).map((call) => `${call.method} ${call.url}`);
    assert.deepEqual(asked(), ['GET /api/v1/managed-services?view=records'], 'the page asked beside the count');
    await act(async () => { answerRecords(); for (let turn = 0; turn < 6; turn++) await settled(); });
    assert.equal((await (await count).json()).services.length, 1, 'the count lost its answer to the page');
    assert.ok(has('component-panels') && !has('svc.checkingRecord'), 'the page waits although its record has arrived');
    assert.deepEqual(asked(), ['GET /api/v1/managed-services?view=records'], 'the page asked again for what it had');
  } finally { await cleanup(); }
});

test('A request on the way is shared, an answer that has arrived is not, and a change is asked about anew', async () => {
  const release = [];
  serve({ '/api/v1/managed-services': () => new Promise((resolve) => { release.push(() => resolve(Response.json({ services: [record()] }))); }) });
  try {
    const first = fetchJoined(COMPONENT_RECORDS_URL);
    const second = fetchJoined(COMPONENT_RECORDS_URL);
    assert.equal(reads('/api/v1/managed-services'), 1);
    await settled();
    // Something changed while the answer was on its way: it is nobody's answer.
    invalidate('components');
    const third = fetchJoined(COMPONENT_RECORDS_URL);
    assert.equal(reads('/api/v1/managed-services'), 2, 'an answer from before the change was given out after it');
    await settled();
    release.forEach((answer) => answer());
    for (const response of await Promise.all([first, second, third])) assert.equal((await response.json()).services.length, 1);
    void fetchJoined(COMPONENT_RECORDS_URL);
    assert.equal(reads('/api/v1/managed-services'), 3, 'an answer that had arrived was given out again');
    await settled();
    release.at(-1)();
    await settled();
  } finally { await cleanup(); }
});

test('A component page: a record that could not be read is not "not checked yet" and not "not installed"', async () => {
  for (const [failure, answer] of Object.entries(failures)) {
    serve({ '/api/v1/managed-services': answer });
    try {
      await mount(ServiceShell, shell);
      for (const key of ['services.notCheckedTitle', 'services.notChecked', 'svc.notInstalled', 'services.scanNow', 'services.running', 'services.stopped']) {
        assert.ok(!has(key), `${key} is drawn although the record is not known (${failure})`);
      }
      assert.ok(!has('component-panels'));
      assert.equal(buttons('services.st').length + buttons('services.restart').length, 0, 'start or stop is offered');
      if (failure === 'still on its way') {
        assert.ok(has('svc.checkingRecord'));
      } else {
        assert.ok(has('svc.recordUnknown') && has('svc.recordUnread'));
        const before = reads('/api/v1/managed-services');
        await press(buttons('common.retry')[0]);
        assert.equal(reads('/api/v1/managed-services'), before + 1);
        assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'Retry probed or changed the host');
      }
    } finally {
      await cleanup();
    }
  }
});

test('A component page: start and stop go to the unit the record names, and to nothing when it names none', async () => {
  serve({ '/api/v1/managed-services': json({ services: [record({ id: 'bind', unit: 'named' })] }) }, 'admin', { '/api/v1/service/action': () => Response.json({ success: true }) });
  try {
    await mount(ServiceShell, { ...shell, serviceId: 'bind' });
    await press(buttons('services.stop')[0]);
    const sent = calls.find((call) => call.url === '/api/v1/service/action');
    assert.deepEqual(JSON.parse(sent.body), { name: 'named', action: 'stop' });
  } finally {
    await cleanup();
  }
  serve({ '/api/v1/managed-services': json({ services: [record({ unit: undefined })] }) });
  try {
    await mount(ServiceShell, shell);
    assert.ok(has('component-panels'));
    assert.equal(buttons('services.start').length + buttons('services.stop').length + buttons('services.restart').length, 0, 'start or stop is offered without a unit');
  } finally {
    await cleanup();
  }
});

// 10 Oct 2026. Start, Stop and Restart are answered with what the service
// showed. A verified failure and an unknown result both stay on the page with
// the unit, the command and the service's own line; only the first is drawn as
// a failure. They were toasts that left after five seconds.
test('A component page: a service action that failed or whose result is unknown is said in place, with the service’s line', async () => {
  const outcome = (code, reason, vars) => () => Response.json({ error: 'server English', code, reason, vars }, { status: 502 });
  for (const [code, reason, tone, vars] of [
    ['SERVICE_ACTION_FAILED', 'check', 'failed', { unit: 'postfix', action: 'restart', command: 'sudo postfix check', detail: 'postfix: fatal: bad numerical configuration: message_size_limit = x' }],
    ['SERVICE_ACTION_FAILED', 'verify', 'failed', { unit: 'postfix', action: 'restart', command: 'sudo postfix status', detail: 'the mail system is not running', owner_unit: 'postfix@-.service' }],
    ['SERVICE_ACTION_UNKNOWN', undefined, 'unknown', { unit: 'postgresql', action: 'restart', command: 'sudo systemctl status postgresql@17-main.service', detail: 'state could not be read in time', owner_unit: 'postgresql@17-main.service' }],
  ]) {
    serve({ '/api/v1/managed-services': json({ services: [record()] }) }, 'admin', { '/api/v1/service/action': outcome(code, reason, vars) });
    try {
      await mount(ServiceShell, shell);
      const before = reads('/api/v1/managed-services');
      await press(buttons('services.restart')[0]);
      const notices = tree.root.findAll((node) => node.props['data-service-action'] !== undefined);
      assert.equal(notices.length, 1, `${code} ${reason}: no notice on the page`);
      assert.equal(notices[0].props['data-service-action'], tone, `${code} is drawn as "${notices[0].props['data-service-action']}"`);
      // The unknown result is on the attention surface, never the failure one.
      assert.equal(/bg-danger/.test(notices[0].props.className), tone === 'failed');
      assert.equal(/bg-warning-mark/.test(notices[0].props.className), tone === 'unknown');
      // The sentence is the catalogue's (tests/service-action-outcome.test.mjs); this
      // catalogue-less mount shows the server's, in the notice and nowhere else.
      assert.ok(has('server English'));
      assert.ok(has(vars.detail), 'the service’s own line is not shown');
      assert.equal(has('services.action.ownerUnit'), Boolean(vars.owner_unit), 'the unit that runs the service');
      assert.deepEqual(globalThis.currentTest.toasts, [], 'the outcome was also a toast');
      assert.equal(calls.filter((call) => call.url === '/api/v1/service/action').length, 1, 'the action was sent again');
      assert.equal(reads('/api/v1/managed-services'), before + 1, 'the state was not read again after the action');
      await press(buttons('common.close')[0]);
      assert.equal(tree.root.findAll((node) => node.props['data-service-action'] !== undefined).length, 0);
    } finally {
      await cleanup();
    }
  }
  // Any other refusal stays what it was.
  serve({ '/api/v1/managed-services': json({ services: [record()] }) }, 'admin', { '/api/v1/service/action': () => Response.json({ error: 'no', code: 'FORBIDDEN' }, { status: 403 }) });
  try {
    await mount(ServiceShell, shell);
    await press(buttons('services.restart')[0]);
    assert.equal(tree.root.findAll((node) => node.props['data-service-action'] !== undefined).length, 0);
    assert.deepEqual(globalThis.currentTest.toasts.map(([tone]) => tone), ['error']);
  } finally {
    await cleanup();
  }
});

test('A component page: while the page only checks for a running operation, Install does not say "installing"', async () => {
  serve({ '/api/v1/managed-services': json({ services: [record({ is_installed: false, status: '', unit: undefined })] }) });
  globalThis.currentTest.operation = { startInstall: async () => true, locked: true, checking: true, catalogSnapshot: null };
  try {
    await mount(ServiceShell, shell);
    assert.ok(has('svc.installChecking') && !has('svc.installing'));
    assert.ok(buttons('svc.installChecking').every((node) => node.props.disabled));
  } finally {
    await cleanup();
  }
  serve({ '/api/v1/managed-services': json({ services: [record({ is_installed: false, status: '', unit: undefined })] }) });
  globalThis.currentTest.operation = { startInstall: async () => true, locked: true, checking: false, catalogSnapshot: null };
  try {
    await mount(ServiceShell, shell);
    assert.ok(has('svc.installing') && !has('svc.installChecking'));
  } finally {
    await cleanup();
  }
});

// --- Screens this file cannot mount: the same rule, read from their source -------------
test('the install dialogue, the navigation badge, the dashboard counts and the help drawer keep the rule', () => {
  const serviceList = source('components/ServiceList.tsx');
  const dialogue = serviceList.slice(serviceList.indexOf('function InstallServiceDialog({'), serviceList.indexOf('function ActionIcon({'));
  // Install is off until the server has said whether a repository is required.
  // alpha.105: a simulation in flight, or notable installs not yet confirmed, also hold Install.
  assert.match(dialogue, /disabled=\{busy \|\| repoBusy \|\| !repoKnown \|\| !plan \|\| plan\.blocked \|\| previewGate\.hold \|\| Boolean\(repo\?\.required/);
  assert.match(dialogue, /const repoKnown = repoRead\.remote\.state === 'known' && !repoRead\.reading;/);
  assert.doesNotMatch(dialogue, /fetch\(`\/api\/v1\/repo\?|\.ok \? r\.json\(\) : null/);
  assert.match(dialogue, /t\(repoObserved \? 'services\.repo\.stale' : 'services\.repo\.unknown'/);

  // The domain badge is a number only for an answer, and keeps the earlier one.
  const layout = source('components/Layout.tsx');
  // alpha.95: the badge counts the domains and the DNS-only infrastructure
  // zone, as the Domains page lists them, still a number only for answers.
  assert.match(layout, /const domainCount = setupMode \? undefined : lastKnown\(domainsCount\(domainList\.remote, role === 'admin' \? zoneList\.remote : null\)\)\?\.value;/);
  assert.doesNotMatch(layout, /domains: Array\.isArray\(d\) \? d\.length : 0/);

  // A count on the dashboard is "…" or "–" until it is a number.
  const dashboard = source('components/Dashboard.tsx');
  assert.match(dashboard, /n: Remote<number>;/);
  assert.match(dashboard, /\{countText\(n\)\}/);
  assert.doesNotMatch(dashboard, /extras\?\.databases \?\? 0|setUsersCount/);
  assert.match(dashboard, /\|\| domainList\.remote\.state !== 'known';/);

  // The help texts are fetched when the drawer opens, not with the page.
  const help = source('components/HelpDrawer.tsx');
  assert.match(help, /import type \{ HelpContent \} from '\.\.\/help\/serviceHelp';/);
  assert.match(help, /import\('\.\.\/help\/serviceHelp'\)/);
  assert.doesNotMatch(help, /^import \{[^}]*\} from '\.\.\/help\/serviceHelp';/m);
});

// --- The layer itself ------------------------------------------------------------

test('readRemote never throws and never invents a value', async () => {
  const { readRemote, decodeList, lastKnown, mapRemote, LOADING } = await import(remoteURL);
  const run = async (answer, decode = (raw) => raw, earlier) => {
    globalThis.fetch = answer;
    try {
      return await readRemote('/x', decode, earlier);
    } finally {
      globalThis.fetch = originalFetch;
    }
  };
  assert.equal((await run(() => Promise.reject(new TypeError('offline')))).state, 'unknown');
  assert.equal((await run(async () => new Response('', { status: 500 }))).state, 'unknown');
  assert.equal((await run(async () => new Response('not json'))).state, 'unknown');
  assert.equal((await run(async () => Response.json({ rows: 1 }), decodeList)).state, 'unknown');
  assert.deepEqual((await run(async () => Response.json(null), decodeList)).value, []);
  const refused = await run(async () => Response.json({ error: 'e', code: 'C' }, { status: 409 }));
  assert.deepEqual([refused.state, refused.reason.code, 'previous' in refused], ['unknown', 'C', false]);
  const known = await run(async () => Response.json([1]), decodeList);
  assert.equal(known.state, 'known');
  assert.ok(Math.abs(known.observedAt - Date.now()) < 5000);
  const stale = await run(() => Promise.reject(new TypeError('offline')), decodeList, known);
  assert.deepEqual(stale.previous, { value: [1], observedAt: known.observedAt });
  const twice = await run(() => Promise.reject(new TypeError('offline')), decodeList, stale);
  assert.deepEqual(twice.previous, stale.previous, 'the earlier answer is lost by a second failure');
  assert.equal(lastKnown(LOADING), undefined);
  assert.equal(mapRemote(LOADING, () => 1), LOADING);
  assert.deepEqual(mapRemote(stale, (value) => value.length).previous.value, 1);
});

test('every text of the three states exists in both languages, and the could-not-check ones say nothing was changed', () => {
  const failed = new Set(['common.staleNotice', 'domains.pendingUnknown']);
  const other = new Set(['common.retry', 'conn.notChecked', 'conn.unknownHelp', 'conn.routeAUnknown', 'conn.sslUnknown',
    'databases.deleteDatabase',
    // The second batch: sentences that are not a row's checking or could-not-check line.
    'common.resultUnknown', 'settings.2fa.resultUnknown', 'panelCert.notReadable', 'panelCert.unconfirmed', 'panelCert.notRecorded',
    'panelCert.failedPlain', 'panelCert.failedTechnical', 'panelCert.checkAgain', 'panelCert.openSecure', 'panelCert.reopen.title',
    'panelCert.reopen.body', 'panelCert.reopen.reload', 'panelCert.reopen.stay', 'panelCert.reopen.stayed', 'plans.checking',
    'files.contentUnknown', 'files.uploadUnreadable', 'ssl.rereading', 'import.checkingSubs', 'import.noSubs', 'import.inspectUnanswered',
    'import.runAgain', 'import.unknown.title', 'import.unknown.body', 'import.unknown.check', 'import.unknown.checkAgain',
    'import.unknown.present', 'import.unknown.open', 'import.unknown.absent', 'license.noticeUnverified', 'license.noticeOpen',
    'domain.absent', 'domain.absentHint', 'domain.noAccess', 'domain.noAccessHint', 'component.absent', 'component.absentHint',
    'component.logsNoMatch', 'svc.checkingRecord', 'svc.recordUnread', 'svc.installChecking', 'services.versionUnknown',
    'services.repo.checking', 'dashboard.countUnread', 'help.loading']);
  for (const key of ['plans.unknown', 'import.subsUnknown', 'import.unknown.unreadable', 'svc.recordUnknown', 'svc.recordStale',
    'services.repo.unknown', 'services.repo.stale', 'help.unknown']) failed.add(key);
  for (const row of table) {
    if (row.checking) other.add(row.checking);
    for (const key of row.unknown.split('|')) if (key.includes('.') && !key.includes(' ')) failed.add(key);
  }
  const line = (catalogue, key) => catalogue.split('\n').find((candidate) => /^\s*(['"])/.test(candidate) && candidate.trimStart().slice(1).startsWith(`${key}${candidate.trimStart()[0]}`));
  for (const key of [...failed, ...other]) {
    const en = line(englishCatalogue, key);
    const tr = line(turkishCatalogue, key);
    assert.ok(en, `the English catalogue has no ${key}`);
    assert.ok(tr, `the Turkish catalogue has no ${key}`);
    assert.notEqual(en.split(':').slice(1).join(':'), tr.split(':').slice(1).join(':'), `${key} is not translated`);
  }
  // A could-not-check sentence says that nothing was changed, in both
  // languages. Two are about a look-up that could change nothing: the public
  // DNS of a domain, and the older DNS status sentence.
  for (const key of failed) {
    if (key === 'conn.readFailed' || key === 'dns.statusUnavailable') continue;
    assert.match(line(englishCatalogue, key), /Nothing was changed/, `${key} does not say that nothing was changed`);
    assert.match(line(turkishCatalogue, key), /Hiçbir şey değiştirilmedi/, `${key}: Turkish does not say that nothing was changed`);
  }
  // A checking line is one short sentence that ends in an ellipsis.
  for (const row of table) {
    if (!row.checking) continue;
    for (const catalogue of [englishCatalogue, turkishCatalogue]) assert.match(line(catalogue, row.checking), /…',$/, row.checking);
  }
});

// --- The HSTS retirement and the clock rule (D-032, 2026-10-14) ---------------
// The page took hsts_retire_after and compared it with the browser's clock. With
// the server's clock behind, a retirement still running read as over, and the
// removal the server refuses was offered; with it ahead, a finished one kept the
// controls locked. The server now states the time left on its own clock.
const sslWith = (settings) => () => {
  const body = healthy['/api/v1/domains/1/ssl']();
  return body.json().then((value) => Response.json({ ...value, settings: { ...value.settings, hsts_enabled: false, ...settings } }));
};
const minutes = (n) => new Date(Date.now() + n * 60_000).toISOString();
const removeButton = () => buttons('ssl.remove')[0];

for (const [name, settings, active] of [
  ['the server clock behind the browser: the stamp has passed here, ten minutes are left there', { hsts_retire_after: minutes(-5), hsts_retire_remaining_seconds: 600 }, true],
  ['the server clock ahead of the browser: the stamp is ahead here, nothing is left there', { hsts_retire_after: minutes(10), hsts_retire_remaining_seconds: 0 }, false],
  ['an older server without the time left keeps the stamp rule', { hsts_retire_after: minutes(10) }, true],
]) {
  test(`Domain certificate, HSTS retirement — ${name}`, async () => {
    serve({ '/api/v1/domains/1/ssl': sslWith(settings) });
    // A running retirement ticks its countdown on the window's timer.
    const timers = [];
    globalThis.window.setTimeout = (fn, ms) => { timers.push(ms); return timers.length; };
    globalThis.window.clearTimeout = () => {};
    try {
      await mount(DomainSSLSettings, { ...domain, mailAvailable: true });
      assert.equal(has('ssl.hstsRetirementActive'), active, `retirement shown = ${has('ssl.hstsRetirementActive')}`);
      assert.equal(removeButton().props.disabled, active, 'removing the certificate is offered only when the server allows it');
    } finally { await cleanup(); }
  });
}

// --- A certificate request in flight shows motion (owner rule 2026-10-14) ------
test('Domain certificate: while a certificate is requested the button spins and nothing else can be sent', async () => {
  const none = { domain_id: 1, domain_name: 'example.com', has_certificate: false, settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } };
  let finish;
  serve({ '/api/v1/domains/1/ssl': () => Response.json(none) }, 'admin', {
    '/api/v1/domains/1/ssl/letsencrypt': () => new Promise((resolve) => { finish = () => resolve(Response.json({ success: true })); }),
  });
  try {
    await mount(DomainSSLSettings, { ...domain, mailAvailable: true });
    await act(async () => { tree.root.findAllByProps({ type: 'email' })[0].props.onChange({ target: { value: 'owner@example.com' } }); await settled(); });
    const issue = buttons('ssl.issue').find((node) => !node.props.disabled);
    await act(async () => { void issue.props.onClick({}); await settled(); });
    const busy = buttons('ssl.issuing')[0];
    assert.ok(busy, 'the button names the request in flight');
    assert.equal(busy.props['aria-busy'], true, 'the button shows its spinner');
    assert.equal(busy.props.disabled, true);
    assert.equal(calls.filter((call) => call.method === 'POST').length, 1);
    await act(async () => { finish(); await settled(); await settled(); });
  } finally { await cleanup(); }
});

// --- Get certificate is honest about the domain's DNS (owner, 2 Nov 2026) ------
test('Domain certificate: Get certificate is off while the domain does not point here, Check again reads again, an unknown check allows the attempt', async () => {
  const none = { domain_id: 1, domain_name: 'example.com', has_certificate: false, managed_names: ['example.com', 'www.example.com'], settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } };
  const names = (state, mailState = state) => [
    { name: 'example.com', kind: 'site', state, ips: [] }, { name: 'www.example.com', kind: 'site', state, ips: [] },
    { name: 'mail.example.com', kind: 'mail', state: mailState, ips: [] },
  ];
  let answer = () => json(connection({ certificate_names: names('elsewhere'), live_nameservers: ['ns1.old.example'] }))();
  let reads = 0;
  serve({
    '/api/v1/domains/1/ssl': () => Response.json(none),
    '/api/v1/domains/1/connection': () => { reads += 1; return answer(); },
  });
  const issueButton = () => buttons('ssl.issue').find((node) => node.props.disabled !== undefined);
  try {
    await mount(DomainSSLSettings, { ...domain, mailAvailable: true });
    await act(async () => { tree.root.findAllByProps({ type: 'email' })[0].props.onChange({ target: { value: 'owner@example.com' } }); await settled(); });
    assert.ok(calls.some((call) => call.url === '/api/v1/domains/1/connection?names=certificate'), 'the screen reads the live check of the request names');
    assert.equal(issueButton().props.disabled, true, 'a known negative turns the button off');
    assert.ok(has('ssl.reach.blockedTitle'), 'what is wrong is said at the top');
    assert.ok(has('ssl.reach.inline.blocked'), 'and beside the button');
    const posts = () => calls.filter((call) => call.method === 'POST').length;
    await act(async () => { void issueButton().props.onClick({}); await settled(); });
    assert.equal(posts(), 0, 'nothing is sent for a known negative');

    // A check that could not tell is unknown: said, and the attempt is allowed.
    answer = () => Response.json({ error: 'lookup failed' }, { status: 502 });
    await press(buttons('ssl.reach.recheck')[0]);
    assert.equal(issueButton().props.disabled, false, 'unknown never blocks');
    assert.ok(has('ssl.reach.unknownTitle') && !has('ssl.reach.blockedTitle'), 'unknown is said, not called blocked');

    // The change spread: Check again reads again, with no page refresh.
    const before = reads;
    answer = () => json(connection({ certificate_names: names('here') }))();
    await press(buttons('ssl.reach.recheck')[0]);
    assert.ok(reads > before, 'Check again asked the server again');
    assert.equal(issueButton().props.disabled, false, 'the request is offered once every name points here');
    assert.ok(!has('ssl.reach.blockedTitle') && !has('ssl.reach.unknownTitle'));
  } finally { await cleanup(); }
});

test('Domain certificate: a mail name that points elsewhere is left out and never stops the request (alpha.134)', async () => {
  const none = { domain_id: 1, domain_name: 'example.com', has_certificate: false, managed_names: ['example.com', 'www.example.com'], settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } };
  const checks = [
    { name: 'example.com', kind: 'site', state: 'here', ips: [] }, { name: 'www.example.com', kind: 'site', state: 'here', ips: [] },
    { name: 'mail.example.com', kind: 'mail', state: 'elsewhere', ips: [] },
  ];
  serve({ '/api/v1/domains/1/ssl': () => Response.json(none), '/api/v1/domains/1/connection': json(connection({ certificate_names: checks })) });
  const issueButton = () => buttons('ssl.issue').find((node) => node.props.disabled !== undefined);
  try {
    await mount(DomainSSLSettings, { ...domain, mailAvailable: true });
    await act(async () => { tree.root.findAllByProps({ type: 'email' })[0].props.onChange({ target: { value: 'owner@example.com' } }); await settled(); });
    assert.equal(issueButton().props.disabled, false, 'a mail name that is elsewhere stopped the request');
    // The mail name is not offered as a choice; its reason is said in its place.
    assert.equal(tree.root.findAll((node) => typeof node.type === 'string' && node.props['data-ssl-mail-name'] === '').length, 0);
    assert.equal(tree.root.findAll((node) => typeof node.type === 'string' && node.props['data-ssl-mail-name'] === 'left-out').length, 1);
    assert.ok(has('certcover.form.mailNoAddress'));
    assert.ok(!has('ssl.reach.inline.mailOnly'));
  } finally { await cleanup(); }
});

test('Domain certificate: behind a proxy, "request anyway" sends allow_not_pointed and nothing else changes', async () => {
  const none = { domain_id: 1, domain_name: 'example.com', has_certificate: false, managed_names: ['example.com', 'www.example.com'], settings: { force_https: false, hsts_enabled: false, hsts_max_age: 300 } };
  const checks = [
    { name: 'example.com', kind: 'site', state: 'elsewhere', ips: ['198.51.100.9'] }, { name: 'www.example.com', kind: 'site', state: 'elsewhere', ips: [] },
  ];
  serve({ '/api/v1/domains/1/ssl': () => Response.json(none), '/api/v1/domains/1/connection': json(connection({ certificate_names: checks })) }, 'admin', {
    '/api/v1/domains/1/ssl/letsencrypt': () => Response.json({ error: 'authority said no', code: 'CERTIFICATE_ISSUE_FAILED', reason: 'validation' }, { status: 502 }),
  });
  const issueButton = () => buttons('ssl.issue').find((node) => node.props.disabled !== undefined);
  try {
    await mount(DomainSSLSettings, { ...domain, mailAvailable: true });
    const anyway = () => buttons('ssl.reach.requestAnyway');
    assert.ok(anyway().length > 0 && anyway().every((node) => node.props.disabled), 'asking anyway waits for the contact email like the request itself');
    await act(async () => { tree.root.findAllByProps({ type: 'email' })[0].props.onChange({ target: { value: 'owner@example.com' } }); await settled(); });
    assert.equal(issueButton().props.disabled, true, 'the plain request stays off');
    await press(anyway()[0]);
    const posts = calls.filter((call) => call.method === 'POST');
    assert.equal(posts.length, 1);
    assert.equal(JSON.parse(posts[0].body).allow_not_pointed, true);
    assert.ok(has('ssl.issueFailure.validation') || has('ssl.issueFailure'), 'a failure is the authority’s own answer, shown in place');
    assert.equal(issueButton().props.disabled, true, 'the plain request is still off afterwards');
  } finally { await cleanup(); }
});

test('Panel certificate: while the request runs the button spins', async () => {
  let finish;
  serve({ '/api/v1/panel/certificate': json({ https_enabled: false, self_signed: true, issuer: '', expires_at: '' }) }, 'admin', {
    '/api/v1/panel/certificate': () => new Promise((resolve) => { finish = () => resolve(Response.json({ error: 'stopped by the test' }, { status: 409 })); }),
  });
  globalThis.currentTest.section = 'panel';
  try {
    await mount(Settings);
    const field = tree.root.findAllByProps({ placeholder: 'panel.example.com' })[0];
    assert.ok(field, 'the panel certificate form is on the page');
    await act(async () => { field.props.onChange({ target: { value: 'panel.example.com' } }); await settled(); });
    const issue = buttons('panelCert.issue').find((node) => !node.props.disabled);
    assert.ok(issue, 'the request is offered');
    await act(async () => { void issue.props.onClick({}); await settled(); });
    const busy = buttons('panelCert.issuing')[0];
    assert.ok(busy, 'the button names the request in flight');
    assert.equal(busy.props['aria-busy'], true, 'the button shows its spinner');
    if (finish) await act(async () => { finish(); await settled(); await settled(); });
  } finally { await cleanup(); }
});

// v0.1.0-alpha.99: the missing contact email is fixed on My account; the
// refusal stays on the card with a button that goes there, not a toast.
test('Panel certificate: a missing contact email stays on the card with a button to My account', async () => {
  serve({ '/api/v1/panel/certificate': json({ https_enabled: false, self_signed: true, issuer: '', expires_at: '' }) }, 'admin', {
    '/api/v1/panel/certificate': () => Response.json({ error: 'server sentence', code: 'panel_certificate_contact_email_invalid', action: '/account#email' }, { status: 409 }),
  });
  globalThis.currentTest.section = 'panel';
  try {
    await mount(Settings);
    const field = tree.root.findAllByProps({ placeholder: 'panel.example.com' })[0];
    await act(async () => { field.props.onChange({ target: { value: 'panel.example.com' } }); await settled(); });
    await press(buttons('panelCert.issue').find((node) => !node.props.disabled));
    await act(async () => { await settled(); await settled(); });
    const refusal = tree.root.findAll((node) => node.props['data-panel-certificate-refusal'] === 'panel_certificate_contact_email_invalid');
    assert.equal(refusal.length, 1, 'the refusal is not on the card');
    assert.deepEqual(globalThis.currentTest.toasts.filter(([kind]) => kind === 'error'), [], 'the refusal passed as a toast');
    const go = refusal[0].findAll((node) => node.type === 'button');
    assert.equal(go.length, 1, 'no button to the place that fixes it');
    await act(async () => { go[0].props.onClick(); await settled(); });
    assert.deepEqual(globalThis.currentTest.navigated, ['/account#email']);
    assert.equal(calls.filter((call) => call.method === 'POST').length, 1);
  } finally { await cleanup(); }
});

test('Import: while an archive is inspected the button spins', async () => {
  serve({ '/api/v1/subscriptions': json({ subscriptions: [{ id: 3, name: 'Main', owner: 'admin' }] }) }, 'admin', {
    '/api/v1/import/cpanel/inspect': () => new Promise(() => {}),
  });
  try {
    await mount(ImportPage);
    await act(async () => { tree.root.findAllByProps({ placeholder: '/var/lib/celikpanel-imports/cpmove-user.tar.gz' })[0].props.onChange({ target: { value: '/var/lib/celikpanel-imports/a.tar.gz' } }); await settled(); });
    await act(async () => { void buttons('import.inspect')[0].props.onClick({}); await settled(); });
    const busy = buttons('import.inspecting')[0];
    assert.ok(busy, 'the button names the inspection in flight');
    assert.equal(busy.props['aria-busy'], true, 'the button shows its spinner');
    assert.equal(calls.filter((call) => call.method === 'POST').length, 1);
  } finally { await cleanup(); }
});

// --- A paused server change lifts by itself (owner rule 2026-10-14) -----------
// The install dialog read whether the server was ready once, when it opened, and
// said "Wait for it to finish" with nothing ever reading again.
test('A component page: the install dialog reads readiness again while the server is busy, says so, and lifts by itself', async () => {
  let busy = true;
  serve({
    '/api/v1/managed-services': json({ services: [record({ is_installed: false, status: '', unit: undefined })] }),
    '/api/v1/host-mutation-readiness': () => Response.json(busy ? { ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' } : { ready: true }),
  });
  const timers = [];
  const realSetInterval = globalThis.setInterval;
  const realClearInterval = globalThis.clearInterval;
  globalThis.setInterval = (fn, ms) => { timers.push({ fn, ms }); return timers.length; };
  globalThis.clearInterval = () => {};
  try {
    await mount(ServiceShell, shell);
    await press(buttons('svc.install')[0]);
    assert.ok(has('services.mutationReadiness.package_manager_active'), text().slice(0, 600));
    assert.ok(has('services.mutationReadiness.autoResume'), 'the dialog does not say the pause lifts by itself');
    const poll = timers.find((item) => item.ms === 5000);
    assert.ok(poll, 'the dialog does not read again');
    busy = false;
    await act(async () => { poll.fn(); await settled(); await settled(); });
    assert.equal(reads('/api/v1/host-mutation-readiness'), 2);
    assert.ok(!has('services.mutationReadiness.autoResume') && !has('services.mutationReadiness.package_manager_active'), 'the pause did not lift');
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'reading readiness changed something');
  } finally {
    globalThis.setInterval = realSetInterval;
    globalThis.clearInterval = realClearInterval;
    await cleanup();
  }
});

// The dialog's re-read runs only while the tab is visible (2026-10-15, the open
// item of the alpha.85 notes): hidden, no interval and no read after the
// opening one; shown again, one read at once and the interval resumes.
test('A component page: the install dialog stops reading readiness while the tab is hidden, and reads once when shown', async () => {
  serve({
    '/api/v1/managed-services': json({ services: [record({ is_installed: false, status: '', unit: undefined })] }),
    '/api/v1/host-mutation-readiness': () => Response.json({ ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' }),
  });
  const doc = Object.assign(new EventTarget(), { visibilityState: 'hidden' });
  globalThis.document = doc;
  const timers = new Map();
  let next = 1;
  const realSetInterval = globalThis.setInterval;
  const realClearInterval = globalThis.clearInterval;
  globalThis.setInterval = (fn, ms) => { const id = next++; timers.set(id, { fn, ms }); return id; };
  globalThis.clearInterval = (id) => { timers.delete(id); };
  const polls = () => [...timers.values()].filter((item) => item.ms === 5000);
  try {
    await mount(ServiceShell, shell);
    await press(buttons('svc.install')[0]);
    assert.equal(reads('/api/v1/host-mutation-readiness'), 1, 'the dialog reads once when it opens');
    assert.equal(polls().length, 0, 'no re-read is scheduled while the tab is hidden');
    doc.visibilityState = 'visible';
    await act(async () => { doc.dispatchEvent(new Event('visibilitychange')); await settled(); await settled(); });
    assert.equal(reads('/api/v1/host-mutation-readiness'), 2, 'shown again: one read at once');
    assert.equal(polls().length, 1, 'the re-read resumes');
    doc.visibilityState = 'hidden';
    await act(async () => { doc.dispatchEvent(new Event('visibilitychange')); });
    assert.equal(polls().length, 0, 'hidden again: the re-read stops');
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'reading readiness changed something');
  } finally {
    globalThis.setInterval = realSetInterval;
    globalThis.clearInterval = realClearInterval;
    await cleanup();
  }
});

// --- A component page whose stored record the server cannot verify (15 Oct 2026, D-032) ---
// The Panel refuses the stored record with 503 SERVICE_STATE_UNVERIFIED. The
// Dashboard and the Components page answer that with their own conditional
// check; the component's own page does too (it used to say "could not be read"
// and Retry kept failing until one of those pages ran the check).
// Sunucunun doğrulayamadığı kayıtlı kayıtta bileşenin kendi sayfası da kendi
// koşullu kontrolünü bir kez yapar; "okunamadı" deyip boşuna Tekrar dene sunmaz.
const UNVERIFIED = { error: 'the stored component record could not be verified', code: 'SERVICE_STATE_UNVERIFIED' };
const redisRecord = { id: 'redis', name: 'Redis', kind: 'service', is_installed: true, status: 'active (running)', unit: 'redis-server', versions: ['7'], ports: ['6379/tcp'], config_files: [{ path: '/etc/redis/redis.conf', is_managed: false }] };
const SCAN = '/api/v1/managed-services/scan';
// The record is refused until a scan ran; the scan answers `scan`. With
// `checks: false` the scan "succeeds" and the record stays refused for good.
function unverifiedUntilChecked(scan, { checks = true } = {}) {
  let checked = false;
  return {
    read: () => (checked ? Response.json({ services: [redisRecord] }) : Response.json(UNVERIFIED, { status: 503 })),
    changes: { [SCAN]: () => { if (checks) checked = true; return scan(); } },
  };
}
const READINESS = '/api/v1/host-mutation-readiness';
// The first check is refused because a change holds the server; the second succeeds.
function heldThenOk() {
  let attempts = 0;
  let checked = false;
  return {
    busy: true,
    read: () => (checked ? Response.json({ services: [redisRecord] }) : Response.json(UNVERIFIED, { status: 503 })),
    changes: {
      [SCAN]: () => {
        attempts += 1;
        if (attempts === 1) return Response.json({ error: 'busy', code: 'service_operation_busy' }, { status: 409 });
        checked = true;
        return Response.json({ services: [redisRecord], scanned_at: new Date().toISOString(), scan_age_seconds: 0 });
      },
    },
  };
}
// Captures the intervals a page schedules, so a test ticks them itself.
function fakeIntervals() {
  const timers = new Map();
  let next = 1;
  const realSet = globalThis.setInterval;
  const realClear = globalThis.clearInterval;
  globalThis.setInterval = (fn, ms) => { const id = next++; timers.set(id, { fn, ms }); return id; };
  globalThis.clearInterval = (id) => { timers.delete(id); };
  return {
    polls: () => [...timers.values()].filter((item) => item.ms === 5000),
    restore() { globalThis.setInterval = realSet; globalThis.clearInterval = realClear; },
  };
}
const scanCalls = () => calls.filter((call) => call.method === 'POST' && call.url.startsWith(SCAN));
const callLog = () => calls.map((call) => `${call.method} ${call.url}`).join(', ');
const freshCheck = async () => (await import(managedServicesURL)).resetStoredRecordCheck();
const spin = async (rounds) => { for (let i = 0; i < rounds; i += 1) await act(async () => { await settled(); }); };

for (const [name, Component, props, drawn] of [
  ['ServiceRecordLookup (a reloaded component page)', ServiceRecordLookup, { serviceId: 'redis', onBack() {}, children: () => 'component-page' }, 'component-page'],
  ['ComponentDetail (the sections of a component page)', ComponentDetail, { serviceId: 'redis', onBack() {} }, '/etc/redis/redis.conf'],
]) {
  test(`${name}: an unverifiable stored record → one conditional check, then the record is read again; no toast`, async () => {
    await freshCheck();
    const door = unverifiedUntilChecked(() => Response.json({ services: [redisRecord], scanned_at: new Date().toISOString(), scan_age_seconds: 0 }));
    serve({ '/api/v1/managed-services': door.read }, 'admin', door.changes);
    try {
      await mount(Component, props);
      await spin(4);
      assert.equal(scanCalls().length, 1, `expected one check: ${callLog()}`);
      assert.equal(scanCalls()[0].url, `${SCAN}?max_age_seconds=300`, 'the page asked for an unconditional scan');
      assert.ok(has(drawn), `the record is not drawn after the check: ${text().slice(0, 300)}`);
      assert.ok(!has('component.unknown'), 'the refusal was still reported as unreadable');
      assert.deepEqual(globalThis.currentTest.toasts, [], 'a check nobody pressed raised a toast');
      assert.equal(calls.filter((call) => call.method !== 'GET' && !call.url.startsWith(SCAN)).length, 0, 'the page changed something');
    } finally { await cleanup(); }
  });

  test(`${name}: while the check runs the page says it is checking and offers no Retry`, async () => {
    await freshCheck();
    serve({ '/api/v1/managed-services': () => Response.json(UNVERIFIED, { status: 503 }) }, 'admin', { [SCAN]: () => new Promise(() => {}) });
    try {
      await mount(Component, props);
      await spin(3);
      assert.ok(has('component.checkingStored'), `no checking line: ${text().slice(0, 300)}`);
      assert.ok(!has('component.unknown'), 'the refusal is shown as unreadable while it is being checked');
      assert.equal(buttons('common.retry').length, 0, 'Retry is offered while the check is on its way');
      assert.equal(scanCalls().length, 1);
    } finally { await cleanup(); }
  });

  test(`${name}: a failed check is "could not check" with Retry, not asked again by itself; Retry asks once more`, async () => {
    await freshCheck();
    serve({ '/api/v1/managed-services': () => Response.json(UNVERIFIED, { status: 503 }) }, 'admin', { [SCAN]: () => Response.json({ error: 'agent unavailable' }, { status: 502 }) });
    try {
      await mount(Component, props);
      await spin(6);
      assert.equal(scanCalls().length, 1, `the failure was asked again by itself: ${callLog()}`);
      assert.ok(has('component.unknown'), `no could-not-check state: ${text().slice(0, 300)}`);
      assert.ok(!has('component.checkingStored'), 'still shown as checking');
      assert.ok(buttons('common.retry').length >= 1, 'no Retry');
      assert.deepEqual(globalThis.currentTest.toasts, []);
      await press(buttons('common.retry')[0]);
      await spin(4);
      assert.equal(scanCalls().length, 2, 'Retry did not ask once more');
    } finally { await cleanup(); }
  });

  test(`${name}: a check held by a change in progress says so, once, with Retry`, async () => {
    await freshCheck();
    serve({ '/api/v1/managed-services': () => Response.json(UNVERIFIED, { status: 503 }) }, 'admin', { [SCAN]: () => Response.json({ error: 'busy', code: 'service_operation_busy' }, { status: 409 }) });
    try {
      await mount(Component, props);
      await spin(6);
      assert.equal(scanCalls().length, 1, 'a held check was asked again by itself');
      assert.ok(has("component.checkHeld"), `the held state is not said: ${text().slice(300, 1200)}`);
      assert.ok(buttons('common.retry').length >= 1, 'no Retry');
      assert.deepEqual(globalThis.currentTest.toasts, []);
    } finally { await cleanup(); }
  });

  // --- A held check resumes by itself (15 Oct 2026) ---------------------------
  // The held state used to wait for the person's "Try again". It now follows
  // the Dashboard: the host-mutation-readiness read (GET only, tab visible,
  // one at a time, every 5 s) sees the server go from busy to ready, and the
  // record is asked for once more. No loop, and Retry stays.
  test(`${name}: a held check resumes by itself once the readiness read goes busy → ready: one follow-up check, GET only`, async () => {
    await freshCheck();
    const held = heldThenOk();
    const clock = fakeIntervals();
    serve({ '/api/v1/managed-services': held.read, [READINESS]: () => Response.json(held.busy ? { ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' } : { ready: true }) }, 'admin', held.changes);
    try {
      await mount(Component, props);
      await spin(6);
      assert.equal(scanCalls().length, 1, `expected the one held check: ${callLog()}`);
      assert.ok(has('component.checkHeld'), 'the held state is not said');
      assert.ok(buttons('common.retry').length >= 1, 'Retry is gone');
      assert.equal(reads(READINESS), 1, 'the first readiness read did not run');
      assert.equal(clock.polls().length, 1, 'no re-read is scheduled');
      await act(async () => { clock.polls()[0].fn(); await settled(); await settled(); });
      assert.equal(reads(READINESS), 2);
      assert.equal(scanCalls().length, 1, 'a check was asked while the server was still busy');
      held.busy = false;
      await act(async () => { clock.polls()[0].fn(); await settled(); await settled(); });
      await spin(6);
      assert.equal(scanCalls().length, 2, `expected exactly one follow-up check: ${callLog()}`);
      assert.ok(has(drawn), `the record is not drawn after the follow-up: ${text().slice(0, 300)}`);
      assert.ok(!has('component.checkHeld'));
      assert.equal(clock.polls().length, 0, 'the readiness read goes on after the held state ended');
      assert.equal(reads(READINESS), 3, 'readiness was read more than the three times asked');
      assert.equal(calls.filter((call) => call.method !== 'GET' && !call.url.startsWith(SCAN)).length, 0, 'the page changed something');
      assert.deepEqual(globalThis.currentTest.toasts, []);
    } finally { clock.restore(); await cleanup(); }
  });

  test(`${name}: a held check is not followed up when the server never reads as busy, or stays busy (negative control)`, async () => {
    for (const busyAlways of [false, true]) {
      await freshCheck();
      const clock = fakeIntervals();
      serve({
        '/api/v1/managed-services': () => Response.json(UNVERIFIED, { status: 503 }),
        [READINESS]: () => Response.json(busyAlways ? { ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' } : { ready: true }),
      }, 'admin', { [SCAN]: () => Response.json({ error: 'busy', code: 'service_operation_busy' }, { status: 409 }) });
      try {
        await mount(Component, props);
        await spin(6);
        for (let i = 0; i < 4; i += 1) await act(async () => { clock.polls()[0]?.fn(); await settled(); await settled(); });
        await spin(4);
        assert.equal(scanCalls().length, 1, `${busyAlways ? 'busy forever' : 'never busy'}: a follow-up check ran: ${callLog()}`);
        assert.ok(has('component.checkHeld'), 'the held state was dropped');
        assert.ok(buttons('common.retry').length >= 1, 'no Retry');
      } finally { clock.restore(); await cleanup(); }
    }
  });

  test(`${name}: a held check reads readiness only while the tab is visible`, async () => {
    await freshCheck();
    const clock = fakeIntervals();
    serve({
      '/api/v1/managed-services': () => Response.json(UNVERIFIED, { status: 503 }),
      [READINESS]: () => Response.json({ ready: false, code: 'HOST_MUTATION_BUSY', reason: 'package_manager_active' }),
    }, 'admin', { [SCAN]: () => Response.json({ error: 'busy', code: 'service_operation_busy' }, { status: 409 }) });
    const doc = Object.assign(new EventTarget(), { visibilityState: 'hidden' });
    globalThis.document = doc;
    try {
      await mount(Component, props);
      await spin(6);
      assert.ok(has('component.checkHeld'));
      assert.equal(reads(READINESS), 0, 'readiness was read in a hidden tab');
      assert.equal(clock.polls().length, 0, 'a re-read is scheduled in a hidden tab');
      doc.visibilityState = 'visible';
      await act(async () => { doc.dispatchEvent(new Event('visibilitychange')); await settled(); await settled(); });
      assert.equal(reads(READINESS), 1, 'shown again: one read at once');
      assert.equal(clock.polls().length, 1, 'the re-read does not resume');
      doc.visibilityState = 'hidden';
      await act(async () => { doc.dispatchEvent(new Event('visibilitychange')); });
      assert.equal(clock.polls().length, 0, 'hidden again: the re-read goes on');
      assert.equal(calls.filter((call) => call.method !== 'GET' && !call.url.startsWith(SCAN)).length, 0);
      assert.equal(scanCalls().length, 1);
    } finally { clock.restore(); await cleanup(); }
  });

  test(`${name}: a refusal that returns after a successful check is not checked again by itself`, async () => {
    // The check succeeds but the record stays refused: one check, not a loop.
    await freshCheck();
    const door = unverifiedUntilChecked(() => Response.json({ services: [redisRecord] }), { checks: false });
    serve({ '/api/v1/managed-services': door.read }, 'admin', door.changes);
    try {
      await mount(Component, props);
      await spin(8);
      assert.equal(scanCalls().length, 1, `a loop: ${callLog()}`);
      assert.ok(has('component.unknown'), 'the record that is still refused is not reported');
    } finally { await cleanup(); }
  });
}

test('a component page whose stored record is refused for another reason does not run the check (negative control)', async () => {
  serve({ '/api/v1/managed-services': json({ error: 'server sentence', code: 'INTERNAL' }, 502) });
  try {
    await mount(ServiceRecordLookup, { serviceId: 'redis', onBack() {}, children: () => 'component-page' });
    await spin(3);
    assert.equal(scanCalls().length, 0, 'the check ran for an unrelated refusal');
    assert.ok(has('component.unknown'));
  } finally { await cleanup(); }
});


// --- Second server as a full peer, part 2 (2026-10-16) -------------------------
// The infrastructure zone on the primary: a DNS-only entry of Domains whose one
// action opens the existing record editor; setup's records say they are
// setup's, the other server's say so, the owner's are the owner's.
const InfrastructureZonePage = (await import(shared.compile('components/InfrastructureZone.tsx', {
  ...own, '/DomainDNSManager': shared.compile('components/DomainDNSManager.tsx', own),
}))).InfrastructureZonePage;
const infraZone = (overrides = {}) => ({ zone: 'celikhost.com', kind: 'infrastructure', records: 9, peer_records: 1, ...overrides });
const infraRecords = [
  { id: 1, domain_id: 4, name: 'frankfurt.celikhost.com', type: 'A', content: '192.0.2.1', ttl: 300, disabled: false, managed_by: 'setup' },
  { id: 2, domain_id: 4, name: 'mail.boston.celikhost.com', type: 'A', content: '192.0.2.2', ttl: 300, disabled: false, managed_by: 'peer' },
  { id: 3, domain_id: 4, name: 'celikhost.com', type: 'TXT', content: '"owner"', ttl: 300, disabled: false },
];
const infraBase = '/api/v1/dns/infrastructure-zones/celikhost.com';
const infraServed = {
  '/api/v1/dns/infrastructure-zones': json({ zones: [infraZone()] }),
  [`${infraBase}/zone`]: json({ id: 4, name: 'celikhost.com', type: 'MASTER' }),
  [`${infraBase}/records`]: json({ records: infraRecords }),
};

test('Domains: an administrator sees the infrastructure zone as a DNS-only entry whose one action opens its records', async () => {
  serve(infraServed);
  try {
    await mount(Domains);
    assert.ok(has('celikhost.com') && has('domains.infrastructure.badge') && has('domains.infrastructure.status'));
    await openRowMenu('example.com');
    assert.ok(rowItem('delete'), 'the website row lost its Delete');
    assert.equal(hostButtons().filter((node) => node.props['data-row-more'] === 'celikhost.com').length, 0, 'the infrastructure zone can be removed from the list');
    assert.equal(buttons('domains.infrastructure.manage').length, 1);
    await press(buttons('domains.infrastructure.manage')[0]);
    assert.deepEqual(globalThis.currentTest.navigated, ['/domains/infrastructure/celikhost.com']);
  } finally {
    await cleanup();
  }
  // Control: a reseller is never asked for it and never shown it.
  serve(infraServed, 'reseller');
  try {
    await mount(Domains);
    assert.equal(reads('/api/v1/dns/infrastructure-zones'), 0);
    assert.ok(!has('domains.infrastructure.badge'));
  } finally {
    await cleanup();
  }
});

test('Domains: the zone a website now uses is that website, marked; an unreadable zone list is said in one line', async () => {
  serve({ '/api/v1/dns/infrastructure-zones': json({ zones: [infraZone({ zone: 'example.com', domain_id: 1 })] }) });
  try {
    await mount(Domains);
    assert.ok(has('domains.infrastructure.siteBadge'));
    assert.ok(!has('domains.infrastructure.badge'), 'the website is listed twice');
    assert.equal(buttons('domains.infrastructure.manage').length, 0);
  } finally {
    await cleanup();
  }
  serve({ '/api/v1/dns/infrastructure-zones': failures['refused by the server'] });
  try {
    await mount(Domains);
    assert.ok(has('domains.infrastructure.unknown'));
    assert.ok(has('example.com'), 'the domains were hidden by the zone read');
    assert.ok(!has('domains.empty'));
  } finally {
    await cleanup();
  }
});

test('Infrastructure zone records: setup’s are setup’s and cannot be removed here, the peer’s and the owner’s can', async () => {
  serve(infraServed);
  try {
    await mount(DomainDNSManager, { domainId: 0, domainName: 'celikhost.com', infrastructureZone: true });
    assert.equal(reads(`${infraBase}/zone`), 1);
    assert.equal(reads('/api/v1/domains/0/dns/zone'), 0, 'the editor read a domain that does not exist');
    assert.equal(reads('/api/v1/domains/0/dnssec'), 0, 'DNSSEC is offered for the infrastructure zone');
    assert.ok(has('dns.managedBySetup') && has('dns.requestedByPeer'));
    assert.equal(buttons('dns.republish').length, 0);
    const trash = tree.root.findAll((node) => node.type === 'button' && node.props['aria-label'] === 'dns.confirmDelete');
    assert.equal(trash.length, 3);
    // The rows are drawn in the order the server listed them.
    assert.equal(trash[0].props.disabled, true, 'setup’s record can be removed');
    assert.equal(trash[0].props.title, 'dns.managedBySetupHint');
    assert.equal(Boolean(trash[1].props.disabled), false, 'the peer’s record cannot be removed by the owner');
    assert.equal(Boolean(trash[2].props.disabled), false, 'the owner’s record cannot be removed');
    globalThis.confirm = () => true;
    await press(trash[2]);
    assert.ok(calls.some((call) => call.method === 'DELETE' && call.url === `${infraBase}/records?id=3`), 'the delete did not go to the zone’s own endpoint');
  } finally {
    await cleanup();
  }
  // Control: an ordinary domain's records carry no ownership words.
  serve();
  try {
    await mount(DomainDNSManager, domain);
    assert.ok(!has('dns.managedBySetup') && !has('dns.requestedByPeer'));
  } finally {
    await cleanup();
  }
});

test('Infrastructure zone page: what the zone is and who keeps which record come before the editor; an unknown zone is said', async () => {
  serve(infraServed);
  try {
    await mount(InfrastructureZonePage, { zone: 'celikhost.com' });
    const page = text();
    for (const key of ['domains.infrastructure.what', 'domains.infrastructure.managed', 'domains.infrastructure.yours', 'domains.infrastructure.peer', 'domains.infrastructure.openSetup']) {
      assert.ok(page.includes(key), key);
    }
    assert.ok(page.indexOf('domains.infrastructure.what') < page.indexOf('frankfurt.celikhost.com'));
    assert.ok(!page.includes('domains.infrastructure.openSite'), 'a website is claimed for the zone');
  } finally {
    await cleanup();
  }
  serve({ ...infraServed, '/api/v1/dns/infrastructure-zones': json({ zones: [] }) });
  try {
    await mount(InfrastructureZonePage, { zone: 'celikhost.com' });
    assert.ok(has('domains.infrastructure.missing'));
    assert.equal(reads(`${infraBase}/records`), 0);
  } finally {
    await cleanup();
  }
});

test('every infrastructure zone text exists in both languages', () => {
  const catalogue = (lang) => (lang === 'en' ? englishScreens : turkishScreens);
  const keysIn = (text) => [...text.matchAll(/^\s*'((?:domains\.infrastructure\.[A-Za-z]+)|dns\.managedBySetup(?:Hint)?|dns\.requestedByPeer)':\s*'(.*)',\s*$/gm)].map((m) => [m[1], m[2]]);
  const en = new Map(keysIn(catalogue('en')));
  const tr = new Map(keysIn(catalogue('tr')));
  assert.equal(en.size, 23); // alpha.114: noWebsite, hostWebsite, hostWebsiteHelp
  for (const [key, value] of en) assert.ok(tr.has(key) && tr.get(key) !== value, key);
});

// alpha.97 (D-036): every component page (the generic one and the specialised
// ones, which share this shell) shows the installed package version in its
// header in full, as the package database printed it, and where it came from;
// packages that differ are each named; a kept reading says when it was read;
// a record without one says nothing about versions.
// Her bileşen sayfasının başlığı kurulu paket sürümünü tam hâliyle ve
// kaynağıyla gösterir.
test('a component page shows the full package version and its source in its header; unknown says nothing', async () => {
  const page = async (extra) => {
    await freshCheck();
    serve({ '/api/v1/managed-services': () => Response.json({ services: [{ ...redisRecord, versions: [], ...extra }], scanned_at: new Date().toISOString(), scan_age_seconds: 0 }) });
    await mount(ServiceShell, shell);
    await spin(3);
  };
  const versionNode = () => tree.root.findAll((node) => node.props && node.props['data-package-version'] !== undefined)[0];
  const sourceNode = () => tree.root.findAll((node) => node.props && node.props['data-package-version-source'] !== undefined)[0];
  try {
    await page({ package_version: '5:7.0.15-3+deb13u1', package_version_short: '7.0.15', package_versions: [{ package: 'redis-server', version: '5:7.0.15-3+deb13u1' }], package_version_read_at: '2026-10-21T08:00:00Z' });
    assert.equal(versionNode()?.props['data-package-version'], '5:7.0.15-3+deb13u1');
    assert.ok(has('component.packageVersion'), 'the row label is missing');
    assert.ok(has('5:7.0.15-3+deb13u1'), 'the full version is not shown');
    assert.equal(sourceNode().props['data-package-version-source'], 'read');
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-package-version-kept-long'] !== undefined).length, 0, 'a fresh reading has no stuck line');
    assert.ok(has('component.packageVersionSource'));
  } finally { await cleanup(); }
  try {
    await page({ package_versions_differ: true, package_versions: [{ package: 'redis-server', version: '5:7.0.15-3' }, { package: 'redis-tools', version: '5:7.0.14-1' }], package_version_kept: true, package_version_kept_long: true, package_version_read_at: '2026-10-21T08:00:00Z' });
    assert.equal(versionNode()?.props['data-package-version'], 'several');
    assert.ok(has('component.packageVersionSeveral'));
    assert.ok(has('redis-server 5:7.0.15-3') && has('redis-tools 5:7.0.14-1'), 'each package is named with its own version');
    assert.equal(sourceNode().props['data-package-version-source'], 'kept');
    assert.ok(has('component.packageVersionKept'), 'a kept reading is not said as such');
    // Busy at every check for more than a day: one short line on what to check.
    assert.equal(tree.root.findAll((node) => node.props && node.props['data-package-version-kept-long'] !== undefined).length, 1);
    assert.ok(has('component.packageVersionKeptLong'));
  } finally { await cleanup(); }
  try {
    await page({});
    assert.equal(versionNode(), undefined, 'a record without a version shows one');
    assert.ok(!has('component.packageVersion'));
  } finally { await cleanup(); }
});

// alpha.114 (owner, 31 Oct 2026): no change needs a page refresh. Adding a
// website over a DNS-only zone turns the zone's row into the site's row, and a
// delete turns it back, on the same screen; every reader of the same
// addresses (the navigation counter, the dashboard cards) is read again.
// alpha.114: hicbir degisiklik sayfa yenilemesi istemez.
function liveDomains(initial) {
  const state = { ...initial };
  return {
    state,
    table: {
      ...infraServed,
      '/api/v1/domains': () => Response.json(state.domains),
      '/api/v1/dns/infrastructure-zones': () => Response.json({ zones: state.zones }),
    },
  };
}
const siteRow = (id, name) => ({ id, domain_name: name, status: 'active', created_at: '2026-10-31T00:00:00Z', project_type: 'static' });

test('Domains: "Host a website" on a DNS-only zone opens Add domain with the name, and the rows change without a refresh', async () => {
  const live = liveDomains({ domains: [], zones: [infraZone()] });
  serve(live.table, 'admin', {
    '/api/v1/domains/create': (options) => {
      assert.equal(JSON.parse(options.body).domain, 'celikhost.com', 'the zone name was not the starting value');
      live.state.domains = [siteRow(4, 'celikhost.com')];
      live.state.zones = [infraZone({ domain_id: 4 })];
      return Response.json({ DomainID: 4, site_records: { added: [{ name: 'celikhost.com', type: 'A', content: '192.0.2.1' }], kept: [{ name: 'www.celikhost.com', type: 'CNAME', content: 'elsewhere.example.net' }], ipv4: '192.0.2.1' } });
    },
  });
  try {
    await mount(Domains);
    assert.ok(has('domains.infrastructure.noWebsite'), 'the DNS-only row does not say it has no website');
    const zoneReads = reads('/api/v1/dns/infrastructure-zones');
    const listReads = reads('/api/v1/domains');
    await press(buttons('domains.infrastructure.hostWebsite')[0]);
    const input = tree.root.findAll((node) => node.type === 'input' && node.props.value === 'celikhost.com');
    assert.equal(input.length, 1, 'Add domain did not open with the zone name');
    const form = tree.root.findAll((node) => node.type === 'form')[0];
    await act(async () => { await form.props.onSubmit({ preventDefault() {} }); await settled(); await settled(); await settled(); });
    assert.ok(reads('/api/v1/dns/infrastructure-zones') > zoneReads, 'the zone list was not read again');
    assert.ok(reads('/api/v1/domains') > listReads, 'the domain list was not read again');
    assert.ok(!has('domains.infrastructure.noWebsite'), 'the old DNS-only row stayed after the site was added');
    assert.ok(has('domains.infrastructure.siteBadge'), 'the new site row is not shown');
    assert.ok(has('dnsov.site.keptTitle'), 'the names that point elsewhere are not shown');
  } finally {
    await cleanup();
  }
});

// alpha.133: on a phone the plan cards stood above the page's title. The
// title comes first, then the plan cards, on every width.
test('Domains: the page title comes before the plan cards', async () => {
  serve({
    '/api/v1/domains': json([]),
    '/api/v1/subscriptions': json({ subscriptions: [{ id: 1, name: 'Main', owner: 'admin', usage: { disk_used_bytes: 1, disk_limit_bytes: 0, domains: 1, domains_limit: 1, databases: 0, databases_limit: 1, mail_accounts: 0, mail_limit: 1 } }] }),
  });
  try {
    await mount(Domains);
    const shown = text();
    assert.ok(shown.indexOf('nav.domains') >= 0 && shown.indexOf('quota.unlimited') >= 0, 'the title or the plan card is not shown');
    assert.ok(shown.indexOf('nav.domains') < shown.indexOf('quota.unlimited'), 'the plan cards come before the page title');
  } finally {
    await cleanup();
  }
});

test('Domains: one confirmation for a bulk delete, and the rows change without a refresh', async () => {
  const live = liveDomains({ domains: [siteRow(4, 'celikhost.com'), siteRow(5, 'example.org')], zones: [infraZone({ domain_id: 4 })] });
  serve(live.table, 'admin', {
    '/api/v1/domains/4': () => { live.state.domains = live.state.domains.filter((row) => row.id !== 4); live.state.zones = [infraZone()]; return Response.json({ success: true }); },
    '/api/v1/domains/5': () => { live.state.domains = live.state.domains.filter((row) => row.id !== 5); return Response.json({ success: true }); },
  });
  const asked = [];
  try {
    await mount(Domains);
    let question = null;
    globalThis.confirm = (message, request) => { asked.push(message); question = request; return true; };
    const boxes = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox');
    await act(async () => { boxes[0].props.onChange(); await settled(); });
    const remove = hostButtons().find((node) => [].concat(node.props.children).flat(Infinity).includes('common.remove'));
    assert.ok(remove, 'the bulk remove button is not shown');
    await press(remove);
    assert.deepEqual(asked, ['domains.confirmBulkDelete'], 'a bulk delete asked more than once, or not by count and names');
    assert.equal(question.lost.length, 4, 'a bulk delete does not say what goes');
    assert.equal(question.kept.length, 4, 'a bulk delete does not say what stays');
    assert.equal(calls.filter((call) => call.method === 'DELETE').length, 2);
    await act(async () => { await settled(); await settled(); });
    assert.ok(!has('example.org'), 'a deleted domain stayed on screen');
    assert.ok(has('domains.infrastructure.noWebsite'), 'the zone did not return as a DNS-only row');
  } finally {
    await cleanup();
  }
});

// Owner report, 6 Nov 2026: the browser's own dialogue, two identical long
// toasts, and delete pressed again and again while the backup DNS server
// confirmed the removal; then the firm order that the page must never be free
// while work runs. The question names the domain; the confirmed deletion is
// followed in the locked window, step by step (the DNS step waits, and says
// for what), by reading its saved state only, until it ends; no toast.
test('Domains: a confirmed delete is followed step by step, by reads only, until it is done', async () => {
  // alpha.134: the answer names what stays; the end of the window says it.
  const pendingBody = {
    status: 'deletion_pending', stage: 'dns_cleanup', reason: 'remote_dns_removal_confirming',
    kept: { databases: [{ id: 7, name: 'shop_db', engine: 'mariadb' }], backups: { path: '/var/backups/celikpanel/subscriptions/1/domains/4', files: 2, bytes: 4096, remove_after: '2026-12-14T10:00:00Z' } },
  };
  const live = liveDomains({ domains: [siteRow(4, 'alicelik.com.tr')], zones: [] });
  let statusReads = 0;
  serve({
    ...live.table,
    // alpha.134: the question reads the domain's databases first.
    '/api/v1/domains/4/databases': () => Response.json({ databases: [{ id: 7, name: 'shop_db', engine: 'MariaDB 10.11' }, { id: 8, name: 'blog_db', engine: 'MariaDB 10.11' }] }),
    '/api/v1/domains/4/deletion-status': () => {
      statusReads++;
      if (statusReads < 2) return Response.json(pendingBody);
      live.state.domains = [];
      return Response.json({ error: 'no such domain' }, { status: 404 });
    },
  }, 'admin', {
    '/api/v1/domains/4': () => {
      live.state.domains = [{ ...siteRow(4, 'alicelik.com.tr'), status: 'pending' }];
      return Response.json(pendingBody, { status: 202 });
    },
  });
  Object.assign(globalThis.window, { setTimeout, clearTimeout });
  globalThis.operationSteps = [];
  globalThis.operationEnds = [];
  const asked = [];
  try {
    await mount(Domains);
    let question = null;
    globalThis.confirm = (message, request) => { asked.push([request.title, message, request.tone, request.progressTitle]); question = request; return true; };
    await openRowMenu('alicelik.com.tr');
    await press(rowItem('delete'));
    await act(async () => { await settled(); await settled(); });
    assert.deepEqual(asked, [['domains.deleteTitle', 'domains.deleteWhat', 'danger', 'domains.deletingTitle']], 'the question does not name the domain, what goes and what goes');
    // alpha.133: what goes and what stays, as the server's deletion does it,
    // and the name typed before Delete turns on. alpha.134: the databases
    // are one choice, off at first, naming them.
    assert.deepEqual(question.lost, ['domains.delete.lost.site', 'domains.delete.lost.mail', 'domains.delete.lost.dns', 'domains.delete.lost.schedule']);
    assert.deepEqual(question.kept, ['domains.delete.kept.backups', 'domains.delete.kept.mail', 'domains.delete.kept.dns']);
    // Ticked, each database's data goes (with the users the Databases page
    // would remove; these two have none recorded).
    // alpha.135: the choice first, with the sentence that changes with it.
    assert.deepEqual(question.option, { label: 'domains.delete.databasesOption', first: true, note: { off: 'domains.delete.databasesStay', on: 'domains.delete.databasesGo' }, lost: ['databases.delete.lostData', 'databases.delete.lostData'] });
    assert.deepEqual(question.typedName, { value: 'alicelik.com.tr', label: 'domains.delete.typeName', ignoreCase: true }, 'deleting a domain does not ask for its name');
    const deletes = calls.filter((call) => call.method === 'DELETE');
    assert.equal(deletes.length, 1, 'more than one DELETE was sent');
    assert.equal(deletes[0].url, '/api/v1/domains/4?databases=keep', 'the untouched choice did not keep the databases');
    const shown = globalThis.operationSteps.map((steps) => steps.map((step) => `${step.id}=${step.state}`).join(' '));
    assert.equal(shown[0], 'request=running finish=pending');
    assert.ok(shown.includes('mail=done site=done databases=done dns=waiting certificates=pending finish=pending'), `the DNS step did not wait: ${shown.join(' | ')}`);
    assert.equal(shown.at(-1), 'mail=done site=done databases=done dns=done certificates=done finish=done');
    const waiting = globalThis.operationSteps.flat().find((step) => step.state === 'waiting');
    assert.equal(waiting.note, 'domains.step.note.confirming', 'the waiting step does not say for what');
    assert.deepEqual(globalThis.operationEnds.map((end) => end.state), ['done']);
    // What stays is said at the end, with the administrator's folder.
    // alpha.135: the heading says it is deleted; what stayed in rows; the
    // administrator's folders under a closed Details.
    const end = globalThis.operationEnds[0];
    assert.equal(end.title, 'domains.deleted');
    assert.deepEqual(end.kept, { title: 'domains.deleted.keptTitle', rows: ['domains.deleted.row.databases', 'domains.deleted.row.backups', 'domains.deleted.row.holdingAdmin'] });
    assert.deepEqual(end.details, { summary: 'domains.deleted.detailsTitle', lines: ['domains.deleted.detail.backups'] });
    assert.deepEqual(globalThis.currentTest.toasts, [], 'a toast repeated what the window says');
    assert.ok(!has('alicelik.com.tr'), 'the deleted domain stayed in the list');
  } finally {
    delete globalThis.operationSteps;
    delete globalThis.operationEnds;
    await cleanup();
  }
});

// alpha.134: a deletion that stopped at a step only the server's
// administrator can fix tells anybody else whom to ask, never a server
// command; its retry repeats the databases choice it was accepted with,
// says it, offers no box and sends no new choice.
test('Domains: a stopped deletion says whom to ask, and its retry repeats the accepted databases choice', async () => {
  const pendingRow = { ...domainRow, id: 9, domain_name: 'leaving.example', status: 'pending' };
  for (const role of ['admin', 'customer']) {
    const live = liveDomains({ domains: [pendingRow], zones: [] });
    serve({
      ...live.table,
      '/api/v1/domains/9/deletion-status': json({ status: 'failed', stage: 'site_cleanup', reason: 'site_cleanup_failed', error_line: 'scheduled tasks', databases: 'delete' }),
    }, role, {
      '/api/v1/domains/9': () => { live.state.domains = []; return Response.json({ status: 'deleted', domain: 'leaving.example' }); },
    });
    globalThis.operationSteps = [];
    globalThis.operationEnds = [];
    try {
      await mount(Domains);
      assert.equal(has('domains.deletion.stoppedAskAdmin'), role === 'customer', `${role}: whom to ask`);
      assert.ok(!has('journalctl') && !has('site_cleanup'), `${role}: a command or a code on screen`);
      let question = null;
      globalThis.confirm = (_message, request) => { question = request; return true; };
      await openRowMenu('leaving.example');
      await press(rowItem('delete'));
      await act(async () => { await settled(); await settled(); });
      assert.equal(question.message, 'domains.deleteWhat domains.delete.retryDelete', `${role}: the retry does not say the accepted choice`);
      assert.equal(question.option, undefined, `${role}: the retry offered the choice again`);
      // alpha.169 lab (F20): the retry reads the databases only to know
      // whether the domain has any; it offers no choice and sends none.
      const deletes = calls.filter((call) => call.method === 'DELETE');
      assert.deepEqual(deletes.map((call) => call.url), ['/api/v1/domains/9'], `${role}: the retry sent a choice`);
      assert.deepEqual(globalThis.operationEnds.map((end) => end.state), ['done']);
    } finally {
      delete globalThis.operationSteps;
      delete globalThis.operationEnds;
      await cleanup();
    }
  }
});

// alpha.169 lab (F20): the sentences of a stopped deletion name "Retry this
// deletion"; the row of a domain whose deletion was started and waits offers
// exactly that item (in place of "Delete…"), and it opens the same window,
// which says that the deletion continues. Every other row keeps "Delete…".
test('Domains: the row of a waiting deletion offers Retry this deletion, every other row Delete', async () => {
  const words = (node) => JSON.stringify(node.findAll(() => true).flatMap((n) => n.children.filter((c) => typeof c === 'string')));
  for (const [status, want, other] of [
    ['active', 'domains.action.delete', 'domains.retryDeletion'],
    ['suspended', 'domains.action.delete', 'domains.retryDeletion'],
    ['pending', 'domains.retryDeletion', 'domains.action.delete'],
  ]) {
    const row = { ...domainRow, id: 9, domain_name: 'leaving.example', status };
    const live = liveDomains({ domains: [row], zones: [] });
    serve({
      ...live.table,
      '/api/v1/domains/9/deletion-status': status === 'pending'
        ? json({ status: 'failed', stage: 'site_cleanup', reason: 'site_cleanup_failed', error_line: 'scheduled tasks', databases: 'keep' })
        : () => new Response(null, { status: 204 }),
    }, 'customer', {
      '/api/v1/domains/9': () => { live.state.domains = []; return Response.json({ status: 'deleted', domain: 'leaving.example' }); },
    });
    globalThis.operationSteps = [];
    globalThis.operationEnds = [];
    try {
      await mount(Domains);
      await openRowMenu('leaving.example');
      const item = rowItem('delete');
      assert.ok(item, `${status}: no delete item`);
      assert.ok(words(item).includes(`"${want}"`) && !words(item).includes(`"${other}"`), `${status}: the row's item is ${words(item)}`);
      assert.notEqual(item.props['aria-disabled'], true, `${status}: the item is off`);
      let question = null;
      globalThis.confirm = (_message, request) => { question = request; return true; };
      await press(item);
      await act(async () => { await settled(); await settled(); });
      // The same window: a waiting deletion's question says that it continues.
      assert.equal(question.title, 'domains.deleteTitle', `${status}: another window`);
      assert.equal(question.message.includes('domains.delete.retry'), status === 'pending', `${status}: ${question.message}`);
    } finally {
      delete globalThis.operationSteps;
      delete globalThis.operationEnds;
      await cleanup();
    }
  }
});

// D-053 review S6 (14 December 2026): a deletion stopped at a program of the
// site's account that could not be ended. The administrator reads the account
// the answer names and what to look at; a detail that is not an account's
// name is not read; anybody else reads whom to ask.
test('Domains: a deletion stopped at a program of the site account names the account to the administrator only', async () => {
  const pendingRow = { ...domainRow, id: 9, domain_name: 'leaving.example', status: 'pending' };
  for (const [role, detail, want] of [
    ['admin', 'leaving_example', 'err.DOMAIN_DELETION_FAILED.site_processes_left'],
    ['admin', '../etc', 'err.DOMAIN_DELETION_FAILED.site_cleanup_failed'],
    ['customer', 'leaving_example', 'domains.deletion.stoppedAskAdmin'],
  ]) {
    // The sentence that needs the account is used only when the account came.
    const other = want.endsWith('site_processes_left') ? 'err.DOMAIN_DELETION_FAILED.site_cleanup_failed' : 'err.DOMAIN_DELETION_FAILED.site_processes_left';
    const live = liveDomains({ domains: [pendingRow], zones: [] });
    serve({
      ...live.table,
      '/api/v1/domains/9/deletion-status': json({ status: 'failed', stage: 'site_cleanup', reason: 'site_processes_left', detail, error_line: 'site processes', databases: 'keep' }),
    }, role, {});
    try {
      await mount(Domains);
      assert.ok(has(want) && !has(other), `${role} ${detail}: ${want}`);
      if (role === 'customer') assert.ok(!has('pkill') && !has('site_processes_left') && !has('leaving_example'), 'a command or an account on a customer screen');
    } finally {
      await cleanup();
    }
  }
});

// Review SF6 (14 December 2026): a deletion that stopped before the website
// because another task of the site still ran. Anybody who deletes reads that
// it waits for that task and goes on with "Retry this deletion"; only the
// administrator reads the way out of a task that hangs.
test('Domains: a deletion stopped while another task of the site runs tells everybody to wait, the administrator also the way out', async () => {
  const pendingRow = { ...domainRow, id: 9, domain_name: 'leaving.example', status: 'pending' };
  for (const [role, want, other] of [
    ['admin', 'err.DOMAIN_DELETION_FAILED.site_step_running_admin', 'err.DOMAIN_DELETION_FAILED.site_step_running'],
    ['customer', 'err.DOMAIN_DELETION_FAILED.site_step_running', 'err.DOMAIN_DELETION_FAILED.site_step_running_admin'],
  ]) {
    const live = liveDomains({ domains: [pendingRow], zones: [] });
    serve({
      ...live.table,
      '/api/v1/domains/9/deletion-status': json({ status: 'failed', stage: 'site_cleanup', reason: 'site_step_running', error_line: 'a step runs', databases: 'keep' }),
    }, role, {});
    try {
      await mount(Domains);
      // The key of one form is the start of the other's: compare whole keys.
      const exact = (key) => text().includes(`"${key}"`);
      assert.ok(exact(want) && !exact(other) && !has('domains.deletion.stoppedAskAdmin'), `${role}: ${want}`);
    } finally {
      await cleanup();
    }
  }
});

// alpha.133 review (S2): the deletion window follows what the server says
// happens next. Only while CelikPanel re-checks by itself does it say that
// nobody needs to act and that it continues alone; stuck and unresolved name
// the administrator, and the window points to the banner's Details.
test('Domains: the deletion window says who acts from the server\u2019s follow-up', async () => {
  const cases = [
    { body: { reason: 'dns_peer_proof_timeout', follow_up: 'automatic' }, subtitle: 'domains.step.rechecksAlone',
      has: ['domains.deletionGuide.who.nobody', 'domains.step.continuesAlone'], not: ['domains.deletionGuide.who.youAdministrator'] },
    { body: { reason: 'dns_peer_proof_timeout', follow_up: 'stuck' }, subtitle: undefined,
      has: ['domains.deletionGuide.who.youAdministrator', 'domains.deletionGuide.proofTimeout.stuckNext', 'domains.deletionGuide.then.stuck'],
      not: ['domains.deletionGuide.who.nobody', 'domains.step.continuesAlone'] },
    { body: { reason: 'dns_peer_journal_unresolved', follow_up: 'person' }, subtitle: undefined,
      has: ['domains.deletionGuide.journalUnresolved.nextWindow', 'domains.deletionGuide.then.person'],
      not: ['domains.deletionGuide.who.nobody', 'domains.step.continuesAlone', 'journalctl'] },
  ];
  for (const { body, subtitle, has: wanted, not } of cases) {
    const pendingBody = { status: 'deletion_pending', stage: 'dns_cleanup', ...body };
    const live = liveDomains({ domains: [siteRow(4, 'alicelik.com.tr')], zones: [] });
    serve({ ...live.table, '/api/v1/domains/4/deletion-status': () => Response.json(pendingBody) }, 'admin', {
      '/api/v1/domains/4': () => {
        live.state.domains = [{ ...siteRow(4, 'alicelik.com.tr'), status: 'pending' }];
        return Response.json(pendingBody, { status: 202 });
      },
    });
    Object.assign(globalThis.window, { setTimeout, clearTimeout });
    globalThis.operationSteps = [];
    globalThis.operationEnds = [];
    try {
      await mount(Domains);
      globalThis.confirm = () => true;
      await openRowMenu('alicelik.com.tr');
      await press(rowItem('delete'));
      await act(async () => { await settled(); await settled(); });
      const end = globalThis.operationEnds.at(-1);
      assert.ok(end, `${body.follow_up}: the window did not end`);
      assert.equal(end.state, 'blocked', body.follow_up);
      assert.equal(end.subtitle, subtitle, `${body.follow_up}: subtitle`);
      for (const key of wanted) assert.ok(end.reason.includes(key), `${body.follow_up}: lacks ${key}: ${end.reason}`);
      for (const key of not) assert.ok(!end.reason.includes(key), `${body.follow_up}: says ${key}: ${end.reason}`);
      if (body.follow_up !== 'automatic') {
        const waiting = globalThis.operationSteps.flat().filter((step) => step.state === 'waiting').at(-1);
        assert.equal(waiting?.note, 'domains.deletionGuide.stepNote.person', `${body.follow_up}: the step does not say who it waits for`);
      }
    } finally {
      delete globalThis.operationSteps;
      delete globalThis.operationEnds;
      await cleanup();
    }
  }
});

// After a reload the page follows the deletion that is still running in the
// same locked window; the row says "Being deleted" and offers no second
// delete, from the row, the selection or a re-press.
test('Domains: a deletion still running after a reload is followed again and never sent twice', async () => {
  const pendingBody = { status: 'deletion_pending', stage: 'dns_cleanup', reason: 'remote_dns_removal_confirming' };
  const live = liveDomains({ domains: [{ ...siteRow(4, 'alicelik.com.tr'), status: 'pending' }], zones: [] });
  serve({ ...live.table, '/api/v1/domains/4/deletion-status': () => Response.json(pendingBody) });
  Object.assign(globalThis.window, { setTimeout, clearTimeout });
  globalThis.operationSteps = [];
  const asked = [];
  try {
    await mount(Domains);
    globalThis.confirm = (message) => { asked.push(message); return true; };
    await act(async () => { await settled(); await settled(); await settled(); });
    assert.ok(globalThis.operationSteps.some((steps) => steps.some((step) => step.id === 'dns' && step.state === 'waiting')), 'the running deletion was not followed again');
    assert.ok(has('domains.beingDeletedLine'), 'the waiting deletion is not said in one line');
    assert.ok(!has('domains.deletionReason.remote_dns_removal_confirming'), 'the long waiting text is still shown');
    assert.ok(has('domains.status.beingDeleted'), 'the row does not say it is being deleted');
    await openRowMenu('alicelik.com.tr');
    const again = rowItem('delete');
    assert.equal(again.props['aria-disabled'], true, 'the row still offers delete');
    assert.ok(has('domains.status.beingDeleted'), 'the menu does not say why Delete is off');
    await press(again);
    assert.equal(rowButton('manage')[0].props.disabled, true, 'a domain being deleted can still be opened for changes');
    const box = tree.root.findAll((node) => node.type === 'input' && node.props.type === 'checkbox').at(-1);
    assert.equal(box.props.disabled, true, 'a domain being deleted can still be selected for Remove');
    assert.equal(calls.filter((call) => call.method === 'DELETE').length, 0, 'a DELETE was sent');
    assert.equal(asked.length, 0, 'a question was asked');
    assert.deepEqual(globalThis.currentTest.toasts, []);
  } finally {
    delete globalThis.operationSteps;
    await cleanup();
  }
});

test('Databases with no engine: an administrator is sent to Components; anyone else is told their provider offers none', async () => {
  for (const role of ['admin', 'reseller', 'customer']) {
    serve({ '/api/v1/databases/visible': json(visibleAnswer({ databases: [], engines: [{ engine: 'mariadb', installed: false, running: false }] })) }, role);
    try {
      await mount(DatabasesPage);
      assert.equal(has('databases.noEngine.title'), role === 'admin', role);
      assert.equal(buttons('databases.openComponents').length, role === 'admin' ? 1 : 0, role);
      assert.equal(has('databases.noEngine.tenant'), role !== 'admin', role);
      assert.equal(buttons('databases.addDatabase').length, 0, `${role}: nothing can be added without an engine`);
    } finally {
      await cleanup();
    }
  }
});

// alpha.126: "Problems now" (Monitoring stage 1, D-024). Each problem says
// what is wrong and offers its one next action; Start sends one request and
// the list reads again; what could not be checked is said, never drawn as
// "no problem"; a list that cannot be read is not "no problem" either; the
// Dashboard's quiet copy shows nothing unless there is a problem to act on.
const ProblemsNowList = await load('ProblemsNow');
const stopped = {
  key: 'service:nginx', kind: 'service_stopped', severity: 'critical', actor: 'administrator',
  subject: 'nginx', name: 'Nginx', unit: 'nginx', value: 0, observed_at: '2026-10-09T00:03:00Z',
  action: { kind: 'start_service', to: '/components/nginx' },
};
const diskFull = {
  key: 'disk:/', kind: 'disk_full', severity: 'warning', actor: 'server_owner', subject: '/', value: 88,
  action: { kind: 'open', to: '/domains' },
};

test('Problems now: a stopped service is started with one request and the list reads again', async () => {
  let polls = 0;
  serve({
    '/api/v1/metrics/problems': () => Response.json({ checked_at: '', problems: polls++ === 0 ? [stopped, diskFull] : [diskFull], unknown: [] }),
  }, 'admin', { '/api/v1/service/action': () => Response.json({ success: true }) });
  try {
    await mount(ProblemsNowList);
    assert.ok(has('pnow.service_stopped.title') && has('pnow.service_stopped.body') && has('pnow.disk_full.body'));
    const [start] = buttons('pnow.service_stopped.action');
    assert.ok(start, 'no Start beside the stopped service');
    await press(start);
    const posts = calls.filter((call) => call.method === 'POST');
    assert.equal(posts.length, 1);
    assert.deepEqual(JSON.parse(posts[0].body), { name: 'nginx', action: 'start' });
    assert.equal(reads('/api/v1/metrics/problems'), 2, 'the list did not read again after Start');
    assert.ok(!has('pnow.service_stopped.title'), 'the started service stayed listed');
    assert.ok(has('pnow.disk_full.title'));
  } finally {
    await cleanup();
  }
});

test('Problems now (R4a, second boundary review B-1, fourth fix round N3): one line per site and port; no line of any kind carries a Copy control or a command, whatever the answer claims; the owner\'s entry in words with the account number; no press; an "off" line offers Turn on again', async () => {
  // An answer that still says "offer" (an earlier panel's field) changes nothing.
  const line = (port, way, reason, offer, extra = {}) => ({
    key: `reach_seen:shop_test:${way}:${port}`, kind: 'reach_seen', severity: 'warning', actor: 'administrator', subject: 'shop.test',
    name: '/etc/celikpanel-reach/allow.nft', value: 1012, port, way, reason, offer, action: { kind: 'none' }, ...extra,
  });
  const lines = [
    line(25, 'refused', 'closed', false),
    line(6379, 'refused', 'closed', true),
    line(21000, 'refused', 'site', false, { holder: 'other.test' }),
    line(8891, 'dropped', 'service', false),
    line(9200, 'refused', 'nothing', true),
    line(4000, 'dropped', 'nothing', true),
    line(9400, 'refused', 'account', true),
    line(9500, 'dropped', 'unproven', true),
    line(1923, 'refused', 'service', true),
  ];
  const scan = {
    key: 'reach_seen_scan:probe_test', kind: 'reach_seen_scan', severity: 'warning', actor: 'administrator', subject: 'probe.test',
    value: 14, ports: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10], action: { kind: 'none' },
  };
  const off = { key: 'reach_turned_off', kind: 'reach_turned_off', severity: 'warning', actor: 'server_owner', name: 'unit_removed', value: 0, action: { kind: 'turn_on_reach' } };
  const wrong = { ...line(7000, 'refused', 'nothing', true), key: 'reach_seen:x', port: '7000' };
  const bundled = { ...line(7001, 'refused', 'nothing', true), key: 'reach_seen:y', port: undefined, ports: [7001, 7002] };
  serve({ '/api/v1/metrics/problems': () => Response.json({ checked_at: '', problems: [...lines, scan, off, wrong, bundled], unknown: [] }) });
  try {
    await mount(ProblemsNowList);
    assert.ok(has('pnow.reach_seen.title') && has('pnow.reach_seen.title_dropped') && has('pnow.reach_seen.mail'));
    for (const kind of ['closed', 'site', 'service', 'account', 'nothing', 'unproven']) assert.ok(has(`pnow.reach_seen.kind_${kind}`), kind);
    // No Copy control and no command in any line (fourth fix round, N3).
    assert.equal(tree.root.findAll((node) => typeof node.type === 'string' && (node.props['data-copy-command'] !== undefined || node.props['data-reach-seen-offer'] !== undefined)).length, 0, 'a Copy control in a reach line');
    for (const word of ['add element', 'owner_allow', 'owner_listen {', 'sudo', 'nft -f']) assert.ok(!has(word), `a reach line carries ${word}`);
    assert.equal(hostButtons().filter((node) => labelOf(node).includes('copy') || labelOf(node).includes('Copy')).length, 0, 'a Copy button');
    // The owner's entry in words, with the site's account number, only where the port is not closed on purpose.
    const owners = tree.root.findAll((node) => typeof node.type === 'string' && node.props['data-reach-seen-owner'] !== undefined);
    assert.equal(owners.length, 6, 'the owner\'s entry is said for site, service (twice), nothing (twice) and account, never for closed or unproven');
    assert.ok(has('pnow.reach_seen.owner_reach') && has('pnow.reach_seen.owner_listen'));
    assert.ok(has('pnow.reach_seen_scan.title') && has('pnow.reach_seen_scan.body'), 'the scan line');
    assert.ok(has('pnow.reach_turned_off.body_removed') && buttons('pnow.reach_turned_off.action').length === 1);
    assert.equal(buttons('pnow.reach_seen').length, 0, 'a line that only tells has no press');
    assert.equal(tree.root.findAll((node) => typeof node.type === 'string' && node.props['data-reach-seen-port'] !== undefined).length, lines.length, 'a line of another shape is left out');
  } finally {
    await cleanup();
  }
});

test('Problems now (R4a fifth fix round, S-5): a site refused while the list was full has its line without ports; the nearly full list is ONE line naming the site holding most; neither offers a press or a command', async () => {
  const unlisted = { key: 'reach_seen:shop_test:unlisted', kind: 'reach_seen', severity: 'warning', actor: 'administrator', subject: 'shop.test', value: 1012, way: 'refused', reason: 'unlisted', action: { kind: 'none' } };
  const full = { key: 'reach_seen_full', kind: 'reach_seen_full', severity: 'warning', actor: 'administrator', subject: 'app.test', value: 3685, name: '3687', action: { kind: 'none' } };
  // Shapes that are not these lines are left out.
  const unlistedWithPort = { ...unlisted, key: 'reach_seen:x', port: 6379 };
  const unlistedDropped = { ...unlisted, key: 'reach_seen:y', way: 'dropped' };
  const fullNoCount = { ...full, key: 'reach_seen_full:z', name: 'all of it' };
  serve({ '/api/v1/metrics/problems': () => Response.json({ checked_at: '', problems: [unlisted, full, unlistedWithPort, unlistedDropped, fullNoCount], unknown: [] }) });
  try {
    await mount(ProblemsNowList);
    assert.ok(has('pnow.reach_seen.title_unlisted') && has('pnow.reach_seen.unlisted') && has('pnow.reach_seen.leaves_unlisted'));
    assert.ok(!has('"pnow.reach_seen.title"') && !has('pnow.reach_seen.refused') && !has('pnow.reach_seen.kind_'), 'an unlisted line names no port');
    assert.equal(tree.root.findAll((node) => typeof node.type === 'string' && node.props['data-reach-seen-kind'] === 'unlisted').length, 1, 'one unlisted line');
    assert.ok(has('pnow.reach_seen_full.title') && has('pnow.reach_seen_full.body'));
    assert.equal(tree.root.findAll((node) => typeof node.type === 'string' && node.props['data-reach-seen-owner'] !== undefined).length, 0);
    assert.equal(buttons('pnow.reach_seen').length, 0, 'a line that only tells has no press');
    for (const word of ['sudo', 'nft ', 'add element']) assert.ok(!has(word), word);
  } finally {
    await cleanup();
  }
});

test('Problems now (R4a fifth fix round, S-2): the local port range line is shown with its numbers and no press; a line of another shape is left out', async () => {
  const low = { key: 'reach_local_range_low', kind: 'reach_local_range_low', severity: 'warning', actor: 'server_owner', subject: '11211, 11332, 11333, 11334', value: 10000, ports: [11211, 11332, 11333, 11334], name: '11334', action: { kind: 'none' } };
  for (const [problems, shown] of [[[low], true], [[{ ...low, ports: [] }], false], [[{ ...low, name: '11334; reboot' }], false], [[{ ...low, value: 0 }], false]]) {
    serve({ '/api/v1/metrics/problems': () => Response.json({ checked_at: '', problems, unknown: [] }) });
    try {
      await mount(ProblemsNowList);
      assert.equal(has('pnow.reach_local_range_low.title') && has('pnow.reach_local_range_low.body'), shown, JSON.stringify(problems[0]));
      assert.equal(buttons('pnow.reach_local_range_low').length, 0, 'a line that only tells has no press');
    } finally {
      await cleanup();
    }
  }
});

test('Problems now (R4a fix round 8): a table not in place with no error known is shown with its words and one Try again', async () => {
  const absent = { key: 'reach_not_in_place', kind: 'reach_not_in_place', severity: 'warning', actor: 'administrator', value: 0, action: { kind: 'retry_reach' } };
  serve({ '/api/v1/metrics/problems': () => Response.json({ checked_at: '', problems: [absent], unknown: [] }) });
  try {
    await mount(ProblemsNowList);
    assert.ok(has('pnow.reach_not_in_place.title') && has('pnow.reach_not_in_place.body'));
    const presses = buttons('pnow.reach_not_in_place.action');
    assert.equal(presses.length, 1, 'one Try again');
    assert.equal(presses[0].props['data-problem-retry-reach'], 'retry_reach');
    assert.ok(!has('pnow.none'), 'the line is not "no problem"');
  } finally {
    await cleanup();
  }
});

test('Problems now: unknown is never "no problem", and the quiet copy shows only problems', async () => {
  serve({ '/api/v1/metrics/problems': json({ checked_at: '', problems: [], unknown: [{ source: 'mail_queue', reason: 'checking' }] }) });
  try {
    await mount(ProblemsNowList);
    assert.ok(has('pnow.notChecked') && !has('pnow.none'));
  } finally {
    await cleanup();
  }
  for (const [name, answer] of Object.entries(failures).filter(([name]) => name !== 'still on its way')) {
    serve({ '/api/v1/metrics/problems': answer });
    try {
      await mount(ProblemsNowList);
      assert.ok(has('pnow.failed') && !has('pnow.none'), name);
    } finally {
      await cleanup();
    }
  }
  serve({ '/api/v1/metrics/problems': json({ checked_at: '', problems: [], unknown: [] }) });
  try {
    await mount(ProblemsNowList);
    assert.ok(has('pnow.none'));
  } finally {
    await cleanup();
  }
  for (const body of [{ problems: [], unknown: [] }, { problems: [stopped], unknown: [{ source: 'mail_queue', reason: 'checking' }] }]) {
    serve({ '/api/v1/metrics/problems': json({ checked_at: '', ...body }) });
    try {
      await mount(ProblemsNowList, { quiet: true, omit: ['service_stopped'] });
      assert.equal(tree.toJSON(), null, 'the Dashboard showed a line with nothing to act on');
    } finally {
      await cleanup();
    }
  }
  serve({ '/api/v1/metrics/problems': json({ checked_at: '', problems: [stopped, diskFull], unknown: [] }) });
  try {
    await mount(ProblemsNowList, { quiet: true, omit: ['service_stopped'] });
    assert.ok(has('pnow.disk_full.title') && !has('pnow.service_stopped.title'));
  } finally {
    await cleanup();
  }
});

// alpha.135: what deletions left, kept 30 days. One list, always open, with
// the total at its top; each row Delete now… (and Download for backups);
// Delete all now… lists everything in the panel's own window and deletes
// each as its own step; the list reads itself again after.
test('Maintenance: what deletions left says its total and deletes one or all, each with its own step', async () => {
  const items = [
    { id: 'mail.domain-2-6e7ceffb7e3cb3a1', kind: 'mail', domain: 'shop.example', domain_id: 2, bytes: 12288, deleted_at: '2026-11-14T10:00:00Z', remove_after: '2026-12-14T10:00:00Z', adopted: true, path: '/var/mail/vhosts/.celikpanel-quarantine/domain-2-6e7ceffb7e3cb3a1', state: 'kept' },
    { id: 'backups.s2-d2', kind: 'backups', domain: 'shop.example', domain_id: 2, bytes: 52428800, files: 3, deleted_at: '2026-11-14T10:00:00Z', remove_after: '2026-12-14T10:00:00Z', state: 'failed', failure: { kind: 'failed', line: 'permission denied', at: '2026-12-14T10:00:00Z' }, next_try_at: '2026-12-14T11:00:00Z' },
  ];
  const removed = [];
  serve({
    '/api/v1/maintenance/deletion-holding': () => Response.json({ items: items.filter((item) => !removed.includes(item.id)), summary: { count: 2, bytes: 52441088, earliest_remove_after: '2026-12-14T10:00:00Z' } }),
    '/api/v1/maintenance/deletion-holding/backups.s2-d2/backups': () => Response.json({ backups: [{ name: 'backup-full-20261110.tar.gz', size: 52428800 }] }),
  }, 'admin', {
    '/api/v1/maintenance/deletion-holding/mail.domain-2-6e7ceffb7e3cb3a1': () => { removed.push('mail.domain-2-6e7ceffb7e3cb3a1'); return Response.json({ status: 'removed' }); },
    '/api/v1/maintenance/deletion-holding/backups.s2-d2': () => { removed.push('backups.s2-d2'); return Response.json({ status: 'removed' }); },
  });
  globalThis.operationSteps = [];
  globalThis.operationEnds = [];
  try {
    await mount(DeletionHoldingCard);
    assert.ok(has('holding.summary') && tree.root.findAll((node) => node.props['data-holding-item'] !== undefined && node.type === 'li').length === 2);
    assert.ok(has('holding.state.failed'), 'a failed removal is not said');
    const details = tree.root.findAll((node) => node.type === 'details');
    assert.ok(details.length === 2 && details.every((node) => !node.props.open), 'the folders are not under closed Details');
    // Download lists the backup files with their links.
    await press(rowButton('download')[0]);
    assert.equal(reads('/api/v1/maintenance/deletion-holding/backups.s2-d2/backups'), 1);
    assert.ok(tree.root.findAll((node) => node.type === 'a' && String(node.props.href).includes('/download?name=backup-full-20261110.tar.gz')).length === 1);
    // Delete now… on one row: one question, one DELETE, the list read again.
    const before = reads('/api/v1/maintenance/deletion-holding');
    await press(rowButton('remove')[0]);
    await act(async () => { await settled(); await settled(); });
    assert.deepEqual(calls.filter((call) => call.method === 'DELETE').map((call) => call.url), ['/api/v1/maintenance/deletion-holding/mail.domain-2-6e7ceffb7e3cb3a1']);
    assert.ok(reads('/api/v1/maintenance/deletion-holding') > before, 'the list did not read itself again');
    // Delete all now…: the rest, each its own step.
    await press(hostButtons().find((node) => node.props['data-holding-remove-all'] !== undefined));
    await act(async () => { await settled(); await settled(); });
    assert.deepEqual(calls.filter((call) => call.method === 'DELETE').map((call) => call.url).slice(1), ['/api/v1/maintenance/deletion-holding/backups.s2-d2']);
    assert.deepEqual(globalThis.operationEnds.map((end) => end.state), ['done', 'done']);
    assert.ok(has('holding.empty'), 'the emptied list does not say so');
  } finally {
    delete globalThis.operationSteps;
    delete globalThis.operationEnds;
    await cleanup();
  }
});

// alpha.135: a mail folder a mailbox deleted before alpha.135 left in its
// domain's live mail folder is in the same list, with one action, "Keep 30
// days…": the panel's own question, one POST with the address, the list read
// again; it is never in "Delete all now…". Held, it says it was left by an
// earlier deletion. A list of them that could not be read is said as such.
test('Maintenance: mail left in a live domain folder is kept 30 days only when asked', async () => {
  const held = { id: 'mail.left-7-0123456789abcdef', kind: 'mail', domain: 'example.com', domain_id: 7, mailbox: 'old@example.com', bytes: 3072, deleted_at: '2026-11-14T10:00:00Z', remove_after: '2026-12-14T10:00:00Z', state: 'kept', left: true };
  let moved = false;
  const asked = [];
  serve({
    '/api/v1/maintenance/deletion-holding': () => Response.json(moved
      ? { items: [held], summary: { count: 1, bytes: 3072, earliest_remove_after: held.remove_after }, left: [] }
      : { items: [], summary: { count: 0, bytes: 0 }, left: [{ address: 'old@example.com', domain: 'example.com', domain_id: 7, bytes: 3072, path: '/var/mail/vhosts/example.com/old' }] }),
  }, 'admin', {
    '/api/v1/maintenance/deletion-holding/left': (options) => { moved = true; asked.push(JSON.parse(options.body)); return Response.json({ status: 'held', held: { bytes: 3072, remove_after: held.remove_after } }); },
  });
  globalThis.confirm = (message, request) => { asked.push(request.confirmLabel); return true; };
  globalThis.operationEnds = [];
  try {
    await mount(DeletionHoldingCard);
    assert.equal(tree.root.findAll((node) => node.type === 'li' && node.props['data-holding-left'] === 'old@example.com').length, 1);
    assert.ok(has('holding.left.row'), 'the row does not say why it matters');
    assert.equal(hostButtons().filter((node) => node.props['data-holding-remove-all'] !== undefined).length, 0, 'Delete all now… is offered for what is not held');
    assert.equal(calls.filter((call) => call.method !== 'GET').length, 0, 'reading the list moved something');
    await press(rowButton('hold')[0]);
    await act(async () => { await settled(); await settled(); });
    assert.deepEqual(asked, ['holding.left.confirm', { address: 'old@example.com' }]);
    assert.deepEqual(calls.filter((call) => call.method === 'POST').map((call) => call.url), ['/api/v1/maintenance/deletion-holding/left']);
    assert.deepEqual(globalThis.operationEnds.map((end) => end.state), ['done']);
    assert.ok(tree.root.findAll((node) => node.props['data-holding-left-reason'] !== undefined).length === 1, 'the held item does not say it was left by an earlier deletion');
    assert.equal(tree.root.findAll((node) => node.type === 'li' && node.props['data-holding-left'] !== undefined).length, 0);
  } finally {
    delete globalThis.operationEnds;
    await cleanup();
  }
  serve({ '/api/v1/maintenance/deletion-holding': () => Response.json({ items: [], summary: { count: 0, bytes: 0 }, left: [], left_unknown: true }) });
  try {
    await mount(DeletionHoldingCard);
    assert.ok(has('holding.empty') && has('holding.left.unknown'));
  } finally {
    await cleanup();
  }
  // alpha.135 integration: a list the server cut at the Agent's limit says so.
  serve({ '/api/v1/maintenance/deletion-holding': () => Response.json({ items: [], summary: { count: 0, bytes: 0 },
    left: [{ address: 'old@example.com', domain: 'example.com', domain_id: 3, bytes: 3 }], left_more: true }) });
  try {
    await mount(DeletionHoldingCard);
    assert.ok(has('holding.left.more'), 'a cut list does not say so');
    assert.equal(tree.root.findAll((node) => node.type === 'li' && node.props['data-holding-left'] !== undefined).length, 1);
  } finally {
    await cleanup();
  }
});
