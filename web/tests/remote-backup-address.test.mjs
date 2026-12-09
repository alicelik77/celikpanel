// An account's own remote backup destination may only be a public address of
// another machine (9 December 2026, security correction). The refusal has a
// code of its own and its words in both languages (D-024): what happened, that
// nothing was saved or sent, who acts and what to do.
//
// Bir hesabın kendi uzak yedek hedefi yalnız başka bir makinenin kamusal adresi
// olabilir; ret kendi koduyla iki dilde söylenir.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { REMOTE_GUIDANCE_CODES, guidanceCodeKeys, refusalResult, refusalWho } from '../src/lib/remoteBackup.ts';
import { enRemoteBackupScreens as en } from '../src/i18n/screens/remoteBackup/en.ts';
import { trRemoteBackupScreens as tr } from '../src/i18n/screens/remoteBackup/tr.ts';

const CODE = 'REMOTE_DESTINATION_NOT_ALLOWED';
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the address refusal has a code of its own with words in both languages', () => {
  assert.ok(REMOTE_GUIDANCE_CODES.includes(CODE));
  const keys = guidanceCodeKeys(CODE);
  const enText = en[keys.what] + ' ' + en[keys.todo];
  for (const words of [
    'on this server or on its private network', 'a name that points there', 'public address of another machine',
    'Nothing was saved and nothing was sent', 'public address', 'save again', 'administrator', 'offered to accounts',
  ]) assert.ok(enText.includes(words), `English lacks "${words}"`);
  const trText = tr[keys.what] + ' ' + tr[keys.todo];
  for (const words of [
    'bu sunucunun ya da özel ağının', 'oraya çıkan bir ad', 'başka bir makinenin kamusal adresi',
    'Hiçbir şey kaydedilmedi, hiçbir şey gönderilmedi', 'yeniden kaydedin', 'yöneticisi', 'hesaplara sunulan',
  ]) assert.ok(trText.includes(words), `Turkish lacks "${words}"`);
  assert.doesNotMatch(trText, /\b(address|server|public|private|storage|destination|saved|sent|offered|network)\b/i,
    'English in the Turkish words');
  // The refusal is the same whatever listens there: it names no port and no
  // state of a service.
  for (const text of [enText, trText]) assert.doesNotMatch(text, /\b(port|open|closed|listen|açık|kapalı)\b/i);
});

test('the person who added the destination acts; it is a prerequisite, not a failure of the storage', () => {
  assert.equal(refusalWho(CODE), 'destination_owner');
  assert.equal(refusalResult('prerequisite'), 'prerequisite');
  const go = read('../../cmd/panel/remote_backup_handlers.go');
  assert.match(go, /"DESTINATION_REMOVED", "REMOTE_DESTINATION_NOT_ALLOWED":\s*\n\s*if serverWide/);
  const worker = read('../../cmd/panel/remote_backup_worker.go');
  assert.match(worker, /case remotebackup\.KindAddress:[\s\S]{0,200}remotePrerequisite\("REMOTE_DESTINATION_NOT_ALLOWED"/);
});
