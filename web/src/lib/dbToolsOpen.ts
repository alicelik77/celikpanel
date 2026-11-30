// The database tools' door, page side (security lane A2, slice B1, 30 November 2026; the panel side is
// cmd/panel/dbtool_gate.go and dbtool_pass.go).
//
// phpMyAdmin and phpPgAdmin open on their own door, port 1924 of the panel's host name. Open asks the panel for
// a one-time pass and sends a new window to the door with it:
// - the window is opened at once, in the click itself (a browser lets a page open a window only there), as an empty
//   page, and its way back to this page is cut (opener) before anything is loaded into it;
// - then the pass is asked for; its address replaces the empty page, so the pass is used once and leaves no history
//   entry here; a refusal closes the empty window and is said beside the button;
// - a browser that blocked the window gets a link with the pass instead (valid for a minute).
// The port check asks the door, from this browser, without any cookie, whether port 1924 answers.
//
// Nothing here is on the page's first-load path: the databases screen loads it with its own parts.
//
// Veritabanı araçlarının kapısı, sayfa tarafı: pencere tıklamanın içinde boş açılır ve bu sayfaya dönüş yolu kesilir;
// sonra tek kullanımlık geçiş istenir ve pencere kapıya gönderilir. Engellenen pencerede bağlantı gösterilir.

export const DB_TOOLS_PORT = 1924;
export const DB_TOOLS_ENTER_PATH = '/.celikpanel/enter';
export const DB_TOOLS_PING_PATH = '/.celikpanel/ping';

/** What a browser window offers the opener (the parts used here). */
export interface ToolWindow {
    opener: unknown;
    closed?: boolean;
    close(): void;
    location: { replace(url: string): void };
}

export type DbToolOpenOutcome =
    | { kind: 'opened' }
    /** The browser blocked the new window: the pass's link, to be pressed within a minute. */
    | { kind: 'link'; url: string }
    /** The panel refused (its status, code, the reason it names and its message). */
    | { kind: 'refused'; status: number; code: string; reason: string; message: string }
    /** The panel's answer did not arrive or could not be read: nothing was opened. */
    | { kind: 'unanswered' };

export interface DbToolOpenDeps {
    open: (url: string, target: string) => ToolWindow | null;
    send: (url: string, init: RequestInit) => Promise<Response>;
    /** The panel page's own host name (location.hostname). */
    hostname: string;
}

/** The pass's address when it is the door's own on this host name, otherwise null. */
export function doorAddress(raw: unknown, hostname: string): string | null {
    if (typeof raw !== 'string') return null;
    let address: URL;
    try {
        address = new URL(raw);
    } catch {
        return null;
    }
    if (address.protocol !== 'https:' || address.hostname !== hostname || address.port !== String(DB_TOOLS_PORT)
        || address.pathname !== DB_TOOLS_ENTER_PATH || address.username || address.password || address.hash) return null;
    return address.href;
}

/**
 * Opens a tool. The empty window is opened synchronously, before the first await, so the browser counts it as the
 * click's own; its opener is cut at once.
 */
export async function openDatabaseTool(tool: string, deps: DbToolOpenDeps): Promise<DbToolOpenOutcome> {
    let win: ToolWindow | null = null;
    try {
        win = deps.open('', '_blank');
    } catch {
        win = null;
    }
    if (win) {
        try {
            win.opener = null;
        } catch {
            // A window whose opener cannot be cut is not used.
            try { win.close(); } catch { /* nothing more to do */ }
            win = null;
        }
    }
    const drop = () => {
        try { win?.close(); } catch { /* already closed */ }
    };
    let response: Response;
    try {
        response = await deps.send(`/api/v1/dbtools/${encodeURIComponent(tool)}/pass`, { method: 'POST' });
    } catch {
        drop();
        return { kind: 'unanswered' };
    }
    let body: unknown;
    try {
        body = await response.json();
    } catch {
        drop();
        return response.ok ? { kind: 'unanswered' } : { kind: 'refused', status: response.status, code: '', reason: '', message: '' };
    }
    const fields = (body && typeof body === 'object' ? body : {}) as { url?: unknown; code?: unknown; reason?: unknown; error?: unknown };
    if (!response.ok) {
        drop();
        return {
            kind: 'refused', status: response.status,
            code: typeof fields.code === 'string' ? fields.code : '',
            reason: typeof fields.reason === 'string' ? fields.reason : '',
            message: typeof fields.error === 'string' ? fields.error : '',
        };
    }
    const url = doorAddress(fields.url, deps.hostname);
    if (!url) {
        drop();
        return { kind: 'unanswered' };
    }
    if (win && !win.closed) {
        try {
            win.location.replace(url);
            return { kind: 'opened' };
        } catch {
            drop();
        }
    }
    return { kind: 'link', url };
}

export type DbToolsPortCheck =
    | { kind: 'answers' }
    | { kind: 'no_answer' }
    /** The check could not run: the panel is not open over HTTPS, or this page's policy or the browser blocked it. */
    | { kind: 'unknown'; why: 'not_https' | 'blocked' };

export interface DbToolsPortCheckDeps {
    send: (url: string, init: RequestInit) => Promise<Response>;
    protocol: string;
    hostname: string;
    /** document: a refused check (the page's policy) is told apart from a port that does not answer. */
    events?: { addEventListener(type: string, listener: (event: { blockedURI?: string }) => void): void; removeEventListener(type: string, listener: (event: { blockedURI?: string }) => void): void };
    timeoutMs?: number;
}

/** Asks the door from this browser, without cookies, whether port 1924 answers. Reads only. */
export async function checkDbToolsPort(deps: DbToolsPortCheckDeps): Promise<DbToolsPortCheck> {
    if (deps.protocol !== 'https:') return { kind: 'unknown', why: 'not_https' };
    const host = deps.hostname.includes(':') && !deps.hostname.startsWith('[') ? `[${deps.hostname}]` : deps.hostname;
    let blocked = false;
    const violation = (event: { blockedURI?: string }) => {
        if ((event.blockedURI ?? '').includes(`:${DB_TOOLS_PORT}`)) blocked = true;
    };
    deps.events?.addEventListener('securitypolicyviolation', violation);
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), deps.timeoutMs ?? 8000);
    try {
        const response = await deps.send(`https://${host}:${DB_TOOLS_PORT}${DB_TOOLS_PING_PATH}`, {
            method: 'GET', mode: 'cors', credentials: 'omit', cache: 'no-store', redirect: 'error', signal: controller.signal,
        });
        return response.status === 204 ? { kind: 'answers' } : { kind: 'no_answer' };
    } catch {
        return blocked ? { kind: 'unknown', why: 'blocked' } : { kind: 'no_answer' };
    } finally {
        clearTimeout(timer);
        deps.events?.removeEventListener('securitypolicyviolation', violation);
    }
}
