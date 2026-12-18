import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { apiErrorText } from '../src/lib/apiError.ts';
import { decodeDNSEngineSnapshot, dnsEngineFollowUpRecheckDelayMs } from '../src/lib/dnsEngineContract.ts';
import { dnsEngineEn, dnsEngineTr } from '../src/i18n/dnsEngine.ts';
import { enDnsOverviewScreens } from '../src/i18n/screens/dnsOverview/en.ts';
import { trDnsOverviewScreens } from '../src/i18n/screens/dnsOverview/tr.ts';

// Lab of 17 December 2026: a DNS server change committed while the package
// manager was busy; its firewall step waited, the card said nothing about it,
// and a new change answered 500. The card now says what is true, and the
// refusal of a new change names the reason (cmd/panel dns_engine_follow_up.go).

const internal = /post[-_ ]commit|marker|FOLLOW_UP|request_id|\{\w+\}/;

function snapshot(extra) {
  return {
    revision: 3, engine_epoch: 1, active_engine: 'pdns', state: 'ready', topology: 'standalone',
    dnssec_zone_count: 0, zone_count: 0, pending_zone_count: 0,
    engines: [
      { id: 'pdns', status: 'active', installed: true, running: true, managed: true },
      { id: 'bind', status: 'available', installed: false, running: false, managed: false },
    ],
    ...extra,
  };
}

test('the snapshot carries the pending last step; an older Panel without it still decodes', () => {
  const base = decodeDNSEngineSnapshot(snapshot({}));
  assert.notEqual(base, null);
  assert.equal(base.follow_up, undefined);
  const waiting = decodeDNSEngineSnapshot(snapshot({ follow_up: { waits_for_server: true, next_check_at: '2026-12-18T00:00:00Z' } }));
  assert.deepEqual(waiting.follow_up, { waits_for_server: true, next_check_at: '2026-12-18T00:00:00Z' });
  const malformed = decodeDNSEngineSnapshot(snapshot({ follow_up: { waits_for_server: 'yes' } }));
  assert.equal(malformed.follow_up, undefined);
});

test('the card says the change is done, what waits, who acts and how it resumes (EN/TR)', () => {
  assert.match(dnsEngineEn['dnsEngine.followUp.waits'], /change is done/);
  assert.match(dnsEngineEn['dnsEngine.followUp.waits'], /package manager/);
  assert.match(dnsEngineEn['dnsEngine.followUp.waits'], /Nobody needs to act/);
  assert.match(dnsEngineEn['dnsEngine.followUp.waits'], /by itself once the server is free/);
  assert.match(dnsEngineEn['dnsEngine.followUp.waits'], new RegExp(dnsEngineEn['dnsEngine.refresh']));
  assert.match(dnsEngineEn['dnsEngine.followUp.pending'], /Who acts: the server’s administrator/);
  assert.match(dnsEngineEn['dnsEngine.followUp.pending'], new RegExp(dnsEngineEn['dnsEngine.refresh']));
  assert.match(dnsEngineTr['dnsEngine.followUp.waits'], /tamamlandı/);
  assert.match(dnsEngineTr['dnsEngine.followUp.waits'], /paket yöneticisi/);
  assert.match(dnsEngineTr['dnsEngine.followUp.waits'], /kendiliğinden bitirir/);
  assert.match(dnsEngineTr['dnsEngine.followUp.waits'], new RegExp(dnsEngineTr['dnsEngine.refresh']));
  assert.match(dnsEngineTr['dnsEngine.followUp.pending'], /Kim yapar: sunucunun yöneticisi/);
  assert.match(dnsEngineTr['dnsEngine.followUp.pending'], new RegExp(dnsEngineTr['dnsEngine.refresh']));
  for (const key of ['dnsEngine.followUp.waits', 'dnsEngine.followUp.pending', 'dnsEngine.followUp.refused']) {
    assert.doesNotMatch(dnsEngineEn[key], internal, key);
    assert.doesNotMatch(dnsEngineTr[key], internal, key);
  }
});

test('the card shows the notice and treats the refusal as nothing started', () => {
  const card = readFileSync(new URL('../src/components/DNSEngineCard.tsx', import.meta.url), 'utf8');
  assert.match(card, /snapshot\.follow_up\.waits_for_server \? 'dnsEngine\.followUp\.waits' : 'dnsEngine\.followUp\.pending'/);
  assert.match(card, /apiError\.code === 'DNS_ENGINE_FOLLOW_UP_PENDING'/);
  assert.match(card, /const prePersistRefusal = \(!apiError\.code \|\| followUpPending\)/);
});

// Review of PR #489, C3: the notice goes away by itself. While it is shown
// the card reads the state again (a GET only) at a calm, bounded interval.
// Mutation: removing the card's re-read effect fails the source check; a
// delay that ignores next_check_at fails the timing check.
test('while the last step is pending the card reads the state again by itself, a GET only', () => {
  const now = Date.parse('2026-12-18T00:00:00Z');
  assert.equal(dnsEngineFollowUpRecheckDelayMs({ waits_for_server: false }, now), 30_000);
  assert.equal(dnsEngineFollowUpRecheckDelayMs({ waits_for_server: true, next_check_at: '2026-12-18T00:01:00Z' }, now), 65_000);
  assert.equal(dnsEngineFollowUpRecheckDelayMs({ waits_for_server: true, next_check_at: '2026-12-17T23:00:00Z' }, now), 10_000);
  assert.equal(dnsEngineFollowUpRecheckDelayMs({ waits_for_server: true, next_check_at: '2026-12-18T01:00:00Z' }, now), 300_000);
  assert.equal(dnsEngineFollowUpRecheckDelayMs({ waits_for_server: true, next_check_at: 'soon' }, now), 30_000);

  const card = readFileSync(new URL('../src/components/DNSEngineCard.tsx', import.meta.url), 'utf8');
  const effect = card.match(/const followUp = snapshot\?\.follow_up;[\s\S]*?\}, \[followUp, changeFollowed, loadError, refresh\]\);/);
  assert.ok(effect, 'the card re-reads the state while the notice is shown');
  assert.match(effect[0], /if \(!followUp \|\| changeFollowed\) return;/);
  assert.match(effect[0], /const changeFollowed = operationGuard !== null;/);
  assert.match(effect[0], /dnsEngineFollowUpRecheckDelayMs\(followUp, Date\.now\(\)\)/);
  assert.match(effect[0], /void refresh\(\)/);
  assert.match(effect[0], /return \(\) => clearTimeout\(timer\);/);
  // A read only: never the reconcile POST, never the switch.
  assert.doesNotMatch(effect[0], /reconcileAndRefresh|submitDNSEngineSwitch|fetch\(/);
  assert.match(card, /method: 'GET',\s*cache: 'no-store',/);
});

// Review of PR #489, S2: the waiting words are true for an adopted PowerDNS
// too, whose last step is its zones, not the firewall.
test('the pending step is named for a new DNS server and for a taken-over PowerDNS (EN/TR)', () => {
  for (const key of ['dnsEngine.followUp.waits', 'dnsEngine.followUp.pending']) {
    assert.match(dnsEngineEn[key], /firewall/, key);
    assert.match(dnsEngineEn[key], /taken-over PowerDNS/, key);
    assert.match(dnsEngineTr[key], /güvenlik duvarında/, key);
    assert.match(dnsEngineTr[key], /devralınan PowerDNS/, key);
  }
});

test('PowerDNS serving something CelikPanel did not publish is named in both languages', () => {
  const key = 'err.DNS_ENGINE_CHANGE_NOT_COMMITTED.pdns_authority_outside_manifest';
  const error = { code: 'DNS_ENGINE_CHANGE_NOT_COMMITTED', reason: 'pdns_authority_outside_manifest', message: 'server words' };
  const tEn = (k) => enDnsOverviewScreens[k] ?? k;
  const tTr = (k) => trDnsOverviewScreens[k] ?? k;
  assert.equal(apiErrorText(error, tEn), enDnsOverviewScreens[key]);
  assert.equal(apiErrorText(error, tTr), trDnsOverviewScreens[key]);
  assert.match(enDnsOverviewScreens[key], /did not publish/);
  assert.match(enDnsOverviewScreens[key], /starts the same change again/);
  assert.match(trDnsOverviewScreens[key], /yayımlamadığı/);
  assert.match(trDnsOverviewScreens[key], /yeniden başlatır/);
  assert.doesNotMatch(enDnsOverviewScreens[key], /Refresh state/);
});
