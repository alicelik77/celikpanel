import {
    createContext,
    lazy,
    Suspense,
    useCallback,
    useContext,
    useEffect,
    useRef,
    useState,
    type ReactNode,
} from 'react';
import { createPortal } from 'react-dom';
import { useI18n } from '../i18n';
import { useAuth } from '../auth/AuthContext';
import { readApiError, type ApiError } from '../lib/apiError';
import { scanRefusedBySetup } from '../lib/panelHandover';
import { invalidate } from '../lib/remote';
import { useNavigationBlocker } from '../router';
import { showToast } from './Toast';

const OperationOverlay = lazy(() => import('./OperationOverlay').catch(
    () => new Promise<never>(() => {}),
));

const OPERATION_ID_KEY = 'celikpanel.components.operation-id';
const OPERATION_LABEL_KEY = 'celikpanel.components.operation-label';
const OPERATION_RECOVERY_KEY = 'celikpanel.components.operation-recovery';
const OPERATION_RECOVERY_VERSION = 3;
const POLL_DELAY_MS = 1500;
const RETRY_DELAY_MS = 3000;
const RECOVERY_LOOKUP_GRACE_MS = 15000;
const BUSY_EXACT_LOOKUP_GRACE_MS = 3000;
const ACTIVE_DISCOVERY_TIMEOUT_MS = 5000;
const RECENT_OPERATION_MS = 2 * 60 * 1000;
const ERROR_CODE_OPERATION_BUSY = 'service_operation_busy';
const OPERATION_ID_RE = /^[a-f0-9]{32}$/;

type OperationStatus = 'queued' | 'running' | 'succeeded' | 'failed';
type InstallOperationKind = 'service_install' | 'runtime_install' | 'mail_profile_install' | 'service_remove_together' | 'service_install_together';
type MailProfileStatus = 'unknown' | 'available' | 'partial' | 'complete' | 'blocked';
type MailProfileAttemptStatus = 'none' | 'in_progress' | 'succeeded' | 'failed';

const MAIL_PROFILE_IDS = ['core-mail', 'webmail', 'protected-mail'] as const;
const MAIL_PROFILE_ID_SET: ReadonlySet<string> = new Set(MAIL_PROFILE_IDS);
// alpha.123 (D-045): the server-side remove-together operation is followed and
// re-attached like an install; a browser marker never starts one. alpha.124:
// install-together the same way (its package name is the member list).
const OPERATION_KINDS: ReadonlySet<unknown> = new Set(['service_install', 'runtime_install', 'mail_profile_install', 'service_remove_together', 'service_install_together']);

function isMailProfileID(value: unknown): value is (typeof MAIL_PROFILE_IDS)[number] {
    return typeof value === 'string' && MAIL_PROFILE_ID_SET.has(value);
}

export interface ManagedMailProfile {
    id: (typeof MAIL_PROFILE_IDS)[number];
    name: string;
    description: string;
    services: string[];
    status: MailProfileStatus;
    available: boolean;
    // True only when a durable successful profile operation proves the full
    // mail-stack, TLS, submission and runtime reconciliation. A fresh service
    // scan alone can prove component health, but it cannot invent this proof.
    verified: boolean;
    latest_attempt_status: MailProfileAttemptStatus;
    latest_attempt_error?: string;
    latest_attempt_unconfirmed?: boolean;
    blocked_reason?: string;
    warning?: string;
    // Additive (2026-10-14): the typed form of the two sentences above
    // (cmd/panel mailProfileTextCode). Read through lib/mailProfileText.ts,
    // which checks their shape and falls back to the text.
    blocked_code?: string;
    blocked_vars?: Record<string, string>;
    warning_code?: string;
}


// R-036. The mail server answers as one fully qualified name. Where the panel
// already holds one - the certificate it is reached at, this server's own
// nameserver name - it is offered; where it holds none, the install screen asks
// and the installation gives this server the name. A name the server does not
// carry yet is never shown as settled.
//
// Posta sunucusu tek bir tam nitelikli adla yanit verir. Panelin zaten bir adi
// varsa - erisildigi sertifika, bu sunucunun kendi ad sunucusu adi - o onerilir;
// hicbiri yoksa kurulum ekrani sorar ve kurulum bu sunucuya adi verir. Sunucunun
// henuz tasimadigi bir ad asla yerlesmis gibi gosterilmez.
export interface MailHostnameIdentity {
    current: string;
    current_usable: boolean;
    hostname: string;
    source: 'saved' | 'os_hostname' | 'panel_certificate' | 'dns_identity' | '';
    will_set_hostname: boolean;
}

const MAIL_HOSTNAME_SOURCES: ReadonlySet<string> = new Set([
    'saved', 'os_hostname', 'panel_certificate', 'dns_identity', '',
]);


// The notes a finished operation may carry (a PHP tool's proof, another
// tool's problem, a refused install's packages, ClamAV waiting for its first
// signatures) are read only when it ends: fetched then, with their words in
// the screen copy (alpha.124, boot path). Without them the plain words stay.
// Biten işlemin notları işlem bitince getirilir.
const loadOperationNotes = () => import('../lib/componentOperationNotes');
const RESULT_NOTE_FIELDS = ['php_tool_proof', 'php_tool_problems', 'php_tool_bind', 'waiting'];
const hasResultNotes = (result: unknown) => Boolean(result && typeof result === 'object'
    && RESULT_NOTE_FIELDS.some((field) => (result as Record<string, unknown>)[field] !== undefined));

export function decodeMailHostnameIdentity(value: unknown): MailHostnameIdentity | null {
    if (!value || typeof value !== 'object') return null;
    const payload = value as Record<string, unknown>;
    const current = payload.current === undefined ? '' : payload.current;
    const hostname = payload.hostname === undefined ? '' : payload.hostname;
    const source = payload.source === undefined ? '' : payload.source;
    if (
        typeof current !== 'string'
        || typeof hostname !== 'string'
        || typeof source !== 'string'
        || !MAIL_HOSTNAME_SOURCES.has(source)
        || typeof payload.current_usable !== 'boolean'
        || typeof payload.will_set_hostname !== 'boolean'
    ) {
        return null;
    }
    // A payload that claims a settled hostname while also claiming it will
    // rename the server is describing two different servers.
    // Yerlesmis bir ad iddia edip ayni anda sunucuyu yeniden adlandiracagini
    // soyleyen bir yuk, iki farkli sunucuyu tarif ediyordur.
    if (payload.current_usable && payload.will_set_hostname && hostname === current) return null;
    if (hostname === '' && payload.will_set_hostname) return null;
    return {
        current,
        current_usable: payload.current_usable,
        hostname,
        source: source as MailHostnameIdentity['source'],
        will_set_hostname: payload.will_set_hostname,
    };
}

// The client mirrors the server's own FQDN rule so the operator learns the name
// is unusable while their cursor is still in the field. The server remains the
// authority and revalidates every name it is sent.
// Istemci, sunucunun kendi FQDN kuralini yansitir; boylece operator adin
// kullanilamaz oldugunu imleci hala alandayken ogrenir. Yetki sunucudadir ve
// gonderilen her adi yeniden dogrular.
export function canonicalMailHostname(raw: string): string | null {
    const value = raw.trim().toLowerCase().replace(/\.$/, '');
    if (value === '' || value.length > 253 || !value.includes('.')) return null;
    if (/^[0-9.]+$/.test(value)) return null;
    for (const label of value.split('.')) {
        if (label === '' || label.length > 63) return null;
        if (label.startsWith('-') || label.endsWith('-')) return null;
        if (!/^[a-z0-9-]+$/.test(label)) return null;
    }
    return value;
}

export interface ComponentOperation {
    id: string;
    request_id?: string;
    kind: string;
    service_id: string;
    package_name?: string;
    status: OperationStatus;
    phase: string;
    started_at: string;
    finished_at?: string;
    error?: unknown;
    result?: unknown;
    // The Panel says this operation is a step of a server setup run.
    // Panel, bu işlemin bir sunucu kurulumu adımı olduğunu söyler.
    setup_child?: boolean;
}

export interface ManagedServicesSnapshot {
    services: Record<string, unknown>[];
    profiles: ManagedMailProfile[];
    dns_identity_ready: boolean;
    mail_hostname: MailHostnameIdentity;
    scanned_at?: string | null;
    // Passed on as the Panel sent it (alpha.94); the Components page decodes
    // the ready bundles itself, so the fresh scan after an install keeps them.
    // Panel'in gönderdiği gibi aktarılır; Bileşenler sayfası kendisi çözer.
    bundles?: unknown;
}

export interface InstallOperationRequest {
    serviceId: string;
    name: string;
    operationKind?: InstallOperationKind;
    package?: string;
    version?: string;
    /** alpha.105: the PHP version a database tool is installed for (a bundle's choice). */
    phpVersion?: string;
    /**
     * alpha.124: the missing requirements installed first, in one operation
     * on the server (operationKind service_install_together; package is
     * their canonical list, as the operation names it).
     */
    installTogether?: string[];
    /** alpha.105: the server checks what the install brings against confirmInstalls. */
    checkInstalls?: boolean;
    confirmInstalls?: string[];
    // Sent once, on the request that starts a mail profile install. The server
    // saves it as the panel's own mail hostname, so a recovered or replayed
    // request resolves the same name without carrying it again.
    // Bir posta profili kurulumunu baslatan istekle bir kez gonderilir. Sunucu
    // onu panelin kendi posta ana bilgisayar adi olarak kaydeder; boylece
    // kurtarilan ya da yeniden oynatilan bir istek, adi tekrar tasimadan ayni
    // ada cozer.
    mailHostname?: string;
}

export interface OperationRecoveryMarker {
    version: 3;
    operation_kind: InstallOperationKind;
    request_id: string;
    service_id: string;
    label: string;
    package_name?: string;
    runtime_version?: string;
    created_at: number;
}

export interface InteractionBlockView {
    title: string;
    status: string;
    hint?: string;
    operationID?: string;
    interrupted?: boolean;
    busy?: boolean;
    severity?: 'warning' | 'error';
    message?: string;
    // One thing the person at the screen may choose while the lock is held.
    // The lock never does it by itself: a timer or a poll only reads.
    // Kilit tutulurken ekrandaki kisinin secebilecegi tek sey. Kilit bunu
    // kendiliginden yapmaz: zamanlayici ya da yoklama yalniz okur.
    action?: {
        label: string;
        busy?: boolean;
        onAct: () => void;
    };
    details?: Array<{
        label: string;
        value: string;
    }>;
}

export interface InteractionBlockLease {
    update: (view: InteractionBlockView) => void;
    release: () => void;
}

interface ComponentOperationContextValue {
    operation: ComponentOperation | null;
    locked: boolean;
    /**
     * Locked only because the page is still asking the server whether an
     * operation is running. Nothing is being installed; a control that says
     * "installing" for this state says something that is not known.
     * Yalnız, sayfa sunucuya bir işlemin sürüp sürmediğini hâlâ sorduğu için
     * kilitli. Hiçbir şey kurulmuyor.
     */
    checking: boolean;
    failure: ApiError | null;
    catalogSnapshot: ManagedServicesSnapshot | null;
    startInstall: (request: InstallOperationRequest) => Promise<boolean>;
    acquireInteractionBlock: (view: InteractionBlockView) => InteractionBlockLease;
    clearFailure: () => void;
}

const ComponentOperationContext = createContext<ComponentOperationContextValue | null>(null);

export function decodeManagedMailProfiles(
    value: unknown,
    serviceIDs: ReadonlySet<string>,
): ManagedMailProfile[] | null {
    if (!Array.isArray(value) || value.length !== MAIL_PROFILE_IDS.length) return null;
    const expectedIDs = new Set<string>(MAIL_PROFILE_IDS);
    const profileIDs = new Set<string>();
    const profiles: ManagedMailProfile[] = [];

    for (const candidate of value) {
        if (!candidate || typeof candidate !== 'object') return null;
        const profile = candidate as Record<string, unknown>;
        const id = profile.id;
        const status = profile.status;
        const latestAttemptStatus = profile.latest_attempt_status;
        if (
            typeof id !== 'string'
            || !expectedIDs.has(id)
            || profileIDs.has(id)
            || typeof profile.name !== 'string'
            || profile.name.trim() === ''
            || typeof profile.description !== 'string'
            || profile.description.trim() === ''
            || (
                status !== 'unknown'
                && status !== 'available'
                && status !== 'partial'
                && status !== 'complete'
                && status !== 'blocked'
            )
            || typeof profile.available !== 'boolean'
            || typeof profile.verified !== 'boolean'
            || (profile.verified && status !== 'complete')
            || (
                latestAttemptStatus !== 'none'
                && latestAttemptStatus !== 'in_progress'
                && latestAttemptStatus !== 'succeeded'
                && latestAttemptStatus !== 'failed'
            )
            // A profile may be verified by its own receipt or, since alpha.93, by
            // a verified larger profile on the same scan (its own latest attempt
            // then reads "none" or "succeeded"). A running or failed own attempt
            // is never verified.
            // Profil kendi makbuzuyla ya da alpha.93'ten beri aynı taramada
            // doğrulanmış daha büyük bir profille doğrulanabilir; süren ya da
            // başarısız kendi denemesi hiçbir zaman doğrulanmış sayılmaz.
            || (profile.verified && latestAttemptStatus !== 'succeeded' && latestAttemptStatus !== 'none')
            || (
                profile.latest_attempt_error !== undefined
                && (
                    latestAttemptStatus !== 'failed'
                    || typeof profile.latest_attempt_error !== 'string'
                    || profile.latest_attempt_error.trim() === ''
                )
            )
            || profile.available !== (
                status === 'available' || status === 'partial' || status === 'complete'
            )
            || !Array.isArray(profile.services)
            || profile.services.length === 0
            || !profile.services.every((serviceID) => (
                typeof serviceID === 'string'
                && serviceID.trim() === serviceID
                && serviceID !== ''
                && serviceIDs.has(serviceID)
            ))
            || new Set(profile.services).size !== profile.services.length
            || (
                profile.blocked_reason !== undefined
                && (typeof profile.blocked_reason !== 'string' || profile.blocked_reason.trim() === '')
            )
            || (
                status === 'blocked'
                && (typeof profile.blocked_reason !== 'string' || profile.blocked_reason.trim() === '')
            )
            || (
                profile.warning !== undefined
                && (typeof profile.warning !== 'string' || profile.warning.trim() === '')
            )
        ) {
            return null;
        }
        profileIDs.add(id);
        profiles.push(profile as unknown as ManagedMailProfile);
    }
    return profileIDs.size === expectedIDs.size ? profiles : null;
}

// A component operation that has ended, either way, changed what the stored
// component records say. Screens that show those records through the shared
// read (lib/managedServices.ts) keep an answer for half a minute; without this
// a PostgreSQL or MariaDB page opened right after its install went on listing
// the files of "not installed" for up to 30 seconds (open item of 9 Oct 2026).
// It is called once per operation, at the one point where the tracker has
// verified the end with a fresh scan, never from a poll tick, and it only
// reads: with no such screen open nothing is requested.
// Biten bir bilesen islemi, kayitli bilesen kayitlarinin soyledigini degistirir.
// O kayitlari paylasilan okumayla gosteren ekranlar yaniti yarim dakika tutar;
// bu olmadan kurulumdan hemen sonra acilan sayfa 30 saniyeye kadar eski
// taramayi gosteriyordu. Islem basina bir kez, izleyicinin bitisi taze taramayla
// dogruladigi noktada cagrilir; yalniz okur.
function refreshShownComponentRecords() {
    invalidate('components');
}

// A terminal operation may unlock the page only after every field consumed by
// the Components screen has a valid shape. A bare array is not verification.
// Exported because every screen that turns this payload into a claim about
// the host — the components list, the dashboard, a single component's
// management page — must refuse the same unreadable payloads (R-041).
// Terminal işlem, sayfayı yalnız Bileşenler ekranının kullandığı her alan
// geçerli biçimdeyse açabilir. Yalnızca bir dizi gelmesi doğrulama değildir.
// Dışa açıktır: bu yükü makine hakkında bir iddiaya çeviren her ekran aynı
// okunamaz yükleri reddetmelidir.
export function decodeManagedServicesSnapshot(value: unknown): ManagedServicesSnapshot | null {
    const records = decodeComponentRecords(value);
    if (!records) return null;
    const payload = value as Record<string, unknown>;
    if (typeof payload.dns_identity_ready !== 'boolean') return null;
    const mailHostname = decodeMailHostnameIdentity(payload.mail_hostname);
    if (mailHostname === null) return null;
    const profiles = decodeManagedMailProfiles(payload.profiles, new Set(records.services.map((service) => service.id as string)));
    if (profiles === null) return null;
    return {
        services: records.services,
        profiles,
        dns_identity_ready: payload.dns_identity_ready,
        mail_hostname: mailHostname,
        scanned_at: records.scanned_at,
        ...(payload.bundles !== undefined ? { bundles: payload.bundles } : {}),
    };
}

export type ComponentRecords = Pick<ManagedServicesSnapshot, 'services' | 'scanned_at'>;

// The component records of either answer: the whole list or the records alone.
export function decodeComponentRecords(value: unknown): ComponentRecords | null {
    if (!value || typeof value !== 'object') return null;
    const payload = value as Record<string, unknown>;
    if (
        !Array.isArray(payload.services)
        || !payload.services.every((entry) => {
            if (!entry || typeof entry !== 'object') return false;
            const service = entry as Record<string, unknown>;
            return (
                typeof service.id === 'string'
                && typeof service.name === 'string'
                && typeof service.description === 'string'
                && typeof service.icon === 'string'
                && typeof service.category === 'string'
                && typeof service.status === 'string'
                && (service.is_installed === null || typeof service.is_installed === 'boolean')
                && Array.isArray(service.versions)
                && service.versions.every((version) => typeof version === 'string')
                && (service.unit === undefined || typeof service.unit === 'string')
                && (
                    service.instances === undefined
                    || (
                        Array.isArray(service.instances)
                        && service.instances.every((candidate) => {
                            if (!candidate || typeof candidate !== 'object') return false;
                            const instance = candidate as Record<string, unknown>;
                            return (
                                typeof instance.version === 'string'
                                && typeof instance.managed === 'boolean'
                                && (instance.unit === undefined || typeof instance.unit === 'string')
                                && (instance.path === undefined || typeof instance.path === 'string')
                                && (instance.status === undefined || typeof instance.status === 'string')
                                && (instance.size_bytes === undefined || typeof instance.size_bytes === 'number')
                            );
                        })
                    )
                )
                && (service.conflict_with === undefined || typeof service.conflict_with === 'string')
                && (service.not_offered === undefined || typeof service.not_offered === 'boolean')
                && (
                    service.not_offered_kind === undefined
                    || service.not_offered_kind === 'integration'
                    || service.not_offered_kind === 'distribution'
                )
                && (service.not_offered_reason === undefined || typeof service.not_offered_reason === 'string')
                && (
                    service.requires_missing === undefined
                    || (
                        Array.isArray(service.requires_missing)
                        && service.requires_missing.every((requirement) => typeof requirement === 'string')
                    )
                )
                && (
                    service.kind === undefined
                    || service.kind === 'service'
                    || service.kind === 'runtime'
                    || service.kind === 'tool'
                )
                && (
                    service.packages === undefined
                    || (
                        Array.isArray(service.packages)
                        && service.packages.every((packageName) => typeof packageName === 'string')
                    )
                )
                && (service.repair_package === undefined || typeof service.repair_package === 'string')
                && (service.repair_available === undefined || typeof service.repair_available === 'boolean')
            );
        })
        || typeof payload.scanned_at !== 'string'
        || !Number.isFinite(Date.parse(payload.scanned_at))
    ) {
        return null;
    }
    const services = payload.services as Record<string, unknown>[];
    const serviceIDs = new Set<string>();
    for (const service of services) {
        const id = service.id as string;
        if (id.trim() !== id || id === '' || serviceIDs.has(id)) return null;
        serviceIDs.add(id);
    }
    return { services, scanned_at: payload.scanned_at };
}

// A snapshot confirms a terminal operation when it was taken after the
// operation finished and shows the state the operation claims. One other
// snapshot is accepted, only where the caller says so (the scan refused by a
// running server setup): the scan the operation itself ran as its last phase.
// The Panel stores that scan to the second, before it records the result, and
// refuses a requested scan while an operation runs, so the stored snapshot is
// that scan when it is no older than the second the operation started.
// Snapshot, işlem bittikten sonra alındıysa ve işlemin bildirdiği durumu
// gösteriyorsa terminal işlemi doğrular. Yalnız çağıranın belirttiği durumda
// (tarama kurulum yüzünden reddedildiğinde) işlemin kendi son aşamasında
// yaptığı ve Panelin saniye duyarlığıyla sakladığı tarama da kabul edilir.
function snapshotConfirmsTerminalOperation(
    snapshot: ManagedServicesSnapshot,
    operation: ComponentOperation,
    storedByOperation = false,
): boolean {
    const scannedAt = Date.parse(snapshot.scanned_at || '');
    const finishedAt = Date.parse(operation.finished_at || '');
    if (!Number.isFinite(scannedAt) || !Number.isFinite(finishedAt)) return false;
    if (scannedAt < finishedAt) {
        const startedAt = Date.parse(operation.started_at || '');
        if (
            !storedByOperation
            || !Number.isFinite(startedAt)
            || scannedAt < Math.floor(startedAt / 1000) * 1000
        ) {
            return false;
        }
    }
    if (operation.status === 'failed') return true;
    if (operation.status !== 'succeeded') return false;

    if (operation.kind === 'mail_profile_install') {
        return decodeVerifiedMailProfileResult(snapshot, operation) !== null;
    }

    const service = snapshot.services.find((candidate) => candidate.id === operation.service_id);
    // D-055: the Panel leaves out a component it found not installed and
    // cannot install here (Exim once removed), so after a removal a row that
    // is no longer there is one the scan found absent.
    // Kaldırmadan sonra listede olmayan satır, taramanın yok bulduğu satırdır.
    if (operation.kind === 'service_remove_together') return service === undefined || service.is_installed === false;
    if (!service || service.is_installed !== true) return false;
    if (operation.kind !== 'runtime_install') return operation.kind === 'service_install' || operation.kind === 'service_install_together';

    const expectedVersion = operation.package_name || '';
    if (!expectedVersion) return false;
    const versions = Array.isArray(service.versions) ? service.versions : [];
    const instances = Array.isArray(service.instances) ? service.instances : [];
    return versions.includes(expectedVersion)
        || instances.some((candidate) => (
            candidate
            && typeof candidate === 'object'
            && (candidate as Record<string, unknown>).version === expectedVersion
        ));
}

interface VerifiedMailProfileResult {
    fallbackOnly: boolean;
    // The fallback is the trusted mail host certificate (additive field).
    hostCertificateManaged: boolean;
}

function stringArrayMatchesSet(value: unknown, expected: readonly string[]): boolean {
    if (!Array.isArray(value) || value.length !== expected.length) return false;
    if (!value.every((entry) => typeof entry === 'string' && entry !== '')) return false;
    const actual = new Set(value as string[]);
    return actual.size === value.length && expected.every((entry) => actual.has(entry));
}

function decodeVerifiedMailProfileResult(
    snapshot: ManagedServicesSnapshot,
    operation: ComponentOperation,
): VerifiedMailProfileResult | null {
    if (operation.kind !== 'mail_profile_install' || operation.status !== 'succeeded') return null;
    const profile = snapshot.profiles.find((candidate) => candidate.id === operation.service_id);
    if (!profile || profile.status !== 'complete') return null;
    if (!operation.result || typeof operation.result !== 'object') return null;

    const result = operation.result as Record<string, unknown>;
    const mailTLS = result.mail_tls;
    if (!mailTLS || typeof mailTLS !== 'object') return null;
    const tls = mailTLS as Record<string, unknown>;
    const warnings = result.warnings;
    if (
        result.success !== true
        || result.profile_id !== operation.service_id
        || !stringArrayMatchesSet(result.services, profile.services)
        || !stringArrayMatchesSet(result.completed_services, profile.services)
        || tls.configured !== true
        || typeof tls.sni_count !== 'number'
        || !Number.isSafeInteger(tls.sni_count)
        || tls.sni_count < 0
        || typeof tls.fallback_only !== 'boolean'
        || tls.fallback_only !== (tls.sni_count === 0)
        || result.submission_configured !== true
        || !Array.isArray(warnings)
        || !warnings.every((warning) => typeof warning === 'string' && warning.trim() !== '')
        || (tls.fallback_only && warnings.length === 0)
    ) {
        return null;
    }
    return {
        fallbackOnly: tls.fallback_only,
        hostCertificateManaged: tls.host_certificate === 'managed',
    };
}

function readSessionValue(key: string): string {
    try {
        return sessionStorage.getItem(key) ?? '';
    } catch {
        return '';
    }
}

function storeOperation(id: string, label: string): boolean {
    try {
        sessionStorage.setItem(OPERATION_ID_KEY, id);
        sessionStorage.setItem(OPERATION_LABEL_KEY, label);
        return true;
    } catch {
        // Restricted storage does not stop the live operation. The current
        // page can still poll it; only reload reattachment is unavailable.
        // Kısıtlı depolama canlı işlemi durdurmaz. Geçerli sayfa işlemi
        // yoklamayı sürdürür; yalnız yenileme sonrası yeniden bağlanma yoktur.
        return false;
    }
}

function clearStoredOperation() {
    try {
        sessionStorage.removeItem(OPERATION_ID_KEY);
        sessionStorage.removeItem(OPERATION_LABEL_KEY);
        sessionStorage.removeItem(OPERATION_RECOVERY_KEY);
    } catch {
        // Nothing else is required when storage is unavailable.
        // Depolama kullanılamadığında başka bir işlem gerekmez.
    }
}

function boundedMarkerString(value: unknown, maxLength: number, required = false): string | null {
    if (value === undefined && !required) return '';
    if (typeof value !== 'string') return null;
    const normalized = value.trim();
    if ((required && !normalized) || normalized.length > maxLength) return null;
    return normalized;
}

function createOperationRequestID(): string | null {
    try {
        const bytes = new Uint8Array(16);
        crypto.getRandomValues(bytes);
        return Array.from(bytes, (value) => value.toString(16).padStart(2, '0')).join('');
    } catch {
        return null;
    }
}

export function createOperationRecoveryMarker(
    request: InstallOperationRequest,
    createdAt = Date.now(),
    requestID = createOperationRequestID(),
): OperationRecoveryMarker | null {
    const operationKind = request.operationKind
        ?? (request.version ? 'runtime_install' : 'service_install');
    const serviceID = boundedMarkerString(request.serviceId, 128, true);
    const label = boundedMarkerString(request.name, 256, true);
    const packageName = boundedMarkerString(request.package, 256);
    const runtimeVersion = boundedMarkerString(request.version, 128);
    if (
        requestID === null
        || !/^[a-f0-9]{32}$/.test(requestID)
        || serviceID === null
        || label === null
        || packageName === null
        || runtimeVersion === null
        || (packageName && runtimeVersion)
        || !OPERATION_KINDS.has(operationKind)
        || (operationKind !== 'runtime_install' && Boolean(runtimeVersion))
        || (operationKind === 'runtime_install' && (!runtimeVersion || Boolean(packageName)))
        || (
            operationKind === 'mail_profile_install'
            && (!isMailProfileID(serviceID) || Boolean(packageName || runtimeVersion))
        )
        || !Number.isFinite(createdAt)
        || createdAt <= 0
    ) {
        return null;
    }
    return {
        version: OPERATION_RECOVERY_VERSION,
        operation_kind: operationKind,
        request_id: requestID,
        service_id: serviceID,
        label,
        ...(packageName ? { package_name: packageName } : {}),
        ...(runtimeVersion ? { runtime_version: runtimeVersion } : {}),
        created_at: createdAt,
    };
}

export function decodeOperationRecoveryMarker(raw: string): OperationRecoveryMarker | null {
    let candidate: unknown;
    try {
        candidate = JSON.parse(raw);
    } catch {
        return null;
    }
    if (!candidate || typeof candidate !== 'object') return null;
    const value = candidate as Record<string, unknown>;
    if (value.version !== 2 && value.version !== OPERATION_RECOVERY_VERSION) return null;
    if (
        (value.package_name !== undefined && typeof value.package_name !== 'string')
        || (value.runtime_version !== undefined && typeof value.runtime_version !== 'string')
    ) {
        return null;
    }
    const operationKind = value.version === 2
        ? (value.runtime_version ? 'runtime_install' : 'service_install')
        : value.operation_kind;
    if (
        (value.version === 2 && value.operation_kind !== undefined)
        || !OPERATION_KINDS.has(operationKind)
    ) {
        return null;
    }
    if (
        value.version === OPERATION_RECOVERY_VERSION
        && operationKind === 'mail_profile_install'
        && !isMailProfileID(value.service_id)
    ) {
        return null;
    }
    return createOperationRecoveryMarker({
        serviceId: typeof value.service_id === 'string' ? value.service_id : '',
        name: typeof value.label === 'string' ? value.label : '',
        operationKind: operationKind as InstallOperationKind,
        package: typeof value.package_name === 'string' ? value.package_name : undefined,
        version: typeof value.runtime_version === 'string' ? value.runtime_version : undefined,
    }, typeof value.created_at === 'number' ? value.created_at : Number.NaN,
    typeof value.request_id === 'string' ? value.request_id : null);
}

function readStoredRecoveryMarker(): OperationRecoveryMarker | null {
    const raw = readSessionValue(OPERATION_RECOVERY_KEY);
    if (!raw) return null;
    const marker = decodeOperationRecoveryMarker(raw);
    if (!marker) {
        try {
            sessionStorage.removeItem(OPERATION_RECOVERY_KEY);
        } catch {
            // An invalid marker is ignored even when restricted storage cannot be cleaned.
            // Kısıtlı depolama temizlenemese bile geçersiz işaretçi yok sayılır.
        }
    }
    return marker;
}

function storeRecoveryMarker(marker: OperationRecoveryMarker): boolean {
    try {
        sessionStorage.setItem(OPERATION_RECOVERY_KEY, JSON.stringify(marker));
        return true;
    } catch {
        return false;
    }
}

function requestFromRecoveryMarker(marker: OperationRecoveryMarker): InstallOperationRequest {
    return {
        serviceId: marker.service_id,
        name: marker.label,
        operationKind: marker.operation_kind,
        package: marker.package_name,
        version: marker.runtime_version,
    };
}

function decodeOperation(payload: unknown): ComponentOperation | null {
    const envelope = payload && typeof payload === 'object' ? payload as Record<string, unknown> : null;
    const candidate = envelope?.operation && typeof envelope.operation === 'object'
        ? envelope.operation as Record<string, unknown>
        : envelope;
    if (!candidate) return null;

    const status = candidate.status;
    if (
        typeof candidate.id !== 'string'
        || !OPERATION_ID_RE.test(candidate.id)
        || (
            candidate.request_id !== undefined
            && (typeof candidate.request_id !== 'string' || !OPERATION_ID_RE.test(candidate.request_id))
        )
        || (status !== 'queued' && status !== 'running' && status !== 'succeeded' && status !== 'failed')
    ) {
        return null;
    }

    return {
        id: candidate.id,
        request_id: typeof candidate.request_id === 'string' ? candidate.request_id : undefined,
        kind: typeof candidate.kind === 'string' ? candidate.kind : 'install',
        service_id: typeof candidate.service_id === 'string' ? candidate.service_id : '',
        package_name: typeof candidate.package_name === 'string' ? candidate.package_name : undefined,
        status,
        phase: typeof candidate.phase === 'string' ? candidate.phase : status,
        started_at: typeof candidate.started_at === 'string' ? candidate.started_at : '',
        finished_at: typeof candidate.finished_at === 'string' ? candidate.finished_at : undefined,
        error: candidate.error,
        result: candidate.result,
        ...(candidate.setup_child === true ? { setup_child: true } : {}),
    };
}


function operationDisplayLabel(operation: ComponentOperation): string {
    const serviceID = operation.service_id.trim();
    const target = (operation.package_name || '').trim();
    if (operation.kind === 'runtime_install' && serviceID.toLowerCase() === 'node') {
        return target ? `Node.js ${target}` : 'Node.js';
    }
    if (serviceID && target && serviceID.toLowerCase() !== target.toLowerCase()) {
        return `${serviceID} (${target})`;
    }
    return serviceID || target || 'service';
}

// The title of an operation found on the server. A mail bundle is recorded by
// its id ("webmail", "core-mail"): as a title it is written as words.
// Posta paketinin kimliği başlıkta sözcük olarak yazılır.
function operationTitle(operation: ComponentOperation): string {
    const label = operationDisplayLabel(operation);
    if (operation.kind !== 'mail_profile_install') return label;
    return label.charAt(0).toUpperCase() + label.slice(1).replace(/-/g, ' ');
}

function responseReferenceTime(response: Response): number {
    const serverDate = Date.parse(response.headers.get('Date') || '');
    return Number.isFinite(serverDate) ? serverDate : Date.now();
}

function isRecentTerminalOperation(operation: ComponentOperation, referenceTime: number): boolean {
    if (operation.status !== 'succeeded' && operation.status !== 'failed') return false;
    const timestamp = Date.parse(operation.finished_at || operation.started_at);
    return Number.isFinite(timestamp)
        && Math.abs(referenceTime - timestamp) <= RECENT_OPERATION_MS;
}

export function operationMatchesRecoveryMarker(
    operation: ComponentOperation,
    marker: OperationRecoveryMarker,
): boolean {
    const expectedTarget = marker.runtime_version || marker.package_name || '';
    return operation.request_id === marker.request_id
        && operation.kind === marker.operation_kind
        && operation.service_id === marker.service_id
        && (operation.package_name || '') === expectedTarget;
}

export function shouldAdoptOperationFromRecoveryMarker(
    operation: ComponentOperation,
    marker: OperationRecoveryMarker,
    referenceTime: number,
): boolean {
    if (!operationMatchesRecoveryMarker(operation, marker)) return false;
    return operation.status === 'queued'
        || operation.status === 'running'
        || isRecentTerminalOperation(operation, referenceTime);
}

// recoveryMarkerForOperation creates the durable marker required before a
// globally active operation can be adopted by a tab that did not start it.
// recoveryMarkerForOperation, işlemi başlatmamış bir sekmenin global etkin
// işlemi benimsemesinden önce gereken kalıcı işaretçiyi üretir.
function recoveryMarkerForOperation(operation: ComponentOperation): OperationRecoveryMarker | null {
    if (
        !operation.request_id
        || !OPERATION_ID_RE.test(operation.request_id)
        || !OPERATION_KINDS.has(operation.kind)
        || !operation.service_id
        || (operation.kind === 'runtime_install' && !operation.package_name)
        || (
            operation.kind === 'mail_profile_install'
            && (!isMailProfileID(operation.service_id) || Boolean(operation.package_name))
        )
    ) {
        return null;
    }
    const startedAt = Date.parse(operation.started_at);
    return createOperationRecoveryMarker(
        {
            serviceId: operation.service_id,
            name: operationDisplayLabel(operation),
            operationKind: operation.kind as InstallOperationKind,
            ...(operation.kind === 'runtime_install'
                ? { version: operation.package_name }
                : operation.kind !== 'mail_profile_install'
                    ? { package: operation.package_name }
                    : {}),
        },
        Number.isFinite(startedAt) && startedAt > 0 ? startedAt : Date.now(),
        operation.request_id,
    );
}

function waitForRetry(): Promise<void> {
    return new Promise((resolve) => window.setTimeout(resolve, RETRY_DELAY_MS));
}

export function operationError(value: unknown, fallback: string): ApiError {
    if (typeof value === 'string') {
        return { message: value || fallback };
    }
    if (value && typeof value === 'object') {
        const raw = value as Record<string, unknown>;
        // CelikPanel could not confirm one step's result (step result_unknown,
        // cmd/panel serviceFailureResultUnconfirmed): not the install code's
        // "could not be installed" words. The server's line is the message,
        // shown under Details beside the sentence of operationFailureSentence
        // (lib/componentOperationGuidance.ts).
        // Sonucu doğrulanamayan adım: kurulamadı denmez, sunucunun satırı Ayrıntı altında kalır.
        if (raw.step === 'result_unknown') {
            return {
                message: (typeof raw.detail === 'string' && raw.detail) || (typeof raw.message === 'string' && raw.message) || fallback,
                reason: 'result_unknown',
            };
        }
        // systemd gave no answer before anything was changed (cmd/panel
        // serviceFailureStepSystemdNoAnswer): not a failure of the package manager.
        if (raw.step === 'systemd_no_answer') {
            return { message: (typeof raw.detail === 'string' && raw.detail) || fallback, reason: 'systemd_no_answer' };
        }
        // An earlier package run was cut off (an install or a removal met it):
        // the server names the one command that repairs it (cmd/panel
        // package_repair.go), shown with its copy button under the sentence;
        // the package manager's line is under Details.
        // Yarıda kalan paket işlemi: sunucu tek komutu adlandırır.
        if (typeof raw.repair_command === 'string' && raw.repair_command && typeof raw.reason === 'string') {
            return {
                message: (typeof raw.detail === 'string' && raw.detail) || (typeof raw.message === 'string' && raw.message) || fallback,
                reason: raw.reason, vars: { command: raw.repair_command },
            };
        }
        if (raw.step === 'package_install' && typeof raw.detail === 'string' && raw.detail.includes('dpkg --configure -a')) {
            return { message: raw.detail, reason: 'package_manager_interrupted' };
        }
        // The reason WireGuard's user list was not applied stands under the
        // sentence, not only in the server's journal (D-024).
        const cause = raw.code === 'vpn_users_not_applied' || raw.code === 'vpn_users_held' ? [raw.detail] : undefined;
        const details = Array.isArray(raw.details ?? cause)
            ? ((raw.details ?? cause) as unknown[]).filter((item): item is string => typeof item === 'string' && item !== '')
            : undefined;
        return {
            message:
                (typeof raw.message === 'string' && raw.message)
                || (typeof raw.error === 'string' && raw.error)
                || fallback,
            code: typeof raw.code === 'string' ? raw.code : undefined,
            action: typeof raw.action === 'string' ? raw.action : undefined,
            reason: typeof raw.reason === 'string' ? raw.reason : undefined,
            partialSuccess: raw.partial_success === true ? true : undefined,
            mutationApplied: raw.mutation_applied === true ? true : undefined,
            details,
        };
    }
    return { message: fallback };
}

function restoredOperation(): ComponentOperation | null {
    const id = readSessionValue(OPERATION_ID_KEY);
    if (!id) return null;
    if (!OPERATION_ID_RE.test(id)) {
        try {
            sessionStorage.removeItem(OPERATION_ID_KEY);
            sessionStorage.removeItem(OPERATION_LABEL_KEY);
        } catch {
            // Keep a separately valid recovery marker even when the operation id is corrupt.
            // İşlem kimliği bozuk olsa bile ayrıca geçerli olan kurtarma işaretçisini koru.
        }
        return null;
    }
    return {
        id,
        kind: 'install',
        service_id: '',
        status: 'queued',
        phase: 'queued',
        started_at: '',
    };
}

// alpha.127: how an install note's link opens its page. The provider holds no
// router; the routes below it register the router's navigate here.
// Kurulum notunun bağlantısını açma yolu; altındaki rotalar router'ın navigate'ini kaydeder.
let noteOpener: ((to: string) => void) | null = null;
export function useOperationNoteOpener(navigate: (to: string) => unknown): void {
    useEffect(() => {
        const open = (to: string) => { navigate(to); };
        noteOpener = open;
        return () => { if (noteOpener === open) noteOpener = null; };
    }, [navigate]);
}

export function ComponentOperationProvider({ children }: { children: ReactNode }) {
    const { t, locale } = useI18n();
    // Component operations are the administrator's (the server answers 403 to
    // everyone else), so nobody else looks for a running one (alpha.132).
    // Bileşen işlemleri yöneticinindir; başkası çalışan işlem aramaz.
    const discovers = useAuth().role === 'admin';
    const [initialSession] = useState(() => ({
        operation: restoredOperation(),
        recoveryMarker: readStoredRecoveryMarker(),
    }));
    const [operation, setOperation] = useState<ComponentOperation | null>(initialSession.operation);
    const [label, setLabel] = useState(() => (
        readSessionValue(OPERATION_LABEL_KEY) || initialSession.recoveryMarker?.label || ''
    ));
    const [submitting, setSubmitting] = useState(
        () => initialSession.operation === null && initialSession.recoveryMarker !== null,
    );
    const [recoveringRequest, setRecoveringRequest] = useState(
        () => initialSession.operation === null && initialSession.recoveryMarker !== null,
    );
    const [discoveringActive, setDiscoveringActive] = useState(
        () => discovers && initialSession.operation === null && initialSession.recoveryMarker === null,
    );
    const [refreshingCatalog, setRefreshingCatalog] = useState(false);
    const [connectionInterrupted, setConnectionInterrupted] = useState(false);
    const [agentHeld, setAgentHeld] = useState(false);
    const [failure, setFailure] = useState<ApiError | null>(null);
    const [catalogSnapshot, setCatalogSnapshot] = useState<ManagedServicesSnapshot | null>(null);
    const interactionBlocksRef = useRef(new Map<object, InteractionBlockView>());
    const interactionBlockedRef = useRef(false);
    const lockedRef = useRef(false);
    const focusBeforeLockRef = useRef<HTMLElement | null>(null);
    const [, setInteractionBlockVersion] = useState(0);
    const acquireInteractionBlock = useCallback((view: InteractionBlockView): InteractionBlockLease => {
        const refreshInteractionBlocks = () => setInteractionBlockVersion((version) => version + 1);
        if (
            interactionBlocksRef.current.size === 0
            && !interactionBlockedRef.current
            && document.activeElement instanceof HTMLElement
        ) {
            focusBeforeLockRef.current = document.activeElement;
        }
        const id = {};
        interactionBlocksRef.current.set(id, view);
        interactionBlockedRef.current = true;
        lockedRef.current = true;
        refreshInteractionBlocks();
        return {
            update: (next) => {
                if (!interactionBlocksRef.current.has(id)) return;
                interactionBlocksRef.current.set(id, next);
                refreshInteractionBlocks();
            },
            release: () => {
                if (interactionBlocksRef.current.delete(id)) refreshInteractionBlocks();
            },
        };
    }, []);
    // Discovery is a fail-closed mutation gate, but it is not a user-visible
    // operation. Keep install actions locked until the server proves absence,
    // while allowing ordinary navigation and read-only work to continue.
    // Keşif, değişiklikler için güvenli tarafta kalan bir kilittir; kullanıcıya
    // gösterilecek bir işlem değildir. Sunucu yokluğu kanıtlayana kadar kurulum
    // eylemlerini kilitli tutarken gezinme ve salt-okunur kullanımı açık bırak.
    const interactionBlocked = (
        submitting
        || operation !== null
        || refreshingCatalog
        || interactionBlocksRef.current.size > 0
    );
    const locked = discoveringActive || interactionBlocked;
    interactionBlockedRef.current = interactionBlocked;
    const externalInteraction = interactionBlocksRef.current.values().next().value ?? null;
    const recoveryGenerationRef = useRef(0);
    const recoveryMarkerRef = useRef<OperationRecoveryMarker | null>(initialSession.recoveryMarker);
    const adoptedOperationIDRef = useRef(initialSession.operation?.id || '');
    const activeSyncInFlightRef = useRef(false);
    useNavigationBlocker(interactionBlockedRef);

    useEffect(() => {
        lockedRef.current = locked;
    }, [locked]);

    useEffect(() => () => {
        recoveryGenerationRef.current += 1;
    }, []);

    // The overlay is portalled outside #root. Only a real or indeterminate
    // mutation makes #root inert; background active-operation discovery never
    // interrupts page navigation or read-only work.
    // Katman #root dışına taşınır. Yalnız gerçek veya sonucu belirsiz bir
    // değişiklik #root'u etkisiz yapar; arka plandaki etkin işlem keşfi sayfada
    // gezinmeyi ya da salt-okunur kullanımı hiçbir zaman kesmez.
    useEffect(() => {
        if (!interactionBlocked) return;
        const root = document.getElementById('root');
        const onBeforeUnload = (event: BeforeUnloadEvent) => {
            event.preventDefault();
            event.returnValue = '';
        };
        window.addEventListener('beforeunload', onBeforeUnload);
        const hadInert = root?.hasAttribute('inert') ?? false;
        const previousBusy = root?.getAttribute('aria-busy') ?? null;
        root?.setAttribute('inert', '');
        root?.setAttribute('aria-busy', 'true');
        return () => {
            window.removeEventListener('beforeunload', onBeforeUnload);
            if (!hadInert) root?.removeAttribute('inert');
            if (previousBusy === null) root?.removeAttribute('aria-busy');
            else root?.setAttribute('aria-busy', previousBusy);
            const focusTarget = focusBeforeLockRef.current;
            focusBeforeLockRef.current = null;
            if (focusTarget?.isConnected) focusTarget.focus();
        };
    }, [interactionBlocked]);

    const finishFailure = (error: ApiError) => {
        clearStoredOperation();
        recoveryMarkerRef.current = null;
        adoptedOperationIDRef.current = '';
        lockedRef.current = false;
        setFailure(error);
        setOperation(null);
        setSubmitting(false);
        setRecoveringRequest(false);
        setDiscoveringActive(false);
        setRefreshingCatalog(false);
        setConnectionInterrupted(false);
        setAgentHeld(false);
    };

    const adoptOperation = (
        next: ComponentOperation,
        nextLabel: string,
        marker: OperationRecoveryMarker | null,
    ): boolean => {
        if (marker === null || !operationMatchesRecoveryMarker(next, marker)) return false;
        lockedRef.current = true;
        recoveryMarkerRef.current = marker;
        adoptedOperationIDRef.current = next.id;
        storeRecoveryMarker(marker);
        storeOperation(next.id, nextLabel);
        setLabel(nextLabel);
        setFailure(null);
        setConnectionInterrupted(false);
        setAgentHeld(false);
        setRecoveringRequest(false);
        setSubmitting(false);
        setOperation(next);
        return true;
    };

    const recoverActiveOperation = async (): Promise<'adopted' | 'retry' | 'auth'> => {
        let response: Response;
        try {
            response = await fetch(
                '/api/v1/service/operation?active=1',
                { cache: 'no-store' },
            );
        } catch {
            setConnectionInterrupted(true);
            return 'retry';
        }
        if (response.status === 401) {
            setConnectionInterrupted(true);
            return 'auth';
        }
        if (!response.ok) {
            setConnectionInterrupted(true);
            return 'retry';
        }

        let payload: unknown;
        try {
            payload = await response.json();
        } catch {
            setConnectionInterrupted(true);
            return 'retry';
        }
        const envelope = payload && typeof payload === 'object'
            ? payload as Record<string, unknown>
            : null;
        if (envelope?.operation === null) {
            setConnectionInterrupted(true);
            return 'retry';
        }
        const next = decodeOperation(payload);
        if (next === null || (next.status !== 'queued' && next.status !== 'running')) {
            setConnectionInterrupted(true);
            return 'retry';
        }
        const marker = recoveryMarkerForOperation(next);
        if (marker === null) {
            setConnectionInterrupted(true);
            return 'retry';
        }

        // Storage can be unavailable in a restricted browser. The live tab can
        // still remain safe by adopting in memory; a reload rediscovers the
        // server-wide active operation before enabling mutations.
        // Kısıtlı bir tarayıcıda depolama kullanılamayabilir. Canlı sekme işlemi
        // bellekte benimseyerek güvenli kalır; sayfa yenilendiğinde değişiklikler
        // açılmadan önce sunucu genelindeki etkin işlem yeniden bulunur.
        storeRecoveryMarker(marker);
        recoveryMarkerRef.current = marker;
        return adoptOperation(next, operationTitle(next), marker)
            ? 'adopted'
            : 'retry';
    };

    // A failed POST response is not proof that the POST failed. Keep the
    // panel locked while the authoritative operation endpoint is temporarily
    // unreachable, and attach to the operation once its identity is known.
    // Başarısız POST yanıtı POST'un başarısız olduğunu kanıtlamaz. Yetkili
    // işlem ucu geçici olarak erişilemezken paneli kilitli tut ve kimliği
    // öğrenilince işleme bağlan.
    const recoverCurrentOperation = async (
        request: InstallOperationRequest,
        mode: 'busy' | 'indeterminate' | 'marker',
        generation: number,
    ): Promise<boolean> => {
        const graceDeadline = Date.now() + RECOVERY_LOOKUP_GRACE_MS;
        const busyExactDeadline = Date.now() + BUSY_EXACT_LOOKUP_GRACE_MS;
        while (recoveryGenerationRef.current === generation) {
            const marker = recoveryMarkerRef.current;
            if (marker === null) {
                const activeResult = await recoverActiveOperation();
                if (activeResult === 'adopted') return true;
                if (activeResult === 'auth') return false;
                await waitForRetry();
                continue;
            }

            let response: Response;
            try {
                response = await fetch(
                    `/api/v1/service/operation?request_id=${encodeURIComponent(marker.request_id)}`,
                    { cache: 'no-store' },
                );
            } catch {
                setConnectionInterrupted(true);
                await waitForRetry();
                continue;
            }

            if (!response.ok) {
                // AuthGate owns 401 handling and preserves the durable marker.
                // AuthGate 401 işlemini yönetir ve kalıcı işaretçiyi korur.
                if (response.status === 401) {
                    setConnectionInterrupted(true);
                    return false;
                }
                if (response.status === 429 || response.status >= 500) {
                    setConnectionInterrupted(true);
                    await waitForRetry();
                    continue;
                }
                if (response.status === 404) {
                    if (mode === 'busy' && Date.now() < busyExactDeadline) {
                        setConnectionInterrupted(false);
                        await waitForRetry();
                        continue;
                    }
                    if (mode !== 'busy') {
                        if (Date.now() < graceDeadline) {
                            setConnectionInterrupted(false);
                            await waitForRetry();
                            continue;
                        }
                    }

                    let activeResponse: Response;
                    try {
                        activeResponse = await fetch(
                            '/api/v1/service/operation?active=1',
                            { cache: 'no-store' },
                        );
                    } catch {
                        setConnectionInterrupted(true);
                        await waitForRetry();
                        continue;
                    }
                    if (activeResponse.status === 401) {
                        setConnectionInterrupted(true);
                        return false;
                    }
                    if (activeResponse.status === 429 || activeResponse.status >= 500) {
                        setConnectionInterrupted(true);
                        await waitForRetry();
                        continue;
                    }
                    if (!activeResponse.ok) {
                        setConnectionInterrupted(true);
                        await waitForRetry();
                        continue;
                    }

                    let activePayload: unknown;
                    try {
                        activePayload = await activeResponse.json();
                    } catch {
                        setConnectionInterrupted(true);
                        await waitForRetry();
                        continue;
                    }
                    const activeEnvelope = activePayload && typeof activePayload === 'object'
                        ? activePayload as Record<string, unknown>
                        : null;
                    if (activeEnvelope?.operation === null) {
                        setConnectionInterrupted(true);
                        await waitForRetry();
                        continue;
                    }
                    const activeOperation = decodeOperation(activePayload);
                    if (
                        activeOperation === null
                        || (activeOperation.status !== 'queued' && activeOperation.status !== 'running')
                    ) {
                        setConnectionInterrupted(true);
                        await waitForRetry();
                        continue;
                    }
                    const activeMarker = recoveryMarkerForOperation(activeOperation);
                    if (activeMarker === null) {
                        setConnectionInterrupted(true);
                        await waitForRetry();
                        continue;
                    }
                    storeRecoveryMarker(activeMarker);
                    recoveryMarkerRef.current = activeMarker;
                    return adoptOperation(
                        activeOperation,
                        operationTitle(activeOperation),
                        activeMarker,
                    );
                }
                setConnectionInterrupted(true);
                await waitForRetry();
                continue;
            }

            let payload: unknown;
            try {
                payload = await response.json();
            } catch {
                setConnectionInterrupted(true);
                await waitForRetry();
                continue;
            }
            const next = decodeOperation(payload);
            if (
                next !== null
                && shouldAdoptOperationFromRecoveryMarker(
                    next,
                    marker,
                    responseReferenceTime(response),
                )
            ) {
                return adoptOperation(next, request.name, marker);
            }

            setConnectionInterrupted(false);
            if (Date.now() >= graceDeadline) {
                setConnectionInterrupted(true);
            }
            await waitForRetry();
        }
        return false;
    };

    // A POST can reach the server while its response is lost. The marker was
    // saved before that POST, so a reload/login resumes discovery instead of
    // offering a second Install click. Only a matching active or recent
    // operation is adopted; this browser marker can never start an operation.
    //
    // POST sunucuya ulaşıp yanıtı kaybolabilir. İşaretçi POST'tan önce
    // kaydedildiği için yenileme/giriş sonrası ikinci Kur tıklaması sunmak yerine
    // keşif sürer. Yalnız eşleşen etkin veya yakın tarihli işlem benimsenir;
    // tarayıcı işaretçisi hiçbir zaman işlem başlatamaz.
    useEffect(() => {
        const marker = recoveryMarkerRef.current;
        if (initialSession.operation !== null || marker === null) return;
        const request = requestFromRecoveryMarker(marker);
        const generation = ++recoveryGenerationRef.current;
        lockedRef.current = true;
        setFailure(null);
        setLabel(request.name);
        setSubmitting(true);
        setRecoveringRequest(true);
        void recoverCurrentOperation(request, 'marker', generation).finally(() => {
            if (recoveryGenerationRef.current !== generation) return;
            setRecoveringRequest(false);
            if (recoveryMarkerRef.current === null) setSubmitting(false);
        });
        // The initial durable session state owns exactly one recovery lookup.
        // İlk kalıcı oturum durumu tam olarak bir kurtarma sorgusuna sahiptir.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    useEffect(() => {
        if (!discovers) return undefined;
        let cancelled = false;
        let activeDiscoveryController: AbortController | null = null;
        let activeDiscoveryRetryTimer: number | undefined;

        const syncActiveOperation = async (retrying = false) => {
            if (
                (lockedRef.current && !retrying)
                || recoveryMarkerRef.current !== null
                || activeSyncInFlightRef.current
            ) {
                return;
            }
            if (!lockedRef.current && document.activeElement instanceof HTMLElement) {
                focusBeforeLockRef.current = document.activeElement;
            }
            activeSyncInFlightRef.current = true;
            lockedRef.current = true;
            setDiscoveringActive(true);
            let adopted = false;
            let verifiedNoActive = false;
            let shouldRetry = false;
            const keepDiscoveryFailClosed = () => {
                if (cancelled) return;
                // Discovery uncertainty is not an operation failure. Keep
                // mutation controls locked and retry without publishing a
                // competing user-visible error over a tracked self-update.
                setConnectionInterrupted(true);
                shouldRetry = true;
            };
            const controller = new AbortController();
            activeDiscoveryController = controller;
            const timeout = window.setTimeout(
                () => controller.abort(),
                ACTIVE_DISCOVERY_TIMEOUT_MS,
            );
            try {
                let response: Response;
                try {
                    response = await fetch(
                        '/api/v1/service/operation?active=1',
                        { cache: 'no-store', signal: controller.signal },
                    );
                } catch {
                    keepDiscoveryFailClosed();
                    return;
                }
                if (cancelled) return;
                if (response.status === 401) {
                    setConnectionInterrupted(true);
                    return;
                }
                if (!response.ok) {
                    keepDiscoveryFailClosed();
                    return;
                }

                let payload: unknown;
                try {
                    payload = await response.json();
                } catch {
                    keepDiscoveryFailClosed();
                    return;
                }
                const envelope = payload && typeof payload === 'object'
                    ? payload as Record<string, unknown>
                    : null;
                if (envelope?.operation === null) {
                    verifiedNoActive = true;
                    return;
                }

                // "Finish" (26 December 2026) has its own progress window: after a
                // reload, or from another tab, it is shown again. This lock stays
                // until that work has ended.
                // "Tamamla"nın kendi ilerleme penceresi yeniden açılır.
                if ((envelope?.operation as { kind?: unknown } | undefined)?.kind === 'package_finish') {
                    void import('../lib/packageFinish')
                        .then((flow) => flow.followPackageFinish(envelope?.operation, { locale, t, next: 'same' }))
                        .catch((error: unknown) => { console.error(error); });
                    keepDiscoveryFailClosed();
                    return;
                }

                const next = decodeOperation(payload);
                if (
                    next === null
                    || (next.status !== 'queued' && next.status !== 'running')
                ) {
                    keepDiscoveryFailClosed();
                    return;
                }
                const marker = recoveryMarkerForOperation(next);
                if (marker === null) {
                    keepDiscoveryFailClosed();
                    return;
                }
                if (cancelled) return;
                storeRecoveryMarker(marker);
                recoveryMarkerRef.current = marker;
                adopted = adoptOperation(next, operationTitle(next), marker);
                if (!adopted) {
                    setConnectionInterrupted(true);
                    shouldRetry = true;
                }
            } finally {
                window.clearTimeout(timeout);
                if (activeDiscoveryController === controller) activeDiscoveryController = null;
                activeSyncInFlightRef.current = false;
                if (adopted) {
                    if (!cancelled) setDiscoveringActive(false);
                } else if (verifiedNoActive) {
                    lockedRef.current = false;
                    if (!cancelled) {
                        setDiscoveringActive(false);
                        setConnectionInterrupted(false);
                    }
                } else {
                    // No valid "operation: null" or adoptable operation means
                    // absence was not proved. Keep mutations locked and retry in
                    // the background without interrupting ordinary page use.
                    // Geçerli "operation: null" veya devralınabilir işlem yoksa
                    // yokluk kanıtlanmamıştır. Normal sayfa kullanımını kesmeden
                    // değişiklikleri kilitli tut ve arka planda yeniden dene.
                    lockedRef.current = true;
                    if (!cancelled) {
                        setDiscoveringActive(true);
                        if (shouldRetry) {
                            activeDiscoveryRetryTimer = window.setTimeout(
                                () => void syncActiveOperation(true),
                                RETRY_DELAY_MS,
                            );
                        }
                    }
                }
            }
        };

        const onFocus = () => {
            void syncActiveOperation();
        };
        const onVisibilityChange = () => {
            if (document.visibilityState === 'visible') void syncActiveOperation();
        };

        void syncActiveOperation(true);
        window.addEventListener('focus', onFocus);
        document.addEventListener('visibilitychange', onVisibilityChange);
        return () => {
            cancelled = true;
            activeDiscoveryController?.abort();
            if (activeDiscoveryRetryTimer !== undefined) {
                window.clearTimeout(activeDiscoveryRetryTimer);
            }
            window.removeEventListener('focus', onFocus);
            document.removeEventListener('visibilitychange', onVisibilityChange);
        };
        // Mount, focus and visibility share one server-authoritative active lock.
        // Açılış, odaklanma ve görünürlük aynı sunucu kaynaklı etkin kilidi paylaşır.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const startInstall = async (request: InstallOperationRequest): Promise<boolean> => {
        if (lockedRef.current) {
            showToast('info', t(
                activeSyncInFlightRef.current
                    ? 'services.operation.activeCheckInProgress'
                    : 'services.operation.actionLocked',
            ));
            return false;
        }
        const marker = createOperationRecoveryMarker(request);
        if (marker === null || !storeRecoveryMarker(marker)) {
            setFailure({ message: t('services.operation.recoveryStorageUnavailable') });
            return false;
        }
        recoveryMarkerRef.current = marker;
        const recoveryGeneration = ++recoveryGenerationRef.current;
        if (document.activeElement instanceof HTMLElement) {
            focusBeforeLockRef.current = document.activeElement;
        }
        lockedRef.current = true;
        setFailure(null);
        setLabel(request.name);
        setSubmitting(true);
        setRecoveringRequest(false);
        setConnectionInterrupted(false);

        const endpoint = marker.operation_kind === 'runtime_install'
            ? '/api/v1/runtimes/node'
            : marker.operation_kind === 'mail_profile_install'
                ? '/api/v1/service/profile/install'
                : '/api/v1/service/install';
        const body = marker.operation_kind === 'runtime_install'
            ? { version: request.version, request_id: marker.request_id }
            : marker.operation_kind === 'mail_profile_install'
                ? {
                      profile_id: request.serviceId,
                      request_id: marker.request_id,
                      confirmed: true,
                      ...(request.mailHostname ? { mail_hostname: request.mailHostname } : {}),
                  }
                : marker.operation_kind === 'service_install_together'
                ? {
                      service_id: request.serviceId,
                      install_together: request.installTogether ?? [],
                      ...(request.phpVersion ? { php_version: request.phpVersion } : {}),
                      check_installs: true,
                      confirmed_installs: request.confirmInstalls ?? [],
                      request_id: marker.request_id,
                  }
                : {
                      service_id: request.serviceId,
                      ...(request.package ? { package: request.package } : {}),
                      ...(request.phpVersion ? { php_version: request.phpVersion } : {}),
                      ...(request.checkInstalls ? { check_installs: true, confirmed_installs: request.confirmInstalls ?? [] } : {}),
                      request_id: marker.request_id,
                  };

        try {
            const response = await fetch(endpoint, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(body),
            });
            if (!response.ok) {
                if (response.status === 401) {
                    setConnectionInterrupted(true);
                    return false;
                }
                if (response.status === 409) {
                    const error = await readApiError(response);
                    // The server's own start-up work holds it (alpha.121): not
                    // this request, so it is said, not recovered. So is an
                    // agent that holds every change until its next start.
                    if (error.code === ERROR_CODE_OPERATION_BUSY && error.reason !== 'agent_startup' && error.reason !== 'startup_deciding' && error.reason !== 'agent_held') {
                        return await recoverCurrentOperation(
                            request,
                            'busy',
                            recoveryGeneration,
                        );
                    }
                    finishFailure({
                        ...error,
                        message: error.message || t('services.operation.startFailed'),
                    });
                    return false;
                }
                if (response.status === 429 || response.status >= 500) {
                    setConnectionInterrupted(true);
                    return await recoverCurrentOperation(request, 'indeterminate', recoveryGeneration);
                }
                const error = await readApiError(response);
                finishFailure({
                    ...error,
                    message: error.message || t('services.operation.startFailed'),
                });
                return false;
            }

            let payload: unknown;
            try {
                payload = await response.json();
            } catch {
                return await recoverCurrentOperation(request, 'indeterminate', recoveryGeneration);
            }
            const next = decodeOperation(payload);
            if (!next) {
                return await recoverCurrentOperation(request, 'indeterminate', recoveryGeneration);
            }
            if (
                shouldAdoptOperationFromRecoveryMarker(
                    next,
                    marker,
                    responseReferenceTime(response),
                )
                && adoptOperation(next, request.name, marker)
            ) {
                return true;
            }
            return await recoverCurrentOperation(
                request,
                'indeterminate',
                recoveryGeneration,
            );
        } catch {
            // The POST may have reached the server even when its response was lost.
            // Yanıt kaybolsa bile POST sunucuya ulaşmış olabilir.
            setConnectionInterrupted(true);
            return await recoverCurrentOperation(request, 'indeterminate', recoveryGeneration);
        } finally {
            if (
                recoveryGenerationRef.current === recoveryGeneration
                && recoveryMarkerRef.current === null
            ) {
                setSubmitting(false);
            }
        }
    };

    useEffect(() => {
        if (!operation?.id) return;

        let cancelled = false;
        let timer: number | undefined;
        const schedule = (fn: () => void, delay: number) => {
            if (!cancelled) timer = window.setTimeout(fn, delay);
        };

        // A terminal failure is not safe to publish until a fresh managed-service
        // snapshot confirms the machine's real state. Preserve the operation error
        // across retries and keep the global lock and recovery marker intact.
        // Terminal hata, yeni bir yönetilen servis snapshot'ı makinenin gerçek
        // durumunu doğrulamadan yayınlanamaz. Yeniden denemelerde işlem hatasını,
        // genel kilidi ve kurtarma işaretçisini koru.
        const refreshFailedSnapshot = async (
            terminalFailure: ApiError,
            terminalOperation: ComponentOperation,
        ) => {
            if (cancelled) return;
            setRefreshingCatalog(true);

            let scanResponse: Response;
            try {
                scanResponse = await fetch('/api/v1/managed-services/scan', {
                    method: 'POST',
                    cache: 'no-store',
                });
            } catch {
                if (!cancelled) {
                    setConnectionInterrupted(true);
                    schedule(
                        () => void refreshFailedSnapshot(terminalFailure, terminalOperation),
                        RETRY_DELAY_MS,
                    );
                }
                return;
            }

            // AuthGate owns 401 handling and the durable marker must survive login.
            // 401 işlemini AuthGate yönetir; kalıcı işaretçi giriş boyunca korunmalıdır.
            if (scanResponse.status === 401) return;
            if (!scanResponse.ok) {
                // An answered refusal that names the holding agent is not a
                // lost connection: the window says who acts, and this check
                // goes on by itself until the agent is free again. Its words
                // stay while the agent restarts and nothing answers.
                let held = false;
                if (scanResponse.status === 409) {
                    const refusal = await readApiError(scanResponse);
                    if (cancelled) return;
                    held = refusal.code === ERROR_CODE_OPERATION_BUSY && refusal.reason === 'agent_held';
                    setAgentHeld(held);
                }
                setConnectionInterrupted(!held);
                schedule(
                    () => void refreshFailedSnapshot(terminalFailure, terminalOperation),
                    RETRY_DELAY_MS,
                );
                return;
            }

            let snapshot: unknown;
            try {
                snapshot = await scanResponse.json();
            } catch {
                setConnectionInterrupted(true);
                schedule(
                    () => void refreshFailedSnapshot(terminalFailure, terminalOperation),
                    RETRY_DELAY_MS,
                );
                return;
            }
            const freshSnapshot = decodeManagedServicesSnapshot(snapshot);
            if (
                freshSnapshot === null
                || !snapshotConfirmsTerminalOperation(freshSnapshot, terminalOperation)
            ) {
                setConnectionInterrupted(true);
                schedule(
                    () => void refreshFailedSnapshot(terminalFailure, terminalOperation),
                    RETRY_DELAY_MS,
                );
                return;
            }

            if (cancelled) return;
            setCatalogSnapshot(freshSnapshot);
            refreshShownComponentRecords();
            finishFailure(terminalFailure);
        };

        let poll: () => Promise<void>;
        const reconcileUnverifiableOperation = async () => {
            if (cancelled) return;
            const marker = recoveryMarkerRef.current;
            const request = marker !== null
                ? requestFromRecoveryMarker(marker)
                : {
                    serviceId: operation.service_id || 'service',
                    name: label || operationDisplayLabel(operation),
                };
            const generation = ++recoveryGenerationRef.current;
            setRecoveringRequest(true);
            setConnectionInterrupted(true);
            const recovered = await recoverCurrentOperation(request, 'marker', generation);
            if (
                !cancelled
                && recovered
                && adoptedOperationIDRef.current === operation.id
            ) {
                schedule(poll, POLL_DELAY_MS);
            }
        };

        poll = async () => {
            try {
                const response = await fetch(
                    `/api/v1/service/operation?id=${encodeURIComponent(operation.id)}`,
                    { cache: 'no-store' },
                );
                if (!response.ok) {
                    // AuthGate will require a fresh login. Do not erase the
                    // operation id: it is the reattachment token after login.
                    // AuthGate yeniden giriş ister. Giriş sonrası yeniden bağlanma
                    // belirteci olan işlem kimliğini silme.
                    if (response.status === 401) {
                        return;
                    }
                    await reconcileUnverifiableOperation();
                    return;
                }

                let payload: unknown;
                try {
                    payload = await response.json();
                } catch {
                    await reconcileUnverifiableOperation();
                    return;
                }
                const next = decodeOperation(payload);
                if (!next) {
                    await reconcileUnverifiableOperation();
                    return;
                }
                if (cancelled) return;

                let marker = recoveryMarkerRef.current;
                if (next.id !== operation.id) {
                    await reconcileUnverifiableOperation();
                    return;
                }
                if (marker === null) {
                    marker = recoveryMarkerForOperation(next);
                    if (marker === null) {
                        await reconcileUnverifiableOperation();
                        return;
                    }
                    storeRecoveryMarker(marker);
                    recoveryMarkerRef.current = marker;
                }
                if (!operationMatchesRecoveryMarker(next, marker)) {
                    await reconcileUnverifiableOperation();
                    return;
                }

                setConnectionInterrupted(false);
                setOperation(next);

                if (next.status === 'failed') {
                    const refused = operationError(next.error, t('services.operation.failed'));
                    // alpha.124: an install-together that stopped keeps what it
                    // installed before the failed step, and says so.
                    const kept = (next.result as { installed_together?: unknown } | undefined)?.installed_together;
                    if (next.kind === 'service_install_together' && Array.isArray(kept) && kept.length > 0) {
                        refused.details = [...(refused.details ?? []), t('services.operation.installTogetherKept', { names: kept.filter((id): id is string => typeof id === 'string').join(', ') })];
                    }
                    // A refused notable install says what it would have
                    // brought and where to confirm it (alpha.105 review).
                    if ((next.result as { notable_installs?: unknown } | undefined)?.notable_installs !== undefined) {
                        try {
                            const notes = await loadOperationNotes();
                            const lines = notes.refusalDetails(next.result, (key, params) => t(key as Parameters<typeof t>[0], params), locale);
                            if (lines.length > 0) refused.details = [...(refused.details ?? []), ...lines];
                        } catch (error) {
                            // Without the notes the refusal keeps the server's
                            // own sentence, which names the packages too.
                            console.warn('install refusal notes could not be loaded', error);
                        }
                        if (cancelled) return;
                    }
                    await refreshFailedSnapshot(refused, next);
                    return;
                }

                if (next.status !== 'succeeded') {
                    schedule(poll, POLL_DELAY_MS);
                    return;
                }

                // A terminal success is not a UI success yet. Keep the global
                // lock until a fresh server scan has been received and stored;
                // every Components consumer then renders the same snapshot.
                // Terminal başarı henüz arayüz başarısı değildir. Taze sunucu
                // taraması alınıp saklanana dek genel kilidi tut; ardından tüm
                // Bileşenler tüketicileri aynı snapshot'ı çizer.
                setRefreshingCatalog(true);
                let scanResponse: Response;
                let storedByOperation = false;
                try {
                    scanResponse = await fetch('/api/v1/managed-services/scan', {
                        method: 'POST',
                        cache: 'no-store',
                    });
                    // 2026-10-08: one typed refusal has its own evidence. While a
                    // server setup owns the host the Panel answers the scan with
                    // 409 server_setup_busy until the whole setup ends; this
                    // operation was one of its steps. Waiting for a new scan
                    // would name a finished step as "installing" and call a
                    // reachable Panel a lost connection for the rest of the
                    // setup. The operation's own last phase already scanned the
                    // host and stored the result, so that stored scan is read
                    // (no new probe) and must pass the same checks below. Any
                    // other refused, failed or unreadable reply keeps the lock.
                    // Kurulum makineyi tutarken tarama reddedilir. İşlemin kendi
                    // son aşaması makineyi zaten tarayıp sonucu sakladı; o kayıt
                    // okunur ve aşağıdaki aynı denetimlerden geçmek zorundadır.
                    // Diğer her ret, hata ya da okunamayan yanıt kilidi korur.
                    if (await scanRefusedBySetup(scanResponse)) {
                        storedByOperation = true;
                        scanResponse = await fetch('/api/v1/managed-services', {
                            cache: 'no-store',
                        });
                    }
                } catch {
                    setConnectionInterrupted(true);
                    schedule(poll, RETRY_DELAY_MS);
                    return;
                }
                if (!scanResponse.ok) {
                    if (scanResponse.status === 401) {
                        return;
                    }
                    setConnectionInterrupted(true);
                    schedule(poll, RETRY_DELAY_MS);
                    return;
                }

                let snapshot: unknown;
                try {
                    snapshot = await scanResponse.json();
                } catch {
                    setConnectionInterrupted(true);
                    schedule(poll, RETRY_DELAY_MS);
                    return;
                }
                const freshSnapshot = decodeManagedServicesSnapshot(snapshot);
                if (
                    freshSnapshot === null
                    || !snapshotConfirmsTerminalOperation(freshSnapshot, next, storedByOperation)
                ) {
                    setConnectionInterrupted(true);
                    schedule(poll, RETRY_DELAY_MS);
                    return;
                }
                const verifiedProfileResult = next.kind === 'mail_profile_install'
                    ? decodeVerifiedMailProfileResult(freshSnapshot, next)
                    : null;

                setCatalogSnapshot(freshSnapshot);
                refreshShownComponentRecords();
                clearStoredOperation();
                recoveryMarkerRef.current = null;
                adoptedOperationIDRef.current = '';
                lockedRef.current = false;
                setOperation(null);
                setRefreshingCatalog(false);
                setConnectionInterrupted(false);
                setFailure(null);
                const installedName = label || next.service_id || t('services.install');
                // A server setup run installs the mail profile before it issues
                // the mail host certificate and verifies mail TLS itself at the
                // end, so the default certificate this install saw is not the
                // final state: no warning for a step of that run. A trusted
                // mail host certificate serves: no trust warning either.
                // Kurulum posta profilini posta ana bilgisayar sertifikasindan
                // once kurar; bu kurulumun gordugu varsayilan sertifika son
                // durum degildir.
                const fallbackOnly = Boolean(verifiedProfileResult?.fallbackOnly && next.setup_child !== true
                    && !verifiedProfileResult.hostCertificateManaged);
                if (next.service_id === 'dbmanager') {
                    // The database tool is turned on, not installed (slice S3): its end is its own words.
                    // Veritabanı aracı çalıştırılır; sonu kendi sözüdür.
                    void import('../i18n/dbManager')
                        .then((words) => showToast('success', words.dbManagerTranslation(locale, 'dbm.op.done')))
                        .catch(() => showToast('success', t('services.installed', { name: installedName })));
                } else if (!fallbackOnly && !hasResultNotes(next.result)) {
                    showToast('success', t('services.installed', { name: installedName }));
                } else {
                    // ClamAV waiting for its first signatures, a PHP tool's
                    // proof or another tool's problem: said by the notes.
                    void loadOperationNotes()
                        .then((notes) => {
                            for (const note of notes.installedNotes({ result: next.result, name: installedName, fallbackOnly, t: (key, params) => t(key as Parameters<typeof t>[0], params) })) {
                                const link = note.link;
                                const open = noteOpener;
                                showToast(note.kind, note.text, link && open ? { action: { label: link.label, run: () => open(link.to) } } : undefined);
                            }
                        })
                        .catch(() => showToast('success', t('services.installed', { name: installedName })));
                }
            } catch {
                // Network errors and 5xx/429 responses are transient. Never
                // unlock here: the server may still be changing packages.
                // Ağ hataları ile 5xx/429 yanıtları geçicidir. Sunucu hâlâ
                // paket değiştiriyor olabileceğinden burada kilidi asla açma.
                if (!cancelled) {
                    setConnectionInterrupted(true);
                    schedule(poll, RETRY_DELAY_MS);
                }
            }
        };

        poll();
        return () => {
            cancelled = true;
            if (timer !== undefined) window.clearTimeout(timer);
        };
        // The operation id owns one polling loop. Phase/status updates should
        // not tear it down and open a second loop.
        // İşlem kimliği tek yoklama döngüsünün sahibidir. Aşama/durum
        // güncellemeleri onu kapatıp ikinci döngü açmamalıdır.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [operation?.id]);

    return (
        <ComponentOperationContext.Provider
            value={{
                operation,
                locked,
                checking: discoveringActive && !interactionBlocked,
                failure,
                catalogSnapshot,
                startInstall,
                acquireInteractionBlock,
                clearFailure: () => setFailure(null),
            }}
        >
            {children}
            {interactionBlocked && createPortal(
                <Suspense fallback={(
                    <div
                        role="status"
                        className="fixed inset-0 z-[100] grid place-items-center bg-scrim/80 text-white"
                    >
                        {t('services.operation.starting')}
                    </div>
                )}>
                    <OperationOverlay
                        view={externalInteraction}
                        operation={operation}
                        label={label}
                        submitting={submitting}
                        recovering={recoveringRequest}
                        refreshing={refreshingCatalog}
                        interrupted={connectionInterrupted}
                        agentHeld={agentHeld}
                        serviceId={recoveryMarkerRef.current?.service_id}
                    />
                </Suspense>,
                document.body,
            )}
            {failure && !interactionBlocked && createPortal(
                <Suspense fallback={null}>
                    <OperationOverlay
                        failure={failure}
                        dismissLabel={t('services.operation.dismiss')}
                        onDismiss={() => setFailure(null)}
                    />
                </Suspense>,
                document.body,
            )}
        </ComponentOperationContext.Provider>
    );
}

export function useComponentOperation(): ComponentOperationContextValue {
    const value = useContext(ComponentOperationContext);
    if (!value) {
        throw new Error('useComponentOperation must be used within ComponentOperationProvider');
    }
    return value;
}
