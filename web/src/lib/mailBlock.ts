// Where the sites' mail block (docs/SITE-SANDBOX.md section 3) is in force on
// this server, as the screens that speak of mail ports read it from the host's
// sandbox answer (second fix round of the mail rule, 2 December 2026). A
// screen says what CelikPanel's own file does only where that file is in force:
//
//   - missing: this host cannot hold the block (its gaps name it: nftables
//     cannot match a program's group, or there is no cgroup v2); no mail port
//     is closed to sites here, and the gap line already says so, so nothing
//     more is said of mail;
//   - kept: the block's file is the server owner's, which decides which mail
//     ports sites reach;
//   - ours: CelikPanel's own file (written, or written at the first sandboxed
//     start).
//
// Sitelerin posta engeli bu sunucuda nerede geçerli: engel yoksa posta
// portları hakkında bir şey söylenmez; dosya sunucu sahibininse karar onundur.

/** The gaps under which this host holds no mail block (internal/sitesandbox/caps.go: EgressEnforced). */
const MAIL_BLOCK_GAPS: readonly string[] = ['nft_cgroup_missing', 'cgroup_v2_missing'];

/**
 * The block's file states (D-031) in which the file on the server is the owner's and decides:
 * changed, replaced or of unknown origin (kept, CelikPanel's text waits beside it), and
 * unreadable (a link, not a regular file, or too large: CelikPanel writes nothing, and what
 * nft loads from that path is the owner's).
 */
export const MAIL_BLOCK_KEPT_STATES: readonly string[] = ['owner_edited', 'foreign', 'unknown_origin', 'unreadable'];

export type MailBlockState = 'missing' | 'kept' | 'ours';

export function mailBlockMissing(gaps: readonly string[] | undefined): boolean {
    return !!gaps && gaps.some((gap) => MAIL_BLOCK_GAPS.includes(gap));
}

export function mailBlockKept(file: string | undefined): boolean {
    return !!file && MAIL_BLOCK_KEPT_STATES.includes(file);
}

export function mailBlockState(gaps: readonly string[] | undefined, file: string | undefined): MailBlockState {
    if (mailBlockMissing(gaps)) return 'missing';
    return mailBlockKept(file) ? 'kept' : 'ours';
}

/** What the risk sheet of uploaded programs knows of this server: its sandbox level answer. */
interface RiskSandbox {
    known: boolean;
    gaps: string[];
    egress_file?: string;
}

export type RiskMailState = MailBlockState | 'unknown';

/**
 * The risk sheet's mail sentence follows this server's state (second fix round): CelikPanel's
 * own block in force gives the ports (port 25 among what is blocked, 465 and 587 to an outside
 * provider); a mail block file the server's owner keeps, or a state that was not read, gives only
 * that the server sets the mail ports, with no port claim and no word of a file; a host without
 * the block gives no mail claim at all (the gap line below it says so).
 */
export function riskMailState(sandbox: RiskSandbox): RiskMailState {
    return sandbox.known ? mailBlockState(sandbox.gaps, sandbox.egress_file) : 'unknown';
}

/** The codes of one part of the sheet: "mail ports blocked" only where CelikPanel's block is in force. */
export function riskCodes(field: string, codes: string[], mail: RiskMailState): string[] {
    return field === 'blocked' && mail !== 'ours' ? codes.filter((code) => code !== 'mail_ports') : codes;
}

/**
 * The words of one sandbox gap (6 Dec 2026). The gap's own sentence names what is missing in
 * plain words, and is what an acceptance box says; a long gap (bpf_missing) keeps the rest of its
 * text, what still holds and who acts, under svcapps.sandbox.gapMore.<gap>, shown where the whole
 * warning stands once.
 */
export function sandboxGapText(gap: string, t: (key: never) => string, whole: boolean): string {
    const say = t as unknown as (key: string) => string;
    const first = say('svcapps.sandbox.gap.' + gap);
    if (!whole) return first;
    const moreKey = 'svcapps.sandbox.gapMore.' + gap;
    const more = say(moreKey);
    return more === moreKey ? first : first + ' ' + more;
}

/**
 * The words of one sandbox note (fix round 2, 11 Dec 2026; internal/sitesandbox/caps.go Note): a
 * fact about this server shown beside the gaps that is not one - nothing is accepted for it and it
 * closes nothing. address is the name server the note resolver_in_block names, container the
 * container manager systemd reports (the server's sandbox answer). A note this page has no words
 * for (a newer Agent's) gives "" and is not shown.
 */
export function sandboxNoteText(note: string, t: (key: never) => string, address = '', container = ''): string {
    const say = t as unknown as (key: string, vars?: Record<string, string | number>) => string;
    const key = 'svcapps.sandbox.note.' + note;
    const text = say(key, { address, name: container });
    return text === key ? '' : text;
}

/** The words of one code: the outgoing connections' sentence by the server's state. */
export function riskKey(code: string, mail: RiskMailState): string {
    if (code !== 'outbound_open' || mail === 'ours') return 'runtime.risk.' + code;
    return mail === 'missing' ? 'runtime.risk.outbound_open_no_block' : 'runtime.risk.outbound_open_set';
}
