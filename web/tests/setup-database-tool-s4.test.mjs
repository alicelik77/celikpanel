import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { enScreens, trScreens } from './locale-catalogue.mjs';

// Slice S4 (13 December 2026, design J.2): on a new server whose setup installs a database engine, the setup turns the
// database tool on as its last step before the check. The review names the step and its port; the ready screen says in
// one line that the tool is on, listens on port 1925 and can be turned off in Components, or, when it could not be
// turned on, that it is off, why, and the way to turn it on. Test values only.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const dataURL = (text) => `data:text/javascript;base64,${Buffer.from(text).toString('base64')}`;
const compile = (path) => ts.transpileModule(read(path), { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;
const setupURL = dataURL(compile('../src/lib/serverSetup.ts'));
const serverWordsURL = dataURL(compile('../src/lib/serverWords.ts'));
const operations = await import(dataURL(compile('../src/lib/serverSetupOperation.ts').replace("from './serverSetup'", `from '${setupURL}'`).replace("from './serverWords'", `from '${serverWordsURL}'`)));
const wizard = read('../src/components/ServerSetup.tsx');

const id = 'a'.repeat(32);
const run = (outcome, status = 'succeeded') => ({ id, request_id: id, plan_id: 'b'.repeat(32), status: 'succeeded', phase: 'complete', steps: [
  { id: '04-service', kind: 'service', target: 'mariadb', status: 'succeeded' },
  { id: '09-database_tool', kind: 'database_tool', target: 'dbmanager', status, ...(outcome === undefined ? {} : { database_tool: outcome }) },
  { id: '10-verify', kind: 'verify', target: 'web', status: 'succeeded' },
] });

test('the turn-on step is a known step, and its outcome is read fail-closed', () => {
  const on = operations.decodeSetupExecution(run({ state: 'on', listening: true }));
  assert.ok(on, 'a run with the step is read');
  assert.deepEqual(operations.setupDatabaseToolOutcome(on), { state: 'on', listening: true });
  const words = { en: 'This panel was built without the database tool’s program, so the tool cannot be turned on.', tr: 'Bu panel veritabanı aracının programı olmadan derlenmiş.' };
  assert.deepEqual(operations.setupDatabaseToolOutcome(operations.decodeSetupExecution(run({ state: 'off', code: 'DBM_NOT_CARRIED', words }))), { state: 'off', listening: false, code: 'DBM_NOT_CARRIED', words });
  // Unknown states, a step that has not ended, and no outcome draw nothing; malformed words are dropped.
  assert.equal(operations.setupDatabaseToolOutcome(operations.decodeSetupExecution(run({ state: 'maybe' }))), null);
  assert.equal(operations.setupDatabaseToolOutcome(operations.decodeSetupExecution(run({ state: 'on', listening: true }, 'running'))), null);
  assert.equal(operations.setupDatabaseToolOutcome(operations.decodeSetupExecution(run(undefined))), null);
  assert.deepEqual(operations.setupDatabaseToolOutcome(operations.decodeSetupExecution(run({ state: 'off', words: { en: 'x' } }))), { state: 'off', listening: false });
  assert.equal(operations.setupDatabaseToolOutcome(null), null);
});

test('the review names the step, its port and the way to turn it off, in both languages', () => {
  assert.match(enScreens['setup.kind.database_tool'], /Turn on CelikDBManager[^]*port 1925[^]*turn it off in Components/);
  assert.match(trScreens['setup.kind.database_tool'], /CelikDBManager’ı çalıştır[^]*1925 portunu[^]*Bileşenler’den kapatabilirsiniz/);
});

test('the ready screen says the tool is on in one line, or off with its reason and the way to turn it on', () => {
  assert.equal(enScreens['setup.v7.dbtool.on'], 'CelikDBManager was turned on to manage your databases in a browser. It listens on port 1925; you can turn it off in Components.');
  assert.equal(trScreens['setup.v7.dbtool.on'], 'Veritabanlarınızı tarayıcıdan yönetmek için CelikDBManager çalıştırıldı. Araç 1925 portunu dinler; Bileşenler’den kapatabilirsiniz.');
  for (const key of ['setup.v7.dbtool.onNotReady', 'setup.v7.dbtool.off', 'setup.v7.dbtool.turnOn', 'setup.v7.action.components']) {
    assert.ok(enScreens[key] && trScreens[key], key);
  }
  assert.ok(enScreens['setup.v7.dbtool.off'].includes('{reason}') && trScreens['setup.v7.dbtool.off'].includes('{reason}'));
  assert.match(wizard, /const readyTool = completed \? setupDatabaseToolOutcome\(execution\) : null;/);
  // Off: a task with the panel's sentence in the interface language and the way to Components.
  assert.match(wizard, /readyTool\?\.state === 'off'\) readyTasks\.push\(\{ id: 'database-tool', text: t\('setup\.v7\.dbtool\.off', \{ reason: readyTool\.words \? wordsIn\(readyTool\.words, locale\) : t\('setup\.v7\.dbtool\.turnOn'\) \}\), to: '\/components\?component=dbmanager', label: 'setup\.v7\.action\.components' \}\)/);
  // On: one line; a door that did not listen yet sends to Components instead of claiming the port.
  assert.match(wizard, /readyTool\?\.state === 'on' && <p [^>]*data-setup-database-tool=\{readyTool\.listening \? 'on' : 'on-not-ready'\}>[^\n]*t\(readyTool\.listening \? 'setup\.v7\.dbtool\.on' : 'setup\.v7\.dbtool\.onNotReady'\)/);
  // No button on the ready screen turns it on or off: Components holds the existing actions.
  assert.doesNotMatch(wizard, /database-tool[^\n]*<Button/);
});

// Fix round of 14 December 2026 (B-S1): a step that ended with an error, when nothing shows what the turn-on came to,
// is "not known" — read, and said to the administrator in the interface language as not known, never as off.
test('a turn-on whose result is not known is said as not known, with the way to Components', () => {
  // The panel sends no words for it (the small last round of 14 December 2026): the ready screen's own sentence is
  // the only one, in each language.
  assert.deepEqual(operations.setupDatabaseToolOutcome(operations.decodeSetupExecution(run({ state: 'unknown', code: 'server_setup_database_tool_unknown' }))),
    { state: 'unknown', listening: false, code: 'server_setup_database_tool_unknown' });
  assert.equal(enScreens['setup.v7.dbtool.unknown'], 'The database engine is installed. Whether CelikDBManager was turned on is not known; Components shows its state and turns it on.');
  assert.equal(trScreens['setup.v7.dbtool.unknown'], 'Veritabanı motoru kuruldu. CelikDBManager’ın çalıştırılıp çalıştırılmadığı bilinmiyor; Bileşenler aracın durumunu gösterir ve onu çalıştırır.');
  for (const said of [enScreens['setup.v7.dbtool.unknown'], trScreens['setup.v7.dbtool.unknown']]) {
    assert.doesNotMatch(said, /is off|did not finish|kapalı|tamamlanmadı/);
  }
  assert.match(wizard, /readyTool\?\.state === 'unknown'\) readyTasks\.push\(\{ id: 'database-tool', text: t\('setup\.v7\.dbtool\.unknown'\), to: '\/components\?component=dbmanager', label: 'setup\.v7\.action\.components' \}\)/);
  // The off task is drawn only for "off".
  assert.match(wizard, /readyTool\?\.state === 'off'\) readyTasks\.push/);
});
