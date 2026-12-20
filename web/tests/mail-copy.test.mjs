// Copying mail from another server (20 Dec 2026): every reason the server can
// give has its own words in both languages, the word is always "copy", and no
// password reaches browser storage.
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const contracts = read('../../internal/transport/mail_copy_contracts.go');
const en = read('../src/i18n/mailCopy/en.ts');
const tr = read('../src/i18n/mailCopy/tr.ts');
const screen = read('../src/components/MailCopy.tsx');

const keysOf = (text) => new Set([...text.matchAll(/'(mcopy\.[A-Za-z0-9_.]+)':/g)].map((m) => m[1]));

test('every reason code of the copy has words in English and Turkish', () => {
  const codes = [...contracts.matchAll(/MailCopyCode\w+\s*=\s*"([A-Z_]+)"/g)].map((m) => m[1]);
  assert.ok(codes.length >= 20, 'the reason codes were not found');
  for (const code of [...codes, 'AGENT_UNREACHABLE']) {
    assert.ok(keysOf(en).has(`mcopy.code.${code}`), `English has no words for ${code}`);
    assert.ok(keysOf(tr).has(`mcopy.code.${code}`), `Turkish has no words for ${code}`);
  }
  assert.deepEqual([...keysOf(tr)].sort(), [...keysOf(en)].sort());
});

test('the texts say copy, never move or bring', () => {
  const values = (text) => [...text.matchAll(/'mcopy\.[^']+':\s*'((?:[^'\\]|\\.)*)'/g)].map((m) => m[1]);
  for (const value of values(en)) {
    assert.doesNotMatch(value, /\b(move|moving|moved|migrat\w*|transfer\w*|bring\w*|import\w*)\b/i, value);
  }
  for (const value of values(tr)) {
    assert.doesNotMatch(value, /(taşı|aktar|getir)/i, value);
  }
  assert.match(en, /'mcopy\.open': 'Copy mail from another server…'/);
  assert.match(tr, /'mcopy\.open': 'Postayı başka sunucudan kopyala…'/);
  assert.match(en, /'mcopy\.again': 'Copy again'/);
  assert.match(tr, /'mcopy\.again': 'Yeniden kopyala'/);
});

test('the window keeps no password in browser storage and asks no browser dialog', () => {
  assert.doesNotMatch(screen, /localStorage|sessionStorage|indexedDB|document\.cookie/);
  assert.doesNotMatch(screen, /window\.(confirm|alert|prompt)\(|\bconfirm\(|\balert\(/);
});

// Correction round 1 (20 Dec 2026): the panel's own refusals have words too,
// no tool or server text reaches the screen, and the window promises only
// what was measured.
const panel = read('../../cmd/panel/mail_copy.go');
const deleteWords = read('../src/i18n/screens/domainDelete/en.ts') + read('../src/i18n/screens/domainDelete/tr.ts');

test('the panel\'s refusals in the window have words in both languages', () => {
  const codes = new Set([...panel.matchAll(/"(MAIL_COPY_[A-Z_]+)"/g)].map((m) => m[1]));
  codes.delete('MAIL_COPY_ACTIVE');
  assert.ok(codes.size >= 6, 'the panel\'s codes were not found');
  for (const code of codes) {
    assert.ok(keysOf(en).has(`mcopy.code.${code}`), `English has no words for ${code}`);
    assert.ok(keysOf(tr).has(`mcopy.code.${code}`), `Turkish has no words for ${code}`);
  }
  assert.equal((deleteWords.match(/'err\.MAIL_COPY_ACTIVE':/g) ?? []).length, 2, 'the delete refusal needs words in both languages');
});

test('no detail, tool line or raw server message is shown', () => {
  assert.doesNotMatch(en + tr, /\{detail\}/);
  assert.doesNotMatch(screen, /\.detail\b/);
  assert.doesNotMatch(screen, /readApiError\(res\)\)\.message|reason: problem\.message|problem: problem\.message/);
  assert.doesNotMatch(panel, /^\s*Detail\s+string\s+`json:"detail"`/m);
});

test('the window says what is measured: counts, the twice warning, copied before', () => {
  assert.doesNotMatch(en, /already here|adds nothing/i);
  assert.doesNotMatch(tr, /zaten burada|bir şey eklemez/i);
  assert.match(en, /'mcopy\.promise\.again': '[^']*Mail this tool copied before is not copied again\./);
  assert.match(tr, /'mcopy\.promise\.again': '[^']*Bu aracın daha önce kopyaladığı posta yeniden kopyalanmaz\./);
  assert.match(en, /'mcopy\.state\.done': '[^']*all \{n\} messages the old mailbox held when the copy started are here, except any deleted here after an earlier copy\. Copy again later/);
  assert.match(screen, /n: run\.messages_total/);
  assert.match(screen, /mcopy\.result\.twice/);
  assert.match(tr, /'mcopy\.kind\.stopped': 'Durduruldu'/);
  assert.match(tr, /'mcopy\.state\.copying': 'Kopyalanıyor: klasör \{folder\}\/\{folders\}, şimdiye kadar \{messages\}\/\{total\} ileti\.'/);
  assert.doesNotMatch(tr, /bağlantı noktası/);
});

test('Stop stops every active run of the domain; the old password is not offered for saving', () => {
  assert.match(screen, /mail\/copy\/stop`, \{\s*method: 'POST', headers: \{ 'Content-Type': 'application\/json' \}, body: '\{\}'/);
  assert.match(screen, /mcopy\.stopNothing/);
  assert.match(screen, /PasswordInput value=\{line\.password\} autoComplete="off"[^>]*data-1p-ignore[^>]*data-lpignore="true"/);
});

// Round 2 (20 Dec 2026, the owner's decision): a first copy deletes nothing
// here; copying again also deletes here what the old server deleted since the
// last copy, and the window asks the panel's own question first.
test('the window says what copying again deletes and asks first', () => {
  assert.doesNotMatch(en, /'Nothing is deleted here\./);
  assert.doesNotMatch(tr, /'Burada hiçbir şey silinmez\./);
  assert.match(en, /'mcopy\.promise\.here': 'A mailbox\\'s first copy deletes nothing here\./);
  assert.match(tr, /'mcopy\.promise\.here': 'İlk kopyada burada hiçbir şey silinmez\./);
  assert.match(en, /'mcopy\.promise\.update': '[^']*messages deleted at the old server since the last copy are deleted here too\./);
  assert.match(tr, /'mcopy\.promise\.update': 'Yeniden kopyalama, kutuyu eski sunucudaki haline göre günceller: son kopyadan beri eski sunucuda silinen iletiler burada da silinir\. Buraya doğrudan gelen iletilere ve burada yaptıklarınıza/);
  assert.match(en, /'mcopy\.confirm\.yes': 'I understand, copy again'/);
  assert.match(tr, /'mcopy\.confirm\.yes': 'Anladım, yeniden kopyala'/);
  assert.match(en, /'mcopy\.confirm\.warn': 'Until the last copy is done, do not empty the old mailbox/);
  // The panel's own question, naming only the mailboxes copied before; the
  // field is set only from that answer.
  assert.match(screen, /import \{ confirmAction \} from '\.\.\/lib\/confirmAction'/);
  assert.match(screen, /const again = ready\.filter\(\(line\) => !isNew\(line\) && line\.result\?\.copied_before\)/);
  assert.match(screen, /confirmLabel: t\('mcopy\.confirm\.yes'\), cancelLabel: t\('mcopy\.confirm\.no'\)/);
  assert.match(screen, /again\.includes\(line\) \? \{ copy_again: true \} : \{\}/);
  assert.equal((screen.match(/copy_again: true/g) ?? []).length, 1);
  assert.match(screen, /r\.copied_before && [^\n]*mcopy\.result\.again/);
  assert.match(screen, /mcopy\.promise\.update/);
  // Nothing tells the person to delete anything at the old server.
  assert.doesNotMatch(en, /delete (it|them|the messages) at the old server/i);
});
