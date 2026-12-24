// Bag 1 (16 December 2026): the first setup of ONE server keeping its own DNS
// never shows pair content and never a sentence with an empty name. The
// sentences are chosen where the topology is known (lib/serverSetupGuidance,
// the step names, the registrar card), not hidden by the screen.
// Tek sunucu kurulumu cift icerigi ve bos adli cumle gostermez.
import assert from 'node:assert/strict';
import test from 'node:test';
import { setupExecutionGuidance, setupStepKindKey } from '../src/lib/serverSetupGuidance.ts';
import { readFileSync } from 'node:fs';
import ts from 'typescript';
import { enScreens as baseEn, trScreens as baseTr } from './locale-catalogue.mjs';
import { enSetupDNS } from '../src/i18n/setupDNS/en.ts';
import { trSetupDNS } from '../src/i18n/setupDNS/tr.ts';

// serverSetupOperation imports './serverSetup' without an extension: compiled as the runtime tests do.
const compile = path => ts.transpileModule(readFileSync(new URL(path, import.meta.url), 'utf8'), { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText;
const dataURL = text => `data:text/javascript;base64,${Buffer.from(text).toString('base64')}`;
const setupURL = dataURL(compile('../src/lib/serverSetup.ts'));
const serverWordsURL = dataURL(compile('../src/lib/serverWords.ts'));
const { decodeSetupExecution } = await import(dataURL(compile('../src/lib/serverSetupOperation.ts').replace("from './serverSetup'", `from '${setupURL}'`).replace("from './serverWords'", `from '${serverWordsURL}'`)));
const en = { ...baseEn, ...enSetupDNS };
const tr = { ...baseTr, ...trSetupDNS };
const one = (extra = {}) => ({ dns_mode: 'local', dns_role: 'primary', dns_engine: 'bind', local_nameserver: 'ns1.example.com', local_ip: '192.0.2.10', peer_nameserver: '', peer_ip: '',
    panel_domain: 'panel.example.com', mail_hostname: 'mail.example.com', dns_hosting_management: '', dns_topology: 'standalone', second_nameserver: 'ns2.example.com', ...extra });
const run = (extra = {}) => ({ status: 'waiting', phase: 'dns_readiness', steps: [{ id: 'dns', kind: 'dns_readiness', target: 'local', status: 'running' }], context: one(), ...extra });
const infra = { zone: 'example.com', expected_digest: 'x', records: [{ name: 'example.com', type: 'NS', content: 'ns1.example.com', ttl: 3600, action: 'add' }] };
const pairKeys = ['setup.guide.primary', 'setup.guide.secondary', 'setup.guide.startSecondary', 'setup.guide.startPrimary', 'setup.guide.pairUnverified', 'setup.guide.pairChecks',
    'setup.guide.nativeDNS', 'setup.guide.accessDNSPrepared', 'setup.guide.accessDNSChecks', 'setup.guide.infrastructureDNSWaiting', 'setup.guide.infrastructureDNSPeer'];
const fill = (catalogue, item) => catalogue[item.key].replace(/\{(\w+)\}/g, (_, name) => item.values?.[name] ?? `{${name}}`);
const cases = {
    dns: run({ status: 'running', phase: 'dns', steps: [{ id: 'dns', kind: 'dns', target: 'local', status: 'running' }] }),
    dnsReadiness: run(),
    accessDNS: run({ phase: 'access_dns', steps: [{ id: 'a', kind: 'access_dns', target: 'panel.example.com', qualifier: '192.0.2.10', status: 'running' }], context: one({ infrastructure_dns: infra }) }),
    infrastructureDNS: run({ phase: 'infrastructure_dns', steps: [{ id: 'i', kind: 'infrastructure_dns', target: 'example.com', status: 'running' }], context: one({ infrastructure_dns: infra }) }),
    verification: run({ phase: 'verification', steps: [{ id: 'verify', kind: 'verify', target: 'web', status: 'running' }], checks: [{ id: 'dns', state: 'action_required', code: 'dns_required' }] }),
};

test('one server keeping its own DNS reads no pair sentence and no empty name, in English and Turkish', () => {
    for (const [name, execution] of Object.entries(cases)) {
        const guide = setupExecutionGuidance(execution);
        const items = [...guide.messages, ...guide.details];
        const keys = items.map(item => item.key);
        assert.ok(!keys.some(key => pairKeys.includes(key)), `${name}: ${keys.join(', ')}`);
        for (const item of items) {
            for (const [variable, value] of Object.entries(item.values || {})) assert.ok(typeof value === 'string' && value.trim() !== '', `${name}: ${item.key} has an empty {${variable}}`);
            for (const catalogue of [en, tr]) {
                const said = fill(catalogue, item);
                assert.ok(!/\{\w+\}/.test(said), `${name}: ${item.key} leaves a placeholder: ${said}`);
                assert.ok(!/\(\s*\)|\band\s*,|\bve\s*,/.test(said), `${name}: ${item.key} carries an empty name: ${said}`);
            }
            const english = fill(en, item);
            assert.ok(!/backup DNS server[’']s DNS setup|paired server|both your servers|DNS pair/i.test(english), `${name}: ${english}`);
        }
    }
    const dns = setupExecutionGuidance(cases.dnsReadiness);
    assert.deepEqual(dns.messages.map(item => item.key), ['setup.guide.standalone', 'setup.guide.standaloneRegistrar', 'setup.guide.standaloneUnverified']);
    assert.deepEqual(dns.messages[0].values, { local: 'ns1.example.com', second: 'ns2.example.com', localIP: '192.0.2.10' });
    const access = setupExecutionGuidance(cases.accessDNS);
    assert.deepEqual(access.messages.find(item => item.key === 'setup.guide.accessDNSPreparedStandalone')?.values, { zone: 'example.com', first: 'ns1.example.com', second: 'ns2.example.com', ip: '192.0.2.10' });
});

test('a pair keeps its own sentences', () => {
    const pair = { ...one({ peer_nameserver: 'ns2.example.com', peer_ip: '192.0.2.20' }) };
    delete pair.dns_topology; delete pair.second_nameserver;
    const keys = setupExecutionGuidance(run({ context: pair })).messages.map(item => item.key);
    assert.ok(keys.includes('setup.guide.primary') && keys.includes('setup.guide.startSecondary') && keys.includes('setup.guide.pairUnverified'));
});

test('the readiness step of one server is named for what it checks', () => {
    assert.equal(setupStepKindKey('dns_readiness', true), 'setup.kind.dns_readiness.standalone');
    assert.equal(setupStepKindKey('dns_readiness', false), 'setup.kind.dns_readiness');
    assert.equal(setupStepKindKey('panel_certificate', true), 'setup.kind.panel_certificate');
    assert.ok(!/pair|çift/i.test(en['setup.kind.dns_readiness.standalone'] + tr['setup.kind.dns_readiness.standalone']));
});

test('a one-server topology outside the contract is dropped and the run is kept', () => {
    const base = { id: 'a'.repeat(32), request_id: 'b'.repeat(32), plan_id: 'c'.repeat(32), status: 'waiting', phase: 'dns_readiness', steps: [{ id: 'd', kind: 'dns_readiness', target: 'local', status: 'running' }] };
    assert.equal(decodeSetupExecution({ ...base, context: one() }).context.dns_topology, 'standalone');
    for (const bad of [{ dns_topology: 'paired' }, { second_nameserver: '' }, { second_nameserver: 7 }]) {
        const decoded = decodeSetupExecution({ ...base, context: one(bad) });
        assert.ok(decoded && decoded.context && decoded.context.dns_topology === undefined && decoded.context.second_nameserver === undefined, JSON.stringify(bad));
    }
});

test('every one-server sentence exists in English and Turkish with the same names', () => {
    const added = ['setup.guide.standalone', 'setup.guide.standaloneRegistrar', 'setup.guide.standaloneUnverified', 'setup.guide.standaloneChecks', 'setup.guide.accessDNSPreparedStandalone',
        'setup.guide.infrastructureDNSWaitingStandalone', 'setup.infrastructure.delegationStandalone', 'setup.kind.dns_readiness.standalone', 'setup.v4.item.answersThis',
        'setup.v4.standalone.laterTitle', 'setup.v4.standalone.laterWhy', 'setup.v4.standalone.alreadyWhy', 'setup.v4.standalone.doneWhy', 'setup.v4.standalone.nsHelp',
        'setup.v5.dns.standalone.ns1', 'setup.v5.dns.standalone.ns2', 'setup.v5.dns.standalone.choice'];
    for (const key of added) {
        assert.equal(typeof en[key], 'string', key);
        assert.equal(typeof tr[key], 'string', key);
        assert.deepEqual((en[key].match(/\{\w+\}/g) || []).sort(), (tr[key].match(/\{\w+\}/g) || []).sort(), key);
        // "There is no backup DNS server" is a true one-server sentence; what may not appear is pair work.
        assert.ok(!/backup DNS server must|backup DNS server[’']s|paired server|both your servers|DNS pair|once both servers|yedek DNS sunucusunun|eşleşen sunucu|iki sunucunuz|DNS çifti|ikisi de hazır/i.test(en[key] + tr[key]), key);
    }
});
