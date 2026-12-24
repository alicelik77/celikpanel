import { Archive, Mail, Undo2 } from 'lucide-react';
import { useAuth } from '../auth/AuthContext';
import { useMailBackWords } from '../i18n/mailBack';
import { useMailNightsWords } from '../i18n/mailNights';
import { apiErrorText, readApiError } from '../lib/apiError';
import { formatDateTime } from '../lib/dateFormat';
import { decodeDomainNights, domainMailNightsURL, nightStateWord, nightsUnderWay, type NightBox } from '../lib/mailNights';
import { useRefreshEvery, useRemote } from '../lib/remote';
import { showToast } from './Toast';
import { MailRemoteNote } from './MailRemoteNote';
import { NightPauseNote, NightReason } from './MailNightsParts';
import { Button, KnownEmpty, RemoteGate, StatusDot, type StatusDotTone } from './ui';
import { useSaveRun } from './kit/save/saveRun';
import { sizeWord } from './kit/words';

// A domain's nightly mail copies (23 Dec 2026): what each mailbox has, and
// one more copy now. The copies are made by themselves; the page only reads,
// and reads again by itself while something is being copied.
//
// Alan adının gecelik posta kopyaları: her kutuda ne var ve şimdi bir kopya
// daha. Sayfa yalnız okur; kopyalama sürerken kendiliğinden yeniden okur.

function toneOf(box: NightBox): StatusDotTone {
    if (box.state === 'done') return 'success';
    if (box.state === 'failed') return box.class === 'failed' ? 'danger' : 'unknown';
    return box.state === 'none' ? 'idle' : 'unknown';
}

function BoxRow({ box }: { box: NightBox }) {
    const { t, locale } = useMailNightsWords();
    const date = (value: string) => formatDateTime(value, locale);
    return (
        <li className="p-3 text-sm" data-mail-night-box={box.address} data-mail-night-state={box.state}>
            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <p className="min-w-0 font-medium text-fg [overflow-wrap:anywhere]">{box.address}</p>
                <span className="inline-flex items-center gap-1.5 text-fg-muted"><StatusDot tone={toneOf(box)} />{t(nightStateWord(box))}</span>
            </div>
            <p className="mt-0.5 text-fg-muted">
                {box.copies === 0 ? t('mnight.noCopies')
                    : box.copies === 1 ? t('mnight.copiesOne', { newest: date(box.newestAt) })
                    : t('mnight.copies', { n: box.copies, newest: date(box.newestAt), oldest: date(box.oldestAt) })}
            </p>
            {box.copies > 0 && (
                <p className="mt-0.5 text-fg-muted">
                    {box.bytes < 0 ? t('mnight.holdsUnknown', { messages: box.messages.toLocaleString(locale) })
                        : t('mnight.holds', { messages: box.messages.toLocaleString(locale), size: sizeWord(box.bytes, locale) })}
                </p>
            )}
            {box.copies > 0 && box.leftOut > 0 && <p className="mt-0.5 text-fg-muted">{t('mnight.leftOut', { n: box.leftOut })}</p>}
            {box.copies > 0 && box.webmailFailed && <p className="mt-0.5 text-warning">{t('mnight.webmailFailed')}</p>}
            {box.state === 'failed' && <NightReason code={box.reasonCode} kind={box.class} detail={box.detail} nextTryAt={box.nextTryAt} />}
        </li>
    );
}

export function DomainMailBackups({ domainId, readOnly = false, onBringBack, onRemote }: {
    domainId: number;
    readOnly?: boolean;
    /** Opens "Bring mail back" for these mailboxes. */
    onBringBack: (boxes: Array<{ id: number; address: string }>) => void;
    /** Opens "Remote copy"; turnOn: with the switch on already, nothing saved. */
    onRemote: (turnOn: boolean) => void;
}) {
    const { t, locale } = useMailBackWords();
    const { role } = useAuth();
    const url = domainMailNightsURL(domainId);
    const read = useRemote(url, decodeDomainNights);
    const view = read.remote.state === 'known' ? read.remote.value : null;
    const underWay = view ? nightsUnderWay(view) : 0;
    // Also after a read that failed (the panel restarting for its update): the
    // page then asks again by itself, as the server's own page does.
    useRefreshEvery(read, underWay > 0 && !view?.paused ? 3000 : 60_000);
    const starter = useSaveRun();

    // One request at a time, also for two quick presses (useSaveRun).
    const start = () => starter.run(async () => {
        try {
            const res = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' });
            if (!res.ok) {
                showToast('error', `${t('mnight.nowFailed')} ${apiErrorText(await readApiError(res), t)}`);
                return 'refused';
            }
            const answer = await res.json().then((body: unknown) => body as { queued?: number; just_copied?: number } | null, () => null);
            showToast('success', answer?.just_copied ? t('mnight.queuedSome', { n: answer.queued ?? 0, just: answer.just_copied }) : t('mnight.queued'));
            return 'saved';
        } catch {
            // No answer: whether they were queued is not known; the list is read again.
            showToast('error', t('common.resultUnknown'));
            return 'unknown';
        } finally {
            await read.retry();
        }
    });

    return (
        <div className="space-y-4" data-mail-nights="">
            <MailRemoteNote domainId={domainId} readOnly={readOnly} onOpen={onRemote} />
            <RemoteGate remote={read.remote} checking={t('mnight.reading')} failed={t('mnight.unread')} onRetry={() => void read.retry()} busy={read.reading}>
                {({ value, stale, observedAt }) => (
                    <>
                        <p className="max-w-[75ch] text-sm text-fg-muted">
                            {t('mnight.intro', { n: value.nights })}{' '}
                            {value.nightRunning ? t('mnight.runningNow') : t('mnight.next', { date: formatDateTime(value.nextNightAt, locale) })}
                        </p>
                        {value.paused && <NightPauseNote paused={value.paused} admin={role === 'admin'} />}
                        {value.boxes.length === 0 ? (
                            <KnownEmpty of={{ value, observedAt }} icon={Mail} title={t('mnight.empty')} hint={t('mnight.emptyHint')} />
                        ) : (
                            <>
                                {!readOnly && value.mayStart && (
                                    <div className="flex flex-wrap items-center gap-3">
                                        <Button type="button" variant="primary" icon={Archive} loading={starter.saving} disabled={stale || nightsUnderWay(value) > 0 || value.pressAgainAt !== ''}
                                            onClick={() => void start()} className="max-sm:min-h-11" data-mail-night-start="">
                                            {t('mnight.now')}
                                        </Button>
                                        <p className="min-w-0 max-w-[60ch] flex-1 basis-60 text-xs text-fg-muted" role="status">
                                            {nightsUnderWay(value) > 0 && !value.paused ? t('mnight.working', { n: nightsUnderWay(value) })
                                                : value.pressAgainAt ? t('mnight.again', { date: formatDateTime(value.pressAgainAt, locale) }) : t('mnight.nowHint')}
                                        </p>
                                    </div>
                                )}
                                {!readOnly && value.mayStart && (
                                    <div className="flex flex-wrap items-center gap-3">
                                        <Button type="button" icon={Undo2} onClick={() => onBringBack(value.boxes)} className="max-sm:min-h-11" data-mail-back-open="">{t('mback.open')}</Button>
                                        <p className="min-w-0 max-w-[60ch] flex-1 basis-60 text-xs text-fg-muted">{t('mback.openHint')}</p>
                                    </div>
                                )}
                                <ul className="divide-y divide-border rounded-lg border border-border bg-surface">
                                    {value.boxes.map((box) => <BoxRow key={box.id} box={box} />)}
                                </ul>
                                <p className="max-w-[75ch] text-xs text-fg-subtle">{t('mnight.sizeWhy')}</p>
                            </>
                        )}
                    </>
                )}
            </RemoteGate>
        </div>
    );
}

export default DomainMailBackups;
