import { useCallback, useEffect, useRef, useState } from 'react';
import { useI18n } from '../i18n';
import { setupMailChoiceTranslation } from '../i18n/setupMailChoice';
import type { TranslationKey } from '../i18n/en';
import { apiErrorText, packageRepairNote, readApiError, refusalText, type ApiError } from '../lib/apiError';
import { componentName } from '../lib/componentName';
import { followOperation, type OperationEnd, type OperationReport } from '../lib/confirmAction';
import type { SetupMailRemovalPreview } from '../lib/mailServerRemoval';
import { REQUEST_ID_HEADER } from '../lib/requestIdentity';
import { followRequestProgress, forget, OPERATION_STEP_HEADER, progressSteps, readRequestProgress, remember, remembered, type StepLabel } from '../lib/requestProgress';
import type { SetupComponent } from '../lib/serverSetupComponents';
import { CopyCommand } from './CopyCommand';
import { RepairableError, repairFix } from './PackageRepair';
import { Button, Checking, CouldNotCheck, Dialog, KeepWords } from './ui';

// The first setup's question when the server came with Exim (D-055's
// amendment of 19 December 2026, the owner: "ilk kurulum sorsun, postfix
// önerilen olsun"). Shown only for a row the Panel offers to remove
// (remove_offer): Postfix (recommended) removes Exim on the owner's
// confirmation here, with what is deleted shown first; Keep Exim changes
// nothing. The removal is the one Components runs (POST
// /api/v1/service/uninstall); this screen only asks, shows what it deletes,
// follows the server's steps and reads the catalogue again. Polling only
// reads: a removal is sent once, by the confirm button, and never again by
// itself (a changed answer opens the dialog to be read again).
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
const PROGRESS_POLL_MS = 1_500;

type T = (key: TranslationKey, vars?: Record<string, string | number>) => string;
// A known preview carries the Components dialog's sentences for its facts,
// already chosen. busy: the package manager was in use at every read (read
// again by itself); held: another change holds the server, so its programs
// could not be read again (read again with Retry).
type Preview = { state: 'checking' } | { state: 'known'; preview: SetupMailRemovalPreview; sentences: TranslationKey[]; vars: Record<string, string | number> }
    | { state: 'unknown' } | { state: 'busy' } | { state: 'held' } | { state: 'repair'; repair: ApiError };

// How a removal ended for the page: Exim removed (or the server changed and
// the catalogue tells the rest), left as it was, not known yet, or refused
// because what it takes changed (the dialog opens again to be read).
type Outcome = 'removed' | 'kept' | 'unknown' | 'changed';
type Ended = { end: OperationEnd; outcome: Outcome };

const pause = (ms: number) => new Promise<void>((resolve) => { setTimeout(resolve, ms); });

export const setupMailRemovalSteps = (t: T): StepLabel[] => [
    { id: 'check', label: t('setup.mailChoice.step.check'), check: true },
    { id: 'remove', label: t('setup.mailChoice.step.remove'), note: t('setup.mailChoice.step.removeNote') },
    { id: 'firewall', label: t('setup.mailChoice.step.firewall') },
    { id: 'refresh', label: t('setup.mailChoice.step.refresh') },
];

// Reads what the removal deletes: a fresh component record first when the
// stored one is older than five minutes (the preview reads only that record;
// a panel before its first setup may have none), then the preview. A scan
// refused because another change holds the server still asks the preview
// (the stored record may do); only when that has none is it "held". While
// another package operation holds the package manager its simulation answers
// "busy": read again a few times, then said as busy (and read again by the
// dialog). Reads only.
// The decoding and the sentences are the Components dialog's, taken from its
// module when the dialog opens (see ServiceList.tsx): loaded with the page
// they would put it over its route budget, and as a small shared module of
// their own they would grow the boot path.
// Silinecekleri okur; paket yöneticisi meşgulse birkaç kez yeniden okur. Yalnız okur.
async function readPreview(serviceId: string, signal?: AbortSignal): Promise<Preview> {
    try {
        const { decodeSetupMailRemovalPreview, mailQueueSentence, mailServerVars } = await import('./ServiceList');
        const scan = await fetch(SCAN_URL, { method: 'POST', cache: 'no-store', ...(signal ? { signal } : {}) });
        const held = scan.status === 409;
        if (!scan.ok && !held) return { state: 'unknown' };
        for (let attempt = 1; ; attempt += 1) {
            const res = await fetch(IMPACT_URL + encodeURIComponent(serviceId), { cache: 'no-store', ...(signal ? { signal } : {}) });
            if (!res.ok) return { state: held ? 'held' : 'unknown' };
            const body = await res.json() as { simulation?: { state?: unknown; package_repair?: unknown } | null };
            if (body?.simulation?.state === 'busy') {
                if (attempt >= BUSY_READS) return { state: 'busy' };
                await pause(BUSY_PAUSE_MS);
                continue;
            }
            const repair = packageRepairNote(body?.simulation?.package_repair);
            if (repair) return { state: 'repair', repair };
            const preview = decodeSetupMailRemovalPreview(body);
            return preview
                ? { state: 'known', preview, sentences: ['services.removal.removed.mailConfigFolder', mailQueueSentence(preview.facts)], vars: mailServerVars(preview.facts) }
                : { state: 'unknown' };
        }
    } catch {
        return { state: 'unknown' };
    }
}

// The server's own words are kept beside the sentence only on the English
// screen: they are English (review M2: no raw English on the Turkish screen).
// Sunucunun İngilizce sözü yalnız İngilizce ekranda cümlenin yanında kalır.
// (Only helpers the screens already share: a new one would add an export to the boot path.)
function reasonOf(problem: ApiError, t: T, locale: string): string {
    if (locale === 'en') return refusalText(problem, t, 'setup.mailChoice.refusedNow');
    const text = apiErrorText(problem, t, 'setup.mailChoice.refusedNow');
    return text === problem.message ? t('setup.mailChoice.refusedNow') : text;
}

// After the removal changed the server, a later step's failure says so, in
// this screen's words (review M2). The code names the step.
// Kaldırma sunucuyu değiştirdikten sonra bir adımın hatası böyle söylenir.
const AFTER: Record<string, { key: TranslationKey; state: 'failed' | 'unknown' }> = {
    FIREWALL_SYNC_FAILED: { key: 'setup.mailChoice.after.firewall', state: 'failed' },
    MAIL_FILTER_SYNC_FAILED: { key: 'setup.mailChoice.after.mailFilter', state: 'failed' },
    SERVICE_STATE_REFRESH_FAILED: { key: 'setup.mailChoice.after.refresh', state: 'unknown' },
    SERVICE_UNINSTALL_PARTIAL: { key: 'setup.mailChoice.after.partial', state: 'failed' },
};

// How the removal's answer ended, in the setup's words (D-024): done; the
// server changed and a later step failed (Exim's own state is then the
// catalogue's to tell); a refusal that changed nothing (an unmet
// prerequisite, with its next step); a failure before anything changed; or
// not known (a lost or late answer after the check). `step` is the server's
// step the answer ended at ('' before the first).
// Kaldırmanın yanıtının nasıl bittiği.
export async function endOf(res: Response, t: T, step: string, locale: string): Promise<Ended> {
    if (res.ok) {
        // The Components module was loaded when the dialog read what the removal deletes (Confirm opens only after it).
        const { answerBody } = await import('./ServiceList');
        const body = (await answerBody(res)) as { owner_files_copied?: unknown; owner_files_copy_dir?: unknown; removed_with_confirmation?: unknown; removed_packages?: unknown } | null;
        const copied = Array.isArray(body?.owner_files_copied) ? body.owner_files_copied.length : 0;
        const dir = typeof body?.owner_files_copy_dir === 'string' ? body.owner_files_copy_dir : '';
        const also = Array.isArray(body?.removed_with_confirmation) ? body.removed_with_confirmation.filter((name): name is string => typeof name === 'string') : [];
        // Every package it took, as the Agent answered (an older Agent names none here).
        const took = Array.isArray(body?.removed_packages) ? body.removed_packages.filter((name): name is string => typeof name === 'string' && name !== '') : [];
        const message = [t('setup.mailChoice.done'), ...(took.length > 0 ? [t('setup.mailChoice.doneRemoved', { packages: took.join(', ') })] : []),
            ...(also.length > 0 ? [t('setup.mailChoice.doneAlso', { packages: also.join(', ') })] : [])].join(' ');
        return {
            outcome: 'removed',
            end: { state: 'done', message, ...(copied > 0 && dir ? { kept: { title: t('setup.mailChoice.keptTitle'), rows: [t('setup.mailChoice.doneKept', { n: copied, dir })] } } : {}) },
        };
    }
    const problem = await readApiError(res);
    // The package manager refuses every change until an installation that was cut off is finished: that sentence says how.
    if (problem.vars?.command) {
        return { outcome: problem.mutationApplied ? 'removed' : 'kept', end: { state: problem.mutationApplied ? 'failed' : 'blocked', reason: apiErrorText(problem, t), actor: 'administrator', fix: repairFix(problem, { t, locale }) } };
    }
    if (problem.mutationApplied) {
        const after = AFTER[problem.code ?? ''] ?? { key: 'setup.mailChoice.after.other', state: 'failed' };
        return { outcome: 'removed', end: { state: after.state, reason: t(after.key), ...(after.state === 'failed' ? { actor: 'administrator' as const } : {}) } };
    }
    const blocked = (reason: string, outcome: Outcome = 'kept'): Ended => ({ outcome, end: { state: 'blocked', actor: 'administrator', reason } });
    switch (problem.code) {
    // The package manager would also have taken packages the removal does not
    // name: refused before anything changed, and the owner decides about them.
    // The window had shown none (it keeps Confirm closed for any), so what the
    // removal takes changed since: it opens again to be read, naming them.
    case 'REMOVAL_WOULD_REMOVE_OTHERS':
        return blocked(`${t('setup.mailChoice.refusedNow')} ${t('services.removal.sim.refused')} ${(problem.details ?? []).join(', ')}. ${t('setup.mailChoice.refusedOthers')}`, 'changed');
    // It would INSTALL packages (19 Dec 2026): said as an install; the window opens again and says for which package.
    case 'REMOVAL_WOULD_INSTALL':
        return blocked(`${t('setup.mailChoice.refusedNow')} ${t('setup.mailChoice.refusedInstallsNow', { packages: (problem.details ?? []).join(', ') })}`, 'changed');
    // What it takes changed after the owner read it: read again, never sent again.
    case 'REMOVAL_PLAN_CHANGED':
        return blocked(t('setup.mailChoice.changed'), 'changed');
    case 'REMOVAL_SIMULATION_FAILED':
        return blocked(t('setup.mailChoice.simFailed'));
    case 'REMOVAL_NOT_CONFIRMABLE':
        return blocked(t('setup.mailChoice.notConfirmable'));
    }
    const beforeChange = step === '' || step === 'check';
    // A late or lost answer once the removal had started: not known.
    if (res.status >= 500 && !beforeChange) return { outcome: 'unknown', end: { state: 'unknown', reason: t('setup.mailChoice.unknownAnswer') } };
    if (res.status >= 400 && res.status < 500) return blocked(`${reasonOf(problem, t, locale)} ${t('setup.mailChoice.blockedNext')}`);
    return { outcome: 'kept', end: { state: 'failed', reason: `${reasonOf(problem, t, locale)} ${t('setup.mailChoice.failedBeforeChange')}` } };
}

// Sends the removal once and follows it. A lost answer is reconciled from
// the same request's record on the server; nothing is sent again. An end
// that is not known is remembered and followed (onPending) until it is.
// Kaldırmayı bir kez gönderir ve izler; kaybolan yanıt aynı isteğin kaydından okunur.
async function runRemoval(report: OperationReport, serviceId: string, confirmed: string[], t: T, locale: string, onPending: (id: string) => void): Promise<Ended> {
    const labels = setupMailRemovalSteps(t);
    const progress = followRequestProgress(report, labels, t, KEY);
    const id = progress.headers[REQUEST_ID_HEADER];
    let res: Response | null = null;
    try {
        res = await fetch('/api/v1/service/uninstall', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json', ...progress.headers },
            // The packages it takes along go only as the preview named them (the Agent checks them against its own list).
            body: JSON.stringify(confirmed.length > 0 ? { service_id: serviceId, confirmed_removals: confirmed } : { service_id: serviceId }),
        });
    } catch {
        const lostAt = Date.now();
        while (Date.now() - lostAt < RECONCILE_LIMIT_MS) {
            const read = await readRequestProgress(id);
            if (read.state === 'done') {
                res = new Response(read.answer === undefined ? '{}' : JSON.stringify(read.answer), { status: read.status, headers: read.step ? { [OPERATION_STEP_HEADER]: read.step } : {} });
                break;
            }
            if (read.state === 'unknown' || read.state === 'gone') break;
            await pause(PROGRESS_POLL_MS);
        }
    }
    if (!res) {
        progress.settle(null);
        // Kept for a reload, and followed on this page until its end is known.
        remember(KEY, id);
        onPending(id);
        return { outcome: 'unknown', end: { state: 'unknown', reason: t('setup.mailChoice.unknown') } };
    }
    const step = res.headers.get(OPERATION_STEP_HEADER) ?? '';
    progress.settle(res);
    const ended = await endOf(res, t, step, locale);
    if (ended.outcome === 'unknown') {
        // The server may still be at it: Remove stays closed until that request ends.
        remember(KEY, id);
        onPending(id);
    }
    return ended;
}

// After a reload in the middle of a removal: the locked window reopens at
// the server's step, follows it to its end and says how it ended in this
// screen's words. Reads only.
// Kaldırmanın ortasında sayfa yenilenirse pencere sunucunun adımında yeniden açılır.
async function resumeRemoval(report: OperationReport, id: string, t: T, locale: string): Promise<Ended> {
    const labels = setupMailRemovalSteps(t);
    let since = Date.now();
    let step: string | undefined;
    let unreadSince: number | null = null;
    for (;;) {
        const read = await readRequestProgress(id);
        if (read.state === 'running') {
            unreadSince = null;
            if (read.step && read.step !== step) { step = read.step; since = read.since ?? Date.now(); }
            report.steps(progressSteps(labels, t, read.plan, read.step, since, 'running'));
        } else if (read.state === 'done') {
            const ok = read.status >= 200 && read.status < 300;
            report.steps(progressSteps(labels, t, read.plan, read.step, since, ok ? 'done' : 'failed', read.status));
            const res = new Response(read.answer === undefined ? '{}' : JSON.stringify(read.answer), { status: read.status });
            return endOf(res, t, read.step ?? '', locale);
        } else if (read.state === 'unknown' || read.state === 'gone') {
            report.steps(progressSteps(labels, t, read.state === 'unknown' ? read.plan : undefined, read.state === 'unknown' ? read.step : undefined, since, 'unknown'));
            return { outcome: 'unknown', end: { state: 'unknown', reason: t('setup.mailChoice.unknownAnswer') } };
        } else {
            unreadSince ??= Date.now();
            if (Date.now() - unreadSince > RECONCILE_LIMIT_MS) return { outcome: 'unknown', end: { state: 'unknown', reason: t('setup.mailChoice.unknownAnswer') } };
        }
        await pause(PROGRESS_POLL_MS);
    }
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
    const latest = useRef({ onRemoved, locale: i18n.locale });
    useEffect(() => { latest.current = { onRemoved, locale: i18n.locale }; }, [onRemoved, i18n.locale]);

    // Opens the dialog at its first frame and reads again (review should-fix 8: reset here, not only in the effect).
    const openDialog = useCallback(() => { setPreview({ state: 'checking' }); setAttempt((value) => value + 1); setOpen(true); }, []);

    // How the page goes on after a removal's window closed: the catalogue is
    // read again every time; Email is chosen (ServerSetup) only once that read
    // shows the mail server's place is free. A changed answer opens the
    // dialog to be read again, never sends again.
    // Kaldırmadan sonra katalog her zaman yeniden okunur; değişen yanıt pencereyi yeniden açar.
    const finish = useCallback((outcome: Outcome) => {
        latest.current.onRemoved(outcome === 'removed' || outcome === 'unknown');
        if (outcome === 'changed') openDialog();
    }, [openDialog]);

    // After a reload while the removal may still run (review should-fix 5).
    useEffect(() => {
        const kept = remembered(KEY);
        if (!kept) return;
        let outcome: Outcome = 'unknown';
        void (async () => {
            await followOperation({
                progressTitle: t('setup.mailChoice.progress'), tone: 'danger',
                action: async (report) => {
                    const ended = await resumeRemoval(report, kept.id, t, latest.current.locale);
                    outcome = ended.outcome;
                    return ended.end;
                },
            });
            // Still not known: followed on the page, and Remove stays closed.
            if (outcome === 'unknown') setPending(kept.id);
            else forget(KEY);
            finish(outcome);
        })();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    // A removal whose end is not known yet is read until it is; no new
    // removal is offered meanwhile, and the catalogue is read again at its end.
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
                    if (alive) { setPending(null); latest.current.onRemoved(true); }
                    return;
                }
            }
        })();
        return () => { alive = false; };
    }, [pending]);

    useEffect(() => {
        if (!open) return;
        let settled = false;
        const controller = typeof AbortController === 'undefined' ? null : new AbortController();
        let again: ReturnType<typeof setTimeout> | undefined;
        // A busy answer stays on screen while it is read again.
        setPreview((current) => (current.state === 'busy' ? current : { state: 'checking' }));
        const bound = setTimeout(() => { controller?.abort(); if (!settled) { settled = true; setPreview({ state: 'unknown' }); } }, READ_BOUND_MS);
        void readPreview(row.id, controller?.signal).then((next) => {
            if (settled) return;
            settled = true;
            setPreview(next);
            // The package manager in use: the window reads again by itself (reads only).
            if (next.state === 'busy') again = setTimeout(() => setAttempt((value) => value + 1), BUSY_PAUSE_MS * 2);
        }).finally(() => clearTimeout(bound));
        return () => { settled = true; clearTimeout(bound); if (again) clearTimeout(again); controller?.abort(); };
    }, [open, attempt, row.id]);

    const known = preview.state === 'known' ? preview.preview : null;
    const confirm = useCallback(async () => {
        const confirmed = known?.also ?? [];
        setOpen(false);
        let outcome: Outcome = 'kept';
        await followOperation({
            progressTitle: t('setup.mailChoice.progress'), tone: 'danger',
            action: async (report) => {
                const ended = await runRemoval(report, row.id, confirmed, t, latest.current.locale, setPending);
                outcome = ended.outcome;
                return ended.end;
            },
        });
        finish(outcome);
    }, [finish, known, row.id, t]);

    const facts = known?.facts;
    return <div className="space-y-3 rounded-lg border border-border bg-surface p-4 text-sm leading-6 text-fg" data-setup-mail-choice={row.id}>
        <p className="font-semibold">{t('setup.mailChoice.title')}</p>
        <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-2 rounded-lg border border-primary/40 p-3" data-setup-mail-option="postfix">
                <p className="font-medium">{t('setup.mailChoice.postfix')}</p>
                <p className="text-fg-muted">{t('setup.mailChoice.postfixHelp')}</p>
                <Button type="button" variant="primary" disabled={pending !== null} onClick={openDialog} data-setup-mail-remove="">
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
                {preview.state === 'repair' && <RepairableError error={preview.repair} onFinished={() => setAttempt((value) => value + 1)} />}
                {preview.state === 'busy' && <p role="status" data-setup-mail-busy="">{t('setup.mailChoice.busy')}</p>}
                {preview.state === 'held' && <CouldNotCheck text={t('setup.mailChoice.held')} onRetry={() => setAttempt((value) => value + 1)} />}
                {known && known.refused && <div role="alert" className="space-y-2" data-setup-mail-refused="">
                    {known.installs.length > 0 && (known.neededBy.length > 0 ? <div className="space-y-2" data-setup-mail-installs="">
                        <p><KeepWords text={t('setup.mailChoice.refusedInstalls', { packages: known.installs.join(', '), needers: known.neededBy.join(', ') })} /></p>
                        <p><KeepWords text={t('setup.mailChoice.refusedInstallsNext', { needers: known.neededBy.join(', ') })} /></p>
                        <CopyCommand command={`sudo apt-get remove ${known.neededBy.join(' ')}`} />
                    </div> : <p data-setup-mail-installs=""><KeepWords text={t('setup.mailChoice.refusedInstallsUnknown', { packages: known.installs.join(', ') })} /></p>)}
                    {known.others.length > 0 ? <>
                        <p>{t('services.removal.sim.refused')}</p>
                        <div className="flex flex-wrap gap-1.5" data-setup-mail-others="">
                            {known.others.map((pkg) => <span key={pkg} className="rounded bg-surface-2 px-2 py-0.5 font-mono text-xs text-fg">{pkg}</span>)}
                        </div>
                        <p>{t('setup.mailChoice.refusedOthers')}</p>
                    </> : known.installs.length === 0 && <p>{t('setup.mailChoice.refused')}</p>}
                </div>}
                {known && !known.refused && facts && <>
                    <p>{t('setup.mailChoice.confirmIntro')}</p>
                    <div className="flex flex-wrap gap-1.5" data-setup-mail-packages="">
                        {known.remove.map((pkg) => <span key={pkg} className="rounded bg-surface-2 px-2 py-0.5 font-mono text-xs text-fg">{pkg}</span>)}
                    </div>
                    {known.unused.length > 0 && <p data-setup-mail-unused="">{t('setup.mailChoice.alsoUnused', { packages: known.unused.join(', ') })}</p>}
                    {preview.state === 'known' && preview.sentences.map((key) =>
                        <p key={key} data-removal-sentence={key}><KeepWords text={t(key, preview.vars)} /></p>)}
                    {known.also.includes('bsd-mailx') && <div className="space-y-2" data-setup-mail-also="bsd-mailx">
                        <p><KeepWords text={t('setup.mailChoice.alsoBsdMailx')} /></p>
                        <CopyCommand command="sudo apt install bsd-mailx" />
                    </div>}
                    <p data-setup-mail-stays="">{t('setup.mailChoice.stays')}</p>
                    <p className="text-fg-muted">{t('setup.mailChoice.after')}</p>
                </>}
            </div>
        </Dialog>}
    </div>;
}
