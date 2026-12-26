import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import ts from 'typescript';

// Owner report, 2026-10-08, on a released panel: "When I leave the page for a
// while it goes to 'License status could not be checked'. When I come back it
// returns to the page, but not where I left it." The license was fine.
//
// What these tests hold: a gate replaces the screen only on a KNOWN negative. An
// unknown or merely not yet refreshed state keeps the mounted page, with what
// the owner typed, and makes it unreachable until the server confirms access.
// Component tests only; timer throttling and focus events need a browser.
//
// Sahip bildirimi, 8 Ekim 2026: sayfadan ayrilinca "Lisans durumu kontrol
// edilemedi" ekrani geliyor, donunce sayfa kaldigi yerde olmuyordu. Bu testler,
// ekrani yalnizca BILINEN olumsuz sonucun degistirdigini sabitler.
const require = createRequire(import.meta.url);
const reactURL = pathToFileURL(require.resolve('react')).href;
const dataModule = source => 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
const source = path => readFileSync(new URL(path, import.meta.url), 'utf8');
const compile = path => ts.transpileModule(source(path), { compilerOptions: { jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;
const link = (path, resolve) => dataModule(`import React from '${reactURL}';\n` + compile(path)
  .replace(/from ['"]([^'"]+)['"]/g, (_, specifier) => `from '${specifier === 'react' ? reactURL : resolve(specifier)}'`)
  .replace(/import\(['"]([^'"]+)['"]\)/g, (_, specifier) => `import('${resolve(specifier)}')`));

const stub = dataModule(`import React from '${reactURL}';
 const fixture = () => globalThis.holdTest;
 export const useI18n = () => ({ t: key => key, locale: 'en', screensReady: fixture().screensReady !== false, screensFailed: false });
 export const useAuth = () => fixture().auth;
 export const useNavigate = () => fixture().navigate;
 export const useLocation = () => ({ pathname: fixture().pathname || '/settings' });
 export const api = { me: (signal, onUnauthorized) => fixture().me(signal, onUnauthorized), demoAccounts: async () => [] };
 export const createPortal = node => node;
 export const Button = props => React.createElement('button', props);
 export const Spinner = () => null;
 export const Dialog = props => React.createElement('dialog', { id: props.id, 'aria-busy': props.busy }, props.title, React.createElement('p', null, props.description), props.children, props.actions);
 export const RecoveryStatus = props => React.createElement('section', { 'data-operation': props.username, unfinishedOnly: props.unfinishedOnly });
 export const RecoveryAccess = props => React.createElement('aside', { cause: props.cause, checking: props.checking, user: props.user, onRetry: props.onRetry }, 'recovery');
 export const LicenseLockScreen = props => React.createElement('aside', { ...props, cause: 'lock' }, 'locked');
 export const usePanelHandover = (username, enabled) => (enabled && fixture().handover) || null;
 export const handoverAddress = host => 'https://' + host;
 export const PanelAddressHint = () => null, BrandMark = () => null, ThemeSwitcher = () => null, SkinSwitcher = () => null, LanguageSwitcher = () => null;
 export const ShieldCheck = () => null, Users = () => null, User = () => null, Eye = () => null, EyeOff = () => null;
 export const useAccessGuidance = () => null;
 export const takeSessionProofStorageNotice = () => false, sessionProofNotDelivered = () => null;
 export const AddressLink = props => React.createElement('a', { href: props.href }, props.address);
`);
const accessURL = dataModule(compile('../src/lib/accessObservation.ts'));
// The first-read quiet time, the update hint and the error reader are the real ones (2026-10-10).
const quietURL = link('../src/lib/quietRead.ts', () => stub);
const observationURL = dataModule(compile('../src/lib/recoveryObservation.ts'));
const apiErrorURL = dataModule(compile('../src/lib/apiError.ts'));
// The sign-in page's reason (security lane A1) is one real module shared by the session reads, the gate and the form.
const refusalURL = dataModule(compile('../src/auth/signinRefusal.ts'));
// "The panel answers" (alpha.166): the rule and the reload that waits for it are the real ones.
const panelAnswerURL = dataModule(compile('../src/lib/panelAnswer.ts'));
const real = (specifier, otherwise) => specifier.endsWith('/quietRead') ? quietURL : specifier.endsWith('/recoveryObservation') ? observationURL
  : specifier.endsWith('/apiError') ? apiErrorURL : specifier.endsWith('/signinRefusal') ? refusalURL
  : specifier.endsWith('/panelAnswer') ? panelAnswerURL : otherwise(specifier);
const guidanceURL = link('../src/components/AccessGuidance.tsx', () => stub);
const loaderURL = link('../src/lib/accessGuidance.ts', specifier => specifier.endsWith('/AccessGuidance') ? guidanceURL : stub);
const withGuidance = specifier => real(specifier, item => item.endsWith('/accessGuidance') ? loaderURL : stub);
const holdURL = link('../src/components/AccessHold.tsx', withGuidance);
const bareHoldURL = link('../src/components/AccessHold.tsx', specifier => real(specifier, () => stub));
// The followed update's restart signal is the real one; nothing publishes it here (set17 D1).
const trackingURL = dataModule(compile('../src/lib/systemUpdateTracking.ts'));
const restartURL = link('../src/lib/systemUpdateRestartSignal.ts', specifier => specifier.endsWith('/systemUpdateTracking') ? trackingURL : stub);
const onboardingURL = link('../src/components/LicenseOnboarding.tsx', specifier => real(specifier, item => item.endsWith('/accessObservation') ? accessURL : item.endsWith('/AccessHold') ? holdURL : item.endsWith('/systemUpdateRestartSignal') ? restartURL : stub));
const loginURL = link('../src/components/Login.tsx', withGuidance);
const noticeURL = link('../src/components/UpdateReloadNotice.tsx', withGuidance);
const bareNoticeURL = link('../src/components/UpdateReloadNotice.tsx', specifier => real(specifier, () => stub));
// The session reads count the page's access wait with the real quiet reader (2026-10-10).
const sessionURL = link('../src/auth/usePanelSession.ts', specifier => real(specifier, () => stub));
// The interception sends every call through the request identity (D-029); the
// gate is tested with the real one.
const identityURL = dataModule(compile('../src/lib/requestIdentity.ts'));
// 19 Dec 2026: the gate reads who is signed in again when the person's own user name changed (the real announcement).
const ownIdentityURL = dataModule(compile('../src/lib/ownIdentity.ts'));
// The session gate's handling of the followed update's restart is the real one (2026-10-15).
const startingURL = link('../src/lib/useUpdateRestartStarting.ts', specifier => specifier.endsWith('/systemUpdateRestartSignal') ? restartURL : stub);
const app = source('../src/App.tsx');
const gateURL = dataModule(`import React, { useCallback, useState, useEffect, useLayoutEffect, useRef, Suspense } from '${reactURL}';
 import { usePanelSession } from '${sessionURL}';
 import { AccessHold } from '${holdURL}';
 import { Login } from '${loginURL}';
 import { sendIdentified } from '${identityURL}';
 import { OWN_IDENTITY_CHANGED_EVENT } from '${ownIdentityURL}';
 import { useUpdateRestartStarting } from '${startingURL}';
 import { refusalOf, setSigninRefusal } from '${refusalURL}';
 const fixture = () => globalThis.holdTest;
 const RecoveryAccess = props => React.createElement('aside', { cause: props.cause, checking: props.checking, user: props.user }, 'recovery');
 const AuthProvider = ({ user, onLogout, children }) => { fixture().logout = onLogout; return React.createElement('section', { 'data-user': user.username }, children); };
 const LicenseOnboarding = ({ children, suspended }) => React.createElement('article', { suspended }, children);
 const PageLoading = () => null;
 // Since 19 Dec 2026 the signed-in part (src/SignedIn.tsx: the operation provider, the first-run redirect and the routes) is one slot.
 const SignedInSlot = () => React.createElement(fixture().Routes);
 const publishSystemUpdateAuthentication = value => { fixture().published.push(value); fixture().onPublished?.(value); };
 const shouldApplyUnauthorizedResponse = (request, current) => request === current;
 ${ts.transpileModule(app.slice(app.indexOf('function AuthGate()'), app.indexOf('function StandaloneRecovery(')) + '\nexport { AuthGate };', { compilerOptions: { jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText}`);

const { AccessHold, ACCESS_HOLD_QUIET_MS, ACCESS_HOLD_PROLONGED_MS, ACCESS_HOLD_UPDATE_STUCK_MS } = await import(holdURL);
const { AccessHold: BareAccessHold } = await import(bareHoldURL);
const { LicenseOnboarding } = await import(onboardingURL);
const { Login } = await import(loginURL);
const { UpdateReloadNotice, UPDATE_RELOAD_EVENT, UPDATE_RELOAD_DELAY_MS } = await import(noticeURL);
const { UpdateReloadNotice: BareUpdateReloadNotice } = await import(bareNoticeURL);
const { loadAccessGuidance } = await import(loaderURL);
const { AuthGate } = await import(gateURL);
const { OWN_IDENTITY_CHANGED_EVENT, announceOwnIdentityChanged } = await import(ownIdentityURL);
const refusal = await import(refusalURL);
const { RELOAD_CHECK_MS } = await import(panelAnswerURL);
const guidance = await loadAccessGuidance();

const realTimeout = setTimeout;
const originalFetch = globalThis.fetch;
const admin = { username: 'admin', effective_role: 'admin' };
const available = state => Response.json({ schema: 'celikpanel-panel-availability/v1', state });
let tree, timers, reloads, history;
globalThis.HTMLElement = class {};
globalThis.document = Object.assign(new EventTarget(), { visibilityState: 'visible', activeElement: null, body: {} });
globalThis.window = Object.assign(new EventTarget(), {
  clearTimeout, setInterval, clearInterval,
  // The quiet time, the half minute, the reload delay and the reload's next question to the panel are fired by hand.
  setTimeout: (fn, ms) => { if ([ACCESS_HOLD_QUIET_MS, ACCESS_HOLD_PROLONGED_MS, ACCESS_HOLD_UPDATE_STUCK_MS, UPDATE_RELOAD_DELAY_MS, RELOAD_CHECK_MS].includes(ms)) { const timer = { fn, ms, live: true }; timers.push(timer); return timer; } return realTimeout(fn, ms); },
  location: { port: '', reload() { reloads++; }, assign() { history.push('assign'); }, replace() { history.push('replace'); } },
  history: { pushState() { history.push('pushState'); }, replaceState() { history.push('replaceState'); } },
});
window.clearTimeout = timer => { if (timer && typeof timer === 'object' && 'live' in timer) timer.live = false; else clearTimeout(timer); };
Object.defineProperty(window, 'fetch', { get: () => globalThis.fetch, set: value => { globalThis.fetch = value; } });

function fixture(extra = {}) {
  timers = []; reloads = 0; history = []; tree = undefined;
  globalThis.holdTest = { auth: { role: 'admin', user: admin }, navigations: [], published: [], navigate(...args) { globalThis.holdTest.navigations.push(args); return true; }, ...extra };
  document.visibilityState = 'visible';
}
async function clean() {
  if (tree) await act(async () => tree.unmount());
  tree = undefined; globalThis.fetch = originalFetch; delete globalThis.holdTest;
  refusal.setSigninRefusal(null);
}
const fire = async ms => { const due = timers.filter(timer => timer.live && timer.ms === ms); for (const timer of due) timer.live = false; await act(async () => { for (const timer of due) timer.fn(); }); return due.length; };
const show = async state => { document.visibilityState = state; await act(async () => document.dispatchEvent(new Event('visibilitychange'))); };
const text = () => JSON.stringify(tree.toJSON());
const held = () => tree.root.findAllByProps({ 'data-access-hold': 'blocked' }).filter(node => typeof node.type === 'string');
const layers = () => tree.root.findAllByType('dialog');
const button = label => tree.root.findAllByType('button').find(node => [node.props.children].flat().includes(label));

// A page with something the owner did to it: typed input, a selected tab, an open dialogue.
let mounts;
function Page() {
  const [typed, setTyped] = React.useState('');
  const [tab, setTab] = React.useState('general');
  const [open, setOpen] = React.useState(false);
  React.useEffect(() => { mounts++; }, []);
  return React.createElement('main', { 'data-tab': tab },
    React.createElement('input', { value: typed, onChange: event => setTyped(event.target.value) }),
    React.createElement('nav', { onSelect: setTab }),
    React.createElement('summary', { onToggle: () => setOpen(true) }),
    open && React.createElement('form', null, 'open dialogue'));
}
async function useThePage() {
  await act(async () => tree.root.findByType('input').props.onChange({ target: { value: 'mail.example.com' } }));
  await act(async () => tree.root.findByType('nav').props.onSelect('dns'));
  await act(async () => tree.root.findByType('summary').props.onToggle());
}
function assertPageAsLeft(message) {
  assert.equal(tree.root.findByType('input').props.value, 'mail.example.com', `${message}: typed input`);
  assert.equal(tree.root.findByType('main').props['data-tab'], 'dns', `${message}: selected tab`);
  assert.equal(tree.root.findAllByType('form').length, 1, `${message}: open dialogue`);
  assert.equal(mounts, 1, `${message}: the page was never rebuilt`);
}
const access = (seconds = 60) => Response.json({ can_use_panel: true, valid_until: Math.floor(Date.now() / 1000) + seconds, state: 'active', observation: 'known' });

test('the wording exists in both languages, in the screen half, and says reason, who acts and how the page resumes', () => {
  const keys = ['licenseTitle', 'licenseHelp', 'availabilityTitle', 'availabilityHelp', 'authTitle', 'authHelp', 'waitingHelp', 'resume', 'prolonged', 'sessionEnded', 'updateReload', 'updateReloadTitle', 'updateTitle', 'updateHelp', 'updateStuckTitle', 'updateStuckHelp', 'updateStuckNext', 'updateStuckResume'].map(name => `accessHold.${name}`);
  const value = (file, key) => source(`../src/i18n/${file}.ts`).match(new RegExp(`'${key.replace('.', '\\.')}': "([^"]+)",`))?.[1];
  for (const key of keys) {
    assert.ok(value('screens/setup/en', key) && value('screens/setup/tr', key), `${key} is missing from the screen half`);
    for (const shell of ['en', 'tr']) assert.equal(value(shell, key), undefined, `${key} must not grow the boot payload`);
  }
  // Unknown is not a verdict on the license or the session.
  assert.match(value('screens/setup/en', 'accessHold.licenseHelp'), /does not mean your license is missing or expired/);
  assert.match(value('screens/setup/tr', 'accessHold.licenseHelp'), /lisansınızın eksik veya süresinin dolmuş olduğu anlamına gelmez/);
  assert.match(value('screens/setup/en', 'accessHold.authHelp'), /does not mean you were signed out/);
  assert.match(value('screens/setup/tr', 'accessHold.authHelp'), /oturumunuzun kapatıldığı anlamına gelmez/);
  // Who acts (nobody yet), what happens by itself, how work resumes, what is blocked meanwhile.
  assert.match(value('screens/setup/en', 'accessHold.resume'), /do not need to do anything yet.*checks again by itself.*continues where it was, with what you typed.*nothing on this page can be changed/s);
  assert.match(value('screens/setup/tr', 'accessHold.resume'), /bir şey yapmanız gerekmiyor.*kendiliğinden yeniden kontrol eder.*yazdıklarınızla birlikte kaldığı yerden devam eder.*değişiklik yapılamaz/s);
  // The re-check runs every 5 s for a license read and every 10 s for the session, so no interval is stated.
  for (const file of ['screens/setup/en', 'screens/setup/tr']) assert.doesNotMatch(value(file, 'accessHold.resume'), /\d|every few|saniye/, file);
  // Reload is offered with its cost.
  assert.match(value('screens/setup/en', 'accessHold.prolonged'), /keep waiting.*reload CelikPanel.*discards anything you typed/s);
  assert.match(value('screens/setup/tr', 'accessHold.prolonged'), /Beklemeyi sürdürebilirsiniz.*yeniden yükleyebilirsiniz.*yazıp kaydetmediğiniz her şeyi siler/s);
  assert.match(value('screens/setup/en', 'accessHold.sessionEnded'), /session ended.*Sign in to return to the page you were on.*not kept/s);
  assert.match(value('screens/setup/tr', 'accessHold.sessionEnded'), /Oturumunuz sona erdi.*dönmek için giriş yapın.*korunmadı/s);
  // The update restart is a possibility, and the license is undecided, not declared fine (2026-10-10).
  assert.equal(value('screens/setup/en', 'accessHold.updateTitle'), 'The Panel is not answering; an update may be restarting it');
  assert.equal(value('screens/setup/tr', 'accessHold.updateTitle'), 'Panel yanıt vermiyor; bir güncelleme onu yeniden başlatıyor olabilir');
  assert.match(value('screens/setup/en', 'accessHold.updateHelp'), /Whether the license is valid is not known until the Panel answers; nothing about it has been decided\.$/);
  assert.match(value('screens/setup/tr', 'accessHold.updateHelp'), /Lisansın geçerli olup olmadığı Panel yanıt verene kadar bilinmiyor; bu konuda hiçbir karar verilmedi\.$/);
  for (const file of ['screens/setup/en', 'screens/setup/tr']) assert.doesNotMatch(value(file, 'accessHold.updateHelp'), /not a license problem|lisans sorunu değil/, file);
  assert.match(value('screens/setup/en', 'accessHold.updateReload'), /most likely because CelikPanel was updated.*reloads in a moment/s);
  assert.match(value('screens/setup/tr', 'accessHold.updateReload'), /büyük olasılıkla.*güncellendi.*birazdan yeniden yüklenir/s);
  // The reload says what it costs.
  assert.match(value('screens/setup/en', 'accessHold.updateReload'), /Anything you typed on this page and did not save is lost\.$/);
  assert.match(value('screens/setup/tr', 'accessHold.updateReload'), /yazıp kaydetmediğiniz her şey kaybolur\.$/);
  // No state borrows a verdict it does not have.
  for (const key of keys.slice(0, 9)) for (const file of ['screens/setup/en', 'screens/setup/tr']) assert.doesNotMatch(value(file, key), /activate|renew|etkinleştir|yenileyin/i, key);
  // The copy function maps each cause to its own reason and keeps "starting" on the shell's reviewed text.
  const t = key => key;
  assert.deepEqual(guidance.accessHoldCopy(t, 'license', false), { title: 'accessHold.licenseTitle', help: 'accessHold.licenseHelp', resume: 'accessHold.resume', prolonged: 'accessHold.prolonged' });
  assert.equal(guidance.accessHoldCopy(t, 'auth', false).title, 'accessHold.authTitle');
  assert.equal(guidance.accessHoldCopy(t, 'availability', false).help, 'accessHold.availabilityHelp');
  assert.deepEqual(guidance.accessHoldCopy(t, 'update', false), { title: 'accessHold.updateTitle', help: 'accessHold.updateHelp', resume: 'accessHold.resume', prolonged: 'accessHold.prolonged' });
  assert.deepEqual([guidance.accessHoldCopy(t, 'starting', false).title, guidance.accessHoldCopy(t, 'starting', false).help], ['recovery.startingTitle', 'recovery.startingHelp']);
  assert.deepEqual(guidance.accessHoldCopy(t, 'license', true), { title: 'recovery.checkingTitle', help: 'accessHold.waitingHelp', resume: '', prolonged: 'accessHold.prolonged' });
});

test('a held page stays mounted and unreachable; a prompt answer shows nothing, a slow one says checking, a failed one explains', async () => {
  fixture(); mounts = 0; let retries = 0;
  const render = props => React.createElement(AccessHold, { cause: 'license', user: admin, onRetry: () => { retries++; }, ...props }, React.createElement(Page));
  try {
    await act(async () => { tree = Renderer.create(render({ active: false, checking: false })); });
    await useThePage();
    assert.equal(held().length, 0); assert.equal(layers().length, 0);
    const wrapper = tree.root.findByProps({ className: 'contents' });
    assert.equal(wrapper.props.inert, undefined);

    // Access became unknown and a read is in flight: unreachable at once, nothing drawn.
    await act(async () => tree.update(render({ active: true, checking: true })));
    assert.equal(held().length, 1);
    assert.equal(wrapper.props.inert, '', 'the pages are inert');
    assert.equal(wrapper.props['aria-hidden'], true);
    assert.equal(layers().length, 0, 'a read that may answer promptly is not announced');
    assertPageAsLeft('quiet hold');
    // The read answers in time: the hold ends without ever having been shown.
    await act(async () => tree.update(render({ active: false, checking: false })));
    assert.equal(held().length, 0); assert.equal(layers().length, 0);
    assert.equal(await fire(ACCESS_HOLD_QUIET_MS), 0, 'the quiet timer of a finished hold is cancelled');

    // The read is slow: after the quiet time the layer says "checking", never "could not".
    await act(async () => tree.update(render({ active: true, checking: true })));
    assert.equal(await fire(ACCESS_HOLD_QUIET_MS), 1);
    assert.equal(layers().length, 1);
    assert.ok(text().includes('recovery.checkingTitle') && text().includes('accessHold.waitingHelp'), text());
    for (const absent of ['accessHold.licenseTitle', 'accessHold.licenseHelp', 'accessHold.resume', 'data-operation']) assert.ok(!text().includes(absent), absent);
    // Nothing more to say yet: the dialogue has no body, so no empty band is drawn between two hairlines.
    assert.equal(layers()[0].findAllByProps({ role: 'status' }).length, 0, 'an empty status region still makes a body');
    assert.equal(button('recovery.checking').props.loading, true);

    // The read answered without confirming access: reason, nobody acts yet, how the page resumes.
    await act(async () => tree.update(render({ active: true, checking: false })));
    for (const present of ['accessHold.licenseTitle', 'accessHold.licenseHelp', 'accessHold.resume']) assert.ok(text().includes(present), present);
    assert.ok(!text().includes('recovery.licenseTitle') && !text().includes('accessHold.prolonged'));
    assert.equal(layers()[0].findAllByProps({ role: 'status' }).length, 1);
    assert.equal(button('app.reload'), undefined, 'reload is not suggested while waiting is the right thing');
    assert.equal(tree.root.findByProps({ 'data-operation': 'admin' }).props.unfinishedOnly, true, 'only an unfinished operation may be drawn');
    await act(async () => button('recovery.retry').props.onClick());
    assert.equal(retries, 1);
    // The automatic read repeats; it is not drawn as busy unless the owner asked.
    await act(async () => tree.update(render({ active: true, checking: true })));
    assert.equal(button('recovery.checking').props.loading, true, 'the read the owner asked for is shown');
    await act(async () => tree.update(render({ active: true, checking: false })));
    await act(async () => tree.update(render({ active: true, checking: true })));
    assert.equal(button('recovery.retry').props.loading, false, 'a background read does not flicker the control');
    await act(async () => tree.update(render({ active: true, checking: false })));

    // Still unknown after the bounded time: the recovery page's actions, without leaving the page.
    assert.equal(await fire(ACCESS_HOLD_PROLONGED_MS), 1);
    assert.ok(text().includes('accessHold.prolonged'));
    await act(async () => button('app.reload').props.onClick());
    assert.equal(reloads, 1);
    assert.equal(held().length, 1);
    assertPageAsLeft('explained hold');

    // Leaving the tab draws nothing; returning starts one read and is quiet again.
    await show('hidden');
    assert.equal(layers().length, 0); assert.equal(held().length, 1);
    retries = 0;
    await act(async () => { document.visibilityState = 'visible'; document.dispatchEvent(new Event('visibilitychange')); tree.update(render({ active: true, checking: true })); });
    assert.equal(retries, 1, 'returning reads once');
    assert.equal(layers().length, 0, 'and says nothing while that read is in flight');
    await act(async () => tree.update(render({ active: false, checking: false })));
    assert.equal(held().length, 0); assert.equal(layers().length, 0);
    assertPageAsLeft('after the hold');
  } finally { await clean(); }
});

test('an unknown session shows no saved operation; an outer hold silences an inner one; missing wording falls back to neutral shell text', async () => {
  fixture(); mounts = 0;
  try {
    await act(async () => { tree = Renderer.create(React.createElement(AccessHold, { active: true, checking: false, cause: 'auth', user: null, onRetry() {} }, React.createElement(Page))); });
    assert.ok(text().includes('accessHold.authTitle') && text().includes('accessHold.authHelp'));
    assert.equal(tree.root.findAllByProps({ 'data-operation': 'admin' }).length, 0, 'unknown authentication reveals no administrator observation');
    await clean(); fixture();
    await act(async () => { tree = Renderer.create(React.createElement(AccessHold, { active: true, silent: true, checking: false, cause: 'license', user: admin, onRetry() {} }, React.createElement(Page))); });
    assert.equal(held().length, 1); assert.equal(layers().length, 0);
    await clean(); fixture();
    // The wording never arrived, or the screen copy is not ready: block, and say only that access is being checked.
    for (const [Component, extra] of [[BareAccessHold, {}], [AccessHold, { screensReady: false }]]) {
      fixture(extra);
      await act(async () => { tree = Renderer.create(React.createElement(Component, { active: true, checking: false, cause: 'license', user: admin, onRetry() {} }, React.createElement(Page))); });
      assert.equal(held().length, 1);
      assert.ok(text().includes('recovery.checkingTitle') && text().includes('recovery.checkingHelp'), text());
      assert.ok(!text().includes('accessHold.'), text());
      assert.ok(button('recovery.retry'));
      await clean();
    }
    // The planned restart during setup keeps its own explanation over the wizard.
    fixture({ handover: { host: 'panel.example.com', elsewhere: true } });
    await act(async () => { tree = Renderer.create(React.createElement(AccessHold, { active: true, checking: false, cause: 'starting', user: admin, onRetry() {} }, React.createElement(Page))); });
    assert.ok(text().includes('recovery.handoverTitle') && text().includes('recovery.handoverHelp') && !text().includes('accessHold.resume'), text());
    assert.equal(tree.root.findByType('a').props.href, 'https://panel.example.com/setup');
  } finally { await clean(); }
});

test('events aimed at held pages are stopped and focus is taken out again, for a browser without inert', async () => {
  fixture(); mounts = 0;
  const node = Object.assign(new EventTarget(), { contains: target => target?.inside === true });
  const render = active => React.createElement(AccessHold, { active, checking: true, cause: 'license', user: admin, onRetry() {} }, React.createElement(Page));
  const deliver = type => { const event = new Event(type, { cancelable: true }); node.dispatchEvent(event); return event.defaultPrevented; };
  try {
    await act(async () => { tree = Renderer.create(render(false), { createNodeMock: element => element.props.className === 'contents' ? node : null }); });
    for (const type of ['click', 'keydown', 'submit', 'input', 'paste']) assert.equal(deliver(type), false, `${type} is delivered to a page that is not held`);
    await act(async () => tree.update(render(true)));
    for (const type of ['click', 'dblclick', 'mousedown', 'pointerdown', 'keydown', 'submit', 'input', 'paste', 'drop']) assert.equal(deliver(type), true, `${type} must not reach a held page`);
    // Focus that lands inside the held pages is removed; focus elsewhere is left alone.
    let blurred = 0;
    const inside = Object.assign(new globalThis.HTMLElement(), { inside: true, blur() { blurred++; } });
    const outside = Object.assign(new globalThis.HTMLElement(), { inside: false, blur() { blurred += 100; } });
    for (const target of [inside, outside]) { const event = new Event('focusin'); Object.defineProperty(event, 'target', { value: target }); document.dispatchEvent(event); }
    assert.equal(blurred, 1);
    await act(async () => tree.update(render(false)));
    assert.equal(deliver('click'), false, 'released with the hold');
  } finally { await clean(); }
});

test('a decision that ran out in a hidden tab is refreshed silently on return; the page is where the owner left it', async () => {
  fixture(); mounts = 0;
  const previousTimer = window.setTimeout, previousNow = Date.now;
  const deadlines = []; let now = Date.now(), reads = 0, reply = () => access();
  Date.now = () => now;
  window.setTimeout = (fn, ms) => { if (ms > 15000 && ms !== ACCESS_HOLD_PROLONGED_MS) { deadlines.push({ fn, ms }); return 0; } return previousTimer(fn, ms); };
  globalThis.fetch = async () => { reads++; return reply(); };
  try {
    await act(async () => { tree = Renderer.create(React.createElement(LicenseOnboarding, null, React.createElement(Page))); });
    await useThePage();
    assert.equal(reads, 1);
    // The owner leaves; the tab is hidden for longer than the decision lasts.
    await show('hidden');
    now += 60000;
    await act(async () => deadlines.at(-1).fn());
    assert.equal(reads, 1, 'a hidden tab does not read');
    assert.equal(held().length, 1, 'and no management control is reachable without a current decision');
    assert.equal(layers().length, 0); assert.equal(tree.root.findAllByType('aside').length, 0, 'no gate replaces the page');
    assertPageAsLeft('hidden lapse');
    // The owner returns; the server answers at once.
    await show('visible');
    assert.equal(reads, 2, 'one read on return');
    assert.equal(held().length, 0); assert.equal(layers().length, 0);
    assert.equal(await fire(ACCESS_HOLD_QUIET_MS), 0, 'nothing was about to be shown');
    assertPageAsLeft('after returning');
    assert.equal(globalThis.holdTest.navigations.length, 0);

    // A throttled timer that never fired: on return the deadline is applied by the clock before the read answers.
    let answer; reply = () => new Promise(done => { answer = done; });
    now += 61000;
    await act(async () => window.dispatchEvent(new Event('focus')));
    assert.equal(held().length, 1, 'a decision past its deadline is not used while its replacement is in flight');
    assert.equal(layers().length, 0);
    await act(async () => answer(access()));
    assert.equal(held().length, 0);
    assertPageAsLeft('after a throttled timer');

    // Returning to a server that does not answer: the page is kept and the state explained.
    await show('hidden');
    now += 60000;
    await act(async () => deadlines.at(-1).fn());
    reply = () => { throw new TypeError('Failed to fetch'); };
    await show('visible');
    assert.equal(held().length, 1); assert.equal(layers().length, 1);
    // No answer arrived: the Panel did not answer; the license is not named (2026-10-10).
    assert.ok(text().includes('accessHold.availabilityTitle') && text().includes('accessHold.availabilityHelp') && text().includes('accessHold.resume'), text());
    assert.ok(!text().includes('accessHold.license'), text());
    assert.equal(tree.root.findAllByType('aside').length, 0);
    assert.equal(globalThis.holdTest.navigations.length, 0, 'unknown is not an activation requirement');
    assertPageAsLeft('explained hold');
    // It answers again: released, same page.
    reply = () => access();
    await act(async () => button('recovery.retry').props.onClick());
    assert.equal(held().length, 0); assert.equal(layers().length, 0);
    assertPageAsLeft('after the server answered');
  } finally { Date.now = previousNow; window.setTimeout = previousTimer; await clean(); }
});

// Seventh native record, cell 1 (2026-10-10): during the Panel's planned restart
// in an update the layer said "CelikPanel could not read the license result",
// although the Panel itself was not answering. The layer names the cause the read
// showed: no answer from the Panel (and, while this browser's update has not
// recorded its end, that update's restart), the Panel starting, and the license
// only when the Panel answered and its license result was what could not be read.
// Katman, okumanin gosterdigi nedeni soyler; lisans yalnizca Panel yanit verip
// lisans sonucu okunamadiginda anilir.
test('the hold layer names the cause the read showed: an update restart, an unanswered or starting Panel, the license only when the Panel answered', async () => {
  const id = 'e'.repeat(32);
  const record = (phase, extra = {}, createdAt = Date.now()) => JSON.stringify({ state_version: 1, phase, marker: { marker_version: 1, request_id: id, created_at: createdAt }, ...extra });
  const running = record('active'), finished = record('terminal', { outcome: 'succeeded' });
  // Started more than 30 minutes ago, or with no start time: the record no longer names the update.
  const stale = record('active', {}, Date.now() - 31 * 60 * 1000), undated = JSON.stringify({ state_version: 1, phase: 'active', marker: { marker_version: 1, request_id: id } });
  const dropped = () => { throw new TypeError('Failed to fetch'); };
  const unavailable = () => Response.json({ can_use_panel: false, valid_until: 0, state: 'status_unavailable', observation: 'unavailable' });
  const previousStorage = globalThis.localStorage, previousTimer = window.setTimeout, previousNow = Date.now;
  for (const [saved, reply, title, help] of [
    // An update started here has not recorded its end and the Panel does not answer: its restart.
    [running, dropped, 'accessHold.updateTitle', 'accessHold.updateHelp'],
    [running, () => new Response('Bad gateway', { status: 502 }), 'accessHold.updateTitle', 'accessHold.updateHelp'],
    // No update in progress here, or one already finished: the Panel did not answer.
    [null, dropped, 'accessHold.availabilityTitle', 'accessHold.availabilityHelp'],
    [finished, dropped, 'accessHold.availabilityTitle', 'accessHold.availabilityHelp'],
    [stale, dropped, 'accessHold.availabilityTitle', 'accessHold.availabilityHelp'],
    [undated, dropped, 'accessHold.availabilityTitle', 'accessHold.availabilityHelp'],
    // The Panel answered that it is starting.
    [running, () => Response.json({ code: 'PANEL_STARTING' }, { status: 503 }), 'recovery.startingTitle', 'recovery.startingHelp'],
    // The Panel answered and could not read its license result: the license, also during an update.
    [null, unavailable, 'accessHold.licenseTitle', 'accessHold.licenseHelp'],
    [running, unavailable, 'accessHold.licenseTitle', 'accessHold.licenseHelp'],
  ]) {
    fixture(); mounts = 0;
    const deadlines = []; let now = Date.now(), current = () => access();
    Date.now = () => now;
    window.setTimeout = (fn, ms) => { if (ms > 15000 && ms !== ACCESS_HOLD_PROLONGED_MS) { deadlines.push({ fn, ms }); return 0; } return previousTimer(fn, ms); };
    globalThis.localStorage = { getItem: key => (key === 'celikpanel.system-update-operation.v1' ? saved : null) };
    globalThis.fetch = async () => current();
    try {
      await act(async () => { tree = Renderer.create(React.createElement(LicenseOnboarding, null, React.createElement(Page))); });
      await useThePage();
      // The decision runs out while the Panel is restarting; the read made at the deadline does not confirm access.
      current = reply; now += 60000;
      await act(async () => deadlines.at(-1).fn());
      await act(async () => {});
      assert.equal(held().length, 1, title); assert.equal(layers().length, 1, title);
      const shown = text();
      assert.ok(shown.includes(title) && shown.includes(help) && shown.includes('accessHold.resume'), `${title}: ${shown}`);
      for (const other of ['accessHold.updateTitle', 'accessHold.availabilityTitle', 'accessHold.licenseTitle', 'recovery.startingTitle'].filter(key => key !== title)) {
        assert.ok(!shown.includes(other), `${title} and ${other}: ${shown}`);
      }
      assert.equal(globalThis.holdTest.navigations.length, 0, 'an unknown state is not an activation requirement');
      assertPageAsLeft(title);
      // Access confirmed again: the same page continues.
      current = () => access();
      await act(async () => button('recovery.retry').props.onClick());
      assert.equal(held().length, 0); assert.equal(layers().length, 0);
      assertPageAsLeft(`${title}, after the Panel answered`);
    } finally {
      Date.now = previousNow; window.setTimeout = previousTimer;
      if (previousStorage === undefined) delete globalThis.localStorage; else globalThis.localStorage = previousStorage;
      await clean();
    }
  }
});

// Real-system check of 26 Dec 2026, power cut in the middle of an update: the
// server had used up its attempts and the layer still said "you do not need to
// do anything yet", for good. Past the time a recovery takes it says that the
// owner acts on the server, with the one command, and how the page goes on.
// Kurtarma vazgeçtikten sonra katman hâlâ "bir şey yapmanız gerekmiyor" diyordu.
test('a Panel an update took away for longer than a recovery takes: the owner acts on the server, with the command; the page goes on by itself', async () => {
  const id = 'e'.repeat(32), command = 'sudo journalctl -u celikpanel-release-recovery.service --no-pager -n 50';
  let saved = JSON.stringify({ state_version: 1, phase: 'active', marker: { marker_version: 1, request_id: id, created_at: Date.now() } });
  const previousStorage = globalThis.localStorage;
  globalThis.localStorage = { getItem: key => (key === 'celikpanel.system-update-operation.v1' ? saved : null) };
  const render = props => React.createElement(AccessHold, { cause: 'availability', user: admin, checking: false, onRetry() {}, ...props }, React.createElement(Page));
  try {
    // Longer than three attempts needed on the measured server (about four minutes), and one timer per hold.
    assert.ok(ACCESS_HOLD_UPDATE_STUCK_MS >= 5 * 60000 && ACCESS_HOLD_UPDATE_STUCK_MS <= 10 * 60000);
    fixture(); mounts = 0;
    await act(async () => { tree = Renderer.create(render({ active: false })); });
    await useThePage();
    await act(async () => tree.update(render({ active: true })));
    await fire(ACCESS_HOLD_PROLONGED_MS);
    assert.ok(text().includes('accessHold.updateTitle') && text().includes('accessHold.resume') && button('app.reload'), text());
    assert.ok(!text().includes('accessHold.updateStuck') && !text().includes(command), text());
    assert.equal(await fire(ACCESS_HOLD_UPDATE_STUCK_MS), 1);
    for (const key of ['updateStuckTitle', 'updateStuckHelp', 'updateStuckNext', 'updateStuckResume']) assert.ok(text().includes(`accessHold.${key}`), key);
    for (const gone of ['accessHold.updateTitle', 'accessHold.resume', 'accessHold.prolonged']) assert.ok(!text().includes(`"${gone}"`), gone);
    assert.equal(tree.root.findByType('code').props.children, command);
    assert.equal(button('app.reload'), undefined, 'a reload would lose this page: the Panel cannot send it');
    // The update's own record ages out; the reason of this hold stays.
    saved = null;
    await act(async () => tree.update(render({ active: true })));
    assert.ok(text().includes('accessHold.updateStuckTitle'), text());
    assert.ok(button('recovery.retry'), 'the page can still be asked to check now');
    // The Panel answers: the page continues where it was, and the next hold starts from the beginning.
    await act(async () => tree.update(render({ active: false })));
    assert.equal(layers().length, 0);
    assertPageAsLeft('after a long wait');
    await act(async () => tree.update(render({ active: true })));
    assert.ok(text().includes('accessHold.availabilityTitle') && !text().includes('accessHold.updateStuck'), text());
    // No update of this browser: only the reason changes with the time, never to an update.
    assert.equal(await fire(ACCESS_HOLD_UPDATE_STUCK_MS), 1);
    assert.ok(text().includes('accessHold.availabilityTitle') && !text().includes('accessHold.updateStuck'), text());
    await act(async () => tree.update(render({ active: false })));
    assert.equal(await fire(ACCESS_HOLD_UPDATE_STUCK_MS), 0, 'a finished hold keeps no timer');
  } finally {
    if (previousStorage === undefined) delete globalThis.localStorage; else globalThis.localStorage = previousStorage;
    await clean();
  }
  const value = (file, key) => source(`../src/i18n/screens/setup/${file}.ts`).match(new RegExp(`'accessHold\\.${key}': "([^"]+)",`))?.[1];
  for (const [file, ...said] of [
    ['en', /more than six minutes.*websites, mail and DNS are not affected/s, /server's owner.*on the server.*only reads.*names? the command that tries again/s, /continues by itself as soon as the Panel answers/],
    ['tr', /altı dakikadan uzun.*Web siteleriniz, postanız ve DNS etkilenmez/s, /Sunucunun sahibi.*sunucuya girip.*yalnız okur.*yeniden deneten komutu/s, /Panel yanıt verir vermez kendiliğinden devam eder/],
  ]) ['updateStuckHelp', 'updateStuckNext', 'updateStuckResume'].forEach((key, index) => assert.match(value(file, key), said[index], `${file} ${key}`));
  assert.equal(ACCESS_HOLD_UPDATE_STUCK_MS, 6 * 60000, 'the wording says six minutes');
});

test('a known negative decision removes management and requires activation exactly as before, also from a hold', async () => {
  for (const state of ['missing', 'expired', 'invalid']) {
    fixture(); mounts = 0;
    let reply = () => access();
    globalThis.fetch = async () => reply();
    try {
      await act(async () => { tree = Renderer.create(React.createElement(LicenseOnboarding, null, React.createElement(Page))); });
      await useThePage();
      // Unknown first: held, not removed.
      reply = () => Response.json({}, { status: 503 });
      await act(async () => window.dispatchEvent(new Event('celikpanel:license-locked')));
      assert.equal(held().length, 1); assert.equal(tree.root.findAllByType('main').length, 1);
      assert.equal(globalThis.holdTest.navigations.length, 0);
      // Then the server's typed verdict: the gate, as before.
      reply = () => Response.json({ can_use_panel: false, valid_until: 0, state, observation: 'known' });
      await act(async () => button('recovery.retry').props.onClick());
      assert.equal(tree.root.findAllByType('main').length, 0, `${state}: management is removed`);
      assert.equal(held().length, 0); assert.equal(layers().length, 0);
      assert.equal(tree.root.findByType('aside').props.cause, 'lock');
      assert.equal(tree.root.findByType('aside').props.checking, false);
      assert.deepEqual(globalThis.holdTest.navigations.at(-1), ['/activate', { replace: true }]);
      // A later positive decision mounts management afresh; nothing of the removed page is resurrected.
      reply = () => access();
      await act(async () => tree.root.findByType('aside').props.onCheck());
      assert.equal(tree.root.findAllByType('main').length, 1);
      assert.equal(tree.root.findByType('input').props.value, '');
    } finally { await clean(); }
  }
});

test('before the first positive decision nothing is mounted: a first read in flight draws nothing before the quiet time, then a checking state, and a failed one the full page with the cause it read', async () => {
  fixture(); mounts = 0; let answer;
  globalThis.fetch = () => new Promise(done => { answer = done; });
  const quietSurface = () => tree.root.findAll(node => typeof node.type === 'string' && node.props['data-access-quiet'] !== undefined);
  try {
    await act(async () => { tree = Renderer.create(React.createElement(LicenseOnboarding, null, React.createElement(Page))); });
    await act(async () => {});
    assert.equal(tree.root.findAllByType('main').length, 0);
    // Seventh native record, cell 5: before the quiet time only the page background, no text and no control.
    assert.equal(quietSurface().length, 1); assert.equal(tree.root.findAllByType('aside').length, 0);
    assert.equal(tree.root.findAllByType('button').length, 0);
    assert.equal(await fire(ACCESS_HOLD_QUIET_MS), 1, 'the same quiet time as the hold layer');
    const waiting = tree.root.findByType('aside');
    assert.equal(waiting.props.cause, 'lock'); assert.equal(waiting.props.checking, true); assert.equal(waiting.props.failed, false);
    // A status that is not the Panel's own access answer: the Panel is named, not the license.
    await act(async () => answer(Response.json({}, { status: 503 })));
    assert.equal(tree.root.findByType('aside').props.cause, 'availability', 'the application cannot start: the full recovery page');
    assert.equal(tree.root.findAllByType('main').length, 0); assert.equal(held().length, 0);
    assert.equal(mounts, 0);
  } finally { await clean(); }
  // An answer before the quiet time replaces the background at once, with the cause that answer showed.
  for (const [reply, cause] of [
    [() => Response.json({ can_use_panel: false, valid_until: 0, state: 'status_unavailable', observation: 'unavailable' }), 'license'],
    [() => Response.json({ code: 'PANEL_STARTING' }, { status: 503 }), 'starting'],
    [() => { throw new TypeError('Failed to fetch'); }, 'availability'],
  ]) {
    fixture(); mounts = 0;
    globalThis.fetch = async () => reply();
    try {
      await act(async () => { tree = Renderer.create(React.createElement(LicenseOnboarding, null, React.createElement(Page))); });
      assert.equal(quietSurface().length, 0, cause);
      assert.equal(tree.root.findByType('aside').props.cause, cause);
    } finally { await clean(); }
  }
});

// The whole gate: a session, readiness, management requests through the real
// fetch interception, and the sign-in form.
function Routes() { return React.createElement(Page); }
async function gate(replies) {
  fixture({ Routes, me: (signal, onUnauthorized) => replies.me(signal, onUnauthorized), reads: 0 });
  globalThis.fetch = (url, options) => { globalThis.holdTest.requests = [...(globalThis.holdTest.requests ?? []), [String(url), options?.method ?? 'GET']]; return String(url).includes('/panel/availability') ? replies.availability() : replies.management(String(url)); };
  await act(async () => { tree = Renderer.create(React.createElement(AuthGate)); });
  await act(async () => {});
}
const problem = (status, code) => Response.json({ code }, { status });

test('the first session and readiness reads are a checking state; could not be checked needs a failed read', async () => {
  let identity, ready;
  const replies = { me: () => new Promise(done => { identity = done; }), availability: () => new Promise(done => { ready = done; }), management: async () => Response.json({}) };
  mounts = 0;
  try {
    await gate(replies);
    assert.equal(tree.root.findByType('aside').props.cause, 'checking', 'session read in flight');
    await act(async () => identity(admin));
    const page = tree.root.findByType('aside');
    assert.equal(page.props.cause, 'checking', 'readiness read in flight is not "could not be checked"');
    assert.equal(page.props.checking, true);
    assert.equal(tree.root.findAllByType('main').length, 0);
    await act(async () => ready(available('ready')));
    assert.equal(tree.root.findAllByType('aside').length, 0);
    assert.equal(tree.root.findAllByType('main').length, 1);
    await clean();
    // The same reads failing: reported as failed, on the full page, because nothing is mounted yet.
    await gate({ me: async () => admin, availability: async () => Response.json({}, { status: 503 }), management: async () => Response.json({}) });
    assert.equal(tree.root.findByType('aside').props.cause, 'availability');
    assert.equal(tree.root.findAllByType('main').length, 0); assert.equal(held().length, 0);
    await clean();
    // Signing in: the readiness read after it is a checking state too.
    let afterLogin;
    await gate({ me: async () => null, availability: () => new Promise(done => { afterLogin = done; }), management: async () => Response.json({}) });
    assert.equal(tree.root.findAllByType(Login).length, 1);
    assert.equal(tree.root.findByType(Login).props.sessionEnded, false);
    await act(async () => tree.root.findByType(Login).props.onSuccess(admin));
    assert.equal(tree.root.findByType('aside').props.cause, 'checking');
    await act(async () => afterLogin(available('ready')));
    assert.equal(tree.root.findAllByType('main').length, 1);
  } finally { await clean(); }
});

// 19 December 2026: a person who changed their own user name sees the new name at once. The
// change's page announces it; the gate reads who is signed in again (a read, never a repeat of
// the change) and shows the new name in place: the pages are not drawn again, so what was typed
// elsewhere on the page stays (review of PR #498, S4).
test('a changed own user name is read again on its announcement and shown in place, without a reload or a rebuilt page', async () => {
  let name = 'admin';
  const replies = { me: async () => ({ ...admin, account_id: 1, username: name }), availability: async () => available('ready'), management: async () => Response.json({}) };
  mounts = 0;
  try {
    await gate(replies);
    await useThePage();
    assert.equal(tree.root.findByType('section').props['data-user'], 'admin');
    assert.equal(OWN_IDENTITY_CHANGED_EVENT, 'celikpanel:own-identity-changed');
    name = 'admin.k';
    await act(async () => { announceOwnIdentityChanged(); });
    await act(async () => {});
    assert.equal(tree.root.findByType('section').props['data-user'], 'admin.k', 'the new name is not shown');
    assertPageAsLeft('after the own rename');
    assert.equal(reloads, 0, 'the page was reloaded');
    assert.equal(tree.root.findAllByType('aside').length, 0, 'the page was replaced while reading');
    assert.equal((globalThis.holdTest.requests ?? []).filter(([, method]) => method !== 'GET').length, 0, 'the announcement sent a change');
  } finally { await clean(); }
});

// The rename can finish while an earlier read of who is signed in is still running; that read began before the
// change and may answer with the old name. The announcement sets it aside and reads again, so the screen always ends
// with the new name, also when the old read answers last (review of PR #498, S4).
test('a rename announced while a read is in flight still ends with the new name', async () => {
  let name = 'admin', reads = 0;
  const late = [];
  const replies = {
    me: () => { reads++; if (reads === 1) return Promise.resolve({ ...admin, account_id: 1, username: name }); const said = name; return new Promise(done => late.push(() => done({ ...admin, account_id: 1, username: said }))); },
    availability: async () => available('ready'), management: async () => Response.json({}),
  };
  mounts = 0;
  try {
    await gate(replies);
    await useThePage();
    // A read of who is signed in starts and has not answered yet.
    await act(async () => { announceOwnIdentityChanged(); });
    assert.equal(reads, 2);
    // Meanwhile the rename is saved and announced: a new read starts.
    name = 'admin.k';
    await act(async () => { announceOwnIdentityChanged(); });
    assert.equal(reads, 3, 'the announcement made while a read ran was lost');
    // The new read answers first, the old one (with the name from before the change) last: the new name stays.
    await act(async () => { late[1](); });
    await act(async () => {});
    await act(async () => { late[0](); });
    await act(async () => {});
    assert.equal(tree.root.findByType('section').props['data-user'], 'admin.k', 'the read from before the change was shown');
    assertPageAsLeft('after the second read');
    assert.equal(reads, 3, 'more reads than announcements');
    assert.equal(tree.root.findAllByType('aside').length, 0);
  } finally { await clean(); }
});

// Another account is a different page tree: a sign-in as someone else draws the pages afresh; "Log in as" starts and
// ends with a full reload. A new name of the same account does not.
test('the page tree is drawn afresh for another account, not for a new name of the same account', async () => {
  const gateSource = app.slice(app.indexOf('function AuthGate()'), app.indexOf('function StandaloneRecovery('));
  assert.match(gateSource, /<AuthProvider key=\{shown\.account_id \?\? shown\.username\}/);
  assert.match(source('../src/components/UsersPage.tsx'), /Full reload: the whole shell re-derives from the new session/);
  assert.match(source('../src/components/Layout.tsx'), /fetch\('\/api\/v1\/auth\/unimpersonate', \{ method: 'POST' \}\);\s*window\.location\.assign\('\/'\);/);
  // A different account that took a freed name is a new page tree.
  let who = { ...admin, account_id: 1, username: 'admin' };
  const replies = { me: async () => who, availability: async () => available('ready'), management: async () => Response.json({}) };
  mounts = 0;
  try {
    await gate(replies);
    who = { ...admin, account_id: 2, username: 'admin' };
    await act(async () => { announceOwnIdentityChanged(); });
    await act(async () => {});
    assert.equal(mounts, 2, 'the pages of one account were kept for another');
  } finally { await clean(); }
});

test('PANEL_STARTING or AUTH_STATUS_UNAVAILABLE from a background request holds the mounted page instead of replacing it', async () => {
  let state = 'ready', me = async () => admin;
  const replies = { me: () => me(), availability: async () => available(state), management: async () => Response.json({}) };
  mounts = 0;
  try {
    await gate(replies);
    await useThePage();
    assert.equal(globalThis.holdTest.published.at(-1), true);

    // The Panel restarts under the page.
    state = 'starting';
    replies.management = async () => problem(503, 'PANEL_STARTING');
    await act(async () => { await fetch('/api/v1/domains'); });
    await act(async () => {});
    assert.equal(tree.root.findAllByType('aside').length, 0, 'no full page replaces a mounted one');
    assert.equal(held().length, 1);
    assert.ok(text().includes('recovery.startingTitle'), text());
    assert.equal(tree.root.findByType('article').props.suspended, true, 'one layer explains; the license hold stays silent');
    assert.equal(globalThis.holdTest.published.at(-1), false, 'the update tracker is paused exactly as on the recovery page');
    assertPageAsLeft('panel starting');
    // The page keeps polling and keeps being refused: no further session read, no flapping.
    const reads = globalThis.holdTest.requests.filter(([url]) => url.includes('/panel/availability')).length;
    await act(async () => { await fetch('/api/v1/domains'); await fetch('/api/v1/system/stats'); });
    await act(async () => {});
    assert.equal(globalThis.holdTest.requests.filter(([url]) => url.includes('/panel/availability')).length, reads);
    // Ready again: released, same page, nothing typed lost.
    state = 'ready';
    replies.management = async () => Response.json({});
    await act(async () => button('recovery.retry').props.onClick());
    assert.equal(held().length, 0); assert.equal(layers().length, 0);
    assert.equal(tree.root.findByType('article').props.suspended, false);
    assert.equal(globalThis.holdTest.published.at(-1), true);
    assertPageAsLeft('after the restart');

    // The session store cannot be read: unknown, not signed out, and no operation is shown.
    me = async () => { throw new Error('503'); };
    replies.management = async () => problem(503, 'AUTH_STATUS_UNAVAILABLE');
    await act(async () => { await fetch('/api/v1/domains'); });
    await act(async () => {});
    assert.equal(tree.root.findAllByType(Login).length, 0, 'an unknown session is not a sign-out');
    assert.equal(held().length, 1);
    assert.ok(text().includes('accessHold.authTitle'), text());
    assert.equal(tree.root.findAllByProps({ 'data-operation': 'admin' }).length, 0);
    assertPageAsLeft('session unknown');
    me = async () => admin;
    replies.management = async () => Response.json({});
    await act(async () => button('recovery.retry').props.onClick());
    assert.equal(held().length, 0);
    assertPageAsLeft('after the session was read again');
    assert.ok(globalThis.holdTest.requests.every(([, method]) => method === 'GET'), 'reads only');
    assert.deepEqual(history, [], 'the address never changed');
  } finally { await clean(); }
});

test('a session that really ended shows sign-in with the reason and returns to the same address; a sign-out gives no reason', async () => {
  const replies = { me: async () => admin, availability: async () => available('ready'), management: async () => Response.json({}) };
  mounts = 0;
  try {
    await gate(replies);
    await useThePage();
    // The server confirms that the session is over.
    replies.management = async () => problem(401, 'unauthorized');
    replies.me = async () => null;
    await act(async () => { await fetch('/api/v1/domains'); });
    await act(async () => {});
    assert.equal(tree.root.findAllByType('main').length, 0, 'a known negative removes the page');
    assert.equal(tree.root.findByType(Login).props.sessionEnded, true);
    assert.ok(text().includes('accessHold.sessionEnded'), text());
    assert.equal(tree.root.findByProps({ role: 'status' }).props.children, 'accessHold.sessionEnded');
    assert.deepEqual(history, [], 'the address is kept while the sign-in form is shown');
    // Signing in again opens the routes at that same address, as a new page.
    replies.management = async () => Response.json({});
    replies.me = async () => admin;
    await act(async () => tree.root.findByType(Login).props.onSuccess(admin));
    await act(async () => {});
    assert.equal(tree.root.findAllByType('main').length, 1);
    assert.deepEqual(history, []);
    assert.equal(tree.root.findByType('input').props.value, '', 'what was typed before the session ended is not kept');
    assert.equal(mounts, 2);
    // Signing out is the owner's own act: no reason is given, also not a stale one.
    await act(async () => globalThis.holdTest.logout());
    assert.equal(tree.root.findByType(Login).props.sessionEnded, false);
    assert.ok(!text().includes('accessHold.sessionEnded'));
  } finally { await clean(); }
  // The gate never navigates; the router's address is what brings the owner back.
  const gateSource = app.slice(app.indexOf('function AuthGate()'), app.indexOf('function StandaloneRecovery('));
  assert.doesNotMatch(gateSource, /navigate\(|useNavigate|location\.(assign|replace|href)/);
  assert.doesNotMatch(source('../src/components/Login.tsx'), /useNavigate|navigate\(|location\.(assign|replace|href)/);
  assert.match(gateSource, /<Login onSuccess=\{transitionAuthentication\} sessionEnded=\{sessionEnded\.current\} \/>/);
});

// Review of PR #368, finding 4: the sign-in page says why the Panel asked for a sign-in, in the notice it already
// has, with what to do; a sign-in the browser did not keep is named instead of the form silently coming back.
test('the sign-in page shows the reason a 401 names and a sign-in the browser did not keep; nothing stale after a sign-in or a sign-out', async () => {
  const notice = () => tree.root.findAllByProps({ role: 'status' }).map(node => node.props.children);
  const replies = {
    me: async (signal, onUnauthorized) => { await onUnauthorized(problem(401, 'SIGNIN_FROM_BEFORE_UPDATE')); return null; },
    availability: async () => problem(401, 'AUTH_REQUIRED'),
    management: async () => Response.json({}),
  };
  mounts = 0;
  try {
    // Opening the panel with a sign-in from before the update: the reason, not a bare form.
    await gate(replies);
    assert.equal(tree.root.findAllByType(Login).length, 1);
    assert.deepEqual(notice(), ['accessHold.signinBeforeUpdate']);
    // The sign-in answers, the next read has no session: the browser did not keep it.
    await act(async () => tree.root.findByType(Login).props.onSuccess(admin));
    await act(async () => {});
    assert.equal(tree.root.findAllByType(Login).length, 1);
    assert.deepEqual(notice(), ['accessHold.signinNotKept']);
    // A sign-in that is kept clears the reason and opens the pages.
    replies.availability = async () => available('ready');
    await act(async () => tree.root.findByType(Login).props.onSuccess(admin));
    await act(async () => {});
    assert.equal(tree.root.findAllByType('main').length, 1);
    assert.equal(refusal.signinRefusal(), null);
    // A page in use is refused because the sign-in cookie arrived twice: that reason takes the notice's place.
    replies.management = async () => problem(401, 'SIGNIN_COOKIES_DUPLICATE');
    await act(async () => { await fetch('/api/v1/domains'); });
    await act(async () => {});
    assert.equal(tree.root.findByType(Login).props.sessionEnded, true);
    assert.deepEqual(notice(), ['accessHold.signinDuplicate']);
    // Signing in and then out: the owner's own act gives no reason, also not a stale one.
    replies.management = async () => Response.json({});
    await act(async () => tree.root.findByType(Login).props.onSuccess(admin));
    await act(async () => {});
    await act(async () => globalThis.holdTest.logout());
    assert.equal(tree.root.findByType(Login).props.sessionEnded, false);
    assert.deepEqual(notice(), []);
    // An ordinary 401 without a reason of its own still gives the general text.
    await act(async () => tree.root.findByType(Login).props.onSuccess(admin));
    await act(async () => {});
    replies.management = async () => problem(401, 'AUTH_REQUIRED');
    await act(async () => { await fetch('/api/v1/domains'); });
    await act(async () => {});
    assert.deepEqual(notice(), ['accessHold.sessionEnded']);
  } finally { await clean(); }
  // The wording: both languages, in the screen half, the reason and what to do.
  const value = (file, key) => source(`../src/i18n/${file}.ts`).match(new RegExp(`'${key.replace('.', '\\.')}': "([^"]+)",`))?.[1];
  for (const key of ['signinDuplicate', 'signinBeforeUpdate', 'signinNotKept'].map(name => `accessHold.${name}`)) {
    assert.ok(value('screens/setup/en', key) && value('screens/setup/tr', key), `${key} is missing from the screen half`);
    for (const shell of ['en', 'tr']) assert.equal(value(shell, key), undefined, `${key} must not grow the boot payload`);
  }
  assert.match(value('screens/setup/en', 'accessHold.signinNotKept'), /did not keep it.*in front of the panel.*changes the panel's cookies.*own HTTPS address and sign in again/s);
  assert.match(value('screens/setup/tr', 'accessHold.signinNotKept'), /oturumu saklamadı.*panelin önündeki.*çerezlerini değiştirmesidir.*kendi HTTPS adresinden açıp yeniden giriş yapın/s);
  assert.match(value('screens/setup/en', 'accessHold.signinDuplicate'), /sent the panel's sign-in twice.*Sign in again/s);
  assert.match(value('screens/setup/tr', 'accessHold.signinDuplicate'), /iki kez gönderdiği.*yeniden giriş yapın/s);
  assert.match(value('screens/setup/en', 'accessHold.signinBeforeUpdate'), /from before the update\. Sign in again/);
  assert.match(value('screens/setup/tr', 'accessHold.signinBeforeUpdate'), /güncellemeden önce açılmıştı\. Devam etmek için yeniden giriş yapın/);
});

// Second look at PR #368, finding A: a "Log in as" session the Panel ends because its account may no longer be used
// that way (LOG_IN_AS_ENDED) shows why on the sign-in page, opened fresh or from a page in use.
test('the sign-in page says that a "Log in as" session was ended and the operator signs in with their own account', async () => {
  const notice = () => tree.root.findAllByProps({ role: 'status' }).map(node => node.props.children);
  const replies = {
    me: async (signal, onUnauthorized) => { await onUnauthorized(problem(401, 'LOG_IN_AS_ENDED')); return null; },
    availability: async () => available('ready'),
    management: async () => Response.json({}),
  };
  mounts = 0;
  try {
    await gate(replies);
    assert.deepEqual(notice(), ['accessHold.signinLogInAsEnded']);
    await act(async () => tree.root.findByType(Login).props.onSuccess(admin));
    await act(async () => {});
    assert.equal(tree.root.findAllByType('main').length, 1);
    replies.management = async () => problem(401, 'LOG_IN_AS_ENDED');
    await act(async () => { await fetch('/api/v1/domains'); });
    await act(async () => {});
    assert.equal(tree.root.findByType(Login).props.sessionEnded, true);
    assert.deepEqual(notice(), ['accessHold.signinLogInAsEnded']);
  } finally { await clean(); }
  const value = (file, key) => source(`../src/i18n/${file}.ts`).match(new RegExp(`'${key.replace('.', '\\.')}': "([^"]+)",`))?.[1];
  const key = 'accessHold.signinLogInAsEnded';
  for (const shell of ['en', 'tr']) assert.equal(value(shell, key), undefined, `${key} must not grow the boot payload`);
  assert.match(value('screens/setup/en', key), /signed in as with “Log in as” can no longer be used that way.*Sign in again with your own account; nothing on the server was changed\./s);
  assert.match(value('screens/setup/tr', key), /“Farklı giriş yap” ile girdiğiniz hesap artık bu yolla kullanılamıyor.*Kendi hesabınızla yeniden giriş yapın; sunucuda hiçbir şey değişmedi\./s);
  // The recovery page's own check counts the answer as "the panel answers" (the rule lives in lib/panelAnswer.ts since alpha.166).
  assert.match(source('../src/lib/panelAnswer.ts'), /'LOG_IN_AS_ENDED'\] as unknown\[\]\)\.includes\(value\?\.code\)/);
  assert.match(source('../src/offline/page.ts'), /answered = panelAnswered\(response\.status, response\.ok, await response\.json\(\)\);/);
});

// Lets the reload's question to the panel settle (a fetch, its body, the decision).
const settle = () => act(async () => { for (let i = 0; i < 10; i++) await new Promise(done => setImmediate(done)); });

test('a part that fails to load after an update says so before the page reloads, and the reload waits for the panel to answer; with nothing drawn the entry point reloads', async () => {
  fixture();
  try {
    // alpha.166: the panel may be restarting for an update when the part fails.
    const asked = [];
    let answer = async () => { throw new TypeError('the panel is restarting'); };
    globalThis.fetch = async (url, init) => { asked.push([url, init?.credentials]); return answer(); };
    await act(async () => { tree = Renderer.create(React.createElement(UpdateReloadNotice)); });
    assert.equal(tree.toJSON(), null);
    let claimed;
    await act(async () => { claimed = !window.dispatchEvent(new Event(UPDATE_RELOAD_EVENT, { cancelable: true })); });
    assert.equal(claimed, true, 'the mounted interface takes over the reload');
    assert.equal(tree.root.findByProps({ role: 'status' }).props.children, 'accessHold.updateReload');
    assert.ok(text().includes('accessHold.updateReloadTitle'));
    assert.equal(reloads, 0, 'the reason is shown first');
    // The owner may reload at once instead of waiting for it.
    await act(async () => button('app.reload').props.onClick());
    assert.equal(reloads, 1); reloads = 0;
    await act(async () => { window.dispatchEvent(new Event(UPDATE_RELOAD_EVENT, { cancelable: true })); });
    assert.equal(timers.filter(timer => timer.live && timer.ms === UPDATE_RELOAD_DELAY_MS).length, 1, 'one reload, however many parts fail');
    await fire(UPDATE_RELOAD_DELAY_MS);
    await settle();
    assert.equal(reloads, 0, 'no reload while the panel does not answer');
    assert.deepEqual(asked, [['/api/v1/panel/availability', undefined]], 'one question, with the page\'s own sign-in');
    // A server error is not the panel's answer either; the page asks again three seconds later.
    answer = async () => new Response('Bad gateway', { status: 502 });
    assert.equal(await fire(RELOAD_CHECK_MS), 1);
    await settle();
    assert.equal(reloads, 0);
    answer = async () => available('starting');
    assert.equal(await fire(RELOAD_CHECK_MS), 1);
    await settle();
    assert.equal(reloads, 1, 'reloaded once the panel answered');
    assert.equal(asked.length, 3);
    assert.equal(timers.filter(timer => timer.live).length, 0, 'and it asks no more');
    await clean();
    // A notice that goes away while it waits stops asking and does not reload.
    fixture();
    let questions = 0;
    globalThis.fetch = async () => { questions++; throw new TypeError('the panel is restarting'); };
    await act(async () => { tree = Renderer.create(React.createElement(UpdateReloadNotice)); });
    await act(async () => { window.dispatchEvent(new Event(UPDATE_RELOAD_EVENT, { cancelable: true })); });
    await fire(UPDATE_RELOAD_DELAY_MS);
    await settle();
    await clean();
    await fire(RELOAD_CHECK_MS);
    await settle();
    assert.equal(questions, 1); assert.equal(reloads, 0);
    await clean();
    // Wording not there (nothing has been drawn yet): the event is left alone and the entry point reloads at once.
    for (const [Component, extra] of [[BareUpdateReloadNotice, {}], [UpdateReloadNotice, { screensReady: false }]]) {
      fixture(extra);
      await act(async () => { tree = Renderer.create(React.createElement(Component)); });
      assert.equal(window.dispatchEvent(new Event(UPDATE_RELOAD_EVENT, { cancelable: true })), true);
      assert.equal(tree.toJSON(), null); assert.equal(timers.length, 0);
      await clean();
    }
  } finally { await clean(); }
  const entry = source('../src/main.tsx');
  // With nothing drawn the entry point reloads, and that reload waits for the panel's answer too (alpha.166).
  assert.match(entry, /event\.preventDefault\(\)[\s\S]{0,600}if \(window\.dispatchEvent\(new Event\(UPDATE_RELOAD_EVENT, \{ cancelable: true \}\)\)\) reloadWhenPanelAnswers\(\)/);
  assert.match(entry, /^import \{ reloadWhenPanelAnswers \} from '\.\/lib\/panelAnswer'$/m);
  assert.doesNotMatch(entry, /window\.location\.reload\(\)/);
  assert.match(entry, /<ToastContainer \/>\s*<UpdateReloadNotice \/>\s*<App \/>/);
  // Still once per window: a reload that did not help is not repeated.
  assert.match(entry, /now - lastReload > CHUNK_RELOAD_WINDOW_MS/);
});

test('the wording part is fetched ahead of need and never at the moment a hold begins', () => {
  const loader = source('../src/lib/accessGuidance.ts');
  assert.match(loader, /loading \?\?= import\('\.\.\/components\/AccessGuidance'\)/);
  // No eager module imports the wording statically, or its copy would have to boot with the shell.
  for (const file of ['components/AccessHold.tsx', 'components/Login.tsx', 'components/UpdateReloadNotice.tsx', 'components/LicenseOnboarding.tsx', 'App.tsx', 'main.tsx']) {
    assert.doesNotMatch(source(`../src/${file}`), /from ['"][^'"]*\/AccessGuidance['"]/, file);
    assert.doesNotMatch(source(`../src/${file}`), /['"`]accessHold\./, file);
  }
  const hold = source('../src/components/AccessHold.tsx');
  assert.match(hold, /const guidance = useAccessGuidance\(\);/);
  assert.match(hold, /const copy = guidance && screensReady \? guidance\.accessHoldCopy\(t, stuck \? 'updateStuck' : updating \? 'update' : cause, waiting\) : null;/);
  // The layer is the shared dialogue, with no silent way out, above the page and outside its inert subtree.
  assert.match(hold, /createPortal\(\s*<div ref=\{layer\} className="relative z-\[120\]" data-top-layer="hold"/);
  assert.match(hold, /dismissible=\{false\}/);
  assert.doesNotMatch(hold, /onDismiss/);
});

// Real-browser inspection of commit 8a65d4ca (2026-10-08). Each of these was seen
// on screen; the tests here hold the cause, the browser run holds the look.
test('browser findings on the hold layer: no control-like ring, no empty band, one scrim, on top of every overlay', () => {
  const hold = source('../src/components/AccessHold.tsx');
  // The title takes programmatic focus for a screen reader and draws no focus ring: it is not a control.
  assert.match(hold, /<span ref=\{heading\} tabIndex=\{-1\} className="outline-none focus-visible:outline-none">\{title\}<\/span>/);
  // The body exists only when it has something to say; the description is the standing live region.
  assert.match(hold, /\{\(resume \|\| address \|\| later\) && <div [^>]*role="status"/);
  assert.match(hold, /description=\{<span aria-live="polite">\{help\}<\/span>\}/);
  // The address wraps as an address, never inside a word or the scheme.
  assert.doesNotMatch(hold, /break-all/);
  assert.doesNotMatch(source('../src/components/RecoveryAccess.tsx').slice(source('../src/components/RecoveryAccess.tsx').indexOf('export function RecoveryAccess(')), /break-all/);
  // Above the component-operation and update overlays, below the reload dialogue.
  const layerOf = file => [...source(`../src/components/${file}`).matchAll(/\bz-\[(\d+)\]/g)].map(match => Number(match[1]));
  for (const file of ['OperationOverlay.tsx', 'ComponentOperation.tsx', 'SystemUpdateOperation.tsx', 'ui.tsx', 'Toast.tsx']) {
    for (const z of layerOf(file)) assert.ok(z < 120, `${file} draws at ${z}, above the hold`);
  }
  assert.deepEqual(layerOf('AccessHold.tsx'), [120]);
  assert.deepEqual(layerOf('AccessGuidance.tsx'), [130]);
  // Focus stays in the layer while it is drawn, also against an overlay outside the held pages.
  assert.match(hold, /if \(heading\.current \? layer\.current\?\.contains\(event\.target\) : !node\.contains\(event\.target\)\) return;/);
  // One scrim at most: while one of the two top layers is drawn, every scrim under it is cleared.
  const css = source('../src/index.css');
  assert.match(css, /body:has\(\[data-top-layer\]\) \[class\*="bg-scrim"\]:not\(\[data-top-layer\] \*, \[data-top-layer\]\),\s*body:has\(\[data-top-layer="reload"\]\) \[data-top-layer="hold"\] \[class\*="bg-scrim"\] \{\s*background-color: transparent;/);
  // Every scrim the rule has to find is spelled with the class it looks for.
  for (const file of ['ui.tsx', 'OperationOverlay.tsx', 'ComponentOperation.tsx', 'SystemUpdateOperation.tsx', 'HelpDrawer.tsx', 'Layout.tsx']) {
    const text = source(`../src/components/${file}`);
    assert.equal((text.match(/fixed inset-0/g) ?? []).length <= (text.match(/bg-scrim\//g) ?? []).length, true, `${file} dims the page with something the rule cannot clear`);
  }
  // The reload notice is the shared dialogue on top, with its cost and an action.
  const guidance = source('../src/components/AccessGuidance.tsx');
  assert.match(guidance, /<div data-top-layer="reload" className="relative z-\[130\]">\s*<Dialog id="update-reload" dismissible=\{false\}/);
  assert.match(guidance, /actions=\{<Button variant="primary" onClick=\{\(\) => window\.location\.reload\(\)\}>\{t\('app\.reload'\)\}<\/Button>\}/);
});

test('a refusal cannot make the access gate read without pause', () => {
  // The access route's own coded refusal is the gate's answer; it does not ask for another read.
  const gate = app.slice(app.indexOf('function AuthGate()'), app.indexOf('function StandaloneRecovery('));
  assert.match(gate, /\.includes\(problem\.code\)\s*&& !url\.includes\('\/api\/v1\/license\/access'\)\) \{\s*window\.dispatchEvent\(new Event\('celikpanel:license-locked'\)\);/);
  // While access stays unknown, refusals read no more often than the regular re-check.
  const onboarding = source('../src/components/LicenseOnboarding.tsx');
  assert.match(onboarding, /if \(known \|\| Date\.now\(\) - lastRead\.current >= UNKNOWN_RECHECK_MS\) void check\(\);/);
  assert.match(onboarding, /controller\.current = request;\s*lastRead\.current = Date\.now\(\);/);
});

// The browser's update record names the update only within 30 minutes of its
// start (2026-10-10): a browser that never saw the end would otherwise name an
// update forever. Exactly one declaration of the record key exists.
// Kayit guncellemeyi yalniz baslangicindan sonraki 30 dakika icinde anar.
test('the update record names the update only within 30 minutes of its start', async () => {
  const { savedUpdateUnfinished, UPDATE_CAUSE_WINDOW_MS } = await import(observationURL);
  assert.equal(UPDATE_CAUSE_WINDOW_MS, 30 * 60 * 1000);
  const id = 'f'.repeat(32), now = 1_800_000_000_000;
  const at = (createdAt, phase = 'active') => JSON.stringify({ state_version: 1, phase, marker: { marker_version: 1, request_id: id, created_at: createdAt } });
  assert.equal(savedUpdateUnfinished(at(now), now), true, 'just started');
  assert.equal(savedUpdateUnfinished(at(now - UPDATE_CAUSE_WINDOW_MS), now), true, 'at the limit');
  assert.equal(savedUpdateUnfinished(at(now - UPDATE_CAUSE_WINDOW_MS - 1), now), false, 'past the limit');
  assert.equal(savedUpdateUnfinished(at(now + 60000), now), false, 'a start in the future is not trusted');
  assert.equal(savedUpdateUnfinished(at(now, 'terminal'), now), false, 'an ended update');
  for (const createdAt of [undefined, 0, -1, 'now', Number.NaN]) assert.equal(savedUpdateUnfinished(at(createdAt), now), false, String(createdAt));
  assert.equal(savedUpdateUnfinished(null, now), false);
  const declarations = ['../src/lib/recoveryObservation.ts', '../src/components/SystemUpdateOperation.tsx', '../src/components/AccessHold.tsx', '../src/components/RecoveryAccess.tsx', '../src/offline/page.ts']
    .map(path => (source(path).match(/'celikpanel\.system-update-operation\.v1'/g) || []).length);
  assert.deepEqual(declarations, [1, 0, 0, 0, 0]);
});

// The open item of set17 D1 (2026-10-15): while the new Panel starts after an
// update, its management answers 503 PANEL_STARTING. The first such answer to
// any request marked the session unavailable: AccessHold held the pages, App
// paused the update tracking (publishSystemUpdateAuthentication(false)) and the
// update's navigation lease released its engaged lock for good. While the
// followed update restarts the Panel, inside its own restart window, such an
// answer is that restart: no hold, the tracking is not paused, the lock stays
// until its own bound, and the Panel's readiness is read every 5 s. After the
// window, the session is marked as before. A controlled clock; the lease, the
// session, the hold and the restart signal are the real ones.
//
// set17 D1'in acik maddesi: guncellemeden sonra yeni Panel baslarken gelen
// PANEL_STARTING yaniti, guncellemenin kendi penceresi icinde oturumu tutmaz,
// izlemeyi duraklatmaz ve gezinme kilidini birakmaz; pencereden sonra eski
// davranis gecerlidir.
const leaseWatchdogURL = dataModule(compile('../src/lib/systemUpdateWatchdog.ts'));
const leaseURL = link('../src/lib/useSystemUpdateNavigationLease.ts', specifier => specifier.endsWith('/systemUpdateWatchdog') ? leaseWatchdogURL : stub);
const { useSystemUpdateNavigationLease } = await import(leaseURL);
const restartSignal = await import(restartURL);
const { UPDATE_RESTART_SESSION_READ_MS } = await import(startingURL);
const settleAll = async () => { for (let i = 0; i < 6; i++) await new Promise(done => setImmediate(done)); };
function fakeTime(start) {
  const saved = { setTimeout: window.setTimeout, clearTimeout: window.clearTimeout, setInterval: window.setInterval, clearInterval: window.clearInterval, now: Date.now };
  let now = start, next = 1; const tasks = new Map();
  window.setTimeout = (fn, delay = 0) => { const id = next++; tasks.set(id, { at: now + Math.max(0, Number(delay) || 0), fn, every: 0 }); return id; };
  window.setInterval = (fn, delay = 0) => { const id = next++; tasks.set(id, { at: now + delay, fn, every: Math.max(1, delay) }); return id; };
  window.clearTimeout = window.clearInterval = id => { tasks.delete(id); };
  Date.now = () => now;
  return {
    async advance(ms) {
      const target = now + ms;
      for (;;) {
        let due = null;
        for (const [id, task] of tasks) if (task.at <= target && (!due || task.at < due[1].at)) due = [id, task];
        if (!due) break;
        const [id, task] = due;
        now = task.at;
        if (task.every) task.at += task.every; else tasks.delete(id);
        await act(async () => { task.fn(); await settleAll(); });
      }
      now = target;
      await act(settleAll);
    },
    restore() { Object.assign(window, { setTimeout: saved.setTimeout, clearTimeout: saved.clearTimeout, setInterval: saved.setInterval, clearInterval: saved.clearInterval }); Date.now = saved.now; },
  };
}
const REQUEST = 'b'.repeat(32);
// The Panel as an update restarts it: answering, then refusing connections,
// then starting (management refused with PANEL_STARTING, readiness "starting"),
// then ready again.
async function restartLab(start, startedAt) {
  const lab = { phase: 'up', reads: [], lease: [], startedAt };
  const replies = {
    me: async () => { if (lab.phase === 'down') throw new TypeError('Failed to fetch'); return admin; },
    availability: async () => {
      lab.reads.push(Date.now() - start);
      if (lab.phase === 'down') throw new TypeError('Failed to fetch');
      return available(lab.phase === 'starting' ? 'starting' : 'ready');
    },
    management: async () => {
      if (lab.phase === 'down') throw new TypeError('Failed to fetch');
      return lab.phase === 'starting' ? problem(503, 'PANEL_STARTING') : Response.json({});
    },
  };
  const values = new Map();
  const runtime = {
    now: () => Date.now(), monotonicNow: () => Date.now(),
    schedule: (fn, delay) => window.setTimeout(fn, delay), cancel: id => window.clearTimeout(id),
    storage: { getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value), removeItem: key => values.delete(key), key: () => null, length: 0 },
    subscribe: () => () => {}, subscribeWake: () => () => {},
  };
  // Wired as App and the provider wire it: the lock is requested while the
  // update tracking runs, and the tracking runs while the session publishes true.
  function Lease() {
    const [tracking, setTracking] = React.useState(false);
    globalThis.holdTest.onPublished = setTracking;
    const lease = useSystemUpdateNavigationLease(REQUEST, startedAt, tracking, 'none', runtime);
    lab.lease.push(lease.blocked);
    return null;
  }
  fixture({ Routes, me: () => replies.me(), reads: 0 });
  globalThis.fetch = (url, options) => { globalThis.holdTest.requests = [...(globalThis.holdTest.requests ?? []), [String(url), options?.method ?? 'GET']]; return String(url).includes('/panel/availability') ? replies.availability() : replies.management(String(url)); };
  mounts = 0;
  await act(async () => { tree = Renderer.create(React.createElement(React.Fragment, null, React.createElement(Lease), React.createElement(AuthGate))); await settleAll(); });
  return lab;
}
// Requests the page, the update tracking and the licence gate make while the Panel starts.
async function startingAnswers() {
  await act(async () => {
    await fetch('/api/v1/license/access');
    await fetch(`/api/v1/panel/update/status?request_id=${REQUEST}`);
    await fetch('/api/v1/domains');
    await settleAll();
  });
}
const publishedSince = from => globalThis.holdTest.published.slice(from);
const signal = (startedAt, lostSince) => act(async () => restartSignal.publishSystemUpdateRestart({ requestID: REQUEST, startedAt, lostSince }));
const noSignal = () => act(async () => restartSignal.publishSystemUpdateRestart(null));
function assertPageStayed() {
  assert.equal(tree.root.findAllByType('main').length, 1, 'the page stays mounted');
  assert.equal(mounts, 1, 'the page was never rebuilt');
}

test('update restart: PANEL_STARTING inside the restart window holds nothing, keeps the tracking and the lock, and reads readiness on', async () => {
  const start = Date.now();
  const clock = fakeTime(start);
  try {
    // The update started 20 s before; the server has said it is active.
    const lab = await restartLab(start, start - 20000);
    await signal(lab.startedAt, null);
    await clock.advance(2000);
    assert.equal(globalThis.holdTest.published.at(-1), true, 'the update tracking runs');
    assert.equal(lab.lease.at(-1), true, 'the update holds its navigation lock');
    const from = globalThis.holdTest.published.length;
    // T+20 s: the old Panel stops; the tracking's first lost read at T+25.6 s.
    await clock.advance(18000);
    lab.phase = 'down';
    await clock.advance(5600);
    await signal(lab.startedAt, start + 25600);
    await act(async () => { await fetch('/api/v1/domains').catch(() => {}); });
    // T+40 s: the new Panel answers, its management still starting, for 20 s.
    await clock.advance(40000 - (Date.now() - start));
    lab.phase = 'starting';
    const readsBefore = lab.reads.length;
    await startingAnswers();
    await clock.advance(1);
    assert.equal(held().length, 0, 'no held pages');
    assert.equal(layers().length, 0, 'no "The Panel is starting" dialog over the update');
    assert.ok(!text().includes('recovery.startingTitle'), text());
    assert.equal(tree.root.findByType('article').props.suspended, false, 'the licence gate is not suspended');
    assert.deepEqual(publishedSince(from).filter(value => value === false), [], 'the update tracking is not paused');
    assert.equal(lab.lease.at(-1), true, 'the lock is kept');
    // Repeated answers through the start: still nothing; readiness read every 5 s.
    for (let i = 0; i < 3; i++) { await startingAnswers(); await clock.advance(UPDATE_RESTART_SESSION_READ_MS); }
    assert.equal(held().length, 0);
    const during = lab.reads.slice(readsBefore);
    assert.ok(during.length >= 3, `readiness is read on during the start: ${during}`);
    assert.ok(during.every((at, index) => index === 0 || at - during[index - 1] >= UPDATE_RESTART_SESSION_READ_MS), `not more often than every 5 s: ${during}`);
    // T+60 s: ready. The next read ends the wait; no hold was ever drawn.
    await clock.advance(60000 - (Date.now() - start));
    lab.phase = 'up';
    await clock.advance(UPDATE_RESTART_SESSION_READ_MS);
    const settled = lab.reads.length;
    await clock.advance(3 * UPDATE_RESTART_SESSION_READ_MS);
    assert.equal(lab.reads.length, settled, 'a ready answer ends the readiness reads');
    assert.equal(held().length, 0);
    assert.deepEqual(publishedSince(from).filter(value => value === false), []);
    assert.equal(lab.lease.at(-1), true, 'still locked after the Panel came back');
    assertPageStayed();
    // The lock still ends by its own bound: 2 minutes from the update's start (T+100 s).
    await clock.advance(100000 - (Date.now() - start) - 1000);
    assert.equal(lab.lease.at(-1), true, '1 s before its bound');
    await clock.advance(2000);
    assert.equal(lab.lease.at(-1), false, 'released by its own bound');
    assert.deepEqual(publishedSince(from).filter(value => value === false), []);
    assert.ok(globalThis.holdTest.requests.every(([, method]) => method === 'GET'), 'reads only');
  } finally { await noSignal(); clock.restore(); await clean(); }
});

test('update restart: the window bounds the wait; repeated answers cannot extend it; then the hold explains as before', async () => {
  const start = Date.now();
  const clock = fakeTime(start);
  try {
    // Started 5 min 30 s before: the window is 2 minutes from the first PANEL_STARTING answer (T+5 s).
    const lab = await restartLab(start, start - 330000);
    await signal(lab.startedAt, null);
    await clock.advance(5000);
    const from = globalThis.holdTest.published.length;
    lab.phase = 'starting';
    await startingAnswers();
    // Answers keep coming until 2 s before the end.
    while (Date.now() - start < 115000) { await clock.advance(10000); await startingAnswers(); }
    await clock.advance(125000 - 2000 - (Date.now() - start));
    await startingAnswers();
    assert.equal(held().length, 0, '2 s before the end: still the update restart');
    assert.deepEqual(publishedSince(from).filter(value => value === false), []);
    await clock.advance(4000);
    assert.equal(held().length, 1, '2 s after the end: the session is marked as before');
    await clock.advance(2000);
    assert.ok(text().includes('recovery.startingTitle'), text());
    assert.equal(globalThis.holdTest.published.at(-1), false, 'and the tracking is paused as before');
    assertPageStayed();
  } finally { await noSignal(); clock.restore(); await clean(); }
});

test('update restart control: without a followed update PANEL_STARTING holds the page, pauses the tracking and the lock ends', async () => {
  const start = Date.now();
  const clock = fakeTime(start);
  try {
    const lab = await restartLab(start, start - 20000);
    await clock.advance(2000);
    assert.equal(lab.lease.at(-1), true);
    lab.phase = 'starting';
    await startingAnswers();
    await clock.advance(2000);
    assert.equal(held().length, 1);
    assert.ok(text().includes('recovery.startingTitle'), text());
    assert.equal(globalThis.holdTest.published.at(-1), false);
    assert.equal(lab.lease.at(-1), false, 'an engaged lock that is no longer requested is released for good');
  } finally { clock.restore(); await clean(); }
});
