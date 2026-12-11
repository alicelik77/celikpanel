// 8 Dec 2026 (fix round 10 Dec 2026): the VPN's filter. The VPN page says in
// one plain sentence what a device reaches, and only while the filter is in
// place now; the administrator's Problems now lines say what is not limited,
// why, who acts, the line to add when it is known (and nothing about one
// when it is not), the technical detail marked as such, and that the line
// leaves by itself once the limit is running and in the file; both
// languages, in their own parts.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { enVpnFilterScreens as en } from '../src/i18n/screens/vpnFilter/en.ts';
import { trVpnFilterScreens as tr } from '../src/i18n/screens/vpnFilter/tr.ts';
import { enVpnFilterLinesScreens as enLines } from '../src/i18n/screens/vpnFilterLines/en.ts';
import { trVpnFilterLinesScreens as trLines } from '../src/i18n/screens/vpnFilterLines/tr.ts';
import { vpnReachShown } from '../src/lib/vpnReach.ts';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const placeholders = (text) => [...text.matchAll(/\{([a-z]+)\}/g)].map((m) => m[1]).sort();
const kinds = ['vpn_forward_owner_changed', 'vpn_forward_removed', 'vpn_forward_failed', 'vpn_forward_unloaded', 'vpn_forward_unknown'];

test('the two languages have the same keys and the same placeholders', () => {
  assert.deepEqual(Object.keys(tr).sort(), Object.keys(en).sort());
  assert.deepEqual(Object.keys(trLines).sort(), Object.keys(enLines).sort());
  for (const key of Object.keys(enLines)) assert.deepEqual(placeholders(trLines[key]), placeholders(enLines[key]), key);
});

test('the VPN page shows the sentence only while the filter is in place now', () => {
  assert.equal(vpnReachShown({ configured: true, forward_filter: 'on' }), true);
  assert.equal(vpnReachShown({ configured: true, forward_filter: 'off' }), false, 'not in place');
  assert.equal(vpnReachShown({ configured: true }), false, 'an earlier panel that does not say');
  assert.equal(vpnReachShown({ configured: false, forward_filter: 'on' }), false, 'no VPN');
  assert.equal(vpnReachShown(null), false, 'no status yet');
  const page = read('../src/components/VPNPage.tsx');
  assert.match(page, /\{vpnReachShown\(status\) && <p[^>]*>\{t\('vpn\.reach'\)\}<\/p>\}/, 'the page gates the sentence');
  assert.equal((page.match(/t\('vpn\.reach'\)/g) ?? []).length, 1, 'the sentence appears once');
});

test('the sentence says in plain words what a device reaches', () => {
  // Second fix round: the words the review set, exactly.
  assert.equal(en['vpn.reach'], 'The VPN carries your devices’ traffic to the internet. Through it your devices cannot reach this server’s private network, the cloud provider’s metadata service or other accounts’ VPN devices. This server’s own websites and mail stay reachable.');
  assert.equal(tr['vpn.reach'], 'VPN, cihazlarınızın trafiğini internete taşır. Cihazlarınız bu bağlantı üzerinden bu sunucunun özel ağına, bulut sağlayıcısının meta veri hizmetine ve başka hesapların VPN cihazlarına ulaşamaz. Bu sunucunun kendi web sitelerine ve postasına ulaşılmaya devam edilir.');
  // No English or technical fragment in the Turkish sentence.
  assert.ok(!/[a-z]+\.[a-z]+|\d+\.\d+|nft|wg0|WireGuard|private|internet traffic/i.test(tr['vpn.reach'].replaceAll('VPN', '')), tr['vpn.reach']);
});

test('every line says who acts, offers the line only when it has it, and leaves by itself', () => {
  for (const words of [enLines, trLines]) {
    for (const kind of kinds) for (const part of ['title', 'body', 'action']) assert.ok(words[`pnow.${kind}.${part}`], `${kind}.${part}`);
    for (const key of Object.keys(words)) {
      const text = words[key];
      if (key.endsWith('_noline') || key.endsWith('body_restarting') || key.endsWith('body_permissions') || key.endsWith('body_live') || key.endsWith('body_record')) {
        assert.ok(!text.includes('{domain}'), `${key} offers no line`);
      }
      if (text.includes('{domain}')) {
        assert.match(text, /\/etc\/wireguard\/wg0\.conf/, key);
        assert.match(text, /sudo systemctl restart wg-quick@wg0/, key);
        assert.match(text, /PostUp/, key);
        assert.match(text, /masquerade/, key);
      }
    }
  }
  for (const kind of ['vpn_forward_owner_changed', 'vpn_forward_failed', 'vpn_forward_unknown']) {
    assert.ok(enLines[`pnow.${kind}.body_noline`] && trLines[`pnow.${kind}.body_noline`], `${kind} has words without the line`);
  }
  // The line goes after CelikPanel's real line, which holds masquerade (and
  // does not end in it), and a restart is said as what it does.
  for (const key of Object.keys(enLines).filter((k) => enLines[k].includes('{domain}'))) {
    assert.match(enLines[key], /PostUp line that holds masquerade/, key);
    assert.match(trLines[key], /masquerade içeren PostUp satırının hemen arkasına/, key);
    assert.match(enLines[key], /lose the tunnel for a few seconds and reconnect by themselves/, key);
    assert.match(trLines[key], /tüneli birkaç saniye kesilir ve cihazlar kendiliğinden yeniden bağlanır/, key);
    assert.match(enLines[key], /goes away by itself once the limit is both running and in the file/, key);
  }
  assert.match(enLines['pnow.vpn_forward_owner_changed.body'], /^\{other\} was changed on the server, so CelikPanel did not change it/);
  assert.match(enLines['pnow.vpn_forward_owner_changed.body'], /server owner/);
  assert.match(enLines['pnow.vpn_forward_owner_changed.body_permissions'], /permissions/);
  assert.match(enLines['pnow.vpn_forward_removed.body'], /does not put it back/);
  assert.match(enLines['pnow.vpn_forward_failed.body'], /keeps running and no device was disconnected/);
  assert.match(enLines['pnow.vpn_forward_failed.body_restarting'], /result is not known yet/);
  assert.match(enLines['pnow.vpn_forward_unloaded.body'], /no longer loaded/);
  assert.ok(!/changed/.test(enLines['pnow.vpn_forward_unloaded.body']), 'rules no longer loaded are not called an owner’s change');
  assert.match(enLines['pnow.vpn_forward_unknown.body'], /next panel start tries again/);
  // Second fix round: the owner's live change says who decides, that a
  // restart (by the administrator) puts CelikPanel's rules back and discards
  // the change, and that CelikPanel restarts and rewrites nothing; the record
  // that cannot be read says that nothing was changed and who acts.
  assert.match(enLines['pnow.vpn_forward_owner_changed.body_live'], /The server owner decides/);
  assert.match(enLines['pnow.vpn_forward_owner_changed.body_live'], /sudo systemctl restart wg-quick@wg0: this discards the change/);
  assert.match(enLines['pnow.vpn_forward_owner_changed.body_live'], /CelikPanel restarts nothing and rewrites nothing/);
  assert.match(trLines['pnow.vpn_forward_owner_changed.body_live'], /Kararı sunucunun sahibi verir/);
  assert.match(trLines['pnow.vpn_forward_owner_changed.body_live'], /CelikPanel hiçbir şeyi yeniden başlatmaz ve yeniden yazmaz/);
  assert.match(enLines['pnow.vpn_forward_owner_changed.title_live'], /running rules were changed/);
  assert.match(enLines['pnow.vpn_forward_unknown.body_record'], /changed nothing/);
  assert.match(enLines['pnow.vpn_forward_unknown.body_record'], /The administrator/);
  assert.match(enLines['pnow.vpn_forward_unknown.body_record'], /\{detail\}$/);
  assert.match(enLines['pnow.vpn_forward.reason.record'], /record of the limit’s line/);
  // {other} is words in the reader's language; the detail is marked as such.
  for (const key of ['pnow.vpn_forward.part.config', 'pnow.vpn_forward.part.table', 'pnow.vpn_forward.reason.apply']) {
    assert.ok(!/nft list/.test(enLines[key]) && !/nft list/.test(trLines[key]), key);
  }
  assert.match(enLines['pnow.vpn_forward.detail'], /^ Technical detail, for the administrator: \{detail\}$/);
  assert.match(trLines['pnow.vpn_forward.detail'], /^ Yönetici için teknik ayrıntı: \{detail\}$/);
  const list = read('../src/components/ProblemsNow.tsx').match(/const KINDS: readonly ProblemKind\[\] = \[([\s\S]*?)\];/);
  for (const kind of kinds) assert.ok(list && list[1].includes(`'${kind}'`), `${kind} is listed`);
  assert.match(read('../src/i18n/screenParts.ts'), /screens\/vpnFilterLines\/tr/, 'the part is loaded');
});

test('the body and the words of a line follow its part', () => {
  const source = read('../src/components/ProblemsNow.tsx');
  const body = /export function problemBodyKey[\s\S]*?\n}\n/.exec(source)?.[0] ?? '';
  // eslint-disable-next-line no-new-func
  const problemBodyKey = new Function('MAIL_SIGNING_STATES', `return ${body.replace(/^export function problemBodyKey\(problem[^)]*\): TranslationKey/, 'function (problem)').replace(/ as TranslationKey/g, '')}`)([]);
  const line = 'PreUp = nft …';
  assert.equal(problemBodyKey({ kind: 'vpn_forward_owner_changed', reason: 'config', subject: line }), 'pnow.vpn_forward_owner_changed.body');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_owner_changed', reason: 'config' }), 'pnow.vpn_forward_owner_changed.body_noline');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_owner_changed', reason: 'permissions', subject: line }), 'pnow.vpn_forward_owner_changed.body_permissions');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_failed', reason: 'read' }), 'pnow.vpn_forward_failed.body_noline');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_failed', reason: 'restarting', subject: line }), 'pnow.vpn_forward_failed.body_restarting');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_unknown' }), 'pnow.vpn_forward_unknown.body_noline');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_unloaded' }), 'pnow.vpn_forward_unloaded.body');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_removed', subject: line }), 'pnow.vpn_forward_removed.body');
  // Second fix round: the live change and the unreadable record, with or without a line.
  assert.equal(problemBodyKey({ kind: 'vpn_forward_owner_changed', reason: 'live' }), 'pnow.vpn_forward_owner_changed.body_live');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_owner_changed', reason: 'live', subject: line }), 'pnow.vpn_forward_owner_changed.body_live');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_unknown', reason: 'record', subject: line, name: 'the record … could not be read' }), 'pnow.vpn_forward_unknown.body_record');
  assert.equal(problemBodyKey({ kind: 'vpn_forward_unknown', reason: 'record' }), 'pnow.vpn_forward_unknown.body_record');
  const title = /export function problemTitleKey[\s\S]*?\n}\n/.exec(source)?.[0] ?? '';
  assert.match(title, /problem\.kind === 'vpn_forward_owner_changed' && problem\.reason === 'live'\) return 'pnow\.vpn_forward_owner_changed\.title_live'/);
  const vars = /export function vpnForwardVars[\s\S]*?\n}\n/.exec(source)?.[0] ?? '';
  // eslint-disable-next-line no-new-func
  const vpnForwardVars = new Function('VPN_FORWARD_PARTS', 'VPN_FORWARD_REASONS', `return ${vars
    .replace(/^export function vpnForwardVars\([\s\S]*?\): \{ other: string; detail: string \} \{/, 'function (problem, t) {')
    .replace(/ as TranslationKey/g, '')}`)(['config', 'table'], ['read', 'interface', 'table', 'apply', 'verify', 'write', 'record']);
  assert.match(source, /const VPN_FORWARD_REASONS = \['read', 'interface', 'table', 'apply', 'verify', 'write', 'record'\];/);
  const t = (key, values) => (key === 'pnow.vpn_forward.detail' ? enLines[key].replace('{detail}', values.detail) : enLines[key]);
  assert.deepEqual(vpnForwardVars({ kind: 'vpn_forward_owner_changed', reason: 'table', name: 'nft list table inet celikpanel_vpn' }, t),
    { other: 'The VPN’s table of rules on the server', detail: ' Technical detail, for the administrator: nft list table inet celikpanel_vpn' });
  assert.deepEqual(vpnForwardVars({ kind: 'vpn_forward_failed', reason: 'write' }, t), { other: 'the VPN’s configuration file could not be written', detail: '' });
  assert.equal(vpnForwardVars({ kind: 'vpn_forward_failed', reason: 'from a newer agent' }, t).other, 'the reason was not recorded');
  assert.match(vpnForwardVars({ kind: 'vpn_forward_failed', reason: 'record', name: 'the record could not be written' }, t).other, /record of the limit’s line/);
});
