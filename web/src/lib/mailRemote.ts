import type { MailRemoteWordKey } from '../i18n/mailRemote';
import type { NightClass } from './mailNights';
import { guidanceCodeKeys, isRemoteGuidanceCode } from './remoteBackup';

// The remote copies of the mail (23 Dec 2026; cmd/panel/mail_remote_handlers.go):
// the addresses, the decoder, how the whole stands in one word and the two
// sentences of a reason. Reading starts nothing. No answer read here carries a
// credential or a passphrase.
// Postaların uzak kopyaları: adresler, çözücü, durum ve neden sözleri.

export const MAIL_REMOTE_URL = '/api/v1/mail/remote';
/** Of one domain, or of the whole server (null, administrator). */
export const mailRemoteURL = (domainId: number | null) => (domainId === null ? MAIL_REMOTE_URL : `/api/v1/domains/${domainId}/mail/remote`);
export const passphraseURL = (destination: number) => `/api/v1/remote-backup/destinations/${destination}/passphrase`;

export type EngineState = 'ready' | 'installing' | 'unsupported' | 'missing' | 'failed' | 'none';
export type RemoteBoxState = 'current' | 'waiting' | 'working' | 'problem' | 'deleted' | 'retired' | 'off' | 'removing';
export type RemoteBoxWho = 'nobody' | 'place_owner' | 'mail_manager' | 'administrator';

export interface RemotePlan {
    destinationId: number;
    destination: string;
    keepDaily: number;
    keepWeekly: number;
    enabled: boolean;
    held: boolean;
    /** A place of the domain's earlier owner; the server does not say its name. */
    earlier: boolean;
}

export interface RemotePlace {
    id: number;
    name: string;
    manageable: boolean;
}

export interface RemoteBox {
    store: number;
    address: string;
    domain: string;
    destinationId: number;
    destination: string;
    copies: number;
    newestAt: string;
    oldestAt: string;
    state: RemoteBoxState;
    work: string;
    done: number;
    total: number;
    lateSince: string;
    code: string;
    class: NightClass;
    who: RemoteBoxWho;
    detail: string;
    nextTryAt: string;
    mayRenew: boolean;
    /** A store that is still sent to may be deleted and begun again: its settings file is empty. */
    mayRemove: boolean;
    /** Working: the place does not answer since then. */
    silentSince: string;
    /** The newest copy is there; only older ones are not cleared. */
    kept: boolean;
    /** Copies there that this server did not send. */
    foreign: number;
    /** Deleting takes the entry away and nothing at the place. */
    onlyEntry: boolean;
}

export interface RemoteAsk {
    destinationId: number;
    destination: string;
    keepDaily: number;
    keepWeekly: number;
    mailboxes: number;
    /** -1: not known. */
    bytes: number;
}

export interface MailRemote {
    engine: { state: EngineState; program: string; version: string; code: string; detail: string; mayInstall: boolean };
    plan: RemotePlan | null;
    /** On a domain's page: the administrator's plan for every domain, when it is on. */
    every: RemotePlan | null;
    places: RemotePlace[];
    mayManage: boolean;
    /** Mailboxes there are to send. */
    accounts: number;
    /** Mailboxes that are sent somewhere, and how many are up to date there or late. */
    covered: number;
    current: number;
    late: number;
    boxes: RemoteBox[];
    more: boolean;
    left: RemoteBox[];
    moreLeft: boolean;
    working: { address: string; work: string; done: number; total: number; silentSince: string } | null;
    asks: RemoteAsk | null;
}

type Raw = Record<string, unknown>;
const ENGINE_STATES = new Set(['ready', 'installing', 'unsupported', 'missing', 'failed', 'none']);
const BOX_STATES = new Set(['current', 'waiting', 'working', 'problem', 'deleted', 'retired', 'off', 'removing']);
const WHO = new Set(['nobody', 'place_owner', 'mail_manager', 'administrator']);
const text = (value: unknown) => (typeof value === 'string' ? value : '');
const count = (value: unknown, fallback = 0) => (typeof value === 'number' && Number.isFinite(value) ? value : fallback);
const need = (value: unknown): number => {
    if (typeof value !== 'number' || !Number.isFinite(value)) throw new Error('shape');
    return value;
};
const object = (raw: unknown): Raw => {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('shape');
    return raw as Raw;
};
const list = (raw: unknown): Raw[] => {
    if (!Array.isArray(raw)) throw new Error('shape');
    return raw.map(object);
};
const named = <T extends string>(value: unknown, known: Set<string>): T => {
    if (!known.has(text(value))) throw new Error('shape');
    return value as T;
};
const planOf = (raw: unknown): RemotePlan | null => {
    if (!raw) return null;
    const plan = object(raw);
    return { destinationId: need(plan.destination_id), destination: text(plan.destination), keepDaily: need(plan.keep_daily), keepWeekly: need(plan.keep_weekly),
        enabled: plan.enabled === true, held: plan.held === true, earlier: plan.earlier === true };
};
const boxOf = (box: Raw): RemoteBox => ({
    store: need(box.store), address: text(box.address), domain: text(box.domain), destinationId: need(box.destination_id), destination: text(box.destination),
    copies: need(box.copies), newestAt: text(box.newest_at), oldestAt: text(box.oldest_at), state: named<RemoteBoxState>(box.state, BOX_STATES),
    work: text(box.work), done: count(box.done), total: count(box.total), lateSince: text(box.late_since), code: text(box.code),
    // A class or an actor this page does not know is no proof of a failure, and is the administrator's to look at.
    class: box.class === 'failed' || box.class === 'prerequisite' ? box.class : 'unknown', who: WHO.has(text(box.who)) ? box.who as RemoteBoxWho : 'administrator',
    detail: text(box.detail), nextTryAt: text(box.next_try_at), mayRenew: box.may_renew === true, mayRemove: box.may_remove === true, silentSince: text(box.silent_since),
    kept: box.kept === true, foreign: count(box.foreign), onlyEntry: box.only_entry === true,
});

export function decodeMailRemote(raw: unknown): MailRemote {
    const body = object(raw);
    const engine = object(body.engine);
    const working = body.working ? object(body.working) : null;
    const asks = body.asks ? object(body.asks) : null;
    return {
        engine: { state: named<EngineState>(engine.state, ENGINE_STATES), program: text(engine.program), version: text(engine.version), code: text(engine.code),
            detail: text(engine.detail), mayInstall: engine.may_install === true },
        plan: planOf(body.plan), every: planOf(body.every),
        places: list(body.destinations).map((place) => ({ id: need(place.id), name: text(place.name), manageable: place.manageable === true })),
        mayManage: body.may_manage === true, accounts: count(body.accounts), covered: need(body.covered), current: need(body.current), late: need(body.late),
        boxes: list(body.mailboxes).map(boxOf), more: body.more === true, left: list(body.left).map(boxOf), moreLeft: body.more_left === true,
        working: working && { address: text(working.address), work: text(working.work), done: count(working.done), total: count(working.total), silentSince: text(working.silent_since) },
        asks: asks && { destinationId: need(asks.destination_id), destination: text(asks.destination), keepDaily: need(asks.keep_daily), keepWeekly: need(asks.keep_weekly),
            mailboxes: need(asks.mailboxes), bytes: count(asks.bytes, -1) },
    };
}

/** How the whole stands: off (nothing is sent), none (turned on, no mailbox yet), or the worst of the mailboxes. */
export function remoteStands(view: MailRemote): 'off' | 'none' | 'late' | 'problem' | 'waiting' | 'kept' | 'current' {
    if (!view.plan?.enabled && !view.every?.enabled) return 'off';
    if (view.covered === 0) return view.plan?.enabled && view.plan.earlier && !view.every?.enabled ? 'problem' : 'none';
    if (view.late > 0) return 'late';
    if (view.boxes.some((box) => box.state === 'problem' && !box.kept) || (view.engine.state !== 'ready' && view.engine.state !== 'installing')) return 'problem';
    if (view.current < view.covered) return 'waiting';
    return view.boxes.some((box) => box.kept) ? 'kept' : 'current';
}

/** The names of the places the mail goes to; earlier: the words for a place whose name is not said. */
export function remotePlaces(view: MailRemote, earlier: string): string {
    return [...new Set([view.plan, view.every].filter((plan) => plan?.enabled).map((plan) => (plan!.earlier ? earlier : plan!.destination)))].join(', ');
}

/** How often the page reads again: often while something is under way. */
export function remoteReadEvery(view: MailRemote | null): number {
    if (!view) return 60_000;
    if (view.engine.state === 'installing' || view.working || [...view.boxes, ...view.left].some((box) => box.state === 'working' || box.state === 'removing')) return 3000;
    return remoteStands(view) === 'waiting' ? 10_000 : 60_000;
}

const OWN = new Set(['engine_missing', 'engine_unsupported', 'engine_no_package', 'engine_install_failed', 'engine_box', 'engine_memory', 'engine_failed', 'engine_busy',
    'remote_no_local_copy', 'remote_copy_changed', 'remote_store_missing', 'remote_store_other', 'remote_passphrase', 'remote_store_locked', 'remote_store_damaged',
    'remote_other_mailbox', 'remote_not_newest', 'remote_foreign_copies', 'remote_store_too_large', 'engine_disk_low', 'remote_copy_gone', 'remote_time_limit', 'remote_stopped', 'remote_interrupted', 'remote_no_new_night', 'remote_waiting', 'remote_unchecked', 'remote_store_empty',
    'DESTINATION_NOT_AVAILABLE']);

/** Whether a reason is one of the remote copies' (also of a remote place itself, in the words of the remote backups). */
export const isRemoteReason = (code: string): boolean => OWN.has(code) || isRemoteGuidanceCode(code);

/** The two sentences of a reason: why, and the next action. */
export function remoteReason(code: string): { why: MailRemoteWordKey; next: MailRemoteWordKey } {
    if (!OWN.has(code)) {
        const place = isRemoteGuidanceCode(code) ? guidanceCodeKeys(code) : null;
        if (place) return { why: place.what as MailRemoteWordKey, next: place.todo as MailRemoteWordKey };
    }
    const known = OWN.has(code) ? code : 'other';
    return { why: `mrem.why.${known}` as MailRemoteWordKey, next: `mrem.next.${known}` as MailRemoteWordKey };
}

const WORK = new Set(['create', 'send', 'keep', 'check']);
export const workWord = (work: string): MailRemoteWordKey => `mrem.work.${WORK.has(work) ? work : 'other'}` as MailRemoteWordKey;

export function boxWord(box: RemoteBox): MailRemoteWordKey {
    if (box.state === 'working') return workWord(box.work);
    if (box.kept) return 'mrem.state.kept' as MailRemoteWordKey;
    if (box.state === 'problem') return `mrem.state.${box.class}` as MailRemoteWordKey;
    if (box.state === 'current' || box.state === 'waiting') return `mrem.state.${box.state}` as MailRemoteWordKey;
    return `mrem.left.${box.state}` as MailRemoteWordKey;
}
