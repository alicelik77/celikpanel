// Bag 1 (16 December 2026): the certificate stop names its real cause. "Point
// this name to this server" is said only where the name really does not reach
// this server; the authority unreachable, its refusal (with its reason) and an
// unknown cause each have their own sentence (D-024).
// Sertifika duraklamasi gercek nedenini soyler.
import assert from 'node:assert/strict';
import test from 'node:test';
import { setupCertificateCause, setupExecutionGuidance } from '../src/lib/serverSetupGuidance.ts';
import { enScreens as en, trScreens as tr } from './locale-catalogue.mjs';

const context = { dns_mode: 'local', dns_role: 'primary', dns_engine: 'bind', local_nameserver: 'ns1.example.com', local_ip: '203.0.113.10', peer_nameserver: '', peer_ip: '',
    panel_domain: 'panel.example.com', mail_hostname: 'mail.example.com', dns_hosting_management: '', access_dns_ip: '203.0.113.10' };
const stopped = (kind, code) => ({ status: 'failed', phase: kind, error: { code, message: 'private agent text' }, steps: [{ id: 'c', kind, target: 'x', status: 'failed' }], context });
const keys = guide => [...guide.messages, ...guide.details].map(item => item.key);

test('each coded cause has its own sentence, and only a name that does not reach this server is told to point here', () => {
    const cases = [
        ['server_setup_certificate_name_unresolved', 'setup.guide.certificate.unresolved', { domain: 'panel.example.com', ip: '203.0.113.10' }],
        ['server_setup_certificate_challenge_failed:198.51.100.7', 'setup.guide.certificate.elsewhere', { domain: 'panel.example.com', seen: '198.51.100.7', ip: '203.0.113.10' }],
        ['server_setup_certificate_challenge_failed:203.0.113.10', 'setup.guide.certificate.port80', { domain: 'panel.example.com', ip: '203.0.113.10' }],
        // An IPv6 address the authority reached is not compared with an IPv4 one.
        ['server_setup_certificate_challenge_failed:2001:db8::7', 'setup.guide.certificate.challenge', { domain: 'panel.example.com' }],
        ['server_setup_certificate_challenge_failed', 'setup.guide.certificate.challenge', { domain: 'panel.example.com' }],
        ['server_setup_certificate_authority_unreachable', 'setup.guide.certificate.unreachable', { domain: 'panel.example.com' }],
        ['server_setup_certificate_authority_refused:rate_limited', 'setup.guide.certificate.refused.rate_limited', { domain: 'panel.example.com' }],
        ['server_setup_certificate_authority_refused:caa', 'setup.guide.certificate.refused.caa', { domain: 'panel.example.com' }],
        ['server_setup_certificate_authority_refused:rejected_name', 'setup.guide.certificate.refused.rejected_name', { domain: 'panel.example.com' }],
        ['server_setup_certificate_authority_refused:contact', 'setup.guide.certificate.refused.contact', { domain: 'panel.example.com' }],
        ['server_setup_certificate_authority_refused', 'setup.guide.certificate.refused.other', { domain: 'panel.example.com' }],
        ['server_setup_certificate_authority_refused:something_new', 'setup.guide.certificate.refused.other', { domain: 'panel.example.com' }],
        ['panel_certificate_issue_failed', 'setup.guide.certificate.unknown', { domain: 'panel.example.com' }],
    ];
    for (const [code, key, values] of cases) {
        assert.deepEqual(setupCertificateCause(code, 'panel.example.com', '203.0.113.10'), { key, values }, code);
        const guide = setupExecutionGuidance(stopped('panel_certificate', code));
        assert.ok(keys(guide).includes(key), `${code}: ${keys(guide).join(', ')}`);
        assert.ok(!keys(guide).includes('setup.guide.certificateDNS'), `${code} told the owner to point the name here`);
    }
    // The same IPv6 address as this server's: the check failed here.
    assert.equal(setupCertificateCause('server_setup_certificate_challenge_failed:2001:db8::10', 'panel.example.com', '203.0.113.10', '2001:DB8::10').key, 'setup.guide.certificate.port80');
    assert.equal(setupCertificateCause('server_setup_certificate_challenge_failed:2001:db8::7', 'panel.example.com', '203.0.113.10', '2001:db8::10').key, 'setup.guide.certificate.elsewhere');
    // Not a certificate code: no certificate sentence.
    assert.equal(setupCertificateCause('server_setup_firewall_failed', 'panel.example.com', '203.0.113.10'), null);
});

test('the mail certificate names the mail name, and an uncoded stop is said as not known', () => {
    const coded = setupExecutionGuidance(stopped('mail_certificate', 'server_setup_certificate_name_unresolved'));
    assert.equal(coded.messages.find(item => item.key === 'setup.guide.certificate.unresolved').values.domain, 'mail.example.com');
    const uncoded = setupExecutionGuidance(stopped('mail_certificate', 'server_setup_step_failed'));
    assert.ok(keys(uncoded).includes('setup.guide.certificate.unknown') && !keys(uncoded).includes('setup.guide.certificateDNS'));
});

test('a running request and a clock stop never guess a DNS cause', () => {
    const running = setupExecutionGuidance({ status: 'running', phase: 'panel_certificate', steps: [{ id: 'c', kind: 'panel_certificate', target: 'x', status: 'running' }], context });
    assert.deepEqual(running.messages.map(item => item.key), ['setup.guide.certificateRequesting']);
    const clock = setupExecutionGuidance(stopped('panel_certificate', 'server_setup_certificate_clock_skew'));
    assert.ok(!keys(clock).some(key => key === 'setup.guide.certificateDNS' || key.startsWith('setup.guide.certificate.')), keys(clock).join(', '));
});

test('every certificate cause sentence exists in English and Turkish with the same names', () => {
    const added = Object.keys(en).filter(key => key.startsWith('setup.guide.certificate.') || key === 'setup.guide.certificateRequesting');
    assert.equal(added.length, 12);
    for (const key of added) {
        assert.equal(typeof tr[key], 'string', key);
        assert.deepEqual((en[key].match(/\{\w+\}/g) || []).sort(), (tr[key].match(/\{\w+\}/g) || []).sort(), key);
        assert.ok(!/point this name to this server/i.test(en[key]), key);
    }
});
