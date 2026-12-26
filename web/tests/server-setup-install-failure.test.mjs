import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { setupExecutionGuidance } from '../src/lib/serverSetupGuidance.ts';
import { enScreens } from './locale-catalogue.mjs';
import { trScreens } from './locale-catalogue.mjs';

// upd1 finding P2: a failed component install must name the component, what
// stopped, the host's own line, who acts and how setup continues (D-024).
const dataURL = text => `data:text/javascript;base64,${Buffer.from(text).toString('base64')}`;
const compile = path => ts.transpileModule(readFileSync(new URL(path, import.meta.url), 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
}).outputText;
const setupURL = dataURL(compile('../src/lib/serverSetup.ts'));
const serverWordsURL = dataURL(compile('../src/lib/serverWords.ts'));
const operations = await import(dataURL(compile('../src/lib/serverSetupOperation.ts').replace("from './serverSetup'", `from '${setupURL}'`).replace("from './serverWords'", `from '${serverWordsURL}'`)));

const id = c => c.repeat(32);
const steps = [
    { id: '04-service', kind: 'service', target: 'mariadb', status: 'succeeded' },
    { id: '05-mail_profile', kind: 'mail_profile', target: 'webmail', status: 'failed' },
    { id: '06-service', kind: 'service', target: 'certbot', status: 'pending' },
];
const failed = error => ({ id: id('a'), request_id: id('b'), plan_id: id('c'), status: 'failed', phase: '05-mail_profile', steps,
    error: { code: 'service_install_failed', message: 'The service could not be installed and verified.', ...error } });
const keys = guidance => guidance.messages.map(item => item.key);
const render = (catalog, item) => Object.entries(item.values || {}).reduce((text, [name, value]) => text.replaceAll(`{${name}}`, value), catalog[item.key]);

test('each install step names the component, the host line, the actor, the resume path and the mail fallback', () => {
    for (const [step, action] of [['package_install', 'package'], ['unit_start', 'service'], ['configure', 'other'], ['verify', 'other'], ['preflight', 'other']]) {
        const guide = setupExecutionGuidance(failed({ component: 'dovecot', step, detail: 'error: target not found: dovecot' }));
        assert.equal(guide.title, 'setup.guide.failedTitle');
        assert.deepEqual(keys(guide), [`setup.guide.installFailed.${step}`, 'setup.guide.installFailedDetail',
            `setup.guide.installFailedAction.${action}`, 'setup.guide.installFailedResume', 'setup.guide.installFailedWithoutMail']);
        assert.equal(guide.messages[0].values.component, 'Dovecot');
        assert.equal(guide.messages[1].values.detail, 'error: target not found: dovecot');
        assert.ok(!keys(guide).includes('setup.guide.failed') && !keys(guide).includes('setup.guide.component'), 'the generic texts are replaced');
        for (const catalog of [enScreens, trScreens]) {
            for (const item of guide.messages) {
                const text = render(catalog, item);
                assert.ok(text && !/\{[a-z]+\}/.test(text), `${item.key} renders completely`);
            }
        }
    }
});

test('a non-mail component gets no mail fallback, and a missing host line is not invented', () => {
    const guide = setupExecutionGuidance({ ...failed({ component: 'mariadb', step: 'unit_start' }), phase: '04-service',
        steps: [{ id: '04-service', kind: 'service', target: 'mariadb', status: 'failed' }] });
    assert.deepEqual(keys(guide), ['setup.guide.installFailed.unit_start', 'setup.guide.installFailedAction.service', 'setup.guide.installFailedResume']);
});

test('the screen names the component in its own language, as the step list does', () => {
    const turkish = id => ({ cron: trScreens['setup.component.cron'], 'core-mail': trScreens['dashboard.audit.profile.coreMail'] }[id] || id);
    const cron = setupExecutionGuidance({ ...failed({ component: 'cron', step: 'package_install' }), phase: '04-service',
        steps: [{ id: '04-service', kind: 'service', target: 'cron', status: 'failed' }] }, turkish);
    assert.equal(cron.messages[0].values.component, 'Zamanlanmış görevler (cron)');
    const mail = setupExecutionGuidance(failed({ component: 'core-mail', step: 'configure' }), turkish);
    assert.equal(mail.messages[0].values.component, 'Temel Posta');
});

test('an older failure without guidance keeps the previous generic texts', () => {
    const guide = setupExecutionGuidance(failed({}));
    assert.deepEqual(keys(guide), ['setup.guide.failed', 'setup.guide.component']);
    const unknownStep = setupExecutionGuidance(failed({ component: 'dovecot', step: 'reboot' }));
    assert.deepEqual(keys(unknownStep), ['setup.guide.failed', 'setup.guide.component']);
});

test('the decoder keeps valid guidance and drops malformed optional fields without hiding the execution', () => {
    const good = operations.decodeSetupExecution(failed({ component: 'dovecot', step: 'unit_start', detail: 'Job for dovecot.service failed' }));
    assert.equal(good.error.component, 'dovecot');
    assert.equal(good.error.detail, 'Job for dovecot.service failed');
    const bad = operations.decodeSetupExecution(failed({ component: 7, step: 'unit_start', detail: 'x'.repeat(5000) }));
    assert.ok(bad, 'malformed optional guidance must not hide the durable execution');
    assert.equal(bad.error.code, 'service_install_failed');
    assert.equal(bad.error.component, undefined);
    assert.equal(bad.error.detail, undefined);
});

test('English and Turkish name the actor and the next action for every step', () => {
    for (const catalog of [enScreens, trScreens]) {
        for (const step of ['preflight', 'package_install', 'configure', 'unit_start', 'verify']) {
            assert.ok(catalog[`setup.guide.installFailed.${step}`].includes('{component}'));
        }
        for (const action of ['package', 'service', 'other']) assert.ok(catalog[`setup.guide.installFailedAction.${action}`].length > 20);
        assert.ok(catalog['setup.guide.installFailedDetail'].includes('{detail}'));
        assert.ok(catalog['setup.failure.install']);
    }
    assert.match(enScreens['setup.guide.installFailedResume'], /Review a revised plan/);
    assert.match(trScreens['setup.guide.installFailedResume'], /Düzeltilmiş planı incele/);
    assert.match(enScreens['setup.guide.installFailedWithoutMail'], /Web hosting/);
    assert.match(trScreens['setup.guide.installFailedWithoutMail'], /Web barındırma/);
});

// Finding D4-1: CelikPanel could not confirm a step's result (the mail TLS
// sub-step's Finish was answered with another request's job). The card says
// so, that nothing on the server is to be checked, who acts, the next action,
// how setup resumes and what to do the second time; the server's line stays
// under Technical details, and no product or step name is fixed in the text.
const unknownLine = 'mail TLS synchronization: durable mail_tls_sync terminal state is uncertain: agent service mutation response identity does not match the requested durable operation';
const unknown = () => failed({ code: 'mail_profile_install_failed', message: 'The mail profile could not be installed and verified.',
    component: 'webmail', step: 'result_unknown', detail: unknownLine });

for (const [locale, catalog, button, details] of [['en', enScreens, 'Review a revised plan', 'Technical details'], ['tr', trScreens, 'Düzeltilmiş planı incele', 'Teknik ayrıntılar']]) {
    test(`${locale}: a step whose result could not be confirmed says to start setup again, not to check the server`, () => {
        const guide = setupExecutionGuidance(operations.decodeSetupExecution(unknown()));
        assert.equal(guide.title, 'setup.guide.failedTitle');
        assert.deepEqual(keys(guide), ['setup.guide.resultUnknown', 'setup.guide.resultUnknownNext', 'setup.guide.resultUnknownAgain']);
        const said = guide.messages.map(item => render(catalog, item)).join(' ');
        assert.ok(!said.includes(unknownLine) && !said.includes('mail_tls_sync'), 'the server line is not in the sentence');
        assert.ok(!said.includes(catalog['setup.guide.installFailedAction.other']), 'no "check the reason on this server"');
        assert.ok(!/webmail|Webmail|Roundcube|TLS/.test(said), 'no product or step name is fixed in the sentence');
        assert.equal(catalog['setup.revise'], button);
        assert.ok(said.includes(button), 'the exact button text');
        assert.equal(catalog['setup.details'], details);
        assert.ok(said.includes(details), 'the technical line is pointed at by its label');
        assert.ok(!/\{[a-z]+\}/.test(said));
    });
}

test('the sentences say what is required, in both languages', () => {
    assert.match(enScreens['setup.guide.resultUnknown'], /could not confirm the result of this step/);
    assert.match(enScreens['setup.guide.resultUnknown'], /Nothing needs to be checked or repaired on the server/);
    assert.match(enScreens['setup.guide.resultUnknownNext'], /keeps what is already finished and applies this step once more/);
    assert.match(enScreens['setup.guide.resultUnknownAgain'], /second time/);
    assert.match(trScreens['setup.guide.resultUnknown'], /sonucunu doğrulayamadı/);
    assert.match(trScreens['setup.guide.resultUnknown'], /sunucuda bir şeyi kontrol etmeniz ya da onarmanız gerekmiyor/);
    assert.match(trScreens['setup.guide.resultUnknownNext'], /tamamlanan işleri korur ve bu adımı bir kez daha uygular/);
    assert.match(trScreens['setup.guide.resultUnknownAgain'], /ikinci kez/);
    assert.ok(!/its settings were sent|ayarları gönderildi/i.test(enScreens['setup.guide.resultUnknown'] + trScreens['setup.guide.resultUnknown']));
});

test('another step keeps its own guidance, and the card keeps the line only under Technical details', () => {
    const configure = setupExecutionGuidance(failed({ code: 'mail_profile_install_failed', component: 'webmail', step: 'configure', detail: unknownLine }));
    assert.deepEqual(keys(configure), ['setup.guide.installFailed.configure', 'setup.guide.installFailedDetail',
        'setup.guide.installFailedAction.other', 'setup.guide.installFailedResume', 'setup.guide.installFailedWithoutMail']);
    // Without a component the guidance is not drawn (as for every install step).
    assert.deepEqual(keys(setupExecutionGuidance(failed({ step: 'result_unknown', detail: unknownLine }))), ['setup.guide.failed', 'setup.guide.component']);
    const card = readFileSync(new URL('../src/components/ServerSetup.tsx', import.meta.url), 'utf8');
    assert.match(card, /const resultUnknown = execution\?\.status === 'failed' && !!guidance && execution\.error\?\.step === setupResultUnknownStep;/);
    assert.match(card, /const failureAlreadySaid = [^\n]*\) \|\| resultUnknown;/, 'the red "could not be installed and verified" line is not drawn for it');
    assert.match(card, /\{resultUnknown && execution\.error\.detail && <p [^>]*data-setup-technical-line="">\{execution\.error\.detail\}<\/p>\}<\/details>/);
});

// An earlier package run was cut off (dpkg interrupted): the card says what
// happened and the one command the owner runs, for a component's step and for
// the DNS step alike, in both languages.
test('an interrupted package run names its one command and how setup goes on', () => {
    const line = "E: dpkg was interrupted, you must manually run 'sudo dpkg --configure -a' to correct the problem.";
    const runs = [
        failed({ component: 'dovecot', step: 'package_install', detail: line }),
        { ...failed({ code: 'server_setup_step_failed', message: `DNS setup did not complete: The server owner runs \`sudo dpkg --configure -a\` on the server.` }),
            phase: '01-dns', steps: [{ id: '01-dns', kind: 'dns', target: 'bind', status: 'failed' }] },
    ];
    for (const run of runs) {
        const guide = setupExecutionGuidance(run);
        assert.deepEqual(keys(guide), ['setup.guide.packageInterrupted', 'setup.guide.packageInterruptedNext']);
        assert.deepEqual(guide.messages.map(message => message.command), ['sudo dpkg --configure -a', undefined]);
    }
    assert.match(enScreens['setup.guide.packageInterrupted'], /stopped before it was finished.*owner, press Finish here, or run this one command/);
    assert.match(trScreens['setup.guide.packageInterrupted'], /bitmeden durmuş.*Tamamla’ya basın ya da bu tek komutu/);
    const other = setupExecutionGuidance(failed({ component: 'dovecot', step: 'package_install', detail: 'E: Unable to locate package dovecot' }));
    assert.ok(!keys(other).includes('setup.guide.packageInterrupted'));
});

// 26 December 2026: `dpkg --configure -a` failed on a package that was cut off
// while unpacking. The server names the command that works, for a component's
// step and for the DNS step, with every package in it.
test('a half unpacked package names the reinstall the server sent', () => {
    const repair = { reason: 'package_reinstall_required', repair_command: 'sudo apt-get install --reinstall redis-server libssl3:amd64' };
    for (const run of [
        failed({ component: 'redis', step: 'package_install', detail: 'dpkg: error processing package redis-server', ...repair }),
        { ...failed({ code: 'server_setup_dns_rolled_back', message: 'DNS', ...repair }),
            phase: '01-dns', steps: [{ id: '01-dns', kind: 'dns', target: 'bind', status: 'failed' }] },
    ]) {
        const guide = setupExecutionGuidance(run);
        assert.deepEqual(keys(guide), ['setup.guide.packageReinstall', 'setup.guide.packageInterruptedNext']);
        assert.deepEqual(guide.messages.map(message => message.command), [repair.repair_command, undefined]);
    }
    assert.match(enScreens['setup.guide.packageReinstall'], /cut off while it was unpacking.*installed again.*owner, press Finish here, or run this one command/);
    assert.match(trScreens['setup.guide.packageReinstall'], /dosyalar açılırken yarıda kesilmiş.*yeniden kurulana kadar.*Tamamla’ya basın ya da bu tek komutu/);
});

// 26 December 2026, real-system re-try: the package installation of the DNS
// step itself was cut off. The step waits; the page showed the registrar's
// text and a status command, and no way to finish the packages.
test('a DNS step that waits because of unfinished packages says so first and offers to finish them', () => {
    const context = { dns_mode: 'local', dns_role: 'primary', dns_topology: 'standalone', dns_engine: 'pdns', local_nameserver: 'ns1.example.test',
        second_nameserver: 'ns2.example.test', local_ip: '192.0.2.10', peer_nameserver: '', peer_ip: '', panel_domain: 'panel.example.test', mail_hostname: '', dns_hosting_management: '' };
    const command = 'sudo apt-get install --reinstall pdns-server';
    const waiting = (error, status = 'waiting') => ({ status, phase: 'dns', context, steps: [{ id: '01-dns', kind: 'dns', target: 'pdns', status: 'running' }], error });
    for (const [code, status] of [['server_setup_dns_agent_failed', 'waiting'], ['server_setup_dns_recovery_held', 'waiting'], ['server_setup_dns_result_unknown', 'running']]) {
        const guide = setupExecutionGuidance(waiting({ code, message: 'The Agent recorded it as failed.', reason: 'package_reinstall_required', repair_command: command }, status));
        assert.equal(guide.title, 'setup.guide.waitTitle');
        assert.deepEqual(keys(guide), ['setup.guide.packageReinstall', 'setup.guide.packageWaitNext'], code);
        assert.equal(guide.messages[0].command, command);
    }
    // Without unfinished packages the step keeps its own text.
    assert.ok(keys(setupExecutionGuidance(waiting({ code: 'server_setup_dns_agent_failed', message: 'x' }))).includes('setup.guide.standaloneRegistrar'));
    for (const catalog of [enScreens, trScreens]) assert.ok(!/[{}]/.test(catalog['setup.guide.packageWaitNext']) && !catalog['setup.guide.packageWaitNext'].includes(catalog['setup.revise']));
});

// The package manager's own line stays readable beside "unfinished".
test('a stopped install keeps the package manager’s own reason beside Finish', () => {
    const guide = setupExecutionGuidance(failed({ component: 'nginx', step: 'package_install', detail: 'installed nginx package post-installation script subprocess returned error exit status 1',
        reason: 'package_manager_interrupted', repair_command: 'sudo dpkg --configure -a' }));
    assert.deepEqual(guide.details.map(item => [item.key, item.values.detail]), [['setup.guide.installFailedDetail', 'installed nginx package post-installation script subprocess returned error exit status 1']]);
});

// A step at work with nothing reported sends nobody to a "reported error".
test('a running step without an error asks nothing and names no reported error', () => {
    for (const [kind, key] of [['service', 'componentRunning'], ['mail_profile', 'componentRunning'], ['mail_tls', 'running']]) {
        const run = { status: 'running', phase: kind, steps: [{ id: 's', kind, target: 'nginx', status: 'running' }] };
        assert.equal(setupExecutionGuidance(run).messages[0].key, `setup.guide.${key}`, kind);
        assert.ok(!/reported error/i.test(enScreens[`setup.guide.${key}`]) && !/bildirilen hata/i.test(trScreens[`setup.guide.${key}`]));
        assert.notEqual(setupExecutionGuidance({ ...run, error: { code: 'x', message: 'y' } }).messages[0].key, `setup.guide.${key}`, 'a reported error keeps the text that names it');
    }
});

test('packages the cut-off run never reached name the command that installs them', () => {
    const guide = setupExecutionGuidance(failed({ component: 'dovecot', step: 'package_install', detail: 'E: Unmet dependencies.', reason: 'package_dependencies_missing', repair_command: 'sudo apt-get install --fix-broken' }));
    assert.deepEqual(keys(guide), ['setup.guide.packageMissing', 'setup.guide.packageInterruptedNext']);
    assert.equal(guide.messages[0].command, 'sudo apt-get install --fix-broken');
    assert.match(enScreens['setup.guide.packageMissing'], /missing ones are installed.*owner, press Finish here, or run this one command/);
    assert.match(trScreens['setup.guide.packageMissing'], /eksik olanlar kurulana kadar.*Tamamla’ya basın ya da bu tek komutu/);
});

// 25 December 2026: systemd gave no answer in 3 s, the spam filter was not
// installed and the page blamed the package manager.
test('a component stopped by a systemd without an answer names systemd and its one question', () => {
    const guide = setupExecutionGuidance(failed({ component: 'rspamd', step: 'systemd_no_answer', detail: 'systemd did not answer' }));
    assert.deepEqual(keys(guide), ['setup.guide.systemdNoAnswer', 'setup.guide.systemdNoAnswerNext']);
    assert.deepEqual(guide.messages.map(message => message.command), [undefined, 'systemctl is-system-running']);
    for (const catalog of [enScreens, trScreens]) {
        const said = guide.messages.map(item => render(catalog, item)).join(' ');
        assert.match(said, /systemd/);
        assert.ok(said.includes(catalog['setup.revise']) && !/\{[a-z]+\}/.test(said));
        assert.ok(!said.includes(catalog['setup.guide.installFailedAction.package']));
        for (const key of ['setup.v5.wait.server_setup_systemd_waiting', 'setup.v5.wait.server_setup_systemd_not_answering', 'setup.systemdWaiting.start',
            'err.HOST_STARTING.systemd_no_answer', 'err.PANEL_UPDATE_HOST_STARTING.systemd_no_answer']) assert.match(catalog[key] || '', /systemd/, key);
    }
});
