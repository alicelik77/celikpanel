import { setupPurposes, type ServerSetupCheck, type SetupPurpose } from './serverSetup';
import { decodeServerWords, type ServerWords } from './serverWords';

export interface SetupPlanStep { id: string; kind: 'infrastructure_dns' | 'access_dns' | 'dns' | 'dns_publisher' | 'dns_readiness' | 'service' | 'runtime' | 'mail_profile' | 'mail_enrollment' | 'mail_dns' | 'peer_join' | 'peer_names' | 'firewall' | 'panel_certificate' | 'mail_certificate' | 'main_site' | 'database_tool' | 'verify'; target: string; qualifier?: string }
export interface SetupInfrastructureDNSPlan {
    zone: string; existing_zone_id?: number; expected_digest: string;
    records: { name: string; type: string; content: string; ttl: number; action: 'add' | 'keep' }[];
}
export interface ServerSetupPlan {
    id: string; version: number; revision: number; purpose: SetupPurpose;
    steps: SetupPlanStep[]; blockers: string[]; can_start: boolean;
    tcp_ports: number[]; udp_ports: number[]; preserve_ssh: boolean;
    persist_firewall: boolean; hostname_change?: string; contact_email: string;
    infrastructure_dns?: SetupInfrastructureDNSPlan;
    server_ip?: string;
    components?: { id: string; selected: boolean; required: boolean; installed: boolean }[];
    remote_dns_connection?: { id: string; endpoint: string; nameservers: string[] };
    // Distribution point updates of installed packages the component installs
    // would also bring; the setup confirmation covers them (Beta-1 fix).
    package_updates?: { package: string; from?: string; to?: string }[];
    package_updates_state?: 'known' | 'unknown';
    // Why the list is unread when an earlier installation was cut off (packageRepairNote).
    package_repair?: unknown;
    // The stored list's digest; the start sends it back (the list the page showed).
    package_updates_digest?: string;
    // alpha.114: 'mail' for a mail-only extension (mail steps only).
    scope?: 'mail';
}
export interface ServerSetupExecution {
    id: string; request_id: string; plan_id: string;
    status: 'running' | 'waiting' | 'failed' | 'succeeded'; phase: string;
    steps: (SetupPlanStep & { status: 'pending' | 'running' | 'failed' | 'succeeded'; main_site?: SetupMainSiteOutcome; database_tool?: unknown; antivirus?: unknown })[];
    error?: SetupExecutionError; panel_url?: string; checks?: ServerSetupCheck[];
    context?: SetupExecutionContext;
    // The run succeeded and belongs to a completed setup that is now being
    // extended (server answer, set18 D1): it is not the current operation.
    // Genisletilen tamamlanmis kurulumun calismasi; guncel islem degildir.
    superseded?: boolean;
}
// What the main-domain website step came to (alpha.114); never fails setup.
export interface SetupMainSiteOutcome {
    domain: string; domain_id?: number;
    site: 'created' | 'existed' | 'failed';
    certificate: 'issued' | 'active' | 'waiting_owner' | 'pending' | 'not_requested';
    code?: string; reason?: string; message?: string;
}
export function decodeSetupMainSiteOutcome(value: unknown): SetupMainSiteOutcome | null {
    if (!isRecord(value) || typeof value.domain !== 'string' || value.domain.length > 253
        || !['created', 'existed', 'failed'].includes(String(value.site))
        || !['issued', 'active', 'waiting_owner', 'pending', 'not_requested'].includes(String(value.certificate))
        || (value.domain_id !== undefined && !Number.isSafeInteger(value.domain_id))
        || ['code', 'reason', 'message'].some(key => value[key] !== undefined && (typeof value[key] !== 'string' || (value[key] as string).length > 400))) return null;
    return value as unknown as SetupMainSiteOutcome;
}
// The outcome of the main-domain website step of a run, when it has one.
export function setupMainSiteOutcome(execution: ServerSetupExecution | null | undefined): SetupMainSiteOutcome | null {
    const step = execution?.steps.find(item => item.kind === 'main_site' && item.status === 'succeeded');
    return step ? decodeSetupMainSiteOutcome(step.main_site) : null;
}
// What the database tool's turn-on step came to (slice S4, a new server only); never fails setup. Off carries the
// panel's sentence (why, and the action) in every language it offers. Unknown: the step ended with an error and nothing shows
// whether the tool was turned on (never said as off; 14 December 2026).
// The antivirus of a setup with mail could not be installed (23 Dec 2026): mail works, unscanned.
export function setupAntivirusLeftOut(execution: ServerSetupExecution | null | undefined): boolean {
    return !!execution?.steps.some(item => item.kind === 'service' && isRecord(item.antivirus) && item.antivirus.state === 'failed');
}
export interface SetupDatabaseToolOutcome { state: 'on' | 'off' | 'unknown'; listening: boolean; code?: string; words?: ServerWords }
export function setupDatabaseToolOutcome(execution: ServerSetupExecution | null | undefined): SetupDatabaseToolOutcome | null {
    const value = execution?.steps.find(item => item.kind === 'database_tool' && item.status === 'succeeded')?.database_tool;
    if (!isRecord(value) || !['on', 'off', 'unknown'].includes(String(value.state))) return null;
    const words = decodeServerWords(value.words);
    const said = words && Object.values(words).every(sentence => sentence.length <= 600) ? words : undefined;
    return { state: value.state as SetupDatabaseToolOutcome['state'], listening: value.listening === true, ...(typeof value.code === 'string' ? { code: value.code.slice(0, 64) } : {}), ...(said ? { words: said } : {}) };
}
// component/step/detail are optional install-failure guidance; detail is one
// bounded, redacted host line. reason is the typed cause of HOST_MUTATION_BUSY.
export interface SetupExecutionError { code: string; message: string; component?: string; step?: string; detail?: string; reason?: string; repair_command?: string }
export interface SetupExecutionContext {
    dns_mode: 'local' | 'external' | 'existing'; dns_role: 'primary' | 'secondary' | '';
    dns_engine: string; local_nameserver: string; local_ip: string; peer_nameserver: string; peer_ip: string;
    panel_domain: string; mail_hostname: string; dns_hosting_management: string;
    access_dns_ip?: string; infrastructure_dns?: SetupInfrastructureDNSPlan;
    /** The main DNS server's panel name a joined backup publishes to (alpha.114). */
    dns_publisher_host?: string;
    /** On a DNS secondary whose public DNS check waits (2026-10-16): whether this
     *  server can ask the primary for the record, and what that request got. */
    peer_host_record?: SetupPeerHostRecord;
    /** Bag 1: 'standalone' when one server keeps its own DNS; then there is no peer and
     *  second_nameserver (ns2) also points to this server. */
    dns_topology?: 'standalone';
    second_nameserver?: string;
}
export interface SetupPeerHostRecord {
    channel: boolean;
    outcome?: { status: 'applied' | 'refused' | 'unknown' | 'unsupported' | 'none'; code?: string; result?: string; zone?: string; name: string; content: string };
}
// An additive field that is not the contract is dropped on its own; the rest of
// the context stays. Ek alan sozlesme degilse yalniz o alan dusurulur.
function decodePeerHostRecord(value: unknown): SetupPeerHostRecord | undefined {
    if (!isRecord(value) || typeof value.channel !== 'boolean') return undefined;
    const outcome = value.outcome;
    if (outcome === undefined) return { channel: value.channel };
    if (!isRecord(outcome) || !['applied', 'refused', 'unknown', 'unsupported', 'none'].includes(String(outcome.status))
        || typeof outcome.name !== 'string' || typeof outcome.content !== 'string'
        || ['code', 'result', 'zone'].some(key => outcome[key] !== undefined && (typeof outcome[key] !== 'string' || (outcome[key] as string).length > 253))) return { channel: value.channel };
    return { channel: value.channel, outcome: {
        status: outcome.status as NonNullable<SetupPeerHostRecord['outcome']>['status'], name: outcome.name, content: outcome.content,
        ...(outcome.code ? { code: outcome.code as string } : {}), ...(outcome.result ? { result: outcome.result as string } : {}), ...(outcome.zone ? { zone: outcome.zone as string } : {}),
    } };
}
// mail_dns since alpha.112; peer_join and peer_names since alpha.114.
// main_site since alpha.114 (the main domain's website at setup); database_tool since slice S4 (a new server's
// database tool, turned on after its engine).
const kinds = ['infrastructure_dns', 'access_dns', 'dns', 'dns_publisher', 'dns_readiness', 'service', 'runtime', 'mail_profile', 'mail_enrollment', 'mail_dns', 'peer_join', 'peer_names', 'firewall', 'panel_certificate', 'mail_certificate', 'main_site', 'database_tool', 'verify'];
const isRecord = (value: unknown): value is Record<string, unknown> => !!value && typeof value === 'object' && !Array.isArray(value);
const identity = (value: unknown): value is string => typeof value === 'string' && /^[a-f0-9]{32}$/.test(value);
function isStep(value: unknown): value is SetupPlanStep {
    return isRecord(value) && typeof value.id === 'string' && value.id !== ''
        && kinds.includes(String(value.kind)) && typeof value.target === 'string'
        && (value.qualifier === undefined || typeof value.qualifier === 'string');
}
function isInfrastructureDNSPlan(value: unknown): value is SetupInfrastructureDNSPlan {
    return isRecord(value) && typeof value.zone === 'string' && value.zone.length > 0 && value.zone.length <= 253
        && (value.existing_zone_id === undefined || (Number.isSafeInteger(value.existing_zone_id) && (value.existing_zone_id as number) > 0))
        && typeof value.expected_digest === 'string' && value.expected_digest.length <= 128
        // The setup's own records plus, since alpha.112, the imported and mail
        // records of the main domain (at most 64 imports).
        && Array.isArray(value.records) && value.records.length > 0 && value.records.length <= 128
        && value.records.every(item => isRecord(item) && typeof item.name === 'string' && item.name.length <= 253
            && typeof item.type === 'string' && ['SOA', 'NS', 'A', 'AAAA', 'CNAME', 'MX', 'TXT', 'CAA'].includes(item.type)
            && typeof item.content === 'string' && item.content.length <= 8192
            && Number.isSafeInteger(item.ttl) && (item.ttl as number) >= 0 && (item.ttl as number) <= 2147483647
            && ['add', 'keep'].includes(String(item.action)));
}
export function decodeSetupPlan(value: unknown, revision: number): ServerSetupPlan | null {
    if (!isRecord(value) || !identity(value.id) || value.version !== 1 || value.revision !== revision
        || !setupPurposes.includes(value.purpose as SetupPurpose) || !Array.isArray(value.steps) || !value.steps.every(isStep)
        || !Array.isArray(value.blockers) || !value.blockers.every(code => typeof code === 'string')
        || typeof value.can_start !== 'boolean' || (value.can_start && value.blockers.length > 0)
        || !Array.isArray(value.tcp_ports) || !Array.isArray(value.udp_ports)
        || [...value.tcp_ports, ...value.udp_ports].some(port => !Number.isInteger(port) || port < 1 || port > 65535)
        || value.preserve_ssh !== true || value.persist_firewall !== true
        || typeof value.contact_email !== 'string'
        || (value.remote_dns_connection !== undefined && (!isRecord(value.remote_dns_connection) || !identity(value.remote_dns_connection.id) || typeof value.remote_dns_connection.endpoint !== 'string' || !Array.isArray(value.remote_dns_connection.nameservers) || value.remote_dns_connection.nameservers.some(name => typeof name !== 'string')))
        || (value.hostname_change !== undefined && typeof value.hostname_change !== 'string')) return null;
    if (value.server_ip !== undefined && (typeof value.server_ip !== 'string' || value.server_ip.length > 64)) return null;
    if (value.infrastructure_dns !== undefined && !isInfrastructureDNSPlan(value.infrastructure_dns)) return null;
    if (value.components !== undefined && (!Array.isArray(value.components) || value.components.length > 80
        || value.components.some(item => !isRecord(item) || typeof item.id !== 'string' || typeof item.selected !== 'boolean' || typeof item.required !== 'boolean' || typeof item.installed !== 'boolean'))) return null;
    if (value.package_updates !== undefined && (!Array.isArray(value.package_updates) || value.package_updates.length > 400
        || value.package_updates.some(item => !isRecord(item) || typeof item.package !== 'string' || item.package.length > 128
            || (item.from !== undefined && typeof item.from !== 'string') || (item.to !== undefined && typeof item.to !== 'string')))) return null;
    if (value.package_updates_state !== undefined && !['known', 'unknown'].includes(String(value.package_updates_state))) return null;
    return value as unknown as ServerSetupPlan;
}
export function decodeSetupExecution(value: unknown, marker?: SetupStartMarker | null): ServerSetupExecution | null {
    if (!isRecord(value) || !identity(value.id) || !identity(value.request_id) || !identity(value.plan_id)
        || !['running', 'waiting', 'failed', 'succeeded'].includes(String(value.status))
        || typeof value.phase !== 'string' || !Array.isArray(value.steps)
        || !value.steps.every(step => isStep(step) && isRecord(step) && ['pending', 'running', 'failed', 'succeeded'].includes(String(step.status)))
        || (marker && (value.request_id !== marker.request_id || value.plan_id !== marker.plan_id))
        || (value.error !== undefined && (!isRecord(value.error) || typeof value.error.code !== 'string' || typeof value.error.message !== 'string'))
        || (value.checks !== undefined && (!Array.isArray(value.checks) || value.checks.some(check => !isRecord(check) || typeof check.id !== 'string' || !['ready', 'action_required', 'unknown'].includes(String(check.state)) || typeof check.code !== 'string')))
        || (value.panel_url !== undefined && typeof value.panel_url !== 'string')) return null;
    // Invalid optional metadata must not hide the durable execution.
    // Gecersiz istege bagli bilgi kalici islemi gizlememelidir.
    if (isRecord(value.error)) {
        const error = value.error;
        const optional = (key: string, limit: number) => error[key] === undefined || (typeof error[key] === 'string' && (error[key] as string).length <= limit);
        if (!optional('component', 64) || !optional('step', 32) || !optional('detail', 400) || !optional('reason', 64) || !optional('repair_command', 4096)) {
            const { component: _component, step: _step, detail: _detail, reason: _reason, repair_command: _repair, ...kept } = error;
            value = { ...value, error: kept };
        }
    }
    if (!isRecord(value)) return null;
    // Only a succeeded run can be superseded; any other value is dropped, so a
    // malformed flag can never hide a run that is still in progress or failed.
    if (value.superseded !== undefined && (value.superseded !== true || value.status !== 'succeeded')) {
        const { superseded: _superseded, ...kept } = value;
        value = kept;
    }
    if (!isRecord(value)) return null;
    const context = value.context;
    if (context !== undefined && (!isRecord(context)
        || !['local', 'external', 'existing'].includes(String(context.dns_mode))
        || !(context.dns_mode === 'local' ? ['primary', 'secondary'] : ['', 'primary', 'secondary']).includes(String(context.dns_role))
        || (context.infrastructure_dns !== undefined && !isInfrastructureDNSPlan(context.infrastructure_dns))
        || (context.access_dns_ip !== undefined && (typeof context.access_dns_ip !== 'string' || context.access_dns_ip.length > 64))
        || (context.dns_publisher_host !== undefined && (typeof context.dns_publisher_host !== 'string' || context.dns_publisher_host.length > 253))
        || ['dns_engine', 'local_nameserver', 'local_ip', 'peer_nameserver', 'peer_ip', 'panel_domain', 'mail_hostname', 'dns_hosting_management']
            .some(key => typeof context[key] !== 'string' || (context[key] as string).length > 1024))) {
        const { context: _invalid, ...execution } = value;
        return execution as unknown as ServerSetupExecution;
    }
    if (context !== undefined && context.peer_host_record !== undefined) {
        const peer = decodePeerHostRecord(context.peer_host_record);
        const { peer_host_record: _peer, ...rest } = context;
        value = { ...value, context: peer ? { ...rest, peer_host_record: peer } : rest };
    }
    // The one-server topology is additive: a value outside the contract is dropped
    // with its name, so the pair sentences stay. Tek sunucu bilgisi ektir.
    const decoded = isRecord(value) ? value.context : undefined;
    if (isRecord(value) && isRecord(decoded) && (decoded.dns_topology !== undefined || decoded.second_nameserver !== undefined)
        && (decoded.dns_topology !== 'standalone' || typeof decoded.second_nameserver !== 'string' || decoded.second_nameserver.length === 0 || decoded.second_nameserver.length > 253)) {
        const { dns_topology: _topology, second_nameserver: _second, ...rest } = decoded;
        value = { ...value, context: rest };
    }
    return value as unknown as ServerSetupExecution;
}
// handover: the reviewed plan contained the panel certificate step, so the
// Panel restarts once during this setup (lib/panelHandover.ts).
// installation: the identity of the panel installation the start was made on
// (ServerSetupSnapshot.installation_id). A marker kept by the browser from
// another installation, such as the same address before the server was wiped
// and installed again, is not this server's and selects nothing here.
export interface SetupStartMarker { request_id: string; plan_id: string; panel_domain: string; handover?: boolean; package_updates_digest?: string; installation?: string }
export function decodeSetupMarker(raw: string | null): SetupStartMarker | null {
    try {
        const value: unknown = JSON.parse(raw || 'null');
        return isRecord(value) && identity(value.request_id) && identity(value.plan_id) && typeof value.panel_domain === 'string'
            && (value.installation === undefined || identity(value.installation))
            ? value as unknown as SetupStartMarker : null;
    } catch { return null; }
}
// A marker made on another installation is dropped; one without an identity
// (made before the panel named its installation) or a panel that does not
// name its installation cannot be told apart and is kept.
// Baska kurulumdan kalan baslatma isareti bu sunucuya ait degildir.
export function setupMarkerForInstallation(marker: SetupStartMarker | null, installationID: string | undefined): SetupStartMarker | null {
    if (marker?.installation && installationID && marker.installation !== installationID) return null;
    return marker;
}
// The server's typed refusals that come only before any run exists, so the
// start request created nothing. Asked again for the same request after a
// lost answer, they say that request is unknown to this installation.
export const setupStartRefusedBeforeRun = ['server_setup_review_required', 'server_setup_review_stale', 'server_setup_plan_blocked'];
// The panel holds every server change back for now (a change interrupted by a
// restart is not settled yet). Also answered only before a run exists; the
// refusal's own sentence says why and what ends it.
export const setupStartHeldBack = ['SUBSYSTEM_DEGRADED', 'service_operation_busy'];
export function newSetupRequestID(): string {
    return Array.from(crypto.getRandomValues(new Uint8Array(16)), value => value.toString(16).padStart(2, '0')).join('');
}
export function safeSetupPanelURL(raw: string | undefined, hostname: string): string | null {
    if (!raw || !hostname) return null;
    try {
        const url = new URL(raw);
        return url.protocol === 'https:' && url.hostname === hostname.toLowerCase().replace(/\.$/, '') && !url.username && !url.password
            ? url.href : null;
    } catch { return null; }
}

// A visible recorded wait permits an explicit owner action, never a polling POST.
export function continuableMailEnrollment(execution: ServerSetupExecution | null): SetupPlanStep | null {
    if (!execution || execution.status !== 'running' || !['server_setup_mail_enrollment_running', 'server_setup_mail_enrollment_rollback'].includes(execution.error?.code || '')) return null;
    return execution.steps.find(step => step.kind === 'mail_enrollment' && step.status === 'running' && step.id === execution.phase) || null;
}

// Not offered while setup hands the request off again by itself after a busy
// refusal (status "waiting"); offered again when the busy state outlasted its
// bound (server_setup_mail_enrollment_host_busy, 2026-10-30).
export function retryableMailEnrollmentHandoff(execution: ServerSetupExecution | null): SetupPlanStep | null {
    if (!execution || execution.status !== 'running' || !['server_setup_mail_enrollment_not_recorded', 'server_setup_mail_enrollment_host_busy'].includes(execution.error?.code || '')) return null;
    return execution.steps.find(step => step.kind === 'mail_enrollment' && step.status === 'running' && step.id === execution.phase) || null;
}
