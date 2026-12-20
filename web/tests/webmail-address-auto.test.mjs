import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { enScreens, trScreens } from './locale-catalogue.mjs';

// 20 December 2026: the panel gives webmail its address by itself
// (cmd/panel/webmail_address_auto.go). The screens read what it does: the
// webmail address card, the Components row of Roundcube, the setup's ready
// screen and Problems now. Each state says the reason, who acts and the next
// action, in English and Turkish; an answer that cannot be read claims
// nothing. Test values only.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const dataURL = (text) => `data:text/javascript;base64,${Buffer.from(text).toString('base64')}`;
const compile = (path) => ts.transpileModule(read(path), { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;
const webmail = await import(dataURL(compile('../src/lib/webmailAddress.ts')));
const card = read('../src/components/WebmailAddressCard.tsx');
const rows = read('../src/components/ServiceList.tsx');
const problems = read('../src/components/ProblemsNow.tsx');
const fill = (text, vars) => Object.entries(vars).reduce((out, [name, value]) => out.split('{' + name + '}').join(String(value)), text);

test('the panel’s own state is read strictly: anything else is not known and claims nothing', () => {
  const waiting = webmail.decodeWebmailAuto({ state: 'waiting', host: 'mail.example.test', reason: 'record_needed', who: 'owner', records: [{ type: 'A', name: 'mail', content: '192.0.2.10', ttl: 3600, text: 'mail.example.test. 3600 IN A 192.0.2.10' }], managed_by: { zone: 'example.test', nameservers: ['ns1.provider.test'] }, next_at: '2026-12-20T09:00:00Z' });
  assert.equal(waiting.state, 'waiting');
  assert.equal(waiting.who, 'owner');
  assert.equal(waiting.records[0].text, 'mail.example.test. 3600 IN A 192.0.2.10');
  assert.deepEqual(waiting.managedBy, { zone: 'example.test', nameservers: ['ns1.provider.test'] });
  for (const state of ['working', 'waiting', 'stopped', 'none', 'removed', 'pending', 'off', 'done']) {
    assert.equal(webmail.decodeWebmailAuto({ state }).state, state);
  }
  for (const raw of [null, {}, [], 'waiting', { state: 'later' }, { state: 'waiting', host: 'https://mail.example.test/' }, { state: 'waiting', reason: 'Not A Code' }, { state: 'waiting', records: [{ type: 'MX' }] }]) {
    assert.equal(webmail.decodeWebmailAuto(raw), null, JSON.stringify(raw));
  }
  // The card's read carries it; an older panel without it reads as before.
  const base = { address: null, expected: ['192.0.2.10'], suggestion: 'mail.example.test', last_operation: null, status: { present: false } };
  assert.equal(webmail.decodeWebmailAddress(base).auto, null);
  assert.equal(webmail.decodeWebmailAddress({ ...base, auto: { state: 'removed', host: 'mail.example.test' } }).auto.state, 'removed');
  assert.equal(webmail.decodeWebmailAddress({ ...base, auto: { state: 'nonsense' } }).auto, null);
});

test('the Components row says the truth in each state, in both languages', () => {
  const line = (auto, url = '') => webmail.webmailRowLine(auto === null ? null : webmail.decodeWebmailAuto(auto), url);
  // With an address the open link says it; nothing is added.
  assert.equal(line({ state: 'done' }, 'https://mail.example.test/'), null);
  assert.equal(line({ state: 'waiting', host: 'mail.example.test', who: 'owner', reason: 'record_needed' }, 'https://mail.example.test/'), null);
  // Not known: nothing is claimed.
  assert.equal(line(null), null);
  const cases = [
    [{ state: 'pending' }, 'waddr.row.pending', false, 'Webmail gets its address shortly.', 'Web postası adresini birazdan alır.'],
    [{ state: 'working', host: 'mail.example.test' }, 'waddr.row.working', false, 'Webmail is getting its address mail.example.test.', 'Web postası mail.example.test adresini alıyor.'],
    [{ state: 'waiting', host: 'mail.example.test', reason: 'dns_spreading', who: 'nobody' }, 'waddr.row.waiting', false, 'Webmail’s address mail.example.test is on its way: the panel waits for DNS or the certificate.', 'Web postasının mail.example.test adresi yolda: panel DNS’i ya da sertifikayı bekliyor.'],
    [{ state: 'waiting', host: 'mail.example.test', reason: 'record_needed', who: 'owner' }, 'waddr.row.owner', true, 'Webmail’s address mail.example.test needs you before it can be given.', 'Web postasının mail.example.test adresinin verilebilmesi için sizin işlem yapmanız gerekiyor.'],
    [{ state: 'stopped', host: 'mail.example.test', reason: 'refused', who: 'owner' }, 'waddr.row.owner', true, null, null],
    [{ state: 'none', reason: 'no_name', who: 'owner' }, 'waddr.row.none', true, 'Webmail has no address.', 'Web postasının adresi yok.'],
    [{ state: 'removed', host: 'mail.example.test' }, 'waddr.row.none', false, 'Webmail has no address.', 'Web postasının adresi yok.'],
    [{ state: 'off' }, 'waddr.row.none', false, 'Webmail has no address.', 'Web postasının adresi yok.'],
  ];
  for (const [auto, key, owner, en, tr] of cases) {
    const said = line(auto);
    assert.equal(said.key, key, JSON.stringify(auto));
    assert.equal(said.owner, owner, JSON.stringify(auto));
    assert.ok(enScreens[key] && trScreens[key], key);
    if (en) assert.equal(fill(enScreens[key], { host: said.host }), en);
    if (tr) assert.equal(fill(trScreens[key], { host: said.host }), tr);
  }
  // The row draws it with the way to the card, and only from the read it already makes.
  assert.match(rows, /const addressLine = known \? webmailRowLine\(known\.webmail_address, webmailUrl\) : null;/);
  assert.match(rows, /<Link to="\/components\/roundcube"[^>]*>\{t\('waddr\.row\.link'\)\}<\/Link>/);
  assert.equal(enScreens['waddr.row.link'], 'Webmail address');
  assert.equal(trScreens['waddr.row.link'], 'Web postası adresi');
});

test('the card says the reason first, who acts and the next action for every waiting reason', () => {
  const reasons = ['dns_spreading', 'dns_unknown', 'record_needed', 'record_needed_peer', 'points_elsewhere', 'firewall_closed', 'zone_not_seen', 'zone_has_record', 'certificate_refused', 'limit_today', 'result_unknown', 'busy', 'record_refused', 'refused', 'web_server', 'no_name'];
  const next = ['record_needed', 'record_needed_peer', 'points_elsewhere', 'firewall_closed', 'zone_not_seen', 'zone_has_record', 'certificate_refused', 'limit_today', 'record_refused', 'refused', 'web_server', 'no_name'];
  // The card's own lists are exactly these, and every key exists in both languages.
  assert.ok(card.includes(`const AUTO_REASONS: readonly string[] = [${reasons.map((r) => `'${r}'`).join(', ')}];`));
  assert.ok(card.includes(`const AUTO_NEXT: readonly string[] = [${next.map((r) => `'${r}'`).join(', ')}];`));
  for (const key of [...reasons.map((r) => `waddr.reason.${r}`), ...next.map((r) => `waddr.next.${r}`), 'waddr.reason.other', 'waddr.who.nobody', 'waddr.who.owner', 'waddr.pending', 'waddr.working', 'waddr.removed', 'waddr.give', 'waddr.choose', 'waddr.checkThis', 'waddr.nextAt', 'waddr.detail']) {
    assert.ok(enScreens[key] && trScreens[key], key);
    // The same placeholders in both languages.
    const names = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort().join(',');
    assert.equal(names(trScreens[key]), names(enScreens[key]), key);
  }
  // Who acts: nobody while DNS spreads; the owner with the record to add, Copy and the way to check it.
  assert.equal(enScreens['waddr.who.nobody'], 'Nothing is needed from you. The panel looks again by itself and finishes.');
  assert.equal(trScreens['waddr.who.owner'], 'Bunun için siz, sunucu sahibi, işlem yapmalısınız.');
  assert.match(card, /const showRecords = owner && auto\.records\.length > 0/);
  assert.match(card, /onClick=\{\(\) => onCopy\(records\)\}/);
  // The owner's removal: said, and an address is given again only by his choice.
  assert.equal(fill(enScreens['waddr.removed'], { host: fill(enScreens['waddr.removedHost'], { host: 'mail.example.test' }) }), 'You removed webmail’s address (mail.example.test). The panel does not give it one again by itself; mail apps work meanwhile.');
  assert.match(card, /data-webmail-auto-give="">\{t\('waddr\.give'\)\}/);
  // The form opens only on the person's choice while the panel gives the address (or when no name is usable, Apache aside).
  assert.match(card, /const formOpen = address === null \? auto === null \|\| \(auto\.state === 'none' && auto\.reason !== 'apache'\) \|\| editing : editing \|\| needsAgain;/);
});

test('reading starts nothing: the card only reads again while the panel gives the address', () => {
  // The only new timer reads the card's GET again (handle.retry); no POST is sent from the panel's state.
  assert.match(card, /onLook=\{\(\) => void handle\.retry\(\)\}/);
  const auto = card.slice(card.indexOf('function AutoFacts'));
  assert.ok(!/fetch\(/.test(auto), 'the panel’s state sends nothing');
  // "Check this address" is the person's own read-only check in the person's own form.
  assert.match(card, /const checkAuto = \(name: string\) => \{\n\s+setEditing\(true\);\n\s+setTypedHost\(name\);\n\s+void runCheck\(name\);/);
});

test('Problems now names only the owner’s part, worded by its reason, in both languages', () => {
  const body = /export function problemBodyKey[\s\S]*?\n}\n/.exec(problems)?.[0] ?? '';
  const problemBodyKey = new Function('MAIL_SIGNING_STATES', `return ${body.replace(/^export function problemBodyKey\(problem[^)]*\): TranslationKey/, 'function (problem)').replace(/ as TranslationKey/g, '')}`)([]);
  for (const reason of ['no_name', 'record_needed', 'record_needed_peer', 'points_elsewhere', 'firewall_closed', 'zone_not_seen', 'zone_has_record', 'certificate_refused', 'limit_today', 'record_refused', 'refused', 'web_server']) {
    const key = problemBodyKey({ kind: 'webmail_address_waiting', subject: 'mail.example.test', reason });
    assert.equal(key, `pnow.webmail_address_waiting.body_${reason}`);
    assert.ok(enScreens[key] && trScreens[key], key);
  }
  assert.equal(problemBodyKey({ kind: 'webmail_address_waiting', subject: 'mail.example.test', reason: 'later_reason' }), 'pnow.webmail_address_waiting.body');
  assert.match(problems, /if \(problem\.kind === 'webmail_address_waiting' && !problem\.subject\) return 'pnow\.webmail_address_waiting\.title_none' as TranslationKey;/);
  assert.match(problems, /\| 'webmail_address_waiting'\n/);
  for (const key of ['title', 'title_none', 'body', 'action']) {
    assert.ok(enScreens[`pnow.webmail_address_waiting.${key}`] && trScreens[`pnow.webmail_address_waiting.${key}`], key);
  }
  assert.equal(fill(enScreens['pnow.webmail_address_waiting.title'], { domain: 'mail.example.test' }), 'Webmail’s address mail.example.test waits for you');
  assert.equal(fill(trScreens['pnow.webmail_address_waiting.title'], { domain: 'mail.example.test' }), 'Web postasının mail.example.test adresi sizi bekliyor');
});

test('the Turkish chip of a bundle’s part is "dahil"', () => {
  assert.equal(trScreens['services.bundles.chip.included'], 'dahil');
});

test('on Apache webmail stays refused with its reason: no form, no Problems now line', () => {
  const card = read('../src/components/WebmailAddressCard.tsx');
  assert.match(card, /auto\.state === 'none' && auto\.reason !== 'apache'/, 'no address form is offered on Apache');
  assert.match(card, /auto\.state === 'none' && auto\.reason === 'apache'[\s\S]{0,300}waddr\.reason\.apache/);
  assert.ok(enScreens['waddr.reason.apache'] && trScreens['waddr.reason.apache']);
  assert.match(enScreens['waddr.reason.apache'], /Apache/);
  assert.match(trScreens['waddr.reason.apache'], /Apache/);
});
