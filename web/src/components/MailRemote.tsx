import { useEffect, useMemo, useRef, useState } from 'react';
import { ArrowLeft, CheckCheck, Download, Mail, MailCheck, Plus, Send, Trash2 } from 'lucide-react';
import { useAuth } from '../auth/AuthContext';
import { useMailRemoteWords } from '../i18n/mailRemote';
import { apiErrorText, readApiError, type ApiError } from '../lib/apiError';
import { confirmAction, type OperationEnd } from '../lib/confirmAction';
import { formatDateTime } from '../lib/dateFormat';
import { boxWord, decodeMailRemote, mailRemoteURL, remoteReadEvery, remoteReason, workWord, type MailRemote as View, type RemoteBox } from '../lib/mailRemote';
import { MAX_KEEP_DAILY, MAX_KEEP_WEEKLY, isRemoteGuidanceCode, keepCountProblem } from '../lib/remoteBackup';
import type { TranslationKey } from '../i18n/en';
import { invalidate, useRefreshEvery, useRemote } from '../lib/remote';
import { useNavigate } from '../router';
import { MailPassphrase } from './MailPassphrase';
import { RemoteRefusal } from './RemoteBackupShared';
import { showToast } from './Toast';
import { Guidance } from './kit/rows/Guidance';
import { useDraft } from './kit/save/draft';
import { ChangedMark, SaveBar, ServerMovedNote, changedRowClass } from './kit/save/SaveBar';
import { useSaveRun } from './kit/save/saveRun';
import { useSaveWords } from './kit/save/words';
import { sizeWord, whoWord } from './kit/words';
import { Button, KnownEmpty, RemoteGate, StatusDot, inputClass, type StatusDotTone } from './ui';

// "Remote copy" (23 Dec 2026), a page of its own behind "Mail backups", for
// one domain or (administrator) the whole server: where the mail goes and how
// many copies are kept, the passphrase that opens them, how each mailbox
// stands with the reason and who acts, and the copies nothing is sent to any
// more. The work is done on the server, one mailbox after the other; the page
// follows it by reading only and never starts a new store by itself.
//
// "Uzak kopya": postaların nereye gittiği, kaç kopya saklandığı, onları açan
// parola, her kutunun durumu ve nedeni, artık yenisi gönderilmeyen kopyalar.

const JSON_HEADERS = { 'Content-Type': 'application/json' };

function Detail({ detail }: { detail: string }) {
    const { t } = useMailRemoteWords();
    if (!detail) return null;
    return (
        <details className="mt-1 text-fg-muted">
            <summary className="cursor-pointer text-xs font-semibold">{t('mrem.detail')}</summary>
            <p className="mt-1 max-w-[75ch] font-mono text-xs [overflow-wrap:anywhere]">{detail}</p>
        </details>
    );
}

/** The program that sends: only when it is not simply there. */
function Engine({ view, url, admin, reread }: { view: View; url: string; admin: boolean; reread: () => Promise<unknown> }) {
    const { t } = useMailRemoteWords();
    const runner = useSaveRun();
    const engine = view.engine;
    if (engine.state === 'ready' || engine.state === 'none') return null;
    if (engine.state === 'installing') return <Guidance tone="progress" title={t('mrem.engine.installing')} then={t('mrem.engine.installingThen')} data-mail-remote-engine="installing" />;
    const again = () => runner.run(async () => {
        try {
            const res = await fetch(`${url}/install`, { method: 'POST', headers: JSON_HEADERS, body: '{}' });
            if (!res.ok) {
                showToast('error', `${t('mrem.engine.againFailed')} ${apiErrorText(await readApiError(res), t)}`);
                return 'refused';
            }
            return 'saved';
        } catch {
            showToast('error', t('common.resultUnknown'));
            return 'unknown';
        } finally {
            await reread();
        }
    });
    const reason = remoteReason(engine.code);
    return (
        <Guidance tone={engine.state === 'failed' ? 'failed' : 'blocked'} title={t(engine.state === 'unsupported' ? 'mrem.engine.unsupported' : 'mrem.engine.missing')}
            why={t(reason.why)} who={whoWord(t, admin ? 'you' : 'administrator')} next={t(reason.next)} then={t('mrem.engine.then')} data-mail-remote-engine={engine.state}
            action={engine.mayInstall && <Button type="button" variant="primary" icon={Download} loading={runner.saving} onClick={() => void again()} className="max-sm:min-h-11" data-mail-remote-install="">{t('mrem.engine.again')}</Button>}>
            <Detail detail={engine.detail} />
        </Guidance>
    );
}

function Where({ domainId, view, url, stale, reading, admin, turnOn, reread }: {
    domainId: number | null; view: View; url: string; stale: boolean; reading: boolean; admin: boolean; turnOn: boolean; reread: () => Promise<unknown>;
}) {
    const { t } = useMailRemoteWords();
    const say = useSaveWords();
    const navigate = useNavigate();
    const { plan, asks, places } = view;
    const draft = useDraft(useMemo(() => ({
        on: plan?.enabled ?? false, place: String(plan?.destinationId ?? asks?.destinationId ?? places[0]?.id ?? ''),
        daily: String(plan?.keepDaily ?? asks?.keepDaily ?? 7), weekly: String(plan?.keepWeekly ?? asks?.keepWeekly ?? 4),
    }), [view]));
    const [refusal, setRefusal] = useState<ApiError | null>(null);
    const begun = useRef(false);
    useEffect(() => {
        if (begun.current) return;
        begun.current = true;
        if (turnOn && !plan?.enabled) draft.set('on', true);
    }, []);
    if (!draft.values || !draft.base) return null;
    const typed = draft.values;
    const place = places.find((one) => String(one.id) === typed.place);
    const planPlace = plan?.earlier ? t('mrem.earlier') : plan?.destination ?? '';
    const wrong = typed.daily.trim() === '' || typed.weekly.trim() === '' ? 'rbak.sched.keepNone' : keepCountProblem(Number(typed.daily), Number(typed.weekly));
    const save = () => draft.save(async (_, values) => {
        setRefusal(null);
        const res = await fetch(url, { method: 'PUT', headers: JSON_HEADERS,
            body: JSON.stringify({ destination_id: Number(values.place), keep_daily: Number(values.daily), keep_weekly: Number(values.weekly), enabled: values.on }) });
        if (!res.ok) {
            const problem = await readApiError(res);
            if (isRemoteGuidanceCode(problem.code)) setRefusal(problem);
            else showToast('error', `${t('mrem.saveFailed')} ${apiErrorText(problem, t)}`);
            return 'refused';
        }
        return 'saved';
    }).then((outcome) => {
        if (outcome === 'saved') void reread().then(() => invalidate('mail'));
    });
    if (places.length === 0 && !plan) {
        return (
            <Guidance tone="blocked" title={t('mrem.noPlace')} who={whoWord(t, 'you')} next={t(admin ? 'mrem.noPlace.admin' : 'mrem.noPlace.own')} data-mail-remote-no-place=""
                action={<Button type="button" icon={Plus} onClick={() => navigate(admin ? '/settings?section=remote-backups' : '/account')} className="max-sm:min-h-11">
                    {t(admin ? 'rbak.site.openSettings' : 'rbak.site.openAccount')}</Button>} />
        );
    }
    const row = (field: keyof typeof typed) => `rounded-r px-2 py-1 text-sm ${draft.isChanged(field) ? changedRowClass : ''}`;
    const number = (field: 'daily' | 'weekly', label: TranslationKey, max: number) => (
        <div className={row(field)}>
            <label htmlFor={`mail-remote-${field}`} className="mb-1 block text-xs text-fg-muted">{t(label, { max })}{draft.isChanged(field) && <ChangedMark />}</label>
            <input id={`mail-remote-${field}`} type="number" inputMode="numeric" min={0} max={max} value={typed[field]} disabled={draft.saving} aria-invalid={!!wrong || undefined}
                aria-describedby="mail-remote-keep-hint" onChange={(event) => draft.set(field, event.target.value)} className={`${inputClass} field-xs`} />
            {draft.isMoved(field) && <ServerMovedNote value={draft.base![field]} onTake={() => draft.take(field)} />}
        </div>
    );
    return (
        <section className="rounded-xl border border-border bg-surface p-5" data-mail-remote-where="">
            <h3 className="mb-3 text-sm font-semibold text-fg">{t('mrem.where')}</h3>
            <div className="space-y-3">
                {refusal && <RemoteRefusal problem={refusal} sentence="rbak.sched.saveFailed" />}
                <div className={row('on')}>
                    <label className="flex cursor-pointer items-start gap-2 max-sm:min-h-11 max-sm:items-center">
                        <input type="checkbox" className="mt-0.5 h-4 w-4 shrink-0 accent-primary max-sm:mt-0" checked={typed.on} disabled={draft.saving} onChange={(event) => draft.set('on', event.target.checked)} data-mail-remote-on="" />
                        <span className="font-medium text-fg">{t(domainId === null ? 'mrem.onServer' : view.every ? 'mrem.onToo' : 'mrem.on')}{draft.isChanged('on') && <ChangedMark switched={typed.on} />}</span>
                    </label>
                </div>
                {typed.on && (
                    <>
                        <div className={row('place')}>
                            <label htmlFor="mail-remote-place" className="mb-1 block text-xs text-fg-muted">{t('mrem.place')}{draft.isChanged('place') && <ChangedMark />}</label>
                            <select id="mail-remote-place" value={typed.place} disabled={draft.saving} onChange={(event) => draft.set('place', event.target.value)} className={`${inputClass} field-lg`}>
                                {plan && !places.some((one) => one.id === plan.destinationId) && <option value={plan.destinationId}>{planPlace}</option>}
                                {places.map((one) => <option key={one.id} value={one.id}>{one.name}</option>)}
                            </select>
                            {plan?.enabled && draft.isChanged('place') && <p className="mt-1 max-w-[75ch] text-xs text-fg-muted">{t('mrem.placeChanged', { place: planPlace })}</p>}
                            {plan?.enabled && plan.earlier && !draft.isChanged('place') && (
                                <p className="mt-1 max-w-[75ch] text-xs text-warning" data-mail-remote-earlier="">{t('mrem.why.DESTINATION_NOT_AVAILABLE')} {t('mrem.next.DESTINATION_NOT_AVAILABLE')}</p>
                            )}
                        </div>
                        <div className="flex flex-wrap gap-x-4 gap-y-2">
                            {number('daily', 'rbak.sched.keepDaily', MAX_KEEP_DAILY)}
                            {number('weekly', 'rbak.sched.keepWeekly', MAX_KEEP_WEEKLY)}
                        </div>
                        <p id="mail-remote-keep-hint" className="max-w-[75ch] px-2 text-xs text-fg-subtle">{t('mrem.keepHint')}{view.every && typed.place === String(view.every.destinationId) && ` ${t('mrem.keepLarger')}`}</p>
                        {place && <MailPassphrase key={place.id} place={place} />}
                    </>
                )}
            </div>
            <SaveBar className="-mx-5 px-5 pb-0" count={draft.count} saving={draft.saving}
                blockedBy={stale ? say('stale') : typed.on && wrong ? t(wrong as TranslationKey) : undefined}
                unknown={draft.outcome === 'unknown' ? { held: draft.held, checking: reading, onCheck: () => void reread() } : undefined}
                onSave={() => void save()} onDiscard={draft.reset} />
        </section>
    );
}

function toneOf(box: RemoteBox): StatusDotTone {
    if (box.state === 'current') return 'success';
    if (box.state === 'problem' && !box.kept) return box.class === 'failed' ? 'danger' : 'unknown';
    return box.kept || box.state === 'working' || box.state === 'removing' ? 'unknown' : 'idle';
}

/** The place does not answer: since when, and that nobody has to act here. */
function Silent({ since }: { since: string }) {
    const { t, locale } = useMailRemoteWords();
    if (!since) return null;
    return <p className="mt-1 max-w-[75ch] text-sm text-warning" role="status" data-mail-remote-silent="">{t('mrem.silent', { date: formatDateTime(since, locale) })} <span className="text-fg">{t('mrem.silentNext')}</span></p>;
}

function Copies({ box }: { box: RemoteBox }) {
    const { t, locale } = useMailRemoteWords();
    const date = (value: string) => formatDateTime(value, locale);
    return (
        <p className="mt-0.5 text-fg-muted">
            {box.copies === 0 ? t('mrem.noCopies') : box.copies === 1 ? t('mrem.copiesOne', { newest: date(box.newestAt) })
                : t('mrem.copies', { n: box.copies.toLocaleString(locale), newest: date(box.newestAt), oldest: date(box.oldestAt) })}
            {' · '}<span>{box.destination}</span>
        </p>
    );
}

function Reason({ box, view, admin }: { box: RemoteBox; view: View; admin: boolean }) {
    const { t, locale } = useMailRemoteWords();
    if (!box.code) return null;
    const reason = remoteReason(box.code);
    const mine = box.who === 'administrator' ? admin : box.who === 'place_owner' ? view.places.some((one) => one.id === box.destinationId && one.manageable) : view.mayManage;
    const who = box.who === 'nobody' ? whoWord(t, 'nobody') : mine ? whoWord(t, 'you') : box.who === 'place_owner' ? t('mrem.who.place', { place: box.destination })
        : box.who === 'mail_manager' ? t('mrem.who.mail') : whoWord(t, 'administrator');
    return (
        <div className={`mt-1 max-w-[75ch] ${box.class === 'failed' ? 'text-danger' : 'text-warning'}`} data-mail-remote-reason={box.code}>
            {box.kept && <p data-mail-remote-kept="">{t('mrem.kept')}</p>}
            <p>{t(reason.why)}</p>
            <p className="text-fg">{t('kit.guidance.who')}: {who}. {t(reason.next)}{box.nextTryAt && ` ${t('mrem.retry', { date: formatDateTime(box.nextTryAt, locale) })}`}</p>
            <Detail detail={box.detail} />
        </div>
    );
}

function BoxRow({ box, view, url, admin, reread }: { box: RemoteBox; view: View; url: string; admin: boolean; reread: () => Promise<unknown> }) {
    const { t, locale } = useMailRemoteWords();
    const renew = () => void confirmAction({
        title: t('mrem.renew.title', { address: box.address }),
        message: t('mrem.renew.message', { place: box.destination }),
        kept: [t('mrem.renew.kept')],
        confirmLabel: t('mrem.renew.confirm'),
        action: () => press(`${url}/renew`, box.store, t('mrem.renew.done'), t('mrem.renew.failed')),
    });
    // Nothing opens the store any more: it goes, and a new one takes its place.
    const startOver = () => void confirmAction({
        title: t('mrem.over.title', { address: box.address, place: box.destination }),
        message: `${t('mrem.over.message')}\n${t('mrem.left.message')}`,
        lost: [t('mrem.over.lost', { n: box.copies.toLocaleString(locale) })],
        kept: [t('mrem.left.kept'), t('mrem.over.kept')],
        confirmLabel: t('mrem.over.confirm'),
        tone: 'danger',
        action: () => press(`${url}/remove`, box.store, t('mrem.over.done'), t('mrem.left.failed')),
    });
    const press = usePress(reread);
    return (
        <li className="p-3 text-sm" data-mail-remote-box={box.address} data-mail-remote-state={box.state}>
            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <p className="min-w-0 font-medium text-fg [overflow-wrap:anywhere]">{box.address}</p>
                <span className="inline-flex items-center gap-1.5 text-fg-muted">
                    <StatusDot tone={toneOf(box)} />
                    <span className="first-letter:uppercase">{t(boxWord(box))}</span>
                    {box.state === 'working' && box.total > 0 && <span>({t('mrem.workOf', { done: sizeWord(box.done, locale), total: sizeWord(box.total, locale) })})</span>}
                </span>
            </div>
            <Copies box={box} />
            {box.lateSince && <p className="mt-0.5 text-warning">{t('mrem.since', { date: formatDateTime(box.lateSince, locale) })}</p>}
            {!view.working && <Silent since={box.silentSince} />}
            <Reason box={box} view={view} admin={admin} />
            {box.mayRemove && view.mayManage && <Button type="button" variant="danger" icon={Trash2} onClick={startOver} className="mt-2 max-sm:min-h-11" data-mail-remote-over="">{t('mrem.over')}</Button>}
            {box.mayRenew && view.mayManage && <Button type="button" icon={Plus} onClick={renew} className="mt-2 max-sm:min-h-11" data-mail-remote-renew="">{t('mrem.renew')}</Button>}
        </li>
    );
}

/** One press about one store, inside the panel's own window. */
function usePress(reread: () => Promise<unknown>) {
    const { t } = useMailRemoteWords();
    return async (url: string, store: number | null, done: string, failed: string): Promise<OperationEnd> => {
        try {
            const res = await fetch(url, { method: 'POST', headers: JSON_HEADERS, body: JSON.stringify(store === null ? {} : { store }) });
            if (!res.ok) return { state: 'failed', reason: `${failed} ${apiErrorText(await readApiError(res), t)}` };
            return { state: 'done', title: done };
        } catch {
            return { state: 'unknown', reason: t('common.resultUnknown') };
        } finally {
            await reread();
        }
    };
}

function Boxes({ domainId, view, url, stale, admin, reread }: {
    domainId: number | null; view: View; url: string; stale: boolean; admin: boolean; reread: () => Promise<unknown>;
}) {
    const { t, locale } = useMailRemoteWords();
    const runner = useSaveRun();
    const number = (value: number) => value.toLocaleString(locale);
    const send = () => runner.run(async () => {
        try {
            const res = await fetch(`${url}/send`, { method: 'POST', headers: JSON_HEADERS, body: '{}' });
            if (!res.ok) {
                showToast('error', `${t('mrem.sendFailed')} ${apiErrorText(await readApiError(res), t)}`);
                return 'refused';
            }
            showToast('success', t('mrem.sendDone'));
            return 'saved';
        } catch {
            showToast('error', t('common.resultUnknown'));
            return 'unknown';
        } finally {
            await reread();
        }
    });
    if (view.covered === 0) return null;
    const usable = view.engine.state === 'ready' || view.engine.state === 'installing';
    return (
        <section className="space-y-3" data-mail-remote-boxes="">
            <h3 className="text-sm font-semibold text-fg">{t(domainId === null ? 'mrem.boxesServer' : 'mrem.boxes')}</h3>
            <p className="text-sm text-fg-muted">
                {t('mrem.count', { current: number(view.current), covered: number(view.covered) })}{view.late > 0 && <>; <span className="text-warning">{t('mrem.countLate', { late: number(view.late) })}</span></>}
            </p>
            {view.working?.address && <div>
                <p className="text-sm text-fg-muted [overflow-wrap:anywhere]" role="status">
                    {t('mrem.now', { address: view.working.address, work: t(workWord(view.working.work)) })}
                    {view.working.total > 0 && ` (${t('mrem.workOf', { done: sizeWord(view.working.done, locale), total: sizeWord(view.working.total, locale) })})`}
                </p>
                <Silent since={view.working.silentSince} />
            </div>}
            {view.mayManage && usable && (
                <div className="flex flex-wrap items-center gap-3">
                    <Button type="button" icon={Send} loading={runner.saving} disabled={stale} onClick={() => void send()} className="max-sm:min-h-11" data-mail-remote-send="">{t('mrem.send')}</Button>
                    <p className="min-w-0 max-w-[60ch] flex-1 basis-60 text-xs text-fg-muted">{t('mrem.sendHint')}</p>
                </div>
            )}
            {view.boxes.length === 0 ? <p className="flex items-center gap-1.5 text-sm text-fg-muted"><MailCheck className="h-4 w-4 text-success" aria-hidden="true" />{t('mrem.boxesNone')}</p> : (
                <ul className="divide-y divide-border rounded-lg border border-border bg-surface">
                    {view.boxes.map((box) => <BoxRow key={box.store} box={box} view={view} url={url} admin={admin} reread={reread} />)}
                </ul>
            )}
            {view.more && <p className="text-xs text-fg-subtle">{t('mrem.more', { n: view.boxes.length })}</p>}
        </section>
    );
}

/**
 * Copies there that this server did not send: the administrator says that it
 * goes on there. Asked first, because from then on all of them are cleared
 * together.
 */
function Own({ view, url, admin, reread }: { view: View; url: string; admin: boolean; reread: () => Promise<unknown> }) {
    const { t } = useMailRemoteWords();
    const press = usePress(reread);
    if (!admin || ![...view.boxes, ...view.left].some((box) => box.foreign > 0)) return null;
    const own = () => void confirmAction({
        title: t('mrem.own.title'),
        message: `${t('mrem.own.message')}\n${t('mrem.own.first')}`,
        lost: [t('mrem.own.lostDay'), t('mrem.own.lostOld')],
        kept: [t('mrem.left.kept')],
        confirmLabel: t('mrem.own.confirm'),
        tone: 'danger',
        action: () => press(`${url}/own`, null, t('mrem.own.done'), t('mrem.own.failed')),
    });
    return (
        <div className="flex flex-wrap items-center gap-3">
            <Button type="button" icon={CheckCheck} onClick={own} className="max-sm:min-h-11" data-mail-remote-own="">{t('mrem.own')}</Button>
            <p className="min-w-0 max-w-[60ch] flex-1 basis-60 text-xs text-fg-muted">{t('mrem.own.hint')}</p>
        </div>
    );
}

function Left({ view, url, admin, reread }: { view: View; url: string; admin: boolean; reread: () => Promise<unknown> }) {
    const { t, locale } = useMailRemoteWords();
    const press = usePress(reread);
    if (view.left.length === 0) return null;
    // Another entry or another server uses the same copies: only the line goes.
    const unlist = (box: RemoteBox) => void confirmAction({
        title: t('mrem.unlist.title', { address: box.address, place: box.destination }),
        message: t(box.foreign > 0 ? 'mrem.unlist.foreign' : 'mrem.unlist.shared'),
        kept: [t('mrem.unlist.kept', { n: box.copies.toLocaleString(locale) })],
        confirmLabel: t('mrem.unlist.confirm'),
        action: () => press(`${url}/remove`, box.store, t('mrem.unlist.done'), t('mrem.unlist.failed')),
    });
    const remove = (box: RemoteBox) => void confirmAction({
        title: t('mrem.left.title', { address: box.address, place: box.destination }),
        message: t('mrem.left.message'),
        lost: [t('mrem.left.lost', { n: box.copies.toLocaleString(locale) })],
        kept: [t(box.state === 'deleted' ? 'mrem.left.keptDeleted' : 'mrem.left.kept')],
        confirmLabel: t('mrem.left.confirm'),
        tone: 'danger',
        action: () => press(`${url}/remove`, box.store, t('mrem.left.done'), t('mrem.left.failed')),
    });
    return (
        <section className="space-y-2" data-mail-remote-left="">
            <h3 className="text-sm font-semibold text-fg">{t('mrem.left')}</h3>
            <p className="max-w-[75ch] text-sm text-fg-muted">{t('mrem.leftHint')}</p>
            <ul className="divide-y divide-border rounded-lg border border-border bg-surface">
                {view.left.map((box) => (
                    <li key={box.store} className="flex flex-wrap items-start justify-between gap-3 p-3 text-sm" data-mail-remote-box={box.address} data-mail-remote-state={box.state}>
                        <div className="min-w-0 flex-1 basis-60">
                            <p className="font-medium text-fg [overflow-wrap:anywhere]">{box.address} <span className="font-normal text-fg-muted">({t(boxWord(box))})</span></p>
                            <Copies box={box} />
                            {box.foreign > 0 && <p className="mt-1 max-w-[75ch] text-warning">{t('mrem.left.foreign')}</p>}
                            <Reason box={box} view={view} admin={admin} />
                        </div>
                        {view.mayManage && box.state !== 'removing' && (
                            box.onlyEntry ? <Button type="button" onClick={() => unlist(box)} className="max-sm:min-h-11" data-mail-remote-unlist="">{t('mrem.unlist')}</Button>
                                : <Button type="button" variant="danger" icon={Trash2} onClick={() => remove(box)} className="max-sm:min-h-11" data-mail-remote-remove="">{t('mrem.left.remove')}</Button>
                        )}
                    </li>
                ))}
            </ul>
            {view.moreLeft && <p className="text-xs text-fg-subtle">{t('mrem.more', { n: view.left.length })}</p>}
        </section>
    );
}

export function MailRemote({ domainId, readOnly = false, turnOn = false, onClose }: {
    /** null: the whole server (administrator). */
    domainId: number | null;
    readOnly?: boolean;
    /** Opened by "See and turn on": the switch is on already, and nothing is saved. */
    turnOn?: boolean;
    onClose: () => void;
}) {
    const { t } = useMailRemoteWords();
    const { role } = useAuth();
    const admin = role === 'admin';
    const url = mailRemoteURL(domainId);
    const read = useRemote(url, decodeMailRemote);
    useRefreshEvery(read, remoteReadEvery(read.remote.state === 'known' ? read.remote.value : null));
    const heading = useRef<HTMLHeadingElement>(null);
    useEffect(() => heading.current?.focus(), []);
    return (
        <div className="space-y-5" data-mail-remote-page="">
            <button type="button" onClick={onClose} className="inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline max-sm:min-h-11">
                <ArrowLeft className="h-4 w-4" aria-hidden="true" />{t('mrem.back')}
            </button>
            <h2 ref={heading} tabIndex={-1} className="w-fit text-lg font-semibold text-fg outline-none">{t('mrem.title')}</h2>
            <RemoteGate remote={read.remote} checking={t('mrem.reading')} failed={t('mrem.unread')} onRetry={() => void read.retry()} busy={read.reading}>
                {({ value: answer, stale, observedAt }) => {
                    const value = readOnly ? { ...answer, mayManage: false } : answer;
                    const { engine, plan, every } = value;
                    // The passphrase of what the administrator chose, unless the choice below shows the same place.
                    const set = plan?.held ? plan : every?.destinationId === (plan?.enabled ? plan.destinationId : 0) ? null : every;
                    return (
                        <>
                            <p className="max-w-[75ch] text-sm text-fg-muted">
                                {t('mrem.intro')}{' '}
                                {engine.program && (engine.state === 'ready' ? t('mrem.engineReady', { program: engine.program, version: engine.version })
                                    : (engine.state === 'none' || engine.state === 'installing') && t('mrem.engine', { program: engine.program }))}
                            </p>
                            <Engine view={value} url={url} admin={admin} reread={read.retry} />
                            {every && <p className="max-w-[75ch] text-sm text-fg" data-mail-remote-every="">{t('mrem.every', { place: every.destination, daily: every.keepDaily, weekly: every.keepWeekly })}</p>}
                            {plan?.held && <p className="max-w-[75ch] text-sm text-fg" data-mail-remote-held="">{t('mrem.held', { place: plan.earlier ? t('mrem.earlier') : plan.destination })}</p>}
                            {value.places.filter((one) => one.id === set?.destinationId).map((one) => <MailPassphrase key={one.id} place={one} />)}
                            {value.mayManage && !plan?.held && (engine.state !== 'unsupported' || plan?.enabled) && (
                                <Where domainId={domainId} view={value} url={url} stale={stale} reading={read.reading} admin={admin} turnOn={turnOn} reread={read.retry} />
                            )}
                            {value.accounts === 0 && (plan?.enabled || every) && domainId !== null && (
                                <KnownEmpty of={{ value, observedAt }} icon={Mail} title={t('mnight.empty')} hint={t('mnight.emptyHint')} />
                            )}
                            <Boxes domainId={domainId} view={value} url={url} stale={stale} admin={admin} reread={read.retry} />
                            <Own view={value} url={url} admin={admin} reread={read.retry} />
                            <Left view={value} url={url} admin={admin} reread={read.retry} />
                        </>
                    );
                }}
            </RemoteGate>
        </div>
    );
}

export default MailRemote;
