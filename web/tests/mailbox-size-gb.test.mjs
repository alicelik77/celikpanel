// A mailbox's size in GB, with "no limit" (20 Dec 2026, the owner: "bunu GB
// olarak göster. MB diye posta kutusu olur mu?", "sınırsız seçeneği de olsun").
// The server keeps MB; the screens type and show GB.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import {
  MAILBOX_NO_LIMIT, MAILBOX_DEFAULT_MB, draftToMb, gbToMb, mailboxSizeText, sizeDraft,
} from '../src/lib/mailboxSize.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const mailEn = read('../src/i18n/screens/mailDatabases/en.ts') + read('../src/i18n/screens/mailboxSize/en.ts');
const mailTr = read('../src/i18n/screens/mailDatabases/tr.ts') + read('../src/i18n/screens/mailboxSize/tr.ts');
const copyEn = read('../src/i18n/mailCopy/en.ts');
const copyTr = read('../src/i18n/mailCopy/tr.ts');
const manager = read('../src/components/DomainMailManager.tsx');
const copyScreen = read('../src/components/MailCopy.tsx');
const field = read('../src/components/MailboxSizeField.tsx');
const planLimits = read('../src/components/MailPlanLimits.tsx');

test('GB typed is kept as MB: 0.5, 1, 10, 100, a comma, and what is not a size', () => {
  assert.equal(gbToMb('0.5'), 512);
  assert.equal(gbToMb('0,5'), 512);
  assert.equal(gbToMb('1'), 1024);
  assert.equal(gbToMb(' 10 '), 10240);
  assert.equal(gbToMb('100'), 102400);
  assert.equal(gbToMb('1024'), 1048576);
  for (const bad of ['', 'abc', '-1', '0', '1025', '1e3', '1.2.3']) {
    assert.equal(gbToMb(bad), null, `"${bad}" was taken as a size`);
  }
  assert.equal(draftToMb({ text: '0.5', noLimit: false }), 512);
  assert.equal(draftToMb({ text: 'anything', noLimit: true }), MAILBOX_NO_LIMIT);
  assert.equal(draftToMb({ text: '', noLimit: false }), null);
  assert.deepEqual(sizeDraft(MAILBOX_NO_LIMIT), { text: '1', noLimit: true });
  assert.deepEqual(sizeDraft(512), { text: '0.5', noLimit: false });
  assert.equal(MAILBOX_DEFAULT_MB, 1024);
});

test('sizes are shown in GB with at most one decimal, MB below 1 GB, never 102400 MB', () => {
  assert.equal(mailboxSizeText(512, 'en'), '512 MB');
  assert.equal(mailboxSizeText(1024, 'en'), '1 GB');
  assert.equal(mailboxSizeText(1536, 'en'), '1.5 GB');
  assert.equal(mailboxSizeText(1536, 'tr'), '1,5 GB');
  assert.equal(mailboxSizeText(102400, 'en'), '100 GB');
  assert.equal(mailboxSizeText(31 * 1024 + 100, 'en'), '31.1 GB');
  assert.equal(mailboxSizeText(0.2, 'en'), '<1 MB');
  assert.doesNotMatch(mailboxSizeText(102400, 'tr'), /MB/);
});

test('"no limit" has its words and its warning in both languages', () => {
  assert.match(mailEn, /'mail\.size\.noLimit': 'No limit'/);
  assert.match(mailTr, /'mail\.size\.noLimit': 'Sınır yok'/);
  assert.match(mailEn, /'mail\.size\.noLimitWarn': '[^']*disk is full[^']*every domain/);
  assert.match(mailTr, /'mail\.size\.noLimitWarn': '[^']*diski dolana kadar[^']*bütün alan adlarının postasını durdurur/);
  assert.match(mailEn, /'mail\.quota': 'Largest size'/);
  assert.match(mailTr, /'mail\.quota': 'En büyük boyut'/);
  for (const key of ['mail.size.invalid', 'mail.size.usedNoLimit', 'err.MAILBOX_SIZE_ABOVE_PLAN', 'err.MAILBOX_SIZE_ABOVE_PLAN.no_limit', 'mail.row.copyMail']) {
    assert.ok(mailEn.includes(`'${key}':`), `English lacks ${key}`);
    assert.ok(mailTr.includes(`'${key}':`), `Turkish lacks ${key}`);
  }
  // The field: GB beside it, "no limit" beside it, the warning only when chosen.
  assert.match(field, />GB</);
  assert.match(field, /value\.noLimit && [^\n]*mail\.size\.noLimitWarn/);
  assert.match(field, /inputMode="decimal"/);
});

test('a new mailbox never inherits the size of the one created before', () => {
  // Seen in the beta.5 check: "No limit" stayed ticked for the next mailbox.
  assert.match(manager, /useEffect\(\(\) => \{\s*if \(!showForm\) setQuota\(sizeDraft\(MAILBOX_DEFAULT_MB\)\);\s*\}, \[showForm\]\);/);
});

test('every place that types a size uses the GB field; the plan limit is GB too', () => {
  assert.match(manager, /<MailboxSizeField value=\{quota\}/);
  assert.match(manager, /<MailboxSizeField value=\{quotaDraft\}/);
  assert.match(copyScreen, /<MailboxSizeField value=\{line\.size\}/);
  assert.doesNotMatch(manager, /type="number"[^>]*quota/i);
  assert.match(planLimits, /inputMode=\{field === 'mailbox_size_mb' \? 'decimal'/);
  assert.match(read('../src/i18n/mailOutgoing/en.ts'), /\(GB\)/);
  assert.match(read('../src/i18n/mailOutgoing/tr.ts'), /\(GB\)/);
});

test('each mailbox row offers "Copy its mail…", opening the one copy window for that mailbox', () => {
  assert.match(mailEn, /'mail\.row\.copyMail': 'Copy its mail…'/);
  assert.match(mailTr, /'mail\.row\.copyMail': 'Postasını kopyala…'/);
  assert.match(manager, /\{ id: 'copy-mail', label: t\('mail\.row\.copyMail'\)/);
  assert.match(manager, /copyFor=\{copyFor\}/);
  assert.match(copyScreen, /setOpen\(\{ host: '', only: copyFor\.accountId \}\)/);
  // No second window: MailCopy.tsx is still the only copy dialog.
  assert.equal((copyScreen.match(/role="dialog"|<Dialog|<Modal/g) || []).length <= 1, true);
});

test('the copy window says where it starts, what it read, and which room is too small', () => {
  assert.match(copyTr, /'mcopy\.openHint': 'Posta kutularını önce oluşturmanız gerekmez: burada olmayanları kopyalama aracı oluşturur\.'/);
  assert.match(copyEn, /'mcopy\.openHint': '[^']+'/);
  assert.match(copyTr, /'mcopy\.state\.copyingRead': '[^']*\{messages\}\/\{total\} ileti, eski sunucudan \{read\} okundu\.'/);
  assert.match(copyTr, /'mcopy\.state\.headers': '[^']*başlıkları okunuyor[^']*Bir şey yapmanız gerekmiyor\.'/);
  assert.match(copyTr, /'mcopy\.result\.diskSmall': '[^']*\{need\}[^']*\{room\}[^']*'/);
  assert.match(copyTr, /'mcopy\.diskSum': '[^']*\{need\}[^']*\{room\}[^']*'/);
  assert.doesNotMatch(copyEn, /'mcopy\.code\.DISK_NEARLY_FULL': '[^']*without a size limit/);
  assert.doesNotMatch(copyTr, /'mcopy\.code\.DISK_NEARLY_FULL': '[^']*sınırı olmayan/);
  for (const key of ['mcopy.openHint', 'mcopy.state.copyingRead', 'mcopy.state.headers', 'mcopy.result.diskSmall', 'mcopy.diskSum', 'mcopy.result.fitsNewNoLimit']) {
    assert.ok(copyScreen.includes(`'${key}'`), `the copy window does not use ${key}`);
  }
  assert.match(copyScreen, /room_reason === 'disk'/);
  assert.match(copyScreen, /bytes_read/);
});
