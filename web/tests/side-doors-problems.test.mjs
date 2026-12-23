// S4 R1 (20 Nov 2026): the Problems now lines of the side doors step - a
// database tool or webmail still under the web server's account, the
// distribution's PHP-FPM pool kept on - are kinds the list shows, with words
// in both languages in their own catalogue part, saying who acts and what to
// do.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enMonitoringScreens } from '../src/i18n/screens/monitoring/en.ts';
import { trMonitoringScreens } from '../src/i18n/screens/monitoring/tr.ts';
import { enProblemsNowScreens } from '../src/i18n/screens/problemsNow/en.ts';
import { trProblemsNowScreens } from '../src/i18n/screens/problemsNow/tr.ts';
import { enSideDoorsScreens } from '../src/i18n/screens/sideDoors/en.ts';
import { trSideDoorsScreens } from '../src/i18n/screens/sideDoors/tr.ts';
import { enSiteJobsScreens } from '../src/i18n/screens/siteJobs/en.ts';
import { trSiteJobsScreens } from '../src/i18n/screens/siteJobs/tr.ts';
import { enSideDoorsUndoScreens } from '../src/i18n/screens/sideDoorsUndo/en.ts';
import { trSideDoorsUndoScreens } from '../src/i18n/screens/sideDoorsUndo/tr.ts';
import { enMailDatabasesScreens } from '../src/i18n/screens/mailDatabases/en.ts';
import { trMailDatabasesScreens } from '../src/i18n/screens/mailDatabases/tr.ts';
import { enPgLeftoversScreens } from '../src/i18n/screens/pgLeftovers/en.ts';
import { trPgLeftoversScreens } from '../src/i18n/screens/pgLeftovers/tr.ts';
import { enSiteLimitsScreens } from '../src/i18n/screens/siteLimits/en.ts';
import { trSiteLimitsScreens } from '../src/i18n/screens/siteLimits/tr.ts';
import { enSiteLimitsApplyScreens } from '../src/i18n/screens/siteLimitsApply/en.ts';
import { trSiteLimitsApplyScreens } from '../src/i18n/screens/siteLimitsApply/tr.ts';
import { enDbLimitsWords } from '../src/i18n/dbLimitsWords/en.ts';
import { trDbLimitsWords } from '../src/i18n/dbLimitsWords/tr.ts';
import { enWebmailAddressScreens } from '../src/i18n/screens/webmailAddress/en.ts';
import { enWebmailAutoScreens } from '../src/i18n/screens/webmailAuto/en.ts';
import { enSiteLimitsLane } from '../src/i18n/siteLimitsLane/en.ts';
import { trSiteLimitsLane } from '../src/i18n/siteLimitsLane/tr.ts';
import { trWebmailAddressScreens } from '../src/i18n/screens/webmailAddress/tr.ts';
import { trWebmailAutoScreens } from '../src/i18n/screens/webmailAuto/tr.ts';
import { enSiteTasksScreens as enSiteTasksPart } from '../src/i18n/screens/siteTasks/en.ts';
import { enSiteTasksProblemsScreens as enSiteTasksSplit } from '../src/i18n/screens/siteTasksProblems/en.ts';
// 11 Dec 2026: the address block's lines moved from siteTasksProblems to their own part.
import { enAddressBlockScreens } from '../src/i18n/screens/addressBlock/en.ts';
import { trAddressBlockScreens } from '../src/i18n/screens/addressBlock/tr.ts';
// R4b (16 Dec 2026): the site view step's lines, in their own part siteView.
import { enSiteViewScreens } from '../src/i18n/screens/siteView/en.ts';
import { trSiteViewScreens } from '../src/i18n/screens/siteView/tr.ts';
// alpha.150: the part siteTasksProblems holds the words split out of this part.
const enSiteTasksScreens = { ...enSiteTasksPart, ...enSiteTasksSplit, ...enAddressBlockScreens, ...enSiteViewScreens };
import { trSiteTasksScreens as trSiteTasksPart } from '../src/i18n/screens/siteTasks/tr.ts';
import { trSiteTasksProblemsScreens as trSiteTasksSplit } from '../src/i18n/screens/siteTasksProblems/tr.ts';
// alpha.151: the line of the remote database filter's timer the server's owner changed, in the security part.
import { enSecurityScreens } from '../src/i18n/screens/security/en.ts';
import { trSecurityScreens } from '../src/i18n/screens/security/tr.ts';
// Slice C2: the database tools' local server's lines.
import { enDbtoolsServerScreens } from '../src/i18n/screens/dbtoolsServer/en.ts';
import { trDbtoolsServerScreens } from '../src/i18n/screens/dbtoolsServer/tr.ts';
// R3a part 5: the line of a site's own PHP service that does not run, in the sitePHPService part.
import { enSitePHPServiceScreens } from '../src/i18n/screens/sitePHPService/en.ts';
import { trSitePHPServiceScreens } from '../src/i18n/screens/sitePHPService/tr.ts';
// R3a fix round: the line of a site's own PHP service run from an owner's file, in the sitePHPChange part.
import { enSitePHPChangeScreens } from '../src/i18n/screens/sitePHPChange/en.ts';
import { trSitePHPChangeScreens } from '../src/i18n/screens/sitePHPChange/tr.ts';
// R4a: a site's account that is a PostgreSQL role crossing a boundary (its own part since the fix round).
import { enPgPeerProblemsScreens } from '../src/i18n/screens/pgPeerProblems/en.ts';
import { trPgPeerProblemsScreens } from '../src/i18n/screens/pgPeerProblems/tr.ts';
// 19 Dec 2026: the mail delivery line's words are in the componentInstall part (loaded with every part).
import { enComponentInstallScreens } from '../src/i18n/screens/componentInstall/en.ts';
import { trComponentInstallScreens } from '../src/i18n/screens/componentInstall/tr.ts';
import { enMailVirusScreens } from '../src/i18n/screens/mailVirus/en.ts';
import { trMailVirusScreens } from '../src/i18n/screens/mailVirus/tr.ts';
// R4a: the reach table's lines are in the reach part.
import { enReachScreens } from '../src/i18n/screens/reach/en.ts';
import { trReachScreens } from '../src/i18n/screens/reach/tr.ts';
// R4a fix round: the lines the reviews added are in the reachLines part.
import { enReachLinesScreens } from '../src/i18n/screens/reachLines/en.ts';
import { trReachLinesScreens } from '../src/i18n/screens/reachLines/tr.ts';
// R4a second fix round: the administrator lines of the second boundary review are in reachAdmin.
import { enReachAdminScreens } from '../src/i18n/screens/reachAdmin/en.ts';
import { trReachAdminScreens } from '../src/i18n/screens/reachAdmin/tr.ts';
// R4a fifth fix round: that round's lines are in reachMore.
import { enReachMoreScreens } from '../src/i18n/screens/reachMore/en.ts';
import { trReachMoreScreens } from '../src/i18n/screens/reachMore/tr.ts';
// R4a fix round 7: the line of a server without nftables is in reachWords.
import { enReachWordsScreens } from '../src/i18n/screens/reachWords/en.ts';
import { trReachWordsScreens } from '../src/i18n/screens/reachWords/tr.ts';
// 8 Dec 2026: the VPN's filter lines, in the vpnFilterLines part since its fix round.
import { enMailRemoteLinesScreens } from '../src/i18n/screens/mailRemoteLines/en.ts';
import { trMailRemoteLinesScreens } from '../src/i18n/screens/mailRemoteLines/tr.ts';
import { enVpnFilterLinesScreens } from '../src/i18n/screens/vpnFilterLines/en.ts';
import { trVpnFilterLinesScreens } from '../src/i18n/screens/vpnFilterLines/tr.ts';
const trSiteTasksScreens = { ...trSiteTasksPart, ...trSiteTasksSplit, ...trAddressBlockScreens, ...trSiteViewScreens };

const kinds = ['tool_account_failed', 'tool_account_owner_config', 'stock_pool_in_use', 'stock_pool_owner_changed'];

test('every kind the list shows has a title, body and action in English and Turkish', () => {
  const source = readFileSync(new URL('../src/components/ProblemsNow.tsx', import.meta.url), 'utf8');
  const list = source.match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  assert.ok(list, 'the KINDS list');
  const shown = [...list[1].matchAll(/'([a-z_]+)'/g)].map((m) => m[1]);
  for (const kind of kinds) assert.ok(shown.includes(kind), `${kind} is shown`);
  // 21 Nov 2026: the site jobs lines have their words in the siteJobs part,
  // the site limits lines (S4 R2a) in the siteLimits part, and those of its
  // second fix round in the siteLimitsApply part.
  // Since alpha.142 the shared lines' words are in the problemsNow part.
  // alpha.143 (merged): its lines' words are in the mailDatabases and
  // pgLeftovers parts; alpha.144 (merged): its webmail address lines' words
  // are in the webmailAddress part; the site limits lines (S4 R2a) in
  // siteLimits and siteLimitsApply; alpha.149's database limits line in its
  // own words fetched with the line (src/i18n/dbLimitsWords); S4 R2b's lines
  // (tasks, cron.allow, lingering) in the siteTasks part; alpha.150's line of a site the panel could
  // not move by itself in the site limits lane, loaded with Problems now (src/i18n/siteLimitsLane).
  const en = { ...enMonitoringScreens, ...enProblemsNowScreens, ...enSideDoorsScreens, ...enSiteJobsScreens, ...enSideDoorsUndoScreens, ...enMailDatabasesScreens, ...enPgLeftoversScreens, ...enWebmailAddressScreens, ...enWebmailAutoScreens, ...enSiteLimitsScreens, ...enSiteLimitsApplyScreens, ...enDbLimitsWords, ...enSiteTasksScreens, ...enSiteLimitsLane, ...enSecurityScreens, ...enDbtoolsServerScreens, ...enSitePHPServiceScreens, ...enSitePHPChangeScreens, ...enPgPeerProblemsScreens, ...enReachScreens, ...enReachLinesScreens, ...enReachAdminScreens, ...enReachMoreScreens, ...enReachWordsScreens, ...enVpnFilterLinesScreens, ...enComponentInstallScreens, ...enMailVirusScreens, ...enMailRemoteLinesScreens };
  const tr = { ...trMonitoringScreens, ...trProblemsNowScreens, ...trSideDoorsScreens, ...trSiteJobsScreens, ...trSideDoorsUndoScreens, ...trMailDatabasesScreens, ...trPgLeftoversScreens, ...trWebmailAddressScreens, ...trWebmailAutoScreens, ...trSiteLimitsScreens, ...trSiteLimitsApplyScreens, ...trDbLimitsWords, ...trSiteTasksScreens, ...trSiteLimitsLane, ...trSecurityScreens, ...trDbtoolsServerScreens, ...trSitePHPServiceScreens, ...trSitePHPChangeScreens, ...trPgPeerProblemsScreens, ...trReachScreens, ...trReachLinesScreens, ...trReachAdminScreens, ...trReachMoreScreens, ...trReachWordsScreens, ...trVpnFilterLinesScreens, ...trComponentInstallScreens, ...trMailVirusScreens, ...trMailRemoteLinesScreens };
  for (const kind of shown) {
    // alpha.143: mail_signing and mail_autoresponder_foreign have one body
    // per state instead of one body (their own tests check them).
    const perState = (words) => Object.keys(words).some((key) => key.startsWith(`pnow.${kind}.`) && !/\.(title|action|body)$/.test(key));
    if (!en[`pnow.${kind}.body`] && perState(en) && perState(tr)) {
      assert.ok(en[`pnow.${kind}.title`] && tr[`pnow.${kind}.title`], `pnow.${kind}.title`);
      continue;
    }
    // R4a fix round: a line that only tells (the server owner's entry no site has) offers no press.
    for (const part of ['reach_owner_entry_unused', 'reach_seen_more', 'reach_seen_scan', 'reach_syncookies_always', 'reach_low_port_start', 'reach_seen_full', 'reach_local_range_low'].includes(kind) ? ['title', 'body'] : ['title', 'body', 'action']) {
      assert.ok(en[`pnow.${kind}.${part}`], `English pnow.${kind}.${part}`);
      assert.ok(tr[`pnow.${kind}.${part}`], `Turkish pnow.${kind}.${part}`);
    }
  }
});

test('the side doors lines name the thing, say who acts and stay in their own part', () => {
  for (const kind of kinds) {
    for (const words of [enSideDoorsScreens, trSideDoorsScreens]) {
      assert.match(words[`pnow.${kind}.title`], /\{name\}/, `${kind} title names it`);
      const body = words[`pnow.${kind}.body`];
      assert.ok(!/journalctl|systemctl/.test(body), `${kind} body sends nobody to a terminal command`);
    }
    assert.match(enSideDoorsScreens[`pnow.${kind}.body`], /server administrator|choose its PHP version/, `${kind} says who acts`);
    assert.equal(enMonitoringScreens[`pnow.${kind}.title`], undefined, `${kind} is not added to the full monitoring part`);
    assert.equal(enProblemsNowScreens[`pnow.${kind}.title`], undefined, `${kind} is not added to the problemsNow part`);
  }
  assert.deepEqual(Object.keys(trSideDoorsScreens).sort(), Object.keys(enSideDoorsScreens).sort());
});

// Slice C2, third fix round, point 1: the owner’s own tools’ file has one line that says what was
// found, what it means and the two ways on; it teaches no lines and never sends anyone to the key.
test('the database tools’ owner file line teaches no lines and names no key file', () => {
  for (const words of [enDbtoolsServerScreens, trDbtoolsServerScreens]) {
    for (const part of ['title', 'body', 'action', 'confirm']) {
      const text = words[`pnow.dbtools_server_owner_config.${part}`];
      assert.ok(text, `pnow.dbtools_server_owner_config.${part}`);
      for (const taught of ['dbtools-upstream.key', 'add_header', 'fastcgi_param', 'chmod', 'return 403', '$http_']) {
        assert.ok(!text.includes(taught), `${part} teaches nothing (${taught})`);
      }
    }
  }
  assert.match(enDbtoolsServerScreens['pnow.dbtools_server_owner_config.body'], /does not put its key in it/);
  assert.match(enDbtoolsServerScreens['pnow.dbtools_server_owner_config.body'], /keep the file as it is/);
  assert.match(trDbtoolsServerScreens['pnow.dbtools_server_owner_config.body'], /anahtarını ona koymaz/);
  assert.match(trDbtoolsServerScreens['pnow.dbtools_server_owner_config.body'], /olduğu gibi bırakır/);
});

// alpha.156 lab (2 Dec 2026): an owner who added one comment line to CelikPanel’s keyed file still
// had the tools open through the panel, because the door sends the key to a file that answers with
// CelikPanel’s refusal and mark (cmd/panel/dbtool_upstream_key.go). The line, the release notes and
// the isolation document say when the tools keep opening; “only if … without a key” must not return.
test('the owner file line says the tools keep opening while the file lets the panel in, with or without the key', () => {
  const en = enDbtoolsServerScreens['pnow.dbtools_server_owner_config.body'];
  const tr = trDbtoolsServerScreens['pnow.dbtools_server_owner_config.body'];
  assert.match(en, /The tools keep opening through the panel while that file lets the panel in: without a key, or with CelikPanel’s key where the file still asks for it as CelikPanel’s own form does\./);
  assert.match(tr, /O dosya panele izin verdiği sürece araçlar panelden açılmaya devam eder: anahtarsız ya da dosya hâlâ CelikPanel’in anahtarını CelikPanel’in kendi biçimi gibi istiyorsa o anahtarla\./);
  const flat = (path) => readFileSync(new URL(path, import.meta.url), 'utf8').replace(/\s+/g, ' ');
  const texts = {
    'the English line': en,
    'the Turkish line': tr,
    'the English notes': flat('../../docs/RELEASE-NOTES-v0.1.0-alpha.156.md'),
    'the Turkish notes': flat('../../docs/RELEASE-NOTES-v0.1.0-alpha.156.tr.md'),
    'TENANT-ISOLATION.md': flat('../../docs/TENANT-ISOLATION.md'),
    'TENANT-ISOLATION.tr.md': flat('../../docs/TENANT-ISOLATION.tr.md'),
  };
  for (const [name, text] of Object.entries(texts)) {
    assert.ok(!/open through the panel only if (that|your) file lets the panel in without a key/.test(text), `${name}: the old English claim`);
    assert.ok(!/panelden (de )?yalnız (o dosya|dosyanız) panele anahtarsız izin veriyorsa/.test(text), `${name}: the old Turkish claim`);
  }
});

test('a move that could not give the tool its own account is said in the reader’s language with the server’s words', () => {
  const source = readFileSync(new URL('../src/lib/phpTools.ts', import.meta.url), 'utf8');
  const kinds = source.match(/const CAUSE_KINDS: ReadonlySet<string> = new Set\(\[([\s\S]*?)\]\);/);
  const said = source.match(/const SAID_KINDS: ReadonlySet<string> = new Set\(\[([\s\S]*?)\]\);/);
  assert.ok(kinds && kinds[1].includes("'own_account_failed'"), 'a cause the screen translates');
  assert.ok(said && said[1].includes("'own_account_failed'"), 'the server’s words follow it');
  for (const words of [enSideDoorsScreens, trSideDoorsScreens]) {
    assert.match(words['component.phpTool.cause.own_account_failed'], /\{version\}/);
  }
});
