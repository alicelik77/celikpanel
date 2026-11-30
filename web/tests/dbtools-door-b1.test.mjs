import assert from 'node:assert/strict';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import ts from 'typescript';

// Security lane A2, slice B1 (30 November 2026): the database tools open on their own door, port 1924
// (src/lib/dbToolsOpen.ts, src/components/DatabaseWebTools.tsx; the panel side is cmd/panel/dbtool_gate.go).
// The module is the real one, loaded fresh with fake windows and a fake network. Test values only.
//
// Veritabanı araçlarının kapısı, sayfa tarafı: gerçek modül, sahte pencere ve ağla yüklenir.

const source = (path) => readFileSync(new URL(`../src/${path}`, import.meta.url), 'utf8');
const compiled = ts.transpileModule(source('lib/dbToolsOpen.ts'), {
  compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
}).outputText;
let instance = 0;
const load = () => import('data:text/javascript;base64,' + Buffer.from(`${compiled}\n// ${instance++}`).toString('base64'));

const HOST = 'panel.example.test';
const PASS_URL = `https://${HOST}:1924/.celikpanel/enter?t=test-pass`;

function fakeWindow() {
  const win = { opener: 'the panel page', closed: false, replaced: [], closes: 0 };
  win.close = () => { win.closes++; win.closed = true; };
  win.location = { replace: (url) => win.replaced.push(url) };
  return win;
}

function network(reply) {
  const sent = [];
  return {
    sent,
    send: async (url, init) => {
      sent.push({ url, init });
      return reply(url, init);
    },
  };
}

const json = (status, body) => new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

test('Open opens an empty window in the click itself, cuts its opener, then sends it to the door', async () => {
  const { openDatabaseTool } = await load();
  const events = [];
  const win = fakeWindow();
  const net = network(() => { events.push('pass asked'); return json(200, { url: PASS_URL, expires_in: 60 }); });
  const pending = openDatabaseTool('phpmyadmin', {
    open: (url, target) => { events.push(`opened ${JSON.stringify(url)} ${target}`); return win; },
    send: net.send,
    hostname: HOST,
  });
  // Synchronously, before any answer: the window is open and cut from this page.
  assert.deepEqual(events.slice(0, 1), ['opened "" _blank']);
  assert.equal(win.opener, null);
  const outcome = await pending;
  assert.deepEqual(outcome, { kind: 'opened' });
  assert.deepEqual(events, ['opened "" _blank', 'pass asked']);
  assert.deepEqual(net.sent.map((s) => [s.url, s.init.method]), [['/api/v1/dbtools/phpmyadmin/pass', 'POST']]);
  assert.deepEqual(win.replaced, [PASS_URL]);
  assert.equal(win.closes, 0);
});

test('a blocked window gets the pass as a link; a refusal or no answer closes the empty window', async () => {
  const { openDatabaseTool } = await load();
  // Blocked: no window; the pass is still made, shown as a link.
  let outcome = await openDatabaseTool('phppgadmin', { open: () => null, send: network(() => json(200, { url: PASS_URL })).send, hostname: HOST });
  assert.deepEqual(outcome, { kind: 'link', url: PASS_URL });
  // A window that throws while opening is a blocked one.
  outcome = await openDatabaseTool('phppgadmin', { open: () => { throw new Error('blocked'); }, send: network(() => json(200, { url: PASS_URL })).send, hostname: HOST });
  assert.equal(outcome.kind, 'link');
  // Refused: the empty window goes, the code and the reason stay for the card.
  let win = fakeWindow();
  outcome = await openDatabaseTool('phpmyadmin', {
    open: () => win,
    send: network(() => json(409, { code: 'DBTOOLS_PORT_UNAVAILABLE', reason: 'site', error: 'port held' })).send,
    hostname: HOST,
  });
  assert.deepEqual(outcome, { kind: 'refused', status: 409, code: 'DBTOOLS_PORT_UNAVAILABLE', reason: 'site', message: 'port held' });
  assert.equal(win.closes, 1);
  assert.deepEqual(win.replaced, []);
  // No answer.
  win = fakeWindow();
  outcome = await openDatabaseTool('phpmyadmin', { open: () => win, send: async () => { throw new TypeError('offline'); }, hostname: HOST });
  assert.deepEqual(outcome, { kind: 'unanswered' });
  assert.equal(win.closes, 1);
});

test('only the door of this host name is ever opened with a pass', async () => {
  const { openDatabaseTool, doorAddress } = await load();
  for (const url of [
    `https://evil.example:1924/.celikpanel/enter?t=x`,
    `https://${HOST}:1923/.celikpanel/enter?t=x`,
    `http://${HOST}:1924/.celikpanel/enter?t=x`,
    `https://${HOST}:1924/dbtool/phpmyadmin/`,
    `https://user:pw@${HOST}:1924/.celikpanel/enter?t=x`,
    'javascript:alert(1)',
    42,
  ]) {
    assert.equal(doorAddress(url, HOST), null, String(url));
    const win = fakeWindow();
    const outcome = await openDatabaseTool('phpmyadmin', { open: () => win, send: network(() => json(200, { url })).send, hostname: HOST });
    assert.deepEqual(outcome, { kind: 'unanswered' }, String(url));
    assert.deepEqual(win.replaced, [], String(url));
    assert.equal(win.closes, 1, String(url));
  }
  assert.equal(doorAddress(PASS_URL, HOST), PASS_URL);
});

test('the port check asks the door without credentials and tells answer, no answer and unknown apart', async () => {
  const { checkDbToolsPort } = await load();
  assert.deepEqual(await checkDbToolsPort({ send: async () => { throw new Error('not reached'); }, protocol: 'http:', hostname: HOST }), { kind: 'unknown', why: 'not_https' });
  const net = network(() => new Response(null, { status: 204 }));
  assert.deepEqual(await checkDbToolsPort({ send: net.send, protocol: 'https:', hostname: HOST }), { kind: 'answers' });
  assert.equal(net.sent[0].url, `https://${HOST}:1924/.celikpanel/ping`);
  assert.equal(net.sent[0].init.credentials, 'omit');
  assert.equal(net.sent[0].init.mode, 'cors');
  assert.equal(net.sent[0].init.method, 'GET');
  assert.deepEqual(await checkDbToolsPort({ send: async () => { throw new TypeError('Failed to fetch'); }, protocol: 'https:', hostname: HOST }), { kind: 'no_answer' });
  // The page's policy refused the check: not known, never "does not answer".
  const listeners = new Map();
  const events = {
    addEventListener: (type, listener) => listeners.set(type, listener),
    removeEventListener: (type) => listeners.delete(type),
  };
  const blocked = await checkDbToolsPort({
    send: async () => { listeners.get('securitypolicyviolation')({ blockedURI: `https://${HOST}:1924/.celikpanel/ping` }); throw new TypeError('blocked'); },
    protocol: 'https:', hostname: HOST, events,
  });
  assert.deepEqual(blocked, { kind: 'unknown', why: 'blocked' });
  assert.equal(listeners.size, 0);
  // IPv6 address in the address bar.
  const v6 = network(() => new Response(null, { status: 204 }));
  await checkDbToolsPort({ send: v6.send, protocol: 'https:', hostname: '[2001:db8::1]' });
  assert.equal(v6.sent[0].url, 'https://[2001:db8::1]:1924/.celikpanel/ping');
});

function walk(dir) {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    return statSync(path).isDirectory() ? walk(path) : [path];
  });
}

test('no page sends a browser to /dbtool/ on the panel origin any more; the button is the pass', () => {
  const root = fileURLToPath(new URL('../src/', import.meta.url));
  const offenders = walk(root).filter((path) => /\.(tsx?|mjs)$/.test(path) && readFileSync(path, 'utf8').includes('/dbtool/'));
  assert.deepEqual(offenders, []);
  const card = source('components/DatabaseWebTools.tsx');
  assert.match(card, /openDatabaseTool\(tool\.id, \{\s*open: \(url, target\) => window\.open\(url, target\)/);
  assert.match(card, /onClick=\{\(\) => void open\(tl\)\}/);
  assert.match(card, /rel="noopener noreferrer"/);
  // While the pass is made the button says so; a refusal stands beside it.
  assert.match(card, /loading=\{busy === tl\.id\}/);
  assert.match(card, /data-dbtool-refusal=\{tl\.id\}/);
  // No browser dialogs.
  assert.doesNotMatch(card, /\b(window\.)?(alert|confirm|prompt)\(/);
  assert.match(source('components/DomainDatabaseManager.tsx'), /import \{ DBToolsCard \} from '\.\/DatabaseWebTools';/);
});

test('the card and its words stay off the first-load path', () => {
  for (const file of ['main.tsx', 'App.tsx', 'i18n/en.ts', 'i18n/tr.ts', 'i18n/index.tsx']) {
    const text = source(file);
    assert.doesNotMatch(text, /DatabaseWebTools|dbToolsOpen|dbToolsDoor/, file);
  }
});

test('the card speaks English and Turkish for every case it shows', async () => {
  const keys = (file) => [...source(file).matchAll(/^\s+'([a-zA-Z0-9_.]+)':/gm)].map((m) => m[1]);
  const en = keys('i18n/dbToolsDoor/en.ts');
  const tr = keys('i18n/dbToolsDoor/tr.ts');
  assert.deepEqual([...tr].sort(), [...en].sort());
  const card = source('components/DatabaseWebTools.tsx');
  for (const used of card.matchAll(/'(dbtd\.[a-zA-Z0-9_.]+)'/g)) assert.ok(en.includes(used[1]), used[1]);
  // Problems now's lines of the door, with their words in both languages.
  const problems = source('components/ProblemsNow.tsx');
  const securityEn = source('i18n/screens/security/en.ts');
  const securityTr = source('i18n/screens/security/tr.ts');
  // The list of kinds the screen has words for (a line of another kind is left out).
  const kinds = problems.slice(problems.indexOf('const KINDS'), problems.indexOf('];', problems.indexOf('const KINDS')));
  for (const kind of ['dbtools_port_panel', 'dbtools_port_site', 'dbtools_port_other', 'dbtools_firewall']) {
    assert.match(kinds, new RegExp(`'${kind}'`), kind);
    for (const part of ['title', 'body', 'action']) {
      assert.match(securityEn, new RegExp(`'pnow\\.${kind}\\.${part}'`), `${kind}.${part} en`);
      assert.match(securityTr, new RegExp(`'pnow\\.${kind}\\.${part}'`), `${kind}.${part} tr`);
    }
  }
  assert.match(problems, /p\.action\.kind === 'retry_dbtools_port' \? p\.kind === 'dbtools_port_other'/);
  assert.match(problems, /p\.action\.kind === 'open_dbtools_port' \? p\.kind === 'dbtools_firewall'/);
});

// Fix round 1 after the first review (30 November 2026).
test('point 8: the card checks the port by itself once, names both causes, and says what no HTTPS means', () => {
  const card = source('components/DatabaseWebTools.tsx');
  // (a) Once, when an installed tool is shown: a ref-guarded effect, no polling.
  assert.match(card, /const checkedOnce = useRef\(false\);/);
  assert.match(card, /useEffect\(\(\) => \{\s*if \(!showsTool \|\| !listening \|\| checkedOnce\.current\) return;\s*checkedOnce\.current = true;\s*void runCheck\(\);/);
  assert.doesNotMatch(card, /setInterval|setTimeout\(\(\) => void runCheck/);
  // The answer stands beside the Open buttons, before the card's other lines; Open is not disabled by the check.
  assert.ok(card.indexOf('{anyInstalled && listening && checkLine}') > card.indexOf('data-dbtool-open={tl.id}'));
  assert.ok(card.indexOf('{anyInstalled && listening && checkLine}') < card.indexOf("say('dbtd.where'"));
  assert.doesNotMatch(card, /disabled=\{[^}]*check/);
  // (b) Both causes and who acts, EN and TR, with the tools' address as a link.
  const en = source('i18n/dbToolsDoor/en.ts');
  const tr = source('i18n/dbToolsDoor/tr.ts');
  const line = (text, key) => text.split('\n').find((l) => l.includes(`'${key}'`)) ?? '';
  assert.match(line(en, 'dbtd.check.noAnswer'), /firewall in front of the server.*TCP 1924.*accepted the panel’s certificate/);
  assert.match(line(tr, 'dbtd.check.noAnswer'), /sunucunun önündeki bir güvenlik duvarı.*TCP 1924.*sertifikasını henüz kabul etmedi/);
  assert.match(card, /href=\{`\$\{address\}\/`\} target="_blank" rel="noopener noreferrer"[\s\S]*?say\('dbtd\.check\.certLink', \{ address \}\)/);
  // (c) Without HTTPS on the panel: said as what it is, never as "still starting".
  assert.match(card, /outcome\.reason === 'off' \? say\('dbtd\.off'\)/);
  assert.match(card, /door\?\.state === 'off' &&/);
  assert.match(line(en, 'dbtd.off'), /only when the panel itself is served over HTTPS/);
  assert.match(line(tr, 'dbtd.off'), /yalnız panelin kendisi HTTPS ile sunulduğunda/);
});

test('point 4: the firewall line says when the panel did not open 1924 by itself, and the card promises no opening', () => {
  const problems = source('components/ProblemsNow.tsx');
  assert.match(problems, /problem\.kind === 'dbtools_firewall' && problem\.reason === 'not_opened'\) return 'pnow\.dbtools_firewall\.body_not_opened'/);
  assert.match(source('i18n/screens/security/en.ts'), /'pnow\.dbtools_firewall\.body_not_opened': '.*did not open it by itself/);
  assert.match(source('i18n/screens/security/tr.ts'), /'pnow\.dbtools_firewall\.body_not_opened': '.*kendiliğinden açmadı/);
  const en = source('i18n/dbToolsDoor/en.ts');
  assert.doesNotMatch(en, /opens it by itself a few minutes after its start, or press/);
  assert.match(en, /'dbtd\.fw\.notApplied': '.*only once.*only when nothing else in the firewall differs/);
});

// Second fix round after the second review (30 November 2026).
test('second round 5e: the port check runs only while the door listens; beside a held port it says nothing of a firewall or a certificate', () => {
  const card = source('components/DatabaseWebTools.tsx');
  assert.match(card, /const listening = door\?\.state === 'listening';/);
  // The check by itself: only on a listening door; and the effect waits for it.
  assert.match(card, /if \(!showsTool \|\| !listening \|\| checkedOnce\.current\) return;/);
  assert.match(card, /\}, \[showsTool, listening\]\);/);
  // Its answer and its button only while listening; the firewall line never beside a held port.
  assert.match(card, /\{anyInstalled && listening && checkLine\}/);
  assert.match(card, /\{listening && \(\s*<Button className="mt-1" loading=\{check === 'checking'\} onClick=\{\(\) => void runCheck\(\)\}/);
  assert.doesNotMatch(card, /\{anyInstalled && checkLine\}/);
  assert.match(card, /const firewallLine = isAdmin && anyInstalled && !held &&/);
  // The held line itself names no firewall and no certificate.
  const en = source('i18n/dbToolsDoor/en.ts');
  const line = (text, key) => text.split('\n').find((l) => l.includes(`'${key}'`)) ?? '';
  for (const key of ['dbtd.port.panel', 'dbtd.port.site', 'dbtd.port.other', 'dbtd.port.unchecked', 'dbtd.port.notAdmin', 'dbtd.port.uncheckedNotAdmin']) {
    assert.doesNotMatch(line(en, key), /firewall|certificate/i, key);
  }
});

test('second round 2-4: Problems now words for the unchecked site check, the port still let in and the unrecorded opening', () => {
  const problems = source('components/ProblemsNow.tsx');
  const securityEn = source('i18n/screens/security/en.ts');
  const securityTr = source('i18n/screens/security/tr.ts');
  const kinds = problems.slice(problems.indexOf('const KINDS'), problems.indexOf('];', problems.indexOf('const KINDS')));
  // Point 3: its own kind, Try again.
  assert.match(kinds, /'dbtools_port_unchecked'/);
  assert.match(problems, /p\.action\.kind === 'retry_dbtools_port' \? p\.kind === 'dbtools_port_other' \|\| p\.kind === 'dbtools_port_unchecked'/);
  for (const part of ['title', 'body', 'action']) {
    assert.match(securityEn, new RegExp(`'pnow\\.dbtools_port_unchecked\\.${part}'`));
    assert.match(securityTr, new RegExp(`'pnow\\.dbtools_port_unchecked\\.${part}'`));
  }
  assert.match(securityEn, /'pnow\.dbtools_port_unchecked\.title': '.*could not check which site uses port 1924/);
  // Point 2: on a conflict's line, one sentence and the firewall action.
  assert.match(problems, /problem\.kind\.startsWith\('dbtools_port_'\) && problem\.reason === 'firewall_open'/);
  assert.match(problems, /onClick=\{\(\) => void dbToolsPort\(problem, 'firewall'\)\}/);
  for (const text of [securityEn, securityTr]) {
    assert.match(text, /'pnow\.dbtools\.firewallOpen': '[^.]*1924[^']*'/);
    assert.match(text, /'pnow\.dbtools\.firewallClose': '/);
  }
  // Point 4b: the unrecorded opening has its own words.
  assert.match(problems, /problem\.kind === 'dbtools_firewall' && problem\.reason === 'not_recorded'\) return 'pnow\.dbtools_firewall\.body_not_recorded'/);
  assert.match(securityEn, /'pnow\.dbtools_firewall\.body_not_recorded': '.*could not record that it opened the port/);
  assert.match(securityTr, /'pnow\.dbtools_firewall\.body_not_recorded': '.*açtığını kaydedemedi/);
  // The card: the unchecked cause has its own line and Try again.
  const card = source('components/DatabaseWebTools.tsx');
  assert.match(card, /door\?\.cause === 'unchecked' \? \(\s*<>\s*<p>\{say\('dbtd\.port\.unchecked'\)\}<\/p>/);
});
