import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import ts from 'typescript';
import { languageModule } from './fixtures/languages.mjs';
import { readApiError } from '../src/lib/apiError.ts';
import { enDbManager } from '../src/i18n/dbManager/en.ts';
import { trDbManager } from '../src/i18n/dbManager/tr.ts';
import { enComponentsScreens } from '../src/i18n/screens/components/en.ts';
import { trComponentsScreens } from '../src/i18n/screens/components/tr.ts';

// Database tool join, slice S3, the integration's decisions on the web side:
//   d: a refused turn-on carries the panel's state; the operation's failure window shows its sentence for the
//      administrator in the interface language, and the server's English message only when no state decodes;
//   f: the operation's window while the tool is being turned on says "turning on", never installing, packages or
//      downloading, in the tool's own words; the tool has no page of its own (its entry on Components is the place).
// The window (OperationOverlay.tsx), the state decoder, the tool's words and the operation guidance are the real
// ones; the shared controls and the shell's translator are stand-ins. Test values only.
//
// Reddedilen çalıştırma durumunun cümlesini gösterir; çalıştırma penceresi kurulumdan söz etmez.

const require = createRequire(import.meta.url);
const reactURL = pathToFileURL(require.resolve('react')).href;
const dataURL = (source) => `data:text/javascript;base64,${Buffer.from(source).toString('base64')}`;
const compile = (source) => ts.transpileModule(source, { compilerOptions: {
  jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020,
} }).outputText;
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

const providerSource = read('../src/components/ComponentOperation.tsx');
const decoderURL = dataURL(compile(providerSource.slice(providerSource.indexOf('export function operationError('), providerSource.indexOf('function restoredOperation('))));
const guidanceURL = dataURL(compile(read('../src/lib/componentOperationGuidance.ts')));
const stateURL = dataURL(compile(read('../src/lib/dbManagerState.ts')).replace("from './serverWords.ts'", `from '${dataURL(compile(read('../src/lib/serverWords.ts')))}'`));
const enURL = dataURL(compile(read('../src/i18n/dbManager/en.ts')));
const trURL = dataURL(compile(read('../src/i18n/dbManager/tr.ts')));
const wordsURL = dataURL(compile(read('../src/i18n/dbManager.ts')).replace(/from ['"]\.\/dbManager\/(en|tr)['"]/g, (_, half) => `from '${half === 'en' ? enURL : trURL}'`).replace("from './routeWords.ts'", `from '${languageModule('./routeWords.ts')}'`));
const stubURL = dataURL(`import React from '${reactURL}';
export const useI18n = () => ({ t: (key, vars = {}) => key + (Object.keys(vars).length ? ' ' + JSON.stringify(vars) : ''), locale: globalThis.overlayLocale });
export const Button = (props) => React.createElement('button', props);
export const KeepWords = (props) => props.text;
export const ErrorBanner = (props) => React.createElement('error-banner', props);
export const CopyCommand = (props) => React.createElement('copy-command', props);
export const PackageRepair = CopyCommand;
export const usePackageFinishSignal = () => ({ open: false, finished: 0 });
export const AlertTriangle = () => null, Loader2 = () => null, WifiOff = () => null, X = () => null;
`);
const overlaySource = compile(read('../src/components/OperationOverlay.tsx')).replace(/from ['"]([^'"]+)['"]/g, (_, name) => {
  const url = name === 'react' ? reactURL
    : name.endsWith('/ComponentOperation') ? decoderURL
      : name.endsWith('/componentOperationGuidance') ? guidanceURL
        : name.endsWith('/dbManagerState') ? stateURL
          : name.endsWith('/i18n/dbManager') ? wordsURL
            : stubURL;
  return `from '${url}'`;
});
const Overlay = (await import(dataURL(`import React from '${reactURL}';\n${overlaySource}`))).default;
globalThis.window = { setTimeout: () => 0, clearTimeout: () => {} };

const textOf = (node) => (node === null || node === undefined || typeof node === 'boolean' ? ''
  : typeof node === 'string' || typeof node === 'number' ? String(node)
    : Array.isArray(node) ? node.map(textOf).join(' ') : textOf(node.children));
async function withOverlay(props, inspect) {
  let tree;
  await act(async () => { tree = Renderer.create(React.createElement(Overlay, props)); });
  try { await inspect(tree); } finally { await act(async () => tree.unmount()); }
}

// The panel's refusal of a turn-on (cmd/panel/dbmanager_turning.go refuseDBManagerInstall): 409, its English
// sentence as `error`, the code, and the state for the administrator.
const NO_ENGINE = {
  code: 'DBM_NO_ENGINE', kind: 'prerequisite', who: 'administrator', next: 'install_engine',
  words: { en: 'The database tool needs MariaDB or PostgreSQL on this server. Install one of them under the panel\'s Components; then turn the tool on.', tr: 'Veritabanı aracı bu sunucuda MariaDB ya da PostgreSQL ister. Birini panelin Bileşenler bölümünden kurun; sonra aracı çalıştırın.' },
};
const refusalBody = { error: NO_ENGINE.words.en, code: 'DBM_NO_ENGINE', state: NO_ENGINE };

test('decision d: the refusal keeps its state through the one error reader; an error without one gains no field', async () => {
  const refused = await readApiError(new Response(JSON.stringify(refusalBody), { status: 409 }));
  assert.deepEqual(refused.state, NO_ENGINE);
  assert.equal(refused.message, NO_ENGINE.words.en);
  const plain = await readApiError(new Response(JSON.stringify({ error: 'busy', code: 'X' }), { status: 409 }));
  assert.equal('state' in plain, false);
  const odd = await readApiError(new Response(JSON.stringify({ error: 'x', state: 'not an object' }), { status: 409 }));
  assert.equal('state' in odd, false);
});

test('decision d: the failure window shows the state’s sentence in the interface language, the English message only without a state', async () => {
  const refused = await readApiError(new Response(JSON.stringify(refusalBody), { status: 409 }));
  for (const [locale, sentence, other] of [['tr', NO_ENGINE.words.tr, NO_ENGINE.words.en], ['en', NO_ENGINE.words.en, NO_ENGINE.words.tr]]) {
    globalThis.overlayLocale = locale;
    await withOverlay({ failure: refused, dismissLabel: 'services.operation.dismiss', onDismiss: () => {} }, (tree) => {
      const shown = tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-refusal'] !== undefined);
      assert.equal(shown.length, 1, locale);
      assert.equal(shown[0].props['data-dbm-refusal'], 'DBM_NO_ENGINE');
      assert.equal(textOf(shown[0].children), sentence);
      const all = textOf(tree.toJSON());
      assert.ok(!all.includes(other), `${locale}: only the interface language`);
      assert.equal(tree.root.findAll((n) => n.type === 'error-banner').length, 0, 'the English message is not shown');
      // Its close control speaks of a message, not of an installation.
      const close = tree.root.find((n) => n.type === 'button');
      assert.equal(close.props['aria-label'], (locale === 'tr' ? trDbManager : enDbManager)['dbm.op.dismiss']);
    });
  }
  // No state, or one that is not a state: the server's message under the ordinary banner, as for every component.
  for (const failure of [{ message: 'The installation could not be started.' }, { ...refused, state: { code: 'DBM_NO_ENGINE' } }]) {
    globalThis.overlayLocale = 'tr';
    await withOverlay({ failure, dismissLabel: 'services.operation.dismiss', onDismiss: () => {} }, (tree) => {
      assert.equal(tree.root.findAll((n) => typeof n.type === 'string' && n.props['data-dbm-refusal'] !== undefined).length, 0);
      const banner = tree.root.find((n) => n.type === 'error-banner');
      assert.equal(banner.props.error.message, failure.message);
      assert.equal(tree.root.find((n) => n.type === 'button').props['aria-label'], 'services.operation.dismiss');
    });
  }
});

const base = { view: null, label: 'Database tool', submitting: false, recovering: false, refreshing: false, interrupted: false };
const op = (status = 'running', phase = 'installing', extra = {}) => ({ id: 'op-1', kind: 'service_install', service_id: 'dbmanager', status, phase, started_at: '2026-12-13T00:00:00Z', ...extra });
const NOT_FOR_THE_TOOL = /install|package|download|\bkur|paket|indir/i;

test('decision f: the window while the tool is turned on says so in its own words, through every phase, failure, reconnect and check', async () => {
  for (const locale of ['en', 'tr']) {
    globalThis.overlayLocale = locale;
    const say = (key) => (locale === 'tr' ? trDbManager : enDbManager)[key];
    const cases = [
      // The request is on its way: the operation is not known yet, the marker names the tool.
      [{ ...base, operation: null, submitting: true, serviceId: 'dbmanager' }, 'dbm.op.title', null, 'dbm.op.hint'],
      ...['queued', 'preparing', 'downloading', 'installing', 'configuring', 'starting', 'verifying', 'syncing', 'something_new']
        .map((phase) => [{ ...base, operation: op('running', phase) }, 'dbm.op.title', 'dbm.op.status', 'dbm.op.hint']),
      [{ ...base, operation: op('failed', 'installing', { error: { message: '' } }) }, 'dbm.op.failedTitle', 'dbm.op.failedChecking', 'dbm.op.failedHint'],
      [{ ...base, operation: op('failed', 'installing', { error: { message: '' } }), interrupted: true }, 'dbm.op.failedTitle', 'dbm.op.failedChecking', 'dbm.op.failedConnectionHint'],
      [{ ...base, operation: null, recovering: true, serviceId: 'dbmanager' }, 'dbm.op.title', 'dbm.op.recovering', 'dbm.op.uncertainHint'],
      [{ ...base, operation: op('succeeded', 'finalizing') }, 'dbm.op.title', null, 'dbm.op.verifyingHint'],
    ];
    for (const [props, title, status, hint] of cases) {
      await withOverlay(props, (tree) => {
        const all = textOf(tree.toJSON());
        const what = `${locale} ${props.operation?.status ?? 'request'} ${props.operation?.phase ?? ''}`;
        assert.equal(textOf(tree.root.find((n) => n.props.id === 'component-operation-title').children), say(title), what);
        if (status) assert.ok(all.includes(say(status)), `${what}: ${status}`);
        assert.ok(all.includes(say(hint)), `${what}: ${hint}`);
        // Nothing the shell's install words would say, in either language.
        assert.doesNotMatch(all.replace(/services\.operation\.(starting|refreshing|id|reconnecting)[^ ]*/g, ''), /services\.(install|operation\.(title|failedTitle|failed|backgroundHint|failedChecking|failedCheckingHint|failedConnectionHint|uncertainHint|verifyingHint|recoveringRequest|reloadHelp|phase\.))/, what);
        assert.doesNotMatch(all.replace(/services\.operation\.[a-zA-Z]+/g, '').replace(/op-1/g, ''), NOT_FOR_THE_TOOL, what);
      });
    }
    // A known failure falls back to the tool's own sentence.
    await withOverlay({ ...base, operation: op('failed', 'installing', { error: {} }) }, (tree) => {
      assert.equal(tree.root.find((n) => n.type === 'error-banner').props.error.message, say('dbm.op.failed'));
    });
    // Disconnected: reloading finds the same operation, it does not turn the tool on twice.
    await withOverlay({ ...base, operation: op('running', 'installing'), interrupted: true }, (tree) => {
      assert.ok(textOf(tree.toJSON()).includes(say('dbm.op.reloadHelp')));
    });
  }
  // Every other component keeps the install words.
  globalThis.overlayLocale = 'en';
  await withOverlay({ ...base, label: 'Nginx', operation: { ...op('running', 'installing'), service_id: 'nginx' } }, (tree) => {
    assert.equal(textOf(tree.root.find((n) => n.props.id === 'component-operation-title').children), 'services.operation.title {"name":"Nginx"}');
    assert.ok(textOf(tree.toJSON()).includes('services.operation.phase.installing'));
    assert.ok(textOf(tree.toJSON()).includes('services.operation.backgroundHint'));
  });
});

test('decision f: the operation names the tool to its window, ends with "is on", and the tool’s own page is its Components entry', () => {
  // The provider passes the service the operation is for, from the request's marker while the operation is not known yet.
  assert.match(providerSource, /<OperationOverlay\s+view=\{externalInteraction\}[\s\S]*?serviceId=\{recoveryMarkerRef\.current\?\.service_id\}/);
  // Its end: the tool's own sentence, loaded with its words (the boot path does not carry them).
  const end = providerSource.slice(providerSource.indexOf("if (next.service_id === 'dbmanager')"));
  assert.ok(end.length > 0);
  assert.match(end.slice(0, 600), /import\('\.\.\/i18n\/dbManager'\)[\s\S]*dbManagerTranslation\(locale, 'dbm\.op\.done'\)/);
  assert.equal(enDbManager['dbm.op.done'], 'CelikDBManager is on.');
  assert.equal(trDbManager['dbm.op.done'], 'CelikDBManager çalışıyor.');
  // /components/dbmanager opens the entry on Components: no page that would offer an install, a package or a log.
  const route = read('../src/components/ServiceManagementRoute.tsx');
  assert.match(route, /if \(serviceId === 'dbmanager'\) return <Navigate to="\/components\?component=dbmanager" replace \/>;/);
});

test('decisions a and f: the words of turning on and off, in both languages; Turkish never says "aç" for turning on', () => {
  const keys = ['services.carried.on', 'services.carried.off', 'services.carried.turnOn', 'services.carried.turnOff', 'services.carried.turningOff',
    'services.carried.turnOffTitle', 'services.carried.verdict', 'services.carried.ports', 'services.carried.turnedOff'];
  const holes = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
  for (const key of keys) {
    assert.ok(enComponentsScreens[key] && trComponentsScreens[key], key);
    assert.deepEqual(holes(trComponentsScreens[key]), holes(enComponentsScreens[key]), key);
    assert.doesNotMatch(enComponentsScreens[key] + ' ' + trComponentsScreens[key], NOT_FOR_THE_TOOL, key);
  }
  assert.equal(enComponentsScreens['services.carried.turnOn'], 'Turn on');
  assert.equal(trComponentsScreens['services.carried.turnOn'], 'Çalıştır');
  assert.equal(enComponentsScreens['services.carried.turnOff'], 'Turn off');
  assert.equal(trComponentsScreens['services.carried.turnOff'], 'Kapat');
  const opKeys = Object.keys(enDbManager).filter((key) => key.startsWith('dbm.op.') || key.startsWith('dbm.offer.'));
  for (const key of opKeys) {
    assert.doesNotMatch(enDbManager[key] + ' ' + trDbManager[key], NOT_FOR_THE_TOOL, key);
    // "Aç" is Open; turning on is "çalıştır", being turned on "çalıştırılıyor", on "çalışıyor".
    assert.doesNotMatch(trDbManager[key], /(^|\s)(aç|açın|açılıyor|açıldı|açık)([\s.,;]|$)/i, key);
  }
  assert.match(trDbManager['dbm.offer.waiting'], /Aç’a basabilirsiniz\.$/);
});
