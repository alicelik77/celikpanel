import { Suspense, lazy, useMemo, useState } from 'react';
import { Trash2 } from 'lucide-react';
import { useMailNightsWords } from '../i18n/mailNights';
import { apiErrorText, readApiError } from '../lib/apiError';
import { confirmAction, type OperationEnd } from '../lib/confirmAction';
import { formatDateTime } from '../lib/dateFormat';
import { MAIL_NIGHTS_THIN_URL, MAIL_NIGHTS_URL, decodeServerNights, type ServerNights } from '../lib/mailNights';
import { readRemote, useRefreshEvery, useRemote } from '../lib/remote';
import { Link } from '../router';
import { MailRemoteNote } from './MailRemoteNote';
import { NightPauseNote, NightReason } from './MailNightsParts';
import { PageHeader } from './PageHeader';
import { showToast } from './Toast';
import { Button, RemoteGate, inputClass } from './ui';
import { useDraft } from './kit/save/draft';
import { ChangedMark, SaveBar, ServerMovedNote, changedRowClass } from './kit/save/SaveBar';
import { useSaveWords } from './kit/save/words';
import { sizeWord } from './kit/words';

// "Remote copy" is a page of its own: it stands in the place of this one.
const MailRemote = lazy(() => import('./MailRemote'));

// Server → Mail backups (23 Dec 2026), administrator only: how the last night
// went over the whole server, which mailboxes have no new copy and why, and
// how many nights are kept. One mailbox's copies are on its domain's page.
//
// Sunucu → Posta yedekleri: son gecenin nasıl geçtiği, yeni kopyası
// alınamayan kutular ve nedeni, kaç gecenin saklandığı.

function NightsKept({ view, stale, reread, reading }: { view: ServerNights; stale: boolean; reread: () => Promise<unknown>; reading: boolean }) {
    const { t } = useMailNightsWords();
    const say = useSaveWords();
    const draft = useDraft(useMemo(() => ({ nights: String(view.nights) }), [view]));
    const typed = draft.values?.nights ?? '';
    const range = { min: view.min, max: view.max };
    const wrong = !/^\d{1,3}$/.test(typed) || Number(typed) < view.min || Number(typed) > view.max;
    const save = () => draft.save(async (_, values) => {
        const res = await fetch(MAIL_NIGHTS_URL, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ nights: Number(values.nights) }) });
        if (!res.ok) {
            showToast('error', `${t('mnight.keep.failed')} ${apiErrorText(await readApiError(res), t)}`);
            return 'refused';
        }
        decodeServerNights(await res.json());
        return 'saved';
    }).then((outcome) => {
        if (outcome === 'saved') void reread();
    });
    return (
        <section className="rounded-xl border border-border bg-surface p-5">
            <h2 className="mb-3 text-sm font-semibold text-fg">{t('mnight.keep.title')}</h2>
            <div className={`rounded-r px-2 py-1 text-sm ${draft.isChanged('nights') ? changedRowClass : ''}`}>
                <label htmlFor="mail-nights-kept" className="mb-1 block text-xs text-fg-muted">
                    {t('mnight.keep.label')}{draft.isChanged('nights') && <ChangedMark />}
                </label>
                <input id="mail-nights-kept" type="number" inputMode="numeric" min={view.min} max={view.max} value={typed} disabled={draft.saving}
                    aria-describedby="mail-nights-kept-hint" aria-invalid={wrong || undefined}
                    onChange={(event) => draft.set('nights', event.target.value)} className={`${inputClass} field-xs`} />
                <p id="mail-nights-kept-hint" className="mt-1 max-w-[75ch] text-xs text-fg-subtle">{t('mnight.keep.hint', range)}</p>
                {draft.isMoved('nights') && draft.base && <ServerMovedNote value={draft.base.nights} onTake={() => draft.take('nights')} />}
            </div>
            <SaveBar className="-mx-5 px-5 pb-0" count={draft.count} saving={draft.saving}
                blockedBy={stale ? say('stale') : wrong ? t('mnight.keep.invalid', range) : undefined}
                unknown={draft.outcome === 'unknown' ? { held: draft.held, checking: reading, onCheck: () => void reread() } : undefined}
                onSave={() => void save()} onDiscard={draft.reset} />
        </section>
    );
}

function ThisServer({ view }: { view: ServerNights }) {
    const { t, locale } = useMailNightsWords();
    const number = (value: number) => value.toLocaleString(locale);
    return (
        <section className="space-y-1 rounded-xl border border-border bg-surface p-5 text-sm text-fg-muted">
            <h2 className="mb-2 text-sm font-semibold text-fg">{t('mnight.server.title')}</h2>
            {view.mailboxes === 0 ? <p>{t('mnight.server.none')}</p> : (
                <p className="text-fg">{t('mnight.server.copied', { copied: number(view.copied), mailboxes: number(view.mailboxes) })}</p>
            )}
            {view.copies > 0 && (
                <p>{t(view.bytesUnknown > 0 ? 'mnight.server.sizeAtLeast' : 'mnight.server.size', { copies: number(view.copies), size: sizeWord(view.bytes, locale) })}</p>
            )}
            {view.running ? (
                <p role="status" data-mail-night-progress="">
                    {t('mnight.server.progress', { done: number(view.done), mailboxes: number(view.mailboxes) })}
                    {view.current && <>; {t('mnight.server.current', { address: view.current })}</>}
                </p>
            ) : view.mailboxes > 0 && (
                <p>{view.finishedAt ? t('mnight.server.last', { date: formatDateTime(view.finishedAt, locale) }) : t('mnight.server.never')}</p>
            )}
            <p className="max-w-[75ch]">{t('mnight.server.deleted')}</p>
        </section>
    );
}

function Problems({ view }: { view: ServerNights }) {
    const { t, locale } = useMailNightsWords();
    return (
        <section className="rounded-xl border border-border bg-surface p-5 text-sm">
            <h2 className="mb-2 text-sm font-semibold text-fg">{t('mnight.problems.title')}</h2>
            {view.problems.length === 0 ? <p className="text-fg-muted">{t('mnight.problems.none')}</p> : (
                <ul className="divide-y divide-border">
                    {view.problems.map((one) => (
                        <li key={one.address} className="py-3 first:pt-0 last:pb-0" data-mail-night-problem={one.address}>
                            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                                <p className="min-w-0 font-medium text-fg [overflow-wrap:anywhere]">{one.address}</p>
                                <Link to={`/domains/${encodeURIComponent(one.domain)}`} className="text-primary hover:underline">{t('mnight.problems.open')}</Link>
                            </div>
                            <p className="mt-0.5 text-fg-muted">{one.newestAt ? t('mnight.problems.newest', { date: formatDateTime(one.newestAt, locale) }) : t('mnight.noCopies')}</p>
                            <NightReason code={one.reasonCode} kind={one.class} detail={one.detail} nextTryAt={one.nextTryAt} />
                        </li>
                    ))}
                </ul>
            )}
            {view.moreProblems && <p className="mt-2 text-xs text-fg-subtle">{t('mnight.problems.more', { n: view.problems.length })}</p>}
        </section>
    );
}

/** While the disk is nearly full: every copy but the newest of each mailbox goes, after the panel's own question. */
function ThinButton({ view, reread }: { view: ServerNights; reread: () => Promise<unknown> }) {
    const { t, locale } = useMailNightsWords();
    const number = (value: number) => value.toLocaleString(locale);
    const ask = () => void confirmAction({
        title: t('mnight.thin.title'),
        message: t('mnight.thin.message'),
        lost: [t('mnight.thin.lost', { n: number(view.olderCopies) }),
            t(view.bytesUnknown > 0 ? 'mnight.thin.sizeAtLeast' : 'mnight.thin.size', { size: sizeWord(view.bytes, locale) })],
        confirmLabel: t('mnight.thin.confirm'),
        tone: 'danger',
        progressTitle: t('mnight.thin.progress'),
        action: async (report): Promise<OperationEnd> => {
            const since = Date.now();
            try {
                const res = await fetch(MAIL_NIGHTS_THIN_URL, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' });
                if (!res.ok) return { state: 'failed', reason: `${t('mnight.thin.failed')} ${apiErrorText(await readApiError(res), t)}` };
                // The server deletes one mailbox's copies after the other; it goes on by itself also when this window is gone.
                let now = decodeServerNights(await res.json());
                while (now.thin.running) {
                    report.steps([{ id: 'thin', label: t('mnight.thin.step', { n: number(now.thin.removed) }), state: 'running', since }]);
                    await new Promise((resolve) => setTimeout(resolve, 2000));
                    const again = await readRemote(MAIL_NIGHTS_URL, decodeServerNights);
                    if (again.state !== 'known') return { state: 'unknown', reason: t('common.resultUnknown') };
                    now = again.value;
                }
                if (now.thin.failed > 0) return { state: 'failed', reason: t('mnight.thin.unfinished', { n: number(now.thin.removed), failed: number(now.thin.failed) }) };
                return { state: 'done', title: t('mnight.thin.done', { n: number(now.thin.removed) }) };
            } catch {
                return { state: 'unknown', reason: t('common.resultUnknown') };
            } finally {
                await reread();
            }
        },
    });
    if (view.thin.running) return <p className="text-sm" role="status" data-mail-night-thinning="">{t('mnight.thin.running', { n: number(view.thin.removed) })}</p>;
    if (!view.mayThin) return null;
    return <Button type="button" variant="danger" icon={Trash2} onClick={ask} className="max-sm:min-h-11" data-mail-night-thin="">{t('mnight.thin.button')}</Button>;
}

export function MailBackupsPage() {
    const { t, locale } = useMailNightsWords();
    const read = useRemote(MAIL_NIGHTS_URL, decodeServerNights);
    const running = read.remote.state === 'known' && ((read.remote.value.running && !read.remote.value.paused) || read.remote.value.thin.running);
    useRefreshEvery(read, running ? 3000 : 60_000);
    const [remote, setRemote] = useState<'' | 'open' | 'on'>('');
    return (
        <div className="p-4 sm:p-6 md:p-8">
            <PageHeader title={t('nav.mailBackups')} breadcrumb={[t('common.home'), t('nav.mailBackups')]} />
            {remote ? (
                <div className="max-w-5xl"><Suspense fallback={null}><MailRemote domainId={null} turnOn={remote === 'on'} onClose={() => setRemote('')} /></Suspense></div>
            ) : <div className="max-w-5xl space-y-5">
                <MailRemoteNote domainId={null} onOpen={(turnOn) => setRemote(turnOn ? 'on' : 'open')} />
                <RemoteGate remote={read.remote} checking={t('mnight.reading')} failed={t('mnight.unread')} onRetry={() => void read.retry()} busy={read.reading}>
                    {({ value, stale }) => (
                        <>
                            <p className="max-w-[75ch] text-sm text-fg-muted">
                                {t('mnight.intro', { n: value.nights })} {value.running ? t('mnight.runningNow') : t('mnight.next', { date: formatDateTime(value.nextNightAt, locale) })}
                            </p>
                            {value.paused ? (
                                <NightPauseNote paused={value.paused} admin><ThinButton view={value} reread={read.retry} /></NightPauseNote>
                            ) : value.thin.running && <ThinButton view={value} reread={read.retry} />}
                            <ThisServer view={value} />
                            {value.mailboxes > 0 && !value.paused && <Problems view={value} />}
                            <NightsKept view={value} stale={stale} reread={read.retry} reading={read.reading} />
                        </>
                    )}
                </RemoteGate>
            </div>}
        </div>
    );
}
