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
import { REMOTE_GUIDANCE_CODES, guidanceCodeKeys, guidanceVariant, refusalResult, refusalWho } from '../src/lib/remoteBackup.ts';
import { enRemoteBackupScreens as en } from '../src/i18n/screens/remoteBackup/en.ts';
import { trRemoteBackupScreens as tr } from '../src/i18n/screens/remoteBackup/tr.ts';

const CODE = 'REMOTE_DESTINATION_NOT_ALLOWED';
const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

// The sentence where it is read: the person adding it (test), a run, a
// restore, and everywhere else (the destination's last check, a refusal).
const where = (catalogue, key, variant) => catalogue[variant ? `${key}.${variant}` : key] ?? catalogue[key];
const said = (catalogue, variant) => {
  const keys = guidanceCodeKeys(CODE);
  return where(catalogue, keys.what, variant) + ' ' + where(catalogue, keys.todo, variant);
};

test('the address refusal has a code of its own with words in both languages, true where they are read', () => {
  assert.ok(REMOTE_GUIDANCE_CODES.includes(CODE));
  const enCommon = ['belongs to this server or to a private or reserved network', 'a name that points there',
    'public address of another machine', 'administrator', 'offered to accounts'];
  const trCommon = ['bu sunucuya, özel bir ağa ya da ayrılmış bir adres aralığına ait', 'oraya çıkan bir ad',
    'başka bir makinenin kamusal adresi', 'yöneticisi', 'hesaplara sunulan'];
  const cases = [
    // [variant, English must say, English must not say, Turkish must say, Turkish must not say]
    ['test', ['A destination you add', 'Nothing was saved and nothing was sent', 'save again'], ['run', 'restore'],
      ['Eklediğiniz hedef', 'Hiçbir şey kaydedilmedi, hiçbir şey gönderilmedi', 'yeniden kaydedin'], ['çalışma', 'indirilmedi']],
    ['upload', ['reseller’s or customer’s destination', 'this run sent nothing and made no remote copy', 'local backups are untouched',
      'The destination’s owner enters'], ['you add', 'Nothing was saved', 'save again'],
      ['bayinin ya da müşterinin hedefi', 'bu çalışma hiçbir şey göndermedi ve uzak kopya oluşturmadı', 'yerel yedeklerine dokunulmadı',
        'Hedefin sahibi'], ['Eklediğiniz', 'kaydedilmedi', 'yeniden kaydedin']],
    ['restore', ['reseller’s or customer’s destination', 'nothing was downloaded and the site was left as it was',
      'The destination’s owner enters'], ['you add', 'Nothing was saved', 'save again'],
      ['bayinin ya da müşterinin hedefi', 'hiçbir şey indirilmedi ve site olduğu gibi kaldı', 'Hedefin sahibi'],
      ['Eklediğiniz', 'kaydedilmedi', 'yeniden kaydedin']],
    ['', ['reseller’s or customer’s destination', 'CelikPanel does not connect to it', 'The destination’s owner enters'],
      ['you add', 'Nothing was saved', 'save again'],
      ['bayinin ya da müşterinin hedefi', 'CelikPanel ona bağlanmaz', 'Hedefin sahibi'], ['Eklediğiniz', 'kaydedilmedi', 'yeniden kaydedin']],
  ];
  for (const [variant, enSays, enNot, trSays, trNot] of cases) {
    const enText = said(en, variant);
    const trText = said(tr, variant);
    for (const words of [...enCommon, ...enSays]) assert.ok(enText.includes(words), `English (${variant || 'elsewhere'}) lacks "${words}"`);
    for (const words of enNot) assert.ok(!enText.includes(words), `English (${variant || 'elsewhere'}) says "${words}"`);
    for (const words of [...trCommon, ...trSays]) assert.ok(trText.includes(words), `Turkish (${variant || 'elsewhere'}) lacks "${words}"`);
    for (const words of trNot) assert.ok(!trText.includes(words), `Turkish (${variant || 'elsewhere'}) says "${words}"`);
    assert.doesNotMatch(trText, /\b(address|server|public|private|storage|destination|saved|sent|offered|network)\b/i,
      'English in the Turkish words');
    assert.doesNotMatch(trText, /\bveya\b/, 'one form of "or" in a Turkish sentence');
    // The refusal is the same whatever listens there: it names no port and no
    // state of a service.
    for (const text of [enText, trText]) assert.doesNotMatch(text, /\b(port|open|closed|listen|açık|kapalı)\b/i);
  }
  // The variants exist in both languages, and no other.
  for (const catalogue of [en, tr]) {
    const variants = Object.keys(catalogue).filter((key) => key.startsWith(`rbak.code.${CODE}.`)).sort();
    assert.deepEqual(variants, [
      `rbak.code.${CODE}.todo`, `rbak.code.${CODE}.todo.test`, `rbak.code.${CODE}.what`,
      `rbak.code.${CODE}.what.restore`, `rbak.code.${CODE}.what.test`, `rbak.code.${CODE}.what.upload`,
    ]);
  }
});

test('the guidance picks its sentence by where it is read', () => {
  assert.equal(guidanceVariant('test'), 'test');
  assert.equal(guidanceVariant('operation', 'upload'), 'upload');
  assert.equal(guidanceVariant('operation', 'restore'), 'restore');
  assert.equal(guidanceVariant('operation', 'something'), '');
  assert.equal(guidanceVariant('refusal'), '');
  const box = read('../src/components/RemoteBackupShared.tsx');
  assert.match(box, /const variant = guidanceVariant\(context, kind\);/);
  // Technical details only when the answer carries a detail.
  assert.match(box, /\{detail && \(\s*<details/);
});

test('this server’s addresses that cannot be read: its own code, words in both languages, the administrator acts', () => {
  const keys = guidanceCodeKeys('REMOTE_ADDRESS_UNCHECKED');
  assert.ok(keys);
  const enText = en[keys.what] + ' ' + en[keys.todo];
  for (const words of ['could not be read', 'could not be checked', 'Nothing was sent', 'Try again later', 'administrator', 'log'])
    assert.ok(enText.includes(words), `English lacks "${words}"`);
  const trText = tr[keys.what] + ' ' + tr[keys.todo];
  for (const words of ['okunamadı', 'denetlenemedi', 'Hiçbir şey gönderilmedi', 'yeniden deneyin', 'yöneticisi', 'günlüğünde'])
    assert.ok(trText.includes(words), `Turkish lacks "${words}"`);
  assert.equal(refusalWho('REMOTE_ADDRESS_UNCHECKED'), 'administrator');
});

test('the person who added the destination acts; it is a prerequisite, not a failure of the storage', () => {
  assert.equal(refusalWho(CODE), 'destination_owner');
  assert.equal(refusalResult('prerequisite'), 'prerequisite');
  const go = read('../../cmd/panel/remote_backup_handlers.go');
  assert.match(go, /"DESTINATION_REMOVED", "REMOTE_DESTINATION_NOT_ALLOWED":\s*\n\s*if serverWide/);
  const worker = read('../../cmd/panel/remote_backup_worker.go');
  assert.match(worker, /case remotebackup\.KindAddress:[\s\S]{0,200}remotePrerequisite\("REMOTE_DESTINATION_NOT_ALLOWED"/);
});
