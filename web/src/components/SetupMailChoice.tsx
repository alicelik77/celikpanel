import { useCallback, useEffect, useState } from 'react';
import { useI18n } from '../i18n';
import { setupMailChoiceTranslation } from '../i18n/setupMailChoice';
import type { TranslationKey } from '../i18n/en';
import { readApiError, refusalText } from '../lib/apiError';
import { componentName } from '../lib/componentName';
import { followOperation, type OperationEnd, type OperationReport } from '../lib/confirmAction';
import type { SetupMailRemovalPreview } from '../lib/mailServerRemoval';
import { REQUEST_ID_HEADER } from '../lib/requestIdentity';
import { followRequestProgress, forget, readRequestProgress, remember, remembered, resumeRequestProgress, type StepLabel } from '../lib/requestProgress';
import type { SetupComponent } from '../lib/serverSetupComponents';
import { CopyCommand } from './CopyCommand';
import { Button, Checking, CouldNotCheck, Dialog, KeepWords } from './ui';

// The first setup's question when the server came with Exim (D-055's
// amendment of 19 December 2026, the owner: "ilk kurulum sorsun, postfix
// önerilen olsun"). Shown only for a row the Panel offers to remove
// (remove_offer): Postfix (recommended) removes Exim on the owner's
// confirmation here, with what is deleted shown first; Keep Exim changes
// nothing. The removal is the one Components runs (POST
// /api/v1/service/uninstall); this screen only asks, shows what it deletes,
// follows the server's steps and reads the catalogue again. Polling only
// reads: a removal is sent once, by the confirm button.
// İlk kurulumun, sunucu Exim ile geldiğinde sorduğu soru. Kaldırma yalnız
// sahibin burada onayıyla, sildikleri önce gösterilerek çalışır; durum
// sorgusu yalnız okur, kaldırmayı bir kez onay düğmesi gönderir.

const KEY = 'setup.mailRemoval';
const IMPACT_URL = '/api/v1/service/removal-impact?service_id=';
const SCAN_URL = '/api/v1/managed-services/scan?max_age_seconds=300';
const READ_BOUND_MS = 40_000;
const RECONCILE_LIMIT_MS = 60_000;
const PENDING_POLL_MS = 5_000;
const BUSY_READS = 4;
const BUSY_PAUSE_MS = 2_000;

type T = (key: TranslationKey, vars?: Record<string, string | number>) => string;
// A known preview carries the Components dialog's sentences for its facts, already chosen.
type Preview = { state: 'checking' } | { state: 'known'; preview: SetupMailRemovalPreview; sentences: TranslationKey[]; vars: Record<string, string | number> } | { state: 'unknown' };

const pause = (ms: number) => new Promise<void>((resolve) => { setTimeout(resolve, ms); });

export const setupMailRemovalSteps = (t: T): StepLabel[] => [
    { id: 'check', label: t('setup.mailChoice.step.check'), check: true },
    { id: 'remove', label: t('setup.mailChoice.step.remove'), note: t('setup.mailChoice.step.removeNote') },
    { id: 'firewall', label: t('setup.mailChoice.step.firewall') },
    { id: 'refresh', label: t('setup.mailChoice.step.refresh') },
];

// Reads what the removal deletes: a fresh component record first when the
// stored one is older than five minutes (the preview reads only that record;
// a panel before its first setup may have none), then the preview. While
// another package operation holds the package manager (the setup's own
// install preview, the update check), its simulation answers "busy": the
// preview is read again a few times before it is called unread. Reads only.
// The decoding and the sentences are the Components dialog's, taken from its
// module when the dialog opens (see ServiceList.tsx): loaded with the page
// they would put it over its route budget, and as a small shared module of
// their own they would grow the boot path.
// Silinecekleri okur; paket yöneticisi meşgulse birkaç kez yeniden okur. Yalnız okur.
async function readPreview(serviceId: string, signal?: AbortSignal): Promise<Preview> {
    try {
        const { decodeSetupMailRemovalPreview, mailQueueSentence, mailServerVars } = await import('./ServiceList');
        const scan = await fetch(SCAN_URL, { method: 'POST', cache: 'no-store', ...(signal ? { signal } : {}) });
        if (!scan.ok) return { state: 'unknown' };
        for (let attempt = 1; ; attempt += 1) {
            const res = await fetch(IMPACT_URL + encodeURIComponent(serviceId), { cache: 'no-store', ...(signal ? { signal } : {}) });
            if (!res.ok) return { state: 'unknown' };
            const body = await res.json() as { simulation?: { state?: unknown } | null };
            if (body?.simulation?.state === 'busy' && attempt < BUSY_READS) { await pause(BUSY_PAUSE_MS); continue; }
            const preview = decodeSetupMailRemovalPreview(body);
            return preview
                ? { state: 'known', preview, sentences: ['services.removal.removed.mailConfigFolder', mailQueueSentence(preview.facts)], vars: mailServerVars(preview.facts) }
                : { state: 'unknown' };
        }
    } catch {
        return { state: 'unknown' };
    }
}

// How the removal's answer ended, in the setup's words (D-024): done, a
// refusal at the check before anything changed (blocked), a verified
// failure after it, or not known.
// Kaldırmanın yanıtının nasıl bittiği.
async function endOf(res: Response, t: T, prerequisite: boolean): Promise<OperationEnd> {
    if (res.ok) {
        // The Components module was loaded when the dialog read what the removal deletes (Confirm opens only after it).
        const { answerBody } = await import('./ServiceList');
        const body = (await answerBody(res)) as { owner_files_copied?: unknown; owner_files_copy_dir?: unknown } | null;
        const copied = Array.isArray(body?.owner_files_copied) ? body.owner_files_copied.length : 0;
        const dir = typeof body?.owner_files_copy_dir === 'string' ? body.owner_files_copy_dir : '';
        return {
            state: 'done', message: t('setup.mailChoice.done'),
            ...(copied > 0 && dir ? { kept: { title: t('setup.mailChoice.keptTitle'), rows: [t('setup.mailChoice.doneKept', { n: copied, dir })] } } : {}),
        };
    }
    const problem = await readApiError(res);
    // The package manager would also have taken packages the removal does not
    // name: refused before anything changed, and the owner decides about them.
    if (problem.code === 'REMOVAL_WOULD_REMOVE_OTHERS') {
        const names = (problem.details ?? []).join(', ');
        return {
            state: 'blocked', actor: 'administrator',
            reason: `${t('setup.mailChoice.refusedNow')} ${t('services.removal.sim.refused')} ${names}. ${t('setup.mailChoice.refusedOthers')}`,
        };
    }
    const reason = refusalText(problem, t, 'setup.mailChoice.refusedNow');
    if (res.status === 502 || res.status === 504) return { state: 'unknown', reason: `${reason} ${t('setup.mailChoice.failedNext')}` };
    if (prerequisite) return { state: 'blocked', actor: 'administrator', reason: `${reason} ${t('setup.mailChoice.blockedNext')}` };
    return { state: 'failed', reason: `${reason} ${t('setup.mailChoice.failedNext')}` };
}

// Sends the removal once and follows it. A lost answer is reconciled from
// the same request's record on the server; nothing is sent again.
// Kaldırmayı bir kez gönderir ve izler; kaybolan yanıt aynı isteğin kaydından okunur.
async function runRemoval(report: OperationReport, serviceId: string, t: T, onPending: (id: string) => void): Promise<OperationEnd> {
    const labels = setupMailRemovalSteps(t);
    const progress = followRequestProgress(report, labels, t, KEY);
    const id = progress.headers[REQUEST_ID_HEADER];
    let res: Response | null = null;
    try {
        res = await fetch('/api/v1/service/uninstall', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', ...progress.headers },
            body: JSON.stringify({ service_id: serviceId }),
        });
    } catch {
        const lostAt = Date.now();
        while (Date.now() - lostAt < RECONCILE_LIMIT_MS) {
            const read = await readRequestProgress(id);
            if (read.state === 'done') {
                res = new Response(read.answer === undefined ? '{}' : JSON.stringify(read.answer), { status: read.status, headers: read.step ? { 'X-CelikPanel-Operation-Step': read.step } : {} });
                break;
            }
            if (read.state === 'unknown' || read.state === 'gone') break;
            await pause(1500);
        }
    }
    if (!res) {
        progress.settle(null);
        // Kept for a reload, and followed on this page until its end is known.
        remember(KEY, id);
        onPending(id);
        return { state: 'unknown', reason: t('setup.mailChoice.unknown') };
    }
    const step = res.headers.get('X-CelikPanel-Operation-Step') ?? '';
    progress.settle(res);
    return endOf(res, t, !res.ok && (step === '' || step === 'check'));
}

export function SetupMailChoice({ row, onRemoved }: { row: SetupComponent; onRemoved: (removed: boolean) => void }) {
    const i18n = useI18n();
    // The question's own words load with this module; every other key is the shared catalogue's.
    const t: T = useCallback((key, vars) => setupMailChoiceTranslation(i18n.locale, key, vars) ?? i18n.t(key, vars), [i18n.locale, i18n.t]);
    const [open, setOpen] = useState(false);
    const [preview, setPreview] = useState<Preview>({ state: 'checking' });
    const [attempt, setAttempt] = useState(0);
    const [pending, setPending] = useState<string | null>(null);
    const program = componentName(row, t);

    // After a reload while the removal may still run: the locked window
    // reopens at the server's step and stays until it ends. Reads only.
    useEffect(() => {
        if (!remembered(KEY)) return;
        resumeRequestProgress({
            key: KEY, t, labels: () => setupMailRemovalSteps(t), progressTitle: () => t('setup.mailChoice.progress'),
            refusedSentence: 'setup.mailChoice.refusedNow', ended: () => { setPending(null); onRemoved(false); },
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    // A removal whose end is not known yet is read until it is; no new
    // removal is offered meanwhile.
    useEffect(() => {
        if (!pending) return;
        let alive = true;
        void (async () => {
            while (alive) {
                await pause(PENDING_POLL_MS);
                if (!alive) return;
                const read = await readRequestProgress(pending);
                if (read.state === 'done' || read.state === 'unknown' || read.state === 'gone') {
                    forget(KEY);
                    if (alive) { setPending(null); onRemoved(read.state === 'done' && read.status >= 200 && read.status < 300); }
                    return;
                }
            }
        })();
        return () => { alive = false; };
    }, [pending, onRemoved]);

    useEffect(() => {
        if (!open) return;
        let settled = false;
        const controller = typeof AbortController === 'undefined' ? null : new AbortController();
        setPreview({ state: 'checking' });
        const bound = setTimeout(() => { controller?.abort(); if (!settled) { settled = true; setPreview({ state: 'unknown' }); } }, READ_BOUND_MS);
        void readPreview(row.id, controller?.signal).then((next) => { if (!settled) { settled = true; setPreview(next); } }).finally(() => clearTimeout(bound));
        return () => { settled = true; clearTimeout(bound); controller?.abort(); };
    }, [open, attempt, row.id]);

    const confirm = useCallback(async () => {
        setOpen(false);
        let removed = false;
        await followOperation({
            progressTitle: t('setup.mailChoice.progress'), tone: 'danger',
            action: async (report) => {
                const end = await runRemoval(report, row.id, t, setPending);
                removed = end.state === 'done';
                return end;
            },
        });
        onRemoved(removed);
    }, [onRemoved, row.id, t]);

    const known = preview.state === 'known' ? preview.preview : null;
    const facts = known?.facts;
    return <div className="space-y-3 rounded-lg border border-border bg-surface p-4 text-sm leading-6 text-fg" data-setup-mail-choice={row.id}>
        <p className="font-semibold">{t('setup.mailChoice.title')}</p>
        <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-2 rounded-lg border border-primary/40 p-3" data-setup-mail-option="postfix">
                <p className="font-medium">{t('setup.mailChoice.postfix')}</p>
                <p className="text-fg-muted">{t('setup.mailChoice.postfixHelp')}</p>
                <Button type="button" variant="primary" disabled={pending !== null} onClick={() => { setAttempt((value) => value + 1); setOpen(true); }} data-setup-mail-remove="">
                    {t('setup.mailChoice.remove')}
                </Button>
                {pending !== null && <p className="text-fg-muted" data-setup-mail-pending="">{t('setup.mailChoice.pending')}</p>}
            </div>
            <div className="space-y-2 rounded-lg border border-border p-3" data-setup-mail-option="keep">
                <p className="font-medium">{t('setup.mailChoice.keep')}</p>
                <p className="text-fg-muted">{t('setup.mailChoice.keepHelp')}</p>
            </div>
        </div>
        {row.remove_command && <details data-setup-mail-terminal="">
            <summary className="cursor-pointer font-medium">{t('setup.mailChoice.terminal')}</summary>
            <div className="mt-2 space-y-2">
                {row.remove_deletes && <p>{t('setup.seat.deletes', { program, path: row.remove_deletes })}</p>}
                <CopyCommand command={row.remove_command} />
                <p className="text-fg-muted">{t('setup.seat.resume')}</p>
            </div>
        </details>}
        {open && <Dialog id="setup-mail-removal" tone="danger" dismissible={false} title={t('setup.mailChoice.confirmTitle')}
            actions={<>
                <Button type="button" variant="secondary" onClick={() => setOpen(false)}>{t('common.cancel')}</Button>
                <Button type="button" variant="danger" disabled={!known || known.refused} onClick={() => void confirm()} data-setup-mail-confirm="">{t('setup.mailChoice.confirm')}</Button>
            </>}>
            <div className="space-y-3 text-sm" data-setup-mail-preview={preview.state}>
                {preview.state === 'checking' && <Checking label={t('services.removal.checking', { name: program })} />}
                {preview.state === 'unknown' && <CouldNotCheck text={t('services.removal.factsUnread', { name: program })} onRetry={() => setAttempt((value) => value + 1)} />}
                {known && known.refused && <div role="alert" className="space-y-2" data-setup-mail-refused="">
                    {known.others.length > 0 ? <>
                        <p>{t('services.removal.sim.refused')}</p>
                        <div className="flex flex-wrap gap-1.5" data-setup-mail-others="">
                            {known.others.map((pkg) => <span key={pkg} className="rounded bg-surface-2 px-2 py-0.5 font-mono text-xs text-fg">{pkg}</span>)}
                        </div>
                        <p>{t('setup.mailChoice.refusedOthers')}</p>
                    </> : <p>{t('setup.mailChoice.refused')}</p>}
                </div>}
                {known && !known.refused && facts && <>
                    <p>{t('setup.mailChoice.confirmIntro')}</p>
                    <div className="flex flex-wrap gap-1.5" data-setup-mail-packages="">
                        {facts.packages.map((pkg) => <span key={pkg} className="rounded bg-surface-2 px-2 py-0.5 font-mono text-xs text-fg">{pkg}</span>)}
                    </div>
                    {preview.state === 'known' && preview.sentences.map((key) =>
                        <p key={key} data-removal-sentence={key}><KeepWords text={t(key, preview.vars)} /></p>)}
                    <p data-setup-mail-stays="">{t('setup.mailChoice.stays')}</p>
                    <p className="text-fg-muted">{t('setup.mailChoice.after')}</p>
                </>}
            </div>
        </Dialog>}
    </div>;
}
