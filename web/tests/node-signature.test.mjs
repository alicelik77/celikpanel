// D-054: a Node.js download is installed only when its publisher's signature
// verifies. What the screen says: why a download was not installed, one
// sentence per reason, and the note when an older release of the same line was
// installed in place of one whose signature was refused.
// Bir Node.js indirmesinin neden kurulmadığı ve yerine kurulan eski sürümün notu.
import assert from 'node:assert/strict';
import test from 'node:test';
import { readFileSync } from 'node:fs';
import { apiErrorURL, compileSource } from './fixtures/shared-layer.mjs';
import { enNodeSignatureScreens } from '../src/i18n/screens/nodeSignature/en.ts';
import { trNodeSignatureScreens } from '../src/i18n/screens/nodeSignature/tr.ts';

const { apiErrorText } = await import(apiErrorURL);
const { installedNotes } = await import(compileSource('lib/componentOperationNotes.ts', (specifier) => {
  throw new Error(`componentOperationNotes imports ${specifier}`);
}));
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const fill = (text, vars = {}) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);
const translator = (words) => (key, vars) => (words[key] !== undefined ? fill(words[key], vars) : key);
const installed = { 'services.installed': '{name} is installed.' };

test('each reason a Node.js download was not installed has its own sentence in English and Turkish', () => {
  for (const [words, nothing, again, otherSource] of [
    [enNodeSignatureScreens, 'nothing was changed', 'try again', 'Do not install Node.js from another source'],
    [trNodeSignatureScreens, 'hiçbir şey değiştirilmedi', 'yeniden deneyin', 'başka bir kaynaktan kurmayın'],
  ]) {
    const t = translator(words);
    const unreachable = apiErrorText({ code: 'node_signature_unreachable', message: 'agent words' }, t);
    const refused = apiErrorText({ code: 'node_signature_refused', message: 'agent words' }, t);
    const unverified = apiErrorText({ code: 'node_archive_unverified', message: 'agent words' }, t);
    assert.notEqual(unreachable, refused);
    assert.notEqual(refused, unverified);
    for (const sentence of [unreachable, refused, unverified]) {
      assert.ok(sentence.includes(nothing), sentence);
      assert.notEqual(sentence, 'agent words');
    }
    // Could not be fetched: a network problem, try again.
    assert.ok(unreachable.includes(again) && unreachable.includes('nodejs.org'), unreachable);
    assert.ok(!unreachable.includes(otherSource), unreachable);
    // Refused: never another source; a panel update brings a new releaser's key.
    assert.ok(refused.includes(otherSource) && refused.includes('CelikPanel'), refused);
    assert.ok(!refused.includes(again), refused);
  }
  assert.deepEqual(Object.keys(trNodeSignatureScreens).sort(), Object.keys(enNodeSignatureScreens).sort());
});

test('an older release installed in place of a refused one says which and why', () => {
  for (const words of [enNodeSignatureScreens, trNodeSignatureScreens]) {
    const t = translator({ ...installed, ...words });
    const notes = installedNotes({ result: { success: true, version: '22.24.0', installed_version: '22.23.1', signature_refused: '22.24.0' }, name: 'Node.js 22.24.0', fallbackOnly: false, t });
    assert.equal(notes.length, 1);
    assert.equal(notes[0].kind, 'warning');
    assert.ok(notes[0].text.includes('Node.js 22.24.0') && notes[0].text.includes('Node.js 22.23.1'), notes[0].text);
    assert.ok(!notes[0].text.includes('{'), notes[0].text);
  }
  // Without the screen words the installed release is named, never the refused one.
  const plain = installedNotes({ result: { installed_version: '22.23.1', signature_refused: '22.24.0' }, name: 'Node.js 22.24.0', fallbackOnly: false, t: translator(installed) });
  assert.deepEqual(plain, [{ kind: 'success', text: 'Node.js 22.23.1 is installed.' }]);
  // An ordinary install says what it always said.
  const ordinary = installedNotes({ result: { success: true, version: '22.24.0' }, name: 'Node.js 22.24.0', fallbackOnly: false, t: translator(installed) });
  assert.deepEqual(ordinary, [{ kind: 'success', text: 'Node.js 22.24.0 is installed.' }]);
  // Malformed values are not said.
  const malformed = installedNotes({ result: { installed_version: '22.23.1; rm', signature_refused: '<b>' }, name: 'Node.js 22.24.0', fallbackOnly: false, t: translator({ ...installed, ...enNodeSignatureScreens }) });
  assert.deepEqual(malformed, [{ kind: 'success', text: 'Node.js 22.24.0 is installed.' }]);
});

test('the operation ends on the release that is installed and the setup says the reason', () => {
  const provider = read('../src/components/ComponentOperation.tsx');
  const confirms = provider.slice(provider.indexOf('function snapshotConfirmsTerminalOperation('), provider.indexOf('interface VerifiedMailProfileResult'));
  // The installed release is taken from the result only when it is a release of the requested line.
  assert.match(confirms, /const expectedVersion = typeof older === 'string' && \/\^\\d\+\\\.\\d\+\\\.\\d\+\$\/\.test\(older\) && older\.split\('\.'\)\[0\] === requested\.split\('\.'\)\[0\] \? older : requested;/);
  assert.match(provider, /const RESULT_NOTE_FIELDS = \[[^\]]*'signature_refused'\];/);
  const setup = read('../src/components/ServerSetup.tsx');
  for (const code of ['node_signature_unreachable', 'node_signature_refused', 'node_archive_unverified']) {
    assert.match(setup, new RegExp(`    ${code}: 'err\\.${code}',`));
  }
});
