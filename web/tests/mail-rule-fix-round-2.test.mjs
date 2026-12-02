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
