import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { pathToFileURL } from 'node:url';
import test from 'node:test';
import React from 'react';
import Renderer, { act } from 'react-test-renderer';
import ts from 'typescript';
import { en } from '../src/i18n/en.ts';
import { tr } from '../src/i18n/tr.ts';
import { shell as esShell } from '../src/i18n/more/es/shell.ts';
import { shell as deShell } from '../src/i18n/more/de/shell.ts';
import { componentOperationGuidance, componentOperationPhaseKey, removalOperationPhase, settlePhaseKey } from '../src/lib/componentOperationGuidance.ts';
import { removalPhaseText } from '../src/lib/removalOperation.ts';

const require = createRequire(import.meta.url);
const reactURL = pathToFileURL(require.resolve('react')).href;
const dataURL = source => `data:text/javascript;base64,${Buffer.from(source).toString('base64')}`;
const compile = source => ts.transpileModule(source, { compilerOptions: {
    jsx: ts.JsxEmit.React, module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020,
}}).outputText;
const read = path => readFileSync(new URL(path, import.meta.url), 'utf8');
const providerSource = read('../src/components/ComponentOperation.tsx');
const decoderSource = providerSource.slice(providerSource.indexOf('export function operationError('), providerSource.indexOf('function restoredOperation('));
const decoderURL = dataURL(compile(decoderSource));
const { operationError } = await import(decoderURL);
const guidanceURL = dataURL(compile(read('../src/lib/componentOperationGuidance.ts')));
const stubURL = dataURL(`import React from '${reactURL}';
export const useI18n = () => ({ t: (key, vars={}) => {
    let text=globalThis.operationGuidanceCatalog[key]??key;
    for (const [name,value] of Object.entries(vars)) text=text.replaceAll('{'+name+'}',String(value));
    return text;
}});
export const Button = props => React.createElement('button', props);
export const KeepWords = props => props.text;
export const CopyCommand = props => React.createElement('copy-command', props);
export const PackageRepair = props => React.createElement('package-repair', props, CopyCommand(props));
export const usePackageFinishSignal = () => ({ open: false, finished: 0 });
export const ErrorBanner = props => React.createElement('error-banner', props);
export const AlertTriangle=()=>React.createElement('warning-icon');
export const Loader2=()=>React.createElement('spinner-icon');
export const WifiOff=()=>React.createElement('offline-icon');
export const X=()=>null;
export const dbManagerTranslation=(locale,key)=>key;
export const decodeDbmState=()=>null;
export const dbmWordsIn=()=>'';
`);
const overlaySource = compile(read('../src/components/OperationOverlay.tsx')).replace(/from ['"]([^'"]+)['"]/g, (_, name) => {
    const url = name === 'react' ? reactURL : name.endsWith('/ComponentOperation') ? decoderURL : name.endsWith('/componentOperationGuidance') ? guidanceURL : stubURL;
    return `from '${url}'`;
});
const Overlay = (await import(dataURL(`import React from '${reactURL}';\n${overlaySource}`))).default;
// The overlay bounds a reconnect with a window timer; these tests do not fire it
// (component-operation-reconnect-mounted.test.mjs does).
globalThis.window = { setTimeout: () => 0, clearTimeout: () => {} };
const base = { view:null, operation:null, label:'Nginx', submitting:false, recovering:false, refreshing:false, interrupted:false };
const operation = (status='running', extra={}) => ({id:'op-123',phase:'installing',status,...extra});

async function withOverlay(props, inspect) {
    let tree;
    await act(async () => { tree=Renderer.create(React.createElement(Overlay,{...base,...props})); });
    try { await inspect(tree); } finally { await act(async()=>tree.unmount()); }
}

for (const [locale,catalog] of Object.entries({en,tr})) {
    test(`${locale}: terminal failure stays visible during result scan and lost connection`, async()=>{
        globalThis.operationGuidanceCatalog=catalog;
        for (const interrupted of [false,true]) {
            await withOverlay({operation:operation('failed',{error:{code:'service_install_failed',message:'safe error',reason:'inactive_service',action:'/components',details:['nginx is inactive']}}),refreshing:true,interrupted},tree=>{
                const text=JSON.stringify(tree.toJSON());
                assert.ok(text.includes(catalog['services.operation.failedChecking']));
                assert.ok(!text.includes(catalog['services.operation.refreshing']));
                assert.ok(!text.includes(catalog['services.operation.backgroundHint']));
                assert.equal(tree.root.findAllByType('spinner-icon').length,0);
                assert.equal(tree.root.findAllByType('button').length,interrupted ? 1 : 0,'only full-page reconnection is offered while disconnected');
                if(interrupted) assert.equal(tree.root.findByType('button').props.children,catalog['common.reloadPage']);
                const error=tree.root.findByType('error-banner').props.error;
                assert.equal(error.code,'service_install_failed');
                assert.equal(error.reason,'inactive_service');
                assert.equal(error.action,undefined,'a failure action must wait until verified terminal release');
                assert.deepEqual(error.details,['nginx is inactive']);
            });
        }
    });
    test(`${locale}: lost response cannot claim the server job is still running`,async()=>{
        globalThis.operationGuidanceCatalog=catalog;
        await withOverlay({operation:operation(),interrupted:true},tree=>{
            const text=JSON.stringify(tree.toJSON());
            assert.ok(text.includes(catalog['services.operation.uncertainHint']));
            assert.ok(!text.includes(catalog['services.operation.backgroundHint']));
            assert.equal(tree.root.findAllByType('button').length,1);
            assert.equal(tree.root.findByType('button').props.children,catalog['common.reloadPage']);
            let reloads=0; globalThis.window={...globalThis.window,location:{reload(){reloads++}}};
            tree.root.findByType('button').props.onClick();
            assert.equal(reloads,1);
        });
    });
    test(`${locale}: released errors keep recovery actions and explicitly require a new user action`,async()=>{
        globalThis.operationGuidanceCatalog=catalog;
        let dismissed=0;
        await withOverlay({failure:{code:'license_required',message:'license missing',action:'/activate'},dismissLabel:'Dismiss',onDismiss:()=>dismissed++},tree=>{
            assert.equal(tree.root.findByType('error-banner').props.error.action,'/activate');
            assert.ok(JSON.stringify(tree.toJSON()).includes(catalog['services.operation.failureNextStep']));
            tree.root.findByType('button').props.onClick();
            assert.equal(dismissed,1);
        });
    });
}

// WireGuard was installed and its user list was not applied; the agent may hold
// every change after it (25 December 2026). The window says what is true, why,
// and who acts, in every offered language.
for (const [locale,catalog] of Object.entries({en,tr,es:esShell,de:deShell})) {
    test(`${locale}: a WireGuard whose user list is left says so, with the reason, and a holding agent names the owner's step`,async()=>{
        globalThis.operationGuidanceCatalog=catalog;
        const failed=code=>operation('failed',{phase:'syncing',service_id:'wireguard',error:{code,message:'x',component:'wireguard',step:'configure',detail:'wg syncconf failed: refused'}});
        for (const code of ['vpn_users_not_applied','vpn_users_held']) {
            await withOverlay({label:'WireGuard',operation:failed(code),refreshing:true},tree=>{
                const text=JSON.stringify(tree.toJSON());
                assert.ok(text.includes(catalog['services.operation.stepLeftTitle'].replace('{name}','WireGuard')));
                assert.ok(text.includes(catalog['services.operation.stepLeftChecking']));
                assert.ok(!text.includes(catalog['services.operation.failedChecking']));
                assert.deepEqual(tree.root.findByType('error-banner').props.error.details,['wg syncconf failed: refused']);
                assert.ok(catalog['err.'+code].includes('VPN'));
            });
        }
        await withOverlay({label:'WireGuard',operation:failed('vpn_users_held'),refreshing:true,agentHeld:true},tree=>{
            const text=JSON.stringify(tree.toJSON());
            assert.ok(text.includes(catalog['services.operation.held']));
            assert.ok(text.includes('sudo systemctl restart celikpanel-agent'));
            assert.ok(text.includes(catalog['common.sudoNote']));
            assert.ok(!text.includes(catalog['services.operation.failedConnectionHint']));
            assert.equal(tree.root.findAllByType('offline-icon').length,0);
        });
        // While the agent restarts nothing answers for a moment: the words stay.
        await withOverlay({label:'WireGuard',operation:failed('vpn_users_held'),refreshing:true,agentHeld:true,interrupted:true},tree=>{
            const text=JSON.stringify(tree.toJSON());
            assert.ok(text.includes(catalog['services.operation.heldHint']));
            assert.ok(!text.includes(catalog['services.operation.failedConnectionHint']));
        });
        await withOverlay({label:'WireGuard',operation:failed('vpn_users_not_applied'),refreshing:true,interrupted:true},tree=>{
            assert.ok(!JSON.stringify(tree.toJSON()).includes(catalog['services.operation.failedConnectionHint']),'it does not say that the installation failed');
        });
        assert.ok(catalog['err.service_operation_busy.agent_held'].includes('sudo systemctl restart celikpanel-agent'));
    });
}

test('uncertain, terminal-success and running observations stay distinct',()=>{
    assert.equal(componentOperationGuidance(null,false,true,false).hintKey,'services.operation.uncertainHint');
    assert.equal(componentOperationGuidance(operation('succeeded'),false,false,false).hintKey,'services.operation.verifyingHint');
    assert.equal(componentOperationGuidance(operation(),false,false,false).hintKey,'services.operation.backgroundHint');
    assert.equal(componentOperationGuidance(operation('failed'),true,true,true).failed,true);
});

test('unknown backend phase remains an honest generic stage without leaking internal identifiers',async()=>{
    globalThis.operationGuidanceCatalog=en;
    await withOverlay({operation:operation('running',{phase:'native-phase|private-identifier'})},tree=>{
        const text=JSON.stringify(tree.toJSON());
        assert.ok(text.includes(en['services.operation.running']));
        assert.ok(!text.includes('private-identifier'));
    });
});

test('an external operation owns its distinct guidance and error severity',async()=>{
    globalThis.operationGuidanceCatalog=en;
    await withOverlay({operation:operation('failed'),view:{title:'DNS verification',status:'Peer unavailable',hint:'Check the peer',busy:false,severity:'error'}},tree=>{
        const text=JSON.stringify(tree.toJSON());
        assert.ok(text.includes('Peer unavailable'));
        assert.ok(text.includes('Check the peer'));
        assert.equal(tree.root.findAllByType('error-banner').length,0);
    });
});

test('structured outcome flags stay separate and codes cannot be inferred from free text',()=>{
    const result=operationError({code:'HOST_MUTATION_BUSY',reason:'package_manager_active',message:'busy',partial_success:true,mutation_applied:false,details:['evidence',null]},'failed');
    assert.equal(result.reason,'package_manager_active');
    assert.equal(result.partialSuccess,true);
    assert.equal(result.mutationApplied,undefined);
    assert.deepEqual(result.details,['evidence']);
    assert.equal(operationError('vendor license invalid','failed').code,undefined);
});

test('real mail profile and service scan stages are readable, unknown phases never become instructions',()=>{
    assert.equal(componentOperationPhaseKey('profile/webmail/postfix/installing'),'services.operation.phase.installing');
    assert.equal(componentOperationPhaseKey('profile/core-mail/scanning'),'services.operation.phase.scanning');
    assert.equal(componentOperationPhaseKey('profile/protected-mail/preflight'),'services.operation.phase.preparing');
    assert.equal(componentOperationPhaseKey('scanning'),'services.operation.phase.scanning');
    // A busy host makes the firewall update wait, never fail (lab run 4, I1).
    assert.equal(componentOperationPhaseKey('firewall_waiting'),'services.operation.phase.firewall_waiting');
    assert.equal(componentOperationPhaseKey('profile/webmail/firewall_waiting'),'services.operation.phase.firewall_waiting');
    // An operation refused for a short package task waits for it and says so (25 December 2026).
    assert.equal(componentOperationPhaseKey('package_manager_waiting'),'services.operation.phase.package_manager_waiting');
    assert.equal(componentOperationPhaseKey('profile/webmail/package_manager_waiting'),'services.operation.phase.package_manager_waiting');
    assert.equal(settlePhaseKey('package_manager_waiting'),'services.operation.phase.package_manager_waiting');
    assert.equal(removalOperationPhase('package_manager_waiting').key,'services.operation.phase.package_manager_waiting');
    assert.equal(removalPhaseText((key)=>key,'package_manager_waiting',(id)=>id),'services.operation.phase.package_manager_waiting');
    assert.equal(componentOperationPhaseKey('constructor'),'services.operation.running');
    assert.equal(componentOperationPhaseKey('profile/untrusted/service/installing'),'services.operation.running');
});

// Finding D4-1: an install whose step result CelikPanel could not confirm is
// not "installation failed": the window says to start the same installation
// again, and the server's line is the banner's raw text (under Details).
const unknownLine='mail TLS synchronization: durable mail_tls_sync terminal state is uncertain: agent service mutation response identity does not match the requested durable operation';
const unknownError={code:'mail_profile_install_failed',message:'The mail profile could not be installed and verified.',component:'webmail',step:'result_unknown',detail:unknownLine};
test('a step whose result could not be confirmed loses the install code and keeps the server line as its message',()=>{
    assert.deepEqual(operationError(unknownError,'failed'),{message:unknownLine,reason:'result_unknown'});
    assert.equal(operationError({...unknownError,detail:undefined},'failed').message,unknownError.message);
    // Any other step keeps the code and its words.
    assert.equal(operationError({...unknownError,step:'configure'},'failed').code,'mail_profile_install_failed');
});
for (const [locale,catalog] of Object.entries({en,tr})) {
    test(`${locale}: the operation window says to start again for an unconfirmed result, in both of its failure paths`,async()=>{
        globalThis.operationGuidanceCatalog=catalog;
        await withOverlay({operation:operation('failed',{error:unknownError})},tree=>{
            const banner=tree.root.findByType('error-banner').props;
            assert.equal(banner.sentence,'services.operation.resultUnknown');
            assert.equal(banner.error.message,unknownLine);
            assert.equal(banner.error.code,undefined);
            const text=JSON.stringify(tree.toJSON());
            assert.ok(text.includes(catalog['services.operation.stoppedTitle'].replace('{name}','Nginx')));
            assert.ok(!text.includes(catalog['services.operation.failedTitle'].replace('{name}','Nginx')));
        });
        await withOverlay({failure:operationError(unknownError,'failed'),dismissLabel:'Dismiss',onDismiss:()=>{}},tree=>{
            assert.equal(tree.root.findByType('error-banner').props.sentence,'services.operation.resultUnknown');
        });
        // Another failure keeps its own words (no sentence override).
        await withOverlay({failure:{code:'service_install_failed',message:'x'},dismissLabel:'Dismiss',onDismiss:()=>{}},tree=>{
            assert.equal(tree.root.findByType('error-banner').props.sentence,undefined);
        });
        const sentence=catalog['services.operation.resultUnknown'];
        assert.ok(sentence.length>100 && !/\{[a-z]+\}/.test(sentence));
        assert.match(sentence,locale==='en'?/could not confirm the result.*Nothing needs to be checked or repaired on the server.*start the same installation again.*second time/:/sonucunu doğrulayamadı.*sunucuda bir şeyi kontrol etmeniz ya da onarmanız gerekmiyor.*aynı kurulumu yeniden başlatın.*ikinci kez/);
    });
}

// An earlier package run was cut off: the window names the one command that
// finishes it; the package manager's own line stays under Details.
const interruptedLine="E: dpkg was interrupted, you must manually run 'sudo dpkg --configure -a' to correct the problem.";
const interruptedError={code:'service_install_failed',message:'The service could not be installed and verified.',component:'nginx',step:'package_install',detail:interruptedLine};
for (const [locale,catalog] of Object.entries({en,tr})) {
    test(`${locale}: an install refused by an interrupted package run says the one command`,async()=>{
        assert.deepEqual(operationError(interruptedError,'failed'),{message:interruptedLine,reason:'package_manager_interrupted'});
        assert.equal(operationError({...interruptedError,detail:'E: Unable to locate package nginx'},'failed').code,'service_install_failed');
        globalThis.operationGuidanceCatalog=catalog;
        await withOverlay({operation:operation('failed',{error:interruptedError})},tree=>{
            const banner=tree.root.findByType('error-banner').props;
            assert.equal(banner.sentence,'services.operation.packageInterrupted');
            assert.equal(banner.error.message,interruptedLine);
            assert.equal(tree.root.findByType('copy-command').props.command,'sudo dpkg --configure -a');
        });
        assert.match(catalog['services.operation.packageInterrupted'],locale==='en'
            ?/stopped before it was finished.*press Finish where this page shows it, or run this command on the server.*start the same operation again/
            :/bitmeden durmuş.*Tamamla düğmesi varsa ona basın ya da bu komutu sunucuda çalıştırın.*aynı işlemi yeniden başlatın/);
    });
    // dpkg has to unpack a package again (its "reinstreq" state): the command
    // above fails there. The server names the one that works, with every
    // package in it; a removal that meets dpkg's refusal says it too.
    test(`${locale}: an install or a removal dpkg refuses names the command the server sent`,async()=>{
        const line='dpkg: error processing package redis-server (--configure): package is in a very bad inconsistent state; you should reinstall it before attempting configuration';
        globalThis.operationGuidanceCatalog=catalog;
        for (const [reason,command,key] of [
            ['package_reinstall_required','sudo apt-get install --reinstall redis-server libssl3:amd64','services.operation.packageReinstall'],
            ['package_manager_interrupted','sudo dpkg --configure -a','services.operation.packageInterrupted'],
            ['package_dependencies_missing','sudo apt-get install --fix-broken','services.operation.packageMissing'],
        ]) for (const [code,step] of [['service_install_failed','package_install'],['removal_failed','package_remove']]) {
            const error={code,message:'x',component:'redis',step,detail:line,reason,repair_command:command};
            assert.deepEqual(operationError(error,'failed'),{message:line,reason,vars:{command}});
            await withOverlay({operation:operation('failed',{error})},tree=>{
                assert.equal(tree.root.findByType('error-banner').props.sentence,key);
                assert.equal(tree.root.findByType('copy-command').props.command,command);
            });
        }
        assert.match(catalog['services.operation.packageReinstall'],locale==='en'
            ?/cut off while it was unpacking.*installed again.*press Finish where this page shows it, or run this command on the server.*start the same operation again/
            :/dosyalar açılırken yarıda kesilmiş.*yeniden kurulana kadar.*Tamamla düğmesi varsa ona basın ya da bu komutu sunucuda çalıştırın.*aynı işlemi yeniden başlatın/);
    });
}

// 25 December 2026: systemd gave no answer in 3 s and the window blamed the
// package manager. It names systemd, says that nothing was changed, and shows
// the one question the owner can ask on the server.
for (const [locale,catalog] of Object.entries({en,tr})) {
    test(`${locale}: an install stopped by a systemd without an answer names systemd, not the package manager`,async()=>{
        const line="systemd, the server's system manager, did not answer in time; whether it is ready is not known yet";
        const error={code:'service_install_failed',message:'The service could not be installed and verified.',component:'rspamd',step:'systemd_no_answer',detail:line};
        assert.deepEqual(operationError(error,'failed'),{message:line,reason:'systemd_no_answer'});
        globalThis.operationGuidanceCatalog=catalog;
        for (const props of [{operation:operation('failed',{error})},{failure:operationError(error,'failed'),dismissLabel:'Dismiss',onDismiss:()=>{}}]) {
            await withOverlay(props,tree=>{
                assert.equal(tree.root.findByType('error-banner').props.sentence,'services.operation.systemdNoAnswer');
                assert.equal(tree.root.findByType('copy-command').props.command,'systemctl is-system-running');
            });
        }
        assert.match(catalog['services.operation.systemdNoAnswer'],locale==='en'
            ?/systemd, gave no answer.*package manager is not the reason, and nothing was changed.*start the same operation again/
            :/systemd 10 dakikadan uzun süre yanıt vermedi.*Neden paket yöneticisi değil ve hiçbir şey değişmedi.*yeniden başlatın/);
    });
}

// 26 December 2026: "Finish" stands beside the reason in the message that
// stays after the window; the message steps aside while the question is open
// and goes away once nothing is unfinished.
// That it steps aside for the question of "Finish" and goes when the work is
// done is in package-finish.test.mjs, with the real signal.
test('the message of a refused install offers the repair', async () => {
    globalThis.operationGuidanceCatalog = tr;
    const command = 'sudo apt-get install --reinstall redis-server';
    let tree;
    await act(async () => { tree = Renderer.create(React.createElement(Overlay, { failure: { message: 'x', reason: 'package_reinstall_required', vars: { command } }, dismissLabel: 'Kapat', onDismiss: () => {} })); });
    const repair = tree.root.findByType('package-repair').props;
    assert.equal(repair.command, command);
    assert.equal(repair.next, 'same');
    await act(async () => { tree.unmount(); });
});

// Real-system re-try of 26 December 2026: after a power cut inside a package
// every component change is held; the refusal offers Finish where it stands.
test('a change held back by an unfinished package offers Finish beside its reason', async () => {
    const command = 'sudo dpkg --configure -a';
    const failure = { message: 'changes are held', code: 'SUBSYSTEM_DEGRADED', reason: 'unfinished_packages', vars: { command } };
    let tree;
    await act(async () => { tree = Renderer.create(React.createElement(Overlay, { failure, dismissLabel: 'Close', onDismiss() {} }), { createNodeMock: () => ({ focus() {} }) }); });
    assert.equal(tree.root.findByType('package-repair').props.command, command);
    await act(async () => { tree = Renderer.create(React.createElement(Overlay, { failure: { ...failure, reason: undefined }, dismissLabel: 'Close', onDismiss() {} }), { createNodeMock: () => ({ focus() {} }) }); });
    assert.equal(tree.root.findAllByType('package-repair').length, 0);
});
