import type { MailBackKey } from '../i18n/mailBack';
import type { MailNightsKey } from '../i18n/mailNights';
import type { MailRemoteWordKey } from '../i18n/mailRemote';
import { isRemoteReason, remoteReason } from './mailRemote';
import type { NightClass } from './mailNights';

// Bringing mail back (23 Dec 2026; cmd/panel/mail_back.go): the addresses,
// their decoders, what is chosen, and the words for a reason. Folder names,
// senders and subjects are the mailbox's own content: plain text here and on
// the screen, never markup.
// Posta geri getirme: adresler, çözücüler, seçim ve neden sözleri.

export const mailBackURL = (domainId: number) => `/api/v1/domains/${domainId}/mail/restore`;
/** place: a remote place's number; 0 for the copies on this server. */
export const mailBackCopiesURL = (domainId: number, mailbox: number, place = 0) => `${mailBackURL(domainId)}?mailbox=${mailbox}${place ? `&place=${place}` : ''}`;
export const mailBackStatusURL = (domainId: number, job: string) => `${mailBackURL(domainId)}/status?job=${encodeURIComponent(job)}`;
export const MAIL_BACK_PAGE = 100;
export const mailBackMessagesURL = (domainId: number, job: string, part: number, folder: number, from: number) =>
    `${mailBackURL(domainId)}/messages?job=${encodeURIComponent(job)}&part=${part}&folder=${folder}&from=${from}`;

export interface BackReason {
    code: string;
    class: NightClass;
    detail: string;
}

export interface BackCopies {
    copies: Array<{ at: string; messages: number }>;
    /** Remote places that hold copies of these mailboxes too. */
    places: Array<{ id: number; name: string }>;
    /** The job that is bringing mail back in this domain now; "" when none is. */
    running: string;
    reason: BackReason | null;
}

export type BackState = 'waiting' | 'fetching' | 'comparing' | 'ready' | 'putting' | 'done' | 'stopped';

export interface BackPart {
    address: string;
    copyAt: string;
    missing: number;
    /** Missing too, but beyond the most one list holds. */
    unlisted: number;
    folders: Array<{ name: string; missing: number }>;
    chosen: number;
    restored: number;
    skipped: number;
    needed: number;
    room: number;
    reason: BackReason | null;
}

export interface BackJob {
    known: boolean;
    state: BackState;
    done: number;
    total: number;
    current: string;
    parts: BackPart[];
    reason: BackReason | null;
    /** How far a copy came from its remote place: which mailbox, and its bytes when they are known. */
    fetch: { mailbox: number; mailboxes: number; done: number; total: number } | null;
}

export interface BackMessage {
    row: number;
    at: string;
    from: string;
    subject: string;
    sameAs: string | null;
}

type Raw = Record<string, unknown>;
const STATES = new Set(['waiting', 'fetching', 'comparing', 'ready', 'putting', 'done', 'stopped']);
const text = (value: unknown) => (typeof value === 'string' ? value : '');
const count = (value: unknown) => (typeof value === 'number' && Number.isFinite(value) ? value : 0);
const object = (raw: unknown): Raw => {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new Error('shape');
    return raw as Raw;
};
const list = (raw: unknown): Raw[] => {
    if (!Array.isArray(raw)) throw new Error('shape');
    return raw.map(object);
};

/** The reason in an answer, or null; a class this page does not know is no proof of a failure. */
export function backReasonOf(raw: Raw): BackReason | null {
    const code = text(raw.code);
    if (!code) return null;
    return { code, class: raw.class === 'failed' || raw.class === 'prerequisite' ? raw.class : 'unknown', detail: text(raw.detail) };
}

export function decodeBackCopies(raw: unknown): BackCopies {
    const body = object(raw);
    return {
        copies: list(body.copies).map((copy) => {
            if (!text(copy.at)) throw new Error('shape');
            return { at: text(copy.at), messages: count(copy.messages) };
        }),
        places: list(body.places ?? []).map((place) => {
            if (typeof place.id !== 'number' || !text(place.name)) throw new Error('shape');
            return { id: place.id, name: text(place.name) };
        }),
        running: text(body.running), reason: backReasonOf(body),
    };
}

const fetchOf = (raw: unknown): BackJob['fetch'] => {
    if (!raw) return null;
    const one = object(raw);
    return { mailbox: count(one.mailbox), mailboxes: count(one.mailboxes), done: count(one.done), total: count(one.total) };
};

export function decodeBackJob(raw: unknown): BackJob {
    const body = object(raw);
    if (typeof body.known !== 'boolean' || (body.known && !STATES.has(text(body.state)))) throw new Error('shape');
    return {
        known: body.known, state: body.known ? text(body.state) as BackState : 'stopped', done: count(body.done), total: count(body.total),
        current: text(body.current), reason: backReasonOf(body), fetch: fetchOf(body.fetch),
        parts: list(body.parts).map((part) => ({
            address: text(part.address), copyAt: text(part.copy_at), missing: count(part.missing), unlisted: count(part.unlisted),
            folders: list(part.folders).map((folder) => ({ name: text(folder.name), missing: count(folder.missing) })),
            chosen: count(part.chosen), restored: count(part.restored), skipped: count(part.skipped), needed: count(part.needed_bytes), room: count(part.room_bytes),
            reason: backReasonOf(part),
        })),
    };
}

export function decodeBackMessages(raw: unknown): { messages: BackMessage[]; reason: BackReason | null } {
    const body = object(raw);
    return {
        messages: list(body.messages).map((one) => {
            if (typeof one.row !== 'number') throw new Error('shape');
            return { row: one.row, at: text(one.at), from: text(one.from), subject: text(one.subject), sameAs: one.same === true ? text(one.same_as) : null };
        }),
        reason: backReasonOf(body),
    };
}

export const backUnderWay = (job: BackJob | null): boolean => job !== null && job.known && (job.state === 'waiting' || job.state === 'fetching' || job.state === 'comparing' || job.state === 'putting');

// ----- what is chosen: of each folder either some messages, or all but some -----

export type BackChosen = ReadonlyMap<string, { all: boolean; rows: ReadonlySet<number> }>;
const keyOf = (part: number, folder: number) => `${part}/${folder}`;

export const isChosen = (chosen: BackChosen, part: number, folder: number, row: number): boolean => {
    const one = chosen.get(keyOf(part, folder));
    return one ? one.all !== one.rows.has(row) : false;
};

export function chosenIn(chosen: BackChosen, part: number, folder: number, missing: number): number {
    const one = chosen.get(keyOf(part, folder));
    return one ? (one.all ? missing - one.rows.size : one.rows.size) : 0;
}

export function chosenCount(chosen: BackChosen, parts: BackPart[]): number {
    return parts.reduce((sum, part, p) => sum + part.folders.reduce((n, folder, f) => n + chosenIn(chosen, p, f, folder.missing), 0), 0);
}

export function chooseRow(chosen: BackChosen, part: number, folder: number, row: number, on: boolean): BackChosen {
    const next = new Map(chosen);
    const one = next.get(keyOf(part, folder)) ?? { all: false, rows: new Set<number>() };
    const rows = new Set(one.rows);
    if (on === one.all) rows.delete(row); else rows.add(row);
    next.set(keyOf(part, folder), { all: one.all, rows });
    return next;
}

/** Every folder of these parts, or none of them. */
export function chooseFolders(chosen: BackChosen, folders: Array<[part: number, folder: number]>, on: boolean): BackChosen {
    const next = new Map(chosen);
    for (const [part, folder] of folders) {
        if (on) next.set(keyOf(part, folder), { all: true, rows: new Set() }); else next.delete(keyOf(part, folder));
    }
    return next;
}

export function choicesOf(chosen: BackChosen, parts: BackPart[]): Array<{ part: number; folder: number; all?: true; rows?: number[] }> {
    const choices: Array<{ part: number; folder: number; all?: true; rows?: number[] }> = [];
    parts.forEach((part, p) => part.folders.forEach((folder, f) => {
        const one = chosen.get(keyOf(p, f));
        if (!one || chosenIn(chosen, p, f, folder.missing) === 0) return;
        const rows = [...one.rows].sort((a, b) => a - b);
        choices.push({ part: p, folder: f, ...(one.all ? { all: true as const } : {}), ...(rows.length > 0 ? { rows } : {}) });
    }));
    return choices;
}

// ----- the words of a reason -----

const OWN = new Set(['look_gone', 'no_copy', 'copy_gone', 'mailbox_full', 'running', 'server_busy', 'stopped', 'interrupted', 'put_failed', 'back_unsupported',
    'store_unsupported', 'too_often', 'mailbox_changed', 'disk_low', 'files_low', 'mailbox_busy', 'time_limit', 'other_mailbox', 'folder_missing', 'copy_failed']);
// Facts about the mailbox that are the same for making a copy.
const SHARED = new Set(['no_hard_links', 'other_file_system', 'unsafe_folder', 'too_many_messages', 'too_many_folders', 'invalid']);

export function backReasonWords(code: string): { why: MailBackKey | MailNightsKey | MailRemoteWordKey; next: MailBackKey | MailNightsKey | MailRemoteWordKey } {
    // The copy was to come from a remote place.
    if (!OWN.has(code) && !SHARED.has(code) && isRemoteReason(code)) return remoteReason(code);
    if (SHARED.has(code)) return { why: `mnight.why.${code}` as MailNightsKey, next: `mnight.next.${code}` as MailNightsKey };
    const known = OWN.has(code) ? code : 'copy_failed';
    return { why: `mback.why.${known}` as MailBackKey, next: `mback.next.${known}` as MailBackKey };
}
