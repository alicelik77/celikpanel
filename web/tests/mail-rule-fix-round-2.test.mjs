// The sites' outgoing mail rule of 2 December 2026, second fix round
// (docs/SITE-SANDBOX.md section 3): a screen says what CelikPanel's own mail
// block does only where that block is in force on this server. Where the host
// holds no block (its gaps name it) the screens say nothing of mail ports, as
// the gap line already says that apps can send mail through this server.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { MAIL_BLOCK_KEPT_STATES, mailBlockKept, mailBlockMissing, mailBlockState } from '../src/lib/mailBlock.ts';
import { enNodeSandboxScreens } from '../src/i18n/screens/nodeSandbox/en.ts';
import { trNodeSandboxScreens } from '../src/i18n/screens/nodeSandbox/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the host holds no mail block when its gaps name nftables or cgroup v2', () => {
  assert.equal(mailBlockMissing(['nft_cgroup_missing']), true);
  assert.equal(mailBlockMissing(['cgroup_v2_missing']), true);
  assert.equal(mailBlockMissing(['bpf_missing', 'cgroup_v2_missing', 'nft_cgroup_missing']), true);
  assert.equal(mailBlockMissing(['bpf_missing']), false);
  assert.equal(mailBlockMissing(['systemd_old']), false);
  assert.equal(mailBlockMissing([]), false);
  assert.equal(mailBlockMissing(undefined), false);
  // No block wins over the file's state: nothing of it is loaded there.
  assert.equal(mailBlockState(['nft_cgroup_missing'], 'owner_edited'), 'missing');
  assert.equal(mailBlockState(['bpf_missing'], 'managed_unchanged'), 'ours');
  assert.equal(mailBlockState([], 'absent'), 'ours');
  assert.equal(mailBlockState([], undefined), 'ours');
});

test('Node.js card: no mail sentence where the host holds no mail block', () => {
  const card = read('../src/components/NodeSandboxCard.tsx');
  // The sentence about the sites themselves always; the mail part only where the block is.
  assert.match(card, /\{t\('nodesandbox\.inside', \{ count: v\.sandboxed \}\)\}\s*\{mail !== 'missing' && ' ' \+ t\(mail === 'kept' \? 'nodesandbox\.insideOwnerFile' : 'nodesandbox\.insideMail'\)\}/);
  for (const words of [enNodeSandboxScreens, trNodeSandboxScreens]) {
    const base = words['nodesandbox.inside'];
    assert.ok(base.includes('{count}'));
    assert.ok(!/posta|mail|465|587|\b25\b/i.test(base), `the sites' sentence makes no mail claim: ${base}`);
    // One text each: the mail parts do not repeat the sites' sentence.
    for (const key of ['nodesandbox.insideMail', 'nodesandbox.insideOwnerFile']) {
      assert.ok(!words[key].includes('{count}') && !words[key].includes(base.slice(10, 40)), `${key} stands alone`);
    }
  }
});

test('apps screen: no mail block sentence where the host holds no mail block', () => {
  const card = read('../src/components/AdminServiceApps.tsx');
  // "Ports … closed" and "loads when the first app starts" are untrue where nothing will load.
  assert.match(card, /\{mail !== 'missing' && \(\s*<p className="text-fg-muted">\s*\{egressKept \? t\('svcapps\.sandbox\.smtpOwnerFile'\)/);
});

test('tasks card and the move preview: the panel says nothing of the mail ports where the host holds no block', () => {
  const panel = read('../../cmd/panel/site_tasks.go');
  // The card's line and the preview both go through the host's condition.
  assert.match(panel, /view\.MailSubmission = p\.mailSubmissionOnScreen\(ctx, resp\.MailSubmission\)/);
  assert.match(panel, /resp\.MailSubmission = p\.mailSubmissionOnScreen\(ctx, resp\.MailSubmission\)/);
  assert.match(panel, /gap == string\(sitesandbox\.GapNFTCgroup\) \|\| gap == string\(sitesandbox\.GapCgroupV2\)/);
  // The card shows no mail line for an empty state (TestTasksMailSentenceFollowsTheHostsMailBlock pins the rest).
  const card = read('../src/components/SiteLimitsCard.tsx');
  assert.match(card, /\(tasks\.mail_submission === 'owner' \|\| tasks\.mail_submission === 'absent' \|\| tasks\.mail_submission === 'owner_file'\) &&/);
  assert.match(card, /p\.mail_submission === 'ours' \? t\('slim\.tasks\.mail'\) : ''/);
});

test('an unreadable mail block file is the owner’s: the screens say that file decides', () => {
  // A link, not a regular file, or too large: the Agent writes nothing and
  // what nft loads from that path is the owner's.
  assert.equal(mailBlockKept('unreadable'), true);
  assert.equal(mailBlockState(['bpf_missing'], 'unreadable'), 'kept');
  for (const state of ['owner_edited', 'foreign', 'unknown_origin', 'unreadable']) assert.ok(MAIL_BLOCK_KEPT_STATES.includes(state));
  for (const state of ['absent', 'managed_unchanged', 'unknown', '']) assert.equal(mailBlockKept(state), false, state);
  // The panel's list for the tasks card is the same.
  const panel = read('../../cmd/panel/site_tasks.go');
  assert.match(panel, /case transport\.SiteFileOwnerEdited, transport\.SiteFileForeign, transport\.SiteFileUnknownOrigin, transport\.SiteFileUnreadable:/);
  // The apps card's warning says CelikPanel's text waits beside the file:
  // not so beside an unreadable one, where nothing is written.
  const card = read('../src/components/AdminServiceApps.tsx');
  assert.match(card, /\{egressKept && sandbox\.egress_file !== 'unreadable' && \(\s*<p className="text-warning">\{t\('svcapps\.sandbox\.egressKept'\)\}/);
});

test('runtime risk sheet: one mail sentence chosen from the server’s state', async () => {
  const { riskCodes, riskKey, riskMailState } = await import('../src/lib/mailBlock.ts');
  const { enRuntimeAppsScreens: en } = await import('../src/i18n/screens/runtimeApps/en.ts');
  const { trRuntimeAppsScreens: tr } = await import('../src/i18n/screens/runtimeApps/tr.ts');
  const blocked = ['other_sites', 'mail_ports', 'metadata'];
  const sheet = (sandbox) => {
    const mail = riskMailState(sandbox);
    return { blocked: riskCodes('blocked', blocked, mail), network: riskKey('outbound_open', mail), other: riskKey('https_only', mail) };
  };
  // CelikPanel's own block in force: the ports.
  for (const file of [undefined, 'absent', 'managed_unchanged']) {
    const s = sheet({ known: true, level: 'full', gaps: [], egress_file: file });
    assert.deepEqual(s.blocked, blocked);
    assert.equal(s.network, 'runtime.risk.outbound_open');
  }
  // An owner-kept file (all four states) or a state not read: no port claim.
  for (const sandbox of [...['owner_edited', 'foreign', 'unknown_origin', 'unreadable'].map((f) => ({ known: true, gaps: ['bpf_missing'], egress_file: f })), { known: false, gaps: [] }]) {
    const s = sheet(sandbox);
    assert.deepEqual(s.blocked, ['other_sites', 'metadata'], JSON.stringify(sandbox));
    assert.equal(s.network, 'runtime.risk.outbound_open_set');
  }
  // No block on this host: no mail claim at all.
  for (const gaps of [['nft_cgroup_missing'], ['cgroup_v2_missing', 'nft_cgroup_missing']]) {
    const s = sheet({ known: true, level: 'reduced', gaps, egress_file: 'owner_edited' });
    assert.deepEqual(s.blocked, ['other_sites', 'metadata']);
    assert.equal(s.network, 'runtime.risk.outbound_open_no_block');
  }
  assert.equal(sheet({ known: true, gaps: [] }).other, 'runtime.risk.https_only');
  for (const words of [en, tr]) {
    assert.match(words['runtime.risk.outbound_open'], /\b25\b.*465.*587/);
    assert.ok(!/\b25\b|465|587/.test(words['runtime.risk.outbound_open_set']), 'no port claim where the server sets them');
    assert.ok(!/dosya|file|sahib|owner/i.test(words['runtime.risk.outbound_open_set']), 'no word of a file or the owner’s choices for a customer');
    assert.ok(!/posta|mail|\b25\b|465|587/i.test(words['runtime.risk.outbound_open_no_block']), 'no mail claim without the block');
  }
  assert.match(en['runtime.risk.outbound_open_set'], /Which mail ports this app can reach is set on this server; ask the server’s administrator/);
  assert.match(tr['runtime.risk.outbound_open_set'], /hangi posta portlarına ulaşabileceği bu sunucuda belirlenir; sunucunun yöneticisine sorun/);
  // The sheet reads it through the helpers, and the panel sends the file's state.
  const card = read('../src/components/RuntimeAppRisk.tsx');
  assert.match(card, /const codes = riskCodes\(section\.field, risk\?\.\[section\.field\] \?\? \[\], mail\);/);
  assert.match(card, /t\(riskKey\(code, mail\) as TranslationKey\)/);
  assert.match(read('../../cmd/panel/runtime_apps_handlers.go'), /serviceAppSandboxLvl\{Known: true, Level: caps\.Level, Gaps: caps\.Gaps, EgressFile: caps\.EgressFile\}/);
  assert.match(read('../../cmd/panel/runtime_apps_admin.go'), /serviceAppSandboxLvl\{Known: true, Level: caps\.Level, Gaps: caps\.Gaps, EgressFile: caps\.EgressFile\}/);
});

test('tasks card: with the owner’s program on 465 or 587 it says CelikPanel opened nothing there, not that sites cannot send through this server', async () => {
  // A container that publishes 465 or 587 here is reached by sites at the
  // server's address through the runtime's NAT, and the Agent records "owner"
  // for the runtime's proxy; with no Postfix and a container published
  // without a proxy it records "absent". Neither sentence may say that sites
  // cannot send mail through this server.
  const { enSiteTasksScreens: en } = await import('../src/i18n/screens/siteTasks/en.ts');
  const { trSiteTasksScreens: tr } = await import('../src/i18n/screens/siteTasks/tr.ts');
  for (const key of ['slim.tasks.mailOwner', 'slim.tasks.mailAbsent']) {
    assert.doesNotMatch(en[key], /cannot send mail through this server/, key);
    assert.doesNotMatch(tr[key], /bu sunucu üzerinden e-posta gönderemez/, key);
  }
  assert.match(en['slim.tasks.mailOwner'], /CelikPanel opened nothing there for sites’ tasks and programs, and they reach that program only if the way it is published lets them\./);
  assert.match(tr['slim.tasks.mailOwner'], /CelikPanel orada sitelerin görev ve programlarına bir şey açmadı, onlar o programa ancak programın yayımlanışı izin verirse ulaşır\./);
  assert.match(en['slim.tasks.mailAbsent'], /^CelikPanel’s mail sending service is not set up on this server, so sites’ tasks and programs cannot send through it\./);
  assert.match(tr['slim.tasks.mailAbsent'], /^Bu sunucuda CelikPanel’in posta gönderme hizmeti yok; sitelerin görev ve programları onunla gönderemez\./);
});

test('tasks card: the mail sentence says what the rule does (port 25 refused; 465 and 587 are where mail goes), not "only"', async () => {
  // Other ports are not the mail rule's business: the sentence must not
  // claim mail can go nowhere but 465 and 587.
  const { enSiteTasksScreens: en } = await import('../src/i18n/screens/siteTasks/en.ts');
  const { trSiteTasksScreens: tr } = await import('../src/i18n/screens/siteTasks/tr.ts');
  assert.doesNotMatch(en['slim.tasks.mail'], /\bonly\b/);
  assert.doesNotMatch(tr['slim.tasks.mail'], /yalnız|sadece/);
  assert.match(en['slim.tasks.mail'], /^Port 25 is then closed to a task that sends mail; it sends on port 465 or 587:/);
  assert.match(tr['slim.tasks.mail'], /^E-posta gönderen göreve bundan sonra 25 numaralı port kapalıdır; 465 ya da 587 portundan gönderir:/);
  for (const doc of ['../../docs/SITE-SANDBOX.md', '../../docs/SITE-SANDBOX.tr.md']) {
    assert.doesNotMatch(read(doc), /sends only by SMTP on port|taşımadan sonra yalnız 465/, doc);
  }
});
