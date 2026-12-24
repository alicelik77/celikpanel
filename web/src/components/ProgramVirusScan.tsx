import { useEffect, useRef, useState, type ReactNode } from 'react';
import { AlertTriangle, Bug, Info, Loader2, ShieldCheck } from 'lucide-react';
import { Button, Checking, SudoNote } from './ui';
import { ConnectionDetails } from './ConnectionDetails';
import { CopyCommand } from './CopyCommand';
import { SaveBar } from './kit/save/SaveBar';
import { useLeaveGuard } from './kit/save/leaveGuard';
import { useSaveRun, type SaveOutcome } from './kit/save/saveRun';
import { useAuth } from '../auth/AuthContext';
import type { TranslationKey } from '../i18n/en';
import { useProgramVirusScanWords, type ProgramVirusScanKey } from '../i18n/programVirusScan';
import { apiErrorText, readApiError } from '../lib/apiError';
import { followOperation, type OperationEnd } from '../lib/confirmAction';
import { useRemote } from '../lib/remote';
import { followRequestProgress } from '../lib/requestProgress';
import { startFollowing } from '../lib/visibleReads';
import { useNavigate } from '../router';

// The switch "This program may have uploaded files checked for viruses" on
// the page of a site's program (24 Dec 2026, D-058), one for its three kinds:
// a Go or Python program, a service app and a Node.js site. Nothing is sent
// before Save. While it is on, the block says where the scanner is asked and
// whether it answers now, and when it does not, why and who does what; it
// follows the server by itself and only ever reads.
//
// Bir sitenin programının sayfasındaki tek anahtar; üç program türü için de
// aynıdır. Kaydet'e basılmadan hiçbir şey gönderilmez. Açıkken adresi ve
// tarayıcının yanıt verip vermediğini, vermiyorsa nedenini ve kimin ne
// yapacağını söyler.

export interface ProgramVirusScanView {
    program: boolean;
    allowed: boolean;
    may_change: boolean;
    known: boolean;
    applied: boolean;
    allowed_by_owner?: boolean;
    own_variable: boolean;
    socket?: string;
    variable?: string;
    file_limit_bytes?: number;
    door?: string;
    scanner?: string;
    scanner_program?: string;
    scanner_component?: string;
}

export function decodeProgramVirusScan(raw: unknown): ProgramVirusScanView {
    const view = raw as ProgramVirusScanView | null;
    if (!view || typeof view.program !== 'boolean' || typeof view.allowed !== 'boolean' || typeof view.known !== 'boolean') throw new Error('shape');
    return view;
}

type Words = (key: TranslationKey | ProgramVirusScanKey, values?: Record<string, string | number>) => string;
type Plain = (key: TranslationKey, values?: Record<string, string | number>) => string;

/** The refusals after which the choice stands all the same. */
const SAVED_ANYWAY = ['server_unknown', 'server_refused', 'restart'];

export function ProgramVirusScan({ domainId, domainName }: { domainId: number; domainName: string }) {
    const { t } = useProgramVirusScanWords();
    const { role } = useAuth();
    const url = `/api/v1/domains/${domainId}/program/virus-scan`;
    const { remote, reading, retry } = useRemote(url, decodeProgramVirusScan, { init: { cache: 'no-store' } });
    const [draft, setDraft] = useState<boolean | null>(null);
    const saving = useSaveRun();
    useEffect(() => setDraft(null), [domainId]);
    const view = remote.state === 'known' ? remote.value : null;
    const changed = !!view && draft !== null && draft !== view.allowed;
    useLeaveGuard(changed ? 1 : 0);
    const latest = useRef(retry);
    latest.current = retry;
    const following = !!view?.allowed;
    useEffect(() => (following ? startFollowing(() => latest.current()) : undefined), [following]);

    // Someone who may not see the program's settings sees nothing of this.
    if (remote.state === 'unknown' && remote.status === 403) return null;
    if (view && !view.program) return null;

    const send = (allowed: boolean) => void saving.run(async () => {
        const ended: { outcome: SaveOutcome } = { outcome: 'refused' };
        await followOperation({
            progressTitle: t('progscan.progress', { name: domainName }),
            action: async (report): Promise<OperationEnd> => {
                const progress = followRequestProgress(report, [
                    { id: 'save', label: t('progscan.step.save') },
                    { id: 'server', label: t('progscan.step.server') },
                    { id: 'restart', label: t('progscan.step.restart') },
                ], t as Plain, `progscan.${domainId}`);
                ended.outcome = 'unknown';
                try {
                    const res = await fetch(url, { method: 'PUT', headers: { 'Content-Type': 'application/json', ...progress.headers }, body: JSON.stringify({ allowed }) });
                    progress.settle(res);
                    if (!res.ok) {
                        const error = await readApiError(res);
                        const kept = SAVED_ANYWAY.includes(error.reason ?? '');
                        ended.outcome = kept ? 'saved' : 'refused';
                        if (kept) setDraft(null);
                        const said = apiErrorText(error, t as Plain, 'err.PROGRAM_VIRUS_SCAN' as TranslationKey);
                        return { state: kept ? 'failed' : 'blocked', reason: error.message && role === 'admin' && said !== error.message ? `${said} (${error.message})` : said };
                    }
                    const now = (await res.json()) as ProgramVirusScanView & { restarted?: boolean };
                    const restarted = now.restarted === true;
                    ended.outcome = 'saved';
                    setDraft(null);
                    // "Done" is said only of what the server does.
                    if (!now.known) return { state: 'unknown', reason: t('progscan.serverUnread') };
                    if (!now.applied) return { state: 'failed', reason: t(!allowed && now.allowed_by_owner ? 'progscan.byOwner' : 'progscan.notApplied') };
                    return { state: 'done', message: t(allowed ? 'progscan.done.on' : 'progscan.done.off') + (restarted ? ' ' + t('progscan.done.restarted') : '') };
                } catch {
                    return { state: 'unknown', reason: t('progscan.lost') };
                } finally {
                    progress.settle(null);
                    await latest.current();
                }
            },
        });
        return ended.outcome;
    });

    return (
        <section className="rounded-xl border border-border bg-surface p-4" data-program-virus-scan={view ? (view.allowed ? 'on' : 'off') : remote.state}>
            <div className="flex items-center gap-2">
                <Bug className="h-4 w-4 text-fg-subtle" aria-hidden="true" />
                <h4 className="text-sm font-semibold text-fg">{t('progscan.title')}</h4>
            </div>
            {!view ? (
                remote.state === 'loading' ? <Checking className="mt-2" label={t('progscan.checking')} /> : (
                    <Line tone="info" state="unread">
                        <p>{t('progscan.unread')}</p>
                        <Button className="mt-2" loading={reading} onClick={() => void retry()}>{t('progscan.again')}</Button>
                    </Line>
                )
            ) : (
                <Switch view={view} draft={draft ?? view.allowed} changed={changed} locked={saving.saving} reading={reading} admin={role === 'admin'} t={t}
                    onPick={setDraft} onApply={() => send(view.allowed)} onRead={() => void retry()} />
            )}
            {view && (
                <SaveBar className="-mx-4 rounded-b-xl px-4 pb-0" count={changed ? 1 : 0} saving={saving.saving}
                    onSave={() => send(!view.allowed)} onDiscard={() => setDraft(null)} />
            )}
        </section>
    );
}

function Switch({ view, draft, changed, locked, reading, admin, t, onPick, onApply, onRead }: {
    view: ProgramVirusScanView; draft: boolean; changed: boolean; locked: boolean; reading: boolean; admin: boolean; t: Words;
    onPick: (on: boolean) => void; onApply: () => void; onRead: () => void;
}) {
    const variable = view.variable ?? '';
    // Off, and it passes all the same: the sentence of "off" would be untrue.
    const byOwner = !draft && view.known && !!view.allowed_by_owner;
    return (
        <div className="mt-2 max-w-[75ch] space-y-3 text-sm">
            <label className="flex items-start gap-2 text-fg max-sm:min-h-11">
                <input type="checkbox" className="mt-0.5 h-4 w-4 shrink-0 accent-primary" checked={draft} disabled={locked || !view.may_change} onChange={(e) => onPick(e.target.checked)} data-program-virus-scan-switch="" />
                {t('progscan.switch')}
            </label>
            {!byOwner && <p className="text-xs text-fg-muted">{t(draft ? 'progscan.on' : 'progscan.off')}{draft && <> {t('progscan.account')}</>}</p>}
            {changed && !view.own_variable && <p className="text-xs text-fg">{t('progscan.restart')}</p>}
            {!view.known ? (
                <Line tone="info" state="server-unread">
                    <p>{t('progscan.serverUnread')}</p>
                    <Button className="mt-2" loading={reading} onClick={onRead}>{t('progscan.again')}</Button>
                </Line>
            ) : byOwner ? (
                <Line tone="info" state="by-owner">
                    <p>{t('progscan.byOwner')}</p>
                    {admin && <CopyCommand label={t('progscan.byOwnerLine')} command="sudo nano /etc/celikpanel-virus-door/list/accounts" />}
                    {admin && <SudoNote />}
                </Line>
            ) : !changed && !view.applied ? (
                <Line tone="warning" state="not-applied">
                    <p>{t('progscan.notApplied')}</p>
                    <Button className="mt-2" variant="primary" disabled={locked} onClick={onApply} data-program-virus-scan-apply="">{t('progscan.apply')}</Button>
                </Line>
            ) : draft ? <Scanner view={view} saved={!changed} admin={admin} t={t} /> : null}
            {draft && view.known && view.socket && (
                <>
                    <ConnectionDetails title={t('progscan.address')} data-program-virus-scan-address=""
                        rows={[{ id: 'socket', label: t('progscan.socket'), values: [{ text: view.socket, copyName: t('progscan.address') }] }]} />
                    <p className={`text-xs ${view.own_variable ? 'text-fg' : 'text-fg-muted'}`}>{t(view.own_variable ? 'progscan.ownVariable' : 'progscan.variable', { name: variable })}</p>
                    <p className="text-xs text-fg-muted">{t('progscan.protocol', { mb: Math.floor((view.file_limit_bytes ?? 0) / (1024 * 1024)) })}</p>
                </>
            )}
        </div>
    );
}

// Whether the scanner answers the program now; before the first Save only
// what is known of the scanner itself.
function Scanner({ view, saved, admin, t }: { view: ProgramVirusScanView; saved: boolean; admin: boolean; t: Words }) {
    const navigate = useNavigate();
    const program = view.scanner_program ?? '';
    const component = view.scanner_component ?? '';
    switch (view.scanner) {
        case 'scanning':
            if (!saved || view.door === 'open') return <Line tone="quiet" state="answers"><p>{t('progscan.answers', { program })}</p></Line>;
            return view.door === 'switched_off' ? (
                <Line tone="warning" state="door-off">
                    <p>{t('progscan.doorOff')}</p>
                    {admin && <CopyCommand label={t('progscan.asRoot')} command="sudo systemctl enable --now celikpanel-virus-door.path" />}
                    {admin && <SudoNote />}
                </Line>
            ) : (
                <Line tone="warning" state="door-closed">
                    <p>{t('progscan.doorClosed')}</p>
                    {admin && <CopyCommand label={t('progscan.asRoot')} command="sudo systemctl status celikpanel-virus-door.path celikpanel-virus-door.service" />}
                    {admin && <SudoNote />}
                </Line>
            );
        case 'signatures':
        case 'starting':
            return <Line tone="busy" state={view.scanner}><p>{t('progscan.getsReady', { program })}</p></Line>;
        case 'no_antivirus':
            return (
                <Line tone="warning" state="none">
                    <p>{t('progscan.none', { program })}</p>
                    {admin && <Button className="mt-2" onClick={() => navigate(`/components?component=${component}&install=`)}>{t('progscan.install', { program })}</Button>}
                </Line>
            );
        case 'stopped':
            return (
                <Line tone="warning" state="stopped">
                    <p>{t('progscan.stopped', { program })}</p>
                    {admin && <Button className="mt-2" onClick={() => navigate(`/components/${component}`)}>{t('progscan.openScanner', { program })}</Button>}
                </Line>
            );
        default:
            return <Line tone="info" state="unknown"><p>{t('progscan.scannerUnknown')}</p></Line>;
    }
}

const TONES = {
    quiet: [ShieldCheck, 'text-success'],
    info: [Info, 'text-fg-muted'],
    busy: [Loader2, 'text-fg-muted motion-safe:animate-spin'],
    warning: [AlertTriangle, 'text-warning'],
} as const;

function Line({ tone, state, children }: { tone: keyof typeof TONES; state: string; children: ReactNode }) {
    const [Icon, color] = TONES[tone];
    return (
        <div className="mt-2 flex items-start gap-2 text-sm text-fg" role="status" data-program-virus-scan-state={state}>
            <Icon className={`mt-0.5 h-4 w-4 shrink-0 ${color}`} aria-hidden="true" />
            <div className="min-w-0">{children}</div>
        </div>
    );
}
