import { useEffect, useState } from 'react';
import { AlertTriangle, CheckCircle2, Info, ShieldAlert } from 'lucide-react';
import { useMailConfigWords } from '../i18n/mailConfig';
import { MAIL_SEARCH_URL, decodeMailSearchView, mailSearchCodeWords, mailSearchWords, type T, type Tone } from '../lib/mailSearch';
import { apiErrorText, readApiError } from '../lib/apiError';
import { confirmAction, type OperationEnd } from '../lib/confirmAction';
import { refreshRemote, useRemote } from '../lib/remote';
import { flowSteps, sendWithSteps } from '../lib/requestProgress';
import { Button, RemoteGate } from './ui';

// Search inside messages (21 Dec 2026), administrator only, server-wide: the
// mail server keeps an index of the text of every message. One sentence says
// the state, who acts and what comes next; one button turns it on or off and
// runs with the server's real steps; while the existing mail is indexed in
// the background the progress reads again by itself (reading never starts or
// changes anything). Turning off asks first in the panel's own window.
//
// İleti içinde arama: yalnız yönetici, sunucu geneli. Tek cümle durumu, kimin
// yapacağını ve sonrasını söyler; tek düğme açar ya da kapatır. Arka plandaki
// dizinleme ilerlemesi kendiliğinden okunur.

const tones = {
    ok: { icon: CheckCircle2, surface: 'border-success/40 bg-success/10' },
    warn: { icon: AlertTriangle, surface: 'border-warning-mark/50 bg-warning-mark/15' },
    bad: { icon: ShieldAlert, surface: 'border-danger/40 bg-danger/10' },
    info: { icon: Info, surface: 'border-border bg-surface-2/40' },
} as const;

function Line({ tone, text, mark }: { tone: Tone; text: string; mark: string }) {
    const { icon: Icon, surface } = tones[tone];
    return (
        <div role="status" data-mail-search-state={mark} className={`mb-3 flex items-start gap-2 rounded-lg border p-3 text-sm text-fg ${surface}`}>
            <Icon className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
            <p className="min-w-0 max-w-[75ch] flex-1 break-words">{text}</p>
        </div>
    );
}

/** How On or Off ended, from the panel's answer. */
async function mailSearchEnd(res: Response, t: T, done: string): Promise<OperationEnd> {
    if (!res.ok) {
        const error = await readApiError(res);
        const own = mailSearchCodeWords(error.code ?? '', '', t, '', error.vars?.free_gb);
        return { state: res.status === 409 ? 'blocked' : 'failed', reason: own ?? apiErrorText(error, t) };
    }
    const answer = await res.json() as { unknown?: string; result?: { applied?: boolean; code?: string; class?: string; error?: string } };
    if (answer.unknown) return { state: 'unknown', reason: t('msearch.code.lost') };
    if (answer.result?.applied) return { state: 'done', message: done };
    const code = answer.result?.code ?? '';
    const reason = mailSearchCodeWords(code, answer.result?.error ?? '', t) ?? t('msearch.code.failed', { detail: answer.result?.error ?? '' });
    if (answer.result?.class === 'unknown') return { state: 'unknown', reason };
    return { state: answer.result?.class === 'verified_failure' ? 'failed' : 'blocked', reason };
}

export function MailSearchIndex() {
    const { t } = useMailConfigWords();
    const read = useRemote(MAIL_SEARCH_URL, decodeMailSearchView);
    const view = read.remote.state === 'known' ? read.remote.value : null;
    const running = view?.state === 'running';
    const retry = read.retry;
    const [holding, setHolding] = useState(false);
    const [holdProblem, setHoldProblem] = useState<{ tone: Tone; text: string } | null>(null);
    // While the pass runs the progress reads again by itself; reading never
    // starts or changes the pass.
    useEffect(() => {
        if (!running) return;
        const timer = window.setInterval(() => void retry(), 3000);
        return () => window.clearInterval(timer);
    }, [running, retry]);

    const turn = async (on: boolean) => {
        await confirmAction({
            title: t('msearch.title'),
            message: on ? t('msearch.confirmOn') : t('msearch.confirmOff'),
            tone: on ? 'default' : 'danger',
            confirmLabel: on ? t('msearch.turnOn') : t('msearch.turnOff'),
            progressTitle: on ? t('msearch.progressOn') : t('msearch.progressOff'),
            action: async (report) => {
                const flow = on ? 'mailSearchOn' : 'mailSearchOff';
                const steps = on ? ['check!', 'settings', 'package', 'mailboxes'] : ['check!', 'stop', 'settings', 'mailboxes'];
                try {
                    const res = await sendWithSteps(report, flowSteps(t, flow, steps), t, flow,
                        (headers) => fetch(MAIL_SEARCH_URL, { method: 'POST', headers: { ...headers, 'Content-Type': 'application/json' }, body: JSON.stringify({ op: on ? 'on' : 'off' }) }));
                    return await mailSearchEnd(res, t, on ? t('msearch.doneOn') : t('msearch.doneOff'));
                } catch {
                    return { state: 'unknown', reason: t('common.resultUnknown') };
                } finally {
                    refreshRemote(MAIL_SEARCH_URL);
                }
            },
        });
    };

    // Stop and Continue only make the background pass wait or go on; nothing
    // is installed, written or deleted by them. Their answer is read: a
    // refusal (Continue while the disk is nearly full) or a failure is shown
    // in the part, with the reason and what to do.
    const hold = async (op: 'stop' | 'continue') => {
        setHolding(true);
        setHoldProblem(null);
        try {
            const res = await fetch(MAIL_SEARCH_URL, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ op }) });
            if (!res.ok) {
                const error = await readApiError(res);
                setHoldProblem({ tone: 'bad', text: mailSearchCodeWords(error.code ?? '', '', t, '', error.vars?.free_gb) ?? apiErrorText(error, t) });
            } else {
                const answer = await res.json() as { changed?: boolean; unknown?: string };
                if (answer.unknown) setHoldProblem({ tone: 'warn', text: t('msearch.hold.stopUnknown') });
                else if (!answer.changed) setHoldProblem({ tone: 'info', text: t('msearch.hold.unchanged') });
            }
        } catch {
            setHoldProblem({ tone: 'warn', text: t('common.resultUnknown') });
        } finally {
            setHolding(false);
            refreshRemote(MAIL_SEARCH_URL);
        }
    };

    return (
        <section className="mt-5 rounded-xl border border-border bg-surface p-5" data-mail-search>
            <h3 className="mb-1 text-sm font-semibold text-fg">{t('msearch.title')}</h3>
            <p className="mb-3 max-w-[75ch] text-sm text-fg-muted">{t('msearch.desc')}</p>
            <RemoteGate remote={read.remote} checking={t('msearch.reading')} failed={t('msearch.readFailed')} onRetry={() => void read.retry()} busy={read.reading}>
                {({ value, stale }) => {
                    const said = mailSearchWords(value, t);
                    const server = value.server;
                    const apply = value.apply;
                    const applyProblem = apply.state === 'refused' || apply.state === 'failed' || apply.state === 'unknown'
                        ? mailSearchCodeWords(apply.code ?? '', apply.detail ?? '', t, server?.store) ?? t('msearch.code.failed', { detail: apply.detail ?? '' })
                        : null;
                    const closed = !server || server.state === 'unsupported' || server.state === 'edited' || server.state === 'unknown';
                    const removing = value.mode === 'remove' && value.state !== 'idle';
                    return (
                        <>
                            <Line {...said} />
                            {applyProblem && said.mark !== 'edited' && said.mark !== 'unsupported' && said.mark !== 'not-switched' && <Line tone="bad" mark="apply" text={applyProblem} />}
                            {value.enabled && value.failed > 0 && (
                                <Line tone="warn" mark="failed" text={t('msearch.state.failed', { failed: value.failed, detail: value.detail ?? '' })} />
                            )}
                            {running && value.failure_class === 'unknown' && <Line tone="warn" mark="asked-again" text={t('msearch.state.askedAgain')} />}
                            {holdProblem && <Line tone={holdProblem.tone} mark="hold" text={holdProblem.text} />}
                            <div className="flex flex-wrap items-center gap-3">
                                {!value.enabled && !closed && !removing && (
                                    <Button variant="primary" disabled={stale} onClick={() => void turn(true)}>{t('msearch.turnOn')}</Button>
                                )}
                                {value.enabled && server?.state !== 'edited' && (
                                    <Button variant="danger" disabled={stale} onClick={() => void turn(false)}>{t('msearch.turnOff')}</Button>
                                )}
                                {value.state === 'running' && (
                                    <Button disabled={stale || holding} onClick={() => void hold('stop')}>{t('msearch.stop')}</Button>
                                )}
                                {value.state === 'held' && (
                                    <Button disabled={stale || holding} onClick={() => void hold('continue')}>{t('msearch.continue')}</Button>
                                )}
                            </div>
                        </>
                    );
                }}
            </RemoteGate>
        </section>
    );
}

export default MailSearchIndex;
