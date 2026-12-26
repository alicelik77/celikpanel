// The one confirmed webmail (Roundcube) update flow (alpha.107, D-038 §9; moved
// here in alpha.108 so the Components row and the webmail card start the SAME
// operation): the confirmation dialog, the visible waiting, and the result in
// the owner's words.
//
// alpha.109 (Frankfurt): the update is a durable server operation. Confirming
// sends one POST with a request id and follows the operation by reading it
// (polling never starts a second update; a lost answer is looked up by its
// request id). After a reload the screen re-attaches to a running update from
// the check's last_update, and afterwards it says the outcome: updated,
// failed and put back with the cause, not changed, or not known.
//
// Tek onaylı web postası güncelleme akışı. Güncelleme sunucuda kalıcı bir
// işlemdir: onay tek bir POST gönderir, işlem okunarak izlenir; yeniden
// yüklenince çalışan güncellemeye yeniden bağlanılır ve sonuç söylenir.
import { useEffect, useRef, useState } from 'react';
import { useI18n } from '../i18n';
import { Button, Dialog, KeepWords } from './ui';
import { LifeLine, type Tone } from './LifeLine';
import { invalidate } from '../lib/remote';
import { readWebmailUpdateOperation as readOperation, ROUNDCUBE_UPDATE_URL, webmailUpdateOutcome, type WebmailUpdateOperation } from '../lib/roundcubeUpdate';
import { isWebmailAddressURL } from '../lib/webmailAddress';
import { settlePhaseKey } from '../lib/componentOperationGuidance';

export interface RoundcubeUpdateOutcome {
    tone: Tone;
    text: string;
}

const POLL_MS = 1500;
function newRequestID(): string | null {
    try {
        const bytes = new Uint8Array(16);
        globalThis.crypto.getRandomValues(bytes);
        return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
    } catch {
        return null;
    }
}

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

export function useRoundcubeUpdate({ current, latest, lastUpdate, onChanged }: { current?: string; latest: string; lastUpdate?: WebmailUpdateOperation | null; onChanged: () => void }) {
    const { t } = useI18n();
    const [confirming, setConfirming] = useState(false);
    const [operation, setOperation] = useState<WebmailUpdateOperation | null>(null);
    const [following, setFollowing] = useState(false);
    const [notice, setNotice] = useState<RoundcubeUpdateOutcome | null>(null);
    const followed = useRef('');
    const alive = useRef(true);
    const changed = useRef(onChanged);
    changed.current = onChanged;
    useEffect(() => () => { alive.current = false; }, []);

    // follow reads the operation until it ends; it never sends a change.
    // follow, işlemi bitene dek okur; hiçbir değişiklik göndermez.
    const follow = async (id: string) => {
        if (followed.current === id) return;
        followed.current = id;
        setFollowing(true);
        let misses = 0;
        while (alive.current) {
            const next = await readOperation(`id=${encodeURIComponent(id)}`);
            if (!alive.current) return;
            if (next && next !== 'error') {
                misses = 0;
                setOperation(next);
                if (next.status === 'succeeded' || next.status === 'failed') break;
            } else if (++misses >= 40) {
                // The panel did not answer for a minute: the update goes on
                // on the server; a reload reads it again.
                setNotice({ tone: 'info', text: t('life.webmail.lostSight') });
                break;
            }
            await wait(POLL_MS);
        }
        if (!alive.current) return;
        followed.current = '';
        setFollowing(false);
        // The update has ended: the component records, the webmail card and the
        // dashboard read again, wherever they are shown. Reads only.
        // Güncelleme bitti: bileşen kayıtları, web posta kartı ve pano nerede
        // gösteriliyorsa yeniden okunur. Yalnız okur.
        invalidate('components', 'mail');
        changed.current();
    };

    // Re-attach to an update that is still running (a reload, another tab).
    useEffect(() => {
        if (lastUpdate && (lastUpdate.status === 'queued' || lastUpdate.status === 'running')) void follow(lastUpdate.id);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [lastUpdate?.id, lastUpdate?.status]);

    const starting = useRef(false);
    const update = async () => {
        if (starting.current || following) return;
        starting.current = true;
        setNotice(null);
        const requestID = newRequestID();
        try {
            if (!requestID) {
                setNotice({ tone: 'bad', text: t('life.webmail.failed', { reason: t('life.webmail.noRequestID') }) });
                return;
            }
            let res: Response | null = null;
            try {
                res = await fetch(ROUNDCUBE_UPDATE_URL, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ version: latest, request_id: requestID }),
                });
            } catch {
                res = null;
            }
            if (res === null) {
                // The answer was lost: the request may have arrived. Look it up
                // by its id; never send it again.
                const found = await readOperation(`request_id=${requestID}`);
                if (found && found !== 'error') {
                    setOperation(found);
                    void follow(found.id);
                } else {
                    setNotice({ tone: 'info', text: t('life.webmail.answerLost') });
                }
                return;
            }
            const raw = await res.text();
            let body: { operation?: WebmailUpdateOperation; error?: string | { code?: string; message?: string }; code?: string; reason?: string } = {};
            try {
                body = JSON.parse(raw);
            } catch {
                body = { error: raw.slice(0, 200) };
            }
            if (res.status === 202 && body.operation) {
                setOperation(body.operation);
                void follow(body.operation.id);
                return;
            }
            const code = typeof body.error === 'object' ? body.error?.code : body.code;
            if (res.status === 409 && (code === 'service_operation_busy' || code === 'server_setup_busy')) {
                // alpha.145 lab, D1: an earlier change being recorded, or one
                // that could not be, says so and who acts.
                const settle = code === 'service_operation_busy' && (body.reason === 'settling' || body.reason === 'startup_deciding' || body.reason === 'unsettled') ? body.reason : '';
                const text = settle === 'unsettled'
                    ? t('err.service_operation_busy.unsettled')
                    : settle === 'startup_deciding' ? t('err.service_operation_busy.startup_deciding')
                    : settle === 'settling' ? t('err.service_operation_busy.settling') : t('life.webmail.busy');
                setNotice({ tone: settle === 'unsettled' ? 'warn' : 'info', text });
                return;
            }
            const reason = typeof body.error === 'object' ? body.error?.message ?? '' : body.error ?? '';
            setNotice({ tone: 'bad', text: t('life.webmail.failed', { reason }) });
        } finally {
            starting.current = false;
            setConfirming(false);
        }
    };

    // What the row and the card say: the operation followed here, otherwise
    // the last update the server read back, when it still matters.
    const shown = operation ?? lastUpdate ?? null;
    let result: RoundcubeUpdateOutcome | null = notice;
    let phase = '';
    const running = following || (shown !== null && (shown.status === 'queued' || shown.status === 'running'));
    if (shown && running) {
        // alpha.145 lab, D1: a row being recorded after the panel lost contact
        // with its agent says so, never a bare "updating" without an end.
        const settle = settlePhaseKey(shown.phase);
        phase = settle ? t(settle) : shown.phase === 'scanning' ? t('life.webmail.phaseScanning') : '';
    } else if (shown && !notice) {
        const said = webmailUpdateOutcome(shown);
        const ownTerminal = operation !== null;
        // A failure stays said until the server runs the release it aimed
        // at; a success is said where it was followed.
        const stillMatters = said.outcome !== 'updated' ? current !== shown.package_name : ownTerminal;
        if (stillMatters) result = outcomeText(t, said, current);
    }
    return { confirming, setConfirming, updating: running, phase, result, update };
}

type Translate = ReturnType<typeof useI18n>['t'];

function outcomeText(t: Translate, said: ReturnType<typeof webmailUpdateOutcome>, current?: string): RoundcubeUpdateOutcome {
    const vars = { from: said.from || current || '', to: said.to, backup: said.backup, reason: said.reason };
    switch (said.outcome) {
        case 'updated':
            return { tone: 'ok', text: said.backup ? t('life.webmail.done', vars) : t('life.webmail.doneNoBackup', vars) };
        case 'rolled_back':
            return said.previousAnswers === false
                ? { tone: 'bad', text: t('life.webmail.rolledBackDown', vars) }
                : { tone: 'warn', text: t('life.webmail.rolledBack', vars) };
        case 'rollback_failed':
            return { tone: 'bad', text: t('life.webmail.rollbackFailed', vars) };
        case 'interrupted':
            return { tone: 'warn', text: t('life.webmail.interrupted', vars) };
        case 'unknown':
            return { tone: 'info', text: t('life.webmail.outcomeUnknown', vars) };
        default:
            return said.code === 'CONFIG_OWNER_EDITED'
                ? { tone: 'warn', text: t('life.webmail.ownerEdited', vars) }
                : { tone: 'warn', text: t('life.webmail.notChanged', vars) };
    }
}

export function RoundcubeUpdateProgress({ updating, phase = '', result }: { updating: boolean; phase?: string; result: RoundcubeUpdateOutcome | null }) {
    const { t } = useI18n();
    return (
        <>
            {updating && (
                <LifeLine tone="info" attr="webmail-updating">
                    {t('life.webmail.updating')}
                    {phase ? ` ${phase}` : ''}
                </LifeLine>
            )}
            {!updating && result && <LifeLine tone={result.tone} attr="webmail-result"><KeepWords text={result.text} /></LifeLine>}
        </>
    );
}

export function RoundcubeUpdateDialog({ latest, updating, onCancel, onConfirm }: { latest: string; updating: boolean; onCancel: () => void; onConfirm: () => void }) {
    const { t } = useI18n();
    return (
        <Dialog
            id="webmail-update"
            title={t('life.webmail.dialogTitle', { latest })}
            busy={updating}
            width="lg"
            onDismiss={onCancel}
            actions={
                <>
                    <Button onClick={onCancel} disabled={updating}>{t('common.cancel')}</Button>
                    <Button variant="primary" onClick={onConfirm} loading={updating} disabled={updating} data-webmail-update-confirm="">
                        {t('life.webmail.confirm')}
                    </Button>
                </>
            }
        >
            <p className="text-sm leading-6 text-fg">{t('life.webmail.dialogBody', { latest })}</p>
            <p className="mt-2 text-sm leading-6 text-fg-muted">{t('life.webmail.dialogLeave')}</p>
        </Dialog>
    );
}

// OpenWebmailLink (alpha.109, owner: "I don't know how to open webmail"). Since
// alpha.110 webmail answers on its own address (https://<host>/), served by the
// server's own web server and not by the panel. The link is drawn only for the
// server's webmail_url when it is exactly such an address; it never points at
// the panel's own origin.
// Web postası kendi adresinde yanıt verir; bağlantı yalnız sunucunun bildirdiği
// tam adres için çizilir, panelin kendi origin'ine asla işaret etmez.
export function OpenWebmailLink({ url, className = '' }: { url: string | null | undefined; className?: string }) {
    const { t } = useI18n();
    if (!isWebmailAddressURL(url)) return null;
    return (
        <div className={`flex flex-wrap items-center gap-x-3 gap-y-1.5 ${className}`} data-open-webmail="">
            <a
                href={url}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex min-h-[2.75rem] items-center rounded-lg border border-border-strong px-3 py-1.5 text-sm font-medium text-fg hover:bg-surface-2 sm:min-h-0"
                data-open-webmail-link=""
            >
                {t('life.webmail.open')}
            </a>
            <span className="min-w-0 break-all text-xs text-fg-muted">{t('life.webmail.openHint', { url })}</span>
        </div>
    );
}
