// A mailbox's size is typed and shown in GB (20 Dec 2026, the owner: "bunu GB
// olarak göster. MB diye posta kutusu olur mu?", "sınırsız seçeneği de olsun").
// The server keeps megabytes as before; 0 is a mailbox without a size limit
// (transport.MailboxNoLimit). Dependency-free, so a test loads it as it is.
//
// Posta kutusu boyutu GB olarak yazılır ve gösterilir; sunucu MB tutar, 0
// sınırı olmayan posta kutusudur.

/** A mailbox without a size limit (the server's MailboxNoLimit). */
export const MAILBOX_NO_LIMIT = 0;
/** The largest size the server takes, in MB (transport.MaxMailboxQuotaMB, 1024 GB). */
export const MAILBOX_MAX_MB = 1_048_576;
/** A new mailbox's size, as before: 1 GB. */
export const MAILBOX_DEFAULT_MB = 1024;

const tag = (locale: string) => (locale === 'tr' ? 'tr-TR' : 'en-US');

/**
 * A size in MB as the screens say it: GB with at most one decimal, MB below
 * 1 GB ("512 MB"), "<1 MB" for less; never "102400 MB". The caller says "no
 * limit" for MAILBOX_NO_LIMIT itself.
 */
export function mailboxSizeText(mb: number, locale: string): string {
    if (mb > 0 && mb < 1) return '<1 MB';
    if (Math.round(mb) < 1024) return `${Math.max(Math.round(mb), 0).toLocaleString(tag(locale))} MB`;
    const gb = Math.round((mb / 1024) * 10) / 10;
    return `${gb.toLocaleString(tag(locale), { maximumFractionDigits: 1 })} GB`;
}

/**
 * The GB a person typed ("0.5", "0,5", "10") in MB, or null when it is not a
 * size here: empty, not a number, less than 1 MB or more than the largest.
 */
export function gbToMb(text: string): number | null {
    const clean = text.trim().replace(',', '.');
    if (!/^(\d+(\.\d*)?|\.\d+)$/.test(clean)) return null;
    const mb = Math.round(Number(clean) * 1024);
    return mb >= 1 && mb <= MAILBOX_MAX_MB ? mb : null;
}

/** A size in MB as the GB field holds it to be changed ("0.5", "1", "0.977"). */
export function mbToGbText(mb: number): string {
    return String(Math.round((mb / 1024) * 1000) / 1000);
}

/** What a size field holds: the typed GB, or "no limit". */
export interface MailboxSizeDraft {
    text: string;
    noLimit: boolean;
}

export function sizeDraft(mb: number): MailboxSizeDraft {
    return mb === MAILBOX_NO_LIMIT ? { text: mbToGbText(MAILBOX_DEFAULT_MB), noLimit: true } : { text: mbToGbText(mb), noLimit: false };
}

/** The draft in MB for the server (0 for no limit), or null while it is not a size. */
export function draftToMb(draft: MailboxSizeDraft): number | null {
    return draft.noLimit ? MAILBOX_NO_LIMIT : gbToMb(draft.text);
}
