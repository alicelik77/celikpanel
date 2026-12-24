import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import ts from 'typescript';
import { en } from '../src/i18n/en.ts';

// The signed-in part (19 December 2026) is fetched after sign-in. Mounted here
// with the real slot from App.tsx, the real src/SignedIn.tsx and the real
// component operation provider:
//   - while the part loads, only the start-up indicator is drawn: nothing of the
//     signed-in pages can be used;
//   - a reload in the middle of a running operation comes back to the locked
//     window: the provider is mounted and locked before any route draws;
//   - a part that could not be loaded says so in its place with Retry (the
//     existing sentence), and Retry loads it; a load that "succeeds" without
//     the module (the entry point already reloads once) is a failed load too;
//   - an error the signed-in pages throw is not taken for a failed load: it goes
//     on to the boundary above, as before; and what is above the slot (the update
//     tracker in App.tsx) stays mounted while the part has failed.
//
// Oturum bölümü yüklenirken yalnız açılış göstergesi görünür; çalışan bir işlem
// sırasında yeniden yüklemede kilit sayfalardan önce gelir; yüklenemezse yerinde
// Tekrar dene ile söylenir; üstündeki güncelleme izleyicisi yerinde kalır.
const require = createRequire(import.meta.url);
const reactURL = pathToFileURL(require.resolve('react')).href;
const dataModule = (source) => 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const compile = (text) => ts.transpileModule(text, { compilerOptions: { jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;

const stub = dataModule(`import React from '${reactURL}';
 export const useI18n = () => ({ locale: 'en', screensReady: true, screensFailed: false, t: (key, vars = {}) => {
   let text = globalThis.partCatalog[key] ?? key;
   for (const [name, value] of Object.entries(vars)) text = text.replaceAll('{' + name + '}', String(value));
   return text;
 } });
 export const readApiError = async (response) => ({ message: 'error ' + response.status });
 export const useNavigationBlocker = () => {};
 export const useAuth = () => ({ role: 'admin', user: { username: 'owner', features: {}, impersonating: globalThis.partImpersonating === true } });
 export const showToast = () => {};
 export const keepAccountLanguage = async (locale) => { (globalThis.keptLanguages ??= []).push(locale); return true; };
 export const createPortal = (node) => node;
 export const invalidate = () => [];
 export const scanRefusedBySetup = () => false;
 export const Spinner = () => React.createElement('start-up-indicator');
 export const navItems = [];
 export const canAccessPath = () => true;
 export const componentsAddress = () => '/components';
 export const settingsRedirect = () => null;
 export const Layout = ({ children }) => React.createElement('signed-in-frame', null, children);
 export const ServerSetupGate = ({ children }) => children;
 export const Route = () => null;
 export const Navigate = () => null;
 export const useNavigate = () => globalThis.partNavigate;
 export const useParams = () => ({});
 export const useLocation = () => ({ pathname: '/', search: '', hash: '' });
`);
const providerSource = read('../src/components/ComponentOperation.tsx');
// The overlay chunk never arrives here: the provider's own scrim is the lock that is drawn while it loads.
const neverURL = dataModule('await new Promise(() => {}); export {};');
const providerURL = dataModule(`import React from '${reactURL}';\n` + compile(providerSource)
  .replace(/from ['"]([^'"]+)['"]/g, (_, name) => `from '${name === 'react' ? reactURL : stub}'`)
  .replace(/import\(['"]([^'"]+)['"]\)/g, () => `import('${neverURL}')`));
// The routes report, the first time they draw, whether the operation's lock was already up.
const routesURL = dataModule(`import React from '${reactURL}';
 import { useComponentOperation } from '${providerURL}';
 export * from '${stub}';
 export const Routes = () => {
   const { locked, operation } = useComponentOperation();
   globalThis.firstRouteDraw ??= { locked, operation: operation?.id ?? null };
   return React.createElement('route-content');
 };
`);
const lazyNamedURL = dataModule(`import React from '${reactURL}';\n` + compile(read('../src/lazyNamed.tsx')).replace(/from ['"]([^'"]+)['"]/g, (_, name) => `from '${name === 'react' ? reactURL : stub}'`));
const signedInURL = dataModule(`import React from '${reactURL}';\n` + compile(read('../src/SignedIn.tsx'))
  .replace(/from ['"]([^'"]+)['"]/g, (_, name) => `from '${name === 'react' ? reactURL : name === './router' ? routesURL
    : name.endsWith('/ComponentOperation') ? providerURL : name === './lazyNamed' ? lazyNamedURL : stub}'`)
  .replace(/import\(['"]([^'"]+)['"]\)/g, () => `import('${neverURL}')`));

const app = read('../src/App.tsx');
const slotSource = app.slice(app.indexOf('class SignedInLoadError'), app.indexOf('// AuthGate is the front door'));
assert.ok(slotSource.includes('function SignedInSlot()'), 'the slot is where this test reads it');
// Each test gets the slot module afresh: the slot keeps its loaded part for the page's life.
let slots = 0;
const freshSlot = async () => (await import(dataModule(`// slot ${++slots}\nimport React, { Component, lazy, Suspense, useState } from '${reactURL}';
 import { useI18n, Spinner } from '${stub}';
 const PageLoading = () => React.createElement('div', { className: 'start-up' }, React.createElement(Spinner));
 const CouldNotCheck = (props) => React.createElement('could-not-check', { text: props.text, onRetry: props.onRetry });
 ${compile(slotSource).replace(/import\(['"]\.\/SignedIn['"]\)/g, 'globalThis.loadSignedIn()')}
 export { SignedInSlot };`))).SignedInSlot;
assert.match(slotSource, /import\('\.\/SignedIn'\)/, 'the slot fetches the signed-in part');
// The build wraps an import() and anything chained onto it in its preload helper; a load the entry point answers with
// its one reload then comes out of that helper as nothing. The check must run after the helper, so the import stands
// alone (the real browser check found a chained check turning that case into a TypeError, 19 Dec 2026).
assert.match(slotSource, /const importSignedIn = \(\) => import\('\.\/SignedIn'\);/, 'the import stands alone');
assert.doesNotMatch(slotSource, /import\('\.\/SignedIn'\)\s*\.then/, 'no check chained onto the import itself');
assert.match(slotSource, /lazy\(\(\) => importSignedIn\(\)\.then\(/, 'the check runs on what the helper hands back');

const ID = 'a'.repeat(32);
const KEYS = ['celikpanel.components.operation-id', 'celikpanel.components.operation-label'];
let storage, tree;
const realTimeout = setTimeout;
globalThis.HTMLElement = class {};
const root = { attributes: new Map(), hasAttribute(name) { return this.attributes.has(name); }, getAttribute(name) { return this.attributes.get(name) ?? null; }, setAttribute(name, value) { this.attributes.set(name, value); }, removeAttribute(name) { this.attributes.delete(name); } };
globalThis.document = Object.assign(new EventTarget(), { visibilityState: 'visible', activeElement: null, body: {}, getElementById: (id) => (id === 'root' ? root : null), addEventListener() {}, removeEventListener() {} });
globalThis.window = Object.assign(new EventTarget(), { setTimeout: () => ({}), clearTimeout: () => {}, setInterval: () => ({}), clearInterval: () => {}, location: { reload() {} } });
globalThis.sessionStorage = { getItem: (key) => (storage.has(key) ? storage.get(key) : null), setItem: (key, value) => { storage.set(key, String(value)); }, removeItem: (key) => { storage.delete(key); } };
globalThis.localStorage = globalThis.sessionStorage;
globalThis.partCatalog = en;
globalThis.partNavigate = () => {};
const originalFetch = globalThis.fetch;

const settle = async () => { for (let round = 0; round < 6; round++) await act(async () => { await new Promise((resolve) => realTimeout(resolve, 0)); }); };
const all = (type) => tree.root.findAll((node) => node.type === type);
const lockShown = () => tree.root.findAll((node) => node.props && (node.props.role === 'dialog' || (node.props.role === 'status' && /fixed inset-0/.test(node.props.className ?? '')))).length > 0;
const deferred = () => { let resolve, reject; const promise = new Promise((a, b) => { resolve = a; reject = b; }); return { promise, resolve, reject }; };

class Above extends React.Component {
  state = { error: null };
  static getDerivedStateFromError(error) { return { error }; }
  componentDidMount() { globalThis.aboveMounts = (globalThis.aboveMounts ?? 0) + 1; }
  componentWillUnmount() { globalThis.aboveUnmounts = (globalThis.aboveUnmounts ?? 0) + 1; }
  render() { return this.state.error ? React.createElement('recovery-page', { message: String(this.state.error.message) }) : React.createElement('update-tracker', null, this.props.children); }
}
const mount = async () => { const SignedInSlot = await freshSlot(); await act(async () => { tree = Renderer.create(React.createElement(Above, null, React.createElement(SignedInSlot))); }); };
const recovery = () => all('recovery-page').map((node) => node.props.message).join(' | ');
const unmount = async () => { if (tree) await act(async () => tree.unmount()); tree = undefined; globalThis.fetch = originalFetch; };

test('a reload during an operation: the start-up indicator while the part loads, then the lock is up before any route draws', async () => {
  storage = new Map([[KEYS[0], ID], [KEYS[1], 'Nginx']]);
  root.attributes.clear();
  delete globalThis.firstRouteDraw;
  const calls = [];
  globalThis.fetch = async (url, init = {}) => {
    calls.push(`${init.method || 'GET'} ${url}`);
    return Response.json({ operation: { id: ID, request_id: 'b'.repeat(32), kind: 'service_install', service_id: 'nginx', status: 'running', phase: 'installing', started_at: '2026-12-19T15:00:00Z' } });
  };
  const part = deferred();
  globalThis.loadSignedIn = () => part.promise;
  try {
    await mount();
    await settle();
    assert.equal(all('start-up-indicator').length, 1, 'the start-up indicator is drawn while the part loads');
    assert.equal(all('route-content').length, 0, 'no page is drawn before the part');
    assert.equal(all('signed-in-frame').length, 0);
    assert.equal(lockShown(), false);
    assert.equal(globalThis.firstRouteDraw, undefined);

    part.resolve(await import(signedInURL));
    await settle();
    assert.equal(recovery(), '', 'the part drew without an error');
    assert.deepEqual(globalThis.firstRouteDraw, { locked: true, operation: ID }, 'the routes first drew under a provider that was already locked on the running operation');
    assert.equal(all('route-content').length, 1);
    assert.ok(lockShown(), 'the locked window is drawn');
    assert.ok(root.hasAttribute('inert'), 'the page under it cannot be used');
    assert.ok(calls.every((call) => call.startsWith('GET ')), `only reads: ${calls.join(', ')}`);
    assert.equal(all('start-up-indicator').length, 0);
  } finally {
    await unmount();
  }
});

test('a part that could not be loaded says so in its place with Retry; Retry loads it; the tracker above stays mounted', async () => {
  storage = new Map();
  globalThis.aboveMounts = 0; globalThis.aboveUnmounts = 0;
  let loads = 0;
  const answers = [
    () => Promise.reject(new TypeError('Failed to fetch dynamically imported module')),
    // The entry point cancels the first failure to reload once; the import then ends without the module.
    () => Promise.resolve(undefined),
    () => Promise.resolve({ SignedInPart: () => React.createElement('signed-in-pages') }),
  ];
  globalThis.loadSignedIn = () => answers[loads++]();
  try {
    await mount();
    await settle();
    const failed = () => all('could-not-check');
    assert.equal(failed().length, 1, 'the failure is said in place');
    assert.equal(failed()[0].props.text, en['app.pageLoadFailed'], 'with the existing sentence');
    assert.equal(all('signed-in-pages').length + all('route-content').length, 0);
    assert.equal(all('update-tracker').length, 1, 'the tracker above is still there');

    await act(async () => failed()[0].props.onRetry());
    await settle();
    assert.equal(loads, 2, 'Retry fetched the part again');
    assert.equal(failed().length, 1, 'an import that ends without the module is a failed load too');

    await act(async () => failed()[0].props.onRetry());
    await settle();
    assert.equal(loads, 3);
    assert.equal(failed().length, 0);
    assert.equal(all('signed-in-pages').length, 1, 'the part is drawn after Retry');
    assert.deepEqual([globalThis.aboveMounts, globalThis.aboveUnmounts], [1, 0], 'nothing above the slot was mounted again');
  } finally {
    await unmount();
  }
});

test('an error the signed-in pages throw is not a failed load: it goes on to the boundary above', async () => {
  storage = new Map();
  const quiet = console.error;
  console.error = () => {};
  globalThis.loadSignedIn = () => Promise.resolve({ SignedInPart: () => { throw new Error('a page broke'); } });
  try {
    await mount();
    await settle();
    assert.equal(all('could-not-check').length, 0);
    assert.equal(all('recovery-page').length, 1);
    assert.equal(all('recovery-page')[0].props.message, 'a page broke');
  } finally {
    console.error = quiet;
    await unmount();
  }
});

test('the person’s language goes to their letters after sign-in, never the language of someone signed in as them', async () => {
  storage = new Map();
  globalThis.fetch = async () => Response.json({ operation: null });
  const part = await import(signedInURL);
  globalThis.loadSignedIn = async () => part;
  for (const [impersonating, kept] of [[false, ['en']], [true, []]]) {
    globalThis.partImpersonating = impersonating;
    globalThis.keptLanguages = [];
    try {
      await mount();
      await settle();
      assert.equal(all('route-content').length, 1);
      assert.deepEqual(globalThis.keptLanguages, kept);
    } finally { await unmount(); }
  }
  delete globalThis.partImpersonating;
});
