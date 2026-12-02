import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enReachScreens as en } from '../src/i18n/screens/reach/en.ts';
import { trReachScreens as tr } from '../src/i18n/screens/reach/tr.ts';

// R4a (2 Dec 2026): what websites may reach on their own server. Every line
// the panel makes of the reach table is one this screen shows, with its
// words, who acts and its Try again; the two languages say the same; the
// owner's entries on the site card are only read.
//
// Erişim tablosu: panelin her satırı ekranda sözleriyle ve Tekrar dene ile
// görünür; iki dil aynı şeyi söyler.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const placeholders = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

test('the part has the same keys and the same values in both languages', () => {
  assert.deepEqual(Object.keys(tr).sort(), Object.keys(en).sort());
  for (const key of Object.keys(en)) {
    assert.deepEqual(placeholders(tr[key]), placeholders(en[key]), `${key}: the two languages use different values`);
    assert.ok(!/plesk|cpanel|aapanel/i.test(en[key] + tr[key]), `${key} names another product`);
  }
});

test('every reach line the panel makes is shown with its words and its action', () => {
  const panel = read('../../cmd/panel/site_reach.go');
  const kinds = new Set([...panel.matchAll(/"(reach_[a-z_]+)"/g)].map((m) => m[1]).filter((k) => k !== 'reach_sync'));
  assert.ok(kinds.size >= 7, [...kinds].join(','));
  const screen = read('../src/components/ProblemsNow.tsx');
  const list = screen.match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  const shown = [...list[1].matchAll(/'([a-z_]+)'/g)].map((m) => m[1]);
  for (const kind of kinds) {
    assert.ok(shown.includes(kind), `${kind} is shown`);
    for (const part of ['title', 'body', 'action']) {
      assert.ok(en[`pnow.${kind}.${part}`] && tr[`pnow.${kind}.${part}`], `pnow.${kind}.${part}`);
    }
  }
  // The panel's Try again answers; the refusals it can give have words.
  for (const code of panel.matchAll(/errCodeReach\w+\s*=\s*"([A-Z_]+)"/g)) {
    assert.ok(en[`err.${code[1]}`] && tr[`err.${code[1]}`], `err.${code[1]}`);
  }
  // Try again is offered only on the reach lines, never on the owner's own choice to turn it off.
  assert.match(screen, /p\.action\.kind === 'retry_reach' \? p\.kind\.startsWith\('reach_'\) && p\.kind !== 'reach_turned_off'/);
  assert.match(screen, /fetch\(REACH_URL, \{ method: 'POST' \}\)/);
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
