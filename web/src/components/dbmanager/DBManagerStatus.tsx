import { useEffect, useRef, useState } from 'react';
import { Power } from 'lucide-react';
import { Link } from '../../router';
import { useI18n } from '../../i18n';
import { dbManagerTranslation, type DbManagerKey } from '../../i18n/dbManager';
import { componentName } from '../../lib/componentName';
import {
    DBM_ENGINE_NAMES, DBM_LISTEN_FOR_MS, DBM_LISTEN_READ_MS, dbmFixFor, dbmWaits, dbmWordsIn,
    type DbmFirewallAction, type DbmState, type DbmWords,
} from '../../lib/dbManagerState';
import { invalidate } from '../../lib/remote';
import { useComponentOperation } from '../ComponentOperation';
import { Button, Checking } from '../ui';

// The administrator's firewall note and the action beside it (fix round 2): "Let port 1925 in" runs CelikPanel's
// firewall sync once (the panel never lets 1925 in by itself), busy until the answer, then the state is read again;
// "firewall_page" links to the Firewall page. No reload, no browser dialog.
// Yöneticinin güvenlik duvarı notu ve yanındaki eylem: "1925 portuna izin ver" bir kez eşitler, sonra durum yeniden
// okunur; "firewall_page" Güvenlik duvarı sayfasına götürür.
const DBM_PORT_ACTION_URL = '/api/v1/metrics/dbtools-port';
const DBM_FIREWALL_PATH = '/security#firewall';

export function DbmFirewallNote({ note, action, isAdmin, reread, className }: {
    note: DbmWords;
    action: DbmFirewallAction;
    isAdmin: boolean;
    /** Reads the state again after the action (besides Components). */
    reread?: () => void;
    className: string;
}) {
    const { say, words } = useDbmWords();
    const [busy, setBusy] = useState(false);
    const [said, setSaid] = useState<DbManagerKey | null>(null);
    const letIn = async () => {
        if (busy) return;
        setBusy(true);
        setSaid(null);
        try {
            const response = await fetch(DBM_PORT_ACTION_URL, {
                method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action: 'dbmanager_firewall' }),
            });
            if (!response.ok) setSaid('dbm.fw.letInFailed');
        } catch {
            setSaid('dbm.fw.noAnswer');
        } finally {
            setBusy(false);
            invalidate('components');
            reread?.();
        }
    };
    return (
        <div className={className} data-dbm-firewall-note={action}>
            <p>{words(note)}</p>
            {isAdmin && action === 'let_port_in' && (
                <Button className="mt-2" loading={busy} disabled={busy} onClick={() => void letIn()} data-dbm-fw-action="let_port_in">{say('dbm.fw.letIn')}</Button>
            )}
            {isAdmin && action === 'firewall_page' && (
                <Link to={DBM_FIREWALL_PATH} className="mt-1 inline-block font-semibold text-primary underline underline-offset-2 hover:no-underline" data-dbm-fw-action="firewall_page">
                    {say('dbm.fw.firewallPage')}
                </Link>
            )}
            {said && <p className="mt-1 text-fg-muted" data-dbm-fw-said={said}>{say(said)}</p>}
        </div>
    );
}

// The database tool's state lines (slice S3): one sentence at a time, the panel's own words for this reader in the
// interface language, and beside them the fix as a button this page knows (turn the tool on, set a new password,
// open Components or the engine's page). An action this page does not know draws no button; the sentence stays.
// The administrator's one-action offer turns the tool on with the Components install of its entry (the existing
// operation and its progress window), then waits, visibly and bounded, until the panel says the door listens.
//
// Veritabanı aracının durum satırları: panelin bu okura cümlesi ve yanında bilinen düzeltme düğmesi; bilinmeyen
// eylem düğme çizmez. Yöneticinin tek eylemli önerisi aracı Bileşenler kurulumuyla açar, sonra kapı dinleyene dek
// görünür ve sınırlı bekler.

export function useDbmWords() {
    const { t, locale } = useI18n();
    const say = (key: DbManagerKey, values?: Record<string, string | number>) => dbManagerTranslation(locale, key, values);
    const words = (value: DbmWords) => dbmWordsIn(value, locale);
    return { t, locale, say, words };
}

const TONE: Record<DbmState['kind'], string> = {
    verified: 'border-danger/30 bg-danger/5',
    prerequisite: 'border-warning-mark/50 bg-warning-mark/10',
    unknown: 'border-border bg-surface-2/50',
};

export function DbmStateLine({ state, id, isAdmin, engine, waitOver = false, onCheckAgain, onTurnOn, turning = false, onSetPassword }: {
    state: DbmState;
    id?: string;
    isAdmin: boolean;
    /** The database's engine, for "open its page" (a row's state). */
    engine?: string;
    /** The bounded wait of a "wait" state is over: the person reads it once more. */
    waitOver?: boolean;
    onCheckAgain?: () => void;
    /** The administrator's offer: shown only for the "turn it on" fix. */
    onTurnOn?: () => void;
    turning?: boolean;
    /** The existing "set a new password" window. */
    onSetPassword?: () => void;
}) {
    const { say, words } = useDbmWords();
    const sentence = words(state.words);
    const fix = dbmFixFor(state, { isAdmin, engine });
    const waiting = fix.kind === 'wait' && !waitOver;
    return (
        <div id={id} className={`space-y-2 rounded-lg border px-3 py-2 text-sm text-fg ${TONE[state.kind]}`}
            data-dbm-state={state.code} data-dbm-kind={state.kind} data-dbm-who={state.who}>
            {waiting ? <Checking label={sentence} /> : <p>{sentence}</p>}
            {fix.kind === 'wait' && waitOver && <p className="text-fg-muted" data-dbm-wait-over="">{say('dbm.waitOver')}</p>}
            <div className="flex flex-wrap items-center gap-2 empty:hidden">
                {fix.kind === 'wait' && waitOver && onCheckAgain && (
                    <Button onClick={onCheckAgain} data-dbm-check-again="">{say('dbm.checkAgain')}</Button>
                )}
                {fix.kind === 'turn_on' && onTurnOn && (
                    <Button variant="primary" icon={Power} loading={turning} disabled={turning} onClick={onTurnOn} data-dbm-fix="turn_on">{say('dbm.offer.button')}</Button>
                )}
                {fix.kind === 'set_new_password' && onSetPassword && (
                    <Button onClick={onSetPassword} data-dbm-fix="set_new_password">{say('dbm.fix.setNewPassword')}</Button>
                )}
                {fix.kind === 'link' && (
                    <Link to={fix.to} className="font-semibold text-primary underline underline-offset-2 hover:no-underline" data-dbm-fix="link">
                        {fix.label === 'engine' && engine ? say('dbm.fix.engine', { engine: DBM_ENGINE_NAMES[engine] ?? engine }) : say('dbm.fix.components')}
                    </Link>
                )}
            </div>
        </div>
    );
}

/** What the tool-level line reads: the card read's `tool`, or the Components entry's block. */
export interface DbmToolView {
    canTurnOn: boolean;
    listening: boolean;
    turning: 'on' | 'off' | '';
    state: DbmState | null;
    firewallNote: DbmWords | null;
    firewallAction: DbmFirewallAction;
    /** When this answer was read (a read from before the install is not its result). */
    observedAt: number;
}

type Phase =
    | { kind: 'idle' }
    | { kind: 'installing'; started: boolean }
    | { kind: 'listening'; since: number }
    | { kind: 'ready' }
    | { kind: 'over' };

// The tool's own line for any reader; for the administrator, with the one-action offer and its wait.
// `offerOnly`: draw nothing but the offer and what follows it (the server's Databases page).
export function DbmToolStatus({ view, reread, isAdmin, id, waitOver = false, onCheckAgain, offerOnly = false, title }: {
    view: DbmToolView | null;
    /** A heading of its own, with a frame (the server's Databases page, where nothing else frames it). */
    title?: string;
    /** Reads the tool's state again. Only reads. */
    reread: () => void;
    isAdmin: boolean;
    id?: string;
    waitOver?: boolean;
    onCheckAgain?: () => void;
    offerOnly?: boolean;
}) {
    const { t, say, words } = useDbmWords();
    const operation = useComponentOperation();
    const [phase, setPhase] = useState<Phase>({ kind: 'idle' });
    const latest = useRef(reread);
    latest.current = reread;
    const mounted = useRef(true);
    useEffect(() => () => { mounted.current = false; }, []);

    const canOffer = isAdmin && view?.canTurnOn === true;
    const turnOn = async () => {
        if (phase.kind === 'installing' || operation.locked || !canOffer) return;
        setPhase({ kind: 'installing', started: false });
        // The Components install of the entry, its progress window and its own refusals: the existing operation.
        const started = await operation.startInstall({ serviceId: 'dbmanager', name: componentName('dbmanager', t) });
        if (!mounted.current) return;
        if (!started) {
            setPhase({ kind: 'idle' });
            latest.current();
            return;
        }
        setPhase({ kind: 'installing', started: true });
    };

    // The operation ended: a failure is said by the progress window and the state read again says its fix; a
    // success waits for the door.
    useEffect(() => {
        if (phase.kind !== 'installing' || !phase.started || operation.locked) return;
        if (operation.failure) {
            setPhase({ kind: 'idle' });
        } else {
            setPhase({ kind: 'listening', since: Date.now() });
        }
        latest.current();
    }, [phase, operation.locked, operation.failure]);

    // The bounded wait for the door: a read every two seconds for at most a minute.
    useEffect(() => {
        if (phase.kind !== 'listening') return;
        const every = setInterval(() => latest.current(), DBM_LISTEN_READ_MS);
        const end = setTimeout(() => setPhase({ kind: 'over' }), Math.max(0, phase.since + DBM_LISTEN_FOR_MS - Date.now()));
        return () => {
            clearInterval(every);
            clearTimeout(end);
        };
    }, [phase]);

    // A read made after the install: the door listens (ready), or it could not bind and the state names why.
    useEffect(() => {
        if (phase.kind !== 'listening' || !view || view.observedAt < phase.since) return;
        if (view.listening && view.turning === '' && !view.state) setPhase({ kind: 'ready' });
        else if (view.turning === '' && view.state && !dbmWaits(view.state)) setPhase({ kind: 'idle' });
    }, [phase, view]);

    if (!view) return null;
    if (offerOnly && phase.kind === 'idle' && !canOffer) return null;
    const note = isAdmin && view.firewallNote && (!offerOnly || phase.kind === 'ready')
        ? <DbmFirewallNote note={view.firewallNote} action={view.firewallAction} isAdmin={isAdmin} reread={() => latest.current()}
            className="rounded-lg border border-info/30 bg-info/10 px-3 py-2 text-sm text-fg" />
        : null;
    const fresh = phase.kind === 'listening' && view.observedAt >= phase.since;

    let line: JSX.Element | null = null;
    if (phase.kind === 'installing') {
        line = (
            <div className="flex flex-wrap items-center gap-2">
                <Button variant="primary" icon={Power} loading disabled data-dbm-fix="turn_on">{say('dbm.offer.button')}</Button>
            </div>
        );
    } else if (phase.kind === 'listening') {
        line = <Checking label={fresh && view.state && dbmWaits(view.state) ? words(view.state.words) : say('dbm.offer.waiting')} />;
    } else if (phase.kind === 'ready' && !view.state) {
        line = <p className="rounded-lg border border-success/30 bg-success/10 px-3 py-2 text-sm text-fg" data-dbm-ready="">{say(offerOnly ? 'dbm.offer.readyElsewhere' : 'dbm.offer.ready')}</p>;
    } else if (phase.kind === 'over') {
        line = (
            <div className="space-y-2">
                {view.state && <DbmStateLine state={view.state} isAdmin={isAdmin} waitOver />}
                <p className="text-sm text-fg-muted" data-dbm-wait-over="">{say('dbm.waitOver')}</p>
                <Button onClick={() => { setPhase({ kind: 'listening', since: Date.now() }); latest.current(); }} data-dbm-check-again="">{say('dbm.checkAgain')}</Button>
            </div>
        );
    } else if (view.state) {
        line = (
            <DbmStateLine state={view.state} isAdmin={isAdmin} waitOver={waitOver} onCheckAgain={onCheckAgain}
                onTurnOn={canOffer ? () => void turnOn() : undefined} turning={operation.locked} />
        );
    } else if (canOffer) {
        line = (
            <div className="flex flex-wrap items-center gap-2">
                <Button variant="primary" icon={Power} disabled={operation.locked} onClick={() => void turnOn()} data-dbm-fix="turn_on">{say('dbm.offer.button')}</Button>
            </div>
        );
    }
    if (!line && !note) return null;
    return (
        <div id={id} className={title ? 'space-y-2 rounded-xl border border-border bg-surface p-4' : 'space-y-2'} data-dbm-tool-status={phase.kind} aria-live="polite">
            {title && <h2 className="text-md font-semibold text-fg">{title}</h2>}
            {line}
            {note}
        </div>
    );
}
