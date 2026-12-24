import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

// Slice C1 (1 December 2026): the database tools' card says what the panel knows (src/components/DatabaseWebTools.tsx,
// src/i18n/dbToolsDoor/*; the panel side is cmd/panel/dbtool_listener.go dbToolsStatus and dbtool_removal.go).
//
// Veritabanı araçları kartı: panelin bildiği nedeni söyler.

const source = (path) => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8');
const words = (file) => Object.fromEntries([...source(file).matchAll(/^\s+'([a-zA-Z0-9_.]+)': '(.*)',$/gm)].map((m) => [m[1], m[2]]));

test('part 5: in the first minutes a customer and a reseller read that the panel opens the port by itself', () => {
  const card = source('components/DatabaseWebTools.tsx');
  // The status's two flags are read for every role.
  assert.match(card, /opening: body\.opening === true,/);
  assert.match(card, /not_let_in: body\.not_let_in === true,/);
  // In place of the two causes the check cannot tell apart, and only for someone who is not the administrator (whose
  // own firewall line already says it); the certificate link goes with the two causes.
  assert.match(card, /const knownCause = !isAdmin && check && check !== 'checking' && check\.kind === 'no_answer'\s*\? \(door\?\.opening \? say\('dbtd\.check\.opening'\) : door\?\.not_let_in \? say\('dbtd\.check\.notLetIn'\) : null\)/);
  assert.match(card, /check\.kind === 'no_answer' \? \(knownCause \?\? say\('dbtd\.check\.noAnswer'\)\)/);
  assert.match(card, /check\.kind === 'no_answer' && !knownCause && \(/);
  const en = words('i18n/dbToolsDoor/en.ts');
  const tr = words('i18n/dbToolsDoor/tr.ts');
  assert.match(en['dbtd.check.opening'], /a few minutes after the panel starts.*by itself.*Nobody needs to do anything; press Open again/);
  assert.match(tr['dbtd.check.opening'], /birkaç dakika sonra.*kendiliğinden.*Kimsenin bir şey yapması gerekmiyor/);
  assert.match(en['dbtd.check.notLetIn'], /does not let their port in\. The server’s administrator lets it in from Problems now\./);
  assert.match(tr['dbtd.check.notLetIn'], /Şu anki sorunlar’dan içeri alır\./);
  // Neither speaks of a certificate or a provider's firewall.
  for (const text of [en['dbtd.check.opening'], en['dbtd.check.notLetIn']]) assert.doesNotMatch(text, /certificate|provider/);
});

test('part 3: a pass refused because the tool is being removed is said beside its button', () => {
  const card = source('components/DatabaseWebTools.tsx');
  assert.match(card, /DBTOOL_REMOVING: 'dbtd\.removing',/);
  assert.match(words('i18n/dbToolsDoor/en.ts')['dbtd.removing'], /being removed from this server.*Components/);
  assert.match(words('i18n/dbToolsDoor/tr.ts')['dbtd.removing'], /kaldırılıyor.*Bileşenler/);
});

test('part 6: one tool at a time in a browser is said beside the Open buttons, and by the door', () => {
  const card = source('components/DatabaseWebTools.tsx');
  assert.match(card, /const bothInstalled = relevant\.length === 2 && relevant\.every\(\(tl\) => installed\.has\(tl\.id\)\);/);
  assert.match(card, /\{bothInstalled && <p [^>]*data-dbtools-one-at-a-time="">\{say\('dbtd\.oneAtATime'\)\}<\/p>\}/);
  assert.match(words('i18n/dbToolsDoor/en.ts')['dbtd.oneAtATime'], /^One tool at a time in a browser: opening phpMyAdmin closes an open phpPgAdmin window, and the other way round\.$/);
  assert.match(words('i18n/dbToolsDoor/tr.ts')['dbtd.oneAtATime'], /^Bir tarayıcıda aynı anda tek araç açık olur: phpMyAdmin’i açmak açık bir phpPgAdmin penceresini kapatır, tersi de öyle\.$/);
  const door = (language) => readFileSync(new URL(`../../internal/languages/texts/${language}.json`, import.meta.url), 'utf8');
  assert.match(door('en'), /because the other database tool was opened in this browser; one tool at a time is open in a browser/);
  assert.match(door('tr'), /öteki veritabanı aracı açıldığı için bu pencere kapatıldı; bir tarayıcıda aynı anda tek araç açık olur/);
});
