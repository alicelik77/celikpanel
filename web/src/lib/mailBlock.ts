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
