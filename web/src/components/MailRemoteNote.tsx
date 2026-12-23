import { UploadCloud, ShieldAlert, ShieldCheck, ShieldQuestion } from 'lucide-react';
import { useMailRemoteWords } from '../i18n/mailRemote';
import { apiErrorText, readApiError } from '../lib/apiError';
import { decodeMailRemote, mailRemoteURL, remotePlaces, remoteReadEvery, remoteStands, type MailRemote, type RemoteAsk } from '../lib/mailRemote';
import { useRefreshEvery, useRemote } from '../lib/remote';
import { showToast } from './Toast';
import { SameDiskNote } from './MailNightsParts';
import { Guidance } from './kit/rows/Guidance';
import { useSaveRun } from './kit/save/saveRun';
import { sizeWord } from './kit/words';
import { Button, Checking, CouldNotCheck } from './ui';

// The sentence at the top of "Mail backups" (23 Dec 2026): the mail is only on
// this server, or how its remote copy stands. Where a schedule sends the site
// backups to a place already, whether the mail goes there too is asked here
// once, with its size; nothing is sent until somebody says yes.
//
// "Posta yedekleri"nin başındaki cümle: postalar yalnız bu sunucuda mı, uzak
// kopya ne durumda. Var olan bir zamanlama için bir kez, boyutuyla sorulur.

function Ask({ ask, url, onOpen, reread }: { ask: RemoteAsk; url: string; onOpen: (turnOn: boolean) => void; reread: () => Promise<unknown> }) {
    const { t, locale } = useMailRemoteWords();
    const runner = useSaveRun();
    const no = () => runner.run(async () => {
        try {
            const res = await fetch(url, { method: 'PUT', headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ destination_id: ask.destinationId, keep_daily: ask.keepDaily, keep_weekly: ask.keepWeekly, enabled: false }) });
            if (!res.ok) {
                showToast('error', `${t('mrem.saveFailed')} ${apiErrorText(await readApiError(res), t)}`);
                return 'refused';
            }
            showToast('success', t('mrem.ask.noDone'));
            return 'saved';
        } catch {
            showToast('error', t('common.resultUnknown'));
            return 'unknown';
        } finally {
            await reread();
        }
    });
    const n = ask.mailboxes.toLocaleString(locale);
    return (
        <Guidance tone="waiting" title={t('mrem.ask.title', { place: ask.destination })} then={t('mrem.ask.then')} live="off" data-mail-remote-ask=""
            why={ask.bytes < 0 ? t('mrem.ask.whyUnknown', { n }) : t('mrem.ask.why', { n, size: sizeWord(ask.bytes, locale) })}
            action={<>
                <Button type="button" variant="primary" icon={UploadCloud} onClick={() => onOpen(true)} disabled={runner.saving} className="max-sm:min-h-11" data-mail-remote-yes="">{t('mrem.ask.yes')}</Button>
                <Button type="button" onClick={() => void no()} loading={runner.saving} className="max-sm:min-h-11" data-mail-remote-no="">{t('mrem.ask.no')}</Button>
            </>} />
    );
}

export function MailRemoteNote({ domainId, readOnly = false, onOpen }: {
    /** null: the whole server (administrator). */
    domainId: number | null;
    readOnly?: boolean;
    onOpen: (turnOn: boolean) => void;
}) {
    const { t, locale } = useMailRemoteWords();
    const url = mailRemoteURL(domainId);
    const read = useRemote(url, decodeMailRemote);
    const view: MailRemote | null = read.remote.state === 'known' ? read.remote.value : read.remote.state === 'unknown' ? read.remote.previous?.value ?? null : null;
    useRefreshEvery(read, remoteReadEvery(view));
    if (read.remote.state === 'loading') return <Checking label={t('mrem.note.reading')} />;
    if (!view) return <CouldNotCheck text={t('mrem.note.unread')} onRetry={() => void read.retry()} busy={read.reading} />;
    const stands = remoteStands(view);
    const mayChange = !readOnly && view.mayManage;
    if (stands === 'off') {
        return (
            <div className="space-y-3">
                <SameDiskNote server={domainId === null} action={mayChange && !view.asks && (
                    <Button type="button" icon={UploadCloud} onClick={() => onOpen(false)} className="max-sm:min-h-11" data-mail-remote-open="">{t('mrem.note.add')}</Button>
                )} />
                {mayChange && view.asks && <Ask ask={view.asks} url={url} onOpen={onOpen} reread={read.retry} />}
                {!mayChange || view.left.length === 0 ? null : <Button type="button" onClick={() => onOpen(false)} className="max-sm:min-h-11">{t('mrem.note.open')}</Button>}
            </div>
        );
    }
    const number = (value: number) => value.toLocaleString(locale);
    // Green only once every mailbox has its copy there: a first copy still on
    // its way protects nothing yet.
    const well = stands === 'current';
    const calm = stands === 'none' || stands === 'waiting';
    const Icon = well ? ShieldCheck : calm ? UploadCloud : stands === 'late' ? ShieldAlert : ShieldQuestion;
    return (
        <div className={`flex items-start gap-2 rounded-lg border p-3 text-sm text-fg ${well ? 'border-success/30 bg-success/10' : calm ? 'border-border bg-surface' : 'border-warning-mark/50 bg-warning-mark/20'}`} data-mail-remote={stands}>
            <Icon className={`mt-0.5 h-4 w-4 shrink-0 ${well ? 'text-success' : calm ? 'text-fg-muted' : 'text-warning'}`} aria-hidden="true" />
            <div className="min-w-0 space-y-2">
                <p className="max-w-[75ch] [overflow-wrap:anywhere]" role="status">
                    {stands === 'problem' && view.covered === 0 ? t('mrem.note.earlier') : t(`mrem.note.${stands}`, { place: remotePlaces(view, t('mrem.earlier')), current: number(view.current), covered: number(view.covered), late: number(view.late) })}
                </p>
                <Button type="button" icon={UploadCloud} onClick={() => onOpen(false)} className="max-sm:min-h-11" data-mail-remote-open="">{t('mrem.note.open')}</Button>
            </div>
        </div>
    );
}
