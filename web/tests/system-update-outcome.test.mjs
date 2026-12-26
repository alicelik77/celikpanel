import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';
import { en } from '../src/i18n/en.ts';
import { tr } from '../src/i18n/tr.ts';
import { enServerScreens } from './locale-catalogue.mjs';
import { trServerScreens } from './locale-catalogue.mjs';

// The failed-update notice takes its primary text from the exact request's
// recovery observation and typed cause. The worker's raw summary is only ever a
// secondary "server reported" line (upd2 finding O1).
const dataModule = (source) => 'data:text/javascript;base64,' + Buffer.from(source).toString('base64');
const compile = (path) => ts.transpileModule(readFileSync(new URL(path, import.meta.url), 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 },
}).outputText;
const recoveryURL = dataModule(compile('../src/lib/recoveryObservation.ts'));
const failureURL = dataModule(compile('../src/lib/systemUpdateFailure.ts'));
const { parseRecoveryObservation, recoveryFailureGuidanceKey, reconcileRecoveryObservation } = await import(recoveryURL);
const { withoutInternalTokens, systemUpdatePreflightStop } = await import(failureURL);
const { failedUpdateGuidance, decodePreviousUpdateAttempt, previousAttemptStopped, RECOVERY_LOG_COMMAND, preflightSteps, preflightReasonClasses,
    systemUpdateWithinLimit, systemUpdateFailureClosable } = await import(dataModule(
    compile('../src/lib/systemUpdateOutcome.ts')
        .replace(/from ['"]\.\/recoveryObservation['"]/g, `from '${recoveryURL}'`)
        .replace(/from ['"]\.\/systemUpdateFailure['"]/g, `from '${failureURL}'`)));

const id = 'a'.repeat(32);
const summary = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=offline panel database migration failed; its original database and work evidence are preserved detail=';
// upd4 O7: every secondary server line is the summary without internal tokens.
const reportedSummary = 'reviewed updater failed: exit status 1: offline panel database migration failed; its original database and work evidence are preserved';
// The notice's refused-check lines live in the server screen catalogue.
const enAll = { ...en, ...enServerScreens };
const trAll = { ...tr, ...trServerScreens };
const observed = (phase, extra = {}) => parseRecoveryObservation({
    schema: 'celikpanel-recovery-status/v1', panel_state: 'ready', request_id: id, observation: 'known', phase,
    terminal_proof: phase === 'recovered' ? 'rollback_verified' : phase === 'succeeded' ? 'update_verified' : 'none',
    reason: { accepted: 'operation_accepted', running: 'update_running', recovering: 'recovery_running', failed: 'update_failed',
        recovery_required: 'recovery_incomplete', succeeded: 'update_verified', recovered: 'rollback_verified' }[phase],
    observed_at: '2026-09-30T15:53:24Z', previous_failure: 'update_failed', ...extra,
}, id);
const input = (overrides = {}) => ({
    targetVersion: 'v0.1.0-alpha.82', previousVersion: 'v0.1.0-alpha.81', message: summary,
    productMessages: [en['panelUpdate.failed'], en['panelUpdate.notAccepted']], reading: false, ...overrides,
});
const render = (catalog, value) => {
    if ('text' in value) return value.text;
    const template = catalog[value.key];
    assert.equal(typeof template, 'string', `missing ${value.key}`);
    return template.replace(/\{(\w+)\}/g, (_, name) => value.vars?.[name] ?? `{${name}}`);
};
const primary = (catalog, guidance) => [guidance.title, ...guidance.lines].map((value) => render(catalog, value));

test('a verified rollback names both versions, the typed cause, who acts and how it resumes', () => {
    for (const [code, causeKey] of [
        ['candidate_panel_startup_check_failed', 'panelUpdate.outcome.cause.candidate_panel_startup_check_failed'],
        ['panel_start_unverified', 'panelUpdate.outcome.cause.panel_start_unverified'],
        // No typed cause: the updater's own reason is the cause line (E-new-5).
        [undefined, 'panelUpdate.outcome.serverMessage'],
    ]) {
        const guidance = failedUpdateGuidance(observed('recovered', code ? { failure_code: code } : {}), input());
        assert.equal(guidance.state, 'rolled_back');
        assert.deepEqual(guidance.lines.map((line) => line.key), [
            'panelUpdate.outcome.rolledBack', causeKey, 'panelUpdate.outcome.rolledBackNext', 'panelUpdate.outcome.rolledBackResume',
        ]);
        // upd3 O6: the server's words stay secondary, without internal tokens.
        assert.equal(guidance.serverMessage, 'reviewed updater failed: exit status 1: offline panel database migration failed; its original database and work evidence are preserved');
        for (const catalog of [en, tr]) {
            const text = primary(catalog, guidance).join('\n');
            assert.match(text, /v0\.1\.0-alpha\.82/);
            assert.match(text, /v0\.1\.0-alpha\.81/);
            assert.doesNotMatch(text, /CELIKPANEL_UPDATE_FAILURE|recovery_required|update_failed|\{/);
        }
    }
    const turkish = primary(tr, failedUpdateGuidance(observed('recovered'), input())).join(' ');
    assert.match(turkish, /otomatik olarak v0\.1\.0-alpha\.81 sürümüne döndürüldü/);
    assert.match(turkish, /Sunucuda yapmanız gereken bir şey yok/);
});

test('a verified rollback without a typed cause shows the updater reason as its cause (alpha.114 E-new-5)', () => {
    const reason = 'installer stopped: panel.env line 3 has an unsupported key: CELIKPANEL_LAB_ROLLBACK_PROBE (remove the line, then retry)';
    for (const state of ['rolled_back', 'recovery_required']) {
        const message = `!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=${state} reason=${reason} detail=`;
        const guidance = failedUpdateGuidance(observed('recovered'), input({ message }));
        assert.equal(guidance.state, 'rolled_back');
        assert.equal(guidance.tone, 'warning');
        assert.deepEqual(guidance.lines[1], { key: 'panelUpdate.outcome.serverMessage', vars: { message: reason } });
        for (const catalog of [en, tr]) {
            const text = primary(catalog, guidance).join('\n');
            assert.ok(text.includes('CELIKPANEL_LAB_ROLLBACK_PROBE'), text);
            assert.doesNotMatch(text, /CELIKPANEL_UPDATE_FAILURE|recovery_required|rolled_back|\{/);
        }
    }
    // The historical generic text names no cause: the generic cause line stays.
    const generic = '!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=rolled_back reason=updater command failed; inspect the update worker log detail=';
    assert.equal(failedUpdateGuidance(observed('recovered'), input({ message: generic })).lines[1].key, 'panelUpdate.outcome.cause.generic');
    // A typed cause keeps its own words.
    const typed = failedUpdateGuidance(observed('recovered', { failure_code: 'candidate_panel_startup_check_failed' }), input({
        message: `!! CELIKPANEL_UPDATE_FAILURE code=candidate_panel_startup_check_failed state=rolled_back reason=${reason} detail=` }));
    assert.equal(typed.lines[1].key, 'panelUpdate.outcome.cause.candidate_panel_startup_check_failed');
});

test('an unknown cause code keeps the generic cause', () => {
    const parsed = observed('recovered', { failure_code: 'private_detail' });
    assert.equal(parsed.failure_code, undefined);
    const forced = { ...observed('recovered'), failure_code: 'private_detail' };
    // (A summary with its own reason would be shown as that reason; the
    // historical generic summary leaves the generic cause.)
    const genericSummary = '!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=updater command failed; inspect the update worker log detail=';
    for (const value of [parsed, forced]) {
        const guidance = failedUpdateGuidance(value, input({ message: genericSummary }));
        assert.equal(guidance.lines[1].key, 'panelUpdate.outcome.cause.generic');
        assert.doesNotMatch(JSON.stringify(guidance.lines), /private_detail/);
    }
    // A later recovery failure hides the update's own cause.
    const later = { ...observed('recovered', { failure_code: 'candidate_panel_startup_check_failed' }), previous_failure: 'recovery_failed' };
    assert.equal(failedUpdateGuidance(later, input()).lines[1].key, 'panelUpdate.outcome.cause.generic');
});

test('recovery still in progress follows the recovery screen texts, never the raw summary', () => {
    const cases = [
        [observed('recovering'), 'recovery.phase.recovering', 'recovery.next.recovering'],
        [observed('failed'), 'recovery.phase.failed', 'recovery.next.failed'],
        [observed('recovery_required'), 'recovery.phase.recovery_required', 'recovery.next.recovery_required'],
        [observed('recovering', { waiting_for: 'starting' }), 'recovery.wait.starting', 'recovery.wait.next'],
        [observed('recovering', { failure_code: 'candidate_panel_startup_check_failed' }), 'recovery.phase.recovering', 'recovery.failure.candidate_panel_startup_check_failed.returning'],
        [observed('recovery_required', { automatic_recovery: 'paused_retry_limit' }), 'recovery.automatic.pausedTitle', 'recovery.automatic.pausedHelp'],
    ];
    for (const [observation, title, first] of cases) {
        const guidance = failedUpdateGuidance(observation, input());
        assert.equal(guidance.state, 'recovery');
        assert.equal(guidance.title.key, title);
        assert.equal(guidance.lines[0].key, first);
        assert.equal(guidance.lines.at(-1).key, 'panelUpdate.outcome.followsRecovery');
        assert.equal(guidance.serverMessage, reportedSummary);
        for (const catalog of [en, tr]) {
            assert.doesNotMatch(primary(catalog, guidance).join('\n'), /CELIKPANEL_UPDATE_FAILURE/);
        }
    }
    const paused = failedUpdateGuidance(observed('recovery_required', { automatic_recovery: 'paused_retry_limit' }), input());
    assert.equal(paused.command, RECOVERY_LOG_COMMAND);
    const forward = failedUpdateGuidance(observed('succeeded', { previous_failure: 'update_failed' }), input());
    assert.equal(forward.state, 'succeeded');
    assert.equal(forward.title.key, 'recovery.phase.succeeded');
    // upd4 O9: a verified update carries no failure line or server failure text.
    assert.equal(forward.serverMessage, undefined);
    for (const catalog of [en, tr]) assert.doesNotMatch(primary(catalog, forward).join('\n'), /fail|başarısız|Recovery failed/i);
});

test('without an observation the summary is secondary and the result is stated as unknown', () => {
    const reading = failedUpdateGuidance(null, input({ reading: true }));
    assert.equal(reading.state, 'unknown');
    assert.deepEqual(reading.lines, [{ key: 'panelUpdate.outcome.checking' }]);
    const unknown = failedUpdateGuidance(parseRecoveryObservation({ schema: 'celikpanel-recovery-status/v1', panel_state: 'ready', request_id: id, observation: 'unavailable' }, id), input());
    assert.deepEqual(unknown.lines, [{ key: 'panelUpdate.outcome.unknownResult' }]);
    assert.equal(unknown.title.key, 'panelUpdate.failed');
    assert.equal(unknown.serverMessage, reportedSummary);
    // Product text stored instead of a summary is primary and never labelled as the server's.
    const product = failedUpdateGuidance(null, input({ message: en['panelUpdate.notAccepted'] }));
    assert.deepEqual(product.lines, [{ text: en['panelUpdate.notAccepted'] }]);
    assert.equal(product.serverMessage, undefined);
    // A reviewed typed pre-mutation stop is the translated summary: the
    // server's English line is not repeated (upd4 O7).
    const typed = failedUpdateGuidance(null, input({ typedMessage: en['panelUpdate.packageManagerBusy'] }));
    assert.deepEqual(typed.lines, [{ text: en['panelUpdate.packageManagerBusy'] }]);
    assert.equal(typed.serverMessage, undefined);
    const empty = failedUpdateGuidance(null, input({ message: '' }));
    assert.equal(empty.serverMessage, undefined);
});

test('every key the notice can produce exists in both shell catalogues', () => {
    const observations = [null, observed('recovered'), observed('recovered', { failure_code: 'candidate_panel_startup_check_failed' }),
        observed('recovered', { failure_code: 'panel_start_unverified' }), observed('succeeded'),
        observed('recovering', { waiting_for: 'initializing' }), observed('recovering', { waiting_for: 'stopping' }),
        observed('recovering', { failure_code: 'panel_start_unverified' }),
        observed('recovery_required', { automatic_recovery: 'paused_retry_limit' }),
        ...['accepted', 'running', 'recovering', 'failed', 'recovery_required'].map((phase) => observed(phase))];
    for (const observation of observations) {
        for (const reading of [true, false]) {
            const guidance = failedUpdateGuidance(observation, input({ reading }));
            for (const catalog of [en, tr]) primary(catalog, guidance);
        }
    }
    for (const catalog of [en, tr]) assert.match(catalog['panelUpdate.outcome.serverMessage'], /\{message\}/);
});

test('the previous attempt decoder accepts only the closed shape', () => {
    const valid = { request_id: id, phase: 'recovered', failure_code: 'candidate_panel_startup_check_failed', finished_at: '2026-09-30T15:53:24Z' };
    assert.deepEqual(decodePreviousUpdateAttempt(valid), valid);
    assert.deepEqual(decodePreviousUpdateAttempt({ ...valid, failure_code: 'private detail' }),
        { request_id: id, phase: 'recovered', finished_at: '2026-09-30T15:53:24Z' });
    assert.equal(decodePreviousUpdateAttempt({ ...valid, phase: 'failed' }).phase, 'failed');
    for (const bad of [undefined, null, 'x', { ...valid, phase: 'recovering' }, { ...valid, request_id: '../x' },
        { ...valid, finished_at: 'yesterday' }, { ...valid, finished_at: '2026-13-40T99:99:99Z' }]) {
        assert.equal(decodePreviousUpdateAttempt(bad), undefined);
    }
});

test('the mounted tracker renders the typed guidance and keeps the summary secondary', () => {
    const tracker = readFileSync(new URL('../src/components/SystemUpdateOperation.tsx', import.meta.url), 'utf8');
    const message = tracker.slice(tracker.indexOf('const message = pendingReload'), tracker.indexOf('const failureDetails'));
    assert.match(message, /failureGuidance\s*\?\s*outcomeText\(failureGuidance\.lines\[0\]\)/);
    assert.doesNotMatch(message, /systemUpdateFailureMessage|summary/);
    assert.match(tracker, /panelUpdate\.outcome\.serverMessage', \{ message: failureGuidance\.serverMessage \}/);
    // The observation read is a GET of the exact request; it never posts or retries.
    const poll = tracker.slice(tracker.indexOf('const failedRequestID'), tracker.indexOf('const failureGuidance'));
    assert.match(poll, /\/api\/v1\/recovery\/status\?request_id=\$\{failedRequestID\}/);
    assert.doesNotMatch(poll, /method:|\/update\/start|\/update\/abandon/);
});

test('a paused recovery adds the first typed cause before the pause guidance in the notice', () => {
    const withCause = failedUpdateGuidance(observed('recovery_required', { automatic_recovery: 'paused_retry_limit', previous_failure: 'recovery_failed', first_failure_code: 'panel_start_unverified' }), input());
    assert.deepEqual(withCause.lines.slice(0, 2).map((line) => line.key), ['recovery.automatic.cause.panel_start_unverified', 'recovery.automatic.pausedHelp']);
    const without = failedUpdateGuidance(observed('recovery_required', { automatic_recovery: 'paused_retry_limit', previous_failure: 'recovery_failed' }), input());
    assert.equal(without.lines[0].key, 'recovery.automatic.pausedHelp');
    for (const catalog of [en, tr]) {
        const text = primary(catalog, withCause).join('\n');
        assert.match(text, /sudo journalctl -u celikpanel-panel -n 50/);
        primary(catalog, failedUpdateGuidance(observed('recovery_required', { automatic_recovery: 'paused_retry_limit', first_failure_code: 'candidate_panel_startup_check_failed' }), input()));
    }
});

// upd3 F1: a preflight stop changed nothing and nothing follows it. The notice
// says so, names the step, says who acts and that starting again is safe.
const preflightSummary = (step, diagnostic) => `reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=recovery_runtime_preflight_failed state=unchanged reason=recovery runtime preflight step=${step}: ${diagnostic} detail=`;

test('a preflight stop is final, unchanged and safe to start again', () => {
    const message = preflightSummary('panel_database_check', 'Recovery database check: service operations are not idle: SQLite sidecar -wal changed after pinning');
    assert.deepEqual(systemUpdatePreflightStop(message), { step: 'panel_database_check', diagnostic: 'Recovery database check: service operations are not idle: SQLite sidecar -wal changed after pinning' });
    const stop = observed('failed', { failure_code: 'recovery_runtime_preflight_failed' });
    assert.equal(stop.failure_code, 'recovery_runtime_preflight_failed');
    assert.equal(recoveryFailureGuidanceKey(stop), 'recovery.failure.recovery_runtime_preflight_failed.stopped');
    for (const [observation, reading] of [[stop, false], [null, true], [null, false], [observed('failed'), false]]) {
        const guidance = failedUpdateGuidance(observation, input({ message, reading }));
        assert.equal(guidance.state, 'unchanged');
        assert.equal(guidance.title.key, 'panelUpdate.outcome.stoppedTitle');
        assert.deepEqual(guidance.lines.map((line) => line.key), ['panelUpdate.outcome.stopped',
            'panelUpdate.outcome.preflightStep.panel_database_check', 'panelUpdate.outcome.stoppedNext', 'panelUpdate.outcome.stoppedResume']);
        assert.equal(guidance.command, undefined);
        assert.equal(guidance.serverMessage, 'Recovery database check: service operations are not idle: SQLite sidecar -wal changed after pinning');
        const english = primary(en, guidance).join('\n');
        assert.match(english, /before the installed version was changed or any service was stopped/);
        assert.match(english, /running v0\.1\.0-alpha\.81 as before/);
        assert.match(english, /Starting the update to v0\.1\.0-alpha\.82 again is safe/);
        assert.doesNotMatch(english, /do not start|must act|check .* again in/i);
        const turkish = primary(tr, guidance).join('\n');
        assert.match(turkish, /v0\.1\.0-alpha\.81 sürümünü eskisi gibi çalıştırıyor/);
        assert.match(turkish, /yeniden başlatmak güvenlidir/);
        for (const text of [english, turkish]) assert.doesNotMatch(text, /CELIKPANEL_UPDATE_FAILURE|recovery_runtime|state=|\{/);
        assert.doesNotMatch(turkish, /\b(The|Reason|Nothing)\b/);
    }
    // The record alone (no parsable summary) still says unchanged, with the generic step.
    const recordOnly = failedUpdateGuidance(stop, input({ message: '' }));
    assert.equal(recordOnly.state, 'unchanged');
    assert.equal(recordOnly.lines[1].key, 'panelUpdate.outcome.preflightStep.generic');
    assert.equal(recordOnly.serverMessage, undefined);
    // An unknown step keeps the generic reason; every known step has both texts.
    assert.equal(failedUpdateGuidance(null, input({ message: preflightSummary('private_step', 'x') })).lines[1].key, 'panelUpdate.outcome.preflightStep.generic');
    for (const step of preflightSteps) {
        for (const catalog of [enAll, trAll]) primary(catalog, failedUpdateGuidance(null, input({ message: preflightSummary(step, 'x') })));
    }
    // A contradicting newer record wins over the summary.
    const recovering = failedUpdateGuidance(observed('recovering'), input({ message }));
    assert.equal(recovering.state, 'recovery');
    // Anything but the exact unchanged outcome is not a preflight stop.
    assert.equal(systemUpdatePreflightStop(message.replace('state=unchanged', 'state=recovery_required')), undefined);
    assert.equal(systemUpdatePreflightStop(summary), undefined);
});

// upd3 F3: while attempts remain the notice says the server retries by itself
// and keeps the first typed cause; owner action appears only at the pause.
test('a scheduled automatic retry keeps the first cause and asks nothing of the owner', () => {
    const retry = observed('recovery_required', { reason: 'recovery_failed', automatic_recovery: 'retry_scheduled', previous_failure: 'recovery_failed', first_failure_code: 'panel_start_unverified' });
    assert.equal(retry.automatic_recovery, 'retry_scheduled');
    assert.equal(retry.first_failure_code, 'panel_start_unverified');
    const guidance = failedUpdateGuidance(retry, input());
    assert.equal(guidance.title.key, 'recovery.automatic.retryTitle');
    assert.deepEqual(guidance.lines.map((line) => line.key), ['recovery.failure.panel_start_unverified.pending',
        'recovery.automatic.retryHelp', 'panelUpdate.outcome.followsRecovery']);
    assert.equal(guidance.command, undefined);
    for (const catalog of [en, tr]) {
        const text = primary(catalog, guidance).join('\n');
        assert.match(text, /sudo journalctl -u celikpanel-panel -n 50/);
        assert.match(text, /30/);
    }
    assert.doesNotMatch(primary(en, guidance).join('\n'), /must act/);
    // The hint is accepted only on a recovery failure record.
    assert.equal(observed('recovery_required', { automatic_recovery: 'retry_scheduled' }).automatic_recovery, undefined);
    // The next attempt after a recovery failure keeps the same first cause.
    const next = observed('recovering', { previous_failure: 'recovery_failed', first_failure_code: 'panel_start_unverified' });
    assert.equal(recoveryFailureGuidanceKey(next), 'recovery.failure.panel_start_unverified.pending');
    assert.equal(failedUpdateGuidance(next, input()).lines[0].key, 'recovery.failure.panel_start_unverified.pending');
    assert.equal(observed('recovering', { first_failure_code: 'panel_start_unverified' }).first_failure_code, undefined);
    // At the pause the renewal line follows the pause help.
    const paused = failedUpdateGuidance(observed('recovery_required', { automatic_recovery: 'paused_retry_limit', previous_failure: 'recovery_failed' }), input());
    assert.deepEqual(paused.lines.slice(0, 2).map((line) => line.key), ['recovery.automatic.pausedHelp', 'recovery.automatic.renewal']);
    for (const catalog of [en, tr]) assert.match(render(catalog, { key: 'recovery.automatic.renewal' }), /Certbot/);
});

// upd3 O6: the secondary line after a verified rollback carries the server's
// words without internal tokens, or is omitted when nothing readable remains.
test('internal tokens are removed from the rolled-back server line', () => {
    assert.equal(withoutInternalTokens('!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason= detail='), '');
    const shortLine = failedUpdateGuidance(observed('recovered'), input({ message: 'reviewed updater failed: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason= detail=' }));
    assert.equal(shortLine.serverMessage, 'reviewed updater failed');
    const only = failedUpdateGuidance(observed('recovered'), input({ message: '!! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason= detail=' }));
    assert.equal(only.serverMessage, undefined);
    const turkish = primary(tr, failedUpdateGuidance(observed('recovered'), input())).join('\n');
    assert.doesNotMatch(turkish, /\b(The|update|Cause|Nothing)\b/);
});

// upd4 F4: a read-only check refused before the freeze. The Panel's bounded
// form carries the step and reason class; a translated class replaces the
// server's line; the record alone still says unchanged and final.
const refusedSummary = (step, reasonClass, detail = '') => `!! CELIKPANEL_UPDATE_FAILURE code=update_preflight_refused state=unchanged reason=update preflight step=${step} class=${reasonClass} detail=${detail}`;

test('a refused update check is final, unchanged, translated and safe to start again', () => {
    const bounded = refusedSummary('idle_probe', 'concurrent_write');
    assert.deepEqual(systemUpdatePreflightStop(bounded), { step: 'idle_probe', reasonClass: 'concurrent_write', diagnostic: '' });
    const plain = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_preflight_refused state=unchanged reason=update preflight step=agent_idle class=check_failed: an existing server operation requires completion detail=Service mutation idle check: the ledger is not idle';
    assert.deepEqual(systemUpdatePreflightStop(plain), { step: 'agent_idle', reasonClass: 'check_failed', diagnostic: 'Service mutation idle check: the ledger is not idle' });
    const stop = observed('failed', { failure_code: 'update_preflight_refused' });
    assert.equal(stop.failure_code, 'update_preflight_refused');
    assert.equal(recoveryFailureGuidanceKey(stop), 'recovery.failure.recovery_runtime_preflight_failed.stopped');
    for (const [reasonClass, line] of [['concurrent_write', 'panelUpdate.outcome.preflightClass.concurrent_write'], ['operation_active', 'panelUpdate.outcome.preflightClass.operation_active']]) {
        for (const observation of [stop, null]) {
            const guidance = failedUpdateGuidance(observation, input({ message: refusedSummary('idle_probe', reasonClass) }));
            assert.equal(guidance.state, 'unchanged');
            assert.equal(guidance.title.key, 'panelUpdate.outcome.stoppedTitle');
            assert.deepEqual(guidance.lines.map((value) => value.key), ['panelUpdate.outcome.stopped', line, 'panelUpdate.outcome.stoppedNext', 'panelUpdate.outcome.stoppedResume']);
            // Until the screen catalogue arrives the boot catalogue's reason shows.
            assert.equal(guidance.lines[1].fallback, 'panelUpdate.outcome.preflightStep.generic');
            assert.equal(guidance.serverMessage, undefined);
            const english = primary(enAll, guidance).join('\n');
            assert.match(english, /Starting the update to v0\.1\.0-alpha\.82 again is safe/);
            assert.doesNotMatch(english, /must act|do not start|CELIKPANEL|class=|step=/);
            const turkish = primary(trAll, guidance).join('\n');
            assert.match(turkish, /yeniden başlatmak güvenlidir/);
            assert.doesNotMatch(turkish, /\b(The|Reason|Nothing)\b|class=|step=/);
        }
    }
    // A step without a translated class keeps the server's line (its checker words).
    const agent = failedUpdateGuidance(stop, input({ message: plain }));
    assert.equal(agent.lines[1].key, 'panelUpdate.outcome.preflightStep.agent_idle');
    assert.equal(agent.serverMessage, 'Service mutation idle check: the ledger is not idle');
    // The record alone: the generic reason, from the boot catalogue.
    const recordOnly = failedUpdateGuidance(stop, input({ message: '' }));
    assert.equal(recordOnly.state, 'unchanged');
    assert.deepEqual(recordOnly.lines[1], { key: 'panelUpdate.outcome.preflightStep.generic' });
    for (const catalog of [en, tr]) assert.doesNotMatch(render(catalog, recordOnly.lines[1]), /recovery runtime|kurtarma çalışma ortamı/);
    // Every class and step has both texts, and each fallback is in the boot catalogue.
    for (const reasonClass of preflightReasonClasses) {
        for (const catalog of [enAll, trAll]) primary(catalog, failedUpdateGuidance(null, input({ message: refusedSummary('idle_probe', reasonClass) })));
    }
    for (const step of preflightSteps) {
        const guidance = failedUpdateGuidance(null, input({ message: refusedSummary(step, 'check_failed') }));
        for (const catalog of [enAll, trAll]) primary(catalog, guidance);
        for (const catalog of [en, tr]) if (guidance.lines[1].fallback) render(catalog, { key: guidance.lines[1].fallback });
    }
    // Not unchanged: never a preflight stop.
    assert.equal(systemUpdatePreflightStop(bounded.replace('state=unchanged', 'state=recovery_required')), undefined);
    // The update check's previous attempt: either typed preflight stop.
    for (const code of ['update_preflight_refused', 'recovery_runtime_preflight_failed']) {
        const attempt = decodePreviousUpdateAttempt({ request_id: id, phase: 'failed', failure_code: code, finished_at: '2026-10-01T00:00:00Z' });
        assert.equal(attempt.failure_code, code);
        assert.equal(previousAttemptStopped(attempt), true);
    }
    assert.equal(previousAttemptStopped({ request_id: id, phase: 'recovered', failure_code: 'panel_start_unverified', finished_at: '2026-10-01T00:00:00Z' }), false);
    assert.equal(previousAttemptStopped(undefined), false);
});

// upd4 F6: after the last attempt failed and before the pause is recorded the
// notice keeps the first cause and says recovery is finishing; nothing is
// asked of the owner and no command is shown. O8: the pause's renewal line.
test('the last attempt finishing keeps the first cause; the pause names renewal by its recorded state', () => {
    const pending = observed('recovery_required', { reason: 'recovery_failed', automatic_recovery: 'pause_pending', previous_failure: 'recovery_failed', first_failure_code: 'panel_start_unverified' });
    assert.equal(pending.automatic_recovery, 'pause_pending');
    assert.equal(pending.first_failure_code, 'panel_start_unverified');
    const guidance = failedUpdateGuidance(pending, input());
    assert.equal(guidance.title.key, 'recovery.automatic.pausingTitle');
    assert.deepEqual(guidance.lines.map((line) => line.key), ['recovery.failure.panel_start_unverified.pending',
        'recovery.automatic.pausingHelp', 'panelUpdate.outcome.followsRecovery']);
    assert.equal(guidance.command, undefined);
    assert.doesNotMatch(primary(en, guidance).join('\n'), /must act|Keep the server's files|will try again/);
    assert.match(primary(en, guidance).join('\n'), /within about a minute/i);
    assert.match(primary(tr, guidance).join('\n'), /yaklaşık bir dakika/);
    // The hint binds to a recovery failure record only.
    assert.equal(observed('recovery_required', { automatic_recovery: 'pause_pending' }).automatic_recovery, undefined);
    const pause = (renewal) => failedUpdateGuidance(observed('recovery_required', { automatic_recovery: 'paused_retry_limit', previous_failure: 'recovery_failed', ...(renewal ? { renewal_before_update: renewal } : {}) }), input());
    assert.equal(pause('off').lines[1].key, 'recovery.automatic.renewalOff');
    assert.equal(pause('on').lines[1].key, 'recovery.automatic.renewal');
    assert.equal(pause(undefined).lines[1].key, 'recovery.automatic.renewal');
    for (const catalog of [en, tr]) {
        assert.doesNotMatch(render(catalog, { key: 'recovery.automatic.renewalOff' }), /was stopped|durduruldu\./);
        assert.match(render(catalog, { key: 'recovery.automatic.renewalOff' }), /Certbot/);
    }
});

// upd4 O7: the server's line is never the raw updater line while recovery
// runs, and the Turkish notice labels it as the server's English log line.
test('the server line drops internal tokens in every state and is labelled as English in Turkish', () => {
    const raw = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=offline panel database migration failed; its original database and work evidence are preserved detail=';
    for (const observation of [observed('recovering'), observed('failed'), null]) {
        const guidance = failedUpdateGuidance(observation, input({ message: raw }));
        assert.equal(guidance.serverMessage, reportedSummary);
    }
    assert.match(tr['panelUpdate.outcome.serverMessage'], /^Sunucunun İngilizce günlük satırı: \{message\}$/);
    assert.match(en['panelUpdate.outcome.serverMessage'], /\{message\}/);
    const tracker = readFileSync(new URL('../src/components/SystemUpdateOperation.tsx', import.meta.url), 'utf8');
    // alpha.97: while the screen copy loads the line waits ("Reading the
    // reason…"); the boot fallback only when the screen copy failed.
    // A key already in the loaded copy is shown at once; the wait is bounded.
    assert.match(tracker, /const wordsLoaded = \(value: OutcomeText\) => 'text' in value \|\| !value\.fallback \|\| screensReady \|\| t\(value\.key\) !== value\.key;/);
    assert.match(tracker, /screensFailed \|\| reasonWaitOver \? t\(value\.fallback, value\.vars\) : t\('panelUpdate\.outcome\.reasonLoading'\)/);
    assert.match(tracker, /window\.setTimeout\(\(\) => setReasonWaitOver\(true\), SYSTEM_UPDATE_REASON_WAIT_MS\)/);
});

// Frankfurt 2026-10-16: red only when the owner must act; what the server
// handles by itself is progress; the renewal step being repeated is said as
// "Finishing the update" with the attempt when it is known.
test('the outcome tone is red only when the owner must act; the repeated renewal step is finishing', () => {
    const finishing = failedUpdateGuidance(observed('recovering', { failure_code: 'update_finishing_scheduler' }), input());
    assert.equal(finishing.tone, 'progress');
    assert.deepEqual(finishing.title, { key: 'panelUpdate.finishing.title' });
    assert.deepEqual(finishing.finishing, { attempt: { current: 1, max: 3 } });
    // Before the runner's first attempt and between attempts: finishing, attempt not known.
    assert.deepEqual(failedUpdateGuidance(observed('failed', { failure_code: 'update_finishing_scheduler' }), input()).finishing, { attempt: null });
    const between = failedUpdateGuidance(observed('recovery_required', { reason: 'recovery_failed', previous_failure: 'recovery_failed',
        automatic_recovery: 'retry_scheduled', first_failure_code: 'update_finishing_scheduler' }), input());
    assert.equal(between.tone, 'progress');
    assert.deepEqual(between.finishing, { attempt: null });
    // Other recovering causes stay progress with their own wording, no finishing steps.
    const other = failedUpdateGuidance(observed('recovering', { failure_code: 'panel_start_unverified' }), input());
    assert.equal(other.tone, 'progress');
    assert.equal(other.finishing, undefined);
    // The owner must act: paused, or a recovery that could not finish.
    assert.equal(failedUpdateGuidance(observed('recovery_required', { previous_failure: 'recovery_failed',
        automatic_recovery: 'paused_retry_limit', first_failure_code: 'update_finishing_scheduler' }), input()).tone, 'danger');
    assert.equal(failedUpdateGuidance(observed('recovery_required', { previous_failure: 'recovery_failed' }), input()).tone, 'danger');
    // Verified outcomes and the read-only stop.
    assert.equal(failedUpdateGuidance(observed('succeeded', { failure_code: 'update_finishing_scheduler' }), input()).tone, 'success');
    assert.equal(failedUpdateGuidance(observed('recovered'), input()).tone, 'warning');
    assert.equal(failedUpdateGuidance(observed('failed', { failure_code: 'update_preflight_refused' }), input()).tone, 'neutral');
    // An unreadable outcome is being checked inside its limit, the owner's after it.
    const reading = failedUpdateGuidance(null, input({ reading: true }));
    assert.equal(reading.tone, 'progress');
    assert.deepEqual(reading.title, { key: 'panelUpdate.outcome.checkingTitle' });
    assert.equal(failedUpdateGuidance(null, input({ reading: false, withinLimit: true })).tone, 'progress');
    const late = failedUpdateGuidance(null, input({ reading: false, withinLimit: false }));
    assert.equal(late.tone, 'danger');
    assert.deepEqual(late.title, { key: 'panelUpdate.failed' });
    assert.deepEqual(late.lines, [{ key: 'panelUpdate.outcome.unknownResult' }]);
    // The new code is typed in the record and its guidance key exists in both languages.
    assert.equal(recoveryFailureGuidanceKey(observed('recovering', { failure_code: 'update_finishing_scheduler' })), 'recovery.failure.update_finishing_scheduler.pending');
    for (const key of ['panelUpdate.finishing.title', 'panelUpdate.finishing.body', 'panelUpdate.outcome.checkingTitle']) {
        assert.equal(typeof enAll[key], 'string', key);
        assert.equal(typeof trAll[key], 'string', key);
    }
});

// alpha.114 E7: the new version refused this server's recorded mail or DNS
// state. Nothing changed, nobody can fix it on the server and the same version
// stops the same way: the notice says that, who acts and what comes next, and
// the checker's whole line stays under Details.
test('a refused mail/DNS state says nothing changed, who acts and that the same version stops again', () => {
    const detail = "DNS state check failed: this Agent does not declare support for the PowerDNS main server's v3 DNS state; preserve that state and use a release that does. Nothing changed; preserve the DNS files.";
    const message = 'reviewed updater failed: exit status 1: ' + refusedSummary('application_compatibility', 'check_failed', detail);
    const stop = observed('failed', { failure_code: 'update_preflight_refused' });
    for (const observation of [stop, null]) {
        const guidance = failedUpdateGuidance(observation, input({ message }));
        assert.equal(guidance.state, 'unchanged');
        assert.deepEqual(guidance.lines.map((value) => value.key), ['panelUpdate.outcome.stopped', 'panelUpdate.outcome.preflightStep.application_compatibility',
            'panelUpdate.outcome.preflightNext.application_compatibility', 'panelUpdate.outcome.preflightResume.application_compatibility']);
        assert.equal(guidance.serverMessage, detail);
        const english = primary(enAll, guidance).join('\n');
        assert.match(english, /keep working on v0\.1\.0-alpha\.81/);
        assert.match(english, /Starting v0\.1\.0-alpha\.82 again stops the same way/);
        assert.match(english, /corrected in CelikPanel, not on your server/);
        assert.doesNotMatch(english, /again is safe|CELIKPANEL|class=|step=|\{/);
        const turkish = primary(trAll, guidance).join('\n');
        assert.match(turkish, /v0\.1\.0-alpha\.81 ile çalışmaya devam ediyor/);
        assert.match(turkish, /aynı yerde durur/);
        assert.doesNotMatch(turkish, /\b(The|Reason|Nothing)\b|güvenlidir|class=|step=|\{/);
    }
    // Other steps keep the safe-to-retry wording.
    const other = failedUpdateGuidance(stop, input({ message: refusedSummary('bind_compatibility', 'check_failed', 'x') }));
    assert.deepEqual(other.lines.slice(-2).map((value) => value.key), ['panelUpdate.outcome.stoppedNext', 'panelUpdate.outcome.stoppedResume']);
});

// A program a package left running stands in the Agent's group (beta.6 check,
// 23 Dec 2026): the reason line says what helps, and the generic "nothing needs
// to be done on the server" line, which says the opposite, is not shown.
test('a program left under the Agent says what is running, that nothing changed and what helps', () => {
    const detail = "Another program is still running under the panel's Agent and nothing was changed. Wait a few minutes and start the update again, or restart the server first (processes in its group: 5236,40777).";
    const message = 'reviewed updater failed: exit status 1: ' + refusedSummary('agent_processes', 'check_failed', detail);
    const stop = observed('failed', { failure_code: 'update_preflight_refused' });
    for (const observation of [stop, null]) {
        const guidance = failedUpdateGuidance(observation, input({ message }));
        assert.equal(guidance.state, 'unchanged');
        assert.deepEqual(guidance.lines.map((value) => value.key), ['panelUpdate.outcome.stopped', 'panelUpdate.outcome.preflightStep.agent_processes', 'panelUpdate.outcome.stoppedResume']);
        assert.equal(guidance.serverMessage, detail);
        const english = primary(enAll, guidance).join('\n');
        assert.match(english, /another program is still running under the panel's Agent\. Nothing was changed\./);
        assert.match(english, /restart the server first/);
        assert.doesNotMatch(english, /Nothing needs to be done|class=|step=|\{/);
        const turkish = primary(trAll, guidance).join('\n');
        assert.match(turkish, /başka bir program hâlâ çalışıyor\. Hiçbir şey değiştirilmedi\./);
        assert.match(turkish, /sunucuyu yeniden başlatın/);
        assert.doesNotMatch(turkish, /\b(The|Reason|Nothing)\b|class=|step=|\{/);
    }
});

// Real-system check of 26 Dec 2026: the Agent's own short task outlasted the wait.
test('an Agent busy with a short task says so, that nothing changed and that starting again is safe', () => {
    const detail = "The panel's Agent was busy with a short task of its own, so the update stopped before it began. Nothing was changed, and pressing the update again is safe.";
    const message = 'reviewed updater failed: exit status 1: ' + refusedSummary('agent_busy', 'check_failed', detail);
    const guidance = failedUpdateGuidance(observed('failed', { failure_code: 'update_preflight_refused' }), input({ message }));
    assert.equal(guidance.state, 'unchanged');
    assert.ok(systemUpdateFailureClosable(guidance.tone));
    assert.deepEqual(guidance.lines.map((value) => value.key), ['panelUpdate.outcome.stopped', 'panelUpdate.outcome.preflightStep.agent_busy', 'panelUpdate.outcome.stoppedResume']);
    assert.match(primary(enAll, guidance).join('\n'), /busy with a short task.*Nothing was changed.*again is safe/s);
    assert.match(primary(trAll, guidance).join('\n'), /kısa bir işiyle meşguldü.*Hiçbir şey değiştirilmedi.*güvenlidir/s);
});

// The same check: the page follows the server's proof that nothing is open,
// and nothing else opens a notice whose updater said it had begun.
test('a failure whose transaction the server proves gone can be closed at once', () => {
    const message = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=agent identity changed before freeze detail=';
    const open = failedUpdateGuidance(observed('failed'), input({ message, withinLimit: false }));
    assert.equal(open.tone, 'progress');
    const gone = failedUpdateGuidance(observed('failed'), input({ message, withinLimit: true, nothingOpen: true }));
    assert.equal(gone.tone, 'danger');
    assert.deepEqual(gone.lines.map((line) => line.key), ['panelUpdate.outcome.nothingOpen']);
    assert.match(primary(enAll, gone).join('\n'), /no unfinished update is left.*start the update again/s);
    assert.match(primary(trAll, gone).join('\n'), /yarım kalmış bir güncelleme olmadığını.*yeniden başlatabilirsiniz/s);
    // A recovery that took the request over, or a typed cause it acts on, wins.
    for (const observation of [observed('recovering'), observed('recovery_required'), observed('failed', { failure_code: 'panel_start_unverified' })]) {
        const guidance = failedUpdateGuidance(observation, input({ message, nothingOpen: true }));
        assert.ok(!guidance.lines.some((line) => line.key === 'panelUpdate.outcome.nothingOpen'));
    }
});

// D-053: this version keeps websites in a new place and is installed on a
// newly installed server. A server that holds an earlier version's folders
// (with or without websites: the lab's R2) is refused: nothing changed, the websites keep running on the current
// version, starting the same version again stops the same way, and no path or
// internal token is shown.
test('a refused earlier site layout says nothing changed and that the version is installed on a newly installed server', () => {
    const message = 'reviewed updater failed: exit status 1: ' + refusedSummary('site_layout', 'check_failed', '');
    const stop = observed('failed', { failure_code: 'update_preflight_refused' });
    for (const observation of [stop, null]) {
        const guidance = failedUpdateGuidance(observation, input({ message }));
        assert.equal(guidance.state, 'unchanged');
        assert.deepEqual(guidance.lines.map((value) => value.key), ['panelUpdate.outcome.stopped', 'panelUpdate.outcome.preflightStep.site_layout']);
        const english = primary(enAll, guidance).join('\n');
        assert.match(english, /before the installed version was changed or any service was stopped/);
        assert.match(english, /running v0\.1\.0-alpha\.81 as before/);
        assert.match(english, /holds the folders of an earlier version/);
        assert.doesNotMatch(english, /websites are in the earlier place/);
        assert.match(english, /installed only on a newly installed server/);
        assert.match(english, /Starting it again here stops the same way/);
        assert.doesNotMatch(english, /again is safe|CELIKPANEL|class=|step=|\/var\/www|subscriptions|\{/);
        const turkish = primary(trAll, guidance).join('\n');
        assert.match(turkish, /sunucuda önceki sürümün klasörleri var/);
        assert.doesNotMatch(turkish, /siteler eski yerde/);
        assert.match(turkish, /yalnız yeni kurulan sunucuya kurulur/);
        assert.match(turkish, /aynı yerde durur/);
        assert.doesNotMatch(turkish, /\b(The|Reason|Nothing)\b|güvenlidir|class=|step=|\/var\/www|\{/);
    }
});

// alpha.149 lab O3: an update refused before it started without a typed
// cause (phase=failed terminal_proof=none, the foundation preflight) kept an
// open tab locked with no close button until another browser signed in. While
// the recovery timer may still take the request over it is progress; past the
// page's limit no recovery follows, the owner's next step is theirs, and the
// notice can be closed (red, the close button and the acknowledgement).
// The lab's own message: the updater stopped before its exit handler, so no
// summary line follows its die line.
const monotonicPreflight = 'reviewed updater failed: exit status 1: !! release recovery foundation monotonic preflight failed';
test('a failed update no recovery took over becomes the owner\'s after the limit, closable', () => {
    const unattended = observed('failed');
    const lab = { message: monotonicPreflight };
    assert.equal(failedUpdateGuidance(unattended, input({ ...lab, withinLimit: true })).tone, 'progress');
    assert.equal(failedUpdateGuidance(unattended, input({ ...lab, reading: true })).tone, 'progress');
    const after = failedUpdateGuidance(unattended, input({ ...lab, withinLimit: false }));
    assert.equal(after.tone, 'danger');
    assert.equal(after.state, 'recovery');
    assert.equal(after.title.key, 'recovery.phase.failed');
    assert.equal(after.lines[0].key, 'recovery.next.failed');
    // A typed cause the server's recovery acts on keeps its own progress wording.
    for (const code of ['candidate_panel_startup_check_failed', 'panel_start_unverified']) {
        assert.equal(failedUpdateGuidance(observed('failed', { failure_code: code }), input({ withinLimit: false })).tone, 'progress');
    }
    // Recovery that has taken the request over is never made closable by time.
    assert.equal(failedUpdateGuidance(observed('recovering'), input({ withinLimit: false })).tone, 'progress');
    assert.equal(failedUpdateGuidance(observed('recovering', { waiting_for: 'starting' }), input({ withinLimit: false })).tone, 'progress');
    // The page's limit, from this browser's own record of the failure.
    const now = Date.parse('2026-11-26T12:00:00Z');
    assert.equal(systemUpdateWithinLimit(now - 1_000, now), true);
    assert.equal(systemUpdateWithinLimit(now - 119_999, now), true);
    assert.equal(systemUpdateWithinLimit(now - 120_000, now), false);
    assert.equal(systemUpdateWithinLimit(now - 600_000, now), false);
    assert.equal(systemUpdateWithinLimit(undefined, now), false);
    // Only a red, amber or neutral notice has the close button; progress has none.
    for (const tone of ['danger', 'warning', 'neutral']) assert.equal(systemUpdateFailureClosable(tone), true, tone);
    for (const tone of ['progress', 'success', null]) assert.equal(systemUpdateFailureClosable(tone), false, String(tone));
    // End to end: a minute after the failure it is progress (no close); at
    // the limit it is the owner's and closable.
    const at = (age, message = monotonicPreflight, observation = unattended) => systemUpdateFailureClosable(
        failedUpdateGuidance(observation, input({ message, withinLimit: systemUpdateWithinLimit(now - age, now) })).tone);
    assert.equal(at(60_000), false);
    assert.equal(at(120_000), true);
    assert.equal(at(121_000), true);
    // No server line at all (no message, or an updater killed while no
    // release transaction marker existed): closable at the limit.
    assert.equal(at(60_000, ''), false);
    assert.equal(at(120_000, ''), true);
    const killedOutside = 'reviewed updater failed: signal: killed: Checking the candidate release';
    assert.equal(at(60_000, killedOutside), false);
    assert.equal(at(120_000, killedOutside), true);
    // The updater said nothing changed: as before, closable at the limit.
    const unchanged = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=unchanged reason=cannot read the candidate manifest detail=';
    assert.equal(at(60_000, unchanged), false);
    assert.equal(at(120_000, unchanged), true);
    // The updater said its transaction had begun: alpha.149's notice exactly,
    // progress with the recovery's guidance and no close, at the limit and at
    // ten minutes (its recovery may still start).
    const began = 'reviewed updater failed: exit status 1: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=installer stopped detail=';
    for (const message of [began, summary,
        // The Agent's worker for an updater killed (no last "!! " line) while
        // a release transaction marker existed, or could not be read
        // (cmd/agent system_update_worker_linux.go).
        'reviewed updater failed: signal: killed: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=the updater stopped without its own summary while its release transaction was open detail=Stopping celikpanel services',
        'reviewed updater failed: signal: killed: !! CELIKPANEL_UPDATE_FAILURE code=update_failed state=recovery_required reason=the updater stopped without its own summary and its release transaction could not be checked detail=Stopping celikpanel services',
        // The fixed last lines of the exit handlers that finish an earlier
        // transaction (no summary line follows them); the Turkish one as the
        // installed Agent passes it (non-ASCII letters dropped) and whole.
        'reviewed updater failed: exit status 1: !! Bekleyen gncelleme sonulandrmas baarsz; marker korundu ve iki koordinatr durduruldu.',
        'reviewed updater failed: exit status 1: !! Bekleyen güncelleme sonuçlandırması başarısız; marker korundu ve iki koordinatör durduruldu.',
        'reviewed updater failed: exit status 1: !! Pending update finalization failed; marker preserved and both coordinators stopped.',
        'reviewed updater failed: exit status 1: !! Runtime completion is exact and durable; Certbot scheduler restoration is safely retryable.',
        'reviewed updater failed: exit status 1: !! Runtime completion remains durable; exact Certbot scheduler restoration is safely retryable.',
        'reviewed updater failed: exit status 1: !! Certbot scheduler restoration was verified, but durable marker cleanup reported an error.',
        'reviewed updater failed: exit status 1: !! Scheduler recovery evidence is missing or changed; both coordinators were stopped.',
    ]) {
        for (const age of [60_000, 120_000, 600_000]) {
            const guidance = failedUpdateGuidance(unattended, input({ message, withinLimit: systemUpdateWithinLimit(now - age, now) }));
            assert.equal(guidance.tone, 'progress', `${age} ${message}`);
            assert.equal(guidance.title.key, 'recovery.phase.failed');
            assert.deepEqual(guidance.lines.map((line) => line.key), ['recovery.next.failed', 'panelUpdate.outcome.followsRecovery']);
            assert.equal(systemUpdateFailureClosable(guidance.tone), false);
        }
    }
    // A recovery that takes the request over after the notice turned red: the
    // next observation (reconciled as the tracker does) decides again, and the
    // notice is progress with no close button.
    assert.equal(at(600_000), true);
    const takenOver = reconcileRecoveryObservation(unattended, observed('recovering', { observed_at: '2026-09-30T15:55:00Z' })).record;
    assert.equal(takenOver.phase, 'recovering');
    const following = failedUpdateGuidance(takenOver, input({ ...lab, withinLimit: false }));
    assert.equal(following.tone, 'progress');
    assert.equal(following.title.key, 'recovery.phase.recovering');
    assert.equal(at(600_000, monotonicPreflight, takenOver), false);
    // The tracker computes both through these functions.
    const tracker = readFileSync(new URL('../src/components/SystemUpdateOperation.tsx', import.meta.url), 'utf8');
    assert.match(tracker, /withinLimit: systemUpdateWithinLimit\(displayedTerminal\.completedAt, Date\.now\(\)\),/);
    assert.match(tracker, /const realFailure = displayedTerminal\?\.kind === 'failed' && systemUpdateFailureClosable\(failureTone\);/);
});

// Real-system check of 26 Dec 2026, first cut: the power went during the
// download and check, nothing was exchanged, and the notice sent the owner to
// the server's log. The Agent's proven record now has its own words.
test('an update cut off before anything was changed says so, names the running release and to press Update again', () => {
    const interrupted = '!! CELIKPANEL_UPDATE_FAILURE code=update_interrupted state=unchanged reason=the update was interrupted before anything was changed detail=';
    for (const observation of [null, observed('failed', { previous_failure: undefined })]) {
        const guidance = failedUpdateGuidance(observation, input({ message: interrupted }));
        assert.equal(guidance.state, 'unchanged');
        assert.equal(guidance.tone, 'neutral');
        assert.ok(systemUpdateFailureClosable(guidance.tone));
        assert.equal(guidance.command, undefined);
        assert.equal(guidance.serverMessage, undefined);
        const enText = primary(enAll, guidance).join('\n'), trText = primary(trAll, guidance).join('\n');
        assert.match(enText, /to v0\.1\.0-alpha\.82 was interrupted before anything was changed.*running v0\.1\.0-alpha\.81 as before/s);
        assert.match(enText, /Press “Update to v0\.1\.0-alpha\.82” again; nothing starts by itself/);
        assert.match(trText, /hiçbir şey değiştirilmeden yarıda kesildi.*v0\.1\.0-alpha\.81 sürümünü eskisi gibi/s);
        assert.match(trText, /“v0\.1\.0-alpha\.82 sürümüne güncelle” düğmesine yeniden basın/);
        // The button the sentence names is the card's own.
        assert.equal(enAll['panelUpdate.start'], 'Update to {version}');
        assert.equal(trAll['panelUpdate.start'], '{version} sürümüne güncelle');
        for (const line of guidance.lines) assert.ok(en[line.fallback], 'said by the boot catalogue until the screen part arrives');
    }
    // Any other recorded outcome is the source, not this sentence; nor is the general old record.
    for (const observation of [observed('recovering'), observed('recovered'), observed('succeeded')]) {
        assert.notEqual(failedUpdateGuidance(observation, input({ message: interrupted })).state, 'unchanged');
    }
    assert.notEqual(failedUpdateGuidance(observed('failed'), input({ message: 'system update worker stopped before proving the target build' })).state, 'unchanged');
});
