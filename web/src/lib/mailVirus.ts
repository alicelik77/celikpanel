// The state of the mail virus scan as the server answers it (23 Dec 2026;
// cmd/panel/mail_virus_scan.go).
export const MAIL_VIRUS_URL = '/api/v1/mail/virus-scan';

export const MAIL_VIRUS_STATES = ['no_mail_server', 'unknown', 'no_antivirus', 'owner', 'switched_off', 'bridge_missing', 'not_connected', 'signatures', 'starting', 'scanning', 'stopped'] as const;
export type MailVirusState = typeof MAIL_VIRUS_STATES[number];

export interface MailVirusView {
    state: MailVirusState;
    reason?: string;
    detail?: string;
    component?: string;
    program?: string;
    unit?: string;
    missing_packages?: string[];
    updater_off?: string;
    scan_limit_bytes: number;
    message_limit_bytes: number;
    message_limit_known: boolean;
    memory_mb: number;
    memory_low: boolean;
}

export function decodeMailVirus(raw: unknown): MailVirusView {
    const value = raw as Partial<MailVirusView> | null;
    if (!value || !(MAIL_VIRUS_STATES as readonly string[]).includes(value.state as string) || typeof value.scan_limit_bytes !== 'number'
        || typeof value.message_limit_bytes !== 'number' || typeof value.memory_mb !== 'number') throw new Error('mail virus scan');
    return value as MailVirusView;
}

const megabytes = (bytes: number) => Math.floor(bytes / 1048576);

/** What is not scanned, by the mail server's own limit (0 is no limit). */
export function mailVirusLimit(view: MailVirusView): { key: 'mailvirus.limit.all' | 'mailvirus.limit.over' | 'mailvirus.limit.unknown'; vars: Record<string, number> } {
    const scan = megabytes(view.scan_limit_bytes);
    if (!view.message_limit_known || view.message_limit_bytes <= 0) return { key: 'mailvirus.limit.unknown', vars: { scan } };
    const limit = megabytes(view.message_limit_bytes);
    return view.message_limit_bytes <= view.scan_limit_bytes ? { key: 'mailvirus.limit.all', vars: { limit } } : { key: 'mailvirus.limit.over', vars: { scan, limit } };
}
