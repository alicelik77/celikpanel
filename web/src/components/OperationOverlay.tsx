import { useEffect, useRef, useState } from 'react';
import { AlertTriangle, Loader2 as LoaderCircle, WifiOff, X } from 'lucide-react';
import { useI18n } from '../i18n';
import type { ApiError } from '../lib/apiError';
import { operationError, type ComponentOperation, type InteractionBlockView } from './ComponentOperation';
import { componentOperationGuidance, componentOperationPhaseKey, installedStepLeft, INSTALL_TOGETHER_KIND, operationFailureCommand, operationFailureSentence, removalOperationPhase, REMOVE_TOGETHER_KIND } from '../lib/componentOperationGuidance';
import { CopyCommand } from './CopyCommand';
import { PackageRepair } from './PackageRepair';
import { usePackageFinishSignal } from '../lib/packageFinishSignal';
import { Button, ErrorBanner, KeepWords } from './ui';
import { dbManagerTranslation, type DbManagerKey } from '../i18n/dbManager';
import { dbmWordsIn, decodeDbmState } from '../lib/dbManagerState';

type OperationOverlayProps = {
    view: InteractionBlockView | null;
    operation: ComponentOperation | null;
    label: string;
    submitting: boolean;
    recovering: boolean;
    refreshing: boolean;
    interrupted: boolean;
    /** The state check after a failure is refused because the server agent holds every change. */
    agentHeld?: boolean;
    /** The component being changed; the database tool's window speaks of turning it on (slice S3, decision f). */
    serviceId?: string;
};

// The database tool is turned on, never installed: its window's sentences, in place of the install ones.
// Veritabanı aracı kurulmaz, çalıştırılır: penceresi kurulum cümleleri yerine bunları söyler.
const DBM_HINTS: Partial<Record<string, DbManagerKey>> = {
    'services.operation.backgroundHint': 'dbm.op.hint',
    'services.operation.failedCheckingHint': 'dbm.op.failedHint',
    'services.operation.failedConnectionHint': 'dbm.op.failedConnectionHint',
    'services.operation.uncertainHint': 'dbm.op.uncertainHint',
    'services.operation.verifyingHint': 'dbm.op.verifyingHint',
};
const DBM_STATUS: Partial<Record<string, DbManagerKey>> = {
    'services.operation.failedChecking': 'dbm.op.failedChecking',
    'services.operation.recoveringRequest': 'dbm.op.recovering',
};

// The lock reads the operation again every 3 s while the connection is lost.
// Past this bound it no longer shows that as a short reconnect: it says the
// result is not known and what the owner can check (D-024, owner rule
// 2026-10-14). The reads go on after it; the lock stays.
// Baglanti kopukken kilit islemi her 3 sn'de yeniden okur. Bu sureden sonra
// sonuc bilinmiyor denir; okumalar surer, kilit kalir.
export const operationReconnectLimit = 60_000;

type FailureOverlayProps = {
    failure: ApiError;
    dismissLabel: string;
    onDismiss: () => void;
};

export default function OperationOverlay(props: OperationOverlayProps | FailureOverlayProps) {
    const { t, locale } = useI18n();
    const say = (key: DbManagerKey) => dbManagerTranslation(locale, key);
    const dialogRef = useRef<HTMLDivElement>(null);
    const [reconnectSlow, setReconnectSlow] = useState(false);
    // The question and the progress window of "Finish" stand below this message's
    // layer: it steps aside while they are open, whichever button opened them,
    // and goes when the packages it is about are finished.
    // "Tamamla" penceresi hangi düğmeyle açılırsa açılsın bu mesaj kenara çekilir.
    const finishing = usePackageFinishSignal();
    const finishedBefore = useRef(finishing.finished);
    const repairDone = finishing.finished > finishedBefore.current
        && 'failure' in props && !!props.failure.vars?.command;
    useEffect(() => {
        if (repairDone && 'failure' in props) props.onDismiss();
    }, [repairDone]);
    // Only this overlay's own lost connection without a recorded failure is a
    // reconnect: a recorded failure is known and keeps its own wording.
    // Yalniz kayitli hatasi olmayan kendi baglanti kaybi yeniden baglanmadir.
    const reconnecting = !('failure' in props) && !props.view && props.interrupted
        && props.operation?.status !== 'failed';

    useEffect(() => {
        dialogRef.current?.focus();
    }, []);

    useEffect(() => {
        setReconnectSlow(false);
        if (!reconnecting) return;
        const timer = window.setTimeout(() => setReconnectSlow(true), operationReconnectLimit);
        return () => window.clearTimeout(timer);
    }, [reconnecting]);

    if ('failure' in props) {
        // Decision d (slice S3): a refused turn-on of the database tool carries its state; its sentence for the
        // administrator, in the interface language, is the failure. The English message is shown only without one.
        // Reddedilen çalıştırma durumunu taşır; arayüz dilindeki cümlesi gösterilir.
        const refusal = decodeDbmState(props.failure.state);
        const command = refusal ? undefined : operationFailureCommand(props.failure);
        const dismissLabel = refusal ? say('dbm.op.dismiss') : props.dismissLabel;
        return (
            <div
                role="alert"
                className={`fixed inset-x-4 top-4 z-[90] mx-auto max-h-[calc(100dvh-2rem)] max-w-2xl overflow-y-auto rounded-xl bg-surface shadow-2xl ${finishing.open ? 'hidden' : ''}`}
            >
                <div className="relative">
                    {refusal ? (
                        <p className="rounded-lg border border-danger/30 bg-danger/10 px-3 py-2.5 pr-12 text-sm text-danger" data-dbm-refusal={refusal.code}>
                            {dbmWordsIn(refusal.words, locale)}
                        </p>
                    ) : <ErrorBanner error={props.failure} className="pr-12" sentence={operationFailureSentence(props.failure)} />}
                    {command && <div className="px-3 pt-2"><PackageRepair command={command} next="same" /></div>}
                    <p className="px-3 pb-3 pt-2 text-xs leading-5 text-fg-muted">
                        {t('services.operation.failureNextStep')}
                    </p>
                    <button
                        type="button"
                        onClick={props.onDismiss}
                        aria-label={dismissLabel}
                        title={dismissLabel}
                        className="absolute right-2 top-2 rounded-md p-1.5 text-danger transition-colors hover:bg-danger/10"
                    >
                        <X className="h-4 w-4" />
                    </button>
                </div>
            </div>
        );
    }
    const { view, operation, label, submitting, recovering, refreshing, interrupted, agentHeld } = props;
    const disconnected = view?.interrupted ?? interrupted;
    const guidance = componentOperationGuidance(operation, disconnected, recovering, refreshing, agentHeld);
    // The database tool's own window (decision f): turning on, never installing; its words are the tool's own.
    const tool = !view && operation?.kind !== REMOVE_TOGETHER_KIND && (operation?.service_id || props.serviceId) === 'dbmanager';
    const toolStatus = guidance.statusKey ? DBM_STATUS[guidance.statusKey] : undefined;
    const knownFailure = !view && guidance.failed
        ? operationError(operation?.error, tool ? say('dbm.op.failed') : t('services.operation.failed'))
        : null;
    const failureCommand = knownFailure ? operationFailureCommand(knownFailure) : undefined;
    let statusText = view?.status ?? (tool && toolStatus
        ? say(toolStatus)
        : guidance.statusKey
        ? t(guidance.statusKey)
        : t('services.operation.starting'));
    // alpha.123 (D-045): a remove-together operation says its own step, who
    // acts and how it resumes, never the install wording.
    const removal = !view && operation?.kind === REMOVE_TOGETHER_KIND ? operation : null;
    const together = removal?.package_name ? removal.package_name.split(',').join(', ') : '';
    // alpha.124: install-together says the component it is installing now
    // and what was installed first.
    const installing = !view && operation?.kind === INSTALL_TOGETHER_KIND ? operation : null;
    if (!view && !guidance.statusKey && operation) {
        if (removal) {
            const step = removalOperationPhase(removal.phase);
            statusText = t(step.key, { name: step.name });
        } else if (installing && installing.phase.startsWith('installing:')) {
            statusText = t('services.operation.phase.installingStep', { name: installing.phase.slice(11) });
        } else if (!submitting) {
            statusText = tool ? say('dbm.op.status') : t(componentOperationPhaseKey(operation.phase));
        }
    }
    const toolHint = tool ? DBM_HINTS[guidance.hintKey] : undefined;
    const hint = view?.hint ?? (toolHint ? say(toolHint) : removal && guidance.hintKey === 'services.operation.backgroundHint'
        ? t('services.operation.removeHint', { name: removal.service_id, together: together || '—' })
        : installing?.package_name && guidance.hintKey === 'services.operation.backgroundHint'
            ? t('services.operation.installTogetherHint', { together: installing.package_name.split(',').join(', ') })
            : t(guidance.hintKey));
    const held = !view && guidance.hintKey === 'services.operation.heldHint';
    const operationID = view?.operationID || operation?.id;
    const busy = view?.busy ?? (!disconnected && !knownFailure);
    const severity = view?.severity ?? (knownFailure ? 'error' : 'warning');
    const statusRole = !busy && severity === 'error' ? 'alert' : 'status';

    return (
        <div
            ref={dialogRef}
            role="dialog"
            aria-modal="true"
            aria-labelledby="component-operation-title"
            tabIndex={-1}
            className="fixed inset-0 z-[100] flex items-center justify-center bg-scrim/80 p-4 backdrop-blur-sm outline-none"
        >
            {/* On a phone the lock can be taller than the window (details, a
                message and an action): it scrolls inside the window instead of
                being cut at the top and the bottom (seen 9 Oct 2026).
                Telefonda kilit pencereden uzun olabilir: üstten ve alttan
                kesilmek yerine pencerenin içinde kayar. */}
            <div className="max-h-full w-full max-w-lg overflow-y-auto rounded-2xl border border-border-strong bg-surface p-6 text-center shadow-2xl">
                <span className={`mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl ${
                    disconnected || !busy
                        ? severity === 'error'
                            ? 'bg-danger/10 text-danger'
                            : 'bg-warning-mark/20 text-warning'
                        : 'bg-primary/10 text-primary'
                }`}>
                    {disconnected
                        ? <WifiOff className="h-7 w-7" />
                        : busy
                            ? <LoaderCircle className="h-7 w-7 animate-spin" />
                            : <AlertTriangle className="h-7 w-7" />}
                </span>
                <h2 id="component-operation-title" className="text-xl font-semibold text-fg">
                    {view?.title ?? (tool
                        ? say(knownFailure ? 'dbm.op.failedTitle' : 'dbm.op.title')
                        : removal
                        ? t(knownFailure ? 'services.operation.removeFailedTitle' : 'services.operation.removeTitle', { name: removal.service_id })
                        : t(knownFailure ? (installedStepLeft(knownFailure.code) ? 'services.operation.stepLeftTitle' : operationFailureSentence(knownFailure) ? 'services.operation.stoppedTitle' : 'services.operation.failedTitle') : 'services.operation.title', { name: label || t('services.install') }))}
                </h2>
                {/* While reconnecting the lock reads by itself: shown with motion and a
                    sentence that nothing needs pressing, for a bounded time (owner rule
                    2026-10-14). Yeniden baglanirken kilit kendisi okur; hareketle ve sinirli sure. */}
                {/* The spinner stands inline before the first word, so it stays with the
                    sentence when a narrow screen wraps it (2026-10-14: as a flex item it sat
                    apart at the left edge of a two-line centred sentence on a phone).
                    Dar ekranda cümle kırılınca da ilk sözcüğün yanında kalır. */}
                <p role={statusRole} aria-live="polite" className="mt-2 text-sm font-medium text-fg-muted">
                    {reconnecting && !reconnectSlow && <LoaderCircle className="mr-2 inline-block h-4 w-4 align-[-0.2em] text-primary motion-safe:animate-spin" aria-hidden="true" data-operation-reconnecting="" />}
                    <span data-operation-status={removal ? 'remove-together' : undefined}>{statusText}</span>
                </p>
                {reconnecting && (reconnectSlow
                    ? (
                        <p role="status" className="mt-4 rounded-lg border border-warning-mark/50 bg-warning-mark/10 px-4 py-3 text-left text-xs leading-5 text-fg" data-operation-reconnect-slow="">
                            <KeepWords text={t('services.operation.reconnectSlow')} />
                            <span className="mt-1 block text-xs text-fg-muted" data-sudo-note="">{t('common.sudoNote')}</span>
                        </p>
                    )
                    : (
                        <p className="mt-2 text-sm leading-6 text-fg-muted">
                            {t('services.operation.reconnectingAuto')}
                        </p>
                    ))}
                {/* Who acts and what to do stands before the error's own lines (D-024). */}
                {held && (
                    <p role="status" className="mt-4 rounded-lg border border-warning-mark/50 bg-warning-mark/10 px-4 py-3 text-left text-sm leading-6 text-fg" data-operation-held="">
                        <KeepWords text={hint} />
                        <span className="mt-1 block text-xs text-fg-muted" data-sudo-note="">{t('common.sudoNote')}</span>
                    </p>
                )}
                {view?.details && view.details.length > 0 && (
                    <dl className="mt-4 grid grid-cols-1 gap-2 text-left text-xs sm:grid-cols-3">
                        {view.details.map((detail) => (
                            <div key={detail.label} className="rounded-lg border border-border bg-surface-2 px-3 py-2">
                                <dt className="text-fg-subtle">{detail.label}</dt>
                                <dd className="mt-1 break-words font-semibold text-fg">{detail.value}</dd>
                            </div>
                        ))}
                    </dl>
                )}
                {knownFailure && (
                    <div className="mt-4 text-left">
                        <ErrorBanner error={{ ...knownFailure, action: undefined }} sentence={operationFailureSentence(knownFailure)} />
                        {failureCommand && <CopyCommand command={failureCommand} />}
                    </div>
                )}
                {view?.message && (
                    <p
                        role={severity === 'error' ? 'alert' : 'status'}
                        className={`mt-4 rounded-lg border px-4 py-3 text-left text-xs leading-5 ${
                            severity === 'error'
                                ? 'border-danger/30 bg-danger/5 text-danger'
                                : 'border-warning-mark/50 bg-warning-mark/10 text-warning'
                        }`}
                    >
                        {view.message}
                    </p>
                )}
                {view?.action && (
                    <div className="mt-4 flex justify-center">
                        <Button variant="secondary" loading={view.action.busy} onClick={view.action.onAct}>
                            {view.action.label}
                        </Button>
                    </div>
                )}
                {hint && !held && (
                    <p className="mt-4 rounded-lg border border-border bg-surface-2 px-4 py-3 text-xs leading-5 text-fg-subtle">
                        {hint}
                    </p>
                )}
                {disconnected && <div className="mt-5 space-y-2">
                    <Button variant="secondary" onClick={() => window.location.reload()}>{t('common.reloadPage')}</Button>
                    <p className="text-xs leading-5 text-fg-muted">{tool ? say('dbm.op.reloadHelp') : t('services.operation.reloadHelp')}</p>
                </div>}
                {operationID && (
                    <p className="mt-3 font-mono text-xs text-fg-subtle">
                        {view?.operationID ?? t('services.operation.id', { id: operationID })}
                    </p>
                )}
            </div>
        </div>
    );
}
