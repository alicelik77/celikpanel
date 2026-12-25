import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { englishScreens, turkishScreens } from './locale-catalogue.mjs';

// Who renews a website certificate and what the administrator does (D-040,
// D-024): a certificate the operating system's certbot renews names its
// reason, then the concrete next action, then how it resumes; one an earlier
// release issued says that only the running Panel renews it and how to move
// it; unknown is never a problem.
const source = readFileSync(new URL('../src/lib/sslRenewal.ts', import.meta.url), 'utf8');
const compiled = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;
const { renewalGuidance, renewalLabelKey, isRenewalProblem, nativeRenewalState, withRenewalStatus } = await import('data:text/javascript;base64,' + Buffer.from(compiled).toString('base64'));

const native = (state, extra = {}) => ({
  type: 'letsencrypt', renewal_status: '', renewal_owner: 'operating_system',
  renewal: { state, lineage_name: 'celikpanel-site-42-00112233445566778899aabb', scheduler: { name: 'certbot.timer', enabled: true, active: true, known: true }, ...extra },
});

const states = ['scheduled', 'renewed', 'failed', 'overdue', 'expired', 'scheduler_missing', 'disabled', 'deploy_incomplete',
  'hook_missing', 'hook_changed', 'owner_configured', 'lineage_missing', 'unknown'];

test('every OS renewal state has a label, a reason and, when it needs someone, an action, in both languages', () => {
  for (const state of states) {
    const cert = native(state, { last_failed: { at: '2026-10-30T00:00:00Z', detail: 'connection refused' } });
    const label = renewalLabelKey(cert);
    const guide = renewalGuidance(cert);
    assert.equal(label, `ssl.renewal.os.${state}`);
    assert.equal(guide.reasonKey, `ssl.renewalGuide.${state === 'renewed' ? 'renewed' : state}`);
    assert.equal(Boolean(guide.actionKey), isRenewalProblem(state), state);
    for (const [locale, catalogue] of [['en', englishScreens], ['tr', turkishScreens]]) {
      assert.ok(catalogue.includes(`'${label}':`), `${locale} ${label}`);
      if (guide.tone !== 'ok') assert.ok(catalogue.includes(`'${guide.reasonKey}':`), `${locale} ${guide.reasonKey}`);
      if (guide.actionKey) assert.ok(catalogue.includes(`'${guide.actionKey}':`), `${locale} ${guide.actionKey}`);
    }
  }
  // certbot's own words are the administrator's, in the closed details.
  assert.equal(renewalGuidance(native('failed', { last_failed: { at: '', detail: 'connection refused' } })).detail, 'connection refused');
  assert.equal(renewalGuidance(native('overdue', { renew_after: '2026-10-01T00:00:00Z' })).params.date, '2026-10-01');
});

test('a renewal mail could not load has its own sentence and next step', () => {
  const guide = renewalGuidance(native('deploy_incomplete', { last_deploy: { completed_at: '', nginx: 'reloaded', mail: 'postmap_failed', dovecot: 'reloaded' } }));
  assert.equal(guide.reasonKey, 'ssl.renewalGuide.deploy_incomplete_mail');
  assert.equal(guide.params.mail, 'postmap_failed');
  for (const catalogue of [englishScreens, turkishScreens]) {
    assert.ok(catalogue.includes(`'${guide.reasonKey}':`) && catalogue.includes(`'${guide.actionKey}':`));
  }
  assert.equal(renewalGuidance(native('deploy_incomplete', { last_deploy: { completed_at: '', nginx: 'config_test_failed', mail: 'not_used' } })).reasonKey, 'ssl.renewalGuide.deploy_incomplete');
});

test('unknown is not a problem and an unreadable state concludes nothing', () => {
  assert.equal(isRenewalProblem('unknown'), false);
  const guide = renewalGuidance({ type: 'letsencrypt', renewal_status: 'os_failed', renewal_owner: 'operating_system', renewal_read_error: 'x' });
  // The last recorded state is still shown, not replaced by "unknown".
  assert.equal(nativeRenewalState({ type: 'letsencrypt', renewal_status: 'os_failed', renewal_owner: 'operating_system' }), 'failed');
  assert.equal(guide.reasonKey, 'ssl.renewalGuide.failed');
  const unread = renewalGuidance({ type: 'letsencrypt', renewal_status: '', renewal_owner: 'operating_system', renewal_read_error: 'x' });
  assert.equal(unread.reasonKey, 'ssl.renewalGuide.unknown');
  assert.equal(unread.actionKey, undefined);
});

test('a certificate of an earlier release says only the running Panel renews it and how to move it', () => {
  const guide = renewalGuidance({ type: 'letsencrypt', renewal_status: 'renewed', renewal_owner: 'panel' });
  assert.equal(guide.reasonKey, 'ssl.renewalGuide.panel');
  assert.equal(guide.actionKey, 'ssl.renewalGuide.panel.action');
  assert.equal(renewalLabelKey({ type: 'letsencrypt', renewal_status: 'renewed', renewal_owner: 'panel' }), null);
  assert.equal(renewalGuidance({ type: 'custom', renewal_status: '' }), null);
});

test('a certificate of an earlier release that the Panel moves by itself says so, and a failed move says why', () => {
  const automatic = renewalGuidance({ type: 'letsencrypt', renewal_status: 'renewed', renewal_owner: 'panel', legacy_move: 'automatic' });
  assert.equal(automatic.reasonKey, 'ssl.renewalGuide.panel');
  assert.equal(automatic.actionKey, 'ssl.renewalGuide.panel.automatic');
  assert.equal(automatic.resumeKey, 'ssl.renewalGuide.panel_move.resume');
  // An authority that needs EAB credentials keeps the Reissue sentence.
  assert.equal(renewalGuidance({ type: 'letsencrypt', renewal_status: '', renewal_owner: 'panel', legacy_move: 'reissue' }).actionKey,
    'ssl.renewalGuide.panel.action');
  for (const kind of ['validation', 'authority_unreachable', 'rate_limited', 'timeout', 'tool', 'other', 'something-new']) {
    const guide = renewalGuidance({ type: 'letsencrypt', renewal_status: `move_failed_${kind}`, renewal_owner: 'panel', legacy_move: 'automatic' });
    const want = kind === 'something-new' ? 'other' : kind;
    assert.equal(guide.tone, 'warning');
    assert.equal(guide.reasonKey, `ssl.renewalGuide.panel_move_failed.${want}`);
    for (const catalogue of [englishScreens, turkishScreens]) {
      for (const key of [guide.reasonKey, guide.actionKey, guide.resumeKey, 'ssl.renewal.moveFailed', 'ssl.renewalGuide.panel.automatic']) {
        assert.ok(catalogue.includes(`'${key}':`), key);
      }
    }
  }
});

test('the next actions are concrete, and commands and server paths are only the administrator\'s closed details', () => {
  const sentence = (catalogue, key) => {
    const match = catalogue.match(new RegExp(`'${key.replace(/\./g, '\\.')}': '([^']*)'`));
    assert.ok(match, key);
    return match[1];
  };
  assert.match(sentence(englishScreens, 'ssl.renewalGuide.who'), /server administrator/);
  assert.match(sentence(turkishScreens, 'ssl.renewalGuide.who'), /sunucu yöneticisi/);
  for (const catalogue of [englishScreens, turkishScreens]) {
    assert.match(sentence(catalogue, 'dashboard.certRenewalProblem'), /\{domain\}/);
    // alpha.134 lab run 6: no open sentence of the renewal box carries a
    // command or a server path (a customer read /etc/letsencrypt/renewal/…).
    for (const match of catalogue.matchAll(/'(ssl\.renewalGuide\.[^']+)': '([^']*)'/g)) {
      if (match[1] === 'ssl.renewalGuide.file') continue;
      assert.doesNotMatch(match[2], /sudo |systemctl|journalctl|postmap|\/etc\/|\/var\//, `${match[1]} carries a command or a path`);
    }
  }
  const lineage = 'celikpanel-site-42-00112233445566778899aabb';
  assert.deepEqual(renewalGuidance(native('failed')).commands, [`sudo certbot renew --cert-name ${lineage}`]);
  assert.equal(renewalGuidance(native('failed')).file, '/var/log/letsencrypt/letsencrypt.log');
  assert.deepEqual(renewalGuidance(native('scheduler_missing')).commands, ['sudo systemctl enable --now certbot.timer']);
  assert.deepEqual(renewalGuidance(native('deploy_incomplete', { last_deploy: { completed_at: '', nginx: 'config_test_failed' } })).commands, ['sudo nginx -t', 'sudo systemctl reload nginx']);
  assert.equal(renewalGuidance(native('disabled')).file, `/etc/letsencrypt/renewal/${lineage}.conf`);
  // A reader who is not the administrator: what they can do here, if anything.
  assert.equal(renewalGuidance(native('disabled')).selfKey, 'ssl.renewalGuide.disabled.self');
  assert.equal(renewalGuidance(native('lineage_missing')).selfKey, 'ssl.renewalGuide.lineage_missing.action');
  assert.equal(renewalGuidance(native('scheduler_missing')).selfKey, undefined);
  assert.equal(renewalGuidance({ type: 'letsencrypt', renewal_status: '', renewal_owner: 'panel' }).pageAction, true);
});

// The server leaves an empty renewal_status out. An uploaded certificate has
// an empty one: its Security section said "This section could not be loaded".
test('a certificate whose answer has no renewal_status reads as one with an empty status', () => {
  const uploaded = withRenewalStatus({ type: 'custom', status: 'active' });
  assert.equal(uploaded.renewal_status, '');
  assert.equal(uploaded.status, 'active');
  assert.equal(renewalGuidance(uploaded), null);
  assert.equal(renewalLabelKey(uploaded), null);
  for (const owner of ['panel', 'operating_system']) {
    const issued = withRenewalStatus({ type: 'letsencrypt', renewal_owner: owner });
    assert.doesNotThrow(() => renewalGuidance(issued));
    assert.doesNotThrow(() => renewalLabelKey(issued));
  }
  assert.equal(withRenewalStatus({ type: 'letsencrypt', renewal_status: 'os_failed' }).renewal_status, 'os_failed');
  const source = readFileSync(new URL('../src/components/DomainSSLSettings.tsx', import.meta.url), 'utf8');
  assert.match(source, /certificate: withRenewalStatus\(body\.certificate\)/);
});
