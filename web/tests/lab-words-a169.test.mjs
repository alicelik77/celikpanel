// The words side of the fix round after the check on real systems of 14
// December 2026 (alpha.169): sentences that were untrue, technical or in the
// wrong language. Each test names the lab's row it answers.
//
// Gerçek sistem denemesinden sonraki düzeltme turunun sözleri: doğru olmayan,
// teknik ya da yanlış dilde olan cümleler.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { apiErrorURL, compileSource, dataModule, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';
import { en as enShell } from '../src/i18n/en.ts';
import { tr as trShell } from '../src/i18n/tr.ts';

const catalogues = { en: { ...enShell, ...enScreens }, tr: { ...trShell, ...trScreens } };
const fill = (locale) => (key, vars) => (catalogues[locale][key] === undefined ? key : String(catalogues[locale][key]).replace(/\{(\w+)\}/g, (all, name) => (vars?.[name] ?? all)));
globalThis.__lw = { locale: 'en' };
const stub = dataModule(`
  import React from '${reactURL}';
  const s = globalThis.__lw;
  export const AlertTriangle = () => null;
  export const Layers = () => null;
  export const ResellerPoolNotices = () => null;
  export const ShieldAlert = () => null;
  export const ShieldCheck = () => null;
  export const useI18n = () => ({ t: (key, vars) => s.t(key, vars), locale: s.locale });
  export const useNavigate = () => () => true;
`);
const noImports = (file) => (specifier) => { throw new Error(`${file} imports ${specifier}`); };
const shared = sharedLayer(stub, {
  '/lib/myPlan': compileSource('lib/myPlan.ts', noImports('lib/myPlan.ts')),
  '/lib/usage': compileSource('lib/usage.ts', noImports('lib/usage.ts')),
  '/lib/rights': compileSource('lib/rights.ts', (specifier) => (specifier.endsWith('/apiError') ? apiErrorURL : noImports('lib/rights.ts')(specifier))),
});
const { MyPlanCard } = await import(shared.compile('components/MyPlanCard.tsx'));
const { RuntimeAppRisk } = await import(shared.compile('components/RuntimeAppRisk.tsx'));

const settled = () => new Promise((resolve) => setTimeout(resolve, 0));
const words = (node) => (typeof node === 'string' ? node : (node?.children ?? []).map(words).join(''));
async function myPlanPage(locale, disk, { limit = 0, over = [] } = {}) {
  globalThis.__lw.locale = locale;
  globalThis.__lw.t = fill(locale);
  const original = globalThis.fetch;
  globalThis.fetch = () => Promise.resolve(Response.json({
    subscriptions: [{
      id: 2, name: 'Unlimited', status: 'active', plan: null, rights: 'custom', over_limit: over,
      usage: { disk_used_bytes: 140 * 1024 * 1024, disk_limit_bytes: limit, domains: 2, domains_limit: 0, databases: 1, databases_limit: 0, mail_accounts: 0, mail_limit: 0, disk },
    }],
    contact: { kind: 'none' },
  }));
  let tree;
  try {
    await act(async () => {
      tree = Renderer.create(React.createElement(MyPlanCard));
      await settled();
      await settled();
    });
    return words({ children: [].concat(tree.toJSON() ?? []) });
  } finally {
    if (tree) await act(async () => tree.unmount());
    globalThis.fetch = original;
  }
}
const partial = (detail, more = {}) => ({ web_bytes: 1, mail_bytes: 0, db_bytes: 0, state: 'partial', detail, uploads_blocked: false, ...more });

// S5: the certificate authority's line is the reader's language, not the
// server's English note: every authority the server offers has its sentence.
test('every certificate authority’s line is in the reader’s language', () => {
  const go = readFileSync(new URL('../../internal/core/acme_providers.go', import.meta.url), 'utf8');
  const ids = [...go.matchAll(/ID:\s+"([a-z]+)"/g)].map((m) => m[1]);
  assert.deepEqual(ids, ['letsencrypt', 'zerossl', 'google']);
  for (const id of ids) {
    assert.ok(enScreens[`ssl.providerNote.${id}`], id);
    assert.ok(trScreens[`ssl.providerNote.${id}`] && trScreens[`ssl.providerNote.${id}`] !== enScreens[`ssl.providerNote.${id}`], id);
    assert.doesNotMatch(trScreens[`ssl.providerNote.${id}`], /\b(Free|certificates|needed|Needs)\b/);
  }
  const screen = readFileSync(new URL('../src/components/DomainSSLSettings.tsx', import.meta.url), 'utf8');
  assert.ok(!/\?\.note\b/.test(screen), 'the server’s note is still shown');
});

// P6: a task's last lines name the server's script path where the shell
// prefixes its own error; a customer and a reseller read the line without it,
// the administrator reads it as written.
const siteTasks = await import(compileSource('lib/siteTasks.ts', noImports('lib/siteTasks.ts')));
test('a task’s last lines name the server’s script only to the administrator', () => {
  const lines = [
    '/etc/celikpanel-cron/3.d/2.sh: 3: cannot create /var/www/celikpanel/sites/ac1s.test/public_html/p6-out.txt: Permission denied',
    '/etc/celikpanel-cron/3.d/2.sh: line 4: nope: command not found',
    'plain output',
  ];
  assert.deepEqual(siteTasks.taskOutputFor(lines, true), lines);
  const customer = siteTasks.taskOutputFor(lines, false);
  assert.deepEqual(customer, [
    'cannot create /var/www/celikpanel/sites/ac1s.test/public_html/p6-out.txt: Permission denied',
    'nope: command not found',
    'plain output',
  ]);
  assert.ok(customer.every((line) => !line.includes('celikpanel-cron')), customer.join('\n'));
});

// I1: the first setup no longer offers phpMyAdmin, so its roles step does not
// name it as an extra.
test('the first setup’s roles step does not name phpMyAdmin', () => {
  assert.doesNotMatch(enScreens['setup.v2.roles.customizeHelp'], /phpMyAdmin/);
  assert.doesNotMatch(trScreens['setup.v2.roles.customizeHelp'], /phpMyAdmin/);
  assert.match(enScreens['setup.v2.roles.customizeHelp'], /a cache or Node\.js/);
  assert.match(trScreens['setup.v2.roles.customizeHelp'], /önbellek, Node\.js gibi/);
});

// F12: My plan's list of what is over a limit is said in the reader's
// language, never as the server's English line.
for (const locale of ['en', 'tr']) {
  const say = fill(locale);
  test(`${locale}: My plan says what is over a limit in the reader’s words, never the server’s line`, async () => {
    const page = await myPlanPage(locale, partial('', { state: 'measured' }), { limit: 110 * 1024 * 1024, over: ['disk: 134 MB in use, limit 110 MB'] });
    assert.ok(!page.includes('in use, limit'), page);
    assert.ok(page.includes(say('rights.over.line', { what: say('rights.qty.disk'), used: '134 MB', limit: '110 MB' })), page);
  });

  // F15: a partial count's reason is a plain sentence of the reader's
  // language; the server's own text is never shown, and a reason the screen
  // does not know gives the sentence without brackets.
  test(`${locale}: My plan says a partial count in plain words for every reason`, async () => {
    const tooLarge = await myPlanPage(locale, partial('not measured: start folder temporary folder too large to count: f15b.test', { too_large_sites: ['f15b.test'] }));
    assert.ok(tooLarge.includes(say('myPlan.diskAccessTooLargeNoLimit', { sites: 'f15b.test' })), tooLarge);
    assert.ok(!/not measured|too large to count|\(/.test(tooLarge), tooLarge);
    const limited = await myPlanPage(locale, partial('not measured: start folder temporary folder too large to count: f15b.test', { too_large_sites: ['f15b.test'] }), { limit: 500 * 1024 * 1024 });
    assert.ok(limited.includes(say('myPlan.diskAccessTooLarge', { sites: 'f15b.test' })), limited);
    assert.ok(!limited.includes(say('myPlan.diskAccessTooLargeNoLimit', { sites: 'f15b.test' })), limited);
    const missing = await myPlanPage(locale, partial('not measured: site folder missing: ac1n.test', { missing_sites: ['ac1n.test'] }));
    assert.ok(missing.includes(say('myPlan.diskFolderMissing', { sites: 'ac1n.test' })), missing);
    assert.ok(!/not measured|site folder missing/.test(missing), missing);
    const other = await myPlanPage(locale, partial('not measured: mail: example.com'));
    assert.ok(other.includes(say('myPlan.diskPartial')), other);
    assert.ok(!/not measured|example\.com|\(/.test(other), other);
  });
}

// F12: an account with the command line still writes over SSH and over SFTP
// while the disk is full; only its FTP is read-only. Every reader's full-disk
// sentence says so.
test('a full disk says that accounts with the command line can still write, over SFTP too', () => {
  assert.match(enScreens['myPlan.uploadsSSH'], /command line/);
  assert.match(enScreens['myPlan.uploadsSSH'], /over SSH and SFTP/);
  assert.doesNotMatch(enScreens['myPlan.uploadsSSH'], /FTP and SFTP are read-only/);
  assert.match(trScreens['myPlan.uploadsSSH'], /SSH ve SFTP ile/);
  assert.doesNotMatch(trScreens['myPlan.uploadsSSH'], /FTP ve SFTP salt okunurdur/);
  assert.match(enScreens['usage.notice.disk100'], /accounts with the command line can still write over SSH and SFTP/);
  assert.match(trScreens['usage.notice.disk100'], /komut satırı olan hesaplar SSH ve SFTP ile yazmaya devam eder/);
});

// S5: a reduced sandbox is named to a customer and a reseller in one plain
// sentence; the administrator reads what is missing, in the server's terms.
for (const locale of ['en', 'tr']) {
  const say = fill(locale);
  test(`${locale}: a reduced sandbox names systemd and BPF only to the administrator`, async () => {
    globalThis.__lw.locale = locale;
    globalThis.__lw.t = say;
    const sandbox = { known: true, level: 'reduced', gaps: ['bpf_missing'], notes: ['container'], container: 'lxc' };
    const sheet = async (admin) => {
      let tree;
      await act(async () => {
        tree = Renderer.create(React.createElement(RuntimeAppRisk, { risk: {}, limits: { memory_mb: 512, cpu_percent: 100, tasks_max: 64 }, sandbox, admin }));
      });
      const text = words({ children: [].concat(tree.toJSON() ?? []) });
      await act(async () => tree.unmount());
      return text;
    };
    const customer = await sheet(false);
    assert.ok(customer.includes(say('svcapps.sandbox.reducedPlain')), customer);
    assert.doesNotMatch(customer, /systemd|BPF|container|konteyner/i);
    const admin = await sheet(true);
    assert.ok(admin.includes(say('svcapps.sandbox.gap.bpf_missing')), admin);
    assert.ok(!admin.includes(say('svcapps.sandbox.reducedPlain')), admin);
  });
}

// S5: the Programs part's notice of a reduced sandbox does not list the gaps
// to a customer or a reseller.
test('the Programs notice says the missing protections in server terms only to the administrator', () => {
  const screen = readFileSync(new URL('../src/components/DomainRuntimeApps.tsx', import.meta.url), 'utf8');
  assert.match(screen, /cardFacts\(view, kind, t, !!upload\.isAdmin\)/);
  assert.match(screen, /gaps: admin \? view\.sandbox\.gaps\.map/);
  assert.match(screen, /<RuntimeAppRisk [^>]*admin=\{!!upload\.isAdmin\}/);
});

// F20: a stopped deletion's sentences named "Retry this deletion" while the
// domain's row offered only "Delete…". The join (alpha.169) gives a waiting
// deletion's row that very item (components/Domains.tsx), so every sentence
// names the same control; its window says that the deletion continues.
test('a stopped deletion names the control that continues it', () => {
  for (const screens of [enScreens, trScreens]) {
    const retry = `“${screens['domains.retryDeletion']}”`;
    assert.ok(screens['domains.deletion.stoppedAskAdmin'].includes(retry), screens['domains.deletion.stoppedAskAdmin']);
    assert.ok(screens['err.DOMAIN_DELETION_FAILED.database_cleanup_failed'].includes(retry));
    for (const key of ['domains.deletion.stoppedAskAdmin', 'err.DOMAIN_DELETION_FAILED.database_cleanup_failed']) {
      assert.doesNotMatch(screens[key], /Delete on this domain|press Delete|bu alan adında Sil\)|Sil’e/, `${key} names the item of a domain not being deleted`);
    }
  }
  assert.equal(enScreens['domains.delete.retry'], 'This deletion was started earlier and continues where it stopped.');
  const domains = readFileSync(new URL('../src/components/Domains.tsx', import.meta.url), 'utf8');
  assert.match(domains, /label: t\(d\.status === 'pending' \? 'domains\.retryDeletion' : 'domains\.action\.delete'\)/);
});

// F22: after "Set your own:" the new owner read lines in the third person
// ("sets …", "opens …"); the list addresses the reader. The review of the
// transfer keeps "Afterwards the new owner: sets …".
test('the new owner’s list after a transfer addresses the reader', () => {
  const codes = Object.keys(enScreens).filter((key) => key.startsWith('transfer.rotate.after.')).map((key) => key.slice('transfer.rotate.after.'.length));
  assert.deepEqual(codes.sort(), ['database_apps', 'file_access', 'mail_clients', 'protected_folders', 'vpn_devices']);
  for (const code of codes) {
    const en = enScreens[`transfer.rotation.yours.${code}`];
    const tr = trScreens[`transfer.rotation.yours.${code}`];
    assert.ok(en && tr, code);
    assert.match(en, /^(Set|Open|Issue) /, `${code}: ${en}`);
    assert.match(tr, /(in|ın|un|ün)$/, `${code}: ${tr}`);
  }
  const screen = readFileSync(new URL('../src/components/SubscriptionTransfer.tsx', import.meta.url), 'utf8');
  assert.match(screen, /<AfterList codes=\{preview\.after\} title=\{t\('transfer\.rotation\.setYours'\)\} words="transfer\.rotation\.yours" \/>/);
  assert.match(screen, /<AfterList codes=\{rotation\.after\} title=\{t\('transfer\.rotate\.after'\)\} words="transfer\.rotate\.after" \/>/);
});

// F12 set-up (X1): the corner notice of an update that did not complete lay
// over the rights panel's buttons for hours. It closes (a rolled-back update
// is a warning, which the person closes, and the closing is stored); it lies
// under every window (z-50 and up), as the guide's corner card does, and the
// page keeps room under its last controls while it stands.
test('the notice of an update that did not complete lies under windows and never over the page’s last buttons', () => {
  const source = readFileSync(new URL('../src/components/SystemUpdateOperation.tsx', import.meta.url), 'utf8');
  const aside = /<aside[\s\S]*?className=\{'([^']+)'\}/.exec(source);
  assert.ok(aside, 'the corner notice is gone');
  assert.match(aside[1], /\bfixed bottom-4 right-4 z-40\b/);
  assert.match(readFileSync(new URL('../src/help/guide/Tour.tsx', import.meta.url), 'utf8'), /fixed bottom-4 right-4 z-40/);
  assert.match(source, /getElementById\('celikpanel-main-content'\)/);
  assert.match(source, /style\.paddingBottom = /);
  const outcome = readFileSync(new URL('../src/lib/systemUpdateOutcome.ts', import.meta.url), 'utf8');
  assert.match(outcome, /state: 'rolled_back',\s*tone: 'warning'/);
  assert.match(outcome, /return tone === 'danger' \|\| tone === 'warning' \|\| tone === 'neutral';/);
  assert.match(source, /\{realFailure && \([\s\S]{0,200}onClick=\{\(\) => void dismissTerminal\(\)\}/);
});

// Join of the fix round (alpha.169): the server side puts every step of a
// refused file access change back, in either direction (F6 part 2). The
// refusal of the SSH server said "nothing was opened", wrong for a refused
// closing: it says what is true both ways, who acts and then try again; the
// sentence names who acts itself, so a customer is not told twice.
test('a refusal of the SSH server says what is true for an opening and a closing', () => {
  for (const [screens, unchanged, who, again, opened] of [
    [enScreens, 'nothing was changed and access is as it was', 'The server administrator', 'then try again', /nothing was opened|previous one is back/],
    [trScreens, 'hiçbir şey değişmedi ve erişim önceki gibi', 'Sunucu yöneticisi', 'ardından yeniden deneyin', /hiçbir şey açılmadı|öncekisi geri kondu/],
  ]) {
    const sentence = screens['err.FILE_ACCESS_REFUSED.sshd_rejected'];
    assert.ok(sentence.includes(unchanged) && sentence.includes(who) && sentence.includes(again), sentence);
    assert.doesNotMatch(sentence, opened);
  }
  const page = readFileSync(new URL('../src/components/DomainFileAccess.tsx', import.meta.url), 'utf8');
  assert.match(page, /const REFUSALS_NAMING_WHO_ACTS = new Set\(\[[^\]]*'sshd_rejected'/);
});

// S3 (b) of the lab: the Turkish word of the tool's entry said "Çalışıyor"
// (running) also while its units had failed; the English word is "On".
test('the database tool’s entry says On, not Running, in Turkish', () => {
  assert.equal(enScreens['services.carried.on'], 'On');
  assert.equal(trScreens['services.carried.on'], 'Açık');
});
