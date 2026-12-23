import type { ReactNode } from 'react';
import { ShieldAlert } from 'lucide-react';
import { useMailNightsWords } from '../i18n/mailNights';
import { formatDateTime } from '../lib/dateFormat';
import { nightReason, type NightClass, type NightPause } from '../lib/mailNights';
import { Guidance } from './kit/rows/Guidance';
import { whoWord } from './kit/words';

// `server`: the administrator's page speaks for every domain, and one of them
// may send its own mail to a remote place.
// What the "Mail backups" tab and page share: the sentence about the same
// disk, the reason no mailbox can be copied, and one mailbox's reason.
// "Posta yedekleri" sekmesi ile sayfasının ortak parçaları.

export function SameDiskNote({ action, server = false }: { action?: ReactNode; server?: boolean }) {
    const { t } = useMailNightsWords();
    return (
        <div className="flex items-start gap-2 rounded-lg border border-warning-mark/50 bg-warning-mark/10 p-3 text-sm text-fg" data-mail-night-disk="">
            <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-warning" aria-hidden="true" />
            <div className="min-w-0 space-y-2">
                <p className="max-w-[75ch]">{t(server ? 'mnight.sameDiskServer' : 'mnight.sameDisk')}</p>
                {action}
            </div>
        </div>
    );
}

/** The technical line, for the administrator, closed. */
function Detail({ detail }: { detail: string }) {
    const { t } = useMailNightsWords();
    if (!detail) return null;
    return (
        <details className="mt-1 text-fg-muted">
            <summary className="cursor-pointer text-xs font-semibold">{t('mnight.detail')}</summary>
            <p className="mt-1 max-w-[75ch] font-mono text-xs [overflow-wrap:anywhere]">{detail}</p>
        </details>
    );
}

export function NightPauseNote({ paused, admin, children }: { paused: NightPause; admin: boolean; children?: ReactNode }) {
    const { t, locale } = useMailNightsWords();
    const reason = nightReason(paused.code);
    return (
        <Guidance tone="blocked" title={t('mnight.paused.title')} why={t(reason.why)} who={whoWord(t, admin ? 'you' : 'administrator')}
            next={admin ? t(reason.next) : undefined}
            then={paused.retryAt ? t('mnight.paused.then', { date: formatDateTime(paused.retryAt, locale) }) : t('mnight.paused.thenNow')}
            data-mail-night-paused={paused.code}>
            {children}
            <Detail detail={paused.detail} />
        </Guidance>
    );
}

export function NightReason({ code, kind, detail, nextTryAt }: { code: string; kind: NightClass; detail: string; nextTryAt: string }) {
    const { t, locale } = useMailNightsWords();
    const reason = nightReason(code);
    return (
        <div className={`mt-1 ${kind === 'failed' ? 'text-danger' : 'text-warning'}`} data-mail-night-reason={code}>
            <p className="max-w-[75ch]">
                {t(reason.why)} {t(reason.next)} {nextTryAt ? t('mnight.retry.at', { date: formatDateTime(nextTryAt, locale) }) : t('mnight.retry.night')}
            </p>
            <Detail detail={detail} />
        </div>
    );
}
