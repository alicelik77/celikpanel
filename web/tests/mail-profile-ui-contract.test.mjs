import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { englishCatalogue, turkishCatalogue } from './locale-catalogue.mjs';

const operationSource = readFileSync(
  new URL('../src/components/ComponentOperation.tsx', import.meta.url),
  'utf8',
);
const operationOverlaySource = readFileSync(
  new URL('../src/components/OperationOverlay.tsx', import.meta.url),
  'utf8',
);
const serviceSource = readFileSync(
  new URL('../src/components/ServiceList.tsx', import.meta.url),
  'utf8',
);
// The direct mail install dialog is its own module since 17 Dec 2026, fetched when it opens.
// Dogrudan posta kurulum penceresi 17 Aralik 2026'dan beri kendi modulundedir.
const dialogSource = readFileSync(
  new URL('../src/components/MailProfileInstallDialog.tsx', import.meta.url),
  'utf8',
);
const bundlesSource = readFileSync(new URL('../src/lib/readyBundles.ts', import.meta.url), 'utf8');
const stripSource = readFileSync(new URL('../src/components/ReadyBundleStrip.tsx', import.meta.url), 'utf8');
const enSource = englishCatalogue;
const trSource = turkishCatalogue;

async function loadMarkerRuntime() {
  const versionStart = operationSource.indexOf('const OPERATION_RECOVERY_VERSION');
  const versionEnd = operationSource.indexOf('\n', versionStart);
  const profilesStart = operationSource.indexOf('const MAIL_PROFILE_IDS');
  const profilesEnd = operationSource.indexOf('export interface ManagedMailProfile', profilesStart);
  const functionsStart = operationSource.indexOf('function boundedMarkerString(');
  const functionsEnd = operationSource.indexOf('function readStoredRecoveryMarker(', functionsStart);
  assert.ok(versionStart >= 0 && versionEnd > versionStart);
  assert.ok(profilesStart >= 0 && profilesEnd > profilesStart);
  assert.ok(functionsStart >= 0 && functionsEnd > functionsStart);
  const source = [
    operationSource.slice(versionStart, versionEnd),
    operationSource.slice(profilesStart, profilesEnd),
    operationSource.slice(functionsStart, functionsEnd),
  ].join('\n');
  const javascript = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022 },
  }).outputText;
  const url = `data:text/javascript;base64,${Buffer.from(javascript).toString('base64')}`;
  return import(url);
}

test('mail profile snapshots accept only the closed server-defined graph', () => {
  assert.match(operationSource, /MAIL_PROFILE_IDS = \['core-mail', 'webmail', 'protected-mail'\]/);
  assert.match(operationSource, /value\.length !== MAIL_PROFILE_IDS\.length/);
  assert.match(operationSource, /profileIDs\.has\(id\)/);
  assert.match(operationSource, /serviceIDs\.has\(serviceID\)/);
  assert.match(operationSource, /new Set\(profile\.services\)\.size !== profile\.services\.length/);
  assert.match(operationSource, /profile\.available !== \(/);
  assert.match(operationSource, /status === 'blocked'/);
  assert.match(serviceSource, /decodeManagedMailProfiles\(payload\.profiles, serviceIDs\)/);
  assert.match(operationSource, /typeof payload\.dns_identity_ready !== 'boolean'/);
  assert.match(serviceSource, /typeof payload\.dns_identity_ready !== 'boolean'/);
});

test('profile recovery markers are v3 kind-bound with a safe v2 migration', async () => {
  assert.match(operationSource, /OPERATION_RECOVERY_VERSION = 3/);
  assert.match(operationSource, /value\.version !== 2/);
  assert.match(operationSource, /operation\.kind === marker\.operation_kind/);
  assert.match(operationSource, /!isMailProfileID\(serviceID\) \|\| Boolean\(packageName \|\| runtimeVersion\)/);
  assert.match(operationSource, /'\/api\/v1\/service\/profile\/install'/);
  assert.match(operationSource, /profile_id: request\.serviceId/);
  assert.match(operationSource, /profile_id: request\.serviceId,\s+request_id: marker\.request_id,\s+confirmed: true/);
  // R-036. The operator's mail hostname travels with the request that starts
  // the install, and only when there is one.
  assert.match(
    operationSource,
    /\.\.\.\(request\.mailHostname \? \{ mail_hostname: request\.mailHostname \} : \{\}\)/,
  );

  const { createOperationRecoveryMarker, decodeOperationRecoveryMarker } = await loadMarkerRuntime();
  const requestID = 'a'.repeat(32);
  const unknownCall = {
    serviceId: 'unknown-mail',
    name: 'Unknown mail profile',
    operationKind: 'mail_profile_install',
  };
  assert.equal(createOperationRecoveryMarker(unknownCall, 1, requestID), null);

  const unknownV3Marker = {
    version: 3,
    operation_kind: 'mail_profile_install',
    request_id: requestID,
    service_id: 'unknown-mail',
    label: 'Unknown mail profile',
    created_at: 1,
  };
  assert.equal(decodeOperationRecoveryMarker(JSON.stringify(unknownV3Marker)), null);
  assert.equal(
    decodeOperationRecoveryMarker(JSON.stringify({ ...unknownV3Marker, service_id: 'core-mail' }))?.service_id,
    'core-mail',
  );
  assert.equal(
    decodeOperationRecoveryMarker(JSON.stringify({
      ...unknownV3Marker,
      operation_kind: 'service_install',
    }))?.service_id,
    'unknown-mail',
  );
});

test('profile success needs fresh complete state and full operation evidence', () => {
  const start = operationSource.indexOf('function decodeVerifiedMailProfileResult(');
  const end = operationSource.indexOf('function readSessionValue(', start);
  assert.ok(start >= 0 && end > start);
  const proof = operationSource.slice(start, end);
  assert.match(proof, /result\.success !== true/);
  assert.match(proof, /profile\.status !== 'complete'/);
  assert.match(proof, /result\.profile_id !== operation\.service_id/);
  assert.match(proof, /stringArrayMatchesSet\(result\.services, profile\.services\)/);
  assert.match(proof, /stringArrayMatchesSet\(result\.completed_services, profile\.services\)/);
  assert.match(proof, /tls\.fallback_only !== \(tls\.sni_count === 0\)/);
  assert.match(proof, /result\.submission_configured !== true/);
  assert.doesNotMatch(proof, /profile\.warning/);
  assert.match(operationSource, /verifiedProfileResult\?\.fallbackOnly/);
  // alpha.124: the warning is said by the notes fetched when the operation
  // ends, in place of the plain "installed".
  const notesSource = readFileSync(new URL('../src/lib/componentOperationNotes.ts', import.meta.url), 'utf8');
  assert.match(notesSource, /fallbackOnly \? said\(t, 'services\.mailProfiles\.fallbackWarning'/);
  assert.match(operationSource, /installedNotes\(\{ result: next\.result, name: installedName, fallbackOnly,/);
  // A step of a server setup run never raises the warning: the setup issues
  // the mail host certificate after this install and verifies mail TLS itself.
  assert.match(operationSource, /verifiedProfileResult\?\.fallbackOnly && next\.setup_child !== true/);
  // Nor does a fallback that is the trusted mail host certificate.
  assert.match(operationSource, /&& !verifiedProfileResult\.hostCertificateManaged\)/);
  assert.match(proof, /hostCertificateManaged: tls\.host_certificate === 'managed'/);
  assert.match(operationSource, /candidate\.setup_child === true \? \{ setup_child: true \}/);
});

test('the fallback warning states only what the install proves, in both languages', () => {
  for (const [language, catalogue] of [['en', englishCatalogue], ['tr', turkishCatalogue]]) {
    const line = catalogue.split('\n').find((candidate) => candidate.includes("'services.mailProfiles.fallbackWarning'"));
    assert.ok(line, language);
    assert.doesNotMatch(line, /self-signed|kendinden imzal/i, `${language}: the install does not prove the certificate is self-signed`);
  }
});

// alpha.94 (D-034): the mail stack cards became the email strip's ready
// bundles. The intent is kept: the server names each bundle's components,
// the page opens the same mail install dialogue for the chosen profile and
// starts the same kind-bound operation, and only the Panel's closed actions
// are offered.
test('mail bundles use server membership, the profile dialogue and closed actions', () => {
  assert.match(bundlesSource, /const components = stringList\(bundle\.components, serviceIDs\);/);
  // Repair is the mail route's (the profile install proves a mail setup);
  // Verify, a read, the components route's; "partial" is mail only.
  assert.match(bundlesSource, /route === 'mail_profile'\s*\n\s*\? typeof bundle\.profile_id !== 'string' \|\| !MAIL_PROFILE_IDS\.has\(bundle\.profile_id\) \|\| action === 'verify'\s*\n\s*: bundle\.profile_id !== undefined \|\| action === 'repair' \|\| status === 'partial'/);
  assert.match(bundlesSource, /available: \['install'\],\s*\n\s*partial: \['continue'\],\s*\n\s*installed_unverified: \['verify', 'repair', 'none'\],\s*\n\s*installed_verified: \['repair', 'none'\],\s*\n\s*blocked: \['none'\],/);
  assert.match(serviceSource, /const profile = profiles\.find\(\(candidate\) => candidate\.id === bundle\.profile_id\);\s*\n\s*if \(!profile\) return;\s*\n\s*setProfileRepair\(bundle\.action === 'repair'\);\s*\n\s*setProfileFreshInstall\(bundle\.action !== 'repair' && bundleChipState\(bundle, bundles\) === 'available'\);\s*\n\s*openProfilePlan\(profile\);/);
  // A chip that says Install opens the install form (alpha.95 review).
  assert.match(dialogSource, /const mode = repair \? 'repair' : freshInstall \|\| profile\.status === 'available'/);
  // Repair says what it does before it is pressed.
  assert.match(dialogSource, /const mode = repair \? 'repair' :/);
  assert.match(dialogSource, /\{mode === 'repair' && \(/);
  assert.match(dialogSource, /t\('services\.mailProfiles\.plan\.repairHint'\)/);
  assert.equal(enSource.includes("'services.mailProfiles.plan.repairHint': 'Repair completes what is missing and verifies the setup; nothing installed is removed.'"), true);
  assert.equal(trSource.includes("'services.mailProfiles.plan.repairHint': 'Onar, eksik olanı tamamlar ve kurulumu doğrular; kurulu olan kaldırılmaz.'"), true);
  assert.match(serviceSource, /operationKind: 'mail_profile_install'/);
  assert.match(serviceSource, /setProfileTarget\(profile\)/);
  assert.match(stripSource, /if \(bundle\.action_route === 'mail_profile'\) onMail\(bundle\);\s*\n\s*else onComponents\(bundle\);/);
  assert.match(serviceSource, /navigate\('\/dns-infrastructure'\)/);
  // No hard-coded membership in the strip.
  assert.doesNotMatch(stripSource, /\['postfix'|\['dovecot'/);
  // Role and modality are the shared Dialog's since R-059, pinned in
  // dialog-shape-contract.test.mjs. / Rol ve kiplik paylasilan Dialog'undur.
  assert.match(dialogSource, /<Dialog\s+id='mail-profile-confirm'/);
  assert.match(dialogSource, /type='checkbox'/);
  assert.match(dialogSource, /disabled=\{!acknowledged \|\| !hostnameReady\}/);
  assert.match(serviceSource, /\/api\/v1\/service\/candidate\?id=/);
  assert.match(serviceSource, /service\.packages/);
  assert.match(serviceSource, /service\.ports/);
  assert.match(serviceSource, /\{loading \? \(/, 'existing individual service catalogue remains rendered');
});

// R-036. A server that has no fully qualified name is asked for one here,
// with the name the panel derived offered and attributed, and the install is
// blocked until the name is a real FQDN. A server that already carries one is
// told so as a fact and is never renamed.
test('the mail install dialog asks for the mail hostname when the server has none', () => {
  assert.match(operationSource, /export function decodeMailHostnameIdentity/);
  assert.match(operationSource, /export function canonicalMailHostname/);
  assert.match(operationSource, /mail_hostname: MailHostnameIdentity/);
  assert.match(operationSource, /decodeMailHostnameIdentity\(payload\.mail_hostname\)/);
  assert.match(serviceSource, /decodeMailHostnameIdentity\(payload\.mail_hostname\)/);
  assert.match(serviceSource, /mailHostname\?\.source === 'saved'/);
  assert.match(dialogSource, /id='mail-profile-hostname'/);
  assert.match(dialogSource, /aria-describedby='mail-profile-hostname-hint mail-profile-hostname-note'/);
  assert.match(dialogSource, /aria-invalid=\{hostnameInvalid \|\| undefined\}/);
  assert.match(dialogSource, /services\.mailProfiles\.hostname\.settled/);
  assert.match(dialogSource, /services\.mailProfiles\.hostname\.hintUnnamed/);
  assert.match(dialogSource, /services\.mailProfiles\.hostname\.rename/);
  assert.match(dialogSource, /services\.mailProfiles\.hostname\.invalid/);
  assert.match(dialogSource, /hostname\.source\.\$\{suggestionSource\}/);
  assert.match(dialogSource, /suggestionSource && !editingName && canonicalHostname === mailHostname\?\.hostname/);
  assert.match(serviceSource, /mailHostname: chosenHostname/);
  // A saved name is sent only when the owner changed it (2026-10-16).
  assert.match(dialogSource, /const chosenName = nameFixed \? '' : canonicalHostname \?\? '';/);
  assert.match(dialogSource, /onConfirm\(chosenName === savedName \? '' : chosenName\)/);

  for (const key of [
    'services.mailProfiles.hostname.title',
    'services.mailProfiles.hostname.settled',
    'services.mailProfiles.hostname.label',
    'services.mailProfiles.hostname.hint',
    'services.mailProfiles.hostname.hintUnnamed',
    'services.mailProfiles.hostname.placeholder',
    'services.mailProfiles.hostname.invalid',
    'services.mailProfiles.hostname.rename',
    'services.mailProfiles.hostname.source.saved',
    'services.mailProfiles.hostname.source.panel_certificate',
    'services.mailProfiles.hostname.source.dns_identity',
  ]) {
    assert.ok(enSource.includes(`'${key}'`), `${key} missing from EN`);
    assert.ok(trSource.includes(`'${key}'`), `${key} missing from TR`);
  }
});

test('an installed bundle without its proof says so, calmly, and offers Repair (mail) and no Verify (components)', () => {
  // alpha.94: "installed, not verified" replaces "Components running" and
  // the amber "Partially installed" of the old cards. alpha.95: the chip
  // says it with a grey dot and words; its dialogue offers Repair (mail
  // route) or Verify (components route), never both.
  const enUnverified = enSource.match(/'services\.bundles\.chip\.notVerified': '([^']+)'/);
  const trUnverified = trSource.match(/'services\.bundles\.chip\.notVerified': '([^']+)'/);
  assert.equal(enUnverified?.[1], 'not verified');
  assert.equal(trUnverified?.[1], 'doğrulanmadı');
  assert.match(stripSource, /<StatusDot tone='unknown' \/>/);
  assert.match(stripSource, /\{mail && !includedIn && \(\s*\n\s*<Button variant='secondary' icon=\{Wrench\} disabled=\{repairDisabled\} onClick=\{onRepair\}>/);
  // alpha.101: Verify is gone; the page's Rescan reads the components again.
  assert.doesNotMatch(stripSource, /onVerify|verifyHeld|services\.bundles\.verify/);
  for (const key of ['services.mailProfiles.status.partial', 'services.mailProfiles.status.complete', 'services.mailProfiles.profileComponentsNeedRepair']) {
    assert.ok(!enSource.includes(`'${key}':`), `${key} is gone from EN`);
    assert.ok(!trSource.includes(`'${key}':`), `${key} is gone from TR`);
  }
});

test('mail profile copy stays in EN/TR parity', () => {
  const keys = [
    'services.mailProfiles.configureDNS',
    'services.mailProfiles.dnsRequiredShort',
    'services.bundles.label',
    'services.bundles.installed.verified',
    'services.bundles.installed.unverified',
    'services.bundles.chip.notVerified',
    'services.bundles.installed.unverifiedHow',
    'services.bundles.repairEllipsis',
    'services.bundles.continue',
    'services.mailProfiles.fallbackWarning',
    'services.mailProfiles.plan.title.install',
    'services.mailProfiles.plan.title.continue',
    'services.mailProfiles.plan.title.repair',
    'services.mailProfiles.plan.description',
    'services.mailProfiles.plan.component',
    'services.mailProfiles.plan.version',
    'services.mailProfiles.plan.installed',
    'services.mailProfiles.plan.repositoryCandidate',
    'services.mailProfiles.plan.serviceImpact',
    'services.mailProfiles.plan.restarts',
    'services.mailProfiles.plan.noRestarts',
    'services.mailProfiles.plan.firewallImpact',
    'services.mailProfiles.plan.ports',
    'services.mailProfiles.plan.noPorts',
    'services.mailProfiles.plan.tls',
    'services.mailProfiles.plan.partialProgress',
    'services.mailProfiles.plan.acknowledgement',
    'services.mailProfiles.plan.confirm.install',
    'services.mailProfiles.plan.confirm.continue',
    'services.mailProfiles.plan.confirm.repair',
    'err.mail_profile_install_failed',
    'err.mail_profile_confirmation_required',
    'err.mail_profile_server_hostname_invalid',
    'err.mail_profile_dns_identity_not_ready',
  ];
  for (const key of keys) {
    assert.ok(enSource.includes(`'${key}':`), 'missing EN key ' + key);
    assert.ok(trSource.includes(`'${key}':`), 'missing TR key ' + key);
  }
});

test('mail profile terminal errors preserve the safe code for the shared localized banner', () => {
  const start = operationSource.indexOf('function operationError(');
  const end = operationSource.indexOf('function restoredOperation(', start);
  assert.ok(start >= 0 && end > start);
  const transport = operationSource.slice(start, end);
  assert.match(transport, /code: typeof raw\.code === 'string' \? raw\.code : undefined/);
  assert.match(operationSource, /finishFailure\(terminalFailure\)/);
  assert.match(operationSource, /<OperationOverlay\s+failure=\{failure\}/);
  assert.match(operationOverlaySource, /<ErrorBanner error=\{props\.failure\}/);
});

// Bag 1 (16 December 2026): a fresh webmail install takes the newest signed
// release on the pinned line, so the plan names no fixed Roundcube version.
test('the mail plan names no fixed Roundcube version', () => {
  const start = dialogSource.indexOf('const componentVersion = (service: ManagedService) => {');
  const end = dialogSource.indexOf('return (', start);
  assert.ok(start >= 0 && end > start);
  const plan = dialogSource.slice(start, end);
  assert.doesNotMatch(plan, /\d+\.\d+\.\d+/);
  assert.match(plan, /if \(service\.id === 'roundcube'\) return t\('services\.mailProfiles\.plan\.roundcubeNewest'\);/);
  assert.match(enSource, /'services\.mailProfiles\.plan\.roundcubeNewest': 'Newest signed 1\.6 release',/);
  assert.match(trSource, /'services\.mailProfiles\.plan\.roundcubeNewest': '1\.6 hattının imzalı en yeni sürümü',/);
});
