// alpha.151 (boot ordering): the remote database filter's timer the server's
// owner changed is one line in Problems now and on the Security card of
// connections from outside, in both languages, with what is wrong, who acts,
// the concrete step and how the panel continues.
// Sahibin değiştirdiği süzgeç zamanlayıcısı: İki dilde tek satır.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
// The line's words live in the security part (problemsNow has no room left).
import { enSecurityScreens as enProblemsNowScreens } from '../src/i18n/screens/security/en.ts';
import { trSecurityScreens as trProblemsNowScreens } from '../src/i18n/screens/security/tr.ts';
import { enDbServer } from '../src/i18n/dbServer/en.ts';
import { trDbServer } from '../src/i18n/dbServer/tr.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the Problems now line is a known kind with words in both languages', () => {
  const problems = read('../src/components/ProblemsNow.tsx');
  // In the kind type and in the list of kinds this screen words (the plain title and body keys).
  assert.match(problems, /\| 'database_remote_filter_timer';/);
  assert.match(problems, /\n {4}'database_remote_filter_timer',\n\];/);
  for (const key of ['pnow.database_remote_filter_timer.title', 'pnow.database_remote_filter_timer.body', 'pnow.database_remote_filter_timer.action']) {
    assert.ok(enProblemsNowScreens[key], key);
    assert.ok(trProblemsNowScreens[key], key);
  }
  const en = enProblemsNowScreens['pnow.database_remote_filter_timer.body'];
  const tr = trProblemsNowScreens['pnow.database_remote_filter_timer.body'];
  for (const text of [en, tr]) {
    // The file, the three lines, the reload; nothing the panel does by itself.
    assert.match(text, /\{domain\}/);
    assert.match(text, /DefaultDependencies=no[\s\S]*Conflicts=shutdown\.target[\s\S]*Before=shutdown\.target[\s\S]*sudo systemctl daemon-reload/);
  }
  assert.match(en, /half-started|“starting”[\s\S]*The administrator adds[\s\S]*leaves the file as it is[\s\S]*goes away by itself/);
  assert.match(tr, /“açılıyor”[\s\S]*Yönetici[\s\S]*dosyaya dokunmaz[\s\S]*kendiliğinden kalkar/);
  assert.equal(enProblemsNowScreens['pnow.database_remote_filter_timer.title'], 'This server can stay half-started after a restart');
  assert.equal(trProblemsNowScreens['pnow.database_remote_filter_timer.title'], 'Bu sunucu yeniden başlatıldıktan sonra yarı açılmış kalabilir');
  // The words stay out of the boot catalogue.
  assert.doesNotMatch(read('../src/i18n/en.ts'), /database_remote_filter_timer|dbsv\.timer/);
});

test('the Security card says it once, only for an owner-changed timer', () => {
  for (const words of [enDbServer, trDbServer]) {
    for (const key of ['dbsv.timer.title', 'dbsv.timer.why', 'dbsv.timer.next', 'dbsv.timer.then']) assert.ok(words[key], key);
    assert.match(words['dbsv.timer.why'], /\{file\}/);
    assert.match(words['dbsv.timer.next'], /DefaultDependencies=no[\s\S]*sudo systemctl daemon-reload/);
  }
  const panel = read('../src/components/DatabaseRemoteServerPanel.tsx');
  assert.match(panel, /filterTimer: str\(v\.filter_timer\),/);
  assert.match(panel, /known\.filterTimer === 'owner_changed' && \(/);
  assert.match(panel, /\/etc\/systemd\/system\/celikpanel-database-remote-firewall\.timer/);
});
