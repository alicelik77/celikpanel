// The sites' outgoing mail rule of 2 December 2026, fix round after its
// review (docs/SITE-SANDBOX.md section 3): the screens say no more than the
// rule does. When the server's owner keeps their own file for the mail block,
// that file decides which mail ports apps and sites reach, so the screens that
// know its state say only that; a screen without the state says something
// true in both cases.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enServiceAppsAdminScreens } from '../src/i18n/screens/serviceAppsAdmin/en.ts';
import { trServiceAppsAdminScreens } from '../src/i18n/screens/serviceAppsAdmin/tr.ts';
import { enNodeSandboxScreens } from '../src/i18n/screens/nodeSandbox/en.ts';
import { trNodeSandboxScreens } from '../src/i18n/screens/nodeSandbox/tr.ts';
import { enRuntimeAppsScreens } from '../src/i18n/screens/runtimeApps/en.ts';
import { trRuntimeAppsScreens } from '../src/i18n/screens/runtimeApps/tr.ts';

import { MAIL_BLOCK_KEPT_STATES } from '../src/lib/mailBlock.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
// Second fix round: unreadable too (a link, not a regular file, too large):
// CelikPanel writes nothing and what nft loads from that path is the owner's.
const KEPT = ['owner_edited', 'foreign', 'unknown_origin', 'unreadable'];

// Second fix round: the kept states live in one place (lib/mailBlock.ts),
// which both cards read.
test('apps screen: with an owner-kept mail block file it says only that the file decides', () => {
  const card = read('../src/components/AdminServiceApps.tsx');
  for (const state of KEPT) assert.ok(MAIL_BLOCK_KEPT_STATES.includes(state), `${state} counts as kept`);
  assert.match(card, /const mail = mailBlockState\(sandbox\.gaps, sandbox\.egress_file\);\s*const egressKept = mail === 'kept';/);
  // The sentence that names open ports is not shown for a kept file.
  assert.match(card, /egressKept \? t\('svcapps\.sandbox\.smtpOwnerFile'\)\s*:\s*<>\{sandbox\.egress_loaded \? t\('svcapps\.sandbox\.smtp'/);
  for (const words of [enServiceAppsAdminScreens, trServiceAppsAdminScreens]) {
    const text = words['svcapps.sandbox.smtpOwnerFile'];
    assert.ok(text, 'the sentence exists in both languages');
    assert.ok(!/465|587|25\b/.test(text), `it names no port as open: ${text}`);
  }
  assert.match(enServiceAppsAdminScreens['svcapps.sandbox.smtpOwnerFile'], /owner keeps their own file for the mail block; that file decides/);
  assert.match(trServiceAppsAdminScreens['svcapps.sandbox.smtpOwnerFile'], /kendi dosyasını tutuyor; .* o dosya karar verir/);
});

test('Node.js card: with an owner-kept mail block file it says only that the file decides', () => {
  const card = read('../src/components/NodeSandboxCard.tsx');
  assert.match(card, /egress_file\?: string;/);
  for (const state of KEPT) assert.ok(MAIL_BLOCK_KEPT_STATES.includes(state), `${state} counts as kept`);
  assert.match(card, /const mail = mailBlockState\(v\.gaps, v\.egress_file\);/);
  assert.match(card, /t\(mail === 'kept' \? 'nodesandbox\.insideOwnerFile' : 'nodesandbox\.insideMail'\)/);
  for (const words of [enNodeSandboxScreens, trNodeSandboxScreens]) {
    const text = words['nodesandbox.insideOwnerFile'];
    assert.ok(text, 'the sentence exists in both languages');
    assert.ok(!/465|587|\b25\b/.test(text), `it names no mail port: ${text}`);
  }
  // The panel sends the state the card reads.
  assert.match(read('../../cmd/panel/node_sandbox.go'), /view\.EgressFile = caps\.EgressFile/);
});

test('Node.js card: the sentence says where mail can go, not that the rule asks for a login', () => {
  const en = enNodeSandboxScreens['nodesandbox.insideMail'];
  const tr = trNodeSandboxScreens['nodesandbox.insideMail'];
  assert.doesNotMatch(en, /with a login/);
  assert.doesNotMatch(tr, /bir girişle/);
  assert.match(en, /cannot send mail on port 25; their mail can go on port 465 or 587 to an outside mail provider, or to this server’s own mail service where CelikPanel opens it to sites\./);
  assert.match(tr, /25 numaralı porttan e-posta gönderemezler; e-postaları 465 ya da 587 numaralı porttan dışarıdaki bir posta sağlayıcısına ya da, CelikPanel onu sitelere açtıysa, bu sunucunun kendi posta hizmetine gidebilir\./);
});

test('tasks move preview: the mail ports sentence only where the block was written with its exception', () => {
  const card = read('../src/components/SiteLimitsCard.tsx');
  // 'ours' says the ports; no state (the block never written here) or an
  // unknown one says nothing of them.
  assert.match(card, /p\.mail_submission === 'ours' \? t\('slim\.tasks\.mail'\) : ''/);
  assert.doesNotMatch(card, /t\('slim\.tasks\.mailOwnerFile'\) : t\('slim\.tasks\.mail'\)/);
});

// Second fix round: the risk sheet now has the server's state and chooses its
// sentence from it, so the conditional clause a customer could neither check
// nor act on is gone (mail-rule-fix-round-2.test.mjs).
test('the runtime risk sheet no longer carries the owner-file clause', () => {
  assert.doesNotMatch(enRuntimeAppsScreens['runtime.risk.outbound_open'], /owner|file/);
  assert.doesNotMatch(trRuntimeAppsScreens['runtime.risk.outbound_open'], /sahibi|dosya/);
});
