import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enReachScreens } from '../src/i18n/screens/reach/en.ts';
import { trReachScreens } from '../src/i18n/screens/reach/tr.ts';
import { enReachLinesScreens } from '../src/i18n/screens/reachLines/en.ts';
import { trReachLinesScreens } from '../src/i18n/screens/reachLines/tr.ts';

// R4a (2 Dec 2026): what websites may reach on their own server. Every line
// the panel makes of the reach table is one this screen shows, with its
// words, who acts and its Try again; the two languages say the same; the
// owner's entries on the site card are only read.
//
// Erişim tablosu: panelin her satırı ekranda sözleriyle ve Tekrar dene ile
// görünür; iki dil aynı şeyi söyler.

// The two parts together ("reachLines" holds the lines the fix round added).
const en = { ...enReachScreens, ...enReachLinesScreens };
const tr = { ...trReachScreens, ...trReachLinesScreens };

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const placeholders = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

test('the part has the same keys and the same values in both languages', () => {
  assert.deepEqual(Object.keys(trReachScreens).sort(), Object.keys(enReachScreens).sort());
  assert.deepEqual(Object.keys(trReachLinesScreens).sort(), Object.keys(enReachLinesScreens).sort());
  for (const key of Object.keys(enReachLinesScreens)) assert.ok(!(key in enReachScreens), `${key} is in both parts`);
  for (const key of Object.keys(en)) {
    assert.deepEqual(placeholders(tr[key]), placeholders(en[key]), `${key}: the two languages use different values`);
    assert.ok(!/plesk|cpanel|aapanel/i.test(en[key] + tr[key]), `${key} names another product`);
  }
});

test('every reach line the panel makes is shown with its words and its action', () => {
  const panel = read('../../cmd/panel/site_reach.go');
  const kinds = new Set([...panel.matchAll(/"(reach_[a-z_]+)"/g)].map((m) => m[1]).filter((k) => k !== 'reach_sync'));
  assert.ok(kinds.size >= 12, [...kinds].join(','));
  const screen = read('../src/components/ProblemsNow.tsx');
  const list = screen.match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  const shown = [...list[1].matchAll(/'([a-z_]+)'/g)].map((m) => m[1]);
  for (const kind of kinds) {
    assert.ok(shown.includes(kind), `${kind} is shown`);
    // Each kind's title and body (a refused start by its reason, an "off" line by how it was
    // turned off), and its press - except the owner's unused entry, which only says.
    const bodies = kind === 'reach_start_refused' ? ['set', 'record', 'kept_file', 'port_held', 'stopped'].map((r) => `body_${r}`)
      : ['reach_turned_off', 'reach_off_loaded'].includes(kind) ? ['body', 'body_removed'] : ['body'];
    const parts = ['title', ...bodies, ...(kind === 'reach_owner_entry_unused' ? [] : ['action'])];
    for (const part of parts) {
      assert.ok(en[`pnow.${kind}.${part}`] && tr[`pnow.${kind}.${part}`], `pnow.${kind}.${part}`);
    }
  }
  assert.ok(en['pnow.reach_start_refused.title_stopped'] && en['pnow.reach_start_refused.open']);
  // The screen's reasons are the agent's causes, and "stopped".
  const causes = [...read('../../internal/transport/reach.go').matchAll(/ReachCause\w+\s*=\s*"([a-z_]+)"/g)].map((m) => m[1]);
  assert.deepEqual([...causes, 'stopped'].sort(), ['kept_file', 'port_held', 'record', 'set', 'stopped']);
  assert.match(screen, /const REACH_REFUSED: readonly string\[\] = \['set', 'record', 'kept_file', 'port_held', 'stopped'\]/);
  // The panel's Try again answers; the refusals it can give have words.
  for (const code of panel.matchAll(/errCodeReach\w+\s*=\s*"([A-Z_]+)"/g)) {
    assert.ok(en[`err.${code[1]}`] && tr[`err.${code[1]}`], `err.${code[1]}`);
  }
  // Try again is offered only on the reach lines, never on the owner's own choice to turn it off:
  // there the one press is Turn on again (review L-S2's decision), which sends turn_on.
  assert.match(screen, /const REACH_OFF: readonly string\[\] = \['reach_turned_off', 'reach_off_loaded'\]/);
  assert.match(screen, /p\.action\.kind === 'retry_reach' \? p\.kind\.startsWith\('reach_'\) && !REACH_OFF\.includes\(p\.kind\)/);
  assert.match(screen, /p\.action\.kind === 'turn_on_reach' \? REACH_OFF\.includes\(p\.kind\)/);
  assert.match(screen, /body: JSON\.stringify\(\{ turn_on: true \}\)/);
  assert.match(screen, /: \{ method: 'POST' \}\);/);
  assert.match(read('../../cmd/panel/site_reach.go'), /TurnOn bool `json:"turn_on"`/);
  assert.doesNotMatch(screen, /window\.(confirm|alert)\(/);
});

test('the site card only reads the owner’s entries', () => {
  const card = read('../src/components/SiteLimitsCard.tsx');
  const part = card.slice(card.indexOf('data-site-limits-reach'), card.indexOf('slim.move.busy'));
  assert.ok(part.includes('slim.reach.ownerPorts') && part.includes('slim.reach.file'));
  assert.doesNotMatch(part, /onClick|fetch\(|<Button/);
  // The Go view sends them to the administrator only.
  const view = read('../../cmd/panel/site_limits_view.go');
  assert.match(view, /if admin \{\s*view\.Reach = siteReachCard\(site\.Domain\)/);
});

test('the way on loads the table (review L-S4): never enable --now on the reach unit', () => {
  const on = 'sudo systemctl enable celikpanel-reach.service && sudo systemctl restart celikpanel-reach.service && sudo systemctl enable --now celikpanel-reach-guard.timer';
  assert.ok(en['pnow.reach_turned_off.body'].endsWith(on) && tr['pnow.reach_turned_off.body'].endsWith(on));
  // The alert mail's words carry the same command (cmd/panel/site_reach.go, reachOnCommand).
  assert.ok(read('../../cmd/panel/site_reach.go').includes(`= "${on}"`));
  for (const [key, text] of Object.entries({ ...en, ...tr })) {
    assert.ok(!text.includes('enable --now celikpanel-reach.service'), key);
  }
  for (const key of ['pnow.reach_off_loaded.body', 'pnow.reach_off_loaded.body_removed']) {
    assert.ok(en[key].includes('sudo systemctl disable --now celikpanel-reach-guard.timer && sudo nft delete table inet celikpanel_reach') && tr[key].includes('sudo nft delete table inet celikpanel_reach'), key);
  }
});
