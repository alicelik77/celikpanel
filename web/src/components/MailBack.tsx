import { useEffect, useRef, useState, type ReactNode } from 'react';
import { ArrowLeft, ChevronDown, ChevronRight, MailCheck, MailSearch, Square, Undo2 } from 'lucide-react';
import { useMailBackWords } from '../i18n/mailBack';
import { apiErrorText, readApiError } from '../lib/apiError';
import { formatDateTime } from '../lib/dateFormat';
import {
    MAIL_BACK_PAGE, backReasonOf, backReasonWords, backUnderWay, choicesOf, chooseFolders, chooseRow, chosenCount, chosenIn, decodeBackCopies, decodeBackJob,
    decodeBackMessages, isChosen, mailBackCopiesURL, mailBackMessagesURL, mailBackStatusURL, mailBackURL, type BackChosen, type BackJob, type BackPart, type BackReason,
} from '../lib/mailBack';
import { invalidate, useRefreshEvery, useRemote } from '../lib/remote';
import { showToast } from './Toast';
import { SameDiskNote } from './MailNightsParts';
import { useSaveRun } from './kit/save/saveRun';
import { Guidance } from './kit/rows/Guidance';
import { sizeWord } from './kit/words';
import { Button, Field, KnownEmpty, RemoteGate, inputClass } from './ui';

// "Bring mail back" (23 Dec 2026): choose a mailbox and a day, see what is in
// that copy but no longer in the mailbox, tick, put back. The work is done on
// the server; this page starts it by a press and follows it by reading only.
// What a stranger wrote (senders, subjects, folder names) is shown as text.
//
// Posta geri getir: kutu ve gün seçilir, eksikler görülür, işaretlenir, geri
// konur. İş sunucudadır; sayfa yalnız basınca başlatır, okuyarak izler.

const JSON_HEADERS = { 'Content-Type': 'application/json' };

/** A tick box that can also be half on. */
function Tick({ on, some, label, onChange, children }: { on: boolean; some?: boolean; label?: string; onChange: (on: boolean) => void; children?: ReactNode }) {
    const box = useRef<HTMLInputElement>(null);
    useEffect(() => { if (box.current) box.current.indeterminate = !on && some === true; }, [on, some]);
    return (
        <label className="flex min-w-0 cursor-pointer items-start gap-2 max-sm:min-h-11 max-sm:items-center">
            <input ref={box} type="checkbox" className="mt-0.5 h-4 w-4 shrink-0 accent-primary max-sm:mt-0" checked={on} aria-label={label} onChange={(e) => onChange(e.target.checked)} />
            {children}
        </label>
    );
}

function Reason({ reason, part, title, action }: { reason: BackReason; part?: BackPart; title: ReactNode; action?: ReactNode }) {
    const { t, locale } = useMailBackWords();
    const words = backReasonWords(reason.code);
    // A copy at a remote place is weighed as a whole, before anything is fetched.
    const whole = reason.code === 'mailbox_full' && !part?.needed;
    const values = { needed: sizeWord(part?.needed, locale), room: sizeWord(part?.room, locale) };
    return (
        <Guidance tone={reason.class === 'failed' ? 'failed' : reason.class === 'unknown' ? 'unknown' : 'blocked'} title={title} why={t(whole ? 'mback.why.mailbox_full_all' : words.why, values)} next={t(whole ? 'mback.next.mailbox_full_all' : words.next)}
            action={action} data-mail-back-reason={reason.code}>
            {reason.detail && (
                <details className="mt-1 text-fg-muted">
                    <summary className="cursor-pointer text-xs font-semibold">{t('mback.detail')}</summary>
                    <p className="mt-1 max-w-[75ch] font-mono text-xs [overflow-wrap:anywhere]">{reason.detail}</p>
                </details>
            )}
        </Guidance>
    );
}

function Messages({ domainId, job, part, folder, missing, chosen, onRow }: {
    domainId: number; job: string; part: number; folder: number; missing: number; chosen: BackChosen; onRow: (row: number, on: boolean) => void;
}) {
    const { t, locale } = useMailBackWords();
    const [from, setFrom] = useState(0);
    const read = useRemote(mailBackMessagesURL(domainId, job, part, folder, from), decodeBackMessages, { freshFor: 60_000 });
    return (
        <div className="border-t border-border bg-surface-2/40 px-3 py-2">
            <RemoteGate remote={read.remote} checking={t('mback.messagesReading')} failed={t('mback.messagesUnread')} onRetry={() => void read.retry()} busy={read.reading}>
                {({ value }) => value.reason ? <Reason reason={value.reason} title={t('mback.notReady')} /> : (
                    <ul className="divide-y divide-border">
                        {value.messages.map((one) => (
                            <li key={one.row} className="py-1.5 text-sm" data-mail-back-message={one.row}>
                                <Tick on={isChosen(chosen, part, folder, one.row)} label={t('mback.chooseMessage', { subject: one.subject || t('mback.noSubject') })} onChange={(on) => onRow(one.row, on)}>
                                    <span className="grid min-w-0 flex-1 gap-x-4 sm:grid-cols-[minmax(0,2fr)_minmax(0,3fr)_9rem]">
                                        <bdi className="min-w-0 text-fg-muted [overflow-wrap:anywhere]">{one.from || t('mback.noSender')}</bdi>
                                        <bdi className="min-w-0 font-medium text-fg [overflow-wrap:anywhere]">{one.subject || t('mback.noSubject')}</bdi>
                                        <span className="text-xs text-fg-muted sm:text-right">{formatDateTime(one.at, locale)}</span>
                                        {one.sameAs !== null && <span className="text-xs text-fg-muted sm:col-span-3">{t('mback.same', { folder: one.sameAs || t('mback.inbox') })}</span>}
                                    </span>
                                </Tick>
                            </li>
                        ))}
                    </ul>
                )}
            </RemoteGate>
            {missing > MAIL_BACK_PAGE && (
                <div className="flex flex-wrap items-center gap-2 pt-2">
                    <Button type="button" disabled={from === 0} onClick={() => setFrom(from - MAIL_BACK_PAGE)}>{t('mback.newer')}</Button>
                    <Button type="button" disabled={from + MAIL_BACK_PAGE >= missing} onClick={() => setFrom(from + MAIL_BACK_PAGE)}>{t('mback.older')}</Button>
                    <span className="text-xs text-fg-muted" role="status">
                        {t('mback.page', { from: (from + 1).toLocaleString(locale), to: Math.min(from + MAIL_BACK_PAGE, missing).toLocaleString(locale), total: missing.toLocaleString(locale) })}
                    </span>
                </div>
            )}
        </div>
    );
}

/** The comparison is done: what is missing, by mailbox and folder. */
function Missing({ domainId, job, view, onPut, onAgain }: { domainId: number; job: string; view: BackJob; onPut: () => Promise<unknown>; onAgain: () => void }) {
    const { t, locale } = useMailBackWords();
    const [chosen, setChosen] = useState<BackChosen>(new Map());
    const [open, setOpen] = useState('');
    const [refused, setRefused] = useState<BackReason | null>(null);
    const sender = useSaveRun();
    const number = (value: number) => value.toLocaleString(locale);
    const missing = view.parts.reduce((sum, part) => sum + part.missing, 0);
    const unlisted = view.parts.reduce((sum, part) => sum + part.unlisted, 0);
    const count = chosenCount(chosen, view.parts);
    const folders = view.parts.flatMap((part, p) => part.folders.map((_, f): [number, number] => [p, f]));
    const again = <Button type="button" icon={MailSearch} onClick={onAgain}>{t('mback.again')}</Button>;

    const put = () => sender.run(async () => {
        setRefused(null);
        try {
            const res = await fetch(`${mailBackURL(domainId)}/put`, { method: 'POST', headers: JSON_HEADERS, body: JSON.stringify({ job, choices: choicesOf(chosen, view.parts) }) });
            if (!res.ok) {
                showToast('error', `${t('mback.putFailed')} ${apiErrorText(await readApiError(res), t)}`);
                return 'refused';
            }
            const answer = await res.json() as Record<string, unknown>;
            if (answer.accepted !== true) {
                setRefused(backReasonOf(answer) ?? { code: 'put_failed', class: 'unknown', detail: '' });
                return 'refused';
            }
            return 'saved';
        } catch {
            // No answer: the page reads how far it is.
            showToast('error', t('common.resultUnknown'));
            return 'unknown';
        } finally {
            await onPut();
        }
    });

    if (missing === 0 && unlisted === 0 && view.parts.every((part) => !part.reason)) {
        return <KnownEmpty of={{ value: view, observedAt: 0 }} icon={MailCheck} title={t('mback.nothing')} hint={t('mback.nothingHint')} action={again} />;
    }
    return (
        <div className="space-y-3">
            {unlisted > 0 && <p className="max-w-[75ch] text-sm text-warning" data-mail-back-unlisted="">{t('mback.more', { n: number(unlisted) })}</p>}
            {missing > 0 && (
                <Tick on={count === missing} some={count > 0} onChange={(on) => setChosen(chooseFolders(chosen, folders, on))}>
                    <span className="text-sm font-medium text-fg">{t('mback.everything')} <span className="font-normal text-fg-muted">({number(missing)})</span></span>
                </Tick>
            )}
            <ul className="space-y-3">
                {view.parts.map((part, p) => (
                    <li key={part.address} className="rounded-lg border border-border bg-surface" data-mail-back-part={part.address}>
                        <div className="p-3 text-sm">
                            <p className="font-medium text-fg [overflow-wrap:anywhere]">{part.address}</p>
                            {part.reason ? <div className="mt-2"><Reason reason={part.reason} part={part} title={t('mback.notReady')} /></div> : (
                                <p className="text-fg-muted">
                                    {part.missing > 0 ? t('mback.missing', { n: number(part.missing) }) : part.unlisted === 0 && t('mback.partNothing')}
                                    {part.unlisted > 0 && ` ${t('mback.partUnlisted', { n: number(part.unlisted) })}`}{part.copyAt && ` (${t('mback.copyOf', { date: formatDateTime(part.copyAt, locale) })})`}
                                </p>
                            )}
                        </div>
                        {part.folders.map((folder, f) => {
                            const name = folder.name || t('mback.inbox');
                            const mine = `${p}/${f}`;
                            const ticked = chosenIn(chosen, p, f, folder.missing);
                            return (
                                <div key={mine} className="border-t border-border" data-mail-back-folder={folder.name}>
                                    <div className="flex items-center gap-2 px-3 py-2 text-sm">
                                        <Tick on={ticked === folder.missing} some={ticked > 0} label={t('mback.chooseFolder', { folder: name })} onChange={(on) => setChosen(chooseFolders(chosen, [[p, f]], on))} />
                                        <button type="button" aria-expanded={open === mine} aria-label={t('mback.showFolder', { folder: name })} onClick={() => setOpen(open === mine ? '' : mine)}
                                            className="flex min-w-0 flex-1 items-center gap-1.5 text-left max-sm:min-h-11">
                                            {open === mine ? <ChevronDown className="h-4 w-4 shrink-0" aria-hidden="true" /> : <ChevronRight className="h-4 w-4 shrink-0" aria-hidden="true" />}
                                            <bdi className="min-w-0 font-medium text-fg [overflow-wrap:anywhere]">{name}</bdi>
                                            <span className="shrink-0 text-fg-muted">{ticked > 0 ? `${number(ticked)} / ${number(folder.missing)}` : number(folder.missing)}</span>
                                        </button>
                                    </div>
                                    {open === mine && <Messages domainId={domainId} job={job} part={p} folder={f} missing={folder.missing} chosen={chosen}
                                        onRow={(row, on) => setChosen(chooseRow(chosen, p, f, row, on))} />}
                                </div>
                            );
                        })}
                    </li>
                ))}
            </ul>
            {refused && <Reason reason={refused} title={t('mback.putFailed')} />}
            <div className="flex flex-wrap items-center gap-3">
                {missing > 0 && (
                    <Button type="button" variant="primary" icon={Undo2} loading={sender.saving} disabled={count === 0} onClick={() => void put()} className="max-sm:min-h-11" data-mail-back-put="">
                        {t('mback.put')}
                    </Button>
                )}
                {again}
                {missing > 0 && <p className="text-sm text-fg-muted" role="status">{count > 0 ? t('mback.chosen', { n: number(count) }) : t('mback.chooseFirst')}</p>}
            </div>
        </div>
    );
}

function Ended({ view, onAgain }: { view: BackJob; onAgain: () => void }) {
    const { t, locale } = useMailBackWords();
    const number = (value: number) => value.toLocaleString(locale);
    const back = view.parts.reduce((sum, part) => sum + part.restored, 0);
    const skipped = view.parts.reduce((sum, part) => sum + part.skipped, 0);
    const again = <Button type="button" icon={MailSearch} onClick={onAgain}>{t('mback.again')}</Button>;
    const more = skipped > 0 && <p className="mt-1 max-w-[75ch]">{t('mback.skipped', { n: number(skipped) })}</p>;
    if (view.state === 'done') {
        return (
            <Guidance tone="success" title={back > 0 ? t('mback.done', { n: number(back) }) : t('mback.doneNone')} action={again} data-mail-back-end="done">
                {back > 0 && <p className="mt-1 max-w-[75ch]">{t('mback.doneWhere')}</p>}
                {more}
            </Guidance>
        );
    }
    // Every mailbox that did not get all of its messages says why; a job that
    // ended before any was chosen has one reason for all.
    const broken = view.parts.filter((part) => part.reason);
    return (
        <div className="space-y-3" data-mail-back-end="stopped">
            {broken.length === 0 && view.reason && <Reason reason={view.reason} title={t('mback.notReady')} />}
            {broken.map((part) => <Reason key={part.address} reason={part.reason!} part={part} title={`${part.address}: ${t('mback.ended', { n: number(part.restored), total: number(part.chosen) })}`} />)}
            {back > 0 && <p className="max-w-[75ch] text-sm text-fg">{broken.length === 0 || view.parts.length > 1 ? `${t('mback.ended', { n: number(back), total: number(view.total) })}. ` : ''}{t('mback.endedThen')}</p>}
            {more}
            {again}
        </div>
    );
}

function Progress({ percent, label }: { percent: number | null; label: string }) {
    return (
        <div className="mt-2 h-2 w-full max-w-md overflow-hidden rounded-full bg-surface" role="progressbar" aria-label={label}
            aria-valuemin={0} aria-valuemax={100} aria-valuenow={percent ?? undefined}>
            <div className={`h-full rounded-full bg-primary transition-all ${percent === null ? 'w-1/4 animate-pulse' : ''}`} style={percent === null ? undefined : { width: `${percent}%` }} />
        </div>
    );
}

function Job({ domainId, job, onAgain }: { domainId: number; job: string; onAgain: () => void }) {
    const { t, locale } = useMailBackWords();
    const read = useRemote(mailBackStatusURL(domainId, job), decodeBackJob);
    const now = read.remote.state === 'known' ? read.remote.value : null;
    // What was last seen under way: a job the server no longer knows was
    // interrupted when mail was coming back, otherwise its list was dropped.
    const last = useRef<BackJob | null>(null);
    const ended = now !== null && now.known && (now.state === 'done' || now.state === 'stopped');
    useEffect(() => { if (now?.known) last.current = now; }, [now]);
    // Once, when it ends: what this tells to read again includes this read.
    useEffect(() => { if (ended) invalidate('mail'); }, [ended]);
    useRefreshEvery(read, 1500, now === null || backUnderWay(now));
    // The server drops a list nobody reads; while it is open here it is read.
    useRefreshEvery(read, 5 * 60_000, now?.known === true && now.state === 'ready');
    const stopper = useSaveRun();
    const stop = () => stopper.run(async () => {
        try {
            const res = await fetch(`${mailBackURL(domainId)}/stop`, { method: 'POST', headers: JSON_HEADERS, body: JSON.stringify({ job }) });
            if (!res.ok) {
                showToast('error', `${t('mback.stopFailed')} ${apiErrorText(await readApiError(res), t)}`);
                return 'refused';
            }
            return 'saved';
        } catch {
            showToast('error', t('common.resultUnknown'));
            return 'unknown';
        } finally {
            await read.retry();
        }
    });
    return (
        <RemoteGate remote={read.remote} checking={t('mback.following')} failed={t('mback.followUnread')} onRetry={() => void read.retry()} busy={read.reading}>
            {({ value }) => {
                if (!value.known) {
                    const code = last.current?.state === 'putting' ? 'interrupted' : 'look_gone';
                    return <Reason reason={{ code, class: code === 'interrupted' ? 'unknown' : 'prerequisite', detail: '' }} title={t('mback.notReady')}
                        action={<Button type="button" icon={MailSearch} onClick={onAgain}>{t('mback.again')}</Button>} />;
                }
                if (value.state === 'ready') return <Missing domainId={domainId} job={job} view={value} onPut={read.retry} onAgain={onAgain} />;
                if (!backUnderWay(value)) return <Ended view={value} onAgain={onAgain} />;
                const putting = value.state === 'putting';
                const number = (n: number) => n.toLocaleString(locale);
                const fetch = value.state === 'fetching' ? value.fetch : null;
                if (value.state === 'fetching') {
                    const share = fetch && fetch.total > 0 ? Math.min(100, Math.floor(fetch.done * 100 / fetch.total)) : null;
                    return (
                        <Guidance tone="progress" title={t('mback.bringing')} data-mail-back-progress="fetching"
                            action={<Button type="button" icon={Square} loading={stopper.saving} onClick={() => void stop()} data-mail-back-stop="">{t('mback.stop')}</Button>}>
                            <Progress percent={share} label={t('mback.bringing')} />
                            <p className="mt-1 text-xs text-fg-muted [overflow-wrap:anywhere]">
                                {fetch && fetch.total > 0 && <>{t('mback.bringingOf', { done: sizeWord(fetch.done, locale), total: sizeWord(fetch.total, locale) })}{value.current && ' · '}</>}
                                {value.current && t('mback.now', { address: value.current })}
                                {fetch && fetch.mailboxes > 1 && ` (${t('mback.bringingBox', { n: number(fetch.mailbox), all: number(fetch.mailboxes) })})`}
                            </p>
                        </Guidance>
                    );
                }
                const percent = value.total > 0 ? Math.min(100, Math.floor(value.done * 100 / value.total)) : null;
                return (
                    <Guidance tone="progress" title={putting ? t('mback.putting', { done: number(value.done), total: number(value.total) })
                        : value.state === 'waiting' || value.total === 0 ? t('mback.fetching') : t('mback.comparing')}
                        action={<Button type="button" icon={Square} loading={stopper.saving} onClick={() => void stop()} data-mail-back-stop="">{t('mback.stop')}</Button>} data-mail-back-progress={value.state}>
                        <Progress percent={percent} label={t(putting ? 'mback.put' : 'mback.comparing')} />
                        <p className="mt-1 text-xs text-fg-muted [overflow-wrap:anywhere]">
                            {!putting && value.total > 0 && <>{t('mback.comparingOf', { done: number(value.done), total: number(value.total) })}{value.current && ' · '}</>}
                            {value.current && t('mback.now', { address: value.current })}
                        </p>
                        {putting && <p className="mt-1 max-w-[75ch] text-fg-muted">{t('mback.puttingWait')}</p>}
                    </Guidance>
                );
            }}
        </RemoteGate>
    );
}

/** Which mailbox and which day. */
function Choose({ domainId, boxes, mailbox, onMailbox, onJob }: {
    domainId: number; boxes: Array<{ id: number; address: string }>; mailbox: number; onMailbox: (id: number) => void; onJob: (job: string) => void;
}) {
    const { t, locale } = useMailBackWords();
    // Which copies: 0 are those on this server, otherwise a remote place's number.
    const [place, setPlace] = useState(0);
    const read = useRemote(mailBackCopiesURL(domainId, mailbox, place), decodeBackCopies);
    const [until, setUntil] = useState('');
    const [refused, setRefused] = useState<BackReason | null>(null);
    const starter = useSaveRun();
    const running = read.remote.state === 'known' ? read.remote.value.running : '';
    const look = (at: string) => starter.run(async () => {
        setRefused(null);
        try {
            const res = await fetch(mailBackURL(domainId), { method: 'POST', headers: JSON_HEADERS, body: JSON.stringify({ mailbox, until: at, ...(place ? { place } : {}) }) });
            if (!res.ok) {
                showToast('error', apiErrorText(await readApiError(res), t));
                return 'refused';
            }
            const answer = await res.json() as Record<string, unknown>;
            if (answer.accepted !== true || typeof answer.job !== 'string') {
                setRefused(backReasonOf(answer) ?? { code: 'copy_failed', class: 'unknown', detail: '' });
                return 'refused';
            }
            onJob(answer.job);
            return 'saved';
        } catch {
            showToast('error', t('common.resultUnknown'));
            return 'unknown';
        }
    });
    return (
        <div className="space-y-4">
            {running && <Guidance tone="progress" title={t('mback.runningNow')} data-mail-back-running={running}
                action={<Button type="button" onClick={() => onJob(running)}>{t('mback.showProgress')}</Button>} />}
            <Field label={t('mback.mailbox')} htmlFor="mail-back-box">
                <select id="mail-back-box" className={`${inputClass} field-lg`} value={mailbox} onChange={(e) => { setUntil(''); setRefused(null); setPlace(0); onMailbox(Number(e.target.value)); }}>
                    {boxes.length > 1 && <option value={0}>{t('mback.all')}</option>}
                    {boxes.map((box) => <option key={box.id} value={box.id}>{box.address}</option>)}
                </select>
            </Field>
            <RemoteGate remote={read.remote} checking={t('mback.reading')} failed={t('mback.unread')} onRetry={() => void read.retry()} busy={read.reading}>
                {({ value, observedAt }) => {
                    const where = value.places.length === 0 ? <SameDiskNote /> : (
                        <Field label={t('mback.place')} htmlFor="mail-back-place" hint={place ? t('mback.placeHint') : undefined}>
                            <select id="mail-back-place" className={`${inputClass} field-lg`} value={place} onChange={(e) => { setUntil(''); setRefused(null); setPlace(Number(e.target.value)); }}>
                                <option value={0}>{t('mback.place.here')}</option>
                                {value.places.map((one) => <option key={one.id} value={one.id}>{one.name}</option>)}
                            </select>
                        </Field>
                    );
                    if (value.reason) return <>{where}<Reason reason={value.reason} title={t('mback.notReady')} /></>;
                    if (value.copies.length === 0) return <>{where}<KnownEmpty of={{ value, observedAt }} icon={MailSearch} title={t('mback.none')} hint={t('mback.noneHint')} /></>;
                    const at = value.copies.some((copy) => copy.at === until) ? until : value.copies[0].at;
                    return (
                        <>
                            {where}
                            <Field label={t('mback.day')} htmlFor="mail-back-day" hint={t(mailbox === 0 ? 'mback.dayAllHint' : 'mback.dayHint')}>
                                <select id="mail-back-day" className={`${inputClass} field-lg`} value={at} onChange={(e) => setUntil(e.target.value)}>
                                    {/* A remote place's copies come without their number of messages. */}
                                    {value.copies.map((copy) => (
                                        <option key={copy.at} value={copy.at}>
                                            {mailbox === 0 || copy.messages === 0 ? formatDateTime(copy.at, locale) : t('mback.dayMessages', { date: formatDateTime(copy.at, locale), n: copy.messages.toLocaleString(locale) })}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                            {refused && <Reason reason={refused} title={t('mback.notReady')} />}
                            <div className="flex flex-wrap items-center gap-3">
                                <Button type="button" variant="primary" icon={MailSearch} loading={starter.saving} onClick={() => void look(at)} className="max-sm:min-h-11" data-mail-back-look="">{t('mback.look')}</Button>
                                <p className="min-w-0 max-w-[60ch] flex-1 basis-60 text-xs text-fg-muted">{t('mback.logged')}</p>
                            </div>
                        </>
                    );
                }}
            </RemoteGate>
        </div>
    );
}

export function MailBack({ domainId, boxes, startJob = '', onJob, onClose }: {
    domainId: number; boxes: Array<{ id: number; address: string }>;
    /** A job to show at once, and where the shown one is written down. */
    startJob?: string; onJob?: (job: string) => void; onClose: () => void;
}) {
    const { t } = useMailBackWords();
    const [picked, setMailbox] = useState<number | null>(null);
    const mailbox = picked ?? boxes[0]?.id ?? 0;
    const [job, setShown] = useState(startJob);
    const setJob = (next: string) => { setShown(next); onJob?.(next); };
    const heading = useRef<HTMLHeadingElement>(null);
    useEffect(() => heading.current?.focus(), []);
    return (
        <div className="space-y-4" data-mail-back="">
            <button type="button" onClick={onClose} className="inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline max-sm:min-h-11">
                <ArrowLeft className="h-4 w-4" aria-hidden="true" />{t('mback.back')}
            </button>
            <h2 ref={heading} tabIndex={-1} className="w-fit text-lg font-semibold text-fg outline-none">{t('mback.title')}</h2>
            <p className="max-w-[75ch] text-sm text-fg-muted">{t('mback.intro')}</p>
            {job ? <Job key={job} domainId={domainId} job={job} onAgain={() => setJob('')} />
                : <Choose domainId={domainId} boxes={boxes} mailbox={mailbox} onMailbox={setMailbox} onJob={setJob} />}
        </div>
    );
}

export default MailBack;
