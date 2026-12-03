// R4a (3 Dec 2026): a site's account and a PostgreSQL user never share a
// name. The refusals' words (a customer reads nothing of other accounts; the
// administrator reads why), the words of a check that could not be made (with
// a way to try again) and the Problems now line of a pair made before the
// check, in both languages, in their own catalogue parts (the refusals in
// pgPeerNames, the Problems now line in pgPeerProblems since the fix round).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enPgPeerNamesScreens } from '../src/i18n/screens/pgPeerNames/en.ts';
import { trPgPeerNamesScreens } from '../src/i18n/screens/pgPeerNames/tr.ts';
import { enPgPeerProblemsScreens } from '../src/i18n/screens/pgPeerProblems/en.ts';
import { trPgPeerProblemsScreens } from '../src/i18n/screens/pgPeerProblems/tr.ts';
import { enPgOwnAccountScreens } from '../src/i18n/screens/pgOwnAccount/en.ts';
import { trPgOwnAccountScreens } from '../src/i18n/screens/pgOwnAccount/tr.ts';
import { screenParts } from './locale-catalogue.mjs';

const en = { ...enPgPeerNamesScreens, ...enPgPeerProblemsScreens, ...enPgOwnAccountScreens };
const tr = { ...trPgPeerNamesScreens, ...trPgPeerProblemsScreens, ...trPgOwnAccountScreens };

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
  // Review S2: who acts, the order of the ways out, never a working user removed first, how it resumes.
  assert.match(en['pnow.postgresql_role_account.body'],
    /without a password.*Nothing was changed.*administrator decides which of the two leaves.*made later.*backup.*another name.*add another user to that database.*switch the application.*then remove the old user.*never remove a database user an application still signs in with.*next hourly check after either is gone/);
  assert.match(tr['pnow.postgresql_role_account.body'],
    /parolasız.*Hiçbir şey değiştirilmedi.*yöneticisi karar verir.*sonra oluşturulan.*yedeğini.*başka bir adla.*başka bir kullanıcı ekleyin.*yeni kullanıcıya geçirin.*sonra eski kullanıcıyı kaldırın.*asla kaldırmayın.*saatlik denetimde/);
});

test('a refused site is told one action - another name - and never to remove a database user (review S2)', () => {
  for (const words of [en, tr]) {
    for (const key of ['err.HOSTNAME_NOT_AVAILABLE.database_role', 'err.HOSTNAME_NOT_AVAILABLE.database_role_domain']) {
      assert.doesNotMatch(words[key], /remove|kaldır|moving its data|taşı/i, key);
    }
  }
  assert.match(en['err.HOSTNAME_NOT_AVAILABLE.database_role'], /Nothing was changed\. Choose another name for the site\.$/);
  assert.match(tr['err.HOSTNAME_NOT_AVAILABLE.database_role'], /Hiçbir şey değiştirilmedi\. Site için başka bir ad seçin\.$/);
  assert.match(en['err.HOSTNAME_NOT_AVAILABLE.database_role_domain'], /\{where\}.*belongs to the domain \{owner\}/);
  assert.match(tr['err.HOSTNAME_NOT_AVAILABLE.database_role_domain'], /\{where\}.*\{owner\} alan adına ait/);
  // Review M9: roles that could not be read name both ways out, and the cluster and reason stay.
  assert.match(en['err.HOSTNAME_NOT_AVAILABLE.database_roles_unread_admin'], /\(\{why\}\).*passing fault, try again.*administrator acts: start that PostgreSQL \(Components\), or.*no longer used.*Archive and remove under PostgreSQL clusters.*add the site again/);
  assert.match(tr['err.HOSTNAME_NOT_AVAILABLE.database_roles_unread_admin'], /\(\{why\}\).*yeniden deneyin.*yöneticisi yapar: o PostgreSQL’i başlatın \(Bileşenler\).*artık kullanılmayan.*Arşivle ve kaldır.*yeniden ekleyin/);
});

test('each kind of the line has its own title, body and link words (review S1)', () => {
  const source = read('../src/components/ProblemsNow.tsx');
  // The body, title and link switch on the line's reason; an alert (no reason)
  // of CelikPanel's own account is known by its name. Evaluated as the screen
  // and the alerts list use them (each function stands alone, as other tests
  // evaluate them).
  const keyFunction = (name) => {
    const found = source.match(new RegExp(`export function ${name}\\(problem[^)]*\\): TranslationKey \\{([\\s\\S]*?)\\n\\}`));
    assert.ok(found, name);
    const body = found[1].replace(/ as TranslationKey/g, '').replace(/unappliedKey\(problem, '(\w+)'\)/g, "'unapplied.$1'");
    return new Function('problem', body);
  };
  const body = keyFunction('problemBodyKey'), title = keyFunction('problemTitleKey'), action = keyFunction('problemActionKey');
  for (const reason of ['engine', 'unrecorded']) {
    const line = { kind: 'postgresql_role_account', reason, name: 'x', subject: 'site.test' };
    assert.equal(body(line), `pnow.postgresql_role_account.body_${reason}`);
    assert.equal(title(line), `pnow.postgresql_role_account.title_${reason}`);
    // Second review m5: the Domains list, where the site is removed.
    assert.equal(action(line), 'pnow.postgresql_role_account.action_domains');
  }
  const other = { kind: 'postgresql_role_account', reason: 'other_customer', name: 'shop_com_main_user' };
  assert.equal(body(other), 'pnow.postgresql_role_account.body');
  assert.equal(title(other), 'pnow.postgresql_role_account.title');
  assert.equal(action(other), 'pnow.postgresql_role_account.action');
  // An alert: no reason; CelikPanel's own account by its name, another customer's user as before.
  assert.equal(title({ kind: 'postgresql_role_account', name: 'celikpanel_admin' }), 'pnow.postgresql_role_account.title_engine');
  assert.equal(title({ kind: 'postgresql_role_account', name: 'shop_com_main_user' }), 'pnow.postgresql_role_account.title');
  assert.match(source, /t\(problemActionKey\(problem\)\)/);
  for (const words of [en, tr]) {
    for (const kind of ['engine', 'unrecorded']) {
      assert.match(words[`pnow.postgresql_role_account.title_${kind}`], /\{domain\}/);
      assert.match(words[`pnow.postgresql_role_account.body_${kind}`], /\{domain\}.*\{other\}/);
    }
    assert.ok(words['pnow.postgresql_role_account.action_domains']);
  }
  // CelikPanel's own account: the site is what leaves; nothing tells anyone to remove that account.
  assert.match(en['pnow.postgresql_role_account.body_engine'], /CelikPanel’s own PostgreSQL account.*make and change database users.*site is what must leave.*backup.*another name.*next hourly check/);
  // A role CelikPanel has no record of: signs in without a password; second review m4: the words do not
  // assert where it came from (made on the server, left behind, or a PostgreSQL registered under another
  // address of this server), find out first, never a working user removed first; then the ways out.
  assert.match(en['pnow.postgresql_role_account.title_unrecorded'], /CelikPanel has no record of$/);
  assert.match(en['pnow.postgresql_role_account.body_unrecorded'], /without a password.*no record of this database user on this server’s own PostgreSQL: it was made on the server, was left behind by an earlier removal, or belongs to a PostgreSQL registered in CelikPanel under another address of this server\. Find out which before removing anything; a database user an application still signs in with is never removed first\..*another name.*owner removes it on the server.*on purpose.*may stay/);
  assert.match(tr['pnow.postgresql_role_account.body_unrecorded'], /parolasız.*kaydı yok: kullanıcı sunucuda oluşturulmuş, daha önceki bir kaldırmadan kalmış ya da CelikPanel’e bu sunucunun başka bir adresiyle kaydedilmiş.*hangisi olduğunu öğrenin.*asla önce kaldırılmaz.*başka bir adla.*sunucunun sahibi.*bilerek/);
  for (const words of [en, tr]) assert.doesNotMatch(words['pnow.postgresql_role_account.title_unrecorded'], /not made through|ile oluşturulmamış/);
});

test('CelikPanel’s own PostgreSQL account: the kept name and the account not made while a system account has it (second review B1)', () => {
  // The administrator's refusal of the kept name: the reason, one action.
  assert.match(en['err.HOSTNAME_NOT_AVAILABLE.account_kept'], /\{account\}.*kept for CelikPanel’s own PostgreSQL account.*without a password.*Nothing was changed\. Choose another name for the site\.$/);
  assert.match(tr['err.HOSTNAME_NOT_AVAILABLE.account_kept'], /\{account\}.*CelikPanel’in kendi PostgreSQL hesabına ayrılmıştır.*parolasız.*Hiçbir şey değiştirilmedi\. Site için başka bir ad seçin\.$/);
  // The card: why (the site, or a system account that is no site's), what keeps running, the action, how it resumes.
  for (const [key, pattern] of [
    ['err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.site', /\{account\}.*system account of the site \{domain\}.*without a password.*Hosted databases and sites keep running; only CelikPanel’s management of this PostgreSQL waits\./],
    ['err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN', /\{account\}.*not a site’s.*without a password.*keep running/],
    ['err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next_site', /backup of \{domain\}, remove it, and add it again under another name/],
    ['err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.next', /server’s owner removes that system account/],
    ['err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.then', /“Open CelikPanel’s account”/],
  ]) assert.match(en[key], pattern, key);
  assert.match(tr['err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.site'], /\{domain\} sitesinin sistem hesabıdır.*parolasız.*çalışmayı sürdürür/);
  assert.match(tr['err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN.then'], /“CelikPanel’in hesabını aç”/);
  const card = read('../src/components/DatabaseRemoteServerPanel.tsx');
  assert.match(card, /admin_account_name_taken/);
  assert.match(card, /problem\?\.code === 'DATABASE_ADMIN_ACCOUNT_NAME_TAKEN'/);
  assert.match(card, /then=\{taken\?\.then\}/);
});

test('both parts are loaded, typed and held to their own budgets', () => {
  for (const [part, type] of [['pgPeerNames', 'PgPeerNamesScreenKey'], ['pgPeerProblems', 'PgPeerProblemsScreenKey'], ['pgOwnAccount', 'PgOwnAccountScreenKey']]) {
    assert.ok(screenParts.includes(part), part);
    assert.match(read('../src/i18n/screenParts.ts'), new RegExp(`screens/${part}/en'\\)[\\s\\S]*screens/${part}/tr'\\)`), part);
    assert.match(read('../src/i18n/en.ts'), new RegExp(`\\| ${type}`), part);
    assert.match(read('../scripts/check-bundle-budget.mjs'), new RegExp(`${part}: kib\\(`), part);
  }
  // The refusals and the line live apart: neither part holds the other's keys.
  assert.ok(Object.keys(enPgPeerNamesScreens).every((key) => key.startsWith('err.')));
  assert.ok(Object.keys(enPgPeerProblemsScreens).every((key) => key.startsWith('pnow.')));
  assert.ok(Object.keys(enPgOwnAccountScreens).every((key) => key.startsWith('err.DATABASE_ADMIN_ACCOUNT_NAME_TAKEN')));
});
