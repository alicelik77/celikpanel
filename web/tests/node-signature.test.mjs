// D-054: a Node.js download is installed only when its publisher's signature
// verifies. What the screen says: why a download was not installed, one
// sentence per reason. A refused download installs nothing, so no other
// release is ever named in its place.
// Bir Node.js indirmesinin neden kurulmadığı; yerine başka sürüm kurulmaz.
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

test('a finished Node.js install names the requested release only', () => {
  // The step-down note and the reading of another release from the result are gone.
  assert.equal(Object.keys(enNodeSignatureScreens).some((key) => key.includes('steppedDown')), false);
  const result = { success: true, version: '22.24.0', installed_version: '22.23.1', signature_refused: '22.24.0' };
  const notes = installedNotes({ result, name: 'Node.js 22.24.0', fallbackOnly: false, t: translator({ ...installed, ...enNodeSignatureScreens }) });
  assert.deepEqual(notes, [{ kind: 'success', text: 'Node.js 22.24.0 is installed.' }]);
  const provider = read('../src/components/ComponentOperation.tsx');
  const confirms = provider.slice(provider.indexOf('function snapshotConfirmsTerminalOperation('), provider.indexOf('interface VerifiedMailProfileResult'));
  assert.ok(!confirms.includes('installed_version'), 'the operation must end on the requested release');
  assert.ok(!provider.includes('signature_refused'));
  const setup = read('../src/components/ServerSetup.tsx');
  for (const code of ['node_signature_unreachable', 'node_signature_refused', 'node_archive_unverified']) {
    assert.match(setup, new RegExp(`    ${code}: 'err\\.${code}',`));
  }
});

test('a downloaded file larger than Node.js publishes is said with the archive sentence', () => {
  for (const [words, larger] of [
    [enNodeSignatureScreens, 'larger than any file Node.js publishes'],
    [trNodeSignatureScreens, "Node.js'in yayımladığı her dosyadan büyük"],
  ]) {
    assert.ok(words['err.node_archive_unverified'].includes(larger), words['err.node_archive_unverified']);
    assert.ok(!words['err.node_signature_refused'].includes(larger));
  }
});
