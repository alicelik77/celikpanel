import type { TranslationKey } from '../i18n/en';

// A domain's forwarders (20 December 2026): a forwarded address goes to one or
// more addresses, and when it is also a mailbox here its mail can stay in the
// mailbox too. What the list and the form say is worked out here, once; the
// Panel checks the same rules again and stays the authority
// (cmd/panel/mail_forwarding_handlers.go).
//
// Bir alan adının yönlendirmeleri: bir adres birden çok adrese gider; posta
// kutusuysa posta kutuda da kalabilir. Liste ve form ne diyeceğini buradan alır.

/** At most this many addresses per forwarded address (transport.MaxForwardDestinations). */
export const maxForwardDestinations = 20;

export interface Forwarding {
    id: number;
    source: string;
    /** The destinations joined by "," (what earlier releases sent). */
    destination: string;
    /** The destinations other than the mailbox itself. */
    destinations?: string[];
    keep_in_mailbox?: boolean;
    source_is_mailbox?: boolean;
    /** The stored row's version: a change carries it back (a stale change is refused). */
    version?: string;
}

/** Splits typed or pasted addresses: one per line, or separated by spaces, commas or semicolons. */
export function splitForwardDestinations(text: string): string[] {
    return text.split(/[\s,;]+/).filter((item) => item !== '');
}

export function forwardDestinations(forwarding: Forwarding): string[] {
    return Array.isArray(forwarding.destinations) ? forwarding.destinations : splitForwardDestinations(forwarding.destination);
}

/** Where the forwarding form starts: a forwarder to change (id), a fixed address, and addresses already filled in. */
export interface ForwardStart {
    id?: number;
    source?: string;
    destinations: string[];
    keep?: boolean;
    version?: string;
}

export function forwardStartOf(forwarding: Forwarding): ForwardStart {
    return { id: forwarding.id, source: forwarding.source, destinations: forwardDestinations(forwarding), keep: forwarding.keep_in_mailbox === true, version: forwarding.version };
}

const sameAddress = (a: string, b: string) => a.trim().toLowerCase() === b.trim().toLowerCase();

export function forwardingOf(forwardings: Forwarding[], address: string): Forwarding | undefined {
    return forwardings.find((forwarding) => sameAddress(forwarding.source, address));
}

export interface ForwardSay {
    key: TranslationKey;
    vars?: Record<string, string | number>;
}

/**
 * What still keeps Save off, in the form's words, or null. The same rules the
 * Panel refuses with (each in one place there): no address, more than the cap,
 * an address that is not one, one listed twice, and the forwarded address
 * itself (for a mailbox "Keep it in the mailbox too" says that, otherwise it is
 * a loop).
 */
export function forwardProblem(source: string, items: string[], isMailbox: boolean, max = maxForwardDestinations): ForwardSay | null {
    if (items.length === 0) return { key: 'mfwd.problem.none' };
    if (items.length > max) return { key: 'mfwd.problem.tooMany', vars: { count: items.length, max } };
    const seen = new Set<string>();
    for (const item of items) {
        const at = item.indexOf('@');
        if (at <= 0 || at !== item.lastIndexOf('@') || at === item.length - 1) return { key: 'mfwd.problem.invalid', vars: { address: item } };
        const address = item.toLowerCase();
        if (seen.has(address)) return { key: 'mfwd.problem.twice', vars: { address } };
        seen.add(address);
        if (source !== '' && sameAddress(address, source)) return { key: isMailbox ? 'mfwd.problem.self' : 'mfwd.problem.loop', vars: { address } };
    }
    return null;
}

/** The sentence of one forwarder's row: where its mail goes, and whether the mailbox keeps it. */
export function forwardRowSay(forwarding: Forwarding): ForwardSay {
    const list = forwardDestinations(forwarding);
    if (forwarding.keep_in_mailbox && list.length === 0) return { key: 'mfwd.row.self' };
    const key: TranslationKey = forwarding.keep_in_mailbox ? 'mfwd.row.keep' : forwarding.source_is_mailbox ? 'mfwd.row.only' : 'mfwd.row.plain';
    return { key, vars: { list: list.join(', ') } };
}

/** The short line under a mailbox whose mail is forwarded, or null. */
export function mailboxForwardSay(forwardings: Forwarding[], address: string): ForwardSay | null {
    const forwarding = forwardingOf(forwardings, address);
    if (!forwarding) return null;
    const list = forwardDestinations(forwarding);
    if (list.length === 0) return null;
    return { key: forwarding.keep_in_mailbox ? 'mfwd.box.also' : 'mfwd.box.only', vars: { list: list.join(', ') } };
}

/** The Panel's refusal codes, each said in the form's own words. */
export const forwardRefusalKeys: Record<string, TranslationKey> = {
    MAIL_FORWARD_NO_DESTINATION: 'mfwd.problem.none',
    MAIL_FORWARD_INVALID_DESTINATION: 'mfwd.problem.invalid',
    MAIL_FORWARD_DUPLICATE_DESTINATION: 'mfwd.problem.twice',
    MAIL_FORWARD_TOO_MANY: 'mfwd.problem.tooMany',
    MAIL_FORWARD_LOOP: 'mfwd.problem.loop',
    MAIL_FORWARD_SELF_MAILBOX: 'mfwd.problem.self',
    MAIL_FORWARD_EXISTS: 'mfwd.problem.exists',
    MAIL_FORWARD_KEEP_NEEDS_MAILBOX: 'mfwd.problem.keepNoMailbox',
    MAIL_FORWARD_NOT_FOUND: 'mfwd.problem.notFound',
    // A change built from an earlier state of the forwarder (two open forms).
    SETTINGS_CHANGED: 'mfwd.problem.changed',
    SETTINGS_VERSION_REQUIRED: 'mfwd.problem.changed',
};
