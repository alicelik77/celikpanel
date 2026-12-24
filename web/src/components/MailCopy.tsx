import { useEffect, useRef, useState } from 'react';
import { Copy, Plus, X } from 'lucide-react';
import { showToast } from './Toast';
import { Button, Dialog, inputClass } from './ui';
import { PasswordInput } from './PasswordInput';
import { passwordAcceptable } from '../lib/passwordPolicy';
import { apiErrorText, readApiError, type ApiError } from '../lib/apiError';
import { formatDate } from '../lib/dateFormat';
import { sizeWord } from './kit/words';
import { useRemote } from '../lib/remote';
import { confirmAction } from '../lib/confirmAction';
import { useMailCopyWords, type MailCopyWordKey } from '../i18n/mailCopy';
import { MailboxSizeField } from './MailboxSizeField';
import { MAILBOX_DEFAULT_MB, MAILBOX_NO_LIMIT, draftToMb, mailboxSizeText, sizeDraft, type MailboxSizeDraft } from '../lib/mailboxSize';

// Copy mail from another server (20 Dec 2026): the action on a domain's Mail
// section, its window, and the last run's line. A lazily loaded part of its
// own. The server copies the messages of mailboxes at another host (read over
// IMAP on 993, only read) into the mailboxes of the same addresses here. The
// window never keeps a password: it is sent in the request body to check or
// start, and forgotten when the window closes. The runs live on the server;
// this page only reads them, so a closed browser changes nothing.
//
// Başka sunucudan posta kopyalama: eylem, pencere ve son kopyalamanın satırı.
// Parola yalnız istek gövdesinde gider; pencere kapanınca unutulur.

export interface MailCopyAccount { id: number; address: string; quota_mb: number }

interface CheckResult {
    address: string; exists: boolean; signed_in: boolean; class: string; code: string; folder?: string;
    cert_names: string[] | null; folders: number; messages: number; bytes: number; needed_bytes: number;
    here_used_bytes: number; here_limit_bytes: number; here_room_bytes: number; fits: boolean;
    /** The disk's own room (20 Dec 2026; 0 when not known) and, when it does not fit, which room is too small. */
    here_disk_room_bytes?: number; room_reason?: '' | 'mailbox' | 'disk';
    /** An earlier copy of this mailbox reached copying: copying again also deletes here what the old server deleted since. */
    copied_before?: boolean;
}

export interface MailCopyRun {
    id: string; batch_id: string; account_id: number; address: string; old_host: string; state: 'waiting' | 'copying' | 'done' | 'stopped';
    class: string; code: string; cert_names: string[]; folders_done: number; folders_total: number;
    messages_copied: number; messages_total: number; created_at: string; started_at: string; finished_at: string;
    /** How much the copy has read from the old server so far (20 Dec 2026; 0 or absent: not said). */
    bytes_read?: number;
}

interface Line {
    key: number; accountId: number; local: string; size: MailboxSizeDraft; password: string; showUser: boolean; oldUser: string;
    newPassword: string; checking: boolean; result: CheckResult | null; problem: string;
}

const PARALLEL = 2;

export function decodeMailCopyRuns(raw: unknown): MailCopyRun[] {
    const value = raw as { runs?: unknown } | null;
    if (!value || !Array.isArray(value.runs)) throw new Error('mail copy runs outside the contract');
    return value.runs as MailCopyRun[];
}

/** A stored UTC time ("2026-12-20 08:00:00") as a Date input. */
function utc(value: string): string {
    return /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/.test(value) ? `${value.replace(' ', 'T')}Z` : value;
}

/** Who acts for a reason code. */
function whoActs(code: string): MailCopyWordKey {
    switch (code) {
        case 'PORT_CLOSED': case 'CERTIFICATE_EXPIRED': case 'CERTIFICATE_NOT_TRUSTED': case 'TLS_FAILED': case 'SIGN_IN_UNAVAILABLE':
        case 'FOLDER_LAYOUT_UNSUPPORTED':
            return 'mcopy.who.oldProvider';
        case 'MAIL_STORE_UNSUPPORTED': case 'MAILBOX_UNKNOWN': case 'COMMAND_REFUSED': case 'MAILBOX_SIZE_UNREADABLE': case 'DISK_NEARLY_FULL':
            return 'mcopy.who.admin';
    }
    return 'mcopy.who.you';
}

/** A reason code's own sentence and who acts. The tool's and the server's
 * own words are never shown: they are in the logs. */
function useReason() {
    const { t } = useMailCopyWords();
    return (code: string, host: string, names: string[] | null | undefined, vars?: Record<string, string>) => {
        const base = `mcopy.code.${code}`;
        const folder = vars?.folder ?? '';
        const key = (folder && code === 'FOLDER_LAYOUT_UNSUPPORTED' ? `${base}.folder` : base) as MailCopyWordKey;
        const text = t(key, { ...vars, host, folder, names: (names ?? []).join(', ') || '-' });
        return text === key ? t('mcopy.code.other') : `${text} ${t(whoActs(code))}`;
    };
}

/** A refused request in the reader's language: the copy's own sentence for its
 * codes, the panel's sentence for its other codes, never its English text. */
function useExplain() {
    const { t } = useMailCopyWords();
    const reason = useReason();
    return (problem: ApiError, host: string) => {
        if (problem.code && t(`mcopy.code.${problem.code}` as MailCopyWordKey) !== `mcopy.code.${problem.code}`) {
            return reason(problem.code, host, null, problem.vars);
        }
        if (problem.code) {
            const text = apiErrorText(problem, t);
            if (text !== problem.message) return text;
        }
        return t('mcopy.problem.other');
    };
}

/** The action, its window and the last run's line, for a domain's Mail section. */
// The action and its hint stand in the row above the list of mailboxes, beside
// "Create an address" (24 Dec 2026); the window they open is the section's.
export function MailCopyOpen({ onOpen }: { onOpen: () => void }) {
    const { t } = useMailCopyWords();
    return <Button icon={Copy} aria-describedby="mail-copy-hint" onClick={onOpen}>{t('mcopy.open')}</Button>;
}

export function MailCopyHint() {
    const { t } = useMailCopyWords();
    return <p id="mail-copy-hint" className="text-xs text-fg-muted" data-mail-copy-hint="">{t('mcopy.openHint')}</p>;
}

export default function MailCopySection({ domainId, domainName, readOnly, accounts, onMailboxesChanged, copyFor, onCopyForTaken }: {
    domainId: number; domainName: string; readOnly: boolean; accounts: MailCopyAccount[]; onMailboxesChanged: () => void;
    /** The window was asked for (at: when): for one mailbox (a row's "Copy its mail…") or, with accountId 0, for all of them. */
    copyFor?: { accountId: number; at: number } | null;
    /** Called once the window took copyFor, so it does not open again by itself. */
    onCopyForTaken?: () => void;
}) {
    const { t } = useMailCopyWords();
    const url = `/api/v1/domains/${domainId}/mail/copy`;
    const runsRead = useRemote(url, decodeMailCopyRuns);
    const runs = runsRead.remote.state === 'known' ? runsRead.remote.value : [];
    const active = runs.some((run) => run.state === 'waiting' || run.state === 'copying');
    const [open, setOpen] = useState<{ host: string; only?: number } | null>(null);
    const retry = runsRead.retry;
    // The window opens at the old server's name; asked for from a mailbox's row,
    // the mailbox step then holds that mailbox's line alone.
    useEffect(() => {
        if (!copyFor) return;
        if (!readOnly) setOpen({ host: '', only: copyFor.accountId });
        onCopyForTaken?.();
    }, [copyFor, readOnly, onCopyForTaken]);
    // While a run waits or copies the line reads again by itself; reading
    // never starts or changes a run.
    useEffect(() => {
        if (!active) return;
        const timer = window.setInterval(() => void retry(), 3000);
        return () => window.clearInterval(timer);
    }, [active, retry]);
    return (
        <div data-mail-copy="">
            {runsRead.remote.state === 'unknown' && <p className="mb-3 text-xs text-fg-muted">{t('mcopy.readFailed')}</p>}
            {runs.length > 0 && (
                <MailCopyRuns domainId={domainId} runs={runs} readOnly={readOnly} onChanged={() => void retry()}
                    onAgain={(host) => setOpen({ host })} />
            )}
            {open && (
                <MailCopyDialog domainId={domainId} domainName={domainName} initialHost={open.host}
                    accounts={open.only ? accounts.filter((account) => account.id === open.only) : accounts}
                    onClose={() => setOpen(null)}
                    onStarted={() => { onMailboxesChanged(); void retry(); }} />
            )}
        </div>
    );
}

function MailCopyRuns({ domainId, runs, readOnly, onChanged, onAgain }: {
    domainId: number; runs: MailCopyRun[]; readOnly: boolean; onChanged: () => void; onAgain: (host: string) => void;
}) {
    const { t, locale } = useMailCopyWords();
    const reason = useReason();
    const explain = useExplain();
    const [stopping, setStopping] = useState(false);
    const activeRun = runs.find((run) => run.state === 'waiting' || run.state === 'copying');
    const active = activeRun !== undefined;
    // The header names the server a waiting or copying run reads; otherwise the last one's.
    const host = activeRun?.old_host ?? runs[runs.length - 1]?.old_host ?? '';
    // Stop stops every run of this domain that waits or copies.
    const stop = async () => {
        setStopping(true);
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/mail/copy/stop`, {
                method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}',
            });
            if (!res.ok) showToast('error', explain(await readApiError(res), host));
            else if (((await res.json()) as { stopping?: number }).stopping === 0) showToast('info', t('mcopy.stopNothing'));
        } catch {
            showToast('error', t('mcopy.code.AGENT_UNREACHABLE'));
        } finally {
            setStopping(false);
            onChanged();
        }
    };
    return (
        <section className="mb-4 rounded-lg border border-border bg-surface-2/40 p-3 text-sm" aria-live="polite" data-mail-copy-runs={active ? 'active' : 'ended'}>
            <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                <h3 className="font-medium text-fg">{t(active ? 'mcopy.line.running' : 'mcopy.line.title', { host })}</h3>
                {!readOnly && (active
                    ? <Button variant="danger" loading={stopping} onClick={() => void stop()}>{stopping ? t('mcopy.stopping') : t('mcopy.stop')}</Button>
                    : <Button onClick={() => onAgain(host)}>{t('mcopy.again')}</Button>)}
            </div>
            <ul className="space-y-1.5">
                {runs.map((run) => {
                    const day = formatDate(utc(run.finished_at || run.created_at), locale);
                    let text: string;
                    // While no whole message has come yet the mail store reads every
                    // message's header first: the amount read moves, the counter not.
                    const read = run.bytes_read ?? 0;
                    const headers = run.state === 'copying' && run.folders_total > 0 && run.messages_copied === 0 && run.messages_total > 0;
                    if (run.state === 'waiting') text = t('mcopy.state.waiting');
                    else if (run.state === 'copying') text = run.folders_total > 0
                        ? t(read > 0 ? 'mcopy.state.copyingRead' : 'mcopy.state.copying', {
                            folder: Math.max(run.folders_done, 1), folders: run.folders_total, messages: run.messages_copied, total: run.messages_total,
                            read: sizeWord(read, locale),
                        })
                        : t('mcopy.state.copyingStart');
                    // The done line always says to copy again for mail that arrived
                    // meanwhile: measured, the tool also ends well when it did not
                    // see all of it (OLD_CHANGED_DURING_COPY says the same).
                    else if (run.state === 'done') text = run.messages_total > 0
                        ? t('mcopy.state.done', { host: run.old_host, day, n: run.messages_total })
                        : t('mcopy.state.doneNothing', { host: run.old_host, day });
                    else text = `${t(run.code === 'STOPPED_BY_PERSON' ? 'mcopy.kind.stopped' : `mcopy.kind.${run.class || 'unknown'}` as MailCopyWordKey)}: ${reason(run.code, run.old_host, run.cert_names)}`;
                    return (
                        <li key={run.id} className="flex flex-wrap gap-x-2" data-mail-copy-run={run.state}>
                            <span className="break-all font-medium text-fg">{run.address}</span>
                            <span className={run.state === 'stopped' && run.code !== 'STOPPED_BY_PERSON' ? 'text-danger' : 'text-fg-muted'}>{text}</span>
                            {headers && <span className="basis-full text-xs text-fg-muted" data-mail-copy-headers="">{t('mcopy.state.headers')}</span>}
                        </li>
                    );
                })}
            </ul>
        </section>
    );
}

let lineKeys = 0;
function newLine(account: MailCopyAccount | null): Line {
    lineKeys += 1;
    return {
        key: lineKeys, accountId: account?.id ?? 0, local: account ? account.address.split('@')[0] : '', size: sizeDraft(account?.quota_mb ?? MAILBOX_DEFAULT_MB),
        password: '', showUser: false, oldUser: '', newPassword: '', checking: false, result: null, problem: '',
    };
}

function MailCopyDialog({ domainId, domainName, accounts, initialHost, onClose, onStarted }: {
    domainId: number; domainName: string; accounts: MailCopyAccount[]; initialHost: string; onClose: () => void; onStarted: () => void;
}) {
    const { t, locale } = useMailCopyWords();
    const reason = useReason();
    const explain = useExplain();
    const [step, setStep] = useState<'server' | 'mailboxes'>(initialHost ? 'mailboxes' : 'server');
    const [host, setHost] = useState(initialHost);
    const [lines, setLines] = useState<Line[]>(() => accounts.map((account) => newLine(account)));
    const [paste, setPaste] = useState('');
    const [pasteNote, setPasteNote] = useState('');
    const [busy, setBusy] = useState('');
    const [failure, setFailure] = useState('');
    const linesRef = useRef(lines);
    linesRef.current = lines;
    // Passwords are dropped with the window.
    useEffect(() => () => { linesRef.current = []; }, []);

    const update = (key: number, change: Partial<Line>) =>
        setLines((all) => all.map((line) => (line.key === key ? { ...line, ...change } : line)));
    const addressOf = (line: Line) => `${line.local.trim().toLowerCase()}@${domainName}`;
    const isNew = (line: Line) => line.accountId === 0;
    const needsNewPassword = (line: Line) => isNew(line) && line.password !== '' && !passwordAcceptable(line.password, 'mailbox');
    const filled = lines.filter((line) => line.password !== '' && line.local.trim() !== '' && (!isNew(line) || draftToMb(line.size) !== null));

    const applyPaste = () => {
        let done = 0;
        let skipped = 0;
        const next = [...lines];
        for (const raw of paste.split(/\r?\n/)) {
            const text = raw.trim();
            if (!text) continue;
            const at = text.search(/\s/);
            const address = (at > 0 ? text.slice(0, at) : '').toLowerCase();
            const password = at > 0 ? text.slice(at).trim() : '';
            const local = address.endsWith(`@${domainName}`) ? address.slice(0, -(domainName.length + 1)) : '';
            if (!local || !password) { skipped += 1; continue; }
            const index = next.findIndex((line) => line.local.toLowerCase() === local);
            if (index >= 0) next[index] = { ...next[index], password, result: null, problem: '' };
            else next.push({ ...newLine(null), local, password });
            done += 1;
        }
        setLines(next);
        setPaste('');
        setPasteNote([done ? t('mcopy.pasteDone', { n: done }) : '', skipped ? t('mcopy.pasteSkipped', { n: skipped, domain: domainName }) : ''].filter(Boolean).join(' '));
    };

    const checkOne = async (line: Line) => {
        update(line.key, { checking: true, result: null, problem: '' });
        try {
            const res = await fetch(`/api/v1/domains/${domainId}/mail/copy/check`, {
                method: 'POST', headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    host: host.trim(), account_id: line.accountId, address: isNew(line) ? addressOf(line) : '',
                    old_user: line.showUser ? line.oldUser.trim() : '', password: line.password,
                    ...(isNew(line) ? { quota_mb: draftToMb(line.size) } : {}),
                }),
            });
            if (!res.ok) {
                const problem: ApiError = await readApiError(res);
                update(line.key, { checking: false, problem: explain(problem, host) });
                return;
            }
            update(line.key, { checking: false, result: (await res.json()) as CheckResult });
        } catch {
            update(line.key, { checking: false, problem: t('mcopy.code.AGENT_UNREACHABLE') });
        }
    };

    const checkAll = async () => {
        setFailure('');
        const queue = [...filled];
        const worker = async () => {
            for (let line = queue.shift(); line; line = queue.shift()) await checkOne(line);
        };
        await Promise.all(Array.from({ length: PARALLEL }, worker));
    };

    const ready = filled.filter((line) => line.result?.signed_in && line.result.fits && (!needsNewPassword(line) || passwordAcceptable(line.newPassword, 'mailbox')));
    const toCreate = ready.filter(isNew);
    const sizeOf = (line: Line) => {
        const mb = draftToMb(line.size);
        return mb === MAILBOX_NO_LIMIT ? t('mail.size.noLimit') : mailboxSizeText(mb ?? 0, locale);
    };
    // The disk is shared (20 Dec 2026): what the ready mailboxes need together,
    // against the smallest disk room their checks read. The server refuses the
    // same way; saying it here keeps Start from starting part of them.
    const diskRooms = ready.map((line) => line.result?.here_disk_room_bytes ?? 0).filter((room) => room > 0);
    const diskRoom = diskRooms.length > 0 ? Math.min(...diskRooms) : 0;
    const needTogether = ready.reduce((sum, line) => sum + Math.max(line.result?.needed_bytes ?? 0, 0), 0);
    const overDisk = ready.length > 1 && diskRoom > 0 && needTogether > diskRoom;

    const start = async () => {
        setFailure('');
        // Copying a mailbox again also deletes here what the old server deleted
        // since the last copy: the panel's own question first, naming only
        // those mailboxes. The server refuses them without copy_again.
        const again = ready.filter((line) => !isNew(line) && line.result?.copied_before);
        if (again.length > 0 && !(await confirmAction({
            title: t('mcopy.confirm.title'), tone: 'danger',
            message: `${t('mcopy.confirm.list', { list: again.map(addressOf).join(', ') })}\n\n${t('mcopy.confirm.warn')}`,
            lost: [t('mcopy.confirm.lost')], kept: [t('mcopy.confirm.kept')],
            confirmLabel: t('mcopy.confirm.yes'), cancelLabel: t('mcopy.confirm.no'),
        }))) return;
        const started: { account_id: number; old_user: string; password: string; copy_again?: boolean }[] = [];
        try {
            for (const line of ready) {
                let accountId = line.accountId;
                if (isNew(line)) {
                    const address = addressOf(line);
                    setBusy(t('mcopy.creating', { address }));
                    const res = await fetch(`/api/v1/domains/${domainId}/mail/accounts`, {
                        method: 'POST', headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ address, password: needsNewPassword(line) ? line.newPassword : line.password, quota_mb: draftToMb(line.size) }),
                    });
                    if (!res.ok) {
                        const problem = await readApiError(res);
                        update(line.key, { problem: t('mcopy.createFailed', { address, reason: explain(problem, host) }) });
                        continue;
                    }
                    const data = (await res.json()) as { id?: number };
                    if (!data.id) continue;
                    accountId = data.id;
                    update(line.key, { accountId });
                }
                started.push({
                    account_id: accountId, old_user: line.showUser ? line.oldUser.trim() : '', password: line.password,
                    ...(again.includes(line) ? { copy_again: true } : {}),
                });
            }
            if (started.length === 0) { setFailure(t('mcopy.startFailed')); return; }
            setBusy(t('mcopy.starting'));
            const res = await fetch(`/api/v1/domains/${domainId}/mail/copy/start`, {
                method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ host: host.trim(), lines: started }),
            });
            started.length = 0;
            if (!res.ok) { setFailure(`${t('mcopy.startFailed')} ${explain(await readApiError(res), host)}`); return; }
            showToast('success', t('mcopy.started'));
            onStarted();
            onClose();
        } finally {
            started.length = 0;
            setBusy('');
        }
    };

    const lineResult = (line: Line) => {
        const r = line.result;
        if (line.problem) return <p className="text-xs text-danger" role="alert">{line.problem}</p>;
        if (!r) return null;
        if (!r.signed_in) return <p className="text-xs text-danger" role="alert">{reason(r.code, host, r.cert_names, r.folder ? { folder: r.folder } : undefined)}</p>;
        // The room is what may still be copied in: the limit less the part
        // kept free for new mail (or, without a limit, the disk above its floor).
        const room = Math.max(r.here_room_bytes, 0);
        const need = sizeWord(r.needed_bytes, locale);
        // Which room is too small: the server's disk (whatever the mailbox's
        // size) or the mailbox's size.
        const fit = r.fits
            ? (r.exists ? t('mcopy.result.fits', { free: sizeWord(room, locale) })
                : r.here_limit_bytes > 0 ? t('mcopy.result.fitsNew', { limit: sizeWord(r.here_limit_bytes, locale) })
                    : t('mcopy.result.fitsNewNoLimit', { free: sizeWord(room, locale) }))
            : r.room_reason === 'disk' ? t('mcopy.result.diskSmall', { need, room: sizeWord(Math.max(r.here_disk_room_bytes ?? 0, 0), locale) })
                : (r.exists ? t('mcopy.result.tooSmall', { need, free: sizeWord(room, locale) })
                    : t('mcopy.result.tooSmallNew', { need, limit: sizeWord(r.here_limit_bytes, locale) }));
        return (
            <p className={`text-xs ${r.fits ? 'text-fg-muted' : 'text-danger'}`}>
                {t('mcopy.result.ok', { folders: r.folders, messages: r.messages, size: sizeWord(r.bytes, locale) })} {fit}
                {r.exists && r.here_used_bytes > 0 && <span className="mt-1 block" data-mail-copy-twice="">{t('mcopy.result.twice')}</span>}
                {r.copied_before && <span className="mt-1 block text-fg" data-mail-copy-again="">{t('mcopy.result.again')}</span>}
            </p>
        );
    };

    const anyChecking = lines.some((line) => line.checking);
    return (
        <Dialog id="mail-copy" title={t('mcopy.title')} icon={Copy} width="xl" busy={busy !== ''} onDismiss={onClose}
            onSubmit={(event) => { event.preventDefault(); if (step === 'server' && host.trim()) setStep('mailboxes'); }}
            actions={step === 'server' ? (
                <>
                    <Button type="button" onClick={onClose}>{t('mcopy.close')}</Button>
                    <Button type="submit" variant="primary" disabled={!host.trim()}>{t('mcopy.next')}</Button>
                </>
            ) : (
                <>
                    <Button type="button" onClick={() => setStep('server')} disabled={busy !== ''}>{t('mcopy.back')}</Button>
                    <Button type="button" onClick={() => void checkAll()} loading={anyChecking} disabled={filled.length === 0 || busy !== ''}>
                        {anyChecking ? t('mcopy.checking') : t('mcopy.check')}
                    </Button>
                    <Button type="button" variant="primary" onClick={() => void start()} loading={busy !== ''} disabled={ready.length === 0 || anyChecking || overDisk}>
                        {busy || t('mcopy.start')}
                    </Button>
                </>
            )}>
            {step === 'server' ? (
                <div className="space-y-3">
                    <p className="text-sm text-fg-muted">{t('mcopy.intro')}</p>
                    <label className="block">
                        <span className="mb-1 block text-xs text-fg-muted">{t('mcopy.host')}</span>
                        <input className={`${inputClass} field-lg`} value={host} onChange={(event) => setHost(event.target.value)}
                            autoComplete="off" spellCheck={false} placeholder="imap.example.com" autoFocus data-mail-copy-host="" />
                        <span className="mt-1 block text-xs text-fg-subtle">{t('mcopy.hostHint')}</span>
                    </label>
                </div>
            ) : (
                <div className="space-y-4" data-mail-copy-step="mailboxes">
                    <p className="text-xs text-fg-muted">{host} : 993</p>
                    <ul className="space-y-3">
                        {lines.map((line) => (
                            <li key={line.key} className="rounded-md border border-border p-2" data-mail-copy-line={isNew(line) ? 'new' : 'existing'}>
                                <div className="flex flex-wrap items-end gap-2">
                                    <div className="min-w-[14rem]">
                                        <span className="mb-1 block text-xs text-fg-muted">{isNew(line) ? t('mcopy.newLocal') : t('mcopy.address')}</span>
                                        {isNew(line) ? (
                                            <span className="flex items-center gap-1">
                                                <input className={`${inputClass} field-sm`} value={line.local} autoComplete="off"
                                                    onChange={(event) => update(line.key, { local: event.target.value, result: null })} />
                                                <span className="text-sm text-fg-muted">@{domainName}</span>
                                            </span>
                                        ) : <span className="block break-all py-1.5 text-sm text-fg">{addressOf(line)}</span>}
                                    </div>
                                    <label className="block">
                                        <span className="mb-1 block text-xs text-fg-muted">{t('mcopy.oldPassword')}</span>
                                        {/* Only read at the old server: no browser or password manager is asked to keep it. */}
                                        <PasswordInput value={line.password} autoComplete="off" size="md" data-1p-ignore="" data-lpignore="true" data-bwignore=""
                                            data-form-type="other" onChange={(value) => update(line.key, { password: value, result: null, problem: '' })} />
                                    </label>
                                    {isNew(line) && (
                                        <div className="block">
                                            <span className="mb-1 block text-xs text-fg-muted">{t('mcopy.size')}</span>
                                            <MailboxSizeField value={line.size} label={t('mcopy.size')}
                                                onChange={(size) => update(line.key, { size, result: null })} />
                                        </div>
                                    )}
                                    {isNew(line) && (
                                        <Button type="button" icon={X} aria-label={t('mcopy.remove')} onClick={() => setLines((all) => all.filter((item) => item.key !== line.key))} />
                                    )}
                                </div>
                                {line.showUser ? (
                                    <label className="mt-2 block">
                                        <span className="mb-1 block text-xs text-fg-muted">{t('mcopy.oldUser')}</span>
                                        <input className={`${inputClass} field-md`} value={line.oldUser} autoComplete="off" spellCheck={false}
                                            onChange={(event) => update(line.key, { oldUser: event.target.value, result: null })} />
                                    </label>
                                ) : (
                                    <button type="button" className="mt-1 text-xs text-primary underline" onClick={() => update(line.key, { showUser: true })}>{t('mcopy.otherUser')}</button>
                                )}
                                {needsNewPassword(line) && (
                                    <label className="mt-2 block">
                                        <span className="mb-1 block text-xs text-fg-muted">{t('mcopy.newPassword')}</span>
                                        <PasswordInput value={line.newPassword} field="mailbox" autoComplete="new-password"
                                            onChange={(value) => update(line.key, { newPassword: value })} />
                                        <span className="mt-1 block text-xs text-fg-subtle">{t('mcopy.newPasswordWhy')}</span>
                                    </label>
                                )}
                                <div className="mt-1">{line.checking ? <p className="text-xs text-fg-muted">{t('mcopy.checking')}</p> : lineResult(line)}</div>
                            </li>
                        ))}
                    </ul>
                    <div className="flex flex-wrap gap-2">
                        <Button type="button" icon={Plus} onClick={() => setLines((all) => [...all, newLine(null)])}>{t('mcopy.addMailbox')}</Button>
                    </div>
                    <details className="rounded-md border border-border p-2">
                        <summary className="cursor-pointer text-sm text-fg">{t('mcopy.paste')}</summary>
                        <p className="mt-2 text-xs text-fg-muted">{t('mcopy.pasteHint')}</p>
                        <textarea className={`${inputClass} field-full mt-2 h-24 font-mono text-xs`} value={paste} autoComplete="off" spellCheck={false}
                            onChange={(event) => setPaste(event.target.value)} />
                        <Button type="button" className="mt-2" disabled={!paste.trim()} onClick={applyPaste}>{t('mcopy.pasteApply')}</Button>
                        {pasteNote && <p className="mt-2 text-xs text-fg-muted" role="status">{pasteNote}</p>}
                    </details>
                    {ready.length === 0 && <p className="text-xs text-fg-muted">{t('mcopy.checkFirst')}</p>}
                    {toCreate.length > 0 && (
                        <p className="text-sm text-fg" data-mail-copy-create="">
                            {t('mcopy.willCreate', { list: toCreate.map((line) => `${addressOf(line)} (${sizeOf(line)})`).join(', ') })}
                        </p>
                    )}
                    <div className="rounded-md border border-border bg-surface-2/50 p-3 text-xs text-fg-muted">
                        <p className="mb-1 font-medium text-fg">{t('mcopy.promise.title')}</p>
                        <ul className="list-disc space-y-1 pl-4">
                            <li>{t('mcopy.promise.old')}</li>
                            <li>{t('mcopy.promise.here')}</li>
                            <li>{t('mcopy.promise.again')}</li>
                            <li>{t('mcopy.promise.update')}</li>
                            <li>{t('mcopy.promise.deleted')}</li>
                            <li>{t('mcopy.promise.password')}</li>
                        </ul>
                    </div>
                    {overDisk && (
                        <p className="text-sm text-danger" role="alert" data-mail-copy-disk-sum="">
                            {t('mcopy.diskSum', { need: sizeWord(needTogether, locale), room: sizeWord(diskRoom, locale) })}
                        </p>
                    )}
                    {failure && <p className="text-sm text-danger" role="alert">{failure}</p>}
                </div>
            )}
        </Dialog>
    );
}
