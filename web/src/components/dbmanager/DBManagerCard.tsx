import { lazy, Suspense, useEffect, useRef, useState } from 'react';
import { ExternalLink } from 'lucide-react';
import { invalidate, lastKnown, useInvalidation, useRemote, type RemoteHandle } from '../../lib/remote';
import { startFollowing } from '../../lib/visibleReads';
import {
    DBM_WAIT_FOR_MS, DBM_WAIT_READ_MS, dbmToolStateURL, dbmUserPasswordURL, dbmWaits, decodeDbmToolState,
    type DbmState, type DbmToolState,
} from '../../lib/dbManagerState';
import { dbmShownLook, openDbManager, submitDbmFallback, watchDbmWindow, type DbmDocument, type DbmHeldPass, type DbmWindow } from '../../lib/dbManagerOpen';
import type { DbManagerKey } from '../../i18n/dbManager';
import { dbManagerPasswordTranslation } from '../../i18n/dbManagerPassword';
import { DatabaseUserPassword } from '../DatabaseUserPassword';
import { Button, Checking, CouldNotCheck } from '../ui';
import { DbmStateLine, DbmToolStatus, useDbmWords } from './DBManagerStatus';

// "Enter current password" (design G.3, 13 December 2026): its window is its own part, loaded when it is opened.
const DBManagerCurrentPassword = lazy(() => import('./DBManagerCurrentPassword').then((module) => ({ default: module.DBManagerCurrentPassword })));

// The database tool on a domain's Databases section (slice S3): the tool's own line once, above the databases (the
// 4-hour sentence when it applies, the tool's state with its fix, the administrator's one-action offer), and an Open
// on each database's row as the database's main user, with the tool's hint under it. Everything is drawn from ONE read per domain
// (GET …/databases/tool-state), read again after an Open's refusal, after a password was set, after the tool was
// turned on or off, while a "wait" state is shown (bounded and visible), and while the tab is visible (every 30 s and
// when it comes back: startFollowing). The Open and its hint are drawn only while the tool is on. A team member reads
// nothing and sees nothing of the tool.
//
// Bir alan adının Veritabanları bölümünde veritabanı aracı: aracın satırı bir kez, her veritabanında Aç. Hepsi alan
// adı başına tek okumadan çizilir; işlemlerden sonra ve bekleme durumunda sınırlı biçimde yeniden okunur. Ekip
// üyesi araçtan hiçbir şey görmez.

export interface DbmCardRead {
    handle: RemoteHandle<DbmToolState>;
    value: DbmToolState | null;
    observedAt: number;
    waitOver: boolean;
    checkAgain: () => void;
    reread: () => void;
}

// Reads every `every` ms while `active`, for at most `forMs`; then `over` until `restart`. Reads only.
function useBoundedRereads(active: boolean, read: () => void, every: number, forMs: number): { over: boolean; restart: () => void } {
    const [over, setOver] = useState(false);
    const [round, setRound] = useState(0);
    const latest = useRef(read);
    latest.current = read;
    useEffect(() => {
        if (!active) {
            setOver(false);
            return;
        }
        if (over) return;
        const interval = setInterval(() => latest.current(), every);
        const stop = setTimeout(() => {
            clearInterval(interval);
            setOver(true);
        }, forMs);
        return () => {
            clearInterval(interval);
            clearTimeout(stop);
        };
    }, [active, over, round, every, forMs]);
    return { over, restart: () => { setOver(false); setRound((n) => n + 1); } };
}

export function useDbmToolState(domainId: number, enabled: boolean): DbmCardRead {
    const handle = useRemote(enabled ? dbmToolStateURL(domainId) : null, decodeDbmToolState);
    const reread = () => {
        if (enabled) void handle.retry();
    };
    // A password set, a database made or deleted, the tool turned on or off: read again (reads only).
    useInvalidation(['databases', 'components'], reread);
    const known = lastKnown(handle.remote);
    const value = known?.value ?? null;
    const waiting = !!value && (dbmWaits(value.tool.state) || value.databases.some((row) => dbmWaits(row.state)));
    const wait = useBoundedRereads(waiting, reread, DBM_WAIT_READ_MS, DBM_WAIT_FOR_MS);
    // The tool turned on or off by someone else: the card follows by itself (fix round 4 of S3; a read that fails keeps
    // the last known state). The bounded wait's own reads stand in for it while they run.
    const latest = useRef({ handle, busy: false });
    latest.current = { handle, busy: handle.reading || (waiting && !wait.over) };
    useEffect(() => (enabled ? startFollowing(() => (latest.current.busy ? undefined : latest.current.handle.retry())) : undefined), [enabled]);
    return {
        handle, value, observedAt: known?.observedAt ?? 0, waitOver: wait.over, reread,
        checkAgain: () => {
            wait.restart();
            reread();
        },
    };
}

export const dbmToolLineID = (domainId: number) => `dbm-tool-${domainId}`;

// The tool's line, once, above the databases: drawn when it has something to say (the 4-hour sentence, the tool's
// state, the administrator's offer or note) and kept while the offer it started is still running.
export function DBManagerToolBlock({ domainId, read, isAdmin }: { domainId: number; read: DbmCardRead; isAdmin: boolean }) {
    const { say } = useDbmWords();
    const drawn = useRef(false);
    const remote = read.handle.remote;
    if (remote.state === 'loading') return <Checking label={say('dbm.reading')} />;
    if (!read.value) {
        return <CouldNotCheck text={say('dbm.unread')} onRetry={read.reread} busy={read.handle.reading} />;
    }
    const tool = read.value.tool;
    // A build without the tool: nothing of it is drawn (the PHP tools' card stays as it is).
    if (!tool.offered) return null;
    if (tool.idleHint || tool.state || tool.turning !== '' || (isAdmin && (tool.canTurnOn || tool.firewallNote))) drawn.current = true;
    if (!drawn.current) return null;
    return (
        <section className="space-y-2 rounded-xl border border-border bg-surface p-4" data-dbm-tool="" aria-labelledby={`${dbmToolLineID(domainId)}-title`}>
            <h4 id={`${dbmToolLineID(domainId)}-title`} className="text-md font-semibold text-fg">{say('dbm.title')}</h4>
            {tool.idleHint && <p className="text-sm text-fg-muted" data-dbm-idle="">{say('dbm.idle')}</p>}
            <DbmToolStatus id={dbmToolLineID(domainId)} isAdmin={isAdmin} reread={read.reread} waitOver={read.waitOver} onCheckAgain={read.checkAgain}
                view={{ canTurnOn: tool.canTurnOn, listening: tool.listening, turning: tool.turning, state: tool.state, firewallNote: tool.firewallNote, firewallAction: tool.firewallAction, observedAt: read.observedAt }} />
        </section>
    );
}

type RowNote =
    | { kind: 'state'; state: DbmState }
    | { kind: 'sentence'; key: DbManagerKey }
    | { kind: 'fallback'; why: 'blocked' | 'policy'; held: DbmHeldPass };

const SENTENCE_FOR_CODE: Record<string, DbManagerKey> = {
    DBTOOLS_TOO_MANY_PASSES: 'dbm.tooMany',
    DBTOOLS_HOST_INVALID: 'dbm.hostInvalid',
};

// One database's Open, drawn only when the read names the database (a database this reader may not open, or one
// with no user, is not listed).
export function DBManagerOpen({ domainId, databaseId, name, read, isAdmin, readOnly }: {
    domainId: number;
    databaseId: number;
    name: string;
    read: DbmCardRead;
    isAdmin: boolean;
    readOnly: boolean;
}) {
    const { locale, say } = useDbmWords();
    const [busy, setBusy] = useState<'' | 'opening' | 'signing_in'>('');
    const [note, setNote] = useState<RowNote | null>(null);
    const [password, setPassword] = useState(false);
    const [current, setCurrent] = useState(false);
    const mounted = useRef(true);
    useEffect(() => () => { mounted.current = false; }, []);
    const held = note?.kind === 'fallback' ? note.held : null;
    // After the pass's life the fallback button gives way to the ordinary Open again.
    useEffect(() => {
        if (!held) return;
        const timer = setTimeout(() => setNote((current) => (current?.kind === 'fallback' && current.held === held ? null : current)), Math.max(0, held.giveWayAt - Date.now()));
        return () => clearTimeout(timer);
    }, [held]);

    const value = read.value;
    if (!value || !value.tool.offered) return null;
    const row = value.databases.find((item) => item.databaseId === databaseId);
    if (!row) return null;
    const tool = value.tool;
    // While the tool is not on (its state says why, once, in the tool's line above), a row has no Open and no hint
    // (fix round 4 of S3); an Open already under way keeps its sentence until it ends.
    if (tool.state && !busy) return null;
    const ownState = row.state && row.state.code !== tool.state?.code ? row.state : null;
    const lineID = `dbm-row-${databaseId}`;

    const press = async () => {
        if (busy) return;
        setNote(null);
        setPassword(false);
        setBusy('opening');
        const outcome = await openDbManager({ domainId, databaseId, user: row.user }, {
            open: (url, target) => window.open(url, target) as unknown as DbmWindow | null,
            send: (url, init) => fetch(url, init),
            hostname: window.location.hostname,
            language: locale === 'tr' ? 'tr' : 'en',
            look: dbmShownLook(document.documentElement),
            sentences: { opening: say('dbm.opening'), signingIn: say('dbm.signingIn', { user: row.user }) },
            onSentence: (step) => { if (mounted.current) setBusy(step); },
        });
        if (!mounted.current) return;
        switch (outcome.kind) {
            case 'opened':
                // The same sentence stays on the card until the window is gone; then the state is read again, so a
                // refusal the door met at enter reaches this row.
                setBusy('signing_in');
                await watchDbmWindow(outcome.window);
                if (!mounted.current) return;
                setBusy('');
                read.reread();
                return;
            case 'fallback':
                setBusy('');
                setNote({ kind: 'fallback', why: outcome.why, held: outcome.held });
                return;
            case 'refused':
                setBusy('');
                setNote(outcome.state ? { kind: 'state', state: outcome.state } : { kind: 'sentence', key: SENTENCE_FOR_CODE[outcome.code] ?? 'dbm.refused' });
                read.reread();
                return;
            case 'page_failed':
                setBusy('');
                setNote({ kind: 'sentence', key: 'dbm.pageFailed' });
                return;
            case 'bad_answer':
                setBusy('');
                setNote({ kind: 'sentence', key: 'dbm.badAnswer' });
                return;
            case 'unanswered':
                setBusy('');
                setNote({ kind: 'sentence', key: 'dbm.noAnswer' });
                return;
            default:
                setBusy('');
        }
    };

    const fallback = async () => {
        if (note?.kind !== 'fallback') return;
        const pass = note.held;
        // The pass is spent by this click: it leaves the card's memory at once.
        setNote(null);
        const sent = await submitDbmFallback(document as unknown as DbmDocument, pass);
        if (!mounted.current) return;
        if (sent === 'refused') setNote({ kind: 'sentence', key: 'dbm.reload' });
        else read.reread();
    };

    const shownState = note?.kind === 'state' ? note.state : ownState;
    // Design G.3: a user whose password the panel does not keep is offered "Enter current password" first, and
    // under it, smaller, the existing "set a new password" with its warning.
    const offerCurrent = !readOnly && !busy && shownState?.next === 'enter_current_password';
    const pw = (key: Parameters<typeof dbManagerPasswordTranslation>[1]) => dbManagerPasswordTranslation(locale, key);
    const describedBy = busy || note ? lineID : row.state ? (ownState ? lineID : dbmToolLineID(domainId)) : undefined;
    const hintID = `${lineID}-hint`;
    return (
        <div className="mt-3 space-y-2" data-dbm-row={databaseId}>
            <div className="flex flex-wrap items-center gap-2">
                <Button variant="primary" icon={ExternalLink} disabled={!row.open || busy !== ''} onClick={() => void press()}
                    aria-label={say('dbm.openLabel', { name })} aria-describedby={describedBy ? `${describedBy} ${hintID}` : hintID} data-dbm-open={row.open ? 'open' : 'closed'}>
                    {say('dbm.open')}
                </Button>
            </div>
            {/* The tool's hint (design G.1), under the database's Open. */}
            <p id={hintID} className="text-xs text-fg-muted" data-dbm-hint="">{say('dbm.hint')}</p>
            <div id={lineID} aria-live="polite" className="empty:hidden">
                {busy ? (
                    <Checking label={say(busy === 'signing_in' ? 'dbm.signingIn' : 'dbm.opening', { user: row.user })} />
                ) : note?.kind === 'fallback' ? (
                    <div className="space-y-2 rounded-lg border border-warning-mark/50 bg-warning-mark/10 px-3 py-2 text-sm text-fg" data-dbm-fallback={note.why}>
                        <p>{say(note.why === 'blocked' ? 'dbm.blocked' : 'dbm.policy')}</p>
                        <Button variant="primary" icon={ExternalLink} onClick={() => void fallback()} data-dbm-fallback-button="">{say('dbm.blockedButton')}</Button>
                    </div>
                ) : note?.kind === 'sentence' ? (
                    <p className="rounded-lg border border-border bg-surface-2/50 px-3 py-2 text-sm text-fg" data-dbm-sentence={note.key}>{say(note.key)}</p>
                ) : shownState ? (
                    <DbmStateLine state={shownState} isAdmin={isAdmin} engine={row.engine}
                        waitOver={read.waitOver} onCheckAgain={read.checkAgain}
                        onSetPassword={readOnly ? undefined : () => setPassword(true)} />
                ) : null}
                {offerCurrent && (
                    <div className="mt-2 space-y-2" data-dbm-offer="enter_current_password">
                        <Button variant="primary" onClick={() => { setPassword(false); setCurrent(true); }} data-dbm-fix="enter_current_password">
                            {pw('dbmpw.offer')}
                        </Button>
                        <div className="flex flex-wrap items-center gap-2 text-xs text-fg-muted">
                            <p data-dbm-second="">{pw('dbmpw.second')}</p>
                            <Button onClick={() => { setCurrent(false); setPassword(true); }} data-dbm-fix="set_new_password">{say('dbm.fix.setNewPassword')}</Button>
                        </div>
                    </div>
                )}
            </div>
            {current && !readOnly && (
                <Suspense fallback={null}>
                    <DBManagerCurrentPassword domainId={domainId} databaseId={databaseId} userId={row.databaseUserId} user={row.user}
                        isAdmin={isAdmin} engine={row.engine}
                        onClose={() => setCurrent(false)}
                        onKept={() => {
                            setNote(null);
                            invalidate('databases');
                        }} />
                </Suspense>
            )}
            {password && !readOnly && (
                <DatabaseUserPassword url={dbmUserPasswordURL(domainId, databaseId, row.databaseUserId)} user={row.user}
                    onClose={() => setPassword(false)}
                    onSettled={() => {
                        setNote(null);
                        invalidate('databases');
                    }} />
            )}
        </div>
    );
}
