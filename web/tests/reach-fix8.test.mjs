import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enReachScreens } from '../src/i18n/screens/reach/en.ts';
import { trReachScreens } from '../src/i18n/screens/reach/tr.ts';
import { enReachLinesScreens } from '../src/i18n/screens/reachLines/en.ts';
import { trReachLinesScreens } from '../src/i18n/screens/reachLines/tr.ts';
import { enReachWordsScreens } from '../src/i18n/screens/reachWords/en.ts';
import { trReachWordsScreens } from '../src/i18n/screens/reachWords/tr.ts';

// R4a fix round 8 (9 Dec 2026): a table that is not in place never goes silent. Once the step after
// the panel's start has ended, a table that is not in place and was not turned off by the server's
// owner always has a line with Try again; a known load error stays said over the reads, which load
// nothing. Go's tests (cmd/panel/site_reach_test.go) run the sequences; these check the screen's
// side and the words.
//
// Sekizinci düzeltme turu: açılıştan sonraki adım bittikten sonra yerinde olmayan tablo her zaman
// Tekrar dene'li bir satırdır; bilinen yükleme hatası okumalar boyunca söylenmeye devam eder.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('the panel makes the line after the step has ended, keeps the last load error over reads, and orders and words it', () => {
  const go = read('../../cmd/panel/site_reach.go');
  assert.match(go, /case step == reachStepEnded:\s*\n(\s*\/\/[^\n]*\n)*\s*add\("reach_not_in_place", "administrator", "", "", retry\)/);
  // The keeper carries the last attempt's error while the state is still "not installed".
  assert.match(go, /default:\s*\n\s*copied\.LoadError = k\.loadError/);
  assert.match(go, /case copied\.State != transport\.ReachNotInstalled:\s*\n\s*k\.loadError = ""/);
  // Before the step has ended there is no line; the step's end is marked whether it answered or gave up.
  assert.match(go, /panelReach\.stepEnded = true\s*\n\s*panelReach\.gaveUp = !done/);
  // Try again's "clear" counts the line too (fix round 9, lab D4: only the lines the press can clear).
  assert.match(go, /answer\.Clear = reachClear\(reachProblems\(state, reachStepEnded, nil\), press\.Key\)/);
  assert.match(read('../../cmd/panel/monitoring_problems.go'), /"reach_not_in_place":\s*101,/);
  assert.match(read('../../cmd/panel/monitoring_alerts.go'), /case "reach_not_in_place":/);
});

test('the screen shows the line with its words and Try again, in both languages', () => {
  const screen = read('../src/components/ProblemsNow.tsx');
  assert.match(screen, /\| 'reach_not_in_place'/);
  const list = screen.match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  assert.ok([...list[1].matchAll(/'([a-z_]+)'/g)].map((m) => m[1]).includes('reach_not_in_place'));
  for (const part of ['title', 'body', 'action']) {
    const key = `pnow.reach_not_in_place.${part}`;
    assert.ok(enReachWordsScreens[key] && trReachWordsScreens[key], key);
    assert.ok(!(key in enReachScreens) && !(key in enReachLinesScreens), `${key} is in one part`);
  }
  assert.equal(enReachWordsScreens['pnow.reach_not_in_place.action'], enReachScreens['pnow.reach_missing.action']);
  assert.equal(trReachWordsScreens['pnow.reach_not_in_place.action'], trReachScreens['pnow.reach_missing.action']);
  for (const [words, lang] of [[enReachWordsScreens, 'en'], [trReachWordsScreens, 'tr']]) {
    const body = words['pnow.reach_not_in_place.body'];
    assert.ok(body.includes('sudo journalctl -u celikpanel-agent | grep "site reach"'), `${lang}: where the administrator reads why`);
    assert.ok(!/\{\w+\}/.test(body), `${lang}: the line has no value to fill`);
  }
  // Not the step that gave up: no busy server, no agent that did not answer.
  assert.doesNotMatch(enReachWordsScreens['pnow.reach_not_in_place.body'], /busy|did not answer/);
  assert.doesNotMatch(trReachWordsScreens['pnow.reach_not_in_place.body'], /meşgul|yanıt vermedi/);
  // The step-that-gave-up line keeps its own words (it is true only for giving up).
  assert.match(enReachLinesScreens['pnow.reach_not_run.body'], /stayed busy or the agent did not answer/);
});

test('the line of a server without nftables no longer says it leaves while the table is not in place', () => {
  const en = enReachWordsScreens['pnow.reach_unsupported.body'];
  const tr = trReachWordsScreens['pnow.reach_unsupported.body'];
  assert.doesNotMatch(en, /even while the table is not in place yet/);
  assert.doesNotMatch(tr, /tablo henüz yerine konmamış olsa da/);
  assert.match(en, /gives way to one that says the table is not in place, with Try again, until it is/);
  assert.match(tr, /tablonun yerinde olmadığını söyleyen ve tablo yerine konana kadar Tekrar dene’yi sunan bir satır alır/);
});

test('the documents say the line stays after the step has ended, in both languages', () => {
  assert.match(read('../../docs/SITE-SANDBOX.md'), /From the end of the step after the panel's start \(none in the first minutes after it\) the line stays while the table is not in place and the owner has not turned it off/);
  assert.match(read('../../docs/SITE-SANDBOX.tr.md'), /Panelin açılışından sonraki adım bittiğinden itibaren \(açılıştan sonraki ilk dakikalarda satır yoktur\) tablo yerinde olmadıkça ve sunucu sahibi onu kapatmadıkça satır kalır/);
});
