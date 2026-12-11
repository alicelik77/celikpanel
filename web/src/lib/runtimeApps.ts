// Uploaded programs and Python apps (alpha.119, docs/RUNTIME-APPS.md): the
// shapes the domain's "Programs" tab and the administrator's offering read, the decoders that
// refuse an answer of another shape, and the guidance of every state the
// server names (D-024): which kind of problem it is and who acts. The words
// are runtime.state.<code> (the reason), .next and .resume in the
// "runtimeApps" screen part.
//
// Yüklenen programlar: alan adının "Programlar" sekmesinin ve yöneticinin
// sunma ekranının okuduğu biçimler, çözücüler ve sunucunun adlandırdığı her
// durumun türü ile kimin işlem yapacağı.

export interface RuntimeRisk {
    can_do: string[];
    blocked: string[];
    network: string[];
    remains: string[];
}

export interface RuntimeLimits {
    memory_mb: number;
    cpu_percent: number;
    tasks_max: number;
}

export interface RuntimeSandboxLevel {
    known: boolean;
    level?: 'full' | 'reduced';
    gaps: string[];
    /** The mail block file's D-031 state (lib/mailBlock.ts): the risk sheet's mail sentence follows it. */
    egress_file?: string;
    /** The host's notes (fix round 2, 11 Dec 2026): shown beside the gaps, never accepted, closing nothing. */
    notes?: string[];
    /** The name server the note resolver_in_block names, and the container manager the note container names. */
    resolver_in_block?: string;
    container?: string;
}

export interface RuntimeKindView {
    kind: string;
    implemented: boolean;
    offering_id: string;
    offered: boolean;
    refused_by?: string;
    grantor?: string;
    permission_granted: boolean;
    permission_refused_by?: string;
    held: boolean;
    risk: RuntimeRisk;
    limits: RuntimeLimits;
    accepted_level: 'full' | 'reduced';
    accepted_gaps: string[];
    /** The Python kind: the server's own Python. */
    python?: RuntimePython;
    /** D-049, the program kind: "compiles code while it runs" may be turned on; otherwise the layer and who opens it. */
    jit_granted?: boolean;
    jit_refused_by?: string;
    jit_grantor?: string;
}

/** The server's distribution Python as the Panel reports it. */
export interface RuntimePython {
    minor?: string;
    ready: boolean;
    detail?: string;
    /** Why it is not ready (siteruntime.PythonWhyCodes), worded by the screens (6 Dec 2026). */
    code?: string;
    packages?: string[];
    max_workers: number;
    source_builds: boolean;
}

/**
 * Why the server's Python is not ready, whole in the interface's language,
 * by the server's code (6 Dec 2026): the server's English detail is never
 * put inside another language's sentence. No code or an unknown one reads as
 * "could not be asked".
 */
export const PYTHON_WHY_CODES = ['os_unsupported', 'not_installed', 'other_python', 'binary_missing', 'venv_module', 'no_pins', 'unread'];

export function pythonWhy(code: string | undefined, t: (key: never) => string): string {
    const say = t as unknown as (key: string) => string;
    return say('runtime.python.why.' + (code && PYTHON_WHY_CODES.includes(code) ? code : 'unread'));
}

/** Installing "Python" under Components cures only these reasons; elsewhere no install action is offered. */
export function pythonInstallCures(code: string | undefined): boolean {
    return code === 'not_installed' || code === 'binary_missing' || code === 'venv_module';
}

/** A Python app's settings: wsgi (gunicorn) or asgi (uvicorn), module:callable, workers. */
export interface RuntimePythonSettings {
    server: 'wsgi' | 'asgi';
    callable: string;
    workers: number;
}

export interface RuntimeEnvEntry {
    key: string;
    /** Absent for a secret: a secret value is never sent back. */
    value?: string;
    secret: boolean;
}

export interface RuntimeAppStatus {
    unit_file: string;
    drop_ins?: string[];
    unit: { present: boolean; active: boolean; enabled: boolean };
    active_state?: string;
    sub_state?: string;
    result?: string;
    restarts?: number;
    start_limit_hit?: boolean;
    memory_mb?: number;
    oom_kills?: number;
    pids_max?: number;
    serving: boolean;
    exposed?: string[];
    squatted?: boolean;
    health: { checked: boolean; status?: number; ok: boolean; error?: string };
    entry_check?: { code: string; detail?: string; format?: string };
    level?: string;
    gaps?: string[];
    sandbox_proof?: { ok: boolean; code: string; detail?: string };
    env_keys?: string[];
    sandbox_generation?: number;
    /** D-049: the loaded unit's MemoryDenyWriteExecute ("yes" or "no"; absent when not loaded). */
    memory_deny_write_execute?: string;
    /** D-049: the unit file CelikPanel wrote leaves that line out on purpose (display only). */
    unit_write_execute?: boolean;
}

export type RuntimeAppState = 'created' | 'deploying' | 'running' | 'stopped' | 'failed' | 'removing';

export interface RuntimeApp {
    id: number;
    kind: string;
    entry: string;
    args: string[];
    health_path: string;
    port: number;
    state: RuntimeAppState;
    deployed: boolean;
    url: string;
    folder: string;
    upload_dir: string;
    unit: string;
    env: RuntimeEnvEntry[];
    /** The Python app's settings (absent for an uploaded program). */
    python?: RuntimePythonSettings;
    /** D-049: the program compiles code while it runs (its record). */
    jit?: boolean;
    /** "yes": the running unit follows the record; "no": it applies at the next Deploy; "owner": the server's owner put the restriction back with their own setting; "owner_off": the record is off and the server's owner turned the restriction off with their own setting (a Deploy with the setting off stops the program at its proof); absent: not known. */
    jit_applied?: 'yes' | 'no' | 'owner' | 'owner_off';
    status?: RuntimeAppStatus;
    status_unknown?: boolean;
    /** D-024 state codes, most blocking first. */
    states: string[];
    created_at: string;
    /**
     * 5 Dec 2026: the program became active less than its start wait ago and
     * does not listen yet. Not a problem: the tab says it is starting and
     * reads again by itself.
     */
    starting?: boolean;
    /** 6 Dec 2026: the site's address goes to this program now (its visitors get what it answers). */
    published?: boolean;
}

export type RuntimeClass = 'verified_failure' | 'prerequisite' | 'unknown';

export interface RuntimeOperation {
    id: string;
    app_id: number;
    kind: 'deploy' | 'remove';
    state: 'running' | 'succeeded' | 'failed';
    step: string;
    class?: RuntimeClass;
    reason?: string;
    message?: string;
    remove_files?: boolean;
    created_at: string;
    updated_at: string;
    /**
     * 6 Dec 2026, read by the server from a failed operation's message
     * (runtime_apps_words.go): our sentence's parameters (path, status,
     * package, rollback), and the part that is not our sentence with what it
     * is. The screen words the reason itself and never shows `message`.
     */
    vars?: Record<string, string>;
    output?: string;
    output_from?: 'system' | 'tool' | 'server';
}

export interface RuntimeAppsView {
    domain: string;
    suspended: boolean;
    has_site: boolean;
    project_type: string;
    certificate: boolean;
    disk_full: boolean;
    sandbox: RuntimeSandboxLevel;
    kinds: RuntimeKindView[];
    app: RuntimeApp | null;
    operation: RuntimeOperation | null;
    port_range: [number, number];
    /** alpha.127: the host's sandbox level is the last verified one; read again shortly. */
    rechecking?: boolean;
}

export interface RuntimeAdminKind {
    kind: string;
    offering_id: string;
    implemented: boolean;
    risk: RuntimeRisk;
    risk_digest: string;
    offered: boolean;
    offer_stale: boolean;
    held: boolean;
    held_reason?: string;
    limits: RuntimeLimits;
    accepted_level: 'full' | 'reduced';
    accepted_gaps: string[];
    level_gap: boolean;
    apps: number;
    running: number;
    /** The Python kind: the server's Python, whether source builds are allowed, and the summary that allows them. */
    python?: RuntimePython;
    source_builds?: boolean;
    risk_source_builds?: RuntimeRisk;
    risk_digest_source_builds?: string;
}

export interface RuntimeAdminView {
    kinds: RuntimeAdminKind[];
    sandbox: RuntimeSandboxLevel;
    port_range: [number, number];
}

const isObject = (raw: unknown): raw is Record<string, unknown> => !!raw && typeof raw === 'object' && !Array.isArray(raw);
const isSandbox = (raw: unknown): raw is RuntimeSandboxLevel => isObject(raw) && typeof raw.known === 'boolean' && Array.isArray(raw.gaps);

function decodeApp(raw: unknown): RuntimeApp | null {
    if (raw === null) return null;
    if (!isObject(raw) || typeof raw.id !== 'number' || typeof raw.entry !== 'string' || !Array.isArray(raw.args)
        || !Array.isArray(raw.env) || !Array.isArray(raw.states) || typeof raw.state !== 'string') {
        throw new Error('shape');
    }
    return raw as unknown as RuntimeApp;
}

function decodeOperation(raw: unknown): RuntimeOperation | null {
    if (raw === null || raw === undefined) return null;
    if (!isObject(raw) || typeof raw.id !== 'string' || typeof raw.state !== 'string' || typeof raw.step !== 'string') throw new Error('shape');
    return raw as unknown as RuntimeOperation;
}

/** The domain's view; an answer of another shape is "unknown", never a default. */
export function decodeRuntimeApps(raw: unknown): RuntimeAppsView {
    if (!isObject(raw) || typeof raw.domain !== 'string' || !Array.isArray(raw.kinds) || !isSandbox(raw.sandbox)
        || typeof raw.has_site !== 'boolean' || !('app' in raw)) {
        throw new Error('shape');
    }
    return { ...(raw as unknown as RuntimeAppsView), app: decodeApp(raw.app), operation: decodeOperation(raw.operation) };
}

export function decodeRuntimeAdmin(raw: unknown): RuntimeAdminView {
    if (!isObject(raw) || !Array.isArray(raw.kinds) || !isSandbox(raw.sandbox)) throw new Error('shape');
    return raw as unknown as RuntimeAdminView;
}

/** The `{state}` answer of start, stop and restart, and `{lines}` of the log. */
export function decodeLogLines(raw: unknown): string[] {
    const lines = (raw as { lines?: unknown } | null)?.lines;
    if (lines === null) return [];
    if (!Array.isArray(lines)) throw new Error('shape');
    return lines.filter((line): line is string => typeof line === 'string');
}

// ---- guidance (D-024) ---------------------------------------------------------

/** Who acts on a state: the words are runtime.who.<who>. */
export type RuntimeWho = 'you' | 'administrator' | 'grantor' | 'youThenAdministrator' | 'nobody';

/**
 * Every state code the server can put in `app.states`, in the server's order
 * (most blocking first), with the kind of problem and who acts. A verified
 * failure was seen on the server; a prerequisite is something that has to be
 * done first; unknown is a result nobody could check.
 */
export const RUNTIME_STATE_GUIDANCE: Record<string, { class: RuntimeClass; who: RuntimeWho }> = {
    agent_unreachable: { class: 'unknown', who: 'youThenAdministrator' },
    suspended: { class: 'prerequisite', who: 'grantor' },
    held: { class: 'prerequisite', who: 'administrator' },
    // The server-wide offer is closed (stale or withdrawn): only the
    // administrator acts. When the plan leaves uploaded programs out instead,
    // the screen names that plan's grantor (DomainRuntimeApps Guidance).
    not_offered: { class: 'prerequisite', who: 'administrator' },
    sandbox_reduced: { class: 'prerequisite', who: 'administrator' },
    no_certificate: { class: 'prerequisite', who: 'you' },
    disk_full: { class: 'prerequisite', who: 'you' },
    entry_missing: { class: 'prerequisite', who: 'you' },
    entry_not_executable: { class: 'prerequisite', who: 'you' },
    entry_link: { class: 'prerequisite', who: 'you' },
    entry_not_regular: { class: 'prerequisite', who: 'you' },
    entry_not_owned: { class: 'prerequisite', who: 'youThenAdministrator' },
    entry_setid: { class: 'prerequisite', who: 'you' },
    entry_writable: { class: 'prerequisite', who: 'you' },
    entry_unknown_format: { class: 'prerequisite', who: 'you' },
    entry_wrong_arch: { class: 'prerequisite', who: 'you' },
    entry_interpreter: { class: 'prerequisite', who: 'you' },
    app_folder_not_owned: { class: 'prerequisite', who: 'administrator' },
    app_folder_not_real: { class: 'prerequisite', who: 'you' },
    entry_unreadable: { class: 'unknown', who: 'youThenAdministrator' },
    restart_loop: { class: 'verified_failure', who: 'you' },
    oom: { class: 'verified_failure', who: 'you' },
    listens_elsewhere: { class: 'verified_failure', who: 'you' },
    port_taken: { class: 'verified_failure', who: 'administrator' },
    not_listening: { class: 'verified_failure', who: 'you' },
    health_failing: { class: 'verified_failure', who: 'you' },
    // Python apps (siteruntime.PythonStateCodes).
    runtime_missing: { class: 'prerequisite', who: 'administrator' },
    src_missing: { class: 'prerequisite', who: 'you' },
    venv_missing: { class: 'prerequisite', who: 'you' },
    requirements_refused: { class: 'prerequisite', who: 'you' },
    wheel_unavailable: { class: 'verified_failure', who: 'you' },
    build_failed: { class: 'verified_failure', who: 'you' },
    pypi_unreachable: { class: 'unknown', who: 'youThenAdministrator' },
};

export const RUNTIME_STATE_CODES = Object.keys(RUNTIME_STATE_GUIDANCE);

/**
 * Failure reasons of an operation that are not state codes; each has
 * runtime.reason.<code>. A reason that is also a state code is shown with
 * that state's guidance (reason, who acts, next action, how it resumes).
 */
export const RUNTIME_OPERATION_REASONS = [
    'env_edited',
    'entry_invalid', 'entry_unreadable', 'unit_edited', 'unit_render', 'unit_write', 'unit_dir', 'unit_copy',
    'unit_remove', 'unit_missing', 'env_remove', 'env_file', 'sandbox_egress', 'sandbox_helper', 'sandbox_proof', 'site_folder',
    'site_account', 'build_mismatch', 'systemctl', 'start_failed', 'publish', 'unpublish', 'files', 'verify',
    'app_missing', 'invalid_request', 'build_files', 'build_record',
    // R4a: the app's own port could not be put in the reach table.
    'reach_entry',
    // D-049: the deploy operation's own check of "compiles code while it runs",
    // and that check when CelikPanel could not read its own records.
    'jit_not_granted', 'gate_unread',
] as const;

export const RUNTIME_STEPS = ['validate', 'build', 'render', 'restart', 'proof', 'health', 'publish', 'done', 'unpublish', 'remove'] as const;

/** What a site's visitors get now (runtime.visitors.<key>). */
export type RuntimeVisitorsKey = 'before' | 'answer' | 'down' | 'rollback';

// The program does not answer at its port (stopped, failed, or not
// listening): the web server answers the site's visitors with its own error
// page (the site's proxy, nginx_generator.go; no custom pages for programs).
const NOT_ANSWERING = new Set(['restart_loop', 'listens_elsewhere', 'not_listening', 'start_failed', 'sandbox_proof']);
// A deploy that stopped here changed nothing that runs (runtime_apps_run.go:
// the unit is restarted only at "restart").
const BEFORE_RESTART = new Set(['validate', 'build', 'render']);

/**
 * What the visitors of the site get now, where a problem (a state, or the
 * last deploy's failure with the same code) changes it (6 Dec 2026, the owner:
 * a deploy again whose site already answered with the program's HTTP 503 said
 * "the site was not switched to it"). Told from the server's facts only: the
 * site points to the program (`published`), the failed step, the health
 * status read, whether the program runs. null where nothing true can be said.
 */
export function runtimeVisitors(code: string, app: RuntimeApp, op?: RuntimeOperation | null): { key: RuntimeVisitorsKey; status?: string } | null {
    const failed = op && op.kind === 'deploy' && op.state === 'failed' && op.reason === code ? op : null;
    // A deploy that did not reach "publish" (the site was never switched to
    // the program), or that stopped before the program was restarted:
    // visitors get what they got before.
    if (failed && (!app.published || BEFORE_RESTART.has(failed.step) || (failed.step === 'restart' && failed.class === 'prerequisite'))) return { key: 'before' };
    if (!app.published || app.starting) return null;
    if (failed?.vars?.rollback === 'restarted') return { key: 'rollback' };
    const health = app.status?.health;
    if (code === 'health_failing') {
        // The state read with the health check, or, where this read did not
        // ask (the reads while a deploy runs), the failed deploy's own status.
        const now = app.states.includes(code) ? String(health?.status || '') : failed && !health?.checked ? failed.vars?.status ?? '' : null;
        if (now === null) return null;
        return now ? { key: 'answer', status: now } : { key: 'down' };
    }
    if (!NOT_ANSWERING.has(code)) return null;
    const stopped = app.status?.unit.active === false;
    return app.states.includes(code) || ((failed || code === 'start_failed') && stopped) ? { key: 'down' } : null;
}

/** Why a requirements.txt line was refused (siteruntime.ReqRefusalCodes; runtime.req.<code>). */
export const RUNTIME_REQ_CODES = [
    'editable', 'vcs', 'url', 'path', 'index_url', 'extra_index_url', 'trusted_host', 'find_links', 'constraint_outside',
    'nested_outside', 'nested_missing', 'option', 'syntax', 'too_large', 'nested_too_deep',
] as const;

/**
 * The server's words of a refused requirements line, "<file>:<line> <code>:
 * <text>", read back into its parts; null when the message has another shape.
 */
export function parseRequirementsRefusal(message: string | undefined): { file: string; line: number; code: string; text: string } | null {
    const m = /^(\S+):(\d+) ([a-z_]+): (.*)$/s.exec(message ?? '');
    if (!m || !(RUNTIME_REQ_CODES as readonly string[]).includes(m[3])) return null;
    return { file: m[1], line: Number(m[2]), code: m[3], text: m[4] };
}

/** The risk codes the server sends (runtime.risk.<code>). */
export const RUNTIME_RISK_CODES: Record<keyof RuntimeRisk, readonly string[]> = {
    can_do: ['any_code', 'own_folder', 'own_port', 'inside_services', 'own_outbound', 'pypi_packages'],
    blocked: ['other_sites', 'panel_files', 'privileges', 'mail_ports', 'metadata', 'other_listen', 'system_interpreters'],
    network: ['https_only', 'outbound_open'],
    remains: ['outbound_abuse', 'mail_apis', 'cpu_memory_share', 'reduced_level', 'customer_code', 'jit_memory', 'pypi_third_party', 'interpreter_exec', 'source_builds'],
};

/** The refusal reasons of code RUNTIME_APP (err.RUNTIME_APP.<reason>). */
export const RUNTIME_REFUSAL_REASONS = [
    'env_edited',
    'no_site', 'suspended', 'held', 'kind_unavailable', 'agent_unreachable', 'sandbox_reduced', 'entry_invalid',
    'args_invalid', 'health_path_invalid', 'site_type', 'site_features', 'already_created', 'port_taken',
    'not_created', 'busy', 'no_certificate', 'not_deployed', 'env_values', 'logs_unavailable', 'confirm_files',
    'app_created', 'unit_missing', 'systemctl', 'env_file', 'invalid_request', 'risk_changed', 'limits', 'hold_reason',
    'runtime_missing', 'python_settings', 'python_moved',
    // D-049: "compiles code while it runs".
    'jit_not_granted', 'jit_kind', 'jit_create_not_granted', 'jit_settings_not_granted',
    // A settings save whose setting changed since it was read writes nothing.
    'settings_changed',
] as const;

/**
 * Refusals whose server sentence carries the one detail that matters (which
 * argument, which key, what systemd said): the screen shows it beside its
 * own words. runtime_missing is not one (6 Dec 2026): its English reason
 * stood inside the Turkish screen; the tab says why by the server's code.
 */
export const RUNTIME_DETAIL_REASONS: ReadonlySet<string> = new Set([
    'entry_invalid', 'args_invalid', 'env_values', 'site_features', 'unit_missing', 'systemctl', 'env_file', 'invalid_request',
    'python_settings', 'python_moved',
]);

/** Environment keys CelikPanel or the sandbox sets; the server refuses them. */
export const RUNTIME_REFUSED_ENV_KEYS = ['PATH', 'HOME', 'PORT', 'HOST', 'USER', 'LOGNAME', 'SHELL', 'PYTHONPATH', 'PYTHONHOME', 'PYTHONSTARTUP'];
export const RUNTIME_REFUSED_ENV_PREFIXES = ['LD_', 'CELIKPANEL_', 'SYSTEMD_'];
const ENV_KEY = /^[A-Z][A-Z0-9_]{0,63}$/;
const ARG = /^(?:[A-Za-z0-9._@:/+=,-]|\{port\})+$/;
const ENTRY = /^[A-Za-z0-9_][A-Za-z0-9._-]{0,63}(\/[A-Za-z0-9_][A-Za-z0-9._-]{0,63}){0,3}$/;
const HEALTH = /^\/[A-Za-z0-9._~/-]*$/;

/** Why the screen would not send a key ('' = fine); the server decides. */
export function envKeyProblem(key: string): '' | 'format' | 'reserved' {
    if (!ENV_KEY.test(key)) return 'format';
    if (RUNTIME_REFUSED_ENV_KEYS.includes(key) || RUNTIME_REFUSED_ENV_PREFIXES.some((prefix) => key.startsWith(prefix))) return 'reserved';
    return '';
}

/** The argument tokens of a text field, one per line; empty lines dropped. */
export function argsFromText(text: string): string[] {
    return text.split('\n').map((line) => line.trim()).filter((line) => line !== '');
}

export const argsValid = (args: string[]): boolean => args.length <= 32 && args.every((arg) => arg.length <= 256 && ARG.test(arg));
export const entryValid = (entry: string): boolean => ENTRY.test(entry.trim().replace(/^bin\//, '')) && !entry.split('/').some((part) => part.startsWith('..'));
export const healthPathValid = (path: string): boolean => path === '' || HEALTH.test(path);

const CALLABLE = /^[A-Za-z_][A-Za-z0-9_]{0,63}(\.[A-Za-z_][A-Za-z0-9_]{0,63}){0,7}:[A-Za-z_][A-Za-z0-9_]{0,63}$/;
/** "module:callable" as siteruntime.ValidCallable reads it; the server decides. */
export const callableValid = (callable: string): boolean => CALLABLE.test(callable.trim());
/** The workers a memory limit allows: one per 128 MB, 1 to 8 (siteruntime.MaxWorkers). */
export const maxWorkers = (memoryMB: number): number => Math.min(8, Math.max(1, Math.floor(memoryMB / 128)));

// ---- "Paste several" in the Environment window (5 Dec 2026) -----------------
//
// The owner, entering thirteen values one by one: "giriş şekli çok kötü".
// Lines of NAME=value as a .env file holds them, read into rows the window
// adds or replaces. Nothing is sent from here: the window saves only on Save,
// under the same rules as a typed row, and the server decides.
// Ortam penceresinde "Birkaç tane yapıştır": .env biçimindeki AD=değer
// satırları; hiçbir şey buradan gönderilmez, pencere yalnız Kaydet ile kaydeder.

/** A pasted line that can be used: its 1-based line number, name and value. */
export interface EnvPasteEntry {
    line: number;
    key: string;
    value: string;
}

/**
 * A pasted line that is not added, and why: no "=", a name the rules refuse
 * (format, reserved), a value that is not one line of 1 to 4096 characters,
 * or a name given again on a later line (the later line is used); the window
 * adds 'limit' for a line past the list's size. The key is '' when the line
 * has no "=". A value is never kept here.
 */
export interface EnvPasteProblem {
    line: number;
    why: 'no_equals' | 'format' | 'reserved' | 'value' | 'twice' | 'limit';
    key: string;
}

/** The value rule of a typed row: one line of 1 to 4096 characters. */
export const envValueUsable = (value: string): boolean => value !== '' && value.length <= 4096 && !/[\u0000-\u001f\u007f]/.test(value);

/**
 * Reads pasted text the way a .env file is written: CRLF, LF or CR line ends;
 * blank lines and lines starting with # are skipped; "export " at a line's
 * start is dropped; the name is what stands before the FIRST "=", the value
 * everything after it (spaces around it trimmed), with one pair of
 * surrounding quotes (" or ') removed.
 */
export function parseEnvPaste(text: string): { entries: EnvPasteEntry[]; problems: EnvPasteProblem[] } {
    const read: EnvPasteEntry[] = [];
    const problems: EnvPasteProblem[] = [];
    text.split(/\r\n|\n|\r/).forEach((raw, index) => {
        const line = index + 1;
        let body = raw.trim();
        if (body === '' || body.startsWith('#')) return;
        body = body.replace(/^export\s+/, '');
        const equals = body.indexOf('=');
        if (equals < 0) {
            problems.push({ line, why: 'no_equals', key: '' });
            return;
        }
        const key = body.slice(0, equals).trim();
        let value = body.slice(equals + 1).trim();
        if (value.length >= 2 && (value[0] === '"' || value[0] === "'") && value[value.length - 1] === value[0]) value = value.slice(1, -1);
        const why = envKeyProblem(key);
        if (why) {
            problems.push({ line, why, key });
            return;
        }
        if (!envValueUsable(value)) {
            problems.push({ line, why: 'value', key });
            return;
        }
        read.push({ line, key, value });
    });
    // A name given twice: the later line is used, the earlier one is named.
    const entries = read.filter((entry, i) => {
        const later = read.slice(i + 1).some((other) => other.key === entry.key);
        if (later) problems.push({ line: entry.line, why: 'twice', key: entry.key });
        return !later;
    });
    problems.sort((a, b) => a.line - b.line);
    return { entries, problems };
}

/**
 * Whether a pasted value is ticked "Secret" by itself: its name contains
 * PASSWORD, SECRET, TOKEN or KEY, or the value is an address with a password
 * in it (scheme://user:password@…). The person can untick it before Save.
 */
export function envLooksSecret(key: string, value: string): boolean {
    return /PASSWORD|SECRET|TOKEN|KEY/.test(key) || /^[A-Za-z][A-Za-z0-9+.-]*:\/\/[^/?#@\s:]*:[^@\s]+@/.test(value);
}
