// R4a (3 Dec 2026): a site's account and a PostgreSQL user never share a
// name. The refusals' words (a customer reads nothing of other accounts; the
// administrator reads why), the words of a check that could not be made (with
// a way to try again) and the Problems now line of a pair made before the
// check, in both languages, in their own catalogue part.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enPgPeerNamesScreens as en } from '../src/i18n/screens/pgPeerNames/en.ts';
import { trPgPeerNamesScreens as tr } from '../src/i18n/screens/pgPeerNames/tr.ts';
import { screenParts } from './locale-catalogue.mjs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

test('both languages have the same keys, and each keeps its placeholders', () => {
  assert.deepEqual(Object.keys(tr).sort(), Object.keys(en).sort());
  for (const key of Object.keys(en)) {
    const vars = (text) => [...text.matchAll(/\{([a-z]+)\}/g)].map((m) => m[1]).sort();
    assert.deepEqual(vars(tr[key]), vars(en[key]), key);
  }
});

test('the customer’s words name no other account, user or cluster', () => {
  for (const words of [en, tr]) {
    for (const key of ['err.HOSTNAME_NOT_AVAILABLE.database_roles_unread', 'err.DATABASE_USER_NAME_RESERVED',
      'err.HOSTNAME_NOT_AVAILABLE.database_name_busy', 'err.DATABASE_USER_NAME_BUSY']) {
      assert.deepEqual([...words[key].matchAll(/\{([a-z]+)\}/g)].map((m) => m[1]), ['name'], key);
      assert.doesNotMatch(words[key], /PostgreSQL|parolasız|without a password/, key);
    }
  }
  // A check that could not be made says so and how to go on; a name being
  // made by the other side at this moment says "in a moment", never "taken".
  for (const key of ['err.HOSTNAME_NOT_AVAILABLE.database_name_busy', 'err.HOSTNAME_NOT_AVAILABLE.database_name_busy_admin', 'err.DATABASE_USER_NAME_BUSY', 'err.DATABASE_USER_NAME_BUSY.site_account']) {
    assert.match(en[key], /Try again in a moment/, key);
    assert.match(tr[key], /Biraz sonra yeniden deneyin/, key);
  }
  assert.match(en['err.HOSTNAME_NOT_AVAILABLE.database_roles_unread'], /Try again/);
  assert.match(tr['err.HOSTNAME_NOT_AVAILABLE.database_roles_unread'], /yeniden deneyin/);
  assert.match(en['err.HOSTNAME_NOT_AVAILABLE.database_roles_unread_admin'], /\{why\}.*Components/);
});

test('the administrator reads why: the account, where the user is and the password-free sign-in', () => {
  assert.match(en['err.HOSTNAME_NOT_AVAILABLE.database_role'], /\{account\}.*\{where\}.*without a password/);
  assert.match(tr['err.HOSTNAME_NOT_AVAILABLE.database_role'], /\{account\}.*\{where\}.*parolasız/);
  assert.match(en['err.DATABASE_USER_NAME_RESERVED.system_account'], /system account.*without a password/);
  // There is no renaming of database users: the words never offer one.
  for (const words of [en, tr]) for (const text of Object.values(words)) assert.doesNotMatch(text, /rename|yeniden adlandır/i);
});

test('the Problems now line is shown, with its source, and says what, why, who acts and how it goes away', () => {
  const source = read('../src/components/ProblemsNow.tsx');
  const kinds = source.match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  assert.ok(kinds && kinds[1].includes("'postgresql_role_account'"), 'the kind is listed');
  assert.match(source, /const SOURCES = \[[^\]]*'database_roles'/);
  for (const words of [en, tr]) {
    for (const part of ['title', 'body', 'action']) assert.ok(words[`pnow.postgresql_role_account.${part}`], part);
    assert.match(words['pnow.postgresql_role_account.title'], /\{domain\}/);
    assert.match(words['pnow.postgresql_role_account.body'], /\{other\}/);
    assert.ok(words['pnow.source.database_roles']);
  }
  assert.match(en['pnow.postgresql_role_account.body'], /without a password.*Nothing was changed.*Remove that database user.*next hourly check/);
});

test('each kind of the line has its own title, body and link words (review S1)', () => {
  const source = read('../src/components/ProblemsNow.tsx');
  // The body, title and link switch on the line's reason; an alert (no reason)
  // of CelikPanel's own account is known by its name.
  assert.match(source, /function pgRoleKind[\s\S]*?'engine'[\s\S]*?'unrecorded'[\s\S]*?celikpanel_admin|PG_ENGINE_ACCOUNT/);
  assert.match(source, /body_\$\{pgRole\}/);
  assert.match(source, /title_\$\{pgRole\}/);
  assert.match(source, /t\(problemActionKey\(problem\)\)/);
  for (const words of [en, tr]) {
    for (const kind of ['engine', 'unrecorded']) {
      assert.match(words[`pnow.postgresql_role_account.title_${kind}`], /\{domain\}/);
      assert.match(words[`pnow.postgresql_role_account.body_${kind}`], /\{domain\}.*\{other\}/);
    }
    assert.ok(words['pnow.postgresql_role_account.action_site']);
  }
  // CelikPanel's own account: the site is what leaves; nothing tells anyone to remove that account.
  assert.match(en['pnow.postgresql_role_account.body_engine'], /CelikPanel’s own PostgreSQL account.*make and change database users.*site is what must leave.*backup.*another name.*next hourly check/);
  // A role CelikPanel has no record of: not made through CelikPanel, signs in without a password,
  // the site leaves or the owner removes the role on the server, or it stays when made on purpose.
  assert.match(en['pnow.postgresql_role_account.body_unrecorded'], /not made through CelikPanel.*without a password.*another name.*owner removes it on the server.*on purpose.*may stay/);
  assert.match(tr['pnow.postgresql_role_account.body_unrecorded'], /CelikPanel ile oluşturulmamış.*parolasız.*başka bir adla.*sunucunun sahibi.*bilerek/);
});

test('the part is loaded, typed and held to its own budget', () => {
  assert.ok(screenParts.includes('pgPeerNames'));
  assert.match(read('../src/i18n/screenParts.ts'), /screens\/pgPeerNames\/en'\)[\s\S]*screens\/pgPeerNames\/tr'\)/);
  assert.match(read('../src/i18n/en.ts'), /\| PgPeerNamesScreenKey/);
  assert.match(read('../scripts/check-bundle-budget.mjs'), /pgPeerNames: kib\(/);
});
