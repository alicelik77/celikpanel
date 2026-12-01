// Which PHP version webmail (Roundcube), phpMyAdmin and phpPgAdmin run on,
// and who uses each installed PHP-FPM version (alpha.104, owner decision of
// 2026-10-23). The Panel answers GET /api/v1/service/php-tools from the
// Agent's read-only binding read and its own site records; "unknown" means it
// could not be read now and nothing is claimed.
//
// Webmail, phpMyAdmin ve phpPgAdmin'in koştuğu PHP sürümü ve her kurulu PHP-FPM
// sürümünü kimin kullandığı. "unknown": şimdi okunamadı, hiçbir şey iddia edilmez.

import type { TranslationKey } from '../i18n/en';
import { answerWasLost } from './requestIdentity';

export type PHPToolName = 'webmail' | 'phpmyadmin' | 'phppgadmin';

export interface PHPToolState {
    tool: PHPToolName;
    service_id: string;
    installed: boolean;
    /** The bound version, or '' when nothing is bound yet. */
    version: string;
    /** The bound version's PHP-FPM socket exists now. */
    ready: boolean;
    version_installed: boolean;
    /** The tool's PHP extension packages are installed for its version
     *  (package presence, not proof PHP loads them). Absent from an older
     *  Panel: taken as present, nothing is claimed. */
    extensions_present: boolean;
    /** alpha.108: the version's PHP-FPM socket exists now (read on the host). */
    socket_ready: boolean;
    /** alpha.108: the PHP-FPM unit's state read now ("active", "failed", ...; '' unknown). */
    fpm_state: string;
    /** alpha.108: the last proof failed; proof_cause says why. */
    proof_failed: boolean;
    proof_cause: PHPToolCause | null;
    /** alpha.127, phpPgAdmin only: the PostgreSQL servers its configuration
     *  names against the clusters that run; null when not read. */
    pg_servers: PGToolServers | null;
}

/** alpha.127: one PostgreSQL server (its port, and the cluster's major when
 *  a cluster is on it). */
export interface PGToolServer { version: string; port: number; online: boolean }
export interface PGToolServers {
    state: 'aligned' | 'differs' | 'none_running' | 'unreadable';
    owner: 'package' | 'panel' | 'owner';
    config_path: string;
    configured: PGToolServer[];
    running: PGToolServer[];
}

function decodePGServers(value: unknown): PGToolServers | null {
    const v = value as Record<string, unknown> | null | undefined;
    if (!v || typeof v !== 'object' || !['aligned', 'differs', 'none_running', 'unreadable'].includes(String(v.state))
        || !['package', 'panel', 'owner'].includes(String(v.owner)) || typeof v.config_path !== 'string'
        || !Array.isArray(v.configured) || !Array.isArray(v.running)) return null;
    const servers = (list: unknown[]): PGToolServer[] | null => {
        const out: PGToolServer[] = [];
        for (const raw of list) {
            const s = raw as Record<string, unknown> | null;
            if (!s || typeof s !== 'object' || typeof s.port !== 'number' || !Number.isInteger(s.port)) return null;
            out.push({ version: typeof s.version === 'string' ? s.version : '', port: s.port, online: s.online === true });
        }
        return out;
    };
    const configured = servers(v.configured), running = servers(v.running);
    if (!configured || !running) return null;
    return { state: v.state as PGToolServers['state'], owner: v.owner as PGToolServers['owner'], config_path: v.config_path, configured, running };
}

/** alpha.108: a PHP tool move or check the server runs now. */
export interface PHPToolChange { kind: string; tool: string }

export interface PHPVersionUsage {
    version: string;
    sites: number;
    site_names: string[];
    tools: PHPToolName[];
}

export type PHPToolsInfo =
    | { state: 'read'; tools: PHPToolState[]; versions: PHPVersionUsage[]; changing: PHPToolChange | null }
    | { state: 'unknown' };

const TOOLS: ReadonlySet<string> = new Set(['webmail', 'phpmyadmin', 'phppgadmin']);
const VERSION = /^[0-9]{1,2}\.[0-9]{1,2}$/;
const strings = (value: unknown): value is string[] => Array.isArray(value) && value.every((item) => typeof item === 'string');

export const PHP_TOOL_SERVICE_ID: Record<PHPToolName, string> = { webmail: 'roundcube', phpmyadmin: 'phpmyadmin', phppgadmin: 'phppgadmin' };

export function phpToolForService(serviceId: string): PHPToolName | null {
    for (const [tool, id] of Object.entries(PHP_TOOL_SERVICE_ID)) if (id === serviceId) return tool as PHPToolName;
    return null;
}

export function decodePHPTools(value: unknown): PHPToolsInfo {
    if (!value || typeof value !== 'object') return { state: 'unknown' };
    const v = value as Record<string, unknown>;
    if (v.state !== 'read' || !Array.isArray(v.tools) || !Array.isArray(v.versions)) return { state: 'unknown' };
    const tools: PHPToolState[] = [];
    for (const raw of v.tools) {
        const t = raw as Record<string, unknown> | null;
        if (!t || typeof t !== 'object' || typeof t.tool !== 'string' || !TOOLS.has(t.tool) || typeof t.service_id !== 'string'
            || typeof t.installed !== 'boolean' || typeof t.version !== 'string' || (t.version !== '' && !VERSION.test(t.version))
            || typeof t.ready !== 'boolean' || typeof t.version_installed !== 'boolean') return { state: 'unknown' };
        // alpha.108: a Panel without the parts gives socket_ready = ready
        // (what "ready" meant then), so "not running" is never newly claimed.
        // Parçaları olmayan Panel'de socket_ready = ready.
        const socketReady = typeof t.socket_ready === 'boolean' ? t.socket_ready : t.ready;
        const proofFailed = t.proof_failed === true;
        tools.push({
            tool: t.tool as PHPToolName, service_id: t.service_id, installed: t.installed, version: t.version, ready: t.ready,
            version_installed: t.version_installed, extensions_present: t.extensions_present !== false,
            socket_ready: socketReady, fpm_state: typeof t.fpm_state === 'string' ? t.fpm_state : '',
            proof_failed: proofFailed, proof_cause: proofFailed ? decodePHPToolCause(t.proof_cause) : null,
            pg_servers: decodePGServers(t.pg_servers),
        });
    }
    const versions: PHPVersionUsage[] = [];
    for (const raw of v.versions) {
        const u = raw as Record<string, unknown> | null;
        if (!u || typeof u !== 'object' || typeof u.version !== 'string' || !VERSION.test(u.version) || typeof u.sites !== 'number'
            || !Number.isInteger(u.sites) || u.sites < 0 || !strings(u.site_names) || !strings(u.tools) || !u.tools.every((tool) => TOOLS.has(tool))) return { state: 'unknown' };
        versions.push({ version: u.version, sites: u.sites, site_names: u.site_names, tools: u.tools as PHPToolName[] });
    }
    const c = v.changing as Record<string, unknown> | null | undefined;
    const changing = c && typeof c === 'object' && typeof c.kind === 'string'
        ? { kind: c.kind, tool: typeof c.tool === 'string' ? c.tool : '' }
        : null;
    return { state: 'read', tools, versions, changing };
}

export async function readPHPTools(signal?: AbortSignal): Promise<PHPToolsInfo> {
    try {
        const response = await fetch('/api/v1/service/php-tools', { cache: 'no-store', ...(signal ? { signal } : {}) });
        if (!response.ok) return { state: 'unknown' };
        return decodePHPTools(await response.json());
    } catch {
        return { state: 'unknown' };
    }
}

// The failure of a move, as the Panel answers it (409 with these fields).
// Bir taşımanın başarısızlığı, Panel'in yanıtıyla.
export interface PHPToolMoveFailure {
    error: string;
    code: string;
    /** The cause alone, when the server gave it; else ''. */
    detail: string;
    tool: PHPToolName | '';
    version: string;
    previous: string;
    restored: boolean;
    mutation_applied: boolean;
    moved: PHPToolName[];
    not_attempted: PHPToolName[];
    /** The structured cause, translated on the screen; null when absent. */
    cause: PHPToolCause | null;
    /** alpha.108: the tool was already on that version; only the proof ran. */
    proof_only: boolean;
}

// Why a move failed, as the Agent says it (alpha.104 review): a kind the
// screen translates, with its facts. An unexpected kind is quoted.
// Taşımanın neden başarısız olduğu: ekranın çevirdiği tür ve olguları.
export interface PHPToolCause {
    kind: string;
    version: string;
    extensions: string[];
    status: number;
    running: string;
    detail: string;
}

const CAUSE_KINDS: ReadonlySet<string> = new Set([
    'missing_extensions', 'extensions_install_failed', 'wrong_version', 'no_answer', 'check_unreadable', 'asset_unreadable', 'http_status', 'served_as_file', 'tool_error',
    'not_tool_page', 'not_running', 'version_not_installed', 'tool_not_installed', 'unsupported', 'fpm_reload_failed',
    'config_owner_edited', 'config_prepare_failed', 'config_read_failed', 'config_write_failed', 'nginx_rejected', 'nginx_reload_failed',
    // S4 R1: the tool's own account and pool on that version.
    'own_account_failed',
    // Slice C2, first fix round: the database tools' local address not served by the server's own nginx;
    // the tools' local server refused CelikPanel's key (point 6).
    'tools_listener', 'key_refused',
]);

export function decodePHPToolCause(value: unknown): PHPToolCause | null {
    if (!value || typeof value !== 'object') return null;
    const v = value as Record<string, unknown>;
    if (typeof v.kind !== 'string' || v.kind === '') return null;
    return {
        kind: v.kind,
        version: typeof v.version === 'string' ? v.version : '',
        extensions: strings(v.extensions) ? v.extensions : [],
        status: typeof v.status === 'number' && Number.isInteger(v.status) ? v.status : 0,
        running: typeof v.running === 'string' ? v.running : '',
        detail: typeof v.detail === 'string' ? v.detail : '',
    };
}

type Translate = (key: TranslationKey, vars?: Record<string, string | number>) => string;

// The cause in the reader's language; a kind this screen does not know is
// quoted as the server said it, never guessed.
// Nedenin okurun dilinde söylenişi; bilinmeyen tür sunucunun sözüyle alıntılanır.
export function phpToolCauseText(t: Translate, cause: PHPToolCause | null, said: string): string {
    if (!cause || !CAUSE_KINDS.has(cause.kind)) {
        const words = cause?.detail || said;
        return words ? t('component.phpTool.cause.other', { detail: words }) : t('component.phpTool.failedUnknown');
    }
    const text = t(('component.phpTool.cause.' + cause.kind) as TranslationKey, {
        version: cause.version, extensions: cause.extensions.join(', '), status: cause.status, running: cause.running, detail: cause.detail,
    });
    // alpha.108: what answered, in the server's words, for the causes whose
    // sentence does not carry it (Boston's proof said only "did not answer
    // as itself"). / Yanıt verenin sunucunun sözüyle söylenişi.
    return cause.detail && SAID_KINDS.has(cause.kind) ? text + t('component.phpTool.cause.said', { detail: cause.detail }) : text;
}

const SAID_KINDS: ReadonlySet<string> = new Set(['no_answer', 'tool_error', 'not_tool_page', 'own_account_failed']);

export function decodePHPToolMoveFailure(value: unknown): PHPToolMoveFailure | null {
    if (!value || typeof value !== 'object') return null;
    const v = value as Record<string, unknown>;
    if (typeof v.error !== 'string' || typeof v.code !== 'string') return null;
    const tools = (raw: unknown): PHPToolName[] => (strings(raw) ? raw.filter((tool) => TOOLS.has(tool)) as PHPToolName[] : []);
    return {
        error: v.error,
        code: v.code,
        detail: typeof v.detail === 'string' ? v.detail : '',
        tool: typeof v.tool === 'string' && TOOLS.has(v.tool) ? v.tool as PHPToolName : '',
        version: typeof v.version === 'string' ? v.version : '',
        previous: typeof v.previous === 'string' ? v.previous : '',
        restored: v.restored === true,
        mutation_applied: v.mutation_applied === true,
        moved: tools(v.moved),
        not_attempted: tools(v.not_attempted),
        cause: decodePHPToolCause(v.cause),
        proof_only: v.proof_only === true,
    };
}

// The JSON body of an answer, or null when it has none: the caller then
// says the server's coded refusal through readApiError, never a guess.
// Bir yanıtın JSON gövdesi; yoksa null.
export async function answerBody(response: Response): Promise<unknown> {
    try {
        return await response.clone().json();
    } catch {
        return null;
    }
}

export type PHPToolMoveAnswer =
    | { kind: 'moved' }
    | { kind: 'refused'; failure: PHPToolMoveFailure | null }
    | { kind: 'lost' };

// Moves one tool to one installed PHP version (POST, request identity added
// by the one fetch interceptor). "lost": no answer arrived, so whether the
// move happened is not known.
// Bir aracı kurulu bir PHP sürümüne taşır; "lost": yanıt gelmedi.
export async function movePHPTool(tool: PHPToolName, version: string): Promise<PHPToolMoveAnswer> {
    let response: Response;
    try {
        response = await fetch('/api/v1/service/php-tools/bind', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ tool, version }),
        });
    } catch {
        return { kind: 'lost' };
    }
    // A gateway's own page in place of the Panel's answer (502/504 HTML,
    // after the one re-ask): whether the move happened is not known.
    // Panel'in yanıtı yerine geçidin kendi sayfası: taşımanın olup olmadığı bilinmez.
    if (answerWasLost(response)) return { kind: 'lost' };
    const body = await answerBody(response);
    if (response.ok && body && typeof body === 'object' && (body as { bound?: unknown }).bound === true) return { kind: 'moved' };
    return { kind: 'refused', failure: decodePHPToolMoveFailure(body) };
}

export type PHPToolProveAnswer =
    | { kind: 'proved'; version: string }
    | { kind: 'failed'; version: string; cause: PHPToolCause | null }
    | { kind: 'busy' }
    | { kind: 'refused'; failure: PHPToolMoveFailure | null }
    | { kind: 'lost' };

// "Check again" (alpha.108): asks the tool on the version it runs on; it
// moves nothing. "busy": another change runs, nothing was started. "lost":
// no answer arrived; the card reads the state instead of asking again.
// "Yeniden denetle": aracı çalıştığı sürümde sorar; hiçbir şeyi taşımaz.
export async function provePHPTool(tool: PHPToolName): Promise<PHPToolProveAnswer> {
    let response: Response;
    try {
        response = await fetch('/api/v1/service/php-tools/prove', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ tool }),
        });
    } catch {
        return { kind: 'lost' };
    }
    if (answerWasLost(response)) return { kind: 'lost' };
    const body = await answerBody(response) as Record<string, unknown> | null;
    if (response.ok && body && typeof body === 'object' && typeof body.proved === 'boolean') {
        const version = typeof body.version === 'string' ? body.version : '';
        return body.proved ? { kind: 'proved', version } : { kind: 'failed', version, cause: decodePHPToolCause(body.cause) };
    }
    if (body && typeof body === 'object' && (body.code === 'service_operation_busy' || body.code === 'server_setup_busy')) return { kind: 'busy' };
    return { kind: 'refused', failure: decodePHPToolMoveFailure(body) };
}
