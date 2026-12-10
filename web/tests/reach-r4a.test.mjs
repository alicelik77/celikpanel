import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enReachScreens } from '../src/i18n/screens/reach/en.ts';
import { trReachScreens } from '../src/i18n/screens/reach/tr.ts';
import { enReachLinesScreens } from '../src/i18n/screens/reachLines/en.ts';
import { trReachLinesScreens } from '../src/i18n/screens/reachLines/tr.ts';
import { enReachAdminScreens } from '../src/i18n/screens/reachAdmin/en.ts';
import { trReachAdminScreens } from '../src/i18n/screens/reachAdmin/tr.ts';
import { enReachMoreScreens } from '../src/i18n/screens/reachMore/en.ts';
import { trReachMoreScreens } from '../src/i18n/screens/reachMore/tr.ts';
import { enReachWordsScreens } from '../src/i18n/screens/reachWords/en.ts';
import { trReachWordsScreens } from '../src/i18n/screens/reachWords/tr.ts';
import { enReachAnswersScreens } from '../src/i18n/screens/reachAnswers/en.ts';
import { trReachAnswersScreens } from '../src/i18n/screens/reachAnswers/tr.ts';

// R4a (2 Dec 2026): what websites may reach on their own server. Every line
// the panel makes of the reach table is one this screen shows, with its
// words, who acts and its Try again; the two languages say the same; the
// owner's entries on the site card are only read.
//
// Erişim tablosu: panelin her satırı ekranda sözleriyle ve Tekrar dene ile
// görünür; iki dil aynı şeyi söyler.

// The three parts together ("reachLines" holds the lines the fix round added, "reachAdmin" the
// administrator lines of the second boundary review, "reachMore" the lines of the fifth fix round,
// "reachWords" those the seventh fix round moved or added, "reachAnswers" the answers of the ninth).
const en = { ...enReachScreens, ...enReachLinesScreens, ...enReachAdminScreens, ...enReachMoreScreens, ...enReachWordsScreens, ...enReachAnswersScreens };
const tr = { ...trReachScreens, ...trReachLinesScreens, ...trReachAdminScreens, ...trReachMoreScreens, ...trReachWordsScreens, ...trReachAnswersScreens };
// Lines that only tell: no press. (A site listening on ports not its own has its Open the site when
// the panel knows the site, so it has words for a press and may also come without one.)
const TELL = ['reach_owner_entry_unused', 'reach_seen', 'reach_seen_more', 'reach_seen_scan', 'reach_syncookies_always', 'reach_low_port_start', 'reach_seen_full', 'reach_local_range_low'];

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const placeholders = (text) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

test('the part has the same keys and the same values in both languages', () => {
  assert.deepEqual(Object.keys(trReachScreens).sort(), Object.keys(enReachScreens).sort());
  assert.deepEqual(Object.keys(trReachLinesScreens).sort(), Object.keys(enReachLinesScreens).sort());
  assert.deepEqual(Object.keys(trReachAdminScreens).sort(), Object.keys(enReachAdminScreens).sort());
  for (const key of Object.keys(enReachLinesScreens)) assert.ok(!(key in enReachScreens), `${key} is in both parts`);
  for (const key of Object.keys(enReachAdminScreens)) assert.ok(!(key in enReachScreens) && !(key in enReachLinesScreens), `${key} is in two parts`);
  assert.deepEqual(Object.keys(trReachMoreScreens).sort(), Object.keys(enReachMoreScreens).sort());
  for (const key of Object.keys(enReachMoreScreens)) {
    assert.ok(!(key in enReachScreens) && !(key in enReachLinesScreens) && !(key in enReachAdminScreens), `${key} is in two parts`);
  }
  assert.deepEqual(Object.keys(trReachWordsScreens).sort(), Object.keys(enReachWordsScreens).sort());
  for (const key of Object.keys(enReachWordsScreens)) {
    assert.ok(!(key in enReachScreens) && !(key in enReachLinesScreens) && !(key in enReachAdminScreens) && !(key in enReachMoreScreens), `${key} is in two parts`);
  }
  assert.deepEqual(Object.keys(trReachAnswersScreens).sort(), Object.keys(enReachAnswersScreens).sort());
  for (const key of Object.keys(enReachAnswersScreens)) {
    assert.ok([enReachScreens, enReachLinesScreens, enReachAdminScreens, enReachMoreScreens, enReachWordsScreens].every((part) => !(key in part)), `${key} is in two parts`);
  }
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
      : ['reach_turned_off', 'reach_off_loaded'].includes(kind) ? ['body', 'body_removed', 'body_masked']
      : kind === 'reach_seen' ? ['title_dropped', 'mail', 'refused', 'dropped', 'owner_reach', 'owner_listen', 'leaves', 'leaves_dropped', 'title_unlisted', 'unlisted', 'leaves_unlisted',
        ...['closed', 'closed_cache', 'closed_never', 'site', 'service', 'account', 'nothing', 'unproven'].map((k) => `kind_${k}`)] : ['body'];
    const parts = ['title', ...bodies, ...(TELL.includes(kind) ? [] : ['action'])];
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
  // Fix round 9 (lab D4): both presses carry the pressed line's key.
  assert.match(screen, /body: JSON\.stringify\(turnOn \? \{ turn_on: true, key: problem\.key \} : \{ key: problem\.key \}\)/);
  assert.match(read('../../cmd/panel/site_reach.go'), /TurnOn bool\s+`json:"turn_on"`\n\s+Key\s+string `json:"key"`/);
  assert.doesNotMatch(screen, /window\.(confirm|alert)\(/);
});

test('the site card only reads the owner’s entries', () => {
  const card = read('../src/components/SiteLimitsCard.tsx');
  const part = card.slice(card.indexOf('data-site-limits-reach=""'), card.indexOf('slim.move.busy'));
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
  // Round 5c (M-c): the way off deletes the table even when the guard's timer file is already gone, so the two
  // commands are joined by ";", never "&&" - on the screen and in the alert mail (reachOffCommand).
  const off = 'sudo systemctl disable --now celikpanel-reach-guard.timer; sudo nft delete table inet celikpanel_reach';
  for (const key of ['pnow.reach_off_loaded.body', 'pnow.reach_off_loaded.body_removed']) {
    assert.ok(en[key].endsWith(off) && tr[key].endsWith(off), key);
  }
  assert.ok(read('../../cmd/panel/site_reach.go').includes(`reachOffCommand = "${off}"`));
  for (const [key, text] of Object.entries({ ...en, ...tr })) {
    assert.ok(!text.includes('celikpanel-reach-guard.timer && sudo nft delete'), key);
  }
});

test('a table that is gone promises the guard’s reload only while its timer is on (third fix round, N-M8)', () => {
  assert.ok(en['pnow.reach_missing.body'].includes('within a minute'));
  const key = 'pnow.reach_missing.body_noguard';
  assert.ok(!en[key].includes('within a minute') && !tr[key].includes('bir dakika içinde'), key);
  assert.ok(en[key].includes('is not turned on on this server') && tr[key].includes('bu sunucuda açık değil'), key);
  assert.match(read('../src/components/ProblemsNow.tsx'), /problem\.kind === 'reach_missing' && problem\.name === 'guard_off'\) return 'pnow\.reach_missing\.body_noguard'/);
  assert.match(read('../../cmd/panel/site_reach.go'), /if state\.GuardOff != "" \{\s*guard = "guard_off"/);
});

test('a masked unit or timer has its own words: the command that unmasks, the press does nothing (third fix round, N-M6)', () => {
  for (const kind of ['reach_turned_off', 'reach_off_loaded']) {
    const key = `pnow.${kind}.body_masked`;
    assert.ok(en[key].includes('sudo systemctl unmask {domain}') && tr[key].includes('sudo systemctl unmask {domain}'), key);
    assert.ok(en[key].includes('it does nothing until') && tr[key].includes('hiçbir şey yapmaz'), key);
  }
  const screen = read('../src/components/ProblemsNow.tsx');
  assert.match(screen, /problem\.name === 'masked'\) return `pnow\.\$\{problem\.kind\}\.body_masked`/);
  // The Agent names the state and what is masked; the panel passes the names as the line's subject.
  assert.match(read('../../internal/transport/reach.go'), /ReachOffMasked = "masked"/);
  assert.match(read('../../cmd/panel/site_reach.go'), /add\("reach_turned_off", "server_owner", strings\.Join\(state\.Masked, " "\), state\.OffReason, turnOn\)/);
});

test('per site and port, what the table refused: the way on per case in words, nothing to copy, never pressed (review L-B2; second boundary review B-1; fourth fix round N3)', () => {
  const screen = read('../src/components/ProblemsNow.tsx');
  const body = screen.slice(screen.indexOf('function ReachSeenBody'), screen.indexOf('export function ProblemsNow'));
  // No Copy text and no command built from what the table saw, for any kind (fourth fix round, N3).
  assert.doesNotMatch(body, /CopyCommand|owner_allow|owner_listen \{|add element|sudo|nft -f|offer/);
  assert.doesNotMatch(screen, /CopyCommand|problem\.offer|offer\?: boolean/);
  assert.match(body, /const ownersEntry = problem\.reason !== 'closed' && problem\.reason !== 'closed_cache' && problem\.reason !== 'closed_never' && problem\.reason !== 'unproven';/);
  // Round 5c (S-A3): the closed kinds are the agent's and the panel's (one Go source); the screen keeps no port list.
  // Fix round 9 (lab W1): the shared cache is the panel's kind 'closed_cache'.
  assert.match(screen, /const REACH_PORT_KINDS: readonly string\[\] = \['closed', 'closed_cache', 'closed_never', 'site', 'service', 'account', 'nothing', 'unproven'\];/);
  assert.match(read('../../internal/transport/reach.go'), /ReachPortClosedNever = "closed_never"/);
  assert.match(read('../../cmd/panel/site_reach.go'), /case sitesandbox\.ReachNeverOpenable\(port\.Port, panelPort\(\)\):\s*kind = transport\.ReachPortClosedNever/);
  assert.doesNotMatch(body, /6379|11211|8891/);
  assert.match(body, /t\(dropped \? 'pnow\.reach_seen\.owner_listen' : 'pnow\.reach_seen\.owner_reach', vars\)/);
  assert.doesNotMatch(body, /onClick|fetch\(|<Button|\.join\(|\.map\(/);
  for (const lang of [en, tr]) {
    for (const key of ['pnow.reach_seen.owner_reach', 'pnow.reach_seen.owner_listen']) {
      // The site's account number as text, the owner's file named; no command.
      assert.ok(lang[key].includes('{account}') && lang[key].includes('{file}') && !/sudo|nft|add element|owner_/.test(lang[key]), key);
    }
    for (const key of ['allow', 'listen', 'line', 'load']) assert.equal(lang[`pnow.reach_seen.${key}`], undefined, `pnow.reach_seen.${key} is gone`);
    // The kind "nothing" says what it is: a snapshot of TCP listeners.
    assert.ok(lang['pnow.reach_seen.kind_nothing'].includes('TCP') && lang['pnow.reach_seen.kind_nothing'].includes('UDP'));
    // Round 5b: a closed port is not closed to every website for good: the server's owner opens it
    // to a site by an entry for that site's account in the owner's file; no command.
    const closed = lang['pnow.reach_seen.kind_closed'];
    assert.ok(closed.includes('{file}') && !/every website|bütün web/.test(closed) && !/sudo|nft|add element|owner_/.test(closed), 'kind_closed');
    // Round 5c (S-A3): a closed port nothing opens says so, and promises no entry for it.
    const never = lang['pnow.reach_seen.kind_closed_never'];
    assert.ok(never.includes(lang === en ? 'nothing opens it to a site' : 'hiçbir şey açmaz') && !/sudo|nft|add element|owner_/.test(never), 'kind_closed_never');
    assert.ok(!never.includes(lang === en ? 'only the server’s owner can open it' : 'yalnız sunucunun sahibi'), 'kind_closed_never');
    // Round 5d (M7, S2): a service websites must not reach, FTP named among them; never "trusts programs".
    assert.ok(never.includes(lang === en ? 'that websites must not reach' : 'sitelerin ulaşmaması gereken') && never.includes('FTP') && !/trusts|güvenen/.test(never), 'kind_closed_never (M7)');
    assert.ok(!closed.includes('FTP'), 'kind_closed: FTP is never openable (S2)');
    // M-j: the unlisted line points to the "nearly full" line, never to suspending this site.
    const unlisted = lang['pnow.reach_seen.unlisted'];
    assert.ok(!/suspend|askıya/.test(unlisted) && (lang === en ? unlisted.includes('nearly full') : unlisted.includes('dolmak üzere')), 'unlisted');
    // The site card's owner_any line: never the closed ports.
    assert.ok(lang['slim.reach.ownerAny'].includes(lang === en ? 'except the ports CelikPanel keeps closed to websites' : 'web sitelerine kapalı tuttuğu portlar dışında'), 'slim.reach.ownerAny');
  }
  // M-a: Valkey's "what" says what Redis's says: a site reaches it once the server's owner lets it in.
  const help = read('../src/help/serviceHelp.ts');
  const valkey = help.slice(help.indexOf("'valkey': {"), help.indexOf("'valkey': {") + 4000);
  assert.ok(valkey.includes('once the server\\\'s owner lets that site in') && valkey.includes('sunucunun sahibi o siteyi içeri aldıktan sonra'), 'valkey');
  // The panel offers nothing: no offer logic is left.
  const panel = read('../../cmd/panel/site_reach.go');
  assert.doesNotMatch(panel, /reachSeenOffer|Offer:/);
  assert.doesNotMatch(read('../../cmd/panel/monitoring_problems.go'), /json:"offer/);
  assert.match(panel, /const reachScanPorts = 10/);
  assert.match(screen, /const REACH_TELL: readonly string\[\] = \['reach_owner_entry_unused', 'reach_seen', 'reach_seen_more', 'reach_seen_scan', 'reach_syncookies_always', 'reach_wide_listen', 'reach_low_port_start', 'reach_seen_full', 'reach_local_range_low'\]/);
  // Fifth fix round (S-2): the local range line carries only numbers of the product's list and the
  // kernel's file, says CelikPanel does not change kernel settings, and is shown only with them.
  for (const lang of [en, tr]) {
    const body = lang['pnow.reach_local_range_low.body'];
    assert.deepEqual(placeholders(body), ['list', 'other', 'value']);
    assert.ok(body.includes(lang === en ? 'CelikPanel does not change kernel settings' : 'CelikPanel çekirdek ayarlarını değiştirmez'));
    assert.ok(body.includes('net.ipv4.ip_local_port_range="32768 60999"') && body.includes(lang === en ? 'five and a half minutes' : 'beş buçuk dakika'));
  }
  assert.match(screen, /p\.kind !== 'reach_local_range_low' \|\| \(isPort\(p\.value\) && isPorts\(p\.ports\)/);
  assert.match(read('../../cmd/panel/site_reach.go'), /Name: strconv\.Itoa\(sitesandbox\.ReachHighestFixedClosed\(\)\)/);
  // Second boundary review S-5, S-6: a site's wide listening comes with its count and ports, a lowered
  // start with the setting's value below 1024; anything else is not shown.
  assert.match(screen, /p\.kind !== 'reach_wide_listen' \|\| \(p\.value > 0 && isPorts\(p\.ports\)\)/);
  assert.match(screen, /p\.kind !== 'reach_low_port_start' \|\| \(Number\.isInteger\(p\.value\) && p\.value >= 0 && p\.value < 1024\)/);
  for (const lang of [en, tr]) {
    assert.ok(lang['pnow.reach_wide_listen.body'].startsWith(lang === en ? 'The first ten: {list}.' : 'İlk onu: {list}.'));
    // Fourth fix round m5, N5, m3: what holds toward programs of this server; what a squatter can
    // receive at tcp_syncookies 2; the cost between the owner's change and the table written again.
    assert.ok(lang['pnow.reach_wide_listen.body'].includes(lang === en ? 'Programs of this server cannot connect to them there' : 'Bu sunucudaki programlar orada onlara bağlanamaz'));
    assert.ok(!/Nobody can connect|kimse bağlanamaz/.test(lang['pnow.reach_wide_listen.body']));
    const cookies = lang['pnow.reach_syncookies_always.body'];
    assert.ok(cookies.includes(lang === en ? 'can receive what a program of this server sends first on that port' : 'o porta ilk gönderdiğini'), 'N5');
    assert.ok(cookies.includes(lang === en ? 'five and a half minutes' : 'beş buçuk dakika'), 'm3');
    assert.ok(lang['pnow.reach_low_port_start.body'].includes('sudo sysctl -w net.ipv4.ip_unprivileged_port_start=1024'));
    assert.ok(lang['pnow.reach_web_account.body'].includes(lang === en ? '“Run under the site’s own user”' : '“Sitenin kendi kullanıcısıyla çalıştır”'));
  }
  // At most 20 lines, then one more (cmd/panel/site_reach.go).
  assert.match(read('../../cmd/panel/site_reach.go'), /const reachSeenLines = 20/);
  for (const key of ['pnow.reach_seen.mail', 'pnow.reach_seen.leaves']) assert.ok(en[key].includes(key.endsWith('mail') ? '587' : '24'), key);
  // Fifth fix round (M-3): the answers' one exception and the cost to websites at tcp_syncookies 2; the
  // wide listening's tcp_syncookies 2 case; a dropped-answers line that leaves when the listener stops.
  for (const lang of [en, tr]) {
    const cookies = lang['pnow.reach_syncookies_always.body'];
    assert.ok(cookies.includes(lang === en ? 'except toward a local client whose own port number happens to be one of that site’s ports or an entry the owner opened' : 'yalnız kendi port numarası rastlantıyla o sitenin portlarından biri ya da sahibin açtığı bir kayıt olan yerel bir istemciye gidenler dışında'));
    assert.ok(cookies.includes(lang === en ? 'and websites’ own programs behind the web server answered with an error' : 'web sunucusunun arkasındaki sitelerin kendi programları hatayla yanıt verdi'));
    assert.ok(lang['pnow.reach_wide_listen.body'].includes('net.ipv4.tcp_syncookies'));
    // Fix round 9 (lab W2): said only on a line about a program's answers (leaves_dropped).
    assert.ok(lang['pnow.reach_seen.leaves_dropped'].includes('32768'));
    assert.ok(!lang['pnow.reach_seen.leaves'].includes('32768'));
  }
});

test('the cache servers’ help says websites cannot reach them, and programs outside websites reach them as before (fifth fix round, M-8)', () => {
  const help = read('../src/help/serviceHelp.ts');
  const entry = (name) => help.slice(help.indexOf(`    '${name}': {`), help.indexOf('\n    },\n', help.indexOf(`    '${name}': {`)));
  for (const [name, port] of [['redis', '6379'], ['memcached', '11211'], ['valkey', '6379']]) {
    const text = entry(name);
    const en = text.slice(text.indexOf('en: {'));
    const tr = text.slice(0, text.indexOf('en: {'));
    assert.ok(en.includes('Websites on this server cannot reach it: it asks for no password, so every site could read and change every site\\\'s data.'), `${name} en tip`);
    assert.ok(en.includes('Programs you run on this server outside websites reach it as before'), `${name} en outside`);
    assert.ok(tr.includes('Bu sunucudaki web siteleri ona ulaşamaz: parola sormaz'), `${name} tr tip`);
    assert.ok(tr.includes('Web sitelerinin dışında bu sunucuda çalıştırdığınız programlar ona eskisi gibi'), `${name} tr outside`);
    assert.ok(en.includes(port) && tr.includes(port), `${name} port`);
    // Round 5b: the owner's exact entry opens it to one site; the tip and the "cannot connect"
    // entry name the owner's file (as reach.cache does) and what letting a site in means.
    assert.ok(en.includes('The server\\\'s owner can open it to one site with an entry for that site\\\'s account in the owner\\\'s file (/etc/celikpanel-reach/allow.nft); every site let in can read and change what the others keep there, so let in only sites of one customer you trust.'), `${name} en owner`);
    assert.ok(tr.includes('Sunucunun sahibi, sahibin dosyasına (/etc/celikpanel-reach/allow.nft) o sitenin hesabı için bir kayıt ekleyerek onu bir siteye açabilir; içeri alınan her site ötekilerin orada tuttuğunu okuyup değiştirebilir'), `${name} tr owner`);
    for (const half of [en, tr]) assert.equal(half.split('/etc/celikpanel-reach/allow.nft').length - 1, 2, `${name}: the tip and the "cannot connect" entry`);
    // No tip tells a website's application to point at the cache any more.
    assert.doesNotMatch(text, /Apps (on this server )?reach it at 127\.0\.0\.1|has to be pointed at it|uygulamalar ona 127\.0\.0\.1|uygulamanın önbellek ayarında/i, name);
  }
});

test('the customer reads only the port-25 block, in plain words (review L-B2 (c), L-M9)', () => {
  const card = read('../src/components/SiteLimitsCard.tsx');
  // Third fix round (N-B1): the block is its own part, outside the administrator's (rendered in
  // reach-mail-card-r4a-mounted.test.mjs for a customer, a customer of a PHP-only site and the administrator).
  const block = card.slice(card.indexOf('function ReachMailBlock'), card.indexOf('function AdminPart'));
  assert.ok(block.includes('slim.reachMail.body') && block.includes('data-site-limits-reach-mail'));
  assert.doesNotMatch(block, /onClick|fetch\(|<Button|admin/);
  const admin = card.slice(card.indexOf('function AdminPart'), card.indexOf('export async function moveSiteIntoLimits'));
  assert.doesNotMatch(admin, /reach_mail|ReachMailBlock/, 'never only in the administrator’s part');
  // Everything a customer may read: no path, no table, no command, no other port.
  for (const key of ['slim.reachMail.title', 'slim.reachMail.body', 'svcapps.reason.reach_entry', 'nodesandbox.why.reach_entry', 'runtime.reason.reach_entry', 'err.APP_REACH_ENTRY', 'err.APP_REACH_ENTRY.held', 'err.RUNTIME_APP.reach_entry']) {
    for (const words of [en, tr]) {
      const text = words[key];
      if (text === undefined) continue;
      assert.doesNotMatch(text, /\/|nft|sudo|systemctl|celikpanel_reach|reach table|erişim tablosu|6379|11211/i, key);
    }
  }
  assert.match(read('../../cmd/panel/site_limits_view.go'), /view\.ReachMail = siteReachMailRefused\(site\.Domain\)/);
  assert.match(read('../src/lib/siteLimits.ts'), /reach_mail: body\.reach_mail === true/);
});

test('the dropped answers fit whoever connected, a program here or a client from outside (N-M10)', () => {
  assert.match(en['pnow.reach_seen.dropped'], /a program of this server, or a client from outside/);
  assert.match(tr['pnow.reach_seen.dropped'], /bu sunucudaki bir program ya da .*dışarıdan bir istemci/);
  for (const words of [en, tr]) assert.deepEqual(placeholders(words['pnow.reach_seen.dropped']), []);
});

test('a refused new website ends with asking the server’s administrator, no journal (fourth fix round)', () => {
  assert.match(en['err.REACH_SITE_REFUSED'], /ask the server’s administrator\.$/);
  assert.match(tr['err.REACH_SITE_REFUSED'], /sunucunun yöneticisine başvurun\.$/);
  for (const words of [en, tr]) assert.doesNotMatch(words['err.REACH_SITE_REFUSED'], /journal|günlü|\/|nft|sudo/);
});

test('an uploaded program’s refused Start or Restart is worded; the Agent’s English is the administrator’s only', () => {
  // The Start and Restart refusal (and its progress window) reads err.RUNTIME_APP.<reason>; without
  // a sentence the Agent's English would be the text for everyone.
  for (const words of [en, tr]) {
    assert.equal(typeof words['err.RUNTIME_APP.reach_entry'], 'string');
    assert.deepEqual(placeholders(words['err.RUNTIME_APP.reach_entry']), []);
  }
  assert.ok(!read('../src/lib/runtimeApps.ts').match(/RUNTIME_DETAIL_REASONS[^;]*'reach_entry'/), 'its server sentence is never shown beside the words');
  // A failed deploy's reach_entry is a system reason: the output is shown to the administrator only.
  assert.match(read('../../cmd/panel/runtime_apps_words.go'), /"app_folder_unreadable": true, "reach_entry": true,\n\}/);
});

test('a Node.js site’s refused Start is translated, held port named, holder never (fourth fix round, N-M7)', () => {
  for (const words of [en, tr]) {
    assert.deepEqual(placeholders(words['err.APP_REACH_ENTRY']), []);
    assert.deepEqual(placeholders(words['err.APP_REACH_ENTRY.held']), ['port']);
  }
  // The panel answers the code the screen's coded-refusal reader turns into these words.
  assert.match(read('../../cmd/panel/hosting_handlers.go'), /const errCodeAppReachEntry = "APP_REACH_ENTRY"/);
  assert.match(read('../../cmd/panel/hosting_handlers.go'), /body\.Reason = "held"/);
  assert.match(read('../src/components/HostingTypePanel.tsx'), /app\/\$\{action\}`, \{ method: 'POST' \}\);\n\s+if \(!res\) return;\n\s+if \(!res\.ok\) showToast\('error', apiErrorText\(await readApiError\(res\), t\)\);/);
});

test('a Node.js site’s hosting save refused by its program’s port is worded: what happened, who acts, save again (9 Dec 2026)', async () => {
  const { apiErrorText, refusalText } = await import('../src/lib/apiError.ts');
  // The message the panel keeps for an earlier screen (cmd/panel/hosting_transition.go).
  const english = 'the hosting change could not be activated; the previous configuration was restored';
  for (const [words, again] of [[en, /save again\.$/], [tr, /yeniden kaydedin\.$/]]) {
    const say = (key, vars) => (words[key] === undefined ? key : words[key].replace(/\{(\w+)\}/g, (all, name) => (vars?.[name] ?? all)));
    assert.deepEqual(placeholders(words['err.HOSTING_REACH_ENTRY']), []);
    assert.deepEqual(placeholders(words['err.HOSTING_REACH_ENTRY.held']), ['port']);
    for (const key of ['err.HOSTING_REACH_ENTRY', 'err.HOSTING_REACH_ENTRY.held']) {
      assert.match(words[key], again, key);
      assert.doesNotMatch(words[key], /\/|nft|sudo|systemctl|reach table|erişim tablosu/i, key);
    }
    const plain = { status: 409, code: 'HOSTING_REACH_ENTRY', message: english };
    const held = { ...plain, reason: 'held', vars: { port: '3200' } };
    // The toast and the progress window's reason: the words, never the English beside them.
    assert.equal(apiErrorText(plain, say), words['err.HOSTING_REACH_ENTRY']);
    assert.equal(refusalText(plain, say, 'common.error'), words['err.HOSTING_REACH_ENTRY']);
    assert.equal(apiErrorText(held, say), words['err.HOSTING_REACH_ENTRY.held'].replace('{port}', '3200'));
    assert.ok(!refusalText(held, say, 'common.error').includes(english));
  }
  assert.match(en['err.HOSTING_REACH_ENTRY'], /previous setting remains in force[\s\S]*administrator sees why in Monitoring/);
  assert.match(tr['err.HOSTING_REACH_ENTRY'], /önceki ayar geçerli kaldı[\s\S]*yöneticisi nedenini İzleme’de görür/);
  // The panel answers the code only when the previous configuration was restored.
  const transition = read('../../cmd/panel/hosting_transition.go');
  assert.match(read('../../cmd/panel/hosting_handlers.go'), /const errCodeHostingReachEntry = "HOSTING_REACH_ENTRY"/);
  assert.match(transition, /case errors\.Is\(err, errHostingActivation\) && errors\.As\(err, &reachRefused\):/);
  assert.match(read('../src/components/HostingTypePanel.tsx'), /ended\.outcome = 'refused';\n\s+showToast\('error', apiErrorText\(await readApiError\(res\), t\)\);/);
});
