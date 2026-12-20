import type { TranslationKey } from '../i18n/en';

// Search inside messages (21 Dec 2026): what the screen reads and the one
// sentence of its state, kept apart from the component so the tests read
// them without the page.
// İleti içinde arama: ekranın okuduğu ve durum cümlesi.

export const MAIL_SEARCH_URL = '/api/v1/mail/search';

interface ServerStatus { state: string; code?: string; detail?: string; package_installed: boolean; store?: string }
export interface MailSearchView {
    enabled: boolean;
    mode: 'index' | 'remove';
    state: 'idle' | 'running' | 'held';
    done: number;
    total: number;
    current?: string;
    failed: number;
    failure_class?: string;
    reason_code?: string;
    detail?: string;
    apply: { state?: string; code?: string; detail?: string };
    started_at?: string;
    finished_at?: string;
    server?: ServerStatus;
    server_unknown?: string;
}

export function decodeMailSearchView(raw: unknown): MailSearchView {
    const value = raw as Partial<MailSearchView> | null;
    if (!value || typeof value.enabled !== 'boolean' || typeof value.done !== 'number' || typeof value.total !== 'number' ||
        (value.state !== 'idle' && value.state !== 'running' && value.state !== 'held') || !value.apply) {
        throw new Error('mail search');
    }
    return value as MailSearchView;
}

export type Tone = 'ok' | 'warn' | 'bad' | 'info';
export type T = (key: TranslationKey, values?: Record<string, string | number>) => string;
export interface Said { tone: Tone; text: string; mark: string }

/** The words of a refusal or failure code: the reason, who acts, what next. */
export function mailSearchCodeWords(code: string, detail: string, t: T, store = ''): string | null {
    switch (code) {
        case 'MAIL_SEARCH_NO_MAIL_STORE': return t('msearch.code.noMailStore');
        case 'MAIL_SEARCH_OLD_MAIL_STORE': return t('msearch.code.oldMailStore', { store: store || '—' });
        case 'MAIL_SEARCH_NO_PACKAGE': return t('msearch.code.noPackage');
        case 'MAIL_SEARCH_UPDATE_FIRST': return t('msearch.code.updateFirst');
        case 'MAIL_SEARCH_EDITED': return t('msearch.code.edited', { detail });
        case 'MAIL_SEARCH_BUSY': return t('msearch.code.busy');
        case 'MAIL_SEARCH_INSTALL_FAILED': return t('msearch.code.installFailed', { detail });
        case 'MAIL_SEARCH_REFUSED': return t('msearch.code.refused', { detail });
        case 'MAIL_SEARCH_RELOAD_FAILED':
        case 'MAIL_SEARCH_RELOAD_UNKNOWN': return t('msearch.code.reload', { detail });
        case 'MAIL_SEARCH_INTERRUPTED': return t('msearch.code.lost');
        case 'MAIL_SEARCH_UNREADABLE': return t('msearch.code.unreadable');
    }
    return null;
}

/** The one sentence of the state. */
export function mailSearchWords(view: MailSearchView, t: T): Said {
    const server = view.server;
    const progress = { done: view.done, total: view.total };
    if (!server) return { tone: 'warn', mark: 'unknown', text: t('msearch.state.unknown') };
    if (server.state === 'unsupported') {
        return { tone: 'info', mark: 'unsupported', text: mailSearchCodeWords(server.code ?? '', server.detail ?? '', t, server.store) ?? t('msearch.state.unknown') };
    }
    if (server.state === 'unknown') return { tone: 'warn', mark: 'unknown', text: t('msearch.state.unknown') };
    if (server.state === 'edited') return { tone: 'bad', mark: 'edited', text: t('msearch.code.edited', { detail: server.detail ?? '' }) };
    if (view.mode === 'remove' && view.state !== 'idle') {
        if (view.state === 'held') return { tone: 'warn', mark: 'remove-held', text: t('msearch.state.removeHeld', progress) };
        return { tone: 'info', mark: 'removing', text: t('msearch.state.removing', progress) };
    }
    if (view.enabled && view.state === 'running') {
        return view.current
            ? { tone: 'ok', mark: 'indexing', text: t('msearch.state.indexingNow', { ...progress, current: view.current }) }
            : { tone: 'ok', mark: 'indexing', text: t('msearch.state.indexing', progress) };
    }
    if (view.enabled && view.state === 'held') {
        switch (view.reason_code) {
            case 'MAIL_SEARCH_STOPPED': return { tone: 'warn', mark: 'stopped', text: t('msearch.state.stopped', progress) };
            case 'MAIL_SEARCH_DISK_LOW': return { tone: 'bad', mark: 'disk', text: t('msearch.state.disk', progress) };
            case 'MAIL_SEARCH_NOT_ON': return { tone: 'bad', mark: 'not-on', text: t('msearch.state.notOn') };
        }
        return { tone: 'bad', mark: 'held', text: t('msearch.state.held', { ...progress, detail: view.detail ?? '' }) };
    }
    if (view.enabled && server.state === 'on') return { tone: 'ok', mark: 'on', text: t('msearch.state.on') };
    if (view.enabled) return { tone: 'bad', mark: 'wish-on', text: t('msearch.state.wishOn', { detail: server.detail ?? '' }) };
    if (server.state === 'outside') return { tone: 'info', mark: 'outside', text: t('msearch.state.outside', { detail: server.detail ?? '' }) };
    if (server.state === 'on') return { tone: 'info', mark: 'outside', text: t('msearch.state.outside', { detail: '' }) };
    return { tone: 'info', mark: 'off', text: t('msearch.state.off') };
}
