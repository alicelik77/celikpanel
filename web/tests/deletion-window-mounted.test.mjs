// The deletion window's decisions, mounted (13 Dec 2026, review M8): the
// real Domains page follows a deletion through the real reader of its saved
// state and the real progress steps, with the server's answers fed in. Each
// of: finishing (calm, running), a finishing attempt that did not succeed
// (a known failure retried by itself: waiting, never "within a minute", never
// calm or completed), the server gave up (failed), finished (completed),
// still finishing after the bound (calm) and a state that could not be read
// (unknown). The follow only reads; the test counts every request.
//
// Silme penceresinin kararları, gerçek sayfa bağlanarak ve sunucunun
// yanıtları verilerek denenir: bitiriliyor, son deneme başarısız (kendiliğinden
// yeniden denenir), sunucu vazgeçti, bitti, sınırdan sonra hâlâ bitiriliyor,
// okunamadı.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import { compileSource, dataModule, domainDeletionQuestionURL, domainListURL, domainSubdomainsURL, reactURL, remoteURL, sharedLayer } from './fixtures/shared-layer.mjs';
import { enScreens, trScreens } from './locale-catalogue.mjs';

const unexpected = (file) => (specifier) => { throw new Error(`${file} imports ${specifier}`); };
const icons = ['ArrowDown', 'ArrowUp', 'Globe', 'Plus', 'Trash2', 'ExternalLink', 'Settings', 'Lock', 'HardDrive', 'Network', 'AlertTriangle', 'HelpCircle',
  'CheckCircle2', 'Clock', 'Loader2', 'XCircle', 'RefreshCw', 'Info', 'ChevronDown', 'ChevronRight', 'Search', 'X', 'MoreHorizontal',
  'Check', 'Copy', 'AlertCircle', 'CircleAlert', 'CircleHelp', 'CircleCheck', 'ArrowRight', 'ChevronLeft', 'Ban', 'MoreVertical', 'Hourglass'];
// Translation keys come back marked (#key), with their values, so a test reads
// which sentence was chosen and with what (a page treats a text equal to its
// key as a missing sentence).
const stub = dataModule(`
  import React from '${reactURL}';
  ${icons.map((name) => `export const ${name} = () => null;`).join('\n  ')}
  const t = (key, vars) => '#' + key + (vars ? JSON.stringify(vars) : '');
  export const useI18n = () => ({ t, locale: 'en' });
  export const useNavigate = () => () => {};
  export const Link = 'a';
  export const useSearchParams = () => [new URLSearchParams(''), () => {}];
  export const useAuth = () => ({ role: globalThis.testRole ?? 'admin' });
  export const captureToasts = () => () => {};
  export const showToast = () => {};
  export const AddDomainModal = () => null;
  export const KeptSiteRecords = () => null;
  export const PageHeader = () => null;
  export const BlockingProblems = () => null;
  export const DNSCheckToolNotice = () => null;
  export const DeletionWaitingGuide = () => null;
  export const SUBSCRIPTIONS_URL = null;
  export const decodeSubscriptions = (raw) => raw;
  export const INFRASTRUCTURE_ZONES_URL = null;
  export const decodeInfrastructureZones = () => [];
  export const infrastructureZonePath = () => '';
  export const hasAnyDomainAccess = () => true;
  export const hasDomainAccess = () => true;
  export const normalizeDomainAccess = (value) => value;
`);
const shared = sharedLayer(stub);
const pendingURL = compileSource('lib/domainDeletionPending.ts', unexpected('lib/domainDeletionPending.ts'));
const dateFormatURL = compileSource('lib/dateFormat.ts', unexpected('lib/dateFormat.ts'));
const guideURL = compileSource('lib/deletionGuide.ts', (specifier) => (
  specifier.endsWith('/domainDeletionPending') ? pendingURL : specifier.endsWith('/dateFormat') ? dateFormatURL : unexpected('lib/deletionGuide.ts')(specifier)
));
const { Domains } = await import(shared.compile('components/Domains.tsx', {
  '/lib/dateFormat': dateFormatURL,
  '/lib/domainDeletionPending': pendingURL,
  '/lib/deletionGuide': guideURL,
  '/lib/domainDeletionQuestion': domainDeletionQuestionURL,
  '/lib/domainSubdomains': domainSubdomainsURL,
  '/lib/domainList': domainListURL,
  '/lib/remote': remoteURL,
}));

const json = (status, body) => new Response(body === undefined ? null : JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
const running = { status: 'deletion_pending', stage: 'running', reason: 'deletion_running' };
const confirmed = { status: 'deletion_pending', stage: 'dns_removed', reason: 'dns_removal_confirmed', message: 'x' };
const retried = { ...confirmed, finish_failed: true, finish_failures: 2, next_check_at: '2026-12-13T12:20:00Z' };
const joinedRetried = { status: 'deletion_pending', stage: 'dns_removed', reason: 'remote_dns_removed_finishing', finish_failed: true, next_check_at: '2026-12-13T12:00:15Z' };
const gaveUp = { status: 'deletion_pending', stage: 'certificate_cleanup', reason: 'deletion_finish_failed', message: 'x' };

// Mounts the page with one pending domain whose saved deletion answers the
// given sequence (the last answer repeats), and returns how the window ended,
// every step list it showed and every request the page sent.
async function follow(sequence, role = 'admin', { waitForEnd = true } = {}) {
  let clock = Date.UTC(2026, 11, 13, 12, 0, 0);
  const realNow = Date.now;
  Date.now = () => clock;
  globalThis.testRole = role;
  globalThis.operationSteps = [];
  globalThis.operationEnds = [];
  const requests = [];
  let read = 0;
  globalThis.fetch = async (url, init) => {
    requests.push(`${init?.method ?? 'GET'} ${url}`);
    if (url === '/api/v1/domains') return json(200, [{ id: 7, domain_name: 'example.com', status: 'pending', created_at: '2026-12-01' }]);
    if (url === '/api/v1/domains/7/deletion-status') {
      const answer = sequence[Math.min(read, sequence.length - 1)];
      read++;
      return typeof answer === 'number' ? json(answer, answer === 204 ? undefined : { error: 'x' }) : json(200, answer);
    }
    return json(500, { error: 'not part of this test' });
  };
  // The window's 3 s pause moves the clock; every other timer never fires.
  globalThis.window = {
    setTimeout: (fn, ms) => { if (ms === 3000) { clock += 3000; setImmediate(fn); } return 1; },
    clearTimeout() {}, setInterval: () => 1, clearInterval() {},
    addEventListener() {}, removeEventListener() {}, location: { pathname: '/domains', search: '' },
    sessionStorage: { getItem: () => null, setItem() {}, removeItem() {} },
  };
  globalThis.document ??= { activeElement: null, getElementById: () => null, addEventListener() {}, removeEventListener() {} };
  let tree;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(Domains)); });
    await act(async () => {
      const turns = waitForEnd ? 5000 : 50;
      for (let turn = 0; turn < turns && globalThis.operationEnds.length === 0; turn++) await new Promise((resolve) => setImmediate(resolve));
    });
    if (waitForEnd) assert.equal(globalThis.operationEnds.length, 1, 'the window ended once');
    // What the waiting notice above the list says (its "why").
    const banner = tree.root.findAll((node) => typeof node.props?.why === 'string').map((node) => node.props.why);
    return { end: globalThis.operationEnds[0], steps: globalThis.operationSteps, requests, banner, elapsed: clock - Date.UTC(2026, 11, 13, 12, 0, 0) };
  } finally {
    if (tree) await act(async () => tree.unmount());
    Date.now = realNow;
  }
}

const stepOf = (steps, id) => steps.find((step) => step.id === id);
const onlyReads = (requests) => assert.deepEqual(requests.filter((line) => !line.startsWith('GET ')), [], 'the follow only reads');

test('finishing, then finished: the step runs calmly with no failure, the window ends completed', async () => {
  const { end, steps, requests } = await follow([running, confirmed, confirmed, 404]);
  const finishing = steps.find((list) => stepOf(list, 'certificates')?.note === '#domains.step.note.finishing');
  assert.ok(finishing, 'the finishing step was shown');
  assert.equal(stepOf(finishing, 'certificates').state, 'running');
  assert.equal(stepOf(finishing, 'dns').state, 'done');
  assert.ok(!steps.flat().some((step) => /finishRetry/.test(step.note ?? '')), 'no failure was said');
  assert.equal(end.state, 'done');
  assert.match(end.title, /^#domains\.deleted/);
  assert.ok(steps.at(-1).every((step) => step.state === 'done'));
  onlyReads(requests);
});

test('a finishing attempt that did not succeed is a known failure retried by itself: waiting, its next attempt, neither calm nor completed', async () => {
  for (const role of ['admin', 'customer']) {
    const { end, steps, requests, elapsed } = await follow([running, retried], role);
    const shown = steps.at(-1);
    const step = stepOf(shown, 'certificates');
    assert.equal(step.state, 'waiting', role);
    assert.match(step.note, /^#domains\.deletionGuide\.finishRetry\.step #domains\.deletionGuide\.finishRetry\.failures\{"n":2\} #domains\.deletionGuide\.finishRetry\.next\{"time":"[^"]+"\}$/);
    assert.ok(!steps.flat().some((item) => item.note === '#domains.step.note.finishing'), 'never the calm finishing note');
    // Past the bound the window ends, said as the failure being retried.
    assert.ok(elapsed > 120_000);
    assert.equal(end.state, 'blocked');
    assert.notEqual(end.calm, true);
    assert.equal(end.subtitle, '#domains.deletionGuide.finishRetry.title');
    assert.match(end.reason, /^#domains\.deletionGuide\.finishRetry\.why #domains\.deletionGuide\.finishRetry\.failures\{"n":2\} #domains\.deletionGuide\.finishRetry\.next/);
    assert.match(end.reason, role === 'admin' ? /finishRetry\.admin #domains\.step\.continuesAlone$/ : /finishRetry\.other #domains\.step\.continuesAlone$/);
    assert.doesNotMatch(end.reason, /deletionDNSRemoved|stillFinishing|within a minute/);
    onlyReads(requests);
  }
});

test('a joined server\'s failed finishing attempt is said the same way, without a count it does not keep', async () => {
  const { end, steps } = await follow([running, joinedRetried]);
  assert.equal(stepOf(steps.at(-1), 'certificates').state, 'waiting');
  assert.match(stepOf(steps.at(-1), 'certificates').note, /^#domains\.deletionGuide\.finishRetry\.step #domains\.deletionGuide\.finishRetry\.next\{"time":"[^"]+"\}$/);
  assert.equal(end.state, 'blocked');
  assert.notEqual(end.calm, true);
  assert.doesNotMatch(end.reason, /failures|deletionReason\.remote_dns_removed_finishing/);
});

test('a failed attempt followed by a successful one ends completed', async () => {
  const { end } = await follow([running, retried, retried, 404]);
  assert.equal(end.state, 'done');
});

test('the server gave up (three failed attempts): the window ends failed', async () => {
  const { end, steps, requests } = await follow([running, gaveUp]);
  assert.equal(end.state, 'failed');
  assert.match(end.reason, /^#domains\.deletionReason\.deletion_finish_failed/);
  assert.ok(steps.at(-1).some((step) => step.state === 'failed'));
  onlyReads(requests);
});

test('still finishing after the bound: the window ends calmly, nobody acts', async () => {
  const { end, steps, elapsed } = await follow([running, confirmed]);
  assert.ok(elapsed > 120_000 && elapsed < 130_000);
  assert.equal(end.state, 'blocked');
  assert.equal(end.calm, true);
  assert.equal(end.subtitle, '#domains.step.stillFinishing');
  assert.match(end.reason, /^#domains\.deletionDNSRemoved #domains\.step\.continuesAlone$/);
  assert.equal(stepOf(steps.at(-1), 'certificates').state, 'running');
});

test('a saved state that cannot be read for a minute ends unknown, never failed or completed', async () => {
  const { end, requests } = await follow([running, 500]);
  assert.equal(end.state, 'unknown');
  assert.match(end.reason, /^#domains\.step\.unread/);
  onlyReads(requests);
});

test('the notice above the list says a failed finishing attempt the same way, and the calm finishing as before', async () => {
  for (const role of ['admin', 'reseller']) {
    const { banner, end, requests } = await follow([retried], role, { waitForEnd: false });
    assert.equal(end, undefined, 'no window opens for a deletion this page did not start');
    assert.equal(banner.length, 1);
    assert.match(banner[0], /^#domains\.deletionGuide\.finishRetry\.why #domains\.deletionGuide\.finishRetry\.failures\{"n":2\} #domains\.deletionGuide\.finishRetry\.next\{"time":"[^"]+"\}/);
    assert.match(banner[0], role === 'admin' ? /finishRetry\.admin$/ : /finishRetry\.other$/);
    assert.doesNotMatch(banner[0], /deletionDNSRemoved/);
    onlyReads(requests);
  }
  const calm = await follow([confirmed], 'admin', { waitForEnd: false });
  assert.deepEqual(calm.banner, ['#domains.deletionDNSRemoved']);
});

test('the failed-attempt sentences say the failure, that it is retried, and who acts, in both languages', () => {
  const key = (name) => `domains.deletionGuide.finishRetry.${name}`;
  for (const screens of [enScreens, trScreens]) {
    for (const name of ['title', 'why', 'step', 'failures', 'next', 'admin', 'other']) assert.ok(screens[key(name)], name);
    assert.ok(screens[key('failures')].includes('{n}') && screens[key('next')].includes('{time}'));
    // Where the administrator reads why: the panel's log lines of both servers' finishing.
    assert.ok(screens[key('admin')].includes('sudo journalctl -u celikpanel-panel | grep "finishing the deletion"'));
    assert.doesNotMatch(screens[key('other')], /journalctl|sudo/);
  }
  assert.match(enScreens[key('why')], /did not succeed.*tries again by itself\.$/);
  assert.match(trScreens[key('why')], /başarılı olmadı.*kendiliğinden yeniden dener\.$/);
  assert.match(enScreens[key('admin')], /If it keeps failing, you read why/);
  assert.match(trScreens[key('admin')], /Başarısız olmayı sürdürürse nedeni panel günlüğünde okursunuz/);
  assert.match(enScreens[key('other')], /ask your provider/);
  assert.match(trScreens[key('other')], /sağlayıcınıza/);
  for (const screens of [enScreens, trScreens]) {
    for (const name of ['why', 'step', 'admin', 'other']) assert.doesNotMatch(screens[key(name)], /within a minute|bir dakika içinde/);
  }
  // Both servers' log lines carry the words the administrator searches for.
  const local = readFileSync(new URL('../../cmd/panel/remote_dns_deletion_resume.go', import.meta.url), 'utf8');
  assert.match(local, /deletion of %s: the DNS removal is confirmed; finishing the deletion failed/);
  assert.match(local, /joined-server deletion of %s: the DNS removal is confirmed; finishing the deletion did not succeed yet/);
});

// 16 Dec 2026 (lab of 15 Dec, item 9): a removal saved while the server's
// package run held it, or one whose answer was lost and whose result CelikPanel
// reads, is a wait CelikPanel carries on by itself: the DNS step waits with its
// own note (never "the result is not known"), and once the server deletes it
// the window ends completed. Reads only.
test('a removal waiting for a busy server, or whose result is read, waits by itself and ends completed', async () => {
  for (const reason of ['dns_removal_waits_for_packages', 'dns_removal_waits_for_server', 'dns_removal_result_reading']) {
    const waiting = { status: 'deletion_pending', stage: 'dns_cleanup', reason, follow_up: 'automatic', message: 'x' };
    const { end, steps, requests } = await follow([running, waiting, waiting, 404]);
    const shown = steps.find((list) => stepOf(list, 'dns')?.state === 'waiting');
    assert.ok(shown, `${reason}: the DNS step waited`);
    assert.equal(stepOf(shown, 'dns').note, reason === 'dns_removal_result_reading' ? '#domains.step.note.resultReading' : '#domains.step.note.serverBusy');
    assert.ok(!steps.flat().some((step) => step.state === 'failed'), `${reason}: nothing failed`);
    assert.equal(end.state, 'done', reason);
    onlyReads(requests);
  }
  for (const screens of [enScreens, trScreens]) {
    for (const reason of ['dns_removal_waits_for_packages', 'dns_removal_waits_for_server', 'dns_removal_result_reading']) {
      const text = screens[`domains.deletionReason.${reason}`];
      assert.ok(text, reason);
      assert.doesNotMatch(text, /nothing more happens by itself|kendiliğinden başka bir şey olmayacak|Retry this deletion|tekrar dene/);
    }
    assert.ok(screens['domains.step.note.serverBusy'] && screens['domains.step.note.resultReading']);
  }
  assert.match(enScreens['domains.deletionReason.dns_removal_waits_for_packages'], /installing or updating packages.*by itself once the server is free/);
  assert.match(trScreens['domains.deletionReason.dns_removal_waits_for_packages'], /paket kuruyor ya da güncelliyor.*sunucu boşalınca/);
});
