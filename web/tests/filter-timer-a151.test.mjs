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
  assert.match(problems, /\| 'database_remote_filter_timer'\n/);
  assert.match(problems, /\n {4}'database_remote_filter_timer',\n/);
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

test('the Security card says it once, for an owner-changed, an uncorrected or an unreadable timer', () => {
  for (const words of [enDbServer, trDbServer]) {
    for (const prefix of ['dbsv.timer', 'dbsv.timer.uncorrected', 'dbsv.timer.unreadable']) {
      for (const part of ['title', 'why', 'next', 'then']) assert.ok(words[`${prefix}.${part}`], `${prefix}.${part}`);
      assert.match(words[`${prefix}.why`], /\{file\}/);
    }
    assert.match(words['dbsv.timer.next'], /DefaultDependencies=no[\s\S]*sudo systemctl daemon-reload/);
    // Fix round (review finding 4c): what is wrong, the cause in the agent's journal, the three lines, how it continues.
    assert.match(words['dbsv.timer.uncorrected.next'], /journalctl -u celikpanel-agent[\s\S]*DefaultDependencies=no[\s\S]*Conflicts=shutdown\.target[\s\S]*Before=shutdown\.target[\s\S]*sudo systemctl daemon-reload/);
    assert.match(words['dbsv.timer.unreadable.next'], /journalctl -u celikpanel-agent/);
  }
  // Fix round (review finding 5): a drop-in is read with the file, so the owner is told it counts.
  // Second fix round (review finding 2): what the file must be is said once: default dependencies
  // off, no After= line, its drop-in files included (an After= or a joined line is the line).
  for (const text of [enDbServer['dbsv.timer.next'], enProblemsNowScreens['pnow.database_remote_filter_timer.body']]) {
    assert.match(text, /DefaultDependencies=no, Conflicts=shutdown\.target and Before=shutdown\.target[^.]*, so that it turns the default dependencies off and has no After= line \(its drop-in files included\)/);
  }
  for (const text of [trDbServer['dbsv.timer.next'], trProblemsNowScreens['pnow.database_remote_filter_timer.body']]) {
    assert.match(text, /dosya, ek dosyaları \(drop-in\) dahil, varsayılan bağımlılıkları kapatmalı ve hiçbir After= satırı içermemeli/);
  }
  assert.match(enDbServer['dbsv.timer.uncorrected.then'], /tries again by itself every ten minutes[\s\S]*within a minute/);
  assert.match(trDbServer['dbsv.timer.uncorrected.then'], /her on dakikada bir kendiliğinden yeniden dener[\s\S]*bir dakika içinde/);
  const panel = read('../src/components/DatabaseRemoteServerPanel.tsx');
  assert.match(panel, /filterTimer: str\(v\.filter_timer\),/);
  assert.match(panel, /state === 'owner_changed' \? 'dbsv\.timer' : state === 'uncorrected' \|\| state === 'unreadable' \? `dbsv\.timer\.\$\{state\}` : ''/);
  assert.match(panel, /\/etc\/systemd\/system\/celikpanel-database-remote-firewall\.timer/);
});

test('the uncorrected and unreadable timer are Problems now lines of their own, in both languages', () => {
  const problems = read('../src/components/ProblemsNow.tsx');
  for (const kind of ['database_remote_filter_timer_uncorrected', 'database_remote_filter_timer_unreadable']) {
    assert.match(problems, new RegExp(`\\| '${kind}'`));
    assert.match(problems, new RegExp(`\\n {4}'${kind}',\\n`));
    for (const part of ['title', 'body', 'action']) {
      assert.ok(enProblemsNowScreens[`pnow.${kind}.${part}`], `${kind}.${part}`);
      assert.ok(trProblemsNowScreens[`pnow.${kind}.${part}`], `${kind}.${part}`);
    }
    for (const body of [enProblemsNowScreens[`pnow.${kind}.body`], trProblemsNowScreens[`pnow.${kind}.body`]]) {
      assert.match(body, /\{domain\}/);
      assert.match(body, /journalctl -u celikpanel-agent/);
    }
  }
  assert.match(enProblemsNowScreens['pnow.database_remote_filter_timer_uncorrected.body'], /could not correct its own file[\s\S]*The administrator reads why[\s\S]*DefaultDependencies=no[\s\S]*every ten minutes[\s\S]*within a minute/);
  assert.match(trProblemsNowScreens['pnow.database_remote_filter_timer_uncorrected.body'], /kendiliğinden düzeltemedi[\s\S]*Yönetici nedenini[\s\S]*DefaultDependencies=no[\s\S]*her on dakikada bir[\s\S]*bir dakika içinde/);
  assert.match(enProblemsNowScreens['pnow.database_remote_filter_timer_unreadable.body'], /could not read[\s\S]*not known[\s\S]*every minute/);
  assert.match(trProblemsNowScreens['pnow.database_remote_filter_timer_unreadable.body'], /okuyamadı[\s\S]*bilinmiyor[\s\S]*her dakika/);
  // Second fix round (review finding 4a): what cannot be read may be one of the timer's drop-in files.
  for (const text of [enProblemsNowScreens['pnow.database_remote_filter_timer_unreadable.body'], enDbServer['dbsv.timer.unreadable.why']]) {
    assert.match(text, /timer file or one of its drop-in files \(\{(domain|file)\}\)/);
  }
  for (const text of [trProblemsNowScreens['pnow.database_remote_filter_timer_unreadable.body'], trDbServer['dbsv.timer.unreadable.why']]) {
    assert.match(text, /zamanlayıcı dosyasını ya da onun ek dosyalarından \(drop-in\) birini \(\{(domain|file)\}\)/);
  }
  assert.match(enDbServer['dbsv.timer.unreadable.next'], /which file and why[\s\S]*make that file readable again/);
  assert.match(trDbServer['dbsv.timer.unreadable.next'], /hangi dosya olduğunu ve nedenini[\s\S]*o dosyayı yeniden okunabilir/);
});
