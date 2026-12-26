// "Finish" (26 December 2026): the button beside the reason that a package
// installation was cut off. The shipped flow, words, confirmation and refusal
// code against a stand-in server: it reads first, asks once, sends one POST
// that carries only its id, follows the recorded operation, and tells
// finished, still unfinished, stopped, busy, not begun and not known apart.
// "Tamamla" düğmesinin akışı: önce okur, bir kez sorar, tek istek gönderir.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { apiErrorURL, compileSource, confirmActionURL, dataModule, reactURL, remoteURL, requestIdentityURL } from './fixtures/shared-layer.mjs';
import { enPackageFinish } from '../src/i18n/packageFinish/en.ts';
import { trPackageFinish } from '../src/i18n/packageFinish/tr.ts';

const nothing = () => { throw new Error('imports nothing'); };
const enURL = compileSource('i18n/packageFinish/en.ts', nothing);
const trURL = compileSource('i18n/packageFinish/tr.ts', () => enURL);
const wordsURL = compileSource('i18n/packageFinish.ts', (specifier) => (specifier.endsWith('/en') ? enURL : trURL));
const componentNameURL = compileSource('lib/componentName.ts', nothing);
const admissionURL = compileSource('lib/panelUpdateAdmission.ts', nothing);
const signalURL = compileSource('lib/packageFinishSignal.ts', () => reactURL);
const table = { '/packageFinishSignal': signalURL, '/packageFinish': wordsURL, '/apiError': apiErrorURL, '/componentName': componentNameURL, '/confirmAction': confirmActionURL,
  '/panelUpdateAdmission': admissionURL, '/remote': remoteURL, '/requestIdentity': requestIdentityURL };
const flowURL = compileSource('lib/packageFinish.ts', (specifier) => {
  const found = Object.entries(table).find(([suffix]) => specifier.endsWith(suffix));
  if (!found) throw new Error('lib/packageFinish.ts imports ' + specifier);
  return found[1];
});
const { finishPackages, followPackageFinish } = await import(flowURL);
const { registerConfirmHost } = await import(confirmActionURL);

const PATH = '/api/v1/service/packages/finish';
const SCAN = '/api/v1/managed-services/scan';
const answer = (body, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const t = (key) => (key === 'err.service_operation_busy' ? 'Another operation is running.' : key);
const words = { locale: 'en', t, next: 'same' };
const operation = (status, extra = {}) => ({ id: 'op1', kind: 'package_finish', service_id: 'packages', status, phase: 'finishing', ...extra });
const ended = (status, result, code) => operation(status, { phase: 'scanning', result, ...(code ? { error: { code, message: 'English' } } : {}) });

// One press against a server: `state` answers the question, `post` the
// confirmation, `reads` the recorded operation, one after another.
async function press({ state, post, reads = [], confirm = true, run = () => finishPackages(words) }) {
  const seen = { requests: [], windows: [] };
  const real = globalThis.setTimeout, said = console.error;
  console.error = (error) => { if (!/reset/.test(String(error))) said(error); };
  globalThis.setTimeout = (fn, ms, ...rest) => real(fn, ms > 100 && ms < 5000 ? 0 : ms, ...rest);
  globalThis.fetch = async (input, init = {}) => {
    const url = String(input);
    seen.requests.push({ url, method: init.method ?? 'GET', body: init.body, headers: init.headers });
    if (url === PATH && (init.method ?? 'GET') === 'GET') { if (state instanceof Error) throw state; return answer(state); }
    if (url === PATH) return post();
    if (url === SCAN) return answer({});
    const next = reads.length > 1 ? reads.shift() : reads[0];
    if (next instanceof Error) throw next;
    return next === undefined ? answer({ operation: null }, 404) : answer({ operation: next });
  };
  const release = registerConfirmHost(async (request) => {
    const shown = { ...request, steps: [] };
    seen.windows.push(shown);
    if (!request.follow && !confirm) return false;
    const end = await request.action({ steps: (steps) => shown.steps.push(steps) }, { option: false, typed: '' });
    shown.end = end;
    return true;
  });
  try {
    seen.finished = await run();
  } finally {
    release();
    console.error = said;
    globalThis.setTimeout = real;
  }
  seen.posts = seen.requests.filter((request) => request.method === 'POST' && request.url !== SCAN);
  seen.scans = seen.requests.filter((request) => request.url === SCAN).length;
  seen.end = seen.windows.at(-1)?.end;
  return seen;
}
const unfinished = { state: 'unfinished', packages: ['nginx', 'redis-server'], reinstall: ['redis-server'] };
const accepted = () => answer({ operation: operation('queued', { phase: 'queued' }) }, 202);

test('one press reads, asks with the names, sends one request without a command or a name, and ends finished', async () => {
  const seen = await press({ state: unfinished, post: accepted,
    reads: [operation('running'), operation('running', { phase: 'scanning' }), ended('succeeded', { outcome: 'finished', packages: ['nginx', 'redis-server'], held: [] })] });
  assert.equal(seen.requests[0].method, 'GET', 'the state is read before anything is asked');
  const question = seen.windows[1];
  assert.match(question.message, /nginx, redis-server/);
  assert.match(question.message, /package manager finishes them/);
  assert.match(question.message, /may restart/);
  assert.match(question.message, /Installed again .*: redis-server\./);
  assert.match(question.message, /packages that are not here yet, those are installed too/);
  assert.doesNotMatch(JSON.stringify(question.kept), /No other package is|installed or updated/);
  assert.deepEqual(question.kept, [enPackageFinish['pkgfin.keptSettings'], enPackageFinish['pkgfin.keptPackages']]);
  assert.equal(seen.posts.length, 1);
  assert.deepEqual(Object.keys(JSON.parse(seen.posts[0].body)), ['request_id'], 'nothing but the id leaves the browser');
  assert.match(JSON.parse(seen.posts[0].body).request_id, /^[a-f0-9]{32}$/);
  assert.equal(seen.end.state, 'done');
  assert.match(seen.end.message, /nginx, redis-server/);
  assert.match(seen.end.message, /start the operation that was cut off again/);
  assert.deepEqual(question.steps.at(-1).map((step) => step.state), ['done', 'done', 'done']);
  assert.ok(question.steps.some((steps) => steps[1].state === 'running' && steps[2].state === 'pending'));
  assert.ok(question.steps.some((steps) => steps[1].state === 'done' && steps[2].state === 'running'));
  assert.equal(seen.finished, true);
});

test('Cancel sends nothing', async () => {
  const seen = await press({ state: unfinished, confirm: false });
  assert.equal(seen.windows.length, 2);
  assert.equal(seen.posts.length, 0);
  assert.equal(seen.finished, false);
});

test('nothing unfinished, another package task, an unread state and another package manager start nothing', async () => {
  for (const [state, end, text] of [
    [{ state: 'none', packages: [] }, 'done', /Nothing was changed/],
    [{ state: 'busy', packages: [], holder: { kind: 'automatic_upgrade', unit: 'apt-daily-upgrade.service', running_seconds: 40 } }, 'blocked', /automatic updates \(apt-daily-upgrade\.service\)/],
    [{ state: 'busy', packages: [], holder: { kind: 'command', command: 'apt-get', running_seconds: 40 } }, 'blocked', /the command apt-get/],
    [{ state: 'busy', packages: [] }, 'blocked', /Another package task is running/],
    [{ state: 'unknown', packages: [] }, 'unknown', /could not say which packages/],
    [new Error('offline'), 'unknown', /could not say which packages/],
    [{ state: 'unsupported', packages: [] }, 'blocked', /does not finish packages on this kind of server/],
  ]) {
    const seen = await press({ state });
    assert.equal(seen.windows.length, 1, JSON.stringify(state));
    assert.equal(seen.end.state, end);
    assert.match(seen.end.message ?? seen.end.reason, text);
    assert.equal(seen.posts.length, 0);
    assert.equal(seen.finished, state.state === 'none');
    // Finished by something else: the stored list of programs is older than that, so the server looks once more.
    assert.equal(seen.scans, state.state === 'none' ? 1 : 0);
  }
});

test('every end of the work says its own thing', async () => {
  for (const [result, code, state, patterns] of [
    [{ outcome: 'still_unfinished', remaining: ['nginx'], reason: 'dpkg: error processing package nginx' }, 'package_finish_unfinished', 'failed', [/still unfinished: nginx/, /own words: dpkg: error processing package nginx/, /press Finish again/]],
    [{ outcome: 'still_unfinished', remaining: ['nginx'], recovered: true }, 'package_finish_unfinished', 'failed', [/was cut off before it ended/, /nginx/]],
    [{ outcome: 'needs_more', removes: ['apache2'], changes: ['libssl3'] }, 'package_finish_needs_more', 'blocked', [/would remove: apache2/, /change these installed packages: libssl3/, /apt-get install --fix-broken/]],
    [{ outcome: 'busy', holder: { kind: 'command', command: 'dpkg', running_seconds: 1 } }, 'package_finish_busy', 'blocked', [/the command dpkg/]],
    [{ outcome: 'not_started', reason: 'no space left' }, 'package_finish_not_started', 'blocked', [/did not begin, and nothing was changed/, /no space left/]],
    [{ outcome: 'unknown' }, 'package_finish_unknown', 'unknown', [/is not known/]],
    [{ outcome: 'something new' }, 'package_finish_unknown', 'unknown', [/is not known/]],
  ]) {
    const seen = await press({ state: unfinished, post: accepted, reads: [ended('failed', result, code)] });
    assert.equal(seen.end.state, state, result.outcome);
    for (const pattern of patterns) assert.match(seen.end.reason, pattern);
    assert.doesNotMatch(seen.end.reason, /undefined|English|\{\w+\}/);
    assert.equal(seen.finished, false);
  }
  const added = await press({ state: unfinished, post: accepted, reads: [ended('succeeded', { outcome: 'finished', packages: ['dovecot-sieve'], added: ['dovecot-core'] })] });
  assert.match(added.end.message, /Finished: dovecot-sieve\. Installed because they need them: dovecot-core\. Next/);
  const held = await press({ state: unfinished, post: accepted, reads: [ended('succeeded', { outcome: 'finished', packages: ['vsftpd'], held: ['vsftpd'] })] });
  assert.equal(held.end.state, 'done');
  assert.match(held.end.kept.title, /Kept closed: .*vsftpd/);
  assert.match(held.end.kept.rows[0], /Installing it again opens it/);
});

test('a lost answer is looked up by its id and never sent again; a refusal starts nothing', async () => {
  const lost = await press({ state: unfinished, post: () => { throw new Error('reset'); }, reads: [operation('running'), ended('succeeded', { outcome: 'finished', packages: ['nginx'] })] });
  assert.equal(lost.posts.length, 1);
  assert.match(lost.requests.find((request) => request.url.includes('request_id=')).url, new RegExp(JSON.parse(lost.posts[0].body).request_id));
  assert.equal(lost.end.state, 'done');
  const gone = await press({ state: unfinished, post: () => { throw new Error('reset'); } });
  assert.equal(gone.posts.length, 1);
  assert.equal(gone.end.state, 'unknown');
  const refused = await press({ state: unfinished, post: () => answer({ error: 'busy', code: 'service_operation_busy' }, 409) });
  assert.equal(refused.end.state, 'blocked');
  assert.match(refused.end.reason, /^Another operation is running\.$/);
});

test('a run that is still going on is followed, never started a second time', async () => {
  const again = await press({ state: { ...unfinished, operation: operation('running') }, reads: [ended('succeeded', { outcome: 'finished', packages: ['nginx'] })] });
  assert.equal(again.windows.length, 1);
  assert.equal(again.posts.length, 0);
  assert.equal(again.end.state, 'done');
  const reload = await press({ run: () => followPackageFinish(operation('running'), words), reads: [ended('succeeded', { outcome: 'finished', packages: ['nginx'] })] });
  assert.equal(reload.windows.length, 1);
  assert.equal(reload.posts.length, 0);
  const other = await press({ run: () => followPackageFinish({ ...operation('running'), kind: 'service_install' }, words) });
  assert.equal(other.windows.length, 0);
});

// --- The button beside the reason --------------------------------------------------
const screen = dataModule(`import React from '${reactURL}';
export const useI18n = () => ({ locale: globalThis.finishLocale, t: (key) => key });
export const Button = (props) => React.createElement('button', props);
export const CopyCommand = (props) => React.createElement('copy-command', props);
export const rereadPrograms = async () => { globalThis.finishReread += 1; };
export const readUnfinishedPackages = async () => ({ state: globalThis.finishState });
export const finishPackages = async (words) => { globalThis.finishPressed.push(words.next); return globalThis.finishAnswer; };`);
const { default: PackageFinish } = await import(compileSource('components/PackageFinish.tsx', (specifier) => (specifier.endsWith('/i18n/packageFinish') ? wordsURL : specifier.endsWith('/packageFinishSignal') ? signalURL : screen)));
const command = 'sudo dpkg --configure -a';
async function mount(state, props = {}) {
  Object.assign(globalThis, { finishState: state, finishPressed: [], finishAnswer: true, finishLocale: 'tr', finishReread: 0 });
  let tree;
  await act(async () => { tree = Renderer.create(React.createElement(PackageFinish, { command, next: 'setup', ...props })); });
  return tree;
}
const button = (tree) => tree.root.findAllByType('button')[0];

test('the button stands before the command, only where the server can do it', async () => {
  for (const state of ['unfinished', 'busy', 'unknown']) {
    const tree = await mount(state);
    assert.equal(button(tree).props.children, 'Tamamla');
    assert.equal(tree.root.findByType('copy-command').props.command, command, 'the command stays as the second way');
    assert.equal(tree.root.findByType('copy-command').props.label, trPackageFinish['pkgfin.orCommand']);
  }
  const other = await mount('unsupported');
  assert.equal(button(other), undefined);
  assert.equal(other.root.findByType('copy-command').props.command, command);
  assert.equal(other.root.findByType('copy-command').props.label, undefined);
  const none = await mount('none');
  assert.equal(button(none), undefined);
  assert.match(JSON.stringify(none.toJSON()), /artık yarım kalan paket yok/);
});

test('a finished press clears the reason; one that did not finish keeps the button', async () => {
  const calls = [];
  const tree = await mount('unfinished', { onFinished: () => calls.push('finished') });
  await act(async () => { await button(tree).props.onClick(); });
  assert.deepEqual(globalThis.finishPressed, ['setup']);
  assert.deepEqual(calls, ['finished']);
  assert.equal(button(tree), undefined);
  const again = await mount('unfinished', { onFinished: () => assert.fail('it did not finish') });
  globalThis.finishAnswer = false;
  await act(async () => { await button(again).props.onClick(); });
  assert.equal(button(again).props.children, 'Tamamla');
});

// 26 December 2026, real-system re-try: another package task was running, then
// everything was finished without this button; the list still said "stopped".
test('packages finished without this button bring the lists up to date', async () => {
  const tree = await mount('busy');
  globalThis.finishAnswer = false;
  globalThis.finishState = 'none';
  await act(async () => { await button(tree).props.onClick(); });
  assert.equal(button(tree), undefined);
  assert.equal(globalThis.finishReread, 1);
  await mount('none');
  assert.equal(globalThis.finishReread, 0, 'a page that opens with nothing unfinished asks for nothing');
});

// The window can be opened by another button of the page. A failure message
// over it covered it on a phone and stayed beside "no package is unfinished".
test('the failure message steps aside for the window whoever opened it, and goes when the packages are finished', async () => {
  const { packageFinishOpened, packageFinishClosed } = await import(signalURL);
  const plain = dataModule(`import React from '${reactURL}';
export const useI18n = () => ({ locale: 'en', t: (key) => key });
export const ErrorBanner = (props) => React.createElement('error-banner', props);
export const PackageRepair = (props) => React.createElement('package-repair', props);
export const X = () => null, Loader2 = X, AlertTriangle = X, WifiOff = X, CopyCommand = X, Button = X, KeepWords = X;
export const decodeDbmState = () => null, dbManagerTranslation = (l, k) => k, dbmWordsIn = () => '', operationError = () => null, componentOperationGuidance = () => ({}),
  componentOperationPhaseKey = () => '', installedStepLeft = () => false, removalOperationPhase = () => ({}), INSTALL_TOGETHER_KIND = 'a', REMOVE_TOGETHER_KIND = 'b';
export const operationFailureCommand = (failure) => failure.vars?.command, operationFailureSentence = () => undefined;`);
  const overlayURL = compileSource('components/OperationOverlay.tsx', (specifier) => (specifier.endsWith('/packageFinishSignal') ? signalURL : plain));
  const { default: Overlay } = await import(overlayURL);
  let dismissed = 0;
  let tree;
  const failure = { message: 'x', reason: 'package_manager_interrupted', vars: { command } };
  await act(async () => { tree = Renderer.create(React.createElement(Overlay, { failure, dismissLabel: 'Close', onDismiss: () => { dismissed += 1; } }), { createNodeMock: () => ({ focus() {} }) }); });
  const hidden = () => /\bhidden\b/.test(tree.root.findByProps({ role: 'alert' }).props.className.replace('overflow-hidden', ''));
  assert.equal(hidden(), false);
  await act(async () => { packageFinishOpened(); });
  assert.equal(hidden(), true, 'the window is not covered');
  await act(async () => { packageFinishClosed(false); });
  assert.equal(hidden(), false, 'not finished: the message is still true');
  assert.equal(dismissed, 0);
  await act(async () => { packageFinishOpened(); packageFinishClosed(true); });
  assert.equal(dismissed, 1);
  // A failure that is not about packages stays.
  let other = 0;
  await act(async () => { Renderer.create(React.createElement(Overlay, { failure: { message: 'y' }, dismissLabel: 'Close', onDismiss: () => { other += 1; } }), { createNodeMock: () => ({ focus() {} }) }); });
  await act(async () => { packageFinishClosed(true); });
  assert.equal(other, 0);
});

test('a message or a window end gets the same button, only for a command that repairs packages', async () => {
  const { repairFix } = await import(compileSource('components/PackageRepair.tsx', () => dataModule('export const ErrorBanner = () => null, CopyCommand = () => null;')));
  const source = (path) => readFileSync(new URL('../src/' + path, import.meta.url), 'utf8');
  const button = (command) => repairFix({ message: '', ...(command ? { vars: { command } } : {}) }, { locale: 'en', t });
  for (const command of ['sudo dpkg --configure -a', 'sudo apt-get install --reinstall nginx', 'sudo apt-get install --fix-broken']) {
    assert.equal(button(command)?.label, 'services.operation.finishPackages', command);
  }
  assert.equal(button('sudo systemctl restart nginx'), undefined);
  assert.equal(button(''), undefined);
  // The PostgreSQL version's removal and the two removals that ended after the program was stopped carry it.
  assert.match(source('components/PostgreSQLClusters.tsx'), /pgc\.removeMajor\.failed'\) \}\), fix: repairFix\(problem, \{ t, locale \}\)/);
  assert.equal(source('components/ServiceList.tsx').split("'services.actionFailed'), { action: repairFix(error, { t, locale }) })").length, 3);
});

test('both languages have every word, with the same values', () => {
  const values = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((match) => match[1]).sort();
  assert.deepEqual(Object.keys(trPackageFinish), Object.keys(enPackageFinish));
  for (const key of Object.keys(enPackageFinish)) assert.deepEqual(values(trPackageFinish[key]), values(enPackageFinish[key]), key);
});
