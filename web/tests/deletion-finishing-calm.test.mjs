// Deleting a domain, 13 Dec 2026 (owner: waiting is not failing). On a joined
// server the window ended red, "Not completed", while the server was still
// finishing the deletion by itself after the main DNS server confirmed the
// removal. Now a deletion whose removal from DNS is confirmed keeps its step
// running with one true sentence and ends "completed" when the domain is gone;
// past a bound it ends calmly, "still finishing by itself", saying what is
// done, that nobody acts and what to do after ten minutes. A real failure
// (three failed finishing attempts) stays a failure. The polling only reads.
// The databases step never says "No databases to handle" before it knows.
//
// Alan adı silme: DNS'ten kaldırma doğrulandıktan sonra sunucunun kendiliğinden
// bitirdiği silme kırmızı "Tamamlanmadı" ile bitmez; adım sürer, sınır
// aşılınca sakin biçimde "kendiliğinden bitiriliyor" der.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { dataModule, domainDeletionQuestionURL, reactURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const read = (path) => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8');
const finishing = await import('../src/lib/domainDeletionPending.ts');

test('the confirmed removal that this server finishes by itself is waiting, not failing; three failed attempts stay a failure', () => {
  for (const reason of ['remote_dns_removed_finishing', 'dns_removal_confirmed']) {
    assert.equal(finishing.domainDeletionFinishesByItself(reason), true, reason);
  }
  for (const reason of ['deletion_finish_failed', 'remote_dns_removal_confirming', 'remote_dns_removal_refused', 'deletion_incomplete', '']) {
    assert.equal(finishing.domainDeletionFinishesByItself(reason), false, reason);
  }
  // The joined server's own tries: a scan every 10 s, then after 15, 30 and
  // 60 s (cmd/panel remote_dns_deletion_resume.go). The bound covers them.
  const resume = readFileSync(new URL('../../cmd/panel/remote_dns_deletion_resume.go', import.meta.url), 'utf8');
  assert.match(resume, /remoteDNSDeletionFirstDelay\s+= 15 \* time\.Second/);
  assert.match(resume, /remoteDNSDeletionScanInterval = 10 \* time\.Second/);
  assert.ok(finishing.DELETION_FINISHING_BOUND_MS >= (15 + 30 + 60) * 1000 && finishing.DELETION_FINISHING_BOUND_MS <= 5 * 60_000);
});

test('the window follows the finishing by reading only, keeps the step running and ends calmly past the bound', () => {
  const domains = read('components/Domains.tsx');
  const follow = domains.slice(domains.indexOf('const followDeletion = async'), domains.indexOf('const watchRunningDeletion'));
  // The finishing is handled before the check that ends the window on a
  // reason CelikPanel does not carry on by itself (that check drew it red).
  const branch = follow.indexOf('if (domainDeletionFinishesByItself(reason)) {');
  assert.ok(branch > 0 && branch < follow.indexOf('if (!domainDeletionBlocksRetry(reason) ||'));
  const body = follow.slice(branch, follow.indexOf('finishingSince = null;'));
  assert.match(body, /Date\.now\(\) - finishingSince > DELETION_FINISHING_BOUND_MS/);
  assert.match(body, /state: 'blocked', calm: true, subtitle: t\('domains\.step\.stillFinishing'\)/);
  assert.match(body, /\$\{pendingMessage\(reason, detail, next, 'window'\)\} \$\{t\('domains\.step\.continuesAlone'\)\}/);
  assert.match(body, /continue;/);
  // Reading only: the follow never sends a change.
  assert.doesNotMatch(follow, /method:|fetch\(|sendDelete|deleteDomain/);
  // The finishing step is the certificates (what is left), running.
  assert.match(domains, /dns_removed: 'certificates'/);
  assert.match(domains, /const step = stage === 'deleted' \? 'finish' : finishing \? 'certificates' : STAGE_STEP\[stage\];/);
  // (13 Dec 2026, review S1: a finishing attempt that did not succeed waits
  // for the next attempt; tests/deletion-window-mounted.test.mjs.)
  assert.match(domains, /const current: OperationStep\['state'\] = failed \? 'failed' : waiting && \(!finishing \|\| retried\) \? 'waiting' : 'running';/);
  // A wait CelikPanel carries on by itself past the window's ten minutes is calm too.
  assert.match(follow, /if \(continuesByItself\(reason, next\.followUp\)\) return pendingEnd\(name, report, saved\.stage, reason, detail, stepSince, next\);/);
  assert.match(domains, /return \{ state: 'blocked', subtitle: t\('domains\.step\.rechecksAlone'\), calm: true,/);
  // The databases step knows only from the deletion's own answer.
  assert.match(domains, /domainDeletionDatabasesDone\(t, keptByDomain\.current\.get\(name\) \?\? null, answeredDeletions\.current\.has\(name\)\)/);
  assert.match(domains, /if \(res\.ok\) answeredDeletions\.current\.add\(name\);/);
});

test('the databases step does not say "none" before the deletion answered, nor "as you chose" to someone who did not choose', async () => {
  const question = await import(domainDeletionQuestionURL);
  const t = (key, vars) => (vars ? `${key}(n=${vars.n})` : key);
  assert.equal(question.domainDeletionDatabasesDone(t, null), 'domains.step.done.noDatabases');
  assert.equal(question.domainDeletionDatabasesDone(t, null, true), 'domains.step.done.noDatabases');
  // Review M4 (13 Dec 2026): not known (followed without this deletion's
  // answer) claims nothing about a choice.
  assert.equal(question.domainDeletionDatabasesDone(t, null, false), 'domains.step.done.databasesStep');
  const chose = { choice: 'keep', databases: [], deleted: [], databaseFailure: null, mail: null, backups: null };
  assert.equal(question.domainDeletionDatabasesDone(t, chose, true), 'domains.step.done.databases');
  assert.equal(question.domainDeletionDatabasesDone(t, chose, false), 'domains.step.done.databasesStep');
  const kept = { choice: 'keep', databases: ['shop'], deleted: [], databaseFailure: null, mail: null, backups: null };
  assert.equal(question.domainDeletionDatabasesDone(t, kept, false), 'domains.step.done.databasesKept(n=1)');
});

test('the new sentences say who acts in both languages', () => {
  assert.match(enScreens['domains.step.note.finishing'], /confirmed.*by itself; nobody needs to act\.$/);
  assert.match(trScreens['domains.step.note.finishing'], /doğrulandı.*kendiliğinden.*kimsenin bir şey yapması gerekmiyor\.$/);
  assert.match(enScreens['domains.step.stillFinishing'], /^Still finishing by itself; nobody needs to act$/);
  assert.equal(trScreens['domains.step.stillFinishing'], 'Hâlâ kendiliğinden bitiriliyor; kimsenin bir şey yapması gerekmiyor');
  assert.equal(enScreens['domains.step.done.databases'], 'Databases handled as you chose');
  assert.equal(trScreens['domains.step.done.databases'], 'Veritabanları seçiminize göre işlendi');
  assert.equal(enScreens['domains.step.done.databasesStep'], 'Databases step done');
  assert.equal(trScreens['domains.step.done.databasesStep'], 'Veritabanı adımı bitti');
  // What to do after ten minutes is in the reason's own sentence.
  assert.match(enScreens['domains.deletionReason.remote_dns_removed_finishing'], /nobody needs to do anything\. If this message stays for more than ten minutes, delete the domain again/);
  assert.match(enScreens['domains.deletionDNSRemoved'], /nobody needs to do anything\. If this message stays for more than ten minutes, use “Retry this deletion”/);
});

const stub = dataModule(`
  import React from '${reactURL}';
  export const AlertTriangle = () => null, HelpCircle = () => null, CheckCircle2 = () => null, Clock = () => null, Loader2 = () => null, XCircle = () => null;
  export const useI18n = () => ({ t: (key) => key, locale: 'en' });
  export const useNavigate = () => () => {};
  export const captureToasts = () => () => {};
  export const showToast = () => {};
`);
const shared = sharedLayer(stub);
const { default: OperationProgress } = await import(shared.compile('components/OperationProgress.tsx'));

test('a calm ending is drawn neither red nor as a warning; other endings keep their marks', async () => {
  globalThis.window = { setInterval, clearInterval, setTimeout, clearTimeout };
  globalThis.document ??= { activeElement: null, getElementById: () => null, addEventListener() {}, removeEventListener() {} };
  const draw = async (end) => {
    let tree;
    await act(async () => {
      tree = Renderer.create(React.createElement(OperationProgress, {
        title: 'Deleting example.com', tone: 'danger', startedAt: 0, onClose() {},
        steps: [{ id: 'certificates', label: 'Removing certificates', state: 'running', note: 'n' }], end,
      }));
    });
    const dialog = tree.root.findAll((node) => node.props.id === 'operation-progress')[0];
    const box = tree.root.findAll((node) => node.type === 'p' && node.props['data-operation-end'] !== undefined)[0];
    const out = { tone: dialog.props.tone, description: dialog.props.description, calm: box.props['data-operation-calm'], className: box.props.className, role: box.props.role };
    await act(async () => tree.unmount());
    return out;
  };
  const calm = await draw({ state: 'blocked', calm: true, subtitle: 'Still finishing by itself; nobody needs to act', reason: 'r' });
  assert.equal(calm.tone, 'default');
  assert.equal(calm.description, 'Still finishing by itself; nobody needs to act');
  assert.equal(calm.calm, '');
  assert.doesNotMatch(calm.className, /danger|warning/);
  assert.equal(calm.role, 'status');
  const waiting = await draw({ state: 'blocked', reason: 'r' });
  assert.equal(waiting.tone, 'danger');
  assert.equal(waiting.calm, undefined);
  assert.match(waiting.className, /warning/);
  const failed = await draw({ state: 'failed', calm: true, reason: 'r' });
  assert.match(failed.className, /danger/);
});
