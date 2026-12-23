import type { MailNightsKey } from '../i18n/mailNights';

// The nightly mail copies (23 Dec 2026; cmd/panel/mail_nights.go): the two
// addresses, their decoders and the words for a state and a reason. Reading
// never starts a copy.
// Gecelik posta kopyaları: iki adres, çözücüleri ve durum ile neden sözleri.

export const MAIL_NIGHTS_URL = '/api/v1/mail/backups';
export const MAIL_NIGHTS_THIN_URL = `${MAIL_NIGHTS_URL}/keep-newest`;
export const domainMailNightsURL = (domainId: number) => `/api/v1/domains/${domainId}/mail/backups`;

export type NightState = 'copying' | 'queued' | 'failed' | 'done' | 'none';
export type NightClass = 'failed' | 'prerequisite' | 'unknown';

export interface NightPause {
    code: string;
    retryAt: string;
    detail: string;
}

export interface NightBox {
    id: number;
    address: string;
    copies: number;
    newestAt: string;
    oldestAt: string;
    /** -1: not known. */
    bytes: number;
    messages: number;
    leftOut: number;
    webmailFailed: boolean;
    state: NightState;
    reasonCode: string;
    class: NightClass;
    detail: string;
    nextTryAt: string;
}

export interface DomainNights {
    nights: number;
    boxes: NightBox[];
    paused: NightPause | null;
    nightRunning: boolean;
    nextNightAt: string;
    mayStart: boolean;
    /** Every mailbox was copied by the button within the hour: from when it can be pressed again; "" when it can. */
    pressAgainAt: string;
}

export interface NightProblem {
    address: string;
    domain: string;
    reasonCode: string;
    class: NightClass;
    detail: string;
    newestAt: string;
    nextTryAt: string;
}

export interface ServerNights {
    nights: number;
    min: number;
    max: number;
    running: boolean;
    finishedAt: string;
    nextNightAt: string;
    paused: NightPause | null;
    mailboxes: number;
    done: number;
    copied: number;
    copies: number;
    bytes: number;
    /** Mailboxes whose copies' size is not known: the sum is "at least". */
    bytesUnknown: number;
    current: string;
    problems: NightProblem[];
    moreProblems: boolean;
    /** Copies that are not the newest of their mailbox. */
    olderCopies: number;
    /** "Delete all copies but the newest" is offered: the disk is nearly full and there are older ones. */
    mayThin: boolean;
    thin: { running: boolean; removed: number; failed: number };
}

type Raw = Record<string, unknown>;
const STATES = new Set(['copying', 'queued', 'failed', 'done', 'none']);
const text = (value: unknown) => (typeof value === 'string' ? value : '');
const count = (value: unknown, fallback = 0) => (typeof value === 'number' && Number.isFinite(value) ? value : fallback);
const need = (value: unknown): number => {
    if (typeof value !== 'number' || !Number.isFinite(value)) throw new Error('shape');
    return value;
};
const object = (raw: unknown): Raw => {
    if (!raw || typeof raw !== 'object') throw new Error('shape');
    return raw as Raw;
};
const list = (raw: unknown): Raw[] => {
    if (!Array.isArray(raw)) throw new Error('shape');
    return raw.map(object);
};
// A class this page does not know is no proof of a failure.
const classOf = (value: unknown): NightClass => (value === 'failed' || value === 'prerequisite' ? value : 'unknown');
const pauseOf = (raw: unknown): NightPause | null => {
    if (!raw) return null;
    const pause = object(raw);
    return { code: text(pause.code), retryAt: text(pause.retry_at), detail: text(pause.detail) };
};

export function decodeDomainNights(raw: unknown): DomainNights {
    const body = object(raw);
    return {
        nights: need(body.nights),
        boxes: list(body.mailboxes).map((box) => {
            if (!text(box.address) || !STATES.has(text(box.state))) throw new Error('shape');
            return {
                id: need(box.id), address: text(box.address), copies: need(box.copies), newestAt: text(box.newest_at), oldestAt: text(box.oldest_at),
                bytes: count(box.bytes, -1), messages: count(box.messages), leftOut: count(box.left_out), webmailFailed: box.webmail === 'failed',
                state: text(box.state) as NightState, reasonCode: text(box.reason_code), class: classOf(box.class), detail: text(box.detail),
                nextTryAt: text(box.next_try_at),
            };
        }),
        paused: pauseOf(body.paused), nightRunning: body.night_running === true, nextNightAt: text(body.next_night_at), mayStart: body.may_start === true,
        pressAgainAt: text(body.press_again_at),
    };
}

export function decodeServerNights(raw: unknown): ServerNights {
    const body = object(raw);
    const thin = object(body.thin ?? {});
    return {
        nights: need(body.nights), min: need(body.min_nights), max: need(body.max_nights), running: body.running === true,
        finishedAt: text(body.finished_at), nextNightAt: text(body.next_night_at), paused: pauseOf(body.paused),
        mailboxes: need(body.mailboxes), done: count(body.done), copied: need(body.copied), copies: need(body.copies), bytes: need(body.bytes),
        bytesUnknown: count(body.bytes_unknown), current: text(body.current),
        problems: list(body.problems).map((one) => ({
            address: text(one.address), domain: text(one.domain), reasonCode: text(one.reason_code), class: classOf(one.class),
            detail: text(one.detail), newestAt: text(one.newest_at), nextTryAt: text(one.next_try_at),
        })),
        moreProblems: body.more_problems === true, olderCopies: count(body.older_copies), mayThin: body.may_thin === true,
        thin: { running: thin.running === true, removed: count(thin.removed), failed: count(thin.failed) },
    };
}

const REASONS = new Set(['disk_low', 'files_low', 'other_mailbox', 'too_many_folders', 'no_hard_links', 'store_unsupported', 'other_file_system', 'folder_missing', 'unsafe_folder', 'mailbox_busy',
    'too_many_messages', 'time_limit', 'busy', 'unanswered', 'copy_failed', 'invalid']);

/** The two sentences of a reason: why, and the next action. A code this page does not know reads as "could not be made". */
export function nightReason(code: string): { why: MailNightsKey; next: MailNightsKey } {
    const known = REASONS.has(code) ? code : 'copy_failed';
    return { why: `mnight.why.${known}` as MailNightsKey, next: `mnight.next.${known}` as MailNightsKey };
}

/** The word of a mailbox's state; an unmet prerequisite and an unknown result are not called a failure (D-024). */
export function nightStateWord(box: Pick<NightBox, 'state' | 'class'>): MailNightsKey {
    if (box.state !== 'failed') return `mnight.state.${box.state}`;
    return `mnight.state.${box.class}`;
}

export const nightsUnderWay = (view: DomainNights): number => view.boxes.filter((box) => box.state === 'copying' || box.state === 'queued').length;
