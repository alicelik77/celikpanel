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

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const KEPT = ['owner_edited', 'foreign', 'unknown_origin'];

test('apps screen: with an owner-kept mail block file it says only that the file decides', () => {
  const card = read('../src/components/AdminServiceApps.tsx');
  for (const state of KEPT) assert.match(card, new RegExp(`const egressKept = [^;]*'${state}'`), `${state} counts as kept`);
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
  for (const state of KEPT) assert.match(card, new RegExp(`const egressKept = [^;]*'${state}'`), `${state} counts as kept`);
  assert.match(card, /t\(egressKept \? 'nodesandbox\.insideOwnerFile' : 'nodesandbox\.inside', \{ count: v\.sandboxed \}\)/);
  for (const words of [enNodeSandboxScreens, trNodeSandboxScreens]) {
    const text = words['nodesandbox.insideOwnerFile'];
    assert.ok(text && text.includes('{count}'), 'the sentence exists in both languages with its count');
    assert.ok(!/465|587|\b25\b/.test(text), `it names no mail port: ${text}`);
  }
  // The panel sends the state the card reads.
  assert.match(read('../../cmd/panel/node_sandbox.go'), /view\.EgressFile = caps\.EgressFile/);
});

test('the runtime risk sheet has no mail block state, so its sentence is true with an owner-kept file too', () => {
  assert.match(enRuntimeAppsScreens['runtime.risk.outbound_open'], /unless the server’s owner keeps their own file for the mail block, which then decides/);
  assert.match(trRuntimeAppsScreens['runtime.risk.outbound_open'], /sunucu sahibi posta engeli için kendi dosyasını tutuyorsa karar o dosyanındır/);
});
