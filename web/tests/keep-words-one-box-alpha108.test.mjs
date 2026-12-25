// alpha.108 (owner finding C6): Frankfurt's phpMyAdmin install refusal drew
// its sentence in three narrow columns ("Sury PHP deposu dağıtımın" /
// "php-common" / "paketlerini…") because KeepWords returned a fragment and the
// refusal's row is a flex row with an icon: every text run and every kept
// word became its own flex item. The sentence is now one box, so beside an
// icon it takes the row's remaining width at 390 and at 1440.
// Cümle tek kutudur; esnek satırda parçalar ayrı sütun olmaz.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const ui = readFileSync(new URL('../src/components/ui.tsx', import.meta.url), 'utf8');
const preview = readFileSync(new URL('../src/components/InstallPreviewNotes.tsx', import.meta.url), 'utf8');

function keepWordsBody() {
  const start = ui.indexOf('export function KeepWords(');
  assert.ok(start >= 0, 'KeepWords exists');
  const end = ui.indexOf('\n}\n', start);
  return ui.slice(start, end);
}

test('KeepWords renders one inline box, never a fragment of separate pieces', () => {
  const body = keepWordsBody();
  assert.match(body, /return \(\s*<span data-keep-words="">/);
  assert.doesNotMatch(body, /<>/, 'a fragment would split the sentence into flex items');
  // The kept words stay unbroken inside it.
  assert.match(body, /className="whitespace-nowrap"/);
});

test('the refusal that showed the columns puts the sentence beside its icon as one flex item', () => {
  // The flex row with an icon column, then exactly one KeepWords child.
  // alpha.109: the sentence and its package lines are one box beside the icon.
  assert.match(preview, /<li key=\{repo\} className="flex items-start gap-2"[^>]*>\s*<AlertTriangle className="mt-1 h-4 w-4 shrink-0 text-danger" aria-hidden="true" \/>\s*<div className="min-w-0 flex-1">\s*<KeepWords/);
});

test('a kept word is the hyphenated word alone, also in a sentence without spaces', () => {
  const [, source, flags] = /^const HYPHENATED = \/(.+)\/(\w+);$/m.exec(ui);
  const kept = (text) => text.split(new RegExp(source, flags)).filter((_, index) => index % 2 === 1);
  assert.deepEqual(kept('Run sudo systemctl start celikpanel-agent now.'), ['celikpanel-agent']);
  assert.deepEqual(kept('Наша веб-почта: dns1.registrar-servers.example'), ['веб-почта:', 'dns1.registrar-servers.example']);
  assert.deepEqual(kept('请在服务器上启动celikpanel-agent，然后再次检查。'), ['celikpanel-agent']);
});
