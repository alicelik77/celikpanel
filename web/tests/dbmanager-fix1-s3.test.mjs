import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { readApiError } from '../src/lib/apiError.ts';
import { enComponentsScreens } from '../src/i18n/screens/components/en.ts';
import { trComponentsScreens } from '../src/i18n/screens/components/tr.ts';
import { enDbManager } from '../src/i18n/dbManager/en.ts';
import { trDbManager } from '../src/i18n/dbManager/tr.ts';

// Database tool join, slice S3, fix round 1 (13 December 2026), the web side's parts. Test values only.
//
// Veritabanı aracı, S3 düzeltme turu 1: web tarafı.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const serviceList = read('../src/components/ServiceList.tsx');
const dataURL = (source) => `data:text/javascript;base64,${Buffer.from(source).toString('base64')}`;
const compile = (source) => ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;

test('decision 2: a tool that is only partly turned on offers Turn on and Turn off on its Components entry', () => {
  // The not-installed branch of the carried entry: Turn on when the panel says can_turn_on, Turn off (the same
  // removal flow as the installed entry's) when it says can_turn_off; nothing when it says neither.
  const branch = serviceList.slice(serviceList.indexOf(") : s.installed_evidence === 'carried' ? ("), serviceList.indexOf(") : s.category === 'email' && mailSetupParts.has(s.id) ? ("));
  assert.ok(branch.length > 0);
  assert.match(branch, /s\.dbmanager\?\.can_turn_on === true \|\| s\.dbmanager\?\.can_turn_off === true \? \(/);
  assert.match(branch, /s\.dbmanager\?\.can_turn_on === true && \([\s\S]*?startInstall\([\s\S]*?services\.carried\.turnOn/);
  assert.match(branch, /s\.dbmanager\?\.can_turn_off === true && \([\s\S]*?onClick=\{\(\) => openRemovalFlow\(s\)\}[\s\S]*?services\.carried\.turnOff/);
  assert.match(branch, /\) : null\s*$/);
});

test('decision 9: a refused turn-off shows its state in the interface language, and the end message names the kept files', async () => {
  // The decoder is the real one (compiled from ServiceList.tsx); the answer is read by the real readApiError.
  const start = serviceList.indexOf('function carriedRefusal(');
  assert.ok(start > 0);
  const source = serviceList.slice(start, serviceList.indexOf('\n}\n', start) + 3);
  const { carriedRefusal } = await import(dataURL(compile('export ' + source)));
  const state = { code: 'DBM_LEASE_UNKNOWN', kind: 'unknown', who: 'anyone', next: 'try_again', words: { en: 'Try again in a moment.', tr: 'Birazdan yeniden deneyin.' } };
  const refused = await readApiError(new Response(JSON.stringify({ error: state.words.en, code: state.code, state }), { status: 409 }));
  assert.deepEqual(carriedRefusal(refused, 'tr'), { code: 'DBM_LEASE_UNKNOWN', text: 'Birazdan yeniden deneyin.' });
  assert.deepEqual(carriedRefusal(refused, 'en'), { code: 'DBM_LEASE_UNKNOWN', text: 'Try again in a moment.' });
  // No state, a state without words in this language, or a malformed one: the shared banner (never a broken sentence).
  assert.equal(carriedRefusal(null, 'en'), null);
  assert.equal(carriedRefusal(await readApiError(new Response(JSON.stringify({ error: 'x', code: 'X' }), { status: 409 })), 'en'), null);
  assert.equal(carriedRefusal({ ...refused, state: { code: 'DBM_X', words: { en: 'only English' } } }, 'tr'), null);
  assert.equal(carriedRefusal({ ...refused, state: { code: 7, words: state.words } }, 'en'), null);

  // The turn-off window shows it in place of the shared removal words, for the carried entry only.
  const dialogStart = serviceList.indexOf('icon={carried ? Power : Trash2}');
  const dialog = serviceList.slice(dialogStart, serviceList.indexOf('</Dialog>', dialogStart));
  assert.match(dialog, /\{carried && carriedRefusal\(error, locale\) \? \([\s\S]*?data-dbm-refusal=\{carriedRefusal\(error, locale\)\?\.code\}[\s\S]*?\{carriedRefusal\(error, locale\)\?\.text\}[\s\S]*?\) : <RepairableError error=\{error\} \/>\}/);

  // The end message: the carried entry names the kept files with its own words, before the package removal's words.
  const toast = serviceList.slice(serviceList.indexOf("? t('services.webmailCleanupCompleted')"), serviceList.indexOf(": t('services.uninstalled', {"));
  assert.match(toast, /service\.installed_evidence === 'carried'\s*\? \(ownerKept\.length > 0\s*\? t\('services\.carried\.turnedOffKept', \{ name: componentName\(service, t\), files: ownerKept\.join\(', '\) \}\)\s*: t\('services\.carried\.turnedOff'/);
  assert.ok(toast.indexOf('services.carried.turnedOffKept') < toast.indexOf('services.uninstalledOwnerKept'));
  for (const words of [enComponentsScreens['services.carried.turnedOffKept'], trComponentsScreens['services.carried.turnedOffKept']]) {
    assert.match(words, /\{name\}/);
    assert.match(words, /\{files\}/);
  }
  assert.doesNotMatch(trComponentsScreens['services.carried.turnedOffKept'], /kaldırıldı/);
});

test('decision 10: the carried entry is never drawn as the shared not-offered label; the server page says where Open is', () => {
  // MINOR 1: a build without the program or the screens marks the entry not offered; its own lines (the state
  // the panel sends) say why, not the shared label and its package hint.
  const notInstalled = serviceList.slice(serviceList.indexOf('{notChecked(s) ? null : s.conflict_with ? ('), serviceList.indexOf(") : s.installed_evidence === 'carried' ? ("));
  assert.ok(notInstalled.length > 0);
  assert.match(notInstalled, /\) : s\.not_offered && s\.installed_evidence !== 'carried' \? \(/);
  assert.doesNotMatch(notInstalled, /\) : s\.not_offered \? \(/);
  assert.match(serviceList, /\{s\.dbmanager && <Suspense fallback=\{null\}><DBManagerEntryLines entry=\{s\.dbmanager\} \/><\/Suspense>\}/);

  // MINOR 4: the server's Databases page says where Open is (since 20 December 2026 its list's own Open opens the
  // tool too, so the line names both places).
  const status = read('../src/components/dbmanager/DBManagerStatus.tsx');
  assert.match(status, /say\(offerOnly \? 'dbm\.offer\.readyElsewhere' : 'dbm\.offer\.ready'\)/);
  for (const words of [enDbManager['dbm.offer.readyElsewhere'], trDbManager['dbm.offer.readyElsewhere']]) {
    assert.ok(words && words.length > 0);
  }
  assert.doesNotMatch(enDbManager['dbm.offer.readyElsewhere'], /press Open now/);
  assert.doesNotMatch(trDbManager['dbm.offer.readyElsewhere'], /Artık Aç/);
  assert.match(trDbManager['dbm.offer.readyElsewhere'], /Veritabanları/);

  // The window's hint says "continues", not "goes on on".
  assert.match(enDbManager['dbm.op.hint'], /^Turning on continues on the server/);
  assert.doesNotMatch(enDbManager['dbm.op.hint'], /goes on on/);
});
